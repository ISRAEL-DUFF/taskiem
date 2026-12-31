// Low stock grouped (the demo's "Low stock, grouped" and "Order from a
// stock answer"): two or more low-stock alerts, or the answer to "stock",
// as one card, each item a row with how full it is, and one Reorder per
// supplier with all that supplier's items in the bag. The words of the
// card and what goes in each bag; the cards are ChatStockCard.tsx.
import type { ChatAlert } from "./alerts";

/** A low item as the card has it: a low_stock alert, or an item of the
 * answer to "stock" (a Taskiem message of kind low_stock). */
export type LowItem = ChatAlert;

type Reorder = NonNullable<ChatAlert["reorder"]>;

/** How full an item is, 0 to 1: what is left against its target level,
 * or twice its reorder level when it has none. Undefined without numbers
 * (a product sold in sizes, told by its line). */
export function fillOf(a: LowItem): number | undefined {
  if (a.left === undefined || a.reorder_level === undefined) return undefined;
  const full = a.target_level ?? 2 * a.reorder_level;
  if (full <= 0) return 0;
  return Math.max(0, Math.min(1, a.left / full));
}

/** Whether an item is on an open order: its reference, or "" for one
 * ordered from the card just now. */
export const onOrder = (a: LowItem) => a.on_order !== undefined;

/** The items by the supplier that sells them, in the order they first
 * come: one Reorder each. Items on order, or with no supplier, are not in
 * any. */
export interface SupplierGroup {
  link: string;
  supplier: string;
  items: LowItem[];
}

export function bySupplier(items: LowItem[]): SupplierGroup[] {
  const out: SupplierGroup[] = [];
  for (const a of items) {
    if (!a.reorder || onOrder(a)) continue;
    const g = out.find((x) => x.link === a.reorder?.link);
    if (g) g.items.push(a);
    else
      out.push({
        link: a.reorder.link,
        supplier: a.reorder.supplier,
        items: [a],
      });
  }
  return out;
}

/** What goes in the bag for a supplier's items: each of their items with
 * how many (a product's sizes, each size); and the product whose sizes
 * open in its grid when it is the only one. */
export function reorderBag(items: LowItem[]): {
  qty: Record<string, number>;
  itemId?: string;
} {
  const qty: Record<string, number> = {};
  const add = (id: string, n: number) => (qty[id] = (qty[id] ?? 0) + n);
  for (const a of items) {
    const r = a.reorder;
    if (!r) continue;
    if (r.sizes) for (const [id, n] of Object.entries(r.sizes)) add(id, n);
    else add(r.seller_item_id, r.quantity);
  }
  const only = items.length === 1 ? items[0]?.reorder : undefined;
  return only?.sizes ? { qty, itemId: only.seller_item_id } : { qty };
}

/** How many more items are low than the card lists. */
const moreLow = (items: LowItem[]) => items.reduce((n, a) => n + (a.more_low ?? 0), 0);

/** The card's title: "3 items are running low", those not listed counted
 * too; one alone, its own. */
export function lowTitle(items: LowItem[]): string {
  if (items.length === 1 && items[0] && moreLow(items) === 0) return items[0].title;
  return `${items.length + moreLow(items)} items are running low`;
}

/** The line under it: "2 from Dangote Stores", "2 are on order P-K2M9PA",
 * both with a dot between; "" when neither. */
export function lowLine(items: LowItem[]): string {
  const parts: string[] = [];
  const ordered = items.filter(onOrder);
  if (ordered.length > 0) {
    const refs = [...new Set(ordered.map((a) => a.on_order))];
    const verb = ordered.length === 1 ? "is" : "are";
    parts.push(
      refs.length === 1 && refs[0]
        ? `${ordered.length} ${verb} on order ${refs[0]}`
        : `${ordered.length} ${verb} on order`,
    );
  }
  for (const g of bySupplier(items)) {
    parts.push(`${g.items.length} from ${g.supplier}`);
  }
  if (moreLow(items) > 0) parts.push(`${moreLow(items)} more on the Stock page`);
  return parts.join(" · ");
}

/** A supplier's button: "Reorder from Dangote Stores"; one item alone,
 * as its own card says it ("Reorder 10 from Dangote Stores"). */
export function reorderFromWords(g: SupplierGroup): string {
  const only = g.items.length === 1 ? g.items[0]?.reorder : undefined;
  return only
    ? `Reorder ${only.quantity} from ${g.supplier}`
    : `Reorder from ${g.supplier}`;
}

/** A Taskiem message of kind low_stock: its items, or undefined when it
 * cannot be read. */
export function parseLowStock(text: string): LowItem[] | undefined {
  try {
    const v = JSON.parse(text) as { items?: unknown };
    if (!Array.isArray(v.items) || v.items.length === 0) return undefined;
    return (v.items as LowItem[]).filter(
      (a) => typeof a.title === "string" && typeof a.line === "string",
    );
  } catch {
    return undefined;
  }
}

/** A Taskiem message of kind reorder: the item and its Reorder. */
export function parseReorder(
  text: string,
): { name: string; reorder: Reorder } | undefined {
  try {
    const v = JSON.parse(text) as { name?: unknown; reorder?: Reorder };
    const r = v.reorder;
    if (
      typeof v.name !== "string" ||
      !r ||
      typeof r.link !== "string" ||
      typeof r.supplier !== "string" ||
      typeof r.quantity !== "number" ||
      typeof r.price_kobo !== "number"
    )
      return undefined;
    return { name: v.name, reorder: r };
  } catch {
    return undefined;
  }
}
