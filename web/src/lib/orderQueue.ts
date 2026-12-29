// The order queue on the web (docs/spec/busy-day.md, phase 2; the drawing's
// "10 · The queue on the web"): one stage of the business's orders at a
// time, oldest first, every kind together (customers' and linked
// businesses'), ticked and acted on many at once. The page is
// pages/OrderQueue.tsx; what it asks the server and the words it shows
// are here, as pure helpers tested on their own.
import { naira } from "./invoices";

/** The stages an order goes through (orderqueue.Stages). */
export type Stage = "to_accept" | "awaiting" | "working" | "working2" | "ready" | "on_the_way" | "done" | "cancelled";

export type Payment = "paid" | "part_paid" | "on_delivery" | "credit" | "unpaid";

/** One order as the queue lists it (GET /v1/orders/queue). */
export interface QueueRow {
  id: string;
  reference: string;
  kind: string;
  /** A linked business's order. */
  linked: boolean;
  stage: Stage;
  stage_name: string;
  /** The stage it moves on to, and the business's name for it. */
  next?: string;
  next_name?: string;
  /** The customer (masked) or the linked business. */
  who: string;
  /** "2 × Parfait, 1 × Jollof rice". */
  items: string;
  total_kobo: number;
  payment: Payment;
  /** The customer left a note. */
  note?: boolean;
  fulfilment?: string;
  zone?: string;
  place_id: string;
  created_at: string;
  accepted_by_itself?: boolean;
  /** The rider asked to deliver it, or who has it: no next while they do. */
  rider?: { name: string; status: string };
  /** The business is delivering it itself. */
  self?: boolean;
  taken?: { user_id: string; name: string; mine: boolean; since: string };
}

/** What one stage holds, by the business's own name for it. */
export interface QueueTab {
  stage: Stage;
  name: string;
  orders: number;
  total_kobo: number;
}

export interface QueuePage {
  stage: Stage;
  orders: QueueRow[];
  tabs: QueueTab[];
  next_cursor?: string;
}

/** One of the business's places (only listed when it has more than one). */
export interface Place {
  id: string;
  name: string;
  address?: string;
  pickup?: boolean;
  main?: boolean;
}

/** GET /v1/orders/today: the day so far, and the places. */
export interface OrdersToday {
  day: string;
  day_end: string;
  stages: QueueTab[];
  orders: number;
  total_kobo: number;
  need_you: number;
  places?: Place[];
  /** Paid delivery orders waiting for a rider. */
  need_rider?: number;
  /** The business has items made daily or to order: To make today. */
  to_make?: boolean;
}

export type BatchAction = "accept" | "decline" | "take" | "let_go" | "working" | "working2" | "ready" | "tell_ready" | "on_the_way" | "deliver_self" | "done";

export interface BatchResult {
  action: string;
  moved: string[];
  not_moved: { reference: string; why: string }[];
}

/** A page of the queue holds this many; Show more asks for the next. */
export const PAGE = 50;

/** The filters, as chips: how it is paid, and whose it is. */
export interface QueueFilter {
  payment?: "paid" | "on_delivery";
  kind?: "customer" | "linked";
}

export const FILTER_CHIPS: { label: string; key: keyof QueueFilter; value: string }[] = [
  { label: "Paid", key: "payment", value: "paid" },
  { label: "Pay on delivery", key: "payment", value: "on_delivery" },
  { label: "Linked businesses", key: "kind", value: "linked" },
  { label: "Customers", key: "kind", value: "customer" },
];

/** A chip pressed: on, or off when it was on; a chip of the same kind gives way. */
export function toggleFilter(f: QueueFilter, key: keyof QueueFilter, value: string): QueueFilter {
  const on = f[key] !== value;
  const out: QueueFilter = {};
  if (key === "payment" ? on : f.payment) out.payment = (key === "payment" ? value : f.payment) as QueueFilter["payment"];
  if (key === "kind" ? on : f.kind) out.kind = (key === "kind" ? value : f.kind) as QueueFilter["kind"];
  return out;
}

