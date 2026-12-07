import type { LinkPreview } from "./linkchat";
import type { VoiceParts } from "./customervoice";
// Customers' conversations (docs/spec/chat-five-more-flows.md, phase 1):
// a customer who writes to the business's own WhatsApp number is a thread
// in the chat; staff who handle orders answer there, and the answer goes
// from the business's number. Pure helpers, tested on their own.

import type { CustomerThreadLine } from "./customerlines";
import type { AppAttachment, AppCard } from "./personchat";

export interface CustomerChat {
  id: string;
  /** Their name in the business's book, or their number. */
  name: string;
  /** Empty when their details were erased. */
  phone: string;
  last: string;
  last_mine: boolean;
  last_at: string;
  unread: number;
  /** A reply goes as words: within 24 hours of their last message. */
  window_open: boolean;
  window_until: string | null;
  /** They sent STOP: nothing is sent until they send START. */
  stopped: boolean;
  archived: boolean;
  /** Its messages tell nobody (no bell item, no notification). */
  muted?: boolean;
  /** One thread only: what they owe on open invoices. */
  owes_kobo?: number;
  open_invoices?: number;
  /** Where it runs: their WhatsApp, or the Taskiem app (or their
   * browser): no 24-hour window there (taskiem-for-everyone §8.3). */
  line?: "whatsapp" | "app";
  /** The business blocked this customer (app). */
  blocked?: boolean;
  /** What the thread says of itself ("This customer has stopped messages"). */
  notice?: string;
  /** Their answer to offers (app): unasked, yes or no. */
  offers?: "unasked" | "yes" | "no";
  /** They are typing now (app, one thread only). */
  typing?: boolean;
  /** Its lines (taskiem-for-everyone §11): one, or both once the person in
   * the app and the WhatsApp thread of their verified phone are one
   * customer. Then the window, stops and notice above are reply_line's. */
  lines?: CustomerThreadLine[];
  /** Where a reply goes unless another line is chosen. */
  reply_line?: "whatsapp" | "app";
}

export interface CustomerMessage extends VoiceParts {
  id: string;
  /** From the business. */
  mine: boolean;
  kind: "text" | "media" | "card" | "notice";
  body: string;
  /** The first link's card; its picture at the chat's previews route. */
  preview?: LinkPreview;
  /** In the app: a card, a photo, voice note or file, an offer. */
  card?: AppCard;
  attachment?: AppAttachment;
  offer?: boolean;
  /** A photo being sent: this device's own copy. */
  localPreview?: string;
  sender_name?: string;
  /** Who of the business sent a reply: Edit is theirs alone. */
  sender?: string;
  sent_as?: "text" | "template";
  /** A reply's way to the customer, as WhatsApp reports it. */
  delivery?: "sending" | "sent" | "delivered" | "read" | "failed";
  /** Why WhatsApp could not deliver it. */
  failure?: string;
  read_at: string | null;
  created_at: string;
  /** When its sender last changed its words ("Edited"), and how many times
   * (chat-previews-and-editing.md §3). */
  edited_at?: string | null;
  edits?: number;
  /** Shown before the server answers. */
  local?: boolean;
  /** Where it went: on WhatsApp or in the app (§11). */
  line?: "whatsapp" | "app";
}

/** The time and ticks sit in the corner of a text bubble's last line
 * (the words leave a gap the stamp's size, so a one-line reply's time
 * never covers its last word); under anything else, on a line of their
 * own: a card, a file or voice note, the answer or order said under a
 * customer's words, "Not delivered", or "as a message to answer". */
export function stampInline(m: Pick<CustomerMessage, "mine" | "card" | "attachment" | "voice" | "answered" | "suggested_order" | "suggested_plan" | "sent_as" | "delivery">): boolean {
  if (m.card || m.attachment || m.voice) return false;
  if (m.sent_as === "template") return false;
  if (m.mine) return m.delivery !== "failed";
  return !m.answered && !m.suggested_order && !m.suggested_plan;
}

