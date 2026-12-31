// The words of Taskiem's invoices and who pays them
// (docs/operator-console.md#who-pays).

import { naira } from "../lib/invoices";
import { fmtTime } from "../ui";
import { many } from "./business";
import type { OpsInvoiceRow, OpsPlanRow, OpsPlanRows } from "./client";

export type Tone = "ok" | "danger" | "warn" | "";

export const PLAN_STATES = [
  { value: "", label: "All" },
  { value: "unpaid", label: "Not paid" },
  { value: "active", label: "Paying" },
  { value: "trial", label: "On trial" },
  { value: "comped", label: "Free" },
  { value: "cancelled", label: "Ended" },
] as const;

/** How a business's plan stands. */
export function planStatus(status: string): { word: string; tone: Tone } {
  switch (status) {
    case "active":
      return { word: "Paying", tone: "ok" };
    case "trial":
      return { word: "On trial", tone: "" };
    case "past_due":
      return { word: "Not paid", tone: "warn" };
    case "degraded":
      return { word: "Not paid: paused", tone: "danger" };
    case "comped":
      return { word: "Free", tone: "" };
    case "cancelled":
      return { word: "Ended", tone: "" };
    default:
      return { word: status, tone: "" };
  }
}

const gone = (at: string, now: Date) => new Date(at).getTime() <= now.getTime();

/** What an unpaid plan has stopped, and what it will. */
export function unpaidWords(p: { paused_at: string | null; orders_stop_at: string | null }, now = new Date()): string {
  if (!p.orders_stop_at) return "";
  if (gone(p.orders_stop_at, now)) return `Its automation and customers’ orders have stopped, orders since ${fmtTime(p.orders_stop_at)}.`;
  const orders = `customers’ orders stop ${fmtTime(p.orders_stop_at)}`;
  if (!p.paused_at) return `Unless it pays, ${orders}.`;
  return gone(p.paused_at, now) ? `Its automation has stopped. Unless it pays, ${orders}.` : `Unless it pays, its automation stops ${fmtTime(p.paused_at)} and ${orders}.`;
}

/** What comes next for a business's plan. */
export function nextWords(p: OpsPlanRow, now = new Date()): string {
  switch (p.status) {
    case "past_due":
    case "degraded":
      return unpaidWords(p, now);
    case "trial":
      return p.trial_end ? `Its trial ends ${fmtTime(p.trial_end)}.` : "";
    case "comped":
      return p.comp_until ? `Free until ${fmtTime(p.comp_until)}.` : "Free with no end.";
    case "cancelled":
      return "It has no plan.";
    default:
      if (p.ends) return `Ends ${fmtTime(p.period_end)}.`;
      return `Pays again ${fmtTime(p.period_end)}${p.next_plan ? `, for ${p.next_plan}` : ""}.`;
  }
}

/** Who pays, in one line: how many, and what that is a month. */
export function payingWords(counts: OpsPlanRows["counts"]): string {
  const of = (s: string[]) => counts.filter((c) => s.includes(c.status));
  const n = (s: string[]) => of(s).reduce((a, c) => a + c.n, 0);
  const paying = of(["active"]);
  const month = paying.reduce((a, c) => a + c.monthly_kobo, 0);
  const rest = [
    [n(["past_due", "degraded"]), "not paid"],
    [n(["trial"]), "on trial"],
    [n(["comped"]), "free"],
  ] as const;
  const more = rest.filter(([k]) => k > 0).map(([k, w]) => `${k} ${w}`);
  const total = n(["active"]);
  return `${total === 0 ? "No business pays" : `${many(total, "business pays", "businesses pay")} ${naira(month)} a month before VAT`}${more.length ? `. ${more.join(", ")}` : ""}.`;
}

export const INVOICE_STATES = [
  { value: "", label: "All" },
  { value: "owed", label: "Owed" },
  { value: "overdue", label: "Overdue" },
  { value: "paid", label: "Paid" },
  { value: "void", label: "Cancelled" },
  { value: "begun", label: "Not finished" },
  { value: "extra", label: "With extra use" },
  { value: "credited", label: "Given back" },
] as const;

/** A line for use beyond the plan, which staff may leave out. */
export const isExtra = (kind: string) => kind === "whatsapp_overage" || kind === "ai_overage";

/** How an invoice stands. */
export function invoiceStatus(i: Pick<OpsInvoiceRow, "status" | "begun" | "due_at">, now = new Date()): { word: string; tone: Tone } {
  if (i.status === "paid") return { word: "Paid", tone: "ok" };
  if (i.status === "void") return { word: "Cancelled", tone: "" };
  if (i.begun) return { word: "Not finished", tone: "" };
  return gone(i.due_at, now) ? { word: "Overdue", tone: "danger" } : { word: "Owed", tone: "warn" };
}

/** The last months an invoice can be from, this one first. */
export function lastMonths(now = new Date(), n = 24): string[] {
  const lagos = new Date(now.getTime() + 3_600_000);
  return Array.from({ length: n }, (_, k) => new Date(Date.UTC(lagos.getUTCFullYear(), lagos.getUTCMonth() - k, 1)).toISOString().slice(0, 7));
}

/** How a payment was tried, and how it went. */
export function paymentWords(p: { status: string; method: string; provider: string; channel: string }): string {
  const how = p.method === "authorization" ? "its saved card" : p.channel ? p.channel.replaceAll("_", " ") : "the payment page";
  const by = p.provider.charAt(0).toUpperCase() + p.provider.slice(1);
  const was: Record<string, string> = { success: "Paid", failed: "Failed", pending: "Not finished", mismatch: "Paid a wrong amount", abandoned: "Left" };
  return `${was[p.status] ?? p.status}, by ${how} at ${by}`;
}
