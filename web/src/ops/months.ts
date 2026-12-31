// The words of a month's end (docs/operator-console.md#month-end).

import { naira } from "../lib/invoices";
import { many } from "./business";
import type { OpsMonth, OpsSales, OpsTakings } from "./client";
import { monthWords } from "./costs";
import { moneyIn } from "./payments";

/** ₦1,234, or −₦1,234 for what is taken away. */
export const signed = (kobo: number) => (kobo < 0 ? `−${naira(-kobo)}` : naira(kobo));

/** The rows of a month's papers; what is not there at all is left out. */
export function saleRows(s: OpsSales) {
  return [
    { label: "Invoices", ...s.invoices },
    { label: "Invoices cancelled", ...s.cancelled },
    { label: "Credit notes", ...s.notes },
  ].filter((r) => r.n > 0);
}

export const companyWords = (provider: string) => (provider === "hand" ? "By hand, from our bank" : provider.charAt(0).toUpperCase() + provider.slice(1));

/** What came in less what went back. */
export const leftWords = (t: OpsTakings) => (t.in_kobo + t.back_kobo < 0 ? "−" : "") + moneyIn(Math.abs(t.in_kobo + t.back_kobo), t.currency);

/** How a month stands. */
export function monthStatus(m: Pick<OpsMonth, "month" | "ended" | "closings" | "changed">): { word: string; tone: "" | "ok" | "warn"; more: string } {
  if (!m.ended) return { word: "Not over", tone: "", more: `${monthWords(m.month)} is still running. Its figures change until it ends.` };
  if (m.closings.length === 0) return { word: "Not closed", tone: "warn", more: "It is over, and nobody has closed it yet." };
  if (m.changed) return { word: "Changed since", tone: "warn", more: "Its figures are not what they were when it was closed. Look at what changed, and close it again." };
  return { word: "Closed", tone: "ok", more: "" };
}

/** What to look at before closing; empty when there is nothing. */
export function beforeClosing(m: Pick<OpsMonth, "to_send_back" | "refunds_going" | "tax_number">): { text: string; to: string }[] {
  const out = [];
  if (m.to_send_back > 0) out.push({ text: `${many(m.to_send_back, "payment")} to send back`, to: "/ops/payments?state=back" });
  if (m.refunds_going > 0) out.push({ text: `${many(m.refunds_going, "refund")} on the way: counted in the month it arrives`, to: "/ops/payments?state=back" });
  if (!m.tax_number) out.push({ text: "Invoices have no tax number of Taskiem’s on them", to: "/ops/invoices" });
  return out;
}

export const FILES = [
  { file: "invoiced.csv", label: "Invoices and VAT", about: "Every invoice and credit note issued" },
  { file: "paid.csv", label: "Paid invoices and VAT", about: "Every invoice that was paid, and credit notes" },
  { file: "money.csv", label: "Money in and back", about: "Every payment and refund, with its reference" },
];
