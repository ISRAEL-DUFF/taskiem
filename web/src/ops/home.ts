// What Home says, in plain words (docs/operator-console.md#home).

import { AREA_NAMES, type AreaKey } from "../lib/areas";
import { naira } from "../lib/invoices";
import { many } from "./business";

export type Figures = Record<string, number>;

export interface HomeTotals {
  days: number;
  from: string;
  to: string;
  before_from: string;
  before_to: string;
  /** A figure not counted on every day of its period is absent. */
  sums: Figures;
  before: Figures;
  today: Figures | null;
  levels: Figures | null;
  levels_then: Figures | null;
  series: { day: string; figures: Figures }[];
  counted_at: string | null;
  missed: number;
  late: boolean;
}

export interface Need {
  key: string;
  count: number;
  more: boolean;
  oldest: string | null;
  late: number;
}

/** What happened in the period: each has a tile, and can be drawn by day. */
export interface Measure {
  key: string;
  name: string;
  money?: boolean;
  /** Whether more of it is good: yes unless it says otherwise. */
  more?: "bad" | "neither";
}

export const MEASURES: Measure[] = [
  { key: "businesses_new", name: "New businesses" },
  { key: "people_new", name: "New people" },
  { key: "sales_kobo", name: "Businesses’ sales", money: true },
  { key: "orders", name: "Orders" },
  { key: "wallet_in_kobo", name: "Into businesses’ wallets", money: true },
  { key: "wallet_out_kobo", name: "Out of businesses’ wallets", money: true, more: "neither" },
  { key: "revenue_kobo", name: "Paid to Taskiem", money: true },
  { key: "runs", name: "Workflow runs" },
  { key: "runs_failed", name: "Runs that failed", more: "bad" },
  { key: "ai_tokens", name: "AI tokens", more: "neither" },
];

/** Drawn by day only: a business active on two days is one business. */
export const DAILY = [{ key: "businesses_active", name: "Active businesses" }, ...MEASURES] as Measure[];

/** What there is now. */
export const LEVELS: { key: string; name: string }[] = [
  { key: "businesses", name: "Businesses" },
  { key: "businesses_active_30", name: "Active in 30 days" },
  { key: "shops", name: "Open shops" },
  { key: "people", name: "People" },
];

/** A figure in full: "₦1,234,500", "1,024". */
export const full = (x: number, money = false) => (money ? naira(x) : x.toLocaleString("en-NG"));

/** A figure short enough for a tile: "₦12.3M" from a million up. */
export function short(x: number, money = false): string {
  const v = money ? x / 100 : x;
  if (Math.abs(v) < 1_000_000) return full(money ? Math.round(v) * 100 : x, money);
  return (money ? "₦" : "") + v.toLocaleString("en", { notation: "compact", maximumFractionDigits: 1 });
}

/** Now against before: "Up 12% from 1,024", "Same as before", or "" when
 * there is nothing to set it against. */
export function change(now: number | undefined, before: number | undefined, money = false): string {
  if (now === undefined || before === undefined) return "";
  if (now === before) return "Same as before";
  const from = `from ${short(before, money)}`;
  if (before <= 0) return `${now > before ? "Up" : "Down"} ${from}`;
  const by = Math.round((Math.abs(now - before) / before) * 100);
  if (now > before && now >= 10 * before) return `Up ${from}`;
  return `${now > before ? "Up" : "Down"} ${by < 1 ? "under 1" : by}% ${from}`;
}

/** The same in two parts, "Up 12%" and "from 1,024", and whether that is
 * good, bad or neither. */
export function delta(now: number | undefined, before: number | undefined, m: Pick<Measure, "money" | "more"> = {}): { moved: string; from: string; tone: "good" | "bad" | "same" } | null {
  const said = change(now, before, m.money);
  if (!said) return null;
  const [moved = "", from = ""] = said.split(/ (?=from )/);
  if (now === before || m.more === "neither") return { moved, from, tone: "same" };
  return { moved, from, tone: (now ?? 0) > (before ?? 0) === (m.more !== "bad") ? "good" : "bad" };
}

/** "Mon 4 Jan" for a day as the server has it. */
export function dayWords(day: string): string {
  return new Date(`${day}T12:00:00Z`).toLocaleDateString("en-GB", { weekday: "short", day: "numeric", month: "short", timeZone: "UTC" });
}

