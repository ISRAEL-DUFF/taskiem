// A film's voice-over (video/README.md, "A voice-over"): the subtitles it
// burns in and the mix that lays it over the music. A film has one when its
// film.json says so:
//
//   "voice": { "file": "vo/take2.mp3", "at": 0.5,
//              "words": "vo/take2.words.json", "text": "vo/script.txt" }
//
// "words" are the take's word timings (a transcription's, each { w, s, e }
// in seconds); "text" is the script as written, whose spelling the
// subtitles keep (the transcription's "fulfill" is the script's "fulfil").
// "at" is where the voice starts in the film.

import { readFile, writeFile } from "node:fs/promises";
import path from "node:path";
import { here } from "./film.mjs";

const norm = (w) => w.toLowerCase().replace(/[^a-z0-9]/g, "");

// The script's words, each with the time of the take's word it matches.
// Words are matched in order (a longest-common-subsequence over their
// letters), so a word the take dropped or the transcription misheard takes
// its neighbours' time.
function align(script, heard) {
  const a = script.map(norm);
  const b = heard.map((h) => norm(h.w));
  const n = a.length;
  const m = b.length;
  const L = Array.from({ length: n + 1 }, () => new Int32Array(m + 1));
  for (let i = n - 1; i >= 0; i--)
    for (let j = m - 1; j >= 0; j--) L[i][j] = a[i] === b[j] ? L[i + 1][j + 1] + 1 : Math.max(L[i + 1][j], L[i][j + 1]);
  const at = new Array(n).fill(null);
  for (let i = 0, j = 0; i < n && j < m; ) {
    if (a[i] === b[j]) at[i++] = heard[j++];
    else if (L[i + 1][j] >= L[i][j + 1]) i++;
    else j++;
  }
  // Fill the gaps from the neighbours.
  for (let i = 0; i < n; i++) {
    if (at[i]) continue;
    const prev = at.slice(0, i).reverse().find(Boolean);
    const next = at.slice(i + 1).find(Boolean);
    const s = prev ? prev.e : next ? next.s : 0;
    at[i] = { s, e: next ? Math.max(s, next.s) : s + 0.3 };
  }
  return script.map((w, i) => ({ w, s: at[i].s, e: at[i].e }));
}

// Lines of at most `max` characters. The voice is cut into phrases at each
// sentence's end and at each pause; a phrase too long for one line is cut
// into lines of about the same length, after a comma where one falls near.
function cues(words, max) {
  const text = (ws) => ws.map((w) => w.w).join(" ");
  const phrases = [];
  let cur = [];
  words.forEach((w, i) => {
    cur.push(w);
    const next = words[i + 1];
    if (/[.?!]$/.test(w.w) || !next || next.s - w.e > 0.45) {
      phrases.push(cur);
      cur = [];
    }
  });
  const out = [];
  for (const ph of phrases) {
    const len = text(ph).length;
    if (len <= max) {
      out.push(ph);
      continue;
    }
    // The fewest lines that fit, as even as they can be, breaking after a
    // comma when it costs little.
    const target = len / Math.ceil(len / max);
    const n = ph.length;
    const best = new Array(n + 1).fill(Infinity);
    const from = new Array(n + 1).fill(0);
    best[0] = 0;
    for (let j = 1; j <= n; j++)
      for (let i = 0; i < j; i++) {
        const l = text(ph.slice(i, j)).length;
        if (l > max || best[i] === Infinity) continue;
        const comma = j < n && /[,:;]$/.test(ph[j - 1].w) ? 0.6 * target * target : 0;
        const c = best[i] + (l - target) ** 2 + 0.5 * target * target - comma;
        if (c < best[j]) {
          best[j] = c;
          from[j] = i;
        }
      }
    const lines = [];
    for (let j = n; j > 0; j = from[j]) lines.unshift(ph.slice(from[j], j));
    out.push(...lines);
  }
  const cs = out.map((ws) => ({ text: text(ws), s: ws[0].s, e: ws[ws.length - 1].e }));
  // Each line stays until the next begins (or a moment after its last word).
  cs.forEach((c, i) => {
    const next = cs[i + 1];
    c.e = next ? Math.min(c.e + 0.6, next.s - 0.05) : c.e + 0.8;
  });
  return cs;
}

