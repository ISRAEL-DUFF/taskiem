// A face with no photo, as the phone app draws it (mobile/lib/kit/look.dart,
// tkFaceTint): up to two letters on one of six pale colours, chosen by the
// name, so a person keeps their colour everywhere. The colours are --face-0
// to --face-5 (open.css).

const TINTS = 6;

/** Which of the six colours a name has: the phone app's own sum. */
export function faceTint(name: string): number {
  let h = 0;
  const key = name.trim().toLowerCase();
  for (let i = 0; i < key.length; i++) h = (h * 31 + key.charCodeAt(i)) & 0x7fffffff;
  return h % TINTS;
}

/** Up to two letters: "Bayo Rice Mills" is BR, "Sam" is SA, a masked "A••• B•••" AB. */
export function faceLetters(name: string): string {
  const words = name
    .replace(/@.*$/, "")
    .split(/[\s._-]+/)
    .map((w) => w.replace(/[^\p{L}\p{M}\p{N}₦#]/gu, ""))
    .filter(Boolean);
  const [a, b] = words;
  if (!a) return name.trim().slice(0, 1).toUpperCase();
  const two = b ? [...a].slice(0, 1).concat([...b].slice(0, 1)) : [...a].slice(0, 2);
  return two.join("").toUpperCase();
}

/** The classes of a row's icon place that holds letters. `thing`: something sold or kept, on a square. */
export const faceClass = (name: string, thing = false): string => `face f${faceTint(name)}${thing ? " thing" : ""}`;

/** DM Sans cannot write ọ, ẹ, ṣ, ɓ, ɗ or ƙ: a title with one of them is set in Inter whole. */
export const titleClass = (title: unknown): string | undefined => (typeof title === "string" && /[\u1E00-\u1EFF\u0253\u0257\u0199\u0181\u018A\u0198]|\u0323/.test(title) ? "title-plain" : undefined);
