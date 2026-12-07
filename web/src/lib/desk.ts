// The order desk (docs/ecommerce.md): the words for an order's answer,
// and who holds it. The server decides who sees what; this is only words.

export type DeskState = "new" | "confirmed" | "cancelled";

/** One order on the desk, without the buyer's details. */
export interface DeskOrder {
  order_id: string;
  reference: string;
  state: DeskState;
  reason?: string;
  holder_id: string | null;
  holder_name?: string;
  given_at: string | null;
  answered_at: string | null;
  created_at: string;
  /** How many times the buyer was called and not reached. */
  attempts: number;
  /** When an order put aside comes back; null when it is to call now. */
  call_at: string | null;
  call_why?: "not_reached" | "not_now" | "";
  summary: string;
  total_kobo: number;
  fulfilment?: string;
  zone?: string;
  payment: string;
  source?: string;
  status: string;
  ordered_at: string;
}

export interface DeskBuyer {
  name: string;
  phone: string;
  email?: string;
  address?: string;
  landmark?: string;
}

export interface DeskPerson {
  id: string;
  name: string;
  open: number;
  /** Clocked in now. */
  in?: boolean;
  /** The desk's people clock in and this one is out: given nothing. */
  away?: boolean;
}

/** An order form and whether its orders go to the desk. */
export interface DeskForm {
  action_id: string | null;
  front: string;
  label: string;
  on_desk: boolean;
  workflow_id: string | null;
}

export const STATE_WORDS: Record<DeskState, { label: string; tone: "warn" | "ok" | "muted" }> = {
  new: { label: "To call", tone: "warn" },
  confirmed: { label: "Confirmed", tone: "ok" },
  cancelled: { label: "Cancelled", tone: "muted" },
};

/** Why an order was cancelled, as the server names the reasons. */
export const REASON_WORDS: Record<string, string> = {
  changed_mind: "Changed their mind",
  price: "The price",
  mistake: "Ordered by mistake",
  wrong_number: "Wrong number",
  already_bought: "Bought it elsewhere already",
  fake: "Not a real order",
  // Set by the desk, not picked by a person.
  never_reached: "Never reached",
  unanswered: "Nobody answered",
};

/** The lists the desk shows, and what each asks the server for. */
export type DeskView = "call" | "back" | "confirmed" | "cancelled" | "all";
export const DESK_VIEWS: [DeskView, string, string][] = [
  ["call", "To call", "?waiting=false"],
  ["back", "To call back", "?waiting=true"],
  ["confirmed", "Confirmed", "?state=confirmed"],
  ["cancelled", "Cancelled", "?state=cancelled"],
  ["all", "All", ""],
];

/** An order put aside: why, in a line ("Not reached twice", "Wanted later"). */
export function asideWords(o: Pick<DeskOrder, "attempts" | "call_at" | "call_why">): string {
  if (o.call_at && o.call_why === "not_now") return "The buyer wants it later";
  if (o.attempts > 0) return `Not reached ${o.attempts === 1 ? "once" : o.attempts === 2 ? "twice" : `${o.attempts} times`}`;
  return "";
}

/** The days a buyer may ask for: tomorrow to ten days on, as YYYY-MM-DD. */
export function laterDays(today: Date): { min: string; max: string } {
  const day = (n: number) => {
    const d = new Date(today.getFullYear(), today.getMonth(), today.getDate() + n);
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
  };
  return { min: day(1), max: day(10) };
}

export const reasonWords = (reason: string | undefined) => (reason ? (REASON_WORDS[reason] ?? reason) : "");

/** Who holds an order, for a manager's list. */
export function holderWords(o: Pick<DeskOrder, "holder_id" | "holder_name">): string {
  if (!o.holder_id) return "Given to nobody yet";
  return `With ${o.holder_name || "someone who has left"}`;
}

/** Where the order goes and where the buyer came from, in a line. */
export function whereWords(o: Pick<DeskOrder, "fulfilment" | "zone" | "source">): string {
  const parts: string[] = [];
  if (o.fulfilment === "delivery") parts.push(o.zone ? `Delivery to ${o.zone}` : "Delivery");
  else if (o.fulfilment === "pickup") parts.push("Pickup");
  if (o.source) parts.push(`From ${o.source}`);
  return parts.join(" · ");
}

/** A number to dial: digits and a leading plus. */
export const telHref = (phone: string) => `tel:${phone.replace(/[^\d+]/g, "")}`;

/** The orders still to call first, then the rest, each newest first as sent. */
export function toCallFirst(list: DeskOrder[]): DeskOrder[] {
  return [...list.filter((o) => o.state === "new"), ...list.filter((o) => o.state !== "new")];
}
