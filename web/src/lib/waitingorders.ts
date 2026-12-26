// Waiting for the customer, on the Orders page: orders sent to customers
// to confirm and not yet answered (GET /v1/order-drafts?status=asked), as
// the app's Orders tab shows them (docs/spec/mobile-app-look.md, "New
// order"). A row is who, how many things and when it went, the total, and
// where it stands in words: Waiting, or Changed since you sent it, which is
// sent again from the row. Pure helpers, tested on their own.
import type { OrderDraft } from "./customerorders";
import { customerKey } from "./customerchat";
import { naira } from "./invoices";
import { whenWords } from "./time";

/** An order on the list: a draft, with who it is for. */
export type WaitingDraft = OrderDraft & { customer_name?: string };

/** The list, newest sent first, at most 50 (the server's). */
export const WAITING_PATH = "/v1/order-drafts?status=asked";

export interface WaitingRow {
  id: string;
  name: string;
  /** That customer's chat, where the order's card is. */
  to: string;
  state: "waiting" | "changed";
  /** Where it stands, in words: grey Waiting or amber Changed. */
  stateWords: string;
  /** "2 items · sent today, 18:03". */
  sub: string;
  total: string;
}

/** "1 item", "3 items". */
export const itemsWords = (n: number) => (n === 1 ? "1 item" : `${n} items`);

/** When it went, in the line's own case: "sent today, 18:03". */
export function sentWords(iso: string | undefined, now = new Date()): string {
  if (!iso) return "";
  const w = whenWords(new Date(iso), now);
  return `sent ${w.replace(/^(Today|Yesterday)/, (x) => x.toLowerCase())}`;
}

/** A row of Waiting for the customer. */
export function waitingRow(d: WaitingDraft, now = new Date()): WaitingRow {
  const changed = !!d.changed_since_sent;
  return {
    id: d.id,
    name: d.customer_name || "A customer",
    to: `/chat?with=${customerKey(d.chat_id)}`,
    state: changed ? "changed" : "waiting",
    stateWords: changed ? "Changed since you sent it" : "Waiting",
    sub: [itemsWords(d.lines.length), sentWords(d.asked_at, now)]
      .filter(Boolean)
      .join(" · "),
    total: naira(d.total_kobo),
  };
}

/** What Send again asks first: who it goes to, and what. */
export function sendAgainAsk(d: WaitingDraft): {
  title: string;
  body: string;
  ok: string;
} {
  const name = d.customer_name || "the customer";
  return {
    title: `Send the order to ${name} again?`,
    body: `They get it as it is now: ${itemsWords(d.lines.length)}, ${naira(d.total_kobo)} in all. Their yes confirms it.`,
    ok: "Send again",
  };
}

/** Send again's request: the draft's ask, on the version shown, as the
 *  chat's card sends it. */
export function sendAgainRequest(d: Pick<WaitingDraft, "id" | "version">): {
  path: string;
  body: { version: number };
} {
  return {
    path: `/v1/order-drafts/${encodeURIComponent(d.id)}/ask`,
    body: { version: d.version },
  };
}
