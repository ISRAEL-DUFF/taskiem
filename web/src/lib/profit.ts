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

/** The middle of some times, in whole minutes, and how many it is the middle of. */
export interface ProfitMedian {
  minutes: number;
  of: number;
}

/** The desk's times, in its working hours (8am to 8pm), and a rider's, by the clock; one is absent with nothing to measure. */
export interface ProfitTimes {
  first_call?: ProfitMedian;
  confirm?: ProfitMedian;
  delivery?: ProfitMedian;
}

/** Of a product's orders, how many took the form's extra and what the extras came to. */
export interface ProfitExtra {
  took: number;
  of: number;
  share: number;
  added_kobo: number;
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
  times?: ProfitTimes;
  /** Sales over the orders delivered; absent with none delivered. */
  average_kobo?: number;
  /** What discount codes took off the orders that came. */
  discount_kobo?: number;
  extra?: ProfitExtra;
  /** Of the orders delivered whose buyer's phone is known, those from a buyer with one delivered before; absent with none. */
  repeat?: ProfitRepeat;
}

/** Repeat buyers: orders delivered to a phone that had one delivered before (buyers), of those delivered with a phone (of). */
export interface ProfitRepeat {
  buyers: number;
  of: number;
  share: number;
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
  codes?: ProfitRow[];
  no_cost: number;
  cancel_reasons?: ReasonShare[];
  fail_reasons?: ReasonShare[];
}

export interface ProfitView {
  profit: Profit;
  costs: boolean;
  funnel?: Funnel;
}

/** One form's or one source's way from a visit to delivered (ecommerce §10.5). */
export interface FunnelStep {
  key: string;
  name?: string;
  front?: string;
  label?: string;
  marketer?: boolean;
  visits: number;
  orders: number;
  answered: number;
  confirmed: number;
  delivered: number;
  over?: boolean;
  rates: { ordered?: number; confirmation?: number; success?: number };
}

export interface Funnel {
  from: string;
  to: string;
  began: string;
  total: FunnelStep;
  forms: FunnelStep[];
  sources: FunnelStep[];
}

export type ProfitDim = "products" | "people" | "states" | "agents" | "sources" | "codes";

