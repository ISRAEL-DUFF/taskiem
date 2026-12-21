// A business's own bank account on its invoices
// (docs/spec/invoice-bank-account.md): set by an owner in Invoice settings ›
// Getting paid, shown to customers on the invoice's page, PDF and their chat
// card while no payments connection or Taskiem wallet takes the invoice's
// payment, and paid into from a customer's Taskiem wallet.

import type { BankList } from "./saved";
import type { InvoicePayment } from "./invoices";

export const BANK_ACCOUNT_PATH = "/v1/invoice-settings/bank-account";

/** The business's bank account (GET /v1/invoice-settings/bank-account). */
export interface BusinessBankAccount {
  bank_name: string;
  bank_code?: string;
  account_number: string;
  account_name: string;
  /** The name is the bank's (asked through a payments connection); else the owner typed it. */
  name_checked: boolean;
  /** Nothing else takes the invoices' payments, so it is shown on them now. */
  in_use: boolean;
  set_at: string;
}

/** The account on a customer's invoice card (`card.bank_account`). */
export interface CardBankAccount {
  bank_name: string;
  account_number: string;
  account_name: string;
}

/** The last four digits of an account number. */
export function last4(n: string): string {
  return n.replace(/\D/g, "").slice(-4);
}

/** An account as it is named in a line: "GTBank ••6789". */
export function bankShort(a: Pick<CardBankAccount, "bank_name" | "account_number">): string {
  const four = last4(a.account_number);
  return four ? `${a.bank_name.trim()} ••${four}` : a.bank_name.trim();
}

/** The settings row's line under "Your bank account". */
export function bankAccountLine(a: BusinessBankAccount | null | undefined): string {
  if (!a) return "None";
  return `${bankShort(a)} · ${a.account_name}`;
}

/** Whether customers see it now, in words. */
export function bankInUseWords(a: BusinessBankAccount): { word: string; line: string } {
  return a.in_use
    ? { word: "In use", line: "Customers see it on your invoices now." }
    : {
        word: "Not in use",
        line: "Your payments connection or Taskiem wallet takes your invoices' payments, so customers don't see it.",
      };
}

/** The form an owner fills in. */
export interface BankAccountForm {
  bank: string;
  number: string;
  name: string;
}

export function bankAccountForm(a: BusinessBankAccount | null | undefined): BankAccountForm {
  return a ? { bank: a.bank_name, number: a.account_number, name: a.account_name } : { bank: "", number: "", name: "" };
}

/** The digits of an account number as typed ("0123 456 789"). */
export const accountDigits = (n: string) => n.replace(/\D/g, "");

/** What is wrong with the form, in plain words, and where; or null. */
export function bankAccountProblem(f: BankAccountForm): { at: "bank" | "number" | "name"; words: string } | null {
  if (!f.bank.trim()) return { at: "bank", words: "Choose the bank." };
  if (accountDigits(f.number).length !== 10) return { at: "number", words: "An account number has 10 digits." };
  if (f.name.trim().length > 200) return { at: "name", words: "The name on the account is up to 200 characters." };
  return null;
}

/** The body of PUT /v1/invoice-settings/bank-account (without the
 * confirmation, which the step-up adds): the bank's code goes with it only
 * when the list it came from has one, so the server can ask the bank. */
export function bankAccountRequest(
  f: BankAccountForm,
  list: BankList | null | undefined,
): { bank_name: string; bank_code?: string; account_number: string; account_name?: string } {
  const bank = f.bank.trim();
  const code = list?.from ? list.banks.find((b) => b.name === bank)?.code : undefined;
  const name = f.name.trim().replace(/\s+/g, " ");
  return {
    bank_name: bank,
    ...(code ? { bank_code: code } : {}),
    account_number: accountDigits(f.number),
    ...(name ? { account_name: name } : {}),
  };
}

/** A card's own bank account to pay into, when the card offers it
 * (`ways_to_pay` has bank); else null. */
export function cardBank(card: { ways_to_pay?: string[] | null; bank_account?: CardBankAccount | null }): CardBankAccount | null {
  if (!(card.ways_to_pay ?? []).includes("bank")) return null;
  const a = card.bank_account;
  if (!a || !a.account_number) return null;
  return a;
}

/** What to put in the transfer's description, so the business knows it. */
export function bankDescriptionLine(reference: string | undefined): string {
  const r = (reference ?? "").trim();
  return r ? `Put ${r} in the transfer's description.` : "Put the invoice's number in the transfer's description.";
}

/** The money log's channel (and the counted payment's connection) of an
 * invoice paid from a customer's Taskiem wallet into the business's own
 * bank account. */
export const OWN_BANK_CHANNEL = "taskiem/wallet_to_bank";

/** Whether a payment counted on an invoice was paid from a customer's
 * Taskiem wallet into the business's own bank account. */
export function paidIntoOwnBank(p: Pick<InvoicePayment, "connection">): boolean {
  return p.connection === OWN_BANK_CHANNEL;
}

/** "Tolu B." → "Tolu's"; none → "their". */
function whose(payer: string | undefined): string {
  const first = (payer ?? "").trim().split(/\s+/)[0] ?? "";
  if (!first) return "their";
  return first.endsWith("s") ? `${first}'` : `${first}'s`;
}

/** The reason the server counted it with, naming the account at the time
 * ("Paid from Tolu's Taskiem wallet into GTBank ••6789"), if it has one. */
export function ownBankReason(reasons: string[] | null | undefined): string | undefined {
  return (reasons ?? []).find((r) => /^Paid from .*Taskiem wallet/.test(r));
}

/** Such a payment's line on the invoice: the server's own words for it
 * (the account it went into, at the time), else "From Tolu's Taskiem
 * wallet · into your bank account". */
export function ownBankPaymentLine(p: Pick<InvoicePayment, "payer" | "reasons">): string {
  return ownBankReason(p.reasons) ?? `From ${whose(p.payer)} Taskiem wallet · into your bank account`;
}

/** What a payment from the wallet into a business's own bank account
 * says before it is confirmed. */
export const OWN_BANK_NOTE = "A bank transfer: the invoice is marked paid and you get a receipt as soon as it goes through.";

/** The payee of such a payment: "Ada Stores Limited · GTBank 0123456789 ·
 * their bank account". The full number is the card's, when it is the same
 * account the payment goes to (the payment's own is masked). */
export function ownBankPayee(
  x: { payee: string; account_name: string | null; bank_name: string; account: string },
  card?: CardBankAccount | null,
): string {
  const name = (x.account_name || card?.account_name || x.payee).trim();
  const same = !!card && last4(card.account_number) !== "" && last4(card.account_number) === last4(x.account);
  const number = same && card ? accountDigits(card.account_number) : x.account;
  const bank = (x.bank_name || (same && card ? card.bank_name : "")).trim();
  return [name, [bank, number].filter(Boolean).join(" "), "their bank account"].filter(Boolean).join(" · ");
}
