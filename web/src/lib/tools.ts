// The chat's tools (docs/spec/chat-tools.md §3): the tiles of the tools
// panel and what each one's sheet lists. Phase 1 shows each tool's list in
// the sheet frame, with "Open full page"; phase 2 makes them work in place.

import type { Me } from "../api";
import { AREA_NAMES, areaOffFor } from "./areas";
import { atClock } from "./due";
import { shortWhen } from "./time";
import { categoriesOf } from "./mentions";
import { hasSizes, sizesLine, sizesWords } from "./variants";
import { formatPrice } from "./storefront";
import type { StockItem, StockView } from "./stock";
import type { Service } from "./bookings";
import type { PriceList } from "./pricelists";
import type { TradeOrder } from "./tradeorders";
import type { Table } from "./tables";
import type { Purchase } from "./purchases";
import { payByWords, type Bill } from "./bills";
import { purchaseState } from "./buyer";
import type { CustomerInvoice } from "./invoices";
import {
  entryName,
  entryPill,
  entrySub,
  entryTags,
  invoicePill,
  invoiceSub,
  invoiceTags,
  type MoneyEntry,
} from "./chatmoney";

export type ToolKey =
  | "products"
  | "services"
  | "stock"
  | "prices"
  | "orders"
  | "tables"
  | "purchases"
  | "bills"
  | "invoices"
  | "money"
  | "order"
  | "sell"
  | "handover"
  | "availability"
  | "book";

export type PillTone = "warn" | "lime" | "plain";

/** A rider's business's availability (GET /v1/availability). */
export interface Availability {
  state: "free" | "busy" | "off";
  until?: string;
  since?: string;
  open?: number;
  /** How many businesses use it as a rider; 0 means nothing is kept yet. */
  businesses: number;
}

/** "Free", "Busy till 15:30", "Busy, 2 deliveries", "Off today". */
export function availabilityWord(a: Availability): string {
  switch (a.state) {
    case "off":
      return "Off today";
    case "busy":
      if (a.until) return `Busy till ${shortWhen(new Date(a.until))}`;
      if (a.open)
        return `Busy, ${a.open} ${a.open === 1 ? "delivery" : "deliveries"}`;
      return "Busy";
    default:
      return "Free";
  }
}

/** One row of a tool's sheet. */
export interface ToolRow {
  id: string;
  name: string;
  sub: string;
  pill?: { text: string; tone: PillTone };
  href: string;
  /** For the chips: which it is in ("low", "hidden", "new", and
   * "cat:Sneakers" for its category). */
  tags: string[];
  /** Its category and its words (a product's description): search reads
   * them after the name. */
  category?: string;
  words?: string;
  /** What it is, for its form (a stock item, an order, a table…). */
  data?: unknown;
  /** The linked business it is with (a buyer's orders and bills): ""
   * for one with a business not on Taskiem, so no conversation shows it. */
  link?: string;
}

export interface Tool {
  key: ToolKey;
  title: string;
  /** The title from the rows, when it depends on them (Orders is
   * Deliveries for a business whose orders are all deliveries). */
  titleFor?: (rows: ToolRow[]) => string;
  icon: string;
  /** The permission it needs. */
  perm: string;
  url: string;
  page: string;
  /** The rows, from what the url answers. */
  rows: (data: unknown) => ToolRow[];
  /** The tile's second line, from the rows. */
  line: (rows: ToolRow[]) => string;
  /** The tile's badge ("3 low", "4 new"), when there is one. */
  badge?: (rows: ToolRow[]) => { text: string; tone: PillTone } | undefined;
  /** The chips above the list: a word and the tag it shows. */
  chips?: { label: string; tag: string }[];
  /** The full page's button. */
  more: string;
  /** Rows with no name of their own to show (an order, a bill): an icon
   * on each row's tile, not letters of a reference. */
  rowIcon?: string;
  /** Only for the staff whose role gives it (Handover). */
  staffOnly?: boolean;
  /** Only for a business that delivers for others (Availability). */
  deliversOnly?: boolean;
}

const count = (n: number, one: string, many = `${one}s`) =>
  `${n} ${n === 1 ? one : many}`;
const tagged = (rows: ToolRow[], t: string) =>
  rows.filter((r) => r.tags.includes(t)).length;

