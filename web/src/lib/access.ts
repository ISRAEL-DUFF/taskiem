// Taskiem's staff looking inside a business, as its owner and the staff both
// read it (docs/operator-console.md#look-inside).

import { fmtTime } from "../ui";

export type AccessPart = "orders" | "messages" | "money" | "workflows";

export interface Access {
  id: string;
  /** Who at Taskiem. */
  by: string;
  part: AccessPart;
  reason: string;
  state: "asked" | "open" | "refused" | "ended" | "withdrawn" | "lapsed";
  asked_at: string;
  lapses_at: string;
  decided_at: string | null;
  ends_at: string | null;
  ended_at: string | null;
  ended_by: "owner" | "staff" | null;
  mine: boolean;
  looks: { at: string; item: string }[];
  looks_count: number;
}

export const PARTS: Record<AccessPart, { name: string; holds: string }> = {
  orders: { name: "Orders", holds: "orders, with customers’ names, phone numbers and addresses" },
  messages: { name: "Customer messages", holds: "the messages between the business and its customers" },
  money: { name: "Invoices and payments", holds: "invoices, who they are for, and the payments on them" },
  workflows: { name: "Workflow runs", holds: "runs of workflows, and what each step was given" },
};

/** Where a request stands, in a line. */
export function accessStands(a: Pick<Access, "state" | "asked_at" | "lapses_at" | "decided_at" | "ends_at" | "ended_at" | "ended_by">, time: (s: string) => string = fmtTime, owner = "The owner"): string {
  switch (a.state) {
    case "asked":
      return `Asked ${time(a.asked_at)}. Waits for an answer until ${time(a.lapses_at)}.`;
    case "open":
      return `Open until ${time(a.ends_at ?? a.lapses_at)}.`;
    case "refused":
      return `${owner} said no${a.decided_at ? ` ${time(a.decided_at)}` : ""}.`;
    case "withdrawn":
      return "Taken back before it was answered.";
    case "lapsed":
      return "Nobody answered in three days.";
    case "ended": {
      const by = a.ended_by === "owner" ? `${owner} ended it` : a.ended_by === "staff" ? "Taskiem finished" : "Its 24 hours ended";
      const at = a.ended_at ?? a.ends_at;
      return `${by}${at ? ` ${time(at)}` : ""}.`;
    }
  }
}

/** How much was opened. */
export const looksWords = (n: number) => (n === 0 ? "Nothing was opened." : n === 1 ? "One thing was opened." : `${n} things were opened.`);
