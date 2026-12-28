// An order between linked businesses that is paid right after the seller
// accepts it (docs/spec/business-links.md, "Paying for an order now"): the
// API's shapes, and how its cards, its steps and its money going back read,
// on the buyer's side (doc purchase) and the seller's (doc order). The same
// words as the phone's chat/order_pay.dart.

import { naira } from "./invoices";
import { quantity } from "./stock";
import { dayWords } from "./time";
import type { DocCard } from "./linkchat";

/** What goes back to the buyer of a cancelled order it paid. */
export interface OrderRefund {
  /** due: on its way; short: the seller's wallet has too little (the
   * seller's side only); by_hand: the seller sends it back itself; sent. */
  status: "due" | "short" | "by_hand" | "sent";
  amount_kobo: number;
  /** What the seller must add to its wallet first. */
  short_kobo?: number;
  sent_at?: string;
  /** Sent by the seller itself, not from wallet to wallet. */
  by_hand?: boolean;
  /** For items that did not come: the order itself stands, delivered. */
  missing?: boolean;
}

/** Why a new order waits for the seller, where it accepts orders by
 * themselves; absent where it accepts none so, or nothing holds it. */
export interface OrderWaits {
  /** later: it will be paid later; price: the buyer suggested another;
   * no_price: item has none; stock: it asks for more of item than is left. */
  why: "later" | "price" | "no_price" | "stock";
  item?: string;
  unit?: string;
  left?: number;
}

/** The reason in words: "you have only 1 bag left"; named, as the order's
 * page says it, "you have only 1 bag of Ofada rice, 25kg left". */
export function waitsWords(w: OrderWaits, named = false): string {
  const item = w.item ?? "";
  switch (w.why) {
    case "stock": {
      const left = w.left ?? 0;
      if (left <= 0) return named && item ? `you have no ${item} left` : "you have none left";
      const n = quantity(left, w.unit);
      return named && item ? `you have only ${n} ${w.unit?.trim() ? "of " : ""}${item} left` : `you have only ${n} left`;
    }
    case "price":
      return "they suggested another price";
    case "no_price":
      return `${item || "an item"} has no price`;
    default:
      return "it will be paid later";
  }
}

/** News only of money going back to us for what did not come: the delivery's
 * card before it keeps what can be done (All came). */
export const isMissingNews = (c: Pick<DocCard, "doc" | "event" | "pay">): boolean =>
  c.doc === "purchase" && !!c.pay?.refund?.missing && ["refunded", "refund_due", "refund_by_hand"].includes(c.event);

/** How an order to be paid now stands; absent on an order paid later. */
export interface OrderPay {
  how: "now";
  /** Until when it can be paid once accepted. */
  by?: string;
  paid_at?: string;
  paid_how?: "wallet" | "transfer" | "other";
  /** Not paid in time: cancelled by itself. */
  unpaid?: boolean;
  /** The buyer's own bill it is paid through, and its number. */
  bill?: string;
  bill_number?: string;
  refund?: OrderRefund;
}

/** What Pay later gives: absent parts are not set by the seller. */
export interface PayLater {
  terms_days?: number;
  limit_kobo?: number;
  left_kobo?: number;
}

export type PayHow = "now" | "later";

export const PAY_STEPS = ["Placed", "Accepted", "Paid", "On the way", "Delivered"];
export const refundSteps = (seller: boolean) => ["Cancelled", "On its way", seller ? "In their wallet" : "In your wallet"];

const pad = (n: number) => String(n).padStart(2, "0");
const clock = (d: Date) => `${pad(d.getHours())}:${pad(d.getMinutes())}`;

/** Until when, in words: "10:42 tomorrow", "18:00 today", "09:15 on Fri 14 Oct". */
export function byWords(by: string, now = new Date()): string {
  const d = new Date(by);
  const day = (x: Date) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const days = Math.round((day(d) - day(now)) / 86_400_000);
  if (days === 0) return `${clock(d)} today`;
  if (days === 1) return `${clock(d)} tomorrow`;
  return `${clock(d)} on ${dayWords(d, now)}`;
}

/** A moment inside a line: "today, 12:22", "14 Oct, 12:22". */
export function atWords(at: string, now = new Date()): string {
  const d = new Date(at);
  const w = dayWords(d, now);
  return `${w === "Today" || w === "Yesterday" ? w.toLowerCase() : w}, ${clock(d)}`;
}

