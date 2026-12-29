// The words of giving some of an invoice back, and of the emails about a
// plan (docs/operator-console.md#credit-notes).

import type { OpsBillingEmail, OpsCredit, OpsInvoiceView } from "./client";
import { naira } from "../lib/invoices";

export const EMAIL_KINDS = [
  { value: "", label: "All" },
  { value: "reminders", label: "Reminders" },
  { value: "papers", label: "Invoices sent again, credit notes" },
  { value: "nobody", label: "Reached nobody" },
] as const;

const KIND: Record<string, string> = {
  past_due: "Payment is due",
  degraded: "The plan is paused",
  orders_soon: "Orders stop soon",
  reminder: "Reminder from staff",
  recovered: "Paid, all is back on",
  cancelled: "The plan has ended",
  staff_change: "Changed by staff",
  invoice_copy: "An invoice, sent again",
  credit_note: "A credit note",
};

export const emailKind = (kind: string) => KIND[kind] ?? kind.replaceAll("_", " ");

/** To how many an email went; nothing is said of those from before it was counted. */
export function emailTo(e: Pick<OpsBillingEmail, "to">): string {
  if (e.to === null) return "";
  if (e.to === 0) return "Nobody: no owner has an email address";
  return e.to === 1 ? "1 address" : `${e.to} addresses`;
}

/** What a credit gave back, and how. */
export function creditWords(c: Pick<OpsCredit, "way" | "subtotal_kobo" | "vat_kobo" | "total_kobo" | "number">): string {
  return c.way === "note" ? `${naira(c.total_kobo)} as money, ${naira(c.vat_kobo)} of it VAT` : `${naira(c.subtotal_kobo)} in credit, off the next invoice before VAT`;
}

/** VAT as Taskiem works it out: half a kobo and more goes up. */
export const vatOf = (kobo: number, bp: number) => (kobo > 0 && bp > 0 ? Math.floor((kobo * bp + 5000) / 10000) : 0);

/** What a credit note of so much before VAT sends back: all of an invoice's
 * notes together have the VAT that one of their sum would. */
export function noteTotal(d: Pick<OpsInvoiceView, "invoice" | "given">, kobo: number): number {
  const notes = d.given.credits.filter((c) => c.way === "note");
  const before = notes.reduce((a, c) => a + c.subtotal_kobo, 0);
  return kobo + vatOf(before + kobo, d.invoice.vat_rate_bp) - notes.reduce((a, c) => a + c.vat_kobo, 0);
}
