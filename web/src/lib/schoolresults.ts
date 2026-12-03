// School results, step R1 (docs/spec/school-results.md 4, 11): the shapes
// the set-up answers, and the checks the set-up page makes before saving,
// the same as the server's so a school sees the problem as it types.

export interface ResultsAssessment {
  name: string;
  max: number;
}

export interface ResultsBand {
  from: number;
  to: number;
  grade: string;
  word: string;
}

export type Ties = "skip" | "dense";
export type MissedExam = "absent" | "zero";

export interface ResultsSetup {
  assessments: ResultsAssessment[];
  scale: ResultsBand[];
  pass_mark: number;
  ratings: string[];
  show_positions: boolean;
  ties: Ties;
  missed_exam: MissedExam;
  withhold: boolean;
  saved?: boolean;
  updated_at?: string | null;
}

export interface SchoolSubject {
  id: string;
  name: string;
  short_name: string;
  classes: number;
}

export interface SchoolTeacher {
  user_id: string;
  name: string;
}

export interface ClassSubject {
  subject_id: string;
  name: string;
  short_name: string;
  teacher: SchoolTeacher | null;
}

export interface ClassSubjects {
  class_id: string;
  class: string;
  session_id: string;
  session: string;
  class_teacher: SchoolTeacher | null;
  subjects: ClassSubject[];
}

/** The set-up as the page edits it: numbers as typed, ratings one per line. */
export interface SetupForm {
  assessments: { name: string; max: string }[];
  scale: { from: string; to: string; grade: string; word: string }[];
  pass_mark: string;
  ratings: string;
  show_positions: boolean;
  ties: Ties;
  missed_exam: MissedExam;
  withhold: boolean;
}

export function setupForm(x: ResultsSetup): SetupForm {
  return {
    assessments: x.assessments.map((a) => ({ name: a.name, max: String(a.max) })),
    scale: x.scale.map((b) => ({ from: String(b.from), to: String(b.to), grade: b.grade, word: b.word })),
    pass_mark: String(x.pass_mark),
    ratings: x.ratings.join("\n"),
    show_positions: x.show_positions,
    ties: x.ties,
    missed_exam: x.missed_exam,
    withhold: x.withhold,
  };
}

const whole = (s: string): number | null => (/^\s*\d{1,3}\s*$/.test(s) ? Number(s) : null);

/** The ratings typed one per line: trimmed, blanks left out. */
export function ratingsOf(text: string): string[] {
  return text
    .split("\n")
    .map((r) => r.trim())
    .filter((r) => r !== "");
}

/** What the assessments add up to (whole numbers only; others count as 0). */
export function assessmentsTotal(f: SetupForm): number {
  return f.assessments.reduce((n, a) => n + (whole(a.max) ?? 0), 0);
}

/** The first thing wrong with the set-up, in plain words, or "" when it may be saved. */
export function setupProblem(f: SetupForm): string {
  if (f.assessments.length === 0) return "Add at least one assessment, such as Exam.";
  if (f.assessments.length > 6) return "A school may have up to 6 assessments.";
  const seen = new Set<string>();
  for (const [i, a] of f.assessments.entries()) {
    const name = a.name.trim();
    if (!name) return `Give assessment ${i + 1} a name, such as CA1 or Exam.`;
    if (seen.has(name.toLowerCase())) return `Two assessments are called ${name}.`;
    seen.add(name.toLowerCase());
    const max = whole(a.max);
    if (max === null || max < 1) return `Give ${name} its most marks, a whole number such as 10.`;
  }
  const total = assessmentsTotal(f);
  if (total !== 100) return `The assessments add up to ${total}: they must add up to 100.`;
  if (f.scale.length === 0) return "Add the grades, from the highest down.";
  if (f.scale.length > 12) return "A scale may have up to 12 grades.";
  let top = 100;
  const grades = new Set<string>();
  for (const b of f.scale) {
    const grade = b.grade.trim();
    if (!grade) return "Give every band a grade, such as A.";
    if (grades.has(grade.toLowerCase())) return `Two bands are graded ${grade}.`;
    grades.add(grade.toLowerCase());
    const from = whole(b.from);
    const to = whole(b.to);
    if (from === null || to === null || from > to || to > 100) return `Grade ${grade} needs marks from a lower to a higher number, 0 to 100.`;
    if (to > top) return `Grade ${grade} overlaps the grade above it.`;
    if (to < top) return `Totals ${to + 1} to ${top} have no grade.`;
    top = from - 1;
  }
  if (top >= 0) return `Totals 0 to ${top} have no grade.`;
  const pass = whole(f.pass_mark);
  if (pass === null || pass > 100) return "The pass mark is a whole number from 0 to 100.";
  const ratings = ratingsOf(f.ratings);
  if (ratings.length > 12) return "A school may rate up to 12 things.";
  if (new Set(ratings.map((r) => r.toLowerCase())).size !== ratings.length) return "A rating is listed twice.";
  return "";
}

