// What the console says of the daily check of Taskiem's records, in plain
// words (docs/operator-console.md#records).

import { naira } from "../lib/invoices";
import { many } from "./business";
import type { OpsRecordsDay, OpsRecordsDifference, OpsRecordsWrong } from "./client";

const COMPANY = { iswallet: "iswallet", paystack: "Paystack" };
export const company = (s: OpsRecordsDay["source"]) => COMPANY[s];

/** How a day stands, in a word. */
export function dayState(d: OpsRecordsDay): "agrees" | "differs" | "failed" | "waiting" {
  if (d.differ) return "differs";
  if (d.failed) return "failed";
  return d.waiting || !d.looked ? "waiting" : "agrees";
}

export function dayWords(d: OpsRecordsDay): string {
  if (!d.looked) return "Not looked at yet.";
  const wallets = d.source === "iswallet";
  const out: string[] = [];
  if (d.differ) out.push(wallets ? `${many(d.differ, "wallet")} of ${d.looked.toLocaleString("en-NG")} ${d.differ === 1 ? "does" : "do"} not agree, by ${naira(d.kobo)}.` : `Does not agree, by ${naira(d.kobo)}.`);
  if (d.failed) out.push(wallets ? `${many(d.failed, "wallet")} could not be looked at.` : "Could not be looked at.");
  if (!d.differ && !d.failed) out.push(wallets ? (d.looked === 1 ? "The one wallet looked at agrees." : `All ${d.looked.toLocaleString("en-NG")} wallets looked at agree.`) : "");
  if (d.waiting) out.push(`${wallets ? many(d.waiting, "wallet") : "It"} will be looked at again.`);
  return out.filter(Boolean).join(" ");
}

export function differenceWords(x: OpsRecordsDifference, source: OpsRecordsDay["source"]): string {
  const by = company(source);
  const way = source === "paystack" ? "paid for a plan" : x.in ? "in" : "out";
  if (x.what === "amount") return `${naira(x.kobo)} ${way} at ${by}, and ${naira(x.ours ?? 0)} here.`;
  if (x.what === "not_here") return `${naira(x.kobo)} ${way}, which ${by} has and Taskiem does not.`;
  return `${naira(x.kobo)} ${way}, which Taskiem has and ${by} does not.`;
}

export function failWords(x: OpsRecordsWrong): string {
  const by = company(x.source);
  if (x.fault === "down") return `${by} did not answer.`;
  if (x.fault === "key") return `${by} refused Taskiem’s key.`;
  if (x.fault === "many") return `${by} has more payments that day than can be read at once.`;
  return "It could not be looked at.";
}

/** What someone does about it. */
export function nextWords(x: OpsRecordsWrong): string {
  if (x.again) return "It is looked at again by itself.";
  if (x.state === "failed") return "Look at it again. If it fails once more, tell an engineer.";
  const f = x.found;
  if (x.source === "paystack") return "Find the payment in Paystack by its reference. Refund it there, or tell an engineer that the plan was not given.";
  if (f.some((d) => d.what === "not_here" && d.in)) return "Look again: that reads the wallet’s missed payments back first. If it still differs, ask iswallet about the reference.";
  return "Look for it in Money alarms first. If it is not there, ask iswallet about the reference.";
}

const DAY = new Intl.DateTimeFormat("en-GB", { weekday: "short", day: "numeric", month: "short", timeZone: "UTC" });
/** "Sun 27 Dec" */
export const dayName = (d: string) => DAY.format(new Date(`${d}T00:00:00Z`));
