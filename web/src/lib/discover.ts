// Discover (docs/spec/taskiem-for-everyone.md §10): the public finding
// businesses in the Taskiem app, on You, and a business's own listing in
// Settings > Discover. What the API answers (POST /v1/discover/search,
// GET /v1/discover/{business}, GET/PUT /v1/settings/discover) and the
// words the screens build from it. Pure helpers, tested on their own.
// Kept apart from Explore (businesses finding businesses): its own
// setting, its own list.

import { ApiError } from "../api";
import type { Hours } from "./storefront";

/** A photo's sizes, by width. */
export type PhotoSizes = Record<string, string>;

/** One business a search found. */
export interface DiscoverResult {
  business: string;
  name: string;
  photo: PhotoSizes;
  category: string;
  category_name: string;
  area: string;
  open_now: boolean;
  /** "Open now, closes at 18:00", "Closed now. Opens tomorrow at 09:00". */
  line: string;
  can_chat: boolean;
  /** Taskiem checked who they are, or an agent visited them. */
  checked?: boolean;
  km?: number;
}

export interface DiscoverPhoto {
  urls: PhotoSizes;
  caption?: string;
}

/** A business's profile in Discover. */
export interface DiscoverProfile {
  business: string;
  name: string;
  tagline?: string;
  category?: string;
  category_name: string;
  area?: string;
  address?: string;
  map_link?: string;
  photo?: DiscoverPhoto;
  photos: DiscoverPhoto[];
  hours: Hours | Record<string, unknown>;
  open_now: boolean;
  line: string;
  shop?: string;
  can_chat: boolean;
  has_shop: boolean;
  has_book: boolean;
  checked?: boolean;
  /** Its stars, from people who bought from it; none below 3 ratings. */
  rating_avg?: number;
  rating_count?: number;
  /** The person's own conversation with it, when they have one. */
  chat?: string;
}

export interface DiscoverCategory {
  key: string;
  name: string;
}

export interface DiscoverLocation {
  lat: number;
  lng: number;
}

/** A business's listing, as the public sees it. */
export interface DiscoverListing {
  business: string;
  name: string;
  tagline?: string;
  category?: string;
  area?: string;
  address?: string;
  map_link?: string;
  photo?: DiscoverPhoto;
  photos: DiscoverPhoto[];
  hours: Hours | Record<string, unknown>;
  location?: DiscoverLocation;
  shop?: string;
  can_chat: boolean;
  has_shop: boolean;
  has_book: boolean;
}

export type Missing = "category" | "area" | "photo" | "hours";

/** GET/PUT /v1/settings/discover. */
export interface DiscoverSettings {
  listed: boolean;
  chosen: boolean | null;
  default: boolean;
  workspace?: boolean;
  category?: string;
  area?: string;
  hours?: Hours;
  location?: DiscoverLocation;
  missing: Missing[];
  missing_line?: string;
  shown: boolean;
  hidden?: "removed" | "reported" | "suspended";
  removed_note?: string;
  chat_off?: "orders_off" | "chats_off";
  listing: DiscoverListing;
}

/** The search as the screen holds it. */
export interface DiscoverQuery {
  q: string;
  area: string;
  /** The categories chosen in Filters, in the list's order (none: all). */
  categories: string[];
}

/** The body of POST /v1/discover/search: only what was given. The place
 * travels here, in the body, never in an address. */
export function searchBody(s: DiscoverQuery, near: DiscoverLocation | null, offset: number): Record<string, unknown> {
  const body: Record<string, unknown> = {};
  if (s.q.trim()) body.q = s.q.trim();
  if (s.area.trim()) body.area = s.area.trim();
  if (s.categories.length > 0) body.categories = s.categories;
  if (near) body.near = { lat: near.lat, lng: near.lng };
  if (offset > 0) body.offset = offset;
  return body;
}

/** A photo's address at about the width asked for (the smallest that is
 * at least that wide, else the largest). */
