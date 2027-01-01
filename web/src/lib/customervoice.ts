// Customers and parents by voice (docs/spec/voice.md §35, V7; drawings
// v7-1 and v7-2): a customer's voice note kept to play back (D24), what
// was answered at once from their own records, an order or a promise to
// pay said in their words (a card for staff: nothing is made until staff
// tap it), the notice said once in the thread, and Settings › Voice ›
// Customers' voice notes. The same on the business's customer chat and on
// the person's own chats with a business. The phone has the same words
// (mobile/lib/chat/, mobile/lib/voice/). Pure helpers, tested on their own.

import { draftPickup, type DraftPickupPlace, type OrdersOfChat } from "./customerorders";
import { ApiError } from "../api";
import { dayLabel, lagosDay } from "./bookings";
import { formatPrice } from "./storefront";

/** A customer's voice note on a message (contract A1). */
export interface MessageVoice {
  seconds: number;
  /** What was said, in words; empty when it was not put in words (over the
   * month's voice minutes, or voice off). */
  words: string;
  /** Until when the recording is kept to play back: the business's
   * current keeping time, as the server sends it; null once the
   * recording is gone (deleted, or past keeping). */
  kept_until?: string | null;
  /** The customer deleted the recording (DELETE on WhatsApp, or Delete in
   * the app): the business's thread says so. */
  deleted_by?: "customer" | "";
  /** It can be played: kept, and not yet deleted. */
  playable: boolean;
  /** The answer sent at once ("on its way with Bayo"), or empty. */
  answered?: string;
  /** What became of it: being put in words, answered at once, for the
   * business's staff (with no words, the speech service failed), kept but
   * not put in words (over the month's voice minutes), or nothing heard in
   * it. */
  state?: "reading" | "answered" | "to_business" | "not_worded" | "nothing_heard";
  /** Not put in words because it is over a minute long. */
  too_long?: boolean;
  /** The person's side: the quiet line when it went to the business's
   * staff ("Sent to Bola Stores: they answer this one themselves."), only
   * when state is to_business. */
  quiet?: string;
}

/** An order said in the customer's words (contract A4). */
export interface SuggestedOrderLine {
  name: string;
  qty: number;
  price_kobo?: number;
  /** Empty: nothing in the catalogue was matched. */
  product_id?: string;
}

export interface SuggestedOrder {
  /** The order draft it is: Change it opens it in the order form. */
  draft_id?: string;
  /** The draft's version shown: Make the order sends it back. */
  version?: number;
  lines: SuggestedOrderLine[];
  /** Where to, or empty. */
  delivery?: string;
  total_kobo: number;
  /** It can be made as it stands (false: a line waits on a question). */
  ready?: boolean;
  /** Made: the order it became. */
  made?: { reference?: string; order_status?: string };
}

/** A promise to pay in a parent's words (contract A5). */
export interface SuggestedPlan {
  student_id: string;
  student_name?: string;
  owed_kobo?: number;
  parts: { amount_kobo: number; on: string }[];
  /** Recorded: the plan it became. */
  made?: { plan_id?: string };
}

/** What a voice note, an order or a promise adds to a message, on either
 * side. */
export interface VoiceParts {
  voice?: MessageVoice | null;
  /** A typed question answered at once: the answer sent. */
  answered?: string;
  suggested_order?: SuggestedOrder | null;
  suggested_plan?: SuggestedPlan | null;
}

/** Settings › Voice › Customers' voice notes (contract A3). */
export interface CustomerVoiceSettings {
  answer_at_once: boolean;
  /** The business's voice keeping time (read-only here). */
  keep_days: number;
}

/** Where a customer's kept voice note is played: staff, or the person. */
export const staffVoiceURL = (chat: string, msg: string) =>
  `/v1/customer-chats/${encodeURIComponent(chat)}/messages/${encodeURIComponent(msg)}/voice`;
export const doorVoiceURL = (chat: string, msg: string) =>
  `/v1/me/chats/${encodeURIComponent(chat)}/messages/${encodeURIComponent(msg)}/voice`;

