// Places (busy-day.md, phase 7; the drawing "Places"): the business's
// branches and pickup points, who works which, and choosing one on the
// queue, To make today and a customer's checkout. The pages are
// pages/OrderPlaces.tsx (Settings › Places, a place's page, Staff by
// place), pages/OrderQueue.tsx, pages/MadeDaily.tsx and pages/PersonTools.tsx;
// the words they show and what they send are here, as pure helpers tested
// on their own.
import { timeLabel, type OrderPlace } from "./orderSettings";
import type { Hours } from "./storefront";

export const PLACES_PATH = "/v1/order-places";
export const STAFF_PATH = "/v1/order-staff";
export const staffPath = (user: string) => `${STAFF_PATH}/${encodeURIComponent(user)}`;

/** Where a place's page is: a place's own, or "new" to add one. */
export const placePage = (id: string) => `/orders/settings/places/${encodeURIComponent(id)}`;
export const NEW_PLACE = "/orders/settings/places/new";
export const STAFF_PAGE = "/orders/settings/staff";

/** One who works the orders, with the places they work (GET /v1/order-staff). */
export interface OrderStaff {
  user_id: string;
  name: string;
  role: string;
  /** The places they work; empty, every place. */
  places: string[];
  /** They run the shop, so always work every place. */
  every_place: boolean;
}

/** The place's name, or what stands for one with none. */
export const placeName = (p: Pick<OrderPlace, "name"> | undefined) => p?.name?.trim() || "A place with no name";

/** The line under a place's name: "12 Allen Avenue · Pickup here", "Delivery only". */
export function placeLine(p: Pick<OrderPlace, "address" | "pickup">): string {
  const address = p.address?.trim() ?? "";
  if (!p.pickup) return address ? `${address} · Delivery only` : "Delivery only";
  return address ? `${address} · Pickup here` : "Pickup here";
}

/** The areas a place serves, as words. */
export function zoneNames(p: Pick<OrderPlace, "zones">): string[] {
  return (p.zones ?? []).filter((z): z is string => typeof z === "string" && z.trim() !== "");
}

/** Staff who work a place: those limited to places, with it among theirs
 * or working every place (those who run the shop are not counted). */
export function staffAt(staff: OrderStaff[], place: string): OrderStaff[] {
  return staff.filter((s) => !s.every_place && (s.places.length === 0 || s.places.includes(place)));
}

/** "Ikeja, Maryland, Ogba · 3 staff"; "No delivery areas · 1 staff". */
export function areasLine(p: Pick<OrderPlace, "zones">, staff?: number): string {
  const zones = zoneNames(p);
  const areas = zones.length > 0 ? zones.join(", ") : "No delivery areas";
  if (staff === undefined) return areas;
  return `${areas} · ${staff} staff`;
}

/** The line under the list: where a new order goes. */
export function routeLine(places: Pick<OrderPlace, "name" | "main">[]): string {
  const main = places.find((p) => p.main);
  return `A new order goes to the place that serves the customer's area, or to the pickup point they choose. Anything else goes to ${main ? placeName(main) : "your main place"}.`;
}

/** What a place is sent as: name, address, pickup, zones and hours. */
export interface PlaceForm {
  name: string;
  address: string;
  pickup: boolean;
  zones: string[];
  /** Its own hours; null: the shop's. */
  hours: Hours | null;
}

export function placeForm(p?: OrderPlace & { hours?: Hours }): PlaceForm {
  return {
    name: p?.name ?? "",
    address: p?.address ?? "",
    pickup: p?.pickup ?? true,
    zones: p ? zoneNames(p) : [],
    hours: p?.hours ?? null,
  };
}

/** The body of POST /v1/order-places or PUT /v1/order-places/{id}. */
export function placeBody(f: PlaceForm): PlaceForm {
  return { name: f.name.trim(), address: f.address.trim(), pickup: f.pickup, zones: [...f.zones], hours: f.hours };
}

/** Why a place cannot be saved yet, or null. */
export function placeProblem(f: PlaceForm): string | null {
  const name = [...f.name.trim()].length;
  if (name === 0) return "Give the place a name.";
  if (name > 80) return "The name is at most 80 characters.";
  if ([...f.address.trim()].length > 200) return "The address is at most 200 characters.";
  return null;
}

/** An area ticked or unticked, kept in the shop's own order. */
export function toggleZone(chosen: string[], zone: string, all: string[]): string[] {
  const set = new Set(chosen);
  if (set.has(zone)) set.delete(zone);
  else set.add(zone);
  return all.filter((z) => set.has(z)).concat([...set].filter((z) => !all.includes(z)));
}