export function photoAt(sizes: PhotoSizes | undefined, width = 320): string | undefined {
  const all = Object.entries(sizes ?? {})
    .map(([w, url]) => [Number(w), url] as const)
    .filter(([w, url]) => Number.isFinite(w) && !!url)
    .sort((a, b) => a[0] - b[0]);
  if (all.length === 0) return Object.values(sizes ?? {}).find(Boolean);
  return (all.find(([w]) => w >= width) ?? all[all.length - 1])?.[1];
}

/** How far away: "800 m away", "2.4 km away", "15 km away". */
export function kmWords(km: number | undefined): string {
  if (km === undefined || !Number.isFinite(km) || km < 0) return "";
  if (km < 1) return `${Math.max(100, Math.round((km * 1000) / 100) * 100)} m away`;
  if (km < 10) return `${km.toFixed(1)} km away`;
  return `${Math.round(km)} km away`;
}

/** A result's line under its name: "Food and drinks · Yaba · 2.4 km away". */
export function resultLine(r: Pick<DiscoverResult, "category_name" | "area" | "km">): string {
  return [r.category_name, r.area, kmWords(r.km)].filter(Boolean).join(" · ");
}

/** "4.6 stars from 12 ratings"; nothing below 3 ratings, as on the phone. */
export function starsLine(p: Pick<DiscoverProfile, "rating_avg" | "rating_count">): string {
  if (p.rating_avg === undefined || (p.rating_count ?? 0) < 3) return "";
  return `${p.rating_avg.toFixed(1)} stars from ${p.rating_count} ratings`;
}

/** "Open now" or "Closed now", for a result's badge. */
export const openNow = (open: boolean) => (open ? "Open now" : "Closed now");

/** How many were found: "1 business", "20 businesses". */
export function foundWords(n: number, more: boolean): string {
  if (n === 0) return "No businesses found";
  const words = n === 1 ? "1 business" : `${n} businesses`;
  return more ? `${words} so far` : words;
}

/** Several categories' names in words: "Food and drinks", "Food and
 * drinks or Fashion", "Food and drinks, Fashion or Beauty", and past three
 * "Food and drinks, Fashion or 2 more" (the app's categoriesWords). */
export function categoriesWords(names: string[]): string {
  if (names.length <= 1) return names[0] ?? "";
  if (names.length <= 3) return `${names.slice(0, -1).join(", ")} or ${names[names.length - 1]}`;
  return `${names.slice(0, 2).join(", ")} or ${names.length - 2} more`;
}

/** The empty list's title: nothing in Discover at all, or nothing for this
 * search (the app's nothingTitle). */
export function nothingTitle(s: DiscoverQuery, near?: boolean): string {
  return !s.q.trim() && !s.area.trim() && s.categories.length === 0 && !near ? "No businesses in Discover yet" : "No businesses found";
}

/** Under Near me: nearest first only where the results say how far they
 * are. */
export function nearLine(results: Pick<DiscoverResult, "km">[] | undefined): string {
  const order = !results?.length ? "" : results.some((r) => r.km != null) ? "Nearest first. " : "None of these says how far it is, so they are not in order of distance. ";
  return `${order}Your place is used for this search only and is not kept.`;
}

/** What the person searched, in words, for the empty list; with nothing
 * asked, that no business is listed yet, and why (the app's nothingFound). */
export function nothingFound(s: DiscoverQuery, categoryNames: string[] = [], near?: boolean): string {
  const what = [
    s.q.trim() && ` for “${s.q.trim()}”`,
    categoryNames.length > 0 && ` in ${categoriesWords(categoryNames)}`,
    s.area.trim() && ` in ${s.area.trim()}`,
    near && " near you",
  ]
    .filter(Boolean)
    .join("");
  return what
    ? `No business found${what}. Try other words, fewer filters or another area. Only businesses with a shop page on Taskiem, or that chose to be found, are listed.`
    : "No business is listed in Discover yet. Businesses show here once they choose to be found, in Explore or in Discover.";
}

