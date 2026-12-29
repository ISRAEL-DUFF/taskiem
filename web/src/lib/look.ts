// Which look the document has (open.css): the open one, everywhere but the
// chat and the signed-out pages on a phone. Those the phone app copies as
// they are, picture by picture (e2e/parity.spec.ts, docs/spec/mobile-app.md
// §4.1), so there the web keeps the look the app has.

import { useLayoutEffect } from "react";

const PHONE = "(max-width: 860px)";

/** The look every page starts with. */
export function applyLook() {
  document.documentElement.dataset.look = "open";
}

/** While `on`, a phone shows the chat's own look. */
export function useChatLook(on: boolean) {
  useLayoutEffect(() => {
    if (!on) return;
    const phone = window.matchMedia?.(PHONE);
    if (!phone) return;
    const set = () => {
      document.documentElement.dataset.look = phone.matches ? "chat" : "open";
    };
    set();
    phone.addEventListener?.("change", set);
    return () => {
      phone.removeEventListener?.("change", set);
      applyLook();
    };
  }, [on]);
}

/** The same, for a page drawn from a function that cannot hold a hook. */
export function ChatLook() {
  useChatLook(true);
  return null;
}
