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
  /** limit: it is paid later, and they have no limit yet; price: the buyer
   * suggested another; no_price: item has none; stock: it asks for more of
   * item than is left. */
  why: "later" | "limit" | "price" | "no_price" | "stock";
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
    case "limit":
      return "they have no limit yet";
    case "no_price":
      return `${item || "an item"} has no price`;
    default:
      return "you have not let them pay later";
  }
}

/** News only of money going back to us for what did not come: the delivery's
 * card before it keeps what can be done (All came). */
export const isMissingNews = (c: Pick<DocCard, "doc" | "event" | "pay" | "later">): boolean =>
  c.doc === "purchase" && !!refundOf(c)?.missing && ["refunded", "refund_due", "refund_by_hand"].includes(c.event);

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

/** An order paid later: on whose terms, as the seller lets the buyer
 * (absent on one paid now). */
export interface OrderLater {
  terms_days?: number;
  limit_kobo?: number;
  /** The seller has not chosen a limit, or No limit, yet. */
  needs_limit?: boolean;
  left_kobo?: number;
  /** By how much it is over what is left. */
  over_kobo?: number;
  /** Sent to pay later where the seller does not give it. */
  not_given?: boolean;
  /** For items that did not come, once its bill was paid. */
  refund?: OrderRefund;
}

/** The money going back of an order, or of its card: one paid as soon as it
 * was accepted, or what did not come of one whose bill was paid already. */
export const refundOf = (o: { pay?: OrderPay; later?: OrderLater }): OrderRefund | undefined => o.pay?.refund ?? o.later?.refund;

/** "within 30 days", said after who pays later; "" with no days agreed. */
const within = (days?: number) => (days === undefined ? "" : days === 0 ? "on the day of the invoice" : `within ${days} ${days === 1 ? "day" : "days"}`);

/** A new order over what the buyer may owe, on its page: by how much, and
 * what accepting it means. */
export function overLimitWords(l: OrderLater | undefined, buyer: string): string {
  const over = l?.over_kobo ?? 0;
  if (!l || over <= 0 || l.limit_kobo === undefined)
    return `This order takes ${buyer} past the credit limit you give them. It waits for them to pay, and you can still accept it.`;
  const left = l.left_kobo ?? 0;
  return `This order is ${naira(over)} over ${buyer}'s limit, so it waits for you. They have ${left > 0 ? `${naira(left)} left` : "nothing left"} of ${naira(l.limit_kobo)}. Accept it and they pay ${within(l.terms_days) || "later"}.`;
}

/** What Pay later gives: absent parts are not set by the seller. */
export interface PayLater {
  terms_days?: number;
  limit_kobo?: number;
  left_kobo?: number;
}

export type PayHow = "now" | "later";

/** How an order not sent, or not confirmed, yet can be paid (a purchase's
 * pay_ways): absent where its supplier is not on Taskiem. */
export interface PayWays {
  now: boolean;
  later?: PayLater;
  /** How it is paid when nobody says. */
  default?: PayHow;
}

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

/** The line under Pay later: what is left to use and the days to pay;
 * short, on a slip. */
export function payLaterHint(l: PayLater, total: number, seller: string, short = false): string {
  if (l.left_kobo !== undefined && total > l.left_kobo)
    return `You have ${naira(Math.max(0, l.left_kobo))} left. This order is over that, so it waits for ${seller}`;
  const days = l.terms_days ? `${l.terms_days} ${l.terms_days === 1 ? "day" : "days"} to pay` : "";
  const left = l.left_kobo !== undefined ? `${short ? "" : "You have "}${naira(l.left_kobo)} left to use` : "";
  return [left, days].filter(Boolean).join(" · ") || "The bill comes with the order, to pay later";
}

const daysWords = (days: number) => `${days} ${days === 1 ? "day" : "days"}`;

/** "later, in 14 days"; with no days agreed, "later". */
export const laterIn = (days?: number): string => (days ? `later, in ${daysWords(days)}` : "later");

/** Whether the person chooses how an order is paid: now, or later on the
 * terms the seller gives. */
export const payChoice = (w: PayWays | undefined): w is PayWays & { later: PayLater } => !!w?.now && !!w.later;

/** How an order written and not sent is paid once it is, in a line: "You
 * pay once they accept."; "" when it is not known. */
export function draftPays(w: PayWays | undefined): string {
  if (!w || (!w.now && !w.later)) return "";
  const days = w.later?.terms_days;
  if (!w.now) return `You pay ${laterIn(days)}.`;
  if (!w.later) return "You pay once they accept.";
  return `Pay once they accept, or ${days ? `in ${daysWords(days)}` : "later"}.`;
}

