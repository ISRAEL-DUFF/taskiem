import { describe, expect, it } from "vitest";
import { channelWords, effectWords, familiesPlanLines, familiesToldLine, inResultsTab, noticeLine, publishTells, releaseWords, sessionWaitingWords, sessionLine, sessionPlace, sessionTop, studentFamilyWords, termShort, type FamilyNotice, type ResultsClassRow } from "./schoolresults";

const naira = (k: number) => `₦${(k / 100).toLocaleString("en-NG")}`;
const day = (iso: string) => (iso.startsWith("2026-12-02") ? "2 Dec" : iso.startsWith("2026-12-04") ? "4 Dec" : iso);
const notice = (over: Partial<FamilyNotice>): FamilyNotice => ({
  student_id: "s1",
  name: "Chidi Eze",
  state: "sent",
  channels: { whatsapp: 1 },
  nobody: false,
  told_at: "2026-12-02T10:02:00Z",
  released_at: null,
  released_reason: "",
  corrected_at: null,
  correction_untold: false,
  no_phone: false,
  balance_kobo: null,
  plan_state: "",
  reason: "",
  ...over,
});

describe("families (R7)", () => {
  it("says how a message went", () => {
    expect(channelWords({ whatsapp: 2 })).toBe("on WhatsApp");
    expect(channelWords({ sms: 1 })).toBe("by text");
    expect(channelWords({ whatsapp: 1, sms: 1 })).toBe("on WhatsApp and by text");
    expect(channelWords({ whatsapp: 1, telegram: 1, sms: 1 })).toBe("on WhatsApp, on Telegram and by text");
    expect(channelWords({})).toBe("");
  });

  it("says what publishing would tell families, leaving out what is none", () => {
    const lines = familiesPlanLines({ withhold: true, get: 28, held: 3, nobody: 1, nobody_names: ["Kemi Ojo"], families: 29 });
    expect(lines.map((l) => [l.tone, l.title])).toEqual([
      ["ok", "The families of 28 students get the result"],
      ["warn", "The families of 3 students are told to see the bursar"],
      ["danger", "The family of 1 student can't be reached"],
    ]);
    expect(lines[2]?.sub).toContain("Kemi Ojo");
    expect(familiesPlanLines({ withhold: false, get: 1, held: 0, nobody: 0, nobody_names: [], families: 1 }).map((l) => l.title)).toEqual(["The family of 1 student gets the result"]);
  });

  it("says what a published class's families were told", () => {
    const line = familiesToldLine("JSS 1A", { withhold: true, sent: 28, held: 3, released: 1, nobody: 0, rows: [] }, "2026-12-02T10:02:00Z", day);
    expect(line).toBe(
      "Told when JSS 1A was published on 2 Dec: the families of 28 students were sent the result, and the families of 4 students were told to see the bursar, as the school holds results back until fees are cleared. 1 of those has been sent the result since. Each held result goes by itself once the student is cleared: paid, on a plan in good standing, or by an override.",
    );
    expect(familiesToldLine("JSS 1A", { withhold: false, sent: 2, held: 0, released: 0, nobody: 0, rows: [] }, null, day)).toBe("Told when JSS 1A was published: every family was sent the result.");
    expect(familiesToldLine("JSS 1A", { withhold: true, sent: 0, held: 0, released: 0, nobody: 0, rows: [] }, null, day)).toContain("No family has been told");
    // None reached: no family is said to be sent it.
    const lost = (id: string) => notice({ student_id: id, nobody: true, channels: {} });
    expect(familiesToldLine("JSS 1A", { withhold: false, sent: 2, held: 0, released: 0, nobody: 2, rows: [lost("a"), lost("b")] }, null, day)).toBe(
      "No family was sent the result when JSS 1A was published. The families of 2 students could not be reached.",
    );
    // Reached with the result, not with its correction: sent it all the same.
    expect(familiesToldLine("JSS 1A", { withhold: false, sent: 1, held: 0, released: 0, nobody: 1, rows: [notice({ nobody: true, correction_untold: true })] }, null, day)).toBe(
      "Told when JSS 1A was published: every family was sent the result.",
    );
  });

  it("says a held, a released and an unreached family's line", () => {
    expect(noticeLine(notice({ state: "held", balance_kobo: 4_500_000 }), naira, day)).toBe("₦45,000 left · told to see the bursar 2 Dec, on WhatsApp");
    expect(noticeLine(notice({ state: "held", balance_kobo: 1_250_000, plan_state: "arrears", channels: { sms: 1 } }), naira, day)).toBe(
      "₦12,500 left on a plan that is behind · told to see the bursar 2 Dec, by text",
    );
    expect(noticeLine(notice({ state: "held", reason: "no_invoice", balance_kobo: 0 }), naira, day)).toContain("Not invoiced yet");
    expect(noticeLine(notice({ state: "released", released_at: "2026-12-04T09:00:00Z", released_reason: "paid" }), naira, day)).toBe("Sent 4 Dec (paid in full), on WhatsApp");
    expect(noticeLine(notice({ nobody: true, no_phone: true, channels: {} }), naira, day)).toBe("Not reached: no guardian's phone on file");
    expect(noticeLine(notice({ nobody: true, channels: {} }), naira, day)).toBe("Not reached: the message could not be sent; it is tried again by itself");
    expect(noticeLine(notice({ nobody: true, correction_untold: true }), naira, day)).toContain("not told it was corrected");
  });

  it("words the student page's Family card", () => {
    const held = studentFamilyWords(notice({ state: "held", balance_kobo: 4_500_000 }), "Chidi", naira, day);
    expect(held.title).toBe("Held: fees not cleared");
    expect(held.sub).toBe("₦45,000 is left to pay for the term. The family was told on 2 Dec, on WhatsApp, to see the bursar.");
    expect(held.more).toContain("once Chidi is cleared");
    expect(studentFamilyWords(notice({}), "Chidi", naira, day).title).toBe("Sent to the family");
    const corrected = studentFamilyWords(notice({ corrected_at: "2026-12-04T09:00:00Z" }), "Chidi", naira, day);
    expect(corrected.sub).toContain("told on 4 Dec that it was corrected");
    const untold = studentFamilyWords(notice({ corrected_at: "2026-12-04T09:00:00Z", nobody: true, correction_untold: true, no_phone: true }), "Chidi", naira, day);
    expect(untold.title).toBe("Not told of the correction");
    expect(untold.sub).not.toContain("They were told");
    expect(studentFamilyWords(notice({ state: "released", released_at: "2026-12-04T09:00:00Z", released_reason: "override" }), "Chidi", naira, day).sub).toContain("cleared by override");
  });
});

