import type { AppAgreement, AppRepeatMoment } from "./apprepeat";
import { naira } from "./invoices";
import { clock } from "./linkchat";
import { get } from "../api";
import type { JSONSchema } from "../api";
import type { PinKey } from "./lockpin";
import type { Suggestion, SuggestionGroup } from "./mentions";
import { youMoneyOn } from "./youMoney";

// Business apps (docs/spec/business-apps.md): what a company hooked to
// Taskiem, as its people have it (/v1/me/apps…, api/person_apps.go), and
// what a chat message of kind "app" holds (api/person_apps_chat.go). The
// phone app's biz_apps.dart and biz_app_card.dart are the same. In a
// business (§14.6) the same apps are the business's, for whoever of it is
// signed in: the same calls at /v1/business/.

/** Where the apps are read and asked: the person's own on You, else the business's. */
export const appsAt = (...path: string[]) => [youMoneyOn() ? "/v1/me" : "/v1/business", ...path.map(encodeURIComponent)].join("/");
/** Their pages: Your apps on You, Apps in a business. */
export const appsPage = (...path: string[]) => [youMoneyOn() ? "/you/apps" : "/apps", ...path.map(encodeURIComponent)].join("/");
/** Only an owner of the business adds, changes and removes its apps. */
export const ONLY_OWNERS = "Only an owner can change this.";

export interface AppCommand {
  name: string;
  title: string;
  about?: string;
}

export interface AppHelp {
  phone?: string;
  email?: string;
  hours?: string;
}

/** An app as one person has it. */
export interface PersonApp {
  handle: string;
  name: string;
  about: string;
  colour: string;
  /** The registered name Taskiem checked. */
  company: string;
  checked_at?: string | null;
  /** live, paused, closed or stopped (by Taskiem, why in note). */
  status: string;
  note?: string;
  commands?: AppCommand[];
  asks?: string[];
  sees?: string[];
  added?: boolean;
  /** One may have an account there already, and bring it; linked_at is when. */
  accounts?: boolean;
  linked_at?: string | null;
  /** It may write to them; false is muted. offers: with offers too. */
  reminders?: boolean;
  offers?: boolean;
  /** It takes payments; and the most this person lets it be paid in a day. */
  pays?: boolean;
  day_limit_kobo?: number;
  added_at?: string | null;
  closes_on?: string;
  /** Its system confirms no payment for anyone now; they can still pay. */
  slow?: boolean;
  /** How many things wait for them there: a question, a PIN, a yes, a payment. */
  waits?: number;
  help?: AppHelp;
  /** Who may add it: people, businesses. */
  for?: string[];
  /** In a business: the owner has not chosen them to use it. */
  barred?: boolean;
  /** In a business: a tool or page of its own has this name, and /name opens that. */
  own_word?: boolean;
  /** What the company is told the business is called, before it is added. */
  known_as?: { name: string; phone?: string };
}

/** One of a business's people, and whether they use an app. */
export interface AppPerson {
  id: string;
  name: string;
  role: string;
  owner: boolean;
  uses: boolean;
  /** They may use what needs the company's own PIN. */
  pin: boolean;
}
export interface AppPeople {
  people: AppPerson[];
  asks_pin: boolean;
}

export interface AppButton {
  label: string;
  token?: string;
  call?: string;
  link?: string;
  /** A card for their chats, as it will look there. */
  share?: AppShare;
}
export interface AppShare {
  title: string;
  sub?: string;
  pairs?: { label: string; value: string }[];
  progress?: AppProgress;
  buttons: { label: string; command?: string; link?: string }[];
}
export interface AppProgress {
  value: string;
  target: string;
  percent: number;
}
/** An app's card in a chat between people. */
export interface AppShareCard {
  handle: string;
  name: string;
  colour?: string;
  share: AppShare;
}
export interface AppState {
  text: string;
  tone?: string;
}

