import type { Suggestion, SuggestionGroup } from "./mentions";
import { suggest } from "./mentions";

// Smarto in the Taskiem chat (docs/spec/saved-smart-objects.md §16;
// api/saved_smarto_chat.go; the phone app's smarto_card.dart): what a
// message of kind "smarto" holds, what "/smarto" offers as it is typed,
// and the words its buttons start.

/** A part as a card shows it, masked. */
export interface SmartoPart {
  id: string;
  name: string;
  kind: string;
  /** account, phone, email, address or other. */
  group: string;
  label: string;
  hint: string;
  main: boolean;
}

/** A Smarto in a list. */
export interface SmartoRow {
  id: string;
  owner: "mine" | "business";
  name: string;
  title: string;
  hint: string;
  count: number;
}

/** A `smarto` message's text. */
export interface SmartoCard {
  /** list, one, new, or add (a saved thing that is no Smarto yet). */
  view: string;
  /** The sheet the answer opens. */
  open?: "new" | "edit" | "add";
  id: string;
  owner: "mine" | "business";
  name: string;
  title: string;
  gone: boolean;
  to_change: boolean;
  parts: SmartoPart[];
  /** What it can be used for here: pay, airtime, deliver, invoice. */
  can: string[];
  count: number;
  smartos: SmartoRow[];
}

export function parseSmarto(text: string): SmartoCard | null {
  try {
    const j = JSON.parse(text) as Partial<SmartoCard> | null;
    if (!j || typeof j !== "object" || typeof j.view !== "string") return null;
    return {
      view: j.view,
      open: j.open,
      id: j.id ?? "",
      owner: j.owner === "business" ? "business" : "mine",
      name: j.name ?? "",
      title: j.title || j.name || "",
      gone: j.gone === true,
      to_change: j.to_change === true,
      parts: j.parts ?? [],
      can: j.can ?? [],
      count: j.count ?? 0,
      smartos: j.smartos ?? [],
    };
  } catch {
    return null;
  }
}

export type SmartoGroup = "account" | "phone" | "email" | "address";

/** The four things a Smarto shows as tiles. */
export const SMARTO_TILES: { group: SmartoGroup; what: string; icon: string; ask: string }[] = [
  { group: "account", what: "Account", icon: "bank", ask: "Their account" },
  { group: "phone", what: "Phone", icon: "phone", ask: "Their phone number" },
  { group: "email", what: "Email", icon: "mail", ask: "Their email" },
  { group: "address", what: "Address", icon: "place", ask: "Their address" },
];

/** "GTB ••5432": what a tile says of a part. A number by its label and its
 * last digits; an email or an address as it is. */
export function smartoPartWords(p: SmartoPart): string {
  const digits = /••\s?\d+/.exec(p.hint)?.[0];
  if ((p.group === "account" || p.group === "phone") && digits && p.label) return `${p.label} ${digits}`;
  return p.hint || p.label;
}

/** What each button does, and the sentence it starts: the words before the
 * caret and after it. Sent, it is read as when it is typed. */
export const SMARTO_ACTS: { act: string; label: string; icon: string; start: (name: string) => [string, string] }[] = [
  { act: "pay", label: "Pay", icon: "send", start: (n) => ["Send ₦", ` to @${n}`] },
  { act: "airtime", label: "Airtime", icon: "phone", start: (n) => ["Send ₦", ` airtime to @${n}`] },
  { act: "deliver", label: "Deliver", icon: "box", start: (n) => ["Deliver ", ` to @${n}`] },
  { act: "invoice", label: "Invoice", icon: "invoices", start: (n) => [`Invoice @${n} `, ""] },
];

export const thingsWords = (n: number) => (n === 1 ? "1 thing" : `${n} things`);

/** The hooked letters, which have no plain form under their marks. */
const HOOKED: Record<string, string> = { ɓ: "b", ɗ: "d", ƙ: "k", ƴ: "y", ŋ: "n" };

