import { describe, expect, it } from "vitest";
import { canUndo, cardFromLeak, closedWords, leakKicker, leakLine, leakOutcome, moreLine, moreTitle, parseLeak, type LeakCard } from "./chatleak";
import { reopenedLine } from "./money";

const DETAIL = "a fee of ₦450 on ₦30,000 through paystack/main, where the agreed rate makes ₦300";
const fee: LeakCard = {
  leak_id: "l-1",
  kind: "fee",
  title: "₦150 more in fees than agreed",
  amount_kobo: 15000,
  detail: DETAIL,
  status: "open",
};

describe("the leak card", () => {
  it("reads its JSON, and nothing else", () => {
    expect(parseLeak(JSON.stringify(fee))?.kind).toBe("fee");
    expect(parseLeak(JSON.stringify({ more: 4, amount_kobo: 900 }))?.more).toBe(4);
    expect(parseLeak("not json")).toBeUndefined();
    expect(parseLeak(JSON.stringify({ amount_kobo: 1 }))).toBeUndefined();
  });

  it("says the leak in Money's words", () => {
    expect(leakKicker(fee)).toBe("Leak · Fee above the agreed rate");
    expect(leakLine(fee)).toBe("A fee of ₦450 on ₦30,000 through paystack/main, where the agreed rate makes ₦300.");
    expect(leakOutcome(fee)).toEqual({ open: true, label: "Open", tone: "plain" });
  });

  it("says how it was closed, by whom and when", () => {
    const now = new Date("2026-12-10T12:00:00Z");
    const closed = { ...fee, status: "recovered", recovered_kobo: 15000, closed_at: "2026-12-10T09:16:00Z", closed_by: "u-me" };
    expect(closedWords(closed, "u-me", now)).toBe("₦150 came back · closed by you, 10:16");
    expect(leakOutcome(closed)).toEqual({ open: false, label: "Recovered", tone: "lime" });
    expect(closedWords({ ...closed, status: "written_off", closed_by: "u-ada", closed_by_name: "Ada" }, "u-me", now)).toBe("Written off · closed by Ada, 10:16");
    expect(closedWords({ ...closed, status: "not_a_leak", closed_by: "u-x" }, "u-me", now)).toBe("Not a leak · closed by a member, 10:16");
    expect(closedWords({ ...closed, closed_at: "2026-12-09T17:05:00Z" }, "u-me", now)).toBe("₦150 came back · closed by you, Yesterday, 18:05");
    expect(closedWords({ ...fee, status: "resolved", closed_by: "system:leaks" }, "u-me", now)).toMatch(/^Closed by itself/);
    expect(closedWords(fee, "u-me", now)).toBe("");
  });

  it("can be undone for 24 hours after a person closed it", () => {
    const now = new Date("2026-12-10T12:00:00Z");
    const closed = { ...fee, status: "written_off", closed_at: "2026-12-09T12:30:00Z", closed_by: "u-me" };
    expect(canUndo(closed, now)).toBe(true);
    expect(canUndo({ ...closed, closed_at: "2026-12-09T11:59:00Z" }, now)).toBe(false);
    expect(canUndo({ ...closed, status: "resolved" }, now)).toBe(false);
    expect(canUndo(fee, now)).toBe(false);
  });

  it("follows Money's answer after a close or a reopen", () => {
    const closed = cardFromLeak(fee, { id: "l-1", kind: "fee", amount_kobo: 15000, detail: DETAIL, status: "not_a_leak", opened_at: "", closed_at: "2026-12-10T09:16:00Z", closed_by: "u-me" });
    expect(closed.status).toBe("not_a_leak");
    expect(closed.title).toBe(fee.title);
    const open = cardFromLeak(closed, { id: "l-1", kind: "fee", amount_kobo: 15000, detail: DETAIL, status: "open", opened_at: "" });
    expect(open.status).toBe("open");
    expect(open.closed_at).toBeUndefined();
  });

  it("stands for the leaks past the first three", () => {
    const more = { more: 4, amount_kobo: 1250000 };
    expect(moreTitle(more)).toBe("4 more leaks found");
    expect(moreTitle({ more: 1, amount_kobo: 100 })).toBe("1 more leak found");
    expect(moreLine(more)).toBe("₦12,500 in all. They are on Money, with the others.");
  });

  it("says on Money who reopened an open leak", () => {
    expect(reopenedLine({ status: "open", reopened_at: "2026-12-10T09:00:00Z", reopened_by: "u-me" }, new Map(), "u-me")).toBe("Reopened by you");
    expect(reopenedLine({ status: "recovered", reopened_at: "2026-12-10T09:00:00Z", reopened_by: "u-me" }, new Map(), "u-me")).toBe("");
  });
});
