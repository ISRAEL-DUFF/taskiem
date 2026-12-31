import { describe, expect, it } from "vitest";
import type { OpsPlanRow } from "./client";
import { invoiceStatus, lastMonths, nextWords, payingWords, paymentWords, unpaidWords } from "./invoices";

const now = new Date("2026-12-29T10:00:00Z");
const later = "2027-01-05T10:00:00Z";
const before = "2026-12-20T10:00:00Z";

describe("what businesses pay Taskiem", () => {
  it("says who pays, and what that is a month", () => {
    const c = (status: string, n: number, monthly_kobo: number) => ({ status, plan_id: "p", plan: "P", n, monthly_kobo });
    expect(payingWords([])).toBe("No business pays.");
    expect(payingWords([c("active", 1, 1_500_000), c("past_due", 2, 9), c("degraded", 1, 9), c("trial", 4, 9), c("cancelled", 8, 9)])).toBe("1 business pays ₦15,000 a month before VAT. 3 not paid, 4 on trial.");
    expect(payingWords([c("active", 2, 100), c("active", 3, 200)])).toBe("5 businesses pay ₦3 a month before VAT.");
  });
  it("tells an invoice nobody owes from one that is late", () => {
    expect(invoiceStatus({ status: "open", begun: true, due_at: before }, now).word).toBe("Not finished");
    expect(invoiceStatus({ status: "open", begun: false, due_at: before }, now)).toEqual({ word: "Overdue", tone: "danger" });
    expect(invoiceStatus({ status: "open", begun: false, due_at: later }, now).word).toBe("Owed");
    expect(invoiceStatus({ status: "void", begun: false, due_at: before }, now).word).toBe("Cancelled");
  });
  it("says what an unpaid plan has stopped, and what it will", () => {
    expect(unpaidWords({ paused_at: later, orders_stop_at: later }, now)).toMatch(/^Unless it pays, its automation stops .* and customers’ orders stop /);
    expect(unpaidWords({ paused_at: before, orders_stop_at: later }, now)).toMatch(/^Its automation has stopped\. Unless it pays, customers’ orders stop /);
    expect(unpaidWords({ paused_at: before, orders_stop_at: before }, now)).toMatch(/orders have stopped/);
    expect(unpaidWords({ paused_at: null, orders_stop_at: null }, now)).toBe("");
  });
  it("says what comes next for a plan", () => {
    const p = { status: "active", period_end: later, next_plan: "Growth", ends: false } as OpsPlanRow;
    expect(nextWords(p, now)).toMatch(/^Pays again .*, for Growth\.$/);
    expect(nextWords({ ...p, ends: true }, now)).toMatch(/^Ends /);
    expect(nextWords({ ...p, status: "comped", comp_until: null }, now)).toBe("Free with no end.");
  });
  it("counts months by Lagos, over a new year", () => {
    expect(lastMonths(new Date("2026-12-31T23:30:00Z"), 3)).toEqual(["2027-01", "2026-12", "2026-11"]);
  });
  it("says how a payment went", () => {
    expect(paymentWords({ status: "success", method: "authorization", provider: "paystack", channel: "card" })).toBe("Paid, by its saved card at Paystack");
    expect(paymentWords({ status: "pending", method: "checkout", provider: "flutterwave", channel: "" })).toBe("Not finished, by the payment page at Flutterwave");
  });
});
