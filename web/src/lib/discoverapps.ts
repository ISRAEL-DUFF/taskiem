import { get, post } from "../api";
import type { AppAnswer, PersonApp } from "./bizapps";

// Companies' apps in Discover (docs/spec/business-apps.md §6.10): what a
// person finds (/v1/discover/apps…), what the company writes of its own
// (/v1/app/listing) and what Taskiem's people look at (/v1/ops/app-listings).

export interface AppKind {
  key: string;
  name: string;
}
export interface FoundApp {
  handle: string;
  name: string;
  line: string;
  colour?: string;
  company: string;
  kind?: string;
  /** The person has it. */
  added: boolean;
  /** They chat with its business, or bought from it. */
  known: boolean;
}
export interface FoundApps {
  /** Discover shows apps now: not until enough are there. */
  shown: boolean;
  kinds: AppKind[];
  apps: FoundApp[];
  more: boolean;
}
export interface AppExample {
  command: string;
  title: string;
  answer: AppAnswer;
}
export interface AppInDiscover {
  app: PersonApp;
  kind: string;
  line: string;
  examples: AppExample[];
}

/** What people see of an app. */
export interface AppListed {
  kind: string;
  line: string;
  words: string[];
  examples: AppExample[];
}
export interface ListingDraft {
  kind: string;
  line: string;
  words: string[];
  /** The commands whose examples are shown. */
  shown: string[];
}
/** GET /v1/app/listing. */
export interface AppListing {
  on: boolean;
  draft: ListingDraft;
  examples: AppExample[];
  waiting: boolean;
  sent_at?: string;
  live?: AppListed;
  live_at?: string;
  note?: string;
  changed: boolean;
  kinds: AppKind[];
  can_example: boolean;
  app_live: boolean;
  can_publish: boolean;
  open: boolean;
  from: number;
}

export const LINE_MAX = 60;
export const EXAMPLES_MAX = 3;

export const findApps = (ask: { q?: string; kind?: string; offset?: number } = {}) =>
  post<FoundApps>("/v1/discover/apps", { ...(ask.q ? { q: ask.q } : {}), ...(ask.kind ? { kind: ask.kind } : {}), ...(ask.offset ? { offset: ask.offset } : {}) });
export const appInDiscover = (handle: string) => get<AppInDiscover>(`/v1/discover/apps/${encodeURIComponent(handle)}`);

/** Yours, then from businesses you know, then the others: those with any. */
export function appSections(apps: FoundApp[]): { title: string; apps: FoundApp[] }[] {
  const yours = apps.filter((a) => a.added);
  const known = apps.filter((a) => !a.added && a.known);
  const others = apps.filter((a) => !a.added && !a.known);
  return [
    { title: "Yours", apps: yours },
    { title: "From businesses you know", apps: known },
    { title: yours.length + known.length > 0 ? "More apps" : "Apps for your chat", apps: others },
  ].filter((s) => s.apps.length > 0);
}

/** "save money, ajo" as the words it is. */
export const searchWords = (typed: string): string[] =>
  typed
    .split(/[,\n]/)
    .map((w) => w.trim())
    .filter(Boolean);

/** What an example says, under its name: "Rent, ₦35,000 of ₦100,000". */
export function exampleSays(e: AppExample): string {
  const a = e.answer;
  const p = a.progress;
  const parts = [a.title, a.sub, p ? `${p.value} of ${p.target}` : "", a.text].filter((s): s is string => !!s && s !== e.title);
  if (parts.length === 0) parts.push(...(a.tiles ?? []).map((t) => `${t.label} ${t.value}`), ...(a.pairs ?? []).map((x) => `${x.label} ${x.value}`));
  const said = parts.slice(0, 2).join(", ");
  return said.length > 90 ? `${said.slice(0, 89).trimEnd()}…` : said;
}

/** Where the app's place in Discover stands, in a sentence. */
export function listingStands(l: AppListing): { words: string; bad?: boolean } | undefined {
  if (!l.app_live) return { words: "Your app is not answering people now. Once it is, it can be in Discover." };
  if (l.note && !l.waiting) return { words: `Taskiem says: ${l.note}`, bad: true };
  if (!l.on) return l.live ? { words: "Your app is out of Discover. Turn it on and it is back as it was." } : undefined;
  if (l.waiting) return { words: `Taskiem is looking at it. We tell you when it is done.${l.live ? " Until then people see what is there now." : ""}` };
  if (!l.live) return undefined;
  if (!l.open) return { words: `Your app is ready. Discover shows apps once ${l.from} are there.` };
  return { words: l.changed ? "People can find your app. What you changed is not there until you send it." : "People can find your app in Discover." };
}

/** What is ticked once the examples were made again: what they ticked and
 * did not save stays, without those no longer there; else as the server has it. */
export function ticksAfter(now: string[], saved: string[], n: Pick<AppListing, "examples" | "draft">): string[] {
  const mine = now.length !== saved.length || now.some((c) => !saved.includes(c));
  const left = now.filter((c) => n.examples.some((e) => e.command === c));
  return mine && (left.length > 0 || now.length === 0) ? left : n.draft.shown;
}
