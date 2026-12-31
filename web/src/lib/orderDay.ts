// A busy day of orders, phase 4 (docs/spec/busy-day.md; api/order_days.go):
// the Taskiem chat's pinned bar ("214 orders today · 3 need you ›", from
// GET /v1/orders/today), its one day card a day (kind order_day, whose
// text is an OrderDayCard), and how a person hears of orders (GET/PUT
// /v1/order-notices). The words are here, as pure helpers tested on their
// own; the bar and the card are pages/ChatOrderDay.tsx.

import { naira } from "./invoices";

/** One stage's orders today, by the business's own name for it. */
export interface DayStage {
  stage: string;
  name: string;
  orders: number;
  total_kobo: number;
}

/** A day's counts, as GET /v1/orders/today answers and a day card keeps. */
export interface DayCounts {
  stages: DayStage[];
  /** Every order not cancelled, and their total. */
  orders: number;
  total_kobo: number;
  /** The orders to accept. */
  need_you: number;
  done: number;
  cancelled: number;
}

/** GET /v1/orders/today. */
export interface OrdersTodayCounts extends DayCounts {
  day: string;
  day_end?: string;
  closed?: boolean;
  /** Paid delivery orders waiting for a rider. */
  need_rider?: number;
  /** The business has items made daily or to order (To make today). */
  to_make?: boolean;
}

/** GET /v1/orders/today as the bar keeps it, missing counts as 0. */
export function todayOf(r: Partial<Record<keyof OrdersTodayCounts, unknown>>): OrdersTodayCounts {
  return {
    ...countsOf(r),
    day: typeof r.day === "string" ? r.day : "",
    day_end: typeof r.day_end === "string" ? r.day_end : undefined,
    closed: r.closed === true || undefined,
    need_rider: num(r.need_rider),
    to_make: r.to_make === true,
  };
}

/** An order_day message's text. */
export interface OrderDayCard extends DayCounts {
  /** The day, as 2026-12-17. */
  day: string;
  /** The person may no longer work the orders: the card is its day alone. */
  gone?: boolean;
  /** The day has ended: the card is its record. */
  closed?: boolean;
}

export const ORDERS_TODAY_PATH = "/v1/orders/today";
export const ORDER_NOTICES_PATH = "/v1/order-notices";
/** Where the bar and the card open: the order queue (phase 2). */
export const ORDERS_PAGE = "/orders";

const num = (x: unknown) => (typeof x === "number" && Number.isFinite(x) ? x : 0);

function stagesOf(x: unknown): DayStage[] {
  if (!Array.isArray(x)) return [];
  return x
    .filter((s): s is Record<string, unknown> => !!s && typeof s === "object" && typeof (s as { stage?: unknown }).stage === "string")
    .map((s) => ({
      stage: s.stage as string,
      name: typeof s.name === "string" && s.name ? s.name : (s.stage as string),
      orders: num(s.orders),
      total_kobo: num(s.total_kobo),
    }));
}

/** A day's counts from what the server sent, missing ones as 0. */
export function countsOf(v: Partial<Record<keyof DayCounts, unknown>>): DayCounts {
  return {
    stages: stagesOf(v.stages),
    orders: num(v.orders),
    total_kobo: num(v.total_kobo),
    need_you: num(v.need_you),
    done: num(v.done),
    cancelled: num(v.cancelled),
  };
}

const DAY = /^\d{4}-\d{2}-\d{2}$/;

/** A day card's JSON, or undefined when it cannot be read. */
export function parseOrderDay(text: string): OrderDayCard | undefined {
  try {
    const v = JSON.parse(text) as Record<string, unknown> | null;
    if (!v || typeof v !== "object" || typeof v.day !== "string" || !DAY.test(v.day)) return undefined;
    return { day: v.day, gone: v.gone === true || undefined, closed: v.closed === true || undefined, ...countsOf(v) };
  } catch {
    return undefined;
  }
}

/** The orders still open: every stage's but done's and cancelled's. */
export function openOrders(c: Pick<DayCounts, "stages">): number {
  return c.stages.filter((s) => s.stage !== "done" && s.stage !== "cancelled").reduce((n, s) => n + s.orders, 0);
}

const plural = (n: number, one: string, many = `${one}s`) => `${n.toLocaleString("en-NG")} ${n === 1 ? one : many}`;

/** "3 need you", "1 needs you". */
const needs = (n: number, what: string) => `${n.toLocaleString("en-NG")} ${n === 1 ? "needs" : "need"} ${what}`;

/** The pinned bar's words: "214 orders today", "3 need you" and "2 need a
 * rider" when any do; none when it is hidden (nothing open and no order
 * waiting for a rider). */
export function barWords(t: DayCounts & { need_rider?: number }): { lead: string; needYou?: string; needRider?: string } | undefined {
  const rider = t.need_rider ?? 0;
  if (openOrders(t) === 0 && rider <= 0) return undefined;
  return {
    lead: `${plural(t.orders, "order")} today`,
    needYou: t.need_you > 0 ? needs(t.need_you, "you") : undefined,
    needRider: rider > 0 ? needs(rider, "a rider") : undefined,
  };
}

/** The card's figure: "214 orders · ₦1,284,000". */
export const dayFigure = (c: Pick<DayCounts, "orders" | "total_kobo">) => `${plural(c.orders, "order")} · ${naira(c.total_kobo)}`;

