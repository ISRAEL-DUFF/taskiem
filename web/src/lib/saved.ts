import type { Suggestion } from "./mentions";
import { dateLabel } from "./invoices";

// Saved things (docs/spec/saved-objects.md; build plan S0, S1): a person's
// own and a business's saved accounts, people, places, texts and accounts
// with a provider, called up by @name. The server
// never sends an account number in full but to a reveal with a passkey;
// what is here words and checks what a person types before it is sent.

export interface SavedCheck {
  /** A bank account's name check; none for every other kind. */
  state: "checked" | "unchecked" | "none";
  account_name: string | null;
  via: string | null;
  at: string | null;
  /** Why it will not be checked until the account changes; null otherwise. */
  problem: string | null;
}

export interface SavedThing {
  id: string;
  owner: "mine" | "business";
  name: string;
  title: string;
  /** custom: one of the owner's own kinds (kind_id, kind_name). */
  kind: SavedKind | "custom" | "smart";
  kind_id?: string;
  kind_name?: string;
  /** A Smarto's parts (smart only), in its order. */
  parts?: SavedPart[];
  /** A made-up kind's values by field key, each sensitive one masked. */
  values?: Record<string, string>;
  /** A made-up kind's file fields: each file's name, type and size. */
  files?: Record<string, FileMeta>;
  hint: string;
  details: SavedDetails;
  check: SavedCheck;
  /** Sharing it shares what is sensitive, so the sender is asked first
   * (the server's rule, made-up kinds' sensitive fields included). */
  share_sensitive?: boolean;
  to_change: boolean;
  /** Your reminders on its dates, and how many there are in all. */
  reminders?: SavedReminder[];
  reminded?: number;
  created_at: string;
  updated_at: string;
}

/** A reminder set on a saved date; day is absent when the date is sealed. */
export interface SavedReminder {
  field: string;
  day?: string;
  yearly: boolean;
  days_before: number;
}

/** What removing it does, asked first: its name, and everybody's reminders. */
export function removeWords(x: Pick<SavedThing, "kind" | "reminded">): string {
  const n = x.reminded ?? 0;
  return [
    x.kind === "smart" ? "The things it holds stay saved under their own names." : "",
    n === 1 ? "The reminder on it ends." : n > 1 ? `The ${n} reminders on it end, for everyone who set one.` : "",
    "Its name is free to use again.",
  ]
    .filter(Boolean)
    .join(" ");
}

/** "Insurance due: 16 Jan 2027, every year". */
export const reminderWords = (r: SavedReminder) => `${r.field}: ${r.day ? dateLabel(r.day) : "on its day"}${r.yearly ? ", every year" : ""}`;

/** Whether typed finds a saved thing: by its title, @name or what it
 * holds; words after an @ by its name alone (the phone's savedFound). */
export function savedFound(x: SavedThing, typed: string): boolean {
  const q = typed.trim().toLowerCase();
  if (!q) return true;
  if (q.startsWith("@")) return x.name.includes(cleanName(q));
  return `${x.title}\n${x.name}\n${x.hint}`.toLowerCase().includes(q);
}

/** All that a saved person, place, text or bill holds, to read and copy.
 * A phone or an email shows only its end to those who may not change it,
 * as everywhere else. */
export function savedFacts(x: SavedThing): { label: string; words: string; copy: boolean }[] {
  if (x.kind === "smart" || x.kind === "custom" || x.kind === "bank_account" || x.kind === "file") return [];
  const out: { label: string; words: string; copy: boolean }[] = [];
  for (const f of KIND_FIELDS[x.kind]) {
    const v = String(x.details[f.key] ?? "").trim();
    if (!v) continue;
    if (!x.to_change && (f.key === "phone" || f.key === "email")) {
      const at = v.lastIndexOf("@");
      out.push({ label: f.label, words: f.key === "email" && at > 0 ? `${v.slice(0, 1)}•••${v.slice(at)}` : `••${v.slice(-4)}`, copy: false });
      continue;
    }
    out.push({ label: f.label, words: f.key === "birthday" && isDay(v) ? dateLabel(v) : v, copy: f.key !== "birthday" });
  }
  return out;
}

/** The kinds Taskiem knows (saved-objects §4.1), in the order the page
 * lists them. */
export type SavedKind = "bank_account" | "person" | "place" | "text" | "provider_account" | "file";

export const SAVED_KINDS: SavedKind[] = ["bank_account", "person", "place", "text", "provider_account", "file"];

/** Each kind's fields that are not sensitive (a bank account's number only
 * masked). */
export interface SavedDetails {
  bank_name?: string;
  bank_code?: string;
  code_from?: string;
  account_number?: string;
  note?: string;
  phone?: string;
  email?: string;
  address?: string;
  birthday?: string;
  line?: string;
  area?: string;
  landmark?: string;
  body?: string;
  type?: ProviderType;
  provider?: string;
  number?: string;
  name_on_it?: string;
  /** A file's: its id, name, type and size (GET …/saved/{id}/file). */
  file?: string;
  file_name?: string;
  file_type?: string;
  file_size?: number;
}

