import { importEd25519PrivateKey, signLicense } from "./crypto";
import { insertLicense } from "./db";
import { jsonError, jsonOK } from "./http";
import type { Env } from "./env";

interface IssueBody {
  type: "TRIAL" | "PERSONAL" | "PRO" | "TEAM" | "ENTERPRISE" | "OEM";
  id: string;
  issued_to: string;
  expires_at?: number | null;
  seats?: number;
  features?: string[];
  metadata?: Record<string, string>;
}

const VALID_TYPES = new Set(["TRIAL", "PERSONAL", "PRO", "TEAM", "ENTERPRISE", "OEM"]);

function typeToTier(t: string): string {
  switch (t) {
    case "TRIAL":
    case "PERSONAL":
    case "PRO":
      return "pro";
    case "TEAM":
    case "ENTERPRISE":
    case "OEM":
      return "enterprise";
    default:
      return "core";
  }
}

export async function handleIssue(
  req: Request,
  env: Env,
  _ctx: ExecutionContext,
): Promise<Response> {
  const auth = req.headers.get("authorization") ?? "";
  if (!env.ADMIN_API_TOKEN || auth !== `Bearer ${env.ADMIN_API_TOKEN}`) {
    return jsonError(401, "unauthorized", "Valid admin bearer token required.");
  }
  if (!env.LICENSE_SIGNING_KEY) {
    return jsonError(500, "misconfigured", "Signing key is not configured.");
  }

  let body: IssueBody;
  try {
    body = (await req.json()) as IssueBody;
  } catch {
    return jsonError(400, "bad_request", "Body must be valid JSON.");
  }

  if (!body?.type || !VALID_TYPES.has(body.type)) {
    return jsonError(400, "bad_request", `Field 'type' must be one of ${[...VALID_TYPES].join(", ")}.`);
  }
  if (!body.id || !/^[A-Z0-9]+$/.test(body.id)) {
    return jsonError(400, "bad_request", "Field 'id' must be uppercase alphanumeric.");
  }
  if (!body.issued_to) {
    return jsonError(400, "bad_request", "Field 'issued_to' is required.");
  }

  const privateKey = await importEd25519PrivateKey(env.LICENSE_SIGNING_KEY);
  const signature = await signLicense(privateKey, {
    type: body.type,
    id: body.id,
    issuedTo: body.issued_to,
  });

  const tier = typeToTier(body.type);
  const issuedAt = Math.floor(Date.now() / 1000);
  await insertLicense(env.LICENSES_DB, {
    id: body.id,
    type: body.type,
    tier,
    issuedTo: body.issued_to,
    issuedAt,
    expiresAt: body.expires_at ?? null,
    seats: body.seats ?? 0,
    features: body.features ?? [],
    metadata: body.metadata ?? {},
    signature,
  });

  return jsonOK({
    license: `AZATH-${body.type}-${body.id}-${signature}`,
    tier,
    issued_at: issuedAt,
  });
}
