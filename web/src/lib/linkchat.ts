// The conversation between linked businesses (business links L3;
// docs/spec/business-links.md §5.5, §8): the API's shapes, and how a
// message, a card and the list read, in WhatsApp's words.

import { naira } from "./invoices";
import { cmpTime } from "./stamp";
import { whenWords } from "./time";
import type { DealCard } from "./deals";
import { payCard, type OrderLater, type OrderPay, type OrderWaits } from "./orderpay";
import type { Mention } from "./mentions";
import type { FileFacts } from "./chatfiles";

export type DocKind = "order" | "purchase" | "invoice" | "bill" | "delivery" | "dispatch" | "receipt" | "credit";

/** A payment's receipt, RCT-YYYY-NNNN, made by Taskiem for the business
 * (docs/spec/invoices-and-money-log.md §6.7). */
export interface ReceiptCard {
  id: string;
  number: string;
  invoice_id?: string;
  invoice_number?: string;
  order_reference?: string;
  amount_kobo: number;
  total_kobo: number;
  left_kobo: number;
  method: string;
  method_detail?: string;
  paid_at: string;
  voided: boolean;
  voided_at?: string;
  void_reason?: string;
  /** The public check page. */
  link?: string;
}

/** Money kept as the customer's credit, CRN-YYYY-NNNN. */
export interface CreditNoteCard {
  id: string;
  number: string;
  invoice_id: string;
  invoice_number: string;
  amount_kobo: number;
  reason: string;
  method: string;
  issued_at: string;
  link?: string;
}

/** How a receipt was paid: "Bank transfer, Wema Bank", "Taskiem wallet". */
export function receiptMethod(r: Pick<ReceiptCard, "method" | "method_detail">): string {
  const word =
    { transfer: "Bank transfer", wallet: "Taskiem wallet", card: "Card", cash: "Cash", credit: "Credit" }[r.method] ?? "Other";
  return r.method_detail && r.method !== "wallet" ? `${word}, ${r.method_detail}` : word;
}

/** A receipt's facts on its card: what it was for, how it was paid, and
 * Paid in full or what is still to pay after it; a voided one, why. */
export function receiptFacts(r: Pick<ReceiptCard, "invoice_number" | "order_reference" | "method" | "method_detail" | "left_kobo"> & Partial<Pick<ReceiptCard, "voided" | "void_reason">>): string {
  return [
    [r.invoice_number, r.order_reference ? `order ${r.order_reference}` : ""].filter(Boolean).join(" · "),
    `Paid by ${receiptMethod(r)}`,
    r.voided ? `Voided${r.void_reason ? `: ${r.void_reason}` : ""}` : r.left_kobo > 0 ? `${naira(r.left_kobo)} still to pay` : "Paid in full",
  ]
    .filter(Boolean)
    .join(" · ");
}

/** A receipt's or credit note's PDF from its card in a linked chat: the
 * seller's own (mine), or the buyer's copy read through the link
 * (§6.7, "The paper and the check page"); "" for neither. */
export function paperPDF(card: Pick<DocCard, "receipt" | "credit">, mine: boolean, link: string): string {
  const r = card.receipt;
  const c = card.credit;
  if (mine) {
    if (r) return `/v1/receipts/${encodeURIComponent(r.id)}/pdf`;
    if (c) return `/v1/credit-notes/${encodeURIComponent(c.id)}/pdf`;
    return "";
  }
  if (!link) return "";
  const base = `/v1/link-chats/${encodeURIComponent(link)}`;
  if (r) return `${base}/receipts/${encodeURIComponent(r.id)}/pdf`;
  if (c) return `${base}/credit-notes/${encodeURIComponent(c.id)}/pdf`;
  return "";
}

/** A document event in the conversation, naming our own document. */
export interface DocCard {
  doc: DocKind;
  event: string;
  reference: string;
  id?: string;
  amount_kobo?: number;
  /** A deal: what it comes to at the seller's own prices. */
  was_kobo?: number;
  /** A deal as it stood when the card was posted: steps, newest last. */
  deal?: DealCard;
  note?: string;
  /** An order paid now: how its payment stood when the card was posted. */
  pay?: OrderPay;
  /** An order paid later: on whose terms, when the card was posted. */
  later?: OrderLater;
  /** A new order's, on the seller's side: why it waits for it. */
  waits?: OrderWaits;
  /** A receipt's card (doc receipt): the receipt. */
  receipt?: ReceiptCard;
  /** A credit note's card (doc credit). */
  credit?: CreditNoteCard;
  /** A payment they say they made outside Taskiem (event declared): its
   * claim, as it stands (invoices-and-money-log.md §6.10). */
  claim?: ClaimCard;
}