/** The set-up to send, from a form with no problem. */
export function setupRequest(f: SetupForm): Omit<ResultsSetup, "saved" | "updated_at"> {
  return {
    assessments: f.assessments.map((a) => ({ name: a.name.trim(), max: Number(a.max) })),
    scale: f.scale.map((b) => ({ from: Number(b.from), to: Number(b.to), grade: b.grade.trim(), word: b.word.trim() })),
    pass_mark: Number(f.pass_mark),
    ratings: ratingsOf(f.ratings),
    show_positions: f.show_positions,
    ties: f.ties,
    missed_exam: f.missed_exam,
    withhold: f.withhold,
  };
}

/** A role the first save added, as Members names it. */
const ROLE_WORDS: Record<string, string> = { exam_officer: "Exam officer", head_teacher: "Head teacher", teacher: "Teacher" };

export function rolesAddedLine(roles: string[]): string {
  if (roles.length === 0) return "";
  const names = roles.map((r) => ROLE_WORDS[r] ?? r);
  const list = names.length === 1 ? names[0] : `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
  return `${list} ${names.length === 1 ? "is now a role" : "are now roles"} you can give people under Members.`;
}

/** How ties show, as the page offers them. */
export const TIES: { value: Ties; label: string }[] = [
  { value: "skip", label: "1st, 2nd, 2nd, 4th" },
  { value: "dense", label: "1st, 2nd, 2nd, 3rd" },
];

export const MISSED_EXAM: { value: MissedExam; label: string }[] = [
  { value: "absent", label: "Marked absent, left out of the average" },
  { value: "zero", label: "Counted as zero" },
];

/** A class's subjects line on its row: "8 subjects · class teacher Mrs Bello". */
export function classSubjectsLine(x: ClassSubjects): string {
  const n = x.subjects.length === 1 ? "1 subject" : `${x.subjects.length} subjects`;
  return x.class_teacher ? `${n} · class teacher ${x.class_teacher.name}` : n;
}

// --- score sheets, step R2 (docs/spec/school-results.md 5, 12) ---

export interface ResultTerm {
  id: string;
  name: string;
  session_id: string;
  session: string;
  current: boolean;
}

export type ClassState = "not_started" | "collecting" | "ready";

export interface ResultsClassRow {
  class_id: string;
  class: string;
  students: number;
  subjects: number;
  in: number;
  waiting: string[];
  state: ClassState;
}

export interface ResultsTerm {
  term: ResultTerm;
  terms: ResultTerm[];
  classes: ResultsClassRow[];
}

export interface SubjectChange {
  subject: string;
  changed: number;
  new: boolean;
}

export interface SubjectSheet {
  subject_id: string;
  name: string;
  teacher: SchoolTeacher | null;
  in: boolean;
  by?: string;
  at?: string;
  in_class_sheet: boolean;
  may_upload: boolean;
}

export interface SheetUpload {
  id: string;
  subject: string | null;
  subjects: string[];
  file_name: string;
  by: string;
  at: string;
  students: number;
  changes: SubjectChange[];
}

export interface SubjectScore {
  subject_id: string;
  name: string;
  /** By assessment; null is blank (ABS on the exam). */
  scores: (number | null)[];
  total: number;
  grade: string;
  word: string;
  passed: boolean;
  missed_exam: boolean;
  /** False when a missed exam leaves the subject out of the average. */
  counted: boolean;
  position?: number;
}

export interface StudentResult {
  student_id: string;
  name: string;
  admission_number: string;
  subjects: SubjectScore[];
  taken: number;
  counted: number;
  passed: number;
  total: number;
  average: number | null;
  position?: number;
  tied?: boolean;
  grades: { grade: string; n: number }[];
  missed_exam: string[];
}

export interface SubjectSummary {
  subject_id: string;
  name: string;
  students: number;
  average: number | null;
  highest: number | null;
  lowest: number | null;
  passed: number;
}

export interface ClassScores {
  assessments: ResultsAssessment[];
  pass_mark: number;
  positions: boolean;
  average: number | null;
  ranked: number;
  passed_all: number;
  missed_exam: number;
  students: StudentResult[];
  subjects: SubjectSummary[];
}

export interface StudentTerm {
  term: ResultTerm;
  class_id: string;
  class: string;
  result: StudentResult;
  of: number;
  assessments: ResultsAssessment[];
  scale: ResultsBand[];
  pass_mark: number;
  positions: boolean;
  missed_exam_counts: MissedExam;
  record: { days_present: number | null; days_open: number | null; comment: string; class_teacher: string; ratings: { name: string; value: number }[] };
  /** The school's ratings, in order. */
  traits: string[];
  /** Whether the viewer may type the record (the class teacher, and those who set results up). */
  may_edit: boolean;
  done: boolean;
  prev: { id: string; name: string } | null;
  next: { id: string; name: string } | null;
  session: {
    terms: string[];
    averages: (number | null)[];
    subjects: { subject_id: string; name: string; totals: (number | null)[]; missed_exam: boolean[]; average: number | null }[];
    average: number | null;
    position?: number;
    of: number;
  } | null;
}

export interface ClassResult {
  term: ResultTerm;
  class_id: string;
  class: string;
  students: number;
  state: ClassState;
  in: number;
  subjects: SubjectSheet[];
  uploads: SheetUpload[];
  may_upload_class: boolean;
  /** class: the whole class; subjects: a subject teacher's own subjects only. */
  view: "class" | "subjects";
  results: ClassScores;
  /** How much of the comments, attendance and ratings are in (null for a subject teacher). */
  records: RecordCounts | null;
  may_edit_records: boolean;
}

export interface SheetProblem {
  row: string;
  column: string;
  why: string;
  add_subject?: string;
}

export interface SheetPlan {
  hash: string;
  file_name: string;
  class: string;
  term: string;
  subject: string | null;
  students: number;
  subjects: string[];
  changes: SubjectChange[];
  absent: { subject: string; students: number }[];
  read: { heading: string; as: string }[];
  ignored: string[];
  extras: string[];
  saved: boolean;
}

/** A term as the picker names it: "First term 2026/2027". */
export const termLabel = (t: ResultTerm) => `${t.name} ${t.session}`;

/** A class's state in words, and the badge tone it shows in. */
export const STATE_WORDS: Record<ClassState, { label: string; tone: "muted" | "warn" | "ok" }> = {
  not_started: { label: "Not started", tone: "muted" },
  collecting: { label: "Collecting", tone: "warn" },
  ready: { label: "Ready to check", tone: "ok" },
};

const count = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`;

/** "Mathematics, English and 3 more": a few names, then how many more. */
export function namesLine(names: string[], show = 2): string {
  if (names.length <= show + 1) {
    return names.length <= 1 ? (names[0] ?? "") : `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
  }
  return `${names.slice(0, show).join(", ")} and ${names.length - show} more`;
}

/** A class row's line: "32 students · 6 of 9 subjects in · Mathematics and Civic waiting". */
export function classLine(c: ResultsClassRow): string {
  const parts = [count(c.students, "student")];
  if (c.subjects === 0) parts.push("no subjects yet");
  else parts.push(`${c.in} of ${count(c.subjects, "subject")} in`);
  if (c.in > 0 && c.waiting.length > 0) parts.push(`${namesLine(c.waiting)} waiting`);
  return parts.join(" · ");
}

/** What a changes list says: "Mathematics: 2 scores changed", "English: new". */
export function changeLine(c: SubjectChange): string {
  if (c.new) return `${c.subject}: new`;
  if (c.changed === 0) return `${c.subject}: no changes`;
  return `${c.subject}: ${count(c.changed, "score")} changed`;
}

/** An upload's title: "Mathematics", or "Class sheet · Mathematics and English". */
export function uploadTitle(u: SheetUpload): string {
  return u.subject ?? `Class sheet · ${namesLine(u.subjects)}`;
}

/** What an upload changed: "first upload", "12 scores changed", "no changes". */
export function uploadChanges(changes: SubjectChange[]): string {
  if (changes.length > 0 && changes.every((c) => c.new)) return "first upload";
  const n = changes.reduce((t, c) => t + c.changed, 0);
  return n === 0 ? "no changes" : `${count(n, "score")} changed`;
}

/** A plan's changes line: "Mathematics: 12 scores changed · the others new". */
export function planChanges(changes: SubjectChange[]): string {
  const old = changes.filter((c) => !c.new);
  if (old.length === 0) return changes.length === 1 ? "New: nothing was in before" : "All new: nothing was in before";
  const lines = old.map(changeLine);
  if (old.length < changes.length) lines.push(old.length === changes.length - 1 && changes.length === 2 ? "the other new" : "the others new");
  return lines.join(" · ");
}

/** A plan's absent line: "2 students have a blank Mathematics score: marked absent". */
export function absentLine(a: { subject: string; students: number }): string {
  return `${count(a.students, "student")} ${a.students === 1 ? "has" : "have"} a blank ${a.subject} score: marked absent, not zero`;
}

/** The heading of the problems a sheet came back with. */
export function problemsTitle(total: number): string {
  return `Nothing was saved: ${count(total, "thing")} to fix`;
}

/** A template's file name, as the server names it. */
export function templateName(cls: string, subject: string | null, term: ResultTerm, format: "xlsx" | "csv"): string {
  const what = subject ? `${cls} ${subject}` : cls;
  const slug = `${what} ${termLabel(term)}`
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
  return `${slug}.${format}`;
}

/** A file's bytes as base64, from a data: address. */
export function base64Of(dataURL: string): string {
  const at = dataURL.indexOf(",");
  return at < 0 ? "" : dataURL.slice(at + 1);
}

// --- worked-out results, step R3 (docs/spec/school-results.md 6) ---

/** 1st, 2nd, 3rd, 11th, 22nd. */
export function ordinal(n: number): string {
  const t = n % 100;
  const suf = t >= 11 && t <= 13 ? "th" : (["th", "st", "nd", "rd"][n % 10] ?? "th");
  return `${n}${suf}`;
}

/** A score or total as it is: 78, 69.5, 63.75. */
export const num = (n: number) => String(Math.round(n * 100) / 100);

/** An average to one decimal place: "72.4%". */
export const pct = (n: number) => `${n.toFixed(1)}%`;

/** A student's grades: "A 4 · B 2". */
export const gradesWords = (st: StudentResult) => st.grades.map((g) => `${g.grade} ${g.n}`).join(" · ");

/** A student's row line: "6 subjects · A 4 · B 2 · all passed", "5 subjects · missed the Basic Science exam · 4 passed". */
export function studentLine(st: StudentResult): string {
  if (st.taken === 0) return "No scores yet";
  const parts = [count(st.counted, "subject")];
  if (st.missed_exam.length > 0) parts.push(`missed the ${namesLine(st.missed_exam)} exam`);
  else if (st.grades.length > 0) parts.push(gradesWords(st));
  parts.push(st.counted > 0 && st.passed === st.counted ? "all passed" : `${st.passed} passed`);
  return parts.join(" · ");
}

/** A student's position: "2nd of 32", "2nd of 32 (tied)". */
export function positionWords(st: StudentResult, of: number, tied = true): string {
  if (!st.position) return "";
  return `${ordinal(st.position)} of ${of}${tied && st.tied ? " (tied)" : ""}`;
}

/** The scores of one subject, short: "CA1 8 · CA2 9 · CA3 10 · Exam 51", ABS for a blank exam. */
export function scoresLine(x: SubjectScore, assessments: ResultsAssessment[]): string {
  const last = assessments.length - 1;
  return assessments.map((a, i) => `${a.name} ${x.scores[i] == null ? (i === last ? "ABS" : "–") : num(x.scores[i] as number)}`).join(" · ");
}

/** The subject a student did best in: "English Language, 86". */
export function bestSubject(st: StudentResult): string {
  let best: SubjectScore | undefined;
  for (const x of st.subjects) if (x.counted && (!best || x.total > best.total)) best = x;
  return best ? `${best.name}, ${num(best.total)}` : "";
}

/** A student's hero line: "6 subjects · all passed · 414 of 600". */
export function studentSub(st: StudentResult): string {
  if (st.counted === 0) return st.taken === 0 ? "No scores yet" : `Missed the ${namesLine(st.missed_exam)} exam`;
  const parts = [count(st.counted, "subject"), st.passed === st.counted ? "all passed" : `${st.passed} of ${st.counted} passed`, `${num(st.total)} of ${st.counted * 100}`];
  return parts.join(" · ");
}

/** The grading scale in a line: "A 70–100 · B 60–69 …". */
export const scaleLine = (scale: ResultsBand[]) => scale.map((b) => `${b.grade} ${b.from}–${b.to}`).join(" · ");

// --- comments, attendance and ratings (R4) ---

export interface RecordCounts {
  students: number;
  days: number;
  comments: number;
  ratings: number;
  done: number;
  traits: number;
}

export interface StudentRecord {
  student_id: string;
  name: string;
  admission_number: string;
  average: number | null;
  position?: number;
  days_present: number | null;
  comment: string;
  ratings: Record<string, number>;
  done: boolean;
}

export interface ClassRecords {
  term: ResultTerm;
  class_id: string;
  class: string;
  class_teacher: string;
  traits: string[];
  days_open: number | null;
  filled: RecordCounts;
  students: StudentRecord[];
}

export interface SavedRecords {
  class_id: string;
  class: string;
  students: number;
  days_open: number | null;
  filled: RecordCounts;
}

export const MAX_COMMENT = 500;
export const RATING_WORDS = ["Poor", "Fair", "Good", "Very good", "Excellent"] as const;

/** "1 Poor · 2 Fair · 3 Good · 4 Very good · 5 Excellent". */
export function ratingScale(short = false): string {
  return RATING_WORDS.map((w, i) => `${i + 1} ${w}`)
    .filter((_, i) => !short || i % 2 === 0)
    .join(" · ");
}

/** "Days present: 32 of 32 · comments: 18 of 32 · ratings: 18 of 32". */
export function filledLine(n: RecordCounts): string {
  const parts = [`Days present: ${n.days} of ${n.students}`, `comments: ${n.comments} of ${n.students}`];
  if (n.traits > 0) parts.push(`ratings: ${n.ratings} of ${n.students}`);
  return parts.join(" · ");
}

/** A record as typed on the page: days present as typed, the comment, the ratings. */
export interface RecordDraft {
  days: string;
  comment: string;
  ratings: Record<string, number>;
}

export function draftOf(r: { days_present: number | null; comment: string; ratings: Record<string, number> }): RecordDraft {
  return { days: r.days_present == null ? "" : String(r.days_present), comment: r.comment, ratings: { ...r.ratings } };
}

export function sameDraft(a: RecordDraft, b: RecordDraft): boolean {
  const ka = Object.keys(a.ratings).filter((k) => a.ratings[k]);
  const kb = Object.keys(b.ratings).filter((k) => b.ratings[k]);
  return a.days.trim() === b.days.trim() && a.comment.trim() === b.comment.trim() && ka.length === kb.length && ka.every((k) => a.ratings[k] === b.ratings[k]);
}

/** Whether a draft has everything: days present, a comment and every trait rated. */
export function draftDone(d: RecordDraft, traits: string[]): boolean {
  return d.days.trim() !== "" && d.comment.trim() !== "" && traits.every((t) => !!d.ratings[t]);
}

/** Days present as typed: a whole number, or null when blank; undefined when not one. */
export function daysOf(s: string): number | null | undefined {
  const t = s.trim();
  if (t === "") return null;
  return /^\d{1,3}$/.test(t) ? Number(t) : undefined;
}

/** What is wrong with days present as typed, or "". */
export function daysProblem(s: string, open: number | null): string {
  const n = daysOf(s);
  if (n === undefined) return "Type a whole number of days";
  if (n != null && open != null && n > open) return `Only ${open} days open`;
  return "";
}

/** A draft as the API takes it. */
export function editOf(id: string, d: RecordDraft) {
  const ratings: Record<string, number> = {};
  for (const [k, v] of Object.entries(d.ratings)) if (v) ratings[k] = v;
  return { student_id: id, days_present: daysOf(d.days) ?? null, comment: d.comment.trim(), ratings };
}

/** "Save 3 changes". */
export function saveWords(n: number): string {
  return n === 0 ? "Save" : `Save ${n} change${n === 1 ? "" : "s"}`;
}

/** "missed 15 days", when a student missed many (a fifth or more of the days open). */
export function missedWords(days: number | null | undefined, open: number | null): string {
  if (days == null || open == null || open <= 0) return "";
  const missed = open - days;
  return missed > 0 && missed * 5 >= open ? `missed ${missed} day${missed === 1 ? "" : "s"}` : "";
}