/** A saved file as lists name it. */
export interface FileMeta {
  file: string;
  name: string;
  type: string;
  size: number;
}

/** A size as people read it: 240 KB, 1.2 MB. */
export function sizeWords(n: number): string {
  if (n >= 1 << 20) return `${(n / (1 << 20)).toFixed(1)} MB`;
  if (n >= 1 << 10) return `${Math.round(n / (1 << 10))} KB`;
  return `${n} bytes`;
}

/** Where a saved thing's file is opened: its own, or a field's. */
export const savedFileURL = (owner: "mine" | "business", id: string, field?: string) =>
  `${owner === "mine" ? "/v1/me/saved" : "/v1/saved"}/${encodeURIComponent(id)}/file${field ? `?field=${encodeURIComponent(field)}` : ""}`;

export type ProviderType = "electricity" | "tv" | "phone" | "internet" | "water" | "school" | "other";

export const PROVIDER_TYPES: { value: ProviderType; label: string }[] = [
  { value: "electricity", label: "Electricity" },
  { value: "tv", label: "TV" },
  { value: "phone", label: "Phone" },
  { value: "internet", label: "Internet" },
  { value: "water", label: "Water" },
  { value: "school", label: "School" },
  { value: "other", label: "Another" },
];

/** A kind as a chooser offers it: "A person", "An account with a provider". */
export const kindChoice = (k: SavedKind) => (k === "provider_account" ? "An account with a provider" : KIND_WORDS[k].one.replace(/^a /, "A "));

/** A kind as a filter names its things, and as one is called. */
export const KIND_WORDS: Record<SavedKind, { many: string; one: string; icon: string }> = {
  bank_account: { many: "Accounts", one: "a bank account", icon: "money" },
  person: { many: "People", one: "a person", icon: "members" },
  place: { many: "Places", one: "a place", icon: "place" },
  text: { many: "Texts", one: "a text", icon: "note" },
  file: { many: "Files", one: "a photo or document", icon: "file" },
  provider_account: { many: "Bills", one: "an account with a provider", icon: "invoices" },
};

/** A Smarto (docs/spec/saved-smart-objects.md): a saved thing of kind
 * smart, holding no details, only parts: others of the same owner's saved
 * things, each with a short label, one of each kind the main one. */
export const SMART_WORDS = { many: "Smartos", one: "a Smarto", icon: "box" };

export interface SavedPart {
  id: string;
  name: string;
  title: string;
  kind: string;
  /** The part's own masked hint ("Guaranty Trust Bank ••6789"). */
  hint: string;
  label: string;
  main: boolean;
}

/** A part as PUT …/parts takes it. */
export interface SavedPartIn {
  id: string;
  label?: string;
  main?: boolean;
}

/** What saving under a taken name offers: to group the new thing with
 * what has the name, under it, each keeping a name of its own. */
export interface GroupOffer {
  name: string;
  holder: SavedThing;
  /** The holder's label and new name, when it is no Smarto yet. */
  holder_label?: string;
  holder_name?: string;
  /** The holder's parts, when it is a Smarto already. */
  parts?: SavedPart[];
  new_label: string;
  new_name: string;
}

/** A Smarto left with one part: the part may take its name back. */
export interface NameBack {
  smart?: string;
  part: string;
  name: string;
}

/** The group offer a refused save carries, if any. */
export function groupOfferOf(e: unknown): GroupOffer | null {
  if (!(e && typeof e === "object" && "status" in e && "body" in e)) return null;
  const x = e as { status: number; body: Record<string, unknown> };
  const o = x.body?.group_offer as GroupOffer | undefined;
  return x.status === 409 && o && typeof o.name === "string" && o.holder ? o : null;
}

/** What a thing is, in a few words: its title and masked hint. */
export const thingLine = (x: { title: string; hint: string }) => (x.hint ? `${x.title} (${x.hint})` : x.title);

/** The group offer in words: the question, why, and what each will be
 * called once grouped. */
export function groupOfferWords(o: GroupOffer, title: string, kind = ""): { title: string; body: string; names: { name: string; what: string; kind: string }[] } {
  const smart = o.holder.kind === "smart";
  const added = { name: `@${o.new_name}`, what: `${title}, as ${o.new_label}`, kind };
  if (smart) {
    return {
      title: `Add it to @${o.name}?`,
      body: `@${o.name} already holds ${(o.parts ?? []).map((p) => p.label).join(", ") || "other things"}. Each keeps a name of its own:`,
      names: [...(o.parts ?? []).map((p) => ({ name: `@${p.name}`, what: `${p.title}, as ${p.label}`, kind: p.kind })), added],
    };
  }
  return {
    title: `Group them under @${o.name}?`,
    body: `@${o.name} is taken by ${thingLine(o.holder)}. Each keeps a name of its own:`,
    names: [{ name: `@${o.holder_name ?? o.name}`, what: `${o.holder.title}, as ${o.holder_label ?? ""}`, kind: o.holder.kind }, added],
  };
}

