// Orders between linked businesses (business links L2;
// docs/spec/business-links.md §7): a linked buyer's purchase order as an
// order in the seller's business (GET /v1/trade-orders), and the seller's
// side of it as the buyer's purchase order shows it.

import { allCameOpen, answersDelivery, purchaseWrong, type Purchase, type PurchaseLine } from "./purchases";
import type { SaidLine } from "./ridervoice";
import { byWords, draftPays, refundLine, refundOf, orderToBePaid, waitsWords, type OrderLater, type OrderPay, type OrderWaits } from "./orderpay";

export type TradeStatus = "proposed" | "received" | "changed" | "accepted" | "awaiting_payment" | "ready" | "dispatched" | "arrived" | "delivered" | "declined" | "cancelled";

/** The order is a delivery for the linked business, by a rider that is a
 * business on Taskiem (docs/spec/chat-riders.md): where to pick up, the
 * area, what the business asks, and who it goes to while the rider holds it. */
export interface TradeDelivery {
  delivery_id: string;
  pickup?: string;
  pickup_link?: string;
  drop_area?: string;
  proof_required: boolean;
  door_payment: boolean;
  /** When the offer runs out, while it is new. */
  expires_at?: string;
  picked_up_at?: string;
  arrived_at?: string;
  customer?: { name?: string; phone?: string; address?: string; landmark?: string; pin?: string };
  /** Cash the rider collects at the door (voice V6, §33). */
  cash_kobo?: number;
  /** Cash the rider said was short of it, while the photo waits: the
   * photo cannot record the whole of it. */
  short_kobo?: number;
  /** When the rider said the customer was not home (V6): the delivery
   * stays at the door. */
  not_home_at?: string;
}

export interface TradeLine {
  item: string;
  unit?: string;
  quantity: number;
  price_kobo: number;
  /** What the seller delivered of it. */
  delivered?: number;
  /** The seller's own item it is: matched by a match the seller confirmed
   * (linked), or by the same name, to confirm (name). */
  item_id?: string;
  matched?: "linked" | "name";
  /** The price the buyer proposed; never the order's price. */
  proposed_kobo?: number;
  /** Whose price it is: the list shared with the buyer, our catalogue, or
   * ourselves (a change, an order we drafted); none is the buyer's
   * proposal, which we accept knowingly, and never by itself. */
  priced_by?: "list" | "catalogue" | "seller" | "offer";
}

export interface TradeOrder {
  /** False: the buyer trades with us without a connection (one order read
   * by itself says so). */
  connected?: boolean;
  /** The storefront order's: a linked order is on the Orders page with
   * every order, under order_reference (the buyer's reference unless
   * another order had it). */
  id: string;
  order_reference: string;
  /** Who is on it now ("I'm on it"); absent when nobody is. */
  taken?: { user_id: string; name: string; mine: boolean; since: string };
  /** The storefront order's own status (status says it as a linked order). */
  order_status: string;
  /** delivery when the buyer said where its orders go: the riders take it. */
  fulfilment?: "pickup" | "delivery";
  /** The seller's delivery area the buyer chose, and its fee: part of
   * total_kobo, on top of the lines. */
  zone?: string;
  delivery_kobo?: number;
  ready_at?: string;
  link: string;
  buyer: string;
  buyer_name: string;
  /** The buyer's purchase order reference. */
  reference: string;
  lines: TradeLine[];
  total_kobo: number;
  note?: string;
  status: TradeStatus;
  /** Our proposed lines, waiting for the buyer. */
  change?: TradeLine[];
  seller_note?: string;
  /** The buyer asks to cancel it. */
  cancel_asked_at?: string;
  /** A rider business's held delivery whose "delivered" was said by voice
   * and waits for the photo (voice V6): Take the photo is offered
   * whatever its step (picked up or at the door), with the command. */
  needs_photo?: boolean;
  needs_photo_command?: string;
  /** Not all came: the buyer's count of each line. */
  short?: number[];
  short_at?: string;
  receipt_at?: string;
  short_agreed_at?: string;
  invoice_id?: string;
  invoice_at: "accepted" | "delivered";
  /** Paid right after we accept (absent: paid later, on our terms). */
  pay?: OrderPay;
  /** Paid later: on what terms, how far it is over their limit, and what
   * goes back for what did not come. */
  later?: OrderLater;
  /** The place it is at accepts every order by itself; and why this one
   * still waits for us. */
  place_accepts?: boolean;
  waits?: OrderWaits;
  /** Its orders are accepted by themselves when they arrive priced. */
  auto_accept: boolean;
  /** We drafted it for the buyer: proposed until it confirms. */
  placed_by_seller: boolean;
  /** It takes the buyer past the credit limit we give them (L5): not
   * accepted by itself; we may still accept it. */
  over_limit_at?: string;
  /** When the buyer's offer, or our price back, lapses (a deal). */
  deal_until?: string | null;
  accepted_at?: string;
  delivered_at?: string;
  created_at: string;
  updated_at: string;
  /** A delivery for the linked business (a rider's order). */
  delivery?: TradeDelivery;
  /** The steps the rider said by voice (voice V6, §33). */
  said?: SaidLine[];
}