/** What a company answered (engine/bizapps Answer). */
/** One of an answer's people. */
export interface AppPersonOf {
  name: string;
  sub?: string;
  state?: string;
  turn?: boolean;
  /** The business's own word for the state, where its own people see it. */
  word?: string;
}
export interface AppAnswer {
  type: string;
  title?: string;
  sub?: string;
  text?: string;
  state?: AppState;
  pairs?: { label: string; value: string }[];
  rows?: { title: string; sub?: string; value?: string; state?: AppState; button?: AppButton }[];
  empty?: string;
  steps?: { title: string; sub?: string; state?: string }[];
  tiles?: { label: string; value: string; sub?: string }[];
  people?: AppPersonOf[];
  progress?: AppProgress;
  terms?: { get?: { label: string; value: string }; give?: { label: string; value: string }; document?: { label: string; link: string } };
  buttons?: AppButton[];
  photo?: AppPhotoOf;
  /** It has a longer answer: Open asks for it. */
  open?: boolean;
}
/** A photo on an answer, fetched for the person by Taskiem with its token. */
export interface AppPhotoOf {
  words: string;
  token?: string;
  /** Where it is: for the business making the answer, never for a customer. */
  link?: string;
}
/** A longer answer, on a screen of its own. */
export interface AppFull {
  title: string;
  sub?: string;
  sections: AppAnswer[];
  buttons?: AppButton[];
}

export interface AppOption {
  handle: string;
  name: string;
  colour: string;
  command: string;
  title: string;
  about?: string;
  values?: Record<string, unknown>;
}

/** What the company's own PIN screen needs. */
export interface AppPin {
  for?: string;
  pairs?: { label: string; value: string }[];
  digits: number;
  key: PinKey;
  key_id: string;
  /** The number of the turn it will go with. */
  request: string;
  wrong?: boolean;
  tries_left?: number;
  forgot?: { command?: string; link?: string };
}

/** An `app` message's text. */
/** A payment a company's system asked for. */
export interface AppPay {
  id: string;
  amount_kobo: number;
  for: string;
  /** The registered name of who is paid, as Taskiem checked it. */
  to: string;
  until: string;
  from_wallet?: boolean;
  paid_at?: string;
  how?: "wallet" | "transfer";
  /** The person's own payment, for its receipt. */
  payment?: string;
  late?: boolean;
  back_kobo?: number;
  /** A business's, paid from its Taskiem wallet; may_pay: by who reads it. */
  shop?: boolean;
  may_pay?: boolean;
  asked_by?: string;
  paid_by?: string;
  /** The owners whose OK it waits for, and who gave it. */
  waits_for?: string[];
  approved_by?: string;
}

export interface AppCard {
  view: string;
  handle: string;
  name: string;
  colour: string;
  command?: string;
  title?: string;
  request?: string;
  answer?: AppAnswer;
  sorry?: string;
  buttons?: AppButton[];
  form?: JSONSchema;
  values?: Record<string, unknown>;
  pairs?: { label: string; value: string }[];
  /** When it was answered. */
  at?: string;
  /** It changes nothing, so it may be asked again as it was. */
  reads?: boolean;
  /** Of a question or one on its way: asking, working, done, sorry, trouble, unknown, lost (too long ago to ask about), cancelled, expired; needs (waits for you), answered (went on), waiting (the company answers later), overdue. */
  state?: string;
  trouble?: string;
  note?: string;
  last?: AppAnswer;
  last_at?: string;
  help?: AppHelp;
  options?: AppOption[];
  app?: PersonApp;
  /** One more thing it asks: a choice, or something typed. */
  ask?: { text: string; name: string; choices?: { value: string; label: string; sub?: string; note?: string }[]; form?: JSONSchema };
  pin?: AppPin;
  /** The code the company sent, to bring an account. */
  code?: { sent_to?: string; digits: number; pairs?: { label: string; value: string }[]; wrong?: boolean; tries_left?: number };
  /** Of view pay. Its state: asked, approval (an owner's OK is waited for), paying, telling, checking, later, paid, untold, declined, cancelled or expired. */
  pay?: AppPay;
  /** Of views agree and repeat: what they are asked to agree to, or agreed; and what a repeat card was sent for. */
  agree?: AppAgreement;
  repeat?: AppRepeatMoment;
  /** Of waiting for a later answer, with the company's word for giving up. */
  until?: string;
  stop?: string;
  /** Of a message the company started; yes and no are the buttons of one that asks. */
  tell?: { kind: string; yes?: string; no?: string; said?: boolean };
  /** The last day the app answers (2027-01-31), once its company said so. */
  closes_on?: string;
  /** Of its home card, and a payment that is asked for: its system confirms no payment for anyone now. They can pay, and it may take longer. */
  slow?: boolean;
  /** Of view full: never kept in the chat. */
  full?: AppFull;
  words?: string;
}

