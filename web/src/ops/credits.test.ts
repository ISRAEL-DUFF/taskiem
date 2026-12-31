import { expect, test } from "vitest";
import type { OpsCredit, OpsInvoiceView } from "./client";
import { creditWords, emailKind, emailTo, noteTotal } from "./credits";

test("to how many an email went", () => {
  expect(emailTo({ to: null })).toBe("");
  expect(emailTo({ to: 0 })).toContain("Nobody");
  expect(emailTo({ to: 1 })).toBe("1 address");
  expect(emailTo({ to: 3 })).toBe("3 addresses");
  expect(emailKind("past_due")).toBe("Payment is due");
  expect(emailKind("some_new")).toBe("some new");
});

test("what was given back", () => {
  const c = { way: "note" as const, subtotal_kobo: 2_000_00, vat_kobo: 150_00, total_kobo: 2_150_00, number: "TKM-CN-2026-000001" };
  expect(creditWords(c)).toBe("₦2,150 as money, ₦150 of it VAT");
  expect(creditWords({ ...c, way: "next" })).toContain("₦2,000 in credit");
});

test("a note's VAT adds up with those before it", () => {
  const view = (credits: Partial<OpsCredit>[]) => ({ invoice: { vat_rate_bp: 750 }, given: { credits } }) as unknown as OpsInvoiceView;
  expect(noteTotal(view([]), 100)).toBe(108); // 7.5 kobo goes up
  expect(noteTotal(view([{ way: "note", subtotal_kobo: 100, vat_kobo: 8 }]), 100)).toBe(107);
  expect(noteTotal(view([{ way: "next", subtotal_kobo: 100, vat_kobo: 0 }]), 100)).toBe(108);
});
