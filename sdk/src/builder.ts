// The code SDK (spec 10.1): a declarative builder that produces a wd/v1
// definition. It mirrors the definition one to one, so code and canvas
// round-trip; arbitrary logic belongs in code steps.
//
//   export default workflow({ id: "wf_payout", name: "Payout", trigger: manual() })
//     .step("check", iswallet.get_balance({ wallet_id: ({ trigger }) => trigger.body.wallet }))
//     .next("pay", iswallet.transfer({ ... }), { when: ({ steps }) => steps.check.output.ok });
//
// Values may be literals, raw CEL strings ("=trigger.body.x"), or arrow
// functions over the expression context, compiled to CEL by build().

import { compileFunction, ExpressionError } from "./expr.js";
import type { SavedAny } from "./saved.js";
import type { ActionClass, ContainerLimits, Duration, FormTriggerConfig, Output, Retry, Step, Tool, Trigger, UssdMenu, UssdOption, UssdScreen, UssdValidate, WorkflowDefinition } from "./wd.js";

/** What an expression can read (wd/v1 rule 10). Values are untyped. */
export interface Context {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  trigger: any;
  /** steps.<id>.output, or steps.<id>.error in an on_error flow. */
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  steps: any;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  env: Record<string, any>;
  run: { id: string; tenant_id: string; workflow_id: string; version: number; environment: string; started_at: string };
  secrets: Record<string, string>;
  /** The business's saved things, by name ("price-list" is price_list),
   * read when the run starts (saved objects §6.4). */
  saved: Record<string, SavedAny>;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  item: any;
  index: number;
}

/** An expression: an arrow function over the context, or a CEL string. */
export type Expr<T = unknown> = ((ctx: Context) => T) | `=${string}`;

/** A literal or an expression, at any depth. */
export type Val<T = unknown> = T extends object ? Expr<T> | { [K in keyof T]: Val<T[K]> } : T | Expr<T>;

/** A value: a literal or an expression, at any depth. */
export type Value = Expr | string | number | boolean | null | Value[] | { [key: string]: Value };

/** Values by name: literals or expressions at any depth. */
export type Values = { [key: string]: Value };

// ------------------------------------------------------------ CEL helpers

const stub = (name: string) => (): never => {
  throw new Error(`cel.${name}() only works inside an expression function, which is compiled to CEL`);
};

/** CEL functions for use inside expression functions: cel.has(x.y) and so on. */
export const cel = {
  has: stub("has") as (field: unknown) => boolean,
  size: stub("size") as (value: unknown) => number,
  string: stub("string") as (value: unknown) => string,
  int: stub("int") as (value: unknown) => number,
  uint: stub("uint") as (value: unknown) => number,
  double: stub("double") as (value: unknown) => number,
  bool: stub("bool") as (value: unknown) => boolean,
  bytes: stub("bytes") as (value: unknown) => unknown,
  timestamp: stub("timestamp") as (value: unknown) => unknown,
  duration: stub("duration") as (value: unknown) => unknown,
  type: stub("type") as (value: unknown) => unknown,
  dyn: stub("dyn") as (value: unknown) => unknown,
  matches: stub("matches") as (value: string, re: string) => boolean,
  in: stub("in") as (value: unknown, list: unknown) => boolean,
};

// -------------------------------------------------------------- triggers

export type WebhookMethod = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
export type JwtAlgorithm = "HS256" | "HS384" | "HS512" | "RS256" | "RS384" | "RS512" | "ES256" | "ES384";

/**
 * A webhook trigger. `methods` defaults to POST; a GET's query parameters
 * are its trigger.body. `jwt` (with auth "jwt") names the issuer and
 * audience tokens must carry; `cors.origins` lets web pages at those
 * origins call it (with auth "jwt" or "none").
 */
export function webhook(
  config: {
    path: string;
    auth: "hmac" | "bearer" | "basic" | "jwt" | "mtls" | "none";
    methods?: WebhookMethod[];
    jwt?: { issuer?: string; audience?: string; algorithms?: JwtAlgorithm[] };
    cors?: { origins: string[] };
    dedup?: Expr;
    respond?: boolean;
    secret?: string;
  } & Values,
): Trigger {
  return { type: "webhook", config };
}
export function schedule(config: { cron: string; timezone?: string } & Values): Trigger {
  return { type: "schedule", config };
}
/** A chat trigger's customer guard (decision 0078 V6): true for the defaults, or its settings. */
export type CustomerGuard =
  | true
  | {
      per_minute?: number;
      per_day?: number;
      max_queued?: number;
      notice?: boolean;
      handover_hours?: number;
      kinds?: Partial<Record<"text" | "voice" | "audio" | "image" | "video" | "document" | "sticker" | "location" | "contact" | "reaction" | "button" | "other", "answer" | "reply" | "drop">>;
    };
