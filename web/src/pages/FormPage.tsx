// One form (docs/forms.md, In the web app): how it stands and what came in,
// its questions as people meet them, its link and its code for a website,
// when it is open, and what happens with an answer. /forms/:id is where
// members fill it in, so its page is /forms/:id/manage.
import { useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import type { WorkflowDefinition } from "@sdk/wd";
import { get, post, type WorkflowSummary } from "../api";
import { useAuth } from "../auth";
import { stepTitle } from "../builder/look";
import { FormView } from "../forms/FormView";
import { RowTable } from "../frame";
import { Icon } from "../icons";
import { DEVICE_TYPES, FIELD_TYPES, embedSnippet, fieldTypeOf, labelOf, pagesOf, type FormSchema, type FormTriggerConfig } from "../lib/forms";
import { formEditor } from "../lib/formList";
import { linkRows, type SentLink } from "../lib/formlinks";
import { EmptyState, ErrorBox, Modal, PageHeader, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import { toast } from "../toast";
import { ACCESS, Copy, FormBadge, FormSettings, MakeLinks, formLink, respondentText, useDeleteForm, useFormStatus, useRestoreForm, type FormInfo, type FormSubmission } from "./Forms";
import { KeepLeavers } from "./StorefrontLeft";
import { ProveWebsiteFirst, SellSheet, sitesWords } from "./SellForm";

interface Asked {
  config: FormTriggerConfig;
  schema: FormSchema;
  steps: string[];
}

export function FormPage() {
  const { id = "" } = useParams();
  const { data, error, reload } = useLoad(() => get<{ forms: FormInfo[]; sites?: string[] }>("/v1/forms?deleted=include"), []);
  if (error && !data) return <ErrorBox error={error} />;
  if (!data) return <Skeleton rows={6} label="Loading the form…" />;
  const form = data.forms.find((f) => f.id === id);
  if (!form)
    return (
      <>
        <PageHeader title="Form" />
        <EmptyState icon="forms" action={<Link className="button" to="/forms">All forms</Link>}>
          This form is not here. It may belong to another business.
        </EmptyState>
      </>
    );
  return <OneForm key={form.id} form={form} sites={data.sites} onChange={reload} />;
}

function OneForm({ form: f, sites, onChange }: { form: FormInfo; sites?: string[]; onChange: () => void }) {
  const { can } = useAuth();
  const status = useFormStatus(f, onChange);
  const back = useRestoreForm(f, onChange);
  const nav = useNavigate();
  const remove = useDeleteForm(() => nav("/forms"));
  const [settings, setSettings] = useState(false);
  const [links, setLinks] = useState(false);
  const [preview, setPreview] = useState(false);
  // What people are asked now is the version that is live, not the latest draft.
  const doc = useLoad(
    () =>
      get<{ definition: WorkflowDefinition }>(`/v1/workflows/${f.workflow_id}/versions/${f.version}`).then(({ definition: d }): Asked => ({
        config: ((d.trigger as { config?: FormTriggerConfig }).config ?? {}) as FormTriggerConfig,
        schema: ((d.inputs as { schema?: FormSchema } | undefined)?.schema ?? { type: "object" }) as FormSchema,
        steps: (d.steps ?? []).map((s) => stepTitle(s)),
      })),
    [f.workflow_id, f.version],
  );
  const flow = useLoad(() => get<{ workflow: WorkflowSummary }>(`/v1/workflows/${f.workflow_id}`), [f.workflow_id]);
  const reads = can("run.read");
  const latest = useLoad(() => (reads ? get<{ submissions: FormSubmission[] }>(`/v1/form-submissions?form=${encodeURIComponent(f.id)}&limit=5`) : Promise.resolve({ submissions: [] as FormSubmission[] })), [f.id, reads]);
  const title = f.title || f.workflow;
  const link = formLink(f);
  const edit = can("workflow.edit");
  const publish = can("workflow.publish") && f.status !== "suspended" && !f.deleted_at;
  // One that sells is an order form now: nothing waits for the form.
  const waiting = !f.sells_as && f.environment === "prod" && (flow.data?.workflow.latest_version ?? 0) > f.version;
  const answers = `/forms/${f.id}/submissions`;
  return (
    <>
      <p className="crumbs">
        <Link to="/forms">Forms</Link>
      </p>
      <PageHeader
        title={title}
        actions={
          <>
            {back.go && (
              <button className="primary" disabled={back.act.busy} onClick={() => void back.go?.()}>
                Bring it back
              </button>
            )}
            {edit && !f.deleted_at && (
              <Link className="button primary" to={formEditor(f.workflow_id)}>
                <Icon name="note" />
                Edit the form
              </Link>
            )}
            {status.pause && (
              <button disabled={status.act.busy} onClick={() => void status.pause?.()}>
                Pause
              </button>
            )}
            {status.resume && (
              <button disabled={status.act.busy} onClick={() => void status.resume?.()}>
                {f.status === "closed" ? "Reopen" : "Resume"}
              </button>
            )}
            {status.close && (
              <button disabled={status.act.busy} onClick={() => void status.close?.()}>
                Close
              </button>
            )}
            {!f.deleted_at && remove.form && (
              <button
                className="danger"
                disabled={remove.act.busy || !!f.sells_as}
                title={f.sells_as ? "It sells on your page: turn its order form off under Fronts first" : undefined}
                onClick={() => void remove.form?.(f)}
              >
                Delete
              </button>
            )}
          </>
        }
      />
      <p className="form-stands">
        <FormBadge form={f} /> <span>{ACCESS[f.access]}</span>
        {f.environment !== "prod" && <span>{f.environment}</span>}
      </p>
      <ErrorBox error={status.act.error ?? remove.act.error ?? back.act.error} />
      {f.deleted_at && (
        <div className="notice" role="note">
          This form was deleted, so its link does not work. Its answers stay until they are {f.kept_days ? `${f.kept_days} days` : "too"} old, and it can be brought back at the same link.
        </div>
      )}
      {f.status === "suspended" && (
        <div className="error">
          Taskiem stopped this form{f.suspended_reason ? `: ${f.suspended_reason}` : "."} It takes no answers. To have it looked at again, contact Taskiem
          support.
        </div>
      )}
      {waiting && !f.deleted_at && (
        <div className="notice" role="note">
          You have changes to this form that are not published, so people do not see them yet. {edit && <Link to={formEditor(f.workflow_id)}>See the changes</Link>}
        </div>
      )}
      <div className="run-desk form-manage">
        <div>
          <dl className="form-figures" aria-label="Answers">
            <div>
              <dt>This week</dt>
              <dd>{f.submissions_this_week.toLocaleString()}</dd>
            </div>
            <div>
              <dt>In all</dt>
              <dd>{f.submissions.toLocaleString()}</dd>
            </div>
            {f.max_submissions && (
              <div>
                <dt>Still takes</dt>
                <dd>{Math.max(0, f.max_submissions - f.submissions).toLocaleString()}</dd>
              </div>
            )}
          </dl>
          {reads && (
            <section className="card" aria-labelledby="form-latest">
              <div className="card-head">
                <h2 id="form-latest">Latest answers</h2>
                {(latest.data?.submissions.length ?? 0) > 0 && <Link to={answers}>See all</Link>}
              </div>
              <ErrorBox error={latest.error} />
              {!latest.data && !latest.error && <Skeleton rows={2} label="Loading the answers…" />}
              {latest.data?.submissions.length === 0 && <p className="hint">Nobody has filled it in yet.{link && " Share its link to get the first answer."}</p>}
              {(latest.data?.submissions.length ?? 0) > 0 && (
                <RowTable
                  caption="Latest answers"
                  first="Reference"
                  cols={[{ label: "From", under: 560 }, { label: "Sent" }]}
                  rows={latest.data?.submissions.map((s) => ({
                    id: s.id,
                    testid: "form-answer",
                    to: `${answers}?answer=${s.id}`,
                    title: s.reference,
                    sub: <span className="then-560">{respondentText(s.respondent, s.channel)}</span>,
                    cells: [respondentText(s.respondent, s.channel), <span className="nowrap">{fmtTime(s.created_at)}</span>],
                  }))}
                />
              )}
            </section>
          )}
          <section className="card" aria-labelledby="form-asks">
            <div className="card-head">
              <h2 id="form-asks">What it asks</h2>
              {doc.data && !f.sells_as && <button onClick={() => setPreview(true)}>See it as people do</button>}
            </div>
            <ErrorBox error={doc.error} />
            {!doc.data && !doc.error && <Skeleton rows={3} label="Loading the questions…" />}
            {f.sells_as ? (
              <p className="hint">
                It is an order form now: it asks what the buyer wants, their name and phone number, how they get it and how they pay, and the other questions this form had. Those
                questions cannot be changed any more. To ask something else, make a new form and sell with that one.
              </p>
            ) : (
              doc.data && <Questions asked={doc.data} />
            )}
          </section>
        </div>
        <div>
          {!f.deleted_at && <section className="card" aria-labelledby="form-share">
            <h2 id="form-share">Share it</h2>
            {f.access === "link" ? (
              <>
                <p className="hint">Each person gets a link of their own, used once.</p>
                {can("form.links") && f.status !== "suspended" && (
                  <button className="primary" onClick={() => setLinks(true)}>
                    Make links
                  </button>
                )}
                {can("form.links") && <SentLinks key={String(links)} form={f} />}
              </>
            ) : link ? (
              <>
                <div className="share-line">
                  <code>{link}</code>
                  <Copy text={link} label={`Copy the link to ${title}`} />
                </div>
                {f.access === "members" ? <Link to={`/forms/${f.id}`}>Fill it in</Link> : <a href={link} target="_blank" rel="noreferrer">Open it</a>}
              </>
            ) : (
              <p className="hint">Its link shows here once this Taskiem has an address for forms.</p>
            )}
            {f.embed_url && f.access === "public" && (
              <>
                <h3>On your website</h3>
                {sites?.length === 0 ? (
                  <ProveWebsiteFirst />
                ) : (
                  <>
                    <div className="share-line">
                      <code>{embedSnippet(f.embed_url, title)}</code>
                      <Copy text={embedSnippet(f.embed_url, title)} label={`Copy the embed code of ${title}`} />
                    </div>
                    <p className="hint">{sites ? `Shows on ${sitesWords(sites)}; any other website shows a note instead.` : "Works on your verified websites only."}</p>
                  </>
                )}
              </>
            )}
          </section>}
          <section className="card" aria-labelledby="form-open">
            <h2 id="form-open">When it is open</h2>
            <dl className="kv">
              <dt>Opens</dt>
              <dd>{f.opens_at ? fmtTime(f.opens_at) : "Now"}</dd>
              <dt>Closes</dt>
              <dd>{f.closes_at ? fmtTime(f.closes_at) : "No end"}</dd>
              <dt>Most answers</dt>
              <dd>{f.max_submissions ? f.max_submissions.toLocaleString() : "No limit"}</dd>
              {f.closed_message && (
                <>
                  <dt>When closed</dt>
                  <dd>{f.closed_message}</dd>
                </>
              )}
            </dl>
            {publish && <button onClick={() => setSettings(true)}>Change times and limit</button>}
          </section>
          <section className="card" aria-labelledby="form-then">
            <h2 id="form-then">When someone fills it in</h2>
            {doc.data && doc.data.steps.length > 0 && (
              <ol className="form-steps">
                {doc.data.steps.map((s, i) => (
                  <li key={i}>{s}</li>
                ))}
              </ol>
            )}
            <p className="hint">
              Done by the workflow <Link to={`/workflows/${f.workflow_id}`}>{f.workflow}</Link>.
            </p>
          </section>
          {!f.deleted_at && <Selling form={f} onChange={onChange} />}
        </div>
      </div>
      {preview && doc.data && (
        <Modal title="As people see it" onClose={() => setPreview(false)}>
          <FormView title={doc.data.config.title ?? title} description={doc.data.config.description} schema={doc.data.schema} pages={doc.data.config.pages} preview />
          <div className="toolbar">
            <button onClick={() => setPreview(false)}>Done</button>
          </div>
        </Modal>
      )}
      {settings && <FormSettings form={f} onClose={() => setSettings(false)} onSaved={() => (setSettings(false), onChange())} />}
      {links && <MakeLinks form={f} onClose={() => setLinks(false)} />}
    </>
  );
}

/** The one-time links made so far: who has not used theirs, and a way to stop
 * one sent to the wrong person. The links themselves are never shown again. */
function SentLinks({ form: f }: { form: FormInfo }) {
  const { data, error, reload } = useLoad(() => get<{ links: SentLink[] }>(`/v1/forms/${f.id}/links`), [f.id]);
  const act = useAction();
  const rows = linkRows(data?.links ?? [], fmtTime);
  const stop = (ids: string[], title: string) => {
    if (!confirm(`Stop ${ids.length === 1 ? "this link" : `these ${ids.length} links`} (${title})? ${ids.length === 1 ? "It opens" : "They open"} the form no more, and cannot be started again.`)) return;
    void act.run(async () => {
      await post(`/v1/forms/${f.id}/links/stop`, { links: ids });
      reload();
    }, ids.length === 1 ? "Link stopped" : "Links stopped");
  };
  if (error) return <ErrorBox error={error} />;
  if (rows.length === 0) return null;
  return (
    <div data-testid="sent-links">
      <h3>Links you made</h3>
      <ErrorBox error={act.error} />
      <ul className="plain-list">
        {rows.map((r) => (
          <li key={r.id} className="row">
            <span className="grow">
              {r.title}
              <span className="hint block">{r.says}</span>
            </span>
            {r.waiting.length > 0 && (
              <button className="small" disabled={act.busy} aria-label={`Stop: ${r.title}`} onClick={() => stop(r.waiting, r.title)}>
                Stop
              </button>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
}

/** What the form asks, in its order, under its pages' names when it has several. */
function Questions({ asked }: { asked: Asked }) {
  const props = asked.schema.properties ?? {};
  const must = new Set(asked.schema.required ?? []);
  const pages = pagesOf(asked.config.pages, asked.schema);
  const rows = (names: string[]) =>
    names.flatMap((name) => {
      const p = props[name];
      if (!p) return [];
      const type = fieldTypeOf(p);
      const kind = [...FIELD_TYPES, ...DEVICE_TYPES].find(([t]) => t === type)?.[1] ?? type;
      const choices = p.enum ?? p.items?.enum;
      return [
        {
          id: name,
          testid: "form-question",
          title: labelOf(name, p),
          sub: (
            <>
              {p["x-form"]?.help && <span className="block">{p["x-form"].help}</span>}
              {choices && <span className="block">{choices.map(String).join(", ")}</span>}
              <span className="then-560">{kind}</span>
            </>
          ),
          cells: [kind, must.has(name) ? "Yes" : "No"],
        },
      ];
    });
  if (pages.every((p) => p.fields.length === 0)) return <p className="hint">It asks nothing yet.</p>;
  const cols = [{ label: "Kind", under: 560 as const }, { label: "Must answer" }];
  if (pages.length === 1) return <RowTable caption="Questions" first="Question" cols={cols} rows={rows(pages[0]?.fields ?? [])} />;
  return <RowTable caption="Questions, by page" first="Question" cols={cols} days={pages.map((p, i) => ({ key: String(i), label: p.title || `Page ${i + 1}`, rows: rows(p.fields) }))} />;
}

/** Selling with the form (forms that sell §5.1): a live public form becomes
 * the storefront's order form, keeping its address. */
function Selling({ form: f, onChange }: { form: FormInfo; onChange: () => void }) {
  const { can } = useAuth();
  const [selling, setSelling] = useState(false);
  const [sold, setSold] = useState<{ url?: string; warnings: string[] } | null>(null);
  const may = can("workflow.publish") && can("storefront.manage") && f.environment === "prod" && f.status === "live" && f.access === "public" && !f.sells_as;
  if (!may && !f.sells_as && !sold) return null;
  return (
    <section className="card" aria-labelledby="form-sell">
      <h2 id="form-sell">Sell with it</h2>
      {f.sells_as || sold ? (
        <div role="status">
          <p>
            This form sells on your page now: its link and its code on your website lead to your order form there.{" "}
            {sold?.url && (
              <a href={sold.url} target="_blank" rel="noreferrer">
                Open it
              </a>
            )}
          </p>
          <p>
            <Link to="/storefront/fronts">Open its page under Fronts</Link>. Its packages cannot be changed yet: to sell others, make a new form and turn this one off.
          </p>
          {f.sells_as && <KeepLeavers actionId={f.sells_as} label={f.title || f.workflow} />}
          {sold?.warnings.map((w) => (
            <p key={w} className="hint">
              {w}
            </p>
          ))}
        </div>
      ) : (
        <>
          <p className="hint">Add a product and its prices, and the form takes orders on your page.</p>
          <button onClick={() => setSelling(true)}>Sell something with this form</button>
        </>
      )}
      {selling && (
        <SellSheet
          title="Sell something with this form"
          formId={f.id}
          workflowId={f.workflow_id}
          defaultLabel={(f.title || "Order now").slice(0, 40)}
          onClose={() => setSelling(false)}
          onDone={(s) => {
            setSelling(false);
            setSold(s);
            toast("This form sells on your page now");
            onChange();
          }}
        />
      )}
    </section>
  );
}
