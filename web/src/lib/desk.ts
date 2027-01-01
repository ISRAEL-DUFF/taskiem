import type { FormMore } from "./deskMore";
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
  /** A confirmed order whose delivery could not be made: failed (try again or close), retry (goes out at retry_at), closed. */
  delivery?: "failed" | "retry" | "closed" | "";
  delivery_reason?: string;
  delivery_tries: number;
  retry_at?: string;
  /** The mark an order is held with. */
  hold?: "blocked" | "again" | "not_taken" | "";
  hold_ref?: string;
  hold_count?: number;
  released?: boolean;
  summary: string;
  total_kobo: number;
  fulfilment?: string;
  zone?: string;
  payment: string;
  source?: string;
  /** The name the business gave the source word, sent by the server so a sales person sees it too. */
  source_name?: string;
  status: string;
  ordered_at: string;
  /** The buyer owes nothing more. */
  paid?: boolean;
  /** What a discount code took off; the total is after it. */
  discount_kobo?: number;
  discount_code?: string;
  /** The order's number in the tool or the file it came from. */
  outside_ref?: string;
}

export interface DeskBuyer {
  name: string;
  phone: string;
  email?: string;
  address?: string;
  landmark?: string;
  /** What they wrote on the form. */
  message?: string;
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
export interface DeskForm extends FormMore {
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
  duplicate: "The same order twice",
};

/** One entry of the blocked list: never a number. */
export interface DeskBlocked {
  id: string;
  reference?: string;
  note?: string;
  by: string;
  at: string;
}

/** Why a rider could not deliver, as the server names the reasons. */
export const FAIL_WORDS: Record<string, string> = {
  unreachable: "The buyer could not be reached",
  not_home: "Nobody was at the address",
  no_money: "The buyer had no money",
  refused: "The buyer refused the goods",
  another_day: "The buyer wants it another day",
  wrong_address: "The address was wrong",
};

/** How many failed deliveries a sales person may send out again. */
export const MAX_TRIES = 2;

/** How many calls not reached an order takes: the next one ends it. */
export const LAST_CALL = 3;

/** What Confirmed did, as a toast says it. */
export const confirmedWords = (out: { buyer_not_told?: boolean } | undefined) =>
  out?.buyer_not_told ? "Confirmed. The buyer was not told to pay: you have no way to take the payment yet. Tell them yourself how to pay." : "Confirmed. The customer is told.";

/** Who of the desk's people is given no orders because they are clocked out; "" when nobody is. */
export function awayWords(people: Pick<DeskPerson, "name" | "away">[]): string {
  const out = people.filter((p) => p.away);
  if (out.length === 0) return "";
  if (out.length === people.length) return "Everyone who works the desk is clocked out. New orders wait here until somebody clocks in, or you give them to a person.";
  return `Clocked out, so given no new orders: ${out.map((p) => p.name).join(", ")}.`;
}

/** A delivery that could not be made, in a line. */
export function deliveryWords(o: Pick<DeskOrder, "delivery" | "delivery_reason" | "delivery_tries">): string {
  if (!o.delivery) return "";
  const why = FAIL_WORDS[o.delivery_reason ?? ""] ?? "Could not deliver";
  if (o.delivery === "closed") return `Closed: ${why.charAt(0).toLowerCase()}${why.slice(1)}`;
  const times = o.delivery_tries > 1 ? ` (${o.delivery_tries} times)` : "";
  return o.delivery === "retry" ? `${why}${times}. Going out again.` : `${why}${times}`;
}

/** An order's mark, in a line; "" when it has none. */
export function holdWords(o: Pick<DeskOrder, "hold" | "hold_ref" | "hold_count" | "released">): string {
  switch (o.hold) {
    case "again":
      if (o.released) return `Much like ${o.hold_ref}. A manager said they are two orders.`;
      return `The same order again: see ${o.hold_ref}. Confirming one closes the other.`;
    case "not_taken":
      return `${o.hold_count} orders from this number were not taken before`;
    case "blocked":
      return o.released ? "This number is on your blocked list. A manager let this order through." : "Held: this number is on your blocked list";
  }
  return "";
}

/** The lists the desk shows, and what each asks the server for. */
export type DeskView = "call" | "back" | "confirmed" | "cancelled" | "failed" | "held" | "all";
export const DESK_VIEWS: [DeskView, string, string][] = [
  ["call", "To call", "?waiting=false"],
  ["back", "To call back", "?waiting=true"],
  ["confirmed", "Confirmed", "?state=confirmed"],
  ["cancelled", "Cancelled", "?state=cancelled"],
  ["failed", "Could not deliver", "?only=failed"],
  ["held", "Held", "?only=held"],
  ["all", "All", ""],
];

/** The lists a person sees: Held is a manager's. */
export const deskViews = (manages: boolean) => DESK_VIEWS.filter((v) => manages || v[0] !== "held");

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

/** The business's sources by their word: the name each was given. */
export type SourceNames = Record<string, string>;

/** The names of the business's sources (GET /v1/desk/sources), by word. */
export function sourceNames(list: { word: string; name: string }[] | undefined): SourceNames {
  const out: SourceNames = {};
  for (const s of list ?? []) if (s.name.trim()) out[s.word] = s.name.trim();
  return out;
}

/** A source as a person reads it: its name where the business gave one, else its word. */
export const sourceName = (word: string, names: SourceNames = {}) => names[word] || word;

/** Where the order goes and where the buyer came from, in a line. */
export function whereWords(o: Pick<DeskOrder, "fulfilment" | "zone" | "source" | "source_name">, names: SourceNames = {}): string {
  const parts: string[] = [];
  if (o.fulfilment === "delivery") parts.push(o.zone ? `Delivery to ${o.zone}` : "Delivery");
  else if (o.fulfilment === "pickup") parts.push("Pickup");
  if (o.source) parts.push(`From ${o.source_name || sourceName(o.source, names)}`);
  return parts.join(" · ");
}

/** The shop's own number for an order that came from another tool or a file; "" for the rest. */
export const outsideWords = (o: Pick<DeskOrder, "outside_ref">) => (o.outside_ref ? `The shop's number: ${o.outside_ref}` : "");

/** What the row's button of an order says. */
export function openWords(o: Pick<DeskOrder, "state" | "delivery" | "hold" | "released" | "call_at">): string {
  if (o.delivery === "failed") return "Open and decide";
  return o.state === "new" && !o.call_at && !(o.hold === "blocked" && !o.released) ? "Open and call" : "Open";
}

/** How an order is paid, for the call: paid already, or at the door; "" when it is paid after it is confirmed. */
export function payWords(o: Pick<DeskOrder, "paid" | "payment" | "fulfilment">): string {
  if (o.paid) return "Paid";
  if (o.payment === "on_delivery") return "Pays on delivery";
  return "";
}

/** An order's badge on the desk, and the tone its row takes: what is to be done with it now. */
export function deskBadge(o: Pick<DeskOrder, "state" | "call_at" | "delivery" | "hold" | "released">, when: (at: string) => string): { label: string; tone: "warn" | "ok" | "muted" | "danger" | "info" } {
  if (o.state === "new" && o.hold === "blocked" && !o.released) return { label: "Held", tone: "muted" };
  if (o.delivery === "failed") return { label: "Could not deliver", tone: "danger" };
  if (o.delivery === "retry") return { label: "Going out again", tone: "info" };
  if (o.state === "new" && o.call_at) return { label: `Back ${when(o.call_at)}`, tone: "muted" };
  return STATE_WORDS[o.state];
}

/** A number to dial: digits and a leading plus. */
export const telHref = (phone: string) => `tel:${phone.replace(/[^\d+]/g, "")}`;

/** The orders still to call first, then the rest, each newest first as sent. */
export function toCallFirst(list: DeskOrder[]): DeskOrder[] {
  return [...list.filter((o) => o.state === "new"), ...list.filter((o) => o.state !== "new")];
}
