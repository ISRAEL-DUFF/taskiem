import { describe, expect, it } from "vitest";
import type { Step, WorkflowDefinition } from "@sdk/wd";
import { earlierAnywhere, inForeach, sampleWords, sourcesAnywhere, valueAt, withStarted, hearsTransfers, missesTransfers, MONEY_IN_EVENTS } from "./sources";
import { TRIGGER_CHOICES, blankWorkflow, type TriggerChoice } from "./triggers";
import { newChoice } from "../lib/flow";
import { segmentsOf } from "../lib/fieldtext";
import { rulesOf } from "../lib/plaincanvas";

const form = (id: string, needs?: string[]): Step =>
  ({ id, type: "form", config: { title: id, to: { role: "owner" }, schema: { type: "object", properties: { qty: { type: "integer", title: "Quantity" } } } }, ...(needs ? { needs } : {}) }) as Step;

const def = (): Pick<WorkflowDefinition, "trigger" | "inputs" | "steps"> => {
  const choice = newChoice("ok") as Step & { needs?: string[]; config: { paths: { steps: Step[] }[] } };
  choice.needs = ["ask"];
  choice.config.paths[0] = { ...choice.config.paths[0], steps: [form("more"), form("last", ["more"])] };
  const each = { id: "each", type: "foreach", needs: ["ok"], config: { items: "=trigger.body.items", steps: [form("per")] } } as unknown as Step;
  return { trigger: { type: "manual" }, inputs: { schema: { type: "object", properties: { name: { type: "string", title: "Customer name" } } } }, steps: [form("ask"), choice, each] };
};

describe("what a step can use", () => {
  it("reaches the steps before its path, and before it in the path", () => {
    expect(earlierAnywhere(def().steps, "last").map((s) => s.id)).toEqual(["ask", "more"]);
    expect(earlierAnywhere(def().steps, "per").map((s) => s.id)).toEqual(["ask", "ok"]);
  });

  it("names them in words, with the item inside a for each", () => {
    const labels = sourcesAnywhere(def(), "last", []).map((s) => s.label);
    expect(labels).toEqual(["What was filled in: Customer name", "From “ask”: Quantity", "From “more”: Quantity"]);
    expect(inForeach(def().steps, "per")).toBe(true);
    expect(sourcesAnywhere(def(), "per", [])[0]).toEqual({ label: "This item", expr: "=item" });
  });
});

describe("an item's parts in a for each", () => {
  const over = (items: string, read?: object): Pick<WorkflowDefinition, "trigger" | "inputs" | "steps"> => ({
    trigger: { type: "manual" },
    inputs: { schema: { type: "object", properties: { people: { type: "array", items: { type: "object", properties: { phone: { type: "string", title: "Phone" }, owed_kobo: { type: "integer" } } } } } } },
    steps: [...(read ? [read as Step] : []), { id: "each", type: "foreach", ...(read ? { needs: ["read"] } : {}), config: { items, steps: [form("per")] } } as unknown as Step],
  });
  const parts = (d: Parameters<typeof sourcesAnywhere>[0], more?: Parameters<typeof sourcesAnywhere>[4]) => sourcesAnywhere(d, "per", [], [], more).filter((s) => s.expr.includes("item.")).map((s) => [s.label, s.expr]);
  it("come from a form's list, a data table's columns or the last test", () => {
    expect(parts(over("=trigger.body.people"))).toEqual([
      ["This item: Phone", "=item.phone"],
      ["This item: owed (₦)", "=double(item.owed_kobo) / 100.0"],
    ]);
    const read = { id: "read", type: "connector", connector: "xenibase@1", action: "read_rows", connection: "data_tables", input: { table: "customers" } };
    const tables = { customers: [{ name: "full_name", title: "Name" }, { name: "owes", title: "Owes", type: "number" }] };
    expect(parts(over("=steps.read.output.rows", read), { tables })).toEqual([
      ["This item: Name", "=item.full_name"],
      ["This item: Owes", "=item.owes"],
    ]);
    const http = { id: "read", type: "http", config: { method: "GET", url: "https://x.example" } };
    expect(parts(over("=steps.read.output.body.list", http), { result: { outputs: { read: { body: { list: [{ email: "a@b.example" }] } } } } })).toEqual([["This item: email", "=item.email"]]);
    expect(parts(over("=steps.read.output.body.list", http))).toEqual([]);
  });
});

describe("a value's sample in a test", () => {
  const result = { trigger: { body: { name: "Adaeze" } }, outputs: { ask: { qty: 3 } } };
  it("reads what started it and what each step gave", () => {
    expect(valueAt(result, "=trigger.body.name")).toBe("Adaeze");
    expect(valueAt(result, "=steps.ask.output.qty")).toBe(3);
    expect(valueAt(result, "=steps.nope.output.qty")).toBeUndefined();
    expect(valueAt(undefined, "=trigger.body.name")).toBeUndefined();
  });
  it("says a sample in a few words", () => {
    expect(sampleWords([1, 2])).toBe("2 items");
    expect(sampleWords({ a: 1 })).toBe("1 field");
    expect(sampleWords(null)).toBe("nothing");
  });
});