/** A claim on its card: open, confirmed (counted) or not_received. */
export interface ClaimCard {
  id: string;
  status: "open" | "confirmed" | "not_received";
  amount_kobo: number;
  how: "transfer" | "cash" | "other";
  counted_kobo?: number;
  left_kobo?: number;
  by?: string;
  at?: string;
}

/** How a claim says it was paid, in a line. */
export function claimHow(how: string): string {
  return how === "cash" ? "in cash" : how === "other" ? "another way" : "by transfer";
}

/** A claim's card in words, on our side (mine: we said we paid). */
export function claimLine(claim: ClaimCard, mine: boolean, other: string): string {
  const paid = claimHow(claim.how);
  if (!mine)
    return claim.status === "confirmed"
      ? `${other} said it paid ${paid} · you confirmed it`
      : claim.status === "not_received"
        ? `${other} said it paid ${paid} · you said you didn't get it`
        : `${other} says it paid ${paid}`;
  return claim.status === "confirmed"
    ? `You said you paid ${paid} · ${other} confirmed it`
    : claim.status === "not_received"
      ? `You said you paid ${paid} · ${other} hasn't got it yet`
      : `You said you paid ${paid}`;
}

/** One emoji on a message: how many gave it, whether you did, and who (first names). */
export interface Reaction {
  emoji: string;
  count: number;
  mine?: boolean;
  by?: string[];
}

/** The six emoji a message may be reacted to with. */
export const REACTIONS = ["👍", "❤️", "😂", "😮", "😢", "🙏"] as const;

/** The reactions with `emoji` given or taken back by us, as the server will answer. */
export function toggleReaction(
  list: Reaction[] | undefined,
  emoji: string,
  mine: boolean,
  me = "You",
): Reaction[] {
  // Our own reaction (one at most) comes off wherever it was.
  const out: Reaction[] = [];
  for (const r of list ?? []) {
    if (!r.mine) out.push(r);
    else if (r.count > 1)
      out.push({
        ...r,
        count: r.count - 1,
        mine: false,
        by: r.by?.filter((n) => n !== me),
      });
  }
  if (!mine) return out;
  const at = out.findIndex((r) => r.emoji === emoji);
  if (at >= 0) {
    const r = out[at] as Reaction;
    out[at] = {
      ...r,
      count: r.count + 1,
      mine: true,
      by: [...(r.by ?? []), me],
    };
  } else out.push({ emoji, count: 1, mine: true, by: [me] });
  return out;
}

/** The words for a reaction chip: "👍 2: Owner, Ada". */
export function reactionWords(r: Reaction): string {
  const who = (r.by ?? []).join(", ");
  return `${r.emoji} ${r.count}${who ? `: ${who}` : ""}`;
}

export interface Quote {
  pair_id: string;
  mine: boolean;
  kind: "text" | "card" | "diary" | "taskiem";
  body?: string;
  card?: DocCard;
  attachment?: Attachment;
}

/** A photo, a PDF, a document or a voice note sent with a message; each
 * business keeps its own copy, streamed by fileURL. Its facts (a PDF's
 * pages and picture, a photo's size, a document's family) are FileFacts'. */
export interface Attachment extends FileFacts {
  kind: "photo" | "file" | "voice";
  type: string;
  size: number;
  name?: string;
}

/** A link's preview (chat-previews-and-editing.md §2): the page's host,
 * title, description and site's name; its picture's size, the picture
 * itself at the chat's previews route (Taskiem's own copy); or a link to
 * Taskiem itself, not fetched, shown as a plain card. */
export interface LinkPreview {
  url: string;
  host: string;
  title: string;
  description?: string;
  site?: string;
  taskiem?: "order" | "invoice" | "payment" | "form" | "chat" | "store" | "link";
  image?: { w: number; h: number };
}

