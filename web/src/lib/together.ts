// Paying together on the web (docs/spec/pay-together.md, phase 2): one bill
// of a group's, paid by its members each from their own wallet into the
// group's. What the API answers, the words of a bill, whose share is
// whose, and how one is shared out. Pure helpers, tested on their own; the
// pages (Together.tsx) use them. The phone app's are the same
// (mobile/lib/chat/together.dart): a word changed here is changed there.

import { naira, toKobo } from "./invoices";

// --- what the API answers ---

export interface TogetherPerson {
  person_id: string;
  name: string;
}

/** One share of a bill: a flat's, or a member's. */
export interface TogetherShare {
  id: string;
  unit_id: string;
  name: string;
  people: TogetherPerson[];
  /** 1, or more for a part of what others did not pay. */
  round: number;
  amount_kobo: number;
  state: "asked" | "left_out" | "paid" | "returning" | "returned";
  paid_by?: string;
  paid_at?: string;
  mine: boolean;
  cant?: boolean;
}

export interface TogetherPayee {
  kind: "bank" | "wallet";
  name: string;
  bank?: string;
  last4?: string;
  /** It goes to who asked, so two others must agree. */
  asker: boolean;
  person_id?: string;
}

export type TogetherState = "collecting" | "short" | "waiting_yes" | "sending" | "done" | "stuck" | "returning" | "returned";
export type TogetherCan = "pay" | "cancel" | "remind" | "cant" | "yes" | "no" | "more_days" | "share_gap" | "give_back" | "again";

export interface TogetherBack {
  amount_kobo: number;
  state: "going" | "back" | "stuck";
  reason: "ended" | "late" | "twice" | "change";
  sent_at?: string;
}

/** A bill a group pays together, as the person sees it. */
export interface Together {
  id: string;
  group_id: string;
  message_id?: string;
  photo_message_id?: string;
  what: "light" | "water" | "repair" | "security" | "event" | "trip" | "gift" | "other";
  title: string;
  total_kobo: number;
  amount_kobo: number;
  fee_kobo: number;
  paid_kobo: number;
  state: TogetherState;
  why?: "cancelled" | "given_back" | "silence" | "group_gone" | "group_closed";
  ends_at?: string;
  waits?: "limit" | "hold" | "bank";
  stuck_why?: "refused" | "reversed";
  sent_at?: string;
  payee?: TogetherPayee;
  due_on: string;
  asked_by: string;
  asker_id?: string;
  mine: boolean;
  created_at: string;
  building: boolean;
  shares: TogetherShare[];
  yeses: { person_id: string; name: string; yes: boolean; at: string; mine: boolean }[];
  yes_needed: number;
  gap?: { kobo: number; units: number; payers: number; each_kobo: number };
  more_days_left: number;
  careful: ("new_group" | "by_link" | "not_contact")[];
  back: TogetherBack[];
  can: TogetherCan[];
}

/** A `together` event of the live connection. */
export interface LiveTogether {
  together: Together;
}

/** What a group said it is, and its flats. */
export interface GroupUnits {
  /** null until someone says. */
  building: boolean | null;
  units: { id: string; label: string; people: TogetherPerson[]; mine: boolean }[];
  only_admins_ask: boolean;
  can_edit: boolean;
}

/** A group's own wallet. */
export interface GroupMoney {
  available: boolean;
  open: boolean;
  on_hold?: boolean;
  name?: string;
  suggested_name?: string;
  bank_fee_kobo: number;
  test?: boolean;
}

// --- words ---

/** What a bill is for: its key, its name, its icon. */
export const TOGETHER_WHATS: { key: Together["what"]; words: string; icon: string }[] = [
  { key: "water", words: "Water", icon: "drop" },
  { key: "repair", words: "Repair", icon: "wrench" },
  { key: "security", words: "Security", icon: "approvals" },
  { key: "event", words: "Event", icon: "calendar" },
  { key: "trip", words: "Trip", icon: "bus" },
  { key: "gift", words: "Gift", icon: "gift" },
  { key: "other", words: "Something else", icon: "money" },
];

/** The same, those a group is likelier to pay for first: a building's where
 * flats, shops or houses pay a share, people's otherwise. */
export const togetherWhatsFor = (building: boolean) =>
  building ? TOGETHER_WHATS : ["event", "trip", "gift", "repair", "water", "security", "other"].flatMap((k) => TOGETHER_WHATS.filter((w) => w.key === k));

