// A chat's sales (docs/spec/invoices-and-money-log.md §6.8, "A sale's
// words"; the phone's chat/sales.dart): the list of what was sold to (or
// bought from) the other side of a chat, and a sale's page. The words and
// the rules here are the phone's, so the two say the same.

import { naira } from "./invoices";

export type SaleSide = "seller" | "buyer" | "person";
export type SaleState = "to_pay" | "part_paid" | "paid" | "cancelled";

export interface SaleTotals {
  sales: number;
  sold_kobo: number;
  paid_kobo: number;
  receipts: number;
  owed_kobo: number;
  owed_sales: number;
  credit_kobo: number;
  credit_notes: number;
}

export interface Sale {
  id: string;
  kind: "order" | "invoice";
  references: string[];
  what: string;
  at: string;
  amount_kobo: number;
  paid_kobo: number;
  left_kobo: number;
  state: SaleState;
  receipts: number;
}

export interface SaleChat {
  kind?: "customer" | "person" | "link";
  id?: string;
}

export interface SalesList {
  side: SaleSide;
  title: string;
  title_party: string;
  since?: string;
  totals: SaleTotals;
  sales: Sale[];
  more: boolean;
  next?: string;
  chat?: SaleChat;
}

export interface SaleStepDoc {
  type: "order" | "purchase" | "invoice" | "bill" | "receipt" | "credit";
  id: string;
  number: string;
  pdf_path?: string;
  voided?: boolean;
  /** What its box calls it from this side ("Their invoice"). */
  label?: string;
}

export interface SaleStep {
  kind: "order" | "invoice" | "payment" | "credit" | "cancel";
  at: string;
  title: string;
  words?: string;
  message_id?: string;
  doc?: SaleStepDoc;
  lines?: { text: string; amount_kobo: number }[];
  rows?: { label: string; amount_kobo: number }[];
  progress?: { status: string; at: string }[];
  amount_kobo?: number;
  left_kobo?: number;
  method?: string;
  state?: "not_sent";
}

/** What the seller can do about what is left: send the order's invoice made
 * and not sent, send one again, or invoice an order that has none. The
 * buyer's way to pay is on the bill's own page. */
export interface SaleActions {
  send?: { invoice_id: string; path: string };
  remind?: { invoice_id: string; path: string };
  invoice_order?: { order_reference: string; path: string };
}

/** The one the page offers, and what it asks before anything is sent. */
export interface SaleDo {
  label: string;
  path: string;
  title: string;
  body: string;
  ok: string;
  /** Said once it is done. */
  done: string;
}

/** The sale's next thing to do, or undefined with nothing left to ask for. */
export function saleDo(p: SalePage): SaleDo | undefined {
  const a = p.actions ?? {};
  const who = p.title_party || "the customer";
  const left = `${naira(p.left_kobo)} is left to pay.`;
  const number = (id: string) => p.steps.find((s) => s.doc?.type === "invoice" && s.doc.id === id)?.doc?.number ?? "the invoice";
  if (a.send) {
    const n = number(a.send.invoice_id);
    return { label: "Send invoice", path: a.send.path, title: `Send ${n} to ${who}?`, body: left, ok: "Send invoice", done: `${n} sent to ${who}` };
  }
  if (a.remind) {
    const n = number(a.remind.invoice_id);
    return { label: "Remind them", path: a.remind.path, title: `Send ${n} to ${who} again?`, body: left, ok: "Send again", done: `Sent again to ${who}` };
  }
  if (a.invoice_order)
    return {
      label: "Invoice this order",
      path: a.invoice_order.path,
      title: `Invoice order ${a.invoice_order.order_reference}?`,
      body: `An invoice of what is left to pay, ${naira(p.left_kobo)}, is made and sent to ${who}.`,
      ok: "Send the invoice",
      done: "",
    };
}

/** What invoicing an order answered: sent, or made and why it did not go. */
export const invoicedWords = (r: { invoice: { number: string }; sent: boolean; problem?: string }): string =>
  r.sent ? `Invoice ${r.invoice.number} sent` : `Invoice ${r.invoice.number} made but not sent${r.problem ? `: ${r.problem}` : ""}. Send it from the sale.`;