type Tone = "ok" | "warn" | "info" | "muted" | "danger";

/** An order's status in a word or two, with its tone, as either side says it;
 * paid: one the buyer pays for right after it is accepted, once paid. */
export function tradeStatus(s: TradeStatus, paid = false): { label: string; tone: Tone } {
  switch (s) {
    case "proposed":
      return { label: "Waiting for them", tone: "info" };
    case "received":
      return { label: "New", tone: "warn" };
    case "changed":
      return { label: "Change asked", tone: "info" };
    case "accepted":
      return paid ? { label: "Paid", tone: "ok" } : { label: "Accepted", tone: "info" };
    case "awaiting_payment":
      return { label: "Waiting for payment", tone: "warn" };
    case "ready":
      return { label: "Ready", tone: "info" };
    case "dispatched":
      return { label: "On its way", tone: "info" };
    case "arrived":
      return { label: "At the door", tone: "info" };
    case "delivered":
      return { label: "Delivered", tone: "ok" };
    case "declined":
      return { label: "Declined", tone: "muted" };
    default:
      return { label: "Cancelled", tone: "muted" };
  }
}

/** Whether the buyer's offer has lapsed (engine/links/deals.go lapsed): it is
 * answered with a price of ours, never accepted. */
export function offerLapsed(o: Pick<TradeOrder, "status"> & { deal_until?: string | null; lines?: Pick<TradeLine, "priced_by">[] }, now = Date.now()): boolean {
  return o.status === "received" && !!o.deal_until && new Date(o.deal_until).getTime() < now && !!o.lines?.some((l) => l.priced_by === "offer");
}

/** The steps the seller may take on an order in its status. */
export function sellerSteps(o: Pick<TradeOrder, "status" | "cancel_asked_at" | "short_at" | "short_agreed_at" | "deal_until"> & { lines?: TradeLine[] }) {
  const live = o.status === "accepted" || o.status === "ready" || o.status === "dispatched" || o.status === "arrived";
  const unpaid = o.status === "awaiting_payment";
  return {
    accept: o.status === "received" && !offerLapsed(o),
    change: o.status === "received" || o.status === "changed",
    decline: o.status === "received" || o.status === "changed",
    ready: o.status === "accepted",
    dispatched: o.status === "accepted" || o.status === "ready",
    delivered: live,
    cancel: live || unpaid || o.status === "proposed",
    keep: live && !!o.cancel_asked_at,
    agree: o.status === "delivered" && !!o.short_at && !o.short_agreed_at,
  };
}

/** The steps this person may take on it (api/link_orders.go
 * orderStepAllowed): everything, for those who set the prices; for those who
 * only work the orders (a cashier, a shift manager), the ones that set or
 * agree no price. An offer is theirs to accept or counter. */
export function stepsFor(o: Parameters<typeof sellerSteps>[0] & Pick<TradeOrder, "lines">, prices: boolean) {
  const all = sellerSteps(o);
  if (prices) return all;
  const offer = o.lines.some((l) => l.priced_by === "offer");
  return {
    ...all,
    accept: all.accept && (offer || o.lines.every((l) => !!l.priced_by && l.price_kobo > 0)),
    change: all.change && offer,
    cancel: false,
    keep: false,
    agree: false,
  };
}

/** What it still needs, said to someone who works the orders and does not
 * set the prices: what is theirs to do, and what an owner or admin does. */
export function handlerAsk(o: TradeOrder): string {
  const can = stepsFor(o, false);
  if (o.status === "received" && !can.accept && !offerLapsed(o)) return `${o.buyer_name} proposed a price on it, so an owner or admin accepts it. You can decline it.`;
  if (o.status === "received" && !can.change && !o.later?.not_given) return sellerAsk(o).replace("Accept it, change it, or decline it.", "Accept it, or decline it.");
  const all = sellerSteps(o);
  return sellerAsk(o) + (all.keep || all.agree ? " An owner or admin answers this." : "");
}

