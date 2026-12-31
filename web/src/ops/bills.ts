// What the console says of purchases and riders' pay, in plain words
// (docs/operator-console.md#airtime-and-bills).

import { naira } from "../lib/invoices";
import { many } from "./business";
import type { OpsLinkBills, OpsPurchase, OpsRiderPay, OpsWalletPays } from "./client";

const CATEGORY: Record<string, string> = { airtime: "Airtime", data: "Data", electricity: "Electricity", tv: "TV" };
export const categoryWords = (c: string) => CATEGORY[c] ?? c;

/** "Data, MTN 1GB" */
export function boughtWords(p: Pick<OpsPurchase, "category" | "biller" | "product" | "prepaid">): string {
  const kind = p.category === "electricity" && p.prepaid ? "Prepaid electricity" : categoryWords(p.category);
  return `${kind}, ${p.biller}${p.product && p.category !== "electricity" ? ` ${p.product}` : ""}`;
}

const STATUS: Record<string, string> = {
  prepared: "Never confirmed",
  cancelled: "Cancelled before it was sent",
  waiting_ok: "Waits for a yes in the business",
  rejected: "Turned down in the business",
  sending: "On its way",
  paid: "Delivered",
  failed: "Not delivered",
  reversed: "Sent back",
  unknown: "Nobody knows",
};
export const purchaseStatus = (p: Pick<OpsPurchase, "status" | "stuck">) => (p.stuck ? "Nobody knows how it ended" : (STATUS[p.status] ?? p.status.replaceAll("_", " ")));

export function whyWords(p: Pick<OpsPurchase, "why">): string {
  return p.why === "other" ? "iswallet or the biller did not deliver it. Their words, if any, are the buyer’s to read." : p.why;
}

/** "12 bought, 2 not delivered; 1 stopped by the buyer’s side" */
export function billerWords(all: number, failed: number, theirs: number): string {
  if (all === 0) return "None bought";
  const bad = failed ? `${failed} not delivered (${Math.round((100 * failed) / Math.max(1, all - theirs))}%)` : "none failed";
  return `${all.toLocaleString("en-NG")} bought, ${bad}${theirs ? `; ${theirs} stopped by the buyer’s side` : ""}`;
}

export function betweenWords(x: OpsLinkBills): string[] {
  const out = [`${many(x.paid, "bill")} paid from Taskiem in the last 30 days.`];
  if (x.late) out.push(`${many(x.late, "payment")} on the way for more than a day.`);
  if (x.unknown) out.push(`${many(x.unknown, "payment")} nobody knows the end of.`);
  if (x.unmatched) out.push(`${many(x.unmatched, "payment")} the bank confirmed 3 days ago or more, and the supplier has not matched. The two businesses put ${x.unmatched === 1 ? "it" : "those"} right.`);
  return out;
}

export function fromWalletWords(x: OpsWalletPays): string[] {
  const out = [`${many(x.paid, "order or invoice", "orders and invoices")} paid from a Taskiem wallet and counted, in the last 30 days.`];
  if (x.late) out.push(`${many(x.late, "payment")} arrived an hour ago or more and not counted yet. Taskiem keeps trying.`);
  if (x.slow) out.push(`${many(x.slow, "payment")} on the way for more than a day.`);
  if (x.unmatched) out.push(`${many(x.unmatched, "payment")} the order or invoice could not take. ${x.unmatched === 1 ? "It waits" : "They wait"} in the business’s To match.`);
  return out;
}

/** What came of asking iswallet again. */
export function cameWords({ came, did, provider }: { came: string; did: string; provider: string }): string {
  const by = provider || "iswallet";
  if (did === "settle") return `${by} says it was ${came === "delivered" ? "delivered" : "not delivered"}. It stopped before anyone knew, so two people settle it in Money alarms.`;
  if (did === "differs") return `${by} says it was ${came === "delivered" ? "delivered" : "not delivered"}, which is not what Taskiem has. Nothing was changed: tell an engineer.`;
  if (did === "busy") return `${by} has its end, and Taskiem is working on it now. Look again in a minute.`;
  if (did === "token") return `${by} gave the token that was missing. It is kept for the buyer: send it to them.`;
  if (did === "moved") return came === "delivered" ? `${by} says it was delivered. The purchase goes on, and its buyer is told.` : `${by} says it was not delivered, and the money is back. Its buyer is told.`;
  switch (came) {
    case "delivered":
      return `${by} says it was delivered, as Taskiem has it.`;
    case "failed":
      return `${by} says it was not delivered, as Taskiem has it.`;
    case "on_its_way":
      return `${by} has it, and the biller has not said yet. Ask again later.`;
    case "no_record":
      return `${by} has no record of it. If it was sent just now, ask again in 15 minutes.`;
    default:
      return `${by} did not answer. Ask again in a few minutes.`;
  }
}

export function riderPayWords(b: Pick<OpsRiderPay, "stopped" | "stopped_kobo" | "unsure" | "slow" | "riders_late" | "cash_kobo">): string[] {
  const out: string[] = [];
  if (b.stopped) out.push(`${many(b.stopped, "payout")} stopped, ${naira(b.stopped_kobo)} in all. The business checks its bank, then marks any that did not arrive as not paid.`);
  if (b.unsure) out.push(`${many(b.unsure, "payout")} that may or may not have left.`);
  if (b.slow) out.push(`${many(b.slow, "payout")} on the way for 3 days or more, most likely waiting for a yes in the business.`);
  if (b.riders_late) out.push(`${many(b.riders_late, "rider")} holding ${naira(b.cash_kobo)} of its cash past its limit.`);
  return out;
}