const STATES: Record<string, string> = {
  trial: "On trial",
  active: "Paid",
  past_due: "Unpaid",
  degraded: "Unpaid, held to the lowest limits",
  comped: "Free",
  cancelled: "Cancelled",
};

/** A business under another, or one that is not billed, has no plan of its
 * own (engine/totals counts it as self_hosted). */
const PLANS: Record<string, string> = { self_hosted: "No plan of its own" };

const words = (k: string) => (k.charAt(0).toUpperCase() + k.slice(1)).replaceAll("_", " ");

/** Businesses by plan, state or part of Taskiem, most first. */
export function split(levels: Figures, by: "plan." | "subscription." | "area."): { key: string; name: string; n: number }[] {
  return Object.entries(levels)
    .filter(([k, n]) => k.startsWith(by) && n > 0)
    .map(([k, n]) => {
      const key = k.slice(by.length);
      return { key, n, name: (by === "subscription." ? STATES[key] : by === "area." ? AREA_NAMES[key as AreaKey] : PLANS[key]) ?? words(key) };
    })
    .sort((a, b) => b.n - a.n || a.name.localeCompare(b.name));
}

interface Said {
  one: string;
  more: string;
  /** Where it is dealt with. */
  to?: string;
  hint?: string;
}

const NEEDS: Record<string, Said> = {
  no_spare: { one: "way to sign in, and no spare", more: "ways to sign in, and no spare", to: "/ops/account", hint: "Add a second passkey or make recovery codes, so that losing one does not lock you out." },
  requests: { one: "request to approve or refuse", more: "requests to approve or refuse", to: "/ops/requests" },
  money_alarms: { one: "money alarm open", more: "money alarms open", to: "/ops/money" },
  prices: { one: "thing Taskiem pays for has no full price", more: "things Taskiem pays for have no full price", to: "/ops/costs", hint: "AI, voice notes or messages used this month. Say what each costs." },
  channels: { one: "message channel to look at", more: "message channels to look at", to: "/ops/channels" },
  stuck: { one: "thing has waited too long", more: "things have waited too long", to: "/ops/stuck", hint: "Such as orders or forms not taken in, or copies between businesses that fail." },
  services: { one: "connected service does not answer", more: "connected services do not answer", to: "/ops/services" },
  server_keys: { one: "of our own keys or models fails or ends soon", more: "of our own keys and models fail or end soon", to: "/ops/services" },
  jobs: { one: "background job has stopped", more: "background jobs have stopped", to: "/ops/jobs" },
  old_runs: { one: "old run not deleted in time", more: "old runs not deleted in time", to: "/ops/jobs" },
  queues: { one: "queue of workflow steps is behind", more: "queues of workflow steps are behind", to: "/ops/jobs" },
  money_stuck: { one: "stuck payment to settle", more: "stuck payments to settle", to: "/ops/money" },
  payout_reads: { one: "business’s payouts or terminals cannot be read", more: "businesses’ payouts or terminals cannot be read", to: "/ops/payout-reads" },
  wallets: { one: "business’s wallet with something wrong", more: "things wrong with businesses’ wallets", to: "/ops/wallets" },
  billers: { one: "biller of airtime or bills failing today", more: "billers of airtime or bills failing today", to: "/ops/bills" },
  rider_pay: { one: "business whose riders’ pay has stopped", more: "businesses whose riders’ pay has stopped", to: "/ops/rider-pay" },
  switches: { one: "thing is switched off for everyone", more: "things are switched off for everyone", to: "/ops/switches" },
  payouts_held: { one: "hold on payments out stands", more: "holds on payments out stand", to: "/ops/wallets" },
  incidents: { one: "incident or maintenance open on the status page", more: "incidents or maintenance open on the status page", to: "/ops/status" },
  cases: { one: "person waiting for an answer from support", more: "people waiting for an answer from support", to: "/ops/cases" },
  closings_held: { one: "closed business’s data cannot be removed yet", more: "closed businesses’ data cannot be removed yet", to: "/ops/tenants?filter=closed", hint: "Its wallet holds money, or something in it could not be deleted. Its page says which." },
  recoveries: { one: "account’s recovery is stuck", more: "accounts’ recoveries are stuck", to: "/ops/accounts", hint: "The new number is on another account, or never said yes from the link it was sent." },
  accounts_locked: { one: "person’s account is locked", more: "people’s accounts are locked", to: "/ops/accounts" },
  refunds: { one: "refund a business has owed a customer for 3 days", more: "refunds businesses have owed customers for 3 days", to: "/ops/refunds" },
  data_requests: { one: "request about someone’s data due within a week", more: "requests about people’s data due within a week", to: "/ops/data-requests" },
  storefront_reviews: { one: "storefront to review", more: "storefronts to review", to: "/ops/storefront-reviews" },
  business_apps: { one: "business app to check", more: "business apps to check", to: "/ops/apps" },
  app_listings: { one: "app to look at for Discover", more: "apps to look at for Discover", to: "/ops/app-listings" },
  contact_stops: { one: "business was stopped by itself from contacting people", more: "businesses were stopped by themselves from contacting people", to: "/ops/contact-stops" },
  photos: { one: "photo nobody has looked at", more: "photos nobody has looked at", to: "/ops/photos" },
  page_reports: { one: "report of a page or form", more: "reports of pages or forms", to: "/ops/reports" },
  people_reports: { one: "report of a person or group", more: "reports of people or groups", to: "/ops/people/reports" },
  customer_reports: { one: "report of a business by a customer", more: "reports of businesses by customers", to: "/ops/people/reports?kind=business" },
  held: { one: "message held for a decision", more: "messages held for a decision", to: "/ops/people/held" },
  appeals: { one: "appeal to decide", more: "appeals to decide", to: "/ops/people/appeals" },
  closures: { one: "account closing waits for the person’s business", more: "account closings wait for the person’s business", to: "/ops/people" },
  lawful: { one: "lawful request not answered", more: "lawful requests not answered", to: "/ops/lawful" },
  connectors: { one: "connector to review", more: "connectors to review", to: "/ops/catalogue" },
  payments_back: { one: "payment to Taskiem is to be sent back", more: "payments to Taskiem are to be sent back", to: "/ops/payments" },
  months_open: { one: "month to check and close", more: "months to check and close", to: "/ops/months" },
  unpaid: { one: "business has not paid for its plan", more: "businesses have not paid for their plans", to: "/ops/subscriptions?state=unpaid" },
  trials_ending: { one: "trial ends within a week", more: "trials end within a week", to: "/ops/tenants?filter=ending" },
  trials_stuck: { one: "trial with nothing sold or run after 3 days", more: "trials with nothing sold or run after 3 days", to: "/ops/tenants?filter=stuck" },
  featured_ending: { one: "featured business comes off Explore within a week", more: "featured businesses come off Explore within a week", to: "/ops/featured" },
  featured_hidden: { one: "featured business is not showing in Explore", more: "featured businesses are not showing in Explore", to: "/ops/featured" },
};

