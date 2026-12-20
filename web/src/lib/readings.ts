// Scores read aloud (docs/spec/voice.md §29, V4 drawings 5 to 8): a
// teacher reads one assessment of one subject down the class register, in
// parts; the register fills from each part, what is in doubt is asked, and
// Submit puts the scores in as an upload of that assessment. The phone has
// the same words (mobile/lib/schools/readings).

import type { ClassResult, SheetUpload, SubjectSheet } from "./schoolresults";

export interface ReadingRow {
  student_id: string;
  name: string;
  value: number | null;
  absent: boolean;
  heard: string;
  doubt: boolean;
}

export interface ReadingDoubt {
  id: string;
  kind: "over_max" | "name";
  student_id: string | null;
  title: string;
  sub: string;
  value?: number;
  absent?: boolean;
  choices: { label: string; value: string }[];
}

export interface ReadingPart {
  seq: number;
  seconds: number;
  heard: string;
}

export interface Reading {
  id: string;
  term_id: string;
  term: string;
  class_id: string;
  class: string;
  subject_id: string;
  subject: string;
  assessment: string;
  max: number;
  state: "draft" | "submitted" | "undone";
  saved_at: string;
  submitted_at: string | null;
  upload_id: string | null;
  by: { id: string; name: string };
  seconds: number;
  parts: ReadingPart[];
  rows: ReadingRow[];
  next_student_id: string | null;
  doubts: ReadingDoubt[];
  can_submit: boolean;
  scores: number;
}

export const READINGS_API = "/v1/schools/results/readings";
export const readingPath = (id: string) => `${READINGS_API}/${id}`;
export const readingPartAudio = (id: string, seq: number) => `${READINGS_API}/${id}/parts/${seq}/audio`;
export const openReadingPath = (term: string, cls: string) => `/v1/schools/results/terms/${term}/classes/${cls}/readings`;
/** The page a reading is read and checked on. */
export const readingPage = (id: string) => `/schools/results/readings/${id}`;
/** A subject's page in a class. */
export const subjectPage = (term: string, cls: string, subject: string) => `/schools/results/${term}/${cls}?subject=${encodeURIComponent(subject)}`;

/** A part is cut at a pause once it is this long… */
export const PART_MIN_SECS = 8;
/** …and at this length whatever is said (a voice upload is 60 s at most). */
export const PART_MAX_SECS = 55;
/** A pause: this long under the speech level. */
export const PAUSE_MS = 400;

/** Whether the part being recorded is cut now: at a pause after 8 s, or
 * at 55 s. */
export function shouldCut(partSecs: number, quietMs: number): boolean {
  if (partSecs >= PART_MAX_SECS) return true;
  return partSecs >= PART_MIN_SECS && quietMs >= PAUSE_MS;
}

/** The class's sheets may still change: not approved or published. */
export const sheetsOpen = (c: Pick<ClassResult, "state">) => c.state !== "approved" && c.state !== "published";

/** Read the scores is offered: who may upload the subject's sheet, while sheets are open. */
export const mayRead = (c: Pick<ClassResult, "state">, s: Pick<SubjectSheet, "may_upload"> | undefined) => !!s?.may_upload && sheetsOpen(c);

