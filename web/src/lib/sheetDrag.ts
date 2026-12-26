// A sheet on a phone follows the finger from its grab handle, as a phone's
// own sheets do: pulled up, it grows to the whole screen; pulled down from
// there, back to its own height; thrown down (fast) or pulled past a third
// of its height, it closes; let go early and it springs back
// (docs/spec/chat-tools.md §2, the Motion artboard).

import { useCallback, useRef, type PointerEvent, type RefObject } from "react";

/** Whether a drag that went `dy` px in `ms` closes a sheet `h` px tall. */
export function throwsClosed(dy: number, ms: number, h: number): boolean {
  if (dy <= 0) return false;
  const speed = dy / Math.max(ms, 1); // px per ms
  return speed > 0.6 || dy > h / 3;
}

/** How far a pull up (negative) or down grows or shrinks a sheet. */
export const RESIZE_PX = 48;

export function useSheetDrag(
  sheet: RefObject<HTMLElement | null>,
  onClose: () => void,
  full = false,
  setFull?: (full: boolean) => void,
  /** False while something inside holds it open: it springs back. */
  canClose: () => boolean = () => true,
) {
  const start = useRef<{ y: number; t: number } | null>(null);
  const move = useCallback(
    (e: PointerEvent) => {
      const el = sheet.current;
      if (!start.current || !el) return;
      const raw = e.clientY - start.current.y;
      // Up only as far as a little give, unless it can still grow.
      const dy = raw < 0 ? (setFull && !full ? raw / 2 : raw / 6) : raw;
      el.style.transition = "none";
      el.style.transform = `translateY(${dy}px)`;
    },
    [sheet, full, setFull],
  );
  const end = useCallback(
    (e: PointerEvent) => {
      const el = sheet.current;
      const s = start.current;
      start.current = null;
      if (!el || !s) return;
      const dy = e.clientY - s.y;
      el.style.transition = "transform var(--t-picker) var(--spring-settle), top var(--t-picker) var(--spring-settle)";
      if (setFull && !full && dy < -RESIZE_PX) {
        el.style.transform = "";
        setFull(true);
      } else if (setFull && full && dy > RESIZE_PX && !throwsClosed(dy, performance.now() - s.t, el.offsetHeight * 1.6)) {
        el.style.transform = "";
        setFull(false);
      } else if (canClose() && throwsClosed(dy, performance.now() - s.t, el.offsetHeight)) {
        el.style.transform = "translateY(100%)";
        window.setTimeout(onClose, 200);
      } else el.style.transform = "";
    },
    [sheet, onClose, full, setFull, canClose],
  );
  return {
    onPointerDown: (e: PointerEvent) => {
      start.current = { y: e.clientY, t: performance.now() };
      (e.currentTarget as HTMLElement).setPointerCapture?.(e.pointerId);
    },
    onPointerMove: move,
    onPointerUp: end,
    onPointerCancel: end,
  };
}
