// What the operator console says of a business's messages, addresses and
// forms, in plain words (docs/operator-console.md#messages-and-addresses).

import type { OpsDevice, OpsOwnDomain, OpsFault, OpsFormState, OpsUnsent } from "./client";
import { when, type Time } from "./work";

const WAYS: Record<string, string> = { whatsapp: "WhatsApp", telegram: "Telegram", slack: "Slack", web: "Notification", sms: "SMS", email: "Email", app: "Chat in Taskiem" };
export const way = (channel: string) => WAYS[channel] ?? channel;

const KINDS: Record<string, string> = {
  approval: "asking someone to approve",
  school_approval: "asking someone to approve, for the school",
  school_family: "to a family of the school",
  run_outcome: "how a run ended",
  alert: "an alert",
  notice: "a notice",
  message: "a workflow’s message",
  invoice: "an invoice",
  balance: "what is left to pay",
  receipt: "a receipt",
  match: "a payment to match",
  money_daily: "the day’s money",
  sales_evening: "the evening’s sales",
  rider: "a delivery, to a rider",
  supplier: "an order, to a supplier",
  payment: "how a payment went",
  payment_batch: "how payments went",
  payee_paid: "to someone who was paid",
  payroll_run: "how payroll went",
};
/** A message by what it was for: "WhatsApp, a receipt". */
export const messageWords = (m: Pick<OpsUnsent, "channel" | "kind">) => `${way(m.channel)}, ${KINDS[m.kind] ?? m.kind.replaceAll("_", " ")}`;

/** Why a message was not sent, and who can do something about it. */
export function sendFault(f: OpsFault | null, channel: string): string {
  if (!f) return "No reason was kept.";
  const http = f.http ? ` (it answered ${f.http})` : "";
  const who = channel === "sms" ? "The SMS company" : channel === "email" ? "The email server" : way(channel);
  switch (f.class) {
    case "credential":
      return `${who} refused the account it was sent from${http}. For the business’s own number, the owner connects it again; for Taskiem’s, tell an Engineer.`;
    case "transient":
      return `${who} did not answer, or was too busy, each time${http}. It can be sent again.`;
    case "data":
      return `${who} refused the message or the number${http}. Sending it again will likely fail too: check the number with the business.`;
    case "unknown_outcome":
      return "It may have been sent: nobody can say.";
    default:
      return `${who} did not take it${http}.`;
  }
}

/** Where a domain or a website stands. */
export function domainWords(d: OpsOwnDomain, time: Time = when): string {
  if (d.verified_at && d.failing_since) return `Works, but its proof has been missing since ${time(d.failing_since)}: it stops about a day after that`;
  if (d.verified_at) return `Works${d.checked_at ? `, checked ${time(d.checked_at)}` : ""}`;
  if (d.unverified_at) return `Stopped ${time(d.unverified_at)}: its proof was gone`;
  return `Added ${time(d.created_at)}, and never shown to be theirs`;
}

/** Whether a form takes answers now, and if not why. */
export function formWords(f: OpsFormState, now = Date.now(), time: Time = when): string {
  if (f.suspended_at) return `Suspended by Taskiem ${time(f.suspended_at)}`;
  if (f.status !== "live") return f.status === "closed" ? "Closed by the business" : `Not open (${f.status.replaceAll("_", " ")})`;
  if (f.opens_at && Date.parse(f.opens_at) > now) return `Opens ${time(f.opens_at)}`;
  if (f.closes_at && Date.parse(f.closes_at) <= now) return `Closed ${time(f.closes_at)}, as it was set to`;
  if (f.full) return "Closed: it has all the answers it was set to take";
  return "Open";
}

/** One device that takes someone's notifications. */
export function deviceWords(d: OpsDevice, time: Time = when): string {
  const what = d.kind === "webpush" ? "A browser" : d.platform === "ios" ? "The app on an iPhone" : d.platform === "android" ? "The app on Android" : "The app on a phone";
  const where = d.tenant_id ? (d.business ? `, for ${d.business}` : ", for their own money") : "";
  const how = !d.signed_in ? "signed out, so nothing is sent" : d.failing_since ? `not reached since ${time(d.failing_since)}` : d.last_ok_at ? `last reached ${time(d.last_ok_at)}` : "nothing sent yet";
  return `${what}${where}: ${how}`;
}

/** The form's id in what was typed: the id, or the form's address. */
export function formIn(typed: string): string {
  const path = typed.trim().replace(/[?#].*$/, "").replace(/\/+$/, "");
  const last = path.split("/").pop() ?? "";
  return /^[a-z0-9]{12}$/.test(last) ? last : "";
}
