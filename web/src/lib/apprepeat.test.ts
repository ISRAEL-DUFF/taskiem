import { describe, expect, it } from "vitest";
import { agreeFacts, agreeFigure, agreementLine, bizAgreementWords, planAgreement, planCovers, planDates, planFirst, planLine, planWords, soon, type AppPlan } from "./apprepeat";

const month = (amount: number, day = 0, first = ""): AppPlan => ({ name: "m", for: "Monthly plan", by: "date", amount_kobo: amount, every: "month", months: 12, day, first });

// The same as engine/bizapps/repeat_test.go's TestRepeatDates.
const CASES: [string, AppPlan, string, number, string, number, string, { often: string; on?: string }][] = [
  ["the day they joined", month(1_500_000), "2027-01-15", 12, "2027-01-15 2027-02-15 2027-03-15 2027-12-15", 1_500_000, "2027-02-14", { often: "Every month", on: "on the 15th" }],
  ["joined on the 31st", month(1_500_000), "2027-01-31", 12, "2027-01-31 2027-02-28 2027-03-31 2027-12-31", 1_500_000, "2027-02-27", { often: "Every month", on: "on the 31st" }],
  ["the days left", month(1_500_000, 1, "days_left"), "2027-01-15", 12, "2027-01-15 2027-02-01 2027-03-01 2027-12-01", 820_000, "2027-01-31", { often: "Every month", on: "on the 1st" }],
  ["the full price", month(1_500_000, 1, "full"), "2027-01-15", 12, "2027-01-15 2027-02-01 2027-03-01 2027-12-01", 1_500_000, "2027-01-31", { often: "Every month", on: "on the 1st" }],
  ["joined on the day itself", month(1_500_000, 1, "days_left"), "2027-02-01", 12, "2027-02-01 2027-03-01 2027-04-01 2028-01-01", 1_500_000, "2027-02-28", { often: "Every month", on: "on the 1st" }],
  ["the last day for everyone", month(310_000, 31, "days_left"), "2027-02-10", 12, "2027-02-10 2027-02-28 2027-03-31 2027-12-31", 190_000, "2027-02-27", { often: "Every month", on: "on the 31st" }],
  ["every Friday", { name: "w", by: "date", amount_kobo: 500_000, every: "week", months: 1, day: 5 }, "2027-01-13", 6, "2027-01-13 2027-01-15 2027-01-22 2027-02-12", 500_000, "2027-01-14", { often: "Every Friday" }],
  ["a week from the day they joined", { name: "w", by: "date", amount_kobo: 500_000, every: "week", months: 12 }, "2027-01-15", 53, "2027-01-15 2027-01-22 2027-01-29 2028-01-14", 500_000, "2027-01-21", { often: "Every Friday" }],
  ["a term", { name: "t", by: "ask", amount_kobo: 8_500_000, every: "term", months: 12, day: 1 }, "2027-01-20", 4, "2027-01-20 2027-04-01 2027-07-01 2027-10-01", 0, "2027-03-31", { often: "Once a term" }],
  ["the company says the first", { name: "g", by: "ask", amount_kobo: 2_000_000, every: "month", months: 3, first_kobo: 1_500_000 }, "2027-01-15", 3, "2027-01-15 2027-02-15 2027-03-15 2027-03-15", 1_500_000, "2027-02-14", { often: "Once a month" }],
];

describe("a repeated payment's dates, as the server counts them", () => {
  for (const [name, p, joined, n, days, first, covers, words] of CASES)
    it(name, () => {
      const d = planDates(p, joined);
      expect(d).toHaveLength(n);
      expect([...d.slice(0, 3), d.at(-1)].join(" ")).toBe(days);
      expect(planFirst(p, joined)).toBe(first);
      expect(planCovers(p, joined, 0)).toBe(covers);
      expect(planWords(p, joined)).toEqual(words);
    });
});

describe("what someone is asked to agree to", () => {
  const app = { handle: "fitzone", name: "FitZone" };
  const said = (p: AppPlan) => {
    const g = planAgreement(p, app, "2027-01-15");
    return [...agreeFigure(g), ...agreeFacts(g, "2027-01-15").map((x) => `${x.label}: ${x.value}`)];
  };
  it("the same each month", () => {
    expect(said(month(1_500_000))).toEqual(["₦15,000", "Every month, on the 15th", "First payment: Today", "Next: 15 February", "Last: 15 December 2027", "From: Taskiem wallet"]);
  });
  it("only the days left first", () => {
    expect(said(month(1_500_000, 1, "days_left"))).toEqual(["₦8,200 today", "Then ₦15,000 on the 1st of every month", "Today pays for: 15 to 31 January", "Next: ₦15,000 on 1 February", "Last: 1 December 2027", "From: Taskiem wallet"]);
  });
  it("up to a most, when the company asks", () => {
    expect(said({ name: "g", by: "ask", amount_kobo: 2_000_000, every: "month", months: 11, first_kobo: 1_500_000 })).toEqual(["Up to ₦20,000", "Once a month, until 14 December 2027", "First payment: ₦15,000 today", "After that: What FitZone asks for", "From: Taskiem wallet"]);
  });
  it("its row, for the company", () => {
    expect(planLine(month(1_500_000, 1))).toBe("₦15,000 every month, on the 1st");
    expect(planLine({ name: "w", by: "date", amount_kobo: 500_000, every: "week", day: 5 })).toBe("₦5,000 every Friday");
    expect(planLine({ name: "w", by: "ask", amount_kobo: 500_000, every: "term" })).toBe("Up to ₦5,000 once a term, when your system asks");
  });
});

it("says when, and how one stands", () => {
  expect([soon("2027-02-14", "2027-02-14"), soon("2027-02-15", "2027-02-14"), soon("2027-03-15", "2027-02-14")]).toEqual(["today", "tomorrow", "on 15 March"]);
  const g = { ...planAgreement(month(1_500_000), { handle: "f", name: "FitZone" }, "2027-01-15"), state: "ended", ended_why: "stopped", ended_at: "2027-02-01T23:30:00Z" };
  expect(agreementLine(g, "2027-02-14")).toBe("You stopped it on 2 February");
  const b = { agreement: "agr_1", ref: "m-1", customer: "tc_1", for: "Gym", by: "date", amount_kobo: 1, every: "month", status: "active", agreed_at: "", last: "2027-12-15", paid_kobo: 0, paid_times: 0 };
  expect(bizAgreementWords({ ...b, next: { ref: "x", on: "2027-02-15", amount_kobo: 1_500_000, status: "unpaid", why: "no_money" } })).toBe("Not paid yet: too little in their wallet. We try again");
  expect(bizAgreementWords({ ...b, next: { ref: "x", on: "2027-02-15", amount_kobo: 1_500_000, status: "planned" } })).toBe("Next: ₦15,000 on 15 February");
});
