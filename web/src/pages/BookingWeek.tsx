import { useCallback, useEffect, useMemo, useState, type ReactNode } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { ApiError, get } from "../api";
import { Split, useSplit } from "../frame";
import { Icon } from "../icons";
import { addDays, lagosDay, lagosTime, timeSpan } from "../lib/bookings";
import { weekDays, weekFrom, weekHours, weekLink, weekPath, weekWords, type Block } from "../lib/bookingWeek";
import { orderStatus, type Order } from "../lib/orders";
import { EmptyState, ErrorBox, Skeleton, useLiveRefresh, useLoad } from "../ui";
import { StorefrontOrder } from "./StorefrontOrders";

/** An hour's height, in px. */
const HOUR = 60;

/** The week's bookings on a wide window: seven days side by side, each
 * booking at its time, with the open one beside them (its details, Move and
 * Cancel). The list of a phone is one press away. */
export function BookingWeek({ views }: { views: ReactNode }) {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const split = useSplit();
  const monday = weekFrom(params.get("week"));
  const open = split ? (params.get("booking") ?? "") : "";
  const list = useLoad(
    () =>
      get<{ bookings: Order[] }>(weekPath(monday)).then(
        (r) => ({ monday, bookings: r.bookings }),
        (e: unknown) => {
          if (e instanceof ApiError && e.status === 404) return null;
          throw e;
        },
      ),
    [monday],
  );
  useLiveRefresh(list.reload);
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const t = window.setInterval(() => setNow(Date.now()), 60_000);
    return () => window.clearInterval(t);
  }, []);
  // The week before's answer is not this one's: until its own comes, it is loading.
  const days = useMemo(() => (list.data?.monday === monday ? weekDays(list.data.bookings, monday) : undefined), [list.data, monday]);
  const count = days?.reduce((n, d) => n + d.blocks.length, 0) ?? 0;
  const today = lagosDay(now);
  const thisWeek = weekFrom(null, now);
  const go = useCallback((m: string) => navigate(weekLink(m)), [navigate]);
  if (list.data === null) return <EmptyState icon="storefront">This Taskiem does not take storefront bookings yet.</EmptyState>;
  const grid = (
    <section aria-labelledby="week-title" className="week" data-testid="booking-week">
      <div className="week-bar">
        <h2 id="week-title" aria-live="polite">
          {weekWords(monday)}
        </h2>
        <span className="hint">{days ? (count === 0 ? "No bookings this week." : count === 1 ? "1 booking" : `${count} bookings`) : ""}</span>
        <span className="week-moves">
          <button type="button" className="icon-button" aria-label="The week before" onClick={() => go(addDays(monday, -7))}>
            <span className="flip">
              <Icon name="chevron" />
            </span>
          </button>
          <button type="button" className="small" disabled={monday === thisWeek} onClick={() => go(thisWeek)}>
            This week
          </button>
          <button type="button" className="icon-button" aria-label="The week after" onClick={() => go(addDays(monday, 7))}>
            <Icon name="chevron" />
          </button>
        </span>
        {views}
      </div>
      <ErrorBox error={list.error} />
      {!days && !list.error && <Skeleton rows={6} label="Loading the week…" />}
      {days && <Grid days={days} today={today} now={now} to={(b) => (split ? weekLink(monday, b.reference) : `/storefront/orders/${encodeURIComponent(b.reference)}`)} open={open} />}
    </section>
  );
  return (
    <Split
      className="week-split"
      list={grid}
      open={open ? <StorefrontOrder key={open} of={open} onChanged={list.reload} /> : undefined}
      label={`Booking ${open}`}
      closed={weekLink(monday)}
      at={open}
    />
  );
}

function Grid({ days, today, now, to, open }: { days: ReturnType<typeof weekDays>; today: string; now: number; to: (b: Order) => string; open: string }) {
  const { from, to: until } = weekHours(days);
  const hours = Array.from({ length: until - from }, (_, i) => from + i);
  const [h = 0, m = 0] = lagosTime(now).split(":").map(Number);
  const line = h * 60 + m;
  const y = (min: number) => ((min - from * 60) / 60) * HOUR;
  const place = (b: Block) => ({
    top: y(b.from),
    height: y(b.to) - y(b.from) - 2,
    left: `${(b.lane / b.lanes) * 100}%`,
    width: `calc(${100 / b.lanes}% - 3px)`,
  });
  return (
    <div className="week-grid">
      <div className="week-hours" aria-hidden="true" style={{ height: hours.length * HOUR }}>
        {hours.map((x) => (
          <span key={x} style={{ top: y(x * 60) }}>
            {String(x).padStart(2, "0")}:00
          </span>
        ))}
      </div>
      {days.map((d) => {
        const [name, ...date] = d.label.split(" ");
        return (
          <section key={d.day} className={d.day === today ? "week-day is-today" : "week-day"} aria-label={d.day === today ? `Today, ${d.label}` : d.label}>
            <h3>
              {name} <strong>{date[0]}</strong>
            </h3>
            <div className="week-slots" style={{ height: hours.length * HOUR, backgroundSize: `100% ${HOUR}px` }}>
              {d.day === today && line >= from * 60 && line <= until * 60 && <span className="week-now" aria-hidden="true" style={{ top: y(line) }} />}
              {d.blocks.length > 0 && (
                <ul>
                  {d.blocks.map((b) => {
                    const s = orderStatus(b.booking.status);
                    const [start, end] = timeSpan(b.booking).split("–");
                    return (
                      <li key={b.booking.id} style={place(b)} data-testid="week-booking">
                        <Link className={`split-row week-block ${s.tone}`} to={to(b.booking)} aria-current={b.booking.reference === open ? "true" : undefined}>
                          <strong>
                            {start}
                            {end && <span className="week-end">–{end}</span>}
                          </strong>
                          <span>{b.booking.service_name || "Booking"}</span>
                          <span>{b.booking.customer.name || b.booking.reference}</span>
                          <span className="week-state">{s.label}</span>
                        </Link>
                      </li>
                    );
                  })}
                </ul>
              )}
            </div>
          </section>
        );
      })}
    </div>
  );
}
