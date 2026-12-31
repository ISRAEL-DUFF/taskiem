// The console locks after half an hour without use
// (docs/operator-console.md#your-account). The server locks the session; the
// page hides what it shows, keeps what was being written, and goes on from
// there once the passkey is proved.

import { useEffect, useState } from "react";
import { ErrorBox, useAction } from "../ui";
import { opsLockNow, opsPost, opsProbe, opsUnlock, opsUnlocked } from "./client";

/** When the console was last used, by any of its tabs in this browser. */
const USED = "taskiem-ops-used";
/** How often use of the page alone is told to the server. */
const TELL = 5 * 60_000;

const lastUsed = () => Number(localStorage.getItem(USED)) || 0;

/** Whether nobody has used the console for that long. */
export const idleFor = (minutes: number, used: number, now = Date.now()) => now - used >= minutes * 60_000;

/** Tells the server the page is in use while someone reads or writes, and
 * locks it once nobody does. */
export function useIdleLock(minutes: number, on: boolean) {
  useEffect(() => {
    if (!on) return;
    let noted = Date.now();
    let told = Date.now();
    localStorage.setItem(USED, String(noted));
    const check = () => {
      if (!idleFor(minutes, lastUsed())) return false;
      void opsLockNow();
      return true;
    };
    const use = () => {
      const now = Date.now();
      if (now - noted < 5_000 || check()) return;
      noted = now;
      localStorage.setItem(USED, String(now));
      if (now - told < TELL) return;
      told = now;
      void opsProbe(true);
    };
    const events = ["pointerdown", "pointermove", "keydown", "wheel", "touchstart"] as const;
    for (const e of events) window.addEventListener(e, use, { passive: true, capture: true });
    const timer = window.setInterval(check, 15_000);
    return () => {
      for (const e of events) window.removeEventListener(e, use, { capture: true });
      window.clearInterval(timer);
    };
  }, [minutes, on]);
}

export function LockScreen({ email, onSignOut }: { email: string; onSignOut: () => void }) {
  const act = useAction();
  const [leaving, setLeaving] = useState(false);
  // Opened in another tab: this one opens too.
  useEffect(() => {
    const look = () => {
      if (document.visibilityState === "visible") void opsProbe(false).then((open) => open && opsUnlocked(true));
    };
    window.addEventListener("focus", look);
    document.addEventListener("visibilitychange", look);
    return () => {
      window.removeEventListener("focus", look);
      document.removeEventListener("visibilitychange", look);
    };
  }, []);
  return (
    <main className="login card" data-testid="ops-lock">
      <h1>Locked</h1>
      <p style={{ overflowWrap: "anywhere" }}>The console locks when nobody uses it for a while.{email && ` You are signed in as ${email}.`} What you were doing is still here.</p>
      <ErrorBox error={act.error} />
      <button className="primary" autoFocus style={{ width: "100%" }} disabled={act.busy || leaving} onClick={() => void act.run(opsUnlock, false)}>
        Open with your passkey
      </button>
      <p style={{ marginTop: 10 }}>
        <button
          style={{ width: "100%" }}
          disabled={leaving}
          onClick={() => {
            setLeaving(true);
            void opsPost("/auth/logout").finally(() => {
              opsUnlocked(false);
              onSignOut();
            });
          }}
        >
          Sign out
        </button>
      </p>
    </main>
  );
}
