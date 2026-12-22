// What the desk made (docs/ecommerce.md): the words of the Profit page.
// The server keeps the figures.

import { nairaShort } from "./agents";
import { FAIL_WORDS, REASON_WORDS } from "./desk";
import { dateLabel } from "./invoices";

/** Of the orders that came in the period, as they stand now; for a rider's row, the orders they took. */
export interface ProfitCame {
  answered: number;
  confirmed: number;
  delivered: number;
  sent_out: number;
  refused: number;
  failed: number;
}

/** Shares from 0 to 1; one is absent when what it is a share of is nothing. */
export interface ProfitRates {
  confirmation?: number;
  delivery?: number;
  success?: number;
  refusal?: number;
}

/** What adverts brought for what they cost; only where something was spent, for one who may see money. */
export interface ProfitAds {
  per_order_kobo?: number;
  per_delivered_kobo?: number;
  sales_per_naira_kobo: number;
  made_per_naira_kobo: number;
}

/** A reason and its share of all the reasons given. */
export interface ReasonShare {
  reason: string;
  count: number;
  share: number;
}

export interface ProfitFigures {
  orders: number;
  confirmed: number;
  delivered: number;
  units?: number;
  sales_kobo: number;
  goods_kobo: number;
  delivery_kobo: number;
  adverts_kobo: number;
  commission_kobo: number;
  made_kobo: number;
  came?: ProfitCame;
  rates?: ProfitRates;
  ads?: ProfitAds;
}

export interface ProfitRow extends ProfitFigures {
  key: string;
  name: string;
  /** A source that is a person paid by what they bring. */
  marketer?: boolean;
  /** A rider's or an area's: why deliveries failed. */
  fail_reasons?: ReasonShare[];
}

export interface Profit {
  from: string;
  to: string;
  total: ProfitFigures;
  products: ProfitRow[];
  people: ProfitRow[];
  states: ProfitRow[];
  agents: ProfitRow[];
  sources: ProfitRow[];
  no_cost: number;
  cancel_reasons?: ReasonShare[];
  fail_reasons?: ReasonShare[];
}

export interface ProfitView {
  profit: Profit;
  costs: boolean;
}

export type ProfitDim = "products" | "people" | "states" | "agents" | "sources";

export const PROFIT_DIMS: [ProfitDim, string][] = [
  ["products", "By product"],
  ["people", "By sales person"],
  ["states", "By area"],
  ["agents", "By rider"],
  ["sources", "By source"],
];

export interface CommissionRule {
  user_id: string | null;
  kind: "amount" | "percent";
  value: number;
}

export interface DeskSource {
  word: string;
  name: string;
  marketer: boolean;
  created_at: string;
}

export interface SourceSpend {
  id: string;
  word: string;
  day: string;
  whole_month: boolean;
  amount_kobo: number;
  entered_by: string;
}

export interface SourcesView {
  sources: DeskSource[];
  spend: SourceSpend[];
  links: { label: string; url: string }[];
}

export interface MyFigures {
  orders: number;
  confirmed: number;
  delivered: number;
  commission_kobo: number;
}

const many = (n: number, one: string, more = `${one}s`) => `${n} ${n === 1 ? one : more}`;

/** "100 orders · 62 confirmed · 41 delivered": the counts that explain the money. */
export function countWords(f: ProfitFigures, dim?: ProfitDim): string {
  // A rider's row counts deliveries only: orders are not theirs until offered.
  if (dim === "agents") return `${f.delivered} delivered`;
  return `${many(f.orders, "order")} · ${f.confirmed} confirmed · ${f.delivered} delivered`;
}

/** A period with nothing in it: no order, and nothing spent on adverts either. */
export function nothingIn(f: ProfitFigures): boolean {
  return f.orders === 0 && f.confirmed === 0 && f.delivered === 0 && f.adverts_kobo === 0 && f.sales_kobo === 0 && f.commission_kobo === 0;
}

/** A share as a whole percent: "72%"; "—" when there is none. Never 100% unless it is all, nor 0% unless it is none. */
export function pct(r: number | undefined): string {
  if (r === undefined || !Number.isFinite(r)) return "—";
  let n = Math.round(r * 100);
  if (n === 100 && r < 1) n = 99;
  if (n === 0 && r > 0) return "under 1%";
  return `${n}%`;
}