/** What still needs the seller, in words; empty when nothing does. */
export function sellerAsk(o: TradeOrder): string {
  if (offerLapsed(o)) return "Their offer has lapsed, so it cannot be accepted. Press Change to send them your price, or decline it.";
  // To be paid later by a business we do not let: what accepting it means.
  if (o.status === "received" && o.later?.not_given)
    return "You have not let them pay later. Accept it and they get the goods first, then pay you. Or change it, or decline it.";
  if (o.status === "received")
    // Past their limit: its own note says why it waits.
    return `${o.waits && !o.over_limit_at ? `It waits for you: ${waitsWords(o.waits, true)}. ` : ""}Accept it, change it, or decline it.`;
  // Their count first, where money for what did not come went already.
  const count = o.status === "delivered" && !!o.short_at && !o.short_agreed_at;
  const back = refundOf(o);
  if (back && !count) return `${refundLine(back, true, o.buyer_name)}.`;
  if (o.pay?.unpaid) return `${o.buyer_name} did not pay in time, so it cancelled itself. Nobody owes anything.`;
  if (o.status === "awaiting_payment")
    return `Prepare it once ${o.buyer_name} pays.${o.pay?.by ? ` They have until ${byWords(o.pay.by)}, or it cancels itself.` : ""}`;
  if (o.cancel_asked_at)
    return o.pay?.paid_at
      ? `${o.buyer_name} asks to cancel it, and has paid. Cancel it and the money goes back to them, or keep it.`
      : `${o.buyer_name} asks to cancel it. Cancel it, or keep it.`;
  if (count) return `${o.buyer_name} says not all of it came. Agree their count, or talk to them.`;
  if (o.status === "changed") return `Waiting for ${o.buyer_name} to accept your change.`;
  if (o.status === "proposed") return `You drafted it for ${o.buyer_name}: waiting for them to confirm it.`;
  return "";
}

/** The seller's side of a purchase order to a linked supplier, in words. */
export function sellerLine(p: Pick<Purchase, "supplier" | "seller_status" | "link_id" | "cancel_asked_at" | "pay" | "later" | "pay_ways" | "offer" | "deal_until"> & { status?: string; not_told?: boolean; lines?: PurchaseLine[] }): string {
  if (!p.link_id) return purchaseWrong(p);
  // Written, and not sent: how it is paid once it is.
  if (p.status === "drafted" && !p.seller_status) return draftPays(p.pay_ways);
  const back = refundOf(p);
  if (back) return `${refundLine(back, false, p.supplier)}.`;
  if (p.pay?.unpaid) return "It was not paid in time, so it cancelled itself. Nobody owes anything.";
  // Cancelled while it waited to be paid: either side may have done it.
  if (p.seller_status === "cancelled" && p.pay && !p.pay.paid_at) return "It was cancelled before it was paid. Nobody owes anything.";
  if (orderToBePaid(p)) return `${p.supplier} accepted it. Pay by ${byWords(p.pay?.by ?? "")}, or it cancels itself.`;
  switch (p.seller_status) {
    case undefined:
    case null:
      return `On its way to ${p.supplier} on Taskiem.`;
    case "proposed":
      return `${p.supplier} drafted this order for you. Confirm it, saying which of your items each line is, or cancel it.`;
    case "received":
      return p.cancel_asked_at ? "" : `${p.supplier} has it, and has not answered yet.`;
    case "changed":
      if (priceLapsed(p)) return `The price ${p.supplier} sent back has lapsed. Ask them to send it again, or cancel the order.`;
      return `${p.supplier} asks to change it.`;
    case "accepted":
    case "awaiting_payment":
      return p.cancel_asked_at ? `You asked ${p.supplier} to cancel it.` : p.pay?.paid_at ? `You paid, and ${p.supplier} is preparing it.` : `${p.supplier} accepted it.`;
    case "ready":
      return `${p.supplier} has it ready.`;
    case "dispatched":
      return `${p.supplier} sent it on its way.`;
    case "delivered":
      return `${p.supplier} delivered it.`;
    case "declined":
      return `${p.supplier} declined it.`;
    default:
      return `${p.supplier} cancelled it.`;
  }
}

/** Whether the supplier's price in answer to our offer has lapsed
 * (engine/links/orders.go AcceptChangeTx): it is asked for again. */
export function priceLapsed(p: Pick<Purchase, "seller_status" | "offer" | "deal_until">, now = Date.now()): boolean {
  return p.seller_status === "changed" && !!p.offer && !!p.deal_until && new Date(p.deal_until).getTime() < now;
}

/** What the buyer may do on a purchase order to a linked supplier. */
export function buyerSteps(p: Pick<Purchase, "status" | "seller_status" | "link_id" | "cancel_asked_at" | "short_at" | "change" | "offer" | "deal_until">) {
  const open = p.status === "sent" || p.status === "confirmed";
  const proposed = !!p.link_id && p.status === "drafted" && p.seller_status === "proposed";
  return {
    confirmProposed: proposed,
    acceptChange: !!p.link_id && open && p.seller_status === "changed" && !!p.change && !priceLapsed(p),
    cancel: proposed || (!!p.link_id && open && !p.cancel_asked_at && p.seller_status !== "delivered"),
    allCame: allCameOpen(p),
    // A dispute still, once the day passed or All came was pressed.
    answerDelivery: answersDelivery(p),
  };
}

/** The buyer's own item a supplier's line most likely is: the one of the
 * same name, case aside; "" when none is. */
export function sameName(items: { id: string; name: string }[], name: string): string {
  const k = name.trim().toLowerCase();
  return items.find((it) => it.name.trim().toLowerCase() === k)?.id ?? "";
}

/** The order's total at a set of lines. */
export const linesTotal = (lines: Pick<TradeLine, "quantity" | "price_kobo">[]) => lines.reduce((n, l) => n + l.quantity * l.price_kobo, 0);
