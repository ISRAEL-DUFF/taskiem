import { describe, expect, it } from "vitest";
import {
  PART_MAX_SECS,
  doubtsNote,
  firstToRead,
  lastHeard,
  lastWords,
  mayRead,
  rowScore,
  scoresIn,
  scoresInLine,
  shouldCut,
  submitWords,
  submittable,
  typedScore,
  voiceUploadLine,
  type Reading,
} from "./readings";
import { voiceSeePath, voiceSeeWords, voiceWhere } from "./voice";
import type { ClassResult } from "./schoolresults";

const row = (id: string, name: string, value: number | null, over: Partial<Reading["rows"][number]> = {}) => ({ student_id: id, name, value, absent: false, heard: "", doubt: false, ...over });

const reading = (over: Partial<Reading> = {}): Reading => ({
  id: "r1",
  term_id: "t",
  term: "First term 2026/2027",
  class_id: "c",
  class: "SS 1 Science",
  subject_id: "m",
  subject: "Mathematics",
  assessment: "CA2",
  max: 10,
  state: "draft",
  saved_at: "2026-12-06T10:41:00Z",
  submitted_at: null,
  upload_id: null,
  by: { id: "u", name: "Mr Okon" },
  seconds: 38,
  parts: [{ seq: 1, seconds: 22, heard: "Amina Yusuf eight Bola Ade twelve Chidinma Okafor seven" }],
  rows: [row("a", "Amina Yusuf", 8, { heard: "eight" }), row("b", "Bola Ade", 12, { heard: "twelve", doubt: true }), row("c", "Chidinma Okafor", 7, { heard: "seven" }), row("k", "Kelechi Umeh", 6, { heard: "Chinedu", doubt: true })],
  next_student_id: null,
  doubts: [
    { id: "d1", kind: "over_max", student_id: "b", title: "Bola Ade: 12?", sub: "CA2 is out of 10 · heard “twelve”", choices: [{ label: "1.2", value: "1.2" }, { label: "10", value: "10" }] },
    { id: "d2", kind: "name", student_id: null, title: "“Chinedu”: not in SS 1 Science", sub: "heard last · 6", value: 6, choices: [{ label: "Kelechi Umeh", value: "k" }, { label: "Not in this class", value: "none" }] },
  ],
  can_submit: false,
  scores: 4,
  ...over,
});

describe("cutting a reading into parts", () => {
  it("cuts at a pause only after 8 seconds", () => {
    expect(shouldCut(5, 2000)).toBe(false);
    expect(shouldCut(7.9, 500)).toBe(false);
    expect(shouldCut(8, 399)).toBe(false);
    expect(shouldCut(8, 400)).toBe(true);
    expect(shouldCut(30, 1000)).toBe(true);
  });
  it("cuts at 55 seconds whatever is said", () => {
    expect(shouldCut(54.9, 0)).toBe(false);
    expect(shouldCut(PART_MAX_SECS, 0)).toBe(true);
  });
});

describe("doubts, then Submit", () => {
  it("waits while any doubt remains, then submits", () => {
    const r = reading();
    expect(submittable(r, 0)).toBe(false);
    expect(doubtsNote(r.doubts.length)).toMatch(/^Submit waits until both are settled/);
    expect(doubtsNote(1)).toMatch(/until it is settled/);
    expect(doubtsNote(3)).toMatch(/until all are settled/);
    // One settled: still waits.
    const one = reading({ doubts: r.doubts.slice(1) });
    expect(submittable(one, 0)).toBe(false);
    // Both settled: the server says it may go.
    const both = reading({ doubts: [], can_submit: true, rows: r.rows.map((x) => ({ ...x, doubt: false })) });
    expect(submittable(both, 0)).toBe(true);
    expect(submitWords(both.scores)).toBe("Submit 4 scores");
    expect(submitWords(1)).toBe("Submit 1 score");
  });
  it("waits for parts still being sent, and for a score", () => {
    const ok = reading({ doubts: [], can_submit: true });
    expect(submittable(ok, 1)).toBe(false);
    expect(submittable({ ...ok, scores: 0 }, 0)).toBe(false);
    expect(submittable({ ...ok, state: "submitted" }, 0)).toBe(false);
  });
  it("shows each row's score as the drawing does", () => {
    expect(rowScore({ value: 12, absent: false, doubt: true })).toBe("12?");
    expect(rowScore({ value: 7.5, absent: false, doubt: false })).toBe("7.5");
    expect(rowScore({ value: null, absent: true, doubt: false })).toBe("ABS");
    expect(rowScore({ value: null, absent: false, doubt: false })).toBe("—");
  });
  it("takes a typed score from 0 to the most", () => {
    expect(typedScore("7,5", 10)).toEqual({ value: 7.5 });
    expect(typedScore("11", 10)).toEqual({ error: "This one is out of 10: type 10 or less." });
    expect(typedScore("-1", 10)).toHaveProperty("error");
    expect(typedScore("seven", 10)).toHaveProperty("error");
    expect(typedScore("", 10)).toHaveProperty("error");
  });
});

