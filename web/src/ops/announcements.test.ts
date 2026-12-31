import { expect, test } from "vitest";
import { audienceWords, dayOf, lagosDay, reachWords, standing } from "./announcements";

test("an announcement is later, now, over or taken down", () => {
  const a = { from: "2026-12-30T09:00:00Z", until: "2027-01-05T23:00:00Z", stopped_at: null };
  expect(standing(a, Date.parse("2026-12-30T08:59:00Z"))).toBe("later");
  expect(standing(a, Date.parse("2026-12-30T09:00:00Z"))).toBe("now");
  expect(standing(a, Date.parse("2027-01-05T23:00:00Z"))).toBe("over");
  expect(standing({ ...a, stopped_at: "2026-12-31T00:00:00Z" }, Date.parse("2026-12-31T01:00:00Z"))).toBe("stopped");
});

test("days are Lagos's, and the last one is the day it ends", () => {
  expect(lagosDay(0, Date.parse("2026-12-30T23:30:00Z"))).toBe("2026-12-31");
  expect(dayOf("2027-01-05T23:00:00Z", true)).toBe("5 January 2027");
  expect(dayOf("2027-01-05")).toBe("5 January 2027");
});

test("how many it reached never rounds up to everyone", () => {
  expect(reachWords({ reached: 999, businesses: 1000 })).toBe("Reached 999 of 1,000 businesses (99%).");
  expect(reachWords({ reached: 1, businesses: 1 })).toBe("Reached 1 of 1 business (100%).");
  expect(reachWords({ reached: 0, businesses: 0 })).toBe("There are no businesses to reach.");
  expect(audienceWords("owners")).toBe("Owners and admins of businesses");
});