/** Make the order and Record the promise. */
export const makeOrderPath = (chat: string, msg: string) =>
  `/v1/customer-chats/${encodeURIComponent(chat)}/messages/${encodeURIComponent(msg)}/make_order`;
export const recordPlanPath = (chat: string, msg: string) =>
  `/v1/customer-chats/${encodeURIComponent(chat)}/messages/${encodeURIComponent(msg)}/record_plan`;

/** A note's length as the player shows it: "0:06". */
export function voiceClock(seconds: number): string {
  const s = Math.max(0, Math.round(seconds || 0));
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}

/** The words a voice note shows: “Is my order ready?”. */
export const voiceQuote = (words: string) => `“${words.trim()}”`;

/** Make the order's body: the draft's version the card shows. */
export const makeOrderBody = (o: Pick<SuggestedOrder, "version">, pickupPlace?: string): { version?: number; pickup_place_id?: string } => ({
  ...(o.version != null ? { version: o.version } : {}),
  ...(pickupPlace ? { pickup_place_id: pickupPlace } : {}),
});

/** Make the order on an order picked up, of a business with two or more
 * pickup shops and none chosen on its draft: the shops to ask about
 * first (GET /v1/customer-chats/{id}/orders); none otherwise. */
export function makeOrderShops(o: Pick<SuggestedOrder, "draft_id" | "delivery">, data: Pick<OrdersOfChat, "orders" | "pickup_places"> | null | undefined): DraftPickupPlace[] {
  if (!data || o.delivery?.trim()) return [];
  const d = data.orders.find((x) => x.id === o.draft_id);
  if (!d) return [];
  const p = draftPickup(d, data);
  return p.missing ? p.choices : [];
}

/** The server's words when the draft changed since the card was shown
 * (409 draft_changed), else null. */
export function draftChanged(e: unknown): string | null {
  if (!(e instanceof ApiError) || e.status !== 409 || e.body.error !== "draft_changed") return null;
  const said = typeof e.body.message === "string" ? e.body.message.trim() : "";
  return said || "This order changed since it was shown: look at it again, then make it.";
}

/** A day as the note's line says it, in Lagos: "6 Jan". */
export function keptDay(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return new Intl.DateTimeFormat("en-GB", { timeZone: "Africa/Lagos", day: "numeric", month: "short" }).format(d);
}

/** What was answered, in short: its first sentence, without its links. The
 * whole answer is the next message. */
export function answeredShort(s: string): string {
  const first = (s.replace(/https?:\/\/\S+/g, "").split("\n").find((l) => l.trim()) ?? "").split(/[.!?]\s/)[0] ?? "";
  const t = first.replace(/[\s.:,]+$/, "").trim();
  return t.length > 80 ? `${t.slice(0, 79).trimEnd()}…` : t;
}

/** The line under a customer's voice note on the business's side:
 * "Answered at once: on its way with Bayo", "Voice note · kept to 6 Jan",
 * "Voice note · kept to 6 Jan · not put in words: this month's voice
 * minutes are used up", "Voice note · not kept". */
export function voiceSub(v: MessageVoice): string {
  const deleted = v.deleted_by === "customer";
  if (v.answered) return [`Answered at once: ${answeredShort(v.answered)}`, deleted ? "recording deleted by the customer" : ""].filter(Boolean).join(" · ");
  // Kept as the server says now (it moves with the keeping time and is
  // null once the recording is gone).
  const kept = deleted ? "recording deleted by the customer" : v.playable && v.kept_until ? `kept to ${keptDay(v.kept_until)}` : "not kept";
  const play = kept.startsWith("kept") ? ", so play it" : "";
  const unworded =
    v.state === "reading"
      ? "being put in words"
      : v.state === "nothing_heard"
        ? "nothing was heard in it"
        : v.words.trim()
          ? ""
          : v.too_long
            ? `not put in words: it is over a minute long${play}`
            : v.state === "to_business"
              ? `it could not be put in words${play}`
              : "not put in words: this month's voice minutes are used up";
  return ["Voice note", kept, unworded]
    .filter(Boolean)
    .join(" · ");
}

