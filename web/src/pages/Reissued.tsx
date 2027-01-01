import { useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { ApiError, post, type ProofWays } from "../api";
import { useAuth } from "../auth";
import { showPhone } from "../lib/phone";
import { ErrorBox, Skeleton, useAction } from "../ui";
import { ProofStep } from "./Switch";

// "Is this a new number for you?" (docs/spec/taskiem-for-everyone.md §5.4):
// asked of a number whose account has not been used for 180 days, before
// anything of it is opened. The steps are WayIn's; its answers are here,
// with the page a held session shows and the one that gives an account
// set aside back.

/** Why a second proof is asked for here. */
export const HELD_WHY =
  "Your account has not been used for a long time, and phone networks give unused numbers to new people. Prove it's you another way, and it opens.";

/** The question. */
export function AskNew({ phone, busy, error, onNew, onMine, onBack }: { phone: string; busy: boolean; error: unknown; onNew: () => void; onMine: () => void; onBack: () => void }) {
  return (
    <div className="login card way-in" data-testid="ask-new">
      <h1>Is this a new number for you?</h1>
      <p className="way-in-line">
        {showPhone(phone)} is on a Taskiem account that has not been used for a long time. Phone networks give unused numbers to new people.
      </p>
      <ErrorBox error={error} />
      <p>
        <button type="button" className="primary" style={{ width: "100%" }} disabled={busy} onClick={onNew}>
          Yes, it's new to me
        </button>
      </p>
      <p className="hint">Yes takes the number off the old account and starts a new one for you. If the old account is yours, don't press it: its chats and orders would not come with you.</p>
      <p>
        <button type="button" style={{ width: "100%" }} disabled={busy} onClick={onMine}>
          No, it's still mine
        </button>
      </p>
      <p className="hint way-in-other">
        <button type="button" className="link" disabled={busy} onClick={onBack}>
          Use another number
        </button>
      </p>
    </div>
  );
}

/** "It's still mine", with nothing on the account to prove it. */
export function NoWay({ support, onAsk }: { support?: string; onAsk: () => void }) {
  return (
    <div className="login card way-in" data-testid="no-way">
      <h1>We can't open it yet</h1>
      <p className="way-in-line">
        A code is not enough to show the account is yours, and it has no other way to prove it. Its chats and orders stay hidden until it has one.
      </p>
      <p>Still signed in on your old phone? Your chats and orders are there. In Settings, open Help and ask a person at Taskiem to help you open the account here.</p>
      {support && (
        <p>
          If not, write to <a href={`mailto:${support}`}>{support}</a> and we'll help you.
        </p>
      )}
      {!support && <p>If not, ask someone you know who uses Taskiem to write to us in Help, with this number.</p>}
      <p className="hint way-in-other">
        <button type="button" className="link" onClick={onAsk}>
          Back
        </button>
      </p>
    </div>
  );
}

/** A held session, opened again (a reload, or the email's link in another
 * tab): the proofs, and nothing else until one is given. */
export function HeldPage({ ways }: { ways: ProofWays }) {
  const { logout } = useAuth();
  const [token] = useState(() => (window.location.pathname === "/second-proof" ? new URLSearchParams(window.location.hash.slice(1)).get("token") : null) ?? "");
  const act = useAction();
  const tried = useRef(false);
  useEffect(() => {
    if (!token || tried.current) return;
    tried.current = true;
    window.history.replaceState(null, "", window.location.pathname);
    void act.run(async () => {
      await post("/v1/auth/second-proof/email/verify", { token });
      window.location.assign("/you");
    }, false);
  }, [token]);
  if (token)
    return (
      <div className="login card" data-testid="held-link">
        <h1>Prove it's you</h1>
        {act.error ? <ErrorBox error={act.error} /> : <Skeleton rows={1} label="Checking the link…" />}
        {!!act.error && (
          <p>
            <a href="/you">Prove it another way</a>
          </p>
        )}
      </div>
    );
  return <ProofStep ways={ways} why={HELD_WHY} onClose={() => void logout()} onProved={() => window.location.assign("/you")} />;
}

/** The link sent to the email of an account whose number went to someone
 * else: its owner takes the account back. Read from the fragment, never
 * sent on; used only when the button is pressed. */
export function AccountBack() {
  const [token] = useState(() => new URLSearchParams(window.location.hash.slice(1)).get("token") ?? "");
  const [gone, setGone] = useState(!token);
  const [done, setDone] = useState(false);
  const act = useAction();
  useEffect(() => {
    if (window.location.hash) window.history.replaceState(null, "", window.location.pathname);
  }, []);
  if (done)
    return (
      <div className="login card" data-testid="account-back">
        <h1>Your account is back</h1>
        <p role="status">Add the phone number you use now, so you can sign in with it.</p>
        <a className="button primary" href="/you/settings">
          Add your number
        </a>
      </div>
    );
  return (
    <div className="login card" data-testid="account-back">
      <h1>Take your account back</h1>
      {gone ? (
        <>
          <p className="error">This link has been used or has expired.</p>
          <p>If you used it, your account is already back: sign in as you did then.</p>
          <p>
            <Link to="/login">Sign in to Taskiem</Link>
          </p>
        </>
      ) : (
        <>
          <p>The phone number on your account now belongs to someone else. Your chats and orders are still here, and only you can open them.</p>
          <ErrorBox error={act.error} />
          <button
            className="primary"
            type="button"
            style={{ width: "100%" }}
            disabled={act.busy}
            onClick={() =>
              void act.run(async () => {
                try {
                  await post("/v1/auth/set-aside/claim", { token });
                } catch (e) {
                  if (e instanceof ApiError && e.status === 401) return setGone(true);
                  throw e;
                }
                setDone(true);
              }, false)
            }
          >
            {act.busy ? "Opening…" : "Take my account back"}
          </button>
        </>
      )}
    </div>
  );
}