function stockPill(it: StockItem): ToolRow["pill"] {
  if (it.stock === null) return undefined;
  if (it.low || it.stock <= 0)
    return { text: it.stock <= 0 ? "Out" : `${it.stock} left`, tone: "warn" };
  return { text: `${it.stock} in stock`, tone: "plain" };
}

function stockRows(data: unknown): ToolRow[] {
  const v = data as StockView | undefined;
  const all = v?.items ?? [];
  // A product's sizes and colours are not rows of their own: the product
  // says how many it has and how many are low, and its stock is theirs.
  return all
    .filter((it) => !it.variant_of)
    .map((it) => {
      const sizes = hasSizes(it) ? sizesLine(all, it.id) : undefined;
      const shown: StockItem = sizes
        ? { ...it, stock: sizes.stock, low: sizes.low > 0 }
        : it;
      // A material is counted, never sold (what a business buys §4.1).
      const price = it.material
        ? "Not sold"
        : it.price_kobo !== undefined
          ? `${formatPrice(it.price_kobo)}${it.unit && (it.uses ?? 1) <= 1 ? ` a ${it.unit}` : ""}`
          : "No price yet";
      return {
        id: it.id,
        name: it.name,
        sub: sizes
          ? `${sizesWords(sizes.count)}${sizes.low ? ` · ${sizes.low} low` : ""} · ${price}`
          : price,
        pill: stockPill(shown),
        href: "/storefront/stock",
        tags: [
          ...(shown.low ? ["low"] : []),
          ...(!it.available ? ["hidden"] : []),
          ...(it.category ? [categoryTag(it.category)] : []),
        ],
        category: it.category,
        words: it.description,
        data: it,
      };
    });
}

/** A category as a chip's tag. */
export const categoryTag = (c: string) => `cat:${c.trim().toLowerCase()}`;

/** The chips for the categories of a sheet's rows, after its own: the most
 * used first; a category of one item gets none, unless it is the one shown
 * (on: the chip that is on). */
export function categoryChips(
  rows: { category?: string }[],
  on?: string,
): { label: string; tag: string }[] {
  return categoriesOf(rows)
    .filter((c) => c.count > 1 || categoryTag(c.name) === on)
    .map((c) => ({ label: c.name, tag: categoryTag(c.name) }));
}

const lowBadge = (rows: ToolRow[]) => {
  const n = tagged(rows, "low");
  return n > 0 ? { text: `${n} low`, tone: "warn" as const } : undefined;
};

const ORDER_WORD: Record<string, string> = {
  received: "New",
  changed: "Changed",
  proposed: "Draft",
  accepted: "Accepted",
  ready: "Ready",
  dispatched: "On the way",
  arrived: "At the door",
  delivered: "Delivered",
  declined: "Declined",
  cancelled: "Cancelled",
};

