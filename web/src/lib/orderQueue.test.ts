import { describe, expect, it } from "vitest";
import {
  batchKey,
  batchNotice,
  keepSelection,
  keyTargets,
  landingStage,
  moveCursor,
  nextMoves,
  openPath,
  queueKey,
  queuePath,
  rowTags,
  selectionWords,
  stageActions,
  toggleFilter,
  waitingWords,
  wholeNaira,
  type QueueRow,
  type QueueTab,
} from "./orderQueue";

const tab = (stage: QueueTab["stage"], name: string, orders: number): QueueTab => ({ stage, name, orders, total_kobo: orders * 100_000 });
const TABS = [tab("to_accept", "To accept", 12), tab("working", "Preparing", 38), tab("ready", "Ready", 9), tab("on_the_way", "On the way", 21), tab("done", "Done", 143), tab("cancelled", "Cancelled", 4)];

const row = (reference: string, over: Partial<QueueRow> = {}): QueueRow => ({
  id: `id-${reference}`,
  reference,
  kind: "order",
  linked: false,
  stage: "to_accept",
  stage_name: "To accept",
  who: "B•••",
  items: "2 × Jollof rice",
  total_kobo: 1_500_000,
  payment: "paid",
  place_id: "p1",
  created_at: "2026-12-16T09:00:00Z",
  ...over,
});

describe("where the page lands", () => {
  it("is To accept while it has orders", () => {
    expect(landingStage(TABS)).toBe("to_accept");
  });
  it("is the first open stage with orders when none are to accept", () => {
    expect(landingStage([tab("to_accept", "To accept", 0), tab("working", "Preparing", 0), tab("ready", "Ready", 3), tab("done", "Done", 9)])).toBe("ready");
  });
  it("stays on To accept when only done and cancelled have any", () => {
    expect(landingStage([tab("to_accept", "To accept", 0), tab("done", "Done", 9), tab("cancelled", "Cancelled", 1)])).toBe("to_accept");
    expect(landingStage([])).toBe("to_accept");
  });
});

describe("waiting, in words", () => {
  const at = "2026-12-16T09:00:00Z";
  const now = (mins: number) => new Date(at).getTime() + mins * 60_000;
  it("counts minutes, then hours, then days", () => {
    expect(waitingWords(at, now(0))).toBe("just now");
    expect(waitingWords(at, now(3))).toBe("3 min");
    expect(waitingWords(at, now(59))).toBe("59 min");
    expect(waitingWords(at, now(60))).toBe("1 h");
    expect(waitingWords(at, now(65))).toBe("1 h 5 min");
    expect(waitingWords(at, now(60 * 24))).toBe("1 day");
    expect(waitingWords(at, now(60 * 50))).toBe("2 days");
  });
  it("says just now for a clock a little behind", () => {
    expect(waitingWords(at, now(-2))).toBe("just now");
  });
});

describe("the notice after a batch", () => {
  it("says how many moved", () => {
    expect(batchNotice({ action: "accept", moved: ["A", "B", "C"], not_moved: [] })).toBe("Accepted 3");
  });
  it("says how many did not, and why, once for the same reason", () => {
    expect(batchNotice({ action: "accept", moved: ["A", "B"], not_moved: [{ reference: "C", why: "Cas is on it." }] })).toBe("Accepted 2. 1 not: Cas is on it.");
    expect(
      batchNotice({
        action: "ready",
        moved: ["A"],
        not_moved: [
          { reference: "B", why: "Cas is on it." },
          { reference: "C", why: "Cas is on it." },
          { reference: "D", why: "It is already ready." },
        ],
      }, "Ready"),
    ).toBe("Moved 1 to ready. 3 not: Cas is on it. It is already ready.");
  });
  it("when none moved", () => {
    expect(batchNotice({ action: "decline", moved: [], not_moved: [{ reference: "A", why: "It is already accepted." }] })).toBe("None moved. 1 not: It is already accepted.");
  });
  it("in each action's words", () => {
    const one = (action: string) => batchNotice({ action, moved: ["A"], not_moved: [] });
    expect(one("decline")).toBe("Declined 1");
    expect(one("take")).toBe("You're on 1");
    expect(one("let_go")).toBe("Let go of 1");
    expect(one("done")).toBe("Delivered 1");
  });
});

