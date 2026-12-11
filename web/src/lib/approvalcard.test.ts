import { describe, expect, it } from "vitest";
import { expiresWords, onChannel, orderLineWords } from "./approvalcard";

describe("the approval card's words", () => {
  // 20:59 in Lagos on Friday 11 December 2026.
  const now = new Date("2026-12-11T19:59:00Z");
  it("says when it expires in Lagos time, its day in words", () => {
    expect(expiresWords("2026-12-11T21:30:00Z", now)).toBe("today 22:30");
    expect(expiresWords("2026-12-12T18:59:00Z", now)).toBe("tomorrow 19:59");
    // 23:30 UTC is already the next day in Lagos.
    expect(expiresWords("2026-12-11T23:30:00Z", now)).toBe("tomorrow 00:30");
    expect(expiresWords("2026-12-15T09:00:00Z", now)).toBe("Tuesday 10:00");
    expect(expiresWords("2026-12-20T09:00:00Z", now)).toBe("20 Dec 10:00");
  });
  it("lists an order's lines and says where it came from", () => {
    expect(orderLineWords({ name: "Phone case", quantity: 1 })).toBe("1 × Phone case");
    expect(orderLineWords({ name: "Hall", quantity: 2, unit: "day" })).toBe("Hall, 2 days");
    expect(onChannel("telegram")).toBe(" on Telegram");
    expect(onChannel("web")).toBe("");
  });
});