export const TOOLS: Tool[] = [
  {
    key: "sell",
    title: "Sell",
    icon: "money",
    perm: "table.edit",
    url: "/v1/stock",
    page: "/storefront/stock",
    // Things that can be sold: those with a price, on sale (as the sheet).
    rows: (data) =>
      stockRows(data).filter((r) => {
        const it = r.data as StockItem;
        return it.price_kobo !== undefined && it.available;
      }),
    line: () => "Record a sale",
    more: "Open stock",
  },
  {
    key: "handover",
    title: "Handover",
    icon: "clock",
    perm: "table.read",
    url: "/v1/chat-handover",
    page: "/storefront/stock",
    rows: () => [],
    line: () => "Hand the shift over",
    staffOnly: true,
    more: "Open stock",
  },
  {
    // A rider's business: free, busy till a time, or off (docs/spec/
    // chat-riders.md, phase 3). One row, the state, so the tile reads it.
    key: "availability",
    title: "Availability",
    icon: "clock",
    perm: "link.manage",
    url: "/v1/availability",
    page: "/chat",
    rows: (data) => {
      const a = data as Availability | undefined;
      return a
        ? [
            {
              id: "me",
              name: availabilityWord(a),
              sub: "",
              href: "/chat",
              tags: a.state === "free" ? [] : [a.state],
              data: a,
            },
          ]
        : [];
    },
    line: (r) => r[0]?.name ?? "Free",
    badge: (r) => {
      const a = r[0]?.data as Availability | undefined;
      return a && a.state !== "free"
        ? { text: a.state === "off" ? "Off" : "Busy", tone: "warn" }
        : undefined;
    },
    deliversOnly: true,
    more: "Open chat",
  },
  {
    key: "products",
    title: "Products",
    icon: "box",
    perm: "table.read",
    url: "/v1/stock",
    page: "/storefront/stock",
    // What is sold: a material is on Stock only.
    rows: (data) => stockRows(data).filter((r) => !(r.data as StockItem).material),
    line: (r) => count(r.length, "item"),
    chips: [
      { label: "Low stock", tag: "low" },
      { label: "Hidden", tag: "hidden" },
    ],
    more: "Open products",
  },
  {
    key: "services",
    title: "Services",
    icon: "clock",
    perm: "storefront.manage",
    url: "/v1/storefront/services",
    page: "/storefront/bookings",
    rows: (data) =>
      ((data as { items?: Service[] } | undefined)?.items ?? []).map((s) => ({
        id: s.id,
        name: s.name,
        sub: [
          s.price_kobo !== undefined && s.price_kobo !== null
            ? formatPrice(s.price_kobo)
            : "Price on the day",
          s.duration_minutes ? `${s.duration_minutes} min` : "",
        ]
          .filter(Boolean)
          .join(" · "),
        pill: s.available ? undefined : { text: "Hidden", tone: "plain" },
        href: "/storefront/bookings",
        tags: s.available ? [] : ["hidden"],
        data: s,
      })),
    line: (r) => count(r.length, "service"),
    more: "Open services",
  },
  {
    key: "stock",
    title: "Stock",
    icon: "store",
    perm: "table.read",
    url: "/v1/stock",
    page: "/storefront/stock",
    rows: (data) =>
      stockRows(data)
        // Every item, those with no count yet too (their first goods in).
        .map((r) =>
          r.pill
            ? r
            : { ...r, pill: { text: "No count", tone: "plain" as const } },
        )
        .sort(
          (a, b) =>
            Number(b.tags.includes("low")) - Number(a.tags.includes("low")),
        ),
    line: () => "In the store",
    badge: lowBadge,
    chips: [{ label: "Low stock", tag: "low" }],
    more: "Open stock",
  },
  {
    key: "prices",
    title: "Price lists",
    icon: "tag",
    perm: "storefront.manage",
    url: "/v1/price-lists",
    page: "/storefront/price-lists",
    rows: (data) =>
      ((data as { lists?: PriceList[] } | undefined)?.lists ?? []).map((l) => ({
        id: l.id,
        name: l.name,
        sub: `${count(l.items.length, "item")} · ${l.links.length > 0 ? `shared with ${count(l.links.length, "business", "businesses")}` : "not shared"}`,
        href: "/storefront/price-lists",
        tags: l.links.length > 0 ? ["shared"] : [],
        data: l,
      })),
    line: (r) => `${tagged(r, "shared")} shared`,
    more: "Open price lists",
  },
  {
    key: "orders",
    title: "Orders",
    icon: "invoices",
    // Working orders is a cashier's too (order.handle).
    perm: "storefront.manage|order.handle",
    url: "/v1/trade-orders",
    page: "/trade-orders",
    rows: (data) =>
      ((data as { orders?: TradeOrder[] } | undefined)?.orders ?? []).map(
        (o) => ({
          id: o.id,
          name: o.order_reference,
          sub: o.delivery
            ? `${o.buyer_name} · Delivery${o.delivery.drop_area ? ` to ${o.delivery.drop_area}` : ""} · ${formatPrice(o.total_kobo)}`
            : `${o.buyer_name} · ${formatPrice(o.total_kobo)}`,
          pill: {
            text:
              o.delivery && o.status === "received"
                ? "Offered"
                : (ORDER_WORD[o.status] ?? o.status),
            tone:
              o.status === "received"
                ? "lime"
                : o.status === "changed"
                  ? "warn"
                  : "plain",
          },
          href: `/trade-orders/${encodeURIComponent(o.id)}`,
          tags: o.status === "received" ? ["new"] : [],
          link: o.link || undefined,
          data: o,
        }),
      ),
    line: () => "From businesses",
    titleFor: (rows) =>
      rows.length > 0 &&
      rows.every((r) => (r.data as TradeOrder | undefined)?.delivery)
        ? "Deliveries"
        : "Orders",
    rowIcon: "invoices",
    badge: (r) => {
      const n = tagged(r, "new");
      return n > 0 ? { text: `${n} new`, tone: "lime" } : undefined;
    },
    chips: [{ label: "New", tag: "new" }],
    more: "Open orders",
  },
  {
    key: "tables",
    title: "Tables",
    icon: "tables",
    perm: "table.read",
    url: "/v1/tables",
    page: "/tables",
    rows: (data) =>
      ((data as { tables?: Table[] } | undefined)?.tables ?? []).map((t) => ({
        id: t.id,
        name: t.title || t.name,
        sub:
          t.row_count !== undefined ? count(t.row_count, "row") : t.description,
        href: `/tables/${encodeURIComponent(t.id)}`,
        tags: [],
        data: t,
      })),
    line: (r) => count(r.length, "table"),
    more: "Open tables",
  },
];

