// The "Proposed fix" panel on a run's page (spec 12.2, docs/ai.md): what
// the repair pipeline made of a failed run. A patch shows its diff and the
// shadow run's evidence with Accept (publish and resume from the failed
// step) and Dismiss; a transient or credential failure shows its simple
// action; an uncertain write shows the reconcile action's answer for a
// person to resolve the parked step. Accepting is the person's own request,
// under their permissions; four-eyes publishing and promotion still apply.
import { Link } from "react-router-dom";
import { useRunAt } from "../lib/runAt";
import type { WorkflowDefinition } from "@sdk/wd";
import { get, post, type ConnectorInfo } from "../api";
import { changesOf } from "../lib/repairchanges";
import { useAuth } from "../auth";
import { Badge, ErrorBox, Json, fmtTime, useAction, useLoad } from "../ui";

interface TestOutcome {
  name: string;
  passed: boolean;
  status: string;
  failures?: string[];
}

interface Evidence {
  classification?: { class: string; certain: boolean; why: string };
  shadow?: { passed: boolean; status: string; steps: Record<string, string>; replayed: string[]; failures?: string[]; input_problems?: string[]; write_mismatches?: string[] };
  resumable?: boolean;
  regression?: TestOutcome;
  reproduces_failure?: boolean;
  model_test?: TestOutcome | null;
  existing_tests?: TestOutcome[];
  attempts?: number;
  feedback?: string[];
  // Once accepted onto a version published after the run's: that version,
  // and what the published merge changes in it.
  merged?: { onto: number; diff: string[] };
}

interface Repair {
  id: string;
  run_id: string;
  workflow_id: string;
  version: number;
  environment: string;
  reason: string;
  class: string | null;
  classified_by: string | null;
  step: string | null;
  status: string;
  explanation: string;
  action: { kind: string; label: string; step?: string; connector?: string; connection?: string; link?: string; reconcile?: { available: boolean; note?: string; result?: unknown } } | null;
  definition: unknown;
  diff: string[] | null;
  evidence: Evidence | null;
  attempts: number;
  model: string | null;
  total_tokens: number;
  error: string | null;
  created_at: string;
  draft_version: number | null;
  accepted_by: string | null;
  resumed_run_id: string | null;
  published_since: number | null;
}

const CLASS: Record<string, string> = {
  transient: "The service was not answering",
  credential: "Key or sign-in problem",
  data: "Unexpected data",
  schema_drift: "The service answers differently now",
  logic: "How the workflow is built",
  unknown_outcome: "Not known if it happened",
};

const STATUS: Record<string, string> = {
  analysing: "looking into it",
  proposed: "fix ready",
  action: "needs you",
  withheld: "no fix found",
  failed: "could not look",
  superseded: "no longer fits",
  awaiting_publish: "waiting for approval",
  awaiting_promotion: "not running yet",
  published: "published",
  resumed: "went on",
};

/** What the fix changes, step by step: what each setting was, and what it will be. */
function PlainChange({ repair: r }: { repair: Repair }) {
  const before = useLoad(() => get<{ definition: WorkflowDefinition }>(`/v1/workflows/${r.workflow_id}/versions/${r.version}`), [r.workflow_id, r.version]);
  const connectors = useLoad(() => get<{ connectors: ConnectorInfo[] }>("/v1/connectors"), []);
  if (before.error) return <ErrorBox error={before.error} />;
  if (!before.data || (!connectors.data && !connectors.error)) return <p className="hint">Loading…</p>;
  const changes = changesOf(before.data.definition, r.definition as WorkflowDefinition, connectors.data?.connectors ?? []);
  return (
    <ul data-testid="repair-changes">
      {changes.map((c, i) => (
        <li key={i}>
          <strong>{c.title}</strong>
          {c.whole === "added" && ": a new step."}
          {c.whole === "removed" && ": this step is taken out."}
          {!c.whole && c.settings.length === 0 && ": this changes. See the technical details."}
          {c.settings.length > 0 && (
            <ul>
              {c.settings.map((s, j) => (
                <li key={j}>
                  {s.label}: was {s.was}; will be <strong>{s.will}</strong>
                </li>
              ))}
            </ul>
          )}
        </li>
      ))}
    </ul>
  );
}

