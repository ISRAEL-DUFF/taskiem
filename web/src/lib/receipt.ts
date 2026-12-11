// A sale's receipt from the counter (docs/spec/counter.md §7): the time on
// the Sold page, and a buyer's number to send the receipt's link to. The
// receipt itself is the server's page (the chat's Sale card's).

/** When a receipt's sale was made, as a till prints it: "10 Dec 2026, 10:05" in Lagos. */
export function receiptWhen(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const f = new Intl.DateTimeFormat("en-GB", {
    timeZone: "Africa/Lagos",
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  }).formatToParts(d);
  const p = (t: string) => f.find((x) => x.type === t)?.value ?? "";
  return `${p("day")} ${p("month")} ${p("year")}, ${p("hour")}:${p("minute")}`;
}

/** Whether what was typed could be a phone number to send to: enough
 * digits, and nothing but digits, spaces, a plus and dashes. The server
 * decides for real. */
export function phoneLooksRight(text: string): boolean {
  const t = text.trim();
  return /^[+\d][\d\s-]*$/.test(t) && t.replace(/\D/g, "").length >= 10;
}
