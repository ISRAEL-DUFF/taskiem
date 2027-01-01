import { useEffect, useState } from "react";
import { Link, useParams, useSearchParams } from "react-router-dom";
import { get, type RunSummary, type WorkflowSummary } from "../api";
import { useAuth } from "../auth";
import { useEnvironments } from "../environments";
import { RowTable, Split, useSplit } from "../frame";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import { RunPage } from "./Run";
import { Badge, EmptyState, ErrorBox, Item, Items, PageHeader, Skeleton, useAction, useLoad } from "../ui";
import { Icon } from "../icons";
import { duration, statusWords } from "../lib/timeline";
import { startedByWords } from "../lib/home";
import { dayAfter, dayGroups, dayStart, filterRuns, runLook } from "../lib/lists";

const STATUSES = ["", "running", "waiting", "queued", "needs_reconciliation", "completed", "failed", "cancelled"];
const FILTERS = ["q", "status", "workflow", "env", "from", "to", "ref"];

/** /runs and /runs/:id: the list, and one run: its own page, or, wide enough,
 * beside the list. ?view=canvas has the run on a page of its own at any
 * width, for the canvas. */
export function RunsAndOne() {
  const { id } = useParams();
  const [params] = useSearchParams();
  const split = useSplit();
  if (id && (!split || params.get("view") === "canvas")) return <RunPage key={id} />;
  return <Runs openId={split ? (id ?? "") : undefined} />;
}

