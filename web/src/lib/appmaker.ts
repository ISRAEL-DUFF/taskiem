import type { JSONSchema } from "../api";
import type { FieldSchema } from "./forms";
import type { AppAnswer, AppFull, AppCard, AppHelp } from "./bizapps";
import type { AppPlan } from "./apprepeat";
import type { PinKey } from "./lockpin";

// Your app (docs/spec/business-apps.md §8, §9.7): a business's own /name in
// people's Taskiem chat, as the business makes it (/v1/app…,
// api/business_app.go). The document is the business's; what is wrong with
// it comes from the server, in sentences.

export interface AppDocCommand {
  name: string;
  title?: string;
  about: string;
  says?: string[];
  input?: JSONSchema;
  answers_at_once?: boolean;
  workflow?: string;
  /** The repeated payment it offers, in place of an answer. */
  plan?: string;
}

/** The document, app/v1 (engine/bizapps/doc.go). */
export interface AppDoc {
  app: string;
  handle: string;
  name: string;
  about: string;
  colour?: string;
  sees?: string[];
  /** Who can add it: "people", "businesses"; neither named, people. */
  for?: string[];
  connection?: { url: string; test_url?: string };
  home?: { command: string };
  commands: AppDocCommand[];
  /** The company checks a PIN of its own: a phone locks it with this key. */
  pin?: { why: string; digits: number; key: PinKey; forgot?: { command?: string; link?: string } };
  /** People may have an account with the company already, and bring it. */
  accounts?: boolean;
  /** It may ask people to pay, into the business's own Taskiem wallet. */
  pays?: boolean;
  /** The repeated payments it offers. */
  plans?: AppPlan[];
  on?: { added?: boolean; removed?: boolean };
  help?: AppHelp;
}

export interface AppProblem {
  path: string;
  message: string;
}
export interface AppVersion {
  version: number;
  state: string;
  why?: string[];
  published_at: string;
  note?: string | null;
  /** What it is called in this version, which the draft may have changed. */
  handle?: string;
  name?: string;
}
export interface AppTool {
  id: string;
  name: string;
  command: string;
  about?: string;
  reads: boolean;
  problem?: string;
}
export interface AppConnection {
  key_hint: string;
  key_at: string;
  next_hint?: string | null;
  next_at?: string | null;
  fails: number;
  failing_since?: string | null;
  last_ok_at?: string | null;
  trouble?: string | null;
}

/** GET /v1/app. */
export interface BizApp {
  /** none, draft, live, paused or closed. */
  status: string;
  rev: number;
  document: AppDoc | null;
  problems: AppProblem[];
  /** The draft is not what is live, or waits. */
  changed: boolean;
  live?: AppVersion;
  waiting?: AppVersion;
  refused?: AppVersion;
  /** The version some people have before the rest, and who: half, some or team. */
  some?: AppVersion;
  some_to?: string;
  /** The last day it answers. */
  closes_on?: string;
  /** The business's chats with people offer it. */
  in_chats?: boolean;
  /** People may use it in Taskiem's chat on WhatsApp. */
  on_whatsapp?: boolean;
  connection?: AppConnection;
  /** Nobody can pay in it until its system answers for what was paid. */
  not_confirming?: { since: string; unanswered: number; stops_at?: string };
  checked_as?: string | null;
  checked_at?: string | null;
  stopped_at?: string | null;
  stopped_note?: string | null;
  hosts: string[];
  tools: AppTool[];
  people: number;
  plan_ok: boolean;
  colours: string[];
  sees: string[];
  can_publish: boolean;
  /** They may see one person's repeated payments, price them and end them. */
  can_answer?: boolean;
  /** Its file in Git, when it is kept there. */
  git?: { path: string; repo: string };
}

export interface AppTried {
  what: string;
  ok: boolean;
  problem?: string;
  took_ms?: number;
  /** What a customer it does not know was shown, in a few words. */
  got?: string;
}

/** What POST /v1/app/try did. */
export interface AppTry {
  request: string;
  address: string;
  sent: unknown;
  status: number;
  took_ms: number;
  got: string;
  answer?: AppAnswer;
  /** The longer one, asked for with full. */
  full?: AppFull;
  sorry?: { text?: string; buttons?: AppAnswer["buttons"] };
  /** What it asked for in place of an answer: a question, its PIN, time, or an account. */
  more?: { ask?: { text: string; field?: { choices?: NonNullable<AppCard["ask"]>["choices"] } }; pin?: { for?: string }; wait?: { text: string }; link?: boolean; pay?: { amount_kobo: number; for: string; ref: string } };
  trouble?: string;
  why?: string;
}

