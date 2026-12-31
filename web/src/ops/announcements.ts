// The words of announcements (docs/operator-console.md#announcements).

import type { OpsAnnouncement } from "./client";
import { many } from "./business";

export const AUDIENCES: { id: OpsAnnouncement["audience"]; label: string }[] = [
  { id: "owners", label: "Owners and admins of businesses" },
  { id: "team", label: "Everyone who works in a business" },
  { id: "everyone", label: "Everyone with an account" },
];

export const audienceWords = (id: string): string => AUDIENCES.find((a) => a.id === id)?.label ?? id;

export type Standing = "over" | "stopped" | "later" | "now";

export function standing(a: Pick<OpsAnnouncement, "from" | "until" | "stopped_at">, now = Date.now()): Standing {
  if (a.stopped_at) return "stopped";
  if (new Date(a.until).getTime() <= now) return "over";
  return new Date(a.from).getTime() > now ? "later" : "now";
}

/** A day as Lagos reads it, days from now: 2026-12-31. */
export const lagosDay = (days = 0, now = Date.now()): string => new Date(now + days * 864e5).toLocaleDateString("en-CA", { timeZone: "Africa/Lagos" });

/** A day in words: 31 December 2026. A time that ends a day (midnight) is read a second sooner. */
export const dayOf = (s: string, end = false): string =>
  new Date(new Date(s.length === 10 ? `${s}T12:00:00+01:00` : s).getTime() - (end ? 1000 : 0)).toLocaleDateString("en-GB", { timeZone: "Africa/Lagos", day: "numeric", month: "long", year: "numeric" });

/** How many it reached: "Reached 120 of 340 businesses (35%)." */
export function reachWords(a: Pick<OpsAnnouncement, "reached" | "businesses">): string {
  if (a.businesses === 0) return "There are no businesses to reach.";
  const share = a.reached >= a.businesses ? 100 : Math.floor((100 * a.reached) / a.businesses);
  return `Reached ${a.reached.toLocaleString("en-NG")} of ${many(a.businesses, "business", "businesses")} (${share}%).`;
}