/** Pay now, as an order a seller wrote for us is confirmed. */
export const PAY_CONFIRM_HINT = "As you confirm, by wallet or transfer";

/** What sending or confirming an order says of how it is paid; nothing
 * where it is not known. */
export function payBody(w: PayWays | undefined, how: PayHow): { pay?: PayHow } {
  if (!w || (!w.now && !w.later)) return {};
  return { pay: !w.now ? "later" : w.later ? how : "now" };
}

/** How the business an order is written for pays for it, under the
 * seller's form: whether it may pay later, and what it has left. */
export function writtenPays(buyer: string, l?: { terms_days?: number | null; left_kobo?: number | null; needs_limit?: boolean }): string {
  if (!l) return `${buyer} pays as they confirm. If they have not paid in a day, the order cancels itself.`;
  const days = l.terms_days ?? 0;
  const left = l.needs_limit || l.left_kobo == null ? "" : `: they have ${naira(Math.max(0, l.left_kobo))} left to use`;
  return `${buyer} pays as they confirm, or ${days > 0 ? `in ${daysWords(days)}` : "later"}${left}.`;
}

export const PAY_NOW_HINT = "Once they accept, by wallet or transfer";
export const PAY_NOW_RULE = "An order not paid in a day cancels itself, and nobody owes anything.";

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

/** How an order a seller wrote for the buyer is paid once confirmed, on its
 * card: "you pay as you confirm, or in 14 days"; "" when it is not known. */
export function wrotePays(card: Pick<DocCard, "doc" | "pay" | "later">): string {
  const seller = card.doc === "order";
  const l = card.later?.not_given ? undefined : card.later;
  const or = !l ? "" : l.terms_days ? `, or in ${daysWords(l.terms_days)}` : ", or later";
  if (card.pay) return seller ? `they pay as they confirm${or}` : l ? `pay as you confirm${or}` : "you pay as you confirm";
  return l ? `${seller ? "they" : "you"} pay ${laterIn(l.terms_days)}` : "";
}

const LATER: Partial<OrderPay> = {};
const MONEY_BACK = ["refunded", "refund_due", "refund_by_hand", "refund_short", "refund_to_send"];

/** An order paid later on terms the seller gives, on a card that says so:
 * who pays when, or why it waits; undefined for any other card. */
function laterCard(card: DocCard, other: string, current?: DocCard): Pick<PayCard, "title" | "sub"> | undefined {
  const l = card.later;
  if (!l || l.not_given || card.pay || !isOrder(card)) return undefined;
  const seller = card.doc === "order";
  const ref = card.reference;
  const say = (words: string) =>
    [
      card.amount_kobo !== undefined ? naira(card.amount_kobo) : "",
      card.was_kobo !== undefined && card.was_kobo > (card.amount_kobo ?? 0) ? `was ${naira(card.was_kobo)}` : "",
      words,
      card.note ? `“${card.note}”` : "",
    ]
      .filter(Boolean)
      .join(" · ");
  if (card.event === "ordered") {
    // Moved on since: it waits for nothing here.
    const moved = !!current && current.event !== card.event;
    const over = l.over_kobo ?? 0;
    const why = !seller || moved ? "" : over > 0 ? `it is ${naira(over)} over their limit` : card.waits ? waitsWords(card.waits) : "";
    return { title: seller ? `${other} sent order ${ref}` : `You sent order ${ref}`, sub: say(`to pay later${why ? `. It waits for you: ${why}` : ""}`) };
  }
  if (!["accept", "auto_accepted", "change_accepted", "confirmed"].includes(card.event)) return undefined;
  const days = within(l.terms_days);
  return {
    title:
      card.event === "auto_accepted" && seller
        ? `Order ${ref} was accepted by itself`
        : card.event === "change_accepted"
          ? `${seller ? other : "You"} accepted the change to order ${ref}`
          : card.event === "confirmed"
            ? `${seller ? other : "You"} confirmed order ${ref}`
            : `${seller ? "You" : other} accepted order ${ref}`,
    sub: say(`${seller ? "they pay" : "you pay"} later${days ? `, ${days}` : ""}`),
  };
}

/** The card's own words for an order paid now, and for one paid later on
 * the seller's terms or with money going back; undefined for any other
 * card, and for the events told as any order's (ready, sent out,
 * delivered: only their steps are longer, payStatus). `current` is the
 * order's newest card, when this one is older. */
