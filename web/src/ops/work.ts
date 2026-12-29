// What the operator console says of a business's automation, in plain words
// (docs/operator-console.md#automation-of-a-business).

import { fmtTime } from "../ui";
import type { OpsFault, OpsRun, OpsRunStep, OpsWorkflow } from "./client";

export type Time = (s: string) => string;
/** A time inside a sentence: "today, 07:29". */
export const when: Time = (s) => fmtTime(s).replace(/^(To|Yester)day/, (d) => d.toLowerCase());

const SERVICES: Record<string, string> = { googlesheets: "Google Sheets", opay: "OPay", opay_business: "OPay", moniepoint_pos: "Moniepoint", africastalking: "Africa’s Talking", xenibase: "the business’s tables", notify: "sending a message", storefront: "the order itself", desk: "the order desk", whatsapp: "WhatsApp" };

/** A connector as people know it. */
export function service(id: string): string {
  const k = id.split("@")[0] ?? "";
  return SERVICES[k] ?? (k ? k.charAt(0).toUpperCase() + k.slice(1) : "a step of its own");
}

/** What kind of thing went wrong; never what the error said. */
export function faultWords(f: OpsFault): string {
  const who = f.connector ? service(f.connector) : "a service";
  const http = f.http ? ` (it answered ${f.http})` : "";
  switch (f.class) {
    case "held":
      return "Taskiem had payments out on hold, so nothing was sent. It can be sent again once they are back on.";
    case "credential":
      return `${who} refused the business’s connection, or it is not connected${http}. The owner connects it again in Connections.`;
    case "transient":
      return `${who} did not answer, or was too busy, each time it was tried${http}. It can be tried again.`;
    case "data":
      return `${who} refused what it was sent: something in the order or the workflow is missing or wrong${http}.`;
    case "schema_drift":
      return `${who} answers differently from before, so the workflow could not read it.`;
    case "unknown_outcome":
      return `Nobody knows if ${f.connector ? `what was asked of ${who}` : "a step"} happened. Someone in the business checks, and says so on the run.`;
    default:
      return `A step of the workflow could not be done${f.connector ? ` (${who})` : ""}${http}. Whoever made the workflow looks at it.`;
  }
}

const RUN: Record<string, string> = {
  queued: "Waiting for its turn",
  running: "Running",
  waiting: "Waiting",
  needs_reconciliation: "Stopped until someone checks it",
  completed: "Finished",
  failed: "Failed",
  cancelled: "Cancelled",
};
export const runStatus = (s: string) => RUN[s] ?? s.replaceAll("_", " ");

/** Where a run stands, in a line. */
export function runWords(r: OpsRun, time: Time = when): string {
  if (r.status === "queued") return r.queue === "tenant" ? "Waiting for its turn: the business is running as many workflows as its plan allows." : "Waiting for its turn: this workflow runs only so many at once.";
  if (r.approval) return `Waiting since ${time(r.approval)} for someone in the business to approve it.`;
  if (r.fault) return `${runStatus(r.status)}${r.fault.at ? ` ${time(r.fault.at)}` : ""}. ${faultWords(r.fault)}`;
  return `${runStatus(r.status)}${r.ended_at ? ` ${time(r.ended_at)}` : r.last_at ? `, last moved ${time(r.last_at)}` : ""}.`;
}

const STARTS: Record<string, string> = {
  webhook: "another system’s call",
  schedule: "the clock",
  connector_event: "a connected service",
  ussd: "a USSD code",
  storefront: "its page",
  form: "a form",
  email: "an email",
  invoice: "an invoice",
  link: "a linked business",
};

/** What starts a workflow: "its page, or the clock". */
export function startsWords(w: Pick<OpsWorkflow, "starts" | "tool">): string {
  const all = [...w.starts.map((s) => STARTS[s] ?? s.replaceAll("_", " ")), ...(w.tool ? ["someone asking the assistant"] : [])];
  return all.length ? `Started by ${all.join(", or ")}` : "Started by hand";
}

const STEP: Record<string, string> = { StepScheduled: "Waiting to go", StepStarted: "Going now", StepCompleted: "Done", StepFailed: "Failed", StepSkipped: "Not needed", StepCancelled: "Stopped", TimerFired: "Done", SignalReceived: "Answered", ApprovalRequested: "Waiting for a yes", ApprovalDecided: "Decided" };

/** One step, by what it does: its name is the business's. */
export function stepWords(s: OpsRunStep, time: Time = when): string {
  const what = s.connector ? `${service(s.connector).replace(/^./, (c) => c.toUpperCase())}${s.action ? `, ${s.action.replaceAll("_", " ")}` : ""}` : s.kind ? s.kind.replaceAll("_", " ").replace(/^./, (c) => c.toUpperCase()) : "A step of its own";
  return `${what}: ${STEP[s.state] ?? s.state}${s.due_at ? `, until ${time(s.due_at)}` : ""}${s.tries > 1 ? `, tried ${s.tries} times` : ""}`;
}

/** The run's id in what was typed: the id, or an address that ends in it. */
export const runIn = (typed: string) => typed.match(/[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}/i)?.[0].toLowerCase() ?? "";

const EVERY = 24 * 3600_000;
/** Whether staff may ask a business the same thing again. */
export const mayAsk = (at: string | null, now = Date.now()) => !at || now - Date.parse(at) >= EVERY;
