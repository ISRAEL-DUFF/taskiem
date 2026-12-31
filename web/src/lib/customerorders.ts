import type { ItemOption } from "./fronts";
// Orders from customers' messages (docs/spec/chat-five-more-flows.md,
// phase 2): what Taskiem read from a customer's message, as a card in their
// thread, for staff to answer, change, ask about and confirm. Pure helpers,
// tested on their own.

export interface OrderChoice {
  item_id: string;
  name: string;
  price_kobo?: number;
}

export interface OrderQuestion {
  kind: "which" | "size" | "how_many";
  text: string;
  choices?: OrderChoice[];
}

export interface OrderLine {
  /** The line, for as long as the order lives. */
  id?: string;
  /** The customer's own words for it. */
  said?: string;
  /** None: nothing in the catalogue was matched (kept as written). */
  item_id?: string;
  name?: string;
  quantity?: number;
  price_kobo?: number;
  no_price?: boolean;
  /** The unit and how many the customer said, while it is asked. */
  said_unit?: string;
  said_quantity?: number;
  /** What they asked for in their own unit, once converted or asked
   *  ("2 cartons"), for staff to see where the number came from. */
  asked_for?: string;
  /** Not on sale now, or fewer left than asked. */
  out?: boolean;
  left?: number;
  ask?: OrderQuestion;
  /** A one-off line staff put on this order only: a name, a price and
   *  how many, with no item (never one of the business's products). */
  own?: boolean;
  /** The choices picked of an item that has some, by group then by number
   *  (PickItem.options); none is as the shop takes it. */
  picks?: number[][];
  /** Them as the order keeps them; price_kobo is one with them. */
  options?: { name: string; choice: string; price_kobo: number }[];
}

export type OrderPay = "transfer" | "on_delivery" | "later";

export interface OrderDraft {
  id: string;
  chat_id: string;
  message_id?: string;
  status: "open" | "asked" | "confirmed" | "dropped";
  lines: OrderLine[];
  fulfilment?: "delivery" | "pickup";
  address?: string;
  when?: string;
  note?: string;
  zone?: string;
  delivery_kobo: number;
  pay?: OrderPay;
  items_kobo: number;
  total_kobo: number;
  questions: number;
  ready: boolean;
  /** Why it cannot be confirmed yet, in a sentence. */
  waits?: string;
  version: number;
  reference?: string;
  order_status?: string;
  by_reader: boolean;
  asked_at?: string;
  created_at: string;
  updated_at: string;
  /** Things asked for that the business does not sell: told with the order. */
  not_sold?: string[];
  /** The address is in none of the delivery areas: staff set the fee. */
  fee_ask?: boolean;
  /** Asked: the whole order went to the customer to confirm; their yes
   *  confirms it. */
  to_confirm?: boolean;
  /** Asked, and changed since it was sent: to be sent again. */
  changed_since_sent?: boolean;
  /** A pickup: the shop chosen to collect it from (by staff, or by the
   *  customer as they said yes), and its name. */
  pickup_place_id?: string;
  pickup_place?: string;
}

export interface PickItem {
  id: string;
  name: string;
  price_kobo?: number;
  left?: number;
  /** Its groups of choices (a dish's size, extras): a line picks of them. */
  options?: ItemOption[];
}

export interface OrderZone {
  name: string;
  fee_kobo: number;
}

/** A shop a pickup is collected from (busy-day.md, phase 7). */
export interface DraftPickupPlace {
  id: string;
  name: string;
  address?: string;
}

export interface OrdersOfChat {
  orders: OrderDraft[];
  zones: OrderZone[];
  pay_page: boolean;
  items: PickItem[];
  /** The shops to choose from for a pickup: only with two or more. */
  pickup_places?: DraftPickupPlace[];
}

/** "Pick up from" on an order from a chat: the shops to choose from (a
 *  pickup, with two or more), the one chosen while it is one of them, and
 *  whether one is still to be chosen before it can be confirmed. */
