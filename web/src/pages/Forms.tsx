// The organisation's forms (docs/forms.md, In the web app): the list, with
// what is done to a form most on its row (its own page is FormPage.tsx);
// opening times; one-time links for link forms; and the submissions,
// masked unless revealed.
import { useState } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { formWorkflow, type AfterAnswer } from "../lib/newform";
import { del, get, patch, post, type WorkflowSummary } from "../api";
import { RowTable, Split, useSplit } from "../frame";
import { useAdvanced, useAuth } from "../auth";
import { formDrafts, formEditor, formMatches, formPage, formState, listedForms } from "../lib/formList";
import { COLUMNS_FROM } from "../lib/frame";
import { useMediaQuery } from "../kit";
import { labelOf, linksCSV, maskContact, parseRecipients, showAnswer, type FieldSchema, type FormSchema } from "../lib/forms";
import { saveFile } from "../lib/saveFile";
import { Badge, EmptyState, ErrorBox, Field, Items, Modal, PageHeader, Row, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import { Icon } from "../icons";
import { VoiceTextarea } from "../voiceType";

export interface FormInfo {
  id: string;
  public_id: string;
  workflow_id: string;
  workflow: string;
  environment: string;
  version: number;
  title: string;
  access: "public" | "link" | "members";
  status: "live" | "paused" | "closed" | "suspended";
  opens_at: string | null;
  closes_at: string | null;
  max_submissions: number | null;
  submissions: number;
  submissions_this_week: number;
  closed_message: string | null;
  url: string;
  embed_url: string;
  /** How many days its answers and files are kept. */
  kept_days?: number;
  /** The storefront's order form this form became (Sell something with this form). */
  sells_as?: string | null;
  /** When it was deleted: such forms are listed only when asked for. */
  deleted_at?: string | null;
  /** Why Taskiem stopped the form, while it is suspended. */
  suspended_reason?: string | null;
}

export interface FormSubmission {
  id: string;
  reference: string;
  form_id: string | null;
  request_id: string | null;
  answers: Record<string, unknown>;
  respondent: Record<string, unknown>;
  channel: string;
  run_id: string | null;
  status: "received" | "started" | "answered" | "refused";
  message: string | null;
  note: string | null;
  created_at: string;
  files?: { id: string; field: string; name: string; type: string; size: number }[];
}

interface MintedLink {
  id: string;
  url: string;
  to?: string;
  expires_at: string;
}

export const ACCESS: Record<FormInfo["access"], string> = { public: "Anyone with the link", link: "One-time links", members: "Members, in the app" };

/** The address to open a form at: its own, or the app's for members forms. */
export const formLink = (f: FormInfo) => f.url || (f.access === "members" ? `${window.location.origin}/forms/${f.id}` : "");

export function Copy({ text, label }: { text: string; label: string }) {
  const [done, setDone] = useState(false);
  return (
    <button
      type="button"
      className="small"
      aria-label={label}
      onClick={() => {
        void navigator.clipboard?.writeText(text).then(() => {
          setDone(true);
          setTimeout(() => setDone(false), 1500);
        });
      }}
    >
      {done ? "Copied" : "Copy"}
    </button>
  );
}

/** How long answers stay, said where someone may count on them. */
export const keptWords = (days: number | undefined) =>
  days ? `Answers and files are kept here for ${days} days, then deleted for good. To keep them longer, add a step that saves them in one of your tables.` : "";

/** A new form and the workflow behind it (no-technical-steps N8). */
function NewForm({ onClose, keptDays }: { onClose: () => void; keptDays?: number }) {
  const nav = useNavigate();
  const [title, setTitle] = useState("");
  const [after, setAfter] = useState<AfterAnswer>("tell");
  const act = useAction();
  return (
    <Modal title="New form" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            const r = await post<{ id: string }>("/v1/workflows", { name: title.trim(), definition: formWorkflow(title, after) });
            nav(`/workflows/${r.id}?tab=settings`);
          }, false);
        }}
      >
        <Field label="What the form is called" hint="People see it at the top of the form. Up to 80 letters.">
          <input value={title} maxLength={80} onChange={(e) => setTitle(e.target.value)} required autoFocus placeholder="e.g. Join the waiting list" />
        </Field>
        <fieldset>
          <legend>When someone fills it in</legend>
          <label className="choice">
            <input type="radio" name="after" checked={after === "tell"} onChange={() => setAfter("tell")} /> Tell me on WhatsApp (or by email)
          </label>
          <label className="choice">
            <input type="radio" name="after" checked={after === "collect"} onChange={() => setAfter("collect")} /> Just keep the answers here
          </label>
        </fieldset>
        {keptDays && <p className="hint">{keptWords(keptDays)}</p>}
        <p className="hint">Next you choose its questions; publish it to get its link.</p>
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || !title.trim()}>
            Make the form
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** Turning a form on and off, from the list and from its page. */
export function useFormStatus(f: FormInfo, onChange: () => void) {
  const { can } = useAuth();
  const act = useAction();
  const set = (status: string, done: string) => act.run(async () => (await patch(`/v1/forms/${f.id}`, { status }), onChange()), done);
  // A form that sells is turned on and off under Fronts; a suspended one by nobody here.
  const may = can("workflow.publish") && f.status !== "suspended" && !f.sells_as && !f.deleted_at;
  return {
    act,
    pause: may && f.status === "live" ? () => set("paused", "Paused") : undefined,
    resume: may && f.status !== "live" ? () => set("live", "Taking answers again") : undefined,
    close: may && f.status !== "closed" ? () => (confirm(`Close "${f.title || f.workflow}"? People see its closed message until it is reopened.`) ? set("closed", "Closed") : undefined) : undefined,
  };
}