describe("the register filling", () => {
  it("marks the last one heard: the last a part changed", () => {
    const before = reading().rows.map((x, i) => (i >= 2 ? { ...x, value: null, heard: "" } : x));
    expect(lastHeard(before, reading())).toBe("k");
    expect(lastHeard(reading().rows, reading({ next_student_id: "c" }))).toBe("b");
  });
  it("shows the last words heard", () => {
    expect(lastWords(reading())).toBe("…Bola Ade twelve Chidinma Okafor seven");
    expect(lastWords(reading(), 3)).toBe("…Chidinma Okafor seven");
    expect(lastWords(reading({ parts: [] }))).toBe("");
  });
});

describe("a subject's scores in", () => {
  const cls = (over: Partial<ClassResult> = {}) =>
    ({
      term: { id: "t", name: "First term", session_id: "s", session: "2026/2027", current: true },
      class_id: "c",
      class: "SS 1 Science",
      students: 2,
      state: "collecting",
      subjects: [{ subject_id: "m", name: "Mathematics", teacher: null, in: true, in_class_sheet: false, may_upload: true }],
      uploads: [
        { id: "u1", subject: "Mathematics", subjects: ["Mathematics"], file_name: "SS1 Maths.xlsx", by: "Mr Okon", at: "2026-12-01T09:00:00Z", students: 2, changes: [], kind: "sheet", note: "", student: "" },
        { id: "u2", subject: "Mathematics", subjects: ["Mathematics"], file_name: "CA2, read aloud", by: "Mr Okon", at: "2026-12-06T10:44:00Z", students: 2, changes: [], kind: "voice", note: "", student: "", reading_id: "r1", seconds: 38 },
      ],
      results: {
        assessments: [
          { name: "CA1", max: 10 },
          { name: "CA2", max: 10 },
          { name: "CA3", max: 10 },
        ],
        students: [
          { student_id: "a", subjects: [{ subject_id: "m", scores: [8, 8, null] }] },
          { student_id: "b", subjects: [{ subject_id: "m", scores: [9, 10, null] }] },
        ],
      },
      ...over,
    }) as unknown as ClassResult;
  it("counts each assessment and says where it came from", () => {
    const xs = scoresIn(cls(), "m");
    const when = (at: string) => at.slice(5, 10);
    expect(xs.map((x) => scoresInLine(x, when))).toEqual(["2 of 2 · from a sheet, 12-01", "2 of 2 · read aloud, 12-06", "none yet"]);
    expect(firstToRead(xs)).toBe("CA3");
  });
  it("offers Read the scores only to who may upload, while sheets are open", () => {
    expect(mayRead(cls(), { may_upload: true })).toBe(true);
    expect(mayRead(cls(), { may_upload: false })).toBe(false);
    expect(mayRead(cls({ state: "approved" }), { may_upload: true })).toBe(false);
    expect(mayRead(cls({ state: "published" }), { may_upload: true })).toBe(false);
  });
  it("lists a reading under Uploads with who, when and its length", () => {
    expect(voiceUploadLine({ by: "Mr Okon", at: "x", seconds: 38 }, () => "today 10:44")).toBe("Mr Okon · today 10:44 · 0:38");
  });
});

describe("school answers by voice", () => {
  it("opens the page the answer is about", () => {
    expect(voiceSeePath("school_debtors", "class=c1")).toBe("/schools/debtors?class=c1");
    expect(voiceSeePath("school_debtors")).toBe("/schools/debtors");
    // A level said ("JSS 2") opens every arm of it, never a class id.
    expect(voiceSeePath("school_debtors", "level=JSS 2")).toBe("/schools/debtors?level=JSS%202");
    expect(voiceSeePath("school_student", "id=s9")).toBe("/schools/students/s9");
    expect(voiceSeePath("school_students", "class=c1")).toBe("/schools?class=c1");
    expect(voiceSeePath("school_students")).toBe("/schools");
    expect(voiceSeePath("school_clearance", "class=c1")).toBe("/schools/clearance?class=c1");
    expect(voiceSeePath("school_clearance")).toBe("/schools/clearance");
    expect(voiceSeeWords("school_students")).toBe("See the students");
    expect(voiceSeeWords("school_clearance")).toBe("See Clearance");
    expect(voiceSeePath("school_payments")).toBe("/schools/payments");
    expect(voiceSeePath("school_results", "tab=to_check")).toBe("/schools/results?tab=to_check");
    expect(voiceSeePath("school_results", "class=c1&term=t1")).toBe("/schools/results/t1/c1");
    // The class opened by the head's words carries them, for "You said “…”".
    expect(voiceSeePath("school_results", "class=c1&term=t1", "approve JSS 1 results")).toBe("/schools/results/t1/c1?said=approve%20JSS%201%20results");
    expect(voiceSeePath("school_results", "tab=to_check", "approve JSS 1 results")).toBe("/schools/results?tab=to_check");
    expect(voiceSeeWords("school_results", "class=c1&term=t1")).toBe("Check the class");
  });
  it("says a recording on the school's pages was said at school", () => {
    expect(voiceWhere("/schools")).toBe("school");
    expect(voiceWhere("/schools/results/t/c")).toBe("school");
    expect(voiceWhere("/home")).toBe("web /home");
    expect(voiceWhere("/schoolsx")).toBe("web /schoolsx");
  });
});