const day = (iso: string) =>
  new Date(iso).toLocaleDateString("en-GB", { day: "numeric", month: "short" });

/** The buyer's tools (phase 3): the orders sent to suppliers, and their bills. */
TOOLS.push(
  {
    key: "purchases",
    title: "Your orders",
    icon: "orders",
    perm: "table.read",
    url: "/v1/stock/purchases",
    page: "/storefront/suppliers",
    rows: (data) =>
      ((data as { purchases?: Purchase[] } | undefined)?.purchases ?? []).map(
        (p) => {
          const st = purchaseState(p);
          return {
            id: p.id,
            name: p.reference,
            sub: `${p.supplier} · ${formatPrice(p.total_kobo)} · ${day(p.created_at)}`,
            pill: {
              text: st.word,
              tone: st.tone === "danger" ? "warn" : st.tone,
            },
            href: `/purchases/${encodeURIComponent(p.id)}`,
            tags: st.quote
              ? ["quote"]
              : p.status === "received" || p.status === "cancelled"
                ? []
                : ["open"],
            data: p,
            link: p.link_id ?? "",
          };
        },
      ),
    line: (r) => count(r.length, "order"),
    rowIcon: "orders",
    badge: (r) => {
      const n = tagged(r, "quote");
      return n > 0 ? { text: `${n} to confirm`, tone: "warn" } : undefined;
    },
    chips: [
      { label: "Open", tag: "open" },
      { label: "Quotes", tag: "quote" },
    ],
    more: "Open suppliers",
  },
  {
    key: "bills",
    title: "Bills",
    icon: "money",
    perm: "invoice.read",
    url: "/v1/bills?status=all",
    page: "/bills",
    rows: (data) =>
      ((data as { bills?: Bill[] } | undefined)?.bills ?? []).map((b) => ({
        id: b.id,
        name: b.reference,
        sub: `${b.supplier_name} · ${
          b.due_kobo > 0
            ? `${formatPrice(b.due_kobo)} to pay${payByWords(b) ? ` · ${payByWords(b)}` : b.due_on ? ` · due ${day(b.due_on)}${atClock(b.due_time)}` : ""}`
            : formatPrice(b.amount_kobo)
        }`,
        pill:
          b.status === "paid"
            ? { text: "Paid", tone: "lime" }
            : b.disputed
              ? { text: "Questioned", tone: "warn" }
              : b.status === "void"
                ? { text: "Cancelled", tone: "plain" }
                : { text: "To pay", tone: "warn" },
        href: `/bills/${encodeURIComponent(b.id)}`,
        tags: b.due_kobo > 0 && b.status !== "void" ? ["due"] : [],
        data: b,
        link: b.link,
      })),
    line: (r) => `${tagged(r, "due")} to pay`,
    rowIcon: "money",
    badge: (r) => {
      const n = tagged(r, "due");
      return n > 0 ? { text: `${n} to pay`, tone: "warn" } : undefined;
    },
    chips: [{ label: "To pay", tag: "due" }],
    more: "Open bills",
  },
);

/** What the business is owed and the money it has (phase 2 additions):
 * its invoices, and the money log. */
