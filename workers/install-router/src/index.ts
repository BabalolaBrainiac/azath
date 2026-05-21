// PR #6 — branch: test/install-router
//
// STATUS: Implementation complete. Needs tests before merging:
//   1. Run: cd workers/install-router && npm test
//      Gate: coverage >= 90% on all routes
//   2. Test matrix (vitest + miniflare):
//      - GET /install.sh    -> 200 with text/plain + security headers
//      - GET /install.ps1   -> 200 with text/plain
//      - GET /latest        -> 302 to github releases
//      - GET /version       -> 200 JSON {version, released_at}
//      - GET /releases/:tag/:asset -> 200 binary + X-Checksum-SHA256 header
//      - GET /releases/:tag/:asset (missing) -> 404 JSON
//      - GET /download      -> 302 with OS/arch detection (UA matrix: mac/linux/win x amd64/arm64)
//      - GET /unknown-path  -> 404 JSON
//   3. After tests pass, deploy to staging:
//      wrangler deploy --name azath-install-router-staging
//   4. Confirm wrangler.jsonc R2 bucket binding matches TF: azath-binaries
//
// Gate: workers/install-router/ coverage >= 90%

export interface Env {
  BINARIES_BUCKET: R2Bucket;
  ENVIRONMENT: string;
  GITHUB_REPO: string;
  LATEST_VERSION: string;
}

const SECURITY_HEADERS = {
  "Strict-Transport-Security": "max-age=63072000; includeSubDomains; preload",
  "X-Content-Type-Options": "nosniff",
  "X-Frame-Options": "DENY",
  "Referrer-Policy": "strict-origin-when-cross-origin",
};

function withSecurityHeaders(response: Response): Response {
  const headers = new Headers(response.headers);
  Object.entries(SECURITY_HEADERS).forEach(([key, value]) => {
    headers.set(key, value);
  });
  return new Response(response.body, {
    status: response.status,
    statusText: response.statusText,
    headers,
  });
}

function notFound(path: string): Response {
  return withSecurityHeaders(
    new Response(JSON.stringify({ error: "Not Found", path }), {
      status: 404,
      headers: { "Content-Type": "application/json" },
    })
  );
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);
    const path = url.pathname;

    try {
      // Route: GET /install.sh
      if (path === "/install.sh" || path === "/install") {
        return await serveInstallScript(env);
      }

      // Route: GET /install.ps1
      if (path === "/install.ps1") {
        return await serveInstallScript(env, true);
      }

      // Route: GET /latest
      if (path === "/latest") {
        return redirectToLatestRelease(env);
      }

      // Route: GET /version
      if (path === "/version") {
        return await serveVersionInfo(env);
      }

      // Route: GET /releases/:tag/:asset
      const releaseMatch = path.match(/^\/releases\/([^/]+)\/(.+)$/);
      if (releaseMatch) {
        return await serveReleaseAsset(env, releaseMatch[1], releaseMatch[2]);
      }

      // Route: GET /v:tag/:os/:arch/:asset
      const legacyMatch = path.match(/^\/v([^/]+)\/([^/]+)\/([^/]+)\/(.+)$/);
      if (legacyMatch) {
        return await serveReleaseAsset(env, legacyMatch[1], legacyMatch[4]);
      }

      // Route: GET /download
      if (path === "/download") {
        return await serveDownloadRedirect(request, env);
      }

      return notFound(path);
    } catch (err) {
      console.error("Install router error:", err);
      return withSecurityHeaders(
        new Response(
          JSON.stringify({ error: "Internal Server Error" }),
          { status: 500, headers: { "Content-Type": "application/json" } }
        )
      );
    }
  },
};

async function serveInstallScript(env: Env, isWindows = false): Promise<Response> {
  const key = isWindows ? "install.ps1" : "install.sh";
  const obj = await env.BINARIES_BUCKET.get(key);

  if (!obj) {
    return notFound(`/${key}`);
  }

  const body = await obj.arrayBuffer();
  return withSecurityHeaders(
    new Response(body, {
      status: 200,
      headers: {
        "Content-Type": isWindows ? "text/plain" : "text/plain",
        "Cache-Control": "public, max-age=3600",
        "CF-Cache-Status": "HIT",
      },
    })
  );
}

function redirectToLatestRelease(env: Env): Response {
  const version = env.LATEST_VERSION || "latest";
  const location = `https://github.com/${env.GITHUB_REPO}/releases/tag/${version}`;
  return withSecurityHeaders(
    new Response(null, {
      status: 302,
      headers: { Location: location },
    })
  );
}

async function serveVersionInfo(env: Env): Promise<Response> {
  const version = env.LATEST_VERSION || "unknown";
  return withSecurityHeaders(
    new Response(
      JSON.stringify({ version, released_at: new Date().toISOString() }),
      {
        status: 200,
        headers: { "Content-Type": "application/json" },
      }
    )
  );
}

async function serveReleaseAsset(env: Env, tag: string, asset: string): Promise<Response> {
  const key = `releases/${tag}/${asset}`;
  const obj = await env.BINARIES_BUCKET.get(key);

  if (!obj) {
    return notFound(key);
  }

  const body = await obj.arrayBuffer();
  const headers: Record<string, string> = {
    "Content-Type": "application/octet-stream",
    "Cache-Control": "public, max-age=86400",
  };

  // Attach SHA256 checksum if available
  const checksumKey = `${key}.sha256`;
  try {
    const checksumObj = await env.BINARIES_BUCKET.get(checksumKey);
    if (checksumObj) {
      const checksum = await checksumObj.text();
      headers["X-Checksum-SHA256"] = checksum.trim();
    }
  } catch {
    // ignore missing checksum
  }

  return withSecurityHeaders(new Response(body, { status: 200, headers }));
}

async function serveDownloadRedirect(request: Request, env: Env): Promise<Response> {
  const version = env.LATEST_VERSION || "latest";
  const ua = request.headers.get("User-Agent") || "";
  const platform = request.headers.get("Sec-CH-UA-Platform") || "";

  const os = detectOS(ua, platform);
  const arch = detectArch(ua);

  const asset = `azath_${version}_${os}_${arch}.tar.gz`;
  const location = `https://github.com/${env.GITHUB_REPO}/releases/download/${version}/${asset}`;

  return withSecurityHeaders(
    new Response(null, {
      status: 302,
      headers: { Location: location },
    })
  );
}

function detectOS(ua: string, platform: string): string {
  const lowerUA = ua.toLowerCase();
  const lowerPlatform = platform.toLowerCase();

  if (lowerPlatform.includes("windows") || lowerUA.includes("windows")) return "windows";
  if (lowerPlatform.includes("macos") || lowerUA.includes("darwin") || lowerUA.includes("mac")) return "darwin";
  return "linux";
}

function detectArch(ua: string): string {
  const lowerUA = ua.toLowerCase();

  if (lowerUA.includes("arm64") || lowerUA.includes("aarch64")) return "arm64";
  if (lowerUA.includes("arm")) return "arm";
  return "amd64";
}
