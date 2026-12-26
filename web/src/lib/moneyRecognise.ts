// Money Taskiem recognises on its own (docs/spec/money-in-not-for-an-invoice.md
// §4, phase 4 on the web): the suggestion at the top of a To match card,
// Always on the Not for an invoice sheet, stopping a payer's rule, and
// Money > Settings > Money that is not for an invoice. Pure helpers, tested
// on their own (moneyRecognise.test.ts).

import { dateLabel } from "./invoices";
import { nameOf, type ExplainBody, type ReasonKey } from "./moneyIn";

// --- the suggestion on To match ---

/** What Taskiem recognises a payment in To match as (GET /v1/money/unmatched, recognised). */
export interface Recognised {
  reason: ReasonKey;
  words?: string;
  note?: string;
  what_it_was: string;
  why: string;
  rule_id?: string;
  paired_payout?: string;
}

/** The suggestion's heading: "Looks like your own money". */
export function recognisedHead(r: Pick<Recognised, "reason" | "words">): string {
  switch (r.reason) {
    case "owner_money":
    case "own_transfer":
      return "Looks like your own money";
    case "settlement":
      return "Looks like a payout of your sales";
    case "loan":
      return "Looks like a loan";
    case "sale":
      return "Looks like a sale with no invoice";
    case "not_ours":
      return "Looks like money sent to you by mistake";
    default:
      return r.words ? `Looks like ${r.words}` : "Looks like money that is not for an invoice";
  }
}

/** The line under it: what it would be marked as, and why. "From our own account: From the account you withdraw to". */
export function recognisedLine(r: Pick<Recognised, "what_it_was" | "why">): string {
  const why = r.why.trim();
  return why ? `${r.what_it_was}: ${why}` : r.what_it_was;
}

/** Yes: the explain body, with the paired payout when there is one. */
export function recognisedRequest(r: Recognised): ExplainBody {
  const body: ExplainBody = { reason: r.reason };
  if (r.words) body.words = r.words;
  if (r.note) body.note = r.note;
  if (r.paired_payout) body.payout = r.paired_payout;
  return body;
}

// --- Always (§4.3) ---

/** Kinds of money a rail can say who paid. */
export const PAYER_KINDS = ["payment", "account_credit", "statement"];

/** Whether the sheet offers Always treat money from this payer as this:
 * owners only, naira, and money that names a payer (where the page knows,
 * else money of a kind that can). */
export function alwaysOffered(o: { owner: boolean; currency?: string; kind?: string; hasPayer?: boolean }): boolean {
  if (!o.owner || o.currency) return false;
  if (o.hasPayer !== undefined) return o.hasPayer;
  return !!o.kind && PAYER_KINDS.includes(o.kind);
}

/** Whether the person is an owner of the business. */
export const isOwner = (roles: string[] | null | undefined) => !!roles?.includes("owner");

// --- who may do what (the as-built table) ---

/** invoice.read sees the settings; owners with invoice.manage change the
 * switch, mark accounts ours and stop rules; invoice.manage hides words;
 * pii.reveal shows payers unmasked. */
export function recogniseAccess(can: (perm: string) => boolean, owner: boolean) {
  const manage = can("invoice.manage");
  return {
    see: can("invoice.read") || manage,
    change: manage && owner,
    words: manage,
    reveal: can("pii.reveal"),
  };
}

// --- the routes ---

export const SETTINGS_PATH = "/v1/money/settings";
export const OWN_ACCOUNTS_PATH = "/v1/money/own-accounts";
export const WORDS_PATH = "/v1/money/words";
export const ownAccountPath = (id: string) => `${OWN_ACCOUNTS_PATH}/${encodeURIComponent(id)}`;
export const stopRulePath = (id: string) => `/v1/money/in-rules/${encodeURIComponent(id)}`;

/** GET /v1/money/in-rules, with stopped ones and payers unmasked when asked. */
export function rulesPath(o: { stopped?: boolean; reveal?: boolean } = {}): string {
  const q = new URLSearchParams();
  if (o.stopped) q.set("stopped", "true");
  if (o.reveal) q.set("reveal", "true");
  const s = q.toString();
  return s ? `/v1/money/in-rules?${s}` : "/v1/money/in-rules";
}

// --- the settings page ---

