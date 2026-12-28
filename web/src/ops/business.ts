// What a business's page in the operator console says, in plain words
// (docs/operator-console.md#one-business).

import { naira } from "../lib/invoices";
import { fmtTime } from "../ui";
import type { BusinessView, FoundRow, OpsSubscription, Waiting } from "./client";

const n = (x: number) => x.toLocaleString("en-NG");
/** "1 order", "3 orders". */
export const many = (x: number, one: string, more = `${one}s`) => `${n(x)} ${x === 1 ? one : more}`;

export const FILTERS: { value: string; label: string }[] = [
  { value: "", label: "All" },
  { value: "trial", label: "On trial" },
  { value: "ending", label: "Trial ending" },
  { value: "stuck", label: "Trial with nothing done" },
  { value: "unpaid", label: "Plan unpaid" },
  { value: "suspended", label: "Suspended" },
  { value: "closed", label: "Closed" },
];

/** Why a business is in the results, when it is not its name. */
export function foundBy(f: FoundRow["found"]): string {
  return { "": "", name: "", id: "This is its id", page: "This is its page’s address", website: "This is its website", website_claimed: "It gave this as its website, which is not proven to be its own", whatsapp: "This is its WhatsApp number", account: "This is the account it is paid into" }[f] ?? "";
}

/** A plan's state, as "On trial until 3 Jan". */
export function planWords(s: OpsSubscription | null | undefined): string {
  if (!s) return "No subscription: billing is off, or it was never set up.";
  const until = (t: string | null) => (t ? ` until ${fmtTime(t)}` : "");
  switch (s.status) {
    case "trial":
      return `On trial${until(s.trial_end)}`;
    case "active":
      return s.cancel_at_period_end ? `Paid, and ends ${fmtTime(s.period_end)}` : `Paid, renews ${fmtTime(s.period_end)}`;
    case "past_due":
      return `Unpaid${s.past_due_since ? ` since ${fmtTime(s.past_due_since)}` : ""}`;
    case "degraded":
      return `Unpaid${s.past_due_since ? ` since ${fmtTime(s.past_due_since)}` : ""}: held to the lowest limits`;
    case "comped":
      return s.comp_until ? `Free${until(s.comp_until)}` : "Free, with no end";
    case "cancelled":
      return "Cancelled";
    default:
      return s.status.replaceAll("_", " ");
  }
}

/** A figure against the 30 days before: "₦5,000 (₦3,000 before)". */
export function against(now: number | undefined, before: number | undefined, money = false): string {
  const say = (x: number) => (money ? naira(x) : n(x));
  return `${say(now ?? 0)} (${say(before ?? 0)} before)`;
}

/** "3, the oldest from 2 Jan", or "None". */
export const waiting = (w: Waiting) => (w.count ? `${n(w.count)}${w.oldest ? `, the oldest from ${fmtTime(w.oldest)}` : ""}` : "None");

/** A limit's key as a name: "runs_per_day" is "Runs per day". */
export function limitName(key: string): string {
  const words = key.replace(/^max_/, "").replaceAll("_", " ").replace(/\bai\b/, "AI").replace(/\bsms\b/, "SMS").replace("whatsapp", "WhatsApp");
  return words.charAt(0).toUpperCase() + words.slice(1);
}

/** A limit's value: 0 is none, unless it says otherwise. */
export function limitValue(value: number | null | undefined, what: string): string {
  if (value === null || value === undefined) return "—";
  if (value === 0) return what.match(/\(0: ([^)]*)\)/)?.[1] ?? "0";
  return n(value);
}

/** A limit's number: 0 is no limit, or off for container minutes. */
const limitNumber = (key: string, x: unknown) => (x === 0 ? (key === "container_minutes_monthly" ? "off" : "no limit") : typeof x === "number" ? n(x) : "?");

/** A day typed or kept as 2026-01-31, as "31 January 2026". */
export const dayWords = (day: string) => new Date(`${day}T12:00:00Z`).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" });

/** What a request to raise a limit asks for. */
export function raiseWords(d: Record<string, unknown>): string {
  return `${limitName(String(d.key))}: from ${limitNumber(String(d.key), d.was)} to ${limitNumber(String(d.key), d.value)}, until the end of ${dayWords(String(d.until))}.`;
}

