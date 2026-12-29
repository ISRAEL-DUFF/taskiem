// Orders to other businesses in the Taskiem chat, as slips (docs/spec/
// business-links.md §16.13, "In the Taskiem chat"; pages/ChatBuySlip.tsx;
// the phone's lib/chat/buy_slip.dart): their words, and what an answer
// sends back.

import { approversWords } from "./billPayNow";
import { naira } from "./invoices";
import { byWords, laterIn, paidHowWords, payChoice, refundLine, type OrderPay, type PayHow } from "./orderpay";
import type { Purchase, PurchaseLine } from "./purchases";
import type { TaskiemMessage, TaskiemPurchase, TaskiemPurchaseOrder, TaskiemReorder, TaskiemReorderOrder } from "./taskiemchat";

/** "10 × Rice, 25kg bag": a line as a slip lists it. */
export const buyLine = (l: Pick<PurchaseLine, "quantity" | "item">): string => `${l.quantity} × ${l.item}`;

/** An order's lines on one line: the first two, and how many more. */
export function buyLines(o: Pick<Purchase, "lines">): string {
  const n = o.lines.length;
  return [...o.lines.slice(0, n === 3 ? 3 : 2).map(buyLine), ...(n > 3 ? [`${n - 2} more`] : [])].join(", ");
}

/** How an order not sent yet is paid, where nothing is asked; "" when it is
 * not known (a supplier not on Taskiem). */
export function unaskedPays(o: Pick<Purchase, "pay_ways">): string {
  if (o.pay_ways?.now) return "You pay once they accept";
  return o.pay_ways?.later ? `You pay ${laterIn(o.pay_ways.later.terms_days)}` : "";
}

/** How one sent is paid. */
export function sentPays(x: TaskiemPurchaseOrder): string {
  if (x.order.pay) return "You pay once they accept";
  const l = x.order.later;
  return !l || l.not_given || !x.business_link ? "" : `You pay ${laterIn(l.terms_days)}`;
}

/** Whether a slip still waits to be sent. */
export const buyAsks = (p: TaskiemPurchase | undefined): p is TaskiemPurchase & { answer: string } => p?.kind === "confirm" && !!p.answer;

/** What Send order sends back: the slip's question, and how each order is
 * paid where that is asked; later, the ones to pay later. */
export function sendReply(p: TaskiemPurchase, later: ReadonlySet<string>): string {
  const how = (p.orders ?? []).map((o): PayHow | "-" => (payChoice(o.order.pay_ways) ? (later.has(o.order.id) ? "later" : "now") : "-"));
  // Nothing was asked: each is paid the one way it can be.
  return how.every((h) => h === "-") ? (p.answer ?? "") : `${p.answer}:${how.join(",")}`;
}

const YES = ["yes", "ok", "okay", "send", "send it", "send order"];

/** "yes" typed with an order's slip the last thing Taskiem said: what Send
 * order would send, as the slip stands; undefined for any other words. */
export function yesTo(text: string | undefined, messages: TaskiemMessage[], later: (id: string) => ReadonlySet<string>): string | undefined {
  if (!YES.includes((text ?? "").trim().toLowerCase())) return undefined;
  const m = messages.filter((x) => !x.inbound && x.kind !== "diary").at(-1);
  return m && buyAsks(m.purchase) ? sendReply(m.purchase, later(m.id)) : undefined;
}

/** Whether a slip shows an order that may have moved on: one waiting to be
 * sent, for the seller, or to be paid. */
export const slipsMove = (messages: TaskiemMessage[]): boolean =>
  messages.some((m) => m.purchase && (!!m.purchase.answer || m.purchase.orders?.some((o) => o.state === "sent" || o.state === "to_pay")));

export type BuyTone = "ok" | "warn" | "danger" | "plain";

/** What became of an order, in a word. */
export function buyStamp(state: TaskiemPurchaseOrder["state"]): { word: string; tone: BuyTone } {
  switch (state) {
    case "drafted":
      return { word: "Not sent", tone: "plain" };
    case "declined":
      return { word: "Declined", tone: "danger" };
    case "cancelled":
      return { word: "Cancelled", tone: "plain" };
    default:
      // Accepted or paid since: the slip after it tells of that.
      return { word: "Sent", tone: "ok" };
  }
}

/** Where one of several sent stands; same, when they all do the same and
 * the slip's own word says it. */
