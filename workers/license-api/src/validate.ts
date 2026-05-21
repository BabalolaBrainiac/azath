import { parseToken } from "./crypto";
import { findLicense, logValidation, type ValidationOutcome } from "./db";
import { jsonError, jsonOK } from "./http";
import type { Env } from "./env";

interface ValidateBody {
  license: string;
}

interface ValidateResponse {
  valid: boolean;
  outcome: ValidationOutcome;
  info?: {
    type: string;
    tier: string;
    issued_to: string;
    issued_at: number;
    expires_at: number | null;
    seats: number;
    features: string[];
    days_until_expiry: number | null;
  };
}

async function hashIP(ip: string): Promise<string> {
  // Daily salt: same IP hashes to the same value for one day so we can
  // aggregate abuse signals without storing a long-lived identifier.
  const day = Math.floor(Date.now() / (24 * 3600 * 1000));
  const bytes = new TextEncoder().encode(`${ip}|${day}`);
  const digest = await crypto.subtle.digest("SHA-256", bytes);
  return Array.from(new Uint8Array(digest).slice(0, 12))
    .map((b) => b.toString(16).padStart(2, "0"))
    .join("");
}

export async function handleValidate(
  req: Request,
  env: Env,
  ctx: ExecutionContext,
): Promise<Response> {
  let body: ValidateBody;
  try {
    body = (await req.json()) as ValidateBody;
  } catch {
    return jsonError(400, "bad_request", "Body must be valid JSON.");
  }
  if (!body?.license || typeof body.license !== "string") {
    return jsonError(400, "bad_request", "Field 'license' is required.");
  }

  const clientIP = req.headers.get("CF-Connecting-IP") ?? "unknown";
  const userAgent = req.headers.get("user-agent") ?? null;
  const ipHash = await hashIP(clientIP);

  const log = (outcome: ValidationOutcome, licenseId: string | null) =>
    logValidation(env.LICENSES_DB, outcome, licenseId, ipHash, userAgent);

  const parsed = parseToken(body.license);
  if (!parsed) {
    ctx.waitUntil(log("malformed", null));
    return respond({ valid: false, outcome: "malformed" });
  }

  const row = await findLicense(env.LICENSES_DB, parsed.id);
  if (!row) {
    ctx.waitUntil(log("not_found", parsed.id));
    return respond({ valid: false, outcome: "not_found" });
  }

  if (row.signature !== parsed.signature || row.type !== parsed.type) {
    ctx.waitUntil(log("invalid_signature", parsed.id));
    return respond({ valid: false, outcome: "invalid_signature" });
  }

  if (row.revoked === 1) {
    ctx.waitUntil(log("revoked", parsed.id));
    return respond({ valid: false, outcome: "revoked" });
  }

  const now = Math.floor(Date.now() / 1000);
  if (row.expires_at !== null && row.expires_at < now) {
    ctx.waitUntil(log("expired", parsed.id));
    return respond({ valid: false, outcome: "expired" });
  }

  ctx.waitUntil(log("valid", parsed.id));
  return respond({
    valid: true,
    outcome: "valid",
    info: {
      type: row.type,
      tier: row.tier,
      issued_to: row.issued_to,
      issued_at: row.issued_at,
      expires_at: row.expires_at,
      seats: row.seats,
      features: JSON.parse(row.features),
      days_until_expiry:
        row.expires_at === null ? null : Math.max(0, Math.floor((row.expires_at - now) / 86400)),
    },
  });
}

function respond(body: ValidateResponse): Response {
  return jsonOK(body);
}
