import { describe, expect, it } from "vitest";
import { keptWords, lineProblem, listedAt, onShop, priceWords, type PriceItem } from "./pricelists";

const rice: PriceItem = {
  item_id: "r",
  name: "Rice",
  unit: "bag",
  price_kobo: 4500000,
  min_quantity: 5,
  available: true,
};

describe("price lists", () => {
  it("reads a price as a buyer does", () => {
    expect(priceWords(rice)).toBe("₦45,000 a bag · at least 5");
    expect(
      priceWords({
        ...rice,
        unit: undefined,
        min_quantity: 1,
        available: false,
      }),
    ).toBe("₦45,000 · not available now");
  });
  it("says what a line is short of", () => {
    expect(lineProblem(rice, "")).toBe("");
    expect(lineProblem(rice, "10")).toBe("");
    expect(lineProblem(rice, "2")).toBe("at least 5");
    expect(lineProblem(rice, "2.5")).toBe("a whole number");
    expect(lineProblem({ ...rice, available: false }, "10")).toBe(
      "not available now",
    );
  });
});

describe("a buyer's own price", () => {
  it("shows the list's beside it, and until when it lasts", () => {
    expect(listedAt(rice)).toBe(" (list: ₦45,000)");
    expect(listedAt({ ...rice, price_kobo: 4000000, overridden: true, list_price_kobo: 4500000 })).toBe(" (list: ₦45,000)");
    expect(listedAt({ ...rice, overridden: true })).toBe("");
    expect(keptWords(rice)).toBe("");
    expect(keptWords({ ...rice, overridden: true, kept_until: "2026-11-20T09:00:00Z" })).toMatch(/^Until Fri,? 20 Nov, then the list’s\./);
  });
  it("is offered while it shows on the shop, or has no shop price", () => {
    expect(onShop({ available: true, price_kobo: 1 })).toBe(true);
    expect(onShop({ available: false, price_kobo: 1 })).toBe(false);
    expect(onShop({ available: false })).toBe(true);
  });
});