const clock = (t, sep = ",") => {
  const ms = Math.max(0, Math.round(t * 1000));
  const p = (n, w = 2) => String(n).padStart(w, "0");
  return `${p(Math.floor(ms / 3600000))}:${p(Math.floor(ms / 60000) % 60)}:${p(Math.floor(ms / 1000) % 60)}${sep}${p(ms % 1000, 3)}`;
};
const assClock = (t) => {
  const cs = Math.max(0, Math.round(t * 100));
  return `${Math.floor(cs / 360000)}:${String(Math.floor(cs / 6000) % 60).padStart(2, "0")}:${String(Math.floor(cs / 100) % 60).padStart(2, "0")}.${String(cs % 100).padStart(2, "0")}`;
};

// The subtitles for a cut of `size`: an .srt beside the film with every
// line, and the .ass that is burned in, which stops at `until` seconds (the
// end card says its words itself).
export async function subtitles(f, voice, size, until, base) {
  const script = (await readFile(path.join(f.dir, voice.text), "utf8")).split(/\s+/).filter(Boolean);
  const heard = JSON.parse(await readFile(path.join(f.dir, voice.words), "utf8"));
  const [w, h] = { "9x16": [1080, 1920], "1x1": [1080, 1080] }[size] ?? [1920, 1080];
  const max = size === "16x9" ? 56 : 34;
  const all = cues(align(script, heard), max).map((c) => ({ ...c, s: c.s + voice.at, e: c.e + voice.at }));
  await writeFile(`${base}.srt`, all.map((c, i) => `${i + 1}\n${clock(c.s)} --> ${clock(c.e)}\n${c.text}\n`).join("\n"));
  const lines = all.filter((c) => c.s < until).map((c) => ({ ...c, e: Math.min(c.e, until) }));
  // White Inter on a soft dark box, low in the frame, clear of the edges.
  const font = size === "16x9" ? 46 : 52;
  const marginV = { "16x9": 56, "9x16": 170, "1x1": 50 }[size] ?? 56;
  const ass = [
    "[Script Info]",
    "ScriptType: v4.00+",
    `PlayResX: ${w}`,
    `PlayResY: ${h}`,
    "WrapStyle: 0",
    "",
    "[V4+ Styles]",
    "Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding",
    `Style: Voice,Inter,${font},&H00FFFFFF,&H00FFFFFF,&H5A0E1A14,&H5A0E1A14,-1,0,0,0,100,100,0,0,3,14,0,2,120,120,${marginV},1`,
    "",
    "[Events]",
    "Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text",
    ...lines.map((c) => `Dialogue: 0,${assClock(c.s)},${assClock(c.e)},Voice,,0,0,0,,${c.text.replace(/\{|\}/g, "")}`),
  ].join("\n");
  await writeFile(`${base}.ass`, ass + "\n");
  return `${base}.ass`;
}

// The font the burned-in subtitles use: the repository's own Inter.
export const fontsdir = path.join(path.dirname(here), "mobile", "assets", "fonts");

// The filter that lays the voice (input 1) over the music (input 0): the
// voice placed at its moment (and padded to the end, so the dipping runs
// the whole length), the music dipping under it and coming back in
// the gaps, then the two mixed.
export const mix = (voice) =>
  `[1:a]aresample=48000,aformat=channel_layouts=stereo,adelay=${Math.round(voice.at * 1000)}:all=1,apad,volume=${voice.gain ?? 1},asplit=2[vo][key];` +
  `[0:a]aresample=48000,aformat=channel_layouts=stereo,volume=${voice.music ?? 0.55}[mu];` +
  `[mu][key]sidechaincompress=threshold=0.02:ratio=6:attack=40:release=600:makeup=1[duck];` +
  `[duck][vo]amix=inputs=2:normalize=0:duration=first[mixed]`;