export function draftPickup(
  d: Pick<OrderDraft, "fulfilment" | "pickup_place_id">,
  data: Pick<OrdersOfChat, "pickup_places">,
): { choices: DraftPickupPlace[]; chosen?: DraftPickupPlace; missing: boolean } {
  const all = data.pickup_places ?? [];
  const choices = d.fulfilment === "pickup" && all.length >= 2 ? all : [];
  const chosen = choices.find((p) => p.id === d.pickup_place_id);
  return { choices, chosen, missing: choices.length > 0 && !chosen };
}

/** The body of POST /v1/order-drafts/{id}/confirm: the version shown,
 *  and the shop chosen for a pickup with several. */
export function confirmBody(
  d: Pick<OrderDraft, "version" | "fulfilment" | "pickup_place_id">,
  data: Pick<OrdersOfChat, "pickup_places">,
): { version: number; pickup_place_id?: string } {
  const { chosen } = draftPickup(d, data);
  return chosen ? { version: d.version, pickup_place_id: chosen.id } : { version: d.version };
}

/** The address and fee as typed on the card, as the change that saves them;
 *  null when nothing is unsaved. A fee left empty where one is asked for
 *  (fee_ask) is no answer: "0" says it is free. */
export function unsavedDetails(
  d: Pick<OrderDraft, "address" | "delivery_kobo" | "fee_ask">,
  address: string,
  fee: string,
): { op: "details"; address: string; delivery_kobo?: number } | null {
  const kobo = Math.round(Number(fee || 0) * 100);
  const waits = d.fee_ask === true;
  if (address === (d.address ?? "") && kobo === d.delivery_kobo && !(waits && fee !== "")) return null;
  return { op: "details", address, ...(waits && fee === "" ? {} : { delivery_kobo: kobo }) };
}

/** The note as typed on the card, as the change that saves it; null when it
 *  is as saved. */
export const unsavedNote = (d: Pick<OrderDraft, "note">, note: string): { op: "details"; note: string } | null =>
  note.trim() === (d.note ?? "") ? null : { op: "details", note: note.trim() };

/** Whether the whole order can go to the customer to confirm, a first
 *  time: nothing to ask, nothing missing, not sent yet. */
export const canSendToConfirm = (d: Pick<OrderDraft, "status" | "ready" | "questions" | "lines">) =>
  d.status === "open" && d.ready && d.questions === 0 && d.lines.length > 0;

/** Asked before an order is confirmed for the customer: what they are sent. */
export const confirmAsk = (d: Pick<OrderDraft, "total_kobo">, naira: (kobo: number) => string, pay: OrderPay, name?: string) => ({
  title: `Confirm this order, ${naira(d.total_kobo)}?`,
  body: `${name || "The customer"} is told now${pay === "transfer" ? ", with the page to pay on" : ""}. Confirm it only if they have agreed to it.`,
  ok: "Confirm it",
});

/** Asked before an order is dropped. */
export const DROP_ASK = {
  title: "Drop this order?",
  body: "It is gone for good. The customer is not told.",
  ok: "Drop it",
};

/** The order being worked on (one at a time), if any. */
export const workingOn = (list: OrderDraft[] | undefined) =>
  list?.find((d) => d.status === "open" || d.status === "asked");

/** A confirmed order that did not reach the customer. Any other confirmed
 *  order is in Orders and the customer's Sales, not over the reply box. */
export const unsentOrder = (list: OrderDraft[] | undefined, id?: string) =>
  id ? list?.find((d) => d.id === id && d.status === "confirmed") : undefined;

/** Just started, with nothing on it: nothing is wrong, it needs its items. */
export const emptyOrder = (d: Pick<OrderDraft, "status" | "lines">) =>
  d.status === "open" && d.lines.length === 0;

/** What an empty order says to do, and where when there is nothing to pick. */
export const emptyWords = (items: number) =>
  items > 0
    ? "Add items to the order"
    : "You have no products yet. Add one in Products first";

/** An order sent to the customer to confirm, as its card says it: sent
 *  (their yes confirms it), or changed since it was sent (Send again); none
 *  for any other order. */
export function sentState(
  d: OrderDraft,
  name?: string,
): { kind: "sent" | "changed"; words: string } | undefined {
  if (d.status !== "asked") return undefined;
  if (d.changed_since_sent)
    return { kind: "changed", words: "Changed since you sent it" };
  if (d.to_confirm)
    return {
      kind: "sent",
      words: `Sent to ${name || "them"}. Their yes confirms it`,
    };
  return undefined;
}

