// The order card of the Taskiem chat (api/chat_page_order.go,
// api/order_finish.go): one card an order, changing in place as it moves,
// asking only what comes next. The card keeps the order's reference; the
// server gives it the order as it stands each time the chat is read. Its
// words, steps and the riders it is given to ("Give to a rider") are here;
// mobile/lib/chat/page_order_card.dart says the same.

import type { Tone } from "./cardframe";
import { lagosTime } from "./bookings";
import type { Approval } from "../api";
import { notTapped, type Rider } from "./riders";
import { naira } from "./invoices";

export interface PageOrderRider {
  name: string;
  status: "offered" | "accepted" | "picked_up" | "arrived" | "delivered";
  /** The customer's rating of this delivery, 1 to 5. */
  rating?: number;
  /** Their number, while they have the order. */
  phone?: string;
  /** When an offer not answered passes on. */
  expires_at?: string;
  picked_up_at?: string;
  delivered_at?: string;
  /** Their pay for it, to those who run the storefront. */
  fee_kobo?: number;
  fee_paid?: string;
}

/** The one thing an order needs now. */
export type OrderNext = "" | "give_rider" | "deliver_self" | "ready" | "collected" | "delivered";

/** What an order needs (GET /v1/storefront/orders/{reference}, and its card). */
export interface OrderNeeds {
  next: OrderNext;
  also: string[];
  self: boolean;
}

export interface PageOrderCard {
  reference: string;
  /** The order cannot be read now: the card is its reference alone. */
  gone?: boolean;
  status?: string;
  customer?: string;
  items?: string;
  fulfilment?: string;
  zone?: string;
  total_kobo: number;
  delivery_kobo?: number;
  payment?: string;
  paid_by?: string;
  paid?: boolean;
  /** What is still to pay, its deposit paid. */
  left_kobo?: number;
  /** Its "Needs your OK", when the person may decide it: Accept, Decline. */
  approval?: Approval;
  /** Where it is in the business's day. */
  stage?: string;
  /** The one thing it needs now; absent while it waits for someone else. */
  next?: OrderNext;
  /** What else can be done: deliver_self, give_rider, give_other,
   * add_rider, delivered_for_rider, pay_fee. */
  also?: string[];
  /** The place a pickup is collected from, while its customer has been
   * given no address for it (for those who can add one). */
  address_missing?: string;
  /** The business is delivering it itself. */
  self?: boolean;
  rider?: PageOrderRider;
}

/** "Tolu doesn't know where to collect it". */
export const noAddressWords = (c: Pick<PageOrderCard, "customer">) => `${c.customer && !c.customer.includes("•") ? c.customer : "The customer"} doesn’t know where to collect it`;

/** A page_order message's text, or null when it is not one. */
export function parsePageOrder(text: string): PageOrderCard | null {
  try {
    const v = JSON.parse(text) as Partial<PageOrderCard>;
    if (typeof v.reference !== "string" || !v.reference) return null;
    return { ...v, reference: v.reference, total_kobo: typeof v.total_kobo === "number" ? v.total_kobo : 0 };
  } catch {
    return null;
  }
}

/** The card's steps: with a rider four; the business's own delivery and a
 * pickup three. */
export function pageOrderSteps(c: PageOrderCard): string[] {
  const first = c.paid ? "Paid" : c.status === "received" ? "Placed" : "Accepted";
  if (c.fulfilment !== "delivery") return [first, "Ready", "Collected"];
  if (c.self) return [first, "You have it", "Delivered"];
  // No rider to give it to, or gone out with none.
  if (!c.rider && (c.next === "deliver_self" || c.status === "completed" || c.status === "on_the_way")) return [first, "On the way", "Delivered"];
  return [first, "With rider", "On the way", "Delivered"];
}

/** "Musa" of "Musa Bello". */
export const riderFirst = (r: { name: string }) => r.name.trim().split(/\s+/)[0] ?? r.name;

/** The card's pill and where it is on its steps (none once it has ended
 * another way: declined, cancelled, refunded). */
