import { describe, expect, it } from "vitest";
import { isLong, isNaira, personSchema } from "./personform";

describe("a form as a person fills it in", () => {
  it("reads what its maker wrote for people", () => {
    const f = personSchema({
      type: "object",
      required: ["amount", "source"],
      properties: {
        note: { type: "string", "x-form": { widget: "textarea", order: 2 } },
        source: { type: "string", "x-form": { hidden: true } },
        amount: { type: "integer", title: "amount", description: "raw", "x-form": { label: "How much", help: "In naira", unit: "naira", order: 1 } },
        day: { type: "string", title: "Day", format: "date" },
      },
    } as never);
    expect(Object.keys(f?.properties ?? {})).toEqual(["amount", "note", "day"]);
    expect(f?.required).toEqual(["amount"]);
    const { amount = {}, note = {}, day = {} } = f?.properties ?? {};
    expect(amount).toMatchObject({ title: "How much", description: "In naira" });
    expect([amount, note, day].map(isNaira)).toEqual([true, false, false]);
    expect([amount, note, day].map(isLong)).toEqual([false, true, false]);
    expect(personSchema(f)).toEqual(f);
  });
});
