// The emergency switches (docs/operator-console.md#emergency-switches): what
// can be stopped for everyone. One of the staff stops new accounts,
// publishing or AI at once; one connected service, and any of them back on,
// takes two.

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { toast } from "../toast";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { useAlone, useCan } from "./can";
import { opsGet, type OpsSwitch, type OpsSwitches, type PayoutHold } from "./client";
import { Ask } from "./Remind";
import { ask, askedWords } from "./Requests";
import { offWhat, SWITCHES } from "./switches";
import { heldWhat } from "./wallet";
import { when } from "./work";

export function Switches() {
  const can = useCan();
  const alone = useAlone();
  const { data, error, reload } = useLoad(() => opsGet<OpsSwitches>("/switches"), []);
  return (
    <>
      <h1>Emergency switches</h1>
      <p className="hint">
        For when something is badly wrong. Each stops one thing for everyone within a few seconds, and {alone ? "you switch it back on" : "two people switch it back on"}. Nobody is written to: say it on the{" "}
        <Link to="/ops/status">status page</Link>.
      </p>
      <ErrorBox error={error} />
      {data && (
        <>
          <p data-testid="ops-switches-summary">
            <strong>{data.off.length === 0 ? "Everything is on." : `Off now: ${data.off.map((s) => s.label).join(", ")}.`}</strong>
          </p>
          {SWITCHES.map((s) => {
            const off = data.off.find((x) => x.what === s.what);
            return (
              <section key={s.what} className="card" aria-label={s.label} data-testid={`ops-switch-${s.what}`}>
                <h2>
                  {s.label} <State off={!!off} />
                </h2>
                <p>
                  {off ? "" : "When off: "}
                  {offWhat(s.what)}
                </p>
                {off ? (
                  <Off s={off} onDone={reload} />
                ) : (
                  <Ask
                    op="ops.switch.off"
                    target={s.what}
                    path="/switches/off"
                    body={{ what: s.what }}
                    button={`Switch ${s.what === "ai" ? "AI" : s.label.toLowerCase()} off`}
                    hint={`At once, for every business and person. ${alone ? "You can switch it back on." : "Two people switch it back on."}`}
                    label="Why"
                    send="Switch it off with passkey"
                    done={`${s.label}: off.`}
                    needs="health.manage"
                    onDone={reload}
                  />
                )}
              </section>
            );
          })}
          <Services data={data} onDone={reload} />
          {can("wallet.view") && <Payouts />}
          {data.past.length > 0 && (
            <details>
              <summary>What was off before ({data.past.length})</summary>
              <ul data-testid="ops-switches-past">
                {data.past.map((s) => (
                  <li key={s.id}>
                    <strong>{s.label}</strong>, {when(s.off_at)} to {when(s.on_at ?? s.off_at)}
                    <div>
                      Off by {by(s.off_by)}: {s.reason}
                    </div>
                    <div>
                      On by {by(s.on_by ?? "")}: {s.on_why}
                    </div>
                  </li>
                ))}
              </ul>
            </details>
          )}
        </>
      )}
    </>
  );
}

const by = (actor: string) => actor.replace(/^operator:/, "");
const State = ({ off }: { off: boolean }) => <span className={`badge sf-status ${off ? "danger" : "ok"}`}>{off ? "Off" : "On"}</span>;

/** Payments out, which are stopped and put back on under Wallets. */
function Payouts() {
  const { data, error } = useLoad(() => opsGet<{ holds: PayoutHold[] }>("/money/holds"), []);
  const everyone = data?.holds.filter((h) => !h.tenant) ?? [];
  return (
    <section className="card" aria-label="Payments out" data-testid="ops-switch-payouts">
      <h2>Payments out {data && <State off={everyone.length > 0} />}</h2>
      <ErrorBox error={error} />
      {everyone.map((h) => (
        <p key={h.id}>
          Everyone: {heldWhat(h.scope)} stopped {when(h.held_at)}, by {by(h.held_by)}: {h.reason}
        </p>
      ))}
      <p>
        Stopped and put back on under <Link to="/ops/wallets">Wallets</Link>, by Finance or an Owner.
      </p>
    </section>
  );
}

/** What is off, since when and why, and switching it back on. */
function Off({ s, onDone }: { s: OpsSwitch; onDone: () => void }) {
  const can = useCan();
  return (
    <div className="warning" data-testid="ops-switched-off">
      <p>
        Off since {when(s.off_at)}, by {by(s.off_by)}: {s.reason}
      </p>
      {s.asked ? (
        <p>
          Switching it back on waits for a second person in <Link to="/ops/requests">Requests</Link>.
        </p>
      ) : (
        can("health.manage") && <Two button={`Switch ${s.label === "AI" || s.what === "connector" ? s.label : s.label.toLowerCase()} back on`} kind="switch.on" target={s.id} done={`${s.label}: on again.`} waits="Asked. It comes back on once a second person approves it in Requests." onDone={onDone} />
      )}
    </div>
  );
}

function Services({ data, onDone }: { data: OpsSwitches; onDone: () => void }) {
  const can = useCan();
  const alone = useAlone();
  const [picked, setPicked] = useState("");
  const off = data.off.filter((s) => s.what === "connector");
  const on = data.services.filter((s) => !off.some((x) => x.name === s.connector));
  const asked = on.filter((s) => s.asked);
  const one = on.find((s) => s.connector === picked && !s.asked);
  return (
    <section className="card" aria-label="A connected service" data-testid="ops-switch-connector">
      <h2>A connected service</h2>
      <p>When one is off: {offWhat("connector")}</p>
      <p className="hint">
        <Link to="/ops/services">Connected services</Link> says which fails. {!alone && "Switching one off takes two people, as it stops businesses’ work."}
      </p>
      {off.map((s) => (
        <div key={s.id}>
          <h3>
            {s.label} <State off />
          </h3>
          <Off s={s} onDone={onDone} />
        </div>
      ))}
      {asked.length > 0 && (
        <p>
          Waits for a second person in <Link to="/ops/requests">Requests</Link>: switching off {asked.map((s) => s.name).join(", ")}.
        </p>
      )}
      {can("health.manage") && (
        <>
          <Field label="Which service">
            <select value={one ? picked : ""} onChange={(e) => setPicked(e.target.value)}>
              <option value="">Pick one</option>
              {on
                .filter((s) => !s.asked)
                .map((s) => (
                  <option key={s.connector} value={s.connector}>
                    {s.name}
                  </option>
                ))}
            </select>
          </Field>
          {one && <Two key={picked} danger button={`Switch ${one.name} off`} kind="connector.off" target={one.connector} done={`${one.name}: off.`} waits="Asked. It is off once a second person approves it in Requests." onDone={onDone} />}
        </>
      )}
    </section>
  );
}

/** Asking for what takes two people; a lone Owner does it at once. */
function Two({ button, kind, target, done, waits, danger = false, onDone }: { button: string; kind: string; target: string; done: string; waits: string; danger?: boolean; onDone: () => void }) {
  const alone = useAlone();
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const act = useAction();
  if (!open)
    return (
      <p>
        <button type="button" onClick={() => setOpen(true)}>
          {button}
        </button>
      </p>
    );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      toast(askedWords(await ask(kind, target, reason.trim()), done, waits));
      setOpen(false);
      setReason("");
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label={button}>
      <Field label="Why">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} autoFocus />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className={danger ? "danger" : "primary"} disabled={act.busy || !reason.trim()}>
          {alone ? `${button} with passkey` : "Ask a second person"}
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}