export function pageOrderState(c: PageOrderCard): { word: string; tone: Tone; step?: number } {
  const delivery = c.fulfilment === "delivery";
  const last = pageOrderSteps(c).length - 1;
  if (c.status === "completed" || c.rider?.status === "delivered") return { word: delivery ? "Delivered" : "Collected", tone: "lime", step: last };
  if (delivery && c.rider)
    switch (c.rider.status) {
      case "offered":
        return { word: `Asked ${riderFirst(c.rider)}`, tone: "warn", step: 0 };
      case "accepted":
        return { word: `${riderFirst(c.rider)} has it`, tone: "blue", step: 1 };
      case "picked_up":
        return { word: "On the way", tone: "blue", step: 2 };
      case "arrived":
        return { word: "At the door", tone: "blue", step: 2 };
    }
  if (c.self) return { word: "You have it", tone: "blue", step: 1 };
  if (delivery && ["dispatched", "on_the_way", "arrived"].includes(c.status ?? "")) return { word: "On the way", tone: "blue", step: last - 1 };
  switch (c.next) {
    case "give_rider":
      return { word: "Needs a rider", tone: "warn", step: 0 };
    case "deliver_self":
      return { word: "To deliver", tone: "warn", step: 0 };
    case "ready":
      return { word: "To collect", tone: "warn", step: 0 };
    case "collected":
      return c.stage === "ready" ? { word: "Ready", tone: "blue", step: 1 } : { word: "To collect", tone: "warn", step: 0 };
  }
  switch (c.status) {
    case "received":
      return { word: c.paid && !c.left_kobo ? "Paid" : "New", tone: "lime", step: 0 };
    case "price_changed":
      return { word: "Price changed", tone: "warn", step: 0 };
    case "accepted":
    case "paid":
      return { word: "Accepted", tone: "lime", step: 0 };
    case "awaiting_payment":
      return { word: "Waiting for payment", tone: "warn", step: 0 };
    case "declined":
      return { word: "Declined", tone: "danger" };
    case "refund_due":
      return { word: "Refund due", tone: "warn" };
    case "refunded":
      return { word: "Refunded", tone: "plain" };
    case "cancelled":
      return { word: "Cancelled", tone: "plain" };
    case "expired":
      return { word: "Expired", tone: "plain" };
  }
  return { word: (c.status ?? "").replaceAll("_", " ") || "Order", tone: "plain" };
}

/** How it is paid: "Paid by transfer", "Pays at the door". */
export function pageOrderPaid(c: PageOrderCard): string {
  if (c.left_kobo) return `${naira(c.left_kobo)} still to pay`;
  if (c.paid) return c.paid_by === "card" ? "Paid by card" : c.paid_by === "transfer" ? "Paid by transfer" : "Paid";
  if (c.payment === "on_delivery") return "Pays at the door";
  if (c.payment === "after_accept") return "Pays after you accept";
  if (c.payment === "at_order") return "Not paid yet";
  return "No online payment";
}

/** "Chiamaka · 2 Jollof rice · Paid · delivery to Yaba, ₦1,500 inside". */
export function pageOrderWhat(c: PageOrderCard): string {
  let where = c.fulfilment === "delivery" ? (c.zone ? `delivery to ${c.zone}` : "delivery") : c.fulfilment === "pickup" ? "they collect it" : "";
  if (c.delivery_kobo) where = `${where}, ${naira(c.delivery_kobo)} inside`;
  return [c.customer, c.items, pageOrderPaid(c), where].filter(Boolean).join(" · ");
}

/** How far the rider is, with its time: "Has 4 min to accept", "Picked up
 * 14:05", "Delivered 14:31". */
export function riderLine(r: PageOrderRider, now: number = Date.now()): string {
  switch (r.status) {
    case "offered": {
      const left = r.expires_at ? new Date(r.expires_at).getTime() - now : 0;
      return left > 0 ? `Has ${Math.ceil(left / 60_000)} min to accept` : "Has not answered yet";
    }
    case "accepted":
      return "Coming to pick it up";
    case "picked_up":
      return r.picked_up_at ? `Picked up ${lagosTime(r.picked_up_at)}` : "Picked up";
    case "arrived":
      return "At the door";
    case "delivered":
      return r.delivered_at ? `Delivered ${lagosTime(r.delivered_at)}` : "Delivered";
  }
}

