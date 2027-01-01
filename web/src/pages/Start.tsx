import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { ApiError, get, post, put, type CapabilityInfo, type ConnectorInfo, type JSONSchema, type Problem } from "../api";
import { useAdvanced, useAuth } from "../auth";
import { Help, useOnboarding } from "../onboarding";
import { ADD_EMAIL, stepWords, firstThings, formatDuration, sampleInput, starterTemplates } from "../lib/onboarding";
import { initialValues, toParams, type Template } from "../lib/templates";
import { Icon } from "../icons";
import { areaOn } from "../lib/areas";
import { Badge, ErrorBox, Field, JsonInput, Skeleton, useAction, useLoad } from "../ui";
import { ParamField, usesWords } from "./Templates";
import { NeedsList } from "./Readiness";
import { ProblemLine } from "../forms/ProblemLine";
import { plainValue, resolveSchema } from "../lib/values";
import { SchemaForm } from "../forms/SchemaForm";
import { NewConnection, startLink } from "./Connections";
import { ReceiveMoneyOffer } from "./ReceiveMoney";
import { StockOffer } from "./StorefrontStock";
import { needsConnection } from "../lib/connections";
import { isBooks } from "../builder/catalog";
import { railsForAll, templateCapabilities } from "../lib/capabilities";
import type { ConnectionName } from "../forms/ConnectionPicker";
import { OWN_TABLES, saidBeforePublish, type ReadyNeed, type Readiness } from "../lib/readiness";

// Get started (docs/onboarding.md): the checklist, derived from what the
// organisation has done, and the guided first workflow: pick a template,
// connect its app, create and publish it, run it once.