export function connectorEvent(config: { connector: string; trigger: string; events?: string[]; connection?: string; guard?: CustomerGuard } & Values): Trigger {
  return { type: "connector_event", config };
}
/** Starts on a payment event from whichever rail is connected (decision 0044). */
export function capabilityEvent(config: { events: ("payout.settled" | "payout.failed" | "payout.reversed" | "payment.received" | "payment.returned" | "refund.pending" | "refund.processed" | "refund.failed" | "virtual_account.credited" | "pos.sale" | "pos.withdrawal" | "settlement.paid")[]; connection?: string } & Values): Trigger {
  return { type: "capability_event", config };
}
export function manual(config?: Values): Trigger {
  return config === undefined ? { type: "manual" } : { type: "manual", config };
}
/** A USSD menu as code: conditions may be arrow functions over the context (only trigger.body is in scope). */
export type UssdMenuSpec = Omit<UssdMenu, "screens"> & {
  screens: Array<
    Omit<UssdScreen, "options" | "validate"> & {
      options?: Array<Omit<UssdOption, "when"> & { when?: Expr<boolean> }>;
      validate?: Omit<UssdValidate, "when"> & { when?: Expr<boolean> };
    }
  >;
};

/** A USSD menu walked at the edge; confirming starts the workflow with the inputs collected (docs/ussd.md). */
export function ussd(config: UssdMenuSpec): Trigger {
  return { type: "ussd", config: config as unknown as Record<string, unknown> };
}
/** A hosted form whose fields are the workflow's inputs schema; trigger.body is the answers (docs/spec/forms.md). */
export function formTrigger(config: FormTriggerConfig): Trigger {
  return { type: "form", config: config as unknown as Record<string, unknown> };
}
/** Starts in prod on the business's invoices (docs/invoices.md): "paid" once per invoice paid in full, "payment" once per payment counted towards one; trigger.body is the invoice (with the payment and its receipt for "payment"). */
export function invoiceTrigger(config: { event: "paid" | "payment" }): Trigger {
  return { type: "invoice", config };
}
/** Starts in prod on what happens between businesses linked on Taskiem (docs/spec/business-links.md §11), once per event; trigger.body has the link, the other business's name, the document's reference and the amounts. */
export function linkTrigger(config: { event: "bill.received" | "bill.paid" | "order.received" | "order.delivered" | "thread.message" | "link.accepted" }): Trigger {
  return { type: "link", config };
}
/** Any trigger type, for those without a helper. */
export function trigger(type: Trigger["type"], config?: Values): Trigger {
  return config === undefined ? { type } : { type, config };
}

// ----------------------------------------------------------------- steps

/** A step without its id and common options: what .step() takes. */
export type StepSpec = { type: Step["type"] } & Record<string, unknown>;

export interface StepOptions {
  name?: string;
  description?: string;
  needs?: string[];
  when?: Expr<boolean>;
  retry?: Retry;
  timeout?: Duration;
  on_error?: Steps;
}

export interface ConnectorExtra {
  connection?: string;
  effect?: { idempotency_seed?: Expr };
  compensate?: { action: string; input?: Values };
}

export function connector(ref: `${string}@${number}`, action: string, input?: object, extra?: ConnectorExtra): StepSpec {
  return { type: "connector", connector: ref, action, ...(input === undefined ? {} : { input }), ...extra };
}

export interface CapabilityExtra {
  /** The connection to use; by default the only one whose rail can do it. */
  connection?: string;
  effect?: { idempotency_seed?: Expr };
}

/** A capability step: pay_bank, await_settlement…, done by the connection's rail. */
export function capability(uses: string, input?: object, extra?: CapabilityExtra): StepSpec {
  return { type: "capability", uses, ...(input === undefined ? {} : { input }), ...extra };
}

/**
 * A template step: the callable template id, its parameters (values, as
 * the Start page takes them) and its run inputs (expressions over this
 * workflow). Its output is the template's outputs.
 */