/** How it was paid: "from your wallet", "by transfer"; "" when marked by hand. */
export const paidHowWords = (p: Pick<OrderPay, "paid_how">): string =>
  p.paid_how === "wallet" ? "from your wallet" : p.paid_how === "transfer" ? "by transfer" : "";

/** The line under Pay later: what is left to use and the days to pay. */
export function payLaterHint(l: PayLater, total: number, seller: string): string {
  if (l.left_kobo !== undefined && total > l.left_kobo)
    return `You have ${naira(Math.max(0, l.left_kobo))} left. This order is over that, so it waits for ${seller}`;
  const days = l.terms_days ? `${l.terms_days} ${l.terms_days === 1 ? "day" : "days"} to pay` : "";
  const left = l.left_kobo !== undefined ? `You have ${naira(l.left_kobo)} left to use` : "";
  return [left, days].filter(Boolean).join(" · ") || "The bill comes with the order, to pay later";
}

export const PAY_NOW_HINT = "Once they accept, by wallet or transfer";
const PAY_NOW_RULE = "An order not paid in a day cancels itself, and nobody owes anything.";

/** What happens next, under the choice (choice false: Pay now is the only way). */
export function payWords(how: PayHow, choice: boolean, delivery: boolean): string {
  const d = delivery ? "Delivery as you agree in the chat." : "";
  const w =
    how === "later"
      ? [d, "The bill arrives here."]
      : [choice ? "" : "You pay once they accept, by wallet or transfer.", PAY_NOW_RULE, d];
  return w.filter(Boolean).join(" ");
}

/** The line at the end of the pay sheet. */
export const payByLine = (by: string | undefined, now = new Date()) =>
  by ? `Pay by ${byWords(by, now)}, or the order cancels itself. It stays in the chat till then.` : "It stays in the chat till you pay.";

/** An order accepted and not paid yet, with nothing ended. */
export const toPay = (p: OrderPay | undefined): boolean => !!p && !!p.by && !p.paid_at && !p.unpaid && !p.refund;

/** The same of the whole order: one cancelled before it was paid still has
 * its time in pay.by. */
export const orderToBePaid = (o: { status?: string; seller_status?: string | null; pay?: OrderPay }): boolean =>
  toPay(o.pay) && o.status !== "cancelled" && o.seller_status !== "cancelled";

/** Asking the seller to cancel an order that is paid. */
export const askCancelPaid = (ref: string, seller: string, kobo: number) => ({
  title: `Ask to cancel ${ref}?`,
  body: `You paid ${naira(kobo)} for it. If ${seller} agrees, the money comes back to your wallet.`,
  ok: "Ask to cancel",
  danger: true,
});

/** The seller cancelling an order the buyer paid for. */
export const cancelAndRefund = (ref: string, buyer: string, kobo: number) => ({
  title: `Cancel and refund ${ref}?`,
  body: `${buyer} paid ${naira(kobo)} for it. The money goes back to them from your wallet.`,
  ok: "Cancel and refund",
  danger: true,
});

/** An order paid now, as its card says it: the title, the line under it,
 * its pill, and where it is on its steps. */
export interface PayCard {
  title: string;
  sub: string;
  word: string;
  tone: "lime" | "warn" | "danger" | "plain";
  steps?: string[];
  step?: number;
}

const isOrder = (c: Pick<DocCard, "doc">) => c.doc === "order" || c.doc === "purchase";

/** The card's own words for an order paid now; undefined for any other
 * card, and for the events told as any order's (ready, sent out,
 * delivered: only their steps are longer, payStatus). `current` is the
 * order's newest card, when this one is older. */
