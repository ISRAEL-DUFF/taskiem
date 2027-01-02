// TypeScript view of the wd/v1 contract (schemas/wd-v1.schema.json).
// The JSON Schema is the source of truth; these types must not be looser.

/** A CEL expression: a string starting with "=". */
export type Expression = `=${string}`;

/** "<n><unit>" repeated; units ms, s, m, h, d. */
export type Duration = string;

export type ActionClass = "read" | "idempotent_write" | "reconcilable_write" | "unsafe_write";

/** Literals or expressions, at any depth. */
export type Values = { [key: string]: unknown };

export interface Retry {
  max: number;
  backoff?: "fixed" | "exponential";
  initial?: Duration;
  max_delay?: Duration;
  max_duration?: Duration;
}

export interface SubFlow {
  steps: Step[];
}

interface StepBase {
  id: string;
  name?: string;
  description?: string;
  needs?: string[];
  when?: Expression;
  retry?: Retry;
  timeout?: Duration;
  on_error?: SubFlow;
}

export interface ConnectorStep extends StepBase {
  type: "connector";
  connector: `${string}@${number}`;
  action: string;
  connection?: string;
  input?: Values;
  effect?: { idempotency_seed?: Expression };
  compensate?: { action: string; input?: Values };
}

/** A capability done by whichever rail the connection is (docs/contracts/wd-v1.md, capability steps). */
export interface CapabilityStep extends StepBase {
  type: "capability";
  uses: string;
  connection?: string;
  input?: Values;
  effect?: { idempotency_seed?: Expression };
}

/**
 * A callable template used as a step (docs/contracts/wd-v1.md, template
 * steps): expanded into the template's steps when the workflow is
 * deployed; its output is the template's outputs.
 */
export interface TemplateStep extends StepBase {
  type: "template";
  /** A library template's id, or (workflow) one of the business's callable workflows; exactly one of the two. */
  template?: string;
  workflow?: string;
  params?: Record<string, unknown>;
  input?: Values;
}

/** What a callable workflow gives back to a template step that uses it (docs/contracts/wd-v1.md, callable workflows). */
export interface Output {
  name: string;
  type: "string" | "integer" | "number" | "boolean" | "list" | "object";
  title: string;
  description: string;
  value: Expression;
  /** A tool may show this output to customers and linked businesses. */
  public?: boolean;
  /** The output is personal data of this category: masked in a tool's answer. */
  "x-pii"?: string;
}

export interface CodeStep extends StepBase {
  type: "code";
  input?: Values;
  config:
    | { language: "javascript" | "typescript" | "python"; source: string; secrets?: string[]; limits?: { memory_mb?: number; cpu?: Duration } }
    | { language: "wasm"; module: `sha256:${string}`; secrets?: string[]; limits?: { memory_mb?: number; cpu?: Duration } };
}

/** Container step limits; the platform clamps them and refuses more than its maxima. */
export interface ContainerLimits {
  /** CPU cores, as Kubernetes writes them: "500m", "1", "1.5" (at most 4). */
  cpu?: string;
  /** At most 4096. */
  memory_mb?: number;
  /** At most 30m. */
  timeout?: Duration;
  /** Largest output accepted, at most 1 MiB. */
  output_bytes?: number;
}

/** A pinned image run in the container sandbox (docs/container-steps.md). */
export interface ContainerStep extends StepBase {
  type: "container";
  input?: Values;
  effect?: { idempotency_seed?: Expression };
  config: {
    /** registry/repository@sha256:<64 hex>; tags are refused. */
    image: `${string}@sha256:${string}`;
    command: string[];
    args?: string[];
    input_mode?: "stdin" | "file";
    output_mode?: "stdout" | "file";
    secrets?: string[];
    secrets_mode?: "env" | "file";
    class?: "read" | "idempotent_write" | "unsafe_write";
    limits?: ContainerLimits;
  } & ({ network?: "none"; hosts?: never } | { network: "egress"; hosts: string[] });
}

