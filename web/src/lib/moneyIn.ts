// Money in that is not for an invoice (docs/spec/money-in-not-for-an-invoice.md,
// phase 2 on the web): the reasons, the sheet that says what money was,
// undoing it, money to send back, and Money in by kind. Pure helpers,
// tested on their own (moneyIn.test.ts).

import { ApiError } from "../api";
import { channelWords, dateLabel, koboInput, naira, toKobo } from "./invoices";
import { whoWords } from "./money";
import { quantity, type StockItem } from "./stock";

// --- the reasons ---

export type ReasonKey = "owner_money" | "loan" | "own_transfer" | "settlement" | "sale" | "not_ours" | "other";

/** A reason as GET /v1/money/reasons sends it. */
export interface MoneyReason {
  reason: ReasonKey;
  label: string;
  meaning: string;
  account: string;
}

/** A business's own words for Other, offered again as quick choices. */
export interface QuickWords {
  words: string;
  uses: number;
  last_used_at: string;
}

export interface MoneyReasons {
  /** Of one payment (?entry=): whether Taskiem knows who paid. */
  payer?: boolean;
  reasons: MoneyReason[] | null;
  words: QuickWords[] | null;
}

export const REASONS_PATH = "/v1/money/reasons";

/** The reasons one payment can be, or any money. */
export const reasonsPath = (entry?: string) => (entry ? `${REASONS_PATH}?entry=${encodeURIComponent(entry)}` : REASONS_PATH);

/** Other, as the server words it. */
export const OTHER_REASON: MoneyReason = { reason: "other", label: "Other", meaning: "Anything else, in your own words; counted as other income", account: "Other income" };

/** The reasons as the server words them, for pages that show a reason
 * before (or without) asking for the list. */
export const REASONS: MoneyReason[] = [
  { reason: "owner_money", label: "Owner's money", meaning: "The owner or a partner put their own money in", account: "Owner's money put in" },
  { reason: "loan", label: "A loan", meaning: "Money borrowed, to be paid back", account: "Loans received" },
  { reason: "own_transfer", label: "From our own account", meaning: "Moved from another of our accounts", account: "Transfers between own accounts" },
  {
    reason: "settlement",
    label: "A payout of our sales",
    meaning: "Your POS or payment company sent you sales already counted here, so it is not counted again",
    account: "Payouts from payment companies",
  },
  { reason: "sale", label: "A sale with no invoice", meaning: "A customer paid for something we did not invoice", account: "Sales" },
  { reason: "not_ours", label: "Not ours: to send back", meaning: "Sent to us by mistake", account: "Money to send back" },
  OTHER_REASON,
];

/** A reason's name: "A loan". */
export const reasonLabel = (r: string) => REASONS.find((x) => x.reason === r)?.label ?? r;

/** The fixed reasons (Other is offered after the business's own words). A payout
 * of our sales is offered only when the server lists it: it does when there are
 * sales it could be of. */
export function fixedReasons(list: MoneyReason[] | null | undefined): MoneyReason[] {
  const from = list && list.length ? list : REASONS.filter((r) => r.reason !== "settlement");
  return from.filter((r) => r.reason !== "other");
}

/** What cash entered by hand can be: not a payout of sales, nor money sent by mistake. */
export const cashReasons = (r: MoneyReasons | undefined): MoneyReasons | undefined => ({
  words: r?.words ?? [],
  reasons: (r?.reasons?.length ? r.reasons : REASONS).filter((x) => x.reason !== "settlement" && x.reason !== "not_ours"),
});

/** Other as the list words it. */
export function otherReason(list: MoneyReason[] | null | undefined): MoneyReason {
  return (list ?? []).find((r) => r.reason === "other") ?? OTHER_REASON;
}

/** How many of the business's own words are offered at once. */
export const QUICK_LIMIT = 8;

const fold = (s: string) => s.trim().toLowerCase().split(/\s+/).join(" ");

/** The business's own words as quick choices: the most used first, then
 * the most recent, each once (however it was typed), at most QUICK_LIMIT. */
