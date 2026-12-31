// Words for public holidays, reading payouts and the app's versions
// (docs/operator-console.md#public-holidays).

import { many } from "./business";
import type { OpsAppVersion, OpsHoliday, OpsPayoutRead } from "./client";
import { service } from "./work";

/** "Friday 26 March 2027". */
export const weekdayOf = (d: string): string =>
  new Date(`${d}T12:00:00+01:00`).toLocaleDateString("en-GB", { timeZone: "Africa/Lagos", weekday: "long", day: "numeric", month: "long", year: "numeric" }).replace(",", "");

/** Where a holiday comes from, and who gave it. */
export const holidayFrom = (h: OpsHoliday): string =>
  h.from === "staff" ? `Added by ${(h.by ?? "").replace(/^operator:/, "")}` : h.from === "server" ? "From the server’s settings" : "";

/** 1.10.0 is newer than 1.9.0. */
export function compareVersions(a: string, b: string): number {
  const x = a.split(".").map(Number), y = b.split(".").map(Number);
  for (let i = 0; i < 3; i++) if ((x[i] ?? 0) !== (y[i] ?? 0)) return (x[i] ?? 0) - (y[i] ?? 0);
  return 0;
}

export const phonesOf = (v: OpsAppVersion): number => v.android + v.ios;

/** How many phones a lowest version would shut out until they update: "3 of 6 phones would have to update (50%)." */
export function shutOut(older: number, phones: number): string {
  if (older === 0) return "Every phone in use has it already.";
  return `${older.toLocaleString("en-NG")} of ${many(phones, "phone", "phones")} would have to update before using the app again (${Math.max(1, Math.round((100 * older) / phones))}%).`;
}

/** The versions the lowest can be raised to: above it, and on every kind of phone in use. */
export function raisable(list: OpsAppVersion[], minimum: string): { version: string; older: number }[] {
  const phones = list.reduce((n, v) => n + phonesOf(v), 0);
  const out: { version: string; older: number }[] = [];
  for (const { version } of list) {
    if (!version || compareVersions(version, minimum) <= 0) continue;
    const there = list.filter((v) => v.version && compareVersions(v.version, version) >= 0);
    const missing = (["android", "ios"] as const).some((os) => list.some((v) => v[os] > 0) && !there.some((v) => v[os] > 0));
    if (!missing) out.push({ version, older: phones - there.reduce((n, v) => n + phonesOf(v), 0) });
  }
  return out;
}

/** What cannot be read of a business's, in one or two sentences. */
export function readWords(x: OpsPayoutRead): string[] {
  const out: string[] = [];
  const why = (f: OpsPayoutRead["fault"]) => (f ? ` ${readFault(f)}` : "");
  if (x.failures >= 3) out.push(`Its payouts could not be read ${x.failures} times in a row.${why(x.fault)}`);
  if (x.terminals_failing > 0) out.push(`The sales of ${x.terminals_failing} of its ${many(x.terminals, "terminal", "terminals")} could not be read, 3 times or more in a row.${why(x.terminal_fault)}`);
  return out;
}

/** Why a payment company cannot be read, and who can put it right. */
function readFault(f: NonNullable<OpsPayoutRead["fault"]>): string {
  const who = companyName(f.connector);
  const http = f.http ? ` (it answered ${f.http})` : "";
  switch (f.class) {
    case "credential":
      return `${who} refused the business’s connection${http}. The owner connects it again in Connections.`;
    case "transient":
      return `${who} did not answer, or was too busy${http}. Taskiem keeps asking.`;
    case "schema_drift":
      return `${who} answers differently from before, so Taskiem cannot read it. Tell an Engineer.`;
    default:
      return `${who} refused what it was asked${http}. If many businesses have this, tell an Engineer.`;
  }
}

export const companyName = (connector: string): string => service(connector);