export interface SalePage extends Sale {
  actions?: SaleActions;
  ordered: boolean;
  invoiced: boolean;
  paid: "none" | "part" | "full";
  steps: SaleStep[];
  side: SaleSide;
  title: string;
  title_party: string;
  chat?: SaleChat;
  pdf_path: string;
}

/** Whose sales: a customer's thread (its id) or a linked business (the
 * link; `side` seller or buyer when it goes both ways). */
export type SalesWith =
  | { kind: "customer"; id: string }
  | { kind: "link"; id: string; side?: "seller" | "buyer" };

/** The API path of a chat's sales, or of one sale. */
export function salesPath(w: SalesWith, sale?: string): string {
  const base =
    w.kind === "customer"
      ? `/v1/customer-chats/${encodeURIComponent(w.id)}/sales`
      : `/v1/link-chats/${encodeURIComponent(w.id)}/sales`;
  return sale ? `${base}/${encodeURIComponent(sale)}` : base;
}

/** A page of the list (or its totals alone): the side, the filter (All
 * sends none), the words typed and the cursor of the page before. */
export function salesQuery(
  w: SalesWith,
  o: { filter?: string; q?: string; cursor?: string; summary?: boolean } = {},
): string {
  const p = new URLSearchParams();
  if (w.kind === "link" && w.side) p.set("side", w.side);
  if (o.filter && o.filter !== "all") p.set("filter", o.filter);
  if (o.q?.trim()) p.set("q", o.q.trim());
  if (o.cursor) p.set("cursor", o.cursor);
  if (o.summary) p.set("summary", "true");
  const s = p.toString();
  return salesPath(w) + (s ? `?${s}` : "");
}

/** The web's own address of a chat's sales, or of one sale (`side` kept
 * on a link both ways, so a sale opens on its side). */
export function salesRoute(w: SalesWith, sale?: string): string {
  const base =
    w.kind === "customer"
      ? `/chat/customer/${encodeURIComponent(w.id)}/sales`
      : `/chat/link/${encodeURIComponent(w.id)}/sales`;
  const path = sale ? `${base}/${encodeURIComponent(sale)}` : base;
  return w.kind === "link" && w.side ? `${path}?side=${w.side}` : path;
}

/** The chat a sale's See in chat opens, at its message when the chat can. */
export function chatRoute(w: SalesWith, message?: string): string {
  const p = new URLSearchParams({ with: w.kind === "customer" ? `c-${w.id}` : w.id });
  if (message) p.set("msg", message);
  return `/chat?${p.toString()}`;
}

// --- words ---

const MON = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
const MONTH = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];

/** Lagos time (UTC+1, no summer time), as the phone reads it. */
function lagos(at: string): Date {
  return new Date(new Date(at).getTime() + 3_600_000);
}
const two = (n: number) => String(n).padStart(2, "0");

/** "10 Dec". */
export const saleDay = (at: string) => {
  const l = lagos(at);
  return `${l.getUTCDate()} ${MON[l.getUTCMonth()]}`;
};
/** "21:02". */
export const saleClock = (at: string) => {
  const l = lagos(at);
  return `${two(l.getUTCHours())}:${two(l.getUTCMinutes())}`;
};
/** "10 Dec, 21:02". */
export const saleWhen = (at: string) => `${saleDay(at)}, ${saleClock(at)}`;
/** "December 2026". */
export const saleMonth = (at: string) => {
  const l = lagos(at);
  return `${MONTH[l.getUTCMonth()]} ${l.getUTCFullYear()}`;
};

const n = (k: number, one: string, many = `${one}s`) => `${k} ${k === 1 ? one : many}`;

/** What the sales are called on a side: sales, purchases, orders. */
export function things(side: SaleSide, k: number): string {
  return side === "buyer" ? n(k, "purchase") : side === "person" ? n(k, "order") : n(k, "sale");
}

/** The note after Sales in a chat's ⋯ menu: "14 · ₦486,500", none before
 * the first sale; a link both ways how many of each, only the sides with
 * any ("2 sales · 3 purchases", "3 purchases"). */