export function quickChoices(words: QuickWords[] | null | undefined, limit = QUICK_LIMIT): string[] {
  const sorted = [...(words ?? [])].filter((w) => w.words.trim() && w.uses > 0).sort((a, b) => b.uses - a.uses || Date.parse(b.last_used_at) - Date.parse(a.last_used_at));
  const seen = new Set<string>();
  const out: string[] = [];
  for (const w of sorted) {
    const k = fold(w.words);
    if (seen.has(k)) continue;
    seen.add(k);
    out.push(w.words.trim());
    if (out.length >= limit) break;
  }
  return out;
}

// --- the sheet ---

export const MAX_WORDS = 60;
export const MAX_NOTE = 120;

/** What the sheet holds. `typing` is Other… with new words; a quick
 * choice is Other with its words, not typed. */
export interface ExplainForm {
  reason: ReasonKey | "";
  words: string;
  typing: boolean;
  note: string;
  amount: string;
}

/** A new sheet: nothing chosen, the amount all that is left. */
export const newExplainForm = (leftKobo: number): ExplainForm => ({ reason: "", words: "", typing: false, note: "", amount: leftKobo > 0 ? koboInput(leftKobo) : "" });

/** The form after picking a fixed reason. */
export const pickReason = (f: ExplainForm, r: ReasonKey): ExplainForm => (r === "other" ? pickOther(f) : { ...f, reason: r, words: "", typing: false });

/** The form after picking one of the business's own words. */
export const pickWords = (f: ExplainForm, words: string): ExplainForm => ({ ...f, reason: "other", words, typing: false });

/** The form after Other…: new words to type. */
export const pickOther = (f: ExplainForm): ExplainForm => ({ ...f, reason: "other", words: f.typing ? f.words : "", typing: true });

/** Characters as the server counts them (one for each letter, an emoji too). */
export const length = (s: string) => [...s.trim().split(/\s+/).join(" ")].length;

/** Why the sheet cannot be saved, or "". withAmount: the amount is asked
 * (not for money in another currency or a leak, where all that is left is meant). */
export function explainProblem(f: ExplainForm, leftKobo: number, withAmount = true): string {
  if (!f.reason) return "Choose what the money was.";
  if (f.reason === "other" && !f.words.trim()) return "Say in a few words what it was, like Money back from a supplier.";
  if (f.reason === "other" && length(f.words) > MAX_WORDS) return `What it was is at most ${MAX_WORDS} characters; this is ${length(f.words)}.`;
  if (length(f.note) > MAX_NOTE) return `The note is at most ${MAX_NOTE} characters; this is ${length(f.note)}.`;
  if (!withAmount) return "";
  const k = toKobo(f.amount);
  if (k === undefined) return "Say how much of it, like 20,000.";
  if (Number.isNaN(k) || k <= 0) return "Type the amount as naira, like 20,000.";
  if (k > leftKobo) return `That is more than the ${naira(leftKobo)} left of this payment.`;
  return "";
}

export interface ExplainBody {
  reason: ReasonKey;
  words?: string;
  note?: string;
  amount_kobo?: number;
  /** Always treat money from this payer as this (owners only). */
  always?: boolean;
  /** For own_transfer: the payout to our own account that sent it. */
  payout?: string;
}

/** The POST /v1/money/entries/{id}/explain body. All that is left is sent
 * as no amount, so money matched meanwhile is not asked for again. */
export function explainRequest(f: ExplainForm, leftKobo: number, withAmount = true, always = false): ExplainBody {
  const body: ExplainBody = { reason: f.reason as ReasonKey };
  if (f.reason === "other") body.words = f.words.trim();
  if (f.note.trim()) body.note = f.note.trim();
  if (withAmount) {
    const k = toKobo(f.amount);
    if (k !== undefined && !Number.isNaN(k) && k > 0 && k < leftKobo) body.amount_kobo = k;
  }
  if (always) body.always = true;
  return body;
}

export const explainPath = (entry: string) => `/v1/money/entries/${encodeURIComponent(entry)}/explain`;
export const undoExplanationPath = (id: string) => `/v1/money/explanations/${encodeURIComponent(id)}/undo`;
export const sentBackPath = (id: string) => `/v1/money/explanations/${encodeURIComponent(id)}/sent-back`;

