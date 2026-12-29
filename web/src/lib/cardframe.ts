// The card frame (docs/spec/chat-tools.md §3): what a document card shows
// on its top line and its progress, from the event it carries.

import { PAY_STEPS, payStatus, toPay } from "./orderpay";
import { isDelivery, transferExpired, type DocCard } from "./linkchat";

/** blue: it is moving, with nothing for you to do. */
export type Tone = "lime" | "warn" | "danger" | "plain" | "blue";

export interface CardStatus {
  /** The pill: "Accepted", "Queried". */
  word: string;
  tone: Tone;
  /** An order's place on Placed, Accepted, On the way, Delivered (0 to 3). */
  step?: number;
  /** The steps it runs on, when they are not the document's usual ones. */
  steps?: string[];
}

export const ORDER_STEPS = ["Placed", "Accepted", "On the way", "Delivered"];
/** A delivery's steps (docs/spec/chat-riders.md): the rider's and the business's card alike. */
export const DELIVERY_STEPS = [
  "Offered",
  "Accepted",
  "Picked up",
  "Arrived",
  "Delivered",
];

/** The steps a card's progress runs on. */
export function stepsFor(card: Pick<DocCard, "doc">): string[] {
  return isDelivery(card) ? DELIVERY_STEPS : ORDER_STEPS;
}

const DELIVERY: Record<string, CardStatus> = {
  offered: { word: "Offered", tone: "warn", step: 0 },
  accepted: { word: "Accepted", tone: "lime", step: 1 },
  picked_up: { word: "Picked up", tone: "lime", step: 2 },
  arrived: { word: "At the door", tone: "lime", step: 3 },
  delivered: { word: "Delivered", tone: "lime", step: 4 },
  // Phase 4: the business confirmed it (the fee is on its way) and paid it.
  confirmed: { word: "Confirmed", tone: "lime", step: 4 },
  paid: { word: "Fee paid", tone: "lime", step: 4 },
  not_paid: { word: "Fee not paid", tone: "warn", step: 4 },
  cant: { word: "Passed", tone: "danger" },
  passed: { word: "Ran out", tone: "plain" },
  withdrawn: { word: "Withdrawn", tone: "plain" },
  released: { word: "Taken back", tone: "warn" },
};

const ORDER: Record<string, CardStatus> = {
  ordered: { word: "New", tone: "lime", step: 0 },
  offered: { word: "Offer", tone: "warn", step: 0 },
  countered: { word: "Counter", tone: "warn", step: 0 },
  confirmed: { word: "Placed", tone: "plain", step: 0 },
  auto_changed: { word: "Changed", tone: "warn", step: 0 },
  change: { word: "Change asked", tone: "warn", step: 0 },
  accept: { word: "Accepted", tone: "lime", step: 1 },
  auto_accepted: { word: "Accepted", tone: "lime", step: 1 },
  change_accepted: { word: "Accepted", tone: "lime", step: 1 },
  keep: { word: "Kept", tone: "lime", step: 1 },
  ready: { word: "Ready", tone: "lime", step: 1 },
  dispatched: { word: "On the way", tone: "lime", step: 2 },
  delivered: { word: "Delivered", tone: "lime", step: 3 },
  received: { word: "Received", tone: "lime", step: 3 },
  agree: { word: "Count agreed", tone: "lime", step: 3 },
  short: { word: "Not all came", tone: "warn", step: 3 },
  decline: { word: "Declined", tone: "danger" },
  cancel: { word: "Cancelled", tone: "danger" },
  cancel_agreed: { word: "Cancelled", tone: "danger" },
  cancelled_by_buyer: { word: "Cancelled", tone: "danger" },
  cancel_asked: { word: "Cancel asked", tone: "warn" },
};

