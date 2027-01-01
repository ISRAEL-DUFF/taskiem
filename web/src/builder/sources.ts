// What a step can use from what came before, wherever it is: the steps
// before it in its own list, and, inside a choice's path or a for each,
// the steps before that (no-technical-steps N8, now at every depth). With
// a test's result, each value's sample too, for "What came in".
import type { Step, WorkflowDefinition } from "@sdk/wd";
import type { JSONSchema } from "../api";
import { earlierSteps, outputShape, partSources, sourcesFor, valueSource, type CapabilityLike, type Source } from "../lib/plaincanvas";
import { listAt, locate } from "../lib/flow";
import { MAYBE } from "../lib/plaincanvas";

/** The steps a step comes after, at its depth and every depth above it. */
export function earlierAnywhere(steps: Step[], id: string): Step[] {
  const at = locate(steps, id);
  if (!at) return [];
  const here = earlierSteps(listAt(steps, at.list) as Parameters<typeof earlierSteps>[0], id) as Step[];
  if (at.list === "") return here;
  const owner = at.list.split("/")[0] ?? "";
  return [...earlierAnywhere(steps, owner), ...here];
}

/** The for each a step is inside, the nearest one: its item is the step's. */
function eachAround(steps: Step[], id: string): string | undefined {
  let at = locate(steps, id);
  while (at && at.list !== "") {
    const owner = at.list.split("/")[0] ?? "";
    if (at.list.endsWith("/each")) return owner;
    at = locate(steps, owner);
  }
  return undefined;
}

/** Whether a step is inside a for each (it can use the item). */
export const inForeach = (steps: Step[], id: string): boolean => eachAround(steps, id) !== undefined;

/** The columns of the business's data tables, by the table's name. */
export type TableColumns = Record<string, { name: string; title: string; type?: string }[]>;

/** The parts of a for each's item: from the shape of its list, the columns
 * of the data table it was read from, or what the last test held. */
function itemParts(def: Pick<WorkflowDefinition, "inputs" | "steps">, each: string, connectors: Connectors, capabilities: CapabilityLike[], tables: TableColumns, result?: Tested): Source[] {
  const step = locate(def.steps, each)?.step;
  const items = String((step as { config?: { items?: unknown } } | undefined)?.config?.items ?? "").replace(/^=/, "").trim();
  const from = "This item";
  const [root, sid, , key] = items.split(".");
  let shape: JSONSchema | undefined;
  if (root === "trigger" && sid === "body") shape = (def.inputs?.schema as JSONSchema | undefined)?.properties?.[items.split(".")[2] ?? ""];
  if (root === "steps" && key) {
    const read = locate(def.steps, sid ?? "")?.step;
    if (read) {
      const table = (read as { connector?: string; connection?: string; input?: { table?: unknown } }).connector?.startsWith("xenibase@") && key === "rows" ? (read as { input?: { table?: unknown } }).input?.table : undefined;
      const columns = typeof table === "string" ? tables[table] : undefined;
      if (columns) return columns.map((c) => ({ label: `${from}: ${c.title || c.name}`, expr: `=item.${c.name}`, number: c.type === "number" }));
      shape = outputShape(read as Parameters<typeof outputShape>[0], connectors, capabilities)?.properties?.[key];
    }
  }
  const props = Object.entries(shape?.items?.properties ?? {});
  if (props.length > 0) return props.map(([k, p]) => valueSource(from, `item.${k}`, k, p));
  const list = valueAt(result, `=${items}`);
  const first: unknown = Array.isArray(list) ? list[0] : undefined;
  return first && typeof first === "object" && !Array.isArray(first) ? Object.keys(first).map((k) => valueSource(from, `item.${k}`, k)) : [];
}

type Tested = { trigger?: unknown; outputs: Record<string, unknown> };

type Connectors = Parameters<typeof sourcesFor>[2];
type Callables = Parameters<typeof sourcesFor>[3];

/** The values a step can use, by their words. */
export function sourcesAnywhere(
  def: Pick<WorkflowDefinition, "trigger" | "inputs" | "steps">,
  id: string,
  connectors: Connectors,
  callables: Callables = [],
  { capabilities = [], tables = {}, result }: { capabilities?: CapabilityLike[]; tables?: TableColumns; result?: Tested } = {},
): Source[] {
  const earlier = earlierAnywhere(def.steps, id);
  const flat = [...earlier, { id, type: "transform", needs: earlier.map((s) => s.id) }];
  const out = sourcesFor({ trigger: def.trigger, inputs: def.inputs, steps: flat as Parameters<typeof sourcesFor>[0]["steps"] }, id, connectors, callables, capabilities);
  const each = eachAround(def.steps, id);
  return each ? [{ label: "This item", expr: "=item" }, ...itemParts(def, each, connectors, capabilities, tables, result), ...out] : out;
}

// A payment's fields, before a test shows them (schemas/capabilities-v1.json).
const PAYMENT_FIELDS = ["payment_id", "amount_kobo", "currency", "paid_at"];

/** Money in, both ways it comes: a payment (card, link, one-time number), and a
 * transfer to an account number of the business or a customer. A provider
 * tells each payment as one of the two, never both, so each starts one run. */
export const MONEY_IN_EVENTS = ["payment.received", "virtual_account.credited"];

