// Suppliers and purchase orders (docs/stock.md "Suppliers and purchase
// orders"; /v1/stock/suppliers, /v1/stock/purchases): the API's shapes, how
// a supplier and an order read in a row, and the forms.

import type { DealStep } from "./deals";
import type { OrderLater, OrderPay, PayWays } from "./orderpay";
import { whenLabel } from "./bookings";
import { feeInput, feeKobo } from "./orders";
import { quantity } from "./stock";
import { formatPrice } from "./storefront";

export interface Supplier {
  id: string;
  name: string;
  phone: string;
  /** Where an order goes: the chat app they tapped in on, or sms; link
   * when the supplier is a linked business on Taskiem. */
  reached: "whatsapp" | "telegram" | "sms" | "link";
  /** The link with the supplier's business, when it is one. */
  link_id?: string | null;
  /** We buy from it without being connected: no statement between us. */
  unconnected?: boolean;
  owed_kobo: number;
  /** Their orders not yet received or cancelled. */
  open: number;
  invited_at: string | null;
  created_at: string;
  retired_at: string | null;
}

/** What is said when a supplier was added: whether the link went to them. */
export function supplierAdded(name: string, s?: Pick<Supplier, "reached" | "invited_at">): string {
  if (!s || s.invited_at) return `${name} added; the link is on its way by SMS`;
  if (s.reached !== "sms") return `${name} added. They get your messages already, so your orders go there too.`;
  return `${name} added, but the link was not sent: your text messages for this month are used up. Press Send the link again once you have more.`;
}

export interface StockSettings {
  /** Orders above it need a second person to send them. */
  purchase_limit_kobo: number | null;
  /** A count's loss above it, at cost, is a leak; null: ₦5,000. */
  count_limit_kobo?: number | null;
}

export interface SuppliersView {
  suppliers: Supplier[];
  settings: StockSettings;
}

export interface PurchaseLine {
  id?: string;
  position?: number;
  /** How the order's steps name the line: the linked supplier's item, the
   * stock item of a stock line, else the line's own id. */
  item_id: string;
  item: string;
  unit?: string;
  quantity: number;
  cost_kobo: number;
  received: number;
  /** What a linked supplier says it delivered. */
  delivered?: number;
  /** What happens when it arrives (what a business buys §5). */
  treatment?: "record" | "stock" | "track";
  stock_item_id?: string;
  uses?: number;
  label_id?: string;
  /** The label kept's name, from the server (a merged label followed to
   * the one kept); none when not labelled. */
  label?: string;
  seller_item_id?: string;
  /** Taskiem's suggestion, not yet confirmed. */
  unconfirmed?: boolean;
}

/** The lines of an order ordered with no cost price, whose price can be
 * said: at ₦0, nothing would be owed for what comes. A supplier on Taskiem
 * has their own prices. */
export function unpriced(p: { link_id?: string; status?: string; lines?: PurchaseLine[] }): PurchaseLine[] {
  return p.link_id || p.status === "cancelled" ? [] : (p.lines ?? []).filter((l) => l.cost_kobo === 0);
}

/** What is wrong with an order to a supplier not on Taskiem: they were told
 * nothing, or something on it has no price; "" when nothing is. */
export function purchaseWrong(p: { supplier: string; link_id?: string; status?: string; not_told?: boolean; lines?: PurchaseLine[] }): string {
  if (p.link_id) return "";
  const none = unpriced(p).map((l) => l.item);
  return [
    p.not_told ? `${p.supplier} was not told: your text messages for this month are used up. Call them with this order.` : "",
    none.length ? `No price yet for ${none.length > 2 ? `${none.length} items` : none.join(" and ")}, so nothing is owed for ${none.length > 1 ? "them" : "it"}. Set the price on the order.` : "",
  ]
    .filter(Boolean)
    .join(" ");
}

export type PurchaseStatus =
  | "drafted"
  | "sent"
  | "confirmed"
  | "part_received"
  | "received"
  | "cancelled";