export interface AppRequest {
  id: string;
  request: string;
  kind: string;
  command: string;
  customer?: string;
  state: string;
  trouble?: string;
  why?: string;
  took_ms?: number;
  run_id?: string;
  created_at: string;
}

/** A payment the app asked for (GET /v1/app/payments). */
export interface AppPayment {
  payment: string;
  ref: string;
  customer: string;
  for: string;
  amount_kobo: number;
  state: string;
  paid_kobo?: number;
  paid_at?: string;
  how?: string;
  late?: boolean;
  answered_at?: string;
  gave_up_at?: string;
  why?: string;
  tries: number;
  refunds: { ref: string; amount_kobo: number; state: string; reason: string }[];
  created_at: string;
}

/** How a payment stands, for the company. */
export function appPaymentWords(p: AppPayment): string {
  if (p.state !== "paid") return { asked: "Waiting for them to pay", declined: "They said not now", cancelled: "Let go", expired: "Not paid in time" }[p.state] ?? p.state;
  if (p.answered_at) return `Paid${p.late ? " late" : ""}`;
  return p.gave_up_at ? "Paid, and your system never answered" : p.tries > 0 ? "Paid, and your system has not answered yet" : "Paid";
}

/** What was sent back of one, in words. */
export const appRefundWords = (r: AppPayment["refunds"][number], amount: string) =>
  ({ sent: `${amount} sent back`, due: `${amount} on its way back`, short: `${amount} waits: your wallet has too little`, by_hand: `${amount} to send back yourself` })[r.state] ?? amount;

export const APP_TABS = ["commands", "home", "connection", "plans", "trust", "share", "discover", "people", "payments", "versions", "activity"] as const;
export type AppTab = (typeof APP_TABS)[number];
export const APP_TAB_WORDS: Record<AppTab, string> = {
  commands: "Commands",
  home: "Home card",
  connection: "Connection",
  plans: "Repeated payments",
  trust: "Who and trust",
  share: "Link and QR code",
  discover: "In Discover",
  people: "People",
  payments: "Payments",
  versions: "Versions",
  activity: "Activity",
};
/** The tabs by what they are for: five words, and under the one open its own. */
export const APP_GROUPS: { name: string; tabs: AppTab[] }[] = [
  { name: "Build", tabs: ["commands", "home", "connection"] },
  { name: "About it", tabs: ["trust"] },
  { name: "Share", tabs: ["share", "discover"] },
  { name: "Use", tabs: ["people", "payments", "plans", "activity"] },
  { name: "Versions", tabs: ["versions"] },
];
export const appGroupOf = (t: AppTab) => APP_GROUPS.find((g) => g.tabs.includes(t)) ?? { name: "Build", tabs: [t] };
export const appTabOf = (v: string | null): AppTab => APP_TABS.find((t) => t === v) ?? "commands";

/** The tab a problem is mended on. */
export function problemTab(path: string): AppTab {
  if (path.startsWith("/commands")) return "commands";
  if (path.startsWith("/home")) return "home";
  if (path.startsWith("/plans")) return "plans";
  if (/^\/(connection|pin|accounts|pays)/.test(path)) return "connection";
  return "trust";
}

/** The problems of one command, or of one part of the document. */
export const problemsAt = (problems: AppProblem[], at: string) => problems.filter((p) => p.path === at || p.path.startsWith(`${at}/`));

/** A command in words: its own name, or its word opened out. */
export function commandLabel(c: Pick<AppDocCommand, "name" | "title">): string {
  if (c.title) return c.title;
  const w = c.name.replace(/-/g, " ");
  return w ? w[0]?.toUpperCase() + w.slice(1) : "New command";
}

/** A word people can type, from a name: "Gorro Savings" is gorrosavings. */
export const handleFrom = (name: string) =>
  name
    .normalize("NFD")
    .toLowerCase()
    .replace(/[^a-z0-9]/g, "")
    .slice(0, 20);

export const commandNameFrom = (title: string) =>
  title
    .normalize("NFD")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^[^a-z]+|-+$/g, "")
    .slice(0, 24);

