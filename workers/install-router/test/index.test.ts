import { describe, it, expect } from "vitest";
import { env, createExecutionContext, waitOnExecutionContext } from "cloudflare:test";
import worker from "../src/index";

describe("Install Router", () => {
  it("returns install.sh", async () => {
    const request = new Request("https://azath.sh/install.sh");
    const ctx = createExecutionContext();
    const response = await worker.fetch(request, env, ctx);
    await waitOnExecutionContext(ctx);

    expect(response.status).toBe(200);
    expect(response.headers.get("Content-Type")).toBe("text/plain");
    expect(response.headers.get("X-Frame-Options")).toBe("DENY");
  });

  it("redirects /latest to GitHub releases", async () => {
    const request = new Request("https://azath.sh/latest");
    const ctx = createExecutionContext();
    const response = await worker.fetch(request, env, ctx);
    await waitOnExecutionContext(ctx);

    expect(response.status).toBe(302);
    expect(response.headers.get("Location")).toContain("github.com");
  });

  it("returns version info", async () => {
    const request = new Request("https://azath.sh/version");
    const ctx = createExecutionContext();
    const response = await worker.fetch(request, env, ctx);
    await waitOnExecutionContext(ctx);

    expect(response.status).toBe(200);
    const body = await response.json();
    expect(body).toHaveProperty("version");
    expect(body).toHaveProperty("released_at");
  });

  it("returns 404 for unknown paths", async () => {
    const request = new Request("https://azath.sh/unknown");
    const ctx = createExecutionContext();
    const response = await worker.fetch(request, env, ctx);
    await waitOnExecutionContext(ctx);

    expect(response.status).toBe(404);
    expect(response.headers.get("X-Frame-Options")).toBe("DENY");
  });

  it("detects macOS from User-Agent", async () => {
    const request = new Request("https://azath.sh/download", {
      headers: { "User-Agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)" },
    });
    const ctx = createExecutionContext();
    const response = await worker.fetch(request, env, ctx);
    await waitOnExecutionContext(ctx);

    expect(response.status).toBe(302);
    expect(response.headers.get("Location")).toContain("darwin");
  });

  it("detects Linux from User-Agent", async () => {
    const request = new Request("https://azath.sh/download", {
      headers: { "User-Agent": "Mozilla/5.0 (X11; Linux x86_64)" },
    });
    const ctx = createExecutionContext();
    const response = await worker.fetch(request, env, ctx);
    await waitOnExecutionContext(ctx);

    expect(response.status).toBe(302);
    expect(response.headers.get("Location")).toContain("linux");
  });
});