/** A Smarto's parts as PUT …/parts takes them. */
export const partsIn = (ps: SavedPart[]): SavedPartIn[] => ps.map((p) => ({ id: p.id, label: p.label, main: p.main }));

/** The parts with id made the main one of its kind. */
export function partsMain(ps: SavedPart[], id: string): SavedPartIn[] {
  const kind = ps.find((p) => p.id === id)?.kind;
  return ps.map((p) => ({ id: p.id, label: p.label, main: p.kind === kind ? p.id === id : p.main }));
}

/** The parts without id: the first left of its kind is main when it was. */
export function partsWithout(ps: SavedPart[], id: string): SavedPartIn[] {
  const gone = ps.find((p) => p.id === id);
  const left = ps.filter((p) => p.id !== id);
  const heir = gone?.main ? left.find((p) => p.kind === gone.kind) : undefined;
  return left.map((p) => ({ id: p.id, label: p.label, main: p.main || p === heir }));
}

/** The parts with id's label changed. */
export const partsLabelled = (ps: SavedPart[], id: string, label: string): SavedPartIn[] =>
  ps.map((p) => ({ id: p.id, label: p.id === id ? label.trim().replace(/\s+/g, " ") : p.label, main: p.main }));

/** What is wrong with a label typed, if anything. */
export function labelProblem(typed: string): string | null {
  const l = typed.trim();
  if (!l) return "Give it a label, like GTB or home.";
  if ([...l].length > 20) return "A label is 20 letters at most.";
  return null;
}

/** The parts as a Smarto's sheet lists them: by kind, as the page lists
 * kinds, each kind's in their order. */
export function partsByKind(ps: SavedPart[]): SavedPart[] {
  const at = (k: string) => {
    const i = SAVED_KINDS.indexOf(k as SavedKind);
    return i < 0 ? SAVED_KINDS.length : i;
  };
  return ps
    .map((p, i) => ({ p, i }))
    .sort((a, b) => at(a.p.kind) - at(b.p.kind) || a.i - b.i)
    .map((x) => x.p);
}

/** The name-back question: one part left in a Smarto. */
export const nameBackQuestion = (part: string, name: string) => `Only @${part} is left in @${name}. Give it the name @${name} back?`;

/** The fields a form for kind offers, other than the bank account's, each
 * with its label and hint, in order. */
export const KIND_FIELDS: Record<Exclude<SavedKind, "bank_account">, { key: keyof SavedDetails; label: string; hint?: string; need?: string; long?: boolean }[]> = {
  person: [
    { key: "phone", label: "Phone", hint: "Optional." },
    { key: "email", label: "Email", hint: "Optional." },
    { key: "address", label: "Address", hint: "Optional." },
    { key: "birthday", label: "Birthday", hint: "Optional, like 1970-03-21." },
  ],
  place: [
    { key: "line", label: "Street and number", need: "Give the place its street and number." },
    { key: "area", label: "Area", hint: "Optional. Such as Yaba." },
    { key: "landmark", label: "Landmark", hint: "Optional. Something a rider can find." },
    { key: "phone", label: "Phone for the rider", hint: "Optional." },
  ],
  text: [{ key: "body", label: "The text", hint: "Up to 4,000 characters. It goes into your message to change before sending.", need: "Write the text.", long: true }],
  // A file has its own sheet (FileSheet): the file itself, then a title.
  file: [],
  provider_account: [
    { key: "provider", label: "Provider", hint: "Such as Ikeja Electric, DSTV or MTN.", need: "Give the provider's name, like Ikeja Electric or DSTV." },
    { key: "number", label: "Number with them", hint: "A meter, smartcard, phone or student number.", need: "Give the number you have with them." },
    { key: "name_on_it", label: "Name on the account", hint: "Optional." },
  ],
};

/** What is wrong with a form's details for kind, or null. */
export function detailsProblem(kind: Exclude<SavedKind, "bank_account">, d: SavedDetails): string | null {
  for (const f of KIND_FIELDS[kind]) {
    if (f.need && !String(d[f.key] ?? "").trim()) return f.need;
  }
  if (kind === "provider_account" && !d.type) return "Choose what the provider is.";
  if (kind === "text" && (d.body ?? "").length > 4000) return "A text is up to 4,000 characters.";
  return null;
}

/** A field of a kind the owner makes (saved objects S1, part 5). */
export type FieldType = "text" | "number" | "money" | "date" | "phone" | "email" | "choice" | "place" | "bank_account" | "file";

export interface KindField {
  /** Made from the label once by the server, then kept. */
  key?: string;
  label: string;
  type: FieldType;
  required?: boolean;
  /** Sealed, masked in lists, shown in full only with a passkey. */
  sensitive?: boolean;
  /** Kept out of every card. */
  never_share?: boolean;
  options?: string[];
}

/** A kind the owner made: "Car", its fields, how many things are of it. */
export interface MadeKind {
  id: string;
  name: string;
  fields: KindField[];
  count: number;
}

