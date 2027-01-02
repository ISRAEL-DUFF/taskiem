import { useState, type FormEvent, type ReactNode } from "react";
import { Link } from "react-router-dom";
import { get } from "../api";
import { Icon } from "../icons";
import { commandNameFrom, problemsAt, type AppDoc, type AppDocCommand, type BizApp } from "../lib/appmaker";
import { ordinal, planAgreement, planFirst, planLine, WEEKDAYS, type AppPlan, type BizRepeats } from "../lib/apprepeat";
import { lagosDay } from "../lib/bookings";
import { naira, toKobo } from "../lib/invoices";
import { useLeaveWarning } from "../lib/leave";
import { Field, useLoad } from "../ui";
import { PlanStands, WhoPays } from "./AppRepeats";
import { AgreeAsked } from "./BizAppRepeat";
import { useConfirm } from "./ConfirmSheet";

// Your app › Repeated payments (docs/spec/business-apps.md §14.5): what a
// company's people may agree to pay again and again. The company chooses who
// starts each payment, the amount, how often, for how long and on which day,
// beside what a person would see; and below, who agreed.

type Save = (d: AppDoc) => Promise<boolean>;
const UNSAVED = "Leave without saving? Your unsaved changes will be lost.";

export function PlansTab({ a, d, save, busy, locked, onTouched, onClean }: { a: BizApp; d: AppDoc; save: Save; busy: boolean; locked: boolean; onTouched: () => void; onClean: () => void }) {
  /** The one open: its place, or -1 for a new one. */
  const [open, setOpen] = useState<number>();
  const plans = d.plans ?? [];
  const pays = useLoad(() => get<BizRepeats>("/v1/app/agreements?status=unpaid"), []).data?.plans ?? [];
  // One no longer offered, that people still pay.
  const gone = pays.filter((p) => !plans.some((x) => x.name === p.plan));
  if (open !== undefined)
    return (
      <PlanForm
        a={a}
        d={d}
        at={open}
        save={save}
        busy={busy}
        locked={locked}
        onTouched={onTouched}
        onClose={() => {
          onClean();
          setOpen(undefined);
        }}
      />
    );
  return (
    <>
      <p>People agree once, with their Taskiem PIN, and each payment then comes to your wallet by itself. They can skip one or stop at any time, and we tell your system. A loan is never paid back this way.</p>
      {!d.pays && (
        <p className="notice">
          Your app does not take payments yet. Turn on “People can pay us in it” under <Link to="?tab=connection">Connection</Link> first.
        </p>
      )}
      <div className="rp-top">
        <h2 id="rp-plans-h">Plans</h2>
        {!locked && d.pays && plans.length < 12 && (
          <button type="button" onClick={() => setOpen(-1)}>
            New plan
          </button>
        )}
      </div>
      {plans.length + gone.length === 0 && <p className="hint">None yet. Make one, and give it a word people type to join.</p>}
      <ul className="rp-plans" aria-labelledby="rp-plans-h">
        {plans.map((p, i) => {
          const faults = problemsAt(a.problems, `/plans/${i}`);
          return (
            <li key={p.name} data-testid="app-plan">
              <button type="button" className="rp-plan" onClick={() => setOpen(i)}>
                <strong>{p.for || p.name}</strong>
                <span className="rp-sub">{planLine(p)}</span>
                {faults.length > 0 && <span className="am-chip bad">To put right</span>}
              </button>
              <PlanStands p={pays.find((x) => x.plan === p.name)} of={p.for || p.name} can={!!a.can_answer} />
              {faults.map((f, n) => (
                <p key={n} className="am-problems one">
                  {f.message}
                </p>
              ))}
            </li>
          );
        })}
        {gone.map((p) => (
          <li key={p.plan}>
            <span className="rp-plan">
              <strong>{p.for}</strong>
              <span className="rp-sub">{p.amount_kobo ? `${naira(p.amount_kobo)} a ${p.every} · ` : ""}not offered any more</span>
            </span>
            <PlanStands p={p} of={p.for} can={!!a.can_answer} />
          </li>
        ))}
      </ul>
      <WhoPays can={!!a.can_answer} />
    </>
  );
}

/** One of two: a card with what it means, ticked when chosen. */
function Two({ legend, name, on, onPick, locked, of }: { legend: string; name: string; on: string; onPick: (v: string) => void; locked: boolean; of: { value: string; title: string; line: ReactNode }[] }) {
  return (
    <fieldset className="am-two-ways" disabled={locked}>
      <legend>{legend}</legend>
      {of.map((x) => (
        <label key={x.value}>
          <input type="radio" className="sr-only" name={name} value={x.value} checked={on === x.value} onChange={() => onPick(x.value)} />
          <span>
            <strong>{x.title}</strong>
            <span className="ba-row-sub">{x.line}</span>
          </span>
          {on === x.value && <Icon name="check" />}
        </label>
      ))}
    </fieldset>
  );
}