describe("what is said before a press that messages families", () => {
  it("counts them", () => {
    expect(publishTells(12)).toBe("12 families are messaged at once. This can't be undone.");
    expect(publishTells(0)).toBe("No family can be messaged.");
    expect(effectWords({ cards: 1, families: 1, unreached: 0 })).toBe("1 new report card is made, and 1 family is messaged at once, as its child's own result changes. The head's comment stays as it is: read it again beside the new average. This can't be undone.");
    expect(effectWords({ cards: 2, families: 0, unreached: 1 })).toBe("2 new report cards are made, and no family is messaged. 1 family can't be reached. The head's comment stays as it is: read it again beside the new average. This can't be undone.");
    expect(releaseWords({ results: 6, families: 5, unreached: 1 })).toBe("5 families are sent 6 held results at once, whatever they owe. 1 family can't be reached. This can't be undone.");
  });
  it("puts a class under the tabs the phone does", () => {
    const row = (state: string, corrections = 0) => ({ state, corrections }) as ResultsClassRow;
    expect(inResultsTab(row("approved"), "to_check")).toBe(true);
    expect(inResultsTab(row("approved"), "done")).toBe(false);
    expect(inResultsTab(row("published", 1), "to_check")).toBe(true);
    expect(inResultsTab(row("published"), "to_check")).toBe(false);
    expect(inResultsTab(row("not_started"), "collecting")).toBe(true);
  });
  it("says which terms the session leaves out", () => {
    expect(sessionWaitingWords([])).toBe("");
    expect(sessionWaitingWords(["First term"], "JSS 1A")).toBe(
      "First term is not approved yet for all of JSS 1A. Its scores are left out of the session's averages and places, and off report cards, until it is.",
    );
  });
});

describe("the session (R8)", () => {
  const terms = ["First term", "Second term", "Third term"];
  const st = (averages: (number | null)[], position?: number, tied?: boolean) => ({ student_id: "s", name: "Amina Yusuf", averages, average: 69.6, position, tied });
  it("says each term's average, and when a student joined late", () => {
    expect(termShort("Second term")).toBe("Second");
    expect(sessionLine(st([72.4, 70.6, 76.8]), terms)).toBe("First 72.4 · Second 70.6 · Third 76.8");
    expect(sessionLine(st([null, 64.1, 67.9]), terms)).toBe("Second 64.1 · Third 67.9 · joined in Second term");
    expect(sessionLine(st([72, null, 76]), terms)).toBe("First 72.0 · Third 76.0");
  });
  it("places a student in the session, and finds its top", () => {
    const session = { terms, average: 60.8, ranked: 2, students: [st([1, 2, 3], 1), { ...st([1, 2, 3], 2, true), student_id: "t" }], subjects: [], waiting: [] };
    expect(sessionPlace(session, "t")).toBe("2nd (tied) in the session");
    expect(sessionPlace(session, "nobody")).toBe("");
    expect(sessionPlace(null, "t")).toBe("");
    expect(sessionTop(session)?.student_id).toBe("s");
  });
});
