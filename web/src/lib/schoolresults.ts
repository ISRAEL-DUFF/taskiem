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