const LIKE: Partial<Record<Together["what"], string>> = { water: "Water tanker", security: "The gate man", event: "End of year party", trip: "Bus to Badagry", gift: "Gift for Tolu", other: "Diesel for the generator" };
/** A bill's name, as an example of one. */
export const togetherLike = (what: Together["what"]): string => LIKE[what] ?? "Water pump repair";

export const togetherIcon = (what: string) => TOGETHER_WHATS.find((w) => w.key === what)?.icon ?? "money";

const DAYS = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];
export const MONTHS = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];

/** The day now in Lagos ("2026-11-17"), where a bill's day is counted. */
export const lagosDay = (now: Date): string => new Date(now.getTime() + 3600_000).toISOString().slice(0, 10);

/** A day some days on from another ("2026-11-24"). */
export const dayAfter = (ymd: string, days: number): string => new Date(Date.parse(`${ymd}T00:00:00Z`) + days * 86400_000).toISOString().slice(0, 10);

/** A bill's day, from now: "today", "tomorrow", "Friday", "12 February". */
export function togetherDay(ymd: string, now: Date): string {
  const at = Date.parse(`${ymd}T00:00:00Z`);
  if (Number.isNaN(at)) return ymd;
  const n = Math.round((at - Date.parse(`${lagosDay(now)}T00:00:00Z`)) / 86400_000);
  const d = new Date(at);
  if (n === 0) return "today";
  if (n === 1) return "tomorrow";
  if (n === -1) return "yesterday";
  if (n > 1 && n < 7) return DAYS[d.getUTCDay()] ?? ymd;
  return `${d.getUTCDate()} ${MONTHS[d.getUTCMonth()]}`;
}

/** "7 flats", "1 person". */
export const togetherCount = (n: number, place: string): string => (place ? `${n} ${place}${n === 1 ? "" : "s"}` : `${n} ${n === 1 ? "person" : "people"}`);

/** What a group calls those that pay a share, from their names: "flat" of
 * Flat 1 and Flat 2, "shop" of Shop 1; "place" where most have no such
 * name. The server says the same (unitsCalled). */
export function togetherPlace(labels: string[]): string {
  const first = labels.map((l) => l.trim().toLowerCase().split(/\s+/)[0]);
  return ["flat", "shop", "room", "house", "unit"].find((w) => first.filter((f) => f === w).length * 2 > labels.length) ?? "place";
}

/** Of a bill, or a group's list: "" where each person pays a share. */
export const togetherPlaceOf = (b: Together): string => (b.building ? togetherPlace([...new Map(b.shares.map((s) => [s.unit_id, s.name])).values()]) : "");
export const togetherUnitsPlace = (u: GroupUnits | undefined): string => (u?.building ? togetherPlace(u.units.map((x) => x.label)) : "");

/** What each pays: "₦6,000 each", "about" it where the naira do not
 * divide; nothing where the shares differ. */
export function togetherEach(shares: number[]): string {
  if (shares.length < 2) return "";
  const least = Math.min(...shares);
  const most = Math.max(...shares);
  if (most === least) return `${naira(least)} each`;
  return most - least <= 100 ? `about ${naira(least)} each` : "";
}

/** "Flat 4", "Flat 4 and Flat 7", "Flat 4, Flat 7 and 2 more". */
export function togetherNames(n: string[]): string {
  if (n.length <= 1) return n[0] ?? "";
  if (n.length === 2) return `${n[0]} and ${n[1]}`;
  if (n.length === 3) return `${n[0]}, ${n[1]} and ${n[2]}`;
  return `${n[0]}, ${n[1]} and ${n.length - 2} more`;
}

const firstName = (name: string) => name.split(" ")[0] ?? name;

/** Who lives in a flat, as the group calls them: "Ngozi Eze", "Ngozi and 2 more". */
export const togetherWho = (people: TogetherPerson[]): string =>
  people.length === 0 ? "" : people.length === 1 ? (people[0]?.name ?? "") : `${firstName(people[0]?.name ?? "")} and ${people.length - 1} more`;

/** One flat's (or person's) part of a bill, all its rounds together. */
export interface TogetherHome {
  unit: string;
  name: string;
  people: TogetherPerson[];
  who: string;
  mine: boolean;
  /** Nothing is asked of it any more. */
  paid: boolean;
  /** They said they cannot pay yet. */
  cant: boolean;
  kobo: number;
  shares: TogetherShare[];
  /** The share paid next: the newest asked, as the server takes them. */
  next?: TogetherShare;
}

