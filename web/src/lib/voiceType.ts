// Typing by voice in long boxes (docs/spec/voice.md §11, §31): the
// microphone in a long box's corner puts the words said into the box where
// the cursor is, and nothing more. Nothing is kept but the words. The
// phone has the same rule and words (mobile/lib/kit, TkTextBox).

import { ApiError, OFFLINE } from "../api";

export const VOICE_TYPE_API = "/v1/voice/type";

/** The longest a box listens for: five minutes (engine/voice's ceiling). */
export const VOICE_TYPE_MAX_SECONDS = 300;

/** A box is long, and gets the microphone, when it shows 3 or more lines
 * or takes 200 characters or more. Short boxes keep only the keyboard. */
export function voiceTypeBox({ rows, maxLength }: { rows?: number; maxLength?: number }): boolean {
  return (rows ?? 2) >= 3 || (maxLength ?? 0) >= 200;
}

/** The answer of POST /v1/voice/type. */
export interface VoiceTyped {
  text: string;
  seconds: number;
}

// Spoken marks made marks: the server makes them (engine/voice); the same
// here, so a word the service left is made a mark all the same.
const MARKS: [RegExp, string][] = [
  [/\bnew paragraph\b/gi, "\n\n"],
  [/\bnew line\b/gi, "\n"],
  [/\b(?:full stop|period)\b/gi, "."],
  [/\bquestion mark\b/gi, "?"],
  [/\bexclamation (?:mark|point)\b/gi, "!"],
  [/\bcomma\b/gi, ","],
  [/\bcolon\b/gi, ":"],
];

/** "Amina is careful full stop she helps comma always" → "Amina is
 * careful. She helps, always": no space before a mark, one after, a
 * capital after a sentence's end and a new line. The service's own
 * punctuation is kept. */
export function voiceMarks(said: string): string {
  // Each spoken mark is put between two private characters (U+E000), so
  // only the marks made here are spaced: the service's own (a web
  // address, 10:30) are kept.
  let t = said;
  for (const [re, mark] of MARKS) t = t.replace(re, `\uE000${mark}\uE000`);
  t = t
    .replace(/[ \t]*\uE000(\n+)\uE000[ \t]*/g, "$1") // none around a new line
    .replace(/[ \t]*\uE000([.,?!:])\uE000[ \t]*/g, "$1 ") // none before a mark, one after
    .replace(/([.,?!:])[ \t]*(?=[.,?!:](?!\d))/g, "") // "careful. ." said and written
    .replace(/[ \t]+\n/g, "\n")
    .replace(/[ \t]{2,}/g, " ");
  // A capital after a sentence's end or a new line, and at the start.
  t = t.trim().replace(/(^|[.?!][ \t]+|\n)([a-z])/g, (_, a: string, c: string) => a + c.toUpperCase());
  return t;
}

/** Where the words went in, to take them out again. */
export interface Inserted {
  from: number;
  to: number;
  text: string;
}

/** The box's words with these put in at the cursor (replacing a
 * selection), spaced as typed words would be. */
export function insertWords(value: string, start: number, end: number, words: string): { value: string; inserted: Inserted } {
  const s = Math.max(0, Math.min(start, value.length));
  const e = Math.max(s, Math.min(end, value.length));
  const before = value.slice(0, s);
  const after = value.slice(e);
  let text = words.trim();
  if (!text) return { value, inserted: { from: s, to: s, text: "" } };
  // A capital to start the box or a sentence.
  const ends = before.trimEnd();
  if (!ends || /[.?!]$/.test(ends)) text = text.charAt(0).toUpperCase() + text.slice(1);
  if (before && !/\s$/.test(before) && !/^[.,?!:]/.test(text)) text = ` ${text}`;
  if (after && !/^\s/.test(after) && !/^[.,?!:]/.test(after)) text = `${text} `;
  return { value: before + text + after, inserted: { from: s, to: s + text.length, text } };
}

/** The box without what voice put in, while those words are unchanged;
 * null once they were changed. */
export function takeOut(value: string, ins: Inserted | null): string | null {
  if (!ins || !ins.text || value.slice(ins.from, ins.to) !== ins.text) return null;
  return value.slice(0, ins.from) + value.slice(ins.to);
}

/** How many characters over the box's limit, 0 within it. */
export const overBy = (value: string, max: number | undefined) => (max && max > 0 ? Math.max(0, value.length - max) : 0);

/** The line under a box over its limit. */
export const overWords = (n: number) => `${n} over: shorten it to save, as you would a typed one.`;

/** What a box says when typing by voice did not work; off: voice is off
 * here, or nothing can hear it (the microphone goes). */
export function voiceTypeProblem(e: unknown): { text: string; off?: boolean } {
  if (e instanceof ApiError) {
    if (e.status === 0 || e.message === OFFLINE) return { text: NO_NETWORK };
    const code = String(e.body.code ?? e.body.error ?? e.message);
    // The server's own words where it has them.
    const said = typeof e.body.message === "string" && e.body.message.trim() ? e.body.message.trim() : "";
    const words = (fallback: string) => said || fallback;
    if (e.status === 409 || code === "voice_off") return { text: words("Voice is off for this business: type it instead."), off: true };
    if (e.status === 503 || code === "unavailable") return { text: words("Typing by voice can't be used here yet: type it instead."), off: true };
    if (e.status === 429) return { text: words("This month's voice is used up: type it instead.") };
    if (code === "nothing_heard" || e.status === 422) return { text: words("Nothing heard: try again closer to the microphone.") };
    if (code === "too_long") return { text: words("That was longer than five minutes: say it in parts.") };
    if (code === "too_large" || e.status === 413) return { text: words("That recording is too big: say it in parts.") };
    if (code === "length_unknown" || code === "not_audio" || e.status === 415) return { text: words("This browser's recording could not be read: type it instead.") };
    if (code === "no_answer" || e.status === 502) return { text: words("Couldn't hear it this time: try again.") };
    return { text: words("The words could not be written down. Try again.") };
  }
  if (e instanceof Error && e.message) return { text: e.message };
  return { text: "The words could not be written down. Try again." };
}

export const NO_NETWORK = "Typing by voice needs the network. Your keyboard's own microphone works without it.";

// This person's own on or off, kept in this browser (Settings › Voice ›
// Typing by voice). On unless turned off.
const KEY = "taskiem-voice-type";
const listeners = new Set<() => void>();
let mem: boolean | null = null;

export function voiceTypeOn(): boolean {
  if (mem !== null) return mem;
  try {
    return globalThis.localStorage?.getItem(KEY) !== "off";
  } catch {
    return true;
  }
}

export function setVoiceTypeOn(on: boolean) {
  mem = on;
  try {
    if (on) globalThis.localStorage?.removeItem(KEY);
    else globalThis.localStorage?.setItem(KEY, "off");
  } catch {
    // Kept for this page only.
  }
  for (const fn of listeners) fn();
}

export function subscribeVoiceType(fn: () => void): () => void {
  listeners.add(fn);
  return () => listeners.delete(fn);
}