/** A name for a plan, not one that is taken. */
function planName(words: string, taken: string[]): string {
  const base = commandNameFrom(words).slice(0, 20) || "plan";
  let name = base.length < 2 ? "plan" : base;
  for (let i = 2; taken.includes(name); i++) name = `${base}-${i}`;
  return name;
}

function PlanForm({ a, d, at, save, busy, locked, onTouched, onClose }: { a: BizApp; d: AppDoc; at: number; save: Save; busy: boolean; locked: boolean; onTouched: () => void; onClose: () => void }) {
  const was = d.plans?.[at];
  const [p, setP] = useState<AppPlan>(was ?? { name: "", for: "", by: "date", every: "month", months: 12 });
  const [amount, setAmount] = useState(was?.amount_kobo ? String(was.amount_kobo / 100) : "");
  const [first, setFirst] = useState(was?.first_kobo ? String(was.first_kobo / 100) : "");
  const offers = d.commands.find((c) => was && c.plan === was.name);
  const [word, setWord] = useState(offers?.name ?? (was ? "" : "join"));
  const [touched, setTouched] = useState(false);
  useLeaveWarning(touched);
  const sure = useConfirm();
  const ask = p.by === "ask";
  const kobo = toKobo(amount);
  const firstKobo = first.trim() ? toKobo(first) : undefined;
  const set = (x: Partial<AppPlan>) => setP((o) => ({ ...o, ...x }));
  const plan: AppPlan = { ...p, for: p.for?.trim(), amount_kobo: kobo, day: p.day || undefined, first: !ask && p.day ? (p.first ?? "full") : undefined, first_kobo: firstKobo };
  const day = lagosDay(new Date().toISOString());
  const badFirst = first.trim() !== "" && !(firstKobo && firstKobo > 0);
  const good = !!kobo && kobo > 0 && !!plan.for && !badFirst;
  const taken = d.commands.find((c) => c.name === word && c !== offers);
  const close = () => (touched && !window.confirm(UNSAVED) ? undefined : onClose());
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (taken) return;
    const plans = [...(d.plans ?? [])];
    const name = was?.name ?? planName(plan.for ?? "", plans.map((x) => x.name));
    const next = { ...plan, name };
    if (was) plans[at] = next;
    else plans.push(next);
    const command: AppDocCommand = { title: plan.for, about: planLine(next), ...offers, name: word, plan: name };
    if (offers && offers.about === (was && planLine(was))) command.about = planLine(next);
    const commands = offers ? d.commands.flatMap((c) => (c !== offers ? [c] : word ? [command] : [])) : word ? [...d.commands, command] : d.commands;
    void save({ ...d, plans, commands }).then((ok) => ok && onClose());
  };
  const remove = async () => {
    if (!was) return;
    const yes = await sure.confirm({ title: `Remove ${was.for || "this"}?`, body: "People who agreed to it go on as they agreed. Nobody new can join once you publish.", ok: "Remove", danger: true });
    if (yes) void save({ ...d, plans: (d.plans ?? []).filter((_, i) => i !== at), commands: d.commands.filter((c) => c.plan !== was.name) }).then((ok) => ok && onClose());
  };
  const money = (k: number) => `Joining today pays ${naira(k)}.`;
  const unit = p.every === "week" ? "week" : p.every === "term" ? "term" : "month";
  return (
    <div className="am-two">
      {sure.node}
      <form className="am-form am-plan" onSubmit={submit} onChange={() => (setTouched(true), onTouched())}>
        <button type="button" className="link am-back" onClick={close}>
          Back to Repeated payments
        </button>
        <div className="am-plan-top">
          <div>
            <h2>{plan.for || "A new repeated payment"}</h2>
            <p className="hint">Repeated payment, in your app</p>
          </div>
          <button className="primary" disabled={busy || locked || !good || !!taken} data-testid="app-plan-save">
            {busy ? "Saving…" : "Save"}
          </button>
        </div>
        {problemsAt(a.problems, `/plans/${at}`).map((x, i) => (
          <p key={i} className="am-problems one">
            {x.message}
          </p>
        ))}
        <Field label="What it is for" hint="As people read it.">
          <input required maxLength={40} placeholder="Monthly plan" disabled={locked} value={p.for ?? ""} onChange={(e) => set({ for: e.target.value })} />
        </Field>
        <Two
          legend="Who starts each payment?"
          name="plan-by"
          on={p.by ?? ""}
          locked={locked}
          onPick={(by) => {
            // What only the other way has goes with it: nothing is kept that
            // this form does not show.
            set({ by, first: undefined, ...(by === "ask" ? { day: undefined } : {}) });
            setFirst("");
          }}
          of={[
            { value: "date", title: "Taskiem, on a fixed date", line: "The same amount every time. Your system does nothing." },
            { value: "ask", title: "Your system asks", line: "The amount can change, up to a most the person agrees to." },
          ]}
        />
        <div className="am-three">
          <Field label={ask ? "The most, in naira" : "How much, in naira"}>
            <input required inputMode="decimal" autoComplete="off" disabled={locked} value={amount} placeholder="15,000" onChange={(e) => setAmount(e.target.value)} />
          </Field>
          <Field label="How often">
            <select value={p.every} disabled={locked} onChange={(e) => set({ every: e.target.value, ...(e.target.value === "term" ? { months: Math.ceil((p.months ?? 12) / 3) * 3 } : {}), day: p.day && e.target.value !== "week" && p.every !== "week" ? p.day : p.day ? 1 : undefined })}>
              <option value="week">Every week</option>
              <option value="month">Every month</option>
              <option value="term">Every term (3 months)</option>
            </select>
          </Field>
          <Field label="For how long">
            <select value={p.months} disabled={locked} onChange={(e) => set({ months: Number(e.target.value) })}>
              {Array.from({ length: 12 }, (_, i) => i + 1)
                .filter((n) => p.every !== "term" || n % 3 === 0 || n === p.months)
                .map((n) => (
                  <option key={n} value={n}>
                    {n === 1 ? "1 month" : `${n} months`}
                  </option>
                ))}
            </select>
          </Field>
        </div>
        {ask ? (
          <>
            <Field label="First payment, in naira (optional)" hint="Paid as they agree. Leave it empty to take nothing until your system asks.">
              <input inputMode="decimal" autoComplete="off" disabled={locked} value={first} onChange={(e) => setFirst(e.target.value)} aria-invalid={badFirst} aria-describedby={badFirst ? "plan-first-wrong" : undefined} />
            </Field>
            {badFirst && (
              <p className="am-problems one" id="plan-first-wrong" role="alert">
                Write an amount, like 5,000, or leave it empty.
              </p>
            )}
            <p className="hint">
              Your system asks for each one, at most one a {unit}. <Link to="/app/developers">How it asks</Link>
            </p>
          </>
        ) : (
          <>
            <Two
              legend="Which day?"
              name="plan-day"
              on={p.day ? "same" : "joined"}
              locked={locked}
              onPick={(v) => set({ day: v === "same" ? 1 : undefined })}
              of={[
                { value: "joined", title: "The day they joined", line: `Everyone gets a full ${unit} for the full price.` },
                { value: "same", title: "The same day for everyone", line: p.every === "week" ? `Every ${WEEKDAYS[(p.day || 1) - 1]}.` : `The ${ordinal(p.day || 1)} of every ${unit}.` },
              ]}
            />
            {!!p.day && (
              <>
                <Field label="The day" hint={p.every !== "week" && p.day > 28 ? "In a shorter month, its last day." : undefined}>
                  <select value={p.day} disabled={locked} onChange={(e) => set({ day: Number(e.target.value) })}>
                    {p.every === "week"
                      ? WEEKDAYS.map((w, i) => (
                          <option key={w} value={i + 1}>
                            {w}
                          </option>
                        ))
                      : Array.from({ length: 31 }, (_, i) => (
                          <option key={i} value={i + 1}>
                            The {ordinal(i + 1)}
                          </option>
                        ))}
                  </select>
                </Field>
                <Two
                  legend="First payment"
                  name="plan-first"
                  on={p.first ?? "full"}
                  locked={locked}
                  onPick={(v) => set({ first: v })}
                  of={[
                    { value: "days_left", title: "Only the days left", line: kobo ? money(planFirst({ ...plan, first: "days_left" }, day)) : "They pay less until the day for everyone." },
                    { value: "full", title: "The full price", line: kobo ? money(kobo) : "They pay all of it, whatever the day." },
                  ]}
                />
              </>
            )}
          </>
        )}
        <Field label="The word people type for it (optional)" hint={taken ? "Another of your commands has this word. Choose another." : word ? `/${d.handle} ${word}` : "Without one, only your own system or a workflow can offer it."}>
          <input maxLength={24} autoCapitalize="none" spellCheck={false} disabled={locked} value={word} onChange={(e) => setWord(e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, ""))} />
        </Field>
        {was && !locked && (
          <div className="row-actions">
            <button type="button" className="danger" disabled={busy} onClick={() => void remove()}>
              Remove
            </button>
          </div>
        )}
      </form>
      <aside className="am-try" aria-labelledby="am-plan-h">
        <h2 id="am-plan-h">What someone joining today sees</h2>
        {good ? (
          <>
            <div className="am-wall">
              {word && (
                <p className="am-typed">
                  /{d.handle} {word}
                </p>
              )}
              <article className="tk-approval tk-slip ba-card" data-testid="app-plan-seen">
                <AgreeAsked g={planAgreement(plan, { handle: d.handle, name: d.name, colour: d.colour }, day)} day={day} />
                <div className="tk-slip-acts" aria-hidden="true">
                  <span className="tk-slip-act quiet">Not now</span>
                  <span className="tk-slip-act">Agree</span>
                </div>
              </article>
            </div>
            <p className="hint">They agree once with their Taskiem PIN.</p>
          </>
        ) : (
          <p className="hint">Write what it is for and how much to see it here.</p>
        )}
      </aside>
    </div>
  );
}
