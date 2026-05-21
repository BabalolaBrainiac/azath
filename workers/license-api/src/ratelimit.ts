// Fixed-window per-key rate limiter backed by Workers KV.
//
// Tradeoff: KV is eventually consistent (~60s globally), so bursts to multiple
// edge nodes can briefly exceed the cap. That is acceptable for abuse mitigation;
// the license API is not a billing meter.

export async function rateLimit(
  kv: KVNamespace,
  key: string,
  limit: number,
  windowSeconds: number,
): Promise<boolean> {
  const now = Math.floor(Date.now() / 1000);
  const windowStart = now - (now % windowSeconds);
  const cacheKey = `rl:${key}:${windowStart}`;

  const current = parseInt((await kv.get(cacheKey)) ?? "0", 10);
  if (current >= limit) {
    return false;
  }

  // expirationTtl uses a small buffer so the key survives until the window closes.
  await kv.put(cacheKey, String(current + 1), {
    expirationTtl: windowSeconds + 10,
  });
  return true;
}
