// Changing a business's trial, plan and limits from its page
// (docs/operator-console.md#plans-trials-and-limits). Each has a reason the
// business can read, and an end; none charges anyone.

import { useState, type FormEvent, type ReactNode } from "react";
import { naira } from "../lib/invoices";
import { toast } from "../toast";
import { ErrorBox, Field, fmtTime, useAction } from "../ui";
import { dayFrom, dayWords, limitName, limitValue, smallRaise } from "./business";
import { useAlone, useCan } from "./can";
import { withStepUp, type PlanSide } from "./client";
import { ask, askedWords } from "./Requests";

type Props = { tenant: string; name: string; side: PlanSide; onDone: () => void };
type Which = "trial" | "free" | "next" | "limit";

export function ChangeCard({ side, ...p }: Props) {
  const can = useCan();
  const [open, setOpen] = useState<Which | "">("");
  const shown: [Which, string][] = [];
  if (side.billing && (side.trial_days ?? 0) > 0 && can("trial.extend")) shown.push(["trial", "Extend its trial"]);
  if (side.billing && can("plan.change")) shown.push(["free", "Give it a plan free"], ["next", "Change its plan"]);
  if (can("limit.raise")) shown.push(["limit", "Raise a limit"]);
  if (shown.length === 0) return null;
  const done = () => {
    setOpen("");
    p.onDone();
  };
  const form = { ...p, side, onDone: done };
  return (
    <section className="card" aria-labelledby="ops-change">
      <h2 id="ops-change">Change its plan or limits</h2>
      <div className="ops-chips" role="group" aria-label="What to change">
        {shown.map(([w, label]) => (
          <button key={w} type="button" aria-expanded={open === w} className={open === w ? "primary" : ""} onClick={() => setOpen(open === w ? "" : w)}>
            {label}
          </button>
        ))}
      </div>
      {open === "trial" && <Trial {...form} />}
      {open === "free" && <Free {...form} />}
      {open === "next" && <Next {...form} />}
      {open === "limit" && <Raise {...form} />}
    </section>
  );
}

/** A change's form: its fields, why, and the button with the passkey. What
 * run answers in words is said instead of done. */
function Change({ label, button, ready, run, done, children, hint }: { label: string; button: string; ready: boolean; run: (reason: string) => Promise<unknown>; done: string; children: ReactNode; hint: string }) {
  const [reason, setReason] = useState("");
  const act = useAction();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const said = await run(reason.trim());
      toast(typeof said === "string" ? said : done);
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label={label}>
      <p className="hint">{hint}</p>
      {children}
      <Field label="Why (the business can read it in its audit log)">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <button type="submit" className="primary" disabled={act.busy || !ready || !reason.trim()}>
        {button}
      </button>
    </form>
  );
}

function Trial({ tenant, side, onDone }: Props) {
  const most = side.trial_days ?? 0;
  const [days, setDays] = useState(String(Math.min(7, most)));
  const n = Number(days);
  return (
    <Change
      label="Extend its trial"
      hint={`Up to ${most} more ${most === 1 ? "day" : "days"}: staff may add 14 to a trial in all. Its owners are emailed.`}
      button="Extend with passkey"
      done="Its trial is longer."
      ready={Number.isInteger(n) && n >= 1 && n <= most}
      run={async (reason) => {
        await withStepUp("ops.plan.trial", `${tenant}/${n}`, `/tenants/${tenant}/trial`, { days: n, reason });
        onDone();
      }}
    >
      <Field label="Days to add">
        <input type="number" inputMode="numeric" min={1} max={most} value={days} onChange={(e) => setDays(e.target.value)} />
      </Field>
    </Change>
  );
}

function PlanField({ side, value, onChange }: { side: PlanSide; value: string; onChange: (id: string) => void }) {
  return (
    <Field label="Plan">
      <select value={value} onChange={(e) => onChange(e.target.value)}>
        <option value="">Choose a plan</option>
        {side.plans.map((p) => (
          <option key={p.id} value={p.id}>
            {p.name}, {naira(p.monthly_kobo)} a month{p.public ? "" : " (not on the website)"}
          </option>
        ))}
      </select>
    </Field>
  );
}

function Day({ value, onChange, label = "Until the end of" }: { value: string; onChange: (day: string) => void; label?: string }) {
  return (
    <Field label={label}>
      <input type="date" value={value} min={dayFrom(0)} max={dayFrom(365)} onChange={(e) => onChange(e.target.value)} />
    </Field>
  );
}

function Free({ tenant, side, onDone }: Props) {
  const [plan, setPlan] = useState("");
  const [until, setUntil] = useState(dayFrom(30));
  return (
    <Change
      label="Give it a plan free"
      hint="It pays nothing until that day, and an unpaid invoice of Taskiem’s to it is dropped. Then it goes back to the plan it had, and pays for that. If its owner has just paid by transfer, wait until that shows. Its owners are emailed."
      button="Give it with passkey"
      done="It has the plan, free until that day."
      ready={!!plan && !!until}
      run={async (reason) => {
        await withStepUp("ops.plan.give", `${tenant}/${plan}/${until}`, `/tenants/${tenant}/plan/free`, { plan, until, reason });
        onDone();
      }}
    >
      <PlanField side={side} value={plan} onChange={setPlan} />
      <Day value={until} onChange={setUntil} />
    </Change>
  );
}

