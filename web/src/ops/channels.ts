// The words of Message channels (docs/operator-console.md#message-channels).

import type { OpsChannel, OpsWANumber } from "./client";
import { sentence } from "./jobs";
import { when } from "./work";

/** Down, or no longer set up. */
export const isDown = (c: OpsChannel) => c.state === "down" || c.state === "gone";
/** It works, and someone must act before it stops. */
export const warns = (c: OpsChannel) => !isDown(c) && c.state !== "off" && (!!c.note || c.balance_low);

/** What to look at: the ones that are down first, and those most messages go by before others. */
export const channelsToLookAt = (list: OpsChannel[]): OpsChannel[] => {
  const rank = (c: OpsChannel) => (isDown(c) ? 0 : 2) + (c.main ? 0 : 1);
  return list.filter((c) => isDown(c) || warns(c) || c.state === "look").sort((a, b) => rank(a) - rank(b));
};

export function channelBadge(c: OpsChannel): { text: string; tone: "ok" | "warn" | "danger" | "" } {
  switch (c.state) {
    case "down":
      return { text: "Down", tone: "danger" };
    case "gone":
      return { text: "Not set up", tone: "danger" };
    case "look":
      return { text: "To look at", tone: "warn" };
    case "off":
      return { text: "Taken off", tone: "" };
    case "quiet":
      return { text: "Not checked", tone: "" };
    default:
      return { text: "Working", tone: "ok" };
  }
}

/** What is wrong, in a sentence or two. */
export function channelWords(c: OpsChannel): string {
  const since = c.since ? ` since ${when(c.since)}` : "";
  if (c.state === "gone") return `It has not been checked${since}: it is no longer set up on the server, or its own process is not running.`;
  if (c.state === "down" && c.sending) return `It answers, but has refused every message${since}.`;
  if (c.state === "down") return `It has not answered${since}.`;
  const said: string[] = [];
  if (c.since) said.push(c.sending ? `It refused a message ${when(c.since)}. If it refuses three in a row, it counts as down.` : `It did not answer ${when(c.since)}. If it does not answer again, it counts as down.`);
  if (c.balance_low) said.push("The money left with it is running out: messages stop when it is gone.");
  if (c.note) said.push(`${sentence(c.note)}.`);
  return said.join(" ");
}

/** What is left with a provider, in its own money. */
export function money(c: Pick<OpsChannel, "balance" | "currency">): string {
  if (c.balance == null) return "";
  const n = c.balance.toLocaleString("en-NG", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  return c.currency === "NGN" ? `₦${n}` : `${c.currency ? `${c.currency} ` : ""}${n}`;
}

/** One line for all of them. */
export function channelSummary(list: OpsChannel[]): string {
  const on = list.filter((c) => c.state !== "off");
  const down = on.filter(isDown);
  const [first] = down;
  if (first && down.length === 1) return `${first.label} is ${first.state === "gone" ? "no longer set up" : "down"}.`;
  if (down.length > 1) return `${down.length} channels are down: ${down.map((c) => c.label).join(", ")}.`;
  if (on.length === 0) return "No channel has been checked here yet.";
  const look = channelsToLookAt(on).length;
  return look > 0 ? `Every channel works, and ${look} ${look === 1 ? "has" : "have"} something to look at.` : "Every channel works.";
}

const QUALITY: Record<string, string> = { green: "Good", yellow: "Medium", red: "Low" };

/** How Meta sees a business's own number. */
export function numberState(n: OpsWANumber): { text: string; tone: "ok" | "warn" | "danger" | "" } {
  if (n.stopped_at) return { text: "Switched off", tone: "danger" };
  if (n.error != null) return { text: "Does not work", tone: "danger" };
  if (!n.checked_at) return { text: "Not checked yet", tone: "" };
  const s = (n.status ?? "").toLowerCase();
  if (s && s !== "connected") return { text: sentence(s.replaceAll("_", " ")), tone: s === "pending" ? "warn" : "danger" };
  if (n.quality?.toLowerCase() === "red") return { text: "Poor quality", tone: "warn" };
  return { text: "Working", tone: "ok" };
}

export const qualityWords = (q: string | null) => QUALITY[(q ?? "").toLowerCase()] ?? "Not known";
