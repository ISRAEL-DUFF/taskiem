import { describe, expect, it } from "vitest";
import { lostLine, daysLeftWords, heldDaysWords, lostWords, lowDaysProblem, lowDaysWords, paceWords, withPace, type ItemDays } from "./daysleft";

const item = (over: Partial<ItemDays>): ItemDays => ({ stock_item_id: "i", item: "Hair Growth Oil", count: 20, delivered: 8, ...over });

describe("how long stock lasts", () => {
  it("says the days left, and nothing without a pace", () => {
    expect(daysLeftWords(item({ days: 35 }))).toBe("35 days left");
    expect(daysLeftWords(item({ days: 1 }))).toBe("1 day left");
    expect(daysLeftWords(item({ days: 0, count: 1 }))).toBe("Under a day left");
    expect(daysLeftWords(item({ days: 0, count: 0 }))).toBe("None left");
    expect(daysLeftWords(item({ days: undefined }))).toBe("");
  });
  it("says what the days are of", () => {
    expect(paceWords(item({ unit: "bottle" }))).toBe("20 bottles now · 8 delivered in the last 14 days");
    expect(paceWords(item({ count: -2 }))).toBe("0 now · 8 delivered in the last 14 days");
    expect(paceWords(item({ count: 1, unit: "pack", delivered: 1190 }), 7)).toBe("1 pack now · 1,190 delivered in the last 7 days");
  });
  it("keeps the server's order, and counts those with no pace", () => {
    const { paced, none } = withPace([item({ item: "A", days: 2 }), item({ item: "B" }), item({ item: "C", days: 9 })]);
    expect(paced.map((x) => x.item)).toEqual(["A", "C"]);
    expect(none).toBe(1);
  });
  it("says and checks the number you are told under", () => {
    expect(lowDaysWords(5)).toBe("You are told when something has fewer than 5 days of stock left.");
    expect(lowDaysWords(1)).toBe("You are told when something has fewer than 1 day of stock left.");
    expect(lowDaysProblem("")).toBe("");
    expect(lowDaysProblem("5")).toBe("");
    expect(lowDaysProblem("60")).toBe("");
    expect(lowDaysProblem("0")).not.toBe("");
    expect(lowDaysProblem("61")).not.toBe("");
    expect(lowDaysProblem("2.5")).not.toBe("");
  });
  it("says a rider's days at their pace", () => {
    expect(heldDaysWords(item({ days: 7 }))).toBe("7 days left at their pace");
    expect(heldDaysWords(item({ days: 0 }))).toBe("Runs out today at their pace");
    expect(heldDaysWords(item({}))).toBe("");
    expect(heldDaysWords(undefined)).toBe("");
  });
  it("says what was lost against a rider, its value only when it may be seen", () => {
    expect(lostWords(undefined)).toBe("");
    expect(lostWords({ on_way: 0, at_counts: 0, units: 0 })).toBe("");
    expect(lostWords({ on_way: 1, at_counts: 2, units: 3, value_kobo: 450000 })).toBe("Stock lost in the last 30 days: 3 (₦4,500 at cost) · 1 on the way, 2 missing at counts");
    expect(lostWords({ on_way: 1, at_counts: 0, units: 1 })).toBe("Stock lost in the last 30 days: 1 · 1 on the way");
    expect(lostWords({ on_way: 0, at_counts: 3, units: 3, value_kobo: 100000, no_cost: 1 }, "in this period")).toBe(
      "Stock lost in this period: 3 (₦1,000 at cost, 1 with no cost price) · 3 missing at counts",
    );
    expect(lostWords({ on_way: 2, at_counts: 0, units: 2, value_kobo: 0, no_cost: 2 })).toBe("Stock lost in the last 30 days: 2 · 2 on the way");
  });
  it("says what was lost as a statement's line", () => {
    expect(lostLine(null)).toBeUndefined();
    expect(lostLine({ on_way: 0, at_counts: 1, units: 1, value_kobo: 450000 })).toEqual(["Stock lost", "1, ₦4,500 at cost"]);
    expect(lostLine({ on_way: 2, at_counts: 0, units: 2 })).toEqual(["Stock lost", "2"]);
  });
});