export function payCard(card: DocCard, other: string, current?: DocCard, now = new Date()): Pick<PayCard, "title" | "sub"> | undefined {
  if (!isOrder(card)) return undefined;
  if (card.event === "proposed") {
    const seller = card.doc === "order";
    return {
      title: seller ? `You wrote order ${card.reference} for ${other}` : `${other} wrote order ${card.reference} for you`,
      sub: [
        card.amount_kobo !== undefined ? naira(card.amount_kobo) : "",
        // Answered since: the card after it says how.
        current && current.event !== card.event ? "" : wrotePays(card),
        card.note ? `“${card.note}”` : "",
      ]
        .filter(Boolean)
        .join(" · "),
    };
  }
  const r = refundOf(card);
  const p = card.pay ?? (r?.missing ? LATER : undefined);
  if (!p) return laterCard(card, other, current);
  const seller = card.doc === "order";
  const ref = card.reference;
  const amount = card.amount_kobo !== undefined ? naira(card.amount_kobo) : "";
  const say = (title: string, ...sub: string[]) => ({ title, sub: [amount, ...sub].filter(Boolean).join(" · ") });
  // An older card no longer says what is still to do.
  const over = !!(current?.pay ?? current?.later) && (current?.event !== card.event || current?.pay?.paid_at !== p.paid_at);
  const money = naira(r?.amount_kobo ?? card.amount_kobo ?? 0);
  const hand = !!r?.by_hand || r?.status === "by_hand";
  const toBuyer = hand ? `${other} sends ${money} back to you for what did not come` : `${money} for what did not come is on its way to your wallet`;
  // Delivered, or the count agreed, with money to go back for the rest.
  if (r?.missing && r.status !== "sent" && (card.event === "delivered" || card.event === "agree")) {
    const who = seller ? "You" : other;
    return {
      title: card.event === "delivered" ? `${who} delivered order ${ref}` : `${who} agreed the count of order ${ref}`,
      // Gone since: the card after it says so.
      sub: current && refundOf(current)?.status === "sent" ? amount : seller ? `${money} goes back to ${other} for what did not come` : toBuyer,
    };
  }
  if (!card.pay && !MONEY_BACK.includes(card.event)) return laterCard(card, other, current);
  switch (card.event) {
    case "ordered":
      return seller
        ? say(`${other} sent order ${ref}`, over ? "" : `they pay once you accept${card.waits ? `. It waits for you: ${waitsWords(card.waits)}` : ""}`)
        : say(`You sent order ${ref}`, over ? "" : "you pay once they accept");
    case "accept":
    case "auto_accepted":
    case "change_accepted":
    case "confirmed": {
      if (p.paid_at) return undefined;
      const by = p.by && !over ? byWords(p.by, now) : "";
      if (seller) {
        const title =
          card.event === "auto_accepted"
            ? `Order ${ref} was accepted by itself`
            : card.event === "change_accepted"
              ? `${other} accepted the change to order ${ref}`
              : card.event === "confirmed"
                ? `${other} confirmed order ${ref}`
                : `You accepted order ${ref}`;
        return say(title, by ? `prepare it once they pay. They have until ${by}` : over ? "" : "prepare it once they pay");
      }
      return say(
        card.event === "change_accepted" ? `You accepted the change to order ${ref}` : card.event === "confirmed" ? `You confirmed order ${ref}` : `${other} accepted order ${ref}`,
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
  if (!isOrder(card)) return undefined;
  const p = card.pay;
  const seller = card.doc === "order";
  const at = (word: string, tone: PayCard["tone"], step: number) => ({ word, tone, steps: PAY_STEPS, step });
  // For what did not come: the order stands where it was, delivered.
  if (refundOf(card)?.missing) {
    const there = (word: string, tone: PayCard["tone"]) => (p ? at(word, tone, 4) : { word, tone, step: 3 });
    switch (card.event) {
      case "refund_short":
        return there("Refund waiting", "warn");
      case "refund_to_send":
        return there("Refund to send", "warn");
      case "refunded":
        return there("Refunded", "lime");
      case "refund_due":
      case "refund_by_hand":
        return there("Not all came", "warn");
    }
  }
  if (!p) return undefined;
  const back = (word: string, tone: PayCard["tone"], step: number) =>
    p.refund?.by_hand || p.refund?.status === "by_hand" ? { word, tone } : { word, tone, steps: refundSteps(seller), step };
  switch (card.event) {
    case "proposed":
      return seller ? at("Waiting", "plain", 0) : at("To confirm", "warn", 0);
    case "ordered":
      return seller ? at("New", "lime", 0) : at("Placed", "plain", 0);
    case "accept":
    case "auto_accepted":
    case "change_accepted":
    case "confirmed":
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
export const billGone = (o: { status?: string; total_kobo?: number; pay?: OrderPay; later?: OrderLater }): boolean => {
  const r = refundOf(o);
  return !!(r && (!r.missing || r.amount_kobo >= (o.total_kobo ?? 0))) || !!o.pay?.unpaid || o.status === "cancelled";
};
