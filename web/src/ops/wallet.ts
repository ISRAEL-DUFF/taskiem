// What the console says of a wallet, in plain words
// (docs/operator-console.md#wallets).

import { many } from "./business";
import type { MoneyHealth, OpsFault, OpsWalletState, PayoutHold, WalletProblem } from "./client";
import { ago } from "./MoneyAlarms";

/** Why iswallet gave a wallet no account number. */
export function numberWords(code: string): string {
  switch (code) {
    case "":
      return "iswallet has not answered yet.";
    case "OTHER":
      return "iswallet refused, and gave no code for why.";
    case "KYC_REQUIRED":
      return "iswallet needs more about its owner first, such as a BVN. Asking again helps only once iswallet has it.";
    default:
      return `iswallet refused: ${code.toLowerCase().replaceAll("_", " ")}.`;
  }
}

const SENT: Record<string, string> = { settled: "Paid", pending: "On its way", failed: "Not paid", reversed: "Sent back" };
export const sentWords = (s: string) => SENT[s] ?? s.replaceAll("_", " ");

/** When its money goes to its bank by itself. */
export function sweepWords(x: Pick<OpsWalletState, "sweep" | "sweep_day" | "sweep_time">): string {
  if (x.sweep === "weekly") return `Every ${(x.sweep_day ?? "week").replace(/^./, (c) => c.toUpperCase())}${x.sweep_time ? ` at ${x.sweep_time}` : ""}`;
  if (x.sweep === "above") return "Whenever it holds more than an amount the owner chose";
  return "No: someone withdraws by hand";
}

const WRONG: Record<WalletProblem["what"], string> = {
  no_number: "Its wallet has no account number",
  not_read: "Payments into it cannot be read back from iswallet",
  failed: "Its last withdrawal or automatic sweep failed",
  waiting: "A withdrawal was sent a day ago or more, and the bank has not said how it went",
};
export const wrongWords = (what: WalletProblem["what"]) => WRONG[what];

/** Why a withdrawal failed. Its connection is Taskiem's own, so there is
 * nothing for its owner to connect. */
export function outWords(f: OpsFault): string {
  if (f.class === "held") return "payments out were on hold. Nothing was sent.";
  const http = f.http ? ` (it answered ${f.http})` : "";
  if (f.connector.split("@")[0] !== "iswallet") return "it failed before iswallet was asked. Its page says where.";
  switch (f.class) {
    case "transient":
      return `iswallet did not answer, or was too busy${http}. It can be tried again.`;
    case "credential":
      return `iswallet refused Taskiem’s own connection${http}. Tell an engineer.`;
    default:
      return `iswallet refused it${http}. The usual reasons: too little in the wallet, a limit, or the bank account.`;
  }
}

const SCOPE: Record<PayoutHold["scope"], string> = {
  wallets: "from Taskiem wallets",
  all: "of every kind",
};

/** What stands still: "payments out from Taskiem wallets". */
export const heldWhat = (scope: PayoutHold["scope"]) => `payments out ${SCOPE[scope]}`;

const LATE: Record<string, [string, string]> = {
  withdrawal: ["withdrawal", "withdrawals"],
  payment: ["payment to someone", "payments to people"],
  purchase: ["order, invoice or purchase", "orders, invoices and purchases"],
  bill: ["supplier’s bill", "suppliers’ bills"],
  payout: ["payment by a business’s workflow", "payments by businesses’ workflows"],
  many: ["payment to several people", "payments to several people"],
  other: ["other payment", "other payments"],
};

/** Payments out that nobody knows the end of, by kind. */
export const lateWords = (late: Record<string, number>): string[] =>
  Object.keys(LATE)
    .filter((k) => late[k])
    .map((k) => many(late[k] ?? 0, ...(LATE[k] as [string, string])));

export interface Line {
  what: string;
  ok: boolean;
  text: string;
}

/** The health lines: is iswallet there, and is money being recorded? */
export function healthLines(h: MoneyHealth, time: (at: string) => string): Line[] {
  const out: Line[] = [];
  const a = h.iswallet;
  if (a)
    out.push({
      what: "iswallet",
      ok: !a.stopped && !a.failing,
      text: a.stopped ? `Has not answered Taskiem for a while: it last did ${ago(a.idle_seconds)}. Until it does, wallets cannot be opened or paid out of.` : a.failing ? "Did not answer Taskiem the last time it was asked. An alarm follows if that goes on for 20 minutes." : `Answers Taskiem: asked ${ago(a.idle_seconds)}.`,
    });
  const w = h.wallets;
  // A quiet day is only odd after one that was not.
  const quiet = w.in_day === 0 && w.in_day_before >= 10;
  out.push({
    what: "Money recorded",
    ok: !quiet,
    text: `${many(w.in_day, "payment")} into wallets in the last 24 hours, ${w.in_day_before.toLocaleString("en-NG")} in the 24 before.${w.last_in_at ? ` The last ${time(w.last_in_at)}.` : ""}`,
  });
  if (w.read_back > 0)
    out.push({
      what: "iswallet’s notices",
      ok: w.read_back * 5 < w.in_day,
      text: `Taskiem was not told of ${many(w.read_back, "payment")} in the last 24 hours, and found ${w.read_back === 1 ? "it" : "them"} by reading back. Money told this way shows up late.`,
    });
  const b = h.reading_back;
  if (b)
    out.push({
      what: "Reading back",
      ok: !b.stopped && w.not_read === 0,
      text: b.stopped ? `Stopped: it last ran ${ago(b.idle_seconds)}. A payment iswallet does not tell of is not recorded.` : w.not_read > 0 ? `Runs, but ${many(w.not_read, "wallet")} cannot be read.` : `Runs: last ${ago(b.idle_seconds)}.`,
    });
  return out;
}
