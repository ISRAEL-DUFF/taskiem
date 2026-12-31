import { describe, expect, it } from "vitest";
import { emptyNeeded, keptAs, listed, phoneOf, plainValue, resolveSchema, showValue } from "./values";

describe("plain values", () => {
  it("keeps what a person types as they mean it", () => {
    expect(plainValue("Ade")).toBe("Ade");
    expect(plainValue(" Ade Stores ")).toBe("Ade Stores");
    expect(plainValue("0803 123 4567")).toBe("+2348031234567");
    expect(plainValue("+234 803 123 4567")).toBe("+2348031234567");
    expect(plainValue("2348031234567")).toBe("+2348031234567");
    expect(plainValue("100000")).toBe(100000);
    expect(plainValue("12.5")).toBe(12.5);
    expect(plainValue("50,000")).toBe(50000);
    expect(plainValue("-1,250,000.50")).toBe(-1250000.5);
    for (const text of ["5,00", "50,0000", "0,500", "1,2,3", "₦50,000", "50 000"]) expect(plainValue(text)).toBe(text);
    expect(plainValue("0123456789")).toBe("0123456789"); // an account number stays text
    expect(plainValue("true")).toBe(true);
    expect(plainValue('"quoted"')).toBe('"quoted"');
  });
  it("says how a typed value is kept", () => {
    expect(keptAs("50,000")).toBe("Kept as the number 50000.");
    expect(keptAs("₦50,000")).toBe("Kept as text, not as a number.");
    expect(keptAs("08031234567")).toBe("Kept as the phone number +2348031234567.");
    expect(keptAs("Ade Stores")).toBe("Kept as text.");
    expect(keptAs(" ")).toBe("");
  });
  it("finds phone numbers in any form", () => {
    expect(phoneOf("08031234567")).toBe("+2348031234567");
    expect(phoneOf("(0803) 123-4567")).toBe("+2348031234567");
    expect(phoneOf("12345")).toBeNull();
  });
  it("shows values without JSON", () => {
    expect(showValue("Ade")).toBe("Ade");
    expect(showValue(42)).toBe("42");
    expect(showValue({ a: 1 })).toBe('{"a":1}');
  });
  it("resolves an inputs schema's types for a form", () => {
    const s = resolveSchema({ $ref: "#/types/Loan" } as never, { Loan: { type: "object", properties: { amount: { type: "integer" } } } });
    expect(s?.properties?.amount?.type).toBe("integer");
  });
  it("names the needed boxes left empty, as on the form", () => {
    const schema = { type: "object", required: ["b", "a", "c"], properties: { a: { type: "number", title: "Amount" }, b: { type: "string" }, c: { type: "string", default: "x" }, d: { type: "string" } } };
    expect(emptyNeeded(schema, {})).toEqual(["Amount", "b"]);
    expect(emptyNeeded(schema, { a: 0, b: "y" })).toEqual([]);
    expect(listed(["Amount", "Name", "Date"])).toBe("Amount, Name and Date");
  });
});
