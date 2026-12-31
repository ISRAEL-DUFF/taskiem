// The storefront's forms and the orders they bring (Phase 5, S3;
// GET/PUT /v1/storefront/actions, GET /v1/storefront/orders): the API's
// shapes, setting a form up from its template, and how an order reads.
// Bookings (S4) are orders of kind booking, with a service and a time.

import { whenLabel } from "./bookings";
import { formatPrice } from "./storefront";

export type FormKind = "order" | "enquiry" | "callback" | "booking" | "hire" | "space" | "tickets" | "class" | "quote";
export type PaymentMode = "after_accept" | "at_order" | "none";

export interface ActionOptions {
  /** The Paystack connection payments use (default main). */
  connection?: string;
  pickup?: boolean;
  delivery?: boolean;
  delivery_note?: string;
  /** The areas an order is delivered to, each with its fee (dispatch D1). */
  zones?: DeliveryZone[];
  /** Customers choosing delivery may pay at the door (dispatch D4). */
  pay_on_delivery?: boolean;
  /** A booking's online part of the price, 1 to 100 per cent; unset is all of it. */
  deposit_percent?: number;
  /** What a customer cancelling a paid booking gets back. */
  cancel_refund?: "full" | "keep_deposit";
  /** An order form's line above its button (forms that sell §5.2); "-" for none. */
  notice?: string;
  /** More on an order form, set from the Desk (e-commerce): one extra
   * offered under its packages, whether it takes discount codes, and what
   * paying on delivery pays when ordering. */
  extra?: { item: string; price_kobo: number; label?: string };
  codes?: boolean;
  commitment_kobo?: number;
}

/** An area the business delivers to and what delivery there costs. */
export interface DeliveryZone {
  name: string;
  fee_kobo: number;
}

/** The limits the server holds delivery areas to (storefront.CleanZones). */
export const ZONE_LIMITS = { zones: 30, name: 40, feeKobo: 10_000_000 } as const;

/** One of the storefront's forms (StorefrontAction). */
export interface StorefrontAction {
  /** On saving: what stops it working as set (paid online with no way to
   * take the money yet). */
  warning?: string;
  /** The action's id and slug; builtin is one of the four found by kind,
   * the others copies made for a workflow (fronts F2). */
  id?: string;
  slug?: string;
  builtin?: boolean;
  kind: FormKind;
  enabled: boolean;
  label: string;
  payment: PaymentMode;
  options: ActionOptions;
  /** The workflow deployed in prod for this form. */
  workflow_id: string | null;
}

export interface OrderLine {
  id?: string;
  name?: string;
  quantity?: number;
  price_kobo?: number;
  line_kobo?: number;
  /** The package the line is (part of), from a form that sells: how many it is and its price. */
  package_qty?: number;
  package_kobo?: number;
  /** The choices it took (a size, extras; shopping plan P7). */
  options?: { name: string; choice: string; price_kobo?: number }[];
  /** The buyer's few words on it ("no pepper"). */
  note?: string;
  /** What the quantity counts when it is time, a space's "day" or "hour". */
  unit?: string;
}

/** A line's choices and the buyer's note, as the order shows them under
 * its name: "Large, Plantain · Note: no pepper"; "" for neither. */
export function lineExtras(l: OrderLine): string {
  const choices = (l.options ?? []).map((o) => o.choice).filter(Boolean).join(", ");
  return [choices, l.note ? `Note: ${l.note}` : ""].filter(Boolean).join(" · ");
}

export type OrderStatus =
  | "received"
  | "proposed"
  | "changed"
  | "awaiting_payment"
  | "paid"
  | "accepted"
  | "declined"
  | "expired"
  | "completed"
  | "cancelled"
  | "refund_due"
  | "no_show"
  | "price_changed"
  | "refunded"
  // Dispatch (D2, D3): a rider holds it, is on the way, at the door.
  | "dispatched"
  | "on_the_way"
  | "arrived";

/** What an order costs at the table's prices now, waiting for the customer to agree (status price_changed). */
export interface PriceChange {
  basket: OrderLine[] | null;
  total_kobo: number;
  deposit_kobo?: number;
  /** Items no longer offered, by name. */
  gone?: string[];
}

export interface Customer {
  name?: string;
  phone?: string;
  email?: string;
  address?: string;
  /** Where a delivery goes beyond the address (dispatch D2): a landmark, and a map pin's link. */
  landmark?: string;
  pin?: string;
  message?: string;
  best_time?: string;
}

/** An order, enquiry or call-back (StorefrontOrder); trade is a linked
 * business's order (business links), its customer that business. */