export interface Purchase {
  id: string;
  reference: string;
  supplier_id: string;
  supplier: string;
  lines: PurchaseLine[];
  total_kobo: number;
  status: PurchaseStatus;
  note?: string;
  drafted_by: string;
  approved_by: string | null;
  sent_at: string | null;
  confirmed_at: string | null;
  confirmed_how: "supplier" | "owner" | null;
  /** The supplier's Change, in their words. */
  counter: string | null;
  counter_at: string | null;
  received_at: string | null;
  cancelled_at: string | null;
  received_kobo: number;
  paid_kobo: number;
  owed_kobo: number;
  created_at: string;
  /** Sent to a linked supplier through this link; the supplier's side,
   * mirrored, and our own cancel request and Not all came. */
  link_id?: string;
  seller_status?:
    | "proposed"
    | "received"
    | "changed"
    | "accepted"
    | "awaiting_payment"
    | "ready"
    | "dispatched"
    | "delivered"
    | "declined"
    | "cancelled"
    | null;
  seller_note?: string;
  /** How it can be paid, while it is not sent (or confirmed) yet. */
  pay_ways?: PayWays;
  /** Paid right after the seller accepts (absent: paid later). */
  pay?: OrderPay;
  /** A linked supplier's order that is paid on its bill (Money, Bills), so
   * no payment is recorded on it. */
  on_bill?: boolean;
  /** Sent, but the supplier was told nothing: the month's text messages are
   * used up. */
  not_told?: boolean;
  /** Paid later: on whose terms, and what goes back for what did not come. */
  later?: OrderLater;
  change?: PurchaseLine[];
  /** Sent at our own prices (an offer), and its history (phase 7). */
  offer?: boolean;
  deal_history?: DealStep[] | null;
  deal_until?: string | null;
  delivered_at?: string;
  cancel_asked_at?: string;
  short_at?: string;
  /** Our count of what came of each line (Not all came). */
  short?: number[];
  /** When the supplier raised the order's invoice (mirrored). */
  invoiced_at?: string;
  /** How it is had, as chosen from what the seller offers: pickup (at
   * pickup_place, its name and address, when the seller has several) or
   * delivery to its area (zone), whose fee is part of total_kobo. */
  fulfilment?: "pickup" | "delivery";
  zone?: string;
  delivery_kobo?: number;
  pickup_place?: string;
}

/** An order's status in a word or two, and its badge. */
export const STATUS: Record<PurchaseStatus, { label: string; tone: string }> = {
  drafted: { label: "Draft", tone: "muted" },
  sent: { label: "Sent", tone: "info" },
  confirmed: { label: "Confirmed", tone: "info" },
  part_received: { label: "Part received", tone: "warn" },
  received: { label: "Received", tone: "ok" },
  cancelled: { label: "Cancelled", tone: "muted" },
};

/** Where an order reaches a supplier. */
export function reachedLine(s: Supplier): string {
  if (s.reached === "whatsapp") return "Gets orders on WhatsApp";
  if (s.reached === "telegram") return "Gets orders on Telegram";
  if (s.reached === "link")
    return "Linked on Taskiem: orders go straight to their business";
  return "Gets orders by text message until they tap the link";
}

/** A supplier underneath their name. */
export function supplierSub(s: Supplier): string {
  const parts = [s.phone, reachedLine(s)];
  if (s.open > 0)
    parts.push(s.open === 1 ? "1 open order" : `${s.open} open orders`);
  if (s.owed_kobo > 0) parts.push(`you owe ${formatPrice(s.owed_kobo)}`);
  return parts.join(" · ");
}

/** Each size and colour's product, from the business's own items: what
 * linesWords groups by. */
export function sizeParents(
  items: { id: string; variant_of?: string }[],
): Map<string, string> {
  const out = new Map<string, string>();
  for (const i of items) if (i.variant_of) out.set(i.id, i.variant_of);
  return out;
}

/** Lines in words: "46 cartons Indomie, 17 bags Rice"; a product's sizes
 * and colours ("Air Max 90 – 42, Black") together: "36 pairs Air Max 90 in
 * 7 sizes and colours". Only lines of one product's sizes are grouped
 * (parents, sizeParents), never items that merely share the start of
 * their names. */