// --- what was said ---

/** An explanation as the server answers it. */
export interface MoneyExplanation {
  id: string;
  entry_id: string;
  reason: ReasonKey;
  words?: string;
  note?: string;
  amount_kobo: number;
  what_it_was: string;
  account: string;
  how: "person" | "recognised" | "rule";
  by: string;
  /** Who said it, as a person reads it ("Ada Obi", "Taskiem", "A member"). */
  by_name?: string;
  at: string;
  undone_by?: string;
  undone_by_name?: string;
  undone_at?: string;
  sent_back?: { entry_id?: string; note?: string; by: string; by_name?: string; at: string };
  /** The sale this money was recorded as (Record what was sold). */
  sale?: ExplainedSale;
  /** What Taskiem recognised it by (how recognised or rule), in words. */
  why?: string;
  /** The payer's rule that marked it (how rule), and whether it still marks money. */
  rule_id?: string;
  rule_open?: boolean;
  /** The payout to our own account this money was paired with. */
  paired_payout?: string;
  /** On the explain answer: the rule Always made. */
  rule?: { id: string; what_it_was: string };
}

/** A sale recorded from money in: its reference and what was sold, in words. */
export interface ExplainedSale {
  id: string;
  reference: string;
  items: string;
  undone_at?: string;
}

/** Money said not to be ours, waiting to be sent back (GET /v1/money/unmatched, to_send_back). */
export interface ToSendBack extends MoneyExplanation {
  channel: string;
  reference: string;
  received_at: string;
  offered_payout?: string;
}

/** What To match says once money is explained. leftKobo: what was left of
 * the payment before; a part of it leaves the rest in To match. */
export function explainedLine(x: Pick<MoneyExplanation, "amount_kobo" | "what_it_was" | "reason" | "sale" | "rule">, leftKobo?: number | null): string {
  const rest = (leftKobo ?? 0) - x.amount_kobo;
  const gone = rest > 0 ? `The other ${naira(rest)} stays in To match.` : "It has left To match.";
  if (x.rule) return `${naira(x.amount_kobo)} marked as ${x.what_it_was}. Money from this payer will be marked the same way from now on; stop it in Money settings. Undo this one on the transaction's page.`;
  if (x.sale) return `${naira(x.amount_kobo)} recorded as sale ${x.sale.reference} (${x.sale.items}): the stock went down. ${gone} Undo it on the transaction's page.`;
  const where = x.reason === "not_ours" ? `It is listed under To send back until you send it back.${rest > 0 ? ` ${gone}` : ""}` : gone;
  return `${naira(x.amount_kobo)} marked as ${x.what_it_was}. ${where} Undo it on the transaction's page.`;
}

/** A person's name for who did something: "you" for the one reading,
 * else the name the server gave (by_name), else a member's name from the
 * list, else "a member". */
export function nameOf(by: string | undefined, byName: string | undefined, names: Map<string, string>, me?: string): string {
  if (by && me && by === me) return "you";
  const n = (byName ?? "").trim();
  // The server's words for who is not a named person ("A member", "An API key") read mid-sentence.
  if (n) return /^(A|An) (member|workflow|API key|assistant|app connected to Taskiem)$/.test(n) ? n.charAt(0).toLowerCase() + n.slice(1) : n;
  return (by && whoWords(by, names, me)) || "a member";
}

/** Who said it: "Said by you", "Said by Ada Obi", "Recognised by Taskiem". */
export function saidBy(x: Pick<MoneyExplanation, "how" | "by" | "by_name">, names: Map<string, string>, me?: string): string {
  if (x.how === "recognised") return "Recognised by Taskiem";
  if (x.how === "rule") return "Recognised by Taskiem";
  return `Said by ${nameOf(x.by, x.by_name, names, me)}`;
}

/** Who undid it: "Undone by Ada Obi". */
export function undoneBy(x: Pick<MoneyExplanation, "undone_by" | "undone_by_name">, names: Map<string, string>, me?: string): string {
  if (!x.undone_by && !x.undone_by_name) return "Undone";
  return `Undone by ${nameOf(x.undone_by, x.undone_by_name, names, me)}`;
}

