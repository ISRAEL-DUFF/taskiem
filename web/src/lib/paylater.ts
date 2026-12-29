// Who can pay later (docs/spec/business-links.md §16.11, the third step): a
// linked business pays as soon as its order is accepted, unless the seller
// lets it pay later, up to a limit or with none. The same words as the
// phone's chat/pay_later_page.dart.

import { naira } from "./invoices";

export const PAY_LATER_PATH = "/v1/pay-later";
export const tradePath = (link: string) => `/v1/links/${encodeURIComponent(link)}/trade`;
/** The page of what one business is given; start: to let it pay later. */
export const termsPage = (link: string, start = false) => `/orders/settings/pay-later/${encodeURIComponent(link)}${start ? "?let=1" : ""}`;

/** One that may pay later (GET /v1/pay-later). */
export interface PaysLater {
  link: string;
  business: string;
  name: string;
  limit_kobo?: number | null;
  no_limit: boolean;
  /** Neither a limit nor No limit chosen: its orders wait. */
  needs_limit: boolean;
  terms_days?: number | null;
  owed_kobo: number;
  left_kobo?: number | null;
}

/** One that pays as soon as it is accepted. */
export interface PaysNow {
  link: string;
  business: string;
  name: string;
  orders: number;
  last_order_at?: string;
}

export interface PayLaterView {
  later: PaysLater[];
  now: PaysNow[];
}

/** How we trade with one linked business (GET/PUT /v1/links/{id}/trade). */
export interface LinkTrade {
  invoice_at: "accepted" | "delivered";
  /** Its own switch, while it still works, and until when. */
  auto_accept: boolean;
  auto_accept_until?: string;
  pay_later: boolean;
  no_limit: boolean;
  needs_limit: boolean;
  terms_days?: number | null;
  credit_limit_kobo?: number | null;
  owed_kobo: number;
  left_kobo?: number | null;
}

/** "₦500,000 limit · 30 days", "No limit · 14 days"; what its orders do
 * while neither is chosen. */
export function laterTerms(g: PaysLater): string {
  if (g.needs_limit) return "No limit set. Their orders wait for you.";
  const days = g.terms_days == null ? "" : `${g.terms_days} ${g.terms_days === 1 ? "day" : "days"}`;
  return [g.limit_kobo == null ? "No limit" : `${naira(g.limit_kobo)} limit`, days].filter(Boolean).join(" · ");
}

/** What is left to use, or with no limit what is owed; "Set a limit". */
export function laterEnd(g: PaysLater): { words: string; warn: boolean } {
  if (g.needs_limit) return { words: "Set a limit", warn: true };
  if (g.limit_kobo == null) return { words: g.owed_kobo > 0 ? `${naira(g.owed_kobo)} owed` : "", warn: false };
  const left = Math.max(0, g.left_kobo ?? 0);
  return { words: `${naira(left)} left`, warn: left === 0 };
}

const LAGOS = "Africa/Lagos";
const year = (d: Date) => d.toLocaleDateString("en-GB", { year: "numeric", timeZone: LAGOS });

/** How often one that pays now orders: "12 orders · last on 21 Dec". */
export function nowOrders(g: PaysNow, now = new Date()): string {
  if (!g.orders) return "No orders yet";
  const n = `${g.orders} ${g.orders === 1 ? "order" : "orders"}`;
  if (!g.last_order_at) return n;
  const d = new Date(g.last_order_at);
  const day = d.toLocaleDateString("en-GB", { day: "numeric", month: "short", timeZone: LAGOS });
  return `${n} · last on ${day}${year(d) === year(now) ? "" : ` ${year(d)}`}`;
}

/** The day its own switch stops: "4 January". */
export const untilDay = (at: string): string => new Date(at).toLocaleDateString("en-GB", { day: "numeric", month: "long", timeZone: LAGOS });

/** Under the limit's box: what is left of it now; "" while nothing is owed. */
export function limitHint(limit: number, owed: number): string {
  if (!(limit > 0) || owed <= 0) return "";
  return `They owe ${naira(owed)} now, so ${limit > owed ? `${naira(limit - owed)} is left` : "nothing is left"}.`;
}

/** Stopping one paying later. */
export const stopAsk = (name: string, owed: number) => ({
  title: `Stop ${name} paying later?`,
  body: `${owed > 0 ? `They still owe you ${naira(owed)}, due as agreed. ` : ""}From now on they pay as soon as you accept.`,
  ok: "Stop it",
  danger: true,
});

/** Stopping its own switch, which cannot be turned on again. */
export const ownOffAsk = (name: string) => ({
  title: `Stop accepting ${name}'s orders by themselves?`,
  body: "It can't be turned on again here. The switch in Orders settings does it for every business.",
  ok: "Stop it",
});