/** The rates for the top of the page, each a name, a share and what it is of. */
export function rateTiles(f: ProfitFigures): { name: string; value: string; of: string }[] {
  const c = f.came;
  const r = f.rates ?? {};
  if (!c) return [];
  const of = (n: number, d: number, what: string) => (d > 0 ? `${n} of ${d} ${what}` : `None ${what} yet`);
  return [
    { name: "Confirmed", value: pct(r.confirmation), of: of(c.confirmed, c.answered, "answered") },
    { name: "Delivered", value: pct(r.delivery), of: of(c.delivered, c.confirmed, "confirmed") },
    { name: "Delivered of all", value: pct(r.success), of: of(c.delivered, f.orders, "that came") },
    { name: "Refused", value: pct(r.refusal), of: of(c.refused, c.sent_out, "sent out") },
  ];
}

/** A row's rates in a line, leaving out those it has none of: "72% confirmed · 85% delivered · 8% refused". */
export function rateWords(f: ProfitFigures, dim?: ProfitDim): string {
  const r = f.rates ?? {};
  const parts: string[] = [];
  if (dim !== "agents" && r.confirmation !== undefined) parts.push(`${pct(r.confirmation)} confirmed`);
  if (r.delivery !== undefined) parts.push(`${pct(r.delivery)} delivered`);
  if (r.refusal !== undefined) parts.push(`${pct(r.refusal)} refused`);
  return parts.join(" · ");
}

/** A rider's rates with their counts, for the Agents page: "Delivered 9 of 11 (82%) · Refused 1 of 11 (9%)"; "" with nothing taken. */
export function riderRateWords(f: ProfitFigures): string {
  const c = f.came;
  if (!c || c.sent_out === 0) return "";
  const parts: string[] = [];
  if (c.confirmed > 0) parts.push(`Delivered ${c.delivered} of ${c.confirmed} (${pct(f.rates?.delivery)})`);
  parts.push(`Refused ${c.refused} of ${c.sent_out} (${pct(f.rates?.refusal)})`);
  return parts.join(" · ");
}

/** Why an order was cancelled, or a delivery failed, in words. */
export const cancelWords = (reason: string) => (reason ? (REASON_WORDS[reason] ?? reason) : "No reason given");
export const failWords = (reason: string) => FAIL_WORDS[reason] ?? (reason || "No reason given");

/** A list of reasons as rows: the words, the share, how many. */
export function reasonRows(list: ReasonShare[] | undefined, words: (r: string) => string, one: string, more = `${one}s`): { reason: string; name: string; share: string; count: string }[] {
  return (list ?? []).map((x) => ({ reason: x.reason, name: words(x.reason), share: pct(x.share), count: many(x.count, one, more) }));
}

/** A rider's or an area's reason given most for failed deliveries: "Most often: Nobody was at the address (3 of 5)". */
export function topFailWords(r: ProfitRow): string {
  const list = r.fail_reasons ?? [];
  const top = list[0];
  if (!top) return "";
  const all = list.reduce((n, x) => n + x.count, 0);
  return `Most often not delivered: ${failWords(top.reason).toLowerCase()} (${top.count} of ${all})`;
}

/** What a source's adverts brought, in lines: what each order cost, and what each naira brought. */
export function adLines(f: ProfitFigures): string[] {
  const a = f.ads;
  if (!a) return [];
  // What an order cost, to the naira: the kobo of it says nothing.
  const whole = (kobo: number) => nairaShort(Math.round(kobo / 100) * 100);
  const cost: string[] = [];
  if (a.per_order_kobo !== undefined) cost.push(`${whole(a.per_order_kobo)} an order`);
  if (a.per_delivered_kobo !== undefined) cost.push(`${whole(a.per_delivered_kobo)} a delivered order`);
  const lines = cost.length > 0 ? [`Adverts: ${cost.join(" · ")}`] : [];
  const made = a.made_per_naira_kobo < 0 ? `${nairaShort(-a.made_per_naira_kobo)} lost` : `${nairaShort(a.made_per_naira_kobo)} made`;
  lines.push(`Each ₦1 of adverts: ${nairaShort(a.sales_per_naira_kobo)} of sales, ${made}`);
  return lines;
}