describe("keys", () => {
  const body = { tagName: "BODY" };
  it("maps the queue's keys", () => {
    expect(queueKey({ key: "ArrowDown", target: body })).toBe("down");
    expect(queueKey({ key: "ArrowUp", target: body })).toBe("up");
    expect(queueKey({ key: "x", target: body })).toBe("select");
    expect(queueKey({ key: "X", target: body })).toBe("select");
    expect(queueKey({ key: "a", target: body })).toBe("accept");
    expect(queueKey({ key: "d", target: body })).toBe("decline");
    expect(queueKey({ key: "r", target: body })).toBe("ready");
    expect(queueKey({ key: "t", target: body })).toBe("take");
    expect(queueKey({ key: "Enter", target: body })).toBe("open");
    expect(queueKey({ key: "q", target: body })).toBeNull();
  });
  it("never while typing, nor with Ctrl, Alt or Cmd", () => {
    expect(queueKey({ key: "a", target: { tagName: "INPUT", type: "text" } })).toBeNull();
    expect(queueKey({ key: "a", target: { tagName: "TEXTAREA" } })).toBeNull();
    expect(queueKey({ key: "a", target: { tagName: "DIV", isContentEditable: true } })).toBeNull();
    expect(queueKey({ key: "a", ctrlKey: true, target: body })).toBeNull();
    expect(queueKey({ key: "a", metaKey: true, target: body })).toBeNull();
    // A tick box is not typing.
    expect(queueKey({ key: "x", target: { tagName: "INPUT", type: "checkbox" } })).toBe("select");
  });
  it("leaves Enter to a focused link or button", () => {
    expect(queueKey({ key: "Enter", target: { tagName: "A" } })).toBeNull();
    expect(queueKey({ key: "Enter", target: { tagName: "BUTTON" } })).toBeNull();
  });
  it("acts on the ticked orders, else the cursor's", () => {
    const rows = [row("A"), row("B"), row("C")];
    expect(keyTargets(rows, new Set(), 1).map((r) => r.reference)).toEqual(["B"]);
    expect(keyTargets(rows, new Set(["C", "A"]), 1).map((r) => r.reference)).toEqual(["A", "C"]);
    expect(keyTargets([], new Set(), 0)).toEqual([]);
  });
  it("moves the cursor within the list", () => {
    expect(moveCursor(0, -1, 3)).toBe(0);
    expect(moveCursor(1, 1, 3)).toBe(2);
    expect(moveCursor(2, 1, 3)).toBe(2);
    expect(moveCursor(5, 1, 0)).toBe(0);
  });
});

describe("the selection bar", () => {
  it("counts and adds up", () => {
    expect(selectionWords([row("A"), row("B"), row("C")])).toBe("3 selected · ₦45,000");
  });
  it("offers each stage's actions", () => {
    const sel = [row("A"), row("B"), row("C")];
    expect(stageActions("to_accept", sel, TABS).map((a) => a.label)).toEqual(["Decline", "Accept 3"]);
    const working = sel.map((r) => ({ ...r, stage: "working" as const, next: "ready", next_name: "Ready" }));
    expect(stageActions("working", working, TABS).map((a) => [a.action, a.label])).toEqual([
      ["take", "Take 3"],
      ["ready", "Mark ready"],
    ]);
    const ready = [row("A", { stage: "ready", fulfilment: "delivery", next: "on_the_way" }), row("B", { stage: "ready", fulfilment: "pickup", next: "done" })];
    expect(stageActions("ready", ready, TABS).map((a) => [a.label, a.references])).toEqual([
      ["On the way", ["A"]],
      ["Delivered", ["B"]],
    ]);
    // Straight from working, at a business without a Ready stage.
    expect(stageActions("working", [row("C", { stage: "working", fulfilment: "delivery", next: "deliver_self", next_name: "I'll deliver it" })], TABS).map((a) => [a.label, a.kind])).toEqual([
      ["Take 1", undefined],
      ["I'll deliver 1", "primary"],
    ]);
    // To collect, and the customer not told: told first, not Delivered.
    const untold = row("E", { stage: "ready", fulfilment: "pickup", next: "tell_ready", next_name: "Ready to collect" });
    expect(stageActions("ready", [untold], TABS)).toEqual([{ action: "tell_ready", label: "Tell them it's ready", references: ["E"], kind: "primary" }]);
    expect(stageActions("working", [{ ...untold, stage: "working" }, row("F", { stage: "working", next: "tell_ready" })], TABS).map((a) => [a.action, a.label, a.kind])).toEqual([
      ["take", "Take 2", undefined],
      ["tell_ready", "Tell 2 it's ready", "primary"],
    ]);
    expect(batchNotice({ action: "tell_ready", moved: ["E"], not_moved: [] })).toBe("The customer is told it's ready");
    // One to take out: never Delivered before somebody has it.
    expect(stageActions("ready", [row("C", { stage: "ready", fulfilment: "delivery", next: "deliver_self" })], TABS)).toEqual([
      { action: "deliver_self", label: "I'll deliver 1", references: ["C"], kind: "primary" },
    ]);
    // A rider has it: nothing to press.
    expect(stageActions("ready", [row("D", { stage: "ready", fulfilment: "delivery", rider: { name: "Musa Bello", status: "accepted" } })], TABS)).toEqual([]);
    expect(stageActions("ready", ready.slice(1), TABS).map((a) => a.label)).toEqual(["Delivered"]);
    expect(stageActions("on_the_way", sel.map((r) => ({ ...r, stage: "on_the_way" as const, next: "done" })), TABS).map((a) => a.label)).toEqual(["Delivered"]);
    expect(stageActions("done", sel, TABS)).toEqual([]);
  });
  it("R moves each to its own next stage", () => {
    const rows = [row("A", { stage: "ready", next: "on_the_way", next_name: "On the way" }), row("B", { stage: "ready", next: "done", next_name: "Done" }), row("C", { stage: "to_accept", next: "working" })];
    expect(nextMoves(rows)).toEqual([
      { action: "on_the_way", references: ["A"], name: "On the way" },
      { action: "done", references: ["B"], name: "Done" },
    ]);
  });
  it("keeps ticks of orders still listed", () => {
    const s = new Set(["A", "B"]);
    expect(keepSelection(s, [row("A"), row("B"), row("C")])).toBe(s);
    expect([...keepSelection(s, [row("B")])]).toEqual(["B"]);
  });
});