describe("what started it", () => {
  it("offers a payment's fields, then what a test's sample held", () => {
    const pay = withStarted([], { type: "capability_event" });
    expect(pay.map((s) => s.expr)).toEqual(["=trigger.fields.payment_id", "=double(trigger.fields.amount_kobo) / 100.0", "=trigger.fields.currency", "=trigger.fields.paid_at"]);
    expect(pay[1]?.label).toBe("What started it: Amount (₦)");
    expect(valueAt({ trigger: { fields: { amount_kobo: 150050 } }, outputs: {} }, pay[1]?.expr ?? "")).toBe(1500.5);
    const hook = withStarted([{ label: "From “Check”: ok", expr: "=steps.check.output.ok" }], { type: "webhook" }, { trigger: { body: { name: "Ada" } } });
    expect(hook.map((s) => s.expr)).toEqual(["=trigger.body.name", "=steps.check.output.ok"]);
    const form = [{ label: "What was filled in: Name", expr: "=trigger.body.name" }];
    expect(withStarted(form, { type: "form" }, { trigger: { body: { name: "Ada", extra: 1 } } })).toBe(form);
  });
});

describe("an order that comes in", () => {
  const order = TRIGGER_CHOICES.find((c) => c.type === "storefront");
  const d = blankWorkflow("wf_orders" as WorkflowDefinition["id"], "Orders", order as TriggerChoice);
  it("gives the steps its customer, items and total from the start", () => {
    const list = sourcesAnywhere(d, "next", []);
    const at = (label: string) => list.find((s) => s.label === label)?.expr;
    expect(at("The order: Order number")).toBe("=trigger.body.reference");
    expect(at("The order: Customer, name")).toBe("=trigger.body.customer.?name.orValue('')");
    expect(at("The order: What was ordered")).toBe("=trigger.body.summary");
    expect(at("The order: total (₦)")).toBe("=double(trigger.body.total_kobo) / 100.0");
  });
  it("keeps questions a workflow already has", () => {
    const own = { schema: { type: "object", properties: { reference: { type: "string" } } } };
    expect(order?.apply({ ...d, inputs: own } as WorkflowDefinition).inputs).toEqual(own);
  });
});

describe("the parts of a piece", () => {
  it("offers an invoice's customer, and an email's sender, by name alone", () => {
    const trigger = { body: { number: "INV-1", customer: { name: "Ada", email: "ada@x.example" }, items: [1], from: { address: "a@x.example", name: "A" } } };
    const list = withStarted([], { type: "invoice" }, { trigger });
    const name = list.find((s) => s.label === "What started it: Customer, name");
    expect(name?.expr).toBe("=trigger.body.customer.?name.orValue('')");
    expect(valueAt({ trigger, outputs: {} }, name?.expr ?? "")).toBe("Ada");
    expect(list.map((s) => s.label)).toContain("What started it: From, address");
    // One that is not there gives nothing, and stops no run.
    expect(valueAt({ trigger: { body: { customer: {} } }, outputs: {} }, name?.expr ?? "")).toBe("");
  });
});

describe("money in, both ways it comes", () => {
  const both = { type: "capability_event", config: { events: MONEY_IN_EVENTS } };
  it("knows a workflow that hears payments but not transfers", () => {
    expect(hearsTransfers(both)).toBe(true);
    expect(missesTransfers(both)).toBe(false);
    expect(missesTransfers({ type: "capability_event", config: { events: ["payment.received"] } })).toBe(true);
    expect(missesTransfers({ type: "capability_event", config: { events: ["payout.failed"] } })).toBe(false);
    expect(missesTransfers({ type: "webhook" })).toBe(false);
  });
  it("offers what both give, read whichever came", () => {
    const [amount, who, reference] = withStarted([], both).map((s) => s.expr);
    const card = { trigger: { fields: { amount_kobo: 500000, payment_id: "P1" } }, outputs: {} };
    const transfer = { trigger: { fields: { amount_kobo: 500000, reference: "R1", payer_name: "Ada" } }, outputs: {} };
    expect(valueAt(card, amount ?? "")).toBe(5000);
    expect([valueAt(card, who ?? ""), valueAt(transfer, who ?? "")]).toEqual(["a customer", "Ada"]);
    expect([valueAt(card, reference ?? ""), valueAt(transfer, reference ?? "")]).toEqual(["P1", "R1"]);
  });
  it("keeps them readable in a message and in a rule", () => {
    for (const s of withStarted([], both)) {
      const e = s.expr.slice(1);
      expect(segmentsOf(`='Hi ' + string(${e})`, () => "x")).toEqual([{ text: "Hi " }, { expr: s.expr, label: "x" }]);
    }
    expect(rulesOf("=trigger.fields.?payer_name.orValue('a customer') == 'Ada'")?.rules).toHaveLength(1);
  });
});
