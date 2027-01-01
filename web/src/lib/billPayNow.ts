// Pay from wallet on a linked supplier's bill (docs/spec/invoices-and-
// money-log.md §6.7; the phone's chat/bill_pay_now.dart): the bill says
// how it may be paid from the wallet (ways_to_pay wallet_now: at once,
// confirmed with a PIN or a passkey; wallet_approval: sent for approval),
// how it goes (pay_now: wallet to wallet, or by bank with its fee), and a
// payment of it under way (pending). POST /v1/bills/{id}/pay-now with an
// Idempotency-Key answers paid, paying, failed, approval or
// setup_approval; a route that changed since the sheet showed it is
// refused (409 route_changed, with the new pay_now) and shown again.
//
// Pure helpers, tested on their own.

import { naira } from "./invoices";

/** How Pay from wallet goes (GET /v1/bills/{id}, `pay_now`). */
export interface BillPayNow {
  /** wallet: to the supplier's Taskiem wallet, at once and free; bank: a
   * transfer to their account, with a bank fee. */
  route: "wallet" | "bank";
  why?: string;
  /** By bank, the fee quoted (absent: "a small bank fee"). */
  fee_kobo?: number;
  arrives: string;
  /** What the sheet says of it, in words (the bank's). */
  note: string;
  /** How the payer confirms, weakest first; empty when it goes for
   * approval. */
  step_up: string[];
  /** Who approves it, for one who sends it for approval. */
  approvers?: string[];
}

/** A payment of the bill from Taskiem under way (GET /v1/bills/{id}). */
export interface BillPending {
  state: "approval" | "paying" | "setup_approval";
  payment_id?: string;
  amount_kobo?: number;
  approvers?: string[];
  since: string;
}

/** What POST /v1/bills/{id}/pay-now answers. */
export interface PayNowOut {
  state: "paid" | "paying" | "failed" | "approval" | "setup_approval";
  payment?: { amount_kobo: number; reason?: string };
  route?: string;
  reason?: string;
  approvers?: string[];
  turned_on?: boolean;
}

/** At once (the owner, or one who may pay and approves bills), or sent
 * for approval (staff). */
export type WalletWay = "now" | "approval";

/** The way the bill may be paid from the wallet, as the server says;
 * none when it says neither. */
export function walletWay(b: { ways_to_pay?: string[] | null }): WalletWay | null {
  const w = b.ways_to_pay ?? [];
  if (w.includes("wallet_now")) return "now";
  if (w.includes("wallet_approval")) return "approval";
  return null;
}

export const WALLET_WAY_WORDS: Record<WalletWay, string> = {
  now: "Pay from wallet",
  approval: "Ask to pay from wallet",
};

/** Who approves, in words: "Tunde", "Tunde and Ada", "Tunde, Ada and Bola". */
export function approversWords(names: readonly string[] | undefined, none = "the owner"): string {
  const n = (names ?? []).filter((x) => x.trim() !== "");
  if (n.length === 0) return none;
  if (n.length === 1) return n[0] ?? none;
  return `${n.slice(0, -1).join(", ")} and ${n[n.length - 1] ?? ""}`;
}

export const sentToApprove = (names?: readonly string[]) => `Sent to ${approversWords(names)} to approve`;

export const waitingToTurnOn = (names?: readonly string[]) =>
  `Waiting for ${approversWords(names, "a second person")} to approve paying bills from your wallet`;

export const TURNED_ON = "Paying bills from your wallet is now on. Change it in Money › Bills.";

export const WALLET_TO_WALLET = "Taskiem wallet to Taskiem wallet · Free · Arrives at once";

export const TRANSFER_OPEN_TITLE = "You asked for a transfer number";
export const TRANSFER_OPEN_WORDS =
  "Haven’t sent it? Paying from your wallet closes that number. Already sent it? Wait a minute: a transfer can take that long to show here.";

export const WALLET_SHORT_TITLE = "Not enough in your wallet";
/** How much more the wallet needs before this can be paid. */
export const walletShortWords = (more: number) => `Add ${naira(more)} to it, then pay this.`;
export const ROUTE_CHANGED_TITLE = "How this payment goes has changed";
export const ROUTE_CHANGED_WORDS = "Check it, then confirm again.";

type Live = {
  status: string;
  due_kobo: number;
  paying_kobo: number;
  pending?: BillPending | null;
};

