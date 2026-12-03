// Schools > Results (docs/spec/school-results.md 5, 12; step R2): each
// class's score sheets for a term. The results list shows how far each
// class has come; a class's page shows each subject in or waiting, takes
// a template out and a filled sheet back in. A sheet with anything wrong
// saves nothing and says what to fix; a good one shows what it will do,
// then saves when asked. Staff with Results see every class; a teacher
// sees the classes and subjects they are named for.
import { useRef, useState } from "react";
import { Link, useParams, useSearchParams } from "react-router-dom";
import { ApiError, get, getBlob, post } from "../api";
import { useAuth } from "../auth";
import { EmptyState, ErrorBox, Field, Item, Items, Modal, PageHeader, Row, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import { showSchools } from "../lib/schools";
import { saveFile } from "../lib/saveFile";
import { plainly } from "./SchoolAccountParts";
import { AreaOff, SchoolTabs } from "./Schools";
import {
  STATE_WORDS,
  absentLine,
  base64Of,
  classLine,
  namesLine,
  planChanges,
  problemsTitle,
  templateName,
  termLabel,
  uploadChanges,
  uploadTitle,
  type ClassResult,
  type ResultsTerm,
  type SheetPlan,
  type SheetProblem,
  type SubjectSheet,
} from "../lib/schoolresults";

function StateTag({ state }: { state: ClassResult["state"] }) {
  const s = STATE_WORDS[state];
  return <span className={`badge results-state ${s.tone}`}>{s.label}</span>;
}

// --- the results list ---

export function SchoolResultsList() {
  const { me, can } = useAuth();
  const [params, setParams] = useSearchParams();
  const term = params.get("term") ?? "";
  const list = useLoad(() => get<ResultsTerm>(`/v1/schools/results/classes${term ? `?term=${encodeURIComponent(term)}` : ""}`), [term]);
  if (!me?.schools) return <AreaOff title="Results" />;
  const full = showSchools(me.schools, can);
  const data = list.data;
  return (
    <>
      <PageHeader
        title="Results"
        description={full ? "Each class's scores for the term. Teachers fill in a template, you upload it here, and Taskiem works out the totals, grades and positions." : "Your classes and subjects for the term. Download a template, fill in the scores, and upload it here."}
        actions={full ? <Link className="button" to="/schools/results/setup">Set-up</Link> : undefined}
      />
      {full && <SchoolTabs />}
      <ErrorBox error={list.error} />
      {!data && !list.error && <Skeleton rows={4} label="Loading the classes…" />}
      {data && (
        <section className="card" aria-labelledby="results-classes">
          <div className="results-head">
            <h2 id="results-classes">Classes</h2>
            {data.terms.length > 1 && (
              <select aria-label="Term" value={data.term.id} onChange={(e) => setParams({ term: e.target.value })}>
                {data.terms.map((t) => (
                  <option key={t.id} value={t.id}>
                    {termLabel(t)}
                    {t.current ? " (this term)" : ""}
                  </option>
                ))}
              </select>
            )}
          </div>
          {data.terms.length <= 1 && <p className="hint">{termLabel(data.term)}</p>}
          {data.classes.length === 0 ? (
            <EmptyState icon="schools">{full ? "No classes yet. Add them under Classes and terms." : "You are not named for any class or subject this session yet."}</EmptyState>
          ) : (
            <Items label="Classes">
              {data.classes.map((c) => {
                const s = STATE_WORDS[c.state];
                return (
                  <Item
                    key={c.class_id}
                    to={`/schools/results/${data.term.id}/${c.class_id}`}
                    icon="schools"
                    tone={s.tone === "ok" ? "ok" : s.tone === "warn" ? "warn" : "muted"}
                    title={c.class}
                    side={<StateTag state={c.state} />}
                    sub={<span data-testid="results-class-line">{classLine(c)}</span>}
                    testid="results-class"
                  />
                );
              })}
            </Items>
          )}
        </section>
      )}
    </>
  );
}

// --- one class ---

export function SchoolResultsClass() {
  const { term = "", class: classID = "" } = useParams();
  const { me, can } = useAuth();
  const base = `/v1/schools/results/terms/${term}/classes/${classID}`;
  const page = useLoad(() => get<ClassResult>(base), [base]);
  // Which sheet a modal is for: "" is the class sheet, else a subject's id.
  const [download, setDownload] = useState<string>();
  const [upload, setUpload] = useState<string>();
  if (!me?.schools) return <AreaOff title="Results" />;
  const full = showSchools(me.schools, can);
  const c = page.data;
  if (!c) {
    return (
      <>
        <p className="crumbs">
          <Link to="/schools/results">Results</Link>
        </p>
        <PageHeader title="Results" />
        <ErrorBox error={page.error} />
        {!page.error && <Skeleton rows={5} label="Loading the class…" />}
      </>
    );
  }
  const mine = c.subjects.filter((s) => s.may_upload);
  const mayUpload = c.may_upload_class || mine.length > 0;
  const waiting = c.subjects.filter((s) => !s.in).map((s) => s.name);
  const first = c.may_upload_class ? "" : (mine[0]?.subject_id ?? "");
  const pct = c.subjects.length === 0 ? 0 : Math.round((c.in / c.subjects.length) * 100);
  return (
    <>
      <p className="crumbs">
        <Link to={`/schools/results?term=${c.term.id}`}>Results</Link>
      </p>
      <PageHeader
        title={c.class}
        actions={
          mayUpload && (
            <>
              <button type="button" onClick={() => setDownload(first)}>
                Download template
              </button>
              <button type="button" className="primary" onClick={() => setUpload(first)}>
                Upload a sheet
              </button>
            </>
          )
        }
      />
      <section className="hero" aria-label={`${c.class} scores`} data-testid="results-hero">
        <div className="hero-top">
          <span className="hero-label">{termLabel(c.term)}</span>
          <span className="hero-tag">{STATE_WORDS[c.state].label}</span>
        </div>
        <div className="hero-amount words" data-testid="results-in">
          {c.subjects.length === 0 ? "No subjects yet" : `${c.in} of ${c.subjects.length} ${c.subjects.length === 1 ? "subject" : "subjects"} in`}
        </div>
        <p className="hero-sub">
          {c.students === 1 ? "1 student" : `${c.students} students`}
          {c.in > 0 && waiting.length > 0 && ` · ${namesLine(waiting)} waiting`}
        </p>
        {c.subjects.length > 0 && (
          <div className="hero-bar" role="img" aria-label={`${pct}% of subjects in`}>
            <span style={{ width: `${pct}%` }} />
          </div>
        )}
      </section>

      <section className="card" aria-labelledby="results-subjects">
        <h2 id="results-subjects">Subjects</h2>
        {c.subjects.length === 0 ? (
          <EmptyState icon="schools" action={full ? <Link to="/schools/results/setup">Set up the class's subjects</Link> : undefined}>
            {c.class} has no subjects for this session yet.
          </EmptyState>
        ) : (
          <Items label="Subjects">
            {c.subjects.map((s) => (
              <SubjectRow key={s.subject_id} s={s} onDownload={() => setDownload(s.subject_id)} onUpload={() => setUpload(s.subject_id)} />
            ))}
          </Items>
        )}
      </section>

      <section className="card" aria-labelledby="results-uploads">
        <h2 id="results-uploads">Uploads</h2>
        {c.uploads.length === 0 ? (
          <p className="hint">No sheets uploaded for {termLabel(c.term)} yet.</p>
        ) : (
          <Items label="Uploads">
            {c.uploads.map((u) => (
              <Row
                key={u.id}
                icon="arrow-up"
                testid="results-upload"
                title={uploadTitle(u)}
                sub={<span className="sub">{[u.by, fmtTime(u.at), u.file_name, uploadChanges(u.changes)].join(" · ")}</span>}
              />
            ))}
          </Items>
        )}
      </section>

      {download !== undefined && <TemplateModal c={c} start={download} onClose={() => setDownload(undefined)} />}
      {upload !== undefined && (
        <UploadModal
          c={c}
          base={base}
          start={upload}
          onClose={() => setUpload(undefined)}
          onSaved={() => {
            setUpload(undefined);
            page.reload();
          }}
        />
      )}
    </>
  );
}

function SubjectRow({ s, onDownload, onUpload }: { s: SubjectSheet; onDownload: () => void; onUpload: () => void }) {
  const line = s.in
    ? [s.in_class_sheet ? `${s.by ?? ""}, in a class sheet` : s.by, s.at ? fmtTime(s.at) : ""].filter(Boolean).join(" · ")
    : s.teacher
      ? `Waiting for ${s.teacher.name}`
      : "No teacher yet";
  return (
    <Row
      icon={s.in ? "check" : "more"}
      tone={s.in ? "ok" : "warn"}
      title={s.name}
      side={<span className={`badge results-state ${s.in ? "ok" : "warn"}`}>{s.in ? "In" : "Waiting"}</span>}
      sub={<span className="sub">{line}</span>}
      testid="results-subject"
      attrs={{ "data-in": String(s.in) }}
    >
      {s.may_upload && (
        <>
          <button type="button" className="small" onClick={onUpload}>
            {s.in ? "Upload again" : "Upload its sheet"}
            <span className="sr-only"> for {s.name}</span>
          </button>
          <button type="button" className="small" onClick={onDownload}>
            Template<span className="sr-only"> for {s.name}</span>
          </button>
        </>
      )}
    </Row>
  );
}

/** The sheets this person may take out or bring in: the class's, and their subjects'. */
function SheetChoice({ c, value, onChange }: { c: ClassResult; value: string; onChange: (v: string) => void }) {
  const mine = c.subjects.filter((s) => s.may_upload);
  return (
    <Field label="Which sheet" hint={value === "" ? "Every subject, with days present, the class teacher's comment and the ratings." : "This subject's scores only."}>
      <select value={value} onChange={(e) => onChange(e.target.value)}>
        {c.may_upload_class && <option value="">The class sheet: all subjects</option>}
        {mine.map((s) => (
          <option key={s.subject_id} value={s.subject_id}>
            {s.name} only
          </option>
        ))}
      </select>
    </Field>
  );
}

function TemplateModal({ c, start, onClose }: { c: ClassResult; start: string; onClose: () => void }) {
  const [sheet, setSheet] = useState(start);
  const [format, setFormat] = useState<"xlsx" | "csv">("xlsx");
  const act = useAction();
  const subject = c.subjects.find((s) => s.subject_id === sheet);
  return (
    <Modal title="Download template" onClose={onClose}>
      <form
        noValidate
        aria-label="Download template"
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            const q = new URLSearchParams({ format });
            if (sheet) q.set("subject", sheet);
            const blob = await getBlob(`/v1/schools/results/terms/${c.term.id}/classes/${c.class_id}/template?${q.toString()}`);
            saveFile(blob, templateName(c.class, subject?.name ?? null, c.term, format));
            onClose();
          }, "Template downloaded");
        }}
      >
        <p className="hint">
          {c.class} · {termLabel(c.term)}. It has the class's students in it already: type the scores only.
        </p>
        <SheetChoice c={c} value={sheet} onChange={setSheet} />
        <fieldset className="bare-set">
          <legend>Kind of file</legend>
          <label className="switch-line">
            <input type="radio" name="format" checked={format === "xlsx"} onChange={() => setFormat("xlsx")} />
            <span>Excel: locked headings, and it warns when a score is too high</span>
          </label>
          <label className="switch-line">
            <input type="radio" name="format" checked={format === "csv"} onChange={() => setFormat("csv")} />
            <span>CSV: for Google Sheets or any spreadsheet</span>
          </label>
        </fieldset>
        <ErrorBox error={act.error} />
        <button type="submit" className="primary" disabled={act.busy}>
          Download
        </button>
      </form>
    </Modal>
  );
}

