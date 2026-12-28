import { hoursLine } from "./discover";
import type { PayLater } from "./orderpay";
import { formatPrice } from "./storefront";

// How a business has an order from a linked supplier (docs/spec/
// business-links.md, "Pickup or delivery"): from what the seller offers
// (GET /v1/supplier-prices/{link}/checkout), the buyer picks pickup (at one
// of its pickup places, when it has two or more) or delivery (to the
// business's address, in one of its areas at that area's fee). A seller
// offering neither is ordered from as before: nothing asked, nothing sent.

export interface SellerZone {
  name: string;
  fee_kobo: number;
  /** The place it is delivered from, when the seller has several. */
  from?: string;
}

export interface SellerPickupPlace {
  id: string;
  name: string;
  address: string;
  hours?: Record<string, unknown>;
  pickup: boolean;
  zones: string[];
}

export interface SellerCheckout {
  pickup: boolean;
  delivery: boolean;
  zones: SellerZone[];
  /** Only when there are two or more to choose from; else []. */
  pickup_places: SellerPickupPlace[];
  /** Where the business's orders are delivered ("" when none is saved). */
  deliver_to: { address: string; phone: string };
  /** How the order can be paid (absent on an older server: later only). */
  pay?: { now: boolean; later?: PayLater };
}

export type Way = "pickup" | "delivery";

/** What the buyer has chosen on the review. */
export interface CheckoutChoice {
  way: Way | "";
  zone: string;
  placeId: string;
  /** A new address is typed (Change, or none saved yet). */
  typing: boolean;
  address: string;
  phone: string;
  /** Keep the typed address for next time. */
  save: boolean;
}

/** The ways the seller offers, pickup first. */
export function checkoutWays(c: SellerCheckout | null | undefined): Way[] {
  if (!c) return [];
  return [...(c.pickup ? (["pickup"] as const) : []), ...(c.delivery ? (["delivery"] as const) : [])];
}

/** Whether the seller asks anything: with neither way on, nothing shows. */
export const offersWay = (c: SellerCheckout | null | undefined) => checkoutWays(c).length > 0;

const saved = (c: SellerCheckout) => (c.deliver_to?.address ?? "").trim() !== "";

/** Where the review starts: the one way offered; with both, delivery when
 * the business has an address saved (as a seller offering neither does),
 * else pickup. A single area is chosen for it. */
export function firstChoice(c: SellerCheckout | null | undefined): CheckoutChoice {
  const ways = checkoutWays(c);
  const way: Way | "" = ways.length > 1 ? (c && saved(c) ? "delivery" : "pickup") : (ways[0] ?? "");
  const zones = c?.zones ?? [];
  return {
    way,
    zone: zones.length === 1 ? (zones[0]?.name ?? "") : "",
    placeId: "",
    typing: !!c && !saved(c),
    address: "",
    phone: c?.deliver_to?.phone ?? "",
    save: true,
  };
}

/** The delivery fee of the area chosen; 0 for pickup or no area. */
export function deliveryFee(c: SellerCheckout | null | undefined, ch: CheckoutChoice): number {
  if (!c || ch.way !== "delivery") return 0;
  return (c.zones ?? []).find((z) => z.name === ch.zone)?.fee_kobo ?? 0;
}

/** What the order costs with its delivery. */
export const checkoutTotal = (items: number, c: SellerCheckout | null | undefined, ch: CheckoutChoice) => items + deliveryFee(c, ch);

/** What still stops Place order, in a few words; "" when nothing does. */
export function checkoutMissing(c: SellerCheckout | null | undefined, ch: CheckoutChoice): string {
  if (!offersWay(c) || !c) return "";
  if (!ch.way) return "Choose pickup or delivery.";
  const places = c.pickup_places ?? [];
  if (ch.way === "pickup") {
    if (places.length > 1 && !places.some((p) => p.id === ch.placeId)) return "Choose where you pick it up.";
    return "";
  }
  if (ch.typing && ch.address.trim() === "") return "Add your delivery address.";
  const zones = c.zones ?? [];
  if (zones.length > 0 && !zones.some((z) => z.name === ch.zone)) return "Choose a delivery area.";
  return "";
}

/** What the order adds to its request: nothing for a seller offering
 * neither way; else the way, and for it the place, the area and a typed
 * address (with whether to keep it). A saved address is not sent: the
 * server uses it. */
export function checkoutBody(
  c: SellerCheckout | null | undefined,
  ch: CheckoutChoice,
): {
  fulfilment?: Way;
  zone?: string;
  pickup_place_id?: string;
  deliver_to?: { address: string; phone: string };
  save_deliver_to?: boolean;
} {
  if (!c || !offersWay(c) || !ch.way) return {};
  if (ch.way === "pickup") {
    return (c.pickup_places ?? []).some((p) => p.id === ch.placeId) ? { fulfilment: "pickup", pickup_place_id: ch.placeId } : { fulfilment: "pickup" };
  }
  return {
    fulfilment: "delivery",
    ...((c.zones ?? []).some((z) => z.name === ch.zone) ? { zone: ch.zone } : {}),
    ...(ch.typing ? { deliver_to: { address: ch.address.trim(), phone: ch.phone.trim() }, save_deliver_to: ch.save } : {}),
  };
}

/** An area as it is chosen: "Yaba · ₦2,500 · from Ojota depot", "Lekki · Free". */
export function zoneLabel(z: SellerZone): string {
  return [z.name, z.fee_kobo > 0 ? formatPrice(z.fee_kobo) : "Free", z.from ? `from ${z.from}` : ""].filter(Boolean).join(" · ");
}

/** A pickup place's line under its name (a supplier's, or a shop's
 * for a person): its address, and whether it is
 * open now from its hours ("Open now, closes at 18:00"). */
export function placeLine(p: { address?: string; hours?: Parameters<typeof hoursLine>[0] }, now: Date = new Date()): { address: string; hours: string; open: boolean } {
  const h = hoursLine(p.hours, now);
  return { address: p.address ?? "", hours: h.line, open: h.open };
}

/** The delivery line on an order: "Delivery · Yaba", "Delivery". */
export const deliveryWords = (zone: string | null | undefined) => (zone ? `Delivery · ${zone}` : "Delivery");