const eventsOf = (t: { type: string; config?: unknown } | undefined) => {
  const e = (t?.config as { events?: unknown } | undefined)?.events;
  return t?.type === "capability_event" && Array.isArray(e) ? (e as string[]) : [];
};

/** Whether it starts on both ways money comes in. */
export const hearsTransfers = (t: { type: string; config?: unknown } | undefined) => MONEY_IN_EVENTS.every((e) => eventsOf(t).includes(e));

/** Whether it starts on payments but not on transfers to an account number (one made before the card had both). */
export const missesTransfers = (t: { type: string; config?: unknown } | undefined) => eventsOf(t).includes("payment.received") && !hearsTransfers(t);

// What both ways money comes in give (payment.received and
// virtual_account.credited): their names differ, and some may be missing.
const MONEY_IN: Source[] = [
  { label: "What started it: Amount (₦)", expr: "=double(trigger.fields.amount_kobo) / 100.0", number: true },
  { label: "What started it: Who paid, where it is known", expr: "=trigger.fields.?payer_name.orValue('a customer')" },
  { label: "What started it: Reference", expr: "=trigger.fields.?payment_id.or(trigger.fields.?reference).orValue('')" },
  { label: "What started it: When it was paid", expr: "=trigger.fields.?paid_at.or(trigger.fields.?occurred_at).orValue('')" },
];

const fieldWords = (k: string) => (k.charAt(0).toUpperCase() + k.slice(1)).replaceAll("_", " ");

/** A trigger field as a value: an amount in kobo is offered in naira. */
const fieldSource = (group: "fields" | "body", k: string): Source =>
  k.endsWith("_kobo")
    ? { label: `What started it: ${fieldWords(k.replace(/_kobo$/, ""))} (₦)`, expr: `=double(trigger.${group}.${k}) / 100.0`, number: true }
    : { label: `What started it: ${fieldWords(k)}`, expr: `=trigger.${group}.${k}`, number: /amount|count/.test(k) };

/** What started the run, when no form's questions say: a payment's fields, or what a test's sample held. */
export function withStarted(sources: Source[], trigger: { type: string; config?: unknown } | undefined, result?: { trigger?: unknown }): Source[] {
  if (sources.some((s) => s.expr.startsWith("=trigger."))) return sources;
  const sample = (result?.trigger ?? {}) as { body?: unknown; fields?: unknown };
  const keysOf = (v: unknown) => (v && typeof v === "object" && !Array.isArray(v) ? Object.keys(v) : []);
  const fields = keysOf(sample.fields).length ? keysOf(sample.fields) : trigger?.type === "capability_event" ? PAYMENT_FIELDS : [];
  const started = [...(hearsTransfers(trigger) ? MONEY_IN : fields.map((k) => fieldSource("fields", k))), ...keysOf(sample.body).flatMap((k) => {
    // A customer, or who sent the email, is also offered part by part.
    const v = (sample.body as Record<string, unknown>)[k];
    const f = fieldSource("body", k);
    return [f, ...partSources(f.label, `trigger.body.${k}`, keysOf(v).filter((n) => !v || typeof (v as Record<string, unknown>)[n] !== "object").map((n) => [n, n.replaceAll("_", " ")]))];
  })];
  const item = sources.filter((s) => /\bitem\b/.test(s.expr) && !s.expr.startsWith("=steps."));
  return [...item, ...started, ...sources.slice(item.length)];
}

/** A value's sample in a test's result, by its expression (=trigger.body.x, =steps.s.output.y). */
export function valueAt(result: { trigger?: unknown; outputs: Record<string, unknown> } | undefined, expr: string): unknown {
  if (!result) return undefined;
  const naira = /^=double\(([^()]+)\) \/ 100\.0$/.exec(expr);
  if (naira) {
    const kobo = valueAt(result, `=${naira[1] ?? ""}`);
    return typeof kobo === "number" ? kobo / 100 : undefined;
  }
  const maybe = MAYBE.exec(expr.replace(/^=/, ""));
  if (maybe) {
    const [, at = "", name = "", at2, name2, none] = maybe;
    return valueAt(result, `=${at}.${name}`) ?? (at2 ? valueAt(result, `=${at2}.${name2}`) : undefined) ?? none;
  }
  const parts = expr.replace(/^=/, "").split(".");
  let cur: unknown;
  if (parts[0] === "trigger") {
    cur = result.trigger;
    parts.shift();
  } else if (parts[0] === "steps" && parts.length >= 3 && parts[2] === "output") {
    cur = result.outputs[parts[1] ?? ""];
    parts.splice(0, 3);
  } else return undefined;
  for (const p of parts) {
    if (cur === null || typeof cur !== "object") return undefined;
    cur = (cur as Record<string, unknown>)[p];
  }
  return cur;
}

/** A sample in a few words for a row ("Adaeze Okafor", "₦25,000"-like numbers stay numbers). */
export function sampleWords(v: unknown): string {
  if (v === undefined) return "";
  if (v === null) return "nothing";
  if (typeof v === "string") return v.length > 60 ? v.slice(0, 57) + "…" : v;
  if (typeof v === "number" || typeof v === "boolean") return String(v);
  if (Array.isArray(v)) return `${v.length} ${v.length === 1 ? "item" : "items"}`;
  const n = Object.keys(v).length;
  return `${n} ${n === 1 ? "field" : "fields"}`;
}