/** The sale under a reason on What it was: "Sale S-7QX4KD: 2 bags Rice". */
export function saleLine(s: ExplainedSale): string {
  return s.undone_at ? `Sale ${s.reference}: ${s.items}. Undone: the stock came back.` : `Sale ${s.reference}: ${s.items}`;
}

/** How it stands: undone, sent back, or still counting. */
export function explanationState(x: Pick<MoneyExplanation, "undone_at" | "sent_back" | "reason">): "undone" | "sent_back" | "to_send_back" | "counts" {
  if (x.undone_at) return "undone";
  if (x.sent_back) return "sent_back";
  return x.reason === "not_ours" ? "to_send_back" : "counts";
}

/** Whether it can still be undone (not undone, not sent back). */
export const canUndo = (x: Pick<MoneyExplanation, "undone_at" | "sent_back" | "at">) => !x.undone_at && !x.sent_back;

/** The newest first, undone ones after those that count. */
export function explanationsShown<T extends Pick<MoneyExplanation, "at" | "undone_at">>(list: T[] | null | undefined): T[] {
  return [...(list ?? [])].sort((a, b) => Number(!!a.undone_at) - Number(!!b.undone_at) || Date.parse(b.at) - Date.parse(a.at));
}

// --- refusals ---

export type Doing = "explain" | "undo" | "send_back" | "sale";

const REFUSALS: Record<string, string> = {
  nothing_left: "Nothing is left of this payment to explain: all of it already counts towards an invoice, an order or what was said before.",
  reversed: "This money went back or failed, so there is nothing to explain.",
  not_settled: "This money has not arrived yet. Say what it was once it has.",
  customer_credit: "This money is a customer's credit, kept for their next invoice, so it cannot be marked as not for an invoice.",
  not_money_in: "Only money that came in can be marked as not for an invoice.",
  too_much: "That is more than is left of this payment. Make the amount smaller and try again.",
  undone: "This was already undone.",
  not_to_send_back: "Only money marked as not ours can be sent back.",
  not_a_payout: "That is not money the business sent out. Choose another, or say you sent it from your bank.",
  not_yet: "Treating a payer's money the same way every time is coming soon. Say what this one payment was for now.",
  no_payer: "Taskiem was not told who paid this, so it cannot know their money next time. Untick Always and save it for this payment only.",
  paired: "That money sent to our own account is already paired with other money. Say what this was without it.",
  stopped: "This was already stopped: Taskiem no longer marks money from this payer on its own.",
  stock_off: "This business keeps no stock in Taskiem, so a sale cannot be recorded. Mark it as a sale with no invoice instead.",
  key_used: "Something else was recorded from this form. Close it and open it again to record this sale.",
  sale_not_waiting: "That sale was already paid or matched to other money, so it cannot be matched to this.",
  not_free: "This money cannot pay that sale: it is not the sale's amount, or something already counts it.",
};

/** A refusal's code as a sentence a person can act on. */
export function refusalWords(code: string, doing: Doing = "explain"): string {
  if (code === "sent_back") return doing === "send_back" ? "This was already marked as sent back." : "This money was already sent back, so it cannot be undone.";
  return REFUSALS[code] ?? "";
}

/** The error with its refusal in plain words, when the server gave a code we know. */
export function plainRefusal(e: unknown, doing: Doing = "explain"): unknown {
  if (e instanceof ApiError) {
    const code = typeof e.body?.code === "string" ? e.body.code : "";
    const w = code ? refusalWords(code, doing) : "";
    if (w) e.message = w;
  }
  return e;
}

/** Runs a request, its refusal in plain words. */
export async function refusedPlainly<T>(p: Promise<T>, doing: Doing = "explain"): Promise<T> {
  try {
    return await p;
  } catch (e) {
    throw plainRefusal(e, doing);
  }
}

// --- sent back ---

export interface SentBackForm {
  how: "payout" | "bank" | "";
  note: string;
}

