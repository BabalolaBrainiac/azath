import { env, createExecutionContext, waitOnExecutionContext } from "cloudflare:test";
import { beforeAll, beforeEach, describe, expect, it } from "vitest";
import worker from "../src/index";
import { importEd25519PrivateKey, signLicense } from "../src/crypto";

// Generate an Ed25519 keypair once for the test suite and inject it as the
// signing key the worker would use to issue licenses.
let privateKey: CryptoKey;
let privateKeyPEM: string;

async function generateKeyPEM(): Promise<{ key: CryptoKey; pem: string }> {
  const pair = (await crypto.subtle.generateKey("Ed25519", true, ["sign", "verify"])) as CryptoKeyPair;
  const pkcs8 = new Uint8Array(await crypto.subtle.exportKey("pkcs8", pair.privateKey));
  let b64 = btoa(String.fromCharCode(...pkcs8));
  const wrapped = b64.match(/.{1,64}/g)!.join("\n");
  const pem = `-----BEGIN PRIVATE KEY-----\n${wrapped}\n-----END PRIVATE KEY-----\n`;
  return { key: pair.privateKey, pem };
}

async function applyMigrations(): Promise<void> {
  // vitest-pool-workers does not auto-run migrations; execute schema directly.
  await env.LICENSES_DB.exec(`
    CREATE TABLE IF NOT EXISTS licenses (
      id TEXT PRIMARY KEY, type TEXT NOT NULL, tier TEXT NOT NULL,
      issued_to TEXT NOT NULL, issued_at INTEGER NOT NULL, expires_at INTEGER,
      seats INTEGER NOT NULL DEFAULT 0, features TEXT NOT NULL DEFAULT '[]',
      metadata TEXT NOT NULL DEFAULT '{}', signature TEXT NOT NULL,
      revoked INTEGER NOT NULL DEFAULT 0, revoked_at INTEGER,
      created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL
    );
  `.replace(/\s+/g, " "));
  await env.LICENSES_DB.exec(`
    CREATE TABLE IF NOT EXISTS validation_log (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      license_id TEXT, outcome TEXT NOT NULL,
      client_ip TEXT, user_agent TEXT, created_at INTEGER NOT NULL
    );
  `.replace(/\s+/g, " "));
}

async function seedLicense(opts: {
  id: string;
  type?: string;
  expires_at?: number | null;
  revoked?: boolean;
}) {
  const type = opts.type ?? "PRO";
  const sig = await signLicense(privateKey, { type, id: opts.id, issuedTo: "test@azath.sh" });
  const now = Math.floor(Date.now() / 1000);
  await env.LICENSES_DB.prepare(
    `INSERT INTO licenses (id, type, tier, issued_to, issued_at, expires_at, seats, features, metadata, signature, revoked, created_at, updated_at)
     VALUES (?, ?, 'pro', 'test@azath.sh', ?, ?, 0, '[]', '{}', ?, ?, ?, ?)`,
  )
    .bind(opts.id, type, now - 10, opts.expires_at ?? null, sig, opts.revoked ? 1 : 0, now, now)
    .run();
  return { id: opts.id, type, signature: sig, token: `AZATH-${type}-${opts.id}-${sig}` };
}

