// Stock with agents (docs/ecommerce.md): a delivery agent is a rider who
// holds some of the business's stock. The words for what they hold, what
// is on the way, and what was lost. The server keeps the counts.

import type { ItemDays, RiderLost } from "./daysleft";
import { naira } from "./invoices";

export interface AgentHolding {
  rider_id: string;
  stock_item_id: string;
  item: string;
  unit?: string;
  count: number;
  on_way: number;
  lost: number;
}

export interface Agent {
  id: string;
  name: string;
  zones: string[];
  active: boolean;
  holdings: AgentHolding[];
  /** They take their fee out of the cash they collect. */
  keeps_fee: boolean;
  /** Cash collected and not yet sent back. */
  owed_kobo: number;
  /** How long what they hold lasts at their own pace of the last 14 days. */
  days_left?: ItemDays[];
  /** What was lost against them in the last 30 days; absent with nothing. */
  lost?: RiderLost;
  /** No longer one of the riders, and listed until their stock and cash are settled. */
  retired?: boolean;
}

export interface AgentStatement {
  rider_id: string;
  rider: string;
  from: string;
  to: string;
  keeps_fee: boolean;
  delivered: number;
  failed: number;
  collected_kobo: number;
  kept_kobo: number;
  fees_due_kobo: number;
  sent_back_kobo: number;
  netted_kobo: number;
  owed_kobo: number;
  owed_orders: number;
  owed_since: string | null;
  stock_units: number;
  stock_value_kobo: number;
}

export interface AgentTransfer {
  entry_id: string;
  amount_kobo: number;
  left_kobo: number;
  description: string;
  at: string;
  exact: boolean;
}

export interface AgentMoney {
  statement: AgentStatement;
  transfers: AgentTransfer[];
  /** What was lost against them in the period; absent with nothing. */
  lost?: RiderLost;
}

export interface StockSending {
  id: string;
  rider_id: string;
  stock_item_id: string;
  item: string;
  unit?: string;
  quantity: number;
  arrived: number | null;
  status: "sent" | "asked" | "arrived" | "short";
  carrier?: string;
  waybill?: string;
  sent_by: string;
  sent_at: string;
  answered_at: string | null;
}

export interface AgentItem {
  stock_item_id: string;
  item: string;
  unit?: string;
  count: number;
  shelf: number;
}

/** The cash one rider collected and has not sent back, by how long ago they took it. */
export interface RiderCashAges {
  rider_id: string;
  under_day_kobo: number;
  days_kobo: number;
  over_days_kobo: number;
  oldest: string;
  /** Their oldest cash has been with them longer than the business's limit. */
  late: boolean;
}

export interface RiderCash {
  riders: RiderCashAges[];
  /** What riders sent back today: cash handed in and transfers counted. */
  in_today_kobo: number;
  /** How many days a rider may hold cash before you are told. */
  late_days: number;
}

export interface AgentsView {
  agents: Agent[];
  sendings: StockSending[];
  items: AgentItem[];
  cash?: RiderCash;
  /** Under how many days of stock left you are told. */
  low_days?: number;
}

const days = (n: number) => (n === 1 ? "1 day" : `${n} days`);

/** A rider's cash by its age, leaving out what is nothing: "₦6,500 under a day · ₦13,000 for 1 to 3 days · ₦6,500 over 3 days". */
export function cashAgeWords(c: RiderCashAges | undefined): string {
  if (!c) return "";
  const parts: string[] = [];
  if (c.under_day_kobo > 0) parts.push(`${nairaShort(c.under_day_kobo)} under a day`);
  if (c.days_kobo > 0) parts.push(`${nairaShort(c.days_kobo)} for 1 to 3 days`);
  if (c.over_days_kobo > 0) parts.push(`${nairaShort(c.over_days_kobo)} over 3 days`);
  return parts.join(" · ");
}

/** All the cash with riders now. */
export const cashWithRiders = (cash: RiderCash) => cash.riders.reduce((n, c) => n + c.under_day_kobo + c.days_kobo + c.over_days_kobo, 0);

/** The limit in a sentence. */
export const lateDaysWords = (n: number) => `You are told when a rider has held cash for more than ${days(n)}.`;

/** A rider past the limit, for their row. */
export const lateWords = (n: number) => `Held past your ${days(n)}`;

/** Why a limit typed in cannot be kept, or "". */
export function lateDaysProblem(raw: string): string {
  const t = raw.trim();
  if (t === "") return "";
  const n = Number(t);
  if (!Number.isInteger(n) || n < 1 || n > 30) return "Enter a whole number of days, 1 to 30.";
  return "";
}

/** "20 packs" or "20": a quantity with its unit when it has one. */
export const quantityWords = (n: number, unit?: string) => (unit ? `${n} ${unit}${n === 1 ? "" : "s"}` : String(n));

/** What a rider holds of one item, in a line. */
export function holdingWords(h: AgentHolding): string {
  // None in hand yet, only some on the way: say that, not "0 with them".
  if (h.count === 0 && h.on_way > 0) {
    const parts = [`${quantityWords(h.on_way, h.unit)} on the way to them`];
    if (h.lost > 0) parts.push(`${h.lost} lost`);
    return parts.join(" · ");
  }
  const parts = [`${quantityWords(h.count, h.unit)} with them`];
  if (h.on_way > 0) parts.push(`${h.on_way} on the way`);
  if (h.lost > 0) parts.push(`${h.lost} lost`);
  return parts.join(" · ");
}