/** What the app of a word is, for anyone (GET /v1/app-links/{handle}). */
export interface AppLinkCard {
  handle: string;
  name: string;
  about: string;
  colour: string;
  business: string;
  checked_as?: string | null;
  app?: string;
  closes_on?: string;
}

/** "31 January". */
export const appDay = (on: string) => new Date(`${on}T12:00:00`).toLocaleDateString("en-GB", { day: "numeric", month: "long" });
/** Its last day is known and has not gone by. */
export const appCloses = (c: Pick<AppCard, "closes_on" | "view">, now = new Date()) =>
  !!c.closes_on && c.view !== "closing" && c.view !== "staying" && new Date(`${c.closes_on}T23:59:59`) >= now;

/** The word at the end of a payment's card. */
export const appPayStamp = (state = ""): { word: string; tone: string } | undefined =>
  ({
    approval: { word: "Waiting", tone: "warn" },
    paying: { word: "On its way", tone: "warn" },
    telling: { word: "Paid", tone: "ok" },
    checking: { word: "Checking", tone: "warn" },
    later: { word: "Paid", tone: "ok" },
    paid: { word: "Paid", tone: "ok" },
    untold: { word: "Not confirmed", tone: "warn" },
    declined: { word: "Not paid", tone: "" },
    cancelled: { word: "Over", tone: "" },
    expired: { word: "Over", tone: "" },
  })[state];

/** What Taskiem says of a payment asked for, under the company's own words. */
export const appPayFacts = (p: AppPay, said: boolean): { label: string; value: string }[] => [
  ...(said ? [{ label: "To pay", value: naira(p.amount_kobo) }] : []),
  { label: "For", value: p.for },
  { label: "To", value: p.to },
  { label: "Fee", value: "Free" },
  ...(p.shop ? [{ label: "From", value: "Business wallet" }, ...appPayWho(p)] : []),
];

/** Who of the business asked for it, and who approved it. */
export const appPayWho = (p: AppPay): { label: string; value: string }[] => [
  ...(p.asked_by ? [{ label: "Asked by", value: p.asked_by }] : []),
  ...(p.paid_by && p.paid_by !== p.asked_by ? [{ label: "Paid by", value: p.paid_by }] : []),
  ...(p.approved_by ? [{ label: "Approved by", value: p.approved_by }] : []),
];

/** "Amaka or Tunde": any one of them will do. */
export const orWords = (names: string[]) => (names.length < 2 ? (names[0] ?? "") : `${names.slice(0, -1).join(", ")} or ${names[names.length - 1]}`);

/** Where a payment made has got to. */
export function appPaySteps(c: Pick<AppCard, "name" | "state" | "note">, p: AppPay): NonNullable<AppAnswer["steps"]> {
  if (!["telling", "later", "untold"].includes(c.state ?? "")) return [];
  const at = p.paid_at ? clock(p.paid_at) : "";
  const last =
    c.state === "later"
      ? { title: c.note || `${c.name} is working on it`, sub: "We tell you when it answers.", state: "now" }
      : c.state === "untold"
        ? { title: `${c.name} has not said it has it`, sub: `It has not answered us. Your money is with ${c.name}: talk to it, with your receipt.`, state: "now" }
        : { title: `Asking ${c.name} to confirm`, state: "now" };
  return [
    { title: p.shop ? `${p.paid_by || "You"} paid` : "You paid", sub: [at, p.how === "transfer" ? "By bank transfer" : p.shop ? "From the business wallet" : "From your wallet"].filter(Boolean).join(" · "), state: "done" },
    { title: `${c.name} has been paid`, sub: at || undefined, state: "done" },
    last,
  ];
}

/** The line under a payment's card. */
export function appPaySays(c: Pick<AppCard, "name" | "state" | "note">, p: AppPay): string {
  switch (c.state) {
    case "paying":
      return p.shop ? "The payment is on its way." : "Your payment is on its way.";
    case "paid":
      return `${naira(p.amount_kobo)} paid for ${p.for}${p.back_kobo ? `, ${p.back_kobo >= p.amount_kobo ? "all of it" : naira(p.back_kobo)} sent back` : ""}`;
    case "declined":
      return `${p.shop ? "Not now was said to this." : "You said not now."} ${c.note || "Nothing was paid."}`;
    case "cancelled":
      return `${c.name} is not asking for this any more. ${c.note || "Nothing was paid."}`;
    case "expired":
      return "The time to pay this is over. Ask again if you still want it.";
    default:
      return p.back_kobo ? `${naira(p.back_kobo)} was sent back.` : "";
  }
}

