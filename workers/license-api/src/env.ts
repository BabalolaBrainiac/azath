export interface Env {
  LICENSES_DB: D1Database;
  RATE_LIMIT_KV: KVNamespace;
  LICENSE_SIGNING_KEY?: string; // PKCS8 PEM, only present in the deployed environment
  ADMIN_API_TOKEN?: string;     // Bearer token gating /issue
  ENVIRONMENT: "production" | "staging" | "dev";
}
