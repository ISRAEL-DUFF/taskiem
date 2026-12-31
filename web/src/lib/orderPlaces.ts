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
  return r ? r.charAt(0).toUpperCase() + r.slice(1) : "Staff";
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

/** The queue's place picker: All places and each place (with what the
 * stage holds there, once counted: "Lekki shop · 4"), only with two or
 * more; none with one. */
export function queuePlaceOptions(places: Pick<OrderPlace, "id" | "name">[] | undefined, counts?: Record<string, number>): PlaceOption[] {
  const list = places ?? [];
  if (list.length < 2) return [];
  return [
    { value: "", label: "All places" },
    ...list.map((p) => {
      const n = counts?.[p.id];
      return { value: p.id, label: n === undefined ? placeName(p) : `${placeName(p)} · ${n}` };
    }),
  ];
}

/** The places the person works, in the business's order (the settings'
 * places, narrowed by my_places; absent, every place). */
export function myPlaces<P extends Pick<OrderPlace, "id">>(view: { places?: P[]; my_places?: string[] } | null | undefined): P[] {
  const all = view?.places ?? [];
  const mine = view?.my_places;
  return mine ? all.filter((p) => mine.includes(p.id)) : all;
}

/** To make today's "every place I work, together" (?place=all). */
export const ALL_PLACES = "all";

/** To make today's picker: All places, then each place the person works,
 * only with two or more. */
export function toMakePlaceOptions(places: Pick<OrderPlace, "id" | "name">[] | undefined): PlaceOption[] {
  const list = places ?? [];
  if (list.length < 2) return [];
  return [{ value: ALL_PLACES, label: "All places" }, ...list.map((p) => ({ value: p.id, label: placeName(p) }))];
}

/** Which of To make today's choices is on: the one asked for (?place=),
 * else the place the answer is for; the first with neither. */
export function toMakeChosen(options: PlaceOption[], asked: string, answer?: { place_id?: string; all?: boolean }): string {
  const has = (v: string) => options.some((o) => o.value === v);
  if (asked && has(asked)) return asked;
  if (answer?.all && has(ALL_PLACES)) return ALL_PLACES;
  if (answer?.place_id && has(answer.place_id)) return answer.place_id;
  return options[0]?.value ?? "";
}

// --- an order handed to another place ---

/** POST /v1/orders/{reference}/place. */
export const orderPlacePath = (reference: string) => `/v1/orders/${encodeURIComponent(reference)}/place`;

/** The places an order can be handed to: the business's others, only
 * with two or more (all of them when the order's own is not known). */
export function movePlaceOptions(places: Pick<OrderPlace, "id" | "name">[] | undefined, current?: string): PlaceOption[] {
  const list = places ?? [];
  if (list.length < 2) return [];
  return list.filter((p) => p.id !== current).map((p) => ({ value: p.id, label: placeName(p) }));
}

/** Whether the person works a place (my_places absent: every place). */
export function worksAt(view: { my_places?: string[] } | null | undefined, place: string): boolean {
  const mine = view?.my_places;
  return !mine || mine.includes(place);
}

/** "Moved to Lekki shop. Those who work there see it now." */
export function movedLine(places: Pick<OrderPlace, "id" | "name">[], id: string): string {
  const p = places.find((x) => x.id === id);
  return `Moved to ${p ? placeName(p) : "the other place"}. Those who work there see it now.`;
}

// --- an item's page ---

/** The places an item's page acts on (its today: the person's places,
 * first first): a choice only with two or more. */
export function itemPlaceOptions(today: { place_id: string }[] | undefined, places: Pick<OrderPlace, "id" | "name">[] | undefined): PlaceOption[] {
  const list = today ?? [];
  if (list.length < 2) return [];
  return list.map((d, i) => {
    const p = places?.find((x) => x.id === d.place_id);
    return { value: d.place_id, label: p ? placeName(p) : `Place ${i + 1}` };
  });
}

/** The place an item's page acts on: the one chosen while it is among
 * today's, else the first. */
export function itemPlaceAt<D extends { place_id: string }>(today: D[] | undefined, chosen: string): D | undefined {
  const list = today ?? [];
  return list.find((d) => d.place_id === chosen) ?? list[0];
}

// --- the places in order ---