export interface HttpStep extends StepBase {
  type: "http";
  effect?: { idempotency_seed?: Expression };
  config:
    | { method: "GET" | "HEAD"; url: string; headers?: Values; query?: Values; body?: unknown; class?: ActionClass; idempotency_header?: string }
    | { method: "POST" | "PUT" | "PATCH" | "DELETE"; url: string; headers?: Values; query?: Values; body?: unknown; class: Exclude<ActionClass, "read">; idempotency_header?: string };
}

export interface BranchStep extends StepBase {
  type: "branch";
  config: { paths: { name: string; when: Expression; steps: Step[] }[]; default?: SubFlow };
}

export interface ParallelStep extends StepBase {
  type: "parallel";
  config: { branches: { name: string; steps: Step[] }[]; join?: "all" | "any"; max_concurrency?: number };
}

export interface ForeachStep extends StepBase {
  type: "foreach";
  config: { items: Expression; max_concurrency?: number; max_items?: number; steps: Step[] };
}

export interface WaitStep extends StepBase {
  type: "wait";
  config: { duration: Duration } | { until: Expression };
}

export interface SignalStep extends StepBase {
  type: "signal";
  /** pages: a page's button may send this signal to a run waiting here (docs/spec/pages.md §7). */
  config: { event: string; correlation: Expression; timeout?: Duration; pages?: boolean };
}

/** Waits for another system to call the run back at run.callbacks.<id> (docs/contracts/wd-v1.md, callback steps). */
export interface CallbackStep extends StepBase {
  type: "callback";
  config?: { timeout?: Duration; on_timeout?: "fail" | "continue" };
}

/** Answers the webhook call that started the run (a webhook trigger with respond: true). */
export interface RespondStep extends StepBase {
  type: "respond";
  config: { status?: number; headers?: Values; body: unknown };
}

export interface ApprovalStep extends StepBase {
  type: "approval";
  config: {
    policy?: string;
    role?: string;
    count?: number;
    timeout?: Duration;
    on_timeout?: "reject" | "fail" | `escalate:${string}`;
    subject?: Values;
  };
}

/** A form step (docs/spec/forms.md 6.7): a one-time link to someone, and a wait for their answers (the step's output, with respondent). */
export interface FormStep extends StepBase {
  type: "form";
  config: {
    title: string;
    description?: string;
    /** A person (docs/spec/device-fields.md §2): a phone or email (usually an expression over the run), members with a role, or one member (an id or an expression). `link` waits for device fields D1 and "starter" for made tools M4; both are refused until then. */
    to: { phone: string } | { email: string } | { role: string } | { member: string } | { link: string } | "starter";
    via?: ("sms" | "email")[];
    verify?: boolean;
    /** The questions, as an inputs schema (x-form hints per property). */
    schema: object;
    /** Field to value (expressions over the run). */
    prefill?: Values;
    /** Default 7d. */
    timeout?: Duration;
    /** Durations after sending, each shorter than the timeout. */
    remind?: Duration[];
    /** continue completes the step with {timed_out: true}. */
    on_timeout?: "fail" | "continue";
  };
}

/** Runs another workflow of the business as a child run (docs/contracts/wd-v1.md, subflow steps): workflow is its id; without version, the version published when the step starts; wait (the default) makes the step wait for the run to end, its output then {run_id, status, outputs}. */
export interface SubflowStep extends StepBase {
  type: "subflow";
  input?: Values;
  config: { workflow: string; version?: number; wait?: boolean };
}

export interface TransformStep extends StepBase {
  type: "transform";
  config: { output: unknown };
}

/** Asks the deployment's AI model at run time (docs/contracts/wd-v1.md, AI steps): personal data in the prompt and input is hidden behind placeholders, except the input fields listed in personal_data; the output is the answer, matching output_schema. */
export interface AiStep extends StepBase {
  type: "ai";
  input?: Values;
  config: { prompt: string; output_schema: object | boolean; model?: string; personal_data?: string[] };
}

