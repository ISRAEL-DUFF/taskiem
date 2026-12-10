// A sale's receipt (docs/spec/counter.md §7): what the Sold page and the
// receipt's own page say. Pure, so the pages only draw.

import { naira } from "./invoices";

export interface SaleReceipt {
  business: string;
  reference: string;
  sold_at: string;
  lines: { item: string; quantity: number; unit?: string; price_kobo: number; line_kobo: number }[];
  amount_kobo: number;
  paid_how: "cash" | "transfer" | "pos" | "credit";
  /** Where the money is: paid, waiting for a transfer or the terminal, or owed. */
  paid: "paid" | "waiting" | "credit";
  tendered_kobo?: number;
  change_kobo?: number;
  sold_by?: string;
}

const HOW: Record<SaleReceipt["paid_how"], string> = {
  cash: "Cash",
  transfer: "Transfer",
  pos: "Card, on the terminal",
  credit: "On credit",
};

const PAID: Record<SaleReceipt["paid"], string> = {
  paid: "Paid",
  waiting: "Waiting for the money",
  credit: "To be paid",
};

/** The facts under a receipt's total, in the order a till prints them. */
export function receiptFacts(rc: SaleReceipt): [string, string][] {
  const facts: [string, string][] = [["Paid by", HOW[rc.paid_how]]];
  if (rc.tendered_kobo !== undefined && rc.change_kobo !== undefined)
    facts.push(["Given", naira(rc.tendered_kobo)], ["Change", naira(rc.change_kobo)]);
  facts.push(["Status", PAID[rc.paid]]);
  if (rc.sold_by) facts.push(["Sold by", rc.sold_by]);
  return facts;
}

/** A line's small print: "2 × ₦250". */
export const lineEach = (l: SaleReceipt["lines"][number]) => `${l.quantity} × ${naira(l.price_kobo)}`;

/** When a receipt's sale was made, as a till prints it: "10 Dec 2026, 10:05" in Lagos. */
export function receiptWhen(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const f = new Intl.DateTimeFormat("en-GB", {
    timeZone: "Africa/Lagos",
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  }).formatToParts(d);
  const p = (t: string) => f.find((x) => x.type === t)?.value ?? "";
  return `${p("day")} ${p("month")} ${p("year")}, ${p("hour")}:${p("minute")}`;
}

/** Whether what was typed could be a phone number to send to: enough
 * digits, and nothing but digits, spaces, a plus and dashes. The server
 * decides for real. */
export function phoneLooksRight(text: string): boolean {
  const t = text.trim();
  return /^[+\d][\d\s-]*$/.test(t) && t.replace(/\D/g, "").length >= 10;
}
