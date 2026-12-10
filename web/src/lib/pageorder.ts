// The page order card of the Taskiem chat (api/chat_page_order.go): an
// order from the business's page, followed from New to Delivered. The card
// keeps the order's reference; the server gives it the order as it stands
// each time the chat is read. Its words, steps and the riders it is given
// to ("Give to a rider") are here; mobile/lib/chat/page_order_card.dart
// says the same.

import { DELIVERY_STEPS, ORDER_STEPS, type Tone } from "./cardframe";
import { lagosTime } from "./bookings";
import type { Approval } from "../api";
import type { Rider } from "./riders";
import { formatPrice } from "./storefront";

export interface PageOrderRider {
  name: string;
  status: "offered" | "accepted" | "picked_up" | "arrived" | "delivered";
  /** The customer's rating of this delivery, 1 to 5. */
  rating?: number;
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
  /** Its "Needs your OK", when the person may decide it: Accept, Decline. */
  approval?: Approval;
  /** It can be given to a rider now: Assign rider. */
  assign?: boolean;
  rider?: PageOrderRider;
}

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

/** The card's steps: an order's (cardframe's), a pickup's three. */
export function pageOrderSteps(c: PageOrderCard): string[] {
  return c.fulfilment === "delivery" ? ORDER_STEPS : ["Placed", "Accepted", "Collected"];
}

const HELD = new Set(["accepted", "picked_up", "arrived"]);

/** The card's pill and where it is on its steps (none once it has ended
 * another way: declined, cancelled, refunded). */
export function pageOrderState(c: PageOrderCard): { word: string; tone: Tone; step?: number } {
  const pickup = c.fulfilment !== "delivery";
  const done = { word: pickup ? "Collected" : "Delivered", tone: "lime" as Tone, step: pickup ? 2 : 3 };
  if (c.status === "completed" || c.rider?.status === "delivered") return done;
  if (!pickup && (HELD.has(c.rider?.status ?? "") || ["dispatched", "on_the_way", "arrived"].includes(c.status ?? "")))
    return { word: "On the way", tone: "lime", step: 2 };
  switch (c.status) {
    case "received":
      return { word: c.paid ? "Paid" : "New", tone: "lime", step: 0 };
    case "price_changed":
      return { word: "Price changed", tone: "warn", step: 0 };
    case "accepted":
    case "paid":
      return { word: "Accepted", tone: "lime", step: 1 };
    case "awaiting_payment":
      return { word: "Waiting for payment", tone: "warn", step: 1 };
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

/** "Chiamaka · 2 Jollof rice, 1 Chicken · delivery to Yaba". */
export function pageOrderWhat(c: PageOrderCard): string {
  const where =
    c.fulfilment === "delivery" ? (c.zone ? `delivery to ${c.zone}` : "delivery") : c.fulfilment === "pickup" ? "pickup" : "";
  return [c.customer, c.items, where].filter(Boolean).join(" · ");
}

/** "Paid by transfer · ₦1,500 delivery inside". */
export function pageOrderPaid(c: PageOrderCard): string {
  let how: string;
  if (c.paid) how = c.paid_by === "card" ? "Paid by card" : c.paid_by === "transfer" ? "Paid by transfer" : "Paid";
  else if (c.payment === "on_delivery") how = "Pays at the door";
  else if (c.payment === "after_accept") how = "Pays after you accept";
  else if (c.payment === "at_order") how = "Not paid yet";
  else how = "No online payment";
  return c.delivery_kobo ? `${how} · ${formatPrice(c.delivery_kobo)} delivery inside` : how;
}

/** The rider's state as the owner reads it (cardframe's delivery words). */
export const RIDER_WORDS: Record<PageOrderRider["status"], string> = {
  offered: "Offered",
  accepted: "Accepted",
  picked_up: "Picked up",
  arrived: "At the door",
  delivered: "Delivered",
};

const RIDER_STEPS: PageOrderRider["status"][] = ["offered", "accepted", "picked_up", "arrived", "delivered"];

/** Where a delivery is on cardframe's DELIVERY_STEPS (Offered, Accepted,
 * Picked up, Arrived, Delivered). */
export const riderStep = (r: PageOrderRider) => Math.max(0, RIDER_STEPS.indexOf(r.status));

export { DELIVERY_STEPS };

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
        : "Free";
  const today = r.today ? (r.today === 1 ? "1 delivery today" : `${r.today} deliveries today`) : "";
  const area = r.zones.length === 0 ? "any area" : `covers ${r.zones.join(", ")}`;
  return [state, r.not_answering ? "not answering today" : "", today, area].filter(Boolean).join(" · ");
}

/** The row's end: the rider's fee and rating ("★ 4.8"), each when known. */
export function riderEnd(r: Rider): { fee: string; rating: string } {
  return {
    fee: r.fee_kobo > 0 ? formatPrice(r.fee_kobo) : "",
    rating: r.rating != null && r.ratings ? `★ ${r.rating.toFixed(1)}` : "",
  };
}