/** Being paid, or told to the company: looked at again by itself. */
export const appPayMoves = (c: Pick<AppCard, "view" | "state">) => c.view === "pay" && ["paying", "telling", "checking"].includes(c.state ?? "");

/** What kind of message a company sent, under its name. */
export const appTellLine = (kind: string) =>
  ({ due: "Reminder", done: "Done", changed: "Something changed", ask: "Needs your answer", security: "Your account’s safety", offer: "Offer" })[kind] ?? "Message";

/** How a yes or no it asked for stands; empty while it can be given. */
export function appAskStands(c: Pick<AppCard, "name" | "state" | "tell">): string {
  const { yes, no, said } = c.tell ?? {};
  switch (c.state) {
    case "asking":
      return "";
    case "working":
      return `Telling ${c.name}…`;
    case "unknown":
      return `We do not know yet whether ${c.name} has your answer. Send it again: it is counted once.`;
    case "expired":
      return "This waited too long to be answered.";
    default:
      return said === undefined ? "This is over." : `You said ${(said ? yes : no) ?? ""}`;
  }
}

export function parseAppCard(text: string): AppCard | null {
  try {
    const j = JSON.parse(text) as Partial<AppCard> | null;
    if (!j || typeof j !== "object" || typeof j.view !== "string" || !j.name) return null;
    return { ...j, view: j.view, handle: j.handle ?? "", name: j.name, colour: j.colour ?? "" };
  } catch {
    return null;
  }
}

/** What a card says to one of a business's people who cannot use the app
 * there, or to a person whose app is for businesses only. */
export function appNotYours(c: Pick<AppCard, "name" | "trouble">): { icon: string; bold: string; says: string; ask: boolean } {
  switch (c.trouble) {
    case "businesses":
      return { icon: "storefront", bold: `${c.name} is for businesses only.`, says: "Add it in your business’s Taskiem chat.", ask: false };
    case "people":
      return { icon: "members", bold: `${c.name} is for people only.`, says: "Use it on your own side, under You.", ask: false };
    case "owner":
      return { icon: "lock", bold: `${c.name} isn’t added here yet.`, says: "Only the owner can add it.", ask: true };
    case "pin":
      return { icon: "lock", bold: `This needs the ${c.name} PIN.`, says: "The owner chooses who can use it.", ask: true };
    default:
      return { icon: "lock", bold: `You can’t use ${c.name} here yet.`, says: "Your business has it, and the owner chooses who uses it.", ask: true };
  }
}

/** Who uses an app, in a line: "You, Amaka and Tunde". */
export function appUsersWords(people: AppPerson[], me?: string): string {
  const names = people.filter((p) => p.uses).map((p) => (p.id === me ? "You" : (p.name.split(" ")[0] ?? p.name)));
  const some = names.length > 4 ? [...names.slice(0, 3), `${names.length - 3} more`] : names;
  return some.length < 2 ? (some[0] ?? "") : `${some.slice(0, -1).join(", ")} and ${some[some.length - 1]}`;
}

const SEES: [string, string][] = [
  ["name", "name"],
  ["phone", "phone number"],
  ["email", "email"],
  ["wallet_account", "wallet’s account number"],
];

/** What an app sees, in words: "Your name and phone number". */
export function appSeesWords(sees: string[] = []): string {
  const w = SEES.filter(([k]) => sees.includes(k)).map(([, v]) => v);
  if (w.length === 0) return "None of your details";
  return `Your ${w.length === 1 ? w[0] : `${w.slice(0, -1).join(", ")} and ${w[w.length - 1]}`}`;
}

/** One to choose from the company's own list. */
export interface AppChoice {
  value: string;
  label: string;
  sub?: string;
  note?: string;
}

/** The fields of a form chosen from the company's own list, and those that
 * must be filled in before each. */
export function liveFields(form?: JSONSchema): Record<string, string[]> {
  const out: Record<string, string[]> = {};
  for (const [k, s] of Object.entries(form?.properties ?? {})) {
    const x = s as { choices?: unknown; choices_after?: string[] };
    if (typeof x.choices === "string") out[k] = x.choices_after ?? [];
  }
  return out;
}