export function payCard(card: DocCard, other: string, current?: DocCard, now = new Date()): Pick<PayCard, "title" | "sub"> | undefined {
  const p = card.pay;
  if (!p || !isOrder(card)) return undefined;
  const seller = card.doc === "order";
  const ref = card.reference;
  const amount = card.amount_kobo !== undefined ? naira(card.amount_kobo) : "";
  const say = (title: string, ...sub: string[]) => ({ title, sub: [amount, ...sub].filter(Boolean).join(" · ") });
  // An older card no longer says what is still to do.
  const over = !!current?.pay && (current.event !== card.event || current.pay.paid_at !== p.paid_at);
  const r = p.refund;
  const money = naira(r?.amount_kobo ?? card.amount_kobo ?? 0);
  const hand = !!r?.by_hand || r?.status === "by_hand";
  const toBuyer = hand ? `${other} sends ${money} back to you for what did not come` : `${money} for what did not come is on its way to your wallet`;
  // Delivered, or the count agreed, with money to go back for the rest.
  if (r?.missing && r.status !== "sent" && (card.event === "delivered" || card.event === "agree")) {
    const who = seller ? "You" : other;
    return {
      title: card.event === "delivered" ? `${who} delivered order ${ref}` : `${who} agreed the count of order ${ref}`,
      // Gone since: the card after it says so.
      sub: current?.pay?.refund?.status === "sent" ? amount : seller ? `${money} goes back to ${other} for what did not come` : toBuyer,
    };
  }
  switch (card.event) {
    case "ordered":
      return seller
        ? say(`${other} sent order ${ref}`, over ? "" : `they pay once you accept${card.waits ? `. It waits for you: ${waitsWords(card.waits)}` : ""}`)
        : say(`You sent order ${ref}`, over ? "" : "you pay once they accept");
    case "accept":
    case "auto_accepted":
    case "change_accepted": {
      if (p.paid_at) return undefined;
      const by = p.by && !over ? byWords(p.by, now) : "";
      if (seller) {
        const title =
          card.event === "auto_accepted"
            ? `Order ${ref} was accepted by itself`
            : card.event === "change_accepted"
              ? `${other} accepted the change to order ${ref}`
              : `You accepted order ${ref}`;
        return say(title, by ? `prepare it once they pay. They have until ${by}` : over ? "" : "prepare it once they pay");
      }
      return say(
        card.event === "change_accepted" ? `You accepted the change to order ${ref}` : `${other} accepted order ${ref}`,
        by ? `pay by ${by}, or it cancels itself` : "",
      );
    }
    case "paid":
      return seller
        ? say(`${other} paid for order ${ref}`, over ? "" : "you can prepare it now")
        : say(`${other} is preparing order ${ref}`, paidHowWords(p) ? `paid ${paidHowWords(p)}` : "paid");
    case "unpaid":
      return say(`Order ${ref} was not paid in time`, seller ? "what you kept for it is back in your stock" : "nobody owes anything");
    case "cancelled_to_pay":
    case "cancelled_by_buyer":
      return seller ? say(`${other} cancelled order ${ref}`, "it was not paid, and nobody owes anything") : undefined;
    case "cancel_asked":
      if (!p.paid_at) return undefined;
      return seller
        ? say(`${other} asked to cancel order ${ref}`, "they have paid")
        : { title: `You asked to cancel ${ref}.`, sub: `If they agree, ${money} comes back to your wallet` };
    case "refund_short":
      return {
        title: r?.missing ? `Not all of order ${ref} came` : `You cancelled order ${ref}`,
        sub: over
          ? money
          : `${money} · your wallet has ${naira(Math.max(0, (r?.amount_kobo ?? 0) - (r?.short_kobo ?? 0)))}. Add ${naira(r?.short_kobo ?? 0)} and the refund goes by itself`,
      };
    case "refund_to_send":
      return { title: r?.missing ? `Not all of order ${ref} came` : `You cancelled order ${ref}`, sub: over ? money : `Send ${money} back to ${other}, then mark it sent` };
    case "refunded": {
      const when = r?.sent_at ? atWords(r.sent_at, now) : "";
      const what = r?.missing ? `For what did not come of order ${ref}` : `For order ${ref}`;
      if (seller)
        return {
          title: r?.by_hand ? `You sent ${money} back to ${other}` : `${money} went back to ${other}`,
          sub: [`${what}${r?.by_hand ? "" : ", from your wallet"}`, when].filter(Boolean).join(" · "),
        };
      return {
        title: r?.by_hand ? `${other} sent ${money} back to you` : `${money} is back in your wallet`,
        sub: [what, when].filter(Boolean).join(" · "),
      };
    }
    case "refund_due":
    case "refund_by_hand":
    case "cancel":
    case "cancel_agreed": {
      if (!r)
        return seller || p.paid_at ? undefined : say(`${other} cancelled order ${ref}`, "nobody owes anything");
      if (r.missing) return { title: `Not all of order ${ref} came`, sub: seller ? `${money} goes back to ${other}` : toBuyer };
      if (seller) return { title: `You cancelled order ${ref}`, sub: `${money} goes back to ${other}` };
      const title =
        card.event === "refund_due" || card.event === "refund_by_hand"
          ? `Order ${ref} is cancelled`
          : `${other} ${card.event === "cancel" ? "cancelled" : "agreed to cancel"} order ${ref}`;
      return { title, sub: r.by_hand || r.status === "by_hand" ? `${other} sends ${money} back to you` : `${money} is on its way to your wallet` };
    }
  }
  return undefined;
}

