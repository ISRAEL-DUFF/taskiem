// The orders board (docs/spec/web-desktop-redesign.md, phase 2): the open
// orders in a column for each stage, on a wide window. What the page
// (pages/OrderBoard.tsx) asks and says is here, tested on its own.
import { PAGE, canFinish, isOpen, openPath, queuePath, type BatchAction, type QueueFilter, type QueueRow, type QueueTab, type Stage } from "./orderQueue";

export type OrdersView = "board" | "list";

const KEPT = "taskiem.orders.view";

/** The view chosen last in this browser; the board until one is. */
export function keptView(): OrdersView {
  try {
    return localStorage.getItem(KEPT) === "list" ? "list" : "board";
  } catch {
    return "board";
  }
}

export function keepView(v: OrdersView): void {
  try {
    localStorage.setItem(KEPT, v);
  } catch {
    // no storage: the board next time
  }
}

/** Which view an address opens. One that names a stage, or what needs a
 * rider, is a link into the list; a narrow window has the list alone. */
export function viewFor(params: URLSearchParams, kept: OrdersView, wide: boolean): OrdersView {
  if (!wide) return "list";
  if (params.get("order") || params.get("linked")) return "board";
  return params.get("stage") || params.get("needs") ? "list" : kept;
}

/** The board's columns: the open stages the business uses. Waiting for
 * payment only while something waits there: nobody works it. */
export const boardStages = (tabs: QueueTab[]): QueueTab[] => tabs.filter((t) => isOpen(t.stage) && (t.stage !== "awaiting" || t.orders > 0));

/** The day's ended orders, one press away in the list. */
export const endedStages = (tabs: QueueTab[]): QueueTab[] => tabs.filter((t) => !isOpen(t.stage));

/** One column's orders, oldest first. */
export const columnPath = (stage: Stage, place: string, filter: QueueFilter) => queuePath({ stage, place, ...filter, limit: PAGE });

/** An address of the board: its place, and the order open beside it. */
export function boardPath(place: string, open?: Pick<QueueRow, "linked" | "id" | "reference">): string {
  const p = new URLSearchParams();
  if (place) p.set("place", place);
  if (open) p.set(open.linked ? "linked" : "order", open.linked ? open.id : open.reference);
  const s = p.toString();
  return `/orders${s ? `?${s}` : ""}`;
}

/** The order an address has open beside the board. */
export interface OpenOrder {
  linked: boolean;
  /** A customer's order by its reference, a linked business's by its id. */
  at: string;
}

export function openOrder(params: URLSearchParams): OpenOrder | null {
  const linked = params.get("linked");
  if (linked) return { linked: true, at: linked };
  const order = params.get("order");
  return order ? { linked: false, at: order } : null;
}

export const isOpenOrder = (r: Pick<QueueRow, "linked" | "id" | "reference">, open: OpenOrder | null) => !!open && r.linked === open.linked && (r.linked ? r.id : r.reference) === open.at;

/** The open order's own page, for a window with no room beside. */
export const ownPage = (o: OpenOrder) => openPath({ linked: o.linked, id: o.at, reference: o.at });

/** An order's next step, as the one button on its card; null while it
 * waits for someone else (its rider, its customer's payment). */
export function nextStep(r: QueueRow): { action: BatchAction; label: string } | null {
  if (r.stage === "to_accept") return { action: "accept", label: "Accept" };
  // A rider's taps move what they have.
  if (r.stage === "awaiting" || r.rider) return null;
  if (r.next === "deliver_self") return { action: "deliver_self", label: "I'll deliver it" };
  if (!r.next || r.next === "done") return canFinish(r) ? { action: "done", label: r.fulfilment === "pickup" ? "Collected" : "Delivered" } : null;
  return { action: r.next as BatchAction, label: `Mark ${(r.next_name || r.next).toLowerCase()}` };
}

/** Where an arrow key goes from a card: up and down its column, or to the
 * nearest column with orders, level with it. null: nowhere. */
export function boardMove(counts: number[], at: { col: number; row: number }, key: string): { col: number; row: number } | null {
  if (key === "ArrowUp" || key === "ArrowDown") {
    const row = at.row + (key === "ArrowDown" ? 1 : -1);
    return row >= 0 && row < (counts[at.col] ?? 0) ? { col: at.col, row } : null;
  }
  if (key !== "ArrowLeft" && key !== "ArrowRight") return null;
  const by = key === "ArrowRight" ? 1 : -1;
  for (let col = at.col + by; col >= 0 && col < counts.length; col += by) {
    const n = counts[col] ?? 0;
    if (n > 0) return { col, row: Math.min(at.row, n - 1) };
  }
  return null;
}