/** Bringing a deleted form back, at the same link. */
export function useRestoreForm(f: FormInfo, onChange: () => void) {
  const { can } = useAuth();
  const act = useAction();
  const may = !!f.deleted_at && can("workflow.publish");
  return { act, go: may ? () => act.run(async () => (await post(`/v1/forms/${f.id}/restore`, {}), onChange()), "The form is back, at the same link") : undefined };
}

/** Deleting a form, or one not published yet (by its workflow), after
 * saying what stops and what stays. */
export function useDeleteForm(onGone: () => void) {
  const { can } = useAuth();
  const act = useAction();
  if (!can("workflow.publish")) return { act, form: undefined, draft: undefined };
  const go = (id: string, question: string) =>
    confirm(question) ? act.run(async () => (await del(`/v1/forms/${id}`), onGone()), "Form deleted") : undefined;
  return {
    act,
    form: (f: FormInfo) =>
      go(
        f.id,
        `Delete "${f.title || f.workflow}"? Its link and its place on your website stop working at once, and nothing more runs from it. The answers you have stay until they are ${f.kept_days ? `${f.kept_days} days` : "too"} old, and you can bring it back: choose Deleted in your list of forms.`,
      ),
    draft: (d: { workflow_id: string; title: string }) => go(d.workflow_id, `Delete "${d.title}"? It was never published, so it has no answers.`),
  };
}

/** How a form stands, as its badge. */
export function FormBadge({ form }: { form: FormInfo }) {
  const s = formState(form, new Date(), fmtTime);
  return <span className={`badge said ${s.tone}`}>{s.words}</span>;
}

/** Where a form runs, said only where some form runs outside prod. */
const placeOf = (f: FormInfo) => (f.environment === "prod" ? "Live" : f.environment);

const SHOWS: [string, string][] = [
  ["", "All forms"],
  ["open", "Taking answers"],
  ["shut", "Not taking answers"],
  ["draft", "Not published"],
  ["deleted", "Deleted"],
];

