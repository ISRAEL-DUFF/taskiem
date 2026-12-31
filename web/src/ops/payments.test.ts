import { expect, test } from "vitest";
import { koboOf, maySayEnd, moneyIn, owedWords, paymentStatus, refundWords } from "./payments";

test("how a payment stands", () => {
  const p = { status: "success", owed_kobo: 0, refunded_kobo: 0, refund_state: null };
  expect(paymentStatus(p).word).toBe("Paid");
  expect(paymentStatus({ ...p, owed_kobo: 5 }).word).toBe("To send back");
  expect(paymentStatus({ ...p, owed_kobo: 5, refund_state: "failed" }).word).toBe("Refund did not go");
  expect(paymentStatus({ ...p, refunded_kobo: 5, refund_state: "sent" }).word).toBe("Going back");
  expect(paymentStatus({ ...p, refunded_kobo: 5, refund_state: "done" }).word).toBe("Sent back");
  expect(paymentStatus({ ...p, refunded_kobo: 5, refund_state: "unknown" }).tone).toBe("danger");
});

test("why money is owed back", () => {
  const inv = { number: "TKM-1", total_kobo: 1_000_00 };
  expect(owedWords({ status: "mismatch", paid_kobo: 900_00, applied_kobo: 0, currency: "NGN" }, inv)).toContain("brought ₦900");
  expect(owedWords({ status: "success", paid_kobo: 1_100_00, applied_kobo: 1_000_00, currency: "NGN" }, inv)).toContain("brought more");
  expect(owedWords({ status: "success", paid_kobo: 1_000_00, applied_kobo: 800_00, currency: "NGN" }, inv)).toContain("credit note");
  expect(owedWords({ status: "success", paid_kobo: 1_000_00, applied_kobo: 0, currency: "NGN" }, inv)).toContain("cancelled, or another");
  expect(moneyIn(12_50, "USD")).toBe("12.50 USD");
});

test("a refund, and who says how it ended", () => {
  expect(refundWords({ way: "provider", state: "failed", says: "paystack: the payment company refused it: Insufficient balance" }).more).toBe("The payment company says: Insufficient balance");
  expect(refundWords({ way: "provider", state: "sent", says: "needs-attention" }).word).toBe("Needs a person");
  const now = Date.parse("2026-12-29T12:00:00Z");
  expect(maySayEnd({ state: "sent", at: "2026-12-29T11:00:00Z" }, now)).toBe(false);
  expect(maySayEnd({ state: "sent", at: "2026-12-28T11:00:00Z" }, now)).toBe(true);
  expect(maySayEnd({ state: "unknown", at: "2026-12-29T11:00:00Z" }, now)).toBe(true);
  expect(maySayEnd({ state: "done", at: "2026-12-01T11:00:00Z" }, now)).toBe(false);
});

test("an amount typed", () => {
  expect(koboOf("₦1,500.50")).toBe(150050);
  expect(koboOf("19.99")).toBe(1999);
  for (const x of ["", "abc", "-5", "1.234"]) expect(koboOf(x)).toBe(0);
});
