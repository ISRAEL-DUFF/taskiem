// What the Growth page says, in plain words (docs/operator-console.md#growth).

import { AREA_NAMES, type AreaKey } from "../lib/areas";
import { change } from "./home";
import type { OpsTrialMonth, OpsUse } from "./client";

/** "34% of 35 whose trial is over": those still on trial are not counted
 * either way; one that paid before its trial was over is. */
export function paidWords(m: OpsTrialMonth): string {
  const over = m.started - m.on_trial;
  if (over <= 0) return "None is over yet";
  return `${Math.round((100 * m.paid) / over)}% of ${over.toLocaleString("en-NG")} whose trial is over`;
}

/** Those whose trial is over, that did not pay and do not have it free. */
export const didNot = (m: OpsTrialMonth) => Math.max(0, m.started - m.paid - m.on_trial - m.free);

export const monthName = (m: string) => new Date(`${m}-15T12:00:00Z`).toLocaleDateString("en-GB", { month: "long", year: "numeric", timeZone: "UTC" });

export const areaName = (a: string) => AREA_NAMES[a as AreaKey] ?? a;

export function useWords(u: OpsUse): { share: number; text: string; change: string } {
  const share = u.on > 0 ? Math.round((100 * u.used) / u.on) : 0;
  return {
    share,
    text: u.on > 0 ? `${share}% of ${u.on.toLocaleString("en-NG")} with it on` : "Nobody has it on",
    change: u.used_then === null ? "Not counted 30 days before" : change(u.used, u.used_then),
  };
}

/** "Online shop, Orders"; "Workflows only" when it used no part. */
export const usedWords = (used: string[]) => (used.length ? used.map(areaName).join(", ") : "Workflows or its wallet only");
