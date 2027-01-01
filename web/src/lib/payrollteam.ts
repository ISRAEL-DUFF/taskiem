// Staff and pay from Taskiem (P4b-2, docs/spec/chat-pay-people.md):
// Payroll → Team, adding someone with their bank account checked,
// changing their pay or details, a changed salary account held for a
// second approver, Payroll → Account changes, and a staff member's own
// My pay. Payrolla keeps the pay and the accounts; Taskiem shows them and
// keeps none.

import { amountKobo } from "./intents";

export interface TeamBank {
  bank: string;
  bank_code: string;
  account_name: string;
  last4: string;
}

export type ChangeVia = "in_taskiem" | "by_employee" | "in_payrolla";

/** A salary account change waiting for an approver. */
export interface BankChange {
  id: string;
  employee_id: string;
  employee?: string;
  bank: string;
  account_name: string;
  last4: string;
  via: ChangeVia;
  asked_by?: string;
  mine: boolean;
  /** Mine, and I am the company's only approver: I may approve it. */
  only_approver?: boolean;
  requested_at: string;
}

export interface TeamPay {
  gross_kobo: number;
  basic_kobo: number;
  housing_kobo: number;
  transport_kobo: number;
  pensionable: boolean;
  from: string;
}

/** Someone in Payrolla, as Payroll → Team shows them. */
export interface TeamMember {
  id: string;
  name: string;
  first_name: string;
  last_name: string;
  email?: string;
  phone?: string;
  department?: string;
  start_date?: string;
  status: "active" | "inactive" | "left";
  bank: TeamBank | null;
  pay?: TeamPay;
  waiting_change: BankChange | null;
  staff: { user_id: string; name: string } | null;
}

export interface TeamMay {
  prepare: boolean;
  approve: boolean;
  see_pay: boolean;
}

export interface TeamStaff {
  user_id: string;
  name: string;
  email?: string;
  phone?: string;
  /** The employee they look to be: on payroll already, linked to nobody. */
  on_payroll?: { employee_id: string; name: string; by: "email" | "phone" | "name" };
}

/** Why a staff member is not simply added: they look to be on payroll. */
export function onPayrollWords(o: NonNullable<TeamStaff["on_payroll"]>): string {
  return `Looks like ${o.name}, already on payroll (same ${o.by}). An owner links them under Staff in Payrolla.`;
}

/** GET /v1/payroll/team. */
export interface TeamView {
  team: TeamMember[];
  staff: TeamStaff[];
  may: TeamMay;
  connection: string;
}

/** GET /v1/payroll/bank-changes. */
export interface BankChangesView {
  changes: BankChange[];
  may: TeamMay;
}

/** GET /v1/payroll/me. */
export interface MyPay {
  linked: boolean;
  me?: { name: string; phone?: string; status: string; bank: TeamBank | null; waiting_change: BankChange | null };
}

export interface PayrollBank {
  code: string;
  name: string;
}

/** POST /v1/payroll/me/bank-change. */
export interface MyCodeSent {
  challenge: { challenge_id: string; channel: string; destination_hint?: string; expires_at: string };
  account_name: string;
  last4: string;
  bank: string;
  sent_to: string;
}

/** Whether a live stream's event says a change on this list was decided
 * (anywhere: another approver, a chat app, Payrolla), so the list reads
 * it again (payroll_bank_change {change_id}; nothing else, no account). */
export function bankChangeDecided(e: { type: string; change_id?: string }, ids: readonly string[]): boolean {
  return e.type === "payroll_bank_change" && !!e.change_id && ids.includes(e.change_id);
}

/** Whether a live stream's event closes the sheet open on [open] with
 * "decided elsewhere": not while this page's own approve or reject of it
 * ([deciding]) is on its way or just answered, when it is that one's own
 * echo and the list only reads again. */
export function bankChangeElsewhere(e: { type: string; change_id?: string }, open: string | undefined, deciding: string | undefined): boolean {
  return e.type === "payroll_bank_change" && !!e.change_id && e.change_id === open && e.change_id !== deciding;
}

/** "••6789". */
export const masked = (last4: string) => `••${last4}`;

/** "Guaranty Trust Bank ••6789". */
export const bankLine = (b: Pick<TeamBank, "bank" | "last4"> | null | undefined) => (b ? `${b.bank} ${masked(b.last4)}` : "No account yet");