/** A refused search, profile or report, in a person's words: the
 * server's own sentence where it gives one for a person (a profile gone,
 * a report refused), ours otherwise. */
export function discoverProblem(e: unknown, what: "search" | "report" | "profile"): string | null {
  if (!(e instanceof ApiError)) return null;
  const said = e.message.trim();
  const sentence = /^[A-Z].*\.$/.test(said) ? said : "";
  if (e.status === 429)
    return what === "report" ? sentence || "You have sent many reports. Try again later." : "You are searching too fast. Wait a moment and try again.";
  if (e.status === 404 && what !== "search") return sentence || "This business is not in Discover any more.";
  // Past the last page the server keeps (an offset beyond 200).
  if (e.status === 400 && what === "search") return "That is as far as this search goes. Add a word or an area to find fewer businesses.";
  if (e.status === 403) return "Discover is for people signed in to their own account.";
  return null;
}

/** The furthest offset the server answers (400 past it). */
export const DISCOVER_MAX_OFFSET = 200;

/** Whether "Show more businesses" is offered: the server says there is
 * more, and the next page (asked from the rows received, counted before
 * any were dropped as found twice) is within the server's reach. */
export function canShowMore(more: boolean, received: number): boolean {
  return more && received > 0 && received <= DISCOVER_MAX_OFFSET;
}

/** The search as the address keeps it (?q=&area=&categories=a,b; an old
 * link's ?category= too), so Back returns to it. The person's place is
 * never put there. */
export function searchFromParams(p: URLSearchParams): DiscoverQuery {
  const categories: string[] = [];
  for (const c of [p.get("category") ?? "", ...(p.get("categories") ?? "").split(",")]) {
    const k = c.trim();
    if (k && !categories.includes(k)) categories.push(k);
  }
  return { q: p.get("q") ?? "", area: p.get("area") ?? "", categories };
}

/** The address's part for a search: only what was given. */
export function searchToParams(s: DiscoverQuery): Record<string, string> {
  const out: Record<string, string> = {};
  if (s.q.trim()) out.q = s.q;
  if (s.area.trim()) out.area = s.area;
  if (s.categories.length > 0) out.categories = s.categories.join(",");
  return out;
}

/** The key a search's results are kept under: what was asked, trimmed. */
export const searchKey = (s: DiscoverQuery) => JSON.stringify([s.q.trim(), s.area.trim(), s.categories]);

/** Rows put together: a business once, in the order they came. */
export function addResults(cur: DiscoverResult[], page: DiscoverResult[]): DiscoverResult[] {
  const have = new Set(cur.map((x) => x.business));
  return [...cur, ...page.filter((x) => !have.has(x.business))];
}

/** Where the browser's place came from, refused or not available. */
export function placeProblem(code: number | undefined, own = false): string {
  // The business saying where it is, not a customer searching.
  if (own)
    return code === 1
      ? "Your browser did not share where you are. Allow it for this site and try again, or type the place's numbers below."
      : "Your place could not be found. Try again, or type its numbers below.";
  if (code === 1) return "Your browser did not share where you are. You can still search by area.";
  if (code === 3) return "Finding where you are took too long. Try again, or search by area.";
  return "Your place could not be found. You can still search by area.";
}

/** A place on the map, as the server keeps it: three decimals (about 100 m). */
export function roundPlace(lat: number, lng: number): DiscoverLocation {
  const r = (n: number) => Math.round(n * 1000) / 1000;
  return { lat: r(lat), lng: r(lng) };
}

/** The reasons a person reports a business in Discover. */
export const DISCOVER_REPORT_REASONS: { key: "scam" | "impersonation" | "prohibited" | "offensive" | "other"; words: string }[] = [
  { key: "scam", words: "They are trying to cheat people" },
  { key: "impersonation", words: "They are pretending to be someone else" },
  { key: "prohibited", words: "They sell something not allowed" },
  { key: "offensive", words: "Rude or offensive" },
  { key: "other", words: "Something else" },
];