type Sent = { name: string; file: string; sheet: string };

function UploadModal({ c, base, start, onClose, onSaved }: { c: ClassResult; base: string; start: string; onClose: () => void; onSaved: () => void }) {
  const [sheet, setSheet] = useState(start);
  const [sent, setSent] = useState<Sent>();
  const [plan, setPlan] = useState<SheetPlan>();
  const [problems, setProblems] = useState<{ list: SheetProblem[]; total: number; message: string }>();
  const [error, setError] = useState<unknown>();
  const [busy, setBusy] = useState(false);
  const pick = useRef<HTMLInputElement>(null);
  const act = useAction();

  const send = async (s: Sent) => {
    setBusy(true);
    setError(undefined);
    setProblems(undefined);
    setPlan(undefined);
    try {
      const body: Record<string, string> = { file_name: s.name, file: s.file };
      if (s.sheet) body.subject_id = s.sheet;
      setPlan(await plainly(post<SheetPlan>(`${base}/sheets`, body)));
    } catch (e) {
      if (e instanceof ApiError && e.body.code === "sheet_unreadable" && Array.isArray(e.body.problems) && e.body.problems.length > 0) {
        setProblems({ list: e.body.problems as SheetProblem[], total: Number(e.body.total) || e.body.problems.length, message: e.message });
      } else {
        setError(e);
      }
    } finally {
      setBusy(false);
    }
  };

  const read = (f: File | undefined) => {
    if (!f) return;
    const r = new FileReader();
    r.onload = () => {
      const s = { name: f.name, file: base64Of(String(r.result)), sheet };
      setSent(s);
      void send(s);
    };
    r.onerror = () => setError(new Error("That file could not be read. Try again, or save it again from the spreadsheet."));
    r.readAsDataURL(f);
  };

  const again = () => {
    setProblems(undefined);
    setPlan(undefined);
    setError(undefined);
    if (pick.current) {
      pick.current.value = "";
      pick.current.click();
    }
  };

  const fixes = problems?.list.filter((p) => p.add_subject) ?? [];
  return (
    <Modal title={sent?.name ?? "Upload a sheet"} onClose={onClose}>
      <div hidden={!!sent}>
        <p className="hint">
          {c.class} · {termLabel(c.term)}. Upload the template you downloaded, filled in. Nothing is saved until you have checked it.
        </p>
        <SheetChoice c={c} value={sheet} onChange={setSheet} />
        <Field label="The filled-in sheet" hint="Excel (.xlsx) or CSV, up to 2 MB.">
          <input ref={pick} type="file" accept=".xlsx,.csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet,text/csv" onChange={(e) => read(e.target.files?.[0])} disabled={busy} />
        </Field>
      </div>
      {busy && <Skeleton rows={3} label="Reading the sheet…" />}
      <ErrorBox error={error} />
      {error !== undefined && sent && (
        <button type="button" className="primary" onClick={again}>
          Choose another file
        </button>
      )}

      {problems && (
        <div data-testid="sheet-problems">
          <div className="notice danger" role="alert">
            <strong>{problemsTitle(problems.total)}</strong>
          </div>
          <p className="hint">Fix them in the sheet and upload it again. Everything else on it is fine.</p>
          <table className="sheet-problems">
            <thead>
              <tr>
                <th scope="col">Where</th>
                <th scope="col">Column</th>
                <th scope="col">What to fix</th>
              </tr>
            </thead>
            <tbody>
              {problems.list.map((p, i) => (
                <tr key={i} data-testid="sheet-problem">
                  <th scope="row">{p.row || "—"}</th>
                  <td>{p.column}</td>
                  <td>{p.why}</td>
                </tr>
              ))}
            </tbody>
          </table>
          {problems.total > problems.list.length && <p className="hint">And {problems.total - problems.list.length} more like these.</p>}
          {fixes.map((p, i) => (
            <p key={i} className="notice">
              {p.why}. <Link to="/schools/results/setup">Add it to the class</Link> and upload again, or delete the column.
            </p>
          ))}
          <div className="row-actions">
            <button type="button" className="primary" onClick={again}>
              Upload again
            </button>
            <button type="button" onClick={onClose}>
              Close
            </button>
          </div>
        </div>
      )}

      {plan && sent && (
        <div data-testid="sheet-plan">
          <div className="notice ok" role="status">
            <strong>Ready to save: nothing to fix</strong>
          </div>
          <dl className="sheet-plan">
            <dt>{plan.students === 1 ? "1 student" : `${plan.students} students`}</dt>
            <dd>all of {plan.class}</dd>
            <dt>{plan.subjects.length === 1 ? "1 subject" : `${plan.subjects.length} subjects`}</dt>
            <dd>{plan.subjects.join(", ")}</dd>
            <dt>Changes</dt>
            <dd data-testid="plan-changes">{planChanges(plan.changes)}</dd>
            {plan.absent.length > 0 && (
              <>
                <dt>Absent</dt>
                <dd data-testid="plan-absent">
                  {plan.absent.map((a) => (
                    <span key={a.subject} className="sheet-plan-line">
                      {absentLine(a)}
                    </span>
                  ))}
                </dd>
              </>
            )}
            {plan.extras.length > 0 && (
              <>
                <dt>Also</dt>
                <dd>{plan.extras.join(", ")}</dd>
              </>
            )}
          </dl>
          {(plan.read.length > 0 || plan.ignored.length > 0) && (
            <div className="sheet-read">
              <h3>How the headings were read</h3>
              <ul>
                {plan.read.map((r) => (
                  <li key={r.heading}>
                    “{r.heading}” <span aria-hidden="true">→</span>
                    <span className="sr-only"> read as</span> {r.as}
                  </li>
                ))}
                {plan.ignored.length > 0 && (
                  <li>
                    “{plan.ignored.join(", ")}” <span aria-hidden="true">→</span> left out: Taskiem works them out
                  </li>
                )}
              </ul>
            </div>
          )}
          <ErrorBox error={act.error} />
          <div className="row-actions">
            <button
              type="button"
              className="primary"
              disabled={act.busy}
              onClick={() =>
                void act.run(async () => {
                  const body: Record<string, string> = { file_name: sent.name, file: sent.file, confirm: plan.hash };
                  if (sent.sheet) body.subject_id = sent.sheet;
                  await plainly(post<SheetPlan>(`${base}/sheets`, body));
                  onSaved();
                }, "Scores saved")
              }
            >
              Save these scores
            </button>
            <button type="button" onClick={onClose}>
              Cancel
            </button>
          </div>
        </div>
      )}
    </Modal>
  );
}
