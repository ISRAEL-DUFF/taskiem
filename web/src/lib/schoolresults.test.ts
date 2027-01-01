import { describe, expect, it } from "vitest";
import { addAssessment, moveUp, blankLine, examBlankLine, examWords, fromLastWords, partlyIn, recordsLines, recordsLockedWords, thisTermWords, termChoiceWords, cardLine, classCardsLine, classCardsURL, studentCardURL, changeWords, correctionsLine, summaryWords, dayLabel, moveWords, scoreOf, standOuts, templateFor, templatesProblem, type ClassScores, type ResultChange, absentLine, assessmentsTotal, base64Of, bestSubject, classLine, num, ordinal, pct, positionWords, scaleLine, scoresLine, studentLine, studentSub, classSubjectsLine, namesLine, planChanges, problemsTitle, templateName, uploadChanges, uploadTitle, ratingsOf, rolesAddedLine, setupForm, setupProblem, setupRequest, daysOf, daysProblem, draftDone, draftOf, editOf, filledLine, missedWords, ratingScale, sameDraft, saveWords, firstToOpen, nextStudent, nextWords, headRowLine, type ResultsSetup, type SetupForm } from "./schoolresults";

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
  comment_templates: [{ from: 50, to: 100, text: "Well done." }],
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
    expect(classLine({ class_id: "c", class: "JSS 1A", students: 32, subjects: 6, in: 4, waiting: ["Civic Education", "Computer Studies"], state: "collecting", approval: null, corrections: 0 })).toBe(
      "32 students · 4 of 6 subjects in · Civic Education and Computer Studies waiting",
    );
    expect(classLine({ class_id: "c", class: "JSS 1A", students: 1, subjects: 0, in: 0, waiting: [], state: "not_started", approval: null, corrections: 0 })).toBe("1 student · no subjects yet");
    expect(classLine({ class_id: "c", class: "JSS 1A", students: 3, subjects: 2, in: 0, waiting: ["A", "B"], state: "not_started", approval: null, corrections: 0 })).toBe("3 students · 0 of 2 subjects in");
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
    const u = { id: "u", subject: null, subjects: ["Mathematics", "English"], file_name: "x.xlsx", by: "Ada", at: "", students: 3, changes: [], kind: "sheet" as const, note: "", student: "" };
    expect(uploadTitle(u)).toBe("Class sheet · Mathematics and English");
    expect(uploadChanges([{ subject: "Mathematics", changed: 0, new: true }])).toBe("first upload");
    expect(uploadChanges([{ subject: "Mathematics", changed: 12, new: false }, { subject: "English", changed: 0, new: true }])).toBe("12 scores changed · 1 new subject");
    expect(uploadChanges([{ subject: "Mathematics", changed: 0, new: false }, { subject: "English", changed: 0, new: true }])).toBe("1 new subject");
    expect(uploadChanges([{ subject: "Mathematics", changed: 0, new: false }])).toBe("no changes");
    expect(planChanges([{ subject: "Mathematics", changed: 12, new: false }, { subject: "English", changed: 0, new: true }, { subject: "Basic Science", changed: 0, new: true }])).toBe(
      "Mathematics: 12 scores changed · the others new",
    );
    expect(planChanges([{ subject: "Mathematics", changed: 0, new: true }])).toBe("New: nothing was in before");
    // Only a blank exam is absent; any other blank counts as 0.
    expect(absentLine({ subject: "Mathematics", students: 2 }, "absent")).toBe("2 students have a blank Mathematics exam: absent, and Mathematics is left out of their average");
    expect(absentLine({ subject: "Mathematics", students: 1 }, "zero")).toBe("1 student has a blank Mathematics exam: absent, and it counts as 0");
    expect(examBlankLine(["Mathematics", "English"])).toBe("Mathematics, English: no exam scores on this sheet, so the exam is not changed. For a student who missed it, type ABS");
    expect(blankLine({ subject: "Mathematics", students: 1 })).toBe("1 student has a blank Mathematics score before the exam: it counts as 0");
    expect(recordsLines({ extras: ["days present"], records: [{ what: "days present", added: 3, replaced: 1 }, { what: "ratings", added: 0, replaced: 2 }] })).toEqual(["Days present: 3 added, 1 replaced", "Ratings: 2 replaced"]);
    expect(recordsLines({ extras: ["days present"], records: [] })).toEqual(["Days, comments and ratings: no changes"]);
    expect(recordsLines({ extras: [], records: [] })).toEqual([]);
    expect(problemsTitle(1)).toBe("Nothing was saved: 1 thing to fix");
    expect(base64Of("data:text/csv;base64,QUJD")).toBe("QUJD");
  });
});