export type Step =
  | ConnectorStep | CapabilityStep | TemplateStep | CodeStep | ContainerStep | HttpStep | BranchStep | ParallelStep | ForeachStep
  | WaitStep | SignalStep | CallbackStep | RespondStep | ApprovalStep | FormStep | SubflowStep | TransformStep | AiStep;

export type StepType = Step["type"];

export interface Trigger {
  type: "webhook" | "schedule" | "connector_event" | "capability_event" | "polling" | "database_change" | "manual" | "whatsapp" | "ussd" | "email" | "subflow" | "storefront" | "form" | "invoice" | "link";
  config?: Record<string, unknown>;
}

/**
 * A storefront trigger's config (docs/spec/fronts.md §5.3): action names one of the built-in four on the storefront's
 * first front; action_id, when set, names any action on any front, and action is then ignored.
 */
export interface StorefrontTriggerConfig {
  action: "order" | "enquiry" | "callback" | "booking" | "hire" | "space" | "tickets" | "class" | "quote";
  action_id?: string;
}

/** A page of a form: its fields (inputs-schema properties), shown unless show_if (CEL over answers) is false. */
export interface FormPage {
  title?: string;
  fields: string[];
  show_if?: string;
}

/** A form trigger's config (docs/spec/forms.md 6.1): the fields are the workflow's inputs schema. */
export interface FormTriggerConfig {
  title: string;
  description?: string;
  /** public (the default), link (one-time links) or members (signed in, optionally in roles). */
  access?: "public" | "link" | "members";
  roles?: string[];
  /** A code sent to the respondent's phone or email before submitting. */
  verify?: "phone" | "email";
  /** Without pages, one page with every field. */
  pages?: FormPage[];
  after?: { mode?: "message" | "redirect" | "result"; message?: string; url?: string; status?: boolean };
  once_per?: "phone" | "email" | "member";
}

/** A screen id in a USSD menu. */
export type UssdScreenId = string;

/** A numbered choice on a USSD menu screen. */
export interface UssdOption {
  label: string;
  next: UssdScreenId;
  /** Stored under the screen's input when chosen (the label when absent). */
  value?: string | number | boolean;
  /** Shown only when true; CEL over trigger.body (the inputs so far). */
  when?: Expression;
}

/** What a USSD input screen accepts. */
export interface UssdValidate {
  type?: "text" | "number" | "integer";
  /** RE2, matched against the whole input. */
  pattern?: string;
  min?: number;
  max?: number;
  min_length?: number;
  max_length?: number;
  /** Must be true for the input to be accepted; CEL over trigger.body with the new value in place. */
  when?: Expression;
}

/** One USSD screen (docs/ussd.md). Texts take {{input}} placeholders. */
export interface UssdScreen {
  id: UssdScreenId;
  type: "menu" | "input" | "confirm" | "end";
  text: string;
  options?: UssdOption[];
  input?: string;
  next?: UssdScreenId;
  validate?: UssdValidate;
  error?: string;
  confirm_label?: string;
  cancel_label?: string;
  /** The final message after confirmation; takes {{reference}}. */
  done?: string;
}

/** A ussd trigger's config: the menu the edge walks. */
export interface UssdMenu {
  service_code: string;
  start?: UssdScreenId;
  max_chars?: number;
  screens: UssdScreen[];
  notify?: { sms: boolean; connection?: string; completed?: string; failed?: string };
}