export interface RecogniseSettings {
  recognise: boolean;
  /** Money that matched by itself shows in the Taskiem chat from this amount. */
  show_matched_from_kobo?: number;
}

export interface OwnAccount {
  id: string;
  name: string;
  title: string;
  bank_name: string;
  account: string;
  ours: boolean;
  marked_by?: string;
  marked_by_name?: string;
  marked_at?: string;
}

export interface OwnAccounts {
  withdrawal: { bank_name: string; account: string } | null;
  accounts: OwnAccount[] | null;
}

export interface InRule {
  id: string;
  reason: ReasonKey;
  words?: string;
  note?: string;
  what_it_was: string;
  by: "account" | "name";
  payer: string;
  payer_account?: string;
  times: number;
  created_by: string;
  created_by_name: string;
  created_at: string;
  stopped_at?: string;
  stopped_by?: string;
  stopped_by_name?: string;
}

export interface InWord {
  words: string;
  uses: number;
  last_used_at: string;
  hidden: boolean;
}

/** The switch's line under it. */
export const recogniseHint = (on: boolean) =>
  on
    ? "On: Taskiem marks money from your own wallet and your own accounts on its own, and suggests what it is not sure of. Undo any of it."
    : "Off: Taskiem marks nothing on its own and suggests nothing. Say what each payment was yourself.";

/** A bank account's line: "GTBank ••6789". */
export const accountLine = (a: { bank_name: string; account: string }) => [a.bank_name, a.account].filter(Boolean).join(" ");

/** Who marked an account as ours, and when. */
export function markedLine(a: OwnAccount, names: Map<string, string>, me?: string): string {
  if (!a.ours) return "Not marked as ours";
  if (!a.marked_by && !a.marked_by_name) return "Marked as ours";
  return `Marked as ours by ${nameOf(a.marked_by, a.marked_by_name, names, me)}${a.marked_at ? ` on ${dateLabel(a.marked_at)}` : ""}`;
}

/** The payer of a rule: "M••• (••4445)". */
export const rulePayer = (r: Pick<InRule, "payer" | "payer_account">) => (r.payer_account ? `${r.payer} (${r.payer_account})` : r.payer);

/** How the rule knows the payer. */
export const ruleBy = (r: Pick<InRule, "by">) => (r.by === "account" ? "By the account they pay from" : "By their name");

/** "Marked 3 payments". */
export function timesWords(n: number): string {
  if (n <= 0) return "Has marked no payments yet";
  return n === 1 ? "Marked 1 payment" : `Marked ${n} payments`;
}

/** "Made by Ada Obi on 5 Dec 2026", and stopped. */
export function ruleMade(r: InRule, names: Map<string, string>, me?: string): string {
  const made = `Made by ${nameOf(r.created_by, r.created_by_name, names, me)} on ${dateLabel(r.created_at)}`;
  if (!r.stopped_at) return made;
  return `${made}. Stopped by ${nameOf(r.stopped_by, r.stopped_by_name, names, me)} on ${dateLabel(r.stopped_at)}`;
}

/** Rules shown: open ones first, newest first. */
export function rulesShown(list: InRule[] | null | undefined, stopped: boolean): InRule[] {
  return [...(list ?? [])]
    .filter((r) => stopped || !r.stopped_at)
    .sort((a, b) => Number(!!a.stopped_at) - Number(!!b.stopped_at) || Date.parse(b.created_at) - Date.parse(a.created_at));
}

/** "Used 3 times". */
export const usesWords = (n: number) => (n === 1 ? "Used once" : `Used ${n} times`);

/** PUT /v1/money/words body. */
export const wordsRequest = (w: Pick<InWord, "words">, hidden: boolean) => ({ words: w.words, hidden });

/** What the page says once a rule is stopped. */
export const stoppedLine = (r: Pick<InRule, "what_it_was">) => `Stopped. Taskiem no longer marks money from this payer as ${r.what_it_was} on its own.`;

/** What the page says once an account is marked, or not. */
export const oursLine = (a: Pick<OwnAccount, "name" | "title">, ours: boolean) =>
  ours ? `${a.title || a.name} is marked as ours. Money from it from now on is recognised as from our own account.` : `${a.title || a.name} is no longer marked as ours.`;

/** The question after Undo of a rule's mark. */
export const STOP_ASK = "Stop treating money from this payer this way?";