/**
 * A template step that uses one of the business's own callable workflows
 * (one with outputs and a published version), by its id, with its run
 * inputs. Its output is the workflow's outputs.
 */
export function callWorkflow(id: string, input?: object): StepSpec {
  return { type: "template", workflow: id, ...(input === undefined ? {} : { input }) };
}

export function template(id: string, params?: Record<string, unknown>, input?: object): StepSpec {
  return {
    type: "template", template: id,
    ...(params === undefined ? {} : { params }),
    ...(input === undefined ? {} : { input }),
  };
}

export interface HttpConfig {
  method: "GET" | "HEAD" | "POST" | "PUT" | "PATCH" | "DELETE";
  url: Val<string>;
  headers?: Values;
  query?: Values;
  body?: Value;
  class?: ActionClass;
  idempotency_header?: string;
}

export function http(config: HttpConfig, extra?: { effect?: { idempotency_seed?: Expr } }): StepSpec {
  return { type: "http", ...extra, config };
}

export interface CodeConfig {
  language: "javascript" | "typescript" | "python" | "wasm";
  source?: string;
  module?: string;
  secrets?: string[];
  limits?: { memory_mb?: number; cpu?: Duration };
}

export function code(config: CodeConfig, input?: Values): StepSpec {
  return { type: "code", ...(input === undefined ? {} : { input }), config };
}

export interface ContainerConfig {
  /** registry/repository@sha256:<64 hex>; tags are refused. */
  image: string;
  command: string[];
  args?: string[];
  input_mode?: "stdin" | "file";
  output_mode?: "stdout" | "file";
  secrets?: string[];
  secrets_mode?: "env" | "file";
  /** unsafe_write unless declared. */
  class?: "read" | "idempotent_write" | "unsafe_write";
  network?: "none" | "egress";
  hosts?: string[];
  limits?: ContainerLimits;
}

/** A container step: a pinned image run in the container sandbox (docs/container-steps.md). */
export function container(config: ContainerConfig, input?: Values, extra?: { effect?: { idempotency_seed?: Expr } }): StepSpec {
  return { type: "container", ...(input === undefined ? {} : { input }), ...extra, config };
}

export function transform(output: Value): StepSpec {
  return { type: "transform", config: { output } };
}

export function wait(config: { duration: Duration } | { until: Expr<string> }): StepSpec {
  return { type: "wait", config };
}

export function signal(config: { event: string; correlation: Expr; timeout?: Duration; pages?: boolean }): StepSpec {
  return { type: "signal", config };
}

/** A callback step: the run pauses until something calls run.callbacks.<id>, for up to timeout (default 7d). */
export function callback(config?: { timeout?: Duration; on_timeout?: "fail" | "continue" }): StepSpec {
  return { type: "callback", ...(config === undefined ? {} : { config }) };
}

/** A respond step: the answer the webhook caller gets (the trigger must be a webhook with respond: true). */
export function respond(config: { status?: number; headers?: Values; body: Value }): StepSpec {
  return { type: "respond", config };
}

export interface ApprovalConfig {
  policy?: string;
  role?: string;
  count?: number;
  timeout?: Duration;
  on_timeout?: "reject" | "fail" | `escalate:${string}`;
  subject?: Values;
}

export function approval(config: ApprovalConfig): StepSpec {
  return { type: "approval", config };
}

export interface FormConfig {
  title: string;
  description?: string;
  /** Exactly one: a phone or email (usually an expression over the run), or members with a role. */
  to: { phone: Val<string> } | { email: Val<string> } | { role: string };
  via?: ("sms" | "email")[];
  verify?: boolean;
  /** The questions, as an inputs schema. */
  schema: object;
  prefill?: Values;
  timeout?: Duration;
  remind?: Duration[];
  on_timeout?: "fail" | "continue";
}

/** A form step: asks someone for answers mid-run; its output is the answers and respondent (docs/spec/forms.md 6.7). */
export function form(config: FormConfig): StepSpec {
  return { type: "form", config };
}

export function branch(config: { paths: { name: string; when: Expr<boolean>; steps: Steps }[]; default?: Steps }): StepSpec {
  return { type: "branch", config };
}

/** Branches run side by side; the object's key order is the branch order. */
export function parallel(config: { branches: Record<string, Steps>; join?: "all" | "any"; max_concurrency?: number }): StepSpec {
  return { type: "parallel", config };
}

