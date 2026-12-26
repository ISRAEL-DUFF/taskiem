// The approval card of the Taskiem chat (docs/spec/mobile-app-look.md,
// "The approval card"; pages/ChatApprovalCard.tsx; the app's
// lib/chat/approval_card.dart): its words.

/** Lagos keeps West Africa Time all year: UTC+1, no summer time. */
const lagos = (d: Date) => new Date(d.getTime() + 60 * 60_000);

const WEEKDAYS = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];
const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
const pad = (n: number) => String(n).padStart(2, "0");

/** When an approval expires, in Lagos time, its day in words: "today
 * 19:59", "tomorrow 19:59", "Friday 19:59" within the week, else "20 Dec
 * 19:59". */
export function expiresWords(at: string | Date, now: Date = new Date()): string {
  const a = lagos(new Date(at));
  const n = lagos(now);
  const day = (d: Date) => Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate());
  const days = Math.round((day(a) - day(n)) / 86_400_000);
  const time = `${pad(a.getUTCHours())}:${pad(a.getUTCMinutes())}`;
  const when =
    days === 0
      ? "today"
      : days === 1
        ? "tomorrow"
        : days > 1 && days < 7
          ? WEEKDAYS[a.getUTCDay()]
          : `${a.getUTCDate()} ${MONTHS[a.getUTCMonth()]}`;
  return `${when} ${time}`;
}

/** An order's line as the card lists it: "1 × Phone case", "Hall, 2 days". */
export function orderLineWords(l: { name: string; quantity: number; unit?: string }): string {
  if (l.unit) return `${l.name}, ${l.quantity} ${l.unit}${l.quantity === 1 ? "" : "s"}`;
  return `${l.quantity} × ${l.name}`;
}

/** Where a request came from: " on Telegram"; nothing for the web. */
export function onChannel(channel: string): string {
  return channel === "telegram" ? " on Telegram" : channel === "whatsapp" ? " on WhatsApp" : channel === "slack" ? " on Slack" : "";
}
