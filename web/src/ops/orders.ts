// What an order's page in the operator console says, in plain words
// (docs/operator-console.md#find-an-order).

import { naira } from "../lib/invoices";
import { many } from "./business";
import type { OpsOrder, OpsOrderDelivery } from "./client";
import { runWords, when, type Time } from "./work";

export const WHY_FAILED: Record<string, string> = {
  unreachable: "the customer could not be reached",
  not_home: "nobody was there",
  no_money: "the customer did not have the money",
  refused: "the customer refused it",
  another_day: "the customer wants it another day",
  wrong_address: "the address was wrong",
};

const HOLD: Record<string, string> = {
  blocked: "the buyer is on the business’s blocked list",
  again: "it looks like the same order again",
  not_taken: "this buyer did not take orders before",
};

/** One rider's turn, in a line. */
export function deliveryWords(d: OpsOrderDelivery, time: Time = when): string {
  const at = (t: string | null) => (t ? ` ${time(t)}` : "");
  switch (d.status) {
    case "offered":
      return `Offered to a rider${at(d.offered_at)}: no answer yet`;
    case "declined":
      return `A rider said no${at(d.offered_at)}`;
    case "passed":
      return `A rider did not answer in time${at(d.offered_at)}`;
    case "withdrawn":
      return `Taken back from a rider${at(d.offered_at)}`;
    case "accepted":
      return `A rider took it${at(d.accepted_at)}, and has not picked it up`;
    case "picked_up":
      return `Picked up${at(d.picked_up_at)}`;
    case "arrived":
      return `At the door since${at(d.arrived_at)}`;
    case "delivered":
      return `Delivered${at(d.delivered_at)}${d.proof ? ", with proof" : ", with no proof"}`;
    case "released":
      return `The rider gave it back${at(d.accepted_at)}`;
    case "failed":
      return `Not delivered${at(d.failed_at)}: ${WHY_FAILED[d.why] ?? "no reason given"}`;
    default:
      return d.status.replaceAll("_", " ");
  }
}

const TIMED = ["booking", "hire", "space", "class", "tickets"];

/** Why an order is where it is, what matters most first: what Support tells
 * whoever asks. Empty when nothing holds it. */
