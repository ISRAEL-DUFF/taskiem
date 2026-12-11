// The counter (docs/spec/counter.md §5, §6): the Sell screen a cashier
// stays on, one buyer after another. The sale so far, what a scan does,
// the change for cash, and what is sent to POST /v1/stock/sales. Pure, so
// the page (pages/Sell.tsx) only draws.

import type { StockItem } from "./stock";
import { hasSizes, label } from "./variants";

/** An item at the counter: the stock list's, with its barcode. */
export interface CounterItem extends StockItem {
  code?: string;
}

/** A customer a sale on credit may name (GET /v1/counter/customers). */
export interface CounterCustomer {
  key: string;
  name: string;
  phone?: string;
  owes_kobo: number;
}

/** What the Sell screen opens with (GET /v1/counter). */
export interface Counter {
  keeps_stock: boolean;
  items: CounterItem[];
  /** The ids of the most sold, the most sold first. */
  top: string[];
  may: { price: boolean; credit: boolean; add_item: boolean };
  /** The shop's account a buyer transfers to, when it has one. */
  account?: { name: string; number: string; bank: string };
}

export type CounterHow = "cash" | "transfer" | "pos" | "credit";

/** A row of the sale so far: an item, how many, and the price each is
 * sold at (the listed one unless a manager changed it). */
export interface SaleRow {
  id: string;
  quantity: number;
  price_kobo: number;
}

/** What can be sold here: not a product that is only its sizes, and not
 * something with no price (the counter never asks a cashier for one). */
export const sellable = (items: CounterItem[]): CounterItem[] =>
  items.filter(
    (it) => !it.material && !hasSizes(it) && it.price_kobo !== undefined && it.available !== false,
  );

/** A code as codes are compared: whatever its case, and a 12-digit UPC-A
 * as the 13 digits some readers give it (a 0 in front). */
export function codeForm(code: string): string {
  const c = code.trim().toLowerCase();
  return /^0\d{12}$/.test(c) ? c.slice(1) : c;
}

/** An item's name as the counter says it: a size carries its product's
 * name and its values, "Sneakers (42, Black)". */
export function itemName(it: CounterItem, all: CounterItem[]): string {
  if (!it.variant_of) return it.name;
  const of = all.find((x) => x.id === it.variant_of);
  const words = label(it.variant, of?.choices);
  const name = of?.name ?? it.name;
  return words ? `${name} (${words})` : name;
}

/** The item a barcode is, among those sold here. Two products counted by
 * one stock item share its code: the one that uses one of it is sold. */
export function findByCode(items: CounterItem[], code: string): CounterItem | undefined {
  const c = codeForm(code);
  if (!c) return undefined;
  const hits = sellable(items).filter((it) => !!it.code && codeForm(it.code) === c);
  return hits.find((it) => (it.uses ?? 1) <= 1) ?? hits[0];
}

/** The items a search finds, by name, in the list's order. */
export function searchItems(items: CounterItem[], q: string): CounterItem[] {
  const words = q.trim().toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) return [];
  const all = sellable(items);
  return all.filter((it) => {
    const name = itemName(it, items).toLowerCase();
    return words.every((w) => name.includes(w));
  });
}

/** The most sold, as buttons; with none sold yet, the first of the list. */
export function topItems(c: Pick<Counter, "items" | "top">, n = 12): CounterItem[] {
  const all = sellable(c.items);
  const top = c.top
    .map((id) => all.find((it) => it.id === id))
    .filter((it): it is CounterItem => !!it);
  for (const it of all) {
    if (top.length >= n) break;
    if (!top.includes(it)) top.push(it);
  }
  return top.slice(0, n);
}

/** At most this many of an item in a sale, as the server has it. */
export const MAX_QUANTITY = 1_000_000;

/** One more of an item on the sale: its row grows, or a new row is added
 * at the end at the listed price. */
export function addItem(rows: SaleRow[], it: CounterItem): SaleRow[] {
  if (rows.some((r) => r.id === it.id))
    return rows.map((r) =>
      r.id === it.id ? { ...r, quantity: Math.min(MAX_QUANTITY, r.quantity + 1) } : r,
    );
  return [...rows, { id: it.id, quantity: 1, price_kobo: it.price_kobo ?? 0 }];
}

/** A row's count set: stepping to nothing removes the row. */
export const setQuantity = (rows: SaleRow[], id: string, n: number): SaleRow[] =>
  n <= 0
    ? rows.filter((r) => r.id !== id)
    : rows.map((r) => (r.id === id ? { ...r, quantity: Math.min(MAX_QUANTITY, Math.floor(n)) } : r));

/** A row's price changed (a manager's). */
export const setPrice = (rows: SaleRow[], id: string, kobo: number): SaleRow[] =>
  rows.map((r) => (r.id === id ? { ...r, price_kobo: kobo } : r));

export const saleTotal = (rows: SaleRow[]): number =>
  rows.reduce((n, r) => n + r.quantity * r.price_kobo, 0);

/** "Nothing yet", "1 item", "5 items". */
export function countWords(rows: SaleRow[]): string {
  const n = rows.reduce((x, r) => x + r.quantity, 0);
  return n === 0 ? "Nothing yet" : n === 1 ? "1 item" : `${n} items`;
}

/** What to say about an item's stock on its row, before the sale: nothing
 * while there is plenty, "2 left" when few are, "Only 2 in stock" when the
 * sale takes more than there are. A sale is never refused for it. */