/** GET /v1/orders/queue with what is chosen. */
export function queuePath(q: { stage?: string; place?: string; cursor?: string; limit?: number; needsRider?: boolean } & QueueFilter): string {
  const p = new URLSearchParams();
  if (q.stage) p.set("stage", q.stage);
  if (q.place) p.set("place", q.place);
  if (q.kind) p.set("kind", q.kind);
  if (q.payment) p.set("payment", q.payment);
  if (q.needsRider) p.set("needs_rider", "true");
  if (q.cursor) p.set("cursor", q.cursor);
  if (q.limit) p.set("limit", String(q.limit));
  const s = p.toString();
  return `/v1/orders/queue${s ? `?${s}` : ""}`;
}

/** Done and cancelled hold today's orders; the rest are still open. */
export const isOpen = (s: string) => s !== "done" && s !== "cancelled";

/** Where the page opens: To accept, unless it has none and another open
 * stage has orders, then the first of those. */
export function landingStage(tabs: QueueTab[]): Stage {
  const accept = tabs.find((t) => t.stage === "to_accept");
  if (accept && accept.orders > 0) return "to_accept";
  const busy = tabs.find((t) => t.stage !== "to_accept" && isOpen(t.stage) && t.orders > 0);
  return busy?.stage ?? "to_accept";
}

/** "To accept · 12". */
export const stageHead = (name: string, n: number) => `${name} · ${n}`;

/** How long it has waited, from when it came: "just now", "3 min",
 * "1 h 5 min", "2 days". */
export function waitingWords(createdAt: string, now: number = Date.now()): string {
  const mins = Math.floor((now - new Date(createdAt).getTime()) / 60_000);
  if (!(mins >= 1)) return "just now";
  if (mins < 60) return `${mins} min`;
  const h = Math.floor(mins / 60);
  if (h < 24) return mins % 60 ? `${h} h ${mins % 60} min` : `${h} h`;
  const d = Math.floor(h / 24);
  return d === 1 ? "1 day" : `${d} days`;
}

/** How it stands for money, in words. */
export function paymentWords(p: Payment | string): string {
  switch (p) {
    case "paid":
      return "Paid";
    case "part_paid":
      return "Part-paid";
    case "on_delivery":
      return "Pay on delivery";
    case "credit":
      return "On credit";
    default:
      return "Not paid";
  }
}

export const paymentTone = (p: string) => (p === "paid" ? "ok" : p === "unpaid" ? "warn" : p === "part_paid" ? "warn" : "muted");

/** An amount in whole naira, as the table shows it. */
export const wholeNaira = (kobo: number) => naira(Math.round(kobo / 100) * 100);

/** The tags at the end of a row: who is on it, accepted by itself, a note. */
export function rowTags(r: QueueRow): { label: string; tone: "info" | "ok" | "muted" | "warn" }[] {
  const tags: { label: string; tone: "info" | "ok" | "muted" | "warn" }[] = [];
  if (r.taken) tags.push(r.taken.mine ? { label: "I'm on it", tone: "ok" } : { label: `${firstName(r.taken.name)} is on it`, tone: "info" });
  if (r.rider) tags.push({ label: r.rider.status === "offered" ? `Asked ${firstName(r.rider.name)}` : `${firstName(r.rider.name)} has it`, tone: r.rider.status === "offered" ? "warn" : "info" });
  if (r.self) tags.push({ label: "You're delivering it", tone: "info" });
  if (r.accepted_by_itself) tags.push({ label: "Accepted by itself", tone: "muted" });
  if (r.note) tags.push({ label: "Note", tone: "warn" });
  return tags;
}

const firstName = (name: string) => name.trim().split(/\s+/)[0] || "Someone";

/** Where an order opens: a customer's order on its page, a linked
 * business's on the linked order's. */
export const openPath = (r: Pick<QueueRow, "linked" | "id" | "reference">) =>
  r.linked ? `/trade-orders/${encodeURIComponent(r.id)}` : `/storefront/orders/${encodeURIComponent(r.reference)}`;

/** A button of the selection bar: what it does to which orders. */
export interface StageAction {
  action: BatchAction;
  label: string;
  /** The orders it sends (Ready's on the way takes only deliveries). */
  references: string[];
  kind?: "primary" | "danger";
}

/** Whether it can be marked delivered now: its next step is, or it is a
 * linked business's, ready or on the way. */