/** A new Sent back sheet: the payment out Taskiem found, when it found one. */
export const newSentBack = (offered?: string): SentBackForm => ({ how: offered ? "payout" : "bank", note: offered ? "" : "Sent from my bank" });

export function sentBackProblem(f: SentBackForm): string {
  if (!f.how) return "Say how it was sent back.";
  if (f.how === "bank" && !f.note.trim()) return "Say how it was sent, like Sent from my bank.";
  if (length(f.note) > MAX_NOTE) return `The note is at most ${MAX_NOTE} characters; this is ${length(f.note)}.`;
  return "";
}

/** The POST /v1/money/explanations/{id}/sent-back body. */
export function sentBackRequest(f: SentBackForm, offered?: string): { payout: string } | { note: string } {
  return f.how === "payout" && offered ? { payout: offered } : { note: f.note.trim() };
}

/** How it was sent back, in words. */
export function sentBackWords(s: NonNullable<MoneyExplanation["sent_back"]>, names?: Map<string, string>, me?: string): string {
  const how = s.entry_id ? "Sent back by money the business sent out" : s.note ? `Sent back: ${s.note}` : "Sent back";
  if (!names || (!s.by && !s.by_name)) return how;
  return `${how}, said by ${nameOf(s.by, s.by_name, names, me)}`;
}

// --- To match's two headings ---

/** Could be owed, or not explained yet (GET /v1/money/unmatched). */
export function byOwed<T extends { could_be_owed?: boolean }>(list: T[]): { owed: T[]; notExplained: T[] } {
  return { owed: list.filter((p) => p.could_be_owed), notExplained: list.filter((p) => !p.could_be_owed) };
}

/** Why it could be owed, as the card says it. */
export function owedLine(why: string | undefined): string {
  const w = (why ?? "").trim();
  if (!w) return "It may be for an invoice or order.";
  return /[.!?]$/.test(w) ? w : `${w}.`;
}

// --- a split's rest ---

export interface RestForm {
  on: boolean;
  form: ExplainForm;
}

export const newRest = (): RestForm => ({ on: false, form: newExplainForm(0) });

/** Why the rest cannot be said, or "". */
export function restProblem(r: RestForm, restKobo: number): string {
  if (!r.on) return "";
  if (restKobo <= 0) return "Nothing is left after these parts, so there is no rest to explain.";
  return explainProblem(r.form, restKobo, false);
}

/** The match body's rest, when ticked. */
export function restRequest(r: RestForm): { rest: ExplainBody } | Record<string, never> {
  return r.on ? { rest: explainRequest(r.form, 0, false) } : {};
}

// --- payouts of sales counted twice (docs/spec/reconciliation-plan.md, R0) ---

export const REVIEW_SETTLEMENTS_PATH = "/v1/money/settlements/review";

/** Money marked as other income that reads as payouts of sales already counted (GET /v1/money/unmatched, counted_twice). */
export interface CountedTwice {
  count: number;
  amount_kobo: number;
  words: string[] | null;
}

/** What is asked about it: "₦40,000 marked “POS settlement” may be counted twice". */
export function countedTwiceHead(x: CountedTwice): string {
  const words = (x.words ?? []).slice(0, 2).map((w) => `“${w}”`);
  return `${naira(x.amount_kobo)} marked ${words.length ? words.join(" and ") : "as other income"} may be counted twice`;
}

export function countedTwiceLine(x: CountedTwice): string {
  return `${x.count === 1 ? "1 payment is" : `${x.count} payments are`} counted as other income, and Taskiem also counted the sales when customers paid. Was this your POS or payment company sending you those sales?`;
}

// --- Money in by kind ---

export interface InByKind {
  invoices_and_orders_kobo: number;
  sales_kobo: number;
  owner_money_kobo: number;
  loans_kobo: number;
  own_transfers_kobo: number;
  other_kobo: number;
  other_by_words: { words: string; kobo: number }[] | null;
  to_send_back_kobo: number;
  customer_credit_kobo: number;
  not_explained_kobo: number;
}

/** One line of the card: its name, the money, a line under it, and the
 * Transactions filter it opens (or To match). */
