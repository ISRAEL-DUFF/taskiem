// The Taskiem conversation on the web (business links L3, §5.5): the
// API's shapes, and how its messages merge and read.

import { cmpTime } from "./stamp";
import type { Purchase } from "./purchases";
import type { TaskiemHeard, TaskiemVoice } from "./taskiemvoice";

export interface TaskiemButton {
  id?: string;
  title: string;
}

export interface TaskiemMessage {
  id: string;
  channel: "whatsapp" | "telegram" | "slack" | "web";
  inbound: boolean;
  kind: string;
  text: string;
  buttons?: TaskiemButton[];
  created_at: string;
  /** The payment (or batch) a diary line, a receipt or a "paid you" card
   * is about: shown as it stands (paid, failed with Try again). */
  payment?: string;
  /** On a "paid you" card: how its payment stands now. */
  payment_status?: string;
  batch?: string;
  /** On a diary line about an order's step: the order's reference and the
   * step (accept, decline, ready, dispatched, delivered, cancel, offered). */
  order_ref?: string;
  order_step?: string;
  /** On an approval request sent on a chat app: the approval as it stands,
   * drawn as its card (ChatApprovalCard.tsx). */
  approval?: TaskiemApproval;
  /** On a message about orders to other businesses: the slip it is drawn
   * as, as the orders stand now (ChatBuySlip.tsx). */
  purchase?: TaskiemPurchase;
  /** On the person's own voice note: its recording as kept now
   * (taskiemvoice.ts). */
  voice?: TaskiemVoice | null;
  /** On Taskiem's reply to a voice note: what was heard, quoted at the top. */
  heard?: TaskiemHeard | null;
  /** Being sent from this page: shown at once, until the answer comes. */
  local?: boolean;
}

export interface TaskiemApproval {
  run_id: string;
  step_id: string;
  step_name: string;
  workflow: string;
  /** open (to decide now), approved or rejected (what the person decided),
   * closed (decided by someone else, expired or cancelled). */
  state: "open" | "approved" | "rejected" | "closed";
  sole_approver?: boolean;
  /** Why the person cannot decide it, though it is listed for their role. */
  not_yours?: string;
  /** It pays an account the business has not paid before. */
  first_payment?: boolean;
  /** Who asked: "Obi (operator)". */
  asked_by?: string;
  step_up?: string;
  expires_at?: string;
  subject?: unknown;
  order?: {
    reference: string;
    customer?: string;
    lines: { name: string; quantity: number; unit?: string; line_kobo: number }[];
    delivery_kobo?: number;
    total_kobo: number;
    paid: boolean;
    /** What is still to pay, its deposit paid. */
    left_kobo?: number;
  };
  /** Automatic reorders to our suppliers. */
  reorder?: TaskiemReorder;
}

export interface TaskiemReorderOrder {
  business: string;
  lines: { name: string; quantity: number; unit?: string }[];
  total_kobo: number;
  /** How it is paid; absent for a supplier not on Taskiem. */
  pay?: "now" | "later";
  terms_days?: number;
  left_kobo?: number;
  /** Its order, once made, and how that stands. */
  reference?: string;
  status?: string;
}

export interface TaskiemReorder {
  /** "Every morning". */
  when?: string;
  orders: TaskiemReorderOrder[];
  items: number;
  total_kobo: number;
  /** Low items no supplier is known for. */
  not_listed?: string;
}

export interface TaskiemPurchaseOrder {
  order: Purchase;
  state: "drafted" | "sent" | "to_pay" | "paid" | "declined" | "cancelled";
  business_link?: string;
  connected: boolean;
  category?: string;
  area?: string;
  deliver_to?: string;
  ordered_by?: string;
  reorder?: boolean;
  may_pay: boolean;
  asked?: string[];
}

export interface TaskiemPurchase {
  /** confirm: orders just written, to send; pay: one accepted, to pay;
   * which: which of several businesses is meant. */
  kind: "confirm" | "pay" | "which";
  /** Sent back as reply while it waits; none once answered. */
  answer?: string;
  orders?: TaskiemPurchaseOrder[];
  shops?: { id?: string; name: string; area?: string }[];
}