export interface LinkMessage {
  id: string;
  link: string;
  mine: boolean;
  /** diary: a change we made with a chat tool, on our side only.
   * taskiem: what Taskiem answered a "@Taskiem" typed here, on our side
   * only (asked, and the answer as body). */
  kind: "text" | "card" | "diary" | "taskiem";
  body?: string;
  /** On a taskiem note, the words asked of Taskiem. */
  asked?: string;
  sender_name?: string;
  /** Who of this business sent it (our own messages only): Edit is theirs alone. */
  sender?: string;
  card?: DocCard;
  attachment?: Attachment;
  forwarded?: boolean;
  preview?: LinkPreview;
  mentions?: Mention[];
  reply?: Quote;
  read_at?: string;
  created_at: string;
  /** When its sender last changed its words ("Edited"), and how many times
   * (chat-previews-and-editing.md §3). */
  edited_at?: string | null;
  edits?: number;
  /** The people's emoji on it, from both businesses (see Reaction). */
  reactions?: Reaction[];
  /** You starred it (a star is yours alone). */
  starred?: boolean;
  /** The payment (or batch) a diary line on our side is about. */
  payment?: string;
  batch?: string;
  /** Only in the browser: a message still being sent, or not sent (Retry). */
  local?: "sending" | "failed";
  /** Why a local message was not sent, in words. */
  localError?: string;
  /** A local photo's preview (a data URL: the page shows no blob URLs). */
  localPreview?: string;
}

export interface Conversation {
  link: string;
  business: string;
  name: string;
  /** The business has a logo (see `logoSrc`). */
  logo?: boolean;
  state: "active" | "ended";
  /** False: they trade without a connection (docs/spec/business-links.md
   * §16.12), and how an ask to connect stands, when one does. */
  connected?: boolean;
  connect?: "requested" | "asked_us";
  last?: LinkMessage;
  unread: number;
  muted: boolean;
  archived: boolean;
  pinned: boolean;
  typing: boolean;
}

const VERB: Record<string, string> = {
  ordered: "sent order",
  offered: "made an offer on order",
  countered: "countered on order",
  auto_accepted: "sent order (accepted by itself)",
  auto_changed: "sent order (changed to our prices by itself)",
  proposed: "drafted order",
  confirmed: "confirmed order",
  accept: "accepted order",
  decline: "declined order",
  change: "asked to change order",
  change_accepted: "accepted the change to order",
  ready: "prepared order",
  dispatched: "sent out order",
  delivered: "delivered order",
  cancel: "cancelled order",
  cancel_agreed: "agreed to cancel order",
  cancelled_by_buyer: "cancelled order",
  cancelled_to_pay: "cancelled order",
  cancel_asked: "asked to cancel order",
  keep: "kept order",
  received: "received all of order",
  short: "said some is missing from order",
  agree: "agreed the count for order",
  bill: "sent invoice",
  declared: "said it paid invoice",
  queried: "queried invoice",
  resolved: "settled the query on invoice",
  reminder: "sent a reminder about invoice",
  amended: "changed invoice",
  voided: "cancelled invoice",
};

/** A delivery's events, from either side (docs/spec/chat-riders.md). */
const DELIVERY_VERB: Record<string, string> = {
  offered: "offered delivery",
  accepted: "took delivery",
  cant: "passed on delivery",
  picked_up: "picked up",
  arrived: "arrived with",
  delivered: "delivered",
  passed: "let the offer run out on delivery",
  withdrawn: "withdrew the offer of delivery",
  released: "took back delivery",
};

export function isDelivery(card: Pick<DocCard, "doc">): boolean {
  return card.doc === "delivery" || card.doc === "dispatch";
}

/** The events of paying a bill by transfer (the payments flow, part 1):
 * a number given, and the money landing in full or in part. */
export const TRANSFER_EVENTS = ["transfer", "transfer_paid", "transfer_part"];

/** Whether a card is about a bill's money landing by transfer. */
export const isTransferPaid = (card: Pick<DocCard, "event">) =>
  card.event === "transfer_paid" || card.event === "transfer_part";

/** When a transfer card's number stops taking money: its note is the
 * number's expiry (older cards carry none). */
export function transferUntil(card: Pick<DocCard, "event" | "note">): number | null {
  if (card.event !== "transfer" || !card.note) return null;
  const t = Date.parse(card.note);
  return Number.isNaN(t) ? null : t;
}

/** A transfer card's number has run out (nothing landed in time). */
export function transferExpired(
  card: Pick<DocCard, "event" | "note">,
  now: number = Date.now(),
): boolean {
  const t = transferUntil(card);
  return t !== null && t <= now;
}

