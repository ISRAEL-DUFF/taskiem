import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import type { JSONSchema } from "../api";
import { codeWords, plainInput, plainOutput } from "./capwords";

const file = JSON.parse(readFileSync(new URL("../../../schemas/capabilities-v1.json", import.meta.url), "utf8")) as { capabilities: Record<string, { input?: JSONSchema }> };

describe("plainInput", () => {
  it("leaves no step's box explained in inner words", () => {
    for (const [uses, c] of Object.entries(file.capabilities)) {
      const said = JSON.stringify(Object.values(plainInput(uses, c.input)?.properties ?? {}).map((p) => [p.title, p.description]));
      expect(said, uses).not.toMatch(/[a-z]_[a-z]|\brails?\b|RFC|NIP|answered it|retry finds/);
    }
  });
  it("keeps what is stored: the same fields, types and required ones", () => {
    const before = file.capabilities.pay_bank?.input;
    const after = plainInput("pay_bank", before);
    expect(Object.keys(after?.properties ?? {})).toEqual(Object.keys(before?.properties ?? {}));
    expect(after?.required).toEqual(before?.required);
    expect(after?.properties?.bank_code?.type).toBe("string");
  });
});

describe("what a service and a step say, in words", () => {
  it("names events and what a payment gives back", () => {
    expect(["transfer.failed", "hardBounce", "SUCCESSFUL_REFUND", "V1_POS_PURCHASE_TRANSACTION"].map(codeWords)).toEqual(["Transfer failed", "Hard bounce", "Successful refund", "POS purchase transaction"]);
    const out = plainOutput({ type: "object", properties: { payout_id: { type: "string" }, bank_name: { type: "string" }, reason: { type: "string", title: "Why" } } });
    expect(Object.values(out?.properties ?? {}).map((p) => p.title)).toEqual(["the payment's own number, for a step that looks it up", undefined, "Why"]);
  });
});