/** Where the chat with a business found in Discover opens: its own chat
 * when the person has one, else it is started (from: discover). A tool
 * (Their shop, Book) opens in it. */
export function chatPath(p: Pick<DiscoverProfile, "business" | "chat">, tool?: "shop" | "book"): { to: string; tool?: "shop" | "book" } {
  if (p.chat) return { to: `/you/chats/${encodeURIComponent(p.chat)}`, tool };
  const q = new URLSearchParams({ business: p.business, from: "discover" });
  if (tool) q.set("tool", tool);
  return { to: `/you/chats/new?${q.toString()}` };
}

/** Before a first chat with a business found in Discover, on a card a
 * friend shared or from a link: what it will
 * see of the person, in the words of the chat's own notice. Nothing is
 * sent to it until they agree. */
export const firstChatAsk = (name = "") => ({
  title: `Start a chat with ${name || "this business"}?`,
  body: `${name || "The business"} will see your name and phone number, for your orders and deliveries. Messages with businesses can be read by Taskiem to help with your orders.`,
  ok: "Start the chat",
  cancel: "Not now",
});

// --- the business's own listing ---

/** The switch's line under it: the default, or the business's choice. */
export function listedWords(s: Pick<DiscoverSettings, "listed" | "chosen" | "default" | "workspace">): string {
  if (s.workspace) return "A workflows workspace is not listed in Discover.";
  if (s.chosen === null)
    return s.default ? "On by default, because other businesses can find you in Explore or your shop's page is published." : "Off until you turn it on.";
  if (s.chosen === s.default) return s.listed ? "On, as you chose." : "Off, as you chose.";
  return s.listed
    ? "On, as you chose. Without your choice it would be off: other businesses can't find you in Explore and your shop's page is not published."
    : "Off, as you chose. Without your choice it would be on, because other businesses can find you in Explore or your shop's page is published.";
}

const MISSING_WORDS: Record<Missing, string> = { category: "your category", area: "your area", photo: "a photo", hours: "your hours" };

/** What the listing could still add, as a suggestion (the server's line,
 * else ours): a listing is shown without them. */
export function missingWords(s: Pick<DiscoverSettings, "missing" | "missing_line">): string {
  if (s.missing_line) return s.missing_line;
  if (s.missing.length === 0) return "";
  const parts = s.missing.map((m) => MISSING_WORDS[m]);
  const list = parts.length === 1 ? parts[0] : `${parts.slice(0, -1).join(", ")} and ${parts[parts.length - 1]}`;
  return `Add ${list} so customers can see more.`;
}

/** Why the listing is hidden, in words. */
export function hiddenWords(hidden: DiscoverSettings["hidden"], note?: string): string {
  switch (hidden) {
    case "removed":
      return `Taskiem took your listing out of Discover${note ? `: ${note.replace(/\.$/, "")}.` : "."} Customers can still reach you through your chat link.`;
    case "reported":
      return "Your listing is hidden while Taskiem looks at reports about it. It comes back if they find nothing wrong.";
    case "suspended":
      return "Your listing is hidden while your shop's page is suspended.";
    default:
      return "";
  }
}

/** Why the listing has no Chat button. */
export function chatOffWords(off: DiscoverSettings["chat_off"]): string {
  if (off === "orders_off") return "Your Orders area is off, so your listing has no Chat button. Customers see your hours and address only.";
  if (off === "chats_off") return "You are not taking chats, so your listing has no Chat button. Customers see your hours and address only.";
  return "";
}

/** Where the listing stands, in one line and a tone for the hero tag. */
export function standing(s: Pick<DiscoverSettings, "listed" | "shown" | "hidden" | "missing">): { tag: string; line: string } {
  if (!s.listed) return { tag: "Off", line: "Customers can't find you in Discover." };
  if (s.hidden) return { tag: "Hidden", line: "Your listing is hidden for now." };
  if (!s.shown) return { tag: "Not shown yet", line: "Your listing shows in Discover in a minute or so." };
  return { tag: "Listed", line: "Customers can find you in Discover." };
}


