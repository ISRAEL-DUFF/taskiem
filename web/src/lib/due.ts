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

/** The time taken first when "A time" is chosen: the close of a day's work. */
export const DUE_TIME_FIRST = "17:00";
