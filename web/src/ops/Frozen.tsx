// Freezing a bank account (docs/operator-console.md#freeze-a-bank-account):
// Taskiem pays nothing to it, whoever asks. One of the staff freezes it at
// once; unfreezing it takes two. Its number is never shown.

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { toast } from "../toast";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { useAlone, useCan } from "./can";
import { opsGet, withStepUp, type FrozenAccount } from "./client";
import { ask, askedWords } from "./Requests";
import { when } from "./work";

/** With of, freezing the account a business's or a person's money goes to,
 * and those frozen from their page; without, all of them. */
export function Frozen({ of }: { of?: { person: string } | { tenant: string } }) {
  const can = useCan();
  const { data, error, reload } = useLoad(() => opsGet<{ frozen: FrozenAccount[]; past: FrozenAccount[]; ready: boolean }>("/money/frozen"), []);
  if (!data) return error ? <ErrorBox error={error} /> : null;
  const mine = (f: FrozenAccount) => !of || ("person" in of ? f.person === of.person : f.tenant === of.tenant);
  const frozen = data.frozen.filter(mine);
  const past = data.past.filter(mine);
  const body = (
    <>
      {frozen.length === 0 && <p>{of ? "The bank account their money goes to is not frozen from here." : "None are frozen."}</p>}
      {frozen.map((f) => (
        <One key={f.id} f={f} named={!of} onDone={reload} />
      ))}
      {!data.ready ? (
        <p className="hint">Accounts cannot be frozen on this Taskiem: its message hash key is not set.</p>
      ) : (
        can("account.freeze") && <Freeze of={of} onDone={reload} />
      )}
      {past.length > 0 && (
        <details>
          <summary>Unfrozen since ({past.length})</summary>
          <ul>
            {past.map((f) => (
              <li key={f.id}>
                {account(f)}, {when(f.frozen_at)} to {when(f.lifted_at ?? f.frozen_at)}. Frozen by {by(f.frozen_by)}: {f.reason} Unfrozen by {by(f.lifted_by ?? "")}: {f.lifted_why}
              </li>
            ))}
          </ul>
        </details>
      )}
    </>
  );
  if (of && "person" in of)
    return (
      <div data-testid="ops-frozen">
        <h3>Their bank account</h3>
        {body}
      </div>
    );
  return (
    <section className="card" aria-labelledby="ops-frozen" data-testid="ops-frozen">
      <h2 id="ops-frozen">Frozen bank accounts</h2>
      {body}
    </section>
  );
}

const by = (actor: string) => actor.replace(/^operator:/, "");
const account = (f: FrozenAccount) => `${f.bank || "Account"} ending ${f.last4}`;

function One({ f, named, onDone }: { f: FrozenAccount; named: boolean; onDone: () => void }) {
  const can = useCan();
  const alone = useAlone();
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const act = useAction();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const out = await ask("account.unfreeze", f.id, reason.trim());
      toast(askedWords(out, "It can be paid again.", "Asked. It is unfrozen once a second person approves it in Requests."));
      setOpen(false);
      onDone();
    }, false);
  };
  return (
    <div className="warning" data-testid="ops-frozen-one">
      <p>
        <strong>{account(f)}</strong>
        {named && f.tenant && (
          <>
            , of <Link to={`/ops/tenants/${f.tenant}`}>{f.name ?? "a closed account"}</Link>
          </>
        )}
        {named && f.person && (
          <>
            , of <Link to={`/ops/accounts/${f.person}`}>a person</Link>
          </>
        )}
        . Frozen {when(f.frozen_at)}, by {by(f.frozen_by)}: {f.reason}
      </p>
      {f.asked ? (
        <p>
          Unfreezing it waits for a second person in <Link to="/ops/requests">Requests</Link>.
        </p>
      ) : !can("payouts.hold") ? null : !open ? (
        <button type="button" onClick={() => setOpen(true)}>
          Unfreeze it
        </button>
      ) : (
        <form onSubmit={submit} aria-label="Unfreeze it">
          <Field label={f.tenant ? "Why (its owner can read it in the audit log)" : "Why"}>
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} autoFocus />
          </Field>
          <ErrorBox error={act.error} />
          <p className="row">
            <button type="submit" className="primary" disabled={act.busy || !reason.trim()}>
              {alone ? "Unfreeze it with passkey" : "Ask a second person"}
            </button>
            <button type="button" onClick={() => setOpen(false)}>
              Cancel
            </button>
          </p>
        </form>
      )}
    </div>
  );
}

function Freeze({ of, onDone }: { of?: { person: string } | { tenant: string }; onDone: () => void }) {
  const alone = useAlone();
  const [open, setOpen] = useState(false);
  const [number, setNumber] = useState("");
  const [bank, setBank] = useState("");
  const [reason, setReason] = useState("");
  const act = useAction();
  const digits = number.replace(/\s/g, "");
  const button = of ? "Freeze their bank account" : "Freeze a bank account";
  if (!open)
    return (
      <p>
        <button type="button" className="danger" onClick={() => setOpen(true)}>
          {button}
        </button>
      </p>
    );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const target = !of ? `number/${digits.slice(-4)}` : "person" in of ? `person/${of.person}` : `business/${of.tenant}`;
      const out = await withStepUp<{ last4: string }>("ops.payouts.freeze", target, "/money/frozen", { ...(of ?? { account_number: digits, bank: bank.trim() }), reason: reason.trim() });
      toast(`The account ending ${out.last4} is frozen.`);
      setOpen(false);
      setNumber("");
      setBank("");
      setReason("");
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label={button}>
      <p className="hint">
        At once, Taskiem pays nothing to it, for anyone, until {alone ? "you unfreeze it" : "two people unfreeze it"}. A payment already sent goes on: ask the bank to hold that one.{" "}
        {of ? ("person" in of ? "They are told, without the reason." : "Its owners are told, without the reason.") : "Its number is not kept, only its last four digits."}
      </p>
      {!of && (
        <>
          <Field label="Account number (10 digits)">
            <input value={number} onChange={(e) => setNumber(e.target.value)} inputMode="numeric" autoComplete="off" maxLength={14} autoFocus />
          </Field>
          <Field label="Bank (optional)">
            <input value={bank} onChange={(e) => setBank(e.target.value)} maxLength={100} />
          </Field>
        </>
      )}
      <Field label={of && "tenant" in of ? "Why (its owner can read it in the audit log)" : "Why"}>
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="danger" disabled={act.busy || !reason.trim() || (!of && !/^\d{10}$/.test(digits))}>
          Freeze it with passkey
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}