export interface Order {
  id: string;
  reference: string;
  /** Where it is in the business's day (busy day, phase 1): to_accept,
   * awaiting, working, working2, ready, on_the_way, done or cancelled. */
  stage?: string;
  /** The place it belongs to (phase 7), when the server says. */
  place_id?: string;
  /** Who is on it now ("I'm on it"); absent when nobody is. */
  taken?: { user_id: string; name: string; mine: boolean; since: string };
  /** The front the submission came from (fronts F3). */
  front_id?: string;
  kind: FormKind | "trade" | "app" | "chat";
  /** Made by a person in the Taskiem app (an app order, a booking made
   * there, or an order confirmed in their app conversation): "Write to
   * them in the app" answers for it. */
  in_app?: boolean;
  status: OrderStatus;
  customer: Customer;
  basket: OrderLine[] | null;
  total_kobo: number;
  /** What is paid towards it so far, and what was added to its total (a late fee). */
  paid_kobo?: number;
  extra_kobo?: number;
  fulfilment?: string;
  /** The delivery area the customer chose, and its fee (part of the total). */
  zone?: string;
  delivery_kobo?: number;
  /** on_delivery: the customer pays at the door (dispatch D4). */
  payment: PaymentMode | "on_delivery";
  payment_url?: string;
  paid_at?: string | null;
  /** How it was paid: card (its Paystack page), transfer (the account number given for it), other (money matched to it). */
  paid_by?: "card" | "transfer" | "cash" | "other";
  /** Where the payment of a linked business's order to be paid now stands
   * (business links); absent on any other order. */
  trade_pay?: "to_pay" | "paid" | "refund_due" | "refund_short" | "refund_by_hand" | "refunded";
  run_id?: string | null;
  note?: string;
  decided_by?: string;
  decided_at?: string | null;
  expires_at?: string | null;
  created_at: string;
  /** A booking's service and time. */
  service_id?: string;
  service_name?: string;
  starts_at?: string;
  ends_at?: string;
  version?: number;
  /** What a booking pays online when that is a deposit. */
  deposit_kobo?: number;
  /** What is owed back to the customer, while the status is refund_due:
   * what they paid, less what was given back already. */
  refund_due_kobo?: number;
  price_change?: PriceChange | null;
}

export const FORM_KINDS: FormKind[] = [
  "order",
  "enquiry",
  "callback",
  "booking",
];

/** The limits the server holds a form's text to (engine/storefront SaveAction). */
export const ACTION_LIMITS = { label: 40, delivery_note: 120 } as const;

/** What each form is, and the default workflow its Set up button adds. */
export const FORM_INFO: Record<
  FormKind,
  { title: string; help: string; template: string; workflow: string }
> = {
  order: {
    title: "Orders",
    help: "Customers order from your catalogue.",
    template: "storefront-order",
    workflow: "Storefront orders",
  },
  enquiry: {
    title: "Questions",
    help: "Customers send you a question.",
    template: "storefront-enquiry",
    workflow: "Storefront questions",
  },
  callback: {
    title: "Call-backs",
    help: "Customers ask you to call them back.",
    template: "storefront-callback",
    workflow: "Storefront call-backs",
  },
  booking: {
    title: "Bookings",
    help: "Customers book a time for one of your services.",
    template: "storefront-booking",
    workflow: "Storefront bookings",
  },
  hire: {
    title: "Hire",
    help: "Customers hire items for days, pay a deposit and bring them back.",
    template: "storefront-hire",
    workflow: "Storefront hire",
  },
  space: {
    title: "Space bookings",
    help: "Customers book a hall or room by the day or the hour, with a deposit.",
    template: "storefront-space",
    workflow: "Storefront space bookings",
  },
  tickets: {
    title: "Tickets",
    help: "Customers buy tickets for an event, paid when bought, one code per seat.",
    template: "storefront-tickets",
    workflow: "Storefront tickets",
  },
  class: {
    title: "Enrolment",
    help: "Learners take a place in a class, paid in full or by instalment.",
    template: "storefront-classes",
    workflow: "Storefront classes",
  },
  quote: {
    title: "Quotes",
    help: "Customers ask for a price; you send one, they accept and pay a deposit.",
    template: "storefront-quote",
    workflow: "Storefront quotes",
  },
};

export const PAYMENT_CHOICES: {
  value: PaymentMode;
  label: string;
  help: string;
}[] = [
  {
    value: "after_accept",
    label: "Customer pays after you accept (recommended)",
    help: "Nobody pays for an order you cannot fill.",
  },
  {
    value: "at_order",
    label: "Customer pays when ordering",
    help: "A declined paid order needs a refund in Paystack.",
  },
  {
    value: "none",
    label: "No online payment",
    help: "Take payment yourself, in cash or by transfer.",
  },
];