function Next({ tenant, side, onDone }: Props) {
  const [plan, setPlan] = useState("");
  return (
    <Change
      label="Change its plan"
      hint={
        side.given
          ? "It is on a plan free until a day: this is what it pays for after that. Nothing is charged now. Its owners are emailed."
          : "On a trial it changes at once. Otherwise from its next invoice, at the new plan’s price: nothing is charged now. Choose the plan it is on to undo a change that waits. Its owners are emailed."
      }
      button="Change it with passkey"
      done="Its plan is changed."
      ready={!!plan}
      run={async (reason) => {
        await withStepUp("ops.plan.change", `${tenant}/${plan}`, `/tenants/${tenant}/plan/next`, { plan, reason });
        onDone();
      }}
    >
      <PlanField side={side} value={plan} onChange={setPlan} />
    </Change>
  );
}

function Raise({ tenant, side, onDone }: Props) {
  const alone = useAlone();
  const [key, setKey] = useState("");
  const [to, setTo] = useState("");
  const [until, setUntil] = useState(dayFrom(14));
  const limit = side.limits.find((l) => l.key === key);
  const value = to.trim() === "" ? NaN : Number(to.replaceAll(",", ""));
  const more = !!limit && value >= 0 && (value > limit.now || (value === 0 && limit.lift));
  const raised = side.raises.find((x) => x.key === key);
  const small = !limit || !more || !until || smallRaise(limit.now, value, until, side.small);
  return (
    <Change
      label="Raise a limit"
      hint={`It goes back by itself after that day. Up to ${side.small.times} times as much, for ${side.small.days} days at most, takes one person. More takes two: an Engineer or an Owner approves it${alone ? ", but you are the only Owner, so you do it alone" : ""}.`}
      button={small || alone ? "Raise it with passkey" : "Ask with passkey"}
      done="The limit is raised."
      ready={more && !!until}
      run={async (reason) => {
        if (small) await withStepUp("ops.limit.raise", `${tenant}/${key}/${value}/${until}`, `/tenants/${tenant}/limits`, { key, value, until, reason });
        const out = small ? null : await ask("business.limit", `${tenant}/${key}`, reason, { key, value, until });
        onDone();
        return out ? askedWords(out, "The limit is raised.", "Asked. An Engineer or an Owner decides.") : undefined;
      }}
    >
      <Field label="Limit">
        <select value={key} onChange={(e) => (setKey(e.target.value), setTo(""))}>
          <option value="">Choose a limit</option>
          {side.limits
            .filter((l) => l.now > 0 || l.key === "container_minutes_monthly")
            .map((l) => (
              <option key={l.key} value={l.key}>
                {limitName(l.key)}, now {limitValue(l.now, l.what)}
              </option>
            ))}
        </select>
      </Field>
      {limit && <p className="hint">{limit.what}</p>}
      <Field label={limit?.lift ? "Raise it to (0 for no limit)" : "Raise it to"}>
        <input inputMode="decimal" value={to} onChange={(e) => setTo(e.target.value)} placeholder={limit ? String(limit.now * 2) : ""} />
      </Field>
      <Day value={until} onChange={setUntil} />
      {limit && to.trim() !== "" && !more && <p className="hint">It is {limitValue(limit.now, limit.what)} already.</p>}
      {limit && raised && <p className="hint">It is raised to {limitValue(raised.value, limit.what)} now. To set less, end that first.</p>}
      {!small && !alone && <p className="hint">This takes two people, so it is asked for.</p>}
    </Change>
  );
}

/** The limits raised now, each with a way to end it early. */
export function Raises({ tenant, side, onDone }: { tenant: string; side: PlanSide; onDone: () => void }) {
  if (side.raises.length === 0) return null;
  return (
    <ul className="ops-bills" aria-label="Raised until a date">
      {side.raises.map((r) => (
        <OneRaise key={r.id} tenant={tenant} side={side} r={r} onDone={onDone} />
      ))}
    </ul>
  );
}

function OneRaise({ tenant, side, r, onDone }: { tenant: string; side: PlanSide; r: PlanSide["raises"][number]; onDone: () => void }) {
  const can = useCan();
  const [open, setOpen] = useState(false);
  const what = side.limits.find((l) => l.key === r.key)?.what ?? "";
  // It ends as the day after its last one begins.
  const last = dayFrom(0, new Date(new Date(r.until).getTime() - 1));
  return (
    <li>
      <span>
        <strong>{limitName(r.key)}</strong> raised from {limitValue(r.was, what)} to {limitValue(r.value, what)}, until the end of {dayWords(last)}
      </span>
      <span className="hint">
        {r.reason} · {r.raised_by.replace(/^operator:/, "")}, {fmtTime(r.raised_at)}
      </span>
      {can("limit.raise") && (
        <button type="button" className="link" aria-expanded={open} style={{ justifySelf: "start" }} onClick={() => setOpen(!open)}>
          End it now
        </button>
      )}
      {open && (
        <Change
          label={`End the raise of ${limitName(r.key)}`}
          hint={`It goes back to ${limitValue(r.was, what)} at once.`}
          button="End it with passkey"
          done="The limit is back to what it was."
          ready
          run={async (reason) => {
            await withStepUp("ops.limit.end", r.id, `/tenants/${tenant}/limits/${r.id}/end`, { reason });
            onDone();
          }}
        >
          {null}
        </Change>
      )}
    </li>
  );
}
