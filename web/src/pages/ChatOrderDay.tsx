import { useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { get } from "../api";
import { Icon } from "../icons";
import {
  barWords,
  cardState,
  closedHeader,
  dayFigure,
  dayTiles,
  doneLine,
  goneLine,
  liveCard,
  ORDERS_PAGE,
  ORDERS_TODAY_PATH,
  readGate,
  todayOf,
  type OrderDayCard,
  type OrdersTodayCounts,
} from "../lib/orderDay";

// A busy day of orders, phase 4 (docs/spec/busy-day.md; api/order_days.go):
// the Taskiem chat's pinned bar under its head, and its one day card a day
// (kind order_day). The bar reads GET /v1/orders/today on opening, every
// 15 seconds while open, on coming back to the page, and when the chat
// brings something (at most once in 2 seconds); today's card takes the
// bar's counts, so it updates in place. Words in
// lib/orderDay.ts; drawn as the chat's other cards (kit.css .tk-chart).

const EVERY_MS = 15_000;

/** Today's orders, read again every 15 s, on coming back to the page and
 * (at most once in 2 s) each time `poke` changes; undefined for those who
 * do not work the orders (`on` false), and never read for them. */
export function useOrdersToday(on: boolean, poke: unknown): OrdersTodayCounts | undefined {
  const [today, setToday] = useState<OrdersTodayCounts>();
  const gate = useRef<ReturnType<typeof readGate> | undefined>(undefined);
  useEffect(() => {
    if (!on) {
      setToday(undefined);
      return;
    }
    // A read on its way when `on` turns false (or the chat closes) is
    // dropped, not shown.
    let live = true;
    const g = readGate(() =>
      get<OrdersTodayCounts>(ORDERS_TODAY_PATH).then((r) => {
        if (live) setToday(todayOf(r));
      }),
    );
    gate.current = g;
    g.now();
    const visible = () => document.visibilityState === "visible";
    const every = setInterval(() => visible() && g.now(), EVERY_MS);
    const back = () => visible() && g.now();
    document.addEventListener("visibilitychange", back);
    window.addEventListener("focus", back);
    return () => {
      live = false;
      g.stop();
      if (gate.current === g) gate.current = undefined;
      clearInterval(every);
      document.removeEventListener("visibilitychange", back);
      window.removeEventListener("focus", back);
    };
  }, [on]);
  // Whenever the chat brings something (not on opening: read above).
  const first = useRef(true);
  useEffect(() => {
    if (first.current) {
      first.current = false;
      return;
    }
    gate.current?.soon();
  }, [poke]);
  return today;
}

/** "214 orders today · 3 need you · 2 need a rider ›", opening the Orders
 * page; nothing when no order is open or waiting for a rider. */
export function OrdersBar({ today }: { today: OrdersTodayCounts | undefined }) {
  const w = today && barWords(today);
  if (!w) return null;
  // Only a rider is wanted: straight to those orders.
  const rider = !!w.needRider && !w.needYou;
  return (
    <Link className="tk-orders-bar" to={rider ? `${ORDERS_PAGE}?needs=rider` : ORDERS_PAGE} data-testid="orders-bar">
      <span className="tk-orders-dot" aria-hidden="true" />
      <span className="tk-orders-words">
        <b>{w.lead}</b>
        {w.needYou && <span data-testid="orders-bar-need"> · {w.needYou}</span>}
        {w.needRider && <span data-testid="orders-bar-rider"> · {w.needRider}</span>}
      </span>
      <span className="sr-only">{rider ? ": give to a rider" : ": open orders"}</span>
      <Icon name="chevron" />
    </Link>
  );
}

/** The day card: today's live, a closed day's record, or a gone day's line. */
export function ChatOrderDayCard({ card, today }: { card: OrderDayCard; today: OrdersTodayCounts | undefined }) {
  if (card.gone)
    return (
      <p className="tk-order-day-gone" data-testid="order-day-card" data-state="gone">
        {goneLine(card.day)}
      </p>
    );
  const state = cardState(card, today);
  const c = liveCard(card, today);
  // A closed day's record; a day over but not closed yet keeps its own
  // counts and is no longer live.
  if (state === "closed" || state === "past")
    return (
      <article className="tk-chart tk-order-day" aria-label={`${closedHeader(c.day)}: ${dayFigure(c)}`} data-testid="order-day-card" data-state={state}>
        <span className="tk-leak-head">
          <span className="tk-order-day-kicker">{closedHeader(c.day)}</span>
          {state === "closed" && <span className="tk-pill">Closed</span>}
        </span>
        <span className="tk-order-day-figure" data-testid="order-day-figure">
          {dayFigure(c)}
        </span>
        <span className="tk-order-day-done" data-testid="order-day-done">
          {doneLine(c)}
        </span>
      </article>
    );
  const tiles = dayTiles(c);
  return (
    <article className="tk-chart tk-order-day" aria-label={`Today's orders: ${dayFigure(c)}`} data-testid="order-day-card" data-state="open">
      <span className="tk-order-day-kicker">Today's orders · updates live</span>
      <span className="tk-order-day-figure" data-testid="order-day-figure">
        {dayFigure(c)}
      </span>
      <ul className="tk-order-day-tiles" style={{ gridTemplateColumns: `repeat(${tiles.length}, minmax(0, 1fr))` }} aria-label="Orders by stage">
        {tiles.map((t) => (
          <li key={t.key} className={t.warn ? "warn" : undefined} data-testid={`order-day-tile-${t.key}`}>
            <b>{t.count.toLocaleString("en-NG")}</b>
            <span>{t.name}</span>
          </li>
        ))}
      </ul>
      <span className="tk-order-day-done" data-testid="order-day-done">
        {doneLine(c)}
      </span>
      <span className="tk-alert-acts">
        <Link className="tk-alert-go" to={ORDERS_PAGE} data-testid="order-day-open">
          Open orders
        </Link>
      </span>
    </article>
  );
}