/** A booking's payment choices: the same modes, said for appointments. */
export const BOOKING_PAYMENT_CHOICES: {
  value: PaymentMode;
  label: string;
  help: string;
}[] = [
  {
    value: "at_order",
    label: "Pay when booking",
    help: "The time is held until they pay. A booking you decline needs a refund in Paystack.",
  },
  {
    value: "after_accept",
    label: "Pay after I confirm",
    help: "Nobody pays for a time you cannot take.",
  },
  {
    value: "none",
    label: "Pay at the appointment",
    help: "Take payment yourself, in cash or by transfer.",
  },
];

/** What Set up adds for a form, said before it is pressed. */
export function setupLine(kind: FormKind): string {
  const ask = "Adds a workflow that asks you in WhatsApp or Telegram to ";
  switch (kind) {
    case "order":
      return `${ask}accept each order and texts the customer.`;
    case "booking":
      return `${ask}confirm each booking, texts and reminds the customer, and asks you afterwards whether they came.`;
    case "hire":
      return `${ask}accept each hire, texts the customer, and asks you when the things are back.`;
    case "space":
      return `${ask}accept each booking of your space, and texts and reminds the customer.`;
    case "quote":
      return "Adds a workflow that tells you in WhatsApp or Telegram when a customer asks for a price, and sends them the price you give.";
    case "tickets":
      return "Adds a workflow that sends each customer their ticket codes once they have paid.";
    case "class":
      return "Adds a workflow that takes each learner's place once they have paid, and offers a free place to the waiting list when you say so.";
    case "callback":
      return "Adds a workflow that tells you in WhatsApp or Telegram when a customer asks you to call.";
    default:
      return "Adds a workflow that sends you each question in WhatsApp or Telegram.";
  }
}

/** The payment choices for a form. */
export const paymentChoices = (kind: FormKind) =>
  kind === "booking" ? BOOKING_PAYMENT_CHOICES : PAYMENT_CHOICES;

/** The POST /v1/templates/{id}/instantiate call that sets a form up: its
 * default template, named for the form. approver_role is left to the
 * template's default (the owner). */
export function setupRequest(kind: FormKind): {
  path: string;
  body: { params: Record<string, unknown>; name: string };
} {
  const info = FORM_INFO[kind];
  return {
    path: `/v1/templates/${encodeURIComponent(info.template)}/instantiate`,
    body: { params: {}, name: info.workflow },
  };
}

/** A form's settings as the editor holds them. */
export interface ActionForm {
  enabled: boolean;
  label: string;
  payment: PaymentMode;
  connection: string;
  pickup: boolean;
  delivery: boolean;
  deliveryNote: string;
  /** Customers choosing delivery may pay at the door. */
  payOnDelivery: boolean;
  /** The delivery areas as typed: a name and a fee in naira. */
  zones: { name: string; fee: string }[];
  /** A booking's or an order's deposit in per cent; blank is the full price. */
  deposit: string;
  /** Whether a customer cancelling a paid booking keeps their deposit back. */
  keepDeposit: boolean;
  /** An order form's line above its button, as typed ("-" for none). */
  notice: string;
  /** What the Desk set on the form, kept as it is when the form is saved here. */
  more: Pick<ActionOptions, "extra" | "codes" | "commitment_kobo">;
  /** The options this editor does not change (a hire's deposit and late
   * fee), sent back as they came. */
  kept: Record<string, unknown>;
}

export function actionForm(a: StorefrontAction): ActionForm {
  return {
    enabled: a.enabled,
    label: a.label,
    payment: a.payment,
    connection: a.options.connection ?? "",
    pickup: !!a.options.pickup,
    delivery: !!a.options.delivery,
    deliveryNote: a.options.delivery_note ?? "",
    payOnDelivery: !!a.options.pay_on_delivery,
    zones: (a.options.zones ?? []).map((z) => ({
      name: z.name,
      fee: feeInput(z.fee_kobo),
    })),
    deposit: a.options.deposit_percent ? String(a.options.deposit_percent) : "",
    keepDeposit: a.options.cancel_refund === "keep_deposit",
    notice: a.options.notice ?? "",
    more: { extra: a.options.extra, codes: a.options.codes, commitment_kobo: a.options.commitment_kobo },
    kept: { ...(a.options as Record<string, unknown>) },
  };
}

export interface ActionRequest {
  enabled: boolean;
  label: string;
  payment: PaymentMode;
  options: ActionOptions;
}

/** Whether an order can be cancelled from its page: one taken, or a ticket
 * or class place, which is the customer's at once and never waits to be
 * accepted. A booking and a linked business's order have their own. */
export function canCancel(o: { kind: string; status: string }) {
  if (o.kind === "trade" || o.kind === "booking") return false;
  if (o.status === "received") return o.kind === "tickets" || o.kind === "class";
  return ["accepted", "awaiting_payment", "paid", "price_changed"].includes(o.status);
}