/** What the customer said of when, and the order's note: theirs or the
 *  staff's, it is on the order they are sent ("Note: ..."). */
export const saidWords = (d: OrderDraft) =>
  [d.when, d.note ? `Note: ${d.note}` : ""].filter(Boolean).join(" · ");

/** The card's pill: where the order stands, in plain words. */
export function orderPill(d: OrderDraft): {
  word: string;
  tone: "lime" | "warn" | "danger" | "";
} {
  if (d.status === "asked" && d.changed_since_sent)
    return { word: "Changed", tone: "warn" };
  if (d.status === "asked") return { word: "Waiting for them", tone: "" };
  if (d.status === "dropped") return { word: "Dropped", tone: "" };
  if (d.status === "open") {
    if (emptyOrder(d)) return { word: "New", tone: "" };
    if (d.questions > 0)
      return {
        word: d.questions === 1 ? "1 question" : `${d.questions} questions`,
        tone: "warn",
      };
    return d.ready
      ? { word: "Ready to confirm", tone: "lime" }
      : { word: "Needs you", tone: "warn" };
  }
  switch (d.order_status) {
    case "awaiting_payment":
      return { word: "Waiting for payment", tone: "warn" };
    case "paid":
      return { word: "Paid", tone: "lime" };
    case "accepted":
      return { word: "Confirmed", tone: "lime" };
    case "dispatched":
    case "on_the_way":
      return { word: "On the way", tone: "lime" };
    case "arrived":
      return { word: "Arrived", tone: "lime" };
    case "completed":
      return { word: "Delivered", tone: "lime" };
    case "expired":
      return { word: "Not paid in time", tone: "danger" };
    case "cancelled":
    case "declined":
      return { word: "Cancelled", tone: "danger" };
    default:
      return { word: "Confirmed", tone: "lime" };
  }
}

/** How the customer pays, as the card's choice says it. */
export const PAY_WORDS: Record<OrderPay, string> = {
  transfer: "They pay now, by bank transfer (we send them the page)",
  on_delivery: "They pay when it arrives",
  later: "I'll arrange payment with them",
};

/** How a confirmed order is paid, where staff said so on They've already
 * agreed (the app's New order): paid in cash, or by transfer into the
 * business's account, matched when it comes. */
export const CONFIRMED_PAY_WORDS: Record<string, string> = {
  cash: "Paid in cash",
  bank_transfer: "Paying by transfer · matched when it comes in",
};

/** The ways to pay this order can offer: the page only when the business
 * has one; at the door only for a delivery. */
export function payChoices(
  d: Pick<OrderDraft, "fulfilment">,
  payPage: boolean,
): OrderPay[] {
  const out: OrderPay[] = [];
  if (payPage) out.push("transfer");
  if (d.fulfilment === "delivery") out.push("on_delivery");
  out.push("later");
  return out;
}

/** The way it is paid now: as set, else the first choice. */
export function payNow(
  d: Pick<OrderDraft, "fulfilment" | "pay">,
  payPage: boolean,
): OrderPay {
  const choices = payChoices(d, payPage);
  return d.pay && choices.includes(d.pay) ? d.pay : (choices[0] ?? "later");
}

/** What a line is, for its row: "2 × Jollof rice plate", or the
 * customer's words when nothing was matched. */
export function lineWords(l: OrderLine): string {
  if (!l.item_id && !l.own) return `“${l.said ?? ""}”`;
  const chose = (l.options ?? []).map((o) => o.choice).join(", ");
  return `${l.quantity && l.quantity > 0 ? `${l.quantity} × ` : ""}${l.name ?? ""}${chose ? ` (${chose})` : ""}`;
}

/** Units a customer writes before a thing ("3 crates of malt"). */
const UNITS = new Set(
  "bag bags carton cartons ctn ctns crate crates piece pieces pcs pc pack packs packet packets tin tins bottle bottles box boxes sachet sachets roll rolls dozen kg kilo kilos litre litres tuber tubers basket baskets paint mudu derica keg kegs tray trays plate plates wrap wraps loaf loaves bar bars cup cups gallon gallons portion portions".split(
    " ",
  ),
);
const NUMBER_WORDS = new Set(
  "a an one two three four five six seven eight nine ten eleven twelve".split(
    " ",
  ),
);

