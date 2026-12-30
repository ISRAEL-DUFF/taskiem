// The time of a due day (docs/invoices.md): due_time beside due_on, HH:MM
// in Lagos; with none, a debt is due by the end of its day.

/** A time of day as people say it: "5:00 pm"; "" for none. */
export function clockWords(at: string | null | undefined): string {
  const m = /^(\d{2}):(\d{2})$/.exec(at ?? "");
  if (!m) return "";
  const h = Number(m[1]);
  return `${h % 12 || 12}:${m[2]} ${h < 12 ? "am" : "pm"}`;
}

/** What follows a due date: ", 5:00 pm", or "" with no time. */
export function atClock(at: string | null | undefined): string {
  const c = clockWords(at);
  return c ? `, ${c}` : "";
}

/** Now in Lagos, an hour ahead of UTC, as if it were UTC. */
export const lagosNow = (now: Date = new Date()) => new Date(now.getTime() + 3600000);

/** Whether a due day, and its time when it has one, is past. */
export function duePast(on: string | null | undefined, at: string | null | undefined, now: Date = new Date()): boolean {
  if (!on || !/^\d{4}-\d{2}-\d{2}/.test(on)) return false;
  const m = /^(\d{2}):(\d{2})$/.exec(at ?? "");
  const end = Date.parse(`${on.slice(0, 10)}T00:00:00Z`) + (m ? (Number(m[1]) * 60 + Number(m[2])) * 60000 : 86400000);
  return lagosNow(now).getTime() >= end;
}

/** The time taken first when "A time" is chosen: the close of a day's work. */
export const DUE_TIME_FIRST = "17:00";
