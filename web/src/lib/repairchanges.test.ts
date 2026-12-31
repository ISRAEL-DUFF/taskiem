import type { WorkflowDefinition } from "@sdk/wd";
import { describe, expect, it } from "vitest";
import type { ConnectorInfo } from "../api";
import { changesOf } from "./repairchanges";

const connectors = [
  { ref: "whatsapp@1", id: "whatsapp", name: "WhatsApp", category: "messaging", actions: { send_message: { title: "Send a message", input: { type: "object", properties: { to: { type: "string", title: "Phone number" }, text: { type: "string" } } } } } },
] as unknown as ConnectorInfo[];

const def = (steps: unknown[], more: object = {}) => ({ schema: "wd/v1", id: "wf_a", version: 1, name: "Tell", trigger: { type: "manual" }, steps, ...more }) as unknown as WorkflowDefinition;
const find = { id: "find", name: "Find the customer", type: "transform", output: { phone: "1" } };
const tell = (input: object, more: object = {}) => ({ id: "tell", name: "Tell the customer", type: "connector", connector: "whatsapp@1", action: "send_message", needs: ["find"], input, ...more });

describe("what a proposed fix changes", () => {
  it("names the step and the setting, what it was and what it will be", () => {
    const before = def([find, tell({ to: "=steps.find.output.number", text: "Hello" })]);
    const after = def([find, tell({ to: "=steps.find.output.phone", text: "Hello" }, { timeout: "1h" })]);
    expect(changesOf(before, after, connectors)).toEqual([
      {
        title: "Tell the customer",
        settings: [
          { label: "Phone number", was: "[From “Find the customer”: number]", will: "[From “Find the customer”: phone]" },
          { label: "How long it may take", was: "nothing", will: "1 hour" },
        ],
      },
    ]);
  });

  it("says a step is new or taken out, inside a choice too", () => {
    const choice = (steps: unknown[]) => ({ id: "c", name: "Paid?", type: "branch", config: { paths: [{ name: "yes", when: "=true", steps }], default: { steps: [] } } });
    const got = changesOf(def([choice([tell({ text: "a" })])]), def([choice([find])], { name: "Tell them" }), connectors);
    expect(got.map((c) => [c.title, c.whole])).toEqual([
      ["The workflow's name", undefined],
      ["Paid?", undefined],
      ["Find the customer", "added"],
      ["Tell the customer", "removed"],
    ]);
    expect(got[1]?.settings).toEqual([{ label: "Paths, Yes: steps", was: "“Tell the customer”", will: "“Find the customer”" }]);
  });

  it("shows a formula as one, and never a raw object", () => {
    const got = changesOf(def([tell({ text: "=size(trigger.body.x) > 0 ? 'a' : 'b'" })]), def([tell({ text: { a: 1 } })]), connectors);
    const text = JSON.stringify(got);
    expect(text).toContain("a formula (size(trigger.body.x)");
    expect(text).not.toContain("[object");
  });
});