export interface KindList {
  kinds: MadeKind[];
  starters: { name: string; fields: KindField[] }[];
  limit: number;
  to_change: boolean;
}

export const FIELD_TYPES: { value: FieldType; label: string }[] = [
  { value: "text", label: "Words" },
  { value: "number", label: "A number" },
  { value: "money", label: "Money (₦)" },
  { value: "date", label: "A date" },
  { value: "phone", label: "A phone" },
  { value: "email", label: "An email" },
  { value: "choice", label: "A choice from a list" },
  { value: "place", label: "A place (an address)" },
  { value: "bank_account", label: "A bank account" },
  { value: "file", label: "A photo or document" },
];

/** The kinds a person's own or a business's are made at. */
export const savedKindsBase = (mine: boolean) => (mine ? "/v1/me/saved-kinds" : "/v1/saved-kinds");

/** A value as a person reads it: money as naira, a date as a day; a
 * sensitive one as the server masked it. */
export function shownValue(f: KindField, v: string): string {
  if (v.startsWith("••")) return v;
  if (f.type === "money") {
    const [whole, frac] = v.split(".");
    return `₦${(whole ?? "").replace(/\B(?=(\d{3})+(?!\d))/g, ",")}${frac ? `.${frac}` : ""}`;
  }
  if (f.type === "date" && /^\d{4}-\d{2}-\d{2}$/.test(v)) {
    return new Date(`${v}T00:00:00`).toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" });
  }
  return v;
}

/** What is wrong with a made-up kind's values in a form, or null: each
 * required field filled (a sensitive one kept as it was counts). */
export function valuesProblem(fields: KindField[], v: Record<string, string>, had: Record<string, string> = {}): string | null {
  for (const f of fields) {
    if (f.required && !(v[f.key ?? ""] ?? "").trim() && !had[f.key ?? ""]) return `${f.label} is needed.`;
  }
  return null;
}

/** What is wrong with a kind in its form, or null. */
export function kindProblem(name: string, fields: KindField[]): string | null {
  if (!name.trim()) return "Give the kind a name, such as Car or Generator.";
  if (fields.length === 0) return "Give the kind at least one field.";
  if (fields.length > 30) return "A kind has up to 30 fields.";
  const seen = new Set<string>();
  for (const f of fields) {
    const l = f.label.trim().toLowerCase();
    if (!l) return "Give each field a label.";
    if (seen.has(l)) return `Two fields are called ${f.label.trim()}: give each its own label.`;
    seen.add(l);
    if (f.type === "choice" && (f.options ?? []).filter((o) => o.trim()).length < 2) return `Give ${f.label.trim()} at least 2 choices.`;
  }
  return null;
}

export interface SavedList {
  saved: SavedThing[];
  limit: number;
  can_check?: boolean;
}

export interface Bank {
  code: string;
  name: string;
  /** For an account number (GET /v1/payments/banks?account=): its check
   * digit fits this bank's code, so it could be with this bank. */
  likely?: boolean;
}

export interface BankList {
  banks: Bank[];
  from: string;
}

export interface SavedProvider {
  connected: { channel: string; name: string; wallet: boolean } | null;
  owner: boolean;
  wallet?: { available: boolean; plan: boolean; plan_note?: string };
  providers?: { id: string; name: string }[];
  words?: string;
}

/** The API's base for one owner's saved things. */
export const savedBase = (mine: boolean) => (mine ? "/v1/me/saved" : "/v1/saved");

/** A name as the person types it, as the server keeps it: no @,
 * lowercase, spaces as "-". */
export function cleanName(typed: string): string {
  return typed
    .trim()
    .toLowerCase()
    .replace(/^@/, "")
    .replace(/[\s_]+/g, "-");
}

/** What is wrong with a typed name, in plain words, or null. */
export function nameProblem(typed: string): string | null {
  const n = cleanName(typed);
  if (!n) return "Give it a short name to call it up by, like @mum or @bayo.";
  if (n.length < 2 || n.length > 32) return "A name is 2 to 32 letters or numbers, like @mum or @bola-stores.";
  if (!/^[a-z0-9][a-z0-9-]*[a-z0-9]$/.test(n) || n.includes("--")) return 'A name uses only letters, numbers and "-" between them, like @bola-stores.';
  return null;
}

/** An account number as typed, without spaces, dots or dashes. */
export const cleanNumber = (typed: string) => typed.replace(/[\s.-]/g, "");

/** What is wrong with a typed account number, or null. */
export function numberProblem(typed: string): string | null {
  return /^\d{10}$/.test(cleanNumber(typed)) ? null : "An account number is 10 digits.";
}

/** The line under a saved account's title: its @name, bank and masked
 * number ("@bayo · GTBank ••6789"). */
export const savedSub = (x: SavedThing | SavedPart) => (x.hint ? `@${x.name} · ${x.hint}` : `@${x.name}`);