export function buyStands(x: TaskiemPurchaseOrder, same: boolean): string {
  switch (x.state) {
    case "drafted":
      return "Not sent";
    case "declined":
      return "They declined it";
    case "cancelled":
      return "Cancelled. Nobody owes anything";
    default:
      return [same ? "" : "Sent", sentPays(x)].filter(Boolean).join(". ");
  }
}

/** The line of an answered slip under what was ordered. */
export function buyAnswered(x: TaskiemPurchaseOrder): string {
  switch (x.state) {
    case "drafted":
      return "";
    case "declined":
      return x.order.seller_note ? `They declined it: “${x.order.seller_note}”` : "They declined it";
    case "cancelled":
      return "Nobody owes anything";
    default:
      return sentPays(x);
  }
}

/** Which reorder of a ready-made tool's: "this morning’s reorder". */
export function reorderOfDay(at: string, now = new Date()): string {
  const a = new Date(at);
  const day = (d: Date) => Date.UTC(d.getFullYear(), d.getMonth(), d.getDate());
  const days = Math.round((day(now) - day(a)) / 86_400_000);
  return days === 0 ? (a.getHours() < 12 ? "this morning’s reorder" : "today’s reorder") : days === 1 ? "yesterday’s reorder" : "your reorder";
}

const paidFrom = (p: OrderPay | undefined) => {
  const how = p ? paidHowWords(p) : "";
  return how ? ` ${how}` : "";
};

/** An order the seller accepted, to pay; then paid, or over: its word, the
 * line under the amount, and what is still to know. */
export function toPayWords(x: TaskiemPurchaseOrder, now = new Date()): { word: string; tone: BuyTone; from: string; more: string } {
  const o = x.order;
  const by = o.pay?.by ? byWords(o.pay.by, now) : "";
  const asked = x.asked ?? [];
  if (x.state === "to_pay")
    return {
      word: "To pay",
      tone: "warn",
      from: x.ordered_by ? `${x.ordered_by} ordered ${buyLines(o)}` : x.reorder ? `They accepted ${reorderOfDay(o.created_at, now)}` : "They accepted it",
      more: x.may_pay
        ? by && `Pay by ${by}, or it cancels itself`
        : `${approversWords(asked, "Someone who can pay")} ${asked.length > 1 ? "are" : "is"} asked to pay${by ? `, by ${by}` : ""}`,
    };
  if (x.state === "paid") return { word: "Paid", tone: "ok", from: `${o.reference} · ${buyLines(o)}`, more: `Paid${paidFrom(o.pay)}. They are preparing it` };
  const refund = o.pay?.refund;
  return {
    word: "Cancelled",
    tone: "plain",
    from: o.pay?.unpaid ? "It was not paid in time" : "It is cancelled",
    more: refund ? refundLine(refund, false, o.supplier, now) : o.pay?.paid_at ? "" : "Nobody owes anything",
  };
}

/** How a supplier's order among automatic reorders is paid: "Pay later: 14
 * days, ₦620,000 left". */
export function reorderPays(o: TaskiemReorderOrder): string {
  if (o.pay === "now") return "You pay once they accept";
  if (o.pay !== "later") return "";
  const days = o.terms_days ?? 0;
  const terms = [days ? `${days} ${days === 1 ? "day" : "days"}` : "", o.left_kobo != null ? `${naira(o.left_kobo)} left` : ""].filter(Boolean).join(", ");
  return terms ? `Pay later: ${terms}` : "Pay later";
}

/** What became of one, once decided: "sent, paid in 14 days". */
export function reorderStands(o: TaskiemReorderOrder, approved: boolean): string {
  if (!approved) return `not sent, ${naira(o.total_kobo)}`;
  const pays = o.pay === "now" ? ", paid once they accept" : o.pay === "later" ? `, paid ${laterIn(o.terms_days).replace("later, ", "")}` : "";
  switch (o.status ?? "") {
    case "declined":
      return "they declined it";
    case "cancelled":
      return "cancelled";
    case "":
      return `going now${pays}`;
    case "drafted":
      return "waits for a second person to send it";
    default:
      return `sent${pays}`;
  }
}

/** "3 low items". */
export const lowItems = (r: Pick<TaskiemReorder, "items">): string => `${r.items} low ${r.items === 1 ? "item" : "items"}`;
