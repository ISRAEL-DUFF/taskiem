import { describe, expect, it } from "vitest";
import {
  barWords,
  cardState,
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
  readGate,
  todayOf,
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
  it("says 1 needs you, and the orders waiting for a rider", () => {
    expect(barWords({ ...today, need_you: 1 })?.needYou).toBe("1 needs you");
    expect(barWords({ ...today, need_you: 1_204 })?.needYou).toBe("1,204 need you");
    expect(barWords({ ...today, need_rider: 2 })).toEqual({ lead: "214 orders today", needYou: "3 need you", needRider: "2 need a rider" });
    expect(barWords({ ...today, need_rider: 1 })?.needRider).toBe("1 needs a rider");
    expect(barWords({ ...today, need_rider: 0 })?.needRider).toBeUndefined();
  });
  it("shows while an order waits for a rider, though nothing else is open", () => {
    const closedStages = stages.filter((s) => s.stage === "done" || s.stage === "cancelled");
    expect(barWords({ ...today, need_you: 0, stages: closedStages, need_rider: 1 })).toEqual({ lead: "214 orders today", needYou: undefined, needRider: "1 needs a rider" });
    expect(barWords({ ...today, need_you: 0, stages: closedStages, need_rider: 0 })).toBeUndefined();
  });
  it("reads the server's day, need_rider and to_make", () => {
    expect(todayOf({ day: "2026-12-17", need_rider: 2, to_make: true })).toMatchObject({ day: "2026-12-17", need_rider: 2, to_make: true, orders: 0 });
    expect(todayOf({ day: "2026-12-17" })).toMatchObject({ need_rider: 0, to_make: false, closed: undefined });
    expect(todayOf({ day: "2026-12-17", closed: true, day_end: "22:00" })).toMatchObject({ closed: true, day_end: "22:00" });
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
  it("a card of a day that is over but not closed is no longer live", () => {
    const card = { day: "2026-12-16" };
    expect(cardState(card, { day: "2026-12-17" })).toBe("past");
    expect(cardState(card, { day: "2026-12-16" })).toBe("open");
    expect(cardState(card, undefined)).toBe("open");
    expect(cardState({ ...card, closed: true }, { day: "2026-12-17" })).toBe("closed");
    expect(cardState({ ...card, gone: true, closed: true }, { day: "2026-12-17" })).toBe("gone");
  });
});

/** A clock run by hand, and reads that end when told. */
function fakeGate(gap = 2_000) {
  let t = 0;
  const timers: { at: number; fn: () => void; id: number }[] = [];
  let ids = 0;
  const ends: (() => void)[] = [];
  let reads = 0;
  const g = readGate(
    () => {
      reads++;
      return new Promise<void>((done) => ends.push(done));
    },
    gap,
    {
      now: () => t,
      later: (fn, ms) => {
        const id = ++ids;
        timers.push({ at: t + ms, fn, id });
        return id;
      },
      cancel: (id) => {
        const i = timers.findIndex((x) => x.id === id);
        if (i >= 0) timers.splice(i, 1);
      },
    },
  );
  const flush = () => new Promise((r) => setTimeout(r, 0));
  return {
    g,
    reads: () => reads,
    /** Ends the oldest read on its way. */
    end: async () => {
      ends.shift()?.();
      await flush();
    },
    tick: (ms: number) => {
      t += ms;
      for (const x of timers.filter((x) => x.at <= t)) {
        timers.splice(timers.indexOf(x), 1);
        x.fn();
      }
    },
    pending: () => timers.length,
  };
}

describe("the bar's reads", () => {
  it("keeps a read asked for while one is on its way, and does it after", async () => {
    const f = fakeGate();
    f.g.now();
    expect(f.reads()).toBe(1);
    f.g.soon();
    f.g.soon();
    expect(f.reads()).toBe(1);
    f.tick(2_500);
    await f.end();
    // One more, not two.
    expect(f.reads()).toBe(2);
    await f.end();
    expect(f.reads()).toBe(2);
  });
  it("reads at most once in 2 seconds for what the chat brings", async () => {
    const f = fakeGate();
    f.g.now();
    await f.end();
    f.tick(500);
    f.g.soon();
    f.g.soon();
    f.g.soon();
    expect(f.reads()).toBe(1);
    f.tick(1_000);
    expect(f.reads()).toBe(1);
    f.tick(500);
    expect(f.reads()).toBe(2);
    await f.end();
    f.tick(5_000);
    f.g.soon();
    // Long after the last: at once.
    expect(f.reads()).toBe(3);
  });
  it("reads at once on opening and coming back, taking a waiting read's place", async () => {
    const f = fakeGate();
    f.g.now();
    await f.end();
    f.g.soon();
    expect(f.pending()).toBe(1);
    f.g.now();
    expect(f.reads()).toBe(2);
    expect(f.pending()).toBe(0);
  });
  it("reads nothing after stop, even what was kept", async () => {
    const f = fakeGate();
    f.g.now();
    f.g.soon();
    f.g.stop();
    await f.end();
    f.tick(10_000);
    f.g.now();
    f.g.soon();
    expect(f.reads()).toBe(1);
    const h = fakeGate();
    h.g.now();
    await h.end();
    h.g.soon();
    h.g.stop();
    h.tick(10_000);
    expect(h.reads()).toBe(1);
  });
});

describe("order notifications", () => {
  it("offers the three choices with their lines", () => {
    expect(NOTICE_MODES.map((m) => [m.title, m.sub])).toEqual([
      ["Every order", "One message for each order"],
      ["Summaries when busy", "One message per order; every 5 minutes when more than 5 come in 5 minutes"],
      ["Only what needs me", "No message for new orders. Money to send back and low stock still come"],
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