export const canFinish = (r: QueueRow) => r.next === "done" || (r.linked && (r.stage === "ready" || r.stage === "on_the_way"));

/** The selection bar's buttons for a stage, for the orders ticked:
 * To accept → Decline, Accept 3; a working stage → Take 3, Mark <next>;
 * Ready → <on the way>, I'll deliver 2, Delivered, each only for the orders
 * it is next for (delivered only once it is out; one a rider has moves with
 * the rider's taps); On the way → Delivered. */
export function stageActions(stage: Stage, rows: QueueRow[], tabs: QueueTab[]): StageAction[] {
  const refs = rows.map((r) => r.reference);
  const n = rows.length;
  const self = rows.filter((r) => r.next === "deliver_self").map((r) => r.reference);
  const done = rows.filter(canFinish).map((r) => r.reference);
  // To collect, and the customer not told yet.
  const tell = rows.filter((r) => r.next === "tell_ready").map((r) => r.reference);
  const telling: StageAction[] = tell.length > 0 ? [{ action: "tell_ready", label: tell.length === 1 ? "Tell them it's ready" : `Tell ${tell.length} it's ready`, references: tell }] : [];
  const nameOf = (s: string, fallback: string) => tabs.find((t) => t.stage === s)?.name ?? fallback;
  switch (stage) {
    case "to_accept":
      return [
        { action: "decline", label: "Decline", references: refs, kind: "danger" },
        { action: "accept", label: `Accept ${n}`, references: refs, kind: "primary" },
      ];
    case "working":
    case "working2": {
      // An order to take out ourselves is its own button.
      const moves = rows.filter((r) => r.next && r.next !== "deliver_self" && r.next !== "tell_ready");
      const next = moves[0]?.next;
      const out: StageAction[] = [{ action: "take", label: `Take ${n}`, references: refs }];
      if (next && next !== "done")
        out.push({ action: next as BatchAction, label: `Mark ${nameOf(next, moves[0]?.next_name ?? next).toLowerCase()}`, references: moves.map((r) => r.reference), kind: "primary" });
      if (self.length > 0) out.push({ action: "deliver_self", label: `I'll deliver ${self.length}`, references: self, ...(next && next !== "done" ? {} : { kind: "primary" as const }) });
      out.push(...telling.map((a) => (out.some((x) => x.kind === "primary") ? a : { ...a, kind: "primary" as const })));
      return out;
    }
    case "ready": {
      const out: StageAction[] = [];
      const onWay = rows.filter((r) => r.next === "on_the_way").map((r) => r.reference);
      if (onWay.length > 0) out.push({ action: "on_the_way", label: nameOf("on_the_way", "On the way"), references: onWay });
      if (self.length > 0) out.push({ action: "deliver_self", label: `I'll deliver ${self.length}`, references: self });
      out.push(...telling);
      if (done.length > 0) out.push({ action: "done", label: "Delivered", references: done });
      const main = out[out.length - 1];
      if (main) main.kind = "primary";
      return out;
    }
    case "on_the_way":
      return done.length > 0 ? [{ action: "done", label: "Delivered", references: done, kind: "primary" }] : [];
    default:
      return [];
  }
}

/** R: each order to its own next stage, grouped by where it goes. */
export function nextMoves(rows: QueueRow[]): { action: BatchAction; references: string[]; name: string }[] {
  const by = new Map<string, { action: BatchAction; references: string[]; name: string }>();
  for (const r of rows) {
    if (!r.next || r.stage === "to_accept" || r.stage === "awaiting") continue;
    const g = by.get(r.next) ?? { action: r.next as BatchAction, references: [], name: r.next_name ?? r.next };
    g.references.push(r.reference);
    by.set(r.next, g);
  }
  return [...by.values()];
}

/** "3 selected · ₦45,000". */
export function selectionWords(rows: Pick<QueueRow, "total_kobo">[]): string {
  return `${rows.length} selected · ${wholeNaira(rows.reduce((s, r) => s + r.total_kobo, 0))}`;
}

