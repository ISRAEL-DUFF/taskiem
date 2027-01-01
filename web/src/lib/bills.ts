// Bills (business links L1; docs/spec/business-links.md §6): a linked
// supplier's invoice in the buyer's business (GET /v1/bills), how a bill
// reads in a row and on its page.

import { naira, type InvoiceLine } from "./invoices";
import type { BillTransfer } from "./paybytransfer";
import { byWords } from "./orderpay";
import type { BillPayNow, BillPending } from "./billPayNow";

export type BillStatus = "open" | "paying" | "part_paid" | "paid" | "disputed" | "void";

export interface Bill {
  id: string;
  link: string;
  supplier: string;
  supplier_name: string;
  /** The supplier's invoice number. */
  reference: string;
  /** A line raised from our order's line carries their item and our order
   * (what a business buys §8): its label and treatment are that line's. */
  lines: (InvoiceLine & { seller_item_id?: string; purchase_id?: string })[];
  amount_kobo: number;
  /** What the supplier's match has counted paid. */
  paid_kobo: number;
  due_kobo: number;
  due_on?: string;
  due_time?: string;
  status: BillStatus;
  allow_part_payments: boolean;
  disputed: boolean;
  /** What the business says it paid outside Taskiem: its own figure. */
  declared_paid_kobo: number;
  /** A payment from Taskiem under way, and what the bank confirmed was sent. */
  paying_kobo: number;
  sent_kobo: number;
  /** Of what was sent, what the supplier has not counted yet: not due again. */
  uncounted_kobo: number;
  /** The account number the supplier issued this business, and its bank. */
  pay_account_number?: string;
  pay_bank_name?: string;
  /** The supplier's invoice page: a card or a transfer. */
  pay_link?: string;
  /** How it can be paid now: transfer, taskiem, wallet_now or
   * wallet_approval, checkout, in that order. */
  ways_to_pay?: string[];
  /** Its account number for paying by transfer (those who may pay bills only). */
  transfer?: BillTransfer | null;
  /** How Pay from wallet goes (GET /v1/bills/{id} only). */
  pay_now?: BillPayNow | null;
  /** A payment from Taskiem under way (GET /v1/bills/{id} only). */
  pending?: BillPending | null;
  /** Payments that reached the supplier three days ago or more and are not
   * counted towards their invoice (GET /v1/bills/{id} only). */
  uncounted?: { payment_id: string; amount_kobo: number; sent_at: string }[];
  mirrored_at: string;
  created_at: string;
  /** An order paid right after it was accepted: until when it can be paid
   * (not a debt: not paid by then, the order cancels itself), and our order. */
  pay_by?: string;
  order?: string;
  /** Taken off it for what did not come. */
  off_kobo?: number;
  off_at?: string;
  /** Given back of what was paid already, for what did not come. */
  back_kobo?: number;
  back_at?: string;
  /** Sent back by the supplier itself, not to the wallet. */
  back_by_hand?: boolean;
}

export const billPath = (id: string) => `/v1/bills/${encodeURIComponent(id)}`;

type Tone = "ok" | "warn" | "info" | "muted" | "danger";

/** A bill's status in a word or two, with its tone. */
export function billStatus(s: BillStatus | "sent"): { label: string; tone: Tone } {
  switch (s) {
    case "paid":
      return { label: "Paid", tone: "ok" };
    case "part_paid":
      return { label: "Part-paid", tone: "warn" };
    case "paying":
      return { label: "Being paid", tone: "info" };
    case "disputed":
      return { label: "Queried", tone: "danger" };
    case "void":
      return { label: "Cancelled", tone: "muted" };
    case "sent":
      return { label: "Paid, not confirmed", tone: "info" };
    default:
      return { label: "To pay", tone: "warn" };
  }
}

/** A bill's state as the business sees it: its own, or "sent" when all
 * that is left was paid from Taskiem and the supplier has not counted it
 * yet (nothing is due, yet the supplier's invoice is still open). */
export function billState(b: Pick<Bill, "status" | "due_kobo" | "uncounted_kobo">): BillStatus | "sent" {
  if (b.status !== "paid" && b.status !== "void" && b.due_kobo <= 0 && (b.uncounted_kobo ?? 0) > 0) return "sent";
  return b.status;
}

/** A bill's hero: the figure that matters, what it is, and the bar. */
export function billHero(b: Pick<Bill, "status" | "amount_kobo" | "paid_kobo" | "due_kobo" | "supplier_name"> & { uncounted_kobo?: number; pay_by?: string }): {
  label: string;
  kobo: number;
  sub: string;
  paid: number;
} {
  const paid = b.amount_kobo > 0 ? Math.min(1, Math.max(0, b.paid_kobo / b.amount_kobo)) : 0;
  switch (billState({ status: b.status, due_kobo: b.due_kobo, uncounted_kobo: b.uncounted_kobo ?? 0 })) {
    case "sent":
      return { label: "Paid", kobo: b.amount_kobo, sub: `Waiting for ${b.supplier_name} to confirm it`, paid: 1 };
    case "void":
      return { label: "Cancelled", kobo: b.amount_kobo, sub: b.pay_by ? "The order was cancelled. Nobody owes anything" : `${b.supplier_name} cancelled this invoice`, paid };
    case "paid":
      return { label: "Paid in full", kobo: b.amount_kobo, sub: "Nothing left to pay", paid: 1 };
    default:
      return { label: "To pay", kobo: b.due_kobo, sub: `of ${naira(b.amount_kobo)} · ${naira(b.paid_kobo)} paid`, paid };
  }
}

