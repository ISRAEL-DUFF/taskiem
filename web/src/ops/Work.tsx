// A business's automation, and one run by its id
// (docs/operator-console.md#automation-of-a-business). Read only, and by
// status, time and kind of error: names and contents are the business's.

import { useState, type FormEvent, type ReactNode } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { ApiError } from "../api";
import { ErrorBox, useLoad } from "../ui";
import { many } from "./business";
import { opsGet, type OpsApprovalOpen, type OpsConnection, type OpsRun, type OpsRunStep, type OpsWork } from "./client";
import { Remind } from "./Remind";
import { BusinessLink } from "./Orders";
import { faultWords, runIn, runStatus, runWords, service, startsWords, stepWords, when } from "./work";

const short = (id: string) => id.slice(0, 8);

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="card" aria-label={title}>
      <h2>{title}</h2>
      {children}
    </section>
  );
}

function Approval({ a, tenant, onDone }: { a: OpsApprovalOpen; tenant: string; onDone: () => void }) {
  return (
    <li>
      Since {when(a.requested_at)}
      {a.required > 1 && `, ${a.yes} of ${a.required} said yes`}
      {a.timeout_at && `, until ${when(a.timeout_at)}`} · <Link to={`/ops/runs/${a.run_id}`}>its run</Link>
      <RemindApproval run={a.run_id} tenant={tenant} askedAt={a.asked_at} onDone={onDone} />
    </li>
  );
}

const RemindApproval = ({ run, tenant, ...p }: { run: string; tenant: string; askedAt: string | null; onDone: () => void }) => (
  <Remind
    {...p}
    op="ops.approval.remind"
    target={run}
    path={`/tenants/${tenant}/approvals/${run}/remind`}
    button="Remind who may approve it"
    hint="Those who may say yes or no are told that something waits, in Taskiem and on their chats. Staff never approve anything for a business."
  />
);

function Connection({ c, tenant, onDone }: { c: OpsConnection; tenant: string; onDone: () => void }) {
  const state = c.status === "active" ? "connected" : c.status === "expired" ? "the service refused it, so it has to be connected again" : "turned off";
  return (
    <li>
      {service(c.service).replace(/^./, (x) => x.toUpperCase())}: {state} <span className="hint">{[c.environment !== "prod" && c.environment, c.ours && "Taskiem’s own account for it", `made ${when(c.made_at)}`].filter(Boolean).join(", ")}</span>
      {c.changed > 0 && <div className="hint">{many(c.changed, "answer")} of it stopped looking as before.</div>}
      {!c.ours && (
        <Remind
          op="ops.connection.remind"
          target={c.id}
          path={`/tenants/${tenant}/connections/${c.id}/remind`}
          askedAt={c.asked_at}
          onDone={onDone}
          button={`Ask for ${service(c.service)} to be connected again`}
          hint="Those who look after its connections are sent the page that connects it again, in Taskiem and on their chats. Never ask for a key or a password."
        />
      )}
    </li>
  );
}

/** A business's workflows, runs, approvals and connections. */
export function Work() {
  const { id = "" } = useParams();
  const { data, error, reload } = useLoad(() => opsGet<{ tenant: { id: string; name: string }; work: OpsWork }>(`/tenants/${id}/work`), [id]);
  if (!data) return <>{error ? <ErrorBox error={error} /> : <div className="empty">Loading…</div>}</>;
  const { tenant, work: w } = data;
  return (
    <>
      <p className="crumbs">
        <Link to={`/ops/tenants/${tenant.id}`}>{tenant.name}</Link>
      </p>
      <h1>Workflows, runs and connections</h1>
      <p className="hint">Workflows go by the first letters of their id: the business sees the whole of it in a workflow’s address. Their names and what is in them are not shown.</p>
      <div className="ops-cards">
        <Section title="To look at">
          {w.trouble.length === 0 ? (
            <p className="hint">No run failed in 30 days, or waits for someone to check it.</p>
          ) : (
            <ul data-testid="ops-trouble">
              {w.trouble.map((t) => (
                <li key={t.id}>
                  <Link to={`/ops/runs/${t.id}`}>
                    {runStatus(t.status)} {when(t.started_at)}
                  </Link>{" "}
                  <span className="hint">workflow {short(t.workflow_id)}</span>
                  {t.fault && <div className="hint">{faultWords(t.fault)}</div>}
                </li>
              ))}
            </ul>
          )}
          {w.trouble.length === 30 && <p className="hint">The newest 30.</p>}
          {w.queued > 0 && (
            <p>
              {many(w.queued, "run")} {w.queued === 1 ? "waits" : "wait"} for a turn{w.queued_plan > 0 ? `, ${w.queued_plan} for its plan’s limit` : ""}.
            </p>
          )}
        </Section>
        <Section title="Waiting for a yes">
          {w.approvals.length === 0 ? (
            <p className="hint">Nothing.</p>
          ) : (
            <ul>
              {w.approvals.map((a) => (
                <Approval key={`${a.run_id}${a.requested_at}`} a={a} tenant={tenant.id} onDone={reload} />
              ))}
            </ul>
          )}
        </Section>
        <Section title="Connections">
          {w.connections.length === 0 ? (
            <p className="hint">None.</p>
          ) : (
            <ul>
              {w.connections.map((c) => (
                <Connection key={c.id} c={c} tenant={tenant.id} onDone={reload} />
              ))}
            </ul>
          )}
        </Section>
        <Section title="Workflows">
          {w.workflows.length === 0 ? (
            <p className="hint">None.</p>
          ) : (
            <ul>
              {w.workflows.map((f) => (
                <li key={f.id}>
                  <code>{short(f.id)}</code> {startsWords(f)}
                  {!f.live && ", not live"}
                  <div className="hint">
                    {[f.runs ? `${many(f.runs, "run")} this week${f.failed ? `, ${f.failed} failed` : ""}${f.stuck ? `, ${f.stuck} to check` : ""}` : "No runs this week", f.next_fire_at && `next ${when(f.next_fire_at)}`].filter(Boolean).join(" · ")}
                  </div>
                </li>
              ))}
            </ul>
          )}
          {w.workflows_total > w.workflows.length && <p className="hint">The {w.workflows.length} with trouble or used last, of {w.workflows_total}.</p>}
        </Section>
        {(w.polls.length > 0 || w.refused.length > 0) && (
          <Section title="What starts them">
            <ul>
              {w.polls.map((p, i) => (
                <li key={i}>
                  {service(p.service).replace(/^./, (x) => x.toUpperCase())}: {p.polled_at ? `asked for news ${when(p.polled_at)}` : "not asked yet"}
                  {p.fault && <div className="hint">{faultWords({ ...p.fault, connector: p.service })}</div>}
                </li>
              ))}
              {w.refused.map((x) => (
                <li key={x.kind + x.reason}>
                  {many(x.hits, "call")} from {x.kind === "webhook" ? "other systems" : "connected services"} started nothing this week: the business was {x.reason} <span className="hint">{when(x.last_at)}</span>
                </li>
              ))}
            </ul>
          </Section>
        )}
      </div>
    </>
  );
}