/** The forms with no choice of how they are paid: always online, tickets
 * and classes as they are taken, the others once accepted. */
export const paidOnline = (kind: FormKind) => kind === "hire" || kind === "space" || kind === "tickets" || kind === "class" || kind === "quote";

/** The PUT /v1/storefront/actions/{kind} body: the whole form, as the
 * server replaces it. Only an order and a booking have payment and options. */
export function actionRequest(kind: FormKind, f: ActionForm): ActionRequest {
  if (kind === "booking") {
    const options: ActionOptions = {};
    if (f.payment !== "none") {
      const connection = f.connection.trim();
      if (connection) options.connection = connection;
      const deposit = Number(f.deposit.trim());
      if (
        f.deposit.trim() &&
        Number.isInteger(deposit) &&
        deposit >= 1 &&
        deposit <= 100
      )
        options.deposit_percent = deposit;
      if (f.keepDeposit) options.cancel_refund = "keep_deposit";
    }
    return {
      enabled: f.enabled,
      label: f.label.trim(),
      payment: f.payment,
      options,
    };
  }
  if (kind === "hire") {
    // A hire's pickup or delivery, its note and areas (shopping plan F6);
    // its deposit and late fee are kept as they were.
    const rest: Record<string, unknown> = { ...f.kept };
    for (const k of ["pickup", "delivery", "delivery_note", "zones"]) Reflect.deleteProperty(rest, k);
    const options: ActionOptions = { ...rest } as ActionOptions;
    if (f.connection.trim()) options.connection = f.connection.trim();
    if (f.pickup) options.pickup = true;
    if (f.delivery) options.delivery = true;
    const note = f.deliveryNote.trim();
    if (f.delivery && note) options.delivery_note = note;
    const zones = zoneList(f.zones);
    if (f.delivery && zones.length > 0) options.zones = zones;
    return { enabled: f.enabled, label: f.label.trim(), payment: "after_accept", options };
  }
  // A space, tickets, a class or a quote: this editor changes its name,
  // whether it is on and where its money goes, nothing else, so its other
  // options (a deposit, instalments) go back as they came, never emptied.
  if (kind === "space" || kind === "tickets" || kind === "class" || kind === "quote")
    return {
      enabled: f.enabled,
      label: f.label.trim(),
      payment: f.payment,
      options: { ...f.kept, ...(f.connection.trim() ? { connection: f.connection.trim() } : {}) } as ActionOptions,
    };
  if (kind !== "order")
    return {
      enabled: f.enabled,
      label: f.label.trim(),
      payment: "none",
      options: {},
    };
  const options: ActionOptions = {};
  const connection = f.connection.trim();
  if (connection) options.connection = connection;
  if (f.pickup) options.pickup = true;
  if (f.delivery) options.delivery = true;
  const note = f.deliveryNote.trim();
  if (f.delivery && note) options.delivery_note = note;
  const zones = zoneList(f.zones);
  if (f.delivery && zones.length > 0) options.zones = zones;
  if (f.delivery && f.payOnDelivery) options.pay_on_delivery = true;
  if (f.notice.trim()) options.notice = f.notice.trim();
  const deposit = Number(f.deposit.trim());
  if (
    f.payment !== "none" &&
    f.deposit.trim() &&
    Number.isInteger(deposit) &&
    deposit >= 1 &&
    deposit <= 99
  )
    options.deposit_percent = deposit;
  // What the Desk set stays: this form does not edit it. A commitment is
  // for buyers who may pay at the door.
  if (f.more.extra) options.extra = f.more.extra;
  if (f.more.codes) options.codes = true;
  if (f.more.commitment_kobo && options.pay_on_delivery) options.commitment_kobo = f.more.commitment_kobo;
  return {
    enabled: f.enabled,
    label: f.label.trim(),
    payment: f.payment,
    options,
  };
}

/** Why a form's settings will be refused, or null. */
export function actionProblem(kind: FormKind, f: ActionForm): string | null {
  if (f.label.trim().length > ACTION_LIMITS.label)
    return `The button's label is at most ${ACTION_LIMITS.label} characters.`;
  const gets = kind === "order" || kind === "hire";
  if (gets && f.deliveryNote.trim().length > ACTION_LIMITS.delivery_note)
    return `The delivery note is at most ${ACTION_LIMITS.delivery_note} characters.`;
  if (gets && f.enabled && !f.pickup && !f.delivery)
    return "Choose pickup, delivery or both.";
  if (gets && f.delivery) {
    const z = zoneProblem(f.zones);
    if (z) return z;
  }
  if (
    (kind === "booking" || kind === "order") &&
    f.payment !== "none" &&
    f.deposit.trim() &&
    !/^(100|[1-9][0-9]?)$/.test(f.deposit.trim())
  )
    return "The deposit is 1 to 100 per cent, or leave it empty for the full price.";
  return null;
}

