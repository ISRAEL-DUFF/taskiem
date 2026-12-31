// Readiness (no-technical-steps N3): what a workflow needs before it can
// run where it is published, each with the fix it takes. The server finds
// them (GET /v1/workflows/{wf}/versions/{v}/readiness, POST /v1/readiness);
// this decides how the web app offers each one.

export interface ReadyNeed {
  kind: "connection" | "variable" | "secret" | "table" | "role" | "field" | "saved" | "approval" | "host" | "form";
  /** "" for a connection a step does not name. */
  name: string;
  connector?: string;
  service?: string;
  /** support: the connection's service must turn a feature on for the business (Paystack's Pay with Transfer); never blocking.
   * invalid: a saved thing's name no saved thing can have; the message says so.
   * no_approval: a step that sends money, with nobody asked before it; never blocking.
   * ignored_no: a step that pays, writes to someone or changes a record though the approval before it was refused; never blocking.
   * not_allowed: a web address whose host is not under Allowed hosts, so every run fails; never blocking.
   * unsent: the SMS a USSD menu promises its callers cannot be sent; never blocking.
   * does_nothing: something chosen on a form that will do nothing, or a question nobody can answer; never blocking. */
  problem: "missing" | "expired" | "disabled" | "ambiguous" | "nobody" | "chat_id" | "cannot" | "support" | "invalid" | "no_approval" | "ignored_no" | "not_allowed" | "unheard" | "unsent" | "does_nothing";
  environment: string;
  steps: { id: string; name: string }[];
  /** Publishing waits for it: a run would fail at once. */
  blocking: boolean;
  message: string;
  /** A missing table as the workflow uses it, to make in one tap. */
  table?: TableSpec;
  /** For the connection a capability step needs: what its rail must do, and the rails (connector ids) that can. */
  capability?: string;
  rails?: string[];
}

export interface TableSpec {
  name: string;
  title: string;
  columns: { name: string; title: string; type: string; required: boolean }[];
}

export interface Readiness {
  ready: boolean;
  needs: ReadyNeed[];
}

/** The fix a need offers, done in place. */
export type Fix =
  | { kind: "connect"; connector: string; environment: string; name: string; service: string }
  | { kind: "connect_rail"; rails: string[]; environment: string; name: string }
  | { kind: "choose_connection"; connector: string; service: string }
  | { kind: "set_variable"; environment: string; name: string }
  | { kind: "set_secret"; environment: string; name: string }
  | { kind: "make_table"; name: string; table?: TableSpec }
  | { kind: "give_role"; role: string }
  | { kind: "ask_phone"; field: string }
  | { kind: "save_thing"; name: string }
  | { kind: "ask_support"; service: string }
  | { kind: "allow_host"; host: string }
  /** Nothing to do here but what the message says. */
  | { kind: "none" };

/** The connection name a new connection takes for a need. */
export const DEFAULT_CONNECTION = "main";

/** The connection the business's own tables are reached by, which Taskiem makes with the first table. */
export const OWN_TABLES = "data_tables";

export function fixFor(n: ReadyNeed): Fix {
  switch (n.kind) {
    case "connection":
      // The business's own tables: made on the Tables page, never connected.
      if (n.name === OWN_TABLES && n.problem === "missing") return { kind: "make_table", name: "" };
      if (n.problem === "support") return { kind: "ask_support", service: n.service ?? n.connector ?? "" };
      if (n.capability && n.problem !== "ambiguous") return { kind: "connect_rail", rails: n.rails ?? [], environment: n.environment, name: n.name || DEFAULT_CONNECTION };
      if (n.capability) return { kind: "choose_connection", connector: "", service: n.service ?? "" };
      if (n.problem === "ambiguous") return { kind: "choose_connection", connector: n.connector ?? "", service: n.service ?? n.connector ?? "" };
      return { kind: "connect", connector: n.connector ?? "", environment: n.environment, name: n.name || DEFAULT_CONNECTION, service: n.service ?? n.connector ?? "" };
    case "variable":
      return { kind: "set_variable", environment: n.environment, name: n.name };
    case "secret":
      return { kind: "set_secret", environment: n.environment, name: n.name };
    case "table":
      return n.table ? { kind: "make_table", name: n.name, table: n.table } : { kind: "make_table", name: n.name };
    case "role":
      return { kind: "give_role", role: n.name };
    case "field":
      return { kind: "ask_phone", field: n.name };
    case "saved":
      // A business's saved thing the workflow reads (saved.price_list is
      // @price-list); a name no saved thing can have is the workflow's to fix.
      if (n.problem === "invalid") return { kind: "none" };
      return { kind: "save_thing", name: n.name };
    case "approval":
    case "form":
      return { kind: "none" };
    case "host":
      return { kind: "allow_host", host: n.name };
  }
}

/** A machine name in words: payout_note is "payout note". */
export const words = (s: string) => s.replace(/_/g, " ");

/**
 * The needs to show, production first: a need in dev (a rehearsal) only
 * when the same thing is not already listed for production, and never
 * blocking.
 */
export function needsToShow(needs: ReadyNeed[], advanced = false): ReadyNeed[] {
  const key = (n: ReadyNeed) => `${n.kind}/${n.name}/${n.connector ?? ""}`;
  const seen = new Set<string>();
  const out: ReadyNeed[] = [];
  const sorted = [...needs].sort((a, b) => Number(b.blocking) - Number(a.blocking) || Number(b.environment === "prod") - Number(a.environment === "prod"));
  for (const n of sorted) {
    if (n.environment !== "prod" && !n.blocking && !advanced) continue;
    if (seen.has(key(n))) continue;
    seen.add(key(n));
    out.push(n);
  }
  return out;
}

/** What is confirmed before a publish: a step that sends money with nobody
 * asked first, or that acts though its approval was refused, and what makes
 * every run fail but does not block (a value not filled in, a web address not
 * allowed), a service it starts from that is not connected, an SMS its USSD menu
 * promises that cannot be sent, or something
 * chosen on its form that will do nothing. */
export const saidBeforePublish = (needs: ReadyNeed[]): ReadyNeed[] => needsToShow(needs).filter((n) => !n.blocking && (["approval", "variable", "host", "form"].includes(n.kind) || n.problem === "unheard" || n.problem === "unsent"));

/** "Accept or decline the order" and 2 more: the steps that need it. */
export function stepsText(n: ReadyNeed): string {
  const names = n.steps.map((s) => s.name || s.id);
  if (names.length === 0) return "";
  if (names.length === 1) return names[0] ?? "";
  return `${names[0] ?? ""} and ${names.length - 1} more`;
}

/** A variable typed as plain text, kept as text (N5 infers types). */
export function variableValue(text: string): string {
  return text.trim();
}