/** Whether a command only reads, so it is answered without a yes first. */
export const readsOnly = (c: AppDocCommand, tools: AppTool[]) => (c.plan ? false : c.workflow ? !!tools.find((t) => t.id === c.workflow)?.reads : !!c.answers_at_once);

/** The commands that may be the home card: they only read, and need nothing. */
export const homeChoices = (d: AppDoc, tools: AppTool[]) => d.commands.filter((c) => readsOnly(c, tools) && !c.input?.required?.length);

// --- a command's form, as a person makes it ---

export type FieldKind = "text" | "money" | "number" | "date" | "email" | "yes" | "choice" | "live";
export const FIELD_KINDS: [FieldKind, string][] = [
  ["text", "Words"],
  ["money", "An amount of money"],
  ["number", "A number"],
  ["date", "A date"],
  ["email", "An email"],
  ["yes", "Yes or no"],
  ["choice", "One of a list"],
  ["live", "One of a list your system gives"],
];

export interface FormField {
  /** For the page only: the same line while its words change. */
  key: number;
  name: string;
  title: string;
  kind: FieldKind;
  choices: string;
  /** The `key`s of the questions a list of the system depends on. */
  after: number[];
  required: boolean;
  /** What else the field says (its limits), kept as it is. */
  raw: JSONSchema;
}

let made = 0;
export const newField = (): FormField => ({ key: ++made, name: "", title: "", kind: "text", choices: "", after: [], required: true, raw: {} });

/** What a field chosen from the company's own system says of its list. */
type Live = JSONSchema & { choices?: string; choices_after?: string[]; "x-form"?: FieldSchema["x-form"] };

const kindOf = (s: JSONSchema): FieldKind =>
  typeof (s as Live).choices === "string" ? "live" : s.enum ? "choice" : s.type === "number" || s.type === "integer" ? ((s as Live)["x-form"]?.unit === "naira" ? "money" : "number") : s.type === "boolean" ? "yes" : s.format === "date" ? "date" : s.format === "email" ? "email" : "text";

const isNumber = (k?: FieldKind) => k === "number" || k === "money";

export function formFields(input?: JSONSchema): FormField[] {
  const all = Object.entries(input?.properties ?? {}).map(([name, s]) => ({
    key: ++made,
    name,
    title: s.title ?? "",
    kind: kindOf(s),
    choices: (s as Live).choices ?? (s.enum ?? []).map(String).join("\n"),
    after: [] as number[],
    required: !!input?.required?.includes(name),
    raw: s,
  }));
  for (const f of all) f.after = all.filter((x) => (f.raw as Live).choices_after?.includes(x.name)).map((x) => x.key);
  return all;
}

/** The form as it is sent. Once the app is live (`keep`) a field keeps its
 * name, since the company's system reads it; before, and when it is new, its
 * name follows its words. */
export function formInput(fields: FormField[], keep = true): JSONSchema | undefined {
  if (fields.length === 0) return undefined;
  const properties: Record<string, JSONSchema> = {};
  const required: string[] = [];
  const names = new Map<number, string>();
  for (const f of fields) {
    const own = keep || f.raw.title === f.title.trim() ? f.name : "";
    const base = own || f.title.normalize("NFD").toLowerCase().replace(/[^a-z0-9]+/g, "_").replace(/^[^a-z]+|_+$/g, "").slice(0, 36) || "field";
    let name = base;
    for (let i = 2; name in properties; i++) name = `${base}_${i}`;
    names.set(f.key, name);
    const was = f.raw.type ? kindOf(f.raw) : undefined;
    // A number turned into money, or back, keeps its limits.
    const s: Live = was === f.kind || (isNumber(was) && isNumber(f.kind)) ? { ...f.raw } : {};
    if (f.kind === "money") s["x-form"] = { unit: "naira" };
    else delete s["x-form"];
    s.title = f.title.trim();
    if (!s.type) s.type = isNumber(f.kind) ? "number" : f.kind === "yes" ? "boolean" : "string";
    if (f.kind === "date" || f.kind === "email") s.format = f.kind;
    if (f.kind === "choice") {
      const lines = f.choices
        .split("\n")
        .map((x) => x.trim())
        .filter(Boolean);
      // A list of numbers stays numbers.
      s.enum = s.type === "number" || s.type === "integer" ? lines.map(Number) : lines;
    }
    if (f.kind === "live") s.choices = f.choices.trim();
    properties[name] = s;
    if (f.required) required.push(name);
  }
  for (const f of fields) {
    const s = properties[names.get(f.key) ?? ""] as Live | undefined;
    if (!s) continue;
    delete s.choices_after;
    const after = f.kind === "live" ? f.after.map((k) => names.get(k)).filter((x) => x !== undefined) : [];
    if (after.length) s.choices_after = after;
  }
  return { type: "object", properties, ...(required.length ? { required } : {}) };
}