export interface KindRow {
  key: string;
  label: string;
  kobo: number;
  sub: string;
  filter?: Record<string, string>;
  toMatch?: boolean;
}

/** How many of the business's own words Other names. */
export const OTHER_NAMED = 3;

/** Other, by the business's own words: its most used by name. */
export function otherWords(list: InByKind["other_by_words"]): string {
  const l = [...(list ?? [])].sort((a, b) => b.kobo - a.kobo);
  if (l.length === 0) return "In your own words; counted as other income";
  const named = l.slice(0, OTHER_NAMED).map((w) => `${w.words} ${naira(w.kobo)}`);
  return l.length > OTHER_NAMED ? `${named.join(", ")} and ${l.length - OTHER_NAMED} more` : named.join(", ");
}

/** The card's lines, in the spec's order (§8.3), those with money only; Not explained yet always. */
export function kindRows(k: InByKind): KindRow[] {
  const explained = (reason: ReasonKey) => ({ direction: "in", matched: "explained", reason });
  const rows: KindRow[] = [
    { key: "invoices", label: "Invoices and orders", kobo: k.invoices_and_orders_kobo, sub: "Counted towards an invoice or an order", filter: { direction: "in", matched: "yes" } },
    { key: "sales", label: "Sales", kobo: k.sales_kobo, sub: "Card and cash takings, counter sales and sales with no invoice", filter: { direction: "in", sales: "all" } },
    { key: "owner_money", label: "Owner's money", kobo: k.owner_money_kobo, sub: "The owner or a partner put their own money in", filter: explained("owner_money") },
    { key: "loans", label: "Loans", kobo: k.loans_kobo, sub: "Money borrowed, to be paid back", filter: explained("loan") },
    { key: "own_transfers", label: "From our own accounts", kobo: k.own_transfers_kobo, sub: "Moved from another of our accounts", filter: explained("own_transfer") },
    { key: "other", label: "Other", kobo: k.other_kobo, sub: otherWords(k.other_by_words), filter: explained("other") },
    { key: "to_send_back", label: "To send back", kobo: k.to_send_back_kobo, sub: "Sent to us by mistake", filter: explained("not_ours") },
    { key: "customer_credit", label: "Customers' credit", kobo: k.customer_credit_kobo, sub: "Paid in beyond their invoices, kept for their next one" },
  ];
  return [
    ...rows.filter((r) => r.kobo > 0),
    { key: "not_explained", label: "Not explained yet", kobo: k.not_explained_kobo, sub: k.not_explained_kobo > 0 ? "Say what it was on To match" : "Nothing waiting to be explained", toMatch: true },
  ];
}

/** A Transactions link (with its period) narrowed to a kind's filter. */
export function kindLink(transactions: string, filter: Record<string, string>): string {
  const [path, query = ""] = transactions.split("?");
  const q = new URLSearchParams(query);
  for (const [k, v] of Object.entries(filter)) q.set(k, v);
  return `${path}?${q}`;
}

/** A share of money in, for the bar under each line: 0 to 100. */
export function share(kobo: number, total: number): number {
  if (total <= 0 || kobo <= 0) return 0;
  return Math.max(1, Math.min(100, Math.round((kobo / total) * 100)));
}

/** The words for Income under Money in. */
export function incomeLine(inKobo: number, incomeKobo: number): string {
  const apart = inKobo - incomeKobo;
  return apart > 0 ? `${naira(apart)} of money in is the owner's money, loans, our own transfers or money to send back.` : "All of money in is income.";
}

export { whoWords };

/** Who may do what (§6.12, Q5): invoice.read sees what money was; invoice.manage says it, undoes it and sends it back. */
export function explainAccess(can: (perm: string) => boolean): { see: boolean; act: boolean } {
  return { see: can("invoice.read") || can("invoice.manage"), act: can("invoice.manage") };
}

// --- Record what was sold (Q9) ---

/** One line of the sale: an item from stock, how many, its price for one (empty: the item's). */
export interface SaleLineForm {
  item_id: string;
  quantity: string;
  price: string;
}

/** Record what was sold: the lines, the amount of the money the sale was
 * (empty: the lines' prices added up), a note shared with the sale. */