/** A new product's name from what a customer wrote: "3 crates of malt" is
 *  "Malt" (how many, the unit and "of" set aside; the server's item reader
 *  does the same). */
export function newProductName(said: string | undefined): string {
  const w = (said ?? "").trim().split(/\s+/).filter(Boolean);
  // How many is said once: a number after it is the name's ("3 crates of
  // 33 export" is "33 export").
  let counted = false;
  const setAside = (x: string) => {
    const lower = x.toLowerCase();
    if (/^\d+$/.test(x) || NUMBER_WORDS.has(lower)) {
      if (counted) return false;
      counted = true;
      return true;
    }
    return UNITS.has(lower) || lower === "of";
  };
  while (w.length > 1 && setAside(w[0] ?? "")) {
    w.shift();
  }
  const name = w.join(" ");
  return name ? name.charAt(0).toUpperCase() + name.slice(1) : "";
}

/** The most a line's price is on an order: ₦10,000,000, as the server
 *  takes it (api/order_drafts.go maxPriceKobo). */
export const MAX_PRICE_KOBO = 1_000_000_000;

/** A price as typed, in kobo, read as the server reads money: "1,500",
 *  "₦1,500.50", "1.5k" (₦1,500), "2m". A comma before one or two digits
 *  and k or m is a decimal point ("1,5k" is ₦1,500); any other comma
 *  groups thousands ("1,500"), and one that does not ("1,50") is no
 *  amount. undefined when empty; NaN when it is not an amount. */
export function priceKobo(text: string): number | undefined {
  let t = text
    .replace(/[₦\s]/g, "")
    .replace(/^(NGN|N)/i, "")
    .toLowerCase();
  if (t === "") return undefined;
  if (/^\d+,\d{1,2}[km]$/.test(t)) t = t.replace(",", ".");
  else if (t.includes(",")) {
    if (!/^\d{1,3}(,\d{3})+(\.\d+)?[km]?$/.test(t)) return NaN;
    t = t.replace(/,/g, "");
  }
  const m = /^(\d+(?:\.\d+)?)(k|m)?$/.exec(t);
  if (!m) return NaN;
  const n =
    Number(m[1]) * (m[2] === "k" ? 1_000 : m[2] === "m" ? 1_000_000 : 1);
  if (!m[2] && /\.\d{3,}$/.test(m[1] ?? "")) return NaN;
  return Math.round(n * 100);
}

/** Why a typed price cannot be used yet, or "" when it can. */
export function priceProblem(text: string): string {
  const k = priceKobo(text);
  if (k === undefined) return "";
  if (Number.isNaN(k))
    return "Type the price in naira, like 1500, 1,500 or 1.5k.";
  if (k < 1) return "A price is more than ₦0.";
  if (k > MAX_PRICE_KOBO) return "A price is at most ₦10,000,000.";
  return "";
}

/** The customer's own unit, shown under a line whose number came from it:
 *  "Asked for 2 cartons". "" when they said none. */
export function askedFor(l: OrderLine): string {
  if (l.asked_for) return `Asked for ${l.asked_for}`;
  if (l.said_unit && l.said_quantity)
    return `Asked for ${l.said_quantity} ${l.said_unit}`;
  return "";
}

/** What a line comes to, or "" when it has no item, quantity or price. */
export function lineKobo(l: OrderLine): number | undefined {
  if ((!l.item_id && !l.own) || !l.quantity || l.no_price) return undefined;
  return (l.price_kobo ?? 0) * l.quantity;
}

/** A note under a line: why it waits, or what is short. */
export function lineNote(l: OrderLine): string {
  if (!l.item_id && !l.own && !l.ask)
    return "Not in your products yet: pick the item, add it, or say you don’t sell it.";
  if (l.no_price) return "No price in your catalogue: give one.";
  if (l.out)
    return l.left !== undefined && l.left > 0
      ? `Only ${l.left} left.`
      : "Out of stock.";
  return "";
}

/** "From their message" or "Started here", for the card's kicker. */
export const orderSource = (d: OrderDraft) =>
  d.by_reader ? "Order from their message" : "Order";
