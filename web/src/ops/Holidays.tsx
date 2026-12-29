// Public holidays (docs/operator-console.md#public-holidays): the days no
// payout is due and support is closed, and adding what the government declares.

import { useState, type FormEvent } from "react";
import { toast } from "../toast";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { opsGet, withStepUp, type OpsHoliday } from "./client";
import { holidayFrom, weekdayOf } from "./everyday";
import { Ask } from "./Remind";

type Answer = { holidays: OpsHoliday[]; today: string; from: string; until: string };

export function Holidays() {
  const { data, error, reload } = useLoad(() => opsGet<Answer>("/holidays"), []);
  const years = data ? [...new Set(data.holidays.map((h) => h.day.slice(0, 4)))] : [];
  return (
    <>
      <h1>Public holidays</h1>
      <p className="hint">Payment companies pay nothing out on these days, so a payout is not called late for one, and Taskiem’s support is closed. Those with a fixed date, and Easter, are here every year. The government announces Eid and any extra day a few days before: add those.</p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && <Add data={data} onDone={reload} />}
      {data &&
        years.map((y) => (
          <section key={y} aria-labelledby={`holidays-${y}`}>
            <h2 id={`holidays-${y}`}>{y}</h2>
            <ul className="card" style={{ listStyle: "none", display: "grid", gap: 12 }}>
              {data.holidays
                .filter((h) => h.day.startsWith(y))
                .map((h) => (
                  <li key={h.day} data-testid="holiday">
                    <strong>{h.name}</strong> {h.day === data.today && <span className="badge sf-status ok">Today</span>}
                    <div className="hint">
                      {weekdayOf(h.day)}. {holidayFrom(h) && `${holidayFrom(h)}.`}
                    </div>
                    {h.from === "staff" && (
                      <Ask
                        op="ops.holiday.remove"
                        target={h.day}
                        path={`/holidays/${h.day}/remove`}
                        button="Take it off"
                        hint="It is a working day again: payouts due before it can be late, and support is open."
                        label="Why"
                        send="Take it off with passkey"
                        done="Taken off."
                        needs="holidays"
                        onDone={reload}
                      />
                    )}
                  </li>
                ))}
            </ul>
          </section>
        ))}
    </>
  );
}

function Add({ data, onDone }: { data: Answer; onDone: () => void }) {
  const [day, setDay] = useState("");
  const [name, setName] = useState("");
  const act = useAction();
  const had = data.holidays.find((h) => h.day === day);
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      await withStepUp("ops.holiday.add", day, `/holidays/${day}/add`, { name: name.trim() });
      toast(`${weekdayOf(day)} is a holiday.`);
      setDay("");
      setName("");
      onDone();
    }, false);
  };
  return (
    <form className="card" onSubmit={submit} aria-label="Add a holiday">
      <h2>Add a holiday</h2>
      <div className="row">
        <Field label="Day">
          <input type="date" value={day} min={data.from} max={data.until} onChange={(e) => setDay(e.target.value)} required />
        </Field>
        <Field label="Which holiday">
          <input value={name} onChange={(e) => setName(e.target.value)} maxLength={60} placeholder="Eid al-Fitr" />
        </Field>
      </div>
      {had && (
        <p className="hint">
          {weekdayOf(had.day)} is on the list already: {had.name}.
        </p>
      )}
      <p className="hint">Support cases that are open already keep the time they were given.</p>
      <ErrorBox error={act.error} />
      <button type="submit" className="primary" disabled={act.busy || !day || !!had || name.trim().length < 2}>
        Add it with passkey
      </button>
    </form>
  );
}