/** "Tunde Bello" is @tunde-bello, "Adébáyọ̀" @adebayo. */
export function smartoNameOf(title: string): string {
  const n = title
    .trim()
    .toLowerCase()
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .replace(/[ɓɗƙƴŋ]/g, (c) => HOOKED[c] ?? c)
    .replace(/^@/, "")
    .replace(/['’.]/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
  return n.slice(0, 32).replace(/-+$/, "");
}

/** What was typed for a tile: what is sent, and how the tile shows it. */
export interface SmartoDetail {
  body: Record<string, unknown>;
  shown: string;
}

/** A phone, an email or an address typed, or what is wrong with it. */
export function smartoDetail(group: Exclude<SmartoGroup, "account">, typed: string, area = ""): SmartoDetail | string {
  const words = typed.trim();
  if (group === "phone") {
    const digits = words.replace(/\D/g, "");
    if (digits.length < 10 || digits.length > 15) return "Type the whole phone number, like 0803 123 4567.";
    return { body: { kind: "person", details: { phone: words } }, shown: `••${digits.slice(-4)}` };
  }
  if (group === "email") {
    if (!/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(words)) return "Type the whole email, like tunde@bello.com.";
    return { body: { kind: "person", details: { email: words } }, shown: words };
  }
  if (!words) return "Type the street and number.";
  const a = area.trim();
  return { body: { kind: "place", details: a ? { line: words, area: a } : { line: words } }, shown: [words, a].filter(Boolean).join(", ") };
}

/** "/smarto …" as a whole message: Taskiem's own, whatever a tool is called. */
export const saysSmarto = (text: string) => /^\s*\/smartos?(\s|$)/i.test(text);

/** What was typed after "/smarto" before the caret; null when it is not
 * being typed. "/sm" is enough to offer it. */
export function smartoTyped(before: string): string | null {
  const m = /^\/(?:sm|sma|smar|smart|smarto|smartos)$|^\/smartos? ([^\n]*)$/i.exec(before);
  return m ? (m[1] ?? "") : null;
}

/** A saved thing's line without its title: what it holds. */
const holds = (s: Suggestion) => {
  const line = s.sub ?? "";
  const title = s.words ?? "";
  if (title && line.startsWith(`${title} · `)) return line.slice(title.length + 3);
  return line === title ? "" : line;
};

/** What "/smarto" offers: all of them and New Smarto, then the Smartos by
 * what was typed, the one by that very name first; after add, edit or
 * delete, the Smartos to do it to. Each is said in the chat as its `body`.
 * Nothing once a new one's details are being typed. */
export function smartoGroups(typed: string, saved: Suggestion[]): SuggestionGroup[] {
  const all = saved.filter((s) => s.savedKind === "smart");
  const m = /^(add|edit|delete|remove|new|open|show)(?:\s+(.*))?$/i.exec(typed.trimStart());
  const verb = m?.[1]?.toLowerCase() ?? "";
  if (verb === "new") return [];
  const rest = (verb ? (m?.[2] ?? "") : typed).trim().replace(/^@/, "").toLowerCase();
  const named = (say: string): Suggestion[] => {
    const got = suggest(all, rest, null);
    const exact = got.filter((s) => s.name.toLowerCase() === rest);
    return [...exact, ...got.filter((s) => !exact.includes(s))].slice(0, 5).map((s) => ({
      kind: "smarto",
      id: s.id,
      name: s.words || s.name,
      sub: [`@${s.name}`, holds(s)].filter(Boolean).join(" · "),
      body: `/smarto ${say ? `${say} ` : ""}${s.name}`,
    }));
  };
  if (verb) {
    const got = named(verb === "open" || verb === "show" ? "" : verb);
    const label = verb === "add" ? "Add to" : verb === "edit" ? "Change" : verb === "open" || verb === "show" ? "Open" : "Remove";
    return got.length > 0 ? [{ label, items: got }] : [];
  }
  const menu: Suggestion[] = [];
  if ("list".startsWith(rest)) menu.push({ kind: "smarto-list", id: "smarto-list", name: "Your Smartos", sub: "See everyone you have saved", body: "/smarto" });
  if ("new".startsWith(rest)) menu.push({ kind: "smarto-new", id: "smarto-new", name: "New Smarto", sub: "One name for everything about someone", body: "/smarto new" });
  const items = rest ? [...named(""), ...menu] : [...menu, ...named("")];
  return items.length > 0 ? [{ label: "Smarto", items }] : [];
}
