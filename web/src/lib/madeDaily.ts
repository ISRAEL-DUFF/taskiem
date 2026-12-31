// What is made daily (docs/spec/busy-day.md, phase 5): how an item is
// sold, its day at each place, We're out for today, To make today and the
// money to send back for items taken off paid orders. The words each
// screen shows, kept here so they are tested.
import { ApiError } from "../api";
import { naira } from "./invoices";

export type ItemKind = "counted" | "daily" | "to_order" | "unlimited";

/** An item's day at one place (GET /v1/order-items/{id}/kind's today). */
export interface ItemDay {
  place_id: string;
  sold: number;
  made: number;
  /** Made daily, its daily limit there; made to order, its cap a day. */
  limit?: number;
  out: boolean;
  out_at?: string;
}

/** How an item is sold, with today at each place. */
export interface KindView {
  kind: ItemKind;
  day_cap?: number;
  limits?: Record<string, number>;
  /** The business chose it (else it is read from whether stock is on). */
  set: boolean;
  today?: ItemDay[];
}

export const kindPath = (id: string) => `/v1/order-items/${encodeURIComponent(id)}/kind`;
export const ordersPath = (id: string, place?: string) =>
  `/v1/order-items/${encodeURIComponent(id)}/orders${place ? `?place=${encodeURIComponent(place)}` : ""}`;
export const outPath = (id: string) => `/v1/order-items/${encodeURIComponent(id)}/out`;
export const madePath = (id: string) => `/v1/order-items/${encodeURIComponent(id)}/made`;
export const toMakePath = (place?: string) => `/v1/orders/to-make${place ? `?place=${encodeURIComponent(place)}` : ""}`;
export const PART_REFUNDS_PATH = "/v1/storefront/part-refunds";
export const refundedPath = (id: string) => `${PART_REFUNDS_PATH}/${encodeURIComponent(id)}/refunded`;
/** An item's page, with its name for the heading while it loads, and the
 * place it opens at (with several). */
export function itemPage(id: string, name?: string, place?: string): string {
  const q = [name ? `name=${encodeURIComponent(name)}` : "", place ? `place=${encodeURIComponent(place)}` : ""].filter(Boolean).join("&");
  return `/orders/items/${encodeURIComponent(id)}${q ? `?${q}` : ""}`;
}

/** What How it is sold's form starts from: it starts again only when
 * this changes (another save), not when today's counts are read again,
 * so what is being typed is kept. */
export function howSoldKey(v: Pick<KindView, "kind" | "day_cap" | "limits" | "today">): string {
  const limits = Object.entries(v.limits ?? {}).sort(([a], [b]) => a.localeCompare(b));
  return JSON.stringify([v.kind, v.day_cap ?? null, limits, (v.today ?? []).map((d) => d.place_id)]);
}

/** The four ways an item is sold, as the item's page offers them. */
export const KIND_CHOICES: { kind: ItemKind; title: string; sub: string }[] = [
  { kind: "counted", title: "Counted stock", sub: "A count goes down with each sale" },
  { kind: "daily", title: "Made daily", sub: "Up to a number each day, back tomorrow" },
  { kind: "to_order", title: "Made to order", sub: "Up to a number of orders a day" },
  { kind: "unlimited", title: "Not limited", sub: "Sold whenever it is ordered" },
];

export function kindTitle(kind: ItemKind): string {
  return KIND_CHOICES.find((c) => c.kind === kind)?.title ?? "Not limited";
}

/** A typed count: a whole number from 1 to 1,000,000, NaN when it is not
 * one, undefined when the box is empty. */
export function countOf(typed: string): number | undefined {
  const t = typed.replace(/[,\s]/g, "");
  if (t === "") return undefined;
  if (!/^\d+$/.test(t)) return NaN;
  const n = Number(t);
  return n >= 1 && n <= 1_000_000 ? n : NaN;
}

/** The body of PUT …/kind from what is chosen: a daily limit for each
 * place typed (made daily), the most a day (made to order). Null when a
 * typed number is not a count. */
