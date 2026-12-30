import { describe, expect, it } from "vitest";
import { atClock, clockWords, duePast } from "./due";

describe("the time of a due day", () => {
  it("is said as people say it", () => {
    expect(["17:00", "00:05", "12:30", "", undefined].map(clockWords)).toEqual(["5:00 pm", "12:05 am", "12:30 pm", "", ""]);
    expect(atClock("17:00")).toBe(", 5:00 pm");
    expect(atClock(null)).toBe("");
  });
  it("is past from its time, or from the end of its day, in Lagos", () => {
    const at = (utc: string) => new Date(`2026-12-24T${utc}:00Z`);
    expect(duePast("2026-12-24", "17:00", at("15:59"))).toBe(false);
    expect(duePast("2026-12-24", "17:00", at("16:00"))).toBe(true);
    expect(duePast("2026-12-24", undefined, at("22:59"))).toBe(false);
    expect(duePast("2026-12-24", undefined, at("23:00"))).toBe(true);
    expect(duePast("", "17:00", at("16:00"))).toBe(false);
  });
});
