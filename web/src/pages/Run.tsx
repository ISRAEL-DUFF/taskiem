import { useEffect, useMemo, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { get, post, type RunEvent, type RunSummary } from "../api";
import { useAdvanced, useAuth } from "../auth";
import { startedByWords } from "../lib/home";
import { RunCanvas } from "../canvas/RunCanvas";
import { RepairPanel } from "./RepairPanel";
import { duration, templateGroups, timeline, type StepRow } from "../lib/timeline";
import { runStreamPath } from "../lib/runStream";
import { respondentText } from "./Forms";
import { Icon } from "../icons";
import { runLook, stepCounts } from "../lib/lists";
import { Badge, ErrorBox, Field, Json, JsonInput, Modal, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import { stepsWords, type RunSavedRead } from "../lib/savedUses";
import { VoiceTextarea } from "../voiceType";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import { useRunAt } from "../lib/runAt";

interface RunDoc {
  run: RunSummary;
  events: RunEvent[];
  revealed: boolean;
  /** The run this one resumed from a failed step (or whose subflow step started it: parent_step), the runs that resumed it, and the child runs its subflow steps started. */
  forks?: { parent_run_id: string | null; resumed_step: string | null; parent_step?: string | null; resumed_by: string[]; subflows?: string[] };
  /** Each failed step's error in plain words (no-technical-steps N5). */
  plain_errors?: Record<string, string>;
  /** The business's saved things it read at its start (build plan H6). */
  saved?: RunSavedRead[];
}
const TERMINAL = new Set(["completed", "failed", "cancelled"]);

/** A recorded decryption of a secret or connection credential (GET /v1/secrets/reads). */
interface SecretRead {
  id: string;
  at: string;
  kind: string;
  environment: string;
  name: string;
  connector?: string;
  purpose: string;
  step_id?: string;
  attempt?: number;
}

/** One run: a page, or the panel beside Activity's list (`beside`), where the
 * steps are read as a list and the canvas is a page away. */
export function RunPage({ beside }: { beside?: boolean }) {
  const { id = "" } = useParams();
  const { can } = useAuth();
  const [reveal, setReveal] = useState(false);
  // Revealed history is fetched once, and again only when asked (each
  // reveal is audited); sealed history streams as it is recorded (spec
  // 15.1, live view).
  const { data, error, reload } = useLoad(() => get<RunDoc>(`/v1/runs/${id}${reveal ? "?reveal=true" : ""}`), [id, reveal]);
  const [streamed, setStreamed] = useState<RunEvent[]>([]);
  const [view, setView] = useState<"canvas" | "timeline">(beside ? "timeline" : "canvas");
  const [resolving, setResolving] = useState<string | null>(null);
  const [cancelling, setCancelling] = useState(false);
  const act = useAction();
  const advanced = useAdvanced();
  const columns = useMediaQuery(COLUMNS_FROM);
  const runAt = useRunAt();
  const { me } = useAuth();
  // Who started it, by name, for whoever may list the members.
  const members = useLoad(() => (can("member.manage") ? get<{ members: { user_id: string; name: string; email: string }[] }>("/v1/members") : Promise.resolve({ members: [] })), []);
  const names = new Map((members.data?.members ?? []).map((m) => [m.user_id, m.name || m.email]));
  if (me?.user) names.set(me.user.id, me.user.name || me.user.email);
  const status = data?.run.status;
  // Which secrets and connections each step decrypted (audit.read only).
  const reads = useLoad(
    () => (can("audit.read") ? get<{ reads: SecretRead[] }>(`/v1/secrets/reads?run=${id}&limit=1000`) : Promise.resolve({ reads: [] as SecretRead[] })),
    [id, status],
  );
  const readsByStep = useMemo(() => {
    const m = new Map<string, SecretRead[]>();
    for (const r of reads.data?.reads ?? []) {
      if (!r.step_id) continue;
      m.set(r.step_id, [...(m.get(r.step_id) ?? []), r]);
    }
    return m;
  }, [reads.data]);
  // What whoever asked was shown, when that is not the answer it was made with.
  const answer = useLoad(() => (status === "completed" ? get<{ note?: string }>(`/v1/runs/${id}/answer`) : Promise.resolve({} as { note?: string })), [id, status]);
  useEffect(() => {
    setStreamed([]);
    if (!data || reveal || TERMINAL.has(data.run.status) || typeof EventSource === "undefined") return;
    const es = new EventSource(runStreamPath(data));
    es.addEventListener("run_event", (m) => setStreamed((prev) => [...prev, JSON.parse((m as MessageEvent<string>).data) as RunEvent]));
    es.addEventListener("end", () => {
      es.close();
      reload();
    });
    return () => es.close();
  }, [data, reveal, reload]);
  const events = useMemo(() => {
    if (!data) return [];
    const seen = new Set(data.events.map((e) => e.seq));
    return [...data.events, ...streamed.filter((e) => !seen.has(e.seq))];
  }, [data, streamed]);
  if (error) return <ErrorBox error={error} />;
  if (!data) return <Skeleton />;
  const r = data.run;
  const rows = timeline(events);
  const ended = events.find((e) => ["RunCompleted", "RunFailed", "RunCancelled"].includes(e.type));
  const ENDED: Record<string, string> = { RunCompleted: "completed", RunFailed: "failed", RunCancelled: "cancelled" };
  const shownStatus = (ended && ENDED[ended.type]) || r.status;
  const reversing = events.some((e) => e.type === "CancelRequested");
  // A run a form started: the submission, masked (trigger.form).
  const started = events.find((e) => e.type === "RunStarted")?.payload as { trigger?: { type?: string; form?: Record<string, unknown> } } | undefined;
  const form = started?.trigger?.form;
  const look = runLook(shownStatus);
  const steps = stepCounts(rows.map((x) => x.status));
  // On a page of its own, wide enough, the steps have the width and what the
  // run was stands beside them; else one after the other.
  const cols = columns && !beside;
  const name = (
        <div className="run-card-head">
          <span className={`list-icon big ${look.tone ?? ""}`}>
            <Icon name={look.icon} />
          </span>
          <div className="run-card-name">
            <div className="run-card-title">
              {beside ? <h2 id="run-title">{r.workflow}</h2> : <h1 id="run-title">{r.workflow}</h1>}
              <Badge value={shownStatus} />
              {!reveal && !TERMINAL.has(shownStatus) && <span className="hint live-dot">live</span>}
            </div>
            <p className="run-summary">
              Started {fmtTime(r.started_at)} by {startedByWords(r.started_by, started?.trigger?.type, names)}
              {r.ended_at && ` · took ${duration(r.started_at, r.ended_at)}`}
            </p>
          </div>
        </div>
  );
  const facts = (
    <>
        {steps && <p className="run-steps">Steps: {steps}</p>}
        <dl className="kv run-facts">
          {form && (
            <>
              <dt>Form answers</dt>
              <dd data-testid="run-form">
                Reference <strong>{String(form.reference ?? form.submission_id ?? "—")}</strong>
                {typeof form.submitted_at === "string" && <span className="hint"> · sent {fmtTime(form.submitted_at)}</span>}
                <div className="hint">From: {respondentText((form.respondent ?? {}) as Record<string, unknown>, typeof form.channel === "string" ? form.channel : undefined)}</div>
              </dd>
            </>
          )}
          <dt>Ended</dt>
          <dd>{r.ended_at ? `${fmtTime(r.ended_at)} (${duration(r.started_at, r.ended_at)})` : "Not yet"}</dd>
          <dt>Version</dt>
          <dd>
            {r.version}
            {(advanced || r.environment !== "prod") && <span className="hint"> · {r.environment}</span>}
          </dd>
          <dt>Run</dt>
          <dd>
            <code>{r.id}</code>
          </dd>
          {(data.saved?.length ?? 0) > 0 && (
            <>
              <dt>Saved things it read</dt>
              <dd data-testid="run-saved">
                {data.saved?.map((x) => (
                  <span key={x.id} className="run-saved">
                    <Link to="/settings/saved">@{x.name}</Link> <span className="hint">{stepsWords(x.steps)}</span>
                  </span>
                ))}
              </dd>
            </>
          )}
          {data.forks?.parent_run_id && data.forks.parent_step && (
            <>
              <dt>Started by</dt>
              <dd data-testid="started-by-run">
                step <code>{data.forks.parent_step}</code> of run{" "}
                <Link to={runAt(data.forks.parent_run_id)}>
                  <code>{data.forks.parent_run_id}</code>
                </Link>
              </dd>
            </>
          )}
          {(data.forks?.subflows?.length ?? 0) > 0 && (
            <>
              <dt>Started runs</dt>
              <dd data-testid="started-runs">
                {data.forks?.subflows?.map((c) => (
                  <Link key={c} to={runAt(c)} style={{ marginRight: 10 }}>
                    <code>{c}</code>
                  </Link>
                ))}
              </dd>
            </>
          )}
          {data.forks?.parent_run_id && !data.forks.parent_step && (
            <>
              <dt>Resumed from</dt>
              <dd data-testid="resumed-from">
                <Link to={runAt(data.forks.parent_run_id)}>
                  <code>{data.forks.parent_run_id}</code>
                </Link>
                {data.forks.resumed_step && <span className="hint"> at step {data.forks.resumed_step}</span>}
              </dd>
            </>
          )}
          {(data.forks?.resumed_by.length ?? 0) > 0 && (
            <>
              <dt>Resumed as</dt>
              <dd data-testid="resumed-as">
                {data.forks?.resumed_by.map((c) => (
                  <Link key={c} to={runAt(c)} style={{ marginRight: 10 }}>
                    <code>{c}</code>
                  </Link>
                ))}
              </dd>
            </>
          )}
        </dl>
    </>
  );
  const notices = (
    <>
        {answer.data?.note && (
          <div className="notice" data-testid="run-answer-note">
            {answer.data.note}
          </div>
        )}
        {reversing && !TERMINAL.has(shownStatus) && (
          <div className="notice">
            {r.status === "needs_reconciliation"
              ? "Cancelling is waiting for the parked step below: resolve it first. Then the steps this run completed are reversed, newest first, and the run ends."
              : "Cancelling: steps already under way and the workflows this run started are finishing, then the steps this run completed are reversed, newest first."}
          </div>
        )}
        {r.status === "needs_reconciliation" && (
          <div className="notice">
            A step's outcome is unknown and cannot be safely retried. Check with the provider, then resolve the parked step below.
          </div>
        )}
    </>
  );
  const actions = (
      <div className="run-actions">
        <Link className="button" to={`/workflows/${r.workflow_id}?v=${r.version}`}>
          Open the workflow
        </Link>
        {can("run.cancel") && !TERMINAL.has(shownStatus) && !reversing && (
          <button className="danger" disabled={act.busy} onClick={() => setCancelling(true)}>
            Cancel run
          </button>
        )}
        {can("pii.reveal") && (
          <label className="inline" title="Decrypt personal data for this view; the access is audited">
            <input type="checkbox" checked={reveal} onChange={(e) => setReveal(e.target.checked)} /> Reveal personal data
          </label>
        )}
        {reveal && !TERMINAL.has(shownStatus) && (
          <>
            <span className="hint" data-testid="reveal-paused">
              Not updating while personal data is shown.
            </span>
            <button onClick={reload}>Refresh</button>
          </>
        )}
      </div>
  );
  const said = (
    <>
      <ErrorBox error={act.error} />
      <RepairPanel run={id} status={shownStatus} />
    </>
  );
  const stepsView = (
    <>
      <div className="toolbar">
        <h2 className="grow">Steps</h2>
        {beside ? (
          <Link className="button" to={runAt(r.id, true)}>
            See it on the canvas
          </Link>
        ) : (
        <div className="tabs" role="tablist">
          <button role="tab" aria-selected={view === "canvas"} className={view === "canvas" ? "active" : ""} onClick={() => setView("canvas")}>
            Canvas
          </button>
          <button role="tab" aria-selected={view === "timeline"} className={view === "timeline" ? "active" : ""} onClick={() => setView("timeline")}>
            Timeline
          </button>
        </div>
        )}
      </div>
      {view === "canvas" && <RunCanvas workflow={r.workflow_id} version={r.version} rows={rows} ended={TERMINAL.has(shownStatus)} onSelect={(step) => (setView("timeline"), setTimeout(() => document.querySelector(`[data-testid="step-${CSS.escape(step)}"]`)?.scrollIntoView({ block: "center" }), 0))} />}
      <div className="timeline" hidden={view !== "timeline"}>
        {rows.length === 0 && <div className="empty">No steps yet.</div>}
        {templateGroups(rows).map((g) => {
          const cards = g.rows.map((s) => (
            <StepCard key={s.id} row={s} plainError={data.plain_errors?.[s.id]} reads={readsByStep.get(s.id) ?? []} canResolve={can("run.resolve") && s.status === "parked"} onResolve={() => setResolving(s.id)} />
          ));
          if (g.template === null) return cards;
          // A template step's own steps, under it (decision 0047).
          const own = g.rows.find((r) => r.id === g.template);
          return (
            <details key={`template-${g.template}`} className="template-group" open={g.rows.some((r) => !["completed", "skipped"].includes(r.status))} data-testid={`template-${g.template}`}>
              <summary>
                Template step <strong>{g.template}</strong>: {g.rows.length} steps{own ? ` · ${own.status}` : ""}
              </summary>
              {cards}
            </details>
          );
        })}
      </div>
      {ended && ended.type === "RunFailed" && (
        <>
          <h2>Failure</h2>
          <Json value={ended.payload} />
        </>
      )}
      <details style={{ marginTop: 16 }}>
        <summary>All {events.length} events</summary>
        <table>
          <thead>
            <tr>
              <th>#</th>
              <th>Event</th>
              <th>Step</th>
              <th>Origin</th>
              <th>At</th>
            </tr>
          </thead>
          <tbody>
            {events.map((e) => (
              <tr key={e.seq}>
                <td>{e.seq}</td>
                <td>
                  {e.type}
                  {e.payload !== undefined && (
                    <details>
                      <summary>payload</summary>
                      <Json value={e.payload} />
                    </details>
                  )}
                </td>
                <td>
                  {e.step_id}
                  {e.attempt ? ` #${e.attempt}` : ""}
                </td>
                <td>{e.origin}</td>
                <td>{fmtTime(e.recorded_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </details>
    </>
  );
  return (
    <>
      <p className="crumbs">
        <Link to={runAt()} aria-label="Back to Activity">
          Activity
        </Link>
      </p>
      {cols ? (
        <>
          <section className="run-top" aria-labelledby="run-title">
            {name}
            {actions}
          </section>
          <div className="run-desk run-cols">
            <div>
              {notices}
              {said}
              {stepsView}
            </div>
            <section className="run-side" aria-label="About this run">
              {facts}
            </section>
          </div>
        </>
      ) : (
        <>
          <section className="run-card" aria-labelledby="run-title">
            {name}
            {facts}
            {notices}
          </section>
          {actions}
          {said}
          {stepsView}
        </>
      )}
      {resolving && <Resolve run={id} step={resolving} onClose={() => setResolving(null)} onDone={() => (setResolving(null), reload())} />}
      {cancelling && <CancelRun run={id} onClose={() => setCancelling(false)} onDone={() => (setCancelling(false), reload())} />}
    </>
  );
}

function StepCard({ row, plainError, reads, canResolve, onResolve }: { row: StepRow; plainError?: string; reads: SecretRead[]; canResolve: boolean; onResolve: () => void }) {
  return (
    <div className={`step ${row.status}`} data-testid={`step-${row.id}`}>
      <div className="toolbar" style={{ marginBottom: 2 }}>
        <strong>{row.id}</strong>
        <Badge value={row.status} />
        {row.attempts > 1 && <span className="hint">{row.attempts} attempts</span>}
        <span className="hint">{duration(row.firstAt, row.lastAt)}</span>
        {row.waitingFor && row.status === "waiting" && <span className="hint">waiting for {row.waitingFor}</span>}
        {canResolve && (
          <button className="primary" onClick={onResolve}>
            Resolve
          </button>
        )}
      </div>
      {row.error && (
        <div className="error" style={{ margin: "4px 0" }}>
          {plainError ?? `${row.error.kind ?? ""}: ${row.error.message ?? ""}`}
          {plainError && (
            <details className="hint">
              <summary>Details</summary>
              {row.error.kind}: {row.error.message}
            </details>
          )}
        </div>
      )}
      {row.input !== undefined && (
        <details>
          <summary>input</summary>
          <Json value={row.input} />
        </details>
      )}
      {row.output !== undefined && (
        <details open={row.status === "completed" && JSON.stringify(row.output).length < 400}>
          <summary>output</summary>
          <Json value={row.output} />
        </details>
      )}
      {Array.isArray(row.logs) && row.logs.length > 0 && (
        <details>
          <summary>logs</summary>
          <Json value={row.logs} />
        </details>
      )}
      {reads.length > 0 && (
        <details>
          <summary>secrets used ({reads.length})</summary>
          <table>
            <tbody>
              {reads.map((r) => (
                <tr key={r.id}>
                  <td>
                    <code>{r.connector ? `${r.connector}/${r.name}` : r.name}</code> <span className="hint">{r.kind}</span>
                  </td>
                  <td className="hint">attempt {r.attempt}</td>
                  <td className="hint">{fmtTime(r.at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </details>
      )}
    </div>
  );
}

// Cancelling reverses what the run did by default (decision 0054): its
// completed steps' compensations run, newest first, before it ends.
function CancelRun({ run, onClose, onDone }: { run: string; onClose: () => void; onDone: () => void }) {
  const act = useAction();
  const cancel = (reverse: boolean) => void act.run(async () => (await post(`/v1/runs/${run}/cancel`, { reverse }), onDone()), reverse ? "Cancelling the run" : "Run cancelled");
  return (
    <Modal title="Cancel this run?" onClose={onClose}>
      <p>Nothing new starts. Steps already sent to a provider finish and record their results.</p>
      <p>
        <strong>Cancel and reverse</strong> then runs the reversal of every completed step that has one (a refund for a payment, for example), newest first, and ends the run.{" "}
        <strong>Cancel without reversing</strong> ends it now and leaves what it did as it is.
      </p>
      <ErrorBox error={act.error} />
      <div className="toolbar">
        <button className="danger" disabled={act.busy} onClick={() => cancel(true)}>
          Cancel and reverse
        </button>
        <button disabled={act.busy} onClick={() => cancel(false)}>
          Cancel without reversing
        </button>
        <button onClick={onClose}>Keep it running</button>
      </div>
    </Modal>
  );
}

function Resolve({ run, step, onClose, onDone }: { run: string; step: string; onClose: () => void; onDone: () => void }) {
  const [resolution, setResolution] = useState("completed");
  const [note, setNote] = useState("");
  const [output, setOutput] = useState<unknown>({});
  const [checked, setChecked] = useState(false);
  const act = useAction();
  return (
    <Modal title={`Resolve ${step}`} onClose={onClose}>
      <Field label="What the provider shows">
        <select value={resolution} onChange={(e) => setResolution(e.target.value)}>
          <option value="completed">It happened: record it as completed</option>
          <option value="retry">It did not happen: send it again, under a new reference</option>
          <option value="failed">It did not happen: fail the step</option>
        </select>
      </Field>
      {resolution === "retry" && (
        <label className="inline">
          <input type="checkbox" checked={checked} onChange={(e) => setChecked(e.target.checked)} /> I checked with the provider that this did not happen. It is sent again under a new reference, so if it did happen it happens twice.
        </label>
      )}
      {resolution === "completed" && (
        <Field data-technical label="Output to record (JSON)">
          <JsonInput value={output} onChange={setOutput} rows={5} />
        </Field>
      )}
      <Field label="Note (required, audited)" hint="e.g. Paystack dashboard shows TRF_x successful at 10:42">
        <VoiceTextarea rows={3} value={note} onChange={(e) => setNote(e.target.value)} />
      </Field>
      <ErrorBox error={act.error} />
      <div className="toolbar">
        <button
          className="primary"
          disabled={act.busy || !note || (resolution === "retry" && !checked)}
          onClick={() => void act.run(async () => (await post(`/v1/runs/${run}/steps/${encodeURIComponent(step)}/resolve`, { resolution, note, ...(resolution === "completed" && { output }) }), onDone()), "Step resolved")}
        >
          Resolve
        </button>
        <button onClick={onClose}>Cancel</button>
      </div>
    </Modal>
  );
}
