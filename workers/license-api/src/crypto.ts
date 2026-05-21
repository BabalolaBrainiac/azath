// Ed25519 signing + verification using the Web Crypto API (available in Workers).
// Mirrors the Go implementation in internal/licensing/manager.go:
//   payload = sha256(`${type}|${id}|${issued_to}`)
//   signature = base64url(ed25519.Sign(privateKey, payload))
//
// PKCS8 PEM in/out matches `crypto/x509.MarshalPKCS8PrivateKey` so that
// internal/licensing/gen_keypair (Go) and this Worker (TS) share keys.

const PKCS8_HEADER = "-----BEGIN PRIVATE KEY-----";
const PKCS8_FOOTER = "-----END PRIVATE KEY-----";

export interface CanonicalLicense {
  type: string;
  id: string;
  issuedTo: string;
}

export function canonicalPayload(l: CanonicalLicense): Uint8Array {
  return new TextEncoder().encode(`${l.type}|${l.id}|${l.issuedTo}`);
}

async function sha256(bytes: Uint8Array): Promise<Uint8Array> {
  const digest = await crypto.subtle.digest("SHA-256", bytes);
  return new Uint8Array(digest);
}

export function base64urlEncode(bytes: Uint8Array): string {
  let s = btoa(String.fromCharCode(...bytes));
  return s.replace(/\+/g, "-").replace(/\//g, "_");
}

export function base64urlDecode(s: string): Uint8Array {
  // Accept both URL-safe and standard alphabets so we tolerate either form.
  const normalized = s.replace(/-/g, "+").replace(/_/g, "/");
  const padding = normalized.length % 4 === 0 ? "" : "=".repeat(4 - (normalized.length % 4));
  const bin = atob(normalized + padding);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

function pemToDer(pem: string, header: string, footer: string): Uint8Array {
  const trimmed = pem.replace(header, "").replace(footer, "").replace(/\s+/g, "");
  return base64urlDecode(trimmed.replace(/\+/g, "-").replace(/\//g, "_"));
}

export async function importEd25519PrivateKey(pkcs8Pem: string): Promise<CryptoKey> {
  const der = pemToDer(pkcs8Pem, PKCS8_HEADER, PKCS8_FOOTER);
  return crypto.subtle.importKey("pkcs8", der, { name: "Ed25519" }, false, ["sign"]);
}

export async function signLicense(
  privateKey: CryptoKey,
  license: CanonicalLicense,
): Promise<string> {
  const hash = await sha256(canonicalPayload(license));
  const sig = await crypto.subtle.sign("Ed25519", privateKey, hash);
  return base64urlEncode(new Uint8Array(sig));
}

export interface ParsedToken {
  type: string;
  id: string;
  signature: string;
  raw: string;
}

// Parses "AZATH-<TYPE>-<ID>-<SIG>"; tolerant of case in the prefix.
export function parseToken(token: string): ParsedToken | null {
  const m = token.trim().match(/^AZATH-([A-Z]+)-([A-Z0-9]+)-(.*)$/i);
  if (!m) return null;
  return { type: m[1].toUpperCase(), id: m[2], signature: m[3], raw: token.trim() };
}