export function kindBody(
  kind: ItemKind,
  limits: Record<string, string>,
  cap: string,
): { kind: ItemKind; day_cap?: number; limits?: Record<string, number> } | null {
  if (kind === "daily") {
    const out: Record<string, number> = {};
    for (const [place, typed] of Object.entries(limits)) {
      const n = countOf(typed);
      if (n === undefined) continue;
      if (Number.isNaN(n)) return null;
      out[place] = n;
    }
    return Object.keys(out).length ? { kind, limits: out } : { kind };
  }
  if (kind === "to_order") {
    const n = countOf(cap);
    if (n !== undefined && Number.isNaN(n)) return null;
    return n ? { kind, day_cap: n } : { kind };
  }
  return { kind };
}

/** Made daily, at a place: "143 sold of 200 today", " · out for today". */
export function soldLine(day: Pick<ItemDay, "sold" | "limit" | "out"> | undefined): string {
  const sold = day?.sold ?? 0;
  const line = day?.limit ? `${sold} sold of ${day.limit} today` : `${sold} sold today`;
  return day?.out ? `${line} · out for today` : line;
}

/** Made to order: "4 of 5 today" (or "4 today" with no cap). */
export function capLine(day: Pick<ItemDay, "sold" | "limit" | "out"> | undefined): string {
  const sold = day?.sold ?? 0;
  const line = day?.limit ? `${sold} of ${day.limit} today` : `${sold} today`;
  return day?.out ? `${line} · out for today` : line;
}

/** Whether an item's stock count is 0, which sells it out however it is
 * sold (a product with sizes keeps no count of its own). */
export const countedOut = (it: { stock: number | null; choices?: unknown[] } | undefined) =>
  !!it && it.stock !== null && it.stock <= 0 && !it.choices?.length;

/** Said in place of "On sale" when its count is 0. */
export const COUNTED_OUT_LINE =
  "Its stock count is 0, so your shop shows it sold out. Count in what you have. To sell it without a count, open the product and press Change beside Counted by, then choose None.";

/** An order not made yet that has the item (GET …/orders). */
export interface ItemOrder {
  reference: string;
  customer: string;
  kind: string;
  stage: string;
  quantity: number;
  line_kobo: number;
  paid: boolean;
  refund_kobo?: number;
  /** The item is all the order has: taking it off declines the order. */
  whole?: boolean;
}

export interface ItemOrders {
  orders: ItemOrder[];
  count: number;
  paid: number;
  refund_kobo: number;
}

