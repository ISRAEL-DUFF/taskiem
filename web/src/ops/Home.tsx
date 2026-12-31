// The first page of the console: what waits for the person looking, and how
// the platform is doing (docs/operator-console.md#home).

import { useEffect, useRef, useState } from "react";
import { Link, matchPath, useSearchParams } from "react-router-dom";
import { EmptyState, ErrorBox, fmtTime, useLoad } from "../ui";
import { useCan } from "./can";
import { opsGet } from "./client";
import { Icon } from "../icons";
import { DAILY, dayWords, delta, full, LEVELS, MEASURES, needWords, short, split, triage, urgent, type HomeTotals, type Measure, type Need } from "./home";
import { PAGES } from "./menu";
import { Spark, Trend } from "./Trend";

export function Home() {
  const [params, setParams] = useSearchParams();
  const days = params.get("days") === "7" ? 7 : 30;
  const totals = useLoad(() => opsGet<HomeTotals>(`/home/totals?days=${days}`), [days]);
  useAgain(totals.reload);
  const [key, setKey] = useState("sales_kobo");
  const t = totals.data?.counted_at ? totals.data : null;
  return (
    <div className="ops-home">
      <header className="ops-top">
        <div>
          <p className="ops-date">{new Date().toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "long", timeZone: "Africa/Lagos" })}</p>
          <h1>Home</h1>
        </div>
        <div className="ops-seg" role="group" aria-label="Period">
          {[7, 30].map((d) => (
            <button key={d} type="button" aria-pressed={d === days} onClick={() => setParams(d === 30 ? {} : { days: String(d) }, { replace: true })}>
              {d} days
            </button>
          ))}
        </div>
      </header>
      <ErrorBox error={totals.error} />
      <div className="ops-first">
        {t ? <Hero key={t.days} t={t} which={key} setWhich={setKey} /> : !totals.error && <NoHero counted={!!totals.data} />}
        <Needs />
      </div>
      {t?.counted_at && <Counted t={t} countedAt={t.counted_at} which={key} setWhich={setKey} />}
    </div>
  );
}

