import { describe, expect, it } from "vitest";
import { channelWords, familiesPlanLines, familiesToldLine, noticeLine, sessionLine, sessionPlace, sessionTop, studentFamilyWords, termShort, type FamilyNotice } from "./schoolresults";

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
    const lines = familiesPlanLines({ withhold: true, get: 28, held: 3, nobody: 1, nobody_names: ["Kemi Ojo"] });
    expect(lines.map((l) => [l.tone, l.title])).toEqual([
      ["ok", "28 families get the result"],
      ["warn", "3 families are told to see the bursar"],
      ["danger", "1 family can't be reached"],
    ]);
    expect(lines[2]?.sub).toContain("Kemi Ojo");
    expect(familiesPlanLines({ withhold: false, get: 1, held: 0, nobody: 0, nobody_names: [] }).map((l) => l.title)).toEqual(["1 family gets the result"]);
  });

  it("says what a published class's families were told", () => {
    const line = familiesToldLine("JSS 1A", { withhold: true, sent: 28, held: 3, released: 1, nobody: 1, rows: [] }, "2026-12-02T10:02:00Z", day);
    expect(line).toBe(
      "Told when JSS 1A was published on 2 Dec: 28 families were sent the result, and 4 were told to see the bursar, as the school holds results back until fees are cleared. 1 of those has been sent the result since. Each held result goes by itself once the student is cleared: paid, on a plan in good standing, or by an override.",
    );
    expect(familiesToldLine("JSS 1A", { withhold: false, sent: 2, held: 0, released: 0, nobody: 0, rows: [] }, null, day)).toBe("Told when JSS 1A was published: every family was sent the result.");
    expect(familiesToldLine("JSS 1A", { withhold: true, sent: 0, held: 0, released: 0, nobody: 0, rows: [] }, null, day)).toContain("No family has been told");
  });

  it("says a held, a released and an unreached family's line", () => {
    expect(noticeLine(notice({ state: "held", balance_kobo: 4_500_000 }), naira, day)).toBe("₦45,000 left · told to see the bursar 2 Dec, on WhatsApp");
    expect(noticeLine(notice({ state: "held", balance_kobo: 1_250_000, plan_state: "arrears", channels: { sms: 1 } }), naira, day)).toBe(
      "₦12,500 left on a plan that is behind · told to see the bursar 2 Dec, by text",
    );
    expect(noticeLine(notice({ state: "held", reason: "no_invoice", balance_kobo: 0 }), naira, day)).toContain("Not invoiced yet");
    expect(noticeLine(notice({ state: "released", released_at: "2026-12-04T09:00:00Z", released_reason: "paid" }), naira, day)).toBe("Sent 4 Dec (paid in full), on WhatsApp");
    expect(noticeLine(notice({ nobody: true, channels: {} }), naira, day)).toBe("No guardian could be reached: no phone on file");
  });

  it("words the student page's Family card", () => {
    const held = studentFamilyWords(notice({ state: "held", balance_kobo: 4_500_000 }), "Chidi", naira, day);
    expect(held.title).toBe("Held: fees not cleared");
    expect(held.sub).toBe("₦45,000 is left to pay for the term. The family was told on 2 Dec, on WhatsApp, to see the bursar.");
    expect(held.more).toContain("once Chidi is cleared");
    expect(studentFamilyWords(notice({}), "Chidi", naira, day).title).toBe("Sent to the family");
    const corrected = studentFamilyWords(notice({ corrected_at: "2026-12-04T09:00:00Z" }), "Chidi", naira, day);
    expect(corrected.sub).toContain("told on 4 Dec that it was corrected");
    expect(studentFamilyWords(notice({ state: "released", released_at: "2026-12-04T09:00:00Z", released_reason: "override" }), "Chidi", naira, day).sub).toContain("cleared by override");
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
    const session = { terms, average: 60.8, ranked: 2, students: [st([1, 2, 3], 1), { ...st([1, 2, 3], 2, true), student_id: "t" }], subjects: [] };
    expect(sessionPlace(session, "t")).toBe("2nd (tied) in the session");
    expect(sessionPlace(session, "nobody")).toBe("");
    expect(sessionPlace(null, "t")).toBe("");
    expect(sessionTop(session)?.student_id).toBe("s");
  });
});
