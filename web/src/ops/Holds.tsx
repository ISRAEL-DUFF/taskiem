// Payments out on hold (docs/operator-console.md#payouts-on-hold): a
// business's, a person's, or everyone's. One of the staff stops them at
// once; turning them back on takes two. Money still comes in.

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { toast } from "../toast";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { useAlone, useCan } from "./can";
import { opsGet, withStepUp, type PayoutHold } from "./client";
import { ask, askedWords } from "./Requests";
import { heldWhat } from "./wallet";
import { when } from "./work";

/** With tenant, a business's or a person's own holds and everyone's;
 * without, all of them. */
export function Holds({ tenant, person = false, onDone }: { tenant?: string; person?: boolean; onDone?: () => void }) {
  const can = useCan();
  const { data, error, reload } = useLoad(() => opsGet<{ holds: PayoutHold[]; past: PayoutHold[] }>("/money/holds"), []);
  if (!data) return error ? <ErrorBox error={error} /> : null;
  const mine = (h: PayoutHold) => !tenant || h.tenant === tenant;
  const holds = data.holds.filter((h) => mine(h) || !h.tenant);
  const past = data.past.filter(mine);
  const has = (scope: PayoutHold["scope"]) => data.holds.some((h) => (h.tenant ?? undefined) === tenant && h.scope === scope);
  const again = () => (reload(), onDone?.());
  const body = (
    <>
      {holds.length === 0 && <p>{tenant ? "Not on hold." : "None are on hold."}</p>}
      {holds.map((h) => (
        <Standing key={h.id} h={h} named={!tenant || !h.tenant} onDone={again} />
      ))}
      {can("payouts.hold") && !has("all") && <Stop tenant={tenant} person={person} wallets={!has("wallets")} onDone={again} />}
      {past.length > 0 && (
        <details>
          <summary>Holds that ended ({past.length})</summary>
          <ul data-testid="ops-holds-past">
            {past.map((h) => (
              <li key={h.id}>
                {tenant ? (
                  heldWhat(h.scope).replace(/^p/, "P")
                ) : (
                  <>
                    <Whose h={h} />: {heldWhat(h.scope)}
                  </>
                )}
                , {when(h.held_at)} to {when(h.lifted_at ?? h.held_at)}. Stopped by {by(h.held_by)}: {h.reason} Turned back on by {by(h.lifted_by ?? "")}: {h.lifted_why}
              </li>
            ))}
          </ul>
        </details>
      )}
    </>
  );
  if (person)
    return (
      <div data-testid="ops-holds">
        <h3>Payments out</h3>
        {body}
      </div>
    );
  return (
    <section className="card" aria-labelledby="ops-holds" data-testid="ops-holds">
      <h2 id="ops-holds">Payments out</h2>
      {body}
    </section>
  );
}

const by = (actor: string) => actor.replace(/^operator:/, "");

function Whose({ h }: { h: PayoutHold }) {
  if (!h.tenant) return <strong>Everyone</strong>;
  if (h.person) return <Link to={`/ops/accounts/${h.person}`}>A person’s own wallet</Link>;
  return <Link to={`/ops/tenants/${h.tenant}/wallet`}>{h.name ?? "A closed account"}</Link>;
}

function Standing({ h, named, onDone }: { h: PayoutHold; named: boolean; onDone: () => void }) {
  const can = useCan();
  const alone = useAlone();
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const act = useAction();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const out = await ask("payouts.lift", h.id, reason.trim());
      toast(askedWords(out, "Payments out are back on.", "Asked. They come back on once a second person approves it in Requests."));
      setOpen(false);
      onDone();
    }, false);
  };
  return (
    <div className="warning" data-testid="ops-hold">
      <p>
        {named ? (
          <>
            <Whose h={h} />: {heldWhat(h.scope)}
          </>
        ) : (
          heldWhat(h.scope).replace(/^p/, "P")
        )}{" "}
        stopped {when(h.held_at)}, by {by(h.held_by)}: {h.reason}
      </p>
      {h.asked ? (
        <p>
          Turning them back on waits for a second person in <Link to="/ops/requests">Requests</Link>.
        </p>
      ) : !can("payouts.hold") ? null : !open ? (
        <button type="button" onClick={() => setOpen(true)}>
          Turn them back on
        </button>
      ) : (
        <form onSubmit={submit} aria-label="Turn payments out back on">
          <Field label={h.name ? "Why (its owner can read it in the audit log)" : "Why"}>
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} autoFocus />
          </Field>
          <ErrorBox error={act.error} />
          <p className="row">
            <button type="submit" className="primary" disabled={act.busy || !reason.trim()}>
              {alone ? "Turn them on with passkey" : "Ask a second person"}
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

function Stop({ tenant, person, wallets, onDone }: { tenant?: string; person: boolean; wallets: boolean; onDone: () => void }) {
  const alone = useAlone();
  const [open, setOpen] = useState(false);
  const [picked, setScope] = useState<PayoutHold["scope"]>("wallets");
  const [reason, setReason] = useState("");
  const act = useAction();
  const scope = wallets ? picked : "all";
  const button = tenant ? "Stop payments out" : "Stop everyone’s payments out";
  if (person && !wallets) return null; // a person pays from their wallet alone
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
      await withStepUp("ops.payouts.hold", `${tenant ?? "everyone"}/${scope}`, "/money/holds", { tenant: tenant ?? "", scope, reason: reason.trim() });
      toast("Payments out are stopped.");
      setOpen(false);
      setReason("");
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label={button}>
      <p className="hint">
        At once, and nothing more is sent until {alone ? "you turn them back on" : "two people turn them back on"}. Money that comes in is still recorded. A payment already sent goes on.{" "}
        {tenant ? `${person ? "They are" : "Its owners are"} told, without the reason.` : "Nobody is written to: say it on the status page."}
      </p>
      {!person && (
        <Field label="Which payments">
          <select value={scope} onChange={(e) => setScope(e.target.value as PayoutHold["scope"])}>
            {wallets && <option value="wallets">Only those from Taskiem wallets</option>}
            <option value="all">All, also those through a payment company of a business’s own</option>
          </select>
        </Field>
      )}
      <Field label={!tenant || person ? "Why" : "Why (its owner can read it in the audit log)"}>
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} autoFocus />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="danger" disabled={act.busy || !reason.trim()}>
          Stop them with passkey
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}