export function Forms() {
  const { can } = useAuth();
  const [making, setMaking] = useState(false);
  const [params, setParams] = useSearchParams();
  const q = params.get("q") ?? "";
  const show = params.get("show") ?? "";
  const set = (key: string, value: string) => {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value);
    else next.delete(key);
    setParams(next, { replace: true });
  };
  const { data, error, reload } = useLoad(() => get<{ forms: FormInfo[]; sites?: string[]; kept_days?: number }>("/v1/forms?deleted=include"), []);
  // A form not published yet has no form of its own on the server: its
  // workflow says what it will be. Not read, the list is still whole.
  const flows = useLoad(() => get<{ workflows: WorkflowSummary[] }>("/v1/workflows").catch(() => ({ workflows: [] as WorkflowSummary[] })), []);
  const columns = useMediaQuery(COLUMNS_FROM);
  const every = listedForms(data?.forms ?? [], useAdvanced());
  const forms = every.filter((f) => !f.deleted_at);
  const gone = every.filter((f) => f.deleted_at);
  const remove = useDeleteForm(() => (reload(), flows.reload()));
  const drafts = data && flows.data ? formDrafts(flows.data.workflows, data.forms) : [];
  const total = forms.length + drafts.length;
  const places = forms.some((f) => f.environment !== "prod");
  const shown = (show === "deleted" ? gone : forms).filter((f) => formMatches(q, f.title, f.workflow) && (!show || show === "deleted" || formState(f, new Date(), fmtTime).group === show));
  const shownDrafts = drafts.filter((d) => formMatches(q, d.title) && (!show || show === "draft"));
  const find = total > 5 || gone.length > 0 || !!q || !!show;
  const ready = !!data && !!flows.data;
  return (
    <>
      <PageHeader
        title="Forms"
        description="Forms in front of your workflows: share the link, put it on your website, and see what comes in."
        actions={
          can("workflow.edit") && (
            <button className="primary" onClick={() => setMaking(true)}>
              <Icon name="plus" />
              New form
            </button>
          )
        }
      />
      {making && <NewForm onClose={() => setMaking(false)} keptDays={data?.kept_days} />}
      <ErrorBox error={error} />
      {!ready && !error && <Skeleton rows={4} label="Loading your forms…" />}
      <ErrorBox error={remove.act.error} />
      {ready && total === 0 && show !== "deleted" && (
        <EmptyState
          icon="forms"
          action={
            gone.length > 0 ? (
              <button onClick={() => set("show", "deleted")}>See the forms you deleted</button>
            ) : can("workflow.edit") ? (
              <button onClick={() => setMaking(true)}>Make your first form</button>
            ) : undefined
          }
        >
          {gone.length > 0
            ? `You have no forms now. You deleted ${gone.length === 1 ? "one, and can bring it back" : `${gone.length}, and can bring them back`}.`
            : "No forms yet. A form collects answers from your customers or team and starts a workflow with them."}
        </EmptyState>
      )}
      {ready && find && (
        <div className="find-bar">
          <label className="field grow">
            <span className="sr-only">Search forms</span>
            <input type="search" value={q} placeholder="Search forms" onChange={(e) => set("q", e.target.value)} />
          </label>
          <div className="field">
            <select aria-label="Which forms to show" value={show} onChange={(e) => set("show", e.target.value)}>
              {SHOWS.filter(([v]) => v !== "deleted" || gone.length > 0 || show === v).map(([v, words]) => (
                <option key={v} value={v}>
                  {words}
                </option>
              ))}
            </select>
          </div>
        </div>
      )}
      {ready && (total > 0 || show === "deleted") && shown.length + shownDrafts.length === 0 && (
        <EmptyState icon="search" action={<button onClick={() => setParams({}, { replace: true })}>Show every form</button>}>
          No form matches.
        </EmptyState>
      )}
      {ready && shown.length + shownDrafts.length > 0 && columns && (
        <RowTable
          caption="Forms"
          first="Form"
          cols={[{ label: "Status" }, { label: "Who fills it in", under: 860 }, { label: "This week", num: true, under: 700 }, { label: "Answers", num: true }, { label: "Actions" }]}
          rows={[
            ...shownDrafts.map((d) => ({
              id: d.workflow_id,
              testid: "form-draft",
              to: formEditor(d.workflow_id),
              lead: <Icon name="forms" />,
              title: d.title,
              sub: `Made ${fmtTime(d.created_at)}`,
              cells: [
                <span className="badge said muted">Not published</span>,
                "–",
                "–",
                "–",
                <span className="row-do">
                  <Link className="button" to={formEditor(d.workflow_id)}>
                    {can("workflow.edit") ? "Finish it" : "See it"}
                    <span className="sr-only"> {d.title}</span>
                  </Link>
                  <DeleteDraft draft={d} remove={remove} />
                </span>,
              ],
            })),
            ...shown.map((f) => ({
              id: f.id,
              testid: "form-row",
              to: formPage(f.id),
              lead: <Icon name="forms" />,
              title: f.title || f.workflow,
              sub: (
                <>
                  {places && <span>{placeOf(f)}</span>}
                  <span className="then-860">{ACCESS[f.access]}</span>
                  <span className="then-700">{f.submissions_this_week} answers this week</span>
                </>
              ),
              cells: [<FormBadge form={f} />, ACCESS[f.access], f.submissions_this_week.toLocaleString(), f.submissions.toLocaleString(), <FormButtons form={f} onChange={reload} remove={remove} />],
            })),
          ]}
        />
      )}
      {ready && shown.length + shownDrafts.length > 0 && !columns && (
        <Items label="Forms">
          {shownDrafts.map((d) => (
            <Row key={d.workflow_id} icon="forms" tone="muted" title={<Link to={formEditor(d.workflow_id)}>{d.title}</Link>} side={<span className="badge said muted">Not published</span>} sub={<span className="sub">Made {fmtTime(d.created_at)}</span>} testid="form-draft">
              <Link className="button" to={formEditor(d.workflow_id)}>
                {can("workflow.edit") ? "Finish it" : "See it"}
                <span className="sr-only"> {d.title}</span>
              </Link>
              <DeleteDraft draft={d} remove={remove} />
            </Row>
          ))}
          {shown.map((f) => (
            <Row
              key={f.id}
              icon="forms"
              title={<Link to={formPage(f.id)}>{f.title || f.workflow}</Link>}
              side={<FormBadge form={f} />}
              sub={
                <span className="sub">
                  {places && `${placeOf(f)} · `}
                  {ACCESS[f.access]} · {f.submissions_this_week} this week, {f.submissions.toLocaleString()} in all
                </span>
              }
              testid="form-row"
            >
              <FormButtons form={f} onChange={reload} remove={remove} bare />
            </Row>
          ))}
        </Items>
      )}
    </>
  );
}

