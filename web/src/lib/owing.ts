// Debtors (docs/spec/app-finishing-touches.md, items 2 and 3;
// api/debtors.go): what a customer owes said as the founder's drawings say
// it, the same words as the phone app's owing.dart.

import { atClock, clockWords, lagosNow } from "./due";
import { naira } from "./invoices";

/** A customer who owes (GET /v1/debtors, /v1/debtors/search). */
export interface Debtor {
  customer_id: string;
  name: string;
  phone?: string;
  email?: string;
  book?: string;
  owed_kobo: number;
  open: number;
  oldest_due?: string;
  /** The time of that day (HH:MM, Lagos); left out for its end. */
  oldest_time?: string;
  /** Past its due day, or the time of it (days_late is then 0). */
  late?: boolean;
  days_late: number;
  due_soon: boolean;
  credit_kobo: number;
  score?: number;
  /** In a search, found outside the book: a linked business, a customer who chatted, or someone saved; customer_id is then a ref a payment takes. */
  from?: "link" | "chat" | "saved";
}

export interface DebtorsList {
  debtors: Debtor[];
  total_kobo: number;
  merges: { a: Debtor; b: Debtor; why: string }[];
  can_merge: boolean;
}

/** One invoice a payment pays, or would (POST /v1/debtors/payment-plan). */
export interface PlannedPart {
  invoice_id: string;
  number: string;
  description: string;
  due_on?: string;
  /** The time of that day (HH:MM, Lagos); left out for its end. */
  due_time?: string;
  /** Past its due day, or the time of it (days_late is then 0). */
  late?: boolean;
  days_late: number;
  due_kobo: number;
  pays_kobo: number;
  full: boolean;
}

export interface PaymentPlan {
  customer_id: string;
  amount_kobo: number;
  owed_kobo: number;
  parts: PlannedPart[];
  open: PlannedPart[];
  left_kobo: number;
  credit_kobo: number;
}

/** A `debtors` card's body: what was owed when asked. */
export interface DebtorsCard {
  total_kobo: number;
  count: number;
}

/** A `debt_paid` card's body: a payment recorded. */
export interface DebtPaidCard {
  entry_id: string;
  customer_id: string;
  name: string;
  amount_kobo: number;
  how: string;
  parts: { invoice_id: string; number: string; amount_kobo: number; paid: boolean }[];
  owed_kobo: number;
  credit_kobo: number;
  /** Taken back since, as the chat was read. */
  undone?: boolean;
}

export function parseDebtors(text: string): DebtorsCard | null {
  try {
    const j = JSON.parse(text) as Partial<DebtorsCard>;
    return typeof j === "object" && j ? { total_kobo: j.total_kobo ?? 0, count: j.count ?? 0 } : null;
  } catch {
    return null;
  }
}

export function parseDebtPaid(text: string): DebtPaidCard | null {
  try {
    const j = JSON.parse(text) as DebtPaidCard;
    return typeof j === "object" && j && j.entry_id ? { ...j, how: j.how || "cash", parts: j.parts ?? [] } : null;
  } catch {
    return null;
  }
}

/** "1 debt", "3 debts". */
export const debtsWords = (n: number) => (n === 1 ? "1 debt" : `${n} debts`);

const DAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

/** A due date as said: today, tomorrow, the weekday within the week, else
 * "20 Dec"; the days Lagos's. */
export function dueDay(on: string, now: Date = new Date()): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(on);
  if (!m) return on;
  const d = new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3])));
  const days = Math.round((d.getTime() - Date.parse(`${lagosNow(now).toISOString().slice(0, 10)}T00:00:00Z`)) / 86400000);
  if (days === 0) return "today";
  if (days === 1) return "tomorrow";
  if (days > 1 && days < 7) return DAYS[d.getUTCDay()] ?? on;
  return `${d.getUTCDate()} ${MONTHS[d.getUTCMonth()]}`;
}

/** Past its due day, or the time of it a debt is due by. */
export const isLate = (d: Pick<Debtor, "days_late" | "late">) => d.days_late > 0 || d.late === true;

const capital = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

/** How late, or when due soon: "38 days late", "late since 5:00 pm", "due Fri"; "" otherwise. */
export function lateWords(d: Debtor, now: Date = new Date()): string {
  if (d.days_late > 0) return d.days_late === 1 ? "1 day late" : `${d.days_late} days late`;
  if (isLate(d)) return `late since ${clockWords(d.oldest_time)}`;
  if (d.due_soon && d.oldest_due) return `due ${dueDay(d.oldest_due, now)}${atClock(d.oldest_time)}`;
  return "";
}

/** "Owes ₦55,000 · 1 debt", then how late. */
const FROM_WORDS = { link: "A linked business", chat: "Chatted with you", saved: "Saved" } as const;

export function owesLine(d: Debtor, now: Date = new Date()): string {
  // Found outside the book: where, as the chat's pick says it.
  if (d.from) return FROM_WORDS[d.from];
  if (d.owed_kobo <= 0) return d.credit_kobo > 0 ? `Owes nothing · ${naira(d.credit_kobo)} credit` : "Owes nothing";
  const late = lateWords(d, now);
  return [`Owes ${naira(d.owed_kobo)}`, debtsWords(d.open), late].filter(Boolean).join(" · ");
}

