// Stopping a business: suspending it, or closing it for good
// (docs/operator-console.md#close-a-business).

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { toast } from "../toast";
import { ErrorBox, Field, fmtTime, useAction, useLoad } from "../ui";
import { useAlone, useCan } from "./can";
import { opsGet, type BusinessClosing } from "./client";
import { ask, askedWords, SuspendCard } from "./Requests";

const by = (actor: string) => actor.replace(/^operator:/, "");

/** How a closing stands, in words. */
export function closingWords(c: BusinessClosing): string {
  if (c.reopened_at) return `Opened again ${fmtTime(c.reopened_at)} by ${by(c.reopened_by ?? "")}: “${c.reopened_why}”`;
  if (c.removed_at) return `Its data was removed ${fmtTime(c.removed_at)}. Its money records stay, with no customer’s name or number readable in them.`;
  if (c.held) return `Its data was to be removed ${fmtTime(c.remove_at)}, and waits: ${c.held}. Taskiem tries again by itself.`;
  if (c.started_at) return "Its data is being removed now.";
  return `Its data is removed on ${fmtTime(c.remove_at)}. Until then it can be opened again.`;
}

export function StopCards({ tenant, name, status, personal, onDone }: { tenant: string; name: string; status: string; personal: boolean; onDone: () => void }) {
  const { data, error, reload } = useLoad(() => (personal ? Promise.resolve({ closings: [], asked: "" }) : opsGet<{ closings: BusinessClosing[]; asked: string }>(`/tenants/${tenant}/closing`)), [tenant, status]);
  if (error) return <ErrorBox error={error} />;
  if (!data) return null;
  const now = data.closings.find((c) => !c.reopened_at);
  const last = data.closings.find((c) => c !== now);
  const done = () => {
    reload();
    onDone();
  };
  return (
    <div className="ops-stop">
      {!now && <SuspendCard tenant={tenant} name={name} status={status} onDone={onDone} />}
      {!personal && (
        <section className="card" style={{ marginTop: 20 }} aria-labelledby="ops-closing" data-testid="ops-closing">
          <h2 id="ops-closing" style={{ marginTop: 0 }}>
            {now ? "Closed" : "Close this business"}
          </h2>
          {now && (
            <>
              <p>{closingWords(now)}</p>
              <p className="hint">
                Closed by {by(now.closed_by)}, {fmtTime(now.closed_at)}: “{now.reason}”
              </p>
            </>
          )}
          {data.asked ? (
            <p>
              {data.asked === "close" ? "Closing it" : "Opening it again"} waits for an Owner in <Link to="/ops/requests">Requests</Link>.
            </p>
          ) : (
            !now?.started_at && <AskClose tenant={tenant} name={name} again={!!now} onDone={done} />
          )}
          {last && <p className="hint">Closed before, {fmtTime(last.closed_at)}. {closingWords(last)}</p>}
        </section>
      )}
    </div>
  );
}

function AskClose({ tenant, name, again, onDone }: { tenant: string; name: string; again: boolean; onDone: () => void }) {
  const can = useCan();
  const alone = useAlone();
  const [reason, setReason] = useState("");
  const act = useAction();
  if (!can("business.suspend.ask")) return <p className="hint">{again ? "Support or Finance asks to open it again, and an Owner decides." : "Support or Finance asks for it, and an Owner decides."}</p>;
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (alone && !confirm(again ? `Open ${name} again?` : `Close ${name}?`)) return;
    void act.run(async () => {
      const out = await ask(again ? "business.reopen" : "business.close", tenant, reason.trim());
      toast(askedWords(out, again ? "Open again. Its owners and admins are told." : "Closed. Its owners and admins are told.", "Asked. An Owner decides in Requests."));
      setReason("");
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label={again ? "Open it again" : "Close it"}>
      <p className="hint">
        {again
          ? "People can sign in again, and it is as they left it. What was due while it was closed did not happen."
          : "For a business that has ended. It stops at once, and its owners and admins are told. After 30 days everything in it is removed for good but its money records. Not while its wallet holds money: it is withdrawn first."}
      </p>
      <Field label="Why (the business can read it in its audit log)">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <button type="submit" className={again ? "primary" : "danger"} disabled={act.busy || !reason.trim()}>
        {alone ? (again ? "Open it again with passkey" : "Close it with passkey") : "Ask an Owner"}
      </button>
    </form>
  );
}