export function stockNote(it: CounterItem, quantity: number): string | undefined {
  if (it.stock === null || it.stock === undefined) return undefined;
  const have = Math.max(0, Math.floor(it.stock / (it.uses && it.uses > 1 ? it.uses : 1)));
  if (quantity > have) return have === 0 ? "None in stock" : `Only ${have} in stock`;
  if (have <= 3) return `${have} left`;
  return undefined;
}

/** Amounts a buyer is likely to hand over for a total: the total itself,
 * then the notes it rounds up to; four at most. In kobo. */
export function cashChoices(totalKobo: number): number[] {
  const out = [totalKobo];
  for (const note of [500, 1000, 2000, 5000, 10000, 20000, 50000]) {
    const up = Math.ceil(totalKobo / (note * 100)) * note * 100;
    if (up > totalKobo && !out.includes(up)) out.push(up);
  }
  return out.slice(0, 4);
}

/** Naira as typed ("2,000", "2000.50") in kobo; NaN when it is no amount. */
export function typedKobo(text: string): number {
  const t = text.replace(/[₦,\s]/g, "");
  if (!/^\d+(\.\d{1,2})?$/.test(t)) return NaN;
  return Math.round(Number(t) * 100);
}

/** What cash given comes to against the total: nothing said, short by an
 * amount, or the change to give. */
export function changeOf(
  totalKobo: number,
  given: string,
): { kind: "none" } | { kind: "bad" } | { kind: "short" | "change"; kobo: number } {
  if (given.trim() === "") return { kind: "none" };
  const g = typedKobo(given);
  if (Number.isNaN(g)) return { kind: "bad" };
  return g < totalKobo
    ? { kind: "short", kobo: totalKobo - g }
    : { kind: "change", kobo: g - totalKobo };
}

/** The POST /v1/stock/sales body for the sale so far. A price is sent
 * only where it was changed: the server prices the rest from the list. */
export function saleBody(
  rows: SaleRow[],
  items: CounterItem[],
  how: CounterHow,
  more: { tenderedKobo?: number; customer?: { key: string } | { name: string; phone?: string } } = {},
) {
  const body: Record<string, unknown> = {
    lines: rows.map((r) => {
      const listed = items.find((it) => it.id === r.id)?.price_kobo;
      return r.price_kobo === listed
        ? { item_id: r.id, quantity: r.quantity }
        : { item_id: r.id, quantity: r.quantity, price_kobo: r.price_kobo };
    }),
    paid_how: how,
    via: "counter",
    // What the screen showed: a price changed meanwhile is refused, not charged.
    expect_kobo: saleTotal(rows),
  };
  if (how === "cash" && more.tenderedKobo !== undefined) body.tendered_kobo = more.tenderedKobo;
  if (how === "credit" && more.customer) body.customer = more.customer;
  return body;
}

/** What makes a sale the same sale when it is sent again: its rows, how it
 * is paid and who owes for it. A sale changed after a try that did not
 * answer is a new sale, with a new key. */
export const saleSignature = (
  rows: SaleRow[],
  how: CounterHow,
  customer?: { key: string } | { name: string; phone?: string },
): string =>
  JSON.stringify([rows.map((r) => [r.id, r.quantity, r.price_kobo]), how, customer ?? null]);

/** Rows after the list was read again: a row at the old listed price
 * follows the new one; a price a manager set stays. */
export function repriced(rows: SaleRow[], was: CounterItem[], now: CounterItem[]): SaleRow[] {
  return rows
    .filter((r) => sellable(now).some((it) => it.id === r.id))
    .map((r) => {
      const old = was.find((it) => it.id === r.id)?.price_kobo;
      const listed = now.find((it) => it.id === r.id)?.price_kobo;
      return r.price_kobo === old && listed !== undefined ? { ...r, price_kobo: listed } : r;
    });
}

/** A handheld scanner types a code's characters faster than a person and
 * ends with Enter (§6.3). Fed every key press with its time, this answers
 * the code when one was scanned, wherever the cursor is; a person's typing
 * (slow, or short) is never taken for one. */
export class ScanKeys {
  private buf = "";
  private last = 0;
  /** The longest gap between a scanner's keys, and the shortest code. */
  constructor(
    private readonly gapMs = 60,
    private readonly minLength = 6,
  ) {}

  /** The scanned code when key ends one, else null. */
  press(key: string, atMs: number): string | null {
    const quick = atMs - this.last <= this.gapMs;
    if (key === "Enter") {
      const code = quick && this.buf.length >= this.minLength ? this.buf : null;
      this.buf = "";
      return code;
    }
    if (key.length !== 1) return null; // Shift and the like: a scanner sends them between letters
    this.buf = quick || this.buf === "" ? this.buf + key : key;
    this.last = atMs;
    return null;
  }

  /** The characters held so far: what a scan left in a text box. */
  get pending(): string {
    return this.buf;
  }
}

/** A text box's words with a scanned code taken off their end: the
 * scanner typed into it before its Enter said it was a scan. */
export const withoutCode = (text: string, code: string): string =>
  text.endsWith(code) ? text.slice(0, -code.length) : text;

/** How a sale was paid, as the Sold page says it. */
export const HOW_WORDS: Record<CounterHow, string> = {
  cash: "Cash",
  transfer: "Transfer",
  pos: "Terminal",
  credit: "On credit",
};
