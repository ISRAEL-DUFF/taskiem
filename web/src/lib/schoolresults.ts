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
  /** The head's comment by average (R5); left out keeps the school's. */
  comment_templates?: CommentTemplate[];
  saved?: boolean;
  updated_at?: string | null;
}

export interface SchoolSubject {
  id: string;
  name: string;
  short_name: string;
  classes: number;
}

/** One thing the current term is scored with that the set-up now says otherwise. */
export interface SetupDiffers {
  what: string;
  term: string;
  now: string;
  /** Stays so for the term whatever is chosen (assessments with scores in). */
  keeps: boolean;
}

/** The current term's own set-up, kept since its first scores came in. */
export interface SetupInUse {
  term_id: string;
  term: string;
  differs: SetupDiffers[];
  /** The set-up as it is now may be used for this term too; why not, when it may not. */
  may_use: boolean;
  why: string;
}

/** The last session's subjects and teachers, which classes with none may start from. */
export interface LastSession {
  session: string;
  from: string;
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
  /** The head's comment templates (R5). */
  templates: TemplateRow[];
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
    templates: (x.comment_templates ?? []).map((t) => ({ from: String(t.from), to: String(t.to), text: t.text })),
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

/** The assessments with a new one, before the last: the last is the exam. */
export function addAssessment(xs: SetupForm["assessments"]): SetupForm["assessments"] {
  return [...xs.slice(0, -1), { name: "", max: "" }, ...xs.slice(-1)];
}

/** Row i before the one above it: the last row is the exam, so the order counts. */
export function moveUp<T>(xs: T[], i: number): T[] {
  const [a, b] = [xs[i - 1], xs[i]];
  return a === undefined || b === undefined ? xs : [...xs.slice(0, i - 1), b, a, ...xs.slice(i + 1)];
}

/** Which assessment is the exam, and what a blank score means. */
export function examWords(f: Pick<SetupForm, "assessments" | "missed_exam">): string {
  const exam = f.assessments[f.assessments.length - 1]?.name.trim();
  const last = exam ? `The last one, ${exam}, is the exam` : "The last one is the exam";
  const blank = f.missed_exam === "zero" ? "a student with it blank missed it, and it counts as 0" : "a student with it blank is absent, and the subject is left out of their average";
  return `${last}: ${blank}.${f.assessments.length > 1 ? " Any other score left blank counts as 0." : ""}`;
}

/** What this term is scored with, once its first scores are in. */
export function thisTermWords(x: SetupInUse): string {
  if (x.differs.length === 0)
    return `Scores are in for ${x.term}, so it keeps this set-up. If you change assessments, grades, the pass mark, positions, missed exams or ratings, the change counts from the next term, unless you then choose it for this term too.`;
  return `Scores were in for ${x.term} before the set-up changed, so this term still uses what is below. The set-up on this page counts from the next term.`;
}

/** The question before the new set-up is used for this term too. */
export function termChoiceWords(x: SetupInUse): string {
  const changes = x.differs.filter((d) => !d.keeps).map((d) => `${d.what}: ${d.term}, becomes ${d.now}.`);
  const kept = x.differs.filter((d) => d.keeps).map((d) => `${d.what} stay as they are, as scores are in for them.`);
  return [...changes, ...kept, "Every class's totals, grades and positions for the term are worked out again. No family is told."].join(" ");
}

/** The question before a new session's classes start from the last one's. */
export function fromLastWords(x: LastSession): string {
  return `${x.classes === 1 ? "1 class with" : `${x.classes} classes with`} no subjects yet for ${x.session} ${x.classes === 1 ? "takes" : "take"} the subjects, teachers and class teacher ${x.classes === 1 ? "it" : "they"} had in ${x.from}. Each teacher is told in the app. You can change any class after.`;
}

/** The first thing wrong with the set-up, in plain words, or "" when it may be saved. */
export function setupProblem(f: SetupForm): string {
  if (f.assessments.length === 0) return "Add at least one assessment, such as Exam.";
  if (f.assessments.length > 6) return "A school may have up to 6 assessments.";
  const seen = new Set<string>();
  for (const [i, a] of f.assessments.entries()) {
    const name = a.name.trim();
    if (!name) return `Give assessment ${i + 1} a name, such as CA1 or Exam.`;
    if (name.length > 20) return `${name} is too long: an assessment's name can be up to 20 letters.`;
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
  return templatesProblem(f.templates);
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
    comment_templates: f.templates.map((t) => ({ from: Number(t.from), to: Number(t.to), text: t.text.trim() })),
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

export type ClassState = "not_started" | "collecting" | "ready" | "approved" | "published";

export interface ResultsClassRow {
  class_id: string;
  class: string;
  students: number;
  subjects: number;
  in: number;
  waiting: string[];
  state: ClassState;
  approval: ClassApproval | null;
  /** Corrections waiting for a decision. */
  corrections: number;
}

export interface ResultsTerm {
  term: ResultTerm;
  terms: ResultTerm[];
  classes: ResultsClassRow[];
  /** Classes approved and not yet published. */
  approved: number;
  may_publish: boolean;
  /** Families messaged when every approved class is published. */
  publish_families: number;
}

/** Whether a class is under a tab of the results list, as on the phone: an
 * approved class still waits to be published, and a published one with a
 * correction waiting is to check too. */
export function inResultsTab(c: ResultsClassRow, tab: "to_check" | "collecting" | "done"): boolean {
  switch (tab) {
    case "to_check":
      return c.state === "ready" || c.state === "approved" || (c.state === "published" && c.corrections > 0);
    case "collecting":
      return c.state === "collecting" || c.state === "not_started";
    default:
      return c.state === "published";
  }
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
  /** Each assessment's scores in (voice.md §29): how many of the class,
   * where from, and the viewer's own draft reading of it. */
  assessments?: SubjectAssessment[];
}

export interface SubjectAssessment {
  name: string;
  max: number;
  in: number;
  of: number;
  from: "" | "sheet" | "voice" | "edit" | "correction";
  at: string | null;
  reading_id: string | null;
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
  /** sheet, edit (a score changed in Taskiem), correction, or voice
   * (an assessment read aloud, voice.md §29). */
  kind: "sheet" | "edit" | "correction" | "voice";
  /** A reading's own: the reading, and how long it was. */
  reading_id?: string;
  seconds?: number;
  /** A reading's recording may be played by this viewer (its reader,
   * or one who manages or approves results): Play only when true. */
  playable?: boolean;
  /** Undo may still be done here: the sheets are open, nothing changed
   * since, and this viewer may change it. */
  can_undo?: boolean;
  /** A correction's reason. */
  note: string;
  /** An edit's or a score correction's student. */
  student: string;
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
  /** False when a missed exam leaves the subject out of the average, or it is waiting. */
  counted: boolean;
  /** The exam's scores are still to come in for the class: no grade yet. */
  exam_waiting: boolean;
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
  record: {
    days_present: number | null;
    days_open: number | null;
    comment: string;
    class_teacher: string;
    ratings: { name: string; value: number }[];
    head_comment: string;
    head_template: string;
  };
  state: ClassState;
  /** The subjects whose scores the viewer may change, before approving. */
  score_subjects: string[];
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
    /** Earlier terms not approved yet, left out until they are. */
    waiting: string[];
    position?: number;
    tied?: boolean;
    of: number;
  } | null;
  /** The student's report cards for the term, newest first. */
  cards?: ReportCardRow[];
  /** What the student's family was told of the published term (R7). */
  family?: FamilyNotice | null;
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
  approval: ClassApproval | null;
  may_approve: boolean;
  /** Why the second-person rule stops the viewer approving, or "". */
  approve_blocked: string;
  may_publish: boolean;
  corrections: Correction[];
  may_correct: boolean;
  /** Whether the viewer types the head's comments. */
  may_head: boolean;
  /** The class's report cards once published (null before, or for a subject teacher). */
  cards?: ClassCards | null;
  /** What a published class's families were told (R7). */
  families?: ClassFamilies | null;
  /** What publishing an approved class would tell families (R7). */
  families_plan?: FamiliesPlan | null;
  /** The class's session at its last term (R8); null at any other. */
  session?: ClassSession | null;
}

/** One student's line in a class's session (R8). */
export interface SessionStudent {
  student_id: string;
  name: string;
  /** Each term's average; null for a term with none. */
  averages: (number | null)[];
  average: number | null;
  position?: number;
  tied?: boolean;
}

/** A class's session at its last term (R8). */
export interface ClassSession {
  terms: string[];
  average: number | null;
  ranked: number;
  students: SessionStudent[];
  subjects: { subject_id: string; average: number | null }[];
  /** Earlier terms with scores in that are not approved yet: left out until they are. */
  waiting: string[];
}

/** What a session leaves out until it is approved, or "": "First term is not approved yet, …". */
export function sessionWaitingWords(terms: string[], cls = ""): string {
  if (terms.length === 0) return "";
  const one = terms.length === 1;
  return `${namesLine(terms)} ${one ? "is" : "are"} not approved yet${cls ? ` for all of ${cls}` : ""}. ${one ? "Its" : "Their"} scores are left out of the session's averages and places, and off report cards, until ${one ? "it is" : "they are"}.`;
}

/** A term's short name: "First term" → "First". */
export const termShort = (t: string) => t.split(/\s+/)[0] || t;

/**
 * A student's session line: each term's average they have, and when they
 * joined after the first term, which term: "Second 64.1 · Third 67.9 ·
 * joined in Second term".
 */
export function sessionLine(s: SessionStudent, terms: string[]): string {
  const parts: string[] = [];
  s.averages.forEach((a, i) => {
    if (a != null) parts.push(`${termShort(terms[i] ?? "")} ${a.toFixed(1)}`);
  });
  const first = s.averages.findIndex((a) => a != null);
  if (first > 0) parts.push(`joined in ${terms[first]}`);
  return parts.join(" · ");
}

/** Where a student stands in the session, for the term's list: "2nd in the session". */
export function sessionPlace(session: ClassSession | null | undefined, student: string): string {
  const x = session?.students.find((s) => s.student_id === student);
  return x?.position ? `${ordinal(x.position)}${x.tied ? " (tied)" : ""} in the session` : "";
}

/** The top of a class's session, ranked. */
export function sessionTop(session: ClassSession): SessionStudent | undefined {
  return session.students.find((s) => s.position === 1) ?? undefined;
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
  /** Students with a blank exam, by subject. */
  absent: { subject: string; students: number }[];
  /** Students with another score blank, which counts as 0. */
  blank: { subject: string; students: number }[];
  /** Subjects whose whole exam column is blank: the exam is not on the sheet. */
  exam_blank: string[];
  missed_exam_counts: MissedExam;
  /** What a class sheet changes in the days, comments and ratings saved. */
  records: { what: string; added: number; replaced: number }[];
  read: { heading: string; as: string }[];
  ignored: string[];
  extras: string[];
  saved: boolean;
}

/** A term as the picker names it: "First term 2026/2027". */
export const termLabel = (t: ResultTerm) => `${t.name} ${t.session}`;

/** A class's state in words, and the badge tone it shows in. */
export const STATE_WORDS: Record<ClassState, { label: string; tone: "muted" | "warn" | "ok" | "info" }> = {
  not_started: { label: "Not started", tone: "muted" },
  collecting: { label: "Collecting", tone: "warn" },
  ready: { label: "Ready to check", tone: "ok" },
  approved: { label: "Approved", tone: "info" },
  published: { label: "Published", tone: "muted" },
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
export function classLine(c: ResultsClassRow, today = new Date()): string {
  const parts = [count(c.students, "student")];
  const a = c.approval;
  if (c.state === "published" && a?.published_at) {
    parts.push(`published ${dayLabel(a.published_at, today)}`);
    if (c.corrections > 0) parts.push(`${count(c.corrections, "correction")} waiting`);
    return parts.join(" · ");
  }
  if (c.state === "approved" && a?.approved_at) {
    parts.push(`approved by ${a.approved_by}, ${dayLabel(a.approved_at, today)}`);
    return parts.join(" · ");
  }
  if (c.subjects === 0) parts.push("no subjects yet");
  else parts.push(`${c.in} of ${count(c.subjects, "subject")} in`);
  if (c.in > 0 && c.waiting.length > 0) parts.push(`${namesLine(c.waiting)} waiting`);
  return parts.join(" · ");
}

/** What a subject still waiting has: "CA1 in", "CA1, CA2 5 of 7 in", or "" with nothing. */
export function partlyIn(s: Pick<SubjectSheet, "in" | "assessments">): string {
  if (s.in) return "";
  const has = (s.assessments ?? []).filter((a) => a.in > 0).map((a) => (a.in >= a.of ? a.name : `${a.name} ${a.in} of ${a.of}`));
  return has.length === 0 ? "" : `${has.join(", ")} in`;
}

/** What a changes list says: "Mathematics: 2 scores changed", "English: new". */
export function changeLine(c: SubjectChange): string {
  if (c.new) return `${c.subject}: new`;
  if (c.changed === 0) return `${c.subject}: no changes`;
  return `${c.subject}: ${count(c.changed, "score")} changed`;
}

/** An upload's title: "Mathematics", "Class sheet · Mathematics and English", "Bayo Ade · Mathematics changed". */
export function uploadTitle(u: SheetUpload): string {
  if (u.kind === "voice") return u.file_name;
  if (u.kind === "edit" && !u.student && u.note) return `${u.subject ?? ""} · ${u.note.charAt(0).toLowerCase()}${u.note.slice(1)}`;
  if (u.kind === "edit") return `${u.student || "A student"} · ${u.subject ?? ""} changed`;
  if (u.kind === "correction") return u.student ? `Correction · ${u.student} · ${u.subject ?? ""}` : `Correction · ${u.subject ?? "class sheet"}`;
  return u.subject ?? `Class sheet · ${namesLine(u.subjects)}`;
}

/** What an upload changed: "first upload", "12 scores changed · 1 new subject", "no changes". */
export function uploadChanges(changes: SubjectChange[]): string {
  if (changes.length > 0 && changes.every((c) => c.new)) return "first upload";
  const n = changes.reduce((t, c) => t + c.changed, 0);
  const fresh = changes.filter((c) => c.new).length;
  return [n > 0 ? `${count(n, "score")} changed` : "", fresh > 0 ? count(fresh, "new subject") : ""].filter(Boolean).join(" · ") || "no changes";
}

/** A plan's changes line: "Mathematics: 12 scores changed · the others new". */
export function planChanges(changes: SubjectChange[]): string {
  const old = changes.filter((c) => !c.new);
  if (old.length === 0) return changes.length === 1 ? "New: nothing was in before" : "All new: nothing was in before";
  const lines = old.map(changeLine);
  if (old.length < changes.length) lines.push(old.length === changes.length - 1 && changes.length === 2 ? "the other new" : "the others new");
  return lines.join(" · ");
}

/** A plan's absent line: "2 students have a blank Mathematics exam: absent, and Mathematics is left out of their average". */
export function absentLine(a: { subject: string; students: number }, counts: MissedExam): string {
  const who = `${count(a.students, "student")} ${a.students === 1 ? "has" : "have"} a blank ${a.subject} exam`;
  return counts === "zero" ? `${who}: absent, and it counts as 0` : `${who}: absent, and ${a.subject} is left out of their average`;
}

/** A plan's line of the other blanks: "1 student has a blank Mathematics score before the exam: it counts as 0". */
export function blankLine(a: { subject: string; students: number }): string {
  return `${count(a.students, "student")} ${a.students === 1 ? "has" : "have"} a blank ${a.subject} score before the exam: it counts as 0`;
}

/** A plan's line of subjects whose whole exam column is blank. */
export function examBlankLine(subjects: string[]): string {
  return `${subjects.join(", ")}: no exam scores on this sheet, so the exam is not changed. For a student who missed it, type ABS`;
}

/** What a class sheet does to the days, comments and ratings saved: "Days present: 3 added, 1 replaced". */
export function recordsLines(p: Pick<SheetPlan, "records" | "extras">): string[] {
  if (p.records.length === 0) return p.extras.length === 0 ? [] : ["Days, comments and ratings: no changes"];
  return p.records.map((r) => {
    const n = [r.added > 0 ? `${r.added} added` : "", r.replaced > 0 ? `${r.replaced} replaced` : ""].filter(Boolean).join(", ");
    return `${r.what.charAt(0).toUpperCase()}${r.what.slice(1)}: ${n}`;
  });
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
  const wait = st.subjects.filter((x) => x.exam_waiting).length;
  if (wait === st.taken) return `${count(wait, "subject")} waiting for the exam`;
  const parts = [count(st.counted, "subject")];
  if (wait > 0) parts.push(`${wait} waiting for the exam`);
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

/** The scores of one subject, short: "CA1 8 · CA2 9 · CA3 10 · Exam 51", ABS for a blank exam, "Exam not in yet" while it waits. */
export function scoresLine(x: SubjectScore, assessments: ResultsAssessment[]): string {
  const last = assessments.length - 1;
  return assessments.map((a, i) => `${a.name} ${x.scores[i] == null ? (i !== last ? "–" : x.exam_waiting ? "not in yet" : "ABS") : num(x.scores[i] as number)}`).join(" · ");
}

/** The subject a student did best in: "English Language, 86". */
export function bestSubject(st: StudentResult): string {
  let best: SubjectScore | undefined;
  for (const x of st.subjects) if (x.counted && (!best || x.total > best.total)) best = x;
  return best ? `${best.name}, ${num(best.total)}` : "";
}

/** A student's hero line: "6 subjects · all passed · 414 of 600". */
export function studentSub(st: StudentResult): string {
  const wait = st.subjects.filter((x) => x.exam_waiting).length;
  if (st.counted === 0) {
    if (st.missed_exam.length > 0) return `Missed the ${namesLine(st.missed_exam)} exam`;
    return st.taken === 0 ? "No scores yet" : `${count(wait, "subject")} waiting for the exam`;
  }
  const parts = [count(st.counted, "subject"), st.passed === st.counted ? "all passed" : `${st.passed} of ${st.counted} passed`, `${num(st.total)} of ${st.counted * 100}`];
  if (wait > 0) parts.push(`${wait} waiting for the exam`);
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
  /** With a head's comment (R5). */
  head: number;
  /** Of those, typed by the head; the rest came from the school's templates. */
  head_typed: number;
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
  head_comment: string;
  /** The school's template for the student's average. */
  head_template: string;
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
  /** The viewer types the class teacher's part; the head's comments. */
  may_edit: boolean;
  may_head: boolean;
  state: ClassState;
  templates: CommentTemplate[];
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

/** Why the comments, attendance and ratings can't be typed here. */
export function recordsLockedWords(x: Pick<ClassRecords, "class" | "state">): string {
  if (x.state === "approved") return `${x.class} is approved, so these are locked. To change them, one who approves results sends the class back.`;
  if (x.state === "published") return `${x.class} is published, so these are locked. To change one, ask for a correction on the class's page, with a corrected class sheet.`;
  return "Only the class teacher and those who set results up type these.";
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

// --- the head's comments, one student at a time (docs/spec/voice.md §31 item 5) ---

/** The student whose box opens first: the first with no comment typed, or none. */
export function firstToOpen(students: Pick<StudentRecord, "student_id">[], draft: Record<string, string>): string | null {
  return students.find((s) => (draft[s.student_id] ?? "").trim() === "")?.student_id ?? null;
}

/** The student after this one in the list shown, or null on the last. */
export function nextStudent<T extends Pick<StudentRecord, "student_id">>(shown: T[], id: string): T | null {
  const i = shown.findIndex((s) => s.student_id === id);
  return i >= 0 ? (shown[i + 1] ?? null) : null;
}

/** "Next: Chidinma", or "Done" on the last student. */
export function nextWords(next: Pick<StudentRecord, "name"> | null): string {
  return next ? `Next: ${next.name.trim().split(/\s+/)[0]}` : "Done";
}

/** A student's row: the comment typed, or where a blank one comes from (grey). */
export function headRowLine(s: Pick<StudentRecord, "head_template">, typed: string): { text: string; quiet: boolean } {
  const t = typed.trim();
  if (t) return { text: t, quiet: false };
  return { text: s.head_template ? "from the template when you approve" : "No comment yet", quiet: true };
}

/** "missed 15 days", when a student missed many (a fifth or more of the days open). */
export function missedWords(days: number | null | undefined, open: number | null): string {
  if (days == null || open == null || open <= 0) return "";
  const missed = open - days;
  return missed > 0 && missed * 5 >= open ? `missed ${missed} day${missed === 1 ? "" : "s"}` : "";
}

// --- checking, approving and publishing; corrections (R5) ---

export interface CommentTemplate {
  from: number;
  to: number;
  text: string;
}

export interface ClassApproval {
  state: "approved" | "published" | "sent_back";
  approved_by: string;
  approved_at: string | null;
  published_by: string;
  published_at: string | null;
  sent_back_by: string;
  sent_back_at: string | null;
  sent_back_reason: string;
}

export interface ResultChange {
  student_id: string;
  student: string;
  subject_id: string;
  subject: string;
  scores: { assessment: string; was: number | null; now: number | null }[];
  was_total: number | null;
  now_total: number | null;
  was_grade: string;
  now_grade: string;
  was_position: number;
  now_position: number;
  now_tied: boolean;
}

export interface RecordChange {
  student_id: string;
  student: string;
  what: string[];
}

export interface ChangeSummary {
  changes: ResultChange[];
  more: number;
  students: number;
  positions: number;
  /** What a class sheet changes in students' records (the first 50). */
  records: RecordChange[];
  record_students: number;
}

export interface Correction {
  id: string;
  kind: "score" | "sheet";
  class_id: string;
  student: string;
  subject: string;
  file_name: string;
  summary: ChangeSummary;
  reason: string;
  state: "waiting" | "approved" | "declined";
  asked_by: string;
  asked_at: string;
  decided_by: string;
  decided_at: string | null;
  decision_reason: string;
  may_decide: boolean;
  /** What approving it does (asked with decision "check"), or just did. */
  effect: CorrectionEffect | null;
}

export interface CorrectionEffect {
  cards: number;
  families: number;
  unreached: number;
}

/** What approving a correction does, before the press. */
export function effectWords(e: CorrectionEffect): string {
  const cards = e.cards === 0 ? "No report card changes" : `${count(e.cards, "new report card")} ${e.cards === 1 ? "is" : "are"} made`;
  const told = e.families === 0 ? "no family is messaged" : `${families(e.families)} ${e.families === 1 ? "is" : "are"} messaged at once, as ${e.families === 1 ? "its child's" : "their children's"} own result changes`;
  const lost = e.unreached > 0 ? ` ${families(e.unreached)} can't be reached.` : "";
  const head = e.cards === 0 ? "" : ` The head's comment stays as it is: read it again beside the new average.`;
  return `${cards}, and ${told}.${lost}${head} This can't be undone.`;
}

/** What it did, once approved. */
export function effectDone(e: CorrectionEffect | null): string {
  return e ? `Correction approved: ${count(e.cards, "new report card")}, ${families(e.families)} messaged` : "Correction approved";
}

/** What was held for fees when the set-up was read. */
export interface HeldNow {
  results: number;
  families: number;
  unreached: number;
}

/** What turning "hold back until fees are cleared" off sends, before the press. */
export function releaseWords(h: HeldNow): string {
  const out = h.families === 0 ? "No family can be messaged" : `${families(h.families)} ${h.families === 1 ? "is" : "are"} sent ${h.results === 1 ? "a held result" : `${h.results} held results`} at once, whatever ${h.families === 1 ? "it owes" : "they owe"}`;
  const lost = h.unreached > 0 ? ` ${families(h.unreached)} can't be reached.` : "";
  return `${out}.${lost} This can't be undone.`;
}

export interface CorrectionPlan {
  class: string;
  summary: ChangeSummary;
  hash: string;
  correction: Correction | null;
  sheet?: SheetPlan;
}

export const MAX_TEMPLATES = 10;

const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

/** A day as a row shows it: "4 Dec", or "4 Dec 2025" in another year. */
export function dayLabel(iso: string, today = new Date()): string {
  const d = new Date(iso);
  const y = d.getFullYear() === today.getFullYear() ? "" : ` ${d.getFullYear()}`;
  return `${d.getDate()} ${MONTHS[d.getMonth()]}${y}`;
}

/** The head's comment template for an average (as the server matches it), or "". */
export function templateFor(templates: CommentTemplate[], average: number | null): string {
  if (average == null) return "";
  const whole = Math.floor(average + 0.5);
  return templates.find((t) => whole >= t.from && whole <= t.to)?.text ?? "";
}

/** What stands out in a class as the head checks it: tone and words, worst first. */
export interface StandOut {
  tone: "danger" | "warn" | "ok";
  title: string;
  sub?: string;
}

export function standOuts(r: ClassScores, records: RecordCounts | null, also: { sentBack?: boolean; waiting?: string[] } = {}): StandOut[] {
  const out: StandOut[] = [];
  const waiting = also.waiting ?? [];
  if (waiting.length > 0) out.push({ tone: "warn", title: `${namesLine(waiting)} not approved`, sub: sessionWaitingWords(waiting) });
  for (const x of r.subjects) {
    if (x.students > 0 && (x.students - x.passed) * 2 > x.students) {
      out.push({
        tone: "danger",
        title: `${x.name}: ${x.students - x.passed} of ${x.students} failed`,
        sub: `Class average ${x.average == null ? "—" : x.average.toFixed(1)} · pass mark ${r.pass_mark}`,
      });
    }
  }
  for (const st of r.students) {
    if (st.missed_exam.length > 0) out.push({ tone: "warn", title: `${st.name} missed the ${namesLine(st.missed_exam)} exam` });
  }
  for (const st of r.students) {
    if (st.counted >= 2 && (st.counted - st.passed) * 2 > st.counted) {
      out.push({
        tone: "warn",
        title: `${st.name} failed ${st.counted - st.passed} of ${st.counted} subjects`,
        sub: [st.average == null ? "" : `${pct(st.average)} average`, st.position ? ordinal(st.position) : ""].filter(Boolean).join(", "),
      });
    }
  }
  if (records) {
    const n = records.students;
    const parts = [`Days present ${records.days} of ${n}`];
    if (records.traits > 0) parts.push(`ratings ${records.ratings} of ${n}`);
    out.push({ tone: records.comments === n ? "ok" : "warn", title: `Class teacher's comments: ${records.comments} of ${n}`, sub: parts.join(" · ") });
    const left = n - records.head;
    out.push({
      tone: left === 0 ? "ok" : "warn",
      title: `Head's comments: ${records.head} of ${n}`,
      sub: left === 0 ? undefined : `The other ${left} take your templates by average when you approve, unless you change them`,
    });
    if (also.sentBack && records.head_typed > 0)
      out.push({
        tone: "warn",
        title: `${count(records.head_typed, "head's comment")} typed before it was sent back`,
        sub: `${records.head_typed === 1 ? "It stays as it is" : "They stay as they are"}: read ${records.head_typed === 1 ? "it" : "them"} again, as the scores may have changed`,
      });
  }
  return out;
}

/** "Exam 45 → 54 · total 72 → 81, grade B → A". */
export function changeWords(c: ResultChange): string {
  const parts = c.scores.map((m) => `${m.assessment} ${m.was == null ? "blank" : num(m.was)} → ${m.now == null ? "blank" : num(m.now)}`);
  if (c.was_total != null && c.now_total != null && c.was_total !== c.now_total) {
    parts.push(`total ${num(c.was_total)} → ${num(c.now_total)}${c.was_grade !== c.now_grade ? `, grade ${c.was_grade} → ${c.now_grade}` : ""}`);
  } else if (c.now_total != null && c.was_total == null) {
    parts.push(`total ${num(c.now_total)}, grade ${c.now_grade}`);
  }
  return parts.join(" · ");
}

/** "moves Emeka Obi from 2nd to 1st (tied)", or "". */
export function moveWords(c: ResultChange): string {
  if (!c.was_position || !c.now_position || c.was_position === c.now_position) return "";
  return `moves ${c.student} from ${ordinal(c.was_position)} to ${ordinal(c.now_position)}${c.now_tied ? " (tied)" : ""}`;
}

/** What a correction does, in a line: its first change, and how many more. */
export function summaryWords(s: ChangeSummary): string {
  const recs = s.record_students ?? 0;
  const recWords = recs > 0 ? `the record of ${count(recs, "student")} (${recordWhat(s.records ?? [])})` : "";
  const first = s.changes[0];
  if (!first) return recWords ? `Changes ${recWords}` : "No score changes";
  const rest = s.changes.length - 1 + s.more;
  const scores = rest > 0 ? `${changeWords(first)} · and ${count(rest, "more change")}` : changeWords(first);
  return recWords ? `${scores} · also changes ${recWords}` : scores;
}

/** What a sheet changes in records, together: "class teacher's comment, ratings". */
export function recordWhat(rs: RecordChange[]): string {
  const all: string[] = [];
  for (const r of rs) for (const w of r.what) if (!all.includes(w)) all.push(w);
  return all.join(", ");
}

/** A correction's title: "Emeka Obi · Mathematics", "Sheet · English Language". */
export function correctionTitle(k: Correction): string {
  if (k.kind === "score") return `${k.student} · ${k.subject}`;
  return `Corrected sheet · ${k.subject || "the class"}`;
}

export const CORRECTION_WORDS: Record<Correction["state"], { label: string; tone: "warn" | "ok" | "muted" }> = {
  waiting: { label: "Waiting", tone: "warn" },
  approved: { label: "Approved", tone: "ok" },
  declined: { label: "Declined", tone: "muted" },
};

/** "1 waiting · 1 approved". */
export function correctionsLine(ks: Correction[]): string {
  const n = (st: Correction["state"]) => ks.filter((k) => k.state === st).length;
  const parts = [];
  if (n("waiting")) parts.push(`${n("waiting")} waiting`);
  if (n("approved")) parts.push(`${n("approved")} approved`);
  if (n("declined")) parts.push(`${n("declined")} declined`);
  return parts.join(" · ") || "None";
}

/** A score as typed: a number of up to two decimal places, 0 to max; null when blank; undefined when not one. */
export function scoreOf(s: string, max: number): number | null | undefined {
  const t = s.trim().replace(",", ".");
  if (t === "") return null;
  if (!/^\d{1,3}(\.\d{1,2})?$/.test(t)) return undefined;
  const n = Number(t);
  return n > max ? undefined : n;
}

/** The comment templates as the set-up page edits them. */
export interface TemplateRow {
  from: string;
  to: string;
  text: string;
}

/** What is wrong with the templates as typed, or "". */
export function templatesProblem(rows: TemplateRow[]): string {
  if (rows.length > MAX_TEMPLATES) return `Up to ${MAX_TEMPLATES} comment templates.`;
  const bands: [number, number][] = [];
  for (const [i, r] of rows.entries()) {
    const from = /^\s*\d{1,3}\s*$/.test(r.from) ? Number(r.from) : NaN;
    const to = /^\s*\d{1,3}\s*$/.test(r.to) ? Number(r.to) : NaN;
    const text = r.text.trim();
    if (!text) return `Give template ${i + 1} its comment.`;
    if (text.length > 300) return `Template ${i + 1} is over 300 characters.`;
    if (Number.isNaN(from) || Number.isNaN(to) || from > to || to > 100) return `Template ${i + 1} needs averages from a lower to a higher number, 0 to 100.`;
    for (const [a, b] of bands) if (from <= b && to >= a) return `Template ${i + 1} overlaps another: an average can take one comment only.`;
    bands.push([from, to]);
  }
  return "";
}

// --- report cards (R6) ---

export interface ReportCardRow {
  id: string;
  /** As printed: "7KQ4 29XM". */
  code: string;
  reason: "published" | "correction";
  made_at: string;
  replaced_at: string | null;
  average: number | null;
  /** 0 when positions are not shown. */
  position: number;
  of: number;
  current: boolean;
}

export interface ClassCards {
  made: number;
  remade: number;
  made_at: string | null;
  /** Each current card's time, by student id. */
  students: Record<string, string>;
}

export interface CardSetup {
  address: string;
  head_name: string;
  head_title: string;
  signature: boolean;
  look: { name: string; color: string; logo: boolean };
  /** Next term's first day as cards say it; "" while it has no dates. */
  next_term: string;
  updated_at: string | null;
}

const resultsBase = (term: string, cls: string) => `/v1/schools/results/terms/${encodeURIComponent(term)}/classes/${encodeURIComponent(cls)}`;

/** A class's cards: one PDF, or a zip of one a student. */
export const classCardsURL = (term: string, cls: string, zip = false) => `${resultsBase(term, cls)}/report-cards${zip ? "?format=zip" : ""}`;
/** How the class's card would look now, marked PREVIEW. */
export const cardPreviewURL = (term: string, cls: string) => `${resultsBase(term, cls)}/report-cards/preview`;
/** A student's current card, or one of theirs before. */
export const studentCardURL = (term: string, cls: string, student: string, card?: string) =>
  `${resultsBase(term, cls)}/students/${encodeURIComponent(student)}/report-card${card ? `?card=${encodeURIComponent(card)}` : ""}`;
export const CARD_SAMPLE_URL = "/v1/schools/results/cards/sample";

/** What the class's Report cards card says. */
export function classCardsLine(cls: string, c: ClassCards, publishedAt: string | null, dayOf: (iso: string) => string): string {
  const n = c.made === 1 ? "1 card" : `${c.made} cards`;
  const when = publishedAt ? ` on ${dayOf(publishedAt)}` : "";
  const again = c.remade === 0 ? "" : c.remade === 1 ? " One was made again after a correction; the card it replaced now says so when checked." : ` ${c.remade} were made again after corrections; the cards they replaced now say so when checked.`;
  return `${n}, made when ${cls} was published${when}.${again}`;
}

/** A card's line on the student's page. */
export function cardLine(k: ReportCardRow, at: (iso: string) => string, word = (n: number) => String(n)): string {
  const parts = [k.reason === "correction" ? `Made ${at(k.made_at)}, after a correction was approved` : `Made ${at(k.made_at)} on publishing`];
  if (k.position > 0) parts.push(`${ordinal(k.position)} of ${k.of}`);
  if (k.average != null) parts.push(`${word(k.average)}%`);
  return parts.join(" · ");
}

// --- families (R7) ---

export type NoticeState = "sent" | "held" | "released";

/** What a student's family was told of a published term. */
export interface FamilyNotice {
  student_id: string;
  name: string;
  state: NoticeState;
  /** Guardians reached by channel: whatsapp, telegram, sms. */
  channels: Record<string, number>;
  nobody: boolean;
  told_at: string;
  released_at: string | null;
  released_reason: string;
  corrected_at: string | null;
  /** The correction reached nobody, though the result before it did. */
  correction_untold: boolean;
  /** When nobody was reached: no guardian has a phone. False: the message itself could not be sent. */
  no_phone: boolean;
  /** While held: what is left to pay (null for those who don't see fees). */
  balance_kobo: number | null;
  plan_state: string;
  reason: string;
}

export interface ClassFamilies {
  withhold: boolean;
  sent: number;
  held: number;
  released: number;
  nobody: number;
  rows: FamilyNotice[];
}

export interface FamiliesPlan {
  withhold: boolean;
  get: number;
  held: number;
  nobody: number;
  nobody_names: string[];
  /** Families messaged in all: the counts above are of students, and brothers and sisters share a family. */
  families: number;
}

const families = (n: number) => (n === 1 ? "1 family" : `${n} families`);

/** "The family of 1 student", "The families of 28 students": what is counted is students. */
const familiesOf = (n: number, the = "The") => (n === 1 ? `${the} family of 1 student` : `${the} families of ${n} students`);

/** What publishing messages, before the press; "" when it messages no one. */
export function publishTells(n: number): string {
  return n === 0 ? "No family can be messaged." : `${families(n)} ${n === 1 ? "is" : "are"} messaged at once. This can't be undone.`;
}

/** Why nobody was reached, in words. */
const unreachedWhy = (n: FamilyNotice) => (n.no_phone ? "no guardian's phone on file" : "the message could not be sent; it is tried again by itself");

/** How a message went: "on WhatsApp", "by text", "on WhatsApp and by text". */
export function channelWords(channels: Record<string, number>): string {
  const words: string[] = [];
  if (channels.whatsapp) words.push("on WhatsApp");
  if (channels.telegram) words.push("on Telegram");
  if (channels.sms) words.push("by text");
  if (words.length <= 1) return words[0] ?? "";
  return `${words.slice(0, -1).join(", ")} and ${words[words.length - 1]}`;
}

/** Why a held result went, in words. */
export const RELEASED_WORDS: Record<string, string> = {
  paid: "paid in full",
  plan: "on a plan in good standing",
  override: "cleared by override",
  no_fees: "nothing to pay",
  not_held: "results no longer held back",
};

/** The approved class's lines: who gets the result, who is told to see the bursar, who can't be reached. */
export function familiesPlanLines(p: FamiliesPlan): { tone: "ok" | "warn" | "danger"; title: string; sub: string }[] {
  const out: { tone: "ok" | "warn" | "danger"; title: string; sub: string }[] = [];
  if (p.get > 0)
    out.push({
      tone: "ok",
      title: `${familiesOf(p.get)} ${p.get === 1 ? "gets" : "get"} the result`,
      sub: "On WhatsApp or Telegram where they chose the school's updates, otherwise by text, with a link to their family page",
    });
  if (p.held > 0)
    out.push({
      tone: "warn",
      title: `${familiesOf(p.held)} ${p.held === 1 ? "is" : "are"} told to see the bursar`,
      sub: "Fees not cleared: no score, grade or average goes to them until they are, and then the result goes by itself",
    });
  if (p.nobody > 0)
    out.push({
      tone: "danger",
      title: `${familiesOf(p.nobody)} can't be reached`,
      sub: `No guardian's phone on file: ${p.nobody_names.join(", ")}`,
    });
  return out;
}

/** What the published class's Families card says first. */
export function familiesToldLine(cls: string, f: ClassFamilies, publishedAt: string | null, dayOf: (iso: string) => string): string {
  const when = publishedAt ? ` on ${dayOf(publishedAt)}` : "";
  const sent = f.sent + f.released;
  const total = f.sent + f.held + f.released;
  if (total === 0) return `No family has been told of ${cls}'s results yet.`;
  // Those nobody could reach are not said to be sent or told anything.
  const lost = (state: NoticeState) => f.rows.filter((n) => n.nobody && !n.correction_untold && n.state === state).length;
  const untold = lost("sent") + lost("held") + lost("released");
  const got = f.sent - lost("sent");
  let s = got === 0 && f.sent > 0 ? `No family was sent the result when ${cls} was published${when}` : `Told when ${cls} was published${when}: ${familiesOf(got, "the")} ${got === 1 ? "was" : "were"} sent the result`;
  const told = f.held - lost("held") + f.released - lost("released");
  if (told > 0) s += `, and ${familiesOf(told, "the")} ${told === 1 ? "was" : "were"} told to see the bursar, as the school holds results back until fees are cleared`;
  s += ".";
  const since = f.released - lost("released");
  if (since > 0) s += ` ${since} of those ${since === 1 ? "has" : "have"} been sent the result since.`;
  if (untold > 0) s += ` ${familiesOf(untold)} could not be reached.`;
  if (f.held > 0) s += " Each held result goes by itself once the student is cleared: paid, on a plan in good standing, or by an override.";
  if (sent === total && f.held === 0 && told === 0 && untold === 0) s = `Told when ${cls} was published${when}: every family was sent the result.`;
  return s;
}

/** A notice's line under the student's name. */
export function noticeLine(n: FamilyNotice, naira: (k: number) => string, dayOf: (iso: string) => string): string {
  const how = channelWords(n.channels);
  if (n.correction_untold) return `Sent the result, but not told it was corrected: ${unreachedWhy(n)}`;
  if (n.nobody && n.state !== "held") return `Not reached: ${unreachedWhy(n)}`;
  switch (n.state) {
    case "held": {
      const owed = n.balance_kobo != null && n.balance_kobo > 0 ? `${naira(n.balance_kobo)} left` : n.reason === "no_invoice" ? "Not invoiced yet" : "Not cleared";
      const plan = n.plan_state === "arrears" ? " on a plan that is behind" : "";
      return `${owed}${plan} · ${n.nobody ? "no guardian could be reached" : `told to see the bursar ${dayOf(n.told_at)}${how ? `, ${how}` : ""}`}`;
    }
    case "released":
      return `Sent ${n.released_at ? dayOf(n.released_at) : ""}${n.released_reason ? ` (${RELEASED_WORDS[n.released_reason] ?? n.released_reason})` : ""}${how ? `, ${how}` : ""}`;
    default:
      return `Sent the result ${dayOf(n.told_at)}${how ? `, ${how}` : ""}`;
  }
}

/** The student page's Family card: its title and what to say under it. */
export function studentFamilyWords(n: FamilyNotice, first: string, naira: (k: number) => string, dayOf: (iso: string) => string): { title: string; sub: string; more: string } {
  const how = channelWords(n.channels);
  const corrected = n.corrected_at && !n.nobody ? ` They were told on ${dayOf(n.corrected_at)} that it was corrected.` : "";
  if (n.state === "held") {
    const owed = n.balance_kobo != null && n.balance_kobo > 0 ? `${naira(n.balance_kobo)} is left to pay for the term.` : n.reason === "no_invoice" ? "The term isn't invoiced yet." : "The term isn't cleared.";
    return {
      title: "Held: fees not cleared",
      sub: `${owed} ${n.nobody ? `Nobody was reached: ${unreachedWhy(n)}.` : `The family was told on ${dayOf(n.told_at)}${how ? `, ${how},` : ""} to see the bursar.`}`,
      more: `The result goes to them by itself once ${first} is cleared. To let it go now, clear ${first} by override with a reason.`,
    };
  }
  if (n.correction_untold) return { title: "Not told of the correction", sub: `The family has the result, but not that it was corrected on ${n.corrected_at ? dayOf(n.corrected_at) : ""}: ${unreachedWhy(n)}.`, more: "" };
  if (n.nobody) return { title: "Not reached", sub: `The family was not reached: ${unreachedWhy(n)}.`, more: "" };
  if (n.state === "released")
    return {
      title: "Sent once cleared",
      sub: `Held at first; sent on ${n.released_at ? dayOf(n.released_at) : ""}${n.released_reason ? ` (${RELEASED_WORDS[n.released_reason] ?? n.released_reason})` : ""}${how ? `, ${how}` : ""}.${corrected}`,
      more: "",
    };
  return { title: "Sent to the family", sub: `On ${dayOf(n.told_at)}${how ? `, ${how}` : ""}, with a link to their family page.${corrected}`, more: "" };
}