/** What a row says of the bank's name for the account. */
export function checkLine(x: SavedThing): { words: string; tone: "ok" | "warn" } {
  if (x.check.state === "checked" && x.check.account_name) return { words: `Bank's name: ${x.check.account_name}`, tone: "ok" };
  if (x.check.problem) return { words: x.check.problem, tone: "warn" };
  return { words: "Name not checked yet", tone: "warn" };
}

/** A bank's name as searched: lowercase, without "Bank", "PLC" or
 * punctuation, so "gtb", "guaranty" and "Guaranty Trust" all find it. */
const bankWords = (s: string) =>
  s
    .toLowerCase()
    .split(/[^a-z0-9]+/)
    .filter((w) => w && !["bank", "plc", "limited", "ltd", "of", "for"].includes(w));

/** The banks whose name has every word typed at the start of one of its
 * words (or, three letters or more, within the whole name run together,
 * for "gtbank"), the chosen one
 * always kept so the picker still shows it. Empty search: all of them. */
export function filterBanks(banks: Bank[], typed: string, chosen = ""): Bank[] {
  const want = bankWords(typed);
  if (want.length === 0) return banks;
  return banks.filter((b) => {
    if (bankValue(b) === chosen) return true;
    const words = bankWords(b.name);
    const joined = b.name.toLowerCase().replace(/[^a-z0-9]/g, "");
    // Within the name run together only for three letters or more, so
    // "fi" finds First, not Microfinance.
    return want.every((w) => words.some((x) => x.startsWith(w)) || (w.length >= 3 && joined.includes(w)));
  });
}

/** The banks a list offers a search for: lists longer than this. */
export const BANK_SEARCH_FROM = 8;

/** The bank chosen in a picker, as its value: the code when the list has
 * codes, else the name. */
export const bankValue = (b: Bank) => (b.code ? `c:${b.code}` : `n:${b.name}`);

/** The fields a chosen bank sends: its name, and its code with the list it
 * came from when it has one. */
export function bankFields(list: BankList | undefined, value: string): { bank_name: string; bank_code?: string; code_from?: string } | null {
  if (!list) return null;
  const b = list.banks.find((x) => bankValue(x) === value);
  if (!b) return null;
  return b.code ? { bank_name: b.name, bank_code: b.code, code_from: list.from } : { bank_name: b.name };
}

/** The picker's value for a saved account's bank in a list: by its code
 * when it came from this list, else by name (case and "Bank"/"PLC" set
 * aside); "" when the list does not have it. */
export function bankValueOf(list: BankList | undefined, d: SavedThing["details"]): string {
  if (!list) return "";
  if (d.bank_code && d.code_from === list.from) {
    const b = list.banks.find((x) => x.code === d.bank_code);
    if (b) return bankValue(b);
  }
  const key = (s: string) =>
    s
      .toLowerCase()
      .split(/[^a-z0-9]+/)
      .filter((w) => w && !["bank", "plc", "limited", "ltd"].includes(w))
      .join(" ");
  const b = list.banks.find((x) => key(x.name) === key(d.bank_name ?? ""));
  return b ? bankValue(b) : "";
}

/** The words for where names are checked: the connection, or why not. */
export function providerLine(p: SavedProvider | undefined): string | null {
  if (!p) return null;
  if (p.connected) return `Names are checked with the bank through ${p.connected.wallet ? "your Taskiem wallet" : p.connected.name}.`;
  return null;
}

/** Whether the step to connect a payments account is shown: to an owner
 * of a business with none. */
export const showConnectStep = (p: SavedProvider | undefined) => !!p && !p.connected && p.owner;

/** A saved thing's icon by its kind. */
export const savedIcon = (kind?: string) => (kind === "smart" ? SMART_WORDS.icon : (KIND_WORDS[kind as SavedKind]?.icon ?? "note"));

/** The picker's suggestions for saved things (saved objects S1): the
 * person's own first, then the business's, each by its @name with its
 * title and hint under it; a text carries its words. Texts only where
 * nothing else can be shared yet (every chat but Taskiem's: other kinds go
 * as cards, later). */
export function savedSuggestions(mine: SavedThing[], business: SavedThing[], textsOnly: boolean): Suggestion[] {
  const all = [...mine, ...business].filter((x) => !textsOnly || x.kind === "text");
  // Two of one name (one's own and the business's): each says whose.
  const twice = new Set(all.filter((x, i) => all.findIndex((y) => y.name === x.name) !== i).map((x) => x.name));
  return all.map((x) => ({
    kind: "saved" as const,
    id: x.id,
    name: x.name,
    sub: [x.title, x.hint, twice.has(x.name) ? (x.owner === "mine" ? "Yours" : "The business's") : ""].filter(Boolean).join(" · "),
    words: x.title,
    savedKind: x.kind,
    savedOwner: x.owner,
    savedSensitive: savedSensitive(x),
    savedFile: x.kind === "file" && x.details.file ? { name: x.details.file_name ?? x.name, type: x.details.file_type ?? "" } : undefined,
    body: x.kind === "text" ? (x.details.body ?? "") : undefined,
    parts: x.kind === "smart" && !textsOnly ? smartPartPicks(x) : undefined,
  }));
}

