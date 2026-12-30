import { describe, expect, it } from "vitest";
import { commandLabel, commandNameFrom, formFields, formInput, handleFrom, homeChoices, problemsAt, problemTab, requestWords, tookWords, waitsWords, type AppDoc } from "./appmaker";

const doc: AppDoc = {
  app: "app/v1",
  handle: "gorro",
  name: "Gorro",
  about: "Savings",
  commands: [
    { name: "balance", about: "What you saved", answers_at_once: true },
    { name: "goal", about: "One goal", answers_at_once: true, input: { type: "object", properties: { goal: { type: "string", title: "Goal" } }, required: ["goal"] } },
    { name: "withdraw", about: "Take out" },
    { name: "branch", about: "Near you", workflow: "w1" },
  ],
};

describe("your app", () => {
  it("names things people type from their words", () => {
    expect(handleFrom("Gorro Savings Ltd.")).toBe("gorrosavingsltd");
    expect(commandNameFrom("Pay my school fees!")).toBe("pay-my-school-fees");
    expect(commandNameFrom("2 for 1")).toBe("for-1");
    expect(commandLabel({ name: "pay-fees" })).toBe("Pay fees");
  });
  it("offers as the home card only what reads and needs nothing", () => {
    const tools = [{ id: "w1", name: "Branch", command: "branch", reads: true }];
    expect(homeChoices(doc, tools).map((c) => c.name)).toEqual(["balance", "branch"]);
    expect(homeChoices(doc, []).map((c) => c.name)).toEqual(["balance"]);
  });
  it("keeps what a form says besides what the page shows", () => {
    const input = {
      type: "object",
      properties: { amount: { type: "integer", title: "How much", minimum: 100 }, day: { type: "string", format: "date", title: "Day" }, plan: { type: "string", title: "Plan", enum: ["A", "B"] } },
      required: ["amount"],
    };
    expect(formInput(formFields(input))).toEqual(input);
  });
  it("names new fields, each its own, and drops what another kind had", () => {
    const [a] = formFields({ type: "object", properties: { amount: { type: "integer", title: "How much", minimum: 100 } } });
    if (!a) throw new Error("no field");
    const words = { ...a, kind: "text" as const };
    const more = { ...a, key: 99, name: "", title: "Amount", raw: {}, required: true };
    expect(formInput([words, more])).toEqual({
      type: "object",
      properties: { amount: { type: "string", title: "How much" }, amount_2: { type: "number", title: "Amount" } },
      required: ["amount_2"],
    });
    expect(formInput([])).toBeUndefined();
    // Not live yet: the name follows the words, so "Your PIN" put right is put right.
    expect(Object.keys(formInput([{ ...words, title: "Amount to save" }], false)?.properties ?? {})).toEqual(["amount_to_save"]);
    expect(Object.keys(formInput([{ ...words, title: "Amount to save" }])?.properties ?? {})).toEqual(["amount"]);
  });
  it("leads each problem to where it is mended", () => {
    const ps = [
      { path: "/commands/1/about", message: "a" },
      { path: "/commands/10/about", message: "b" },
    ];
    expect(problemsAt(ps, "/commands/1")).toHaveLength(1);
    expect(problemTab("/commands/1/about")).toBe("commands");
    expect(problemTab("/help/phone")).toBe("trust");
    expect(problemTab("/connection")).toBe("connection");
  });
  it("says things in words", () => {
    expect(tookWords(412)).toBe("0.4 seconds");
    expect(tookWords(2000)).toBe("2 seconds");
    expect(requestWords({ state: "trouble", trouble: "slow" })).toBe("Your system took too long");
    expect(waitsWords(["first", "protected"])).toBe("We look at this version because it is your first and its word looks like a well-known name.");
  });
});
