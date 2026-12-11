import { describe, expect, it } from "vitest";
import { phoneLooksRight, receiptWhen } from "./receipt";

describe("a sale's receipt at the counter", () => {
  it("writes the sale's time in Lagos", () => {
    expect(receiptWhen("2026-12-10T09:05:00Z")).toBe("10 Dec 2026, 10:05");
    expect(receiptWhen("nonsense")).toBe("");
  });

  it("knows a phone number from something else", () => {
    expect(phoneLooksRight("0803 123 4567")).toBe(true);
    expect(phoneLooksRight("+234-803-123-4567")).toBe(true);
    expect(phoneLooksRight("12345")).toBe(false);
    expect(phoneLooksRight("ada@shop.test")).toBe(false);
  });
});
