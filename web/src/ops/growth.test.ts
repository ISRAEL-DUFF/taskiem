import { expect, test } from "vitest";
import { didNot, monthName, paidWords, usedWords, useWords } from "./growth";

test("how many trials pay is of those that are over", () => {
  const m = { month: "2026-11", started: 40, paid: 12, on_trial: 5, free: 3 };
  expect(paidWords(m)).toBe("34% of 35 whose trial is over");
  expect(didNot(m)).toBe(20);
  expect(paidWords({ ...m, paid: 0, free: 0, started: 5 })).toBe("None is over yet");
  expect(monthName(m.month)).toBe("November 2026");
});

test("a part's use is a share of those with it on, and says when before is not known", () => {
  expect(useWords({ area: "stock", on: 200, used: 50, on_then: 100, used_then: 40 })).toEqual({ share: 25, text: "25% of 200 with it on", change: "Up 25% from 40" });
  expect(useWords({ area: "stock", on: 0, used: 0, on_then: null, used_then: null })).toEqual({ share: 0, text: "Nobody has it on", change: "Not counted 30 days before" });
  expect(usedWords(["storefront", "orders"])).toBe("Online shop, Orders");
  expect(usedWords([])).toBe("Workflows or its wallet only");
});
