-- Initial schema for the Azath license API.
-- Applied via `wrangler d1 migrations apply azath-prod-d1-licenses` in CI.

CREATE TABLE IF NOT EXISTS licenses (
  id           TEXT PRIMARY KEY,           -- License ID (matches the ID in the AZATH-<TYPE>-<ID>-<SIG> token)
  type         TEXT NOT NULL,              -- TRIAL | PERSONAL | PRO | TEAM | ENTERPRISE | OEM
  tier         TEXT NOT NULL,              -- core | pro | enterprise
  issued_to    TEXT NOT NULL,              -- Customer email / org name (signed into the token)
  issued_at    INTEGER NOT NULL,           -- Unix seconds
  expires_at   INTEGER,                    -- Unix seconds; NULL = perpetual
  seats        INTEGER NOT NULL DEFAULT 0, -- 0 = unlimited
  features     TEXT NOT NULL DEFAULT '[]', -- JSON array
  metadata     TEXT NOT NULL DEFAULT '{}', -- JSON object
  signature    TEXT NOT NULL,              -- Base64-URL Ed25519 signature over the canonical payload
  revoked      INTEGER NOT NULL DEFAULT 0, -- Boolean: 1 = revoked
  revoked_at   INTEGER,                    -- Unix seconds
  created_at   INTEGER NOT NULL,           -- Unix seconds (DB insertion time)
  updated_at   INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_licenses_issued_to ON licenses (issued_to);
CREATE INDEX IF NOT EXISTS idx_licenses_expires_at ON licenses (expires_at);
CREATE INDEX IF NOT EXISTS idx_licenses_revoked ON licenses (revoked);

-- Audit log of validation requests (lightweight; we only store outcomes).
CREATE TABLE IF NOT EXISTS validation_log (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  license_id   TEXT,                       -- May be NULL if the token did not parse
  outcome      TEXT NOT NULL,              -- valid | invalid_signature | revoked | expired | not_found | malformed
  client_ip    TEXT,                       -- Hashed (sha256 of IP + daily salt)
  user_agent   TEXT,
  created_at   INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_validation_log_license_id ON validation_log (license_id);
CREATE INDEX IF NOT EXISTS idx_validation_log_created_at ON validation_log (created_at);