export interface WorkflowDefinition {
  schema: "wd/v1";
  id: `wf_${string}`;
  version: number;
  name: string;
  description?: string;
  trigger: Trigger;
  inputs?: { schema?: object | boolean };
  steps: Step[];
  types?: Record<string, object | boolean>;
  settings?: { timeout?: Duration; concurrency_key?: Expression; max_concurrency?: number; retention?: Duration };
  outputs?: Output[];
  /** Who may start it by hand (decision 0073): members holding one of these roles, beside run.start; owners always may. Left out: everyone with run.start. */
  roles?: string[];
  /** The workflow as a tool in the chat (decision 0073): its name, command, who it is for and what it answers with. */
  tool?: Tool;
}

/** A value an answer shows: words, or an expression over outputs (and item in a list's rows). */
export type AnswerValue = string;

/** A button that fills another tool's form. */
export interface ToolButton {
  label: string;
  /** The command of the tool whose form it fills. */
  tool: string;
  inputs?: Record<string, unknown>;
  once?: boolean;
}

/** An answer's button: it opens a tool, calls a number, opens a page on a website the business proved, or shares a card in one of the person's chats. */
export type AnswerButton = ToolButton | { label: string; call: AnswerValue } | { label: string; link: AnswerValue } | { label: string; share: AnswerShare };

/** A card to send in a chat; its buttons, for whoever is sent it, open a tool or a page. */
export interface AnswerShare {
  title: AnswerValue;
  sub?: AnswerValue;
  lines?: AnswerLine[];
  progress?: { value: AnswerValue; target: AnswerValue; money?: boolean };
  buttons: (ToolButton | { label: string; link: AnswerValue })[];
}

export interface AnswerState {
  text: AnswerValue;
  tone?: "plain" | "good" | "warn" | "bad";
}

export interface AnswerLine {
  label: string;
  value: AnswerValue;
}

/** One part of an answer, or an answer with nothing to open. */
export type AnswerPart = AnswerExtras & (
  | { type: "text"; text: AnswerValue }
  | { type: "card"; title: AnswerValue; ref?: AnswerValue; state?: AnswerState; lines?: AnswerLine[]; amount?: AnswerValue }
  | { type: "list"; from: string; title?: AnswerValue; item: { title: AnswerValue; sub?: AnswerValue; state?: AnswerState; value?: AnswerValue; amount?: AnswerValue }; empty?: string; actions?: AnswerButton[] }
  /** Where something has reached: stages with now, or from a list whose state is done, now or next. */
  | { type: "steps"; title: AnswerValue; stages?: string[]; now?: AnswerValue; from?: string; item?: { title: AnswerValue; sub?: AnswerValue; state: AnswerValue } }
  /** Who has done their part; states says what the business's own words mean. */
  | { type: "people"; title: AnswerValue; text?: AnswerValue; from: string; item: { name: AnswerValue; sub?: AnswerValue; state?: AnswerValue; turn?: AnswerValue }; states?: Record<string, "done" | "waiting" | "late" | "no">; lines?: AnswerLine[] }
  /** How far along something is: two numbers, in kobo with money. */
  | { type: "progress"; title: AnswerValue; text?: AnswerValue; value: AnswerValue; target: AnswerValue; money?: boolean; lines?: AnswerLine[] }
  /** The first card, with up to four figures. */
  | { type: "home"; text?: AnswerValue; tiles?: { label: string; value?: AnswerValue; amount?: AnswerValue; sub?: AnswerValue }[] }
);

/** What any kind of answer may have. */
export interface AnswerExtras {
  /** At most four. */
  buttons?: AnswerButton[];
  /** One picture: one the business keeps in Taskiem, or on a website it proved; words say what it shows. */
  photo?: { value: AnswerValue; words: AnswerValue };
}

/** What a tool answers with; full is a longer answer it opens to, for a workflow that only looks things up. */
export type Answer = AnswerPart & { full?: { title: AnswerValue; sub?: AnswerValue; sections: AnswerPart[] } };

export interface Tool {
  name: string;
  command: string;
  about: string;
  says?: string[];
  icon?: string;
  for?: "members" | "customers" | "linked";
  answer?: Answer;
}
