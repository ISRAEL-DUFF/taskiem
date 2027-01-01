import { useEffect, useRef, type RefObject } from "react";
import { appNextLook, type AppPace } from "./bizapps";

// A card in a chat whose words the server fills in as it is read
// (docs/spec/business-apps.md §14): looked at again while it may move on.

/** When a page last looked on coming back: its cards share one look. */
let backAt = 0;

/** Looks again at the pace given while el is in view and the page in front,
 * and once when the page comes back to the front. None while still. */
export function useLookAgain(el: RefObject<HTMLElement | null>, pace: AppPace, still: boolean, look: () => void) {
  const now = useRef(look);
  now.current = look;
  useEffect(() => {
    if (still) return;
    let t = 0;
    let looks = 0;
    let inView = true;
    const next = () => {
      window.clearTimeout(t);
      if (!pace || !inView || document.visibilityState === "hidden") return;
      t = window.setTimeout(() => {
        looks++;
        now.current();
        next();
      }, appNextLook(pace, looks));
    };
    const turned = () => {
      if (document.visibilityState !== "hidden" && Date.now() - backAt > 1000) {
        backAt = Date.now();
        now.current();
      }
      next();
    };
    const io = new IntersectionObserver((es) => {
      const seen = es.at(-1)?.isIntersecting ?? true;
      if (seen === inView) return;
      inView = seen;
      next();
    });
    if (el.current) io.observe(el.current);
    document.addEventListener("visibilitychange", turned);
    next();
    return () => {
      window.clearTimeout(t);
      io.disconnect();
      document.removeEventListener("visibilitychange", turned);
    };
  }, [el, pace, still]);
}