/** A Smarto's parts as the picker offers them under it: each by its own
 * @name, its label and masked hint under it ("GTB · Guaranty Trust Bank
 * ••6789"), the main one of its kind said. Picked, a part is written as
 * the Smarto's name with its label after it ("@adeyemi opay"), as the
 * server reads a part; one with no label by its own name. */
export function smartPartPicks(x: Pick<SavedThing, "owner" | "name" | "parts">): Suggestion[] {
  return partsByKind(x.parts ?? []).map((p) => ({
    kind: "saved" as const,
    id: p.id,
    name: p.name,
    said: (p.label || "").trim() ? `${x.name} ${p.label.trim().toLowerCase()}` : undefined,
    sub: [p.label, p.hint, p.main ? "Main" : ""].filter(Boolean).join(" · "),
    words: p.title,
    savedKind: p.kind,
    savedOwner: x.owner,
    // A part's details are not in the list: an account, a person or a
    // place is asked about before it is shared.
    savedSensitive: p.kind === "bank_account" || p.kind === "person" || p.kind === "place",
  }));
}

/** Whether sharing x asks first: the server's share_sensitive when it
 * says; else saved.MakeCard's rule (an account's number, a person's phone
 * or email, a place's phone). */
export function savedSensitive(x: Pick<SavedThing, "kind" | "details"> & { share_sensitive?: boolean }): boolean {
  if (x.share_sensitive !== undefined) return x.share_sensitive;
  const d = x.details;
  if (x.kind === "bank_account") return true;
  if (x.kind === "person") return !!(d.phone || d.email);
  if (x.kind === "place") return !!d.phone;
  return false;
}

/** The server's question before sharing what is sensitive (shareQuestion):
 * "Share Mum's account details with Bola Stores?". */
export function shareQuestion(s: { words?: string; name: string; savedKind?: string }, to: string): string {
  const what = s.savedKind === "bank_account" ? "account details" : s.savedKind === "person" || s.savedKind === "place" ? "phone number and details" : "details";
  return `Share ${s.words || s.name}'s ${what} with ${to || "them"}?`;
}

/** A saved thing shared in a chat (saved objects S1, part 3; the server's
 * saved.Card): a copy of it as it was sent, its lines to copy, and its
 * fields for Save this. */
export interface SavedCard {
  kind: SavedKind | "custom";
  /** A made-up kind's name ("Car"). */
  kind_name?: string;
  title: string;
  /** The sender's @name for it. */
  name: string;
  /** sensitive: the line holds what is sensitive; its sender sees it
   * masked. */
  lines: { label: string; value: string; sensitive?: boolean }[];
  details: SavedDetails;
  sensitive: boolean;
}

/** A saved thing a message shares (POST …/messages {card: {type: saved,
 * saved}}): one's own or the business's; confirm says yes to sharing what
 * is sensitive in it, asked first by a 409 confirm_share. */
export interface SavedShare {
  id: string;
  owner: "mine" | "business";
  confirm?: boolean;
}

/** A card's line under its title, folded: its kind and first detail
 * ("Bank account · Guaranty Trust Bank"). */
export function cardSub(c: SavedCard): string {
  const kind = c.kind === "custom" ? (c.kind_name ?? "a saved thing") : (KIND_WORDS[c.kind]?.one ?? "a saved thing");
  return [kind.charAt(0).toUpperCase() + kind.slice(1), c.lines[0]?.label === "Text" ? "" : c.lines[0]?.value].filter(Boolean).join(" · ");
}

/** A saved place as one address line, as a form's Address takes it
 * (saved objects §6.4): "12 Allen Avenue, Ikeja (by the blue gate)". */
export function placeAddress(d: Pick<SavedDetails, "line" | "area" | "landmark">): string {
  const line = [d.line, d.area]
    .map((s) => (s ?? "").trim())
    .filter(Boolean)
    .join(", ");
  const landmark = (d.landmark ?? "").trim();
  return landmark ? (line ? `${line} (${landmark})` : landmark) : line;
}

/** A saved place as one address line of at most max letters: the landmark
 * left out to fit, then the area, and only then the line cut; with a short
 * hint that says what was left out ("" when it all fits). */
export function placeAddressFit(d: Pick<SavedDetails, "line" | "area" | "landmark">, max: number): { address: string; hint: string } {
  const whole = placeAddress(d);
  if (whole.length <= max) return { address: whole, hint: "" };
  const noLandmark = placeAddress({ line: d.line, area: d.area });
  if (noLandmark && noLandmark.length <= max) return { address: noLandmark, hint: "The landmark was left out to fit." };
  const line = (d.line ?? "").trim();
  if (line && line.length <= max) return { address: line, hint: "The area and landmark were left out to fit." };
  return { address: (line || whole).slice(0, max), hint: `The address was cut to ${max} letters to fit: check it.` };
}