export function foreach(config: { items: Expr<unknown[]>; max_concurrency?: number; max_items?: number }, body: Steps): StepSpec {
  return { type: "foreach", config: { ...config, steps: body } };
}

/**
 * Runs another workflow of the business as its own run, by the workflow's
 * id, with its run inputs. Without a version, the version published when
 * the step starts runs; with wait (the default) the step waits for the run
 * to end and its output is {run_id, status, outputs}.
 */
export function subflow(config: { workflow: string; version?: number; wait?: boolean }, input?: Values): StepSpec {
  return { type: "subflow", ...(input === undefined ? {} : { input }), config };
}

/**
 * Asks the deployment's AI model at run time. Personal data in the prompt
 * and input reaches the model as placeholders, put back in the answer;
 * personal_data lists the input fields it may read as they are. For a
 * conversation, history gives the turns so far, system the business's
 * instruction, max_tokens a short answer, and fallback the output when the
 * model cannot answer.
 */
export function ai(
  config: {
    prompt: Expr<string> | string;
    output_schema: object | boolean;
    model?: string;
    personal_data?: string[];
    system?: Expr<string> | string;
    history?: { role: "user" | "assistant"; text: string }[] | Expr<unknown> | string;
    max_tokens?: number;
    fallback?: Record<string, unknown> | Expr<unknown> | string;
  },
  input?: Values,
): StepSpec {
  return { type: "ai", ...(input === undefined ? {} : { input }), config };
}

// ------------------------------------------------------------ step lists

/** An ordered list of steps: a workflow's, or a nested scope's. */
export class Steps {
  protected readonly list: { id: string; spec: StepSpec; opts: StepOptions }[] = [];

  /** Adds a step. It runs as soon as the steps it needs have settled. */
  step(id: string, spec: StepSpec, opts: StepOptions = {}): this {
    if (this.list.some((s) => s.id === id)) throw new Error(`step ${id} is defined twice`);
    this.list.push({ id, spec, opts });
    return this;
  }

  /** Adds a step that needs the previous one (and any others in opts.needs). */
  next(id: string, spec: StepSpec, opts: StepOptions = {}): this {
    const prev = this.list[this.list.length - 1];
    if (!prev) throw new Error(`.next("${id}") needs a step before it; use .step()`);
    const needs = [prev.id, ...(opts.needs ?? []).filter((n) => n !== prev.id)];
    return this.step(id, spec, { ...opts, needs });
  }

  /** The steps as wd/v1, with expressions compiled. */
  build(path = "steps"): Step[] {
    return this.list.map(({ id, spec, opts }) => buildStep(id, spec, opts, `${path}.${id}`));
  }
}

/** A list of nested steps, for foreach bodies, branch paths and on_error. */
export function steps(): Steps {
  return new Steps();
}

export interface WorkflowOptions {
  id: `wf_${string}`;
  name: string;
  version?: number;
  description?: string;
  trigger: Trigger;
  inputs?: { schema?: object | boolean };
  types?: Record<string, object | boolean>;
  settings?: { timeout?: Duration; concurrency_key?: Expr; max_concurrency?: number; retention?: Duration };
  /** What this workflow gives back when another of the business's workflows uses it as a step (callWorkflow); it needs inputs too. */
  outputs?: (Omit<Output, "value"> & { value: Expr })[];
  /** Who may start it by hand: members holding one of these roles (owners always may). Left out: everyone who may start runs. */
  roles?: string[];
  /** The workflow as a tool in the chat: its name, command, who it is for and what it answers with (decision 0073). */
  tool?: Tool;
}

export class Workflow extends Steps {
  constructor(readonly options: WorkflowOptions) {
    super();
  }

  /** The workflow definition (wd/v1). */
  build(): WorkflowDefinition;
  build(path: string): Step[];
  build(path?: string): WorkflowDefinition | Step[] {
    if (path !== undefined) return super.build(path);
    const o = this.options;
    const def: Record<string, unknown> = { schema: "wd/v1", id: o.id, version: o.version ?? 1, name: o.name };
    if (o.description !== undefined) def.description = o.description;
    def.trigger = lowerAt(o.trigger, "trigger");
    if (o.inputs !== undefined) def.inputs = o.inputs;
    def.steps = super.build("steps");
    if (o.types !== undefined) def.types = o.types;
    if (o.settings !== undefined) def.settings = lowerAt(o.settings, "settings");
    if (o.outputs !== undefined) def.outputs = lowerAt(o.outputs, "outputs");
    if (o.roles !== undefined) def.roles = o.roles;
    // A list answer's rows read item, which code writes as a function
    // (({ item }) => item.title), as it does in a foreach: lowered the same
    // way, so the tool round-trips to its definition.
    if (o.tool !== undefined) def.tool = lowerAt(o.tool, "tool");
    return def as unknown as WorkflowDefinition;
  }