/** Whether a raise is small enough for one person (runtime.SmallRaise). */
export function smallRaise(now: number, value: number, until: string, small: { times: number; days: number }, today = new Date()): boolean {
  const lasts = new Date(`${until}T00:00:00+01:00`).getTime() + 86_400_000 - today.getTime();
  return now > 0 && value > 0 && value <= now * small.times && lasts <= small.days * 86_400_000;
}

/** The day so many days from now in Lagos, as a date field has it. */
export const dayFrom = (days: number, today = new Date()) => new Date(today.getTime() + days * 86_400_000).toLocaleDateString("en-CA", { timeZone: "Africa/Lagos" });

/** What follows a business's plan. */
export function nextWords(x: { plan: string; free: boolean; at: string }, at: string): string {
  if (!x.plan) return `Ends, ${at}`;
  return x.free ? `Back to ${x.plan}, free, from ${at}` : `${x.plan}, from ${at}`;
}

export interface Look {
  about: "Plan" | "Selling" | "Money" | "Schools" | "Automation" | "Channels" | "Team";
  text: string;
}

/** Why a page takes no orders or bookings, after "No:". */
export const pausedWords = (why: string) => (why === "unpaid" ? "it has had no paid Taskiem plan for a month" : why);

/** What is wrong, or waits, in a business: what staff read first. */
export function toLookAt(v: BusinessView): Look[] {
  const c = v.cards;
  const out: Look[] = [];
  const say = (about: Look["about"], when: unknown, text: string) => when && out.push({ about, text });
  if (!c || v.tenant.status === "deleted") return out;
  say("Plan", ["past_due", "degraded"].includes(v.subscription?.status ?? ""), `Its plan is unpaid${v.subscription?.past_due_since ? ` since ${fmtTime(v.subscription.past_due_since)}` : ""}.`);
  const page = c.selling.page;
  say("Selling", page?.paused, `Its page takes no orders or bookings: ${pausedWords(page?.paused ?? "")}.`);
  say("Selling", page?.status === "suspended", "Its page is suspended.");
  say("Selling", page?.catalogue_failed, "Its page could not read its products the last time it tried.");
  for (const d of c.selling.websites) say("Selling", d.failing_since, `Its website ${d.host} has not worked since ${fmtTime(d.failing_since)}.`);
  const m = c.money;
  say("Money", m.wallet?.problem, "The bank refused to give its wallet an account number.");
  say("Money", m.payments_unknown.count, `${many(m.payments_unknown.count, "payment")} sent, and the bank has not said if ${m.payments_unknown.count === 1 ? "it" : "they"} arrived.`);
  say("Money", m.withdrawals_failed, `${many(m.withdrawals_failed, "withdrawal")} failed in 30 days.`);
  const a = c.automation;
  say("Automation", a.to_check.count, `${many(a.to_check.count, "run")} stopped for a person to check.`);
  say("Automation", a.runs >= 10 && a.failed * 5 >= a.runs, `${n(a.failed)} of ${many(a.runs, "run")} failed in 7 days.`);
  for (const x of a.connections) say("Automation", x.status === "expired", `Its connection to ${x.service} has expired.`);
  const ch = c.channels;
  for (const w of ch.whatsapp) say("Channels", w.status !== "active", "Its WhatsApp number is turned off.");
  say("Channels", ch.sites_failing, `${many(ch.sites_failing, "website")} it uses Taskiem on ${ch.sites_failing === 1 ? "fails its" : "fail their"} check.`);
  say("Channels", ch.notices_failed, `${many(ch.notices_failed, "invoice, receipt or notice", "invoices, receipts and notices")} to people outside could not be sent in 30 days.`);
  say("Channels", ch.sent >= 10 && ch.failed * 5 >= ch.sent, `${n(ch.failed)} of ${many(ch.sent, "message")} to customers could not be sent in 30 days.`);
  const owners = c.team.owners.filter((o) => o.status === "active").length;
  say("Team", owners === 0, "Nobody who can sign in owns it.");
  return out;
}
