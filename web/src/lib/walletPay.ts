// Pay from my wallet (docs/spec/personal-money.md §10.1, phase 5): an
// order, an invoice or a friend's share card paid from the person's own
// Taskiem wallet. The server says where it may be offered
// (pay_from_wallet on the person's orders, pay links, invoices' transfers,
// chat cards and share cards); the button prepares the payment with
// POST /v1/me/payments {order | invoice | share, amount_kobo} and its own
// Idempotency-Key, and it is confirmed as every payment on You is
// (usePayConfirm: the PIN or a passkey for payment:<id>).
//
// Pure helpers, tested on their own.

import { ApiError } from "../api";

/** What is paid: exactly one of an order, an invoice or a share card. */
export type WalletPays =
  | { order: { business_id: string; reference: string } }
  | { invoice: { chat_id: string; invoice_id: string } }
  | { share: { chat_id: string; message_id: string } | { group_id: string; message_id: string } };

/** An order paid from the wallet: by its business's id and its reference;
 * nothing without the business (a sheet that does not know it shows no
 * wallet button). */
export const orderWalletPays = (businessId: string | undefined, reference: string): WalletPays | undefined =>
  businessId && reference ? { order: { business_id: businessId, reference } } : undefined;

/** The button's words. */
export const WALLET_PAY_WORDS = "Pay from my wallet";

/** Whether a thing the server read says it can be paid from the wallet:
 * only when it says so (true); never guessed. */
export const showWalletPay = (x?: { pay_from_wallet?: boolean } | null): boolean => x?.pay_from_wallet === true;

/** The body of POST /v1/me/payments for what is paid: the amount the
 * person saw goes with it (the server refuses amount_changed when it is
 * not what is due now), and where it was started (a card). */
export function walletPayBody(pays: WalletPays, amountKobo?: number): Record<string, unknown> {
  const out: Record<string, unknown> = { ...pays, from: "card" };
  if (amountKobo !== undefined && Number.isFinite(amountKobo) && amountKobo > 0) out.amount_kobo = Math.round(amountKobo);
  return out;
}

/** The sheet's title for how the payment stands: "Paid" only once it is. */
export const walletPayHead = (status: string): string =>
  status === "prepared" ? "Check and pay" : status === "paid" ? "Paid from your wallet" : ["sending", "unknown"].includes(status) ? "Sending" : status === "waiting_ok" ? "Waiting for an OK" : "Not paid";

/** A key for one payment from the wallet: the same request sent again (Try
 * again after the network failed, or Taskiem could not finish) takes the
 * same key, so it is made once. */
export const walletPayKey = () => `wp-${Date.now().toString(36)}${Math.random().toString(36).slice(2, 8)}`;

/** The key for the next press after a request: the same one when it may
 * not have been made (Try again), a new one once the server answered (the
 * payment prepared, or refused). */
export const walletPayKeyAfter = (key: string, error?: unknown): string => (error !== undefined && walletPayRetry(error) ? key : walletPayKey());

/** Where what is due on it now is read (its `due_kobo`): an order's own
 * page, an invoice's transfer; none for a share (its card's amount does
 * not change). */
export function walletPayDuePath(pays: WalletPays): string | undefined {
  if ("order" in pays) return `/v1/me/orders/${encodeURIComponent(pays.order.business_id)}/${encodeURIComponent(pays.order.reference)}`;
  if ("invoice" in pays) return `/v1/me/chats/${encodeURIComponent(pays.invoice.chat_id)}/invoices/${encodeURIComponent(pays.invoice.invoice_id)}/transfer`;
  return undefined;
}

/** After amount_changed: what is due now, to offer as "Pay ₦X" — the
 * refusal's own figure when it carries one, else the one read; none when
 * it is nothing, or what was asked already. */
export function walletPayNewAmount(e: unknown, read: number | undefined, asked: number | undefined): number | undefined {
  if (!(e instanceof ApiError) || e.body.code !== "amount_changed") return undefined;
  const said = typeof e.body.due_kobo === "number" ? e.body.due_kobo : read;
  return said !== undefined && said > 0 && said !== asked ? said : undefined;
}

/** Not known to have reached Taskiem, too many at once, or Taskiem could
 * not finish it: asked again with the same key. */
export const walletPayRetry = (e: unknown): boolean => e instanceof ApiError && (e.status === 0 || e.status === 429 || e.status >= 500);

/** What is due changed, or it is paid or closed now: the order, invoice or
 * card is read again before anything else is done. */
export const walletPayLookAgain = (e: unknown): boolean =>
  e instanceof ApiError && ["amount_changed", "changed", "already_paid", "closed", "being_paid"].includes(String(e.body.code ?? ""));

/** A refusal of paying from the wallet, titled by its code. The server's
 * own sentence goes under it. */
const TITLES: Record<string, string> = {
  already_paid: "Paid already",
  being_paid: "Being paid now",
  closed: "This is closed",
  not_payable: "Pay it another way",
  amount_changed: "The amount changed",
  changed: "It changed",
  no_account: "Pay on their pay page",
  no_way: "Pay from your bank app",
  own_share: "Your own share",
  not_a_share: "Not a share",
  not_accepted: "Accept their request first",
  blocked: "You can't pay here",
  not_your_share: "Someone else's share",
  not_found: "Not yours to pay",
  earlier: "Made before this number was yours",
  area_off: "Turned off for now",
  other_currency: "Not in naira",
};

export const walletPayTitle = (code: unknown): string | undefined => (typeof code === "string" ? TITLES[code] : undefined);

/** A card read from the live connection carries no pay_from_wallet (the
 * clients read it from the lists): the last known value is kept while the
 * card is still the same share, not paid. */
export function keepWalletPay<M extends { id: string; card?: { pay_from_wallet?: boolean; paid?: boolean } | null }>(was: M | undefined, now: M): M {
  if (!was?.card?.pay_from_wallet || !now.card || now.card.pay_from_wallet !== undefined || now.card.paid) return now;
  return { ...now, card: { ...now.card, pay_from_wallet: true } };
}
