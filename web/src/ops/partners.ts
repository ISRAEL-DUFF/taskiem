// Words for partners, moderation figures and what came from the website
// (docs/operator-console.md#partners, #moderation-figures).

import { many } from "./business";
import type { OpsQueueFigures, PartnerMay } from "./client";

export const EXTRAS = [
  { id: "white_label", label: "Leave out Taskiem’s name", hint: "Its apps may be shown without “Powered by Taskiem”." },
  { id: "custom_domains", label: "Its own web address", hint: "Its apps may be on an address of its own." },
] as const;

const extraName = (id: string) => EXTRAS.find((e) => e.id === id)?.label ?? id;

/** "50", or that Taskiem's staff set none. */
export const limitWords = (n: number): string => (n === 0 ? "Its plan’s, or none" : n.toLocaleString("en-NG"));

/** "3 of 50", or only how many. */
export const usedOf = (n: number, most: number): string => (most === 0 ? n.toLocaleString("en-NG") : `${n.toLocaleString("en-NG")} of ${most.toLocaleString("en-NG")}`);

/** A limit as typed; empty is none of its own, null is no whole number. */
export function limitOf(text: string): number | null {
  const t = text.replace(/[,\s]/g, "");
  if (t === "") return 0;
  const n = Number(t);
  return /^\d+$/.test(t) && n >= 1 && n <= 1_000_000_000 ? n : null;
}

const ROWS: { key: "max_children" | "runs_per_day" | "runs_per_month"; label: string }[] = [
  { key: "max_children", label: "Businesses under it" },
  { key: "runs_per_day", label: "Runs a day, all of them together" },
  { key: "runs_per_month", label: "Runs a month, all of them together" },
];
export const LIMITS = ROWS;

/** What a partner would have, and what it has: "50, now 10". */
export function mayWords(to: PartnerMay, was: PartnerMay | undefined): { label: string; text: string }[] {
  const change = (now: string, before: string | undefined) => (before === undefined || before === now ? now : `${now} (was: ${before})`);
  const extras = (m: PartnerMay) => m.capabilities.map(extraName).join(", ") || "None";
  return [...ROWS.map((r) => ({ label: r.label, text: change(limitWords(to[r.key]), was && limitWords(was[r.key])) })), { label: "Extras", text: change(extras(to), was && extras(was)) }];
}

/** Minutes as they are said: "2 hours 10 minutes", "3 days". */
export function tookWords(minutes: number): string {
  if (minutes < 1) return "Under a minute";
  if (minutes < 60) return many(minutes, "minute", "minutes");
  if (minutes < 48 * 60) {
    const h = Math.floor(minutes / 60), m = minutes % 60;
    return `${many(h, "hour", "hours")}${m && h < 10 ? ` ${many(m, "minute", "minutes")}` : ""}`;
  }
  return many(Math.round(minutes / 1440), "day", "days");
}

/** The queues: their names, where the console has each, and what its outcomes are called. */
export const QUEUES: Record<string, { name: string; to: string; outcomes: Record<string, string> }> = {
  storefront: { name: "Shop pages", to: "/ops/storefront-reviews", outcomes: { approved: "approved", rejected: "turned down" } },
  page: { name: "Reports of pages and forms", to: "/ops/reports", outcomes: { dismissed: "nothing wrong", actioned: "acted on" } },
  badge: { name: "Asking for the Verified badge", to: "/ops/storefront-reviews", outcomes: { approved: "verified", rejected: "turned down" } },
  page_appeal: { name: "Businesses’ appeals", to: "/ops/storefront-reviews", outcomes: { approved: "page restored", rejected: "kept as it was" } },
  person: { name: "Reports of people", to: "/ops/people", outcomes: { reviewed: "reviewed" } },
  customer: { name: "Reports of businesses, from chats", to: "/ops/people", outcomes: { reviewed: "reviewed" } },
  held: { name: "Messages held", to: "/ops/people/held", outcomes: { released: "let through", confirmed: "kept back" } },
  appeal: { name: "People’s appeals", to: "/ops/people/appeals", outcomes: { overturned: "found right", upheld: "kept as it was" } },
};

/** "12 approved, 3 turned down". */
export function outcomeWords(q: OpsQueueFigures): string {
  const names = QUEUES[q.queue]?.outcomes ?? {};
  return Object.keys(names)
    .filter((k) => q.outcomes[k])
    .map((k) => `${(q.outcomes[k] ?? 0).toLocaleString("en-NG")} ${names[k]}`)
    .join(", ");
}

/** "80% (8 of 10)" of what people decided; empty when they decided none. */
export function inTime(n: number, of: number): string {
  return of === 0 ? "" : `${Math.round((100 * n) / of)}% (${n.toLocaleString("en-NG")} of ${of.toLocaleString("en-NG")})`;
}

/** The checks that run by themselves, and what each verdict means. */
export const CHECKS: { what: string; name: string; verdicts: Record<string, string> }[] = [
  { what: "words", name: "Words on shop pages and items", verdicts: { allowed: "fine", flagged: "left for a person", blocked: "refused" } },
  { what: "chats", name: "Messages between people", verdicts: { warn: "sent with a warning", hold: "held for a person" } },
  { what: "photos", name: "New photos", verdicts: { approved: "looked at", rejected: "taken down", waiting: "not looked at yet" } },
];

export const ACTIONS: Record<string, string> = {
  warn: "Warned",
  limit: "Limited",
  suspend: "Suspended",
  close: "Account closed",
  group_link_off: "Group link switched off",
  group_close: "Group closed",
};

/** Where to answer a person: only what a phone or mail app opens. */
export function reachLink(column: string, value: string): { href: string; text: string } | null {
  if (column === "email" && /^[^\s@?&]+@[^\s@?&]+\.[^\s@?&]+$/.test(value)) return { href: `mailto:${value}`, text: "Write an email" };
  const digits = value.replace(/[\s()-]/g, "").replace(/^0(?=\d{10}$)/, "+234");
  if (column === "phone" && /^\+\d{8,15}$/.test(digits)) return { href: `https://wa.me/${digits.slice(1)}`, text: "Write on WhatsApp" };
  return null;
}
