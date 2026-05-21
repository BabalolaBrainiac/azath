import type { Env } from "./env";

export interface LicenseRow {
  id: string;
  type: string;
  tier: string;
  issued_to: string;
  issued_at: number;
  expires_at: number | null;
  seats: number;
  features: string; // JSON-encoded
  metadata: string; // JSON-encoded
  signature: string;
  revoked: number;
  revoked_at: number | null;
  created_at: number;
  updated_at: number;
}

export async function findLicense(db: D1Database, id: string): Promise<LicenseRow | null> {
  const row = await db
    .prepare("SELECT * FROM licenses WHERE id = ?1 LIMIT 1")
    .bind(id)
    .first<LicenseRow>();
  return row ?? null;
}

export interface InsertLicenseInput {
  id: string;
  type: string;
  tier: string;
  issuedTo: string;
  issuedAt: number;
  expiresAt: number | null;
  seats: number;
  features: string[];
  metadata: Record<string, string>;
  signature: string;
}

export async function insertLicense(db: D1Database, input: InsertLicenseInput): Promise<void> {
  const now = Math.floor(Date.now() / 1000);
  await db
    .prepare(
      `INSERT INTO licenses (
         id, type, tier, issued_to, issued_at, expires_at, seats,
         features, metadata, signature, revoked, created_at, updated_at
       ) VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10, 0, ?11, ?11)`,
    )
    .bind(
      input.id,
      input.type,
      input.tier,
      input.issuedTo,
      input.issuedAt,
      input.expiresAt,
      input.seats,
      JSON.stringify(input.features),
      JSON.stringify(input.metadata),
      input.signature,
      now,
    )
    .run();
}

export type ValidationOutcome =
  | "valid"
  | "invalid_signature"
  | "revoked"
  | "expired"
  | "not_found"
  | "malformed";

export async function logValidation(
  db: D1Database,
  outcome: ValidationOutcome,
  licenseId: string | null,
  clientIPHash: string | null,
  userAgent: string | null,
): Promise<void> {
  await db
    .prepare(
      `INSERT INTO validation_log (license_id, outcome, client_ip, user_agent, created_at)
       VALUES (?1, ?2, ?3, ?4, ?5)`,
    )
    .bind(licenseId, outcome, clientIPHash, userAgent, Math.floor(Date.now() / 1000))
    .run();
}
