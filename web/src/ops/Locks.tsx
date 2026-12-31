// Locking someone's account when it may be in someone else's hands
// (docs/operator-console.md#lock-an-account): one of the staff does it at
// once, and unlocking takes two.

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { toast } from "../toast";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { useAlone, useCan } from "./can";
import { opsGet, withStepUp, type AccountLock, type AccountRecovery, type PersonAccount } from "./client";
import { Ask } from "./Remind";
import { Recovery, recoveryWords } from "./Recovery";
import { ask, askedWords } from "./Requests";
import { when } from "./work";

const by = (actor: string) => actor.replace(/^operator:/, "");

/** On a person's account: the lock that stands, or the way to put one on,
 * and those that ended. */
export function AccountSafety({ p, onDone }: { p: PersonAccount; onDone: () => void }) {
  const can = useCan();
  const lock = p.locks.find((l) => !l.ended_at);
  const past = p.locks.filter((l) => l.ended_at);
  if (p.status !== "active" || (!lock && !past.length && !p.recoveries.length && !can("account.lock"))) return null;
  return (
    <section className={lock ? "card warning" : "card"} aria-labelledby="ops-safety" data-testid="ops-safety">
      <h2 id="ops-safety">{lock ? "This account is locked" : "Keep the account safe"}</h2>
      {lock ? <Locked l={lock} recovering={p.recoveries.some((r) => !r.stopped_at && !r.done_at)} onDone={onDone} /> : can("account.lock") && <Lock p={p} onDone={onDone} />}
      <Recovery p={p} onDone={onDone} />
      {can("account.lock") && p.pin && (
        <Ask
          op="ops.person.pay_ways"
          target={p.id}
          path={`/accounts/${p.id}/pay-ways/remove`}
          button="Remove their payment PIN"
          hint="And every phone they pay with by fingerprint, at once. They choose a new PIN themselves in the app: nobody at Taskiem can set one. They are told."
          label="Why"
          done="Removed. They choose a new PIN in the app."
          needs="account.lock"
          onDone={onDone}
        />
      )}
      {past.length > 0 && (
        <details>
          <summary>Locks that ended ({past.length})</summary>
          <ul>
            {past.map((l) => (
              <li key={l.id}>
                {when(l.locked_at)} to {when(l.ended_at ?? l.locked_at)}. Locked by {by(l.locked_by)}: “{l.reason}” Ended by {by(l.ended_by ?? "")}: “{l.ended_why}”
              </li>
            ))}
          </ul>
        </details>
      )}
    </section>
  );
}

function Locked({ l, recovering, onDone }: { l: AccountLock; recovering: boolean; onDone: () => void }) {
  const can = useCan();
  const alone = useAlone();
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const act = useAction();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const out = await ask("person.unlock", l.person, reason.trim());
      toast(askedWords(out, "The account is unlocked.", "Asked. It is unlocked once a second person approves it in Requests."));
      setOpen(false);
      onDone();
    }, false);
  };
  return (
    <>
      <p>
        Since {when(l.locked_at)}, by {by(l.locked_by)}: {l.reason}
      </p>
      <p>
        Nobody can sign in to it, and nothing goes to its WhatsApp, Telegram or Slack. Payments out of its own wallet are on hold
        {l.businesses.length > 0 && (
          <>
            , and those of{" "}
            {l.businesses.map((b, i) => (
              <span key={b.id}>
                {i > 0 && (i === l.businesses.length - 1 ? " and " : ", ")}
                {can("business.view") ? <Link to={`/ops/tenants/${b.id}`}>{b.name}</Link> : b.name}
              </span>
            ))}
          </>
        )}
        .
      </p>
      {recovering ? null : l.asked ? (
        <p>
          Unlocking it waits for a second person in <Link to="/ops/requests">Requests</Link>.
        </p>
      ) : !can("account.lock") ? null : !open ? (
        <p>
          <button type="button" onClick={() => setOpen(true)}>
            Unlock it
          </button>
        </p>
      ) : (
        <form onSubmit={submit} aria-label="Unlock the account">
          <p className="hint">
            Only when it was in its owner’s hands all along. Everything is as it was: the same phone, email, passkeys and PIN sign in and pay. If someone else had it, that would let them back in.
          </p>
          <Field label="How you made sure of it" hint="Kept with your name. Nothing private.">
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} autoFocus />
          </Field>
          <ErrorBox error={act.error} />
          <p className="row">
            <button type="submit" className="primary" disabled={act.busy || !reason.trim()}>
              {alone ? "Unlock with passkey" : "Ask a second person"}
            </button>
            <button type="button" onClick={() => setOpen(false)}>
              Cancel
            </button>
          </p>
        </form>
      )}
    </>
  );
}