/** Kobo as a fee box shows it: 150000 is "1500", 150050 is "1500.50". */
export function feeInput(kobo: number): string {
  const whole = Math.floor(kobo / 100);
  const frac = kobo % 100;
  return frac ? `${whole}.${String(frac).padStart(2, "0")}` : String(whole);
}

/** A typed fee ("1,500", "₦1500.50", "" for free) in kobo; NaN when not one. */
export function feeKobo(text: string): number {
  const t = text.replace(/[₦,\s]/g, "");
  if (t === "") return 0;
  if (!/^\d+(\.\d{1,2})?$/.test(t)) return NaN;
  return Math.round(Number(t) * 100);
}

/** The areas typed, as the server takes them: named rows only. */
export function zoneList(rows: { name: string; fee: string }[]): DeliveryZone[] {
  return rows
    .map((r) => ({ name: r.name.trim().replace(/\s+/g, " "), fee_kobo: feeKobo(r.fee) }))
    .filter((z) => z.name !== "");
}

/** Why the delivery areas will be refused, or null. */
export function zoneProblem(rows: { name: string; fee: string }[]): string | null {
  const zones = zoneList(rows);
  if (zones.length > ZONE_LIMITS.zones) return `Up to ${ZONE_LIMITS.zones} delivery areas.`;
  const seen = new Set<string>();
  for (const z of zones) {
    if (z.name.length > ZONE_LIMITS.name || z.name.includes(","))
      return `An area's name is up to ${ZONE_LIMITS.name} characters, with no commas.`;
    if (seen.has(z.name.toLowerCase())) return `${z.name} is listed twice.`;
    seen.add(z.name.toLowerCase());
    if (Number.isNaN(z.fee_kobo) || z.fee_kobo > ZONE_LIMITS.feeKobo)
      return `The fee for ${z.name} is an amount from ₦0 to ₦100,000.`;
  }
  return null;
}

/** An area as the customer sees it: "Yaba, ₦2,000 delivery" or "free delivery". */
export const zoneLine = (z: DeliveryZone) =>
  `${z.name}, ${z.fee_kobo > 0 ? `${formatPrice(z.fee_kobo)} delivery` : "free delivery"}`;

/** A form's public address on the published page: a built-in form's by
 * its kind, another action's by its slug. */
export const formURL = (previewURL: string, ref: string) =>
  `${previewURL.replace(/\/+$/, "")}/a/${ref}`;

// --- orders ---

export type Tone = "ok" | "info" | "warn" | "danger" | "muted";

export const ORDER_STATUS: Record<OrderStatus, { label: string; tone: Tone }> =
  {
    received: { label: "New", tone: "warn" },
    awaiting_payment: { label: "Waiting for payment", tone: "warn" },
    paid: { label: "Paid", tone: "info" },
    accepted: { label: "Accepted", tone: "info" },
    declined: { label: "Declined", tone: "muted" },
    expired: { label: "Expired", tone: "muted" },
    completed: { label: "Completed", tone: "ok" },
    cancelled: { label: "Cancelled", tone: "muted" },
    refund_due: { label: "Refund due", tone: "danger" },
    no_show: { label: "No-show", tone: "muted" },
    price_changed: {
      label: "Waiting for the customer to confirm new prices",
      tone: "warn",
    },
    refunded: { label: "Refunded", tone: "muted" },
    dispatched: { label: "With a rider", tone: "info" },
    on_the_way: { label: "On the way", tone: "info" },
    arrived: { label: "At the door", tone: "info" },
    proposed: { label: "Waiting for the business to confirm", tone: "info" },
    changed: { label: "Waiting for the business to accept your change", tone: "info" },
  };

/** A status as the list shows it, with the badge's colour. */
export function orderStatus(s: string): { label: string; tone: Tone } {
  return (
    ORDER_STATUS[s as OrderStatus] ?? {
      label: s.replaceAll("_", " "),
      tone: "muted",
    }
  );
}

/** The list's filter, as the page's ?status= holds it. */
export const ORDER_FILTERS: { value: string; label: string }[] = [
  { value: "open", label: "Open" },
  { value: "all", label: "All" },
  { value: "completed", label: "Completed" },
  { value: "declined", label: "Declined" },
  { value: "expired", label: "Expired" },
  { value: "refund_due", label: "Refund due" },
  { value: "price_changed", label: "New prices to confirm" },
  { value: "cancelled", label: "Cancelled" },
  { value: "no_show", label: "No-show" },
  { value: "refunded", label: "Refunded" },
];

