// The words of businesses' payments to Taskiem, and of sending one back
// (docs/operator-console.md#payments-to-taskiem).

import { naira } from "../lib/invoices";
import type { OpsPaymentRow, OpsRefund } from "./client";
import type { Tone } from "./invoices";

export const PAYMENT_STATES = [
  { value: "back", label: "To send back" },
  { value: "", label: "All" },
  { value: "paid", label: "Paid" },
  { value: "refunded", label: "Sent back" },
  { value: "failed", label: "Failed" },
  { value: "pending", label: "Not finished" },
] as const;

/** An amount in its currency, given in its hundredths. */
export const moneyIn = (kobo: number, currency: string) => (currency === "NGN" ? naira(kobo) : `${(kobo / 100).toLocaleString("en-NG", { minimumFractionDigits: 2 })} ${currency}`);

/** How a payment stands. */
export function paymentStatus(p: Pick<OpsPaymentRow, "status" | "owed_kobo" | "refunded_kobo" | "refund_state">): { word: string; tone: Tone } {
  if (p.refund_state === "unknown") return { word: "Refund not found", tone: "danger" };
  if (p.owed_kobo > 0) return { word: p.refund_state === "failed" ? "Refund did not go" : "To send back", tone: "danger" };
  if (p.refunded_kobo > 0) return p.refund_state === "done" ? { word: "Sent back", tone: "" } : { word: "Going back", tone: "warn" };
  const was: Record<string, { word: string; tone: Tone }> = {
    success: { word: "Paid", tone: "ok" },
    pending: { word: "Not finished", tone: "" },
    failed: { word: "Failed", tone: "" },
    abandoned: { word: "Left", tone: "" },
    mismatch: { word: "Wrong amount", tone: "warn" },
  };
  return was[p.status] ?? { word: p.status, tone: "" };
}

/** Why money is owed back. */
export function owedWords(p: { status: string; paid_kobo: number; applied_kobo: number; currency: string }, invoice: { number: string; total_kobo: number }): string {
  if (p.status === "mismatch") return `It brought ${moneyIn(p.paid_kobo, p.currency)}, and invoice ${invoice.number} asks for ${naira(invoice.total_kobo)}. So it paid for nothing.`;
  if (p.applied_kobo > 0 && p.paid_kobo <= invoice.total_kobo) return `It paid for invoice ${invoice.number}. Some of that was given back with a credit note, and the money has not gone.`;
  if (p.applied_kobo > 0) return `It paid for invoice ${invoice.number}, and brought more than that asked for.`;
  return `Invoice ${invoice.number} was cancelled, or another payment had paid it. So this one paid for nothing.`;
}

/** How a refund stands. */
export function refundWords(r: Pick<OpsRefund, "way" | "state" | "says">): { word: string; tone: Tone; more: string } {
  switch (r.state) {
    case "done":
      return { word: "Sent back", tone: "ok", more: r.way === "hand" ? "Sent by hand." : "" };
    case "failed":
      return { word: "Did not go", tone: "danger", more: r.says ? `The payment company says: ${r.says.replace(/^\w+: the payment company refused it: /, "")}` : "" };
    case "unknown":
      return { word: "Not found", tone: "danger", more: "The payment company did not answer when it was asked for, and does not list it now. Look on its dashboard, and say here whether it went." };
    case "sent":
      if (r.says === "needs-attention") return { word: "Needs a person", tone: "danger", more: "Paystack could not send it to where it came from. Open it on Paystack’s dashboard and give the business’s bank account there." };
      return { word: "On its way", tone: "warn", more: "The payment company has it. Taskiem asks it every hour how it goes." };
    default:
      return { word: "Being sent", tone: "warn", more: "" };
  }
}

/** A refund the payment company will not say the end of: a person may. */
export const maySayEnd = (r: Pick<OpsRefund, "state" | "at">, now = Date.now()) => r.state === "unknown" || (r.state === "sent" && now - new Date(r.at).getTime() >= 86_400_000);

/** Naira typed by a person, in kobo; nothing for what is not an amount. */
export function koboOf(text: string): number {
  const t = text.replace(/[₦,\s]/g, "");
  return /^\d{1,12}(\.\d{1,2})?$/.test(t) ? Math.round(Number(t) * 100) : 0;
}
