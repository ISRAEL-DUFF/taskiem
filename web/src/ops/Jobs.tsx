// How Taskiem itself runs (docs/operator-console.md#background-jobs): its
// background jobs, the queues its workers take steps from, the server's
// backups and the clean-up of old runs.

import { actorLabel } from "../lib/ops";
import { ErrorBox, fmtTime, useLoad } from "../ui";
import { many } from "./business";
import { useCan } from "./can";
import { opsGet, type OpsJob, type OpsJobs, type OpsQueue } from "./client";
import { ago, duration, groups, sentence, summary, toLookAt } from "./jobs";
import { Ask } from "./Remind";
import { when } from "./work";

const RUNBOOK = "https://github.com/israel-duff/taskiem/blob/main/docs/runbooks/background-jobs.md";

export function Jobs() {
  const { data, error, reload } = useLoad(() => opsGet<OpsJobs>("/health/jobs"), []);
  const trouble = data ? toLookAt(data.jobs) : [];
  return (
    <>
      <h1>Background jobs</h1>
      <p className="hint">
        What Taskiem does by itself, for every business. One that stops starts again by itself once what stops it is put right. <a href={RUNBOOK}>What to do</a>
        {data?.grafana_url && (
          <>
            {" · "}
            <a href={data.grafana_url} target="_blank" rel="noreferrer">
              Dashboards in Grafana
            </a>
          </>
        )}
      </p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && (
        <>
          <p role="status" data-testid="ops-jobs-summary">
            <strong>{summary(data)}</strong>
          </p>
          {trouble.length > 0 && (
            <section aria-labelledby="ops-jobs-trouble">
              <h2 id="ops-jobs-trouble">To look at</h2>
              {trouble.map((j) => (
                <Trouble key={j.job} j={j} onDone={reload} />
              ))}
            </section>
          )}
          <section aria-labelledby="ops-jobs-all">
            <h2 id="ops-jobs-all">Every job</h2>
            {data.jobs.length === 0 && <div className="empty">None has run here yet.</div>}
            {groups(data.jobs).map((g) => (
              <details key={g.name} className="ops-jobs-group">
                <summary>
                  {g.name}{" "}
                  <span className={`badge sf-status ${g.stopped ? "danger" : "ok"}`}>{g.stopped ? `${g.stopped} stopped` : `${g.running} running`}</span>
                </summary>
                <Table jobs={g.jobs} name={g.name} />
              </details>
            ))}
          </section>
          <Queues list={data.queues} />
          <Kept data={data} />
        </>
      )}
    </>
  );
}

function State({ j }: { j: OpsJob }) {
  if (j.state === "off") return <span className="badge sf-status">Switched off</span>;
  if (j.state === "stopped") return <span className="badge sf-status danger">Stopped</span>;
  if (j.some_failed > 0) return <span className="badge sf-status warn">Fails for some</span>;
  return <span className="badge sf-status ok">Running</span>;
}

/** A job that stopped, or that fails for some businesses. */
function Trouble({ j, onDone }: { j: OpsJob; onDone: () => void }) {
  const can = useCan();
  const stopped = j.state === "stopped";
  return (
    <article className="card" data-testid="ops-job-trouble">
      <h3>
        {sentence(j.what)} <State j={j} />
      </h3>
      <p>
        {stopped
          ? `It last finished a round ${ago(j.idle_seconds)}. It is late after ${duration(j.late_seconds)}.`
          : `It goes on, but failed for ${many(j.some_failed, "business", "businesses")} ${j.some_at ? when(j.some_at) : "lately"}.`}
        {stopped && j.money && " Money waits, or is not seen, until it runs."}
      </p>
      {(stopped ? j.error : j.some_error) && (
        <p className="hint" style={{ overflowWrap: "anywhere" }}>
          {stopped ? "Why it could not finish: " : "The first one: "}
          {stopped ? j.error : j.some_error}
        </p>
      )}
      {stopped && can("health.manage") && !j.error && <p className="hint">It gave no reason: it is stuck, or its process is not running.</p>}
      {stopped && (
        <Ask
          op="ops.job.off"
          target={j.job}
          path={`/health/jobs/${j.job}/off`}
          button="It was switched off on purpose"
          hint="It raises no alarm until it runs again, and is then watched again by itself. This does not stop or start anything."
          label="Why"
          done="Marked as switched off."
          needs="health.manage"
          onDone={onDone}
        />
      )}
    </article>
  );
}