export const PROFIT_DIMS: [ProfitDim, string][] = [
  ["products", "By product"],
  ["people", "By sales person"],
  ["states", "By area"],
  ["agents", "By rider"],
  ["sources", "By source"],
  ["codes", "By discount code"],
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

/** A rider's delivery time, for the Agents page: "Delivers in 55m from taking it (the middle of 12 deliveries)"; "" with none. */
export const riderTimeWords = (f: ProfitFigures) => timeWords(f, "agents");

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
  return { products: "No product", people: "Nobody yet", states: "No area", agents: "No rider", sources: "No source", codes: "No code" }[dim];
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

/** A row's money in a line, leaving out what is nothing; the average order after the sales. */
export function moneyWords(f: ProfitFigures, costs: boolean, dim: ProfitDim): string {
  const units = dim === "products" && f.units ? [`${f.units} sold`] : [];
  const lines = moneyLines(f, costs, dim)
    .filter(([, v]) => v !== "₦0")
    .map(([n, v]) => `${n} ${v}`);
  if (averageWords(f) && lines[0]?.startsWith("Sales")) lines.splice(1, 0, averageWords(f));
  return [...units, ...lines].join(" · ");
}

/** "Average order ₦3,250"; "" with none delivered. */
export const averageWords = (f: ProfitFigures) => (f.average_kobo === undefined ? "" : `Average order ${wholeNaira(f.average_kobo)}`);

/** All that was spent on a row, and each part of it in words, for the
 * Profit page's tables; none of a product's but its goods. */
export function spentOn(f: ProfitFigures, dim: ProfitDim): { kobo: number; words: string } {
  const parts: [string, number][] =
    dim === "products"
      ? [["Goods", f.goods_kobo]]
      : [
          ["Goods", f.goods_kobo],
          ["Delivery", f.delivery_kobo],
          ["Adverts", dim === "sources" ? f.adverts_kobo : 0],
          ["Sales people", f.commission_kobo],
        ];
  const some = parts.filter(([, k]) => k !== 0);
  return { kobo: some.reduce((n, [, k]) => n + k, 0), words: some.map(([n, k]) => `${n} ${nairaShort(k)}`).join(" · ") };
}

/** An average to the naira: its kobo say nothing. */
const wholeNaira = (kobo: number) => nairaShort(Math.round(kobo / 100) * 100);

/** A time in minutes as an owner reads it: "25m", "1h 20m", "2h", "1d 3h"; "under 1m" for nothing. */
export function duration(minutes: number): string {
  const m = Math.max(0, Math.round(minutes));
  if (m < 1) return "under 1m";
  if (m < 60) return `${m}m`;
  if (m < 24 * 60) {
    const h = Math.floor(m / 60);
    const r = m % 60;
    return r === 0 ? `${h}h` : `${h}h ${r}m`;
  }
  const d = Math.floor(m / (24 * 60));
  const h = Math.round((m - d * 24 * 60) / 60);
  if (h === 24) return `${d + 1}d`;
  return h === 0 ? `${d}d` : `${d}d ${h}h`;
}

/** "the middle of 36 orders": what a median is of. */
const middleOf = (m: ProfitMedian, one: string, more = `${one}s`) => `the middle of ${many(m.of, one, more)}`;

/** How fast the desk was, and the average order, for the top of the page; one with nothing behind it is left out. */
export function speedTiles(f: ProfitFigures): { name: string; value: string; of: string }[] {
  const t = f.times ?? {};
  const tiles: { name: string; value: string; of: string }[] = [];
  if (t.first_call) tiles.push({ name: "First call", value: duration(t.first_call.minutes), of: `${middleOf(t.first_call, "order")}, 8am to 8pm` });
  if (t.confirm) tiles.push({ name: "Confirmed in", value: duration(t.confirm.minutes), of: `${middleOf(t.confirm, "order")}, 8am to 8pm` });
  if (f.average_kobo !== undefined) tiles.push({ name: "Average order", value: wholeNaira(f.average_kobo), of: `Sales over ${many(f.delivered, "order")} delivered` });
  return tiles;
}

/** A row's times in a line: a sales person's first call and time to confirm, a rider's delivery time; "" with none. */
export function timeWords(f: ProfitFigures, dim: ProfitDim): string {
  const t = f.times ?? {};
  if (dim === "agents") return t.delivery ? `Delivers in ${duration(t.delivery.minutes)} from taking it (${middleOf(t.delivery, "delivery", "deliveries")})` : "";
  if (dim !== "people") return "";
  const parts: string[] = [];
  if (t.first_call) parts.push(`First call ${duration(t.first_call.minutes)}`);
  if (t.confirm) parts.push(`Confirmed in ${duration(t.confirm.minutes)}`);
  return parts.length > 0 ? `${parts.join(" · ")} (8am to 8pm)` : "";
}

/** How a product's orders took the form's extra: "Took the extra: 3 of 12 orders (25%), ₦9,000 more"; "" when none took it. */
export function extraWords(f: ProfitFigures): string {
  const x = f.extra;
  if (!x || x.took === 0) return "";
  return `Took the extra: ${x.took} of ${many(x.of, "order")} (${pct(x.share)}), ${nairaShort(x.added_kobo)} more`;
}

/** A code's row: what came off and how its orders went: "₦1,300 off · 50% delivered". */
export function codeWords(f: ProfitFigures): string {
  const parts = [`${nairaShort(f.discount_kobo ?? 0)} off`];
  if (f.rates?.delivery !== undefined) parts.push(`${pct(f.rates.delivery)} delivered`);
  return parts.join(" · ");
}

/** A code on the Desk: "Last 30 days: 12 orders · ₦18,000 off · 75% delivered"; "" when no order used it. */
export function codeLine(r: ProfitRow | undefined, days: number): string {
  if (!r || r.orders === 0) return "";
  return `Last ${days} days: ${many(r.orders, "order")} · ${codeWords(r)}`;
}

/** The desk's first call for a manager: "First call in 25m, the middle of 36 orders (8am to 8pm)"; "" with none. */
export function firstCallLine(f: ProfitFigures): string {
  const m = f.times?.first_call;
  if (!m) return "";
  return `First call in ${duration(m.minutes)}, ${middleOf(m, "order")} (8am to 8pm)`;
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

/** What is entered already as spent on a source for the same day, or the same month; undefined when nothing is. */
export function spentAlready(list: SourceSpend[], word: string, day: string, month: boolean): SourceSpend | undefined {
  return list.find((x) => x.word === word && x.whole_month === month && (month ? x.day.slice(0, 7) === day.slice(0, 7) : x.day === day));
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

/** Repeat buyers for the top of the page: "25%" of "1 of 4 delivered, from a buyer who had one before"; none without a phone to tell by. */
export function repeatTile(f: ProfitFigures): { name: string; value: string; of: string } | undefined {
  const r = f.repeat;
  if (!r || r.of === 0) return undefined;
  return { name: "Repeat buyers", value: pct(r.share), of: `${r.buyers} of ${r.of} delivered, from a buyer who had one before` };
}

/** A row's repeat buyers in a line: "Repeat buyers 25% (1 of 4 delivered)"; "" with none delivered to a known phone. */
export function repeatWords(f: ProfitFigures): string {
  const r = f.repeat;
  if (!r || r.of === 0) return "";
  return `Repeat buyers ${pct(r.share)} (${r.buyers} of ${r.of} delivered)`;
}

/** The steps of a funnel, each a name, a count, its share and what of, and how wide its bar is (of the widest, 0 to 100). */
export function funnelSteps(s: FunnelStep): { name: string; count: number; figure: string; share: string; of: string; width: number }[] {
  const top = Math.max(s.visits, s.orders, 1);
  const width = (n: number) => (n > 0 ? Math.max(2, Math.round((n / top) * 100)) : 0);
  const step = (name: string, count: number, share: string, of: string) => ({ name, count, figure: count.toLocaleString("en-NG"), share, of, width: width(count) });
  return [
    step("Visits", s.visits, "", ""),
    step("Ordered", s.orders, s.over ? "—" : pct(s.rates.ordered), "of visits"),
    step("Confirmed", s.confirmed, pct(s.rates.confirmation), "of those answered"),
    step("Delivered", s.delivered, pct(s.rates.success), "of orders"),
  ];
}

/** A step in a line, for a screen reader and a row: "120 visits, 14 ordered (12% of visits), 9 confirmed (75% of those answered), 6 delivered (43% of orders)". */
export function funnelWords(s: FunnelStep): string {
  return funnelSteps(s)
    .map((x, i) => {
      const n = i === 0 ? `${x.figure} ${x.count === 1 ? "visit" : "visits"}` : `${x.figure} ${x.name.toLowerCase()}`;
      return x.share && x.share !== "—" ? `${n} (${x.share} ${x.of})` : n;
    })
    .join(", ");
}

/** A form's name: its page's, or the shop's own; and what the form is called. */
export function funnelFormName(s: FunnelStep): string {
  return s.front || "Your shop";
}

/** A source's name: its own, its word, or none. */
export function funnelSourceName(s: FunnelStep): string {
  if (s.key === "~") return "Other links";
  return s.name || s.key || "No link word";
}

/** When more orders came than visits were counted: why there is no share. */
export function overWords(s: FunnelStep): string {
  if (!s.over) return "";
  return s.visits === 0 ? "Orders came with no visit counted, so there is no share of visits." : "More orders than visits counted, so there is no share of visits.";
}

/** Since when visits are counted, when it matters: before any visit, or when the period starts before it. "" otherwise. */
export function countedFromWords(f: Funnel, periodFrom: string): string {
  const day = dateLabel(f.began);
  if (!day) return "";
  if (f.total.visits === 0 && f.total.orders === 0) {
    return `No visit to your order forms has been counted in these days yet. Visits are counted from ${day}, the day this was turned on.`;
  }
  if (periodFrom && f.from.slice(0, 10) > periodFrom.slice(0, 10)) {
    return `Visits are counted from ${day}, the day this was turned on, so these figures start that day.`;
  }
  return "";
}

/** A row's share at its side: "12% ordered"; "—" with none to give. */
export function orderedSide(s: FunnelStep): string {
  return s.over || s.rates.ordered === undefined ? "—" : `${pct(s.rates.ordered)} ordered`;
}
