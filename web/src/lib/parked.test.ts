import { expect, it } from "vitest";
import { missingReads } from "./parked";

it("says which later steps need what is left out", () => {
  const f = (name: string, title: string, steps: string[]) => ({ name, title, steps });
  const reads = [f("payout_id", "Payout id", ["Wait for it"]), f("status", "Status", ["Paid?", "Tell Ada", "Record it"]), f("fee", "Fee", [])];
  expect(missingReads(reads, { payout_id: "TRF_1" })).toEqual([
    "Status is empty. “Paid?”, “Tell Ada” and “Record it” use it, and can go wrong without it.",
    "Fee is empty. What this workflow gives back uses it.",
  ]);
  expect(missingReads(reads, { payout_id: "TRF_1", status: "settled", fee: 0 })).toEqual([]);
});
