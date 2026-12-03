import { describe, expect, it } from "vitest";
import { assessmentsTotal, classSubjectsLine, ratingsOf, rolesAddedLine, setupForm, setupProblem, setupRequest, type ResultsSetup, type SetupForm } from "./schoolresults";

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