/** What a batch did, past tense, for n orders. */
function doneWords(action: string, n: number, moveName?: string): string {
  switch (action) {
    case "accept":
      return `Accepted ${n}`;
    case "decline":
      return `Declined ${n}`;
    case "take":
      return `You're on ${n}`;
    case "let_go":
      return `Let go of ${n}`;
    case "done":
      return `Delivered ${n}`;
    case "deliver_self":
      return `You're delivering ${n}`;
    case "tell_ready":
      return n === 1 ? "The customer is told it's ready" : `${n} customers are told`;
    default:
      return `Moved ${n} to ${(moveName ?? action).toLowerCase()}`;
  }
}

/** The notice after a batch: "Accepted 3", "Accepted 2. 1 not: Cas is on
 * it.", or when none moved, "None moved. 2 not: …". The same reason is
 * said once. */
export function batchNotice(r: BatchResult, moveName?: string): string {
  const moved = r.moved.length;
  const not = r.not_moved.length;
  const head = moved > 0 ? doneWords(r.action, moved, moveName) : "None moved";
  if (not === 0) return head;
  const whys = [...new Set(r.not_moved.map((x) => x.why.trim()).filter(Boolean))];
  return `${head}. ${not} not: ${whys.join(" ") || "they could not be."}`;
}

/** A key pressed on the page, as a queue action; null for keys it leaves alone. */
export type QueueKey = "up" | "down" | "select" | "accept" | "decline" | "ready" | "take" | "open";

const KEYS: Record<string, QueueKey> = {
  ArrowUp: "up",
  ArrowDown: "down",
  x: "select",
  a: "accept",
  d: "decline",
  r: "ready",
  t: "take",
  Enter: "open",
};

/** Text is typed in these: no key acts while one has the focus. */
const TYPING = new Set(["text", "search", "email", "number", "password", "tel", "url", "date", "time", "datetime-local", "month", "week"]);

export function isTyping(target: { tagName?: string; type?: string; isContentEditable?: boolean } | null): boolean {
  if (!target) return false;
  const tag = (target.tagName ?? "").toUpperCase();
  if (tag === "TEXTAREA" || tag === "SELECT" || target.isContentEditable) return true;
  return tag === "INPUT" && TYPING.has((target.type ?? "text").toLowerCase());
}

/** The queue's key for a keydown, or null: never with Ctrl, Alt or Cmd,
 * never while typing, and Enter left to a focused link or button. */
export function queueKey(e: {
  key: string;
  ctrlKey?: boolean;
  altKey?: boolean;
  metaKey?: boolean;
  target: { tagName?: string; type?: string; isContentEditable?: boolean } | null;
}): QueueKey | null {
  if (e.ctrlKey || e.altKey || e.metaKey) return null;
  if (isTyping(e.target)) return null;
  const k = e.key.length === 1 ? e.key.toLowerCase() : e.key;
  const q = KEYS[k];
  if (!q) return null;
  const tag = (e.target?.tagName ?? "").toUpperCase();
  if (q === "open" && (tag === "A" || tag === "BUTTON")) return null;
  return q;
}

/** What a key acts on: the ticked orders, else the cursor's. */
export function keyTargets(rows: QueueRow[], selected: Set<string>, cursor: number): QueueRow[] {
  if (selected.size > 0) return rows.filter((r) => selected.has(r.reference));
  const r = rows[cursor];
  return r ? [r] : [];
}

/** The cursor moved by one, within the list. */
export const moveCursor = (cursor: number, by: number, length: number) => (length === 0 ? 0 : Math.min(length - 1, Math.max(0, cursor + by)));

/** After a reload: the ticks of orders still listed, nothing else. */
export function keepSelection(selected: Set<string>, rows: QueueRow[]): Set<string> {
  const here = new Set(rows.map((r) => r.reference));
  const kept = [...selected].filter((x) => here.has(x));
  return kept.length === selected.size ? selected : new Set(kept);
}

/** A batch's key: fresh for each press, the same when it is sent again. */
export function batchKey(): string {
  const c = globalThis.crypto;
  if (c?.randomUUID) return c.randomUUID();
  return `k${Date.now().toString(36)}${Math.random().toString(36).slice(2, 12)}`;
}

/** I'm on it refused: "Ada is on it." from the server's answer. */
export function takenWords(body: Record<string, unknown> | undefined, fallback: string): string {
  const e = body?.error;
  return typeof e === "string" && e ? e : fallback;
}