/** The pill and the steps of an order paid now, from its newest card. */
export function payStatus(card: DocCard): Omit<PayCard, "title" | "sub"> | undefined {
  const p = card.pay;
  if (!p || !isOrder(card)) return undefined;
  const seller = card.doc === "order";
  const at = (word: string, tone: PayCard["tone"], step: number) => ({ word, tone, steps: PAY_STEPS, step });
  // For what did not come: the order stands where it was, delivered.
  if (p.refund?.missing)
    switch (card.event) {
      case "refund_short":
        return at("Refund waiting", "warn", 4);
      case "refund_to_send":
        return at("Refund to send", "warn", 4);
      case "refunded":
        return at("Refunded", "lime", 4);
      case "refund_due":
      case "refund_by_hand":
        return at("Not all came", "warn", 4);
    }
  const back = (word: string, tone: PayCard["tone"], step: number) =>
    p.refund?.by_hand || p.refund?.status === "by_hand" ? { word, tone } : { word, tone, steps: refundSteps(seller), step };
  switch (card.event) {
    case "ordered":
      return seller ? at("New", "lime", 0) : at("Placed", "plain", 0);
    case "accept":
    case "auto_accepted":
    case "change_accepted":
      return p.paid_at ? at("Paid", "lime", 2) : at(seller ? "Not paid yet" : "To pay", "warn", 1);
    case "paid":
      return at("Paid", "lime", 2);
    case "keep":
      return at("Kept", "lime", 2);
    case "ready":
      return at("Ready", "lime", 2);
    case "dispatched":
      return at("On the way", "lime", 3);
    case "delivered":
      return at("Delivered", "lime", 4);
    case "received":
      return at("Received", "lime", 4);
    case "agree":
      return at("Count agreed", "lime", 4);
    case "short":
      return at("Not all came", "warn", 4);
    case "cancel_asked":
      return { word: seller ? "Wants to cancel" : "Cancel asked", tone: "warn" };
    case "unpaid":
    case "cancelled_to_pay":
      return { word: "Cancelled", tone: "plain" };
    case "refund_short":
      return back("Refund waiting", "warn", 0);
    case "refund_to_send":
      return { word: "Refund to send", tone: "warn" };
    case "refunded":
      return back("Refunded", "lime", 2);
    case "refund_due":
    case "refund_by_hand":
    case "cancel":
    case "cancel_agreed":
      return p.refund ? back("Cancelled", "plain", 1) : { word: "Cancelled", tone: "plain" };
  }
  return undefined;
}

/** Money going back, of a cancelled order or for what did not come, in a
 * line for the order's own page. */
export function refundLine(r: OrderRefund, seller: boolean, other: string, now = new Date()): string {
  const m = naira(r.amount_kobo);
  const what = r.missing ? " for what did not come" : "";
  switch (r.status) {
    case "sent":
      return `${seller ? (r.by_hand ? `You sent ${m} back to ${other}${what}` : `${m}${what} went back to ${other}`) : r.by_hand ? `${other} sent ${m} back to you${what}` : `${m}${what} is back in your wallet`}${r.sent_at ? ` · ${atWords(r.sent_at, now)}` : ""}`;
    case "short":
      return `Add ${naira(r.short_kobo ?? 0)} to your wallet and ${m}${what} goes back to ${other} by itself`;
    case "by_hand":
      return seller ? `Send ${m} back to ${other}${what}, then mark it sent` : `${other} sends ${m} back to you${what}`;
    default:
      return seller ? `${m}${what} is on its way to ${other}` : `${m}${what} is on its way to your wallet`;
  }
}

/** Whether an order's bill is cancelled: with it, or because nothing of it
 * came and all its money goes back. */
export const billGone = (o: { status?: string; total_kobo?: number; pay?: OrderPay }): boolean => {
  const r = o.pay?.refund;
  return !!(r && (!r.missing || r.amount_kobo >= (o.total_kobo ?? 0))) || !!o.pay?.unpaid || o.status === "cancelled";
};