/** How a change was asked for, in words. */
export function viaWords(c: Pick<BankChange, "via" | "asked_by">): string {
  switch (c.via) {
    case "in_taskiem":
      return c.asked_by ? `Asked by ${c.asked_by} in Taskiem` : "Asked in Taskiem";
    case "by_employee":
      return "Asked by the employee";
    default:
      return "Asked in Payrolla";
  }
}

/** A person's line on Team: their department, their account, and
 * whether they left or have a change waiting. */
export function memberSub(m: TeamMember): string {
  const parts = [m.department ?? "", bankLine(m.bank)];
  if (m.status === "left") parts.push("Has left");
  if (m.waiting_change) parts.push("Account change waiting");
  return parts.filter(Boolean).join(" · ");
}

/** Today as YYYY-MM-DD, in the browser's own day. */
export function today(now = new Date()): string {
  const p = (n: number) => String(n).padStart(2, "0");
  return `${now.getFullYear()}-${p(now.getMonth() + 1)}-${p(now.getDate())}`;
}

/** A full name split for Payrolla: the last word is the last name. */
export function splitName(full: string): { first: string; last: string } {
  const words = full.trim().split(/\s+/).filter(Boolean);
  if (words.length < 2) return { first: words[0] ?? "", last: "" };
  return { first: words.slice(0, -1).join(" "), last: words[words.length - 1] ?? "" };
}

/** A 10-digit account number as typed (spaces and dashes allowed). */
export const accountDigits = (s: string) => s.replace(/[\s-]/g, "");
export const isAccountNumber = (s: string) => /^\d{10}$/.test(accountDigits(s));

/** The Add someone form, as typed. */
export interface AddForm {
  first: string;
  last: string;
  phone: string;
  email: string;
  start: string;
  department: string;
  gross: string;
  basic: string;
  housing: string;
  transport: string;
  pensionable: boolean;
  bankCode: string;
  account: string;
  staffUser?: string;
}

export const emptyAdd = (): AddForm => ({
  first: "",
  last: "",
  phone: "",
  email: "",
  start: today(),
  department: "",
  gross: "",
  basic: "",
  housing: "",
  transport: "",
  pensionable: true,
  bankCode: "",
  account: "",
});

const optKobo = (s: string) => (s.trim() ? payKobo(s) : 0);

/** The most a month's pay can be, as the server has it (payMax). */
const PAY_MAX = 100_000_000_00;

/** An amount typed for pay: "80,000", and "80k" as the chat takes it. */
const payKobo = (s: string) => amountKobo(s.replace(/\s/g, ""));

/** The pay as typed, in kobo, or what is wrong with it. */
export function payOf(f: Pick<AddForm, "gross" | "basic" | "housing" | "transport">): { gross: number; basic: number; housing: number; transport: number } | string {
  const gross = payKobo(f.gross);
  if (!(gross > 0)) return "Give their monthly pay.";
  if (gross > PAY_MAX) return "The monthly pay can be ₦100,000,000 at most.";
  const [basic, housing, transport] = [optKobo(f.basic), optKobo(f.housing), optKobo(f.transport)];
  if ([basic, housing, transport].some((n) => Number.isNaN(n))) return "Basic, housing and transport are amounts, like 150,000.";
  if (basic + housing + transport > gross) return "Basic, housing and transport can't add up to more than the monthly pay.";
  return { gross, basic, housing, transport };
}

/** What is missing or wrong in the Add someone form, or "". */
export function addProblem(f: AddForm): string {
  if (!f.first.trim() || !f.last.trim()) return "Give their first and last names.";
  if (!f.phone.trim() && !f.email.trim()) return "Give a phone number or an email, for their payslip.";
  if (!f.start) return "Give the date they start.";
  const pay = payOf(f);
  if (typeof pay === "string") return pay;
  if (!f.bankCode || !isAccountNumber(f.account)) return "Choose their bank and type the 10-digit account number.";
  return "";
}

/** The POST /v1/payroll/team body. */
export function addBody(f: AddForm, key: string): Record<string, unknown> {
  const pay = payOf(f);
  if (typeof pay === "string") throw new Error(pay);
  const body: Record<string, unknown> = {
    key,
    first_name: f.first.trim(),
    last_name: f.last.trim(),
    start_date: f.start,
    pay: { gross_kobo: pay.gross, basic_kobo: pay.basic, housing_kobo: pay.housing, transport_kobo: pay.transport, pensionable: f.pensionable },
    bank: { bank_code: f.bankCode, account_number: accountDigits(f.account) },
  };
  if (f.phone.trim()) body.phone = f.phone.trim();
  if (f.email.trim()) body.email = f.email.trim();
  if (f.department.trim()) body.department = f.department.trim();
  if (f.staffUser) body.staff_user = f.staffUser;
  return body;
}

