// The money charts on Home and Money > Overview: the day's money in as a
// line (GET /v1/money/summary for today, in hours) and a period's money in
// and out as bars (in days). Days and hours are Lagos's, as the summary's.

/** One stretch of a money summary (MoneySummary.buckets). */
export interface MoneyBucket {
  from: string;
  in_settled_kobo: number;
  out_settled_kobo: number;
  payments: number;
}

const LAGOS = "Africa/Lagos";

/** The hour of the day in Lagos, 0 to 23. */
export function lagosHour(d: Date): number {
  return Number(new Intl.DateTimeFormat("en-GB", { timeZone: LAGOS, hour: "2-digit", hourCycle: "h23" }).format(d));
}

/** "7 am", "12 pm", "midnight". */
export function hourWords(h: number): string {
  if (h === 0 || h === 24) return "midnight";
  if (h === 12) return "noon";
  return h < 12 ? `${h} am` : `${h - 12} pm`;
}

/** A bucket's short label under its bar: "Mon" for a day, "9" for an hour. */
export function bucketShort(b: Pick<MoneyBucket, "from">, unit: string): string {
  const d = new Date(b.from);
  if (unit === "hour") return String(lagosHour(d));
  return new Intl.DateTimeFormat("en-GB", { timeZone: LAGOS, weekday: "short" }).format(d);
}

/** A bucket in words: "Today", "Monday 19 October", "2 pm to 3 pm". */
export function bucketLong(b: Pick<MoneyBucket, "from">, unit: string, now = new Date()): string {
  const d = new Date(b.from);
  if (unit === "hour") {
    const h = lagosHour(d);
    return `${hourWords(h)} to ${hourWords(h + 1)}`;
  }
  const day = (x: Date) => new Intl.DateTimeFormat("en-CA", { timeZone: LAGOS }).format(x);
  if (day(d) === day(now)) return "Today";
  return new Intl.DateTimeFormat("en-GB", { timeZone: LAGOS, weekday: "long", day: "numeric", month: "long" }).format(d);
}

/** The bar a chart opens on: the last that has begun (today's, in a period that holds today). */
export function openBucket(buckets: Pick<MoneyBucket, "from">[], now = new Date()): number {
  for (let i = buckets.length - 1; i >= 0; i--) {
    const b = buckets[i];
    if (b && new Date(b.from).getTime() <= now.getTime()) return i;
  }
  return buckets.length - 1;
}

// Today against a usual day, as the phone app's Today works it out
// (mobile/lib/chat/today_tab.dart): the same weekday, the last four weeks.

const WEEKDAYS = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];

/** The day of the week in Lagos: "Thursday". */
export function lagosWeekday(d: Date): string {
  const day = new Intl.DateTimeFormat("en-CA", { timeZone: LAGOS }).format(d);
  return WEEKDAYS[new Date(`${day}T00:00:00Z`).getUTCDay()] ?? "";
}

/** The hour in Lagos with its minutes as a fraction: 13:30 is 13.5. */
export const lagosHourExact = (d: Date): number => lagosHour(d) + d.getUTCMinutes() / 60;

/** A day's money in as running totals at the start of each hour, midnight to midnight: 25 points. */
export function hourTotals(buckets: MoneyBucket[]): number[] {
  const per = new Array<number>(24).fill(0);
  for (const b of buckets) {
    const h = lagosHour(new Date(b.from));
    per[h] = (per[h] ?? 0) + b.in_settled_kobo;
  }
  const out = [0];
  for (const x of per) out.push((out[out.length - 1] ?? 0) + x);
  return out;
}

/** The days' running totals averaged; null when none of them took any money. */
export function usualDay(days: number[][]): number[] | null {
  const some = days.filter((d) => d.length === 25 && (d[24] ?? 0) > 0);
  if (some.length === 0) return null;
  return Array.from({ length: 25 }, (_, h) => some.reduce((n, d) => n + (d[h] ?? 0), 0) / some.length);
}

/** Running totals read at an hour between two points. */
function totalAt(totals: number[], hour: number): number {
  const i = Math.min(23, Math.max(0, Math.floor(hour)));
  const a = totals[i] ?? 0;
  return a + ((totals[i + 1] ?? a) - a) * (hour - i);
}

/** Today so far against a usual day by now: ahead, behind, or about the same (within ₦100 or 3%). */
export function versusUsual(todayKobo: number, usual: number[] | null, hour: number): { kobo: number; way: "up" | "down" | "same" } | null {
  if (!usual) return null;
  const at = totalAt(usual, hour);
  if (at <= 0 && todayKobo <= 0) return null;
  const diff = Math.round((todayKobo - at) / 100) * 100;
  if (Math.abs(diff) < Math.max(10000, at * 0.03)) return { kobo: diff, way: "same" };
  return { kobo: diff, way: diff > 0 ? "up" : "down" };
}

/** The hour that took the most today, and how much; null before any money. */
export function bestHour(buckets: MoneyBucket[]): { hour: number; kobo: number } | null {
  let best: MoneyBucket | null = null;
  for (const b of buckets) if (b.in_settled_kobo > (best?.in_settled_kobo ?? 0)) best = b;
  return best ? { hour: lagosHour(new Date(best.from)), kobo: best.in_settled_kobo } : null;
}

export interface DayChart {
  /** SVG paths in a w by h box: today's line and the area under it, a usual day's line. */
  line: string;
  area: string;
  usual: string | null;
  /** Where the line has got to, as percentages of the box. */
  now: { x: number; y: number };
  /** The hours under the plot, with where each goes. */
  hours: { words: string; x: number }[];
}

/** Today's running total up to now, on a day from 6 am (or the first money, if earlier) to 10 pm (or now, if later). */
export function dayChart(today: number[], usual: number[] | null, hour: number, w: number, h: number): DayChart {
  const first = Math.min(...[today, ...(usual ? [usual] : [])].map((t) => t.findIndex((x) => x > 0) - 1).filter((i) => i >= 0), 6);
  const from = Math.min(first, Math.floor(hour));
  const to = Math.max(22, Math.ceil(hour));
  const max = Math.max(1, today[24] ?? 0, usual?.[to] ?? 0);
  const px = (x: number) => ((x - from) / (to - from)) * w;
  const py = (v: number) => h - 3 - (v / max) * (h - 12);
  const r = (n: number) => Math.round(n * 10) / 10;
  // Level at each hour, eased between: never above or below what was taken.
  const path = (pts: [number, number][]) =>
    pts
      .map(([x, y], i) => {
        const before = pts[i - 1];
        if (!before) return `M${r(x)} ${r(y)}`;
        const mid = r((before[0] + x) / 2);
        return `C${mid} ${r(before[1])} ${mid} ${r(y)} ${r(x)} ${r(y)}`;
      })
      .join(" ");
  const points = (t: number[], end: number, last: number): [number, number][] => {
    const out: [number, number][] = [];
    for (let i = from; i < end; i++) out.push([px(i), py(t[i] ?? 0)]);
    out.push([px(end), py(last)]);
    return out;
  };
  const total = today[24] ?? 0;
  const line = path(points(today, hour, total));
  const x = px(hour);
  const y = py(total);
  const step = (to - from) / 3;
  return {
    line,
    area: `${line} L${r(x)} ${h} L0 ${h} Z`,
    usual: usual ? path(points(usual, to, usual[to] ?? 0)) : null,
    now: { x: r((100 * x) / w), y: r((100 * y) / h) },
    hours: [0, 1, 2, 3].map((i) => {
      const at = Math.round(from + i * step);
      return { words: hourWords(at), x: r((100 * (at - from)) / (to - from)) };
    }),
  };
}