export function Start() {
  const { me, can } = useAuth();
  const { data, reload } = useOnboarding();
  const act = useAction();
  const [sent, setSent] = useState<string | null>(null);
  const nav = useNavigate();
  if (!data) return <Skeleton />;
  const more = areaOn(me?.areas, "money") ? firstThings(can) : [];
  const next = data.items.find((it) => !it.done);
  return (
    <>
      <div className="toolbar">
        <h1 className="grow" style={{ margin: 0 }}>
          Get started
        </h1>
        {!data.dismissed && can("workflow.edit") && (
          <button
            onClick={() =>
              confirm("Take Get started out of the menu for everybody in this business? Nothing you did is lost. No button brings it back to the menu, but the page stays: open it any time by typing /start after Taskiem's address.") &&
              void act.run(async () => (await post("/v1/onboarding/dismiss"), reload(), nav("/home")), false)
            }
          >
            Hide this
          </button>
        )}
      </div>
      <div className="run-desk late-cols start-desk">
        <div>
      <section className="hero" aria-label="Your setup">
        <div className="hero-top">
          <span className="hero-label">Your setup</span>
          {data.done === data.total && <span className="hero-tag">All done</span>}
        </div>
        <div className="hero-amount words" data-testid="onboarding-progress">
          {data.done} of {data.total} done
        </div>
        <div className="hero-bar" role="img" aria-label={`${Math.round((100 * data.done) / Math.max(1, data.total))}% done`}>
          <span style={{ width: `${(100 * data.done) / Math.max(1, data.total)}%` }} />
        </div>
        {next && <p className="hero-sub hero-next">Next: {stepWords(next.id, data).title}</p>}
      </section>
      <ErrorBox error={act.error} />
      {data.seconds_to_first_run !== null && (
        <div className="notice" role="status" data-testid="first-run-time">
          Your first successful run came {formatDuration(data.seconds_to_first_run)} after you signed up.
        </div>
      )}
      <ol className="checklist" aria-label="Checklist">
        {data.items.map((it, i) => {
          const c = stepWords(it.id, data);
          return (
            <li key={it.id} className={it.done ? "done" : ""} data-testid={`check-${it.id}`}>
              <span className="check" aria-label={it.done ? "done" : "to do"}>
                {it.done ? "✓" : i + 1}
              </span>
              <div className="grow">
                <strong>{c.title}</strong>
                <div className="hint">{c.text}</div>
              </div>
              {!it.done &&
                (it.id === "verify_email" && c !== ADD_EMAIL ? (
                  data.can_send_email && (
                    <button className="small" disabled={act.busy} onClick={() => void act.run(async () => setSent((await post<{ status?: string }>("/v1/me/email/verify/resend")).status ?? "Your email is confirmed."), false)}>
                      {c.action}
                    </button>
                  )
                ) : (
                  <Link className="button small" to={c.href}>
                    {c.action}
                  </Link>
                ))}
            </li>
          );
        })}
      </ol>
      {sent && <p role="status">{sent}</p>}
        </div>
        <div>
      {more.length > 0 && (
        <section aria-labelledby="get-paid">
          <h2 id="get-paid">Get paid and see your money</h2>
          <ul className="checklist">
            {more.map((f) => (
              <li key={f.id} data-testid={`first-${f.id}`}>
                <span className="list-icon">
                  <Icon name={f.id === "invoice" ? "invoices" : "money"} />
                </span>
                <div className="grow">
                  <strong>{f.title}</strong>
                  <div className="hint">{f.text}</div>
                </div>
                <Link className="button small" to={f.href}>
                  {f.action}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
      {can("invoice.read") && <ReceiveMoneyOffer />}
      {can("table.edit") && can("storefront.manage") && areaOn(me?.areas, "stock") && areaOn(me?.areas, "storefront") && <StockOffer />}
      {(me?.schools || me?.roles.includes("owner")) && can("school.read") && <SchoolStart on={!!me?.schools} owner={!!me?.roles.includes("owner")} />}
        </div>
      </div>
      {can("workflow.edit") && (
        <section>
          <h2>Your first workflow</h2>
          <p>Pick a ready workflow below. We walk you through connecting it, publishing it and running it once.</p>
          <TemplatePicker />
        </section>
      )}
      <Help topic="start" />
    </>
  );
}

/** The schools entry: for a business with the Schools area on, its pages and the school templates; for an owner without it, the offer to turn it on. */
function SchoolStart({ on, owner }: { on: boolean; owner: boolean }) {
  const { data, error } = useLoad(() => (on ? get<{ templates: Template[] }>("/v1/templates") : Promise.resolve(undefined)), [on]);
  const list = useMemo(() => (data?.templates ?? []).filter((t) => t.available && t.tags.includes("schools")).sort((a, b) => a.title.localeCompare(b.title)), [data]);
  if (!on) {
    if (!owner) return null;
    return (
      <section aria-labelledby="school-start" data-testid="school-start-off">
        <h2 id="school-start">Run a school?</h2>
        <p className="hint">
          Turn Schools on for students, families, term fees, each child's own account number, receipts, chasing, clearance and the daily close.{" "}
          <Link to="/settings/schools">Turn Schools on</Link>
        </p>
      </section>
    );
  }
  return (
    <section aria-labelledby="school-start" data-testid="school-start">
      <h2 id="school-start">Your school</h2>
      <p className="hint">
        <Link to="/schools/overview">Overview</Link>: the term's fees as they stand. <Link to="/schools">Students</Link>, <Link to="/schools/classes">classes and terms</Link>,{" "}
        <Link to="/schools/accounts">account numbers</Link>, <Link to="/schools/debtors">debtors</Link> and <Link to="/schools/clearance">clearance</Link>.
      </p>
      <ErrorBox error={error} />
      {list.length > 0 && (
        <>
          <p>Ready workflows for a school. Each walks you through publishing it and running it once.</p>
          <div className="template-grid">
            {list.map((t) => (
              <Link key={t.id} className="card template-card" to={`/start/guide?template=${t.id}`} data-testid={`school-template-${t.id}`}>
                <strong>{t.title}</strong>
                <span>{t.summary}</span>
              </Link>
            ))}
          </div>
        </>
      )}
    </section>
  );
}

/** The starter templates as cards; a card opens the guide. */
function TemplatePicker() {
  const { data, error } = useLoad(() => get<{ templates: Template[] }>("/v1/templates"), []);
  const names = useLoad(() => get<{ connections: ConnectionName[] }>("/v1/connection-names"), []);
  const list = useMemo(() => starterTemplates(data?.templates ?? [], (names.data?.connections ?? []).map((c) => c.connector)), [data, names.data]);
  const [all, setAll] = useState(false);
  const advanced = useAdvanced();
  return (
    <>
      <ErrorBox error={error} />
      <div className="template-grid">
        {(all ? list : list.slice(0, 6)).map((t) => (
          <Link key={t.id} className="card template-card" to={`/start/guide?template=${t.id}`}>
            <strong>{t.title}</strong>
            <span>{t.summary}</span>
            <span className="hint">
              {usesWords(t.connectors, advanced)}
              {t.needs_developer && " · needs a developer"}
            </span>
          </Link>
        ))}
      </div>
      {!all && list.length > 6 && <button onClick={() => setAll(true)}>Show all {list.length} templates</button>}
    </>
  );
}

const ENV = "prod"; // publishing deploys to every environment; runs default to prod

/** The guided first workflow, for one template. */
export function Guide() {
  const [params] = useSearchParams();
  const id = params.get("template");
  const { data: t, error } = useLoad(() => (id ? get<Template>(`/v1/templates/${id}`) : Promise.resolve(undefined)), [id]);
  if (!id) {
    return (
      <>
        <h1>Pick a template</h1>
        <TemplatePicker />
      </>
    );
  }
  return (
    <>
      <p>
        <Link to="/start">← Get started</Link>
      </p>
      <ErrorBox error={error} />
      {t && <GuideSteps key={t.id} t={t} />}
    </>
  );
}

function GuideSteps({ t }: { t: Template }) {
  const onboarding = useOnboarding();
  const [values, setValues] = useState(() => initialValues(t.params));
  const conns = useLoad(() => get<{ connections: ConnectionName[] }>("/v1/connection-names"), []); // read by all who can open this, connecting or not
  const connectors = useLoad(() => get<{ connectors: ConnectorInfo[] }>("/v1/connectors"), []);
  // Taskiem's own wallet (an iswallet account Taskiem keeps), offered first
  // where it can do what the template needs and this Taskiem offers it.
  const { can: canDo } = useAuth();
  const wallet = useLoad(
    () => (canDo("invoice.read") ? get<{ available: boolean; plan: boolean; on: boolean }>("/v1/settings/receive-money") : Promise.resolve(undefined)),
    [],
  );
  const vars = useLoad(() => get<{ variables: { environment: string; name: string }[] }>("/v1/variables"), []);
  const [wf, setWf] = useState<{ id: string; published: boolean; problems: Problem[] } | null>(null);

  // Which connection each connector uses: the template's connection
  // parameter for it, else "main". A connector without auth (notify)
  // needs none.
  // A template that runs on any rail (capability:pay_bank) needs one
  // connection whose payments account can do all it does.
  const caps = useLoad(() => (templateCapabilities(t.connectors).length > 0 ? get<{ capabilities: CapabilityInfo[] }>("/v1/capabilities") : Promise.resolve({ capabilities: [] })), [t.id]);
  const railNeed = (() => {
    const uses = templateCapabilities(t.connectors);
    if (uses.length === 0) return undefined;
    const rails = railsForAll(caps.data?.capabilities ?? [], uses);
    const p = t.params.find((x) => x.type === "connection" && (x.capability?.length ?? 0) > 0);
    const name = (p ? values[p.name] : "") || "";
    const capable = (conns.data?.connections ?? []).filter((c) => c.environment === ENV && rails.includes(c.connector) && (name === "" || c.name === name));
    return { rails, name, books: uses.every(isBooks), have: name === "" ? capable.length === 1 : capable.length > 0, using: capable[0] };
  })();
  const needs = t.connectors
    .filter((ref) => !ref.startsWith("capability:"))
    .map((ref) => {
      const cid = ref.split("@")[0];
      const p = t.params.find((x) => x.type === "connection" && x.connector === cid);
      const name = (p ? values[p.name] : "") || (cid === "xenibase" ? OWN_TABLES : "main");
      const have = !!conns.data?.connections.some((c) => c.connector === cid && c.name === name && c.environment === ENV);
      return { ref, cid, name, have, info: connectors.data?.connectors.find((c) => c.ref === ref || c.id === cid) };
    })
    .filter((n) => !n.info || needsConnection(n.info));
  const missingVars = t.variables.filter((v) => !vars.data?.variables.some((x) => x.name === v.name && x.environment === ENV));
  const connected =
    conns.data !== undefined &&
    connectors.data !== undefined &&
    needs.every((n) => n.have) &&
    (railNeed === undefined || railNeed.have) &&
    vars.data !== undefined &&
    missingVars.length === 0;

  return (
    <>
      <h1>{t.title}</h1>
      <p>{t.description}</p>
      <ol className="guide">
        <li>
          <h2>Fill in the details</h2>
          {t.params.length === 0 && <p className="hint">Nothing to fill in.</p>}
          {t.params.map((p) => (
            <ParamField
              key={p.name}
              param={p}
              params={t.params}
              values={values}
              value={values[p.name] ?? ""}
              onChange={(v) => setValues((old) => ({ ...old, [p.name]: v }))}
              onOther={(name, v) => setValues((old) => ({ ...old, [name]: v }))}
            />
          ))}
        </li>
        <li>
          <h2>{needs.length > 0 || railNeed ? `Connect ${[...needs.map((n) => (n.name === OWN_TABLES ? "your tables" : (n.info?.name ?? n.cid))), ...(railNeed ? [railNeed.books ? "your books" : "a payments account"] : [])].join(" and ")}` : "Connect"}</h2>
          {connectors.data && needs.length === 0 && !railNeed && t.variables.length === 0 && <p className="hint">Nothing to connect.</p>}
          {needs.map((n) =>
            n.name === OWN_TABLES ? (
              // The business's own tables: made on the Tables page, never connected.
              <p key={n.ref} data-testid="own-tables">
                {n.have ? (
                  <>
                    <Badge value="ok" /> It uses your business's own tables: nothing to connect.
                  </>
                ) : (
                  <>
                    It uses your business's own tables, and you have none yet. Make the table it uses on the <Link to="/tables">Tables</Link> page.
                  </>
                )}
              </p>
            ) : n.have ? (
              <p key={n.ref} data-testid={`connected-${n.cid}`}>
                <Badge value="ok" /> {n.info?.name ?? n.cid} is connected as <code>{n.name}</code>.
              </p>
            ) : (
              n.info && <ConnectForm key={n.ref} info={n.info} name={n.name} onDone={conns.reload} />
            ),
          )}
          {railNeed &&
            (railNeed.have && railNeed.using ? (
              <p data-testid="connected-rail">
                <Badge value="ok" /> {railNeed.books ? "It writes in" : "Payments go through"} {connectors.data?.connectors.find((c) => c.id === railNeed.using?.connector)?.name ?? railNeed.using.connector}, connected as <code>{railNeed.using.name}</code>.
              </p>
            ) : (
              <div aria-label={railNeed.books ? "Connect your books" : "Connect a payments account"}>
                <p className="hint">
                  {railNeed.name === "" && (conns.data?.connections ?? []).filter((c) => c.environment === ENV && railNeed.rails.includes(c.connector)).length > 1
                    ? `You have more than one ${railNeed.books ? "books service" : "payments account"} that can do this: choose one under Fill in the details.`
                    : `Connect the ${railNeed.books ? "books service" : "payments account"} it should use. Any of these can:`}
                </p>
                {wallet.data?.available && wallet.data.plan && !wallet.data.on && railNeed.rails.includes("iswallet") && (railNeed.name === "" || railNeed.name === "taskiem") && (
                  <p data-testid="rail-taskiem-wallet">
                    <Link className="button" to="/settings/payments">
                      Open a Taskiem wallet
                    </Link>{" "}
                    <span className="hint">No account to sign up for. Or connect one you already have:</span>
                  </p>
                )}
                {railNeed.rails.map((id) => {
                  const info = connectors.data?.connectors.find((c) => c.id === id);
                  return info && <ConnectForm key={id} info={info} name={railNeed.name || "main"} onDone={conns.reload} />;
                })}
              </div>
            ))}
          {t.variables.map((v) => (
            <VariableForm key={v.name} name={v.name} why={v.why} saved={!missingVars.includes(v)} onDone={vars.reload} />
          ))}
          <Help topic="connections" />
        </li>
        <li>
          <h2>{canDo("workflow.publish") ? "Create and publish" : "Create the draft"}</h2>
          <CreateAndPublish t={t} values={values} ready={connected} wf={wf} onDone={setWf} />
        </li>
        <li>
          <h2>Run it once</h2>
          {wf?.published ? <TestRun workflow={wf.id} onDone={onboarding.reload} /> : <p className="hint">{canDo("workflow.publish") ? "Publish first." : "Once it is published."}</p>}
        </li>
      </ol>
    </>
  );
}

/** Connects the service a template needs, on the guided screen, with its name fixed. */
function ConnectForm({ info, name, onDone }: { info: ConnectorInfo; name: string; onDone: () => void }) {
  const { can } = useAuth();
  const [open, setOpen] = useState(false);
  if (!can("connection.manage")) {
    return (
      <p className="hint" aria-label={`Connect ${info.name}`}>
        {info.name} is not connected yet. Ask the business's owner to connect it on the Connections page.
      </p>
    );
  }
  return (
    <div className="card" aria-label={`Connect ${info.name}`}>
      <button type="button" className="primary" onClick={() => setOpen(true)}>
        Connect {info.name}
      </button>
      {open && (
        <NewConnection connectors={[info]} preset={{ connector: info.id, environment: ENV, name }} onClose={() => setOpen(false)} onDone={() => (setOpen(false), onDone())} onLink={startLink} />
      )}
    </div>
  );
}

function VariableForm({ name, why, saved, onDone }: { name: string; why: string; saved: boolean; onDone: () => void }) {
  const { can } = useAuth();
  const [value, setValue] = useState("");
  const act = useAction();
  if (!saved && !can("secret.manage")) {
    return (
      <p className="hint">
        <code>{name}</code> is not set yet. {why} Ask the business's owner to set it.
      </p>
    );
  }
  if (saved) {
    return (
      <p data-testid={`variable-${name}`}>
        <Badge value="ok" /> <code>{name}</code> is set.
      </p>
    );
  }
  return (
    <form
      className="card"
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => (await put(`/v1/variables/${ENV}/${name}`, { value: plainValue(value) }), onDone()), "Saved");
      }}
    >
      <Field label={name} hint={why}>
        <input value={value} onChange={(e) => setValue(e.target.value)} required />
      </Field>
      <ErrorBox error={act.error} />
      <button type="submit" className="primary" disabled={act.busy}>
        Save {name}
      </button>
    </form>
  );
}

function CreateAndPublish({
  t,
  values,
  ready,
  wf,
  onDone,
}: {
  t: Template;
  values: Record<string, string>;
  ready: boolean;
  wf: { id: string; published: boolean; problems: Problem[] } | null;
  onDone: (wf: { id: string; published: boolean; problems: Problem[] }) => void;
}) {
  const act = useAction();
  // A builder makes the draft; an owner or an admin publishes it.
  const { can } = useAuth();
  const mayPublish = can("workflow.publish");
  // Made, but not ready to publish: what it needs, fixed here.
  const [needs, setNeeds] = useState<{ id: string; needs: ReadyNeed[] }>();
  // What to know first was shown (a payment nobody is asked about): the
  // next press publishes.
  const [told, setTold] = useState(false);
  const fieldErrors = act.error instanceof ApiError && Array.isArray(act.error.body.params) ? (act.error.body.params as { param: string; message: string }[]) : [];
  if (wf?.published) {
    return (
      <p role="status">
        <Badge value="published" /> <Link to={`/workflows/${wf.id}`}>Open it in the editor</Link>
      </p>
    );
  }
  return (
    <>
      {!mayPublish && !wf && <p className="hint">You can make the draft here. An owner or an admin publishes it.</p>}
      {!mayPublish && wf && wf.problems.length === 0 && (
        <p role="status">
          Saved as a draft. It does nothing until an owner or an admin publishes it. <Link to={`/workflows/${wf.id}`}>Open it in the editor</Link>
        </p>
      )}
      {mayPublish && !ready && <p className="hint">Connect it first: the workflow cannot run without its connection and settings.</p>}
      {wf && wf.problems.length > 0 && (
        <div className="error" role="alert">
          The draft needs changes before it can be published. <Link to={`/workflows/${wf.id}`}>Open it in the editor</Link>
          <ul>
            {wf.problems.map((p, i) => (
              <li key={i}>
                <ProblemLine p={p} />
              </li>
            ))}
          </ul>
        </div>
      )}
      {fieldErrors.length > 0 && (
        <ul className="error" role="alert">
          {fieldErrors.map((f) => (
            <li key={f.param}>{`${f.param}: ${f.message}`}</li>
          ))}
        </ul>
      )}
      <ErrorBox error={fieldErrors.length > 0 ? null : act.error} />
      {needs && (
        <NeedsList
          needs={needs.needs}
          onChanged={() => void get<Readiness>(`/v1/workflows/${needs.id}/versions/1/readiness`).then((r) => setNeeds({ id: needs.id, needs: r.needs }))}
        />
      )}
      {told && wf && (
        <p className="hint">
          It is saved, but not published yet. To change it first, <Link to={`/workflows/${wf.id}`}>open it in the editor</Link>.
        </p>
      )}
      <button
        className="primary"
        hidden={!mayPublish && !!wf}
        disabled={(mayPublish && !ready) || act.busy}
        onClick={() =>
          void act.run(async () => {
            let id = wf?.id;
            if (!id) {
              const r = await post<{ id: string; problems: Problem[] }>(`/v1/templates/${t.id}/instantiate`, { params: toParams(t.params, values) });
              id = r.id;
              if (r.problems.length > 0) {
                onDone({ id, published: false, problems: r.problems });
                return;
              }
            }
            if (!mayPublish) {
              onDone({ id, published: false, problems: [] });
              return;
            }
            if (!told) {
              const r = await get<Readiness>(`/v1/workflows/${id}/versions/1/readiness`);
              if (r.ready && saidBeforePublish(r.needs).length > 0) {
                setNeeds({ id, needs: r.needs });
                setTold(true);
                onDone({ id, published: false, problems: [] });
                return;
              }
            }
            let p: { state: string };
            try {
              p = await post<{ state: string }>(`/v1/workflows/${id}/versions/1/publish`);
            } catch (e) {
              if (e instanceof ApiError && e.status === 422 && e.body.code === "not_ready") {
                setNeeds({ id, needs: (e.body.needs as ReadyNeed[] | undefined) ?? [] });
                onDone({ id, published: false, problems: [] });
                return;
              }
              throw e;
            }
            setNeeds(undefined);
            onDone({ id, published: p.state === "published", problems: [] });
          }, false)
        }
      >
        {!mayPublish ? (act.busy ? "Saving…" : "Create the draft") : act.busy ? "Publishing…" : told ? "Publish anyway" : "Create and publish"}
      </button>
    </>
  );
}

const terminal = ["completed", "failed", "cancelled", "needs_reconciliation"];

function TestRun({ workflow, onDone }: { workflow: string; onDone: () => void }) {
  const version = useLoad(() => get<{ definition: { inputs?: { schema?: JSONSchema }; types?: Record<string, JSONSchema> } }>(`/v1/workflows/${workflow}/versions/1`), [workflow]);
  const [input, setInput] = useState<unknown>(undefined);
  const [advanced, setAdvanced] = useState(false);
  const schema = resolveSchema(version.data?.definition.inputs?.schema, version.data?.definition.types);
  const [run, setRun] = useState<string | null>(null);
  const act = useAction();
  useEffect(() => {
    if (version.data && input === undefined) setInput(sampleInput(version.data.definition.inputs?.schema, version.data.definition.types));
  }, [version.data, input]);
  const status = useLoad(() => (run ? get<{ run: { status: string } }>(`/v1/runs/${run}`) : Promise.resolve(undefined)), [run], !!run);
  const st = status.data?.run.status;
  const finished = st !== undefined && terminal.includes(st);
  useEffect(() => {
    if (st === "completed") onDone();
  }, [st, onDone]);
  return (
    <>
      {schema?.properties && !advanced ? (
        <>
          <p className="hint">What the run starts with, filled in with an example. Change it if you like.</p>
          <SchemaForm schema={schema} value={input as Record<string, unknown> | undefined} onChange={setInput} expressions={false} />
        </>
      ) : (
        <Field label="What it starts with" hint="Filled in with an example. Change it if you like.">
          <JsonInput value={input} onChange={setInput} rows={6} />
        </Field>
      )}
      {schema?.properties && (
        <label className="inline hint" data-technical>
          <input type="checkbox" checked={advanced} onChange={(e) => setAdvanced(e.target.checked)} /> Advanced: enter JSON
        </label>
      )}
      <ErrorBox error={act.error ?? version.error} />
      <p className="hint" data-testid="guide-run-real">This is a real run: any message or payment in the workflow happens for real. Put your own number or email to try it on yourself.</p>
      <div className="toolbar">
        <button
          className="primary"
          disabled={act.busy || (!!run && !finished)}
          onClick={() => void act.run(async () => setRun((await post<{ run_id: string }>(`/v1/workflows/${workflow}/runs`, { input: input ?? {}, environment: ENV })).run_id), "Run started")}
        >
          Run it now
        </button>
        {run && (
          <span data-testid="guide-run-status">
            <Badge value={st ?? "queued"} /> <Link to={`/runs/${run}`}>See every step</Link>
          </span>
        )}
      </div>
      {st === "completed" && (
        <p role="status" className="notice">
          It worked. Your workflow is live: it runs on its own from now on.
        </p>
      )}
      {finished && st !== "completed" && <p className="error">The run did not complete. Open it to see which step stopped and why.</p>}
    </>
  );
}