/** Whether a place can move up (-1) or down (+1): the main place stays
 * first, whatever the order. */
export function canMovePlace(places: Pick<OrderPlace, "main">[], i: number, by: -1 | 1): boolean {
  const j = i + by;
  return !places[i]?.main && j >= 0 && j < places.length && !places[j]?.main;
}

/** The places' ids with one moved up (-1) or down (+1); as they were at
 * either end. */
export function movePlaceInOrder(ids: string[], id: string, by: -1 | 1): string[] {
  const i = ids.indexOf(id);
  const j = i + by;
  if (i < 0 || j < 0 || j >= ids.length) return ids;
  const next = [...ids];
  const a = next[i];
  const b = next[j];
  if (a === undefined || b === undefined) return ids;
  next[i] = b;
  next[j] = a;
  return next;
}

/** The places in the order of the ids given (any not named keep their
 * place at the end). */
export function placesInOrder<P extends { id: string }>(places: P[], ids: string[]): P[] {
  const at = new Map(ids.map((id, i) => [id, i]));
  return [...places].sort((a, b) => (at.get(a.id) ?? ids.length) - (at.get(b.id) ?? ids.length));
}

/** "Lekki shop moved up. An area two places serve goes to the first." */
export function orderedLine(p: Pick<OrderPlace, "name">, by: -1 | 1): string {
  return `${placeName(p)} moved ${by < 0 ? "up" : "down"}. An area two places serve goes to the first.`;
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

/** A week's hours in one short line, as the phone says them: "Mon to
 * Sat, 08:00–21:00", "Every day, 08:00–20:00", "Mon to Fri 09:00–17:00,
 * Sat 10:00–14:00", "Mon, Wed and Fri, 10:00–18:00"; "Hours differ by day"
 * past two kinds of day; "" with no day open. */
export function weekLine(h: Hours | null | undefined): string {
  const days = h?.days;
  if (!days || days.length !== 7) return "";
  const words = days.map((spans) => (spans ?? []).map((s) => `${s.open}–${s.close}`).join(", "));
  const runs: { from: number; to: number; words: string }[] = [];
  words.forEach((w, i) => {
    if (!w) return;
    const last = runs[runs.length - 1];
    if (last && last.to === i - 1 && last.words === w) last.to = i;
    else runs.push({ from: i, to: i, words: w });
  });
  const first = runs[0];
  if (first === undefined) return "";
  const named = (r: { from: number; to: number }) => (r.from === r.to ? SHORT[r.from] : `${SHORT[r.from]} to ${SHORT[r.to]}`);
  if (runs.length === 1) {
    return first.from === 0 && first.to === 6 ? `Every day, ${first.words}` : `${named(first)}, ${first.words}`;
  }
  if (runs.every((r) => r.words === first.words)) {
    const names = runs.map(named);
    return `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}, ${first.words}`;
  }
  if (runs.length === 2) return runs.map((r) => `${named(r)} ${r.words}`).join(", ");
  return "Hours differ by day";
}

/** Where the business's pickups are collected, for the one asked for it
 * (GET /v1/order-pickup-address). */
export interface PickupAddress {
  address: string;
  /** It is the shop page's: none is set for collecting. */
  from_shop_page: boolean;
  /** Customers with an order to collect who were given no address. */
  waiting: number;
  /** How many places orders are collected from. */
  places: number;
}

export const PICKUP_ADDRESS_API = "/v1/order-pickup-address";

const customers = (n: number) => `${n} ${n === 1 ? "customer" : "customers"}`;

/** The button that saves the address: who is told by it. */
export const pickupSaveWords = (waiting: number) => (waiting > 0 ? `Save and tell ${customers(waiting)}` : "Save");

/** What is said once it is saved. */
export const pickupSavedWords = (told: number) => (told > 0 ? `Address saved. ${customers(told)} told where to collect` : "Address saved");

/** The way to an address in the maps app. */
export const directionsTo = (address: string) => `https://www.google.com/maps/dir/?api=1&destination=${encodeURIComponent(address)}`;

/** The one place orders are collected from, when there is nothing to
 * choose; undefined with several, or from a server that does not say. */
export function onlyPickup<T>(list: T[] | undefined): T | undefined {
  return list?.length === 1 ? list[0] : undefined;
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
