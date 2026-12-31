import { beforeEach, describe, expect, it } from "vitest";
import { boardMove, boardPath, boardStages, columnPath, endedStages, isOpenOrder, keepView, keptView, nextStep, openOrder, ownPage, viewFor } from "./orderBoard";
import type { QueueRow, QueueTab } from "./orderQueue";

const tab = (stage: QueueTab["stage"], orders = 1): QueueTab => ({ stage, name: stage, orders, total_kobo: 0 });
const row = (o: Partial<QueueRow>): QueueRow => ({ id: "i1", reference: "P-1", kind: "order", linked: false, stage: "working", stage_name: "Preparing", who: "B•••", items: "", total_kobo: 0, payment: "paid", place_id: "p1", created_at: "", ...o });
const q = (s: string) => new URLSearchParams(s);

describe("the view an address opens", () => {
  it("is the one kept, on a wide window", () => {
    expect(viewFor(q(""), "board", true)).toBe("board");
    expect(viewFor(q("place=p2"), "list", true)).toBe("list");
    expect(viewFor(q(""), "board", false)).toBe("list");
  });
  it("is the list for a stage or what needs a rider, the board for an order open on it", () => {
    expect(viewFor(q("stage=ready"), "board", true)).toBe("list");
    expect(viewFor(q("needs=rider"), "board", true)).toBe("list");
    expect(viewFor(q("order=P-1"), "list", true)).toBe("board");
    expect(viewFor(q("order=P-1"), "list", false)).toBe("list");
  });
});

describe("the view kept", () => {
  const kept = new Map<string, string>();
  beforeEach(() => {
    kept.clear();
    Object.defineProperty(globalThis, "localStorage", { configurable: true, value: { getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v) } });
  });
  it("is the board until the list is chosen", () => {
    expect(keptView()).toBe("board");
    keepView("list");
    expect(keptView()).toBe("list");
    keepView("board");
    expect(keptView()).toBe("board");
  });
});

describe("the columns", () => {
  it("are the open stages used, with waiting for payment only while something waits", () => {
    const tabs = [tab("to_accept", 0), tab("awaiting", 0), tab("working"), tab("ready", 0), tab("done"), tab("cancelled")];
    expect(boardStages(tabs).map((t) => t.stage)).toEqual(["to_accept", "working", "ready"]);
    expect(boardStages([tab("awaiting", 2)])).toHaveLength(1);
    expect(endedStages(tabs).map((t) => t.stage)).toEqual(["done", "cancelled"]);
  });
  it("ask for one stage's oldest, narrowed as the list is", () => {
    expect(columnPath("ready", "p2", { payment: "paid" })).toBe("/v1/orders/queue?stage=ready&place=p2&payment=paid&limit=50");
  });
});

describe("the order open beside the board", () => {
  it("is in the address, by its reference or, a linked one, its id", () => {
    expect(boardPath("")).toBe("/orders");
    expect(boardPath("p2", row({}))).toBe("/orders?place=p2&order=P-1");
    expect(boardPath("", row({ linked: true }))).toBe("/orders?linked=i1");
    expect(openOrder(q("order=P-1"))).toEqual({ linked: false, at: "P-1" });
    expect(openOrder(q("linked=i1"))).toEqual({ linked: true, at: "i1" });
    expect(openOrder(q("place=p2"))).toBeNull();
  });
  it("is its own card's, and has a page of its own", () => {
    expect(isOpenOrder(row({}), { linked: false, at: "P-1" })).toBe(true);
    expect(isOpenOrder(row({ linked: true }), { linked: false, at: "P-1" })).toBe(false);
    expect(isOpenOrder(row({}), null)).toBe(false);
    expect(ownPage({ linked: false, at: "P-1" })).toBe("/storefront/orders/P-1");
    expect(ownPage({ linked: true, at: "i1" })).toBe("/trade-orders/i1");
  });
});

describe("an order's next step", () => {
  it("is one button, by the business's own name for the stage", () => {
    expect(nextStep(row({ stage: "to_accept", next: "working" }))).toEqual({ action: "accept", label: "Accept" });
    expect(nextStep(row({ next: "working2", next_name: "Sewing" }))).toEqual({ action: "working2", label: "Mark sewing" });
    expect(nextStep(row({ next: "deliver_self", next_name: "I'll deliver it" }))).toEqual({ action: "deliver_self", label: "I'll deliver it" });
    expect(nextStep(row({ stage: "ready", next: "done", fulfilment: "pickup" }))).toEqual({ action: "done", label: "Collected" });
    expect(nextStep(row({ stage: "on_the_way", linked: true }))).toEqual({ action: "done", label: "Delivered" });
  });
  it("is none while it waits for someone else", () => {
    expect(nextStep(row({ stage: "awaiting", next: "working" }))).toBeNull();
    expect(nextStep(row({ stage: "ready", rider: { name: "Musa", status: "accepted" } }))).toBeNull();
  });
});

describe("the arrow keys", () => {
  it("go up and down a column, and across to the nearest with orders", () => {
    const counts = [3, 0, 1];
    expect(boardMove(counts, { col: 0, row: 0 }, "ArrowDown")).toEqual({ col: 0, row: 1 });
    expect(boardMove(counts, { col: 0, row: 2 }, "ArrowDown")).toBeNull();
    expect(boardMove(counts, { col: 0, row: 0 }, "ArrowUp")).toBeNull();
    expect(boardMove(counts, { col: 0, row: 2 }, "ArrowRight")).toEqual({ col: 2, row: 0 });
    expect(boardMove(counts, { col: 2, row: 0 }, "ArrowLeft")).toEqual({ col: 0, row: 0 });
    expect(boardMove(counts, { col: 2, row: 0 }, "ArrowRight")).toBeNull();
    expect(boardMove(counts, { col: 0, row: 0 }, "x")).toBeNull();
  });
});