/** How long it took, in words: "0.4 seconds". */
export const tookWords = (ms: number) => (ms < 1000 ? `${(Math.max(ms, 50) / 1000).toFixed(1)} seconds` : `${(ms / 1000).toFixed(1).replace(/\.0$/, "")} seconds`);

/** What became of something asked, in words. */
export function requestWords(r: Pick<AppRequest, "state" | "trouble">): string {
  switch (r.state) {
    case "done":
      return r.trouble ? "Done, but its answer was not shown to them" : "Answered";
    case "sorry":
      return "Your system said no, with its reason";
    case "asking":
      return "Waiting for their yes";
    case "paying":
      return "It asked to be paid";
    case "needs":
      return "Waiting for more from them";
    case "waiting":
      return "Your system said it answers later";
    case "overdue":
      return "Your system has not answered by the time it gave";
    case "working":
      return "On its way";
    case "unknown":
      return "We do not know if it was done";
    case "cancelled":
      return "They said no";
    case "expired":
      return "They did not answer in time";
    case "trouble":
      return (
        {
          down: "Your system did not answer",
          slow: "Your system took too long",
          refused: "Your system refused our request",
          nonsense: "The answer was not one we can show",
          gone: "Your system no longer has this",
        }[r.trouble ?? ""] ?? "It did not work"
      );
  }
  return r.state;
}

const KINDS: Record<string, string> = { call: "Your workflow asked your system", choices: "The choices of a form", tell: "You sent a message", link: "Someone brings their account", unlinked: "An account was let go", stopped: "Someone stopped waiting", added: "Someone added your app", removed: "Someone removed your app", home: "Home card", try: "Your own try" };
/** What was asked: the command's name, or what happened. */
export const requestTitle = (r: Pick<AppRequest, "kind" | "command">, d: AppDoc | null) => {
  const c = d?.commands.find((x) => x.name === r.command);
  const label = c ? commandLabel(c) : r.command ? commandLabel({ name: r.command }) : "";
  return r.kind === "tell" ? (KINDS.tell ?? "") : r.kind === "command" ? label : r.kind === "try" && label ? `${label} (your own try)` : (KINDS[r.kind] ?? label);
};

/** The public half of a company's P-256 key, from what was pasted: a JWK or
 * a PEM. In a sentence, why not. */
export async function readPinKey(text: string): Promise<PinKey> {
  const t = text.trim();
  if (/PRIVATE KEY/.test(t) || /"d"\s*:/.test(t)) throw new Error("That is the private half. Keep it in your system only, make a new pair now, and paste the public half here.");
  let jwk: Partial<PinKey> | null = null;
  try {
    if (t.startsWith("{")) jwk = JSON.parse(t) as Partial<PinKey>;
    else {
      const body = /-----BEGIN PUBLIC KEY-----([\s\S]+)-----END PUBLIC KEY-----/.exec(t)?.[1] ?? "";
      const der = Uint8Array.from(atob(body.replace(/\s/g, "")), (x) => x.charCodeAt(0));
      jwk = (await crypto.subtle.exportKey("jwk", await crypto.subtle.importKey("spki", der, { name: "ECDH", namedCurve: "P-256" }, true, []))) as Partial<PinKey>;
    }
  } catch {
    // Said below.
  }
  if (jwk?.kty !== "EC" || jwk.crv !== "P-256" || !jwk.x || !jwk.y) throw new Error("That is not the public half of a P-256 key. Paste it as PEM (-----BEGIN PUBLIC KEY-----) or as a JWK.");
  return { kty: "EC", crv: "P-256", x: jwk.x, y: jwk.y };
}

