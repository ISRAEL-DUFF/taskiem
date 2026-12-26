// What POS terminals paid straight into the business's account with their
// company (OPay, Moniepoint; docs/spec/reconciliation-plan.md, R2;
// /v1/money/terminal-days): each sale lands by itself, so there is no
// payout, and "I didn't get this" is said of a sale. Words and figures
// only; the pages are pages/MoneyTerminals.tsx, and the app says the same
// (mobile/lib/chat/terminals_page.dart).
import { dateLabel, naira } from "./invoices";
import { payoutDay, type PayoutSource } from "./payouts";

export const TERMINAL_DAYS_PATH = "/v1/money/terminal-days";
export const TERMINAL_SALES_PATH = "/v1/money/terminal-sales";

export interface TerminalDay {
  /** The day in Lagos: "2026-12-23". */
  day: string;
  channel: string;
  name: string;
  sales: number;
  sales_kobo: number;
  withdrawals: number;
  withdrawn_kobo: number;
  fee_kobo: number;
  taken_kobo: number;
  reached_kobo: number;
  /** Those whose charge the company did not say. */
  untold: number;
  pending: number;
  missing: number;
}

export interface TerminalSale {
  entry_id: string;
  channel: string;
  name: string;
  kind: "pos_sale" | "pos_withdrawal";
  status: "settled" | "pending";
  reference: string;
  terminal?: string;
  terminal_name?: string;
  method?: "card" | "transfer" | "wallet" | "ussd" | "qr" | "other";
  amount_kobo: number;
  fee_kobo?: number;
  reached_kobo?: number;
  occurred_at: string;
  missing_at?: string;
  missing_by?: string;
  ask?: string;
}

export interface TerminalDays {
  days: TerminalDay[];
  next: string;
  sources: PayoutSource[];
}

export interface TerminalDayOne {
  day: TerminalDay;
  sales: TerminalSale[];
}

export const terminalDaysPath = (before?: string) => (before ? `${TERMINAL_DAYS_PATH}?${new URLSearchParams({ before })}` : TERMINAL_DAYS_PATH);
export const terminalDayPath = (day: string, channel: string) => `${TERMINAL_DAYS_PATH}/${encodeURIComponent(day)}?${new URLSearchParams({ channel })}`;
/** Its page. */
export const terminalDayLink = (d: { day: string; channel: string }) => `/money/payouts/terminals/${encodeURIComponent(d.day)}?${new URLSearchParams({ channel: d.channel })}`;

const list = (names: string[]) => (names.length < 2 ? (names[0] ?? "") : `${names.slice(0, -1).join(", ")} and ${names.at(-1)}`);

const many = (n: number, one: string) => `${n} ${one}${n === 1 ? "" : "s"}`;

/** "OPay", or "OPay and Moniepoint". */
export function terminalNames(days: { name: string }[]): string {
  return list([...new Set(days.map((d) => d.name))].sort());
}

/** The terminals a company did not give all the sales of, when there are
 * any. */
export const unreadTerminalsLine = (s: PayoutSource) => (s.terminals.length === 0 || s.failing ? "" : `${s.name} did not give Taskiem all the sales of ${list(s.terminals)} lately, so one it did not tell us of may be missing here.`);

/** Since when no new sales are heard from a company not connected now. */
export function goneTerminalsLine(s: PayoutSource): string {
  if (s.connected) return "";
  const day = payoutDay(s.last_ok_at ?? "");
  return `${s.name} is not connected now, so new sales on its terminals do not show here.${day && ` Taskiem last heard from it on ${day}.`}`;
}

/** The section's title: "Into your OPay account". */
export const terminalTitle = (days: { name: string }[]) => `Into your ${terminalNames(days)} account${new Set(days.map((d) => d.name)).size > 1 ? "s" : ""}`;

