// The links of an account being recovered (docs/operator-console.md
// #recover-an-account): one to the number it goes to, which says yes, and
// one to every contact it had, which stops it. Read from the fragment, and
// used only when a button is pressed.

import { useEffect, useState } from "react";
import { ApiError, post } from "../api";
import { ErrorBox, Skeleton, fmtTime, useAction } from "../ui";

type Look = { confirms: boolean; confirmed: boolean; state: "waiting" | "stopped" | "done"; ends_at: string };

export function AccountRecovery() {
  const [token] = useState(() => new URLSearchParams(window.location.hash.slice(1)).get("token") ?? "");
  const [look, setLook] = useState<Look | null>(null);
  const [gone, setGone] = useState(!token);
  const [did, setDid] = useState<"" | "stopped" | "confirmed">("");
  const act = useAction();
  const go = (path: string, then: (out: unknown) => void) =>
    void act.run(async () => {
      try {
        then(await post(`/v1/auth/recovery/${path}`, { token }));
      } catch (e) {
        if (e instanceof ApiError && e.status === 404) return setGone(true);
        throw e;
      }
    }, false);
  useEffect(() => {
    if (window.location.hash) window.history.replaceState(null, "", window.location.pathname);
    if (token) go("look", (out) => setLook(out as Look));
  }, []);
  const page = (title: string, body: React.ReactNode) => (
    <div className="login card" data-testid="account-recovery">
      <h1>{title}</h1>
      {body}
    </div>
  );
  if (gone) return page("Your Taskiem account", <p className="error">This link does not work any more. Use the last one we sent you.</p>);
  if (did === "stopped" || (look && look.state === "stopped"))
    return page("It is stopped", <p role="status">The account does not go to another number. It stays locked, so nobody can sign in to it. Write to Taskiem support to open it again.</p>);
  if (look?.state === "done") return page("It is done", <p>The account is open with its new number. If that was not you, write to Taskiem support at once.</p>);
  if (!look)
    return page(
      "Your Taskiem account",
      act.error ? (
        <>
          <ErrorBox error={act.error} />
          <button type="button" onClick={() => go("look", (out) => setLook(out as Look))}>
            Try again
          </button>
        </>
      ) : (
        <Skeleton rows={2} label="Reading the link…" />
      ),
    );
  const stop = (
    <button type="button" className={look.confirms ? "link" : "danger"} style={look.confirms ? undefined : { width: "100%" }} disabled={act.busy} onClick={() => go("stop", () => setDid("stopped"))}>
      {look.confirms ? "I did not ask for this" : "It was not me, stop it"}
    </button>
  );
  if (look.confirms) {
    if (did === "confirmed" || look.confirmed)
      return page(
        "Thank you",
        <>
          <p role="status">Your account opens with this number on {fmtTime(look.ends_at)}. We text you then. Until that day, anyone we wrote to about it can stop it. Do not start a new account with this number meanwhile.</p>
          <ErrorBox error={act.error} />
          {stop}
        </>,
      );
    return page(
      "Is it you?",
      <>
        <p>You asked Taskiem support to open your account with this phone number. If you say yes, it opens on {fmtTime(look.ends_at)}.</p>
        <ErrorBox error={act.error} />
        <button type="button" className="primary" style={{ width: "100%" }} disabled={act.busy} onClick={() => go("confirm", () => setDid("confirmed"))}>
          Yes, I asked for this
        </button>
        {stop}
      </>,
    );
  }
  return page(
    "Did you lose your phone?",
    <>
      <p>
        Someone told Taskiem support they are you and lost their phone. On {fmtTime(look.ends_at)} your account opens with their number, and your phone, passkeys and PIN stop working.
      </p>
      <p>If you asked for this, there is nothing to do.</p>
      <ErrorBox error={act.error} />
      {stop}
    </>,
  );
}
