// The first page of the console: what waits for the person looking, and how
// the platform is doing (docs/operator-console.md#home).

import { useEffect, useRef, useState } from "react";
import { Link, matchPath, useSearchParams } from "react-router-dom";
import { EmptyState, ErrorBox, fmtTime, useLoad } from "../ui";
import { useCan } from "./can";
import { opsGet } from "./client";
import { change, DAILY, dayWords, full, LEVELS, MEASURES, needWords, short, split, type HomeTotals, type Need } from "./home";
import { PAGES } from "./menu";

export function Home() {
  return (
    <>
      <h1>Home</h1>
      <Needs />
      <Totals />
    </>
  );
}

/** Reads again when someone comes back to the page after five minutes. Not
 * on a clock: each view is kept in the platform's record. */
function useAgain(reload: () => void) {
  const at = useRef(Date.now());
  useEffect(() => {
    const back = () => {
      if (document.visibilityState !== "visible" || Date.now() - at.current < 5 * 60_000) return;
      at.current = Date.now();
      reload();
    };
    document.addEventListener("visibilitychange", back);
    return () => document.removeEventListener("visibilitychange", back);
  }, [reload]);
}

function Needs() {
  const { data, error, reload } = useLoad(() => opsGet<{ needs: Need[] }>("/home/needs"), []);
  useAgain(reload);
  const can = useCan();
  // A count may be for someone whose role does not open its list.
  const link = (to: string | undefined) => (to && PAGES.some((p) => matchPath(p.path, to.split("?")[0] ?? "") && p.needs.some(can)) ? to : undefined);
  return (
    <section aria-labelledby="needs">
      <h2 id="needs">Needs you</h2>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data?.needs.length === 0 && <EmptyState icon="check">Nothing waits for you.</EmptyState>}
      {data && data.needs.length > 0 && (
        <ul className="ops-needs card">
          {data.needs.map((n) => {
            const w = needWords(n);
            const to = link(w.to);
            return (
              <li key={n.key}>
                {to ? <Link to={to}>{w.text}</Link> : <span>{w.text}</span>}
                {(n.oldest || w.hint) && (
                  <span className="hint">
                    {n.oldest && `The oldest is from ${fmtTime(n.oldest)}. `}
                    {w.hint}
                  </span>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}

function Totals() {
  const [params, setParams] = useSearchParams();
  const days = params.get("days") === "7" ? 7 : 30;
  const { data, error, reload } = useLoad(() => opsGet<HomeTotals>(`/home/totals?days=${days}`), [days]);
  useAgain(reload);
  return (
    <section aria-labelledby="totals">
      <div className="ops-head" style={{ marginTop: 28 }}>
        <h2 id="totals" style={{ margin: 0 }}>
          How Taskiem is doing
        </h2>
        <div className="ops-head" role="group" aria-label="Period">
          {[7, 30].map((d) => (
            <button key={d} type="button" aria-pressed={d === days} className={d === days ? "primary" : ""} onClick={() => setParams(d === 30 ? {} : { days: String(d) }, { replace: true })}>
              {d} days
            </button>
          ))}
        </div>
      </div>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && !data.counted_at && <EmptyState icon="activity">Nothing is counted yet. The first figures come within an hour of the server starting.</EmptyState>}
      {data?.counted_at && <Counted t={data} countedAt={data.counted_at} />}
    </section>
  );
}

function Counted({ t, countedAt }: { t: HomeTotals; countedAt: string }) {
  const now = t.levels;
  const suspended = now?.businesses_suspended ?? 0;
  return (
    <>
      <p className="hint">
        {dayWords(t.from)} to {dayWords(t.to)}, against the {t.days} days before. Counted {fmtTime(countedAt)}.
      </p>
      {t.late && <p className="notice">These figures are old: they are counted every hour, and have not been since {fmtTime(countedAt)}.</p>}
      {t.missed > 0 && (
        <p className="notice">
          {t.missed === 1 ? "1 business or money space" : `${full(t.missed)} businesses or money spaces`} could not be read at the last count and {t.missed === 1 ? "is" : "are"} left out.
        </p>
      )}
      {now && (
        <div className="stats">
          {LEVELS.map((l) => (
            <div key={l.key} className="stat">
              <span className="stat-label">{l.name}</span>
              <span className="stat-value">{short(now[l.key] ?? 0)}</span>
              <span className="stat-hint">{change(now[l.key] ?? 0, t.levels_then ? (t.levels_then[l.key] ?? 0) : undefined)}</span>
              {l.key === "businesses" && suspended > 0 && <span className="stat-hint">{full(suspended)} suspended</span>}
            </div>
          ))}
        </div>
      )}
      <h3>In these {t.days} days</h3>
      <div className="stats">
        {MEASURES.map((m) => {
          const sum = t.sums[m.key];
          const today = t.today?.[m.key];
          return (
            <div key={m.key} className="stat">
              <span className="stat-label">{m.name}</span>
              <span className="stat-value">{sum === undefined ? "—" : short(sum, m.money)}</span>
              <span className="stat-hint">{sum === undefined ? "Not counted on all of these days" : change(sum, t.before[m.key], m.money)}</span>
              {today !== undefined && <span className="stat-hint">{short(today, m.money)} today so far</span>}
            </div>
          );
        })}
      </div>
      <ByDay t={t} />
      {!!now?.personal_spaces && (
        <p className="hint">
          People’s own money spaces are counted apart: {full(now.personal_spaces)} of them,{" "}
          {t.sums.personal_in_kobo === undefined || t.sums.personal_out_kobo === undefined
            ? "with money in and out not counted on all of these days."
            : `with ${short(t.sums.personal_in_kobo, true)} in and ${short(t.sums.personal_out_kobo, true)} out in these days.`}
        </p>
      )}
      {now && (
        <div className="ops-cards">
          <Split title="By plan" rows={split(now, "plan.")} of={now.businesses ?? 0} />
          <Split title="By payment" rows={split(now, "subscription.")} of={now.businesses ?? 0} />
          <Split title="By part of Taskiem they have on" rows={split(now, "area.")} of={now.businesses ?? 0} />
        </div>
      )}
    </>
  );
}

/** One figure, a bar for each day; the days are read by pointing, pressing
 * or from the table. */
function ByDay({ t }: { t: HomeTotals }) {
  const [key, setKey] = useState("businesses_active");
  const [picked, setPicked] = useState<string | null>(null);
  useEffect(() => setPicked(null), [t.days]);
  const m = DAILY.find((x) => x.key === key) ?? { key, name: key };
  // A day it was not counted has no bar, which is not a day of none.
  const days = t.series.map((d) => ({ day: d.day, v: d.figures[key] }));
  const max = Math.max(1, ...days.map((d) => d.v ?? 0));
  const at = days.find((d) => d.day === picked) ?? days[days.length - 1];
  const say = (v: number | undefined) => (v === undefined ? "not counted" : full(v, m.money));
  const every = Math.ceil(days.length / 7);
  const columns = { gridTemplateColumns: `repeat(${days.length}, minmax(0, 1fr))` };
  if (!at) return null;
  return (
    <section className="card" aria-label="Day by day">
      <div className="ops-head" style={{ marginBottom: 12 }}>
        <h3 style={{ margin: 0 }}>Day by day</h3>
        <select aria-label="What to show" value={key} onChange={(e) => setKey(e.target.value)} style={{ width: "auto" }}>
          {DAILY.map((x) => (
            <option key={x.key} value={x.key}>
              {x.name}
            </option>
          ))}
        </select>
      </div>
      <figure className="money-bars">
        <p className="money-bars-picked">
          <strong>{dayWords(at.day)}</strong>
          <span>{say(at.v)}</span>
        </p>
        <div className="money-bars-plot many" style={columns} aria-hidden="true">
          {days.map((d) => (
            <span
              key={d.day}
              className={`money-bar ops-bar${d.day === at.day ? " on" : ""}`}
              title={`${dayWords(d.day)}: ${say(d.v)}`}
              onPointerEnter={() => setPicked(d.day)}
              onClick={() => setPicked(d.day)}
            >
              <span className="bar in" style={{ height: `${d.v ? Math.max(3, Math.round((112 * d.v) / max)) : 0}px` }} />
            </span>
          ))}
        </div>
        <div className="money-bars-days" aria-hidden="true" style={columns}>
          {days.map((d, i) => (
            <span key={d.day}>{(days.length - 1 - i) % every === 0 ? Number(d.day.slice(8)) : ""}</span>
          ))}
        </div>
        <details className="money-bars-table">
          <summary>See the figures</summary>
          <table>
            <caption className="sr-only">{m.name}, day by day</caption>
            <thead>
              <tr>
                <th scope="col">Day</th>
                <th scope="col">{m.name}</th>
              </tr>
            </thead>
            <tbody>
              {[...days].reverse().map((d) => (
                <tr key={d.day}>
                  <th scope="row">{dayWords(d.day)}</th>
                  <td className="num">{say(d.v)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </details>
      </figure>
    </section>
  );
}

function Split({ title, rows, of }: { title: string; rows: { key: string; name: string; n: number }[]; of: number }) {
  return (
    <section className="card" aria-label={title}>
      <h2>{title}</h2>
      {rows.length === 0 ? (
        <p className="hint">None.</p>
      ) : (
        <ul className="sources">
          {rows.map((r) => (
            <li key={r.key}>
              <div className="source-head">
                <span>{r.name}</span>
                <span className="num">{full(r.n)}</span>
              </div>
              <div className="share" aria-hidden="true">
                <span style={{ width: `${of > 0 ? Math.min(100, (100 * r.n) / of) : 0}%` }} />
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
