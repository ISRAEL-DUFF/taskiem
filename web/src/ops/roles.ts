// The seven roles of Taskiem's staff in plain words (engine/ops/roles.go
// has what each may do; docs/operator-console.md#roles the whole table).

import type { OpsRole } from "./client";

export const ROLES: { role: OpsRole; name: string; what: string }[] = [
  { role: "owner", name: "Owner", what: "everything, with staff and lawful requests" },
  { role: "support", name: "Support", what: "finds businesses and people, extends trials, raises limits, and asks for a business to be suspended" },
  { role: "finance", name: "Finance", what: "views businesses and people, changes plans, extends trials, and reads the record of money changes" },
  { role: "moderator", name: "Moderator", what: "reviews, reports, people's safety, field agents and connectors, and finds people and suspends businesses" },
  { role: "engineer", name: "Engineer", what: "the status page, how the platform is doing, and raising limits" },
  { role: "content", name: "Content", what: "what Explore features" },
  { role: "read_only", name: "Read-only", what: "the totals on Home, and nothing else" },
];

/** "Support, Finance". One this page does not know shows as the server has it. */
export function roleNames(roles: readonly string[]): string {
  return roles.map((r) => ROLES.find((x) => x.role === r)?.name ?? r).join(", ");
}