type Remove = ReturnType<typeof useDeleteForm>;

function DeleteDraft({ draft: d, remove }: { draft: { workflow_id: string; title: string }; remove: Remove }) {
  if (!remove.draft) return null;
  return (
    <button type="button" className="danger" disabled={remove.act.busy} onClick={() => void remove.draft?.(d)}>
      Delete<span className="sr-only"> {d.title}</span>
    </button>
  );
}

/** What is done to a form most, on its row; the rest is on its page, on a
 * phone (bare) Delete too. */
function FormButtons({ form: f, onChange, remove, bare }: { form: FormInfo; onChange: () => void; remove: Remove; bare?: boolean }) {
  const { can } = useAuth();
  const s = useFormStatus(f, onChange);
  const back = useRestoreForm(f, onChange);
  const of = <span className="sr-only"> {f.title || f.workflow}</span>;
  const buttons = (
    <>
      {back.go && (
        <button type="button" disabled={back.act.busy} onClick={() => void back.go?.()}>
          Bring it back{of}
        </button>
      )}
      {!f.deleted_at && can("workflow.edit") && (
        <Link className="button" to={formEditor(f.workflow_id)}>
          Edit{of}
        </Link>
      )}
      {can("run.read") && (
        <Link className="button" to={`/forms/${f.id}/submissions`}>
          Answers{of}
        </Link>
      )}
      {s.pause && (
        <button type="button" disabled={s.act.busy} onClick={() => void s.pause?.()}>
          Pause{of}
        </button>
      )}
      {s.resume && (
        <button type="button" disabled={s.act.busy} onClick={() => void s.resume?.()}>
          {f.status === "closed" ? "Reopen" : "Resume"}
          {of}
        </button>
      )}
      {!bare && !f.deleted_at && !f.sells_as && remove.form && (
        <button type="button" className="danger" disabled={remove.act.busy} onClick={() => void remove.form?.(f)}>
          Delete{of}
        </button>
      )}
      <ErrorBox error={s.act.error ?? back.act.error} />
    </>
  );
  return bare ? buttons : <span className="row-do">{buttons}</span>;
}

