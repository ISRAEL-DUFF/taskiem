// Getting started (GET /v1/onboarding, docs/onboarding.md): the checklist's
// wording, the guided first workflow's helpers, and the in-product help.
import type { JSONSchema } from "../api";
import type { Me } from "../api";
import { areaOn } from "./areas";
import type { Template } from "./templates";

export interface Onboarding {
  items: { id: ChecklistId; done: boolean }[];
  done: number;
  total: number;
  complete: boolean;
  dismissed: boolean;
  self_serve: boolean;
  /** No email at all yet: an account made with a number or in chat. */
  has_email?: boolean;
  email_verified: boolean;
  can_send_email: boolean;
  docs_url: string;
  signed_up_at: string | null;
  first_run_at: string | null;
  seconds_to_first_run: number | null;
}

export type ChecklistId = "verify_email" | "chat" | "page" | "connection" | "workflow" | "publish" | "first_run" | "invite";

/** The checklist for a business that has turned parts of Taskiem off: a
 * step about a part it does not use (making the shop page) is left out, and
 * the counts follow. */
export function forAreas(o: Onboarding, areas: Me["areas"]): Onboarding {
  const items = o.items.filter((it) => !(it.id === "page" && !areaOn(areas, "storefront")));
  if (items.length === o.items.length) return o;
  return { ...o, items, done: items.filter((i) => i.done).length, total: items.length, complete: o.complete || items.every((i) => i.done) };
}

/** The email step for somebody who never gave one: there is no link to open. */
export const ADD_EMAIL = {
  title: "Add your email",
  text: "Taskiem has no email for you yet. Until you add one and open its link you can build and run, but not invite people or make API keys.",
  href: "/account",
  action: "Add it",
};

/** Each checklist step: what it says, and where it is done. */
export const CHECKLIST: Record<ChecklistId, { title: string; text: string; href: string; action: string }> = {
  verify_email: {
    title: "Confirm your email",
    text: "Open the link we emailed you. Until then you can build and run, but not invite people or make API keys.",
    href: "/start",
    action: "Send the link again",
  },
  chat: {
    title: "Link WhatsApp or Telegram",
    text: "Get orders, approvals and messages from Taskiem in the chat you already use, and run things by sending a message.",
    href: "/account",
    action: "Link it",
  },
  page: {
    title: "Make your page",
    text: "A page for your business with what you sell, your hours and a way to order or book, shared as a link or a QR code.",
    href: "/storefront",
    action: "Make your page",
  },
  workflow: {
    title: "Pick a template or describe what you want",
    text: "Start from a ready template for small businesses, or say in your own words what Taskiem should do.",
    href: "/start/guide",
    action: "Pick a template",
  },
  connection: {
    title: "Connect what it needs",
    text: "Your draft lists the services it uses, such as Paystack or Google Sheets, with the one screen that connects each.",
    href: "/start/guide",
    action: "Connect what your workflow needs",
  },
  publish: {
    title: "Publish it",
    text: "A draft does nothing. Publishing checks it and makes it live.",
    href: "/workflows",
    action: "Open your workflows",
  },
  first_run: {
    title: "Run it once",
    text: "Start a run and watch each step complete.",
    href: "/workflows",
    action: "Start a run",
  },
  invite: {
    title: "Invite a teammate",
    text: "Add someone to approve payments, watch runs or build with you.",
    href: "/members",
    action: "Invite someone",
  },
};

/** A step's words for this person. */
export const stepWords = (id: ChecklistId, o: Pick<Onboarding, "has_email">) => (id === "verify_email" && o.has_email === false ? ADD_EMAIL : CHECKLIST[id]);

/** Templates suited to a first workflow, in this order when present: the
 * first needs nothing connected, none needs a developer; then the rest of
 * the library, with those that need a developer last. */
export const STARTERS = [
  "daily-reminder",
  "send-invoice",
  "payment-link-per-order",
  "pay-a-list",
  "chase-overdue-invoices",
  "low-balance-alert",
  "stock-reorder-alert",
];

export function starterTemplates(list: Template[], connected: string[] = []): Template[] {
  // A template around a product (Payrolla), or working with a service a
  // business connects (Slack, QuickBooks or Zoho Books, Mailchimp), is
  // for businesses that connected it, and comes first for them.
  const services = (t: Template) => t.services ?? [];
  const rank = (t: Template) => {
    if (t.product || services(t).length > 0) return -1;
    const i = STARTERS.indexOf(t.id);
    if (i >= 0) return i;
    return STARTERS.length + t.connectors.length + (t.needs_developer ? 100 : 0);
  };
  return [...list]
    .filter((t) => t.available && (!t.product || connected.includes(t.product)) && services(t).every((s) => s.some((c) => connected.includes(c))))
    .sort((a, b) => rank(a) - rank(b) || a.title.localeCompare(b.title));
}

/** First things a small business can do besides the checklist: links,
 * not steps, since not every business invoices. Each needs the permission
 * its page needs. */
