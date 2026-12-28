// What the pages of support cases say, in plain words
// (docs/operator-console.md#support-cases).

import { fmtTime } from "../ui";
import type { OpsCase } from "./client";

export const ABOUT: Record<OpsCase["about"], string> = {
  orders: "An order or a delivery",
  money: "Money or a payment",
  account: "Signing in, or their account",
  messages: "Messages or WhatsApp",
  workflows: "A workflow",
  billing: "Their Taskiem plan",
  other: "Something else",
};

export const SOURCE: Record<OpsCase["source"], string> = {
  staff: "Written down by staff",
  web: "On the website",
  app: "In the app",
  whatsapp: "On WhatsApp",
  telegram: "On Telegram",
  chat: "In the Taskiem chat",
};

export const TABS = [
  { key: "open", name: "To answer", none: "Nobody is waiting for an answer." },
  { key: "unassigned", name: "Nobody’s", none: "Every open case has someone looking after it." },
  { key: "mine", name: "Mine", none: "You look after none now." },
  { key: "waiting", name: "Answered", none: "None waits for the person." },
  { key: "closed", name: "Closed", none: "None closed yet." },
] as const;

/** Where a case stands, in a few words. */
export function caseStands(c: Pick<OpsCase, "state" | "late" | "replied_at" | "reply_due_at">, time: (s: string) => string = fmtTime): string {
  if (c.state === "closed") return "Closed";
  if (c.state === "waiting") return "Answered: waiting for them";
  if (c.late) return `Late: was to be answered by ${time(c.reply_due_at)}`;
  if (!c.replied_at) return `To answer by ${time(c.reply_due_at)}`;
  return "They wrote again";
}

/** Who a case is from. */
export const caseFrom = (c: Pick<OpsCase, "person_id" | "person_name" | "contact">) => (c.person_id ? c.person_name || "No name" : c.contact);

const WAYS: Record<string, string> = { app: "their phone or browser", whatsapp: "WhatsApp", telegram: "Telegram", email: "email" };

/** "Sent by WhatsApp and email.", or what to do when nothing went. */
export function sentWords(sent: string[] | null, account: boolean): string {
  if (sent === null) return "Whether it was sent is not known.";
  if (sent.length) {
    const names = sent.map((w) => WAYS[w] ?? w);
    return `Sent to ${names.length > 1 ? `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}` : names[0]}.`;
  }
  return account ? "Not sent anywhere: they read it when they open Help in Taskiem." : "Not sent: call or write to them yourself.";
}