function RunSearch({ value = "" }: { value?: string }) {
  const nav = useNavigate();
  const [typed, setTyped] = useState(value);
  const id = runIn(typed);
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (id) nav(`/ops/runs/${id}`);
  };
  return (
    <form className="toolbar" role="search" onSubmit={submit}>
      <input aria-label="A run’s id or address" type="search" autoComplete="off" placeholder="https://…/runs/0193…" value={typed} maxLength={300} onChange={(e) => setTyped(e.target.value)} />
      <button type="submit" disabled={!id}>
        Find
      </button>
    </form>
  );
}

export function FindRun() {
  return (
    <>
      <h1>Find a run</h1>
      <p className="hint">Paste the address of the run’s page, or its whole id. To see a business’s own, open the business. Every look is recorded with your name.</p>
      <RunSearch />
    </>
  );
}

type Found = {
  tenant: { id: string; name: string };
  run: OpsRun;
  workflow_id: string;
  by_person: boolean;
  order: string | null;
  parent_id: string | null;
  steps: OpsRunStep[];
  approvals: OpsApprovalOpen[];
  asked_at: string | null;
};

export function Run() {
  const { id = "" } = useParams();
  const { data, error, reload } = useLoad(() => opsGet<Found>(`/runs/${encodeURIComponent(id)}`), [id]);
  if (!data)
    return (
      <>
        <h1>Find a run</h1>
        <RunSearch key={id} value={id} />
        {error instanceof ApiError && error.status === 404 ? (
          <div className="empty">No run has that id. It may be too old: a business’s plan says how long runs are kept.</div>
        ) : error ? (
          <ErrorBox error={error} />
        ) : (
          <div className="empty">Loading…</div>
        )}
      </>
    );
  const { run, tenant } = data;
  return (
    <>
      <p className="crumbs">
        <Link to="/ops/runs">Find a run</Link>
      </p>
      <h1>A run of {tenant.name}</h1>
      <p data-testid="ops-run-stands">{runWords(run)}</p>
      <p>
        With <BusinessLink tenant={tenant} /> · started {when(run.started_at)} {data.by_person ? "by a person" : "by itself"}
        {run.environment !== "prod" && ` · in ${run.environment}`} · workflow <code>{short(data.workflow_id)}</code> · <Link to={`/ops/tenants/${tenant.id}/work`}>its workflows</Link>
        {data.order && (
          <>
            {" · for order "}
            <Link to={`/ops/orders/${encodeURIComponent(data.order)}`}>{data.order}</Link>
          </>
        )}
        {data.parent_id && (
          <>
            {" · "}
            <Link to={`/ops/runs/${data.parent_id}`}>the run that started it</Link>
          </>
        )}
      </p>
      {data.approvals.length > 0 && <RemindApproval run={run.id} tenant={tenant.id} askedAt={data.asked_at} onDone={reload} />}
      <Section title="Its steps">
        {data.steps.length === 0 ? (
          <p className="hint">None yet.</p>
        ) : (
          <ol data-testid="ops-run-steps">
            {data.steps.map((s, i) => (
              <li key={i}>
                {stepWords(s)} <span className="hint">{when(s.at)}</span>
              </li>
            ))}
          </ol>
        )}
        {data.steps.length === 200 && <p className="hint">The first 200.</p>}
        <p className="hint">What a step was given and what came back are not shown.</p>
      </Section>
    </>
  );
}