export function salesNote(t?: SaleTotals | null, bought?: SaleTotals | null, twoWay = false): string {
  if (twoWay) {
    return [
      t && t.sales > 0 ? things("seller", t.sales) : "",
      bought && bought.sales > 0 ? things("buyer", bought.sales) : "",
    ]
      .filter(Boolean)
      .join(" · ");
  }
  return !t || t.sales === 0 ? "" : `${t.sales} · ${naira(t.sold_kobo)}`;
}

/** Whether a side has anything (a cancelled sale counts in no total but
 * is still there to see). */
export function hasAny(l?: SalesList | null): boolean {
  return !!l && (l.totals.sales > 0 || l.sales.length > 0);
}

/** The side a link both ways opens on (the founder's rules): the only one
 * with anything, else the one whose newest sale is newer; the sales when
 * neither has any or they tie. A side that could not be read has nothing. */
export function landingSide(sold?: SalesList | null, bought?: SalesList | null): "seller" | "buyer" {
  const a = hasAny(sold);
  const b = hasAny(bought);
  if (a !== b) return b ? "buyer" : "seller";
  if (!a) return "seller";
  const ta = sold?.sales[0]?.at;
  const tb = bought?.sales[0]?.at;
  if (!tb) return "seller";
  return !ta || new Date(tb).getTime() > new Date(ta).getTime() ? "buyer" : "seller";
}

/** The head's title: "With ismarty" both ways, else the server's
 * ("Sales to Vedhub", "Purchases from Kola Supplies"). */
export function salesTitle(l: SalesList, twoWay: boolean): string {
  return twoWay ? `With ${l.title_party}` : l.title;
}

/** The line under the head: "14 sales since March 2026"; both ways, how
 * many of each since the first of either. */
export function salesSub(l: SalesList, twoWay: boolean, sold?: SalesList | null, bought?: SalesList | null): string {
  if (!twoWay) {
    const w = things(l.side, l.totals.sales);
    return l.since ? `${w} since ${saleMonth(l.since)}` : w;
  }
  const w = salesNote(sold?.totals, bought?.totals, true);
  if (!w) return "";
  const since = [sold?.since, bought?.since].filter((x): x is string => !!x).sort()[0];
  return since ? `${w} since ${saleMonth(since)}` : w;
}

/** The side with nothing, said calmly. */
export function emptySide(side: "seller" | "buyer", party: string): string {
  return side === "buyer" ? `No purchases from ${party} yet` : `No sales to ${party} yet`;
}

export type Tone = "ok" | "warn" | "muted";

/** A sale's state in words and its tone: to pay amber, paid green,
 * cancelled grey. */
export function saleState(s: Pick<Sale, "state" | "left_kobo">): { words: string; tone: Tone } {
  switch (s.state) {
    case "paid":
      return { words: "Paid", tone: "ok" };
    case "part_paid":
      return { words: `${naira(s.left_kobo)} left`, tone: "warn" };
    case "cancelled":
      return { words: "Cancelled", tone: "muted" };
    default:
      return { words: "To pay", tone: "warn" };
  }
}

/** A row's references: a purchase our order's number, then theirs
 * ("PO-0012 · their INV-0001"). */
export function saleRefs(s: Pick<Sale, "references" | "kind">, side: SaleSide): string {
  return s.references
    .map((r, i) => (side === "buyer" && (s.kind !== "order" || i > 0) ? `their ${r}` : r))
    .join(" · ");
}

export const SALE_FILTERS: { value: string; label: string }[] = [
  { value: "all", label: "All" },
  { value: "to_pay", label: "To pay" },
  { value: "part_paid", label: "Part paid" },
  { value: "paid", label: "Paid" },
  { value: "cancelled", label: "Cancelled" },
];

/** Nothing found, for the filter or the words. */
export function emptyWords(filter: string, q: string): string {
  if (q.trim()) return `No sale matches “${q.trim()}”`;
  switch (filter) {
    case "to_pay":
      return "Nothing to pay";
    case "part_paid":
      return "Nothing part paid";
    case "paid":
      return "Nothing paid yet";
    case "cancelled":
      return "Nothing cancelled";
  }
  return "No sales yet";
}