export function linesWords(
  lines: { item: string; quantity: number; unit?: string; item_id?: string }[],
  parents?: Map<string, string>,
): string {
  const groups = new Map<
    string,
    {
      name: string;
      full: string;
      unit?: string;
      qty: number;
      n: number;
      sized: boolean;
    }
  >();
  for (const l of lines) {
    const product = l.item_id ? parents?.get(l.item_id) : undefined;
    const cut = l.item.indexOf(" – ");
    const sized = !!product;
    const name = sized && cut > 0 ? l.item.slice(0, cut) : l.item;
    const key = sized ? `\u0000${product}` : `\u0001${l.item}`;
    const g = groups.get(key) ?? {
      name,
      full: l.item,
      unit: l.unit,
      qty: 0,
      n: 0,
      sized,
    };
    g.qty += l.quantity;
    g.n += 1;
    groups.set(key, g);
  }
  return [...groups.values()]
    .map((g) => {
      if (!g.sized || g.n === 1) return `${quantity(g.qty, g.unit)} ${g.full}`;
      return `${quantity(g.qty, g.unit)} ${g.name} in ${g.n} sizes and colours`;
    })
    .join(", ");
}

/** An order's items: "46 cartons Indomie, 17 bags Rice". */
export const purchaseItems = (p: Purchase, parents?: Map<string, string>) =>
  linesWords(p.lines, parents);

/** An order underneath its title: its items, when, what the supplier said, what is owed. */
export function purchaseSub(
  p: Purchase,
  parents?: Map<string, string>,
): string {
  const parts = [purchaseItems(p, parents)];
  const when = p.received_at ?? p.confirmed_at ?? p.sent_at ?? p.created_at;
  parts.push(whenLabel(when));
  if (p.status === "confirmed" || p.confirmed_how)
    parts.push(
      p.confirmed_how === "supplier"
        ? "the supplier confirmed"
        : "marked confirmed",
    );
  if (p.status === "part_received") {
    const left = p.lines.filter((l) => l.received < l.quantity).length;
    parts.push(left === 1 ? "1 item still to come" : `${left} items to come`);
  }
  if (p.owed_kobo > 0) parts.push(`owed ${formatPrice(p.owed_kobo)}`);
  else if (p.paid_kobo > 0) parts.push("paid");
  return parts.join(" · ");
}

/** Whether a linked supplier handles the order: it is received by the
 * link's own steps (All came, Not all came), never by hand. */
export const linkedOrder = (p: Pick<Purchase, "link_id" | "seller_status">) =>
  !!p.link_id && !!p.seller_status;

/** Where one purchase is delivered (GET /v1/stock/purchases/{id}/deliver-to):
 * its own place, or the business's (own false). */
export interface PurchaseDeliverTo {
  address: string;
  phone: string;
  own: boolean;
}

/** Whether where a purchase is delivered can still be changed: until the
 * supplier has it (drafted, or sent and not yet seen by them). */
export const deliverToOpen = (p: Pick<Purchase, "status" | "seller_status">) =>
  p.status === "drafted" || (p.status === "sent" && !p.seller_status);

/** The line under "Delivered to": whose place it is, or that it is picked
 * up. */
export function deliverToSub(d: PurchaseDeliverTo): string {
  if (!d.address) return "Nowhere set: you pick it up.";
  return d.own ? "This order's own place" : "Where your orders usually go";
}

/** Whether the buyer may say what came of a linked supplier's delivery:
 * All came, or Not all came (which stays open after the day, as a
 * dispute the supplier settles). */
export const answersDelivery = (
  p: Pick<Purchase, "status" | "seller_status" | "link_id" | "short_at">,
) =>
  !!p.link_id &&
  p.seller_status === "delivered" &&
  !p.short_at &&
  p.status !== "cancelled";

/** Whether All came is still to say: not once the goods are received, by the
 * buyer's own word or their day having passed (the server refuses it then). */