/** Each flat or person a bill asks, in order; one left out of it is not. */
export function togetherHomes(b: Together): TogetherHome[] {
  const by = new Map<string, TogetherShare[]>();
  for (const s of b.shares) if (s.state !== "left_out") by.set(s.unit_id, [...(by.get(s.unit_id) ?? []), s]);
  return [...by.values()].map((list) => {
    const shares = [...list].sort((x, y) => x.round - y.round);
    const last = shares[shares.length - 1] as TogetherShare;
    const asked = shares.filter((s) => s.state === "asked");
    return {
      unit: last.unit_id,
      name: last.name,
      people: last.people,
      who: togetherWho(last.people),
      mine: shares.some((s) => s.mine),
      paid: asked.length === 0,
      cant: asked.length > 0 && shares.some((s) => s.cant),
      kobo: shares.reduce((n, s) => n + s.amount_kobo, 0),
      shares,
      next: asked[asked.length - 1],
    };
  });
}

/** The reader's own share still to pay, if any. */
export const togetherMine = (b: Together): TogetherHome | undefined => togetherHomes(b).find((h) => h.mine && !h.paid);

/** How a bill stands, on its pill; nothing while it is being collected. */
export function togetherStamp(b: Pick<Together, "state">): { label: string; tone: "lime" | "warn" | "danger" | "plain" } | undefined {
  switch (b.state) {
    case "done":
      return { label: "Paid", tone: "lime" };
    case "sending":
      return { label: "Being sent", tone: "warn" };
    case "stuck":
      return { label: "Not sent", tone: "danger" };
    case "short":
      return { label: "Not complete", tone: "warn" };
    case "returning":
      return { label: "Going back", tone: "warn" };
    case "returned":
      return { label: "Given back", tone: "plain" };
    default:
      return undefined;
  }
}

/** Under its name on the card: who asked and by when, or how it went. */
export function togetherUnder(b: Together, now: Date): string {
  const who = b.mine ? "You" : b.asked_by;
  if (b.state === "collecting") return `${who} asked · by ${togetherDay(b.due_on, now)}`;
  if (b.state === "short") return `${who} asked · the day passed`;
  if (b.state === "returning" || b.state === "returned") return `${who} asked`;
  return `All ${togetherCount(togetherHomes(b).length, togetherPlaceOf(b))} paid`;
}

/** Where it goes: "GTBank ••6789", "Taskiem wallet". */
export const togetherWhere = (p: TogetherPayee): string => (p.kind === "wallet" ? "Taskiem wallet" : [p.bank ?? "", p.last4 ? `••${p.last4}` : ""].filter(Boolean).join(" "));

/** What is happening to it, in a line; nothing while it is collected. */
export function togetherSays(b: Together): string {
  const to = b.payee?.name ?? "them";
  switch (b.state) {
    case "sending":
      if (b.waits === "limit") return `The day's limit is reached. It goes to ${to} tomorrow.`;
      if (b.waits === "hold") return "The group's wallet is on hold. Taskiem is looking at it.";
      if (b.waits === "bank") return "The bank has not answered yet. It is asked again by itself.";
      return `On its way to ${to}.`;
    case "done":
      return `${to} has been paid.`;
    case "stuck":
      return b.stuck_why === "reversed" ? "The bank sent it back. The money is safe here." : "The bank did not take it. The money is safe here.";
    case "short":
      return b.mine ? "The day passed. You asked, so you choose what happens." : `The day passed. ${b.asked_by} chooses what happens.`;
    case "returning":
      return "Everyone who paid is getting their money back.";
    case "returned":
      if (b.why === "cancelled") return `${b.mine ? "You" : b.asked_by} cancelled it. Everyone who paid has their money back.`;
      if (b.why === "silence") return "Nobody chose for 7 days, so everyone who paid has their money back.";
      return "Everyone who paid has their money back.";
    default:
      return "";
  }
}

/** What to know before paying, each in a line (§5.4). */
export const togetherCareful = (b: Together): string[] =>
  b.careful
    .map((c) => {
      if (c === "new_group") return "This group is less than a day old. Check with them before you pay.";
      if (c === "by_link") return `${b.asked_by} joined by the group's link in the last day. Check with them before you pay.`;
      if (c === "not_contact") return `${b.asked_by} is not in your contacts. Be sure you know who is asking.`;
      return "";
    })
    .filter(Boolean);

/** Where the money a person pays is kept, said as they pay. */
export const togetherKept = (b: Together): string => `Kept apart for this alone. It pays ${b.payee?.name ?? "who it is for"}, or it comes back to you.`;