function Lock({ p, onDone }: { p: PersonAccount; onDone: () => void }) {
  const alone = useAlone();
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const [stop, setStop] = useState<string[]>([]);
  const act = useAction();
  const owned = p.businesses.filter((b) => b.roles.includes("owner"));
  if (!open)
    return (
      <>
        <p>If someone else may be using it, or their phone was stolen, lock it now and ask questions after.</p>
        <p>
          <button type="button" className="danger" onClick={() => setOpen(true)}>
            Lock this account
          </button>
        </p>
      </>
    );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const out = await withStepUp<{ signed_out: number }>("ops.person.lock", p.id, `/accounts/${p.id}/lock`, { businesses: stop, reason: reason.trim() });
      toast(out.signed_out ? `Locked. ${out.signed_out === 1 ? "One phone or browser is" : `${out.signed_out} phones and browsers are`} signed out.` : "Locked.");
      setOpen(false);
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label="Lock the account">
      <p className="hint">
        At once: every phone and browser is signed out, nobody can sign in by any way, the API keys they made stop, and payments out of their own wallet are on hold. Money still comes in. It stays so until{" "}
        {alone ? "you unlock it" : "two people unlock it"}. They are told on every contact they have, with where to write.
      </p>
      {owned.length > 0 && (
        <fieldset style={{ border: 0, padding: 0, margin: "0 0 14px" }}>
          <legend>Also stop payments out of</legend>
          {owned.map((b) => (
            <label key={b.id} className="check" style={{ display: "block", margin: "6px 0" }}>
              <input type="checkbox" checked={stop.includes(b.id)} onChange={(e) => setStop(e.target.checked ? [...stop, b.id] : stop.filter((x) => x !== b.id))} /> {b.name}
            </label>
          ))}
          <p className="hint">Everyone in the business is stopped from paying out, not only this person.</p>
        </fieldset>
      )}
      <Field label="Why" hint="Staff read it, and nobody else.">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} autoFocus placeholder="Case 12: their phone was stolen today" />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="danger" disabled={act.busy || !reason.trim()}>
          Lock it with passkey
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}

/** Under Find a person: the accounts locked now, so that none is forgotten. */
export function LockedAccounts() {
  const { data, error } = useLoad(() => opsGet<{ locks: AccountLock[]; recoveries: AccountRecovery[] }>("/accounts/locked"), []);
  if (!data) return error ? <ErrorBox error={error} /> : null;
  if (!data.locks.length) return null;
  return (
    <section className="card" aria-labelledby="ops-locked" data-testid="ops-locked">
      <h2 id="ops-locked">Locked accounts</h2>
      <ul className="ops-bills">
        {data.locks.map((l) => (
          <li key={l.id}>
            <span>
              <Link to={`/ops/accounts/${l.person}`}>{l.number ?? (l.email || "No phone or email")}</Link>: {l.reason}
            </span>
            <span className="hint">
              Since {when(l.locked_at)}, by {by(l.locked_by)}
              {l.asked ? ". Unlocking it waits in Requests" : ""}
              {data.recoveries.filter((r) => r.person === l.person).map((r) => `. Being recovered: ${recoveryWords(r)}`)}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