/** "23 Dec 2026 · 14 sales · 2 cash withdrawals". */
export const terminalDayLine = (d: TerminalDay) =>
  [dateLabel(d.day), d.sales > 0 ? many(d.sales, "sale") : "", d.withdrawals > 0 ? many(d.withdrawals, "cash withdrawal") : "", d.sales + d.withdrawals === 0 ? `${d.pending} not finished` : ""].filter(Boolean).join(" · ");

/** How a day stands, in a word or two. */
export function terminalDayState(d: TerminalDay): { label: string; tone: "ok" | "danger" | "muted" } {
  if (d.missing > 0) return { label: `${d.missing} you didn't get`, tone: "danger" };
  if (d.sales + d.withdrawals === 0) return { label: "Not finished", tone: "muted" };
  if (d.untold > 0) return { label: "Before charges", tone: "muted" };
  return { label: "Paid in", tone: "ok" };
}

/** What a day says at the top of its page. */
export function terminalDayHead(d: TerminalDay): string {
  const n = d.sales + d.withdrawals;
  if (n === 0) return `${d.name} does not say any of these is finished yet.`;
  if (d.untold === n) return `${d.name} pays each sale straight into your ${d.name} account. It does not tell Taskiem its charges or when each one lands, so check this against your ${d.name} app.`;
  const said = `${d.name} says it paid these into your ${d.name} account.`;
  return d.untold > 0 ? `${said} It did not say its charge on ${d.untold} of them, so a little less may have reached you.` : said;
}

/** What is not in the figures. */
export const terminalPendingLine = (d: TerminalDay) => (d.pending === 0 ? "" : d.pending === 1 ? "1 is not finished yet, and is not counted here." : `${d.pending} are not finished yet, and are not counted here.`);

const METHODS: Record<string, string> = { card: "Card", transfer: "Transfer", wallet: "Wallet", ussd: "USSD", qr: "QR code" };

/** How the customer paid: "Card"; "" when it is not known. */
export const saleMethod = (s: TerminalSale) => METHODS[s.method ?? ""] ?? "";

/** The time in Lagos: "14:10". */
export const saleTime = (at: string) => (Number.isNaN(Date.parse(at)) ? "" : new Date(Date.parse(at) + 3_600_000).toISOString().slice(11, 16));

export const saleTitle = (s: TerminalSale) => (s.kind === "pos_withdrawal" ? "Cash withdrawal" : saleMethod(s) || "Sale");

/** The terminal, as the business calls it. */
export const saleTerminal = (s: TerminalSale) => s.terminal_name || (s.terminal ? `Terminal ${s.terminal}` : "");

/** Its line in a day: "14:10 · Counter 1 · PAY-1". */
export const saleLine = (s: TerminalSale) => [saleTime(s.occurred_at), saleTerminal(s), s.reference].filter(Boolean).join(" · ");

export function saleState(s: TerminalSale): { label: string; tone: "ok" | "danger" | "warn" | "muted" } {
  if (s.missing_at) return { label: "You didn't get it", tone: "danger" };
  if (s.status === "pending") return { label: "Not finished", tone: "warn" };
  return s.reached_kobo === undefined ? { label: "Approved", tone: "ok" } : { label: "Paid in", tone: "ok" };
}

/** What a sale says at the top of its page. */
export function saleHead(s: TerminalSale): string {
  const day = payoutDay(s.occurred_at);
  if (s.missing_at) return `${s.name} says this went through on ${day}. You said it did not reach your ${s.name} account.`;
  if (s.status === "pending") return `${s.name} does not say this is finished. It was started on ${day}.`;
  if (s.reached_kobo === undefined) return `${s.name} approved this on ${day}. It pays each sale straight into your ${s.name} account.`;
  return `${s.name} says ${naira(s.reached_kobo)} of this reached your ${s.name} account on ${day}.`;
}

/** Someone may say it did not arrive: the company says it went through. */
export const saleCanBeMissing = (s: TerminalSale) => s.status === "settled" && !s.missing_at;

/** Something to take to the company. */
export const saleToAsk = (s: TerminalSale) => !!s.missing_at || s.status === "pending";
