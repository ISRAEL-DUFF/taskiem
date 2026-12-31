// How many trials pay, which parts of Taskiem are used, and who goes quiet
// (docs/operator-console.md#growth).

import { Link } from "react-router-dom";
import { ErrorBox, fmtTime, useLoad } from "../ui";
import { many } from "./business";
import { useCan } from "./can";
import { opsGet, type OpsGrowth, type OpsQuiet, type OpsQuietRows } from "./client";
import { areaName, didNot, monthName, paidWords, usedWords, useWords } from "./growth";
import { dayWords } from "./home";
import { usePaged } from "./paged";

export function Growth() {
  const { data, error } = useLoad(() => opsGet<OpsGrowth>("/growth"), []);
  const see = useCan()("business.view");
  return (
    <>
      <h1>Growth</h1>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && !data.counted_at && <div className="empty">Nothing is counted yet. The first figures come within an hour of the server starting.</div>}
      {data?.counted_at && (
        <>
          <p className="hint">Counted every hour. The last count: {fmtTime(data.counted_at)}.</p>
          {data.late && <p className="notice">These figures are old: they have not been counted since then.</p>}
          <Trials g={data} see={see} />
          <Areas g={data} />
          <Quiet n={data.quiet} see={see} />
        </>
      )}
    </>
  );
}

function Trials({ g, see }: { g: OpsGrowth; see: boolean }) {
  return (
    <section className="card" aria-labelledby="ops-trials">
      <h2 id="ops-trials">From trial to paid</h2>
      <p className="hint">Businesses by the month their trial began, and how many of them have paid Taskiem since, even once. Those that closed are still counted.</p>
      {see && (
        <p>
          <Link to="/ops/tenants?filter=ending">Trials ending within a week</Link> · <Link to="/ops/tenants?filter=stuck">Trials with nothing sold or run after 3 days</Link>
        </p>
      )}
      {g.trials.length === 0 ? (
        <div className="empty">No trial has begun in the last 12 months.</div>
      ) : (
        <table className="cards" aria-labelledby="ops-trials">
          <thead>
            <tr>
              <th>Month</th>
              <th>Began</th>
              <th>Paid</th>
              <th>Still on trial</th>
              <th>Given it free</th>
              <th>Did not pay</th>
            </tr>
          </thead>
          <tbody>
            {g.trials.map((m) => (
              <tr key={m.month} data-testid="ops-trial-month">
                <td className="primary">{monthName(m.month)}</td>
                <td data-label="Began">{m.started.toLocaleString("en-NG")}</td>
                <td data-label="Paid">
                  <span>
                    <strong>{m.paid.toLocaleString("en-NG")}</strong> <span className="hint">{paidWords(m)}</span>
                  </span>
                </td>
                <td data-label="Still on trial">{m.on_trial.toLocaleString("en-NG")}</td>
                <td data-label="Given it free">{m.free.toLocaleString("en-NG")}</td>
                <td data-label="Did not pay">{didNot(m).toLocaleString("en-NG")}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}

function Areas({ g }: { g: OpsGrowth }) {
  return (
    <section className="card" aria-labelledby="ops-uses">
      <h2 id="ops-uses">Parts of Taskiem in use</h2>
      <p className="hint">Businesses that used each part in the last 30 days, of those that have it on. Most parts are on from the start, so having one on says little.</p>
      <ul className="sources">
        {g.areas.map((u) => {
          const w = useWords(u);
          return (
            <li key={u.area} data-testid="ops-use">
              <div className="source-head">
                <span>{areaName(u.area)}</span>
                <span className="num">{u.used.toLocaleString("en-NG")}</span>
              </div>
              <div className="share" aria-hidden="true">
                <span style={{ width: `${w.share}%` }} />
              </div>
              <span className="hint">
                {w.text}. {w.change}.
              </span>
            </li>
          );
        })}
      </ul>
    </section>
  );
}

function Quiet({ n, see }: { n: number; see: boolean }) {
  return (
    <section className="card" aria-labelledby="ops-quiet">
      <h2 id="ops-quiet">Businesses going quiet</h2>
      <p className="hint">They did something on 3 days or more of the last 62, and nothing in the last 14. A customer ordering does not count: one that answers nobody has gone quiet.</p>
      <p>
        <strong>{n === 0 ? "None now." : `${many(n, "business", "businesses")} now.`}</strong> {n > 0 && !see && "Support sees which ones."}
      </p>
      {n > 0 && see && <QuietList />}
    </section>
  );
}

function QuietList() {
  const { first, rows, error, hasMore, more, busy } = usePaged<OpsQuiet, OpsQuietRows>("/growth/quiet", "", "businesses");
  return (
    <>
      <ErrorBox error={error} />
      {!first && !error && <div className="empty">Loading…</div>}
      {rows.length > 0 && (
        <table className="cards" aria-labelledby="ops-quiet">
          <thead>
            <tr>
              <th>Business</th>
              <th>Last did anything</th>
              <th>Used</th>
              <th>Plan</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((b) => (
              <tr key={b.id} data-testid="ops-quiet-row">
                <td className="primary">
                  <Link to={`/ops/tenants/${b.id}`}>{b.name}</Link> {b.case_open && <span className="badge sf-status">Has an open case</span>}
                </td>
                <td data-label="Last did anything">
                  <span>
                    {dayWords(b.last_day)} <span className="hint">after {many(b.active_days, "day", "days")} of use</span>
                  </span>
                </td>
                <td data-label="Used">{usedWords(b.used)}</td>
                <td data-label="Plan">{b.plan ?? "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {hasMore && (
        <button type="button" onClick={() => void more()} disabled={busy}>
          {busy ? "Loading…" : "Load more"}
        </button>
      )}
    </>
  );
}