/** What the business sent from Taskiem that the supplier has not counted
 * yet, in words; empty when there is none. */
export function sentLine(b: Pick<Bill, "sent_kobo" | "paid_kobo" | "supplier_name">): string {
  if (b.sent_kobo <= b.paid_kobo) return "";
  return `You sent ${naira(b.sent_kobo)} from Taskiem; ${b.supplier_name} has counted ${naira(b.paid_kobo)} so far.`;
}

/** Whether Pay from Taskiem is offered on a bill. */
export function canPay(b: Pick<Bill, "status" | "due_kobo" | "pay_account_number">): boolean {
  return b.due_kobo > 0 && !!b.pay_account_number && (b.status === "open" || b.status === "part_paid");
}

export interface BillPaySettings {
  workflow_id: string | null;
  connection: string;
  approver_role: string;
  waiting?: boolean;
}

/** An account bills can be paid from (GET /v1/bills/pay/settings). */
export interface BillPayAccount {
  connection: string;
  name: string;
  wallet: boolean;
}

/** Paying bills from the wallet, as Money › Bills shows it: on for
 * everyone with a Taskiem wallet, set up by the first payment. */
export interface BillPayOn {
  on: boolean;
  account: BillPayAccount | null;
  approver_role: string;
  roles: string[];
  accounts: BillPayAccount[];
  shape: number;
  set_up: boolean;
  waiting?: { approvers: string[]; since: string };
}

/** A role that approves paying bills, in words: "The owner", "Approver". */
export function roleWords(role: string): string {
  if (role === "owner") return "The owner";
  const w = role.replace(/_/g, " ");
  return w.charAt(0).toUpperCase() + w.slice(1);
}

/** Who approves, as the setting's line says it. */
export function approverLine(role: string): string {
  return role === "owner" ? "The owner, or anyone allowed to pay, with their PIN" : `${roleWords(role)}, or the owner, with their PIN`;
}

/** The account bills are paid from, as the setting's line says it. */
export function payFromLine(a: BillPayAccount | null): string {
  if (!a) return "Choose an account";
  return a.wallet ? "Taskiem wallet · Free to suppliers on Taskiem" : a.name;
}

/** "Tunde", "Tunde and Ada", "Tunde, Ada and Bola"; "a second person". */
export function namesWords(names: string[]): string {
  const n = names.filter((x) => x.trim() !== "");
  if (n.length === 0) return "a second person";
  if (n.length === 1) return n[0] ?? "";
  return `${n.slice(0, -1).join(", ")} and ${n[n.length - 1] ?? ""}`;
}

/** A bill of an order paid as soon as it is accepted, while it waits: it
 * can be paid until pay_by, and is never a debt. */
export const waitsForOrder = (b: Pick<Bill, "pay_by" | "status" | "due_kobo">): boolean => !!b.pay_by && b.status !== "void" && b.due_kobo > 0;

/** What is owed to each linked supplier: the open bills' due, by
 * supplier, most owed first. */
export function owedBySupplier(list: Bill[] | undefined): { supplier: string; name: string; dueKobo: number; bills: number }[] {
  const by = new Map<string, { supplier: string; name: string; dueKobo: number; bills: number }>();
  for (const b of list ?? []) {
    if (b.status === "void" || b.due_kobo <= 0 || waitsForOrder(b)) continue;
    const x = by.get(b.supplier) ?? { supplier: b.supplier, name: b.supplier_name, dueKobo: 0, bills: 0 };
    x.dueKobo += b.due_kobo;
    x.bills += 1;
    by.set(b.supplier, x);
  }
  return [...by.values()].sort((a, b) => b.dueKobo - a.dueKobo || a.name.localeCompare(b.name));
}

/** What is left to pay across bills: what is owed, not an order's bill
 * still waiting to be paid (ordersDue). */
export function billsDue(list: Bill[] | undefined): number {
  return (list ?? []).reduce((n, b) => n + (b.status === "void" || waitsForOrder(b) ? 0 : b.due_kobo), 0);
}

/** What orders waiting to be paid now come to. */
export const ordersDue = (list: Bill[] | undefined): number => (list ?? []).reduce((n, b) => n + (waitsForOrder(b) ? b.due_kobo : 0), 0);

/** When a bill is to be paid, on its row: "pay by 10:42 tomorrow", for an
 * order paid as soon as it is accepted. */
export const payByWords = (b: Pick<Bill, "pay_by" | "status" | "due_kobo">, now = new Date()): string => (waitsForOrder(b) ? `pay by ${byWords(b.pay_by ?? "", now)}` : "");
