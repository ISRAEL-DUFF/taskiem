import { describe, expect, it } from "vitest";
import { bestHour, bucketLong, bucketShort, dayChart, hourTotals, hourWords, lagosHourExact, lagosWeekday, openBucket, usualDay, versusUsual, type MoneyBucket } from "./moneyChart";

// 25 October 2026, Lagos midnight (UTC+1).
const day = Date.UTC(2026, 9, 24, 23);
const hours = (inKobo: Record<number, number>): MoneyBucket[] =>
  Array.from({ length: 24 }, (_, h) => ({ from: new Date(day + h * 3600_000).toISOString(), in_settled_kobo: inKobo[h] ?? 0, out_settled_kobo: 0, payments: inKobo[h] ? 1 : 0 }));

describe("bars", () => {
  const week = Array.from({ length: 7 }, (_, i) => ({ from: new Date(day - (6 - i) * 86400_000).toISOString() }));
  const mon = { from: new Date(day - 6 * 86400_000).toISOString() };
  const sun = { from: new Date(day).toISOString() };
  it("labels days and hours in Lagos", () => {
    expect(bucketShort(sun, "day")).toBe("Sun");
    expect(bucketShort(mon, "day")).toBe("Mon");
    expect(bucketShort({ from: new Date(day + 9 * 3600_000).toISOString() }, "hour")).toBe("9");
    expect(bucketLong(sun, "day", new Date(day + 3600_000))).toBe("Today");
    expect(bucketLong(mon, "day", new Date(day + 3600_000))).toBe("Monday 19 October");
    expect(bucketLong({ from: new Date(day + 14 * 3600_000).toISOString() }, "hour")).toBe("2 pm to 3 pm");
    expect(hourWords(0)).toBe("midnight");
    expect(hourWords(12)).toBe("noon");
  });

  it("opens on the last day that has begun", () => {
    expect(openBucket(week, new Date(day + 3600_000))).toBe(6);
    expect(openBucket(week, new Date(day - 3 * 86400_000 + 60_000))).toBe(3);
    expect(openBucket([], new Date())).toBe(-1);
  });
});

describe("today against a usual day", () => {
  it("adds a day up from midnight to midnight", () => {
    const t = hourTotals(hours({ 8: 100, 13: 50 }));
    expect(t).toHaveLength(25);
    expect([t[8], t[9], t[14], t[24]]).toEqual([0, 100, 150, 150]);
  });

  it("averages only the days that took money", () => {
    expect(usualDay([hourTotals(hours({ 8: 100 })), hourTotals(hours({ 8: 300 })), hourTotals(hours({})), []])?.[24]).toBe(200);
    expect(usualDay([hourTotals(hours({}))])).toBeNull();
    expect(usualDay([])).toBeNull();
  });

  it("says ahead, behind or about the same, by this time of the day", () => {
    const usual = usualDay([hourTotals(hours({ 10: 2_000_000 }))]);
    // Halfway through the hour, half of it.
    expect(versusUsual(1_500_000, usual, 10.5)).toEqual({ kobo: 500_000, way: "up" });
    expect(versusUsual(1_500_000, usual, 12)).toEqual({ kobo: -500_000, way: "down" });
    expect(versusUsual(1_990_100, usual, 12)?.way).toBe("same");
    expect(versusUsual(0, usual, 8)).toBeNull();
    expect(versusUsual(100, null, 8)).toBeNull();
  });

  it("knows the day, the minutes and the best hour in Lagos", () => {
    const now = new Date(day + 23.5 * 3600_000);
    expect(lagosWeekday(now)).toBe("Sunday");
    expect(lagosHourExact(now)).toBe(23.5);
    expect(bestHour(hours({ 8: 100, 13: 500 }))).toEqual({ hour: 13, kobo: 500 });
    expect(bestHour(hours({}))).toBeNull();
  });
});

describe("the day's chart", () => {
  it("runs from 6 am to 10 pm, today stopping at now", () => {
    const c = dayChart(hourTotals(hours({ 8: 100 })), null, 14, 600, 160);
    expect(c.hours.map((x) => x.words)).toEqual(["6 am", "11 am", "5 pm", "10 pm"]);
    expect(c.now).toEqual({ x: 50, y: expect.any(Number) as number });
    expect(c.usual).toBeNull();
    expect(c.line.startsWith("M0 157")).toBe(true);
  });

  it("holds the hours outside those, and a day with no money", () => {
    expect(dayChart(hourTotals(hours({ 3: 5 })), null, 9, 600, 160).hours[0]?.words).toBe("3 am");
    expect(dayChart(hourTotals(hours({})), null, 23.5, 600, 160).now.x).toBeCloseTo(97.2, 1);
    expect(dayChart(hourTotals(hours({})), null, 0.2, 600, 160).line).not.toContain("NaN");
    expect(dayChart(hourTotals(hours({ 9: 5 })), hourTotals(hours({ 9: 50 })), 12, 600, 160).usual).toContain("C");
  });
});