/** What a card's line knows beyond the card: the clock, and the later
 * card that says the number was paid into. */
export interface CardContext {
  now?: number;
  /** A later transfer_paid or transfer_part card for the same bill. */
  settled?: Pick<DocCard, "event">;
}

/** Paying by transfer in words: the buyer's side (a bill) and the
 * seller's (an invoice). */
function transferLine(card: DocCard, mine: boolean, other: string, ctx: CardContext): string {
  const buyer = card.doc === "bill";
  const amount = card.amount_kobo !== undefined ? naira(card.amount_kobo) : "";
  switch (card.event) {
    case "transfer_paid":
      return `${buyer ? "Paid" : `${other} paid`}${amount ? ` ${amount}` : ""} by transfer`;
    case "transfer_part":
      return buyer
        ? `Part paid by transfer${amount ? `: ${amount} so far` : ""}`
        : `${other} paid part by transfer`;
  }
  // A number given: paying, until money lands or the number runs out.
  if (ctx.settled)
    return ctx.settled.event === "transfer_paid"
      ? buyer
        ? "You paid by transfer"
        : `${other} paid by transfer`
      : buyer
        ? "You paid part by transfer"
        : `${other} paid part by transfer`;
  if (transferExpired(card, ctx.now))
    return buyer
      ? "Your account number expired"
      : `${other}'s account number expired`;
  return mine ? "You are paying by transfer" : `${other} is paying by transfer`;
}

/** A card in words: "You sent order P-7QX4KD", "Dangote Stores sent invoice INV-0042". */
export function cardLine(
  card: DocCard,
  mine: boolean,
  other: string,
  ctx: CardContext = {},
): string {
  const who = mine ? "You" : other;
  if (card.claim) return claimLine(card.claim, mine, other);
  const pay = payCard(card, other);
  if (pay) return pay.title;
  // Receipts and credit notes Taskiem made: the line the server gave
  // this side ("Vedhub paid ₦1,400 by transfer").
  if (card.doc === "receipt")
    return card.event === "voided" ? `Receipt ${card.reference} was voided` : card.note || `Receipt ${card.reference}`;
  if (card.doc === "credit") return (card.note ?? "").split("\n")[0] || `Credit note ${card.reference}`;
  if (isDelivery(card)) {
    const verb = DELIVERY_VERB[card.event] ?? card.event.replaceAll("_", " ");
    return `${who} ${verb} ${card.reference}`;
  }
  if (TRANSFER_EVENTS.includes(card.event) && (card.doc === "invoice" || card.doc === "bill"))
    return transferLine(card, mine, other, ctx);
  const verb =
    VERB[card.event] ??
    `${card.event.replaceAll("_", " ")} ${card.doc === "invoice" || card.doc === "bill" ? "invoice" : "order"}`;
  return `${who} ${verb} ${card.reference}`;
}

/** Where a card's document opens. */
export function cardHref(card: DocCard): string {
  const id = encodeURIComponent(card.id ?? card.reference);
  switch (card.doc) {
    case "order":
    case "delivery":
      return `/trade-orders/${id}`;
    case "dispatch":
      return `/storefront/orders/${encodeURIComponent(card.reference)}`;
    case "purchase":
      return `/purchases/${id}`;
    case "invoice":
      return `/invoices/${id}`;
    default:
      return `/bills/${id}`;
  }
}

/** A card's second line: the amount, and a word. */
export function cardSub(card: DocCard, now: number = Date.now(), other = "", current?: DocCard): string {
  const pay = payCard(card, other, current, new Date(now));
  if (pay) return pay.sub;
  // Paid by transfer: the line says the amount already.
  if (isTransferPaid(card)) return "";
  // A number given: its note is when it runs out, not words to quote.
  const until = transferUntil(card);
  if (until !== null)
    return [
      card.amount_kobo !== undefined ? naira(card.amount_kobo) : "",
      until <= now ? "Number expired" : `Good until ${whenWords(new Date(until), new Date(now))}`,
    ]
      .filter(Boolean)
      .join(" · ");
  return [
    card.amount_kobo !== undefined ? naira(card.amount_kobo) : "",
    card.was_kobo !== undefined && card.was_kobo > (card.amount_kobo ?? 0)
      ? `was ${naira(card.was_kobo)}`
      : "",
    card.note ? `“${card.note}”` : "",
  ]
    .filter(Boolean)
    .join(" · ");
}

