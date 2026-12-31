// What a proposed fix changes, step by step, in an owner's words: the
// step's name, the setting's title, what it was and what it will be. The
// definitions themselves are shown under Technical details.
import type { Step, WorkflowDefinition } from "@sdk/wd";
import type { ConnectorInfo, JSONSchema } from "../api";
import { lookOf } from "../builder/look";
import { sourcesAnywhere } from "../builder/sources";
import { segmentsOf } from "./fieldtext";
import { childLists } from "./flow";
import { durationWords } from "./plaincanvas";

export interface SettingChange {
  label: string;
  was: string;
  will: string;
}

export interface StepChange {
  /** The step, or the part of the workflow, in words. */
  title: string;
  /** What happens to the whole step; none when only its settings change. */
  whole?: "added" | "removed";
  settings: SettingChange[];
}

type Any = Record<string, unknown>;

const words = (k: string) => (k.charAt(0).toUpperCase() + k.slice(1)).replaceAll("_", " ");

const PARTS: [string, string][] = [
  ["name", "The workflow's name"],
  ["description", "Its description"],
  ["trigger", "What starts it"],
  ["inputs", "What it asks for when it starts"],
  ["types", "The kinds of data it uses"],
  ["settings", "The workflow's settings"],
  ["outputs", "What it gives back"],
  ["roles", "Who does what in it"],
  ["tool", "How it is used from the chat"],
];

const LABELS: Record<string, string> = {
  name: "Name",
  needs: "Comes after",
  when: "Run only when",
  timeout: "How long it may take",
  retry: "Trying again",
  connection: "Connection",
  connector: "Service",
  action: "What it does",
  uses: "What to do",
  idempotency_key: "What stops it happening twice",
  effect: "What stops it happening twice",
  on_error: "What happens when it fails",
};

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);
const isObject = (v: unknown): v is Any => typeof v === "object" && v !== null && !Array.isArray(v);

/** A list of settings (a choice's paths) as settings by name, or by place. */
const grouped = (o: Any): Any =>
  Object.fromEntries(Object.entries(o).map(([k, v]) => [k, Array.isArray(v) && v.length > 0 && v.every(isObject) ? Object.fromEntries(v.map((x: Any, i) => [typeof x.name === "string" ? x.name : String(i + 1), x])) : v]));

/** Every step, those inside choices and repeats too, by id. */
function stepsOf(steps: Step[], out = new Map<string, Step>()): Map<string, Step> {
  for (const s of steps) {
    out.set(s.id, s);
    for (const l of childLists(s)) stepsOf(l.steps, out);
  }
  return out;
}

/** A step without the steps inside it: they are changes of their own. */
function own(s: Step): Any {
  const out = JSON.parse(JSON.stringify(s, (k, v: unknown) => (k === "steps" && Array.isArray(v) ? v.map((x: { id?: string }) => x.id) : v))) as Any;
  delete out.id;
  delete out.type;
  return out;
}

/** The changes from one definition to another, in the new one's order; removed steps last. */
export function changesOf(before: WorkflowDefinition, after: WorkflowDefinition, connectors: ConnectorInfo[]): StepChange[] {
  const out: StepChange[] = [];
  for (const [k, title] of PARTS) {
    const a = (before as unknown as Any)[k];
    const b = (after as unknown as Any)[k];
    if (same(a, b)) continue;
    const text = typeof (a ?? "") === "string" && typeof (b ?? "") === "string";
    out.push({ title, settings: text ? [{ label: "Text", was: valueWords(a, () => ""), will: valueWords(b, () => "") }] : [] });
  }
  const was = stepsOf(before.steps);
  const will = stepsOf(after.steps);
  const named = (id: string, m: Map<string, Step>) => {
    const s = m.get(id);
    return s ? s.name || lookOf(s, connectors).title : words(id);
  };
  const labels = (def: WorkflowDefinition, id: string) => {
    const sources = sourcesAnywhere(def, id, connectors);
    return (expr: string) => sources.find((s) => s.expr === expr)?.label ?? expr.replace(/^=/, "").replace(/^steps\.([a-z0-9_]+)\.output\./, (_, st: string) => `From “${named(st, will)}”: `).replace(/^trigger\.(body|fields)\./, "What started it: ").replaceAll("_", " ");
  };
  for (const [id, b] of will) {
    const a = was.get(id);
    if (!a) {
      out.push({ title: named(id, will), whole: "added", settings: [] });
      continue;
    }
    const x = own(a);
    const y = own(b);
    const title = a.name || lookOf(a, connectors).title;
    if (a.type !== b.type) {
      out.push({ title, settings: [{ label: "The kind of step", was: lookOf(a, connectors).title, will: lookOf(b, connectors).title }] });
      continue;
    }
    if (same(x, y)) continue;
    const schema = b.type === "connector" ? connectors.find((c) => c.ref === b.connector)?.actions[b.action]?.input : undefined;
    const settings: SettingChange[] = [];
    const before_ = labels(before, id);
    const after_ = labels(after, id);
    const walk = (p0: Any, q0: Any, at: string, s?: JSONSchema) => {
      const p = grouped(p0);
      const q = grouped(q0);
      for (const k of new Set([...Object.keys(p), ...Object.keys(q)])) {
        if (same(p[k], q[k])) continue;
        const field = s?.properties?.[k];
        const top = at === "";
        const name = top ? (LABELS[k] ?? words(k)) : (field?.title ?? words(k));
        if ((isObject(p[k]) || isObject(q[k])) && (isObject(p[k] ?? {}) && isObject(q[k] ?? {}))) {
          // input and config are the step's settings, not a setting's name.
          const inner = top && (k === "input" || k === "config") ? " " : `${at.trim() ? `${at}, ` : ""}${name}`;
          walk((p[k] ?? {}) as Any, (q[k] ?? {}) as Any, inner, top ? (k === "input" ? schema : undefined) : field);
          continue;
        }
        const label = at.trim() ? `${at}: ${name.charAt(0).toLowerCase()}${name.slice(1)}` : name;
        if ((top && k === "needs") || k === "steps") settings.push({ label, was: list(p[k], was), will: list(q[k], will) });
        else if (k === "source" || k === "code") settings.push({ label: "The code", was: "the code before", will: "changed code" });
        else if (k === "timeout") settings.push({ label, was: p[k] ? durationWords(String(p[k])) : "nothing", will: q[k] ? durationWords(String(q[k])) : "nothing" });
        else settings.push({ label, was: valueWords(p[k], before_), will: valueWords(q[k], after_) });
      }
    };
    const list = (v: unknown, m: Map<string, Step>) => (Array.isArray(v) && v.length > 0 ? v.map((n) => `“${named(String(n), m)}”`).join(", ") : "nothing");
    walk(x, y, "", undefined);
    out.push({ title, settings });
  }
  for (const id of was.keys()) if (!will.has(id)) out.push({ title: named(id, was), whole: "removed", settings: [] });
  return out;
}

/** A setting's value in words: its text, the names of the values in it, or that it is a formula. */
export function valueWords(v: unknown, label: (expr: string) => string): string {
  if (v === undefined || v === null || v === "") return "nothing";
  if (v === true) return "yes";
  if (v === false) return "no";
  if (Array.isArray(v)) return v.every((x) => typeof x === "string" || typeof x === "number") ? v.join(", ") : `a list of ${v.length}`;
  if (typeof v === "object") return "a group of settings";
  const segs = segmentsOf(v, label);
  if (!segs) return `a formula (${String(v).slice(1).trim()})`;
  return segs.map((s) => ("text" in s ? s.text : `[${s.label}]`)).join("");
}
