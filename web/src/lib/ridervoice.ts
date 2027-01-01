// Riders by voice (docs/spec/voice.md §33, V6; drawings v6-1 and v6-2):
// a rider business's Deliveries as the rider sees them (Held, Offered,
// Done today), what was said on a delivery and who was told, Customer not
// home, and the business's side of a step said by voice. The phone has
// the same words (mobile/lib/voice/, mobile/lib/riders/).

import { lagosDay, lagosTime } from "./bookings";
import { formatPrice } from "./storefront";
import type { TradeOrder } from "./tradeorders";

/** A step said by voice, kept on the delivery: the words, when, which
 * step and who said it. On the rider's side (GET /v1/trade-orders/{id},
 * beside the order) the command it came from, who was told, and whether
 * Wrong one? may still be sent; on the business's (its order and its
 * deliveries) the line's id and where it was said, never the command: a
 * business cannot play another business's recording. */
export interface SaidLine {
  words: string;
  at: string;
  /** accept, cant, picked_up, on_my_way, arrived, not_home, delivered;
   * on the business's side also cash and short. */
  step: string;
  by?: string;
  /** The business's side: the line, and where it was said ("whatsapp"). */
  id?: string;
  channel?: string;
  /** Who was told ("" if no one): both sides. */
  told?: string;
  /** The rider's side: the command and its quiet line. */
  command_id?: string;
  line?: string;
  playable?: boolean;
  /** Wrong one? may still be sent for it (the rider's side). */
  wrong?: boolean;
  /** Wrong one? was sent. */
  wrong_at?: string;
  /** The step delivered the order (a cash line said with Delivered). */
  delivered?: boolean;
}

/** A rider's step said by voice, on its command (contract A). */
export interface VoiceDelivery {
  ref: string;
  business: string;
  area?: string;
  step: string;
  told?: string;
  /** Cash said with Delivered, recorded once the photo is sent. */
  cash_kobo?: number;
  /** Cash said to be short: the photo waits until the business records it. */
  short_kobo?: number;
  /** Wrong one? was sent. */
  wrong_at?: string;
}

/** A delivery's reference as the business has it: the rider's own order of
 * it ends in "-D", which nobody says or writes. */
export const riderRef = (ref: string) => ref.replace(/^([a-z]+-[a-z0-9]+)-d[a-z0-9]{0,2}$/i, "$1");

/** Where a recording was said, on a rider's pages: "delivery TK-Q7R8" on
 * one delivery, "deliveries" on the list. */
export const deliveryPlace = (ref: string) => `delivery ${ref}`;

/** What a rider may say, under the list (drawing 1). */
export const RIDER_HINT =
  "Say what happened: “delivered”, “I’m at the door”, “picked up TK-L4M5”, “customer not home”.";

/** A business's order list is a rider's Deliveries: every order a delivery. */
export const allDeliveries = (orders: Pick<TradeOrder, "delivery">[]) =>
  orders.length > 0 && orders.every((o) => !!o.delivery);

/** A rider holds it: accepted, picked up, or at the door. */
export const riderHeld = (o: Pick<TradeOrder, "status">) =>
  o.status === "accepted" || o.status === "dispatched" || o.status === "arrived";

/** Delivered today, in Lagos. */
export const doneToday = (
  o: Pick<TradeOrder, "status" | "delivered_at" | "updated_at">,
  now: Date = new Date(),
) =>
  o.status === "delivered" &&
  lagosDay(o.delivered_at ?? o.updated_at) === lagosDay(now);

/** A rider's deliveries in the three chips of drawing 1. */
export function riderGroups<
  T extends Pick<TradeOrder, "status" | "delivered_at" | "updated_at">,
>(orders: T[], now: Date = new Date()) {
  return {
    held: orders.filter(riderHeld),
    offered: orders.filter((o) => o.status === "received"),
    done: orders.filter((o) => doneToday(o, now)),
  };
}

