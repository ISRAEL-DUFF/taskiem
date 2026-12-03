import { describe, expect, it } from "vitest";
import { absentLine, assessmentsTotal, base64Of, bestSubject, classLine, num, ordinal, pct, positionWords, scaleLine, scoresLine, studentLine, studentSub, classSubjectsLine, namesLine, planChanges, problemsTitle, templateName, uploadChanges, uploadTitle, ratingsOf, rolesAddedLine, setupForm, setupProblem, setupRequest, type ResultsSetup, type SetupForm } from "./schoolresults";

const defaults: ResultsSetup = {
  assessments: [
    { name: "CA1", max: 10 },
    { name: "CA2", max: 10 },
    { name: "CA3", max: 10 },
    { name: "Exam", max: 70 },
  ],
  scale: [
    { from: 70, to: 100, grade: "A", word: "Excellent" },
    { from: 60, to: 69, grade: "B", word: "Very good" },
    { from: 50, to: 59, grade: "C", word: "Good" },
    { from: 45, to: 49, grade: "D", word: "Fair" },
    { from: 40, to: 44, grade: "E", word: "Pass" },
    { from: 0, to: 39, grade: "F", word: "Fail" },
  ],
  pass_mark: 40,
  ratings: ["Punctuality", "Neatness"],
  show_positions: true,
  ties: "skip",
  missed_exam: "absent",
  withhold: true,
};

const at = <T,>(xs: T[], i: number): T => {
  const x = xs[i];
  if (x === undefined) throw new Error(`no line ${i}`);
  return x;
};

const edit = (fn: (f: SetupForm) => void): SetupForm => {
  const f = setupForm(defaults);
  fn(f);
  return f;
};

describe("results set-up", () => {
  it("passes the defaults and sends them back as they came", () => {
    const f = setupForm(defaults);
    expect(setupProblem(f)).toBe("");
    expect(assessmentsTotal(f)).toBe(100);
    expect(setupRequest(f)).toEqual(defaults);
  });

  it("says plainly what is wrong", () => {
    expect(setupProblem(edit((f) => (at(f.assessments, 3).max = "60")))).toBe("The assessments add up to 90: they must add up to 100.");
    expect(setupProblem(edit((f) => (at(f.assessments, 1).name = "ca1")))).toBe("Two assessments are called ca1.");
    expect(setupProblem(edit((f) => (at(f.assessments, 0).name = " ")))).toBe("Give assessment 1 a name, such as CA1 or Exam.");
    expect(setupProblem(edit((f) => (at(f.assessments, 0).max = "ten")))).toBe("Give CA1 its most marks, a whole number such as 10.");
    expect(setupProblem(edit((f) => (at(f.scale, 0).from = "75")))).toBe("Totals 70 to 74 have no grade.");
    expect(setupProblem(edit((f) => (at(f.scale, 1).to = "72")))).toBe("Grade B overlaps the grade above it.");
    expect(setupProblem(edit((f) => (at(f.scale, 5).from = "5")))).toBe("Totals 0 to 4 have no grade.");
    expect(setupProblem(edit((f) => (at(f.scale, 0).to = "90")))).toBe("Totals 91 to 100 have no grade.");
    expect(setupProblem(edit((f) => (at(f.scale, 2).grade = "b")))).toBe("Two bands are graded b.");
    expect(setupProblem(edit((f) => (f.pass_mark = "140")))).toBe("The pass mark is a whole number from 0 to 100.");
    expect(setupProblem(edit((f) => (f.ratings = "Neatness\n neatness ")))).toBe("A rating is listed twice.");
  });

  it("reads ratings one per line", () => {
    expect(ratingsOf(" Punctuality \n\nSports\n")).toEqual(["Punctuality", "Sports"]);
  });

  it("names the roles the first save added", () => {
    expect(rolesAddedLine([])).toBe("");
    expect(rolesAddedLine(["exam_officer", "head_teacher", "teacher"])).toBe("Exam officer, Head teacher and Teacher are now roles you can give people under Members.");
    expect(rolesAddedLine(["teacher"])).toBe("Teacher is now a role you can give people under Members.");
  });

  it("words a class's subjects", () => {
    const x = { class_id: "c", class: "JSS 1A", session_id: "s", session: "2026/2027", subjects: [], class_teacher: null };
    expect(classSubjectsLine(x)).toBe("0 subjects");
    expect(classSubjectsLine({ ...x, class_teacher: { user_id: "u", name: "Mrs Bello" }, subjects: [{ subject_id: "m", name: "Mathematics", short_name: "", teacher: null }] })).toBe(
      "1 subject · class teacher Mrs Bello",
    );
  });
});

