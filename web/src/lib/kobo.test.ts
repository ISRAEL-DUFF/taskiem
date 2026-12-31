import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import type { JSONSchema } from "../api";
import { isInNaira, isKobo, koboInside, koboLabel, koboRead, koboSources, typedKobo, withoutKobo } from "./kobo";

const int = (description?: string): JSONSchema => ({ type: "integer", description });

describe("kobo boxes", () => {
  it("knows an amount in kobo by its name or its description, and nothing else", () => {
    expect(isKobo("amount_kobo", int())).toBe(true);
    expect(isKobo("amount", int("Amount in kobo"))).toBe(true);
    expect(isKobo("amount", int("Kobo; sent to Flutterwave in naira"))).toBe(true);
    expect(isKobo("amount", int("KES cents; whole shillings only (100 = KES 1)"))).toBe(false);
    expect(isKobo("amount", int())).toBe(false);
    expect(isKobo("note_kobo", { type: "string" })).toBe(false);
  });

  it("is naira only while the currency beside it is", () => {
    const schema = (currency: JSONSchema, required: string[] = []): JSONSchema => ({ type: "object", required, properties: { amount: int("Minor units (kobo for NGN)"), currency } });
    const kobo = (s: JSONSchema, value?: Record<string, unknown>) => isKobo("amount", s.properties?.amount, { schema: s, value });
    expect(kobo(schema({ type: "string", default: "NGN" }))).toBe(true);
    expect(kobo(schema({ type: "string", default: "NGN" }), { currency: "USD" })).toBe(false);
    expect(kobo(schema({ type: "string" }, ["currency"]))).toBe(false);
    expect(kobo(schema({ type: "string" }, ["currency"]), { currency: "NGN" })).toBe(true);
  });

  it("every amount of the payment and books steps is a naira box, or is said to be kobo in its list", () => {
    const file = JSON.parse(readFileSync(new URL("../../../schemas/capabilities-v1.json", import.meta.url), "utf8")) as { capabilities: Record<string, { input?: JSONSchema }> };
    let seen = 0;
    for (const [cap, c] of Object.entries(file.capabilities)) {
      for (const [k, s] of Object.entries(c.input?.properties ?? {})) {
        const inside = Object.keys(s.items?.properties ?? {}).filter((x) => /amount|price|vat|fee/.test(x) && s.items?.properties?.[x]?.type === "integer");
        if (/amount|price|vat|fee/.test(k) && s.type === "integer") {
          expect(isKobo(k, s, { schema: c.input, value: { currency: "NGN" } }), `${cap}.${k}`).toBe(true);
          seen++;
        }
        expect(koboInside(s), `${cap}.${k}`).toEqual(inside);
        seen += inside.length;
      }
    }
    expect(seen).toBeGreaterThan(10);
  });

  it("types naira and keeps kobo", () => {
    expect(typedKobo("4,500")).toBe(450000);
    expect(typedKobo("₦4,500.50")).toBe(450050);
    expect(typedKobo("")).toBeUndefined();
    expect(typedKobo("4500 naira")).toBe("bad");
    expect(typedKobo("-5")).toBe("bad");
  });

  it("does not say kobo beside a naira box", () => {
    expect(koboLabel("amount_kobo")).toBe("Amount");
    expect(koboLabel("vat_kobo")).toBe("Vat");
    expect(koboLabel("amount", "Amount in kobo")).toBe("Amount");
    for (const [from, to] of [
      ["Amount in kobo", ""],
      ["Kobo", ""],
      ["Kobo, in whole naira (divisible by 100)", "In whole naira (divisible by 100)"],
      ["Kobo you expected", "The amount you expected"],
      ["Minor units (kobo for NGN)", ""],
      ["VAT included in amount_kobo", "VAT included in the amount"],
      ["A part refund: how much of the payment, in kobo (leave out for all of it)", "A part refund: how much of the payment (leave out for all of it)"],
      ["What the customer must send", "What the customer must send"],
    ] as const)
      expect(withoutKobo(from)).toBe(to);
  });

  it("offers an earlier amount in kobo, or turned into it, and reads the sample back", () => {
    const naira = "=double(trigger.fields.amount_kobo) / 100.0";
    const got = koboSources([
      { label: "What started it: Amount (₦)", expr: naira, number: true, sample: 4500 },
      { label: "What was filled in: Amount", expr: "=trigger.body.amount", number: true, sample: 1500 },
      { label: "From “Check”: Total kobo", expr: "=steps.check.output.total_kobo", number: true },
      { label: "What was filled in: Name", expr: "=trigger.body.name" },
    ]);
    expect(got.map((s) => [s.label, s.expr, s.sample])).toEqual([
      ["What started it: Amount (in kobo)", "=trigger.fields.amount_kobo", 450000],
      ["What was filled in: Amount", "=trigger.body.amount", 1500],
      ["What was filled in: Amount, typed in naira", "=int(math.round(double(trigger.body.amount) * 100.0))", 150000],
      ["From “Check”: Total kobo", "=steps.check.output.total_kobo", undefined],
      ["What was filled in: Name", "=trigger.body.name", undefined],
    ]);
    expect(koboRead(450000)).toContain("₦4,500");
    expect(koboRead(undefined)).toContain("in kobo");
    expect(isInNaira(naira)).toBe(true);
    expect(isInNaira("=trigger.fields.amount_kobo")).toBe(false);
  });
});