/** Why a new version waits for Taskiem, in words. */
const WHY: Record<string, string> = {
  first: "it is your first",
  handle: "its word changed",
  name: "its name changed",
  host: "its web address changed",
  sees: "it asks to see something new",
  protected: "its word looks like a well-known name",
  pin: "it asks for a PIN of its own",
  words: "some of its words need a person to read them",
};
export function waitsWords(why: string[] = []): string {
  const w = why.map((x) => WHY[x]).filter(Boolean);
  if (w.length === 0) return "";
  return `We look at this version because ${w.length === 1 ? w[0] : `${w.slice(0, -1).join(", ")} and ${w[w.length - 1]}`}.`;
}

const SEES_WORDS: Record<string, string> = { name: "Their name", phone: "Their phone number", email: "Their email", wallet_account: "Their wallet’s account number" };
export const seesWord = (s: string) => SEES_WORDS[s] ?? s;

// --- making it from a start (§9.6) ---

/** What a start, or a draft of Describe it, makes, in words. */
export interface AppMakes {
  about: string;
  /** Only a system of the business's own can answer it. */
  system: boolean;
  commands: { name: string; title: string; about: string; reads: boolean; home?: boolean }[];
  tables: { name: string; title: string; yours: boolean; columns: string[] }[];
  /** Choices the business writes first (its services, its times). */
  asks: { table: string; column: string; title: string; now: string[] }[];
}
export interface AppStart extends AppMakes {
  id: string;
  title: string;
  line: string;
  icon: string;
}
export interface AppBuild {
  id: string;
  /** running, proposed, failed or saved. */
  status: string;
  error?: string;
  summary?: string;
  makes?: AppMakes;
  problems: AppProblem[];
}

const andWords = (xs: string[]) => (xs.length < 2 ? xs.join("") : `${xs.slice(0, -1).join(", ")} and ${xs[xs.length - 1] ?? ""}`);

/** What is made for the business when Taskiem answers from a table. */
export const startMakesWords = (m: AppMakes) =>
  `${m.tables.length === 1 ? "A table" : `${m.tables.length} tables`} (${andWords(m.tables.map((t) => t.title))}) and a workflow for each command are made for you.`;

/** What the business does with it after, or "" when people fill it. */
export const startYoursWords = (m: AppMakes) => {
  const yours = m.tables.filter((t) => t.yours).map((t) => t.title);
  return yours.length ? `You fill in ${andWords(yours)}. Each person sees only their own.` : "";
};

/** The choices as they are typed, one on each line, and as they are sent. */
export const choiceKey = (a: Pick<AppMakes["asks"][number], "table" | "column">) => `${a.table}.${a.column}`;
export const choiceLines = (text: string) =>
  text
    .split("\n")
    .map((x) => x.trim())
    .filter(Boolean);

// --- its versions (§9.7) ---

/** A version in the list of them (GET /v1/app/versions). */
export interface AppVersionLine {
  version: number;
  state: string;
  changed: string[];
  by?: string;
  published_at: string;
  live_at?: string;
  over_at?: string;
  back?: boolean;
  back_why?: string;
}
/** How a version given to some people first is doing, beside the live one. */
export interface AppSome {
  version: number;
  live: number;
  to: string;
  since: string;
  people: number;
  of: number;
  asked: number;
  missed: number;
  live_asked: number;
  live_missed: number;
}

/** Whom a version goes to. */
export const APP_SHARES = [
  { to: "everyone", title: "Everyone", line: "At once", short: "everyone" },
  { to: "some", title: "Some people first", line: "1 in 10. The rest when you say so", short: "1 in 10" },
  { to: "team", title: "Only our own people", line: "Your team, to look at it", short: "our own people" },
] as const;
export const shareShort = (to: string) => (to === "half" ? "Half" : to === "team" ? "Our own people" : "1 in 10");

export const versionChange = (v: Pick<AppVersionLine, "changed" | "version">) => v.changed.join(". ") || (v.version === 1 ? "The first version" : "Small changes");

/** When people had it: "2 December to 12 December", or how it stands. */
export function versionWhen(v: AppVersionLine, day: (s: string) => string): string {
  switch (v.state) {
    case "live":
      return `Live since ${day(v.live_at ?? v.published_at)}`;
    case "some":
      return "With some people now";
    case "waiting":
      return "Taskiem is looking at it";
    case "refused":
      return "Not published";
    case "withdrawn":
      return "Replaced before it was live";
  }
  if (!v.live_at) return "Only some people had it";
  return v.over_at && day(v.over_at) !== day(v.live_at) ? `${day(v.live_at)} to ${day(v.over_at)}` : day(v.live_at);
}
