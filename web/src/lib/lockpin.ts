// A company's own PIN is locked here, on the person's device, with that
// company's public key and for one request alone (docs/contracts/app-v1.md,
// "Your PIN"): a JWE, ECDH-ES with A256GCM, that Taskiem's servers pass on
// and cannot open. The phone app's lock_pin.dart does the same.

export interface PinKey {
  kty: string;
  crv: string;
  x: string;
  y: string;
}

const utf8 = (s: string) => new TextEncoder().encode(s);

function b64(bytes: Uint8Array): string {
  let s = "";
  for (const b of bytes) s += String.fromCharCode(b);
  return btoa(s).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

function join(...parts: Uint8Array[]): Uint8Array<ArrayBuffer> {
  const out = new Uint8Array(parts.reduce((n, p) => n + p.length, 0));
  let at = 0;
  for (const p of parts) {
    out.set(p, at);
    at += p.length;
  }
  return out;
}

const word = (n: number) => new Uint8Array([n >>> 24, n >>> 16, n >>> 8, n]);
const counted = (s: string) => join(word(utf8(s).length), utf8(s));

/** The PIN, locked with the company's key for the turn `request`. */
export async function lockPin(pin: string, key: PinKey, keyId: string, request: string): Promise<string> {
  const c = crypto.subtle;
  const curve = { name: "ECDH", namedCurve: "P-256" };
  const theirs = await c.importKey("jwk", { kty: key.kty, crv: key.crv, x: key.x, y: key.y }, curve, false, []);
  const own = await c.generateKey(curve, true, ["deriveBits"]);
  const epk = await c.exportKey("jwk", own.publicKey);
  const shared = new Uint8Array(await c.deriveBits({ name: "ECDH", public: theirs }, own.privateKey, 256));
  // RFC 7518 §4.6.2, with nothing for who sends it and the request's number
  // for whom it is.
  const sum = await c.digest("SHA-256", join(word(1), shared, counted("A256GCM"), word(0), counted(request), word(256)));
  const lock = await c.importKey("raw", sum, "AES-GCM", false, ["encrypt"]);
  const head = b64(utf8(JSON.stringify({ alg: "ECDH-ES", enc: "A256GCM", kid: keyId, apv: b64(utf8(request)), epk: { kty: "EC", crv: "P-256", x: epk.x, y: epk.y } })));
  const iv = crypto.getRandomValues(new Uint8Array(12));
  const out = new Uint8Array(await c.encrypt({ name: "AES-GCM", iv, additionalData: utf8(head), tagLength: 128 }, lock, utf8(JSON.stringify({ pin, request }))));
  return [head, "", b64(iv), b64(out.subarray(0, -16)), b64(out.subarray(-16))].join(".");
}
