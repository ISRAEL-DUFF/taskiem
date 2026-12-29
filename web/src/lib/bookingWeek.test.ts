import { describe, expect, it } from "vitest";
import { mondayOf, viewFor, weekDays, weekFrom, weekHours, weekLink, weekPath, weekWords } from "./bookingWeek";
import type { Order } from "./orders";

const now = Date.parse("2026-12-29T10:00:00Z");
const b = (reference: string, starts_at: string, ends_at?: string) => ({ id: reference, reference, kind: "booking", status: "accepted", starts_at, ends_at }) as unknown as Order;

describe("the bookings week", () => {
  it("starts on Monday, whatever the day", () => {
    expect(mondayOf("2026-12-28")).toBe("2026-12-28");
    expect(mondayOf("2027-01-03")).toBe("2026-12-28");
    expect(weekFrom("2027-01-06", now)).toBe("2027-01-04");
    expect(weekFrom("soon", now)).toBe("2026-12-28");
    expect(weekFrom("2026-99-99", now)).toBe("2026-12-28");
    expect(weekPath("2026-12-28")).toBe("/v1/storefront/bookings?from=2026-12-28&to=2027-01-04");
    expect(weekWords("2026-12-28")).toBe("28 Dec to 3 Jan");
  });

  it("leaves this week out of its address", () => {
    expect(weekLink("2026-12-28", "", now)).toBe("/storefront/bookings");
    expect(weekLink("2026-12-28", "B-1", now)).toBe("/storefront/bookings?booking=B-1");
    expect(weekLink("2027-01-04", "", now)).toBe("/storefront/bookings?week=2027-01-04");
  });

  it("opens the list for its own links and on a narrow window", () => {
    expect(viewFor(new URLSearchParams("range=week"), "week", true)).toBe("list");
    expect(viewFor(new URLSearchParams("week=2027-01-04"), "list", true)).toBe("week");
    expect(viewFor(new URLSearchParams(""), "list", true)).toBe("list");
    expect(viewFor(new URLSearchParams("booking=B-1"), "week", false)).toBe("list");
  });

  it("puts bookings at the same time side by side, in Lagos time", () => {
    const days = weekDays(
      [
        b("A", "2026-12-29T09:00:00Z", "2026-12-29T10:00:00Z"),
        b("B", "2026-12-29T09:30:00Z", "2026-12-29T10:30:00Z"),
        b("C", "2026-12-29T10:00:00Z", "2026-12-29T11:00:00Z"),
        b("D", "2026-12-29T12:00:00Z", "2026-12-29T12:15:00Z"),
        b("E", "2026-12-28T23:30:00Z"),
        b("F", "2027-01-05T09:00:00Z"),
      ],
      "2026-12-28",
    );
    expect(days.map((d) => d.blocks.map((x) => x.booking.reference))).toEqual([[], ["E", "A", "B", "C", "D"], [], [], [], [], []]);
    const at = Object.fromEntries((days[1]?.blocks ?? []).map((x) => [x.booking.reference, [x.from, x.to, x.lane, x.lanes]]));
    expect(at).toEqual({ E: [30, 60, 0, 1], A: [600, 660, 0, 2], B: [630, 690, 1, 2], C: [660, 720, 0, 2], D: [780, 810, 0, 1] });
    expect(weekHours(days)).toEqual({ from: 0, to: 18 });
    expect(weekHours(weekDays([], "2026-12-28"))).toEqual({ from: 8, to: 18 });
  });

  it("ends a booking past midnight with its day", () => {
    const days = weekDays([b("N", "2026-12-28T21:30:00Z", "2026-12-28T23:30:00Z")], "2026-12-28");
    expect(days[0]?.blocks[0]).toMatchObject({ from: 1350, to: 1440 });
    expect(weekHours(days)).toEqual({ from: 8, to: 24 });
    // A short one at the very end of the day stays inside it.
    const late = weekDays([b("L", "2026-12-28T22:50:00Z", "2026-12-28T22:58:00Z")], "2026-12-28");
    expect(late[0]?.blocks[0]?.to).toBeLessThanOrEqual(1440);
  });
});