/** The GET /v1/storefront/orders call for a filter: "all" asks with no status. */
/** Shown at first, and with Show more: the most the server lists. */
export const ORDERS_FIRST = 50;
export const ORDERS_MOST = 200;

export function ordersPath(filter: string, front = "", limit = ORDERS_FIRST): string {
  const status = filter === "all" ? "" : filter || "open";
  const q = new URLSearchParams();
  if (status) q.set("status", status);
  // One front's submissions (fronts F3).
  if (front) q.set("front", front);
  if (limit !== ORDERS_FIRST) q.set("limit", String(limit));
  const qs = q.toString();
  return qs ? `/v1/storefront/orders?${qs}` : "/v1/storefront/orders";
}

export const KIND_LABEL: Record<Order["kind"], string> = {
  order: "Order",
  enquiry: "Question",
  callback: "Call-back",
  booking: "Booking",
  trade: "From a linked business",
  app: "Order in the app",
  chat: "Order from a chat",
  hire: "Hire",
  space: "Space booking",
  tickets: "Tickets",
  class: "Enrolment",
  quote: "Quote",
};

/** How long ago, in words: "just now", "5 min ago", "2 hours ago", "yesterday", "3 days ago", then the date. */
export function relativeAge(iso: string, now: number = Date.now()): string {
  const t = new Date(iso).getTime();
  if (!Number.isFinite(t)) return "";
  const s = Math.max(0, Math.round((now - t) / 1000));
  if (s < 60) return "just now";
  const m = Math.floor(s / 60);
  if (m < 60) return `${m} min ago`;
  const h = Math.floor(m / 60);
  if (h < 24) return h === 1 ? "1 hour ago" : `${h} hours ago`;
  const d = Math.floor(h / 24);
  if (d === 1) return "yesterday";
  if (d < 7) return `${d} days ago`;
  return new Date(t).toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}

/** How long until, in words: "in 5 min", "in 3 hours", or "now" once past. */
export function timeLeft(iso: string, now: number = Date.now()): string {
  const t = new Date(iso).getTime();
  if (!Number.isFinite(t)) return "";
  const m = Math.floor((t - now) / 60000);
  if (m <= 0) return "now";
  if (m < 60) return `in ${m} min`;
  const h = Math.floor(m / 60);
  return h === 1 ? "in 1 hour" : `in ${h} hours`;
}

/** What was ordered: "2 × Jollof rice, 1 × Chapman". */
export function itemsSummary(basket: OrderLine[] | null | undefined): string {
  return (basket ?? [])
    .filter((l) => l.name)
    .map((l) => `${l.quantity ?? 1} × ${l.name}${lineExtras(l) ? ` (${lineExtras(l)})` : ""}`)
    .join(", ");
}

/** The days a hire is for; 0 for any other order. Its lines count each
 * thing once a day. */
export function hireDays(o: Pick<Order, "kind"> & Partial<Pick<Order, "starts_at" | "ends_at">>): number {
  if (o.kind !== "hire" || !o.starts_at || !o.ends_at) return 0;
  return Math.max(1, Math.round((Date.parse(o.ends_at) - Date.parse(o.starts_at)) / 86_400_000));
}

/** "2 days". */
export const daysWords = (n: number) => (n === 1 ? "1 day" : `${n} days`);

/** An order's line as it is read: "2 × Jollof rice"; a hire's things as
 * many as are held at once ("20 × Plastic chair", not 40 over 2 days); a
 * space by how long ("Hall, 2 days"). */
export function lineWords(o: Pick<Order, "kind"> & Partial<Pick<Order, "starts_at" | "ends_at">>, l: OrderLine): string {
  const n = l.quantity ?? 1;
  if (o.kind === "space") return `${l.name}, ${l.unit === "day" ? daysWords(n) : n === 1 ? "1 hour" : `${n} hours`}`;
  return `${Math.max(1, Math.floor(n / (hireDays(o) || 1)))} × ${l.name}`;
}

/** What an order is for, as the list shows it: the basket, or a booking's service and time ("Haircut · Sat 24 Oct, 10:30"). */
export function orderWhat(
  o: Pick<Order, "kind" | "basket" | "service_name" | "starts_at"> & Partial<Pick<Order, "ends_at">>,
): string {
  if (o.kind === "booking")
    return [o.service_name, o.starts_at ? whenLabel(o.starts_at) : ""]
      .filter(Boolean)
      .join(" · ");
  const lines = (o.basket ?? []).filter((l) => l.name);
  if (o.kind === "hire" && hireDays(o) && lines.length) return `${lines.map((l) => lineWords(o, l)).join(", ")}, ${daysWords(hireDays(o))}`;
  if (o.kind === "space" && lines.length) return lines.map((l) => lineWords(o, l)).join(", ");
  return itemsSummary(o.basket);
}