export interface MoneySaleForm {
  lines: SaleLineForm[];
  amount: string;
}

export const newSaleLine = (): SaleLineForm => ({ item_id: "", quantity: "1", price: "" });
export const newMoneySale = (): MoneySaleForm => ({ lines: [newSaleLine()], amount: "" });

/** What can be sold from stock: products, not materials, not a product of sizes (its sizes are sold). */
export function sellable(items: StockItem[] | null | undefined): StockItem[] {
  return (items ?? []).filter((i) => !i.material && !(i.choices && i.choices.length > 0));
}

const wholeNumber = (s: string) => (/^\s*\d+\s*$/.test(s) ? Number(s) : NaN);

/** The lines' prices added up, in kobo, or null when one is unknown. */
export function saleLinesKobo(items: StockItem[], f: MoneySaleForm): number | null {
  let sum = 0;
  for (const l of f.lines) {
    const it = items.find((i) => i.id === l.item_id);
    const n = wholeNumber(l.quantity);
    const p = l.price.trim() !== "" ? toKobo(l.price) : it?.price_kobo;
    if (!it || Number.isNaN(n) || p === undefined || Number.isNaN(p)) return null;
    sum += p * n;
  }
  return sum;
}

/** The amount the sale is of the money, in kobo: as typed, else the lines' prices. */
export function saleAmountKobo(items: StockItem[], f: MoneySaleForm): number | null {
  if (f.amount.trim() !== "") {
    const k = toKobo(f.amount);
    return k === undefined || Number.isNaN(k) ? null : k;
  }
  return saleLinesKobo(items, f);
}

/** Why the sale cannot be recorded, or "". */
export function moneySaleProblem(items: StockItem[], f: MoneySaleForm, leftKobo: number, note = ""): string {
  if (f.lines.length === 0) return "Add what was sold.";
  for (const l of f.lines) {
    const it = items.find((i) => i.id === l.item_id);
    if (!it) return "Choose the item sold on each line.";
    const n = wholeNumber(l.quantity);
    if (Number.isNaN(n) || n <= 0 || n > 1_000_000) return `How many ${it.name} is a whole number, like 2.`;
    if (l.price.trim() !== "") {
      const p = toKobo(l.price);
      if (p === undefined || Number.isNaN(p) || p < 0) return `The price of ${it.name} is an amount, like 4,500.`;
    }
  }
  if (f.amount.trim() !== "") {
    const k = toKobo(f.amount);
    if (k === undefined || Number.isNaN(k) || k <= 0) return "Type the amount as naira, like 20,000.";
  } else {
    const missing = f.lines.find((l) => l.price.trim() === "" && items.find((i) => i.id === l.item_id)?.price_kobo === undefined);
    if (missing) return `${items.find((i) => i.id === missing.item_id)?.name ?? "An item"} has no price: give its price, or the amount.`;
  }
  const amount = saleAmountKobo(items, f);
  if (amount === null || amount <= 0) return "The sale comes to ₦0. Give a price or the amount.";
  if (amount > leftKobo) return `That is more than the ${naira(leftKobo)} left of this payment. Make the amount smaller, or sell fewer.`;
  if (length(note) > MAX_NOTE) return `The note is at most ${MAX_NOTE} characters; this is ${length(note)}.`;
  return "";
}

export interface MoneySaleBody {
  lines: { item_id: string; quantity: number; price_kobo?: number }[];
  amount_kobo: number;
  note?: string;
}

/** The POST /v1/money/entries/{id}/sale body: the amount always sent, so
 * the prices and the money can differ. */
export function moneySaleRequest(items: StockItem[], f: MoneySaleForm, note = ""): MoneySaleBody {
  const body: MoneySaleBody = {
    lines: f.lines.map((l) => {
      const line: { item_id: string; quantity: number; price_kobo?: number } = { item_id: l.item_id, quantity: wholeNumber(l.quantity) };
      if (l.price.trim() !== "") line.price_kobo = toKobo(l.price);
      return line;
    }),
    amount_kobo: saleAmountKobo(items, f) ?? 0,
  };
  if (note.trim()) body.note = note.trim();
  return body;
}