/** The list's and the URL's key for a thread: "c-" and its id. */
export const customerKey = (id: string) => `c-${id}`;
export const customerID = (key: string | null): string | undefined =>
  key?.startsWith("c-") ? key.slice(2) : undefined;

/** What the box says about how a reply goes, or null when it goes as
 * words with nothing to say. */
export function replyNote(
  c: Pick<CustomerChat, "stopped" | "window_open" | "phone">,
): {
  tone: "warn" | "stop";
  text: string;
} | null {
  if (c.stopped)
    return {
      tone: "stop",
      text: "They asked not to get messages (they sent STOP). Nothing can be sent until they send START.",
    };
  if (!c.phone)
    return { tone: "stop", text: "This customer's details were erased." };
  if (!c.window_open)
    return {
      tone: "warn",
      text: "More than a day since they last wrote: your reply goes as a WhatsApp message they answer to carry on.",
    };
  return null;
}

/** "Owes ₦12,500 on 2 invoices", or "" when they owe nothing. */
export function owesWords(
  kobo: number | undefined,
  invoices: number | undefined,
  naira: (k: number) => string,
): string {
  if (!kobo || kobo <= 0) return "";
  const n = invoices ?? 0;
  return `Owes ${naira(kobo)}${n > 0 ? ` on ${n} invoice${n === 1 ? "" : "s"}` : ""}`;
}

/** Messages merged by id, oldest first (a page, a send, a poll). */
export function mergeCustomer(
  cur: CustomerMessage[],
  more: CustomerMessage[],
): CustomerMessage[] {
  const byID = new Map(cur.map((m) => [m.id, m]));
  for (const m of more) byID.set(m.id, m);
  return [...byID.values()].sort(
    (a, b) =>
      Date.parse(a.created_at) - Date.parse(b.created_at) ||
      (a.id < b.id ? -1 : 1),
  );
}

/** The thread after its latest page is fetched again: the page in place of
 * what it covers (so a message deleted on the server goes), the older
 * messages before it kept when there are more, and sends still under way. */
export function latestPage(
  cur: CustomerMessage[],
  page: CustomerMessage[],
  more: boolean,
): CustomerMessage[] {
  const from = page[0] ? Date.parse(page[0].created_at) : Infinity;
  const kept = cur.filter(
    (m) => m.local || (more && Date.parse(m.created_at) < from),
  );
  return mergeCustomer(kept, page);
}

/** A number as people say it: "+234 803 111 2222" (a Nigerian number in
 * its groups; another country's, as given). */
export function phoneWords(phone: string): string {
  const m = /^\+234(\d{3})(\d{3})(\d{4})$/.exec(phone);
  return m ? `+234 ${m[1]} ${m[2]} ${m[3]}` : phone;
}

/** What the thread is called: the customer's name in the book, or their
 * number as people say it. */
export function customerTitle(c: Pick<CustomerChat, "name" | "phone">): string {
  return c.name === c.phone ? phoneWords(c.phone) : c.name;
}

/** The letters in the round picture: a known customer's initials, or "C"
 * (a customer) for one known by their number only. */
export function customerLetter(
  c: Pick<CustomerChat, "name" | "phone">,
): string {
  return c.name === c.phone || /^\+?\d/.test(c.name) ? "Customer" : c.name;
}

/** A message a search found in a customer's thread. */
export interface CustomerHit {
  chat_id: string;
  message_id: string;
  name: string;
  mine: boolean;
  body: string;
  created_at: string;
}

/** The longest reply that can go after the 24 hours (the template's room). */
export const LATE_REPLY_MAX = 900;

/** Whether a reply is too long to go now: after the 24 hours it goes on
 * one line, up to LATE_REPLY_MAX characters. */
export function lateTooLong(text: string, windowOpen: boolean): boolean {
  if (windowOpen) return false;
  return lateLength(text) > LATE_REPLY_MAX;
}

/** A reply's length as it goes after the 24 hours: on one line. */
export function lateLength(text: string): number {
  return [...text.trim().split(/\s+/).join(" ")].length;
}
