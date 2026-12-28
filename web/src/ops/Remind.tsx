// Asking a business to do something only it may do: a refund, an approval, a
// connection (docs/operator-console.md#find-an-order). Once a day at most.

import { useState, type FormEvent } from "react";
import { toast } from "../toast";
import { ErrorBox, Field, useAction } from "../ui";
import { useCan } from "./can";
import { withStepUp } from "./client";
import { mayAsk, when } from "./work";

type Props = { op: string; target: string; path: string; hint: string; askedAt: string | null; onDone: () => void; button?: string };

export function Remind({ op, target, path, hint, askedAt, onDone, button = "Remind the business" }: Props) {
  const can = useCan();
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const act = useAction();
  if (askedAt && !mayAsk(askedAt)) return <p className="hint">Reminded {when(askedAt)}. It can be reminded again a day later.</p>;
  if (!can("work.help")) return askedAt ? <p className="hint">Reminded {when(askedAt)}.</p> : null;
  if (!open)
    return (
      <p>
        <button type="button" onClick={() => setOpen(true)}>
          {button}
        </button>{" "}
        {askedAt && <span className="hint">Last reminded {when(askedAt)}.</span>}
      </p>
    );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      await withStepUp(op, target, path, { reason: reason.trim() });
      toast("The business is reminded.");
      setOpen(false);
      onDone();
    }, false);
  };
  return (
    <form className="card" onSubmit={submit} aria-label={button}>
      <p className="hint">{hint}</p>
      <Field label="Why (the business can read it in its audit log)">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} autoFocus />
      </Field>
      <ErrorBox error={act.error} />
      <button type="submit" className="primary" disabled={act.busy || !reason.trim()}>
        Remind with passkey
      </button>
    </form>
  );
}