const count = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`;

/** "Submit 4 scores". */
export const submitWords = (n: number) => `Submit ${count(n, "score")}`;

/** Under Submit while doubts remain: "Submit waits until both are settled…". */
export function doubtsNote(n: number): string {
  const which = n === 1 ? "it is" : n === 2 ? "both are" : "all are";
  return `Submit waits until ${which} settled. Only Submit puts them in, as an uploaded sheet; until then it is your draft.`;
}

/** What one row shows at its end: "8", "ABS", "12?", "—". */
export function rowScore(r: Pick<ReadingRow, "value" | "absent" | "doubt">): string {
  if (r.absent) return "ABS";
  if (r.value == null) return "—";
  const v = Number.isInteger(r.value) ? String(r.value) : String(Number(r.value.toFixed(2)));
  return r.doubt ? `${v}?` : v;
}

/** A row's line: what was heard, or "next". */
export function rowLine(r: Pick<ReadingRow, "student_id" | "heard" | "value" | "absent">, next: string | null): string {
  if (r.heard) return `heard “${r.heard}”`;
  if (r.student_id === next) return "next";
  return "";
}

/** How many rows have a score or ABS. */
export const scored = (rows: Pick<ReadingRow, "value" | "absent">[]) => rows.filter((r) => r.absent || r.value != null).length;

/** The student just heard: of the rows a part changed, the last in the
 * register; else the one before the next to say. */
export function lastHeard(before: ReadingRow[] | undefined, after: Reading): string | null {
  if (before) {
    const was = new Map(before.map((r) => [r.student_id, r]));
    const changed = after.rows.filter((r) => {
      const b = was.get(r.student_id);
      return !b || b.value !== r.value || b.absent !== r.absent || b.heard !== r.heard;
    });
    const last = changed.filter((r) => r.absent || r.value != null).pop();
    if (last) return last.student_id;
  }
  const at = after.next_student_id ? after.rows.findIndex((r) => r.student_id === after.next_student_id) : after.rows.length;
  for (let i = at - 1; i >= 0; i--) {
    const r = after.rows[i];
    if (r && (r.absent || r.value != null)) return r.student_id;
  }
  return null;
}

/** The last few words heard, for the reading's foot: "…Chidinma Okafor seven". */
export function lastWords(r: Pick<Reading, "parts">, n = 6): string {
  const words = (r.parts[r.parts.length - 1]?.heard ?? "").trim().split(/\s+/).filter(Boolean);
  if (words.length === 0) return "";
  return words.length > n ? `…${words.slice(-n).join(" ")}` : words.join(" ");
}

/** Whether Submit may be pressed: the server's word, no doubt, and no part still on its way. */
export const submittable = (r: Pick<Reading, "can_submit" | "doubts" | "state" | "scores">, partsWaiting: number) =>
  r.state === "draft" && r.can_submit && r.doubts.length === 0 && r.scores > 0 && partsWaiting === 0;

/** A score typed for a row: a number from 0 to the most, in halves or
 * tenths; an error in words otherwise. */
export function typedScore(text: string, max: number): { value: number } | { error: string } {
  const t = text.trim().replace(",", ".");
  if (t === "") return { error: "Type a score, or mark the student absent." };
  const v = Number(t);
  if (!Number.isFinite(v)) return { error: "Type the score as a number, such as 7 or 7.5." };
  if (v < 0) return { error: "A score cannot be below 0." };
  if (v > max) return { error: `This one is out of ${max}: type ${max} or less.` };
  return { value: v };
}

// --- a subject's "Scores in" ---

export interface ScoresIn {
  assessment: string;
  max: number;
  /** Students with a score for it, of the class. */
  n: number;
  of: number;
  from: "sheet" | "voice" | "edit" | null;
  at: string | null;
  /** The viewer's own draft reading of it. */
  draft: string | null;
}

/** The upload an assessment's scores came from last: a reading of that
 * assessment, or a sheet (or a change) with the subject in it. */
function lastUploadFor(uploads: SheetUpload[], subject: string, assessment: string): SheetUpload | undefined {
  let best: SheetUpload | undefined;
  for (const u of uploads) {
    if (u.kind === "correction") continue;
    const voice = u.kind === "voice";
    const has = u.subject === subject || u.subjects.includes(subject);
    if (!has) continue;
    if (voice && !u.file_name.startsWith(`${assessment},`)) continue;
    if (u.kind === "edit") continue;
    if (!best || u.at > best.at) best = u;
  }
  return best;
}

/** Each assessment of a subject: how many scores are in, and where from. */
export function scoresIn(c: ClassResult, subjectID: string): ScoresIn[] {
  const sub = c.subjects.find((s) => s.subject_id === subjectID);
  // The server's own count, where it gives one.
  if (sub?.assessments)
    return sub.assessments.map((a) => ({
      assessment: a.name,
      max: a.max,
      n: a.in,
      of: a.of,
      from: a.in === 0 || !a.from ? null : a.from === "voice" ? "voice" : a.from === "edit" ? "edit" : "sheet",
      at: a.at,
      draft: a.reading_id,
    }));
  return c.results.assessments.map((a, i) => {
    let n = 0;
    for (const st of c.results.students) {
      const x = st.subjects.find((y) => y.subject_id === subjectID);
      if (!x) continue;
      if (x.scores[i] != null || (x.missed_exam && i === c.results.assessments.length - 1)) n++;
    }
    const u = n > 0 && sub ? lastUploadFor(c.uploads, sub.name, a.name) : undefined;
    return { assessment: a.name, max: a.max, n, of: c.students, from: n === 0 ? null : u?.kind === "voice" ? "voice" : "sheet", at: u?.at ?? null, draft: null };
  });
}

/** "4 of 4 · from a sheet, 1 Dec", "none yet". when formats the time. */
export function scoresInLine(s: ScoresIn, when: (at: string) => string): string {
  if (s.n === 0) return "none yet";
  const from = s.from === "voice" ? "read aloud" : s.from === "edit" ? "changed by hand" : "from a sheet";
  return `${s.n} of ${s.of} · ${s.at ? `${from}, ${when(s.at)}` : from}`;
}

/** The assessment Read aloud offers first: the first with none yet. */
export const firstToRead = (xs: ScoresIn[]) => xs.find((x) => x.n === 0)?.assessment ?? xs[0]?.assessment ?? "";

/** The quiet line after Submit: "CA2 in: 4 scores, read aloud". */
export const submittedLine = (r: Pick<Reading, "assessment" | "scores">) => `${r.assessment} in: ${count(r.scores, "score")}, read aloud`;

/** An upload's line for a reading: "Mr Okon · today 10:44 · 0:38". */
export function voiceUploadLine(u: Pick<SheetUpload, "by" | "at" | "seconds">, when: (at: string) => string): string {
  const s = Math.max(0, Math.round(u.seconds ?? 0));
  return [u.by, when(u.at), `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`].filter(Boolean).join(" · ");
}

// --- a draft to come back to ---

const draftKey = (term: string, cls: string, subject: string) => `taskiem-reading:${term}:${cls}:${subject}`;

/** The draft reading this browser last had open for a subject (per viewer only). */
export function rememberedDraft(term: string, cls: string, subject: string): { id: string; assessment: string } | null {
  try {
    const v = JSON.parse(localStorage.getItem(draftKey(term, cls, subject)) ?? "null") as { id?: unknown; assessment?: unknown } | null;
    return v && typeof v.id === "string" && typeof v.assessment === "string" ? { id: v.id, assessment: v.assessment } : null;
  } catch {
    return null;
  }
}

export function rememberDraft(r: Pick<Reading, "id" | "term_id" | "class_id" | "subject_id" | "assessment" | "state">) {
  try {
    const k = draftKey(r.term_id, r.class_id, r.subject_id);
    if (r.state === "draft") localStorage.setItem(k, JSON.stringify({ id: r.id, assessment: r.assessment }));
    else localStorage.removeItem(k);
  } catch {
    // Kept for this page only.
  }
}

export function forgetDraft(term: string, cls: string, subject: string) {
  try {
    localStorage.removeItem(draftKey(term, cls, subject));
  } catch {
    // Nothing kept.
  }
}
