// What the desk made (docs/ecommerce.md): the words of the Profit page.
// The server keeps the figures.

import { nairaShort } from "./agents";
import { dateLabel } from "./invoices";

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
}

export interface ProfitRow extends ProfitFigures {
  key: string;
  name: string;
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

/** The share of the orders that came which were delivered, as "41%"; "" with none. */
export function deliveredShare(f: ProfitFigures): string {
  return f.orders > 0 ? `${Math.round((f.delivered * 100) / f.orders)}%` : "";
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