/** datetime-local value of an RFC 3339 time, in the browser's zone. */
function toLocal(s: string | null): string {
  if (!s) return "";
  const d = new Date(s);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function FormSettings({ form: f, onClose, onSaved }: { form: FormInfo; onClose: () => void; onSaved: () => void }) {
  const [opens, setOpens] = useState(toLocal(f.opens_at));
  const [closes, setCloses] = useState(toLocal(f.closes_at));
  const [max, setMax] = useState(f.max_submissions ? String(f.max_submissions) : "");
  const [message, setMessage] = useState(f.closed_message ?? "");
  const act = useAction();
  const save = () =>
    act.run(async () => {
      const body: Record<string, unknown> = {};
      const clear: string[] = [];
      if (opens && closes && new Date(closes) <= new Date(opens)) throw new Error("The form would close before it opens. Choose a closing time after the opening time.");
      if (opens) body.opens_at = new Date(opens).toISOString();
      else if (f.opens_at) clear.push("opens_at");
      if (closes) body.closes_at = new Date(closes).toISOString();
      else if (f.closes_at) clear.push("closes_at");
      if (max) {
        const n = Number(max);
        if (!Number.isInteger(n) || n < 1) throw new Error("The limit is a whole number, at least 1.");
        body.max_submissions = n;
      } else if (f.max_submissions) clear.push("max_submissions");
      if (message.trim()) body.closed_message = message.trim();
      else if (f.closed_message) clear.push("closed_message");
      if (clear.length) body.clear = clear;
      await patch(`/v1/forms/${f.id}`, body);
      onSaved();
    }, "Saved");
  return (
    <Modal title={`Opening times: ${f.title}`} onClose={onClose}>
      <div className="row">
        <Field label="Opens at" hint="Empty: open now">
          <input type="datetime-local" value={opens} onChange={(e) => setOpens(e.target.value)} />
        </Field>
        <Field label="Closes at" hint="Empty: no end">
          <input type="datetime-local" value={closes} onChange={(e) => setCloses(e.target.value)} />
        </Field>
      </div>
      <Field label="At most this many answers" hint="Empty: no limit">
        <input type="number" min={1} value={max} onChange={(e) => setMax(e.target.value)} />
      </Field>
      <Field label="Closed message" hint="Shown when the form is closed or paused; up to 300 characters, no links">
        <VoiceTextarea rows={2} maxLength={300} value={message} onChange={(e) => setMessage(e.target.value)} />
      </Field>
      <ErrorBox error={act.error} />
      <div className="toolbar">
        <button className="primary" disabled={act.busy} onClick={() => void save()}>
          Save
        </button>
        <button onClick={onClose}>Cancel</button>
      </div>
    </Modal>
  );
}

export function MakeLinks({ form: f, onClose }: { form: FormInfo; onClose: () => void }) {
  const [mode, setMode] = useState<"count" | "list">("count");
  const [count, setCount] = useState("10");
  const [list, setList] = useState("");
  const [days, setDays] = useState("7");
  const [made, setMade] = useState<MintedLink[]>();
  const act = useAction();
  const parsed = parseRecipients(list);
  const make = () =>
    act.run(async () => {
      const expires_in_days = Number(days);
      if (!Number.isInteger(expires_in_days) || expires_in_days < 1 || expires_in_days > 30) throw new Error("Links last 1 to 30 days.");
      let body: Record<string, unknown>;
      if (mode === "count") {
        const n = Number(count);
        if (!Number.isInteger(n) || n < 1 || n > 500) throw new Error("Make 1 to 500 links at a time.");
        body = { count: n, expires_in_days };
      } else {
        if (parsed.bad.length) throw new Error(`These are not phone numbers or email addresses: ${parsed.bad.join(", ")}`);
        if (parsed.to.length === 0) throw new Error("Paste at least one phone number or email address.");
        if (parsed.to.length > 500) throw new Error("Up to 500 people at a time.");
        body = { to: parsed.to, expires_in_days };
      }
      const r = await post<{ links: MintedLink[] }>(`/v1/forms/${f.id}/links`, body);
      // Whoever made them sees each person as they typed them, here and in
      // the file they download; the server keeps and says only the end.
      setMade(r.links.map((l, i) => (mode === "list" && parsed.to[i] ? { ...l, to: Object.values(parsed.to[i])[0] as string } : l)));
    }, false);
  // The CSV is made on the click and let go straight after (lib/saveFile.ts).
  const download = () => {
    if (made) saveFile(new Blob([linksCSV(made)], { type: "text/csv" }), `${f.public_id}-links.csv`);
  };
  return (
    <Modal title={`One-time links: ${f.title}`} onClose={onClose}>
      {made ? (
        <div role="status">
          <p>
            {made.length} link{made.length === 1 ? "" : "s"}, each used once, until {fmtTime(made[0]?.expires_at)}. Copy them now: they are not shown again.
          </p>
          <div className="toolbar">
            <Copy text={made.map((l) => l.url).join("\n")} label="Copy every link" />
            <button type="button" onClick={download}>
              Download CSV
            </button>
          </div>
          <ul className="link-list" aria-label="The links">
            {made.map((l) => (
              <li key={l.id}>
                <code className="secret-once">{l.url}</code>
                <span className="hint">For {l.to ?? "anyone holding it"}</span>
              </li>
            ))}
          </ul>
          <div className="toolbar">
            <button onClick={onClose}>Done</button>
          </div>
        </div>
      ) : (
        <>
          <fieldset>
            <legend>Links</legend>
            <label className="choice">
              <input type="radio" name="links-mode" checked={mode === "count"} onChange={() => setMode("count")} /> A number of open links, to hand out
            </label>
            <label className="choice">
              <input type="radio" name="links-mode" checked={mode === "list"} onChange={() => setMode("list")} /> One for each person: the link also asks for a code sent to them
            </label>
          </fieldset>
          {mode === "count" ? (
            <Field label="How many">
              <input type="number" min={1} max={500} value={count} onChange={(e) => setCount(e.target.value)} />
            </Field>
          ) : (
            <Field label="Phone numbers or email addresses" hint={`One per line. ${parsed.to.length} found${parsed.bad.length ? `; not a phone number or email address: ${parsed.bad.join(", ")}` : ""}.`}>
              <textarea rows={6} value={list} onChange={(e) => setList(e.target.value)} placeholder={"0803 123 4567\nada@example.com"} />
            </Field>
          )}
          <Field label="Days until they expire" hint="1 to 30">
            <input type="number" min={1} max={30} value={days} onChange={(e) => setDays(e.target.value)} />
          </Field>
          <ErrorBox error={act.error} />
          <div className="toolbar">
            <button className="primary" disabled={act.busy} onClick={() => void make()}>
              Make links
            </button>
            <button onClick={onClose}>Cancel</button>
          </div>
        </>
      )}
    </Modal>
  );
}

/** A form's submissions, newest first. */
export function FormSubmissions() {
  const { id = "" } = useParams();
  const forms = useLoad(() => get<{ forms: FormInfo[] }>("/v1/forms?deleted=include"), []);
  const subs = useLoad(() => get<{ submissions: FormSubmission[] }>(`/v1/form-submissions?form=${encodeURIComponent(id)}&limit=100`), [id]);
  // The open one is in the address: on a wide window its answers stand
  // beside the list, narrower over it.
  const split = useSplit();
  const [params, setParams] = useSearchParams();
  const open = params.get("answer") ?? "";
  const setOpen = (answer: string) => setParams(answer ? { answer } : {}, { replace: true });
  const closed = `/forms/${id}/submissions`;
  const form = forms.data?.forms.find((f) => f.id === id);
  // The questions in their own words, as the form asks them now.
  const asked = useLoad(
    () =>
      form
        ? get<{ definition: { inputs?: { schema?: FormSchema } } }>(`/v1/workflows/${form.workflow_id}/versions/${form.version}`).then(
            (r) => r.definition.inputs?.schema?.properties ?? {},
            () => ({}),
          )
        : Promise.resolve({}),
    [form?.workflow_id, form?.version],
  );
  return (
    <>
      <PageHeader
        title={form ? `Answers: ${form.title}` : "Answers"}
        description={
          <>
            Personal answers are masked. {keptWords(form?.kept_days)} {form && <Link to={formPage(id)}>About this form</Link>} <Link to="/forms">All forms</Link>
          </>
        }
      />
      <ErrorBox error={subs.error ?? forms.error} />
      {!subs.data && !subs.error && <Skeleton rows={4} label="Loading the answers…" />}
      {subs.data?.submissions.length === 0 && <EmptyState icon="forms">No answers yet.</EmptyState>}
      {split && subs.data && subs.data.submissions.length > 0 && (
        <Split
          at={open}
          closed={closed}
          label="The open answers"
          list={
            <RowTable
              caption="Answers, newest first"
              first="Reference"
              cols={[{ label: "From", under: 560 }, { label: "Sent" }, { label: "Status" }]}
              rows={subs.data.submissions.map((s) => ({
                id: s.id,
                to: `${closed}?answer=${s.id}`,
                title: s.reference,
                sub: (
                  <>
                    <span className="then-560">{respondentText(s.respondent, s.channel)}</span>
                    {s.note}
                  </>
                ),
                lead: (
                  <span className="list-icon" aria-hidden="true">
                    <Icon name="forms" />
                  </span>
                ),
                cells: [respondentText(s.respondent, s.channel), fmtTime(s.created_at), <Badge key="s" value={s.status} />],
                current: s.id === open,
                testid: "submission",
              }))}
            />
          }
          open={
            open && (
              <div className="open-one" key={open}>
                <h2>Answers {subs.data.submissions.find((s) => s.id === open)?.reference}</h2>
                <SubmissionAnswers id={open} asked={asked.data} />
              </div>
            )
          }
        />
      )}
      {!split && subs.data && subs.data.submissions.length > 0 && (
        <Items label="Answers">
          {subs.data.submissions.map((s) => (
            <Row
              key={s.id}
              icon="forms"
              title={s.reference}
              side={<Badge value={s.status} />}
              sub={
                <span className="sub">
                  {respondentText(s.respondent, s.channel)} · {fmtTime(s.created_at)}
                  {s.note && <span className="block">{s.note}</span>}
                </span>
              }
              testid="submission"
            >
              <button type="button" className="small" aria-expanded={open === s.id} onClick={() => setOpen(open === s.id ? "" : s.id)}>
                See the answers<span className="sr-only"> to {s.reference}</span>
              </button>
              {s.run_id && (
                <Link className="button small" to={`/runs/${s.run_id}`}>
                  Open the run<span className="sr-only"> for {s.reference}</span>
                </Link>
              )}
            </Row>
          ))}
        </Items>
      )}
      {open && !split && subs.data && (
        <Modal title={`Answers ${subs.data?.submissions.find((s) => s.id === open)?.reference ?? ""}`.trim()} onClose={() => setOpen("")}>
          <SubmissionAnswers id={open} asked={asked.data} />
          <div className="toolbar">
            <button onClick={() => setOpen("")}>Close</button>
          </div>
        </Modal>
      )}
    </>
  );
}

const KIND: Record<string, string> = { anonymous: "Anonymous", verified: "Verified by a code", link: "A one-time link", request: "A form step's link", member: "A member" };

/** Who sent it, without personal data. */
export function respondentText(r: Record<string, unknown>, channel?: string): string {
  const kind = typeof r.kind === "string" ? (KIND[r.kind] ?? r.kind) : "—";
  const bits = [kind];
  for (const k of ["phone", "email"]) {
    const v = r[k];
    if (typeof v === "string") bits.push(maskContact(v));
    else if (v) bits.push(showAnswer(v));
  }
  if (channel && channel !== "direct") bits.push(channel === "embed" ? "on a website" : channel === "app" ? "in the app" : channel);
  return bits.join(" · ");
}

/** What was answered, and by whom. */
function SubmissionAnswers({ id, asked = {} }: { id: string; asked?: Record<string, FieldSchema> }) {
  const { can } = useAuth();
  const [reveal, setReveal] = useState(false);
  const { data, error } = useLoad(() => get<{ submission: FormSubmission; revealed: boolean }>(`/v1/form-submissions/${encodeURIComponent(id)}${reveal ? "?reveal=true" : ""}`), [id, reveal]);
  const act = useAction();
  const s = data?.submission;
  const download = (fileId: string) =>
    act.run(async () => {
      const r = await get<{ url: string; name: string }>(`/v1/form-files/${fileId}`);
      window.open(r.url, "_blank", "noopener");
    }, false);
  return (
    <>
      <ErrorBox error={error ?? act.error} />
      {!s && !error && <Skeleton rows={3} />}
      {s && (
        <>
          <dl className="kv">
            <dt>Sent</dt>
            <dd>{fmtTime(s.created_at)}</dd>
            <dt>From</dt>
            <dd>{respondentText(s.respondent, s.channel)}</dd>
            <dt>Status</dt>
            <dd>
              <Badge value={s.status} /> {s.note}
            </dd>
            {s.message && (
              <>
                <dt>Message to them</dt>
                <dd>{s.message}</dd>
              </>
            )}
            {s.run_id && (
              <>
                <dt>Run</dt>
                <dd>
                  <Link to={`/runs/${s.run_id}`}>Open the run</Link>
                </dd>
              </>
            )}
          </dl>
          {can("pii.reveal") && (
            <label className="inline" title="Decrypts personal answers for this view; the access is audited">
              <input type="checkbox" checked={reveal} onChange={(e) => setReveal(e.target.checked)} /> Reveal personal data
            </label>
          )}
          <table>
            <thead>
              <tr>
                <th>Question</th>
                <th>Answer</th>
              </tr>
            </thead>
            <tbody>
              {Object.entries(s.answers).map(([k, v]) => (
                <tr key={k}>
                  <td>{labelOf(k, asked[k] ?? {})}</td>
                  <td>{showAnswer(v, asked[k])}</td>
                </tr>
              ))}
            </tbody>
          </table>
          {(s.files?.length ?? 0) > 0 && (
            <>
              <h3>Files</h3>
              <ul>
                {s.files?.map((f) => (
                  <li key={f.id}>
                    {f.name} <span className="hint">({labelOf(f.field, asked[f.field] ?? {})}, {Math.max(1, Math.round(f.size / 1024))} KB)</span>{" "}
                    {can("pii.reveal") ? (
                      <button className="small" disabled={act.busy} onClick={() => void download(f.id)}>
                        Download
                      </button>
                    ) : (
                      <span className="hint">Downloading needs permission to reveal personal data.</span>
                    )}
                  </li>
                ))}
              </ul>
            </>
          )}
        </>
      )}
    </>
  );
}
