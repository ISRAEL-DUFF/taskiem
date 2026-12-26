// The shop's own memory in this browser (docs/spec/mobile-app-look.md, "The
// shop"; the app keeps the same in Prefs): the items saved with the heart,
// and the ones looked at lately, by business. The server keeps neither yet.
// Storage that cannot be read or written (a private window, blocked site
// data) leaves them for while the page is open.

import { picked, picksFit, sizeWords, type BasketLine, type ShopItem, type ShopSize, type TheirShop } from "./personchat";
import { formatPrice } from "./storefront";

const SAVED = "taskiem-shop-saved";
const RECENT = "taskiem-shop-recent";
/** How many looked-at items are kept, newest first. */
export const RECENT_KEPT = 12;

type Lists = Record<string, string[]>;
const memory = new Map<string, Lists>();

function read(key: string): Lists {
  try {
    const raw = JSON.parse(localStorage.getItem(key) ?? "{}") as unknown;
    if (!raw || typeof raw !== "object" || Array.isArray(raw)) return memory.get(key) ?? {};
    const out: Lists = {};
    for (const [k, v] of Object.entries(raw)) if (Array.isArray(v)) out[k] = v.filter((x): x is string => typeof x === "string");
    return out;
  } catch {
    return memory.get(key) ?? {};
  }
}

function write(key: string, lists: Lists) {
  memory.set(key, lists);
  try {
    localStorage.setItem(key, JSON.stringify(lists));
  } catch {
    // Kept only while the page is open.
  }
}

/** The items of [business]'s shop saved with the heart, newest first. */
export function savedItems(business: string): string[] {
  return read(SAVED)[business] ?? [];
}

/** The heart on an item: saved, or no longer. Returns the saved list. */
export function toggleSaved(business: string, item: string): string[] {
  const all = read(SAVED);
  const now = all[business] ?? [];
  const next = now.includes(item) ? now.filter((x) => x !== item) : [item, ...now];
  write(SAVED, { ...all, [business]: next });
  return next;
}

/** The items of [business]'s shop looked at lately, newest first. */
export function recentItems(business: string): string[] {
  return read(RECENT)[business] ?? [];
}

/** An item looked at: first of those seen lately. Returns the list. */
export function viewedItem(business: string, item: string): string[] {
  const all = read(RECENT);
  const next = [item, ...(all[business] ?? []).filter((x) => x !== item)].slice(0, RECENT_KEPT);
  write(RECENT, { ...all, [business]: next });
  return next;
}

/** Signing out: what is the person's own goes. */
export function forgetShop() {
  memory.delete(SAVED);
  memory.delete(RECENT);
  try {
    localStorage.removeItem(SAVED);
    localStorage.removeItem(RECENT);
  } catch {
    // Nothing kept to remove.
  }
}

/** The lowest price of an item, its sizes counted. */
export function fromPrice(it: ShopItem): number | undefined {
  const prices = (it.sizes ?? []).map((z) => z.price_kobo ?? it.price_kobo).filter((p): p is number => p !== undefined);
  if (prices.length === 0) return it.price_kobo;
  return Math.min(...prices);
}

/** Whether its sizes cost more than one price ("From ₦3,000"). */
export function pricesDiffer(it: ShopItem): boolean {
  return new Set((it.sizes ?? []).map((z) => z.price_kobo ?? it.price_kobo)).size > 1;
}

/** Nothing of it can be ordered: it, or every one of its sizes, gone. */
export function soldOut(it: ShopItem): boolean {
  return !it.available || ((it.sizes?.length ?? 0) > 0 && (it.sizes ?? []).every((z: ShopSize) => !z.available));
}

/** The categories of a shop, in the order its items name them. */
export function categories(items: ShopItem[]): string[] {
  const out: string[] = [];
  for (const it of items) {
    const c = (it.category ?? "").trim();
    if (c && !out.includes(c)) out.push(c);
  }
  return out;
}

/** The items shown: by filter ("all", "saved" or "cat:<name>") and words. */
export function shownItems(items: ShopItem[], filter: string, words: string, saved: string[]): ShopItem[] {
  const q = words.trim().toLowerCase();
  return items.filter((it) => {
    if (filter === "saved" && !saved.includes(it.id)) return false;
    if (filter.startsWith("cat:") && (it.category ?? "").trim() !== filter.slice(4)) return false;
    if (!q) return true;
    return `${it.name} ${it.description ?? ""} ${it.category ?? ""}`.toLowerCase().includes(q);
  });
}

/**
 * The shop read again over a bag kept while the page was open: a line it no
 * longer sells, or has sold out, leaves the bag; none stays above how few
 * are left; each takes the shop's own name and price now. `changed` says
 * whether something left or was cut; `repriced` names each line whose price
 * moved, in words ("Zobo is now ₦900"), to be said (docs/spec/
 * storefronts.md, "Prices at once").
 */
export function keepTo(lines: BasketLine[], shop: Pick<TheirShop, "items">): { lines: BasketLine[]; changed: boolean; repriced: string[] } {
  let changed = false;
  const repriced: string[] = [];
  const out: BasketLine[] = [];
  for (const l of lines) {
    const it = shop.items.find((i) => i.id === l.item_id || i.sizes?.some((z) => z.id === l.item_id));
    const z = it?.sizes?.find((x) => x.id === l.item_id);
    const price = z ? (z.price_kobo ?? it?.price_kobo) : it?.price_kobo;
    const available = !!it && it.available && (!z || z.available);
    if (!it || !available || price === undefined) {
      changed = true;
      continue;
    }
    // Its choices, kept and priced as the shop has them now; ones it no
    // longer has take the line out.
    if (l.options?.length && !picksFit(it.options, l.options)) {
      changed = true;
      continue;
    }
    const chose = l.options?.length ? picked(it.options, l.options) : { add: 0, words: "" };
    const left = z ? z.few_left : it.few_left;
    const quantity = left && l.quantity > left ? left : l.quantity;
    if (quantity !== l.quantity) changed = true;
    const said = [z ? sizeWords(z.variant) : "", chose.words].filter(Boolean).join(", ");
    const name = said ? `${it.name} (${said})` : it.name;
    const each = price + chose.add;
    if (each !== l.price_kobo) repriced.push(`${name} is now ${formatPrice(each)}`);
    out.push({ item_id: l.item_id, name, price_kobo: each, quantity, ...(l.options?.length ? { options: l.options } : {}) });
  }
  return { lines: out, changed, repriced };
}

/** What a bag kept says once the shop is read again (keepTo): its prices
 * that moved, and whether something left it or was cut; "" when nothing. */
export function bagChangedWords(k: { changed: boolean; repriced: string[] }): string {
  const said: string[] = [];
  if (k.repriced.length > 0) said.push(`Prices changed: ${k.repriced.join(", ")}.`);
  if (k.changed) said.push("Something in your bag is no longer for sale, or fewer are left.");
  return said.join(" ");
}
