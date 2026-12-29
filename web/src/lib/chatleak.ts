// The leak card of the Taskiem chat (api/chat_leaks.go): a leak Taskiem
// found, in Money's words, closed from the card as Money's leak screen
// closes it (Recovered with how much, Written off, Not a leak, Assign to),
// and a close undone for 24 hours (POST /v1/money/leaks/{id}/reopen).

import { naira } from "./invoices";
import { leakKindWords, leakSentence, leakStatus, type MoneyLeak } from "./money";
import { expenseWhen } from "./chatexpense";

/** A leak card as the chat reads it (kind leak). A card with `more` stands
 * for the leaks one look found past the first three. */
export interface LeakCard {
  leak_id?: string;
  kind?: string;
  title?: string;
  amount_kobo: number;
  detail?: string;
  /** The money it is about: at Not a leak, what an unmatched payment was is asked. */
  entry_id?: string;
  status?: string;
  recovered_kobo?: number;
  assigned_to?: string;
  assigned_name?: string;
  closed_at?: string;
  closed_by?: string;
  closed_by_name?: string;
  more?: number;
}

/** A leak card's JSON, or undefined when it cannot be read. */
export function parseLeak(text: string): LeakCard | undefined {
  try {
    const v = JSON.parse(text) as LeakCard;
    if (typeof v.amount_kobo !== "number") return undefined;
    if (v.more) return v;
    return typeof v.leak_id === "string" && typeof v.kind === "string" ? v : undefined;
  } catch {
    return undefined;
  }
}

/** Whether Not a leak asks what the money was: money that came in with no
 * invoice (as Money's leak screen does). */
export const asksWhat = (c: LeakCard) => c.kind === "unmatched" && !!c.entry_id;

/** How long a close can be undone. */
export const UNDO_MS = 24 * 3600_000;

/** The card's kicker: "Leak · Fee above the agreed rate". */
export const leakKicker = (c: LeakCard) => `Leak · ${leakKindWords(c.kind ?? "")}`;

/** The leak's detail as a sentence ("A fee of ₦450 on ₦30,000 …"). */
export const leakLine = (c: LeakCard) => leakSentence(c.detail ?? "");

/** Open, or how it was closed as the pill says it (Recovered, Written off,
 * Not a leak, Resolved by itself). */
export function leakOutcome(c: LeakCard): { open: boolean; label: string; tone: "lime" | "plain" } {
  const s = c.status ?? "open";
  if (s === "open") return { open: true, label: "Open", tone: "plain" };
  return { open: false, label: leakStatus(s).label, tone: s === "recovered" ? "lime" : "plain" };
}

/** Who closed it: you, the member's name, Taskiem, or a member. */
function closer(c: LeakCard, me?: string): string {
  if (!c.closed_by) return "";
  if (me && c.closed_by === me) return "you";
  if (c.closed_by.startsWith("system:")) return "Taskiem";
  return c.closed_by_name || "a member";
}

/** The line a closed card says: "₦150 came back · closed by you, 10:16". */
export function closedWords(c: LeakCard, me?: string, now = new Date()): string {
  const s = c.status ?? "open";
  if (s === "open") return "";
  if (s === "resolved") return "Closed by itself: the cause went away (the money was matched or the invoice paid).";
  const how = s === "recovered" ? `${naira(c.recovered_kobo ?? 0)} came back` : leakStatus(s).label;
  const who = closer(c, me);
  const when = c.closed_at ? expenseWhen(c.closed_at, now).replace(/^Today, /, "") : "";
  if (!who) return how;
  return `${how} · closed by ${who}${when ? `, ${when}` : ""}`;
}

/** Whether the close can still be undone: closed by a person, under 24
 * hours ago. */
export function canUndo(c: LeakCard, now = new Date()): boolean {
  const s = c.status ?? "open";
  if (s === "open" || s === "resolved" || !c.closed_at) return false;
  const at = Date.parse(c.closed_at);
  return Number.isFinite(at) && now.getTime() - at < UNDO_MS;
}

/** The card after Money's close or reopen answered with the leak. */
export function cardFromLeak(c: LeakCard, l: MoneyLeak): LeakCard {
  return {
    ...c,
    amount_kobo: l.amount_kobo,
    detail: l.detail,
    status: l.status,
    recovered_kobo: l.recovered_kobo,
    assigned_to: l.assigned_to,
    closed_at: l.closed_at,
    closed_by: l.closed_by,
    closed_by_name: l.closed_by === c.closed_by ? c.closed_by_name : undefined,
  };
}

/** The line for the leaks past the first three: "4 more leaks found". */
export const moreTitle = (c: LeakCard) => `${c.more} more ${c.more === 1 ? "leak" : "leaks"} found`;
export const moreLine = (c: LeakCard) => `${naira(c.amount_kobo)} in all. They are on Money, with the others.`;
