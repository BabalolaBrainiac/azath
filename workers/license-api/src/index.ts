// Azath license API (Cloudflare Worker, module format).
//
// Routes (mounted under api.azath.sh by zone routes in opeyemi/infra):
//   POST /v1/license/validate  — public; verifies a license token against the DB
//   POST /v1/license/issue     — admin-only; mints a new signed token
//   GET  /v1/license/health    — readiness probe
//
// Bindings (see wrangler.jsonc):
//   LICENSES_DB    — D1 database (declared in infra repo as module.d1_licenses)
//   RATE_LIMIT_KV  — KV namespace (declared in infra repo as module.kv_rate_limit)
//
// Secrets (set via `wrangler secret put` in CCI, never committed):
//   LICENSE_SIGNING_KEY  — Ed25519 private key (PKCS8 PEM) for /issue
//   ADMIN_API_TOKEN      — bearer token gating /issue

import { handleValidate } from "./validate";
import { handleIssue } from "./issue";
import { rateLimit } from "./ratelimit";
import { jsonError, jsonOK } from "./http";
import type { Env } from "./env";

export default {
  async fetch(req: Request, env: Env, ctx: ExecutionContext): Promise<Response> {
    const url = new URL(req.url);

    if (req.method === "GET" && url.pathname === "/v1/license/health") {
      return jsonOK({ status: "ok" });
    }

    if (req.method !== "POST") {
      return jsonError(405, "method_not_allowed", "Use POST.");
    }

    // Per-IP rate limit. Validate: 60/min. Issue: 10/min.
    const clientIP = req.headers.get("CF-Connecting-IP") ?? "unknown";
    const route = url.pathname;
    const limit = route === "/v1/license/issue" ? 10 : 60;
    const allowed = await rateLimit(env.RATE_LIMIT_KV, `${route}:${clientIP}`, limit, 60);
    if (!allowed) {
      return jsonError(429, "rate_limited", "Too many requests.");
    }

    switch (route) {
      case "/v1/license/validate":
        return handleValidate(req, env, ctx);
      case "/v1/license/issue":
        return handleIssue(req, env, ctx);
      default:
        return jsonError(404, "not_found", `Unknown route ${route}.`);
    }
  },
};
