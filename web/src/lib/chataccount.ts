// The account card of the Taskiem chat (api/chat_account_card.go): account
// details sent alone, the name checked with the bank, with Pay (the Pay
// sheet filled with the account, read from the server when tapped: the
// card never holds the number) and Save as (a name to call it by, kept in
// Saved as POST /v1/saved keeps one).

import type { PayReading } from "./paymessage";
import { cleanName } from "./saved";

/** An account card as the chat reads it (kind account_read). */
export interface AccountCard {
  /** The bank's name for the account. */
  name: string;
  /** The bank's short name, and the number masked (••6789). */
  bank: string;
  account: string;
  /** The name offered for Save as (francis). */
  save_as: string;
  state: "read" | "saved";
  saved_name?: string;
}

/** An account card's JSON, or undefined when it cannot be read. */
export function parseAccountCard(text: string): AccountCard | undefined {
  try {
    const v = JSON.parse(text) as Partial<AccountCard>;
    if (typeof v.name !== "string" || !v.name || typeof v.account !== "string") return undefined;
    return { bank: "", save_as: "", ...v, state: v.state === "saved" ? "saved" : "read" } as AccountCard;
  } catch {
    return undefined;
  }
}

/** The kicker over the name. */
export const ACCOUNT_KICKER = "Account · read from your message";

/** "GTBank ••6789 · name checked with the bank". */
export function accountLine(c: AccountCard): string {
  return `${`${c.bank} ${c.account}`.trim()} · name checked with the bank`;
}

/** How to pay it by name once saved. */
export function savedLine(name: string): string {
  return `Send "pay @${cleanName(name)} 5k for stock" any time`;
}

/** The name the card was saved under, or "". */
export function savedName(c: AccountCard): string {
  return c.state === "saved" ? c.saved_name || c.save_as : "";
}

/** Where Pay reads the account, and where Save as saves it. */
export const accountPath = (id: string) => `/v1/taskiem-chat/accounts/${encodeURIComponent(id)}`;
export const accountSavePath = (id: string) => `${accountPath(id)}/save`;

/** GET /v1/taskiem-chat/accounts/{id}: the account, as a message's
 * reading fills the Pay sheet. */
export type CardAccount = PayReading & { found: boolean; account_number: string; name: string };