describe("worked-out results (R3)", () => {
  const maths = { subject_id: "m", name: "Mathematics", scores: [8, 9, 10, 51], total: 78, grade: "A", word: "Excellent", passed: true, missed_exam: false, counted: true, exam_waiting: false, position: 5 };
  const sci = { subject_id: "s", name: "Basic Science", scores: [6, 7, null, null], total: 13, grade: "F", word: "Fail", passed: false, missed_exam: true, counted: false, exam_waiting: false };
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

describe("set up again", () => {
  it("adds an assessment before the exam, and says which is the exam", () => {
    const f = setupForm(defaults);
    expect(moveUp(["CA1", "CA2", "Exam"], 2)).toEqual(["CA1", "Exam", "CA2"]);
    expect(moveUp(["CA1", "CA2", "Exam"], 1)).toEqual(["CA2", "CA1", "Exam"]);
    expect(moveUp(["CA1", "Exam"], 0)).toEqual(["CA1", "Exam"]);
    const more = addAssessment(f.assessments);
    expect(more.map((a) => a.name)).toEqual(["CA1", "CA2", "CA3", "", "Exam"]);
    expect(examWords(f)).toBe("The last one, Exam, is the exam: a student with it blank is absent, and the subject is left out of their average. Any other score left blank counts as 0.");
    expect(setupProblem({ ...f, assessments: [{ name: "The first continuous test", max: "40" }, { name: "Exam", max: "60" }] })).toContain("up to 20 letters");
  });
  it("says what this term uses, and what the new set-up changes for it", () => {
    const x = { term_id: "t", term: "First term 2026/2027", may_use: true, why: "", differs: [{ what: "Assessments", term: "CA 40, Exam 60", now: "Test 30, Exam 70", keeps: true }, { what: "Pass mark", term: "50", now: "40", keeps: false }] };
    expect(thisTermWords({ ...x, differs: [] })).toContain("keeps this set-up");
    expect(thisTermWords(x)).toContain("counts from the next term");
    expect(termChoiceWords(x)).toBe("Pass mark: 50, becomes 40. Assessments stay as they are, as scores are in for them. Every class's totals, grades and positions for the term are worked out again. No family is told.");
    expect(fromLastWords({ session: "2027/2028", from: "2026/2027", classes: 2 })).toBe("2 classes with no subjects yet for 2027/2028 take the subjects, teachers and class teacher they had in 2026/2027. Each teacher is told in the app. You can change any class after.");
  });
  it("words a subject whose exam is still to come in", () => {
    const x = { subject_id: "m", name: "Mathematics", scores: [8, null], total: 8, grade: "", word: "", passed: false, missed_exam: false, counted: false, exam_waiting: true };
    const st = { student_id: "a", name: "Ada", admission_number: "1", subjects: [x], taken: 1, counted: 0, passed: 0, total: 0, average: null, grades: [], missed_exam: [] };
    expect(scoresLine(x, [{ name: "CA", max: 40 }, { name: "Exam", max: 60 }])).toBe("CA 8 · Exam not in yet");
    expect(studentLine(st)).toBe("1 subject waiting for the exam");
    expect(studentSub(st)).toBe("1 subject waiting for the exam");
    expect(partlyIn({ in: false, assessments: [{ name: "CA", max: 40, in: 5, of: 7, from: "voice", at: null, reading_id: null }, { name: "Exam", max: 60, in: 0, of: 7, from: "", at: null, reading_id: null }] })).toBe("CA 5 of 7 in");
  });
  it("titles a reading undone, and locks an approved class's records", () => {
    const u = { id: "u", subject: "Mathematics", subjects: ["Mathematics"], file_name: "", by: "Kemi", at: "", students: 5, changes: [], kind: "edit" as const, note: "Read aloud undone", student: "" };
    expect(uploadTitle(u)).toBe("Mathematics · read aloud undone");
    expect(recordsLockedWords({ class: "JSS 1 A", state: "approved" })).toContain("sends the class back");
  });
});

describe("comments, attendance and ratings", () => {
  it("words how much is filled in and the scale", () => {
    expect(filledLine({ students: 32, days: 32, comments: 18, ratings: 18, done: 18, traits: 4, head: 0, head_typed: 0 })).toBe("Days present: 32 of 32 · comments: 18 of 32 · ratings: 18 of 32");
    expect(filledLine({ students: 3, days: 1, comments: 0, ratings: 0, done: 0, traits: 0, head: 0, head_typed: 0 })).toBe("Days present: 1 of 3 · comments: 0 of 3");
    expect(ratingScale()).toBe("1 Poor · 2 Fair · 3 Good · 4 Very good · 5 Excellent");
    expect(ratingScale(true)).toBe("1 Poor · 3 Good · 5 Excellent");
    expect(saveWords(0)).toBe("Save");
    expect(saveWords(1)).toBe("Save 1 change");
    expect(saveWords(3)).toBe("Save 3 changes");
  });
  it("checks days present", () => {
    expect(daysOf("")).toBeNull();
    expect(daysOf(" 58 ")).toBe(58);
    expect(daysOf("5.5")).toBeUndefined();
    expect(daysProblem("63", 62)).toBe("Only 62 days open");
    expect(daysProblem("62", 62)).toBe("");
    expect(daysProblem("x", 62)).toBe("Type a whole number of days");
    expect(daysProblem("", null)).toBe("");
    expect(missedWords(47, 62)).toBe("missed 15 days");
    expect(missedWords(58, 62)).toBe("");
    expect(missedWords(null, 62)).toBe("");
  });
  it("tells a changed record, a done one, and sends it", () => {
    const d = draftOf({ days_present: 58, comment: "Good", ratings: { Punctuality: 5 } });
    expect(d).toEqual({ days: "58", comment: "Good", ratings: { Punctuality: 5 } });
    expect(sameDraft(d, { ...d, comment: " Good " })).toBe(true);
    expect(sameDraft(d, { ...d, ratings: { Punctuality: 5, Neatness: 0 } })).toBe(true);
    expect(sameDraft(d, { ...d, ratings: { Punctuality: 4 } })).toBe(false);
    expect(draftDone(d, ["Punctuality"])).toBe(true);
    expect(draftDone(d, ["Punctuality", "Neatness"])).toBe(false);
    expect(editOf("s1", { days: "", comment: " Fine ", ratings: { Punctuality: 0, Neatness: 3 } })).toEqual({ student_id: "s1", days_present: null, comment: "Fine", ratings: { Neatness: 3 } });
  });
});

describe("checking and publishing (R5)", () => {
  const today = new Date("2026-12-10T12:00:00Z");
  it("words approved and published rows", () => {
    const a = { state: "approved" as const, approved_by: "Mrs Adeyemi", approved_at: "2026-12-04T10:12:00Z", published_by: "", published_at: null, sent_back_by: "", sent_back_at: null, sent_back_reason: "" };
    const row = { class_id: "c", class: "JSS 2A", students: 31, subjects: 7, in: 7, waiting: [], state: "approved" as const, approval: a, corrections: 0 };
    expect(classLine(row, today)).toBe("31 students · approved by Mrs Adeyemi, 4 Dec");
    expect(classLine({ ...row, state: "published", approval: { ...a, state: "published", published_at: "2026-12-02T09:00:00Z" }, corrections: 1 }, today)).toBe(
      "31 students · published 2 Dec · 1 correction waiting",
    );
    expect(dayLabel("2025-12-02T09:00:00Z", today)).toBe("2 Dec 2025");
  });
  it("matches the head's templates as the server does", () => {
    const t = [{ from: 70, to: 100, text: "Excellent." }, { from: 0, to: 69, text: "Work harder." }];
    expect(templateFor(t, 69.5)).toBe("Excellent.");
    expect(templateFor(t, 69.4)).toBe("Work harder.");
    expect(templateFor(t, null)).toBe("");
    expect(templatesProblem([{ from: "70", to: "100", text: "A" }, { from: "60", to: "70", text: "B" }])).toMatch(/overlaps/);
    expect(templatesProblem([{ from: "70", to: "100", text: " " }])).toBe("Give template 1 its comment.");
    expect(templatesProblem([{ from: "50", to: "40", text: "A" }])).toMatch(/lower to a higher/);
    expect(templatesProblem([{ from: "70", to: "100", text: "A" }, { from: "0", to: "69", text: "B" }])).toBe("");
  });
  it("reads a score as typed", () => {
    expect(scoreOf("", 40)).toBeNull();
    expect(scoreOf("39.5", 40)).toBe(39.5);
    expect(scoreOf("41", 40)).toBeUndefined();
    expect(scoreOf("1.234", 40)).toBeUndefined();
  });
  it("says what a change does", () => {
    const c: ResultChange = { student_id: "s", student: "Emeka Obi", subject_id: "m", subject: "Mathematics", scores: [{ assessment: "Exam", was: 45, now: 54 }],
      was_total: 72, now_total: 81, was_grade: "B", now_grade: "A", was_position: 2, now_position: 1, now_tied: true };
    expect(changeWords(c)).toBe("Exam 45 → 54 · total 72 → 81, grade B → A");
    expect(moveWords(c)).toBe("moves Emeka Obi from 2nd to 1st (tied)");
    expect(moveWords({ ...c, now_position: 2 })).toBe("");
    expect(correctionsLine([])).toBe("None");
    const sum = { changes: [c], more: 0, students: 1, positions: 2, records: [], record_students: 0 };
    expect(summaryWords(sum)).toBe("Exam 45 → 54 · total 72 → 81, grade B → A");
    const recs = [{ student_id: "a", student: "Ada", what: ["class teacher's comment"] }, { student_id: "b", student: "Bayo", what: ["days present", "class teacher's comment"] }];
    expect(summaryWords({ ...sum, records: recs, record_students: 2 })).toBe("Exam 45 → 54 · total 72 → 81, grade B → A · also changes the record of 2 students (class teacher's comment, days present)");
    expect(summaryWords({ ...sum, changes: [], students: 0, records: recs.slice(0, 1), record_students: 1 })).toBe("Changes the record of 1 student (class teacher's comment)");
  });
  it("finds what stands out in a class", () => {
    const st = (name: string, counted: number, passed: number, missed: string[] = []) => ({ student_id: name, name, admission_number: "", subjects: [], taken: counted, counted, passed,
      total: 0, average: 40, position: 2, grades: [], missed_exam: missed });
    const r: ClassScores = { assessments: [], pass_mark: 40, positions: true, average: 50, ranked: 2, passed_all: 0, missed_exam: 1,
      students: [st("Bola Ade", 6, 2), st("Kelechi Umeh", 5, 5, ["Mathematics"])],
      subjects: [{ subject_id: "b", name: "Basic Science", students: 32, average: 38.2, highest: 70, lowest: 10, passed: 13 }] };
    const outs = standOuts(r, { students: 32, days: 32, comments: 32, ratings: 32, done: 32, traits: 2, head: 3, head_typed: 3 });
    expect(outs.map((o) => o.title)).toEqual([
      "Basic Science: 19 of 32 failed", "Kelechi Umeh missed the Mathematics exam", "Bola Ade failed 4 of 6 subjects", "Class teacher's comments: 32 of 32", "Head's comments: 3 of 32"]);
    expect(outs[0]?.tone).toBe("danger");
    expect(outs[4]?.sub).toBe("The other 29 take your templates by average when you approve, unless you change them");
    const again = standOuts(r, { students: 32, days: 32, comments: 32, ratings: 32, done: 32, traits: 2, head: 3, head_typed: 3 }, { sentBack: true, waiting: ["First term"] });
    expect(again[0]?.title).toBe("First term not approved");
    expect(again[again.length - 1]?.title).toBe("3 head's comments typed before it was sent back");
  });
});

describe("report cards", () => {
  const day = (iso: string) => (iso.startsWith("2026-12-02") ? "2 Dec" : "13 Dec");
  it("says how many cards a class has and which were made again", () => {
    const c = { made: 24, remade: 0, made_at: "2026-12-02T10:00:00Z", students: {} };
    expect(classCardsLine("SS 1 Science", c, "2026-12-02T10:00:00Z", day)).toBe("24 cards, made when SS 1 Science was published on 2 Dec.");
    expect(classCardsLine("SS 1 Science", { ...c, remade: 1 }, null, day)).toBe(
      "24 cards, made when SS 1 Science was published. One was made again after a correction; the card it replaced now says so when checked.",
    );
  });
  it("lines a student's card", () => {
    const k = { id: "k", code: "7KQ4 29XM", reason: "correction" as const, made_at: "2026-12-13T11:02:00Z", replaced_at: null, average: 79, position: 2, of: 24, current: true };
    expect(cardLine(k, day, (n) => n.toFixed(1))).toBe("Made 13 Dec, after a correction was approved · 2nd of 24 · 79.0%");
    expect(cardLine({ ...k, reason: "published", position: 0, average: null }, day)).toBe("Made 13 Dec on publishing");
  });
  it("links a class's and a student's cards", () => {
    expect(classCardsURL("t", "c", true)).toBe("/v1/schools/results/terms/t/classes/c/report-cards?format=zip");
    expect(studentCardURL("t", "c", "s", "k")).toBe("/v1/schools/results/terms/t/classes/c/students/s/report-card?card=k");
  });
});

describe("the head's comments down the class", () => {
  const amina = { student_id: "a", name: "Amina Yusuf", head_template: "An excellent term." };
  const bola = { student_id: "b", name: "Bola Ade", head_template: "" };
  const chidinma = { student_id: "c", name: "Chidinma  Okafor", head_template: "A good term." };
  const students = [amina, bola, chidinma];
  it("opens the first student with no comment typed", () => {
    expect(firstToOpen(students, { a: "Well done.", b: "  ", c: "" })).toBe("b");
    expect(firstToOpen(students, { a: "x", b: "y", c: "z" })).toBeNull();
  });
  it("moves to the next student shown, and says Done on the last", () => {
    expect(nextStudent(students, "b")?.student_id).toBe("c");
    expect(nextStudent(students, "c")).toBeNull();
    expect(nextStudent(students, "gone")).toBeNull();
    expect(nextWords(chidinma)).toBe("Next: Chidinma");
    expect(nextWords(null)).toBe("Done");
  });
  it("says a row's comment, or where a blank one comes from", () => {
    expect(headRowLine(amina, " Well done. ")).toEqual({ text: "Well done.", quiet: false });
    expect(headRowLine(amina, "")).toEqual({ text: "from the template when you approve", quiet: true });
    expect(headRowLine(bola, "")).toEqual({ text: "No comment yet", quiet: true });
  });
});