export function RepairPanel({ run, status, stepName }: { run: string; status: string; stepName: (id: string) => string }) {
  const { can } = useAuth();
  const act = useAction();
  const runAt = useRunAt();
  const relevant = ["failed", "needs_reconciliation", "completed"].includes(status);
  const { data, reload } = useLoad(
    () => (relevant ? get<{ repairs: Repair[]; same_failure?: { run_id: string; status: string } }>(`/v1/runs/${run}/repairs`) : Promise.resolve({ repairs: [] as Repair[], same_failure: undefined })),
    [run, relevant],
    relevant,
  );
  const r = data?.repairs.find((x) => x.status !== "dismissed");
  if (!r) {
    // An earlier run failed the same way: the fix is kept with it.
    const same = data?.same_failure;
    if (!same || status === "completed") return null;
    return (
      <div className="notice" data-testid="same-failure">
        <p>
          An earlier run of this workflow failed in the same way.{" "}
          {same.status === "proposed" ? "A fix is waiting there. Accepting it goes on with that run only, not this one." : same.status === "dismissed" ? "Its fix was set aside there." : "What was found is there."}{" "}
          <Link to={runAt(same.run_id)}>Open that run</Link>
        </p>
      </div>
    );
  }
  const ev = r.evidence ?? {};
  // A refusal can change the proposal too (superseded by a newer version): reload either way.
  const decide = (path: string) =>
    void act.run(async () => (await post(`/v1/repairs/${r.id}/${path}`), reload()), "Done").then((ok) => {
      if (!ok) reload();
    });
  const canAccept = can("run.resolve") && (r.status !== "proposed" || can("workflow.publish"));
  return (
    <div className="card" data-testid="repair-panel">
      <div className="toolbar" style={{ marginBottom: 4 }}>
        <h2 className="grow" style={{ margin: 0 }}>
          Proposed fix
        </h2>
        {r.class && <Badge value={ev.classification?.why === "it was not done in the time allowed" && r.class === ev.classification.class ? "Not done in time" : (CLASS[r.class] ?? r.class)} />}
        <Badge value={STATUS[r.status] ?? r.status} />
      </div>
      {r.status === "analysing" && <p className="hint">Finding out what went wrong…</p>}
      {r.explanation && <p>{r.status === "withheld" && r.classified_by === "model" ? `What the AI tried, which did not pass: ${r.explanation}` : r.explanation}</p>}
      <p className="hint">
        {r.step && (
          <>
            Step <strong title={r.step}>{stepName(r.step)}</strong> ·{" "}
          </>
        )}
        found by {r.classified_by === "model" ? "the AI" : "Taskiem"}
        {r.attempts > 0 && ` · the AI tried ${r.attempts === 1 ? "once" : `${r.attempts} times`}`} · {fmtTime(r.created_at)}
      </p>
      {r.error && <div className="notice">{r.error}</div>}

      {r.diff && r.diff.length > 0 && (
        <>
          <h3>Change to the workflow</h3>
          <PlainChange repair={r} />
          <details>
            <summary>Technical details</summary>
            <ul>
              {r.diff.map((d) => (
                <li key={d}>
                  <code>{d}</code>
                </li>
              ))}
            </ul>
            <Json value={r.definition} />
          </details>
        </>
      )}
      {r.status === "proposed" && r.published_since != null && (
        <div className="notice">
          The workflow has changed since this run: version {r.published_since} was published after version {r.version}. Accepting puts this fix into version {r.published_since}, checks it again and
          publishes that.
        </div>
      )}
      {ev.merged && (
        <>
          <h3>Put into the newer version</h3>
          <p className="hint">
            Version {r.draft_version} is version {ev.merged.onto} with this fix. What it changes in version {ev.merged.onto}:
          </p>
          <ul>
            {ev.merged.diff.map((d) => (
              <li key={d}>
                <code>{d}</code>
              </li>
            ))}
          </ul>
        </>
      )}

      {ev.shadow && (
        <>
          <h3>How it was checked</h3>
          <ul className="evidence">
            <li>
              Tried again with what this run recorded, with nothing sent: <Badge value={ev.shadow.passed ? "passed" : "failed"} />{" "}
              <span className="hint">
                {ev.shadow.replayed.length > 0 && `used again as they were: ${ev.shadow.replayed.map(stepName).join(", ")}`}
              </span>
            </li>
            {ev.regression && (
              <li>
                A test of what went wrong: <Badge value={ev.regression.passed ? "passed" : "failed"} />{" "}
                {ev.reproduces_failure && <span className="hint">version {r.version} fails it, as this run did</span>}
              </li>
            )}
            {ev.model_test && (
              <li>
                The AI's own test: <Badge value={ev.model_test.passed ? "passed" : "failed"} />
              </li>
            )}
            <li>
              The workflow's own tests: {ev.existing_tests?.length ? `${ev.existing_tests.filter((t) => t.passed).length} of ${ev.existing_tests.length} pass` : "none yet"}
            </li>
            <li>
              Going on from the failed step: {ev.resumable ? "safe: what is already done is not done again" : "not possible, because something already sent would change. The fix can be published for new runs only."}
            </li>
          </ul>
          {!!ev.feedback?.length && (
            <details>
              <summary>Why the last try did not pass</summary>
              <ul>
                {ev.feedback.map((f, i) => (
                  <li key={i}>{f}</li>
                ))}
              </ul>
            </details>
          )}
        </>
      )}

      {r.status === "withheld" && <div className="notice">The AI found no fix that passed its checks, so it offers none. Change the workflow yourself.</div>}
      {r.status === "superseded" && <div className="notice">The workflow has changed since, in the same place, so this fix no longer fits. Change the workflow yourself.</div>}

      {r.action?.kind === "reconnect" && (
        <p>
          Reconnect <code>{r.action.connection || r.action.connector}</code> in {r.environment}: <Link to={r.action.link ?? "/connections"}>Connections</Link>
        </p>
      )}
      {r.action?.kind === "reconcile" && (
        <>
          <h3>What the service says</h3>
          {r.action.reconcile?.available ? <Json value={r.action.reconcile.result} /> : <p className="hint">{r.action.reconcile?.note}</p>}
          {status === "needs_reconciliation" ? (
            <p className="hint">Check this with the service, then say what happened, above. The AI never does that for you.</p>
          ) : (
            <p className="hint">A person has said what happened. There is nothing more to do here.</p>
          )}
        </>
      )}
      {r.status === "awaiting_publish" && (
        <div className="notice">
          Version {r.draft_version} waits for a second person to approve publishing it (<Link to="/approvals">publish requests</Link>). The run resumes once it is published.
        </div>
      )}
      {r.status === "awaiting_promotion" && <div className="notice">Version {r.draft_version} is published but not yet running in {r.environment}. Promote it, then resume.</div>}
      {r.resumed_run_id && (
        <p>
          Resumed as <Link to={runAt(r.resumed_run_id)}>a new run</Link>
          {r.draft_version ? ` on version ${r.draft_version}` : ""}.
        </p>
      )}

      {r.status === "proposed" && !canAccept && <p className="hint">An owner or an admin accepts it.</p>}
      <ErrorBox error={act.error} />
      <div className="toolbar">
        {r.status === "proposed" && canAccept && (
          <button className="primary" disabled={act.busy} onClick={() => confirm(`${r.published_since != null ? `Put this fix into version ${r.published_since}, publish it` : "Publish the changed version"} and go on with this run from ${r.step ? `“${stepName(r.step)}”` : "the failed step"}? If your business has a second person approve what is published, they are asked first.`) && decide("accept")}>
            Accept: publish and resume
          </button>
        )}
        {r.status === "action" && (r.action?.kind === "retry" || r.action?.kind === "reconnect") && canAccept && status === "failed" && (
          <button className="primary" disabled={act.busy} onClick={() => decide("accept")}>
            Retry from the failed step
          </button>
        )}
        {r.status === "awaiting_promotion" && canAccept && (
          <button disabled={act.busy} onClick={() => decide("accept")}>
            Resume now
          </button>
        )}
        {can("run.resolve") && ["proposed", "action", "withheld", "awaiting_publish", "awaiting_promotion"].includes(r.status) && (
          <button disabled={act.busy} onClick={() => decide("dismiss")}>
            Dismiss
          </button>
        )}
      </div>
    </div>
  );
}