/** The reader's own money coming back to them. */
export function togetherBackWords(back: TogetherBack[]): string {
  if (back.length === 0) return "";
  const all = naira(back.reduce((n, x) => n + x.amount_kobo, 0));
  const change = back.every((x) => x.reason === "change");
  if (back.some((x) => x.state === "stuck")) return `${all} of yours is late coming back. Taskiem is on it.`;
  if (back.some((x) => x.state !== "back")) return change ? `${all}, your part of what the bank did not take, is on its way back.` : `${all} is on its way back to you.`;
  return change ? `${all}, your part of what the bank did not take, is back in your wallet.` : `${all} is back in your wallet.`;
}

/** Nothing of it changes any more. */
export const togetherOver = (b?: Pick<Together, "state">): boolean => b?.state === "done" || b?.state === "returned";

/** What is missing of it. */
export const togetherLeft = (b: Together): number => togetherHomes(b).reduce((n, h) => n + h.shares.reduce((m, s) => m + (s.state === "asked" ? s.amount_kobo : 0), 0), 0);

// --- asking ---

/** Names for n flats, from what they are called: "Flat 1", "Flat 2". */
export const togetherLabels = (called: string, n: number): string[] => Array.from({ length: n }, (_, i) => `${called.trim()} ${i + 1}`.trim());

/** The most flats a building has here. */
export const TOGETHER_MOST_FLATS = 256;

/** Who can be asked: the building's flats, or the group's members. */
export interface TogetherPayer {
  id: string;
  name: string;
  who: string;
}

export const togetherPayers = (u: GroupUnits, members: { person_id: string; name: string; you: boolean }[]): TogetherPayer[] =>
  u.building ? u.units.map((x) => ({ id: x.id, name: x.label, who: togetherWho(x.people) || "No one yet" })) : members.map((m) => ({ id: m.person_id, name: m.you ? "You" : m.name, who: "" }));

/** A total shared equally in whole naira, the rest ₦1 each to the first,
 * as the server does; nothing when it is less than ₦1 each. */
export function togetherSplit(total: number, n: number): number[] {
  if (n <= 0) return [];
  const whole = Math.floor(total / 100);
  const each = Math.floor(whole / n);
  if (each === 0) return [];
  return Array.from({ length: n }, (_, i) => (each + (i < whole % n ? 1 : 0)) * 100);
}

/** Who pays what: equally among who is in, or what was typed for each. */
export function togetherShares(payers: TogetherPayer[], inn: Set<string>, total: number, typed?: Map<string, string>): Map<string, number> {
  const on = payers.filter((p) => inn.has(p.id));
  if (typed) return new Map(on.map((p) => [p.id, toKobo(typed.get(p.id) ?? "") || 0]));
  const each = togetherSplit(total, on.length);
  return new Map(on.map((p, i) => [p.id, each[i] ?? 0]));
}

/** What is wrong with how it is shared, "" when nothing. */
export function togetherWrong(shares: Map<string, number>, total: number, typed: boolean): string {
  const v = [...shares.values()];
  if (v.length < 2) return "It takes two or more to pay together.";
  if (!typed) return total > 0 && v[0] === 0 ? "That is less than ₦1 each." : "";
  if (v.some((k) => k < 100)) return "Each one in it pays ₦1 or more.";
  if (v.some((k) => k % 100 !== 0)) return "Give whole amounts, in naira.";
  const sum = v.reduce((n, k) => n + k, 0);
  if (sum < total) return `${naira(total - sum)} more to share out.`;
  if (sum > total) return `${naira(sum - total)} too much.`;
  return "";
}

/** The body of POST …/togethers: the shares only where they are not
 * everyone's, equally. */
export function togetherAskBody(x: {
  what: Together["what"];
  title: string;
  kobo: number;
  due: string;
  payee: { person_id: string } | { bank_code: string; account_number: string };
  photo?: string;
  building: boolean;
  payers: TogetherPayer[];
  shares: Map<string, number>;
  typed: boolean;
}): Record<string, unknown> {
  const body: Record<string, unknown> = { what: x.what, title: x.title.trim(), amount_kobo: x.kobo, payee: x.payee, due_on: x.due };
  if (x.photo) body.photo_message_id = x.photo;
  if (x.typed || x.shares.size !== x.payers.length)
    body.shares = [...x.shares].map(([id, kobo]) => ({ ...(x.building ? { unit_id: id } : { person_id: id }), ...(x.typed ? { amount_kobo: kobo } : {}) }));
  return body;
}
