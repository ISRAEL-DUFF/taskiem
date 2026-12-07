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
};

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