  toJSON(): WorkflowDefinition {
    return this.build();
  }
}

export function workflow(options: WorkflowOptions): Workflow {
  return new Workflow(options);
}

// Key order of a built step, so the JSON committed next to the code is
// stable and reads in the order an author thinks.
const STEP_KEYS = ["id", "name", "description", "type", "needs", "when", "connector", "action", "uses", "template", "workflow", "params", "connection", "input", "effect", "compensate", "config", "retry", "timeout", "on_error"];

function buildStep(id: string, spec: StepSpec, opts: StepOptions, path: string): Step {
  const raw: Record<string, unknown> = { id, ...spec };
  for (const [k, v] of Object.entries(opts)) {
    if (v !== undefined) raw[k] = v;
  }
  const out: Record<string, unknown> = {};
  for (const k of STEP_KEYS) {
    const v = raw[k];
    if (v === undefined) continue;
    switch (k) {
      case "on_error":
        out[k] = { steps: asSteps(v, `${path}.on_error`).build(`${path}.on_error`) };
        break;
      case "config":
        out[k] = buildConfig(spec.type, v as Record<string, unknown>, `${path}.config`);
        break;
      default:
        out[k] = lowerAt(v, `${path}.${k}`);
    }
  }
  for (const k of Object.keys(raw)) {
    if (!STEP_KEYS.includes(k)) throw new Error(`${path}: unknown step field "${k}"`);
  }
  return out as unknown as Step;
}

function buildConfig(type: string, cfg: Record<string, unknown>, path: string): unknown {
  switch (type) {
    case "foreach": {
      const { steps: body, ...rest } = cfg;
      return { ...(lowerAt(rest, path) as object), steps: asSteps(body, `${path}.steps`).build(`${path}.steps`) };
    }
    case "branch": {
      const paths = (cfg.paths as { name: string; when: unknown; steps: unknown }[]).map((p, i) => ({
        name: p.name,
        when: lowerAt(p.when, `${path}.paths[${i}].when`),
        steps: asSteps(p.steps, `${path}.paths[${i}]`).build(`${path}.paths.${p.name}`),
      }));
      const out: Record<string, unknown> = { paths };
      if (cfg.default !== undefined) out.default = { steps: asSteps(cfg.default, `${path}.default`).build(`${path}.default`) };
      return out;
    }
    case "parallel": {
      const { branches, ...rest } = cfg;
      return {
        branches: Object.entries(branches as Record<string, unknown>).map(([name, b]) => ({
          name,
          steps: asSteps(b, `${path}.branches.${name}`).build(`${path}.branches.${name}`),
        })),
        ...(lowerAt(rest, path) as object),
      };
    }
  }
  return lowerAt(cfg, path);
}

function asSteps(v: unknown, path: string): Steps {
  if (v instanceof Steps) return v;
  throw new Error(`${path}: expected steps() with .step(...) calls`);
}

/** Compiles expression functions to CEL strings, at any depth. */
export function lowerAt(v: unknown, path: string): unknown {
  if (typeof v === "function") {
    try {
      return "=" + compileFunction(v.toString());
    } catch (e) {
      if (e instanceof ExpressionError) throw new ExpressionError(`${path}: ${e.message}`);
      throw e;
    }
  }
  if (v instanceof Steps) throw new Error(`${path}: steps are not allowed here`);
  if (Array.isArray(v)) return v.map((x, i) => lowerAt(x, `${path}[${i}]`));
  if (v !== null && typeof v === "object") {
    const out: Record<string, unknown> = {};
    for (const [k, x] of Object.entries(v)) {
      // defineProperty, so a key named __proto__ stays a plain property.
      if (x !== undefined) Object.defineProperty(out, k, { value: lowerAt(x, `${path}.${k}`), enumerable: true, writable: true, configurable: true });
    }
    return out;
  }
  return v;
}