/** A map link for a place: opens the phone's map app. */
export const mapLink = (p: DiscoverLocation) => `https://www.google.com/maps/search/?api=1&query=${p.lat},${p.lng}`;

/** The business's own listing as a search would show it: the parts of a
 * result row, its hours line worked out as the server does. */
export function previewResult(l: DiscoverListing, categoryName: string, now: Date = new Date()): DiscoverResult {
  const h = hoursLine(l.hours, now);
  return {
    business: l.business,
    name: l.name,
    photo: l.photo?.urls ?? {},
    category: l.category ?? "",
    category_name: categoryName,
    area: l.area ?? "",
    open_now: h.open,
    line: h.line,
    can_chat: l.can_chat,
  };
}

// --- hours, as the server words them (engine/discover HoursLine) ---

const WEEKDAYS = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"];

function minutesOf(s: string | undefined): number {
  if (!s || !/^([01]\d|2[0-3]):[0-5]\d$/.test(s)) return -1;
  return Number(s.slice(0, 2)) * 60 + Number(s.slice(3, 5));
}

/** Lagos's weekday (Monday 0) and minutes past midnight at a moment. */
function lagosClock(now: Date): { day: number; mins: number } {
  const parts = new Intl.DateTimeFormat("en-GB", { timeZone: "Africa/Lagos", weekday: "short", hour: "2-digit", minute: "2-digit", hourCycle: "h23" }).formatToParts(now);
  const get = (t: string) => parts.find((p) => p.type === t)?.value ?? "";
  const day = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"].indexOf(get("weekday"));
  return { day: Math.max(0, day), mins: Number(get("hour")) * 60 + Number(get("minute")) };
}

type Spans = { open: string; close: string }[] | null | undefined;

/** Whether hours have the business open now, and the line under its
 * name: "Open now, closes at 18:00", "Closed now. Opens tomorrow at
 * 09:00", or "" when it keeps no hours. The server's rule, for the
 * listing's preview (a search's results carry the server's own line). */
export function hoursLine(hours: { days?: Spans[] } | Record<string, unknown> | undefined, now: Date = new Date()): { open: boolean; line: string } {
  const days = ((hours as { days?: Spans[] } | undefined)?.days ?? []) as Spans[];
  const at = (d: number) => days[d] ?? [];
  if (!Array.from({ length: 7 }, (_, d) => at(d)).some((d) => d.length > 0)) return { open: false, line: "" };
  const { day, mins } = lagosClock(now);
  const within = (sp: { open: string; close: string }, yesterday: boolean) => {
    const o = minutesOf(sp.open);
    const c = minutesOf(sp.close);
    if (o < 0 || c < 0) return false;
    return yesterday ? c < o && mins < c : mins >= o && (c <= o || mins < c);
  };
  const holds = at(day).find((sp) => within(sp, false)) ?? at((day + 6) % 7).find((sp) => within(sp, true));
  if (holds) return { open: true, line: `Open now, closes at ${holds.close}` };
  for (let add = 0; add <= 7; add++) {
    const d = (day + add) % 7;
    const spans = [...at(d)].sort((a, b) => minutesOf(a.open) - minutesOf(b.open));
    for (const sp of spans) {
      const o = minutesOf(sp.open);
      if (o < 0 || (add === 0 && o <= mins)) continue;
      const when = add === 0 ? `at ${sp.open}` : add === 1 ? `tomorrow at ${sp.open}` : add === 7 ? `next ${WEEKDAYS[d]} at ${sp.open}` : `on ${WEEKDAYS[d]} at ${sp.open}`;
      return { open: false, line: `Closed now. Opens ${when}` };
    }
  }
  return { open: false, line: "Closed now" };
}