/** What someone in a list of people did, in a word. */
export const appPersonWords = (state = "") => ({ done: "done", waiting: "waiting", late: "late", no: "said no" })[state] ?? "";
/** "Bola Ige" is BI. */
export const initials = (name: string) => {
  const w = name.trim().split(/\s+/);
  return ((Array.from(w[0] ?? "")[0] ?? "") + (w.length > 1 ? (Array.from(w[w.length - 1] ?? "")[0] ?? "") : "")).toUpperCase();
};

/** Why an app did not answer, in words. */
export function appTroubleWords(c: Pick<AppCard, "name" | "trouble" | "note">): string {
  switch (c.trouble) {
    case "refused":
    case "nonsense":
      return `${c.name} sent something we could not show.`;
    case "unfinished":
      return `${c.name} did not finish this. Some of it may have been done: ask ${c.name} before you try again.`;
    case "gone":
      return `${c.name} cannot do that now.`;
    case "paused":
      return `${c.name} has paused its app.`;
    case "closed":
      return `${c.name} has closed its app.`;
    case "unheard":
      return `${c.name} has not confirmed payments for a week, so we stopped its app.`;
    case "stopped":
      return `Taskiem has paused ${c.name}.${c.note ? ` ${c.note}` : ""}`;
    default:
      return `${c.name} is not answering now.`;
  }
}

/** Trouble worth another try. */
export const appTryAgain = (c: Pick<AppCard, "trouble" | "command">) => !!c.command && ["down", "slow", "refused", "nonsense"].includes(c.trouble ?? "");

/** How soon a card is looked at again: quick while something is on its way,
 * slow while a transfer to the number shown may come, else not. */
export type AppPace = "quick" | "slow" | "";
export const appPace = (c: Pick<AppCard, "view" | "state">, numberShown: boolean): AppPace =>
  (c.view === "waiting" && c.state === "working") || appPayMoves(c) ? "quick" : c.view === "pay" && (c.state === "approval" || (numberShown && c.state === "asked")) ? "slow" : "";
/** Until the next look, in ms: rarer the longer it takes, but never given up. */
export const appNextLook = (pace: Exclude<AppPace, "">, looks: number): number =>
  pace === "quick" ? (looks < 10 ? 4000 : looks < 40 ? 15_000 : 60_000) : looks < 20 ? 15_000 : 60_000;

/** What a form still holds after a change: a list that depends on what
 * changed is chosen from again, and so is one that depends on that list. */
export function keepChosen(live: Record<string, string[]>, was: Record<string, unknown> = {}, next: Record<string, unknown> = {}): Record<string, unknown> {
  const gone = new Set<string>();
  for (let more = true; more; ) {
    more = false;
    for (const [f, after] of Object.entries(live)) {
      if (gone.has(f) || !after.some((k) => gone.has(k) || next[k] !== was[k])) continue;
      gone.add(f);
      more = true;
    }
  }
  return Object.fromEntries(Object.entries(next).filter(([k, v]) => !gone.has(k) && v !== undefined));
}

/** What an app is now, when it is not simply live. */
export const appStands = (a: PersonApp) => ({ paused: `Paused by ${a.name}`, closed: `Closed by ${a.name}`, stopped: "Paused by Taskiem" })[a.status] ?? "";

/** That something waits for the person there, in place of what it does. */
export const appWaits = (a: Pick<PersonApp, "waits">) => (!a.waits || a.waits < 1 ? "" : a.waits === 1 ? "Waits for you" : `${a.waits} wait for you`);

/** What became of something asked. */
export function appSentWords(state: string, trouble = "", shop = false): string {
  if (state === "trouble" && (trouble === "refused" || trouble === "nonsense")) return "It answered something we could not show";
  if (state === "trouble" && trouble === "unfinished") return "It did not finish";
  return (
    {
      done: "Answered",
      sorry: "It said it could not",
      trouble: "It did not answer",
      unknown: "Not known yet",
      working: "Being done",
      asking: shop ? "Waiting for a yes" : "Waiting for your yes",
      needs: shop ? "Waiting for an answer" : "Waiting for you",
      paying: "It asked to be paid",
      waiting: "It answers later",
      overdue: "It has not answered yet",
      cancelled: shop ? "Stopped" : "You stopped it",
      expired: "It waited too long",
    }[state] ?? "Not done"
  );
}

const DAY = 24 * 60 * 60 * 1000;
/** Its buttons are kept for 7 days, as what was sent and answered is. */
export const appOld = (c: Pick<AppCard, "at">, now = Date.now()) => !!c.at && now - Date.parse(c.at) > 7 * DAY;
/** An answer over an hour old that can be asked for again: a balance moves. */
export const appStale = (c: Pick<AppCard, "at" | "reads" | "command">, now = Date.now()) => !!c.reads && !!c.command && !!c.at && now - Date.parse(c.at) > 60 * 60 * 1000;