export const allCameOpen = (
  p: Pick<Purchase, "status" | "seller_status" | "link_id" | "short_at">,
) => answersDelivery(p) && p.status !== "received";

/** The orders the Stock page lists: the newest, then every older one still
 * open, so none is left with no way to finish it. */
export function shownPurchases(all: Purchase[], open: Purchase[], n = 20): Purchase[] {
  const newest = all.slice(0, n);
  const seen = new Set(newest.map((p) => p.id));
  return [...newest, ...open.filter((p) => !seen.has(p.id))];
}

/** The question before an order is cancelled: a supplier who has it already
 * and is not on Taskiem is sent nothing, so the buyer tells them. */
export const cancelAsk = (
  p: Pick<Purchase, "reference" | "supplier" | "status" | "link_id">,
) =>
  `Cancel ${p.reference} to ${p.supplier}?${p.link_id || p.status === "drafted" ? "" : ` ${p.supplier} is sent nothing about it, so tell them yourself.`}`;

/** What the order's buttons may do in its status. */
export function purchaseActions(p: Purchase) {
  return {
    send: p.status === "drafted" && p.seller_status !== "proposed",
    confirm: p.status === "sent" && !p.link_id,
    receive:
      (p.status === "sent" ||
        p.status === "confirmed" ||
        p.status === "part_received") &&
      !linkedOrder(p),
    answerDelivery: allCameOpen(p),
    pay: p.status !== "drafted" && p.status !== "cancelled" && !p.pay && !p.on_bill,
    cancel:
      (p.status === "drafted" ||
        p.status === "sent" ||
        p.status === "confirmed") &&
      !(p.link_id && (p.cancel_asked_at || p.seller_status === "delivered")),
  };
}

// --- the forms ---

export interface SupplierForm {
  name: string;
  phone: string;
  items: string[];
}

/** Why a supplier will be refused, or null. */
export function supplierProblem(
  f: SupplierForm,
  adding: boolean,
): string | null {
  if (f.name.trim() === "") return "Give the supplier a name.";
  if (f.name.trim().length > 80) return "A name is up to 80 characters.";
  if (adding && !/^\+?[\d\s-]{10,16}$/.test(f.phone.trim()))
    return "Enter a mobile number, like 0803 123 4567.";
  return null;
}

/** How many came of each line, as the form holds them. */
export type ReceiveForm = Record<string, string>;

/** The lines still to come, filled with what is left of each. */
export const receiveForm = (p: Purchase): ReceiveForm =>
  Object.fromEntries(
    p.lines.map((l) => [
      l.item_id,
      String(Math.max(0, l.quantity - l.received)),
    ]),
  );

const whole = (v: string) => (/^\d+$/.test(v.trim()) ? Number(v.trim()) : NaN);

/** Why a receipt will be refused, or null. */
export function receiveProblem(f: ReceiveForm): string | null {
  const values = Object.values(f);
  if (values.some((v) => v.trim() !== "" && Number.isNaN(whole(v))))
    return "How many came is a whole number, like 20.";
  if (!values.some((v) => whole(v) > 0))
    return "Say how many came of at least one item.";
  return null;
}

/** The POST /v1/stock/purchases/{id}/receive body. */
export const receiveRequest = (f: ReceiveForm) => ({
  lines: Object.entries(f)
    .filter(([, v]) => whole(v) > 0)
    .map(([item_id, v]) => ({ item_id, quantity: whole(v) })),
});

/** Why a payment will be refused, or null. */
export function payProblem(amount: string): string | null {
  const k = feeKobo(amount);
  if (amount.trim() === "" || Number.isNaN(k) || k <= 0)
    return "Enter the amount paid, like 425000.";
  return null;
}

/** The limit as the form shows it: "" for none. */
export const limitInput = (s: StockSettings) =>
  s.purchase_limit_kobo === null ? "" : feeInput(s.purchase_limit_kobo);

/** The PUT /v1/stock/settings body; NaN in it when the limit is not an amount. */
export const limitRequest = (v: string): StockSettings => ({
  purchase_limit_kobo: v.trim() === "" ? null : feeKobo(v),
});
