// Two businesses that trade without being connected (docs/spec/
// business-links.md §16.12): what the other is known by, and where the slips
// of a chat with it go. Special prices, offers, paying later and statements
// need a connection; an order at the shop's prices, paid once accepted, does
// not. The app's copy: mobile/lib/chat/meet.dart.

import { naira } from "./invoices";
import type { Conversation } from "./linkchat";
import { isAfter } from "./stamp";
import { dayWords } from "./time";

/** How two that trade without a connection stand, in the head of the chat. */
export const NOT_CONNECTED = "Not connected";

/** What a shop that takes no orders of ours now says, closed, paused or
 * blocked alike (which it is, is never said). */
export const NOT_TAKING = "They are not taking orders right now";

/** An ask to connect: ours, theirs, or none standing. */
export type Connect = "requested" | "asked_us";

/** GET /v1/links/{id}/about: what the other side of a link is known by, the
 * first order between us, and what blocking it does to the open ones. */
export interface LinkFacts {
  business: string;
  name: string;
  category?: string;
  area?: string;
  since: string;
  connected: boolean;
  connect?: Connect;
  /** The first order between us; bought: ours from them. */
  first?: { reference: string; at: string; bought: boolean };
  /** Blocked now: theirs declined, theirs cancelled (with what goes back to
   * them), ours called off, by their references. */
  block?: { declined?: string[]; cancelled?: string[]; ours?: string[]; refund_kobo?: number };
}

const MONTHS = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];

/** "Restaurant · Surulere, Lagos" */
export const whatWords = (f: LinkFacts) => [f.category, f.area].filter(Boolean).join(" · ");

/** "On Taskiem since March 2026" */
export function sinceWords(f: LinkFacts): string {
  const d = new Date(f.since);
  return Number.isNaN(d.getTime()) ? "" : `On Taskiem since ${MONTHS[d.getMonth()]} ${d.getFullYear()}`;
}

/** Both on one line: "Restaurant · Surulere, Lagos · on Taskiem since March 2026" */
export function factsLine(f: LinkFacts): string {
  const what = whatWords(f);
  const since = sinceWords(f);
  return [what, what ? since.replace(/^On/, "on") : since].filter(Boolean).join(" · ");
}

/** "first ordered today", "first ordered on 21 Dec" */
export function firstWords(f: LinkFacts | undefined, now = new Date()): string {
  if (!f?.first) return "";
  const d = dayWords(new Date(f.first.at), now);
  return d === "Today" || d === "Yesterday" ? `first ordered ${d.toLowerCase()}` : `first ordered on ${d}`;
}

const are = (refs: string[], ours = false) =>
  refs.length === 1
    ? `${ours ? "Your order" : "Order"} ${refs[0]} is`
    : refs.length === 2
      ? `${ours ? "Your orders" : "Orders"} ${refs[0]} and ${refs[1]} are`
      : ours
        ? `${refs.length} of your orders are`
        : `${refs.length} orders are`;

/** What blocking it does, before it is done. */
export function blockWords(f: LinkFacts): string {
  const { declined = [], cancelled = [], ours = [], refund_kobo = 0 } = f.block ?? {};
  return [
    "They can’t order from you or message you, and they are not told.",
    declined.length > 0 && `${are(declined)} declined.`,
    cancelled.length > 0 && `${are(cancelled)} cancelled${refund_kobo > 0 ? ` and ${naira(refund_kobo)} goes back to them` : ""}.`,
    ours.length > 0 && `${are(ours, true)} called off.`,
  ]
    .filter(Boolean)
    .join(" ");
}

/** The slips of a chat with a business not connected: who they are, at the
 * start of a seller's; that we are not connected, at the start of a buyer's;
 * and an ask to connect, ours or theirs, where it was made. */
export type Meet = "first" | "buying" | "asked" | "asks";

/** Where those slips go: before a message, by its id, or after the last.
 * None in a window away from the newest messages, nor once the chat is over. */
export function meetPlaces({
  conv,
  facts,
  messages,
  hasOlder,
  detached,
  askedAt,
}: {
  conv: Pick<Conversation, "state" | "connected" | "connect">;
  facts?: LinkFacts;
  messages: { id: string; created_at: string }[];
  hasOlder: boolean;
  detached: boolean;
  /** When the ask was made, once known. */
  askedAt?: string;
}): { before: Map<string, Meet[]>; end: Meet[] } {
  const before = new Map<string, Meet[]>();
  const end: Meet[] = [];
  const first = messages[0];
  if (conv.connected !== false || conv.state !== "active" || !facts || !first || detached) return { before, end };
  const bought = facts.first?.bought === true;
  if (!hasOlder && (!bought || !conv.connect)) before.set(first.id, [bought ? "buying" : "first"]);
  if (conv.connect) {
    const slip: Meet = conv.connect === "requested" ? "asked" : "asks";
    const next = askedAt ? messages.find((m) => isAfter(m.created_at, askedAt)) : undefined;
    if (!next) end.push(slip);
    // Made before the messages read so far: with them, higher up.
    else if (next !== first || !hasOlder) before.set(next.id, [...(before.get(next.id) ?? []), slip]);
  }
  return { before, end };
}
