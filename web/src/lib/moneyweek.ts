// The weekly money card of the Taskiem chat (api/chat_money_week.go) and
// Your accountant in Money's settings (api/money_accountant.go): last
// week's money on Monday, the statement as a PDF, and the chosen files
// emailed to the accountant.

import { naira } from "./invoices";
import type { TaskiemMessage } from "./taskiemchat";

/** The weekly card as the chat keeps it (kind money_week). */
export interface MoneyWeekCard {
  /** The Monday and the Sunday, as 2026-12-01. */
  from: string;
  to: string;
  in_kobo: number;
  out_kobo: number;
  invoices_paid: number;
  invoices_paid_kobo: number;
  fees_kobo: number;
  not_explained: number;
  not_explained_kobo: number;
  leaks: number;
  leaks_kobo: number;
}

/** A weekly card's JSON, or undefined when it cannot be read. */
export function parseMoneyWeek(text: string): MoneyWeekCard | undefined {
  try {
    const v = JSON.parse(text) as Partial<MoneyWeekCard>;
    if (typeof v.from !== "string" || typeof v.to !== "string" || typeof v.in_kobo !== "number" || typeof v.out_kobo !== "number") return undefined;
    const n = (x: unknown) => (typeof x === "number" ? x : 0);
    return {
      from: v.from,
      to: v.to,
      in_kobo: v.in_kobo,
      out_kobo: v.out_kobo,
      invoices_paid: n(v.invoices_paid),
      invoices_paid_kobo: n(v.invoices_paid_kobo),
      fees_kobo: n(v.fees_kobo),
      not_explained: n(v.not_explained),
      not_explained_kobo: n(v.not_explained_kobo),
      leaks: n(v.leaks),
      leaks_kobo: n(v.leaks_kobo),
    };
  } catch {
    return undefined;
  }
}

const MONTHS = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];

function dayMonth(day: string): [number, string] {
  const [, m, d] = day.split("-").map(Number);
  return [d ?? 0, MONTHS[(m ?? 1) - 1] ?? ""];
}

/** A week in words: "1 to 7 December", "30 November to 6 December". */
export function weekWords(from: string, to: string): string {
  const [a, am] = dayMonth(from);
  const [b, bm] = dayMonth(to);
  return am === bm ? `${a} to ${b} ${bm}` : `${a} ${am} to ${b} ${bm}`;
}

/** A count with its money: "14 · ₦1,120,000"; "None" when there is none. */
export function countMoney(n: number, kobo: number): string {
  return n === 0 && kobo === 0 ? "None" : `${n} · ${naira(kobo)}`;
}

/** The card's rows, as the demo draws them. */
export function weekRows(c: MoneyWeekCard): { label: string; value: string }[] {
  return [
    { label: "Invoices paid", value: countMoney(c.invoices_paid, c.invoices_paid_kobo) },
    { label: "Fees", value: naira(c.fees_kobo) },
    { label: "Not explained", value: countMoney(c.not_explained, c.not_explained_kobo) },
    { label: "Leaks found", value: countMoney(c.leaks, c.leaks_kobo) },
  ];
}

/** The week's statement (the money log as a PDF), as Transactions downloads it. */
export const weekStatementPath = (c: Pick<MoneyWeekCard, "from" | "to">) =>
  `/v1/money/exports/log?${new URLSearchParams({ from: c.from, to: c.to, format: "pdf" })}`;

/** The file the statement is kept as. */
export const weekStatementName = (c: Pick<MoneyWeekCard, "from" | "to">) => `statement-${c.from}-to-${c.to}.pdf`;

// --- Your accountant ---

export const ACCOUNTANT_PATH = "/v1/money/accountant";
export const ACCOUNTANT_SEND_PATH = "/v1/money/accountant/send";

export type AccountantFile = "statement" | "log" | "invoices" | "journal";

/** The files, in their order, as Money's settings and the sheet name them. */
export const ACCOUNTANT_FILES: { key: AccountantFile; label: string }[] = [
  { key: "statement", label: "Statement (PDF)" },
  { key: "log", label: "Money log (CSV)" },
  { key: "invoices", label: "Invoices (CSV)" },
  { key: "journal", label: "Accounting journal (CSV)" },
];

/** Your accountant, as GET /v1/money/accountant answers. */
export interface Accountant {
  name: string;
  email: string;
  files: AccountantFile[];
  saved: boolean;
}

/** What a send answers. */
export interface AccountantSent {
  name: string;
  email: string;
  files: string[];
  messages: TaskiemMessage[];
}

/** A file switched on or off, kept in the files' order. */
export function toggleFile(files: AccountantFile[], key: AccountantFile, on: boolean): AccountantFile[] {
  const set = new Set(files);
  if (on) set.add(key);
  else set.delete(key);
  return ACCOUNTANT_FILES.map((f) => f.key).filter((k) => set.has(k));
}

/** Whether an email looks like one address (the server checks it again). */
export const emailLooksRight = (email: string) => /^[^\s@<>",]+@[^\s@<>",]+\.[^\s@<>",]+$/.test(email.trim());

/** Why the accountant cannot be saved or sent to as it is, or "". */
export function accountantProblem(a: Pick<Accountant, "name" | "email" | "files">): string {
  if (!a.name.trim()) return "Write your accountant's name.";
  if (!emailLooksRight(a.email)) return "Write your accountant's email, like bola@example.com.";
  if (a.files.length === 0) return "Choose at least one file.";
  return "";
}

/** Whether what the sheet shows differs from what is saved: then it is saved first. */
export function accountantChanged(saved: Accountant | undefined, now: Pick<Accountant, "name" | "email" | "files">): boolean {
  if (!saved?.saved) return true;
  return (
    saved.name !== now.name.trim().replace(/\s+/g, " ") ||
    saved.email !== now.email.trim() ||
    saved.files.join(",") !== now.files.join(",")
  );
}

/** The notice once the files went. */
export const emailedWords = (name: string) => `Emailed to ${name}`;
