import { useState } from "react";
import { Link } from "react-router-dom";
import { get, type ConnectorInfo } from "../api";
import { EnvSelect } from "../environments";
import { RowTable } from "../frame";
import { Icon } from "../icons";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import { dateLabel } from "../lib/invoices";
import { ErrorBox, Item, Items, PageHeader, Row, Skeleton, fmtTime, useLoad } from "../ui";

interface Day {
  day: string;
  completed: number;
  failed: number;
  other: number;
}
interface Failure {
  workflow?: string;
  step?: string;
  /** What its workflow calls the step, when it has a name. */
  step_name?: string;
  connector?: string;
  kind?: string;
  count: number;
}
interface DashboardData {
  days: number;
  runs: { total: number; completed: number; failed: number; cancelled: number; active: number };
  success_rate: number | null;
  duration_seconds: { p50: number | null; p95: number | null };
  needs_reconciliation: number;
  approvals_pending: { count: number; oldest: string | null };
  daily: Day[];
  failures_by_step: Failure[];
  failures_by_connector: Failure[];
  workflows: { id: string; name: string; runs: number; completed: number; failed: number; success_rate: number | null; p95_seconds: number | null }[];
}

const pct = (v: number | null) => (v === null ? "–" : `${(v * 100).toFixed(1)}%`);
const dur = (s: number | null) => (s === null ? "–" : s < 60 ? `${s.toFixed(1)}s` : s < 3600 ? `${(s / 60).toFixed(1)}m` : `${(s / 3600).toFixed(1)}h`);

/** What stopped a step, in a word or two. */
const KINDS: Record<string, string> = {
  retryable: "it was not answering",
  fatal: "it refused",
  unknown_outcome: "not known if it happened",
  indeterminate: "not known if it happened",
  not_sent: "it could not be reached",
};
const service = (ref: string, names: Map<string, string>) => names.get(ref) ?? words(ref.split("@")[0] ?? ref);
const words = (s: string) => (s.charAt(0).toUpperCase() + s.slice(1)).replaceAll("_", " ");

export function Dashboard() {
  const [env, setEnv] = useState("prod");
  const [days, setDays] = useState(7);
  const tz = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const { data, error } = useLoad(() => get<DashboardData>(`/v1/dashboard?environment=${encodeURIComponent(env)}&days=${days}&tz=${encodeURIComponent(tz)}`), [env, days], true);
  const columns = useMediaQuery(COLUMNS_FROM);
  const connectors = useLoad(() => get<{ connectors: ConnectorInfo[] }>("/v1/connectors"), []);
  const names = new Map((connectors.data?.connectors ?? []).map((c) => [c.ref, c.name]));
  const failing = data && (
          <div className="row" style={{ alignItems: "flex-start" }}>
            <section className="card" style={{ flex: 1, minWidth: 280 }}>
              <h2 style={{ marginTop: 0 }}>Failing steps</h2>
              <FailureTable rows={data.failures_by_step} words={(r) => [r.workflow, r.step_name || words(r.step ?? ""), r.connector && service(r.connector, names)]} />
            </section>
            <section className="card" style={{ flex: 1, minWidth: 280 }}>
              <h2 style={{ marginTop: 0 }}>Failing services</h2>
              <FailureTable rows={data.failures_by_connector} words={(r) => [r.connector && service(r.connector, names), r.kind && (KINDS[r.kind] ?? words(r.kind))]} />
            </section>
          </div>
  );
  const byWorkflow = data && (
          <section className="card">
            <h2 style={{ marginTop: 0 }}>Workflows</h2>
            {columns && data.workflows.length > 0 ? (
              <RowTable
                caption="Workflows"
                first="Workflow"
                cols={[{ label: "Succeeded", num: true }, { label: "Failed", num: true }, { label: "Usually done in", num: true, under: 560 }, { label: "Runs", num: true }]}
                rows={data.workflows.map((w) => ({
                  id: w.id,
                  testid: "dashboard-workflow",
                  to: `/workflows/${w.id}`,
                  lead: (
                    <span className={`run-look ${w.failed > 0 ? "danger" : "ok"}`}>
                      <Icon name="workflows" />
                    </span>
                  ),
                  title: w.name,
                  sub: <span className="then-560">usually done in {dur(w.p95_seconds)}</span>,
                  cells: [pct(w.success_rate), w.failed, dur(w.p95_seconds), w.runs],
                }))}
              />
            ) : (
            <Items label="Workflows">
              {data.workflows.map((w) => (
                <Item
                  key={w.id}
                  to={`/workflows/${w.id}`}
                  icon="workflows"
                  tone={w.failed > 0 ? "danger" : "ok"}
                  title={w.name}
                  side={`${w.runs} ${w.runs === 1 ? "run" : "runs"}`}
                  sub={`${pct(w.success_rate)} succeeded · ${w.failed} failed · usually done in ${dur(w.p95_seconds)}`}
                  testid="dashboard-workflow"
                />
              ))}
            </Items>
            )}
            {data.workflows.length === 0 && <p className="hint">No runs in this period.</p>}
          </section>
  );
  return (
    <>
      <PageHeader
        title="Dashboard"
        description="How your workflows are doing: how many ran, how many finished, and what needs you."
        actions={
          <>
            <EnvSelect value={env} onChange={setEnv} />
            <select aria-label="Period" style={{ width: "auto" }} value={days} onChange={(e) => setDays(Number(e.target.value))}>
              <option value={1}>24 hours</option>
              <option value={7}>7 days</option>
              <option value={30}>30 days</option>
              <option value={90}>90 days</option>
            </select>
          </>
        }
      />
      <ErrorBox error={error} />
      {!data && !error && <Skeleton rows={4} />}
      {data && (
        <>
          <div className="tiles">
            <Tile label="Success rate" value={pct(data.success_rate)} hint={`${data.runs.completed} completed, ${data.runs.failed} failed`} />
            <Tile label="Runs" value={String(data.runs.total)} hint={`${data.runs.active} in progress`} />
            <Tile label="Usually done in" value={dur(data.duration_seconds.p95)} hint={`95 of every 100 runs; half in ${dur(data.duration_seconds.p50)}`} />
            <Tile label="Needs checking" value={String(data.needs_reconciliation)} hint="not known if a step happened" warn={data.needs_reconciliation > 0} link="/runs?status=needs_reconciliation" />
            <Tile
              label="Approvals waiting"
              value={String(data.approvals_pending.count)}
              hint={data.approvals_pending.oldest ? `oldest ${fmtTime(data.approvals_pending.oldest)}` : "now"}
              link="/approvals"
            />
          </div>
          <div className="run-desk dash-cols">
            <div>
          <section className="card">
            <h2 style={{ marginTop: 0 }}>Runs per day</h2>
            <DailyChart days={data.daily} />
          </section>
          {!columns && failing}
          {byWorkflow}
            </div>
            {columns && <div>{failing}</div>}
          </div>
        </>
      )}
    </>
  );
}