describe("score sheets (R2)", () => {
  const term = { id: "t", name: "First term", session_id: "s", session: "2026/2027", current: true };
  it("words a class row", () => {
    expect(classLine({ class_id: "c", class: "JSS 1A", students: 32, subjects: 6, in: 4, waiting: ["Civic Education", "Computer Studies"], state: "collecting" })).toBe(
      "32 students · 4 of 6 subjects in · Civic Education and Computer Studies waiting",
    );
    expect(classLine({ class_id: "c", class: "JSS 1A", students: 1, subjects: 0, in: 0, waiting: [], state: "not_started" })).toBe("1 student · no subjects yet");
    expect(classLine({ class_id: "c", class: "JSS 1A", students: 3, subjects: 2, in: 0, waiting: ["A", "B"], state: "not_started" })).toBe("3 students · 0 of 2 subjects in");
  });
  it("shortens long name lists", () => {
    expect(namesLine(["A", "B", "C"])).toBe("A, B and C");
    expect(namesLine(["A", "B", "C", "D", "E"])).toBe("A, B and 3 more");
    expect(namesLine([])).toBe("");
  });
  it("names a template as the server does", () => {
    expect(templateName("JSS 1A", null, term, "xlsx")).toBe("jss-1a-first-term-2026-2027.xlsx");
    expect(templateName("JSS 1A", "Mathematics", term, "csv")).toBe("jss-1a-mathematics-first-term-2026-2027.csv");
  });
  it("words uploads and plans", () => {
    const u = { id: "u", subject: null, subjects: ["Mathematics", "English"], file_name: "x.xlsx", by: "Ada", at: "", students: 3, changes: [] };
    expect(uploadTitle(u)).toBe("Class sheet · Mathematics and English");
    expect(uploadChanges([{ subject: "Mathematics", changed: 0, new: true }])).toBe("first upload");
    expect(uploadChanges([{ subject: "Mathematics", changed: 12, new: false }, { subject: "English", changed: 0, new: true }])).toBe("12 scores changed");
    expect(uploadChanges([{ subject: "Mathematics", changed: 0, new: false }])).toBe("no changes");
    expect(planChanges([{ subject: "Mathematics", changed: 12, new: false }, { subject: "English", changed: 0, new: true }, { subject: "Basic Science", changed: 0, new: true }])).toBe(
      "Mathematics: 12 scores changed · the others new",
    );
    expect(planChanges([{ subject: "Mathematics", changed: 0, new: true }])).toBe("New: nothing was in before");
    expect(absentLine({ subject: "Mathematics", students: 2 })).toBe("2 students have a blank Mathematics score: marked absent, not zero");
    expect(problemsTitle(1)).toBe("Nothing was saved: 1 thing to fix");
    expect(base64Of("data:text/csv;base64,QUJD")).toBe("QUJD");
  });
});

describe("worked-out results (R3)", () => {
  const maths = { subject_id: "m", name: "Mathematics", scores: [8, 9, 10, 51], total: 78, grade: "A", word: "Excellent", passed: true, missed_exam: false, counted: true, position: 5 };
  const sci = { subject_id: "s", name: "Basic Science", scores: [6, 7, null, null], total: 13, grade: "F", word: "Fail", passed: false, missed_exam: true, counted: false };
  const st = {
    student_id: "a",
    name: "Amina Yusuf",
    admission_number: "A/2",
    subjects: [maths, { ...maths, subject_id: "e", name: "English", total: 86.5, position: 2 }],
    taken: 2,
    counted: 2,
    passed: 2,
    total: 164.5,
    average: 82.25,
    position: 2,
    tied: true,
    grades: [{ grade: "A", n: 2 }],
    missed_exam: [],
  };
  const assessments = [
    { name: "CA1", max: 10 },
    { name: "CA2", max: 10 },
    { name: "CA3", max: 10 },
    { name: "Exam", max: 70 },
  ];
  it("words positions and numbers", () => {
    expect([1, 2, 3, 4, 11, 12, 13, 21, 22, 23, 101, 111].map(ordinal)).toEqual(["1st", "2nd", "3rd", "4th", "11th", "12th", "13th", "21st", "22nd", "23rd", "101st", "111th"]);
    expect(num(63.75)).toBe("63.75");
    expect(num(78)).toBe("78");
    expect(pct(72.4)).toBe("72.4%");
    expect(pct(82)).toBe("82.0%");
    expect(positionWords(st, 32)).toBe("2nd of 32 (tied)");
    expect(positionWords(st, 32, false)).toBe("2nd of 32");
  });
  it("words a student", () => {
    expect(studentLine(st)).toBe("2 subjects · A 2 · all passed");
    expect(studentSub(st)).toBe("2 subjects · all passed · 164.5 of 200");
    expect(bestSubject(st)).toBe("English, 86.5");
    const missed = { ...st, subjects: [maths, sci], counted: 1, passed: 1, taken: 2, missed_exam: ["Basic Science"] };
    expect(studentLine(missed)).toBe("1 subject · missed the Basic Science exam · all passed");
    expect(studentLine({ ...st, taken: 0 })).toBe("No scores yet");
    expect(studentSub({ ...missed, counted: 0, passed: 0 })).toBe("Missed the Basic Science exam");
    expect(scoresLine(maths, assessments)).toBe("CA1 8 · CA2 9 · CA3 10 · Exam 51");
    expect(scoresLine(sci, assessments)).toBe("CA1 6 · CA2 7 · CA3 – · Exam ABS");
    expect(scaleLine([{ from: 70, to: 100, grade: "A", word: "Excellent" }, { from: 0, to: 69, grade: "F", word: "Fail" }])).toBe("A 70–100 · F 0–69");
  });
});