const plural = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`;

/** Where the orders that have it are: "10 to accept, 4 being made". */
export function stagesWords(orders: Pick<ItemOrder, "stage">[]): string {
  let accept = 0,
    awaiting = 0,
    making = 0;
  for (const o of orders) {
    if (o.stage === "to_accept") accept++;
    else if (o.stage === "awaiting") awaiting++;
    else making++;
  }
  const parts = [
    accept && `${accept} to accept`,
    awaiting && `${awaiting} waiting to be paid`,
    making && `${making} being made`,
  ].filter(Boolean);
  if (parts.length < 2) return String(parts[0] ?? "");
  return `${parts.slice(0, -1).join(", ")} and ${parts.at(-1)}`;
}

/** The out dialog's title. */
export const outTitle = (name: string) => `${name} is out for today`;

/** The out dialog's words: what it does, and the orders that have it. */
export function outBody(list: Pick<ItemOrder, "stage">[]): string {
  const first = "It shows sold out in your shop until tomorrow.";
  if (list.length === 0) return `${first} No order waiting has it.`;
  if (list.length === 1) return `${first} 1 order has it: ${stagesWords(list)}.`;
  return `${first} ${list.length} orders have it: ${stagesWords(list)}.`;
}

/** One order in the dialog: "M••• · 4 × Parfait". */
export function orderLine(o: Pick<ItemOrder, "customer" | "quantity" | "reference">, name: string): string {
  return `${o.customer || o.reference} · ${o.quantity} × ${name}`;
}

export const paidWords = (o: Pick<ItemOrder, "paid">) => (o.paid ? "paid" : "not paid");

/** Under Remove: "The rest of each order stays · ₦42,000 back to 6 paid
 * customers · each is told" (no money when none goes back). */
export function removeLine(list: Pick<ItemOrder, "refund_kobo">[]): string {
  const back = list.filter((o) => (o.refund_kobo ?? 0) > 0);
  const kobo = back.reduce((n, o) => n + (o.refund_kobo ?? 0), 0);
  const rest = list.length === 1 ? "The rest of the order stays" : "The rest of each order stays";
  const told = list.length === 1 ? "the customer is told" : "each is told";
  if (kobo <= 0) return `${rest} · ${told}`;
  return `${rest} · ${naira(kobo)} back to ${plural(back.length, "paid customer")} · ${told}`;
}

/** Remove's and Decline's names: "Remove Parfait from all 14". */
export function removeLabel(name: string, n: number): string {
  return n === 1 ? `Remove ${name} from the order` : `Remove ${name} from all ${n}`;
}
export function declineLabel(n: number): string {
  return n === 1 ? "Decline the order" : `Decline all ${n}`;
}

/** Decline's question, asked first. */
export function declineAsk(n: number): string {
  return n === 1
    ? "Decline the order? The customer is told you cannot take it, and gets their money back if they paid."
    : `Decline all ${n} orders? Each customer is told you cannot take their order, and those who paid get their money back.`;
}

/** The money going back that the dialog shows: each order's refund. */
export const refundTotal = (list: Pick<ItemOrder, "refund_kobo">[]) => list.reduce((n, o) => n + Math.max(o.refund_kobo ?? 0, 0), 0);

/** The body of POST …/out. Remove and Decline carry what the dialog
 * showed (how many orders, the money going back), so the server refuses
 * them when the orders changed meanwhile. */
export function outRequest(
  how: "keep" | "remove" | "decline",
  list: Pick<ItemOrder, "refund_kobo">[],
  place?: string,
): { orders: "keep" | "remove" | "decline"; place_id?: string; expect_count?: number; expect_refund_kobo?: number } {
  return {
    orders: how,
    ...(place ? { place_id: place } : {}),
    ...(how === "keep" ? {} : { expect_count: list.length, expect_refund_kobo: refundTotal(list) }),
  };
}

/** The orders changed while the dialog was open (POST …/out's 409): the
 * server's count and money now; undefined for any other error. */
export function ordersChanged(e: unknown): { count: number; refund_kobo: number } | undefined {
  if (!(e instanceof ApiError) || e.status !== 409) return undefined;
  const n = (x: unknown) => (typeof x === "number" && Number.isFinite(x) ? x : 0);
  return { count: n(e.body.count), refund_kobo: n(e.body.refund_kobo) };
}

/** Said when the orders changed while the dialog was open. */
export const CHANGED_LINE = "The orders changed while you looked. Check them again.";

/** What POST …/out answers. */
export interface OutResult {
  out: boolean;
  orders: "keep" | "remove" | "decline";
  moved: string[];
  not_moved: { reference: string; why: string }[];
  refund_card_kobo: number;
  refund_hand_kobo: number;
}

/** The notice after We're out for today: what was done. */
export function outNotice(name: string, r: Pick<OutResult, "orders" | "moved" | "refund_card_kobo">): string {
  const head = `${name} is out for today.`;
  const n = r.moved.length;
  if (r.orders === "keep" || n === 0) return head;
  const told = n === 1 ? "the customer is told" : "each customer is told";
  if (r.orders === "decline") return `${head} ${n === 1 ? "1 order declined" : `${n} orders declined`}; ${told}.`;
  const card = r.refund_card_kobo > 0 ? ` ${naira(r.refund_card_kobo)} going back to ${r.moved.length === 1 ? "the card" : "cards"}.` : "";
  return `${head} Taken off ${plural(n, "order")}; ${told}.${card}`;
}

/** What was left alone, with why. */
export function notMovedLine(x: { reference: string; why: string }): string {
  return `${x.reference}: ${x.why}`;
}

/** "₦3,500 to send back by hand". */
export const handLine = (kobo: number) => `${naira(kobo)} to send back by hand`;

/** One item of To make today. */
export interface ToMakeItem {
  product_id: string;
  name: string;
  kind: ItemKind;
  sold: number;
  made: number;
  limit?: number;
  to_make: number;
  out: boolean;
  sold_out: boolean;
  left?: number;
  next?: ItemOrder[];
}

export interface ToMakeView {
  day: string;
  /** The place it is for (phase 7), one place. */
  place_id?: string;
  /** Every place the person works, their counts together (?place=all). */
  all?: boolean;
  items: ToMakeItem[];
}

export const itemName = (x: { name?: string }) => x.name?.trim() || "An item";

/** "+10 made" answered before To make today is read again: the count the
 * server said, with the list it was said over. */
export interface MadeNow {
  made: number;
  /** The list on screen when it was said. */
  over: unknown;
}

/** To make today's items with "+10 made" counts not read back yet: each
 * holds only until the list is read again (the next read is the truth,
 * even when another device brought the count down), and only while it
 * is more than the list says. */
export function withMade(items: ToMakeItem[], made: Record<string, MadeNow>, over: unknown): ToMakeItem[] {
  return items.map((x) => {
    const m = made[x.product_id];
    if (!m || m.over !== over || m.made <= x.made) return x;
    return { ...x, made: m.made, to_make: Math.max(x.sold - m.made, 0) };
  });
}

/** The sections of To make today, in order, each with its items. */
export function toMakeSections(items: ToMakeItem[]): { kind: ItemKind; title: string; items: ToMakeItem[] }[] {
  return (["daily", "to_order", "counted", "unlimited"] as const)
    .map((kind) => ({ kind, title: kindTitle(kind), items: items.filter((x) => x.kind === kind) }))
    .filter((s) => s.items.length > 0);
}

/** Made daily: "177 made · 23 to make · 200 of 200 sold". */
export function madeLine(x: Pick<ToMakeItem, "made" | "to_make" | "sold" | "limit">): string {
  const sold = x.limit ? `${x.sold} of ${x.limit} sold` : `${x.sold} sold`;
  return `${x.made} made · ${x.to_make} to make · ${sold}`;
}

/** The two-part bar: made, and sold not made yet, as parts of the whole
 * (its limit, or what is sold or made when that is more). */
export function madeBar(x: Pick<ToMakeItem, "made" | "sold" | "limit">): { made: number; toMake: number; label: string } {
  const whole = Math.max(x.limit ?? 0, x.sold, x.made, 1);
  const made = Math.min(x.made, whole);
  const toMake = Math.max(x.sold - x.made, 0);
  const pct = (n: number) => Math.round((n / whole) * 1000) / 10;
  return { made: pct(made), toMake: pct(toMake), label: `${x.made} made, ${toMake} sold and not made yet` };
}

/** Its state in words: "Out for today", "Sold out", or "". */
export function soldOutWords(x: Pick<ToMakeItem, "out" | "sold_out">): string {
  if (x.out) return "Out for today";
  return x.sold_out ? "Sold out" : "";
}

/** Made to order's next job: "Next: K••• · P-ABC123". */
export function nextLine(next: Pick<ItemOrder, "customer" | "reference">[] | undefined): string {
  const n = next?.[0];
  if (!n) return "Nothing waiting";
  return `Next: ${n.customer ? `${n.customer} · ` : ""}${n.reference}`;
}

/** Counted stock: "212 left". */
export const leftLine = (x: Pick<ToMakeItem, "left" | "sold">) =>
  x.left === undefined ? `${x.sold} sold today` : `${x.left} left`;

/** Money still to send back for an item taken off a paid order. */
export interface PartRefund {
  id: string;
  reference: string;
  product_id: string;
  name: string;
  amount_kobo: number;
  how: "card" | "hand";
  status: "due" | "refunded" | "failed";
  note?: string;
  created_at: string;
}

/** The Orders page's callout: "₦3,500 to send back to 2 customers". */
export function sendBackLine(list: Pick<PartRefund, "amount_kobo" | "reference" | "status">[]): string {
  const due = list.filter((x) => x.status !== "refunded");
  const kobo = due.reduce((n, x) => n + x.amount_kobo, 0);
  const people = new Set(due.map((x) => x.reference)).size;
  return `${naira(kobo)} to send back to ${plural(people, "customer")}`;
}

/** Under a part refund: why it is here, when a card refund failed. */
export function sendBackWhy(x: Pick<PartRefund, "how" | "status" | "note">): string {
  if (x.status === "failed") return x.note ? `The card refund did not go: ${x.note}` : "The card refund did not go: send it by hand";
  return x.note || "Paid another way: send it by hand";
}
