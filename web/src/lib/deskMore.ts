// More on the order desk (docs/ecommerce.md): the words of a form's extra,
// discount codes, its commitment fee, and orders from other tools. The
// server keeps and checks all of it.

import { nairaShort, typedKobo } from "./agents";
import { dateLabel } from "./invoices";
import { percentText } from "./profit";
import { sourceName, type SourceNames } from "./desk";

export interface FormExtra {
  item: string;
  price_kobo: number;
  label?: string;
}

/** What the desk sets on an order form, beside putting it on the desk. */
export interface FormMore {
  front_id: string | null;
  extra: FormExtra | null;
  codes: boolean;
  commitment_kobo: number;
  pay_on_delivery: boolean;
  /** Whether it sells in packages: an extra shows only under those. */
  packages: boolean;
}

export interface DiscountCode {
  code: string;
  kind: "amount" | "percent";
  value: number;
  items: string[];
  last_day: string | null;
  max_uses: number | null;
  source: string;
  active: boolean;
  uses: number;
  created_at: string;
}

export interface InboundHook {
  id: string;
  name: string;
  kind: "woocommerce" | "plain";
  action_id: string | null;
  url: string;
  created_at: string;
  last_at: string | null;
  orders: number;
}

export interface ImportResult {
  imported: number;
  already: number;
  problems: { row: number; problem: string }[];
}

const naira = /^[₦,\d\s]+(\.\d{1,2})?$/;

/** Naira typed as kobo, or null when it is not an amount above nothing. */
export function koboTyped(raw: string): number | null {
  if (!naira.test(raw.trim())) return null;
  const kobo = typedKobo(raw);
  return kobo > 0 ? kobo : null;
}

/** What a form has beyond its packages, in a line; "" for nothing. */
export function moreWords(f: FormMore): string {
  const parts: string[] = [];
  if (f.extra) parts.push(`Offers an extra for ${nairaShort(f.extra.price_kobo)}`);
  if (f.codes) parts.push("Takes codes");
  if (f.commitment_kobo > 0) parts.push(`${nairaShort(f.commitment_kobo)} to confirm when paying on delivery`);
  return parts.join(" · ");
}

/** What a code takes off: "10% off" or "₦500 off". */
export function codeOff(c: Pick<DiscountCode, "kind" | "value">): string {
  return c.kind === "percent" ? `${percentText(c.value)} off` : `${nairaShort(c.value)} off`;
}

/** A code's limits and use, in a line. */
export function codeWords(c: DiscountCode, today = new Date().toISOString().slice(0, 10), names: SourceNames = {}): string {
  const parts = [codeOff(c)];
  parts.push(c.max_uses ? `Used ${c.uses} of ${c.max_uses}` : `Used ${c.uses} ${c.uses === 1 ? "time" : "times"}`);
  if (c.last_day) {
    const d = dateLabel(c.last_day);
    parts.push(c.last_day < today ? `Ended ${d}` : `Until ${d}`);
  }
  if (c.source) parts.push(`Counts under ${sourceName(c.source, names)}`);
  return parts.join(" · ");
}

/** Whether a code can still be used, and the word for its badge. */
export function codeState(c: DiscountCode, today = new Date().toISOString().slice(0, 10)): { label: string; tone: "ok" | "muted" } {
  if (!c.active) return { label: "Off", tone: "muted" };
  if (c.last_day && c.last_day < today) return { label: "Ended", tone: "muted" };
  if (c.max_uses && c.uses >= c.max_uses) return { label: "Used up", tone: "muted" };
  return { label: "On", tone: "ok" };
}

/** Why a code's word cannot be one, or "". */
export function codeProblem(raw: string): string {
  const t = raw.trim();
  if (t === "") return "";
  return /^[A-Za-z0-9]{3,20}$/.test(t) ? "" : "A code is 3 to 20 letters and numbers, with no spaces.";
}

/** What a code takes off as it is sent: naira as kobo, a percent as hundredths of one. */
export function codeValue(kind: "amount" | "percent", raw: string): { value: number; problem: string } {
  const t = raw.replace(/[₦,%\s]/g, "");
  if (!/^\d+(\.\d{1,2})?$/.test(t) || Number(t) <= 0) return { value: 0, problem: kind === "percent" ? "Enter a percent, as 10." : "Enter an amount in naira." };
  const value = Math.round(Number(t) * 100);
  if (kind === "percent" && value > 10000) return { value, problem: "A percent is 100 at most." };
  return { value, problem: "" };
}

/** What sends to a link, in words. */
export const hookKind = (k: InboundHook["kind"]) => (k === "woocommerce" ? "WooCommerce" : "Another tool");

/** What a link has brought, in a line. */
export function hookWords(h: InboundHook, when: (s: string) => string): string {
  const brought = h.orders === 0 ? "No order yet" : `${h.orders} ${h.orders === 1 ? "order" : "orders"}`;
  return `${hookKind(h.kind)} · ${brought}${h.last_at ? ` · Last heard from ${when(h.last_at)}` : ""}`;
}

/** What bringing a file in did, in a line. */
export function importWords(r: ImportResult): string {
  const parts = [`${r.imported} ${r.imported === 1 ? "order" : "orders"} brought in`];
  if (r.already > 0) parts.push(`${r.already} already here`);
  if (r.problems.length > 0) parts.push(`${r.problems.length} could not be read`);
  return parts.join(" · ");
}
