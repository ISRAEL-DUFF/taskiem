import { describe, expect, it } from "vitest";
import { areaUnder, curve, niceTop, pieces } from "./trend";

describe("Home's charts", () => {
  it("leaves a gap for days that were not counted", () => {
    expect(pieces([null, [0, 1], [1, 2], null, [3, 4]])).toEqual([[[0, 1], [1, 2]], [[3, 4]]]);
    expect(pieces([null, null])).toEqual([]);
  });
  it("passes through every figure, and never beyond the days beside it", () => {
    const d = curve([[0, 10], [10, 0], [20, 10], [30, 10]]);
    const ys = (d.match(/-?[\d.]+/g) ?? []).map(Number).filter((_, i) => i % 2 === 1);
    expect(d.startsWith("M0 10C")).toBe(true);
    expect(d).toContain(" 10 0C");
    expect(d.endsWith("30 10")).toBe(true);
    expect(Math.min(...ys)).toBeGreaterThanOrEqual(0);
    expect(Math.max(...ys)).toBeLessThanOrEqual(10);
  });
  it("draws one day as a dash, with nothing under it", () => {
    expect(curve([[50, 5]])).toBe("M46 5H54");
    expect(areaUnder([[50, 5]], 30)).toBe("");
    expect(curve([])).toBe("");
  });
  it("tops out at a round figure", () => {
    expect([1, 9, 101, 370, 1000, 0].map(niceTop)).toEqual([1, 10, 150, 400, 1000, 1]);
  });
});