/** "Its open orders move to Ikeja kitchen." */
export function closeLine(places: Pick<OrderPlace, "name" | "main">[]): string {
  const main = places.find((p) => p.main);
  return `Its open orders move to ${main ? placeName(main) : "your main place"}. The main place can't be closed.`;
}

/** The days, short, Monday first. */
const SHORT = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];

/** Hours, short: "Mon–Sat 8am–9pm · Sun closed"; empty with none. */
export function hoursShort(h: Hours | null | undefined): string {
  if (!h?.days || h.days.length === 0) return "";
  const key = (i: number) => {
    const spans = h.days?.[i];
    return spans && spans.length > 0 ? spans.map((s) => `${timeLabel(s.open)}–${timeLabel(s.close)}`).join(", ") : "closed";
  };
  const parts: string[] = [];
  let i = 0;
  while (i < 7) {
    let j = i;
    while (j + 1 < 7 && key(j + 1) === key(i)) j++;
    const days = i === j ? SHORT[i] : `${SHORT[i]}–${SHORT[j]}`;
    parts.push(`${days} ${key(i)}`);
    i = j + 1;
  }
  return parts.join(" · ");
}

// --- staff by place ---

/** A member's role, as said: "owner" → "Owner". */
export function roleWords(role: string): string {
  const r = role.replace(/_/g, " ").trim();
  return r ? r[0]!.toUpperCase() + r.slice(1) : "Staff";
}

/** The places a member works, as words: "All places", "Lekki shop, Ikeja kitchen". */
export function staffPlacesWords(s: Pick<OrderStaff, "places" | "every_place">, places: Pick<OrderPlace, "id" | "name">[]): string {
  if (s.every_place || s.places.length === 0) return "All places";
  const names = s.places.map((id) => places.find((p) => p.id === id)).filter(Boolean).map((p) => placeName(p));
  return names.length > 0 ? names.join(", ") : "All places";
}

/** "Tunde Cashier · Lekki shop": a member's line. */
export const staffLine = (s: OrderStaff, places: Pick<OrderPlace, "id" | "name">[]) => `${roleWords(s.role)} · ${staffPlacesWords(s, places)}`;

/** The body of PUT /v1/order-staff/{user}: the places ticked (none: every
 * place), in the business's order. */
export function staffBody(ticked: Iterable<string>, places: Pick<OrderPlace, "id">[]): { place_ids: string[] } {
  const set = new Set(ticked);
  return { place_ids: places.filter((p) => set.has(p.id)).map((p) => p.id) };
}

// --- choosing a place: the queue, To make today ---

export interface PlaceOption {
  value: string;
  label: string;
}

/** The queue's place picker: All places and each place, only with two or
 * more; none with one. */
export function queuePlaceOptions(places: Pick<OrderPlace, "id" | "name">[] | undefined): PlaceOption[] {
  const list = places ?? [];
  if (list.length < 2) return [];
  return [{ value: "", label: "All places" }, ...list.map((p) => ({ value: p.id, label: placeName(p) }))];
}

/** To make today's picker: each place, only with two or more. */
export function toMakePlaceOptions(places: Pick<OrderPlace, "id" | "name">[] | undefined): PlaceOption[] {
  const list = places ?? [];
  if (list.length < 2) return [];
  return list.map((p) => ({ value: p.id, label: placeName(p) }));
}

/** The place a queue row names, under All places with two or more. */
export function rowPlace(placeId: string | undefined, chosen: string, places: Pick<OrderPlace, "id" | "name">[]): string {
  if (chosen || places.length < 2 || !placeId) return "";
  const p = places.find((x) => x.id === placeId);
  return p ? placeName(p) : "";
}

// --- the customer's checkout ---

/** Where an order may be collected (the shop's pickup_places). */
export interface PickupPlace {
  id: string;
  name: string;
  address?: string;
  hours?: Hours;
}

/** The pickup points to choose from: only with two or more. */
export function pickupChoices(list: PickupPlace[] | undefined): PickupPlace[] {
  return list && list.length >= 2 ? list : [];
}

/** What the order adds for where it is collected: pickup_place_id when a
 * pickup point is to be chosen and is. */
export function pickupPart(how: string | undefined, choices: PickupPlace[], chosen: string): { pickup_place_id?: string } {
  if (how !== "pickup" || choices.length === 0) return {};
  return choices.some((p) => p.id === chosen) ? { pickup_place_id: chosen } : {};
}

/** Whether the pickup point is still to be chosen before the order goes. */
export function pickupMissing(how: string | undefined, choices: PickupPlace[], chosen: string): boolean {
  return how === "pickup" && choices.length > 0 && !choices.some((p) => p.id === chosen);
}