/** What is broken, or stopped for people, now. It comes first on Home and is
 * never behind "Show more". */
const URGENT = new Set(["money_alarms", "money_stuck", "switches", "payouts_held", "incidents", "channels", "services", "server_keys", "jobs", "queues", "stuck", "wallets", "billers", "recoveries"]);

export const urgent = (n: Pick<Need, "key">) => URGENT.has(n.key);

/** What waits, the urgent first, and how much of it to show before the rest
 * is asked for: everything urgent, and at least a few. */
export function triage<N extends Pick<Need, "key">>(needs: N[], few: number): { list: N[]; show: number } {
  const first = needs.filter(urgent);
  const list = [...first, ...needs.filter((n) => !urgent(n))];
  const show = Math.max(few, first.length);
  return { list, show: list.length === show + 1 ? show + 1 : show };
}

/** "3 storefronts to review", where it leads, and what else to say. */
export function needWords(n: Need): { text: string; to?: string; hint?: string } {
  const s = NEEDS[n.key] ?? { one: words(n.key), more: words(n.key) };
  const late = n.late > 0 ? `, ${n.late} of them late` : "";
  const text = n.more ? `${n.count.toLocaleString("en-NG")} or more ${s.more}` : many(n.count, s.one, s.more);
  return { text: text + late, to: s.to, hint: s.hint };
}