/** An order for things, wherever the customer made it: the business's page
 * ("order"), a person's own Taskiem ("app") or a message ("chat"). A linked
 * business's ("trade") is asked for by name. */
export const isShopOrder = (kind: Order["kind"]) => kind === "order" || kind === "app" || kind === "chat";

/** Whether an order of this kind can go out with a rider (dispatch.ReadyReason's kinds). */
export const ridersCarry = (kind: Order["kind"]) => isShopOrder(kind) || kind === "trade";

/** An order's total as the list shows it: a booking without a price is paid on the day. */
export function orderTotal(o: Pick<Order, "kind" | "total_kobo">): string {
  if (o.kind === "booking")
    return o.total_kobo > 0 ? formatPrice(o.total_kobo) : "Price on the day";
  // A linked business's order has its total too; a question has none.
  return isShopOrder(o.kind) || (o.kind === "trade" && o.total_kobo > 0) ? formatPrice(o.total_kobo) : "—";
}

/** The line a price_changed order carries: the new total, and what is no longer offered. */
export function priceChangeLine(pc: PriceChange | null | undefined): string {
  if (!pc) return "";
  const gone = pc.gone?.length
    ? ` No longer offered: ${pc.gone.join(", ")}.`
    : "";
  return `New total ${formatPrice(pc.total_kobo)}.${gone}`;
}

/** How the customer pays, and whether they have. */
export function paymentSummary(
  o: Pick<Order, "payment" | "paid_at" | "kind"> &
    Partial<Pick<Order, "deposit_kobo" | "paid_by" | "trade_pay" | "paid_kobo" | "total_kobo" | "extra_kobo">>,
): string {
  if (o.trade_pay)
    return o.trade_pay === "to_pay" ? "Pays before you prepare it · not paid" : o.trade_pay === "refunded" ? "Paid, and refunded" : "Pays before you prepare it · paid";
  if (o.kind === "booking") {
    if (o.payment === "none") return o.paid_at ? "Pays at the appointment · paid" : "Pays at the appointment";
    const when =
      o.payment === "at_order" ? "Pays when booking" : "Pays after you confirm";
    const deposit = o.deposit_kobo
      ? ` · deposit ${formatPrice(o.deposit_kobo)}`
      : "";
    return `${when}${deposit} · ${o.paid_at ? partPaid(o) || "paid" : "not paid"}`;
  }
  if (isShopOrder(o.kind) && o.payment === "on_delivery") return `Pays at the door · ${o.paid_at ? "paid" : partPaid(o) || "not paid"}`;
  if (!isShopOrder(o.kind) || o.payment === "none") {
    // A linked business's order pays on the terms between the two.
    if (!o.paid_at || partPaid(o)) return partPaid(o) || (o.kind === "trade" ? "Not paid yet" : "No online payment");
    return o.paid_by === "cash" ? "Paid in cash" : "Paid";
  }
  const when =
    o.payment === "at_order" ? "Pays when ordering" : "Pays after you accept";
  // A deposit paid is not the whole of it: what is left is said.
  return `${when} · ${partPaid(o) || (o.paid_at ? "paid" : "not paid")}`;
}

/** An order paid in part: "₦5,000 paid, ₦2,500 still to pay"; "" when
 * nothing is paid yet, or all of it is. */
export function partPaid(o: Partial<Pick<Order, "paid_kobo" | "total_kobo" | "extra_kobo">>): string {
  const paid = o.paid_kobo ?? 0;
  const left = (o.total_kobo ?? 0) + (o.extra_kobo ?? 0) - paid;
  return paid > 0 && left > 0 ? `${formatPrice(paid)} paid, ${formatPrice(left)} still to pay` : "";
}

/** What is owed back on an order whose refund is due. */
export const refundDue = (o: Pick<Order, "refund_due_kobo" | "deposit_kobo" | "total_kobo">) => o.refund_due_kobo ?? o.deposit_kobo ?? o.total_kobo;

/** An order whose refund waits for someone here: a linked business's goes
 * back from the wallet by itself, so only one short of money or sent by
 * hand does. */
export const refundWaits = (o: Pick<Order, "status" | "trade_pay">): boolean =>
  o.status === "refund_due" && (!o.trade_pay || o.trade_pay === "refund_short" || o.trade_pay === "refund_by_hand");

/** An order that waits for the owner: to answer, or its refund. */
export const waitsForOwner = (o: Pick<Order, "status" | "trade_pay">): boolean =>
  o.status === "received" || o.status === "price_changed" || refundWaits(o);

/** The refund line of a linked business's order it paid for: never through
 * Paystack, and never marked here (its own page does). */
