// Business areas (docs/spec/business-areas.md): which parts of Taskiem a
// business uses. The server refuses an area that is off; this decides what
// the app shows, and the plain words for the settings page.

import type { Me } from "../api";

export type AreaKey = "storefront" | "orders" | "stock" | "money" | "links" | "schools" | "ecommerce";

/** One row of GET /v1/settings/areas. */
export interface AreaRow {
  area: AreaKey;
  name: string;
  covers: string;
  depends_on: AreaKey[];
  enabled: boolean;
}

/** Whether an area is on. Without word from the server (an older server, a
 * failed read) the area shows: the server still refuses what is off. */
export function areaOn(areas: Me["areas"], key: AreaKey): boolean {
  return areas?.[key] !== false;
}

/** The plain name of an area, for sentences. */
export const AREA_NAMES: Record<AreaKey, string> = {
  storefront: "Online shop",
  orders: "Orders",
  stock: "Stock",
  money: "Money and invoices",
  links: "Linked businesses",
  schools: "Schools",
  ecommerce: "E-commerce",
};

/** Which area a page belongs to, by its address: the longest prefix wins
 * (/storefront/orders is Orders although /storefront is the shop). It
 * mirrors the server's list (api/areas.go); the server is what refuses. */
const PAGE_AREAS: [string, AreaKey][] = [
  ["/storefront/orders", "orders"],
  ["/orders", "orders"],
  ["/trade-orders", "orders"],
  ["/storefront/stock", "stock"],
  ["/storefront/price-lists", "stock"],
  ["/storefront/suppliers", "stock"],
  ["/purchases", "stock"],
  ["/storefront", "storefront"],
  ["/invoices", "money"],
  ["/money", "money"],
  ["/bills", "money"],
  ["/settings/links", "links"],
  ["/links", "links"],
  ["/desk", "ecommerce"],
];

export function areaOfPage(pathname: string): AreaKey | undefined {
  const path = pathname.replace(/\/+$/, "");
  // A linked supplier's prices, to buy from: Linked businesses', not Stock's.
  if (/^\/storefront\/suppliers\/[^/]+\/prices$/.test(path)) return "links";
  let best: [string, AreaKey] | undefined;
  for (const x of PAGE_AREAS) {
    if ((path === x[0] || path.startsWith(x[0] + "/")) && (!best || x[0].length > best[0].length)) best = x;
  }
  return best?.[1];
}

/** The area a page needs that is off, if any. */
export function areaOffFor(pathname: string, areas: Me["areas"]): AreaKey | undefined {
  const a = areaOfPage(pathname);
  // A purchase order's page: one to a linked supplier opens with Linked
  // businesses on, Stock or not (the server refuses one that is not linked).
  if (a === "stock" && /^\/purchases\/[^/]+$/.test(pathname.replace(/\/+$/, "")) && areaOn(areas, "links")) return undefined;
  return a && !areaOn(areas, a) ? a : undefined;
}

/** What turning an area off hides, in a sentence. */
export function offWords(area: AreaKey): string {
  const stops = area === "schools" ? " The daily close stops, no more fee reminders go to families, and the gate page stops working." : "";
  return `${AREA_NAMES[area]} will disappear from your menu and the pages that use it.${stops} Nothing is deleted: turn it on again any time and it is all back.`;
}

/** Areas that need this one while they are on. */
export function neededBy(rows: AreaRow[], area: AreaKey): AreaRow[] {
  return rows.filter((r) => r.enabled && r.depends_on.includes(area));
}

/** Names in a sentence: "A", "A and B", "A, B and C". */
export function andList(names: string[]): string {
  if (names.length <= 1) return names[0] ?? "";
  return `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
}

/** Why an area cannot be turned off: "Online shop and E-commerce need it." */
export function needsWords(by: string[]): string {
  return by.length === 0 ? "" : `${andList(by)} ${by.length === 1 ? "needs" : "need"} it.`;
}

/** What came on with the areas asked for: "Online shop turned on too, because E-commerce needs it." */
export function alsoOnWords(also: string[], asked: string[]): string {
  if (also.length === 0) return "";
  return `${andList(also)} turned on too, because ${andList(asked)} ${asked.length === 1 ? "needs" : "need"} ${also.length === 1 ? "it" : "them"}.`;
}