/** The desk's line for a manager: "Last 7 days: 72% of the orders answered were confirmed (36 of 50)"; "" with none answered. */
export function confirmLine(f: ProfitFigures, days: number): string {
  const c = f.came;
  if (!c || c.answered === 0) return "";
  return `Last ${days} days: ${pct(f.rates?.confirmation)} of the orders answered were confirmed (${c.confirmed} of ${c.answered})`;
}

/** A row's name where it has none of its own. */
export function rowName(dim: ProfitDim, r: ProfitRow): string {
  if (r.name) return r.name;
  if (r.key) return dim === "people" ? "Someone who has left" : dim === "agents" ? "A rider who has left" : r.key;
  return { products: "No product", people: "Nobody yet", states: "No area", agents: "No rider", sources: "No source" }[dim];
}

/** The money of a row, each a name and a value; only sales for one who may not see costs. */
export function moneyLines(f: ProfitFigures, costs: boolean, dim?: ProfitDim): [string, string][] {
  const lines: [string, string][] = [["Sales", nairaShort(f.sales_kobo)]];
  if (!costs) return lines;
  lines.push(["Goods", nairaShort(f.goods_kobo)]);
  // A product's row has its sales and goods; the rest is not a product's.
  if (dim === "products") return lines;
  lines.push(["Delivery", nairaShort(f.delivery_kobo)]);
  if (!dim || dim === "sources") lines.push(["Adverts", nairaShort(f.adverts_kobo)]);
  lines.push(["Sales people", nairaShort(f.commission_kobo)]);
  return lines;
}

/** A row's money in a line, leaving out what is nothing. */
export function moneyWords(f: ProfitFigures, costs: boolean, dim: ProfitDim): string {
  const units = dim === "products" && f.units ? [`${f.units} sold`] : [];
  return [...units, ...moneyLines(f, costs, dim).filter(([, v]) => v !== "₦0").map(([n, v]) => `${n} ${v}`)].join(" · ");
}

/** What a row made, for its side: "Made ₦17,500" or "Lost ₦1,325". */
export function madeWords(kobo: number): string {
  return kobo < 0 ? `Lost ${nairaShort(-kobo)}` : `Made ${nairaShort(kobo)}`;
}

/** A percent rule's value in words: 250 is "2.5%". */
export const percentText = (value: number) => `${value / 100}%`;

/** A rule in a line: "5% of what the buyer paid" or "₦500 an order". */
export function ruleWords(r: CommissionRule): string {
  return r.kind === "percent" ? `${percentText(r.value)} of what the buyer paid` : `${nairaShort(r.value)} an order`;
}

/** What a rule's typed value is, or why it cannot be: naira for an amount, a percent for a share. */
export function ruleValue(kind: "amount" | "percent", raw: string): { value: number; problem: string } {
  const t = raw.replace(/[₦,%\s]/g, "");
  if (!/^\d+(\.\d{1,2})?$/.test(t)) return { value: 0, problem: kind === "percent" ? "Enter a percent, as 5 or 2.5." : "Enter an amount in naira." };
  const value = Math.round(Number(t) * 100);
  if (kind === "percent" && value > 10000) return { value, problem: "A percent is 100 at most." };
  if (kind === "amount" && value > 100000000) return { value, problem: "That is more than a rule can pay." };
  return { value, problem: "" };
}

/** A rule's value as it is typed: 250 is "2.5", 50000 kobo is "500". */
export const ruleTyped = (r: CommissionRule) => String(r.value / 100);

/** A source's link: a form's address carrying its word. */
export function sourceLink(url: string, word: string): string {
  return `${url}${url.includes("?") ? "&" : "?"}src=${encodeURIComponent(word)}`;
}

/** An entry of spending in a line: "₦1,500 on 8 Dec 2026" or "₦31,000 for December 2026". */
export function spendWords(s: SourceSpend): string {
  const d = new Date(`${s.day}T12:00:00Z`);
  const when = s.whole_month
    ? `for ${d.toLocaleDateString("en-GB", { month: "long", year: "numeric", timeZone: "UTC" })}`
    : `on ${dateLabel(s.day)}`;
  return `${nairaShort(s.amount_kobo)} ${when}`;
}

/** A sales person's own figures in a line. */
export function mineWords(m: MyFigures): string {
  const earned = m.commission_kobo > 0 ? ` · You earned ${nairaShort(m.commission_kobo)}` : "";
  return `${many(m.orders, "order")} · ${m.confirmed} confirmed · ${m.delivered} delivered${earned}`;
}
