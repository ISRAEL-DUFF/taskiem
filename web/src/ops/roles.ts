// The seven roles of Taskiem's staff in plain words (engine/ops/roles.go
// has what each may do; docs/operator-console.md#roles the whole table).

import type { OpsRole } from "./client";

export const ROLES: { role: OpsRole; name: string; what: string }[] = [
  { role: "owner", name: "Owner", what: "everything, with staff and lawful requests" },
  { role: "support", name: "Support", what: "finds and views businesses, and asks for one to be suspended" },
  { role: "finance", name: "Finance", what: "views businesses and the record of money changes" },
  { role: "moderator", name: "Moderator", what: "reviews, reports, people's safety, field agents and connectors, and suspends businesses" },
  { role: "engineer", name: "Engineer", what: "the status page and how the platform is doing" },
  { role: "content", name: "Content", what: "what Explore features" },
  { role: "read_only", name: "Read-only", what: "totals only, once Home has them" },
];

/** "Support, Finance". One this page does not know shows as the server has it. */
export function roleNames(roles: readonly string[]): string {
  return roles.map((r) => ROLES.find((x) => x.role === r)?.name ?? r).join(", ");
}
