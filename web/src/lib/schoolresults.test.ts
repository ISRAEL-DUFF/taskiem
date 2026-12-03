import { describe, expect, it } from "vitest";
import { absentLine, assessmentsTotal, base64Of, classLine, classSubjectsLine, namesLine, planChanges, problemsTitle, templateName, uploadChanges, uploadTitle, ratingsOf, rolesAddedLine, setupForm, setupProblem, setupRequest, type ResultsSetup, type SetupForm } from "./schoolresults";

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
