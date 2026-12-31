import { expect, it } from "vitest";
import type { MoneyHealth } from "./client";
import { healthLines, lateWords, numberWords, sweepWords } from "./wallet";

const h = (over: Partial<MoneyHealth["wallets"]> = {}, rest: Partial<MoneyHealth> = {}): MoneyHealth => ({
  iswallet: { stopped: false, idle_seconds: 60, failing: false },
  reading_back: { stopped: false, idle_seconds: 60, failing: false },
  wallets: { wallets: 5, last_in_at: null, in_day: 20, in_day_before: 18, read_back: 0, not_read: 0, ...over },
  late: {},
  ...rest,
});
const bad = (x: MoneyHealth) => healthLines(x, (s) => s).filter((l) => !l.ok).map((l) => l.what);

it("says when money is not being recorded", () => {
  expect(bad(h())).toEqual([]);
  expect(bad(h({ in_day: 0 }))).toEqual(["Money recorded"]);
  expect(bad(h({ in_day: 0, in_day_before: 2 }))).toEqual([]);
  expect(bad(h({ read_back: 10 }))).toEqual(["iswallet’s notices"]);
  expect(bad(h({ not_read: 1 }))).toEqual(["Reading back"]);
  expect(bad(h({}, { iswallet: { stopped: false, idle_seconds: 400, failing: true } }))).toEqual(["iswallet"]);
  expect(healthLines(h({}, { iswallet: null, reading_back: null }), (s) => s).map((l) => l.what)).toEqual(["Money recorded"]);
});

it("counts late payments by kind, and says why there is no number", () => {
  expect(lateWords({ withdrawal: 1, purchase: 2 })).toEqual(["1 withdrawal", "2 orders, invoices and purchases"]);
  expect(numberWords("KYC_REQUIRED")).toMatch(/BVN/);
  expect(numberWords("PROVIDER_REJECTED")).toBe("iswallet refused: provider rejected.");
  expect(sweepWords({ sweep: "weekly", sweep_day: "friday", sweep_time: "17:00" })).toBe("Every Friday at 17:00");
});
