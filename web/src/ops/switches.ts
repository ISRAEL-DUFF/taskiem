// The words of the emergency switches (docs/operator-console.md#emergency-switches).

import type { OpsSwitch } from "./client";

export type SwitchKind = OpsSwitch["what"];

/** Those one of the staff switches off at once, in the page's order. */
export const SWITCHES: { what: Exclude<SwitchKind, "connector">; label: string }[] = [
  { what: "signup", label: "New accounts" },
  { what: "publishing", label: "Publishing" },
  { what: "ai", label: "AI" },
];

/** What is so while it is off. */
export function offWhat(what: SwitchKind): string {
  switch (what) {
    case "signup":
      return "Nobody can sign up, by any way in. People who have an account sign in as before, and those a business invites can still join it.";
    case "publishing":
      return "No business can publish a workflow, a page or a storefront. What is live goes on as it is, and drafts are kept. How a live storefront takes orders and bookings cannot be changed, but it can be closed.";
    case "ai":
      return "No AI model is asked anything, and voice notes are not put into words. Chat reads messages by its word lists alone, and workflow steps that ask AI wait up to a day.";
    case "connector":
      return "Taskiem asks this service nothing, for any business. Workflow steps that use it wait up to a day, then fail. Payments through it fail at once and are not kept for later. What it tells Taskiem, such as a payment that came in, is still taken in.";
  }
}