TOOLS.push(
  {
    key: "invoices",
    title: "Invoices",
    icon: "invoices",
    perm: "invoice.read",
    url: "/v1/invoices?limit=200",
    page: "/invoices",
    rows: (data) =>
      (
        (data as { invoices?: CustomerInvoice[] } | undefined)?.invoices ?? []
      ).map((x) => ({
        id: x.id,
        name: x.number,
        sub: invoiceSub(x),
        pill: invoicePill(x),
        href: `/invoices/${encodeURIComponent(x.id)}`,
        tags: invoiceTags(x),
        words: (x.lines ?? []).map((l) => l.description).join(" "),
        data: x,
      })),
    line: (r) => `${tagged(r, "owed")} owed`,
    rowIcon: "invoices",
    badge: (r) => {
      const n = tagged(r, "overdue");
      return n > 0 ? { text: `${n} overdue`, tone: "warn" } : undefined;
    },
    chips: [
      { label: "Owed", tag: "owed" },
      { label: "Overdue", tag: "overdue" },
      { label: "Drafts", tag: "draft" },
    ],
    more: "Open invoices",
  },
  {
    key: "money",
    title: "Money",
    icon: "money",
    perm: "invoice.read",
    url: "/v1/money/entries",
    page: "/money",
    rows: (data) =>
      ((data as { entries?: MoneyEntry[] } | undefined)?.entries ?? []).map(
        (e) => ({
          id: e.id,
          name: entryName(e),
          sub: entrySub(e),
          pill: entryPill(e),
          href: "/money",
          tags: entryTags(e),
          category: e.category,
          words: [e.vendor, e.reference, e.towards].filter(Boolean).join(" "),
          data: e,
        }),
      ),
    line: (r) =>
      tagged(r, "match") > 0 ? `${tagged(r, "match")} to match` : "In and out",
    rowIcon: "money",
    badge: (r) => {
      const n = tagged(r, "match");
      return n > 0 ? { text: `${n} to match`, tone: "warn" } : undefined;
    },
    chips: [
      { label: "In", tag: "in" },
      { label: "Out", tag: "out" },
      { label: "To match", tag: "match" },
    ],
    more: "Open money",
  },
);

/** Staff who work from chat see their role's tools only (chat-tools.md §7):
 * a cashier sells, keeps the stock and works the orders; a shift manager
 * also hands the shift over. Anyone with another role sees every tool
 * their permissions allow. */
export const ROLE_TOOLS: Record<string, ToolKey[]> = {
  cashier: ["sell", "orders", "stock"],
  shift_manager: ["handover", "sell", "orders", "stock", "bills"],
};

/** The tools a person's roles shape them to, or undefined for all. */
export function roleTools(
  roles: string[] | undefined,
): Set<ToolKey> | undefined {
  if (!roles || roles.length === 0 || roles.some((r) => !(r in ROLE_TOOLS)))
    return undefined;
  return new Set(roles.flatMap((r) => ROLE_TOOLS[r] ?? []));
}

/** The tools a business's conversation shows (docs/spec/business-chat-
 * tools.md §3): what is between us and them, and ours only where it is
 * about them. The rest of our own tools are in the Taskiem conversation. */
export const BUSINESS_TOOLS: ToolKey[] = [
  "purchases",
  "orders",
  "bills",
  "invoices",
  "prices",
];

/** Why a tool's rows did not come when its part of Taskiem is off: which
 * part to turn on; undefined when the part is on. */
export function partOffFor(t: Pick<Tool, "page">, areas: Me["areas"]): string | undefined {
  const off = areaOffFor(t.page, areas);
  return off ? `Turn on ${AREA_NAMES[off]} in Settings` : undefined;
}

/** The tools a person may open, matching what follows "/" (a word's start),
 * shaped to their role when they are staff. */
export function toolsFor(
  can: (perm: string) => boolean,
  query = "",
  roles?: string[],
  delivers = false,
): Tool[] {
  const q = query.trim().toLowerCase();
  const only = roleTools(roles);
  return TOOLS.filter(
    (t) =>
      can(t.perm) &&
      (!t.deliversOnly || delivers) &&
      // The handover, for those with every tool, is found by typing it.
      (only ? only.has(t.key) : !t.staffOnly || (q !== "" && (can("invoice.manage") || can("storefront.manage")))) &&
      (q === "" ||
        t.title
          .toLowerCase()
          .split(/\s+/)
          .some((w) => w.startsWith(q)) ||
        t.key.startsWith(q)),
  );
}

/** The rows a sheet shows: those a chip picks, then those its search
 * finds, by name first, then by the rest (its line, category, words). */
