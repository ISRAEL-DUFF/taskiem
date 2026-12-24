// What payment companies paid to the business's bank
// (docs/spec/reconciliation-plan.md, R1; /v1/money/settlements): the
// company's word is the answer, and an owner says when a payout did not
// arrive. Words and figures only; the page is pages/MoneyPayouts.tsx, and
// the app says the same (mobile/lib/chat/payouts_page.dart).
import { dateLabel, naira } from "./invoices";

export const PAYOUTS_PATH = "/v1/money/settlements";

export interface Payout {
  id: string;
  channel: string;
  name: string;
  payout_id: string;
  status: "paid" | "pending" | "failed" | "unknown";
  net_kobo: number;
  gross_kobo?: number;
  fee_kobo?: number;
  taken_kobo: number;
  currency: string;
  /** The bank, or the business's balance with the company. */
  destination: "bank" | "balance";
  settled_at: string;
  late: boolean;
  missing_at?: string;
  missing_by?: string;
  payments: number;
  unheard: number;
}

export interface PayoutHeld {
  channel: string;
  name: string;
  kobo: number;
  payments: number;
  since: string;
}

export interface PayoutSource {
  channel: string;
  name: string;
  last_ok_at: string | null;
  failing: boolean;
}

export interface PayoutPayment {
  reference: string;
  amount_kobo: number;
  fee_kobo?: number;
  occurred_at?: string;
  entry_id?: string;
}

export interface PayoutList {
  settlements: Payout[];
  more: boolean;
  held: PayoutHeld[];
  sources: PayoutSource[];
}

export interface PayoutOne {
  settlement: Payout;
  payments: PayoutPayment[];
  ask: string;
}

export const payoutsPath = (before?: string) => (before ? `${PAYOUTS_PATH}?${new URLSearchParams({ before })}` : PAYOUTS_PATH);

/** The day a time falls on in Lagos: "24 Oct 2026". */
export const payoutDay = (at: string) => (Number.isNaN(Date.parse(at)) ? "" : dateLabel(new Date(Date.parse(at) + 3_600_000).toISOString()));

/** A payout's amount: naira, or the figure with its currency. */
export const payoutAmount = (kobo: number, currency: string) => (currency === "NGN" ? naira(kobo) : `${currency} ${(kobo / 100).toLocaleString("en-NG", { minimumFractionDigits: 2 })}`);

/** How a payout stands, in a word or two. */
export function payoutState(p: Payout): { label: string; tone: "ok" | "warn" | "danger" | "muted" } {
  if (p.missing_at) return { label: "You didn't get it", tone: "danger" };
  if (p.status === "failed") return { label: "Failed", tone: "danger" };
  if (p.status === "paid") return { label: "Paid", tone: "ok" };
  if (p.late) return { label: "Late", tone: "warn" };
  if (p.status === "pending") return { label: "On its way", tone: "muted" };
  return { label: "Not known yet", tone: "muted" };
}

/** Where it goes: "your bank", or "your Flutterwave balance". */
export const payoutTo = (p: Payout) => (p.destination === "balance" ? `your ${p.name} balance` : "your bank");

const payments = (n: number) => (n === 1 ? "1 payment" : `${n} payments`);

/** A payout's line in the list: its day, the payments in it, and where it
 * went when that is not the bank. */
export const payoutLine = (p: Payout) => [payoutDay(p.settled_at), p.payments > 0 ? payments(p.payments) : "", p.destination === "balance" ? `to ${payoutTo(p)}` : ""].filter(Boolean).join(" · ");

/** What a payout says at the top of its page. */
export function payoutHead(p: Payout): string {
  const day = payoutDay(p.settled_at);
  if (p.missing_at) return `${p.name} says it paid this on ${day}. You said it did not arrive.`;
  if (p.status === "paid") return `${p.name} paid this to ${payoutTo(p)} on ${day}.`;
  if (p.status === "failed") return `${p.name} says this payout failed on ${day}.`;
  if (p.late) return `Due on ${day}, and ${p.name} does not say it has paid it.`;
  if (p.status === "pending") return `${p.name} is to pay this to ${payoutTo(p)} on ${day}.`;
  return `${p.name} lists this for ${day}, without saying if it is paid.`;
}

/** Someone may say it did not arrive: the company says it paid it to the
 * bank (its own balance is for it to show). */
export const canBeMissing = (p: Payout) => p.status === "paid" && p.destination === "bank" && !p.missing_at && p.net_kobo > 0;

/** Something to take to the company. */
export const toAsk = (p: Payout) => !!p.missing_at || p.status === "failed" || p.late;

/** What a company still holds: "4 payments since 22 Dec 2026". */
export const heldLine = (h: PayoutHeld) => `${payments(h.payments)} since ${payoutDay(h.since)}`;

/** The payments the log never heard of, when there are any. */
export const unheardLine = (p: Payout) => (p.unheard === 0 ? "" : p.unheard === 1 ? "1 payment in it is not in your records." : `${p.unheard} payments in it are not in your records.`);