/** What the lines come to, in words, for the amount's hint. */
export function saleLinesWords(items: StockItem[], f: MoneySaleForm, leftKobo: number): string {
  const t = saleLinesKobo(items, f);
  if (t === null) return `Leave it empty for the items' prices. ${naira(leftKobo)} is left of this payment.`;
  return `Leave it empty for ${naira(t)}, the items' prices. ${naira(leftKobo)} is left of this payment; the rest can be explained or matched after.`;
}

export const salePath = (entry: string) => `/v1/money/entries/${encodeURIComponent(entry)}/sale`;

/** Whether to ask again with the same Idempotency-Key: only when no answer
 * came (the network), or the server was busy (429) or failed (5xx), as the
 * sale may have been recorded. Any other answer: a new key next time. */
export function keepSaleKey(e: unknown): boolean {
  if (!(e instanceof ApiError)) return true;
  return e.status === 0 || e.status === 429 || e.status >= 500;
}

/** A fresh Idempotency-Key for recording a sale. */
export const newSaleKey = () => `web-sale-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`;

/** Where recording a sale is offered: money in naira, the Stock area on,
 * stock kept with something to sell, and a person who may edit tables too. */
export function canRecordSale(o: { stockArea: boolean; tableEdit: boolean; keepsStock: boolean; items: number; currency?: string }): boolean {
  return o.stockArea && o.tableEdit && o.keepsStock && o.items > 0 && !o.currency;
}

/** One line in words, for the sheet's summary: "2 bags Rice". */
export function saleLineWords(items: StockItem[], l: SaleLineForm): string {
  const it = items.find((i) => i.id === l.item_id);
  const n = wholeNumber(l.quantity);
  return it && !Number.isNaN(n) ? `${quantity(n, it.unit)} ${it.name}` : "";
}

// --- the sale To match offers (§4.4) ---

/** A sale waiting for money of this payment's amount (GET /v1/money/unmatched, offered_sale). */
export interface OfferedSale {
  id: string;
  reference: string;
  amount_kobo: number;
  items: string;
  sold_at: string;
}

/** "Sale S-12 (2 bags Rice) — same day, same amount, recorded at 10:15". */
export function offeredSaleLine(o: OfferedSale): string {
  return `Sale ${o.reference} (${o.items}) — same day, same amount, recorded ${fmtClock(o.sold_at)}`;
}

/** "at 10:15", in the same clock as the card's Received (the browser's). */
function fmtClock(at: string): string {
  const d = new Date(at);
  if (Number.isNaN(d.getTime())) return "the same day";
  return `at ${d.toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit", hourCycle: "h23" })}`;
}

/** The body that takes the offered sale. */
export const offeredSaleRequest = (o: OfferedSale) => ({ sale_id: o.id });

/** What To match says once the offered sale is taken. */
export const offeredSaleDone = (o: OfferedSale) => `${naira(o.amount_kobo)} matched to sale ${o.reference}. It has left To match.`;

// --- a family's claim beside money someone explained (§6.9) ---

/** Money said not to be for an invoice that a family's claim could be (a claim's `explained`). */
export interface ExplainedNear extends MoneyExplanation {
  channel: string;
  reference: string;
  received_at: string;
  entry_amount_kobo?: number | null;
}

/** "Maybe this: ₦40,000 on 3 Dec 2026 via Paystack (main), marked Donation by Ada Bursar". */
export function explainedNearLine(x: ExplainedNear, names: Map<string, string> = new Map(), me?: string): string {
  const via = channelWords(x.channel);
  const by = x.how === "person" ? ` by ${nameOf(x.by, x.by_name, names, me)}` : " by Taskiem";
  return `Maybe this: ${naira(x.amount_kobo)} on ${dateLabel(x.received_at)}${via ? ` via ${via}` : ""}, marked ${x.what_it_was}${by}`;
}

/** What the claim says once that money is undone. */
export const explainedNearUndone = (x: Pick<ExplainedNear, "amount_kobo">) =>
  `Undone: ${naira(x.amount_kobo)} is back in To match, to match to the student's fees.`;