/** The Change form, as typed. */
export interface ChangeForm {
  first: string;
  last: string;
  email: string;
  department: string;
  gross: string;
  basic: string;
  housing: string;
  transport: string;
  pensionable: boolean;
  from: string;
}

export function changeFormOf(m: TeamMember, now = new Date()): ChangeForm {
  const part = (kobo?: number) => (kobo ? String(kobo / 100) : "");
  return {
    first: m.first_name,
    last: m.last_name,
    email: m.email ?? "",
    department: m.department ?? "",
    gross: part(m.pay?.gross_kobo),
    basic: part(m.pay?.basic_kobo),
    housing: part(m.pay?.housing_kobo),
    transport: part(m.pay?.transport_kobo),
    pensionable: m.pay?.pensionable ?? true,
    from: today(now),
  };
}

/** The PATCH body: only what changed (never a phone or a job title);
 * null when nothing did. */
export function changeBody(m: TeamMember, f: ChangeForm, key: string): Record<string, unknown> | null | string {
  const body: Record<string, unknown> = { key };
  if (f.first.trim() !== m.first_name) body.first_name = f.first.trim();
  if (f.last.trim() !== m.last_name) body.last_name = f.last.trim();
  if (f.email.trim() !== (m.email ?? "")) body.email = f.email.trim();
  if (f.department.trim() !== (m.department ?? "")) body.department = f.department.trim();
  if (f.gross.trim()) {
    const pay = payOf(f);
    if (typeof pay === "string") return pay;
    const had = m.pay;
    const parts = { basic_kobo: pay.basic, housing_kobo: pay.housing, transport_kobo: pay.transport };
    // Not shown what they earn: the server keeps what this does not say.
    if (!had) body.pay = { gross_kobo: pay.gross, ...(pay.basic + pay.housing + pay.transport ? parts : {}), from: f.from || today() };
    else if (
      pay.gross !== had.gross_kobo ||
      pay.basic !== had.basic_kobo ||
      pay.housing !== had.housing_kobo ||
      pay.transport !== had.transport_kobo ||
      f.pensionable !== had.pensionable
    )
      // The whole pay: what is left out, Payrolla would start afresh.
      body.pay = { gross_kobo: pay.gross, ...parts, pensionable: f.pensionable, from: f.from || today() };
  }
  return Object.keys(body).length > 1 ? body : null;
}

/** A pay change's start, in words: "from 1 January 2027". */
export function fromWords(d: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(d);
  if (!m) return "";
  const months = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];
  return `from ${Number(m[3])} ${months[Number(m[2]) - 1]} ${m[1]}`;
}

/** The refusals after which only a new code helps. */
export const NEW_CODE = new Set(["code_expired", "code_locked", "code_used"]);

/** The chat's Add someone card (a payroll_add message, "add musa to
 * payroll"): the staff member's user id or "new", the name said, and
 * Payrolla's id for them once added. Nothing of pay or an account. */
export interface AddCardMsg {
  staff: string;
  name: string;
  employee?: string;
}

export function parseAddCard(text: string): AddCardMsg | null {
  try {
    const v = JSON.parse(text) as Partial<AddCardMsg>;
    if (typeof v.staff === "string" && v.staff && typeof v.name === "string")
      return { staff: v.staff, name: v.name, employee: typeof v.employee === "string" && v.employee ? v.employee : undefined };
  } catch {
    /* not a card */
  }
  return null;
}

/** "Added Musa Bello — Access Bank ••2222". */
export const addedWords = (m: Pick<TeamMember, "name" | "bank">) => (m.bank ? `Added ${m.name} — ${bankLine(m.bank)}` : `Added ${m.name} to payroll`);

/** The Add someone form filled in from a name said ("Kemi Ade"), for
 * someone not on the staff. */
export function addFromName(name: string): AddForm {
  const n = splitName(name);
  return { ...emptyAdd(), first: n.first, last: n.last };
}

/** The calls the Add someone form makes: as the signed-in person, or from
 * the Telegram Mini App (its own routes, with Telegram's signed data). */
export interface AddCalls {
  banks: () => Promise<{ banks: PayrollBank[] }>;
  check: (body: { bank_code: string; account_number: string }) => Promise<{ checked: boolean; account_name?: string; words?: string }>;
  add: (body: Record<string, unknown>) => Promise<{ employee: TeamMember }>;
}
