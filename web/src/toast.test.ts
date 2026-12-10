import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ERROR_TOAST_MS, LEAVE_MS, Notices, RESUME_MIN_MS, TOAST_MS, escapeDismisses, swipeDismisses, toastMs, type Toast } from "./toast";

const t = (id: number, text: string, kind: Toast["kind"] = "success"): Toast => ({ id, text, kind });

describe("Notices", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("keeps a message 3 s and an error 6 s, then fades it out", () => {
    expect(toastMs("success")).toBe(3000);
    expect(toastMs("info")).toBe(TOAST_MS);
    expect(toastMs("error")).toBe(6000);
    const n = new Notices();
    n.show(t(1, "Saved"));
    vi.advanceTimersByTime(TOAST_MS - 1);
    expect(n.state).toEqual({ shown: t(1, "Saved"), leaving: false });
    vi.advanceTimersByTime(1);
    expect(n.state.leaving).toBe(true);
    vi.advanceTimersByTime(LEAVE_MS);
    expect(n.state.shown).toBeNull();

    n.show(t(2, "Not saved", "error"));
    vi.advanceTimersByTime(ERROR_TOAST_MS - 1);
    expect(n.state.leaving).toBe(false);
    vi.advanceTimersByTime(1);
    expect(n.state.leaving).toBe(true);
  });

  it("replaces the one showing, and the new one has its own time", () => {
    const seen: (number | undefined)[] = [];
    const n = new Notices((s) => seen.push(s.shown?.id));
    n.show(t(1, "Saved"));
    vi.advanceTimersByTime(TOAST_MS - 500);
    n.show(t(2, "Published"));
    expect(n.state).toEqual({ shown: t(2, "Published"), leaving: false });
    vi.advanceTimersByTime(TOAST_MS - 1);
    expect(n.state.shown?.id).toBe(2);
    expect(n.state.leaving).toBe(false);
    expect(seen).toEqual([1, 2]);
  });

  it("a new one replaces one that is fading out", () => {
    const n = new Notices();
    n.show(t(1, "Saved"));
    n.dismiss();
    n.show(t(2, "Saved again"));
    vi.advanceTimersByTime(LEAVE_MS);
    expect(n.state).toEqual({ shown: t(2, "Saved again"), leaving: false });
  });

  it("waits while hovered or focused, and runs on once let go", () => {
    const n = new Notices();
    n.show(t(1, "Saved"));
    vi.advanceTimersByTime(1000);
    n.hold("hover");
    n.hold("focus");
    vi.advanceTimersByTime(60_000);
    expect(n.state.leaving).toBe(false);
    n.release("hover");
    vi.advanceTimersByTime(60_000);
    expect(n.state.leaving).toBe(false);
    n.release("focus");
    // What was left of its time: 2 s.
    vi.advanceTimersByTime(TOAST_MS - 1000 - 1);
    expect(n.state.leaving).toBe(false);
    vi.advanceTimersByTime(1);
    expect(n.state.leaving).toBe(true);
  });

  it("an error waits too, where before it stayed until closed", () => {
    const n = new Notices();
    n.show(t(1, "Not saved", "error"));
    n.hold("hover");
    vi.advanceTimersByTime(ERROR_TOAST_MS * 3);
    expect(n.state.leaving).toBe(false);
    n.release("hover");
    vi.advanceTimersByTime(ERROR_TOAST_MS);
    expect(n.state.leaving).toBe(true);
  });

  it("stays a second at least after being let go at its very end", () => {
    const n = new Notices();
    n.show(t(1, "Saved"));
    vi.advanceTimersByTime(TOAST_MS - 10);
    n.hold("touch");
    n.release("touch");
    vi.advanceTimersByTime(RESUME_MIN_MS - 1);
    expect(n.state.leaving).toBe(false);
    vi.advanceTimersByTime(1);
    expect(n.state.leaving).toBe(true);
  });

  it("a new notice does not keep the old one's hold", () => {
    const n = new Notices();
    n.show(t(1, "Saved"));
    n.hold("hover");
    n.show(t(2, "Published"));
    expect(n.held).toBe(false);
    vi.advanceTimersByTime(TOAST_MS);
    expect(n.state.leaving).toBe(true);
  });

  it("dismiss and untoast take it away; only the one named", () => {
    const n = new Notices();
    n.show(t(2, "Saved"));
    n.dismiss(1);
    expect(n.state.leaving).toBe(false);
    n.drop("Something else");
    expect(n.state.leaving).toBe(false);
    n.drop("Saved");
    expect(n.state.leaving).toBe(true);
    vi.advanceTimersByTime(LEAVE_MS);
    expect(n.state.shown).toBeNull();
  });
});

describe("escapeDismisses", () => {
  const esc = { key: "Escape", defaultPrevented: false };
  const calm = { inToast: false, dialogOpen: false, typing: false };
  it("Escape takes it away", () => {
    expect(escapeDismisses(esc, calm)).toBe(true);
    expect(escapeDismisses({ key: "Enter", defaultPrevented: false }, calm)).toBe(false);
  });
  it("leaves Escape to a dialog, a box being typed in, or one who took it", () => {
    expect(escapeDismisses(esc, { ...calm, dialogOpen: true })).toBe(false);
    expect(escapeDismisses(esc, { ...calm, typing: true })).toBe(false);
    expect(escapeDismisses({ key: "Escape", defaultPrevented: true }, calm)).toBe(false);
  });
  it("from inside the notice, always", () => {
    expect(escapeDismisses({ key: "Escape", defaultPrevented: true }, { inToast: true, dialogOpen: true, typing: false })).toBe(true);
  });
});

describe("swipeDismisses", () => {
  it("down or sideways far enough; not up, not a nudge", () => {
    expect(swipeDismisses(0, 40)).toBe(true);
    expect(swipeDismisses(-70, 0)).toBe(true);
    expect(swipeDismisses(80, 0)).toBe(true);
    expect(swipeDismisses(10, 20)).toBe(false);
    expect(swipeDismisses(0, -100)).toBe(false);
  });
});
