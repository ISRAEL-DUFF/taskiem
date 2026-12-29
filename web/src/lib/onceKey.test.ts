import { describe, expect, it } from "vitest";
import { onceKey } from "./onceKey";

describe("onceKey", () => {
  const body = [{ item: "Rice, long grain “50kg”", quantity: 2, cost_kobo: 4_500_000 }];
  it("is one the server takes, whatever the body holds", () => {
    expect(onceKey("prices-0193-ab", body)).toMatch(/^[A-Za-z0-9_-]{1,255}$/);
    expect(onceKey("k", undefined)).toMatch(/^[A-Za-z0-9_-]{1,255}$/);
  });
  it("is the same for the same body, another for a changed one", () => {
    expect(onceKey("k", body)).toBe(onceKey("k", structuredClone(body)));
    expect(onceKey("k", body)).not.toBe(onceKey("k", [{ ...body[0], quantity: 3 }]));
  });
});