/** What an attachment is, in a word: "Photo", "Voice note", or the file's name. */
export function attachmentLabel(a: Attachment): string {
  if (a.kind === "photo") return "Photo";
  if (a.kind === "voice") return "Voice note";
  return a.name || "File";
}

/** A file's size: 820 KB, 1.4 MB. */
export function fileSize(bytes: number): string {
  if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

/** Where this business's own copy of a message's file is streamed from. */
export function fileURL(m: Pick<LinkMessage, "link" | "id">): string {
  return `/v1/link-chats/${encodeURIComponent(m.link)}/files/${encodeURIComponent(m.id)}`;
}

/** A message as one line: the list's preview, and a quote. */
export function previewLine(
  m: Pick<LinkMessage, "mine" | "kind" | "body" | "card" | "attachment">,
  other: string,
): string {
  if (m.kind === "card" && m.card) return cardLine(m.card, m.mine, other);
  if (m.kind === "diary") return `✓ ${m.body ?? ""}`;
  if (m.kind === "taskiem") return `Taskiem: ${m.body ?? ""}`;
  const words = m.attachment
    ? [attachmentLabel(m.attachment), m.body].filter(Boolean).join(": ")
    : (m.body ?? "");
  return (m.mine ? "You: " : "") + words;
}

/** The message a reply answers, whose it is said over it: never "You" twice. */
export function quoteLine(
  m: Pick<LinkMessage, "mine" | "kind" | "body" | "card" | "attachment">,
  other: string,
): string {
  const line = previewLine(m, other);
  return m.mine && m.kind !== "card" && line.startsWith("You: ") ? line.slice(5) : line;
}

/** The day a message falls in, as the stream's divider says it. */
export function dayLabel(iso: string, now: Date = new Date()): string {
  const d = new Date(iso);
  const day = (x: Date) =>
    new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const diff = Math.round((day(now) - day(d)) / 86_400_000);
  if (diff === 0) return "Today";
  if (diff === 1) return "Yesterday";
  if (diff < 7) return d.toLocaleDateString("en-GB", { weekday: "long" });
  return d.toLocaleDateString("en-GB", {
    day: "numeric",
    month: "long",
    year: "numeric",
  });
}

/** A message's time in its bubble's corner: 09:41. */
export function clock(iso: string): string {
  return new Date(iso).toLocaleTimeString("en-GB", {
    hour: "2-digit",
    minute: "2-digit",
  });
}

/** The list's time: today's clock, else the day. */
/** The conversations a search narrows the list to, as WhatsApp does from the
 * first letter: every word typed begins a word in the business's name or in
 * its last message. Archived ones are searched too. */
export function matchChats(convs: Conversation[], q: string): Conversation[] {
  const words = q.toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) return [];
  return convs.filter((c) => {
    // Each word typed begins a word of the name or of the last message,
    // so "d" finds Dangote and not Ada.
    const hay = `${c.name} ${c.last ? previewLine(c.last, c.name) : ""}`.toLowerCase().split(/[^\p{L}\p{N}']+/u).filter(Boolean);
    return words.every((w) => hay.some((h) => h.startsWith(w)));
  });
}

export function listTime(iso: string, now: Date = new Date()): string {
  const label = dayLabel(iso, now);
  return label === "Today" ? clock(iso) : label;
}

/** Messages grouped by day, oldest first. */
export function byDay(
  list: LinkMessage[],
  now: Date = new Date(),
): { day: string; messages: LinkMessage[] }[] {
  const out: { day: string; messages: LinkMessage[] }[] = [];
  for (const m of list) {
    const day = dayLabel(m.created_at, now);
    const last = out[out.length - 1];
    if (last && last.day === day) last.messages.push(m);
    else out.push({ day, messages: [m] });
  }
  return out;
}

/** Messages merged by id, oldest first (a newer page after an older one). */
export function merge(a: LinkMessage[], b: LinkMessage[]): LinkMessage[] {
  const seen = new Map<string, LinkMessage>();
  for (const m of [...a, ...b]) seen.set(m.id, m);
  return [...seen.values()].sort(
    (x, y) =>
      cmpTime(x.created_at, y.created_at) || x.id.localeCompare(y.id),
  );
}

/** A linked business's logo through the API (the app's content policy allows images from its own origin only). */
export const logoSrc = (business: string) => `/v1/links/${business}/logo`;
