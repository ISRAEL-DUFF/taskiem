// The expense and spending cards of the Taskiem chat (api/chat_expense.go,
// api/chat_spending.go): a spend said in words, checked and saved there,
// and "what did I spend this month?" as bars by label.

import { channelWords } from "./invoices";
import { naira } from "./invoices";
import type { LabelsView } from "./treat";

/** An expense card as the chat keeps it (kind expense). */
export interface ExpenseCard {
  amount_kobo: number;
  what: string;
  vendor?: string;
  label: string;
  label_id?: string;
  /** The account it was paid from: cash, or such as gtbank/current. */
  channel: string;
  occurred_at: string;
  state: "draft" | "saved";
  entry_id?: string;
}

/** An expense card's JSON, or undefined when it cannot be read. */
export function parseExpense(text: string): ExpenseCard | undefined {
  try {
    const v = JSON.parse(text) as ExpenseCard;
    return typeof v.amount_kobo === "number" && typeof v.state === "string" ? v : undefined;
  } catch {
    return undefined;
  }
}

/** The save's path for a card. */
export const expenseSavePath = (id: string) => `/v1/taskiem-chat/expenses/${encodeURIComponent(id)}/save`;

/** An account as the card names it: Cash, Gtbank (current). */
export const accountName = (channel: string) => channelWords(channel || "cash");

/** Lagos day of a time, as 2026-12-10. */
export function lagosDay(iso: string | Date): string {
  const d = typeof iso === "string" ? new Date(iso) : iso;
  return new Date(d.getTime() + 3600_000).toISOString().slice(0, 10);
}

/** When it was, as the card says it: "Today, 10:20", "Yesterday, 18:05",
 * "8 Dec, 09:00" (Lagos time). */
export function expenseWhen(iso: string, now = new Date()): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const clock = new Date(d.getTime() + 3600_000).toISOString().slice(11, 16);
  const day = lagosDay(d);
  const today = lagosDay(now);
  const yesterday = lagosDay(new Date(now.getTime() - 86400_000));
  if (day === today) return `Today, ${clock}`;
  if (day === yesterday) return `Yesterday, ${clock}`;
  const t = new Date(`${day}T12:00:00Z`);
  return `${t.toLocaleDateString("en-GB", { day: "numeric", month: "short", timeZone: "UTC" })}, ${clock}`;
}

/** The same Lagos clock time on another day, as RFC 3339. */
export function onDay(iso: string, day: string): string {
  const d = new Date(iso);
  const clock = Number.isNaN(d.getTime()) ? "12:00:00" : new Date(d.getTime() + 3600_000).toISOString().slice(11, 19);
  return new Date(`${day}T${clock}+01:00`).toISOString().replace(".000Z", "Z");
}

/** A label to choose in Change: the business's own (id), or the new one
 * from the words (no id). */
export interface LabelChoice {
  name: string;
  id?: string;
  isNew: boolean;
}

/** The labels Change offers: the card's (new when the business does not
 * have it), what fits what was bought, then the most used; each once. */
export function labelChoices(card: Pick<ExpenseCard, "label" | "label_id">, view?: LabelsView, max = 8): LabelChoice[] {
  const out: LabelChoice[] = [];
  const seen = new Set<string>();
  const add = (name: string, id?: string) => {
    const key = name.trim().toLowerCase();
    if (!key || seen.has(key) || out.length >= max) return;
    seen.add(key);
    out.push({ name, id, isNew: !id });
  };
  add(card.label, card.label_id);
  for (const s of view?.suggestions ?? []) if (s.label_id) add(s.name, s.label_id);
  for (const l of view?.labels ?? []) if (!l.merged_into) add(l.name, l.id);
  return out;
}

/** The accounts Paid from offers: Cash, then those already used (the
 * Money page's add-entry form's), and the card's own. */
export function accountChoices(known: readonly string[], current: string): string[] {
  const out = ["cash"];
  for (const c of [...known, current]) if (c && !out.includes(c)) out.push(c);
  return out;
}

/** What Save sends: what Change set, against the card as it came. */
export function saveBody(was: ExpenseCard, now: ExpenseCard): Record<string, string> {
  const body: Record<string, string> = {};
  if (now.label_id !== was.label_id || now.label !== was.label) {
    if (now.label_id) body.label_id = now.label_id;
    else body.label = now.label;
  }
  if (now.channel !== was.channel) body.channel = now.channel;
  if (now.occurred_at !== was.occurred_at) body.occurred_at = now.occurred_at;
  return body;
}

/** One bar of the spending card. */
export interface SpendingBar {
  name: string;
  kobo: number;
  bought_to_sell_kobo: number;
  bought_to_keep_kobo: number;
  running_costs_kobo: number;
  other?: boolean;
}

/** The spending card as the chat keeps it (kind spending). */
export interface SpendingChart {
  title: string;
  period: string;
  from: string;
  to: string;
  total_kobo: number;
  bought_to_sell_kobo: number;
  bought_to_keep_kobo: number;
  running_costs_kobo: number;
  labels: SpendingBar[];
}

/** A spending card's JSON, or undefined when it cannot be read. */
export function parseSpending(text: string): SpendingChart | undefined {
  try {
    const v = JSON.parse(text) as SpendingChart;
    return Array.isArray(v.labels) && typeof v.total_kobo === "number" ? v : undefined;
  } catch {
    return undefined;
  }
}

/** Each bar's length against the biggest (0 to 1), and the part of it
 * that was bought (to sell or make with, to keep): the rest is running
 * costs, drawn lighter. */
export function spendingBars(bars: readonly SpendingBar[]): { width: number; bought: number }[] {
  const most = Math.max(0, ...bars.map((b) => b.kobo));
  return bars.map((b) => ({
    width: most > 0 ? Math.max(b.kobo / most, b.kobo > 0 ? 0.02 : 0) : 0,
    bought: b.kobo > 0 ? Math.min(1, (b.bought_to_sell_kobo + b.bought_to_keep_kobo) / b.kobo) : 0,
  }));
}

/** "₦702,000 to sell or make with · ₦0 to keep · ₦584,500 running". */
export const spendingSplit = (c: Pick<SpendingChart, "bought_to_sell_kobo" | "bought_to_keep_kobo" | "running_costs_kobo">) =>
  `${naira(c.bought_to_sell_kobo)} to sell or make with · ${naira(c.bought_to_keep_kobo)} to keep · ${naira(c.running_costs_kobo)} running`;

/** Money's spending for the card's period (Money's overview, its days). */
export const spendingLink = (c: Pick<SpendingChart, "from" | "to">) =>
  `/money?${new URLSearchParams({ period: "custom", from: c.from, to: c.to })}#spending-h`;
