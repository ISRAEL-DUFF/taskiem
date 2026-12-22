// How long stock lasts (docs/spec/ecommerce.md §10.4): each item's stock,
// and each rider's, against how many went with orders delivered in the 14
// whole days before today. The server keeps the figures; these are their
// words.

import { naira } from "./invoices";

/** One item's days left, or a rider's stock of it. */
export interface ItemDays {
  stock_item_id: string;
  rider_id?: string;
  item: string;
  unit?: string;
  /** All of it the business has: on the shelf, with riders and on the way (for a rider, what they hold). */
  count: number;
  /** How many went with orders delivered in the 14 days. */
  delivered: number;
  /** Whole days left at that pace; absent with nothing delivered. */
  days?: number;
  /** Fewer days than the number you are told under. */
  low?: boolean;
}

export interface DaysLeftView {
  items: ItemDays[];
  low_days: number;
  window_days: number;
}

/** What was lost against a rider: on the way to them, or missing at counts. */
export interface RiderLost {
  on_way: number;
  at_counts: number;
  units: number;
  /** At cost, where the cost is known; only for those who may see money. */
  value_kobo?: number;
  no_cost?: number;
}

const many = (n: number, one: string, more = `${one}s`) => `${n} ${n === 1 ? one : more}`;
const days = (n: number) => many(n, "day");

/** "35 days left", "Under a day left", "None left"; "" with no pace to tell by. */
export function daysLeftWords(x: Pick<ItemDays, "days" | "count">): string {
  if (x.days === undefined) return "";
  if (x.count <= 0) return "None left";
  if (x.days <= 0) return "Under a day left";
  return `${days(x.days)} left`;
}

/** What the days are of: "20 packs now · 1,190 delivered in the last 14 days". */
export function paceWords(x: ItemDays, windowDays = 14): string {
  const n = Math.max(x.count, 0);
  const have = x.unit ? `${n.toLocaleString("en-NG")} ${x.unit}${n === 1 ? "" : "s"}` : n.toLocaleString("en-NG");
  return `${have} now · ${x.delivered.toLocaleString("en-NG")} delivered in the last ${windowDays} days`;
}

/** Items with a pace, soonest out first (the server's order), and how many had nothing delivered. */
export function withPace(items: ItemDays[]): { paced: ItemDays[]; none: number } {
  const paced = items.filter((x) => x.days !== undefined);
  return { paced, none: items.length - paced.length };
}

/** The number in a sentence. */
export const lowDaysWords = (n: number) => `You are told when something has fewer than ${days(n)} of stock left.`;

/** Why a number typed in cannot be kept, or "". */
export function lowDaysProblem(raw: string): string {
  const t = raw.trim();
  if (t === "") return "";
  const n = Number(t);
  if (!Number.isInteger(n) || n < 1 || n > 60) return "Enter a whole number of days, 1 to 60.";
  return "";
}

/** A rider's holding's days at their pace: "About 7 days left at their pace"; "" when they delivered none of it. */
export function heldDaysWords(x: ItemDays | undefined): string {
  if (!x || x.days === undefined) return "";
  if (x.days <= 0) return "Runs out today at their pace";
  return `${days(x.days)} left at their pace`;
}

/** What was lost against a rider: "Lost in the last 30 days: 3 (₦4,500)"; "" with nothing. */
export function lostWords(l: RiderLost | null | undefined, period = "in the last 30 days"): string {
  if (!l || l.units <= 0) return "";
  const parts: string[] = [];
  if (l.on_way > 0) parts.push(`${l.on_way} on the way`);
  if (l.at_counts > 0) parts.push(`${l.at_counts} missing at counts`);
  return `Stock lost ${period}: ${l.units}${lostValue(l)} · ${parts.join(", ")}`;
}

/** The value of what was lost, " (₦4,500)", " (₦4,500 of what has a cost price)", or "" when it may not be seen or none had a cost. */
function lostValue(l: RiderLost): string {
  if (l.value_kobo === undefined) return "";
  const none = l.no_cost ?? 0;
  if (none >= l.units) return "";
  return none > 0 ? ` (${naira(l.value_kobo)} at cost, ${none} with no cost price)` : ` (${naira(l.value_kobo)} at cost)`;
}

/** What was lost against a rider as a statement's line: ["Stock lost", "3, ₦4,500 at cost"]; undefined with nothing. */
export function lostLine(l: RiderLost | null | undefined): [string, string] | undefined {
  if (!l || l.units <= 0) return undefined;
  const value = lostValue(l).replace(/^ \((.*)\)$/, ", $1");
  return ["Stock lost", `${l.units}${value}`];
}