/** A delivery's step in a word or two, as the rider sees it. */
export function riderStepWord(status: string): string {
  switch (status) {
    case "received":
      return "Offered";
    case "accepted":
      return "Accepted";
    case "dispatched":
      return "Picked up";
    case "arrived":
      return "At the door";
    case "delivered":
      return "Delivered";
    case "declined":
      return "Passed";
    case "cancelled":
      return "Taken back";
  }
  return status;
}

/** The four steps a delivery shows (drawing 2). */
export const RIDER_STEPS = ["Accepted", "Picked up", "At the door", "Delivered"];

/** Where a delivery is on RIDER_STEPS: -1 while offered. */
export function riderStepAt(status: string): number {
  switch (status) {
    case "accepted":
      return 0;
    case "dispatched":
      return 1;
    case "arrived":
      return 2;
    case "delivered":
      return 3;
  }
  return -1;
}

/** What a rider is told once they said the cash was short and the photo
 * still waits: never that all of it was taken. "" when it was not. */
export function shortCashWords(o: TradeOrder): string {
  const d = o.delivery;
  if (!d?.short_kobo || !d.cash_kobo) return "";
  return `You said you got ${formatPrice(d.short_kobo)} of the ${formatPrice(d.cash_kobo)} due. Nothing is recorded: ${o.buyer_name} records the cash first, then you take the photo. If you have it all now, say “collected ${formatPrice(d.cash_kobo)}”.`;
}

/** Something on the delivery was said by voice. */
export const saidByVoice = (o: { said?: SaidLine[] }) => (o.said ?? []).length > 0;

/** A row's line under its title: "to Yaba · at the door 11:40 · cash
 * ₦18,500", "to Ajah · delivered 11:44 · said by voice". */
export function riderRowSub(o: TradeOrder & { said?: SaidLine[] }): string {
  const d = o.delivery;
  const parts: string[] = [];
  if (d?.drop_area) parts.push(`to ${d.drop_area}`);
  if (o.status === "arrived" && d?.arrived_at)
    parts.push(`at the door ${lagosTime(d.arrived_at)}`);
  else if (o.status === "dispatched" && d?.picked_up_at)
    parts.push(`picked up ${lagosTime(d.picked_up_at)}`);
  else if (o.status === "delivered" && o.delivered_at)
    parts.push(`delivered ${lagosTime(o.delivered_at)}`);
  else if (o.status === "received") parts.push(`fee ${formatPrice(o.total_kobo)}`);
  if (o.status !== "delivered" && d?.cash_kobo)
    parts.push(`cash ${formatPrice(d.cash_kobo)}`);
  if (o.status === "delivered" && saidByVoice(o)) parts.push("said by voice");
  return parts.join(" · ");
}

/** Why a rider could not deliver, as they choose it: the server's reason, and its words. */
export const COULD_NOT: [string, string][] = [
  ["unreachable", "The customer could not be reached"],
  ["not_home", "Nobody was at the address"],
  ["no_money", "The customer had no money"],
  ["refused", "The customer refused the goods"],
  ["another_day", "The customer wants it another day"],
  ["wrong_address", "The address was wrong"],
];

/** What a step said by voice was, in a word or two. */
export function saidStepWords(step: string): string {
  switch (step) {
    case "accept":
      return "I'll take it";
    case "cant":
      return "can't";
    case "picked_up":
      return "picked up";
    case "on_my_way":
      return "on my way";
    case "arrived":
      return "at the door";
    case "delivered":
      return "delivered";
    case "not_home":
      return "customer not home";
    case "cash":
      return "delivered, cash received";
    case "short":
      return "cash short";
  }
  return step.replaceAll("_", " ");
}

/** What a said line's step told who, on the rider's side: "Ngozi told you
 * are there", "Ngozi told". */
function toldWords(l: SaidLine): string {
  if (!l.told) return "";
  switch (l.step) {
    case "arrived":
      return `${l.told} told you are there`;
    case "picked_up":
    case "on_my_way":
      return `${l.told} told it is on its way`;
  }
  return `${l.told} told`;
}