/** The same on the person's own side: only what helps them. */
export function doorVoiceSub(v: MessageVoice): string {
  if (v.answered) return "Answered at once";
  return v.playable && v.kept_until ? `Kept to ${keptDay(v.kept_until)}` : "";
}

/** The notice said once in a thread, and in Settings (staff's side: "we"). */
export const voiceNotice = (business: string, days: number) =>
  `Voice notes you send are kept ${days} days so ${business} can play them back.`;

/** Their note went to the business's staff (the person's quiet line). */
export const wentToStaff = (v: MessageVoice) => !v.answered && (v.state === "to_business" || !!v.quiet);

/** The quiet line on the person's side when their note went to staff. */
export const toStaffLine = (business: string) =>
  `Sent to ${business}: they answer this one themselves.`;

/** An order in their words, as one line: "2 × Jollof rice · 1 × Chapman ·
 * delivery to Akoka · ₦6,500". */
export function orderLine(o: SuggestedOrder): string {
  return [
    ...o.lines.map((l) => `${l.qty} × ${l.name}`),
    o.delivery ? `delivery to ${o.delivery}` : "",
    o.total_kobo > 0 ? formatPrice(o.total_kobo) : "",
  ]
    .filter(Boolean)
    .join(" · ");
}

const DAY = 24 * 60 * 60 * 1000;

/** A promise to pay, as one line: "₦22,500 on Fri 12 Dec · ₦22,500 the
 * week after". */
export function planLine(p: SuggestedPlan): string {
  return p.parts
    .map((part, i) => {
      const prev = p.parts[i - 1];
      const day = lagosDay(`${part.on.slice(0, 10)}T12:00:00+01:00`);
      const weekAfter =
        prev &&
        Math.round((Date.parse(`${part.on.slice(0, 10)}T12:00:00Z`) - Date.parse(`${prev.on.slice(0, 10)}T12:00:00Z`)) / DAY) === 7;
      return `${formatPrice(part.amount_kobo)} ${weekAfter ? "the week after" : `on ${dayLabel(day)}`}`;
    })
    .join(" · ");
}

/** Why it went to staff, under the quiet line. */
export const TO_STAFF_WHY = "Not a question about your orders or invoices";

/** Kept recordings are deleted from here (the words stay). */
export const deleteVoiceWords = {
  title: "Delete the recording?",
  body: "The words stay in the conversation. The recording cannot be played again, by you or by the business.",
  ok: "Delete recording",
};

/** The first of the person's own voice notes: the once notice goes above it. */
export const firstOwnVoice = (ms: { id: string; mine: boolean; voice?: MessageVoice | null }[] | undefined) =>
  ms?.find((m) => m.mine && m.voice)?.id;

/** An answer card's line under it, by what it answered. */
export const answerFoot = (status?: string) =>
  status === "owed" ? "Answered at once, from your invoices" : "Answered at once, from your order";

/** The once notice is a line of its own in the thread, not a bubble. */
export const isNotice = (m: { kind: string }) => m.kind === "notice";

/** The changes that fill the order form with an order said by voice
 * (Change it): each matched line added, then where it goes and what was
 * not matched, as a note. Nothing is ordered: the form waits for staff. */
export function changeItSteps(o: SuggestedOrder): Record<string, unknown>[] {
  const steps: Record<string, unknown>[] = o.lines
    .filter((l) => !!l.product_id && l.qty > 0)
    .map((l) => ({ op: "add", item_id: l.product_id, quantity: l.qty }));
  const unmatched = o.lines.filter((l) => !l.product_id).map((l) => `${l.qty} × ${l.name}`);
  const details: Record<string, unknown> = {};
  if (o.delivery) {
    details.fulfilment = "delivery";
    details.address = o.delivery;
  }
  if (unmatched.length > 0) details.note = `Also asked for: ${unmatched.join(", ")}`;
  if (Object.keys(details).length > 0) steps.push({ op: "details", ...details });
  return steps;
}
