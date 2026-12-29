/** An Idempotency-Key for a request whose body a person can still change:
 * the same body sent again is the same request, a changed one another. The
 * server takes letters, digits, dashes and underscores only (1 to 255), so
 * the body is in it as a hash, never as written. */
export function onceKey(key: string, body: unknown): string {
  const s = JSON.stringify(body) ?? "";
  // FNV-1a twice, from two starts: 64 bits, enough to tell one form's
  // answers apart.
  const half = (h: number) => {
    for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 0x01000193);
    return (h >>> 0).toString(16).padStart(8, "0");
  };
  return `${key}-${half(0x811c9dc5)}${half(0x1000193)}`;
}