/** The list; `openId` set, empty or not, when it keeps the open one beside it. */
function Runs({ openId }: { openId?: string }) {
  const { me, can } = useAuth();
  const [params, setParams] = useSearchParams();
  const p = (k: string) => params.get(k) ?? "";
  const [q, status, workflow, env, from, to, ref] = FILTERS.map(p) as [string, string, string, string, string, string, string];
  // Status, workflow, environment, the reference (the run's correlation key,
  // spec 15.1) and the end of the range go to the API; the search and the
  // start of the range filter what it returned.
  const query = new URLSearchParams({ ...(status && { status }), ...(workflow && { workflow }), ...(env && { environment: env }), ...(ref && { correlation_key: ref }), ...(to && { before: dayAfter(to) }), limit: "50" });
  const { data, error } = useLoad(() => get<{ runs: RunSummary[] }>(`/v1/runs?${query}`), [status, workflow, env, ref, to], true);
  const workflows = useLoad(() => (can("workflow.read") ? get<{ workflows: WorkflowSummary[] }>("/v1/workflows") : Promise.resolve({ workflows: [] })), []);
  const envs = useEnvironments();
  // Who started each, by name, for whoever may list the members.
  const members = useLoad(() => (can("member.manage") ? get<{ members: { user_id: string; name: string; email: string }[] }>("/v1/members") : Promise.resolve({ members: [] })), []);
  const names = new Map((members.data?.members ?? []).map((m) => [m.user_id, m.name || m.email]));
  if (me?.user) names.set(me.user.id, me.user.name || me.user.email);
  const [more, setMore] = useState<RunSummary[]>([]);
  // Older pages belong to the filters they were read with, however those change.
  useEffect(() => setMore([]), [status, workflow, env, ref, to]);
  const act = useAction();
  const loaded = [...(data?.runs ?? []), ...more.filter((m) => !data?.runs.some((r) => r.id === m.id))];
  const runs = filterRuns(loaded, q, from, names);
  const last = loaded[loaded.length - 1];
  // Older pages can still hold matches until the oldest loaded run is before the range.
  const older = loaded.length >= 50 && !!last && (!from || new Date(last.started_at).getTime() >= dayStart(from));
  const filtered = FILTERS.some((k) => params.has(k));
  const set = (k: string, v: string) => {
    if (k !== "q") setMore([]);
    const next = new URLSearchParams(params);
    if (v) next.set(k, v);
    else next.delete(k);
    setParams(next, { replace: true });
  };
  const table = useMediaQuery(COLUMNS_FROM);
  const search = params.size > 0 ? `?${params}` : "";
  const head = (
      <PageHeader title="Activity" description="Every time a workflow runs: what started it, where it is now, and how long it took. The list refreshes itself." />
  );
  const list = (
    <>
      <div className="filters" role="search" aria-label="Filter runs">
        <label className="search">
          <span className="sr-only">Search runs</span>
          <Icon name="search" />
          <input type="search" placeholder="Search workflow, run ID or who started it" value={q} onChange={(e) => set("q", e.target.value)} />
        </label>
        <label>
          <select aria-label="Status" value={status} onChange={(e) => set("status", e.target.value)}>
            {STATUSES.map((s) => (
              <option key={s} value={s}>
                {s ? statusWords(s) : "All statuses"}
              </option>
            ))}
          </select>
        </label>
        <details className="more-filters" open={!!(workflow || env || ref || from || to) || undefined}>
          <summary>More filters</summary>
          <div className="filters">
            {(workflows.data?.workflows.length ?? 0) > 0 && (
              <label>
                <span className="sr-only">Workflow</span>
                <select value={workflow} onChange={(e) => set("workflow", e.target.value)}>
                  <option value="">All workflows</option>
                  {workflows.data?.workflows.map((w) => (
                    <option key={w.id} value={w.id}>
                      {w.name}
                    </option>
                  ))}
                </select>
              </label>
            )}
            <label>
              <span className="sr-only">Environment</span>
              <select value={env} onChange={(e) => set("env", e.target.value)}>
                <option value="">All environments</option>
                {(envs.data?.environments ?? []).map((x) => (
                  <option key={x.name} value={x.name}>
                    {x.name}
                  </option>
                ))}
              </select>
            </label>
            <label>
              <span className="sr-only">Reference</span>
              {/* An exact match on the server: sent on Enter or on leaving the box, not on every key. */}
              <input
                key={ref}
                type="search"
                placeholder="Order, payment or tool reference"
                defaultValue={ref}
                onBlur={(e) => e.target.value.trim() !== ref && set("ref", e.target.value.trim())}
                onKeyDown={(e) => e.key === "Enter" && set("ref", e.currentTarget.value.trim())}
              />
            </label>
            <label>
              Started from
              <input type="date" value={from} max={to || undefined} onChange={(e) => set("from", e.target.value)} />
            </label>
            <label>
              to
              <input type="date" aria-label="Started up to" value={to} min={from || undefined} onChange={(e) => set("to", e.target.value)} />
            </label>
          </div>
        </details>
        {filtered && (
          <button type="button" onClick={() => (setMore([]), setParams({}, { replace: true }))}>
            Clear filters
          </button>
        )}
      </div>
      <ErrorBox error={error ?? act.error} />
      {!data && !error && <Skeleton rows={6} />}
      {data && runs.length === 0 && !older &&
        (filtered ? (
          <EmptyState icon="search" action={<button onClick={() => (setMore([]), setParams({}, { replace: true }))}>Clear filters</button>}>
            No run matches these filters.
          </EmptyState>
        ) : (
          <EmptyState
            icon="runs"
            action={
              can("workflow.read") ? (
                <Link className="button primary" to="/workflows">
                  Pick a workflow to start
                </Link>
              ) : undefined
            }
          >
            Each run of a published workflow shows here, with its status and timeline. Nothing has run yet.
          </EmptyState>
        ))}
      {table && runs.length > 0 && (
        <RowTable
          caption="Runs, newest first"
          first="Workflow"
          cols={[{ label: "Started" }, { label: "Took" }, { label: "Status" }]}
          days={dayGroups(runs).map((g) => ({
            label: g.label,
            rows: g.runs.map((r) => {
              const look = runLook(r.status);
              return {
                id: r.id,
                testid: "run",
                to: `/runs/${r.id}${search}`,
                current: r.id === openId,
                lead: (
                  <span className={`run-look ${look.tone ?? "ok"}`}>
                    <Icon name={look.icon} />
                  </span>
                ),
                title: r.workflow,
                sub: runSub(r, names),
                cells: [runTime(r), r.ended_at ? duration(r.started_at, r.ended_at) : "–", <Badge value={r.status} />],
              };
            }),
          }))}
        />
      )}
      {!table && dayGroups(runs).map((g) => (
        <section className="panel day-group" key={g.label} aria-label={g.label}>
          <h2 className="day-head">{g.label}</h2>
          <Items>
            {g.runs.map((r) => {
              const look = runLook(r.status);
              return (
                <Item
                  key={r.id}
                  testid="run"
                  to={`/runs/${r.id}`}
                  icon={look.icon}
                  tone={look.tone}
                  title={r.workflow}
                  sub={runSub(r, names)}
                  side={runTime(r)}
                  sideSub={r.status === "completed" ? (r.ended_at ? duration(r.started_at, r.ended_at) : undefined) : <Badge value={r.status} />}
                />
              );
            })}
          </Items>
        </section>
      ))}
      {older && (
        <div className="toolbar" style={{ marginTop: 10 }}>
          <button
            disabled={act.busy}
            onClick={() =>
              void act.run(async () => {
                if (!last) return;
                const next = new URLSearchParams(query);
                next.set("before", last.started_at);
                const r = await get<{ runs: RunSummary[] }>(`/v1/runs?${next}`);
                setMore([...more, ...r.runs]);
              }, false)
            }
          >
            Load older runs
          </button>
        </div>
      )}
    </>
  );
  if (openId === undefined)
    return (
      <>
        {head}
        {list}
      </>
    );
  return <Split head={head} list={list} open={openId && <RunPage key={openId} beside />} label="The open run" closed={`/runs${search}`} />;
}

/** The version, the environment, and who started it, when that is a name. */
function runSub(r: RunSummary, names: Map<string, string>): string {
  return [`v${r.version}`, r.environment, r.started_by ? `by ${startedByWords(r.started_by, undefined, names)}` : ""].filter(Boolean).join(" · ");
}

function runTime(r: RunSummary): string {
  return new Date(r.started_at).toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });
}