/** What a card that waited for the person says once it is over. */
export const appOver = (c: Pick<AppCard, "state" | "view" | "name">, done: string): string =>
  c.state === "cancelled" ? "You left this. Nothing was done." : c.state === "expired" ? "This waited too long, so nothing was done. Ask again if you still want it." : done;

/** Where a link goes, written on its button. */
export function linkHost(link: string): string {
  try {
    return new URL(link).hostname.replace(/^www\./, "");
  } catch {
    return "";
  }
}

/** A short title with a figure in it is what the card is about. */
export const isFigure = (s: string) => s.length <= 16 && /\d/.test(s) && !/[A-Za-z]{4}/.test(s);

export const appPath = (handle: string, ...rest: string[]) => appsAt("apps", handle, ...rest);

/** "/gorro " and the start of a command, for an app that was added. */
export function appInside(before: string, mine: PersonApp[]): { app: PersonApp; rest: string } | null {
  const m = /^\/([a-z][a-z0-9-]*) (\S*)$/i.exec(before);
  // Its own tool or page by that name comes first: the app opens from the list.
  const app = m && mine.find((a) => a.handle === m[1]?.toLowerCase() && !a.own_word && !a.barred);
  return m && app ? { app, rest: (m[2] ?? "").toLowerCase() } : null;
}

/** The apps for a word after "/": those added, by handle or name, and one
 * found by its whole handle. */
export function appsNamed(word: string, mine: PersonApp[], found?: PersonApp | null): Suggestion[] {
  const q = word.toLowerCase();
  const got = mine.filter((a) => a.handle.startsWith(q) || a.name.toLowerCase().startsWith(q));
  if (found && !got.some((a) => a.handle === found.handle)) got.push(found);
  return got.slice(0, 5).map((a) => ({ kind: "app", id: a.handle, name: a.name, colour: a.colour, sub: `${a.own_word ? a.company : a.about}${a.barred ? " · Ask the owner" : a.added ? "" : " · Not added yet"}`, body: `/${a.handle}` }));
}

/** What an app does, each said in the chat as its `body`. */
export function appCommands(a: PersonApp, rest: string): SuggestionGroup[] {
  const items: Suggestion[] = rest ? [] : [{ kind: "app-home", id: a.handle, name: `Your ${a.name}`, colour: a.colour, sub: "Open it", body: `/${a.handle}` }];
  for (const c of a.commands ?? [])
    if (c.name.startsWith(rest) || c.title.toLowerCase().startsWith(rest)) items.push({ kind: "app-command", id: `${a.handle} ${c.name}`, name: c.title, sub: c.about, body: `/${a.handle} ${c.name}` });
  // The one typed in full is the one Enter says.
  const whole = items.findIndex((x) => x.id === `${a.handle} ${rest}`);
  if (whole > 0) items.unshift(...items.splice(whole, 1));
  return items.length > 0 ? [{ label: a.name, items }] : [];
}

export const readApps = () => get<{ apps: PersonApp[] }>(appsAt("apps")).then((r) => r.apps ?? []);
export const findApp = (handle: string) => get<{ app: PersonApp }>(`${appsAt("apps", "find")}?handle=${encodeURIComponent(handle)}`).then((r) => r.app);

const APPS_LATER = "taskiem-apps-not-now";
/** The apps said not now to, in this browser. */
function laterApps(): string[] {
  try {
    const all: unknown = JSON.parse(localStorage.getItem(APPS_LATER) ?? "[]");
    return Array.isArray(all) ? all.filter((x): x is string => typeof x === "string") : [];
  } catch {
    return [];
  }
}
export const appNotWanted = (handle: string) => laterApps().includes(handle);
export function appNotNow(handle: string) {
  try {
    localStorage.setItem(APPS_LATER, JSON.stringify([...laterApps().filter((x) => x !== handle), handle].slice(-50)));
  } catch {
    // Storage blocked: it is offered again next time.
  }
}
/** Signed out, or someone else signed in: what one person did not want is not the next one's. */
export function forgetAppsNotNow() {
  try {
    localStorage.removeItem(APPS_LATER);
  } catch {
    // Storage blocked: nothing was kept.
  }
}