function NoHero({ counted }: { counted: boolean }) {
  return <div className="ops-hero wait">{counted ? <p>Nothing is counted yet. The first figures come within an hour of the server starting.</p> : <p>Loading…</p>}</div>;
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

/** How many of what waits are shown before the rest are asked for. */
const FEW = 5;

function Needs() {
  const { data, error, reload } = useLoad(() => opsGet<{ needs: Need[] }>("/home/needs"), []);
  useAgain(reload);
  const [all, setAll] = useState(false);
  const can = useCan();
  // A count may be for someone whose role does not open its list.
  const page = (to: string | undefined) => (to ? PAGES.find((p) => matchPath(p.path, to.split("?")[0] ?? "") && p.needs.some(can)) : undefined);
  const { list: needs, show } = triage(data?.needs ?? [], FEW);
  const shown = all ? needs : needs.slice(0, show);
  return (
    <section className="ops-needs" aria-labelledby="needs">
      <h2 id="needs">
        Needs you {needs.length > 0 && <span className="ops-count">{needs.length}</span>}
      </h2>
      <ErrorBox error={error} />
      {!data && !error && <p className="hint">Loading…</p>}
      {data && needs.length === 0 && <EmptyState icon="check">Nothing waits for you.</EmptyState>}
      {needs.length > 0 && (
        <ul>
          {shown.map((n) => {
            const w = needWords(n);
            const at = page(w.to);
            return (
              <li key={n.key} className={[at && "opens", urgent(n) && "urgent"].filter(Boolean).join(" ")}>
                <span className="ops-need-icon" aria-hidden="true">
                  <Icon name={at?.menu?.icon ?? "info"} />
                </span>
                <div>
                  {at && w.to ? <Link to={w.to}>{w.text}</Link> : <span className="ops-need-text">{w.text}</span>}
                  {(n.oldest || w.hint) && (
                    <span className="hint">
                      {n.oldest && `The oldest is from ${fmtTime(n.oldest)}. `}
                      {w.hint}
                    </span>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      )}
      {shown.length < needs.length && (
        <button type="button" className="ops-more" onClick={() => setAll(true)}>
          Show {needs.length - shown.length} more
        </button>
      )}
    </section>
  );
}

export function Delta({ now, before, m }: { now: number | undefined; before: number | undefined; m?: Measure }) {
  const d = delta(now, before, m);
  if (!d) return null;
  return (
    <span className="ops-delta">
      <span className={`moved ${d.tone}`}>{d.moved}</span> {d.from}
    </span>
  );
}

/** One figure, large, and every day of it. */
function Hero({ t, which, setWhich }: { t: HomeTotals; which: string; setWhich: (key: string) => void }) {
  const [picked, setPicked] = useState<string | null>(null);
  const m: Measure = DAILY.find((x) => x.key === which) ?? { key: which, name: which };
  // A day it was not counted has no point, which is not a day of none.
  const days = t.series.map((d) => ({ day: d.day, v: d.figures[which] }));
  const say = (v: number | undefined) => (v === undefined ? "not counted" : full(v, m.money));
  // Active on two days is one business: its days do not add up.
  const daily = which === "businesses_active";
  const last = days[days.length - 1];
  const sum = daily ? last?.v : t.sums[which];
  return (
    <section className="ops-hero" aria-label="Day by day">
      <div>
        <select aria-label="What to show" value={which} onChange={(e) => setWhich(e.target.value)}>
          {DAILY.map((x) => (
            <option key={x.key} value={x.key}>
              {x.name}
            </option>
          ))}
        </select>
        <p className="ops-hero-figure">{sum === undefined ? "—" : short(sum, m.money)}</p>
        <p className="ops-hero-change">
          {daily ? last && `On ${dayWords(last.day)}` : sum === undefined ? "Not counted on all of these days" : <Delta now={sum} before={t.before[which]} m={m} />}
        </p>
      </div>
      <Trend days={days} picked={picked} onPick={setPicked} say={(v) => (v === undefined ? "Not counted" : short(v, m.money))} dayWords={dayWords} />
      <details className="ops-figures">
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
    </section>
  );
}

function Counted({ t, countedAt, which, setWhich }: { t: HomeTotals; countedAt: string; which: string; setWhich: (key: string) => void }) {
  const now = t.levels;
  const suspended = now?.businesses_suspended ?? 0;
  return (
    <>
      {t.late && <p className="notice">These figures are old: they are counted every hour, and have not been since {fmtTime(countedAt)}.</p>}
      {t.missed > 0 && (
        <p className="notice">
          {t.missed === 1 ? "1 business or money space" : `${full(t.missed)} businesses or money spaces`} could not be read at the last count and {t.missed === 1 ? "is" : "are"} left out.
        </p>
      )}
      {now && (
        <section className="ops-levels" aria-label="Taskiem now">
          {LEVELS.map((l) => (
            <div key={l.key}>
              <span className="stat-label">{l.name}</span>
              <span className="stat-value">{short(now[l.key] ?? 0)}</span>
              <Delta now={now[l.key] ?? 0} before={t.levels_then ? (t.levels_then[l.key] ?? 0) : undefined} />
              {l.key === "businesses" && suspended > 0 && <span className="stat-hint">{full(suspended)} suspended</span>}
            </div>
          ))}
        </section>
      )}
      <div className="ops-title">
        <h2>In these {t.days} days</h2>
        <p className="hint">
          {dayWords(t.from)} to {dayWords(t.to)}, against the {t.days} days before. Counted {fmtTime(countedAt)}.
        </p>
      </div>
      <div className="ops-tiles">
        {MEASURES.map((m) => {
          const sum = t.sums[m.key];
          const today = t.today?.[m.key];
          return (
            <button
              key={m.key}
              type="button"
              className="stat"
              aria-pressed={m.key === which}
              title="Show it by day"
              onClick={() => {
                setWhich(m.key);
                const still = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
                document.querySelector(".ops-hero")?.scrollIntoView({ block: "nearest", behavior: still ? "auto" : "smooth" });
              }}
            >
              <span className="stat-label">{m.name}</span>
              <span className="stat-value">{sum === undefined ? "—" : short(sum, m.money)}</span>
              {sum === undefined ? <span className="stat-hint">Not counted on all of these days</span> : <Delta now={sum} before={t.before[m.key]} m={m} />}
              <Spark values={t.series.map((d) => d.figures[m.key])} />
              {today !== undefined && <span className="stat-hint">{short(today, m.money)} today so far</span>}
            </button>
          );
        })}
      </div>
      {now && (
        <div className="ops-splits">
          <Split title="By plan" rows={split(now, "plan.")} of={now.businesses ?? 0} />
          <Split title="By payment" rows={split(now, "subscription.")} of={now.businesses ?? 0} />
          <Split title="By part of Taskiem they have on" rows={split(now, "area.")} of={now.businesses ?? 0} />
        </div>
      )}
      {!!now?.personal_spaces && (
        <p className="hint">
          People’s own money spaces are counted apart: {full(now.personal_spaces)} of them,{" "}
          {t.sums.personal_in_kobo === undefined || t.sums.personal_out_kobo === undefined
            ? "with money in and out not counted on all of these days."
            : `with ${short(t.sums.personal_in_kobo, true)} in and ${short(t.sums.personal_out_kobo, true)} out in these days.`}
        </p>
      )}
    </>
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
                <span className="num">
                  {full(r.n)} {of > 0 && <small>{Math.round((100 * r.n) / of)}%</small>}
                </span>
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
