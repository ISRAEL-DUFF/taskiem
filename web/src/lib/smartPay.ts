// A payment to a Smarto (docs/spec/saved-smart-objects.md §6.2, §6.3): its
// card says which account was taken ("@adeyemi · GTB ••6789"), Change
// lists the Smarto's accounts (GET /v1/payments/{id}/choices) and prepares
// it again to the one picked (POST /v1/payments/{id}/change); a payment
// to a Smarto with several accounts said and none settled is answered 409
// which_account with them, and paid by the part's own @name once picked.

import { ApiError } from "../api";
import { naira } from "./invoices";
import { purposeWords, type Payment } from "./payments";
import type { SavedPart } from "./saved";

/** One account of a payment's Smarto, and whether it goes there now. */
export interface PayChoice {
  part: SavedPart;
  taken: boolean;
}

/** GET /v1/payments/{id}/choices. */
export interface PayChoices {
  smart: { id: string; name: string; label: string };
  choices: PayChoice[];
}

/** Which part was taken, as the card says it: "@adeyemi · GTB ••6789"
 * (the bank's name when the part has no label). Empty for a payment not
 * taken from a Smarto. */
export function smartPartLine(x: Pick<Payment, "smart" | "bank_name" | "account">): string {
  if (!x.smart) return "";
  return `@${x.smart.name} · ${x.smart.label || x.bank_name} ${x.account}`;
}

/** The sheet's question: "Which account for @adeyemi?". */
export const whichTitle = (name: string) => `Which account for @${name.replace(/^@/, "")}?`;

/** The accounts a 409 which_account offers, as choices none of which is
 * taken yet; null for any other failure. */
export function whichChoices(e: unknown): PayChoice[] | null {
  if (!(e instanceof ApiError) || e.status !== 409 || e.body.code !== "which_account") return null;
  const list = Array.isArray(e.body.choices) ? (e.body.choices as SavedPart[]) : [];
  return list.filter((p) => p && typeof p.name === "string").map((part) => ({ part, taken: false }));
}

/** The words a payment's card shows when the words it was sent with no
 * longer fit it (another account picked with Change): "Ready to pay
 * ₦20,000 to BOLA MUSA, OPay ••5485, for baby snacks." */
export const changedWords = (x: Pick<Payment, "amount_kobo" | "account_name" | "payee" | "bank_name" | "account" | "purpose" | "purpose_note">) =>
  `Ready to pay ${naira(x.amount_kobo)} to ${x.account_name || x.payee}, ${x.bank_name} ${x.account}, for ${x.purpose_note || purposeWords(x).toLowerCase()}.`;

/** Whether the card's words still say this payment: they name its masked
 * account ("••5485"). A payment changed to another account keeps its
 * card, whose words name the first one. */
export const wordsFit = (text: string, x: Pick<Payment, "account">) => !x.account || text.includes(x.account);