const INVOICE: Record<string, CardStatus> = {
  bill: { word: "To pay", tone: "lime" },
  declared: { word: "Paid, they say", tone: "plain" },
  queried: { word: "Queried", tone: "warn" },
  resolved: { word: "Settled", tone: "lime" },
  reminder: { word: "Reminder", tone: "warn" },
  amended: { word: "Changed", tone: "warn" },
  voided: { word: "Cancelled", tone: "danger" },
  // A number given to pay it by transfer (the payments flow, part 1).
  transfer: { word: "By transfer", tone: "warn" },
  // The number paid into, in full or in part.
  transfer_paid: { word: "Paid", tone: "lime" },
  transfer_part: { word: "Part paid", tone: "warn" },
};

/** The card's pill and progress. */
export function cardStatus(card: DocCard, now = Date.now()): CardStatus {
  if (card.claim)
    return card.claim.status === "confirmed"
      ? { word: "Counted", tone: "lime" }
      : card.claim.status === "not_received"
        ? { word: "Not received", tone: "plain" }
        : { word: "Paid, they say", tone: "warn" };
  if (isDelivery(card))
    return (
      DELIVERY[card.event] ?? {
        word: card.event.replaceAll("_", " "),
        tone: "plain",
      }
    );
  if (card.doc === "receipt")
    return card.event === "voided" || card.receipt?.voided ? { word: "Voided", tone: "plain" } : { word: "Paid", tone: "lime" };
  if (card.doc === "credit") return { word: "Credit", tone: "plain" };
  const order = card.doc === "order" || card.doc === "purchase";
  // Paid right after the seller accepts: its own words and steps.
  const pay = payStatus(card);
  if (pay) return pay;
  if (order && card.pay && card.event !== "keep") {
    const s = cardStatus({ ...card, pay: undefined }, now);
    return s.step === undefined ? s : { ...s, steps: PAY_STEPS };
  }
  // Written by the seller, for the buyer to confirm.
  if (order && card.event === "proposed") return card.doc === "order" ? { word: "Waiting", tone: "plain", step: 0 } : { word: "To confirm", tone: "warn", step: 0 };
  // A deal no one answered in time (phase 7): nothing more happens to it.
  if (
    order &&
    card.deal?.until &&
    ["offered", "countered", "change"].includes(card.event) &&
    new Date(card.deal.until).getTime() <= now
  )
    return { word: "Lapsed", tone: "plain" };
  // A change that answers an offer is the seller's counter.
  if (order && card.event === "change" && card.was_kobo !== undefined)
    return { word: "Counter", tone: "warn", step: 0 };
  // A number that ran out with nothing landed: the seller's invoice is
  // to pay again; the buyer's number is expired.
  if (!order && transferExpired(card, now))
    return card.doc === "invoice"
      ? { word: "To pay", tone: "lime" }
      : { word: "Expired", tone: "plain" };
  const s = (order ? ORDER : INVOICE)[card.event];
  return s ?? { word: card.event.replaceAll("_", " "), tone: "plain" };
}

/** The card's kicker: "ORDER · P-7QX4KD". */
export function cardKicker(card: DocCard): string {
  if (card.doc === "receipt") return `Receipt · ${card.reference}`;
  if (card.doc === "credit") return `Credit note · ${card.reference}`;
  const word = isDelivery(card)
    ? "Delivery"
    : card.doc === "order" || card.doc === "purchase"
      ? "Order"
      : "Invoice";
  return `${word} · ${card.reference}`;
}

/** Whether a card is a change we made ourselves that needs nothing more:
 * shown as a diary line, not a card (a new document is always a card). */
export function isDiary(card: DocCard, mine: boolean): boolean {
  return (
    mine &&
    card.doc !== "receipt" &&
    card.doc !== "credit" &&
    card.event !== "ordered" &&
    card.event !== "offered" &&
    card.event !== "bill" &&
    card.event !== "transfer" &&
    card.event !== "transfer_paid" &&
    card.event !== "transfer_part" &&
    card.event !== "proposed" &&
    card.event !== "refund_short" &&
    card.event !== "refund_to_send" &&
    // Their change accepted, or their order confirmed, and now ours to pay.
    !(card.doc === "purchase" && (card.event === "change_accepted" || card.event === "confirmed") && toPay(card.pay))
  );
}