export function whatHolds(x: OpsOrder, time: Time = when): string[] {
  const out: string[] = [];
  const say = (when: unknown, text: string) => when && out.push(text);
  const owed = x.total_kobo + x.extra_kobo;
  const due = x.deposit_kobo ?? owed;

  // Over.
  if (x.status === "refund_due") {
    out.push(`It is over, and the business owes the customer ${naira(x.refund_kobo)}. The business sends it back: Taskiem does not.`);
    say(x.refunds.some((r) => r.kind === "payment" && r.status === "failed"), "The business tried to pay it back, and that payment failed.");
  }
  say(x.status === "declined", `The business declined it${x.decided_at ? ` ${time(x.decided_at)}` : ""}.`);
  say(x.status === "expired", x.payment === "none" || x.payment === "on_delivery" ? "Nobody accepted it in time, so it closed." : "It was not paid in time, so it closed.");
  say(x.status === "cancelled", "It was cancelled.");
  say(x.status === "refunded", `It was refunded${x.refunded_at ? ` ${time(x.refunded_at)}` : ""}.`);
  const items = x.refunds.filter((r) => r.kind === "item" && r.status !== "refunded");
  say(items.length, `${many(items.length, "item")} taken off it ${items.length === 1 ? "is" : "are"} still to be refunded: ${naira(items.reduce((a, r) => a + r.kobo, 0))}.`);
  say(x.shares.late_count, `${many(x.shares.late_count, "share")} (${naira(x.shares.late_kobo)}) came when it could no longer be taken. The business sends ${x.shares.late_count === 1 ? "it" : "them"} back.`);
  if (["declined", "expired", "cancelled", "refunded", "refund_due", "no_show"].includes(x.status)) return out;
  if (x.status === "completed") return out;

  // Before the business can act.
  const to = x.expires_at ? ` It closes ${time(x.expires_at)} if it is not.` : "";
  if (x.status === "awaiting_payment") {
    say(x.shares.count, `${x.shares.paid} of ${many(x.shares.count, "share")} paid: it waits for the rest.${to}`);
    say(!x.shares.count && !x.paid_kobo, `The customer has not paid.${x.has_link ? "" : " No payment page was made for it."}${to}`);
    say(!x.shares.count && x.paid_kobo, `The customer paid ${naira(x.paid_kobo)} of ${naira(due)}.${to}`);
  }
  say(x.waitlist, "It is on a waiting list: the business has not offered it a place.");
  say(x.status === "price_changed", "Prices changed after it was made: the customer has to say yes to the new ones.");
  say(x.status === "changed", "The customer asked to change it: the business has to accept.");
  say(x.status === "proposed", "The business has to confirm it.");
  if (x.desk) {
    say(x.desk.hold, `The order desk holds it: ${HOLD[x.desk.hold] ?? "a manager must let it through"}. A manager lets it through or not.`);
    say(x.desk.state === "new" && !x.desk.hold && !x.desk.given, "It is on the order desk, and nobody has been given it.");
    say(
      x.desk.state === "new" && !x.desk.hold && x.desk.given,
      `The order desk has not confirmed it with the buyer${x.desk.attempts ? `: called ${many(x.desk.attempts, "time")} and not reached` : ""}${x.desk.call_at ? `. To call again ${time(x.desk.call_at)}` : ""}.`,
    );
    say(x.desk.delivery === "retry", `Its delivery failed, and it goes out again${x.desk.retry_at ? ` ${time(x.desk.retry_at)}` : ""}.`);
    say(x.desk.delivery === "failed", "Its delivery failed, and the desk has not said what is next.");
  }
  say((x.status === "received" || x.status === "paid") && x.stage === "to_accept", `${x.paid_at ? "It is paid, and the" : "The"} business has not accepted it.`);

  // Accepted, and not sent.
  const going = x.deliveries.find((d) => ["offered", "accepted", "picked_up", "arrived", "delivered"].includes(d.status));
  const accepted = x.status === "accepted" || (x.status === "paid" && x.stage !== "to_accept");
  if (going) say(going.status !== "delivered", `${deliveryWords(going, time)}.`);
  else if (accepted && x.fulfilment === "delivery" && !TIMED.includes(x.kind)) {
    const last = x.deliveries[0];
    out.push(last ? `${deliveryWords(last, time)}. No rider in Taskiem has it now.` : "The business accepted it, and no rider in Taskiem has been given it.");
  }
  say(accepted && x.fulfilment === "pickup" && !TIMED.includes(x.kind), x.stage === "ready" ? "It is ready, and waits for the customer to pick it up." : "The business has not said it is ready to pick up.");
  say(x.trade?.over_limit_at && !x.trade.ready_at, "It is over the credit limit between the two businesses: the seller has to agree.");
  say(x.trade?.short_at, "The buyer said it came short.");
  say(x.trade?.cancel_asked_at, "The buyer asked to cancel it.");
  const r = x.run;
  say(r && (r.approval || r.fault || r.status === "queued"), `Its workflow: ${r ? runWords(r, time) : ""}`);
  return out;
}

export const MESSAGE: Record<string, string> = { pending: "Waiting to go", held: "Kept, in case the first fails", sent: "Sent", dead: "Failed", unknown: "Sent, or not: nobody can say", dropped: "Not needed" };

/** What was paid towards it. paid_kobo counts parts alone: an order paid at
 * once has only the time. */
export const paid = (x: Pick<OpsOrder, "paid_kobo" | "paid_at" | "deposit_kobo" | "total_kobo" | "extra_kobo">) => x.paid_kobo || (x.paid_at ? (x.deposit_kobo ?? x.total_kobo + x.extra_kobo) : 0);

/** How a payment came to count towards it (storefront_order_payments.how). */
export const HOW: Record<string, string> = { exact: "matched by its amount", suggested: "matched by the business", suggested_auto: "matched by itself", manual: "written down by the business" };

const PAY: Record<string, string> = { at_order: "When it is ordered", after_accept: "After the business accepts", on_delivery: "On delivery", none: "Not through Taskiem" };
export const payWords = (p: string) => PAY[p] ?? p.replaceAll("_", " ");

/** Who brought it to a status. */
export const BY: Record<string, string> = { person: "by the business", customer: "by the customer", itself: "by itself", "": "" };