export interface FirstThing {
  id: "invoice" | "money";
  title: string;
  text: string;
  href: string;
  action: string;
  perm: string;
}

export const FIRST_THINGS: FirstThing[] = [
  {
    id: "invoice",
    title: "Send your first invoice",
    text: "Bill a customer by SMS, email or WhatsApp with a page they pay from. It marks itself paid when the money comes in.",
    href: "/invoices/new",
    action: "Make an invoice",
    perm: "invoice.manage",
  },
  {
    id: "money",
    title: "See your money",
    text: "Every naira in and out in one place: what is still owed, what came in with no invoice, and fees that look wrong.",
    href: "/money",
    action: "Open Money",
    perm: "invoice.read",
  },
];

/** The first things this person may do. */
export function firstThings(can: (perm: string) => boolean): FirstThing[] {
  return FIRST_THINGS.filter((f) => can(f.perm));
}

/** "4 min 05 s", "2 h 10 min", "3 days". */
export function formatDuration(seconds: number): string {
  const s = Math.max(0, Math.round(seconds));
  if (s < 60) return `${s} s`;
  if (s < 3600) return `${Math.floor(s / 60)} min ${String(s % 60).padStart(2, "0")} s`;
  if (s < 86400) return `${Math.floor(s / 3600)} h ${Math.floor((s % 3600) / 60)} min`;
  const d = Math.floor(s / 86400);
  return d === 1 ? "1 day" : `${d} days`;
}

/** A sample input for a workflow's inputs schema, for a first test run:
 * each property's default, example or first enum value, else a plain
 * value of its type. Only required properties are filled. */
export function sampleInput(schema: JSONSchema | undefined, types: Record<string, JSONSchema> = {}, depth = 0): unknown {
  if (!schema || depth > 5) return {};
  if (schema.$ref) {
    const name = schema.$ref.replace(/^#\/types\//, "");
    return sampleInput(types[name], types, depth + 1);
  }
  const s = schema as JSONSchema & { examples?: unknown[]; minLength?: number };
  if (s.default !== undefined) return s.default;
  if (Array.isArray(s.examples) && s.examples.length > 0) return s.examples[0];
  if (s.enum && s.enum.length > 0) return s.enum[0];
  const t = Array.isArray(s.type) ? s.type.find((x) => x !== "null") : s.type;
  switch (t) {
    case "object": {
      const out: Record<string, unknown> = {};
      for (const k of s.required ?? []) out[k] = sampleInput(s.properties?.[k], types, depth + 1);
      return out;
    }
    case "array":
      return [];
    case "integer":
    case "number":
      return s.minimum !== undefined && s.minimum > 0 ? s.minimum : 1000;
    case "boolean":
      return true;
    case "string":
      if (s.format === "email") return "customer@example.com";
      if (s.format === "date") return new Date().toISOString().slice(0, 10);
      return "TEST-1";
  }
  return {};
}

/** In-product help: a few plain sentences per page, and the docs page for
 * more when the deployment has a docs site. */
export type HelpTopic = "start" | "templates" | "connections" | "variables" | "tables";

export const HELP: Record<HelpTopic, { title: string; body: string[]; doc: string }> = {
  start: {
    title: "How Taskiem works",
    body: [
      "A workflow is a trigger (a schedule, a web address your shop calls, a payment) and the steps that follow it.",
      "Connections hold the credentials of the services steps use. Variables hold settings such as the owner's phone number.",
      "A workflow runs only once it is published. Every run is recorded step by step under Runs.",
    ],
    doc: "guide/start",
  },
  templates: {
    title: "About templates",
    body: [
      "A template is a ready workflow. Fill in its details and it becomes a draft you can review, change and publish.",
      "Templates that move money always ask for an approval first.",
    ],
    doc: "guide/templates",
  },
  connections: {
    title: "About connections",
    body: [
      "A connection is your account with a service, such as Termii for SMS or Paystack for payments.",
      "Your first connection to a service is called main, and templates use it unless you choose another.",
      "Credentials are encrypted when saved and never shown again; to change them, add the connection again.",
    ],
    doc: "guide/connections",
  },
  tables: {
    title: "About data tables",
    body: [
      "A data table holds records your business keeps, such as your debtors with their phone numbers and balances, so a workflow can read and write them without a spreadsheet.",
      "Templates and Describe it can make the tables they need, and the AI builder knows your tables and their columns. A spreadsheet file can become a table.",
      "Phone and email columns are personal data: they are masked in logs and never shown to the AI. Deleting a table or a column drops its data, so you type its name first.",
    ],
    doc: "guide/tables",
  },
  variables: {
    title: "About variables",
    body: [
      "Settings are things your workflows read, such as your phone number or business name. Type them as you would anywhere: a phone number in any form.",
      "Secrets are for passwords and keys: they are encrypted and never shown again.",
    ],
    doc: "guide/settings",
  },
};

/** The docs page for a help topic, or null without a docs site. */
export function helpLink(docsURL: string | undefined, doc: string): string | null {
  return docsURL ? `${docsURL.replace(/\/+$/, "")}/${doc}` : null;
}