/** The four tiles of a side: Sold, Paid, Still owed, Their credit with
 * you; a purchase's Bought, You paid, You still owe, Your credit with
 * them. `warn`: the owed tile while anything is. */
export function salesTiles(side: SaleSide, t: SaleTotals): { label: string; value: string; line: string; warn?: boolean }[] {
  const seller = side === "seller";
  const buyer = side === "buyer";
  return [
    { label: seller ? "Sold" : side === "person" ? "Ordered" : "Bought", value: naira(t.sold_kobo), line: things(side, t.sales) },
    { label: buyer ? "You paid" : "Paid", value: naira(t.paid_kobo), line: n(t.receipts, "receipt") },
    {
      label: seller ? "Still owed" : buyer ? "You still owe" : "Still to pay",
      value: naira(t.owed_kobo),
      line: buyer ? n(t.owed_sales, "bill") : things(side, t.owed_sales),
      warn: t.owed_kobo > 0,
    },
    { label: seller ? "Their credit with you" : "Your credit with them", value: naira(t.credit_kobo), line: n(t.credit_notes, "credit note") },
  ];
}

/** Sales newest first, by month ("December 2026"). */
export function byMonth(list: Sale[]): [string, Sale[]][] {
  const out = new Map<string, Sale[]>();
  for (const s of list) {
    const m = saleMonth(s.at);
    out.set(m, [...(out.get(m) ?? []), s]);
  }
  return [...out.entries()];
}

// --- one sale ---

/** Where the page says the sale is: "Purchase from ismarty · 13 Dec". */
export function saleWhere(p: Pick<SalePage, "side" | "title_party" | "at">): string {
  const w =
    p.side === "buyer" ? `Purchase from ${p.title_party}` : p.side === "person" ? `Your order with ${p.title_party}` : `Sale to ${p.title_party}`;
  return `${w} · ${saleDay(p.at)}`;
}

/** The hero: what is left first ("You still owe ₦17,000"), else the
 * sale's whole figure; the state as its tag. */
export function saleHero(p: Pick<SalePage, "side" | "state" | "left_kobo" | "paid_kobo" | "amount_kobo">): {
  label: string;
  amount: number;
  sub: string;
  tag: string;
  struck: boolean;
} {
  const tag = p.state === "paid" ? "Paid in full" : p.state === "cancelled" ? "Cancelled" : p.state === "part_paid" ? "Part paid" : "To pay";
  if (p.state === "paid") return { label: "Paid in full", amount: p.amount_kobo, sub: `${naira(p.paid_kobo)} paid`, tag, struck: false };
  if (p.state === "cancelled") return { label: "Cancelled", amount: p.amount_kobo, sub: "Nothing to pay", tag, struck: true };
  return {
    label: p.side === "buyer" ? "You still owe" : "Still to pay",
    amount: p.left_kobo,
    sub: `${naira(p.paid_kobo)} of ${naira(p.amount_kobo)} paid`,
    tag,
    struck: false,
  };
}

/** The last row of what happened: what is left, or Paid in full; none
 * for a cancelled sale. */
export function saleEnd(p: Pick<SalePage, "side" | "state" | "left_kobo" | "title_party">): string {
  if (p.state === "cancelled") return "";
  if (p.state === "paid" || p.left_kobo <= 0) return "Paid in full";
  if (p.side === "buyer") return `You still owe ${naira(p.left_kobo)}`;
  if (p.side === "seller") return `${p.title_party} still owes ${naira(p.left_kobo)}`;
  return `${naira(p.left_kobo)} still to pay`;
}

export interface Stage {
  label: string;
  /** How far it went: 0, 0.5 or 1. */
  fill: number;
  /** A stage it skipped (no order). */
  faint?: boolean;
}

/** The bar of its stages: Ordered (No order, faint), Invoiced (the
 * buyer's Billed), Paid (half when part paid; Cancelled). */
