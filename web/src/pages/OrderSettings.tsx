// Orders settings (docs/spec/busy-day.md, phase 3; the drawing's "7 · Orders
// settings"), reached from the Orders page: auto-accept for each place, the
// stages the business uses between accepting and done and what it calls
// them, and when its day ends and how long an idle order stays someone's.
// Every change is saved at once; a refused one is put back with the
// server's words.
import { Fragment, useId, useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { get, put } from "../api";
import { useAuth } from "../auth";
import {
  SETTINGS_PATH,
  STAGE_ROWS,
  autoAcceptLine,
  autoAcceptNotice,
  autoAcceptTitle,
  changedFields,
  dayEndOptions,
  idleOptions,
  nameOk,
  placePath,
  savedNotice,
  stageLine,
  type OrderPlace,
  type OrderSettings,
  type OrderSettingsView,
} from "../lib/orderSettings";
import { ErrorBox, Field, Items, PageHeader, Row, Skeleton, useLoad } from "../ui";

export function OrderSettingsPage() {
  const { can } = useAuth();
  return (
    <>
      <p className="crumbs">
        <Link to="/orders" aria-label="Back to Orders">
          Orders
        </Link>
      </p>
      <PageHeader title="Orders settings" description="How your orders come in and move along. Changes are saved at once." />
      {can("storefront.manage") ? (
        <Settings />
      ) : (
        <p className="hint" data-testid="os-cannot">
          Only an owner or a manager can change how orders are worked.
        </p>
      )}
    </>
  );
}

function Settings() {
  const r = useLoad(() => get<OrderSettingsView>(SETTINGS_PATH), []);
  const [notice, setNotice] = useState("");
  if (r.error) return <ErrorBox error={r.error} />;
  if (!r.data) return <Skeleton rows={6} label="Loading your orders settings…" />;
  return (
    <div className="os" data-testid="order-settings">
      <div role="status" aria-live="polite">
        {notice && (
          <div className="notice" data-testid="os-notice">
            {notice}
          </div>
        )}
      </div>
      <AutoAccept start={r.data.places ?? []} onNotice={setNotice} />
      <Working start={r.data.settings} onNotice={setNotice} />
    </div>
  );
}

/** Auto-accept: one row for the business, or one for each place. */
function AutoAccept({ start, onNotice }: { start: OrderPlace[]; onNotice: (s: string) => void }) {
  const [places, setPlaces] = useState(start);
  const [busy, setBusy] = useState<string | null>(null);
  const [error, setError] = useState<unknown>();
  const base = useId();
  const flip = async (p: OrderPlace, on: boolean) => {
    const was = places;
    const title = autoAcceptTitle(p, places.length);
    setBusy(p.id);
    setError(undefined);
    // Shown at once; put back when the server refuses.
    setPlaces((list) => list.map((x) => (x.id === p.id ? { ...x, auto_accept: on } : x)));
    try {
      const got = await put<{ places: OrderPlace[] }>(placePath(p.id), { auto_accept: on });
      if (got?.places) setPlaces(got.places);
      onNotice(autoAcceptNotice(on, title, places.length));
    } catch (e) {
      setPlaces(was);
      setError(e);
      onNotice("");
    } finally {
      setBusy(null);
    }
  };
  return (
    <section className="card" aria-labelledby={`${base}-h`} data-testid="os-auto">
      <h2 id={`${base}-h`}>Auto-accept</h2>
      <p className="hint">Accepted by itself: the customer is told and sent how to pay, as when you press Accept.</p>
      {places.length === 0 ? (
        <p className="hint">Your places show here once your shop takes orders.</p>
      ) : (
        <Items label="Auto-accept">
          {places.map((p, i) => {
            const on = p.auto_accept === true;
            const title = autoAcceptTitle(p, places.length);
            return (
              <Row
                key={p.id}
                icon="bolt"
                tone={on ? "ok" : undefined}
                title={<span id={`${base}-t${i}`}>{title}</span>}
                side={
                  <input
                    type="checkbox"
                    role="switch"
                    className="tk-switch"
                    aria-labelledby={`${base}-t${i}`}
                    aria-describedby={`${base}-s${i}`}
                    checked={on}
                    disabled={busy !== null}
                    onChange={(e) => void flip(p, e.target.checked)}
                    data-testid="os-auto-switch"
                  />
                }
                sub={
                  <span className="sub" id={`${base}-s${i}`}>
                    {autoAcceptLine(on)}
                    {places.length > 1 && p.address && <span className="block">{p.address}</span>}
                  </span>
                }
                testid="os-auto-row"
              />
            );
          })}
        </Items>
      )}
      <ErrorBox error={error} />
    </section>
  );
}

type Section = "stages" | "day";

/** The stages and the day: both saved with PUT /v1/order-settings. */
function Working({ start, onNotice }: { start: OrderSettings; onNotice: (s: string) => void }) {
  const [s, setS] = useState(start);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<{ where: Section; e: unknown } | null>(null);
  const [typed, setTyped] = useState<Record<string, string>>({});
  const base = useId();

  const save = async (where: Section, patch: Partial<OrderSettings>) => {
    const changed = changedFields(s, patch);
    if (Object.keys(changed).length === 0) return;
    const was = s;
    setBusy(true);
    setError(null);
    setS({ ...s, ...changed });
    try {
      const got = await put<OrderSettingsView>(SETTINGS_PATH, changed);
      const now = got?.settings ?? { ...was, ...changed };
      setS(now);
      setTyped((t) => Object.fromEntries(Object.entries(t).filter(([k]) => !(k in changed))));
      onNotice(savedNotice(changed, now));
    } catch (e) {
      setS(was);
      setError({ where, e });
      onNotice("");
    } finally {
      setBusy(false);
    }
  };

  const nameOf = (k: "working_name" | "working2_name" | "ready_name" | "on_the_way_name") => typed[k] ?? s[k] ?? "";
  const rename = (k: "working_name" | "working2_name" | "ready_name" | "on_the_way_name", mayBeEmpty: boolean) => (e: FormEvent) => {
    e.preventDefault();
    if (!nameOk(nameOf(k), mayBeEmpty)) return;
    void save("stages", { [k]: nameOf(k) });
  };

  return (
    <>
      <section className="card" aria-labelledby={`${base}-st`} data-testid="os-stages">
        <h2 id={`${base}-st`}>Stages you use</h2>
        <p className="hint">Between accepting an order and done. Use at least one; name them as your team says them.</p>
        <Items label="Stages you use">
          {STAGE_ROWS.map((st) => {
            const on = s[st.on];
            const name = s[st.name] || st.fallback;
            const typedName = nameOf(st.name);
            const tid = `${base}-${st.on}`;
            return (
              <Fragment key={st.on}>
                <Row
                  icon="orders"
                  tone={on ? undefined : "muted"}
                  title={<span id={`${tid}-t`}>{name}</span>}
                  side={
                    <input
                      type="checkbox"
                      role="switch"
                      className="tk-switch"
                      aria-labelledby={`${tid}-t`}
                      aria-describedby={`${tid}-s`}
                      checked={on}
                      disabled={busy}
                      onChange={(e) => void save("stages", { [st.on]: e.target.checked })}
                      data-testid={`os-${st.on}`}
                    />
                  }
                  sub={
                    <span className="sub" id={`${tid}-s`}>
                      {stageLine(on, st.line)}
                    </span>
                  }
                  testid="os-stage"
                  attrs={{ "data-stage": st.on }}
                >
                  {on && (
                    <form className="os-name" onSubmit={rename(st.name, false)}>
                      <Field label={`What you call ${name}`}>
                        <input
                          value={typedName}
                          maxLength={30}
                          onChange={(e) => setTyped((t) => ({ ...t, [st.name]: e.target.value }))}
                          data-testid={`os-${st.name}`}
                        />
                      </Field>
                      <button type="submit" disabled={busy || !nameOk(typedName) || typedName.trim() === s[st.name]}>
                        Save<span className="sr-only"> the name of {name}</span>
                      </button>
                    </form>
                  )}
                </Row>
                {st.on === "working_on" && on && (
                  <Row
                    icon="plus"
                    title="Second step"
                    sub={
                      <span className="sub">
                        {s.working2_name ? `After ${s.working_name}: ${s.working2_name}. Empty its name to stop using it.` : `None: after ${s.working_name}, orders go on. Name one to add it.`}
                      </span>
                    }
                    testid="os-stage"
                    attrs={{ "data-stage": "working2" }}
                  >
                    <form className="os-name" onSubmit={rename("working2_name", true)}>
                      <Field label="Second step's name">
                        <input
                          value={nameOf("working2_name")}
                          maxLength={30}
                          onChange={(e) => setTyped((t) => ({ ...t, working2_name: e.target.value }))}
                          data-testid="os-working2_name"
                        />
                      </Field>
                      <button
                        type="submit"
                        disabled={busy || !nameOk(nameOf("working2_name"), true) || nameOf("working2_name").trim() === (s.working2_name ?? "")}
                      >
                        Save<span className="sr-only"> the second step</span>
                      </button>
                    </form>
                  </Row>
                )}
              </Fragment>
            );
          })}
        </Items>
        {error?.where === "stages" && <ErrorBox error={error.e} />}
      </section>

      <section className="card" aria-labelledby={`${base}-day`} data-testid="os-day">
        <h2 id={`${base}-day`}>Your day</h2>
        <div className="os-day">
          <Field label="The day ends at" hint="Orders after this count for the next day.">
            <select value={s.day_end} disabled={busy} onChange={(e) => void save("day", { day_end: e.target.value })} data-testid="os-day-end">
              {dayEndOptions(s.day_end).map((o) => (
                <option key={o.value} value={o.value}>
                  {o.label}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Let go of an order after" hint="An order someone is on, left alone this long, goes back to everyone.">
            <select
              value={s.take_idle_minutes}
              disabled={busy}
              onChange={(e) => void save("day", { take_idle_minutes: Number(e.target.value) })}
              data-testid="os-idle"
            >
              {idleOptions(s.take_idle_minutes).map((o) => (
                <option key={o.value} value={o.value}>
                  {o.label}
                </option>
              ))}
            </select>
          </Field>
        </div>
        {error?.where === "day" && <ErrorBox error={error.e} />}
      </section>
    </>
  );
}