/** A rider's row: where they deliver, and whether they hold anything. */
export function agentSub(a: Agent): string {
  const where = a.zones.length > 0 ? a.zones.join(", ") : "Any area";
  return a.holdings.length === 0 ? `${where} · Holds none of your stock` : where;
}

/** A sending on the way, in a line. */
export function sendingWords(s: StockSending, rider: string): string {
  const by = [s.carrier, s.waybill].filter(Boolean).join(", ");
  return `To ${rider || "a rider"}${by ? ` by ${by}` : ""}`;
}

/** A rider kept but offered nothing, as the riders page says it. */
export const agentAway = (a: Pick<Agent, "active" | "retired">) => (a.retired ? "Retired" : a.active ? "" : "On leave");

/** What sending stock did: a rider on no chat app was told nothing, and cannot say it came. */
export const sentWords = (out: { told?: boolean } | undefined, rider = "") =>
  out?.told === false
    ? `Sent. ${rider || "The rider"} is on no chat app yet, so nothing was sent to them. Tell them yourself, and press It all arrived when it does.`
    : "Sent. It is on the way until they say it arrived.";

/** Asked before a loss is written down: it cannot be taken back. */
export const lossAsk = (lost: number, of: { item: string; unit?: string }, rider: string) =>
  `Record ${quantityWords(lost, of.unit)} × ${of.item} as lost with ${rider}? They are told, and it cannot be undone here.`;

/** The sendings still on the way to a rider of one item: what a holding with none in hand waits on. */
export const sendingsFor = (list: StockSending[], h: Pick<AgentHolding, "rider_id" | "stock_item_id">) =>
  list.filter((s) => s.rider_id === h.rider_id && s.stock_item_id === h.stock_item_id && (s.status === "sent" || s.status === "asked"));

/** The riders who hold stock first, then the rest, each by name. */
export function agentsFirst(list: Agent[]): Agent[] {
  const byName = (a: Agent, b: Agent) => a.name.localeCompare(b.name);
  return [...list.filter((a) => a.holdings.length > 0).sort(byName), ...list.filter((a) => a.holdings.length === 0).sort(byName)];
}

/** Why a quantity to send cannot be sent; "" when it can. */
export function sendProblem(quantity: string, item: AgentItem | undefined): string {
  if (!item) return "";
  const n = Number(quantity);
  if (quantity.trim() === "") return "";
  if (!Number.isInteger(n) || n < 1) return "How many is a whole number, 1 or more.";
  if (n > item.shelf) return `You have ${Math.max(item.shelf, 0)} of ${item.item} on your shelf.`;
  return "";
}

/** Kobo as naira, as every screen says money (lib/invoices naira): ₦27,500, the kobo only when there are some. */
export const nairaShort = naira;

/** What a rider owes, for their row. */
export const owedWords = (kobo: number) => (kobo > 0 ? `Owes you ${nairaShort(kobo)}` : "Owes you nothing");

/** A statement's lines, each a name and a value, leaving out what does not apply. */
export function statementLines(s: AgentStatement): [string, string][] {
  const lines: [string, string][] = [["Delivered", String(s.delivered)]];
  if (s.failed > 0) lines.push(["Could not deliver", String(s.failed)]);
  lines.push(["Cash collected", nairaShort(s.collected_kobo)]);
  if (s.kept_kobo > 0) lines.push(["Kept as their fees", nairaShort(s.kept_kobo)]);
  if (s.fees_due_kobo > 0) lines.push(["Fees you pay them", nairaShort(s.fees_due_kobo)]);
  lines.push(["Sent back", nairaShort(s.sent_back_kobo)]);
  if (s.netted_kobo > 0) lines.push(["Set against their pay", nairaShort(s.netted_kobo)]);
  if (s.stock_units > 0) lines.push(["Your stock with them", s.stock_value_kobo > 0 ? `${s.stock_units}, worth ${nairaShort(s.stock_value_kobo)}` : String(s.stock_units)]);
  return lines;
}

/** What is owed now, in a sentence. */
export function owedNow(s: AgentStatement): string {
  if (s.owed_kobo <= 0) return "Nothing is owed.";
  return `Still owes ${nairaShort(s.owed_kobo)} for ${s.owed_orders} ${s.owed_orders === 1 ? "order" : "orders"}.`;
}

/** Why cash typed in cannot be recorded, or "". The amount is in naira. */
export function cashProblem(raw: string, owedKobo: number): string {
  const t = raw.replace(/[₦,\s]/g, "");
  if (t === "") return "";
  if (!/^\d+(\.\d{1,2})?$/.test(t) || Number(t) <= 0) return "Enter an amount in naira.";
  if (Math.round(Number(t) * 100) > owedKobo) return `That is more than they owe (${nairaShort(owedKobo)}).`;
  return "";
}

/** Naira typed, as kobo. */
export const typedKobo = (raw: string) => Math.round(Number(raw.replace(/[₦,\s]/g, "")) * 100);