/** "143 done", with " · 4 cancelled" when any were. */
export function doneLine(c: Pick<DayCounts, "done" | "cancelled">): string {
  const done = `${c.done.toLocaleString("en-NG")} done`;
  return c.cancelled > 0 ? `${done} · ${c.cancelled.toLocaleString("en-NG")} cancelled` : done;
}

/** Stages not shown as tiles: Need you stands for To accept (and its
 * waiting for payment); done and cancelled have their line. */
const NOT_TILES = new Set(["to_accept", "awaiting", "done", "cancelled"]);

export interface DayTile {
  key: string;
  name: string;
  count: number;
  /** Need you with orders in it: tinted as a warning. */
  warn?: boolean;
}

/** Up to four tiles: Need you, then the business's middle stages in order. */
export function dayTiles(c: DayCounts): DayTile[] {
  const tiles: DayTile[] = [{ key: "need_you", name: "Need you", count: c.need_you, warn: c.need_you > 0 }];
  for (const s of c.stages) if (!NOT_TILES.has(s.stage)) tiles.push({ key: s.stage, name: s.name, count: s.orders });
  return tiles.slice(0, 4);
}

const MONTHS = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];
const WEEKDAYS = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];

function parts(day: string): [number, number, number] {
  const [y, m, d] = day.split("-").map(Number);
  return [y ?? 1970, m ?? 1, d ?? 1];
}

/** The weekday of a day such as 2026-12-14: "Monday". */
export function weekday(day: string): string {
  const [y, m, d] = parts(day);
  return WEEKDAYS[new Date(Date.UTC(y, m - 1, d)).getUTCDay()] ?? "";
}

/** A closed card's header: "Monday's orders". */
export const closedHeader = (day: string) => `${weekday(day)}'s orders`;

/** A gone card's one line: "Orders of 17 December". */
export function goneLine(day: string): string {
  const [, m, d] = parts(day);
  return `Orders of ${d} ${MONTHS[m - 1] ?? ""}`;
}

/** How a day card is drawn: gone (a line), closed (its record), past (its
 * day is over but not closed yet: its own counts, not live) or open
 * (today's, live). */
export function cardState(card: Pick<OrderDayCard, "day" | "gone" | "closed">, today: Pick<OrdersTodayCounts, "day"> | undefined): "gone" | "closed" | "past" | "open" {
  if (card.gone) return "gone";
  if (card.closed) return "closed";
  if (today && today.day && today.day !== card.day) return "past";
  return "open";
}

/** The card as drawn: today's, still open, takes the bar's newer counts
 * when they are of its day, so it updates in place. */
export function liveCard(card: OrderDayCard, today: OrdersTodayCounts | undefined): OrderDayCard {
  if (!today || card.closed || card.gone || today.day !== card.day) return card;
  return { ...card, ...countsOf(today), day: card.day };
}

/** The bar's reads, one at a time: `now` reads at once (opening, every
 * 15 s, coming back to the page); `soon` (something came in the chat)
 * reads at most once a `gap`. A read asked for while one is on its way
 * is kept and done after it. Nothing is read after `stop`. */
export function readGate(
  read: () => Promise<unknown>,
  gap = 2_000,
  clock: { now: () => number; later: (fn: () => void, ms: number) => unknown; cancel: (t: unknown) => void } = {
    now: () => Date.now(),
    later: (fn, ms) => setTimeout(fn, ms),
    cancel: (t) => clearTimeout(t as ReturnType<typeof setTimeout>),
  },
): { now: () => void; soon: () => void; stop: () => void } {
  let busy = false;
  let again = false;
  let stopped = false;
  let last = -Infinity;
  let timer: unknown;
  const clear = () => {
    if (timer !== undefined) clock.cancel(timer);
    timer = undefined;
  };
  const now = () => {
    if (stopped) return;
    if (busy) {
      again = true;
      return;
    }
    clear();
    busy = true;
    last = clock.now();
    void read()
      .catch(() => undefined)
      .finally(() => {
        busy = false;
        if (again && !stopped) {
          again = false;
          soon();
        }
      });
  };
  const soon = () => {
    if (stopped) return;
    if (busy) {
      again = true;
      return;
    }
    if (timer !== undefined) return;
    const wait = last + gap - clock.now();
    if (wait <= 0) return now();
    timer = clock.later(() => {
      timer = undefined;
      now();
    }, wait);
  };
  return {
    now,
    soon,
    stop: () => {
      stopped = true;
      clear();
    },
  };
}

// --- How a person hears of orders ---

export type NoticeMode = "every" | "busy" | "needs";

export const NOTICE_MODES: { mode: NoticeMode; title: string; sub: string }[] = [
  { mode: "every", title: "Every order", sub: "One message for each order" },
  { mode: "busy", title: "Summaries when busy", sub: "One message per order; every 5 minutes when more than 5 come in 5 minutes" },
  { mode: "needs", title: "Only what needs me", sub: "No message for new orders. Money to send back and low stock still come" },
];

/** The choice saved, in words for the notice: "Summaries when busy". */
export const noticeTitle = (mode: NoticeMode) => NOTICE_MODES.find((m) => m.mode === mode)?.title ?? mode;

/** The server's mode, busy (the default) when it is not one known. */
export const noticeMode = (x: unknown): NoticeMode => (x === "every" || x === "needs" ? x : "busy");