describe("rows", () => {
  it("tags who is on it, accepted by itself and a note", () => {
    expect(rowTags(row("A", { taken: { user_id: "u", name: "Tunde Bello", mine: false, since: "" } })).map((t) => t.label)).toEqual(["Tunde is on it"]);
    expect(rowTags(row("A", { taken: { user_id: "u", name: "Me", mine: true, since: "" }, note: true })).map((t) => t.label)).toEqual(["I'm on it", "Note"]);
    expect(rowTags(row("A", { rider: { name: "Musa Bello", status: "offered" } })).map((t) => t.label)).toEqual(["Asked Musa"]);
    expect(rowTags(row("A", { self: true })).map((t) => t.label)).toEqual(["You're delivering it"]);
    expect(rowTags(row("A", { accepted_by_itself: true })).map((t) => t.label)).toEqual(["Accepted by itself"]);
  });
  it("opens a customer's order by reference, a linked one by id", () => {
    expect(openPath(row("OR-1"))).toBe("/storefront/orders/OR-1");
    expect(openPath(row("P-7", { linked: true, id: "abc" }))).toBe("/trade-orders/abc");
  });
  it("shows whole naira", () => {
    expect(wholeNaira(1_500_050)).toBe("₦15,001");
    expect(wholeNaira(1_500_000)).toBe("₦15,000");
  });
});

describe("asking the server", () => {
  it("builds the queue's address", () => {
    expect(queuePath({})).toBe("/v1/orders/queue");
    expect(queuePath({ stage: "ready", place: "p1", kind: "linked", payment: "paid", cursor: "c", limit: 50 })).toBe(
      "/v1/orders/queue?stage=ready&place=p1&kind=linked&payment=paid&cursor=c&limit=50",
    );
  });
  it("toggles a chip, one of each kind at a time", () => {
    let f = toggleFilter({}, "payment", "paid");
    expect(f).toEqual({ payment: "paid" });
    f = toggleFilter(f, "payment", "on_delivery");
    expect(f).toEqual({ payment: "on_delivery" });
    f = toggleFilter(f, "kind", "linked");
    expect(f).toEqual({ payment: "on_delivery", kind: "linked" });
    expect(toggleFilter(f, "payment", "on_delivery")).toEqual({ kind: "linked" });
  });
  it("makes a fresh key each time, long enough", () => {
    const a = batchKey();
    expect(a.length).toBeGreaterThanOrEqual(8);
    expect(batchKey()).not.toBe(a);
  });
});
