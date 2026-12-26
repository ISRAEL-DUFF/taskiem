// An order's card in a person's chat with a business, as it is now
// (docs/spec/busy-day.md, phase 6): the server gives the card its order
// each time the chat is read (`card.order`, api/order_card.go), on both
// sides. These are the words and the step bar the card is drawn from, and
// the rating sheet's (GET/POST /v1/me/chats/{id}/ratings/{reference}).
// Pure helpers, tested on their own.

import type { PickupPlace } from "./orderPlaces";
import { formatPrice } from "./storefront";

/** One step of an order's way through the business's stages. */
export interface OrderCardStep {
  stage: string;
  name: string;
  done: boolean;
  now?: boolean;
  at?: string;
}

/** An item taken off an order, with what goes back for it. */
export interface OrderCardRemoved {
  name: string;
  quantity: number;
  refund_kobo?: number;
  refunded?: boolean;
}

/** An order card's order as it is when read (OpenAPI OrderCardLive). */
export interface OrderCardLive {
  stage: string;
  /** What the card's state is called: Preparing, Ready, Delivered… */
  name: string;
  /** Where it is in words: "Ready for pickup", "On the way with Bayo". */
  line?: string;
  steps?: OrderCardStep[];
  rider?: string;
  /** Where a pickup is collected, once accepted and until it is; absent
   * while the business has said no address. */
  pickup_from?: PickupPlace;
  /** The rider's number, on the customer's side, while the rider has it. */
  rider_phone?: string;
  removed?: OrderCardRemoved[];
  usual_minutes?: number;
  /** The person's side: delivered or collected, theirs to rate now. */
  can_rate?: boolean;
  rated?: boolean;
  /** Their stars for the business (0 when they rated only its items). */
  stars?: number;
}

export type OrderTone = "warn" | "lime" | "plain" | "danger";

/** The card's pill: what the business calls where it is, in the tone of
 * the stage (waiting on someone, under way, there, or did not go ahead). */
export function orderPill(o: Pick<OrderCardLive, "stage" | "name">): { label: string; tone: OrderTone } {
  switch (o.stage) {
    case "to_accept":
    case "awaiting":
      return { label: o.name, tone: "warn" };
    case "ready":
    case "on_the_way":
    case "done":
      return { label: o.name, tone: "lime" };
    case "cancelled":
      return { label: o.name, tone: o.name === "Declined" ? "danger" : "plain" };
    default:
      return { label: o.name, tone: "plain" };
  }
}

/** The step bar: each part done or not, the current one marked; none for
 * an order that did not go ahead. */
export interface StepBar {
  parts: { name: string; done: boolean; now: boolean; at?: string }[];
  /** How far it went, for a screen reader: "Preparing, step 2 of 4". */
  label: string;
}

export function stepBar(o: Pick<OrderCardLive, "stage" | "steps">): StepBar | null {
  if (o.stage === "cancelled" || !o.steps || o.steps.length === 0) return null;
  const parts = o.steps.map((s) => ({ name: s.name, done: s.done, now: !!s.now, at: s.at }));
  const at = parts.findIndex((p) => p.now);
  const label = at >= 0 ? `${parts[at]?.name}, step ${at + 1} of ${parts.length}` : `Not accepted yet, ${parts.length} steps to go`;
  return { parts, label };
}

/** An item taken off, in words: "Parfait was sold out, ₦3,000 refunded"
 * (or "coming back" until it has gone back). */
export function removedWords(r: OrderCardRemoved): string {
  const what = r.quantity > 1 ? `${r.quantity} × ${r.name} were sold out` : `${r.name} was sold out`;
  if (!r.refund_kobo || r.refund_kobo <= 0) return what;
  return `${what}, ${formatPrice(r.refund_kobo)} ${r.refunded ? "refunded" : "coming back"}`;
}

/** "about 40 minutes", "about 1 hour", "about 1 hour 15 minutes". */
function aboutMinutes(m: number): string {
  if (m < 60) return `about ${m} ${m === 1 ? "minute" : "minutes"}`;
  const h = Math.floor(m / 60);
  const r = m % 60;
  const hours = `${h} ${h === 1 ? "hour" : "hours"}`;
  return r ? `about ${hours} ${r} minutes` : `about ${hours}`;
}

/** How long the place's orders usually take, while this one is made. */
export function usualWords(minutes: number | undefined): string {
  if (!minutes || minutes <= 0) return "";
  return `Usually ready in ${aboutMinutes(minutes)}`;
}

/** The line under the figure: what is in it, and whether it is paid:
 * "2 × Parfait, 1 × Jollof · paid", "… · ₦2,000 paid" when part-paid. */
export function orderLine(c: { line?: string; paid_kobo?: number; due_kobo?: number; status?: string }): string {
  const got = c.paid_kobo ?? 0;
  let paid = "";
  if (got > 0) paid = c.due_kobo === undefined || c.due_kobo <= 0 ? "paid" : `${formatPrice(got)} paid`;
  else if (c.status === "paid") paid = "paid";
  return [c.line ?? "", paid].filter(Boolean).join(" · ");
}

/** "Order · P-NT5A5Y", "Booking · BK-2X". */
export function orderKicker(kind: string, reference: string | undefined): string {
  return reference ? `${kind} · ${reference}` : kind;
}

/** Stars in words, for a screen reader: "1 star", "4 stars". */
export const starsWords = (n: number) => (n === 1 ? "1 star" : `${n} stars`);

/** Your rating of one of your orders or bookings (OpenAPI PersonRating). */
export interface PersonRating {
  reference: string;
  business: string;
  booking: boolean;
  shown_as: string;
  can_rate: boolean;
  closed?: string;
  items: { item_id: string; kind: "product" | "service"; name: string; photo?: string; stars?: number }[];
  business_stars?: number;
  words: string;
  rated_at?: string;
  change_until?: string;
  removed?: boolean;
}

export const MAX_RATING_WORDS = 500;

/** What Send posts: the business's stars, the items given stars, the
 * words; null while nothing has a star (the server wants one at least). */
export function ratingBody(business: number, items: Record<string, number>, words: string): { business_stars: number; words: string; items: { item_id: string; stars: number }[] } | null {
  const given = Object.entries(items)
    .filter(([, n]) => n >= 1 && n <= 5)
    .map(([item_id, stars]) => ({ item_id, stars }));
  const b = business >= 1 && business <= 5 ? business : 0;
  if (b === 0 && given.length === 0) return null;
  return { business_stars: b, words: words.trim().slice(0, MAX_RATING_WORDS), items: given };
}

/** Who the words show as, under the box. */
export function shownAsWords(r: Pick<PersonRating, "shown_as" | "business">): string {
  const name = r.shown_as.trim();
  const stop = name.endsWith(".") ? "" : ".";
  return `Your words show as ${name}${stop} Stars without words show no name, not even to ${r.business}.`;
}

/** The line under the business's row. */
export const businessRowLine = (booking: boolean) => (booking ? "Their service and how they treated you" : "Their service, packing and delivery");

/** The rider to call, on the customer's side while the rider has the
 * order: their name (or "Your rider"), the number as given and its tel:
 * link; null with no number to dial. */
export function riderCall(o: Pick<OrderCardLive, "rider" | "rider_phone">): { name: string; phone: string; href: string } | null {
  const phone = o.rider_phone?.trim() ?? "";
  const digits = phone.replace(/[^\d+]/g, "");
  if (!/\d{3,}/.test(digits)) return null;
  return { name: o.rider?.trim() || "Your rider", phone, href: `tel:${digits}` };
}
