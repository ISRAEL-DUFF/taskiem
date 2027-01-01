// What can start a workflow, in plain words (docs/workflow-builder.md):
// the cards on "When should it run?" and the choices under Settings → When
// it runs. Each makes the trigger with settings that work as they are;
// Settings changes them later.
import type { WorkflowDefinition } from "@sdk/wd";
import { startFormTrigger } from "../canvas/FormEditor";
import { MONEY_IN_EVENTS } from "./sources";

export interface TriggerChoice {
  type: WorkflowDefinition["trigger"]["type"];
  title: string;
  sub: string;
  icon: string;
  /** The definition with this trigger, its other parts kept. */
  apply: (def: WorkflowDefinition) => WorkflowDefinition;
}

const plain =
  (type: WorkflowDefinition["trigger"]["type"], config?: Record<string, unknown>) =>
  (def: WorkflowDefinition): WorkflowDefinition => ({ ...def, trigger: config ? { type, config } : { type } });

// What an order gives its workflow (engine/storefront/orders.go), as the
// template storefront-order asks for it: without it the steps would have
// no customer, items or total to use.
const text = (title: string, pii?: string) => ({ type: "string", title, ...(pii ? { "x-pii": pii } : {}) });
const ORDER_INPUTS = {
  type: "object",
  required: ["reference", "customer", "total", "summary", "payment"],
  properties: {
    reference: text("Order number"),
    kind: text("Kind of order"),
    customer: {
      type: "object",
      title: "Customer",
      properties: { name: text("Name", "name"), phone: text("Phone", "phone"), email: text("Email", "email"), address: text("Address", "address"), message: text("Message", "free_text") },
    },
    basket: { type: "array", title: "Items, as a list" },
    total_kobo: { type: "integer", title: "Total, in kobo" },
    total: text("Total, in words such as ₦5,000"),
    summary: text("What was ordered"),
    fulfilment: text("Pickup or delivery"),
    payment: { type: "object", title: "Payment", properties: { mode: text("How they pay"), status: text("Paid or not") } },
  },
};

const orderTrigger = (def: WorkflowDefinition): WorkflowDefinition => {
  const has = Object.keys((def.inputs?.schema as { properties?: object } | undefined)?.properties ?? {}).length > 0;
  return { ...plain("storefront", { action: "order" })(def), inputs: has ? def.inputs : { schema: ORDER_INPUTS } };
};

// A WhatsApp message is not among them: such a workflow cannot be published
// yet (engine/ingest/triggers.go, Check). A service's own events can.
export const TRIGGER_CHOICES: TriggerChoice[] = [
  { type: "schedule", title: "On a schedule", sub: "Every morning, every Monday, on the 1st of the month", icon: "clock", apply: plain("schedule", { cron: "0 9 * * 1-5", timezone: "Africa/Lagos" }) },
  { type: "capability_event", title: "A payment comes in", sub: "Money lands in your account, whichever bank or provider", icon: "card", apply: plain("capability_event", { events: MONEY_IN_EVENTS }) },
  { type: "storefront", title: "An order comes in", sub: "Someone orders on your storefront", icon: "orders", apply: orderTrigger },
  { type: "form", title: "Someone fills in a form", sub: "A form you share by link or QR code", icon: "forms", apply: (def) => startFormTrigger(def) as WorkflowDefinition },
  { type: "email", title: "An email comes in", sub: "Mail to the workflow's own address", icon: "mail", apply: plain("email", {}) },
  { type: "manual", title: "When you start it", sub: "With a button here, or by asking the assistant", icon: "play", apply: plain("manual") },
  {
    type: "webhook",
    title: "Another app tells it",
    sub: "Your website or another service calls its web address",
    icon: "code",
    apply: (def) => plain("webhook", { path: "/" + def.id.replace(/^wf_/, ""), auth: "hmac" })(def),
  },
];

/** A new workflow with nothing in it yet but what starts it. */
export function blankWorkflow(id: WorkflowDefinition["id"], name: string, choice: TriggerChoice): WorkflowDefinition {
  return choice.apply({ schema: "wd/v1", id, version: 1, name, trigger: { type: "manual" }, steps: [] });
}