/** The one thing asked, on the button ("" while nothing is). */
export const NEXT_WORDS: Record<OrderNext, string> = {
  "": "",
  give_rider: "Give to a rider",
  deliver_self: "I'll deliver it myself",
  ready: "It's ready",
  collected: "They've collected it",
  delivered: "I've delivered it",
};

/** The other way, in words under the button ("" for what is only in ⋯). */
export function alsoWords(what: string, r?: PageOrderRider): string {
  switch (what) {
    case "deliver_self":
      return "I'll deliver it myself";
    case "give_rider":
      return "Give to a rider instead";
    case "give_other":
      return "Give to someone else";
    case "add_rider":
      return "Add a rider";
    case "pay_fee":
      return r ? `Pay ${riderFirst(r)}'s fee, ${naira(r.fee_kobo ?? 0)}` : "";
  }
  return "";
}

/** The batch action that does a step the business takes itself, and what
 * is said once it is done. */
export function stepOf(what: string, reference: string): { action: "deliver_self" | "ready" | "done"; said: string } | undefined {
  switch (what) {
    case "deliver_self":
      return { action: "deliver_self", said: `You have ${reference}. The customer is told it's on the way` };
    case "ready":
      return { action: "ready", said: `${reference} is ready. The customer is told` };
    case "collected":
      return { action: "done", said: `${reference} is collected` };
    case "delivered":
    case "delivered_for_rider":
      return { action: "done", said: `${reference} is delivered` };
  }
  return undefined;
}

/** "Chiamaka rated the delivery 5 of 5". */
export function ratingLine(c: PageOrderCard): string {
  const n = c.rider?.rating;
  if (!n) return "";
  const who = c.customer && !c.customer.includes("•") ? c.customer : "The customer";
  return `${who} rated the delivery ${n} of 5`;
}

// --- Give to a rider: each rider's row (decided with the founder on 10
// December 2026: areas, free or busy, deliveries today, fee and rating; no
// distance; riders off or not covering the order's area last, greyed). ---

/** Whether a rider covers an area: all areas when they name none. */
export const covers = (r: Pick<Rider, "zones">, zone?: string) =>
  !zone || r.zones.length === 0 || r.zones.some((z) => z.toLowerCase() === zone.toLowerCase());

/** Off now, or not covering the order's area: last, greyed. */
export const riderAside = (r: Rider, zone?: string) => r.presence.state === "off" || !covers(r, zone);

/** The riders in the order they are shown: free, then busy, then those
 * off or not covering the area; otherwise as the server gave them. */
export function ridersInOrder(list: Rider[], zone?: string): Rider[] {
  const rank = (r: Rider) => (riderAside(r, zone) ? 2 : r.presence.state === "busy" ? 1 : 0);
  return list
    .map((r, i) => ({ r, i }))
    .sort((a, b) => rank(a.r) - rank(b.r) || a.i - b.i)
    .map((x) => x.r);
}

/** "Free · 3 deliveries today · covers Yaba". */
export function riderRowLine(r: Rider): string {
  const state =
    r.presence.state === "busy"
      ? r.presence.until
        ? `Busy till ${lagosTime(r.presence.until)}`
        : "Busy"
      : r.presence.state === "off"
        ? "Off now"
        : notTapped(r)
          ? "Has not tapped the link yet, so cannot accept"
          : "Free";
  const today = r.today ? (r.today === 1 ? "1 delivery today" : `${r.today} deliveries today`) : "";
  const area = r.zones.length === 0 ? "any area" : `covers ${r.zones.join(", ")}`;
  return [state, r.not_answering ? "not answering today" : "", today, area].filter(Boolean).join(" · ");
}

/** The row's end: the rider's fee and rating ("★ 4.8"), each when known. */
export function riderEnd(r: Rider): { fee: string; rating: string } {
  return {
    fee: r.fee_kobo > 0 ? naira(r.fee_kobo) : "",
    rating: r.rating != null && r.ratings ? `★ ${r.rating.toFixed(1)}` : "",
  };
}