async function call(method: string, path: string, body?: unknown, headers: Record<string, string> = {}) {
  const req = new Request(`https://api.azath.sh${path}`, {
    method,
    headers: {
      "content-type": "application/json",
      "cf-connecting-ip": "203.0.113.1",
      ...headers,
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const ctx = createExecutionContext();
  const res = await worker.fetch(req, env as never, ctx);
  await waitOnExecutionContext(ctx);
  return res;
}

beforeAll(async () => {
  const { key, pem } = await generateKeyPEM();
  privateKey = key;
  privateKeyPEM = pem;
  (env as { LICENSE_SIGNING_KEY?: string }).LICENSE_SIGNING_KEY = pem;
  await applyMigrations();
});

beforeEach(async () => {
  await env.LICENSES_DB.exec("DELETE FROM licenses;");
  await env.LICENSES_DB.exec("DELETE FROM validation_log;");
  // Clear KV rate-limit counters between tests.
  const list = await env.RATE_LIMIT_KV.list();
  for (const k of list.keys) await env.RATE_LIMIT_KV.delete(k.name);
});

describe("health", () => {
  it("returns ok", async () => {
    const res = await call("GET", "/v1/license/health");
    expect(res.status).toBe(200);
    expect(await res.json()).toEqual({ status: "ok" });
  });
});

describe("validate", () => {
  it("rejects non-POST", async () => {
    const res = await call("GET", "/v1/license/validate");
    expect(res.status).toBe(405);
  });

  it("rejects unknown route", async () => {
    const res = await call("POST", "/v1/license/unknown", {});
    expect(res.status).toBe(404);
  });

  it("rejects missing license field", async () => {
    const res = await call("POST", "/v1/license/validate", {});
    expect(res.status).toBe(400);
  });

  it("returns malformed for bad token", async () => {
    const res = await call("POST", "/v1/license/validate", { license: "not-a-token" });
    expect(res.status).toBe(200);
    expect(await res.json()).toMatchObject({ valid: false, outcome: "malformed" });
  });

  it("returns not_found when DB has no row", async () => {
    const res = await call("POST", "/v1/license/validate", { license: "AZATH-PRO-MISSING-sig" });
    expect(await res.json()).toMatchObject({ valid: false, outcome: "not_found" });
  });

  it("returns valid for a real license", async () => {
    const lic = await seedLicense({ id: "ABC123" });
    const res = await call("POST", "/v1/license/validate", { license: lic.token });
    const body = (await res.json()) as { valid: boolean; outcome: string; info: { tier: string } };
    expect(body).toMatchObject({ valid: true, outcome: "valid" });
    expect(body.info.tier).toBe("pro");
  });

  it("returns invalid_signature when the sig differs", async () => {
    const lic = await seedLicense({ id: "ABC123" });
    const tampered = `AZATH-PRO-ABC123-${lic.signature.slice(0, -2)}XX`;
    const res = await call("POST", "/v1/license/validate", { license: tampered });
    expect(await res.json()).toMatchObject({ valid: false, outcome: "invalid_signature" });
  });

  it("returns expired when expires_at is in the past", async () => {
    const lic = await seedLicense({ id: "EXP1", expires_at: Math.floor(Date.now() / 1000) - 100 });
    const res = await call("POST", "/v1/license/validate", { license: lic.token });
    expect(await res.json()).toMatchObject({ valid: false, outcome: "expired" });
  });

  it("returns revoked when revoked=1", async () => {
    const lic = await seedLicense({ id: "REV1", revoked: true });
    const res = await call("POST", "/v1/license/validate", { license: lic.token });
    expect(await res.json()).toMatchObject({ valid: false, outcome: "revoked" });
  });
});

describe("rate limiting", () => {
  it("rejects after the per-window cap", async () => {
    // /validate cap is 60/min. Hit it 61 times from the same IP.
    let lastStatus = 0;
    for (let i = 0; i < 61; i++) {
      const res = await call("POST", "/v1/license/validate", { license: "AZATH-PRO-X-y" });
      lastStatus = res.status;
    }
    expect(lastStatus).toBe(429);
  });
});

describe("issue", () => {
  it("rejects without bearer token", async () => {
    const res = await call("POST", "/v1/license/issue", { type: "PRO", id: "NEW1", issued_to: "x@y" });
    expect(res.status).toBe(401);
  });

  it("rejects bad type", async () => {
    const res = await call(
      "POST",
      "/v1/license/issue",
      { type: "BOGUS", id: "NEW1", issued_to: "x@y" },
      { authorization: "Bearer test-admin-token" },
    );
    expect(res.status).toBe(400);
  });

  it("issues a signed license and stores it", async () => {
    const res = await call(
      "POST",
      "/v1/license/issue",
      { type: "PRO", id: "NEW1", issued_to: "buyer@azath.sh", seats: 5 },
      { authorization: "Bearer test-admin-token" },
    );
    expect(res.status).toBe(200);
    const body = (await res.json()) as { license: string; tier: string };
    expect(body.tier).toBe("pro");
    expect(body.license).toMatch(/^AZATH-PRO-NEW1-/);

    // Validate the just-issued license through the public endpoint.
    const validateRes = await call("POST", "/v1/license/validate", { license: body.license });
    expect(await validateRes.json()).toMatchObject({ valid: true, outcome: "valid" });
  });
});
