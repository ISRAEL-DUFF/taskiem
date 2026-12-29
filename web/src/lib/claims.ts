import { channelWords, naira } from "./invoices";


// Confirming a payment made outside Taskiem (docs/spec/invoices-and-money-
// log.md §6.10): what the seller is asked, so the same money is never
// counted twice. The phone app asks the same (mobile/lib/chat/claims.dart).

/** A payment they say they made outside Taskiem (the API's PaymentClaim). */
export interface PaymentClaim {
  id: string;
  invoice_number: string;
  from: string;
  amount_kobo: number;
  how: ClaimHow;
  note?: string;
  status: "open" | "confirmed" | "not_received";
  created_at: string;
  left_kobo: number;
  /** Money in To match that could be it. */
  waiting?: { entry_id: string; amount_kobo: number; channel: string; received_at: string; name_matches: boolean };
  /** A payment of theirs counted already that could be it. */
  counted?: { entry_id: string; amount_kobo: number; channel: string; received_at: string; by_name?: string; on_kobo: number; on_number: string; here: boolean };
  /** Confirmed, and waiting for a school's second person. */
  waits_approval?: boolean;
}

export type ClaimHow = "transfer" | "cash" | "other";

export const CLAIM_HOWS: { value: ClaimHow; label: string }[] = [
  { value: "transfer", label: "Transfer" },
  { value: "cash", label: "Cash" },
  { value: "other", label: "Other" },
];

/** How it was paid, in a line: "by transfer", "in cash", "another way". */
export const claimHowWords = (how: string) => (how === "cash" ? "in cash" : how === "other" ? "another way" : "by transfer");

/** Which money it is: the payment counted already, the money waiting in To
 * match, or another payment, recorded now. */
export type WhichMoney = "same" | "waiting" | "apart";

/** The money waiting is enough for kobo: less than it is not that payment. */
export const waitingCovers = (c: PaymentClaim, kobo: number) => (c.waiting?.amount_kobo ?? 0) >= kobo;

/** What is chosen before the seller says: the money waiting, unless a
 * payment counted already could be it too (then they must say). */
export function firstWhich(c: PaymentClaim): WhichMoney | null {
  if (c.counted) return null;
  return c.waiting && waitingCovers(c, c.amount_kobo) ? "waiting" : "apart";
}

/** The payment counted already, in a line. */
export function countedLine(c: NonNullable<PaymentClaim["counted"]>, when: string): string {
  const by = c.by_name && c.by_name !== "Taskiem" ? ` by ${c.by_name}` : "";
  return `${naira(c.on_kobo)} was counted on ${c.on_number} already${by} (${when}).`;
}

/** The money waiting, in a line. */
export function waitingLine(w: NonNullable<PaymentClaim["waiting"]>, from: string, when: string): string {
  const into = w.channel.split("/")[0];
  const where = into && !["cash", "bank", "upload"].includes(into) ? ` into ${channelWords(w.channel)}` : "";
  return `${naira(w.amount_kobo)} came${where || " in"}${w.name_matches ? ` from ${from}` : ""} (${when}). It is waiting in To match.`;
}

/** Whose payment it is, in a sentence: a name kept hidden is "the customer". */
export const claimWho = (from: string) => (from.includes("•") ? "the customer" : from);

/** What is left after counting kobo, and who is told. */
export function afterLine(left: number, kobo: number, from: string): string {
  const after = left - kobo;
  const words = after > 0 ? `${naira(after)} left after this` : after === 0 ? "Paid in full after this" : `${naira(-after)} more than is left: kept as their credit`;
  return `${words}. A receipt goes to ${from}.`;
}

/** The body of POST …/claims/{claim}/confirm. */
export function claimConfirmBody(c: PaymentClaim, which: WhichMoney, kobo: number, how: ClaimHow, day: string): Record<string, unknown> {
  if (which === "same") return { amount_kobo: c.amount_kobo, how: c.how, same_entry_id: c.counted?.entry_id };
  const body = { amount_kobo: kobo, how, paid_on: day };
  return which === "waiting" ? { ...body, entry_id: c.waiting?.entry_id } : { ...body, apart: true };
}
