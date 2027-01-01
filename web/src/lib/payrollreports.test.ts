import { describe, expect, it } from "vitest";
import { byMonth, dueWords, noPasskey, peopleWords, scheduleIcon, scheduleSub, scheduleTone, schedulesToPay, scopeWords, type PayrollSchedule } from "./payrollreports";

const s = (over: Partial<PayrollSchedule>): PayrollSchedule => ({
  id: "x",
  run_id: "r",
  kind: "paye",
  title: "Tax (PAYE)",
  to: "Lagos State Internal Revenue Service",
  period: "2026-11",
  period_words: "November 2026",
  total_kobo: 100,
  people: 3,
  state: "to_pay",
  state_words: "To pay",
  ...over,
});

describe("tax and pension schedules", () => {
  it("groups schedules by payroll month, keeping their order", () => {
    const months = byMonth([s({ id: "a" }), s({ id: "b", kind: "pension" }), s({ id: "c", period: "2026-10", period_words: "October 2026" })]);
    expect(months.map((m) => [m.words, m.schedules.map((x) => x.id)])).toEqual([
      ["November 2026", ["a", "b"]],
      ["October 2026", ["c"]],
    ]);
    expect(byMonth([])).toEqual([]);
  });

  it("says when and for how many", () => {
    expect(scheduleSub(s({ when: "Due 10 Dec" }))).toBe("Due 10 Dec · 3 people");
    expect(scheduleSub(s({ state: "preparing", state_words: "Being prepared", people: 1 }))).toBe("Being prepared · 1 person");
    expect(peopleWords(2)).toBe("2 people");
  });

  it("tints to pay amber and paid green", () => {
    expect(scheduleTone(s({}))).toBe("warn");
    expect(scheduleTone(s({ state: "paid" }))).toBe("ok");
    expect(scheduleTone(s({ state: "preparing" }))).toBe("muted");
    expect(scheduleIcon("pension")).toBe("members");
    expect(scheduleIcon("paye")).toBe("reports");
  });

  it("adds up what is still to pay, by kind, and says when the first is due", () => {
    const got = schedulesToPay([
      s({ id: "a", when: "Due 10 Dec", total_kobo: 900 }),
      s({ id: "b", kind: "pension", title: "Pension", when: "Due 7 Dec", total_kobo: 300 }),
      s({ id: "c", when: "Due 10 Nov 2026", period: "2026-10", total_kobo: 100 }),
      s({ id: "d", state: "paid", when: "Paid 9 Nov", total_kobo: 5000 }),
      s({ id: "e", state: "preparing", total_kobo: 70 }),
    ]);
    expect(got).toEqual({ total_kobo: 1300, kinds: [{ title: "Tax (PAYE)", kobo: 1000 }, { title: "Pension", kobo: 300 }], due: "first due 10 Nov 2026" });
    expect(schedulesToPay([s({ period: "2026-12", when: "Due 10 Jan 2027" }), s({ when: "Due 10 Dec" })]).due).toBe("first due 10 Dec");
    expect(schedulesToPay([s({ when: "Due 10 Dec" })]).due).toBe("due 10 Dec");
    expect(schedulesToPay([])).toEqual({ total_kobo: 0, kinds: [], due: "" });
    expect(dueWords("first due 7 Dec")).toBe("First due 7 Dec");
  });

  it("knows the refusal of somebody with no passkey", () => {
    expect(noPasskey("bad request: you have no passkey; add one in your account settings")).toBe(true);
    expect(noPasskey("Your browser stopped this.")).toBe(false);
  });

  it("asks an owner to reconnect when Payrolla doesn't allow reports", () => {
    expect(scopeWords("scope_required", true)).toEqual({ reconnect: true });
    expect(scopeWords("scope_required", false)).toEqual({ reconnect: false });
    expect(scopeWords("reconnect", true)).toBeNull();
  });
});
