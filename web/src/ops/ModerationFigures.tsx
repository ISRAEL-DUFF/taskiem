// Moderation figures (docs/operator-console.md#moderation-figures): how much
// comes into the review queues, and how fast it is decided.

import { Link, useSearchParams } from "react-router-dom";
import { ErrorBox, useLoad } from "../ui";
import { many } from "./business";
import { opsGet, type OpsModerationFigures } from "./client";
import { ACTIONS, CHECKS, inTime, outcomeWords, QUEUES, tookWords } from "./partners";
import { when } from "./work";

const n = (x: number) => x.toLocaleString("en-NG");

export function ModerationFigures() {
  const [params, setParams] = useSearchParams();
  const days = [7, 30, 90].find((d) => String(d) === params.get("days")) ?? 30;
  const { data, error } = useLoad(() => opsGet<OpsModerationFigures>(`/moderation-figures?days=${days}`), [days]);
  return (
    <>
      <h1>Moderation figures</h1>
      <p className="hint">How much comes to be reviewed, and how long it takes. The aim is a decision within 4 working hours: Monday to Saturday, 8am to 6pm, except on public holidays.</p>
      <div className="ops-chips" role="group" aria-label="Over how long">
        {[7, 30, 90].map((d) => (
          <button key={d} type="button" aria-pressed={d === days} className={d === days ? "primary" : ""} onClick={() => setParams(d === 30 ? {} : { days: String(d) }, { replace: true })}>
            {d} days
          </button>
        ))}
      </div>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && (
        <>
          {data.not_all && <p className="notice">There were too many to count all of them: these figures leave some out. A shorter time counts more of them.</p>}
          <h2>The queues</h2>
          <div className="ops-cards">
            {data.queues.map((q) => {
              const k = QUEUES[q.queue];
              if (!k) return null;
              const people = q.decided - q.itself;
              return (
                <section className="card" key={q.queue} aria-label={k.name} data-testid="ops-queue-figures">
                  <h3>
                    <Link to={k.to}>{k.name}</Link>
                  </h3>
                  {q.came + q.decided + q.waiting === 0 ? (
                    <p className="hint">Nothing came.</p>
                  ) : (
                    <dl className="kv">
                      <div>
                        <dt>Came in</dt>
                        <dd>{n(q.came)}</dd>
                      </div>
                      <div>
                        <dt>Decided</dt>
                        <dd>
                          {n(q.decided)}
                          {q.decided > 0 && ` (${outcomeWords(q)})`}
                          {q.itself > 0 && `, ${n(q.itself)} by Taskiem itself`}
                        </dd>
                      </div>
                      {people > 0 && (
                        <>
                          <div>
                            <dt>Half took</dt>
                            <dd>{tookWords(q.typical)} or less</dd>
                          </div>
                          <div>
                            <dt>9 in 10 took</dt>
                            <dd>{tookWords(q.slow)} or less</dd>
                          </div>
                          <div>
                            <dt>Within the aim</dt>
                            <dd>{inTime(q.in_time, people)}</dd>
                          </div>
                        </>
                      )}
                      <div>
                        <dt>Waiting now</dt>
                        <dd>
                          {n(q.waiting)} {q.late > 0 && <span className="badge sf-status warn">{n(q.late)} late</span>}
                          {q.oldest && <span className="hint"> The oldest came {when(q.oldest)}.</span>}
                        </dd>
                      </div>
                    </dl>
                  )}
                </section>
              );
            })}
          </div>
          <h2>Who decided</h2>
          {data.people.length === 0 && <div className="empty">Nobody decided anything in these {data.days} days.</div>}
          {data.people.length > 0 && (
            <table className="cards">
              <thead>
                <tr>
                  <th scope="col">Who</th>
                  <th scope="col">Decided</th>
                  <th scope="col">Half took</th>
                  <th scope="col">Within the aim</th>
                </tr>
              </thead>
              <tbody>
                {data.people.map((p) => (
                  <tr key={p.who} data-testid="ops-reviewer">
                    <td className="primary">{p.who}</td>
                    <td data-label="Decided">{n(p.decided)}</td>
                    <td data-label="Half took">{tookWords(p.typical)} or less</td>
                    <td data-label="Within the aim">{inTime(p.in_time, p.decided)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
          <h2>What the checks said by themselves</h2>
          <dl className="kv card">
            {CHECKS.map((c) => {
              const got = data.checks.filter((x) => x.what === c.what && c.verdicts[x.verdict]);
              return (
                <div key={c.what}>
                  <dt>{c.name}</dt>
                  <dd>
                    {got.length === 0
                      ? "None"
                      : Object.keys(c.verdicts)
                          .flatMap((v) => got.filter((x) => x.verdict === v))
                          .map((x) => `${n(x.count)} ${c.verdicts[x.verdict]}`)
                          .join(", ")}
                  </dd>
                </div>
              );
            })}
          </dl>
          <h2>What was done to people</h2>
          {data.actions.length === 0 ? (
            <div className="empty">Nobody was warned, limited or suspended.</div>
          ) : (
            <dl className="kv card">
              {data.actions.map((a) => (
                <div key={a.action}>
                  <dt>{ACTIONS[a.action] ?? a.action}</dt>
                  <dd>
                    {many(a.count, "time", "times")}
                    {a.lifted > 0 && `, ${n(a.lifted)} since lifted`}
                  </dd>
                </div>
              ))}
            </dl>
          )}
        </>
      )}
    </>
  );
}
