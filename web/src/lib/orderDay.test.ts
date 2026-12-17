import { describe, expect, it } from "vitest";
import {
  barWords,
  closedHeader,
  dayFigure,
  dayTiles,
  doneLine,
  goneLine,
  liveCard,
  NOTICE_MODES,
  noticeMode,
  noticeTitle,
  openOrders,
  parseOrderDay,
  weekday,
  type OrdersTodayCounts,
} from "./orderDay";

const stages = [
  { stage: "to_accept", name: "To accept", orders: 3, total_kobo: 4_500_000 },
  { stage: "working", name: "Preparing", orders: 41, total_kobo: 0 },
  { stage: "ready", name: "Ready", orders: 12, total_kobo: 0 },
  { stage: "on_the_way", name: "On the way", orders: 15, total_kobo: 0 },
  { stage: "done", name: "Done", orders: 143, total_kobo: 0 },
  { stage: "cancelled", name: "Cancelled", orders: 4, total_kobo: 0 },
];
const today: OrdersTodayCounts = { day: "2026-12-17", stages, orders: 214, total_kobo: 128_400_000, need_you: 3, done: 143, cancelled: 4 };

describe("parseOrderDay", () => {
  it("reads a card, missing counts as 0", () => {
    expect(parseOrderDay(JSON.stringify({ day: "2026-12-17" }))).toEqual({
      day: "2026-12-17",
      gone: undefined,
      closed: undefined,
      stages: [],
      orders: 0,
      total_kobo: 0,
      need_you: 0,
      done: 0,
      cancelled: 0,
    });
    const c = parseOrderDay(JSON.stringify({ ...today, closed: true }));
    expect(c?.closed).toBe(true);
    expect(c?.stages[1]).toEqual(stages[1]);
    expect(parseOrderDay(JSON.stringify({ day: "2026-12-17", gone: true }))?.gone).toBe(true);
  });
  it("refuses what is not a card", () => {
    expect(parseOrderDay("not json")).toBeUndefined();
    expect(parseOrderDay("null")).toBeUndefined();
    expect(parseOrderDay(JSON.stringify({ day: "monday" }))).toBeUndefined();
    expect(parseOrderDay(JSON.stringify({ orders: 3 }))).toBeUndefined();
  });
});

describe("the pinned bar", () => {
  it("counts the open orders: all but done and cancelled", () => {
    expect(openOrders(today)).toBe(71);
    expect(openOrders({ stages: [{ stage: "done", name: "Done", orders: 9, total_kobo: 0 }] })).toBe(0);
  });
  it("says the day, and who it needs only when any", () => {
    expect(barWords(today)).toEqual({ lead: "214 orders today", needYou: "3 need you" });
    expect(barWords({ ...today, need_you: 0 })).toEqual({ lead: "214 orders today", needYou: undefined });
    expect(barWords({ ...today, orders: 1, need_you: 1 })?.lead).toBe("1 order today");
    expect(barWords({ ...today, orders: 1_204 })?.lead).toBe("1,204 orders today");
  });
  it("is hidden with nothing open", () => {
    expect(barWords({ ...today, stages: stages.filter((s) => s.stage === "done" || s.stage === "cancelled") })).toBeUndefined();
    expect(barWords({ ...today, stages: [] })).toBeUndefined();
  });
});

describe("the day card", () => {
  it("has its figure and done line", () => {
    expect(dayFigure(today)).toBe("214 orders · ₦1,284,000");
    expect(doneLine(today)).toBe("143 done · 4 cancelled");
    expect(doneLine({ done: 143, cancelled: 0 })).toBe("143 done");
  });
  it("tiles: Need you, then the middle stages, at most four", () => {
    expect(dayTiles(today)).toEqual([
      { key: "need_you", name: "Need you", count: 3, warn: true },
      { key: "working", name: "Preparing", count: 41 },
      { key: "ready", name: "Ready", count: 12 },
      { key: "on_the_way", name: "On the way", count: 15 },
    ]);
    expect(dayTiles({ ...today, need_you: 0 })[0]).toEqual({ key: "need_you", name: "Need you", count: 0, warn: false });
    const five = [...stages.slice(0, 2), { stage: "working2", name: "Packing", orders: 2, total_kobo: 0 }, ...stages.slice(2)];
    expect(dayTiles({ ...today, stages: five }).map((t) => t.name)).toEqual(["Need you", "Preparing", "Packing", "Ready"]);
    expect(dayTiles({ ...today, stages: [{ stage: "awaiting", name: "Waiting for payment", orders: 2, total_kobo: 0 }] }).map((t) => t.key)).toEqual(["need_you"]);
  });
  it("names a closed day and a gone one", () => {
    expect(weekday("2026-12-14")).toBe("Monday");
    expect(weekday("2026-12-17")).toBe("Thursday");
    expect(closedHeader("2026-12-14")).toBe("Monday's orders");
    expect(goneLine("2026-12-17")).toBe("Orders of 17 December");
    expect(goneLine("2026-01-05")).toBe("Orders of 5 January");
  });
  it("today's open card takes the bar's newer counts; others keep their own", () => {
    const card = parseOrderDay(JSON.stringify({ day: "2026-12-17", stages, orders: 200, total_kobo: 1, need_you: 9, done: 100, cancelled: 2 }));
    if (!card) throw new Error("not read");
    expect(liveCard(card, today)).toMatchObject({ day: "2026-12-17", orders: 214, need_you: 3, done: 143 });
    expect(liveCard(card, { ...today, day: "2026-12-18" }).orders).toBe(200);
    expect(liveCard({ ...card, closed: true }, today).orders).toBe(200);
    expect(liveCard({ ...card, gone: true }, today).orders).toBe(200);
    expect(liveCard(card, undefined)).toBe(card);
  });
});

describe("order notifications", () => {
  it("offers the three choices with their lines", () => {
    expect(NOTICE_MODES.map((m) => [m.title, m.sub])).toEqual([
      ["Every order", "One message for each order"],
      ["Summaries when busy", "One message per order; every 5 minutes when more than 5 come in 5 minutes"],
      ["Only what needs me", "Cancellations, failed payments, sold out, complaints"],
    ]);
    expect(noticeTitle("needs")).toBe("Only what needs me");
  });
  it("reads the server's mode, busy by default", () => {
    expect(noticeMode("every")).toBe("every");
    expect(noticeMode("needs")).toBe("needs");
    expect(noticeMode("busy")).toBe("busy");
    expect(noticeMode(undefined)).toBe("busy");
    expect(noticeMode("loud")).toBe("busy");
  });
});