/** A payment of the bill from Taskiem under way and not paid yet: its
 * Pay buttons wait. */
export function underWay(b: Live): boolean {
  if (b.status === "paid" || b.status === "void") return false;
  return !!b.pending || b.paying_kobo > 0;
}

/** Paying, followed until it lands (not one waiting for approval). */
export function payingNow(b: Live): boolean {
  if (!underWay(b)) return false;
  return b.pending ? b.pending.state === "paying" : true;
}

/** The line a bill shows while a payment is under way: "Paying ₦83,000…",
 * "Sent to Tunde to approve", "Waiting for Tunde to approve paying bills
 * from your wallet"; empty with none. */
export function pendingLine(b: Live): string {
  if (b.status === "paid" || b.status === "void") return "";
  const p = b.pending;
  if (p?.state === "approval") return sentToApprove(p.approvers);
  if (p?.state === "setup_approval") return waitingToTurnOn(p.approvers);
  if (p?.state === "paying" || b.paying_kobo > 0) {
    const kobo = p?.amount_kobo || b.paying_kobo || b.due_kobo;
    return kobo > 0 ? `Paying ${naira(kobo)}…` : "Paying…";
  }
  return "";
}

/** The fee the payer pays on top: none wallet to wallet. */
export const payNowFee = (r: Pick<BillPayNow, "route" | "fee_kobo">): number => (r.route === "wallet" ? 0 : (r.fee_kobo ?? 0));

/** How it goes, in a line. */
export function routeWords(r: Pick<BillPayNow, "route" | "fee_kobo" | "note">): string {
  if (r.route === "wallet") return WALLET_TO_WALLET;
  return r.note || (r.fee_kobo !== undefined ? `By bank transfer · Fee ${naira(r.fee_kobo)}` : "By bank transfer · A small bank fee");
}

/** How the sheet asks for the proof: the PIN where it may pay this one
 * (a passkey offered beside it), else the passkey; none when it goes for
 * approval or no way here can confirm it. */
export function proofWay(stepUp: readonly string[], passkeys: boolean): { pin: boolean; passkey: boolean } {
  return { pin: stepUp.includes("pin"), passkey: passkeys && stepUp.includes("passkey") };
}

/** What the server answered, in words, and whether it is bad news. */
export function payNowSaid(out: PayNowOut, b: { supplier_name: string; due_kobo: number }): { words: string; error: boolean } {
  const on = (words: string) => (out.turned_on ? `${words} ${TURNED_ON}` : words);
  switch (out.state) {
    case "paid":
      return { words: on(out.turned_on ? "Paid." : `Paid ${naira(out.payment?.amount_kobo ?? b.due_kobo)} to ${b.supplier_name}`), error: false };
    case "paying":
      return { words: on(out.turned_on ? `Paying ${b.supplier_name}.` : `Paying ${b.supplier_name}. The bill turns Paid when it lands.`), error: false };
    case "failed":
      return { words: out.reason ?? out.payment?.reason ?? "Not paid. Nothing left your wallet.", error: true };
    case "approval":
      return { words: on(`${sentToApprove(out.approvers)}${out.turned_on ? "." : ""}`), error: false };
    case "setup_approval":
      return { words: waitingToTurnOn(out.approvers), error: false };
  }
  return { words: "", error: false };
}

/** The bill as pay-now's answer leaves it, until it is read again: what
 * it says under way (so its Pay buttons wait at once). */
export function afterPayNow<B extends Live & { ways_to_pay?: string[] | null }>(b: B, out: PayNowOut): B {
  const since = new Date().toISOString();
  const amount = out.payment?.amount_kobo ?? b.due_kobo;
  switch (out.state) {
    case "paid":
      return { ...b, status: "paid", due_kobo: 0, ways_to_pay: [], pending: null };
    case "paying":
      return { ...b, paying_kobo: amount, pending: { state: "paying", amount_kobo: amount, since } };
    case "approval":
      return { ...b, paying_kobo: amount, pending: { state: "approval", approvers: out.approvers, amount_kobo: amount, since } };
    case "setup_approval":
      return { ...b, pending: { state: "setup_approval", approvers: out.approvers, since } };
  }
  return b;
}

/** A key for one payment: the same request sent again (the network
 * failed) takes the same key, so it is made once. */
export const payNowKey = () => `bp-${Date.now().toString(36)}${Math.random().toString(36).slice(2, 8)}`;