function Table({ jobs, name }: { jobs: OpsJob[]; name: string }) {
  return (
    <table className="cards" aria-label={name}>
      <thead>
        <tr>
          <th>Job</th>
          <th>Now</th>
          <th>Last finished a round</th>
        </tr>
      </thead>
      <tbody>
        {jobs.map((j) => (
          <tr key={j.job}>
            <td className="primary">
              {sentence(j.what)}
              {j.state === "off" && j.off_why && (
                <div className="hint">
                  {j.off_why} ({actorLabel(j.off_by ?? "")}, {fmtTime(j.off_at)})
                </div>
              )}
            </td>
            <td data-label="Now">
              <State j={j} />
            </td>
            <td data-label="Last finished a round">{ago(j.idle_seconds)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

const QUEUES: Record<string, string> = { ai: "AI steps", connector: "Steps in other services", sandbox: "Code steps", container: "Container steps" };
const QUEUE_STATE = { ok: "Keeping up", behind: "Behind", nobody: "No worker" };

function Queues({ list }: { list: OpsQueue[] }) {
  return (
    <section aria-labelledby="ops-queues">
      <h2 id="ops-queues">Queues</h2>
      <p className="hint">The steps of workflows that wait for a worker. A queue is behind when a step has waited 10 minutes.</p>
      {list.length === 0 && <div className="empty">No worker has run here in the last day, and nothing waits.</div>}
      {list.length > 0 && (
        <table className="cards" aria-label="Queues">
          <thead>
            <tr>
              <th>Queue</th>
              <th>Now</th>
              <th>Workers</th>
              <th>Waiting</th>
              <th>Being done</th>
              <th>Longest wait</th>
            </tr>
          </thead>
          <tbody>
            {list.map((q) => (
              <tr key={`${q.pool}/${q.queue}`}>
                <td className="primary">
                  {QUEUES[q.queue] ?? q.queue}
                  {q.pool !== "shared" && <span className="hint"> in the {q.pool} pool</span>}
                </td>
                <td data-label="Now">
                  <span className={`badge sf-status ${q.state === "ok" ? "ok" : "danger"}`}>{QUEUE_STATE[q.state]}</span>
                </td>
                <td data-label="Workers">{q.workers}</td>
                <td data-label="Waiting">{q.waiting.toLocaleString("en-NG")}</td>
                <td data-label="Being done">{q.working.toLocaleString("en-NG")}</td>
                <td data-label="Longest wait">{q.waiting > 0 ? duration(q.oldest_seconds) : "None"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}

function Kept({ data }: { data: OpsJobs }) {
  const backup = data.jobs.find((j) => j.job === "backup");
  const c = data.clean_up;
  return (
    <section aria-labelledby="ops-kept">
      <h2 id="ops-kept">Backups and clean-up</h2>
      <dl className="kv" data-testid="ops-kept">
        <dt>Last good backup</dt>
        <dd>
          {backup ? (
            <>
              {fmtTime(backup.last_ok_at)} <span className={`badge sf-status ${backup.state === "stopped" ? "danger" : "ok"}`}>{backup.state === "stopped" ? "Late" : "On time"}</span>
            </>
          ) : (
            "None has told us it finished"
          )}
          <div className="hint">The server’s keys, archive and settings, every night.</div>
        </dd>
        <dt>The database</dt>
        <dd>
          Backed up by its own provider
          <div className="hint">Look on the provider’s dashboard for the last good date. Taskiem cannot see it.</div>
        </dd>
        <dt>Old workflow runs</dt>
        <dd>
          {!c.on ? "Kept: no archive is set up on this server" : c.runs === 0 ? "None waits to be deleted" : `${many(c.runs, "run waits", "runs wait")} to be deleted, the first for ${duration(c.oldest_seconds)}`}{" "}
          {c.on && <span className={`badge sf-status ${c.behind ? "danger" : "ok"}`}>{c.behind ? "Behind" : "Keeping up"}</span>}
          {c.on && c.failing > 0 && <div className="hint">{many(c.failing, "of them has", "of them have")} failed before, and is tried again.</div>}
        </dd>
      </dl>
    </section>
  );
}
