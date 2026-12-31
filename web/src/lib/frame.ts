// The desktop's frame (docs/spec/web-desktop-redesign.md, phase 1): what New
// offers, and which pages keep their list while one of its rows is open.

import { areaOn } from "./areas";

export interface NewThing {
  /** What is made: "Invoice". */
  label: string;
  /** One line under it. */
  line: string;
  icon: string;
  to: string;
}

/** The query that opens a page with its form for a new one (useNew). */
export const NEW_PARAM = "new";

/** What New offers this person: only what they may do, in the areas the
 * business has on. */
export function newThings(can: (perm: string) => boolean, areas: Parameters<typeof areaOn>[0]): NewThing[] {
  const all: [boolean, NewThing][] = [
    [can("invoice.manage") && areaOn(areas, "money"), { label: "Invoice", line: "Ask a customer to pay", icon: "invoices", to: "/invoices/new" }],
    [can("table.edit") && can("table.read") && areaOn(areas, "stock"), { label: "Sale", line: "What you sold, and how it was paid", icon: "money-in", to: `/storefront/stock?${NEW_PARAM}=sale` }],
    [can("money.pay"), { label: "Payment", line: "Pay someone from your account", icon: "send", to: `/payments?${NEW_PARAM}=payment` }],
    [can("member.manage|invoice.manage"), { label: "Task", line: "Give someone something to do", icon: "check", to: `/tasks?${NEW_PARAM}=task` }],
  ];
  return all.filter(([on]) => on).map(([, t]) => t);
}

/** From this wide the page is a computer's: the side menu, the top bar. */
export const DESK_FROM = "(min-width: 861px)";

/** From this wide a page on its own has room for two columns, and a list of
 * figures for its table. */
export const COLUMNS_FROM = "(min-width: 1100px)";

/** From this wide, a list keeps its place and the open one shows beside it. */
export const SPLIT_FROM = "(min-width: 1360px)";

/** The lists that do, by their address: /money/transactions and
 * /money/transactions/:id are one page there. */
const SPLIT_LISTS = ["/money/transactions", "/money/payouts", "/money/things", "/storefront/orders", "/trade-orders", "/invoices", "/bills", "/payments", "/staff", "/runs", "/voice"];

/** Addresses under those lists that are pages of their own, not one of its rows. */
const OWN_PAGES = ["/invoices/new", "/invoices/settings", "/invoices/match", "/payments/several", "/schools/students/new", "/voice/about"];

/** What a page is kept by. Another address is another page and starts
 * afresh; a list and the one open beside it are the same page. */
export function pageKey(pathname: string, split: boolean): string {
  if (!split || OWN_PAGES.includes(pathname)) return pathname;
  // The students' list is the area's first page, not one above theirs.
  if (/^\/schools\/students\/[^/]+$/.test(pathname)) return "/schools";
  return SPLIT_LISTS.find((l) => pathname === l || (pathname.startsWith(`${l}/`) && !pathname.slice(l.length + 1).includes("/"))) ?? pathname;
}

/** The key that opens search, as this computer writes it. */
export function searchKeys(platform: string): string {
  return /mac|iphone|ipad/i.test(platform) ? "⌘K" : "Ctrl K";
}

/** Whether a key press asks for search: Ctrl K, or ⌘K on a Mac. */
export function asksSearch(e: { key: string; ctrlKey: boolean; metaKey: boolean; altKey: boolean; shiftKey: boolean }): boolean {
  return e.key.toLowerCase() === "k" && e.ctrlKey !== e.metaKey && !e.altKey && !e.shiftKey;
}
