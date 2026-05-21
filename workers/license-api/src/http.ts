export function jsonOK(body: unknown, init?: ResponseInit): Response {
  return new Response(JSON.stringify(body), {
    ...init,
    status: init?.status ?? 200,
    headers: { "content-type": "application/json", ...(init?.headers ?? {}) },
  });
}

export function jsonError(status: number, code: string, message: string): Response {
  return jsonOK({ error: { code, message } }, { status });
}
