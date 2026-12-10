// The Sale card (decided with the founder on 10 December 2026): a sale
// recorded from the Taskiem chat's Sell sheet stays in the chat as a card
// (a chat history message of kind "sale", its text JSON), with how it was
// paid, the total, what was sold, and the items now at or under their
// reorder level (api/stock_sale_card.go).

import { formatPrice } from "./storefront";

export interface SaleCardLine {
  name: string;
  quantity: number;
  unit: string;
  price_kobo: number;
  line_kobo: number;
}

export interface SaleCardLeft {
  name: string;
  unit: string;
  left: number;
  reorder_level: number | null;
}

export interface SaleCard {
  sale_id: string;
  reference: string;
  amount_kobo: number;
  paid_how: string;
  lines: SaleCardLine[];
  left: SaleCardLeft[];
}

/** One sale, as GET /v1/stock/sales/{id} answers it. */
export interface OneSale {
  sale: {
    id: string;
    reference: string;
    lines: {
      item: string;
      quantity: number;
      unit?: string;
      price_kobo: number;
      line_kobo: number;
    }[];
    amount_kobo: number;
    paid_how: string;
    status: string;
    by: string;
    sold_at: string;
    undone_at?: string;
  };
  business: string;
  receipt_url: string;
}

/** A Sale card's text, or null when it is not one. */
export function parseSaleCard(text: string): SaleCard | null {
  try {
    const v = JSON.parse(text) as Partial<SaleCard>;
    if (
      !v ||
      typeof v.sale_id !== "string" ||
      typeof v.reference !== "string" ||
      typeof v.amount_kobo !== "number" ||
      !Array.isArray(v.lines)
    )
      return null;
    return {
      sale_id: v.sale_id,
      reference: v.reference,
      amount_kobo: v.amount_kobo,
      paid_how: typeof v.paid_how === "string" ? v.paid_how : "",
      lines: v.lines,
      left: Array.isArray(v.left) ? v.left : [],
    };
  } catch {
    return null;
  }
}

/** How it was paid, as the Sell sheet says it. */
export function paidHowWords(how: string): string {
  switch (how) {
    case "cash":
      return "Cash";
    case "transfer":
      return "Transfer";
    case "pos":
      return "POS";
    case "credit":
      return "On credit";
  }
  return how;
}

/** What was sold, in one short line: "3 Rice, 25kg bag at ₦48,000"; more
 * lines joined, the rest counted ("…, 1 Garri and 2 more"). */
export function soldWords(lines: SaleCardLine[], most = 2): string {
  const one = (l: SaleCardLine) =>
    `${l.quantity} ${l.name} at ${formatPrice(l.price_kobo)}`;
  if (lines.length === 0) return "";
  if (lines.length === 1) return one(lines[0] as SaleCardLine);
  const shown = lines
    .slice(0, most)
    .map((l) => `${l.quantity} ${l.name}`)
    .join(", ");
  const rest = lines.length - most;
  return rest > 0 ? `${shown} and ${rest} more` : shown;
}

/** The items now at or under their reorder level: "Rice, 25kg bag: 3 left
 * · you reorder at 5". */
export function lowWords(left: SaleCardLeft[]): string[] {
  return left
    .filter((x) => x.reorder_level !== null && x.left <= x.reorder_level)
    .map((x) => `${x.name}: ${x.left} left · you reorder at ${x.reorder_level}`);
}

/** The words the receipt is shared with. */
export const receiptShareWords = (business: string, url: string) =>
  `Receipt from ${business}: ${url}`;

/** The chat's line once the receipt is shared. */
export const receiptSharedLine = (reference: string) =>
  `Receipt for ${reference} shared`;