export const NIL = "00000000-0000-0000-0000-000000000000";

/** Messages merged by id, oldest first; one not kept (a code) has no id and stays as sent. */
export function mergeTaskiem(
  a: TaskiemMessage[],
  b: TaskiemMessage[],
): TaskiemMessage[] {
  // A message of ours that is being sent, and whose stored copy has now come
  // (by the stream, before the answer to the request): the copy replaces it.
  const arrived = b.filter(
    (m) =>
      !m.local &&
      m.inbound &&
      m.channel === "web" &&
      !a.some((x) => x.id === m.id),
  );
  const sent = (m: TaskiemMessage) => {
    if (!m.local) return false;
    const at = arrived.findIndex((x) => x.text === m.text);
    if (at < 0) return false;
    arrived.splice(at, 1);
    return true;
  };
  const seen = new Map<string, TaskiemMessage>();
  let n = 0;
  for (const m of [...a.filter((x) => !sent(x)), ...b]) {
    const key = m.id === NIL ? `local-${n++}-${m.created_at}` : m.id;
    const had = seen.get(key);
    // A slip of orders: as they stand in its newest copy.
    if (m.purchase || had?.purchase) {
      seen.set(key, m.purchase || !had ? m : had);
      continue;
    }
    // The history keeps a message's buttons by title only; the answer that
    // was just given carries their ids, which are what presses them. The
    // copy with the ids is kept.
    const keep =
      had?.buttons?.some((x) => x.id) && !m.buttons?.some((x) => x.id);
    // The answer just given ends with its link; the history's copy has the
    // words alone. The link is kept.
    const text = had?.text.startsWith(m.text + "\n") ? had.text : m.text;
    seen.set(key, { ...m, text, ...(keep ? { buttons: had?.buttons } : {}) });
  }
  return [...seen.values()].sort((x, y) => cmpTime(x.created_at, y.created_at));
}

/** A message's text in parts, WhatsApp's *bold* marked. */
export function boldParts(text: string): { text: string; bold: boolean }[] {
  return text
    .split(/(\*[^*\n]+\*)/g)
    .filter((p) => p !== "")
    .map((p) =>
      /^\*[^*\n]+\*$/.test(p)
        ? { text: p.slice(1, -1), bold: true }
        : { text: p, bold: false },
    );
}

/** A message being sent when the page went away, kept until its answer came. */
export type Inflight = { text: string; at: string };

/**
 * What became of it, from the history read on coming back: it is there (the
 * server had it: nothing to do), or it is not (it may never have gone: the
 * words go back to the box, and the person is told to look before sending).
 */
export function inflightOutcome(
  messages: TaskiemMessage[],
  f: Inflight,
): "sent" | "not-sent" {
  const from = Date.parse(f.at) - 60_000;
  return messages.some(
    (m) => m.inbound && m.text === f.text && Date.parse(m.created_at) >= from,
  )
    ? "sent"
    : "not-sent";
}

const INFLIGHT = "taskiem-chat-inflight";
export function keepInflight(f: Inflight | undefined): void {
  try {
    if (f) sessionStorage.setItem(INFLIGHT, JSON.stringify(f));
    else sessionStorage.removeItem(INFLIGHT);
  } catch {
    // Storage may be blocked: a reload then loses it, as before.
  }
}
/**
 * Forgets the message kept as on its way, only if it is still `f`: a page
 * that has sent one of its own since keeps that one.
 */
export function forgetInflight(f: Inflight): void {
  const now = inflight();
  if (now && now.text === f.text && now.at === f.at) keepInflight(undefined);
}
export function inflight(): Inflight | undefined {
  try {
    const v = sessionStorage.getItem(INFLIGHT);
    return v ? (JSON.parse(v) as Inflight) : undefined;
  } catch {
    return undefined;
  }
}