export function tradeRefundLine(kobo: number, pay: Order["trade_pay"]): string {
  const m = formatPrice(kobo);
  if (pay === "refund_short") return `${m} goes back to them by itself once your wallet has enough.`;
  if (pay === "refund_by_hand") return `Send ${m} back to them yourself, then mark it sent on the order's own page.`;
  return `${m} is on its way back to them from your wallet.`;
}

/** The line a refund_due order carries. */
export const refundLine = (totalKobo: number, paidBy?: Order["paid_by"]) =>
  paidBy === "cash"
    ? `${formatPrice(totalKobo)} is due back to the customer. They paid in cash, so give it back or send it to their bank, then mark it refunded.`
    : paidBy === "other"
    ? `${formatPrice(totalKobo)} is due back to the customer. They did not pay by card here, so send it back yourself, then mark it refunded.`
    : paidBy === "transfer"
    ? `${formatPrice(totalKobo)} is due back to the customer. They paid by bank transfer, so send it back from your bank, then mark it refunded.`
    : `${formatPrice(totalKobo)} is due back to the customer. Refund it here through Paystack, or refund it yourself in Paystack.`;

/** Whether a value is the server's masked form ("A•••", "•••4567"). */
export const isMasked = (v: string | undefined) => !!v && v.includes("•••");

/** Who the customer is, as the list shows them: masked name and phone. */
export function customerLine(c: Customer): string {
  return [c.name, c.phone].filter(Boolean).join(" · ") || "—";
}

/** A phone's https://wa.me/ link: international digits, a Nigerian 0803… as 234803…; none for a masked number. */
export function whatsappLink(phone: string | undefined): string | null {
  if (!phone || isMasked(phone)) return null;
  let d = phone.replace(/\D/g, "");
  if (d.length === 11 && d.startsWith("0")) d = "234" + d.slice(1);
  return d.length >= 8 ? `https://wa.me/${d}` : null;
}

/** A phone's tel: link; none for a masked number. */
export function telLink(phone: string | undefined): string | null {
  if (!phone || isMasked(phone)) return null;
  const t = phone.replace(/[^\d+]/g, "");
  return t ? `tel:${t}` : null;
}

/** A connection a storefront form can take payments with (N3): a Paystack
 * one takes card payments and bank transfers, and is named by its name; any
 * other that opens account numbers for one payment takes bank transfers
 * only, and is named connector/name. */
export interface FormRail {
  value: string;
  label: string;
  card: boolean;
}

export function formRails(
  names: {
    connector: string;
    name: string;
    environment: string;
    status: string;
  }[],
  connectors: { id: string; name: string; capabilities?: string[] }[],
): FormRail[] {
  const out: FormRail[] = [];
  for (const n of names) {
    if (n.environment !== "prod") continue;
    const c = connectors.find((k) => k.id === n.connector);
    const card = n.connector === "paystack";
    if (!card && !(c?.capabilities ?? []).includes("collect_transfer"))
      continue;
    // The business's own wallet, by the name it knows.
    if (n.connector === "iswallet" && n.name === "taskiem") {
      out.push({ value: `${n.connector}/${n.name}`, label: `Your Taskiem wallet (bank transfer${n.status === "active" ? "" : `, ${n.status}`})`, card });
      continue;
    }
    const service = c?.name ?? n.connector;
    const how = card ? "card or bank transfer" : "bank transfer";
    const state = n.status === "active" ? "" : `, ${n.status}`;
    out.push({
      value: card ? n.name : `${n.connector}/${n.name}`,
      label: `${n.name} (${service}: ${how}${state})`,
      card,
    });
  }
  return out.sort(
    (a, b) => Number(b.card) - Number(a.card) || a.label.localeCompare(b.label),
  );
}

/** How customers pay on a form whose connection is not Paystack's. */
export const TRANSFER_ONLY_LINE =
  "Customers pay by bank transfer, into an account number shown on their order's page. Card payments need a Paystack connection.";

/** What the storefront's Paystack connection means for customers' payments. */
export function paystackLine(
  c: { status: string; mode?: string | null } | undefined,
): string {
  if (!c) return "Connect Paystack so customers can pay.";
  if (c.status !== "active")
    return `Your Paystack connection is ${c.status}: connect it again, or customers cannot pay.`;
  if (c.mode === "test")
    return "This is a test key: payments are practice, not real money. Connect your live key before customers pay.";
  if (c.mode === "live")
    return "Live: customers pay real money into this Paystack account.";
  return "Customers pay into this Paystack account.";
}

/** Who decided an order, after its time: a rider's own Delivered is said as
 * the rider's, and an id is never shown to a person. */
export function deciderWords(by: string): string {
  if (by.startsWith("rider:")) return " by the rider";
  return /[0-9a-f]{8}-[0-9a-f]{4}-/.test(by) ? "" : ` by ${by}`;
}
