// Money in, in the Taskiem chat (api/chat_money_in_card.go): the money_in
// card when money comes in, the matched message with Undo after a match
// made from a card, and the top options "May be for" on the unmatched
// payment's alert card.

import { expenseWhen } from "./chatexpense";
import { naira } from "./invoices";

/** The invoice or order a money_in card asks about. */
export interface MoneyInSuggestion {
  id: string;
  kind: "invoice" | "order";
  number: string;
  /** Masked: L•••. */
  customer: string;
  due_kobo: number;
}

/** A money_in card as the chat keeps it. */
export interface MoneyInCard {
  entry_id: string;
  amount_kobo: number;
  /** The payer masked (A•••); "" when the rail named none. */
  from: string;
  /** The account it came into: Paystack (main), cash. */
  into: string;
  at: string;
  state: "ask" | "none" | "auto" | "matched" | "declined" | "later" | "held" | "undone" | "more";
  suggestion?: MoneyInSuggestion;
  number?: string;
  /** What happened, once answered (or matched by itself). */
  done?: string;
  /** On more: how many payments came in past the first few at once
   * (amount_kobo their total), to see in To match. */
  more?: number;
}

/** A matched message as the chat keeps it. */
export interface MatchedCard {
  entry_id: string;
  amount_kobo: number;
  kind: "invoice" | "order";
  number: string;
  invoice_id?: string;
  payment_id: string;
  words: string;
  state: "matched" | "undone";
}

/** An invoice or order a payment can be matched to (GET /v1/chat-alerts/match-options). */
export interface MatchOption {
  kind: "invoice" | "order";
  number: string;
  customer: string;
  due_kobo: number;
}

export const MONEY_MATCH_PATH = "/v1/taskiem-chat/money-match";
export const moneyInAnswerPath = (id: string) => `/v1/taskiem-chat/money-in/${encodeURIComponent(id)}/answer`;
export const matchedUndoPath = (id: string) => `/v1/taskiem-chat/matched/${encodeURIComponent(id)}/undo`;

/** A money_in card's JSON, or undefined when it cannot be read. */
export function parseMoneyIn(text: string): MoneyInCard | undefined {
  try {
    const v = JSON.parse(text) as MoneyInCard;
    return typeof v.amount_kobo === "number" && typeof v.state === "string" && typeof v.entry_id === "string" ? v : undefined;
  } catch {
    return undefined;
  }
}

/** The alerts to draw under the messages: not "is not matched yet" of a
 * payment whose own card, still asking, is among them. */
export function alertsBesides<A extends { key: string }>(alerts: A[] | undefined, messages: { kind: string; text: string }[] | undefined): A[] | undefined {
  const asking = new Set<string>();
  for (const m of messages ?? []) {
    const c = m.kind === "money_in" ? parseMoneyIn(m.text) : undefined;
    if (c && (c.state === "ask" || c.state === "none")) asking.add(`unmatched:${c.entry_id}`);
  }
  return asking.size ? alerts?.filter((a) => !asking.has(a.key)) : alerts;
}

/** A matched message's JSON, or undefined when it cannot be read. */
export function parseMatched(text: string): MatchedCard | undefined {
  try {
    const v = JSON.parse(text) as MatchedCard;
    return typeof v.words === "string" && typeof v.payment_id === "string" && typeof v.state === "string" ? v : undefined;
  } catch {
    return undefined;
  }
}

/** The card's title: "₦85,000 came in". */
export const moneyInTitle = (c: MoneyInCard) =>
  c.state === "more"
    ? `${c.more ?? 0} more ${c.more === 1 ? "payment" : "payments"} came in`
    : `${naira(c.amount_kobo)} came in`;

/** The card's line: "From A••• · into Paystack (main) · 10:42", the day
 * too when not today, and "fits no invoice" when it fits none. */
export function moneyInLine(c: MoneyInCard, now = new Date()): string {
  const when = expenseWhen(c.at, now).replace(/^Today, /, "");
  if (c.state === "more") return `${naira(c.amount_kobo)} in all · the last at ${when}`;
  return [c.from && `From ${c.from}`, c.into && `into ${c.into}`, when, c.state === "none" && "fits no invoice"].filter(Boolean).join(" · ");
}

/** What a suggestion is called: INV-0002, or order AK-7QX4KD. */
export const suggestionName = (s: { kind: string; number: string }) => (s.kind === "order" ? `order ${s.number}` : s.number);

/** The card's question: "Is this for INV-0002, ₦85,000 due from L•••?". */
export function moneyInQuestion(s: MoneyInSuggestion): string {
  return `Is this for ${suggestionName(s)}, ${naira(s.due_kobo)} due${s.customer ? ` from ${s.customer}` : ""}?`;
}

/** The options nearest the amount first (as the match picker sorts
 * them), the first n. */
export function nearestOptions(options: MatchOption[], amountKobo: number | undefined, n: number): MatchOption[] {
  const a = amountKobo ?? 0;
  return [...options].sort((x, y) => Math.abs(x.due_kobo - a) - Math.abs(y.due_kobo - a)).slice(0, n);
}

/** The setting in words: "Show money that matched by itself from ₦50,000". */
export const showMatchedWords = (kobo: number) =>
  kobo <= 0 ? "Show all money that matched by itself" : `Show money that matched by itself from ${naira(kobo)}`;

/** The body that matches a payment to an option. */
export const matchBody = (entry: string, x: { kind: string; number: string }) =>
  x.kind === "order" ? { entry, order: x.number } : { entry, invoice: x.number };