/** What a saved person fills in a customer's fields: the name from its
 * title, its phone and email, empty when it has none, so a pick replaces
 * the whole customer and nothing of one picked before is left. The full
 * phone and email are in details; a business's list masks only the hint. */
export function personFill(x: Pick<SavedThing, "title" | "details">): { name: string; phone: string; email: string } {
  return { name: x.title, phone: (x.details.phone ?? "").trim(), email: (x.details.email ?? "").trim() };
}

/** A saved person's or place's phone, whole, or "" (none, or masked). */
export function savedPhone(x: Pick<SavedThing, "kind" | "details">): string {
  if (x.kind !== "person" && x.kind !== "place") return "";
  const p = (x.details.phone ?? "").trim();
  return p.includes("•") ? "" : p;
}

/** One date saved on a thing, as a Saved button offers it: a person's
 * birthday, or a date field of one of the owner's own kinds. */
export interface SavedDate {
  key: string;
  thing: SavedThing;
  label: string;
  /** YYYY-MM-DD. */
  date: string;
}

const isDay = (v: string) => /^\d{4}-\d{2}-\d{2}$/.test(v);

/** A birthday's next day from today (today itself included), as the app
 * and the chat's reminders offer it: "1970-03-21" is 21 March this year or
 * next; 29 February is 1 March in a year without it. */
export function nextBirthday(day: string, today: Date = new Date()): string {
  const [, m = 1, d = 1] = day.split("-").map(Number);
  const pad = (n: number) => String(n).padStart(2, "0");
  const at = (y: number) => {
    const t = new Date(y, m - 1, d);
    return `${t.getFullYear()}-${pad(t.getMonth() + 1)}-${pad(t.getDate())}`;
  };
  const now = `${today.getFullYear()}-${pad(today.getMonth() + 1)}-${pad(today.getDate())}`;
  const mine = at(today.getFullYear());
  return mine >= now ? mine : at(today.getFullYear() + 1);
}

/** The dates saved on things, in the things' order: a person's birthday
 * (its next day), and each date field of a kind the owner made (kinds give
 * the fields' types). A sensitive date is masked in lists and cannot be
 * used, so it is left out, as is anything that is not a whole day. */
export function savedDates(things: SavedThing[], kinds: MadeKind[], today: Date = new Date()): SavedDate[] {
  const out: SavedDate[] = [];
  for (const x of things) {
    if (x.kind === "person") {
      const b = (x.details.birthday ?? "").trim();
      if (isDay(b)) out.push({ key: `${x.id}:birthday`, thing: x, label: "Birthday", date: nextBirthday(b, today) });
    } else if (x.kind === "custom") {
      const kind = kinds.find((k) => k.id === x.kind_id);
      for (const f of kind?.fields ?? []) {
        const v = (x.values?.[f.key ?? ""] ?? "").trim();
        if (f.type !== "date" || f.sensitive || f.never_share || !f.key || !isDay(v)) continue;
        out.push({ key: `${x.id}:${f.key}`, thing: x, label: f.label, date: v });
      }
    }
  }
  return out;
}

/** A saved date's line in a list: "@car · Insurance due · 3 Mar 2027". */
export const savedDateSub = (d: SavedDate) => `@${d.thing.name} · ${d.label} · ${dateLabel(d.date)}`;

/** The code, in a list of banks with codes (a select by code), of the bank
 * a saved account names: by its name (case and "Bank"/"PLC" set aside),
 * else by its code; "" when the list does not have it. */
export function bankCodeFor(banks: { code: string; name: string }[], d: Pick<SavedDetails, "bank_name" | "bank_code">): string {
  const key = (s: string) =>
    s
      .toLowerCase()
      .split(/[^a-z0-9]+/)
      .filter((w) => w && !["bank", "plc", "limited", "ltd"].includes(w))
      .join(" ");
  const name = key(d.bank_name ?? "");
  const byName = name ? banks.find((b) => key(b.name) === name) : undefined;
  if (byName) return byName.code;
  return d.bank_code ? (banks.find((b) => b.code === d.bank_code)?.code ?? "") : "";
}

/** Why a saved account's number was not filled, in a few words: no
 * passkey to show it with, or none used. */
export function revealProblem(e: unknown): string {
  const x = e as { body?: Record<string, unknown>; name?: string; message?: string } | null;
  if (x?.body?.no_business) return "Type the account number: showing a saved one in full needs a passkey, which an account in no business cannot add yet.";
  if (x?.body?.no_passkey) return "Add a passkey to use a saved account here.";
  if (x?.name === "NotAllowedError" || x?.name === "AbortError" || x?.message === "No passkey was used") return "No passkey was used: type the account number.";
  return "The account number could not be filled: type it.";
}

// --- saving after an action (saved objects S3, §9.3: after a new
// customer's first order, after a delivery to a new address): offered once,
// quietly, saved with one click; suggested, never done for them. As the
// app does it (mobile/lib/chat/save_after.dart).