export function filterRows(
  rows: ToolRow[],
  chip: string | undefined,
  search: string,
): ToolRow[] {
  const q = search.trim().toLowerCase();
  const picked = rows.filter((r) => !chip || r.tags.includes(chip));
  if (q === "") return picked;
  const named = picked.filter((r) => r.name.toLowerCase().includes(q));
  const rest = picked.filter(
    (r) =>
      !r.name.toLowerCase().includes(q) &&
      [r.sub, r.category ?? "", r.words ?? ""].some((t) =>
        t.toLowerCase().includes(q),
      ),
  );
  return [...named, ...rest];
}

// ---------------------------------------------------------------------
// Your tools (made tools M1, decision 0073): a workflow the business made
// into a tool, called by its command. GET /v1/tools lists those the person
// may use; they show as tiles after the built-in ones, and "/" with their
// command or the start of their name finds them.

/** How much a tool asks before it runs: answers at once, yes, or yes and
 * a passkey. */
export type Care = "answers" | "yes" | "step_up";

/** One of the business's tools (MadeTool). */
export interface MadeTool {
  workflow_id: string;
  environment: string;
  version: number;
  command: string;
  name: string;
  about: string;
  says: string[];
  icon?: string;
  care: { level: Care; because?: string[] };
  /** text, card or list; none when it answers with how its run ended. */
  answer?: string;
  always_ask: boolean;
  /** Its form's fields. */
  inputs?: Record<string, unknown>;
}

/** The care a person meets: an owner's "always ask" makes one that would
 * answer at once ask yes first. */
export const madeCare = (t: Pick<MadeTool, "care" | "always_ask">): Care =>
  t.always_ask && t.care.level === "answers" ? "yes" : t.care.level;

// A tool's icon is one of a fixed set (wd-v1's tool.icon); each is drawn
// with the app's own icon closest to it.
const MADE_ICONS: Record<string, string> = {
  receipt: "invoices",
  cart: "orders",
  people: "members",
  person: "members",
  truck: "package",
  list: "tables",
  chart: "reports",
  wrench: "settings",
  server: "connections",
};

/** The app's icon for a tool's. */
export const madeIcon = (icon?: string): string =>
  !icon ? "bolt" : (MADE_ICONS[icon] ?? icon);

/** The tools what follows "/" names: by the start of their command, or of
 * their name or a word of it (slash and exp, log or expense). */
export function madeToolsFor(tools: MadeTool[], query = ""): MadeTool[] {
  const q = query.trim().toLowerCase().replace(/^\//, "");
  if (q === "") return tools;
  return tools.filter(
    (t) =>
      t.command.startsWith(q) ||
      t.name.toLowerCase().startsWith(q) ||
      t.name
        .toLowerCase()
        .split(/\s+/)
        .some((w) => w.startsWith(q)),
  );
}

/** A tool the words reach, and the words for its form (made tools §6,
 * "with words after it"): a slash, the command expense and "4500 diesel", or a
 * sentence that starts with a phrase it says ("i bought fuel for 4500").
 * None for a slash command alone (the panel opens it), for words that name no
 * tool of the person's, or for a phrase two tools say (the chat asks). */
export function madeToolWords(
  tools: MadeTool[],
  text: string,
): { tool: MadeTool; words: string; by: "command" | "phrase" } | undefined {
  const t = text.trim().replace(/\s+/g, " ");
  const cmd = /^\/([a-z][a-z0-9-]*) (.+)$/.exec(t);
  if (cmd) {
    const tool = tools.find((x) => x.command === cmd[1]);
    // The reader takes at most 300 characters (POST …/read); more is cut
    // rather than refused, so the form still opens filled in.
    const words = [...(cmd[2] ?? "").trim()].slice(0, 300).join("");
    return tool ? { tool, words, by: "command" } : undefined;
  }
  const folded = t.toLowerCase();
  let best: { tool: MadeTool; len: number } | undefined;
  let tie = false;
  for (const tool of tools)
    for (const ph of tool.says ?? []) {
      const p = ph.trim().toLowerCase().replace(/\s+/g, " ");
      if (!p || !(folded === p || folded.startsWith(`${p} `))) continue;
      if (best && best.len === p.length && best.tool.command !== tool.command) tie = true;
      else if (!best || p.length > best.len) {
        best = { tool, len: p.length };
        tie = false;
      }
    }
  if (!best || tie) return undefined;
  return { tool: best.tool, words: [...t.slice(best.len).trim()].slice(0, 300).join(""), by: "phrase" };
}
