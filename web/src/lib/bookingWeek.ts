// The bookings week (docs/spec/web-desktop-redesign.md, phase 4): seven days
// side by side, each booking a block at its time, on a wide window. What the
// page (pages/BookingWeek.tsx) asks and where each block goes is here,
// tested on its own.
import { addDays, dayLabel, lagosDay, lagosTime } from "./bookings";
import type { Order } from "./orders";

export type BookingsView = "week" | "list";

const KEPT = "taskiem.bookings.view";

/** The view chosen last in this browser; the week until one is. */
export function keptView(): BookingsView {
  try {
    return localStorage.getItem(KEPT) === "list" ? "list" : "week";
  } catch {
    return "week";
  }
}

export function keepView(v: BookingsView): void {
  try {
    localStorage.setItem(KEPT, v);
  } catch {
    // no storage: the week next time
  }
}

/** Which view an address opens: one with the list's range is a link into the
 * list, one with a week or a booking into the week; a narrow window has the
 * list alone. */
export function viewFor(params: URLSearchParams, kept: BookingsView, wide: boolean): BookingsView {
  if (!wide || params.get("range")) return "list";
  return params.get("week") || params.get("booking") ? "week" : kept;
}

const DATE = /^\d{4}-\d{2}-\d{2}$/;

/** The Monday of a day's week: "2026-12-29" is in the week of "2026-12-28". */
export function mondayOf(day: string): string {
  const d = new Date(`${day}T12:00:00Z`);
  return addDays(day, -((d.getUTCDay() + 6) % 7));
}

/** The week an address asks for, or this one. */
export function weekFrom(asked: string | null, now: number = Date.now()): string {
  const ok = !!asked && DATE.test(asked) && !Number.isNaN(Date.parse(`${asked}T12:00:00Z`));
  return mondayOf(ok ? asked : lagosDay(now));
}

/** The GET /v1/storefront/bookings call for the week from a Monday. */
export const weekPath = (monday: string) => `/v1/storefront/bookings?${new URLSearchParams({ from: monday, to: addDays(monday, 7) })}`;

/** An address of the week: nothing said for this one, so it stays this week. */
export function weekLink(monday: string, booking = "", now: number = Date.now()): string {
  const p = new URLSearchParams();
  if (monday !== weekFrom(null, now)) p.set("week", monday);
  if (booking) p.set("booking", booking);
  const s = p.toString();
  return `/storefront/bookings${s ? `?${s}` : ""}`;
}

/** The week in words: "28 Dec to 3 Jan". */
export function weekWords(monday: string): string {
  const short = (d: string) => dayLabel(d).split(" ").slice(1).join(" ");
  return `${short(monday)} to ${short(addDays(monday, 6))}`;
}

/** A booking's block: minutes from midnight, and its place beside the ones
 * at the same time. */
export interface Block {
  booking: Order;
  from: number;
  to: number;
  lane: number;
  lanes: number;
}

export interface WeekDay {
  day: string;
  label: string;
  blocks: Block[];
}

const minutes = (iso: string) => {
  const [h = 0, m = 0] = lagosTime(iso).split(":").map(Number);
  return h * 60 + m;
};

/** The shortest a block is drawn, in minutes, so its time can be read. */
export const SHORTEST = 30;

/** The seven days from a Monday with their bookings. Two at the same time
 * stand side by side; one past midnight ends with its day. */
export function weekDays(list: Order[], monday: string): WeekDay[] {
  return Array.from({ length: 7 }, (_, i) => {
    const day = addDays(monday, i);
    const blocks: Block[] = list
      .flatMap((b) => (b.starts_at && lagosDay(b.starts_at) === day ? [{ booking: b, at: b.starts_at }] : []))
      .map(({ booking, at }) => {
        const from = Math.min(minutes(at), 1440 - SHORTEST);
        const end = booking.ends_at ? (lagosDay(booking.ends_at) === day ? minutes(booking.ends_at) : 1440) : from;
        return { booking, from, to: Math.max(end, from + SHORTEST), lane: 0, lanes: 1 };
      })
      .sort((a, b) => a.from - b.from || b.to - a.to);
    // Each run of bookings that overlap shares the day's width.
    let run: Block[] = [];
    let until = -1;
    const close = () => {
      const lanes = Math.max(1, ...run.map((b) => b.lane + 1));
      for (const b of run) b.lanes = lanes;
      run = [];
    };
    for (const b of blocks) {
      if (b.from >= until) close();
      const taken = new Set(run.filter((x) => x.to > b.from).map((x) => x.lane));
      while (taken.has(b.lane)) b.lane++;
      run.push(b);
      until = Math.max(until, b.to);
    }
    close();
    return { day, label: dayLabel(day), blocks };
  });
}

/** The hours the week shows, whole ones: 08 to 18, or as wide as its bookings. */
export function weekHours(days: WeekDay[]): { from: number; to: number } {
  const all = days.flatMap((d) => d.blocks);
  return {
    from: Math.floor(Math.min(8 * 60, ...all.map((b) => b.from)) / 60),
    to: Math.min(24, Math.ceil(Math.max(18 * 60, ...all.map((b) => b.to)) / 60)),
  };
}