/** A name made from a title, as the server makes one (saved.NameFor):
 * accents dropped ("Ọlá" → ola), lowercase ASCII letters and digits, every
 * other run one "-", at most 32; "" when shorter than 2 ("Bola Ade" →
 * bola-ade). */
export function savedNameFor(title: string): string {
  const n = title
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 32)
    .replace(/-+$/, "");
  return n.length < 2 ? "" : n;
}

/** The longest street line a saved place takes (the server's limit; a
 * typed address may be up to 300). */
export const PLACE_LINE_MAX = 200;

/** An address cut to max to be a place's line: at the last space (or
 * ",") before max, so no word is cut in two; whole when it fits. */
export function placeLine(address: string, max = PLACE_LINE_MAX): string {
  const a = address.trim();
  if (a.length <= max) return a;
  const head = a.slice(0, max + 1);
  const at = Math.max(head.lastIndexOf(" "), head.lastIndexOf(","));
  return (at > 0 ? head.slice(0, at) : a.slice(0, max)).replace(/[\s,;]+$/, "");
}

/** A typed address as a place's title: its first part ("12 Admiralty Way"
 * of "12 Admiralty Way, Lekki"), else "Delivery place". */
export function placeTitleFor(address: string): string {
  const first = (address.split(/[,\n(]/)[0] ?? "").trim();
  if (!first || !savedNameFor(first)) return "Delivery place";
  return first.length > 60 ? first.slice(0, 60).trimEnd() : first;
}

/** A place offered to save: the address and phone saved, its title and
 * @name. */
export interface PlaceOffer {
  address: string;
  phone: string;
  title: string;
  name: string;
}

/** The offer after an address is saved as where something is delivered:
 * one typed (not a saved place's, unless changed after it was picked), new
 * (not the one there before), for whoever may manage saved things; null
 * otherwise. */
export function placeOffer(o: { address: string; phone: string; was: string; picked?: string; may: boolean }): PlaceOffer | null {
  const address = o.address.trim();
  if (!address || !o.may || address === o.was.trim() || (o.picked !== undefined && address === o.picked.trim())) return null;
  const title = placeTitleFor(address);
  const name = savedNameFor(title);
  if (!name) return null;
  return { address, phone: o.phone.trim(), title, name };
}

/** The body a place offered is saved with (POST /v1/saved). */
export const placeBody = (o: PlaceOffer, name = o.name) => ({
  name,
  title: o.title,
  kind: "place" as const,
  details: o.phone ? { line: placeLine(o.address), phone: o.phone } : { line: placeLine(o.address) },
});

/** Why saving after an action was refused (409s from POST /v1/saved and
 * …/orders/{reference}/save-customer), as the offer answers it: taken and
 * name_needed ask for a name (the second with the field empty), gone hides
 * the offer and says the server's words, saved_already says what it was
 * saved as; null for any other error, shown with the offer kept. */
export type SaveRefusal = { kind: "taken" } | { kind: "name_needed" } | { kind: "gone"; message: string } | { kind: "saved_already"; name: string };

export function saveRefusal(e: unknown): SaveRefusal | null {
  const x = e as { status?: number; body?: Record<string, unknown>; message?: string } | null;
  if (x?.status !== 409) return null;
  const b = x.body ?? {};
  if (b.name_taken) return { kind: "taken" };
  if (b.name_needed || b.code === "name_needed") return { kind: "name_needed" };
  if (b.code === "saved_already" && typeof b.saved_as === "string" && b.saved_as) return { kind: "saved_already", name: b.saved_as };
  if (b.code === "not_a_customer" || b.code === "nothing_to_save") return { kind: "gone", message: x.message || "There is nothing of theirs to save." };
  return null;
}

/** The offer on a new customer's first order to save them among the
 * business's saved people: its words and the @name it is saved by ("" for
 * the server's own, when their name is hidden or none fits); null for a
 * repeat customer, one saved already, a linked business's order, or one who
 * may not manage saved things and see personal data (may). */
export function customerOffer(o: {
  customerOrders?: number;
  customerSaved?: string;
  kind: string;
  may: boolean;
  /** The customer's name as shown (masked "N•••" until revealed). */
  name: string;
}): { title: string; sub: string; name: string } | null {
  if (o.customerOrders !== 1 || (o.customerSaved ?? "") !== "" || o.kind === "trade" || !o.may) return null;
  const shown = o.name.trim();
  if (!shown) return null;
  const known = !shown.includes("•••");
  const name = known ? savedNameFor(shown) : "";
  return {
    title: known ? `Save ${shown} for next time` : "Save this customer for next time",
    sub: name ? `As @${name}, with their phone, email and address` : "Among your saved people, with their phone, email and address",
    name,
  };
}

/** Whether a session has saved things of the person's own to show
 * (GET /v1/me/saved): a person signed in as themselves, not a field agent
 * working in a business nor a gate session. */
export function ownSavedShown(
  me: { user?: unknown; field_agent?: boolean; gate_only?: boolean } | null | undefined,
  agentSession: unknown,
): boolean {
  return !!me?.user && !me.field_agent && !me.gate_only && !agentSession;
}