export function saleStages(p: Pick<SalePage, "side" | "state" | "ordered" | "invoiced" | "paid">): Stage[] {
  const billed = p.side === "buyer";
  const paid: Stage =
    p.state === "cancelled"
      ? { label: "Cancelled", fill: 0 }
      : p.paid === "full"
        ? { label: "Paid", fill: 1 }
        : p.paid === "part"
          ? { label: "Part paid", fill: 0.5 }
          : { label: "Not paid", fill: 0 };
  return [
    p.ordered ? { label: "Ordered", fill: 1 } : { label: "No order", fill: 1, faint: true },
    p.invoiced ? { label: billed ? "Billed" : "Invoiced", fill: 1 } : { label: billed ? "Not billed" : "Not invoiced", fill: 0 },
    paid,
  ];
}

/** Whether a step is done (a green mark): an order, a sent invoice, a
 * payment; not one voided, nor an invoice not sent yet. */
export function stepDone(s: SaleStep): boolean {
  if (s.doc?.voided) return false;
  if (s.kind === "invoice" && s.state === "not_sent") return false;
  return s.kind === "order" || s.kind === "invoice" || s.kind === "payment";
}

/** A step's box: the document's own row first ("Their invoice
 * INV-0001"), then the order's lines (or an invoice's of no order), then
 * its figures; a total right under its lines is left out (said twice). */
export function stepBox(p: Pick<SalePage, "ordered">, s: SaleStep): { label: string; value: string }[] {
  const lined = s.kind === "order" || (s.kind === "invoice" && !p.ordered);
  const lines = lined ? (s.lines ?? []) : [];
  return [
    ...(s.doc?.label ? [{ label: s.doc.label, value: s.doc.number }] : []),
    ...lines.map((l) => ({ label: l.text, value: naira(l.amount_kobo) })),
    ...(s.rows ?? [])
      .filter((r) => !(r.label === "Total" && lined && lines.length > 0))
      .map((r) => ({ label: r.label, value: naira(r.amount_kobo) })),
  ];
}

/** An order's status as its chip says it: "Placed", "Accepted 21:10". */
export function progressWords(x: { status: string; at: string }, first: boolean): string {
  const words: Record<string, string> = {
    received: "Placed",
    placed: "Placed",
    awaiting_payment: "Waiting for payment",
    paid: "Paid",
    accepted: "Accepted",
    ready: "Ready",
    dispatched: "On the way",
    on_the_way: "On the way",
    picked_up: "Picked up",
    arrived: "At the door",
    delivered: "Delivered",
    completed: "Delivered",
    cancelled: "Cancelled",
    refund_due: "Refund due",
    refunded: "Refunded",
  };
  const w = words[x.status] ?? (x.status ? x.status.charAt(0).toUpperCase() + x.status.slice(1).replaceAll("_", " ") : "");
  return first && x.status === "received" ? w : `${w} ${saleClock(x.at)}`;
}

/** Whether a progress chip is on (green): not a cancellation or a refund. */
export const progressOn = (status: string) => !["cancelled", "refund_due", "refunded", "declined"].includes(status);

/** Where a step's View opens on the web: the business's own page of the
 * document (its order, invoice, bill, purchase order), else its PDF. */
export function docOpen(side: SaleSide, d: SaleStepDoc): { words: string; to?: string; href?: string } {
  const words: Record<SaleStepDoc["type"], string> = {
    order: "View order",
    purchase: "View purchase order",
    invoice: "View invoice",
    bill: "View bill",
    receipt: "View receipt",
    credit: "View credit note",
  };
  const w = words[d.type] ?? "View";
  if (d.type === "order" && side === "seller") return { words: w, to: `/storefront/orders/${encodeURIComponent(d.number)}` };
  if (d.type === "invoice" && side === "seller") return { words: w, to: `/invoices/${encodeURIComponent(d.id)}` };
  if (d.type === "purchase") return { words: w, to: `/purchases/${encodeURIComponent(d.id)}` };
  if (d.type === "bill") return { words: w, to: `/bills/${encodeURIComponent(d.id)}` };
  return d.pdf_path ? { words: w, href: d.pdf_path } : { words: w };
}

/** The newest step that came in a message: where See in chat goes. */
export function seeInChat(steps: SaleStep[]): string | undefined {
  return [...steps].reverse().find((s) => s.message_id)?.message_id;
}