/** A said line's line under its words: on the rider's side "11:40 ·
 * Ngozi told you are there"; on the business's "11:20 · by voice · Ngozi
 * told". */
export function saidSub(l: SaidLine, side: "rider" | "business"): string {
  return (
    side === "rider"
      ? [lagosTime(l.at), toldWords(l), l.wrong_at ? "Wrong one? sent" : ""]
      : [
          lagosTime(l.at),
          l.channel === "whatsapp"
            ? "by voice on WhatsApp"
            : l.channel === "telegram"
              ? "by voice on Telegram"
              : "by voice",
          toldWords(l),
          l.wrong_at ? "the rider said it was the wrong one" : "",
        ]
  )
    .filter(Boolean)
    .join(" · ");
}

/** The words a said line shows: “I’m at the door”. */
export const saidQuote = (l: Pick<SaidLine, "words">) => `“${l.words}”`;

/** A business's step line with "said by voice" when the rider said it:
 * "delivered 11:44 · said by voice". */
export function stepSaid(said: SaidLine[] | undefined, step: string): boolean {
  return (said ?? []).some((l) => saidStepIs(l, step));
}

/** Whether a said line is this step: "delivered, cash received" (step
 * cash, or a line marked delivered) is Delivered said by voice. */
export function saidStepIs(l: Pick<SaidLine, "step" | "delivered">, step: string): boolean {
  if (l.step === step) return true;
  return step === "delivered" && (l.step === "cash" || l.delivered === true);
}

/** Customer not home (drawing 5): when it was said, and who was told. */
export function notHomeWords(
  o: Pick<TradeOrder, "buyer_name"> & {
    delivery?: { not_home_at?: string; customer?: { name?: string } };
  },
): { title: string; body: string } | null {
  const at = o.delivery?.not_home_at;
  if (!at) return null;
  const who = o.delivery?.customer?.name || "The customer";
  return {
    title: `Customer not home, ${lagosTime(at)}`,
    body: `${who} was sent: “Your rider is at your door and could not reach you.” ${o.buyer_name} was told.`,
  };
}

/** A voice command that is a rider's question (which one, cash): it is
 * about a delivery, or its words were read as a rider's step. */
export function riderQuestion(c: {
  state: string;
  ask?: string;
  delivery?: VoiceDelivery;
  made_kind?: string;
  choices?: unknown[];
}): boolean {
  if (c.state !== "unsorted" && c.state !== "waiting") return false;
  if ((c.choices ?? []).length === 0) return false;
  return (
    c.ask === "delivery" ||
    c.ask === "cash" ||
    (c.made_kind === "delivery_step" && !!c.delivery)
  );
}

/** A rider's delivery order with what was said on it, as GET
 * /v1/trade-orders/{id} answers: the lines sit beside the order. */
export const withSaid = <T extends object>(
  r: { order: T; said?: SaidLine[] },
): T & { said?: SaidLine[] } => ({ ...r.order, said: r.said ?? [] });

/** Typed cash ("6,500", "₦6500") as the words a cash question is answered
 * with: "6500"; "" when it is no amount. */
export function cashWords(typed: string): string {
  const n = typed.replace(/[₦,\s]/g, "");
  return /^\d+(\.\d{1,2})?$/.test(n) && Number(n) > 0 ? n : "";
}

/** A rider question is about this delivery, or about no one delivery
 * (which one?). */
export const questionFor = (
  c: { delivery?: VoiceDelivery; delivery_ref?: string },
  ref?: string,
) => {
  const of = c.delivery?.ref ?? c.delivery_ref;
  return !ref || !of || riderRef(of) === riderRef(ref);
};

/** Wrong one? asked first (V6): nothing is put back by itself; the
 * business is told and puts it right. */
export const wrongAsk = (w: { business: string; ref: string }) => ({
  title: `Tell ${w.business} ${w.ref} was wrong?`,
  body: `The customer was already told. Nothing is put back by itself: ${w.business} is told and puts it right.`,
  ok: `Tell ${w.business}`,
});
