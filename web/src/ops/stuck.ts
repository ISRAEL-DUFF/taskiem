// The words of Stuck work and Connected services (docs/operator-console.md#stuck-work).

import { dayWords, many } from "./business";
import type { OpsPlatformKey, OpsService, OpsStuckKind } from "./client";
import { when } from "./work";

/** What it means, what happens by itself, and what trying again does. */
const ABOUT: Record<string, string> = {
  orders: "Orders placed on a business’s page over 10 minutes ago. The customer has had no answer, and the business does not see them yet.",
  forms: "Forms filled in over 10 minutes ago. The business does not see them yet.",
  unread: "Sent in the last 3 days, and dropped because our own key did not open them. They cannot be got back: tell the business. If there are many, the public pages and the server have different keys.",
  family: "What parents asked on a school’s family page over 10 minutes ago.",
  emails: "Emails sent to a business’s Taskiem address over 10 minutes ago.",
  kept: "Forms people began and did not finish, for the business to write to them.",
  bill_copies: "Invoices that a linked business should see as bills. Tried 5 times or more, and tried again every hour.",
  order_copies: "Orders, prices and stock between two linked businesses. Tried 5 times or more, and tried again every hour.",
  refunds: "Money a business should send back to a linked business that paid for an order. Tried 5 times or more, and tried again every hour. The buyer is without its money until then, and it is never sent twice.",
  form_files: "Files people sent with a form that has since been deleted. They should have gone within a day: keeping them breaks our privacy promise.",
  table_keys: "The key a business’s data tables use is replaced two weeks before it ends, and could not be. Its tables stop when it ends.",
  tables: "Data tables that did not finish being set up. They are tried again only when the business opens Tables, or from here.",
  webhooks: "What another service should send us and does not. A lost one is made again when tried again. Often the business has to connect the service again.",
  polls: "Services Taskiem asks for news by itself, that have not answered for over an hour. Asked again every few minutes. Often the business has to connect the service again.",
  own_keys: "Businesses that keep their own encryption key, when it does not answer. Their workflows wait, and go on by themselves once it does.",
};
export const stuckAbout = (kind: string) => ABOUT[kind] ?? "";

/** What each thing dropped or not copied was. */
const WHAT: Record<string, string> = {
  orders: "an order", forms: "a form", family: "a request from a family", emails: "an email", kept: "a form not finished",
  order: "the order", mirror: "how the order stands", invoice: "its invoice", receipt: "its receipt", prices: "the price list", credit: "the credit check", start: "a workflow to start", stock: "the stock", adjust: "a short delivery",
  unpaid: "an order never paid for, to be closed", accept: "an order to accept by itself", blocked: "the orders of one that was blocked", switch: "a change of who may pay later",
};
export const whatWaits = (kind: string, name: string) => (kind === "unread" || kind === "order_copies" ? (WHAT[name] ?? name) : null);

/** Those with something waiting. */
export const waitingKinds = (list: OpsStuckKind[]) => list.filter((k) => k.count > 0);

export function stuckSummary(list: OpsStuckKind[]): string {
  const w = waitingKinds(list);
  const loud = w.filter((k) => k.alarm !== "none");
  if (w.length === 0) return "Nothing waits too long.";
  if (loud.length === 0) return "Nothing of ours waits too long. Some businesses’ own connections need a look.";
  return `${loud.map((k) => many(k.count, k.one, k.more)).join(", ")}.`;
}

export function serviceBadge(s: OpsService): { text: string; tone: "ok" | "warn" | "danger" | "" } {
  if (s.state === "failing") return { text: "Failing", tone: "danger" };
  if (s.state === "look") return { text: "Some fail", tone: "warn" };
  if (s.state === "quiet") return { text: "Not used lately", tone: "" };
  return { text: "Working", tone: "ok" };
}

const HOW: Record<string, string> = { "too slow": "it took too long", "no answer": "it could not be reached", "http 429": "it said there were too many requests" };
/** How it fails, in a few words. */
export const howItFails = (fault: string | null) => (!fault ? "" : (HOW[fault] ?? `it answered with error ${fault.replace("http ", "")}`));

export function serviceWords(s: OpsService): string {
  const all = s.ok + s.refused + s.failed;
  const how = howItFails(s.fault);
  const for_ = s.businesses > 1 ? many(s.businesses, "business", "businesses") : "one business";
  return `${s.failed} of ${many(all, "call")} in the last hour got no answer, for ${for_}${how ? `: ${how}` : ""}.`;
}

const ended = (k: OpsPlatformKey) => !!k.ends_at && Date.parse(k.ends_at) <= Date.now();

export function keyBadge(k: OpsPlatformKey): { text: string; tone: "ok" | "warn" | "danger" } {
  if (k.down) return { text: "Does not work", tone: "danger" };
  if (ended(k)) return { text: "Ended", tone: "danger" };
  if (k.bad) return { text: "Ends within a week", tone: "danger" };
  if (k.warns) return { text: "Ends soon", tone: "warn" };
  return { text: "Working", tone: "ok" };
}

const KEY_ABOUT: Record<string, string> = {
  root_key: "Every business’s connections and secrets open with it. Checked every minute.",
  data_tables: "Makes and renews businesses’ data tables. Checked every 6 hours, and every 5 minutes while it fails.",
  speech_model: "Turns voice commands and voice notes into words. Read when the server starts.",
};
export function keyWords(k: OpsPlatformKey): string {
  const said = [KEY_ABOUT[k.key] ?? ""];
  if (k.down) said.unshift(`It has not worked${k.bad_since ? ` since ${when(k.bad_since)}` : ""}.`);
  if (k.ends_at) said.push(`It ${ended(k) ? "ended" : "ends"} on ${dayWords(k.ends_at.slice(0, 10))}.`);
  return said.filter(Boolean).join(" ");
}

export function servicesSummary(list: OpsService[], keys: OpsPlatformKey[]): string {
  const bad = keys.filter((k) => k.bad || k.warns).length;
  const failing = list.filter((s) => s.state === "failing");
  const said: string[] = [];
  if (failing.length) said.push(`${failing.map((s) => s.name).join(", ")} ${failing.length === 1 ? "does" : "do"} not answer.`);
  if (bad) said.push(`${many(bad, "key or model", "keys and models")} of ours to look at.`);
  return said.length ? said.join(" ") : list.length ? "Every service used in the last hour answers." : "No service has been called in the last week.";
}