/** The card's line under a name: how late, or how many debts. */
export function rowLine(d: Debtor, now: Date = new Date()): string {
  const late = lateWords(d, now);
  if (isLate(d)) return capital(late);
  if (!d.oldest_due) return debtsWords(d.open);
  // One debt says when alone ("Today, 5:00 pm", "Due 30 Dec"); several, how many first.
  const when = `${dueDay(d.oldest_due, now)}${atClock(d.oldest_time)}`;
  if (d.open !== 1) return `${debtsWords(d.open)} · due ${when}`;
  return clockWords(d.oldest_time) ? capital(when) : `Due ${when}`;
}

/** The tone of what a customer owes: late, due soon, or plain. */
export const owesTone = (d: Debtor): "late" | "soon" | "" => (isLate(d) ? "late" : d.due_soon ? "soon" : "");

/** An invoice a payment pays, under its number: "due 4 Dec · 13 days late". */
export function partLine(p: PlannedPart, now: Date = new Date()): string {
  return [p.due_on ? `due ${dueDay(p.due_on, now)}${atClock(p.due_time)}` : "", p.days_late > 0 ? (p.days_late === 1 ? "1 day late" : `${p.days_late} days late`) : p.late ? "late" : ""].filter(Boolean).join(" · ");
}

/** An account's name as typed for a transfer ("GTBank shop") as the money
 * log keeps one (moneylog.ValidChannel): small letters, a space a dash;
 * null when it cannot be one. The phone app's accountChannel. */
export function accountChannel(typed: string): string | null {
  const c = typed.trim().toLowerCase().replace(/\s+/g, "-");
  return /^[a-z0-9][a-z0-9_.-]{0,40}(\/[a-z0-9][a-z0-9_.-]{0,40})?$/.test(c) ? c : null;
}

/** The names the picker chose, by customer id: a form sends the id, and
 * what was asked is shown by name. */
export const pickedNames = new Map<string, string>();

/** A form's value as the person reads it. */
export const shownValue = (f: { picker?: string }, v: string) => (f.picker === "customer" ? (pickedNames.get(v) ?? v) : v);

/** Told when a sheet recorded a payment, merged or reminded: the Taskiem
 * chat reads itself again, a Debtors card its list. */
export const OWING_CHANGED = "taskiem:owing-changed";
export const owingChanged = () => window.dispatchEvent(new Event(OWING_CHANGED));

/** Under the Debtors total: "48 customers · 12 late". */
export function owedSub(count: number, late: number): string {
  return [count === 1 ? "1 customer" : `${count} customers`, late > 0 ? `${late} late` : ""].filter(Boolean).join(" · ");
}

/** The Debtors card folded: "Debtors · ₦1,284,500 · 48 customers". */
export function foldedLine(total_kobo: number, count: number): string {
  return `Debtors · ${naira(total_kobo)} · ${count === 1 ? "1 customer" : `${count} customers`}`;
}

/** The Debtors page's chips. */
export type OwedChip = "all" | "late" | "soon" | "big";

/** Whether digits typed (at least one) are in a phone number, shown whole or
 * with its middle hidden ("+234•••4567"): a whole number typed is that one
 * when the digits still shown are its own. */
export function phoneMatches(shown: string, typed: string): boolean {
  const all = shown.replace(/\D/g, "");
  if (all.includes(typed.replace(/^0/, ""))) return true;
  if (!shown.includes("•")) return false;
  const [head = "", tail = ""] = shown.split(/•+/).map((x) => x.replace(/\D/g, ""));
  const whole = typed.replace(/^0(?=\d{10}$)/, "234");
  return tail.length >= 3 && whole.length >= 10 && whole.endsWith(tail) && (whole.startsWith(head) || whole.length === 10);
}

/** Who a search and a chip leave, in the order shown: the server's (late
 * first, then biggest), or biggest first. A search matches a name, or the
 * digits of a phone number. */
export function owedFilter(list: Debtor[], search: string, chip: OwedChip): Debtor[] {
  const q = search.trim().toLowerCase();
  const digits = q.replace(/\D/g, "");
  const found = list.filter((d) => {
    if (chip === "late" && !isLate(d)) return false;
    if (chip === "soon" && !d.due_soon) return false;
    if (!q) return true;
    if (d.name.toLowerCase().includes(q)) return true;
    return digits.length > 0 && phoneMatches(d.phone ?? "", digits);
  });
  return chip === "big" ? [...found].sort((a, b) => b.owed_kobo - a.owed_kobo) : found;
}

const FOLDED_KEY = "taskiem.owing.folded";

/** The messages whose card is folded, as kept; [] when none or unreadable. */
function foldedIds(): string[] {
  try {
    const kept = JSON.parse(localStorage.getItem(FOLDED_KEY) ?? "[]") as unknown;
    return Array.isArray(kept) ? kept.filter((x): x is string => typeof x === "string") : [];
  } catch {
    return [];
  }
}

/** Whether the Debtors card in a message is folded, as kept in this
 * browser. Without storage, every card is open. */
export const isFolded = (id: string): boolean => foldedIds().includes(id);

/** Keep the card in a message folded, or open again (the last 200 kept). */
export function setFolded(id: string, folded: boolean): void {
  const ids = foldedIds().filter((x) => x !== id);
  if (folded) ids.push(id);
  try {
    localStorage.setItem(FOLDED_KEY, JSON.stringify(ids.slice(-200)));
  } catch {
    // no storage: open each time
  }
}
