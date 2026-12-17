import { useCallback, useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { get } from "../api";
import { Icon } from "../icons";
import {
  barWords,
  closedHeader,
  countsOf,
  dayFigure,
  dayTiles,
  doneLine,
  goneLine,
  liveCard,
  ORDERS_PAGE,
  ORDERS_TODAY_PATH,
  type OrderDayCard,
  type OrdersTodayCounts,
} from "../lib/orderDay";

// A busy day of orders, phase 4 (docs/spec/busy-day.md; api/order_days.go):
// the Taskiem chat's pinned bar under its head, and its one day card a day
// (kind order_day). The bar reads GET /v1/orders/today on opening, every
// 15 seconds while open and whenever the chat brings something; today's
// card takes the bar's counts, so it updates in place. Words in
// lib/orderDay.ts; drawn as the chat's other cards (kit.css .tk-chart).

const EVERY_MS = 15_000;

/** Today's orders, read again every 15 s and each time `poke` changes;
 * undefined for those who do not work the orders (`on` false). */
export function useOrdersToday(on: boolean, poke: unknown): OrdersTodayCounts | undefined {
  const [today, setToday] = useState<OrdersTodayCounts>();
  const busy = useRef(false);
  const read = useCallback(() => {
    if (!on || busy.current) return;
    busy.current = true;
    get<OrdersTodayCounts>(ORDERS_TODAY_PATH)
      .then(
        (r) => setToday({ ...countsOf(r), day: r.day, day_end: r.day_end, closed: r.closed }),
        () => undefined,
      )
      .finally(() => (busy.current = false));
  }, [on]);
  useEffect(() => {
    if (!on) {
      setToday(undefined);
      return;
    }
    const t = setInterval(() => {
      if (document.visibilityState === "visible") read();
    }, EVERY_MS);
    return () => clearInterval(t);
  }, [on, read]);
  // On opening, and whenever the chat brings something.
  useEffect(read, [read, poke]);
  return today;
}

/** "214 orders today · 3 need you ›", opening the Orders page; nothing
 * when no order is open. */
export function OrdersBar({ today }: { today: OrdersTodayCounts | undefined }) {
  const w = today && barWords(today);
  if (!w) return null;
  return (
    <Link className="tk-orders-bar" to={ORDERS_PAGE} data-testid="orders-bar">
      <span className="tk-orders-dot" aria-hidden="true" />
      <span className="tk-orders-words">
        <b>{w.lead}</b>
        {w.needYou && <span data-testid="orders-bar-need"> · {w.needYou}</span>}
      </span>
      <span className="sr-only">: open orders</span>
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
  const c = liveCard(card, today);
  if (c.closed)
    return (
      <article className="tk-chart tk-order-day" aria-label={`${closedHeader(c.day)}: ${dayFigure(c)}`} data-testid="order-day-card" data-state="closed">
        <span className="tk-leak-head">
          <span className="tk-order-day-kicker">{closedHeader(c.day)}</span>
          <span className="tk-pill">Closed</span>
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