function Tile({ label, value, hint, warn, link }: { label: string; value: string; hint: string; warn?: boolean; link?: string }) {
  const body = (
    <>
      <div className="hint">{label}</div>
      <div className={`tile-value${warn ? " warn" : ""}`} aria-label={label}>
        {value}
      </div>
      <div className="hint">{hint}</div>
    </>
  );
  return <div className="card tile">{link ? <Link to={link}>{body}</Link> : body}</div>;
}

function FailureTable({ rows, words }: { rows: Failure[]; words: (r: Failure) => (string | undefined)[] }) {
  if (rows.length === 0) return <p className="hint">None in this period.</p>;
  return (
    <Items>
      {rows.map((r, i) => (
        <Row
          key={i}
          icon="alerts"
          tone="danger"
          title={words(r).filter(Boolean).join(" · ")}
          side={<span className="item-figure">{`${r.count} failed ${r.count === 1 ? "try" : "tries"}`}</span>}
        />
      ))}
    </Items>
  );
}

/** Stacked bars per day: completed, failed, other. Day labels are HTML
 * under the bars so they keep their shape when the chart stretches. */
function DailyChart({ days }: { days: Day[] }) {
  const max = Math.max(1, ...days.map((d) => d.completed + d.failed + d.other));
  const w = 100 / Math.max(days.length, 1);
  const h = 120;
  const every = days.length <= 14 ? 1 : Math.ceil(days.length / 10);
  return (
    <div className="chart-wrap">
      <svg className="chart" viewBox={`0 0 100 ${h}`} preserveAspectRatio="none" role="img" aria-label="Runs per day">
        {[0.25, 0.5, 0.75].map((f) => (
          <line key={f} className="chart-grid" x1={0} x2={100} y1={h * f} y2={h * f} vectorEffect="non-scaling-stroke" />
        ))}
        {days.map((d, i) => {
          const x = i * w + w * 0.34;
          const bw = w * 0.32;
          let y = h;
          const seg = (n: number, cls: string) => {
            const sh = (n / max) * h;
            y -= sh;
            return n > 0 ? <rect key={cls} className={cls} x={x} y={y} width={bw} height={sh} /> : null;
          };
          return (
            <g key={d.day}>
              <title>{`${d.day}: ${d.completed} completed, ${d.failed} failed, ${d.other} other`}</title>
              {seg(d.completed, "bar-ok")}
              {seg(d.failed, "bar-failed")}
              {seg(d.other, "bar-other")}
            </g>
          );
        })}
      </svg>
      <div className="chart-days" aria-hidden="true">
        {days.map((d, i) => (
          <span key={d.day}>{i % every === 0 ? dateLabel(d.day).replace(/ \d{4}$/, "") : ""}</span>
        ))}
      </div>
    </div>
  );
}
