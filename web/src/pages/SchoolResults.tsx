// Schools > Results (docs/spec/school-results.md 5, 12; step R2): each
// class's score sheets for a term. The results list shows how far each
// class has come; a class's page shows each subject in or waiting, takes
// a template out and a filled sheet back in. A sheet with anything wrong
// saves nothing and says what to fix; a good one shows what it will do,
// then saves when asked. Staff with Results see every class; a teacher
// sees the classes and subjects they are named for.
import { useRef, useState, type ReactNode } from "react";
import { Link, useParams, useSearchParams } from "react-router-dom";
import { ApiError, get, getBlob, post } from "../api";
import { useAuth } from "../auth";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import { Icon } from "../icons";
import { EmptyState, ErrorBox, Field, Item, Items, Modal, PageHeader, Row, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import { showSchools } from "../lib/schools";
import { dateLabel } from "../lib/invoices";
import { saveFile } from "../lib/saveFile";
import { plainly } from "./SchoolAccountParts";
import { AreaOff, SchoolTabs } from "./Schools";
import { ClassCardsCard } from "./SchoolResultsCards";
import { ClassFamiliesCard } from "./SchoolResultsFamilies";
import { ReadAloudCard, ScoresInCard, SubjectUploads, SubmittedLine, UploadRow, usePlayParts } from "./SchoolReading";
import { mayRead, subjectPage } from "../lib/readings";
import { ApprovedCard, CheckCard, CorrectionModal, CorrectionsCard, PublishAllModal } from "./SchoolResultsCheck";
import {
  STATE_WORDS,
  absentLine,
  blankLine,
  examBlankLine,
  correctionsLine,
  base64Of,
  classLine,
  filledLine,
  namesLine,
  num,
  ordinal,
  pct,
  partlyIn,
  planChanges,
  recordsLines,
  scoresLine,
  sessionLine,
  sessionPlace,
  sessionTop,
  sessionWaitingWords,
  studentLine,
  problemsTitle,
  inResultsTab,
  templateName,
  termLabel,
  type ClassResult,
  type ClassSession,
  type ResultTerm,
  type ResultsTerm,
  type StudentResult,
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
  // Setting results up, or checking them: the rest see their own classes, or
  // the published ones.
  const manage = can("school.results.manage");
  const checks = manage || can("school.results.approve");
  const tab = (["to_check", "collecting", "done"] as const).find((t) => t === params.get("tab") && (checks || t !== "to_check")) ?? "all";
  const list = useLoad(() => get<ResultsTerm>(`/v1/schools/results/classes${term ? `?term=${encodeURIComponent(term)}` : ""}`), [term]);
  const [publishing, setPublishing] = useState(false);
  if (!me?.schools) return <AreaOff title="Results" />;
  const full = showSchools(me.schools, can);
  const data = list.data;
  const seesOnly = full && !checks;
  return (
    <>
      <PageHeader
        title="Results"
        description={manage ? "Each class's scores for the term. Teachers fill in a template, you upload it here, and Taskiem works out the totals, grades and positions." : checks ? "Each class's results for the term. Check a class once its scores are in, approve it, then publish it." : full ? "Each class's results for the term, once they are published." : "Your classes and subjects for the term. Download a template, fill in the scores, and upload it here."}
        actions={
          checks || list.data?.may_publish ? (
            <>
              {checks && (
                <Link className="button" to="/schools/results/setup">
                  Set-up
                </Link>
              )}
              {list.data?.may_publish && (
                <button type="button" className="primary" onClick={() => setPublishing(true)}>
                  Publish {list.data.approved === 1 ? "1 approved class" : `${list.data.approved} approved classes`}
                </button>
              )}
            </>
          ) : undefined
        }
      />
      {publishing && data && <PublishAllModal data={data} onClose={() => setPublishing(false)} onDone={list.reload} />}
      {full && <SchoolTabs />}
      <ErrorBox error={list.error} />
      {!data && !list.error && <Skeleton rows={4} label="Loading the classes…" />}
      {data && (
        <section className="card" aria-labelledby="results-classes">
          <div className="results-head">
            <h2 id="results-classes">Classes</h2>
            {data.terms.length > 1 && (
              <select aria-label="Term" value={data.term.id} onChange={(e) => setParams(tab === "all" ? { term: e.target.value } : { term: e.target.value, tab })}>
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
          {data.classes.length > 0 && (
            <div className="segmented results-tabs" role="group" aria-label="Which classes">
              {(
                [
                  ["all", "All"],
                  ["to_check", "To check"],
                  ["collecting", "Collecting"],
                  ["done", "Done"],
                ] as const
              ).filter(([t]) => checks || t !== "to_check").map(([t, words]) => {
                const n = t === "all" ? 0 : data.classes.filter((c) => inResultsTab(c, t)).length;
                return (
                  <button
                    key={t}
                    type="button"
                    aria-pressed={tab === t}
                    onClick={() => {
                      const q = new URLSearchParams(params);
                      if (t === "all") q.delete("tab");
                      else q.set("tab", t);
                      setParams(q);
                    }}
                  >
                    {t === "to_check" && n > 0 ? `${words} · ${n}` : words}
                  </button>
                );
              })}
            </div>
          )}
          {data.classes.length === 0 ? (
            <EmptyState icon="schools">{seesOnly ? "No class's results are published for this term yet." : full ? "No classes yet. Add them under Classes and terms." : "You are not named for any class or subject this session yet."}</EmptyState>
          ) : !data.classes.some((c) => tab === "all" || inResultsTab(c, tab)) ? (
            <p className="hint">No classes here this term.</p>
          ) : (
            <Items label="Classes" two>
              {data.classes.filter((c) => tab === "all" || inResultsTab(c, tab)).map((c) => {
                const s = STATE_WORDS[c.state];
                return (
                  <Item
                    key={c.class_id}
                    to={`/schools/results/${data.term.id}/${c.class_id}`}
                    icon="schools"
                    tone={s.tone}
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
  const [params, setParams] = useSearchParams();
  const only = params.get("subject") ?? "";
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
  return (
    <>
      <p className="crumbs">
        <Link to={`/schools/results?term=${c.term.id}`}>Results</Link>
        {c.view === "class" && only && (
          <>
            {" › "}
            <Link to={`/schools/results/${c.term.id}/${c.class_id}`}>{c.class}</Link>
          </>
        )}
      </p>
      {c.view === "subjects" || c.subjects.some((x) => x.subject_id === only) ? (
        <SubjectView key={only} c={c} only={only} onDownload={setDownload} onUpload={setUpload} onChanged={page.reload} />
      ) : (
        <ClassView
          c={c}
          base={base}
          full={full}
          onDownload={setDownload}
          onUpload={setUpload}
          onChanged={page.reload}
          said={
            <YouSaid
              said={params.get("said") ?? ""}
              c={c}
              onClose={() => {
                params.delete("said");
                setParams(params, { replace: true });
              }}
            />
          }
        />
      )}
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

type Open = (sheet: string) => void;

/** The class opened by the head's words (voice V4, drawing 10): what they
 * said, and that approving is still their tap. */
function YouSaid({ said, c, onClose }: { said: string; c: ClassResult; onClose: () => void }) {
  if (!said.trim()) return null;
  return (
    <div className="notice you-said" role="status" data-testid="you-said">
      <Icon name="mic" />
      <span className="grow">
        <strong>You said “{said.trim()}”</strong>
        <span className="sub">{c.state === "ready" ? `Here is ${c.class} to check. Approve it with the button when you are happy.` : `Here is ${c.class}.`}</span>
      </span>
      <button type="button" className="toast-close" aria-label="Close" onClick={onClose}>
        ×
      </button>
    </div>
  );
}

/** The class's page for those who see the whole class. */
function ClassView({ c, base, full, onDownload, onUpload, onChanged, said }: { c: ClassResult; base: string; full: boolean; onDownload: Open; onUpload: Open; onChanged: () => void; said?: ReactNode }) {
  const wide = useMediaQuery(COLUMNS_FROM);
  const [history, setHistory] = useState(false);
  const [correcting, setCorrecting] = useState(false);
  const player = usePlayParts();
  const settled = c.state === "approved" || c.state === "published";
  const sentBack = c.approval?.state === "sent_back" ? c.approval : null;
  const act = useAction();
  const r = c.results;
  const mine = c.subjects.filter((s) => s.may_upload);
  const mayUpload = c.may_upload_class || mine.length > 0;
  const waiting = c.subjects.filter((s) => !s.in).map((s) => s.name);
  const first = c.may_upload_class ? "" : (mine[0]?.subject_id ?? "");
  const worked = r.students.some((s) => s.taken > 0);
  const done = (c.state === "ready" || settled) && r.average != null;
  const share = c.subjects.length === 0 ? 0 : Math.round((c.in / c.subjects.length) * 100);
  const top = r.students.find((s) => s.average != null);
  let low: StudentResult | undefined;
  for (const s of r.students) if (s.average != null && (!low || (s.average ?? 0) < (low.average ?? 0))) low = s;
  const decide = (
    <>
      {c.may_approve && <CheckCard c={c} onDone={onChanged} />}
      {c.state === "approved" && <ApprovedCard c={c} onDone={onChanged} />}
      {c.state === "published" && <ClassFamiliesCard c={c} onDone={onChanged} />}
      {c.state === "published" && <ClassCardsCard c={c} />}
      {c.state === "published" && <CorrectionsCard c={c} onDone={onChanged} />}
    </>
  );
  const scores = (
    <>
      {worked ? <StudentsCard c={c} /> : c.students > 0 && <RecordsStrip c={c} />}
      {worked && (
        <section className="card" aria-labelledby="results-summary">
          <h2 id="results-summary">Subjects</h2>
          <div className="results-table" tabIndex={0} role="region" aria-label="Each subject across the class">
            <table className="results-figures">
              <thead>
                <tr>
                  <th scope="col">Subject</th>
                  <th scope="col">Average</th>
                  <th scope="col">Highest</th>
                  <th scope="col">Lowest</th>
                  <th scope="col">Passed</th>
                  {c.session && <th scope="col">Session average</th>}
                </tr>
              </thead>
              <tbody>
                {r.subjects.map((x) => {
                  const weak = x.students > 0 && x.passed * 2 < x.students;
                  const year = c.session?.subjects.find((y) => y.subject_id === x.subject_id)?.average;
                  return (
                    <tr key={x.subject_id} data-testid="results-summary-row">
                      <th scope="row">{x.name}</th>
                      <td className={weak ? "results-weak" : undefined}>{x.average == null ? "—" : x.average.toFixed(1)}</td>
                      <td>{x.highest == null ? "—" : num(x.highest)}</td>
                      <td>{x.lowest == null ? "—" : num(x.lowest)}</td>
                      <td className={weak ? "results-weak" : undefined}>{x.students === 0 ? "—" : `${x.passed} of ${x.students}`}</td>
                      {c.session && (
                        <td className={year != null && year < r.pass_mark ? "results-weak" : undefined} data-testid="results-summary-session">
                          {year == null ? "—" : year.toFixed(1)}
                        </td>
                      )}
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          <p className="hint">Passed: a total of {r.pass_mark} or more, the school's pass mark.</p>
        </section>
      )}
      {c.session && c.state === "published" && (
        <section className="card" aria-labelledby="results-session-ends" data-testid="session-ends">
          <h2 id="results-session-ends">The session ends here</h2>
          <p>
            This is {c.term.session}'s last term. Promoting students stays yours to do, under{" "}
            <Link to={`/schools/sessions/${encodeURIComponent(c.term.session_id)}/promotion`}>Classes and terms › Promote</Link>; Download results gives this list, with every term and the
            session, to keep beside you.
          </p>
        </section>
      )}
    </>
  );
  const sheets = (
    <>
      <section className="card" aria-labelledby="results-subjects">
        <div className="results-head">
          <h2 id="results-subjects">{worked ? "Sheets" : "Subjects"}</h2>
          {worked && c.uploads.length > 0 && (
            <button type="button" className="small" aria-expanded={history} onClick={() => setHistory(!history)}>
              Upload history
            </button>
          )}
        </div>
        {c.subjects.length === 0 ? (
          <EmptyState icon="schools" action={full ? <Link to="/schools/results/setup">Set up the class's subjects</Link> : undefined}>
            {c.class} has no subjects for this session yet.
          </EmptyState>
        ) : (
          <Items label="Subjects">
            {c.subjects.map((s) => (
              <SubjectRow key={s.subject_id} s={s} read={mayRead(c, s) ? subjectPage(c.term.id, c.class_id, s.subject_id) : ""} onDownload={() => onDownload(s.subject_id)} onUpload={() => onUpload(s.subject_id)} />
            ))}
          </Items>
        )}
      </section>

      {(!worked || history) && (
        <section className="card" aria-labelledby="results-uploads">
          <h2 id="results-uploads">Uploads</h2>
          {c.uploads.length === 0 ? (
            <p className="hint">No sheets uploaded for {termLabel(c.term)} yet.</p>
          ) : (
            <Items label="Uploads">
              {c.uploads.map((u) => (
                <UploadRow key={u.id} u={u} player={player} onChanged={onChanged} />
              ))}
            </Items>
          )}
        </section>
      )}
    </>
  );
  return (
    <>
      <PageHeader
        title={c.class}
        actions={
          <>
            {worked && (
              <button
                type="button"
                disabled={act.busy}
                onClick={() =>
                  void act.run(async () => {
                    saveFile(await getBlob(`${base}?format=csv`), resultsFileName(c.class, c.term));
                  }, "Results downloaded")
                }
              >
                Download results
              </button>
            )}
            {c.may_correct && (
              <button type="button" className="primary" onClick={() => setCorrecting(true)}>
                Ask for a correction
              </button>
            )}
            {mayUpload && (
              <>
                <button type="button" onClick={() => onDownload(first)}>
                  Download template
                </button>
                <button type="button" className="primary" onClick={() => onUpload(first)}>
                  Upload a sheet
                </button>
              </>
            )}
          </>
        }
      />
      {said}
      <ErrorBox error={act.error} />
      {sentBack && (
        <p className="notice warn" data-testid="sent-back">
          Sent back by {sentBack.sent_back_by}
          {sentBack.sent_back_at ? `, ${fmtTime(sentBack.sent_back_at)}` : ""}: “{sentBack.sent_back_reason}”
        </p>
      )}
      <section className="hero" aria-label={`${c.class} results`} data-testid="results-hero">
        <div className="hero-top">
          <span className="hero-label">{termLabel(c.term)}</span>
          <span className="hero-tag">{STATE_WORDS[c.state].label}</span>
        </div>
        {done ? (
          <>
            <div className="hero-amount words" data-testid="results-average">
              {pct(r.average ?? 0)} class average
            </div>
            <p className="hero-sub">
              {c.students === 1 ? "1 student" : `${c.students} students`} · all {c.subjects.length === 1 ? "1 subject" : `${c.subjects.length} subjects`} in ·{" "}
              {c.state === "published" && c.approval?.published_at
                ? `published ${fmtTime(c.approval.published_at)} by ${c.approval.published_by}`
                : `${r.passed_all} passed every subject`}
            </p>
            {c.state === "approved" ? (
              <dl className="hero-foot results-foot">
                <div>
                  <dt>Approved by</dt>
                  <dd className="hero-foot-words">{c.approval?.approved_by}</dd>
                </div>
                <div>
                  <dt>On</dt>
                  <dd className="hero-foot-words">{c.approval?.approved_at ? fmtTime(c.approval.approved_at) : ""}</dd>
                </div>
                <div>
                  <dt>Locked</dt>
                  <dd className="hero-foot-words">Sheets, scores, comments</dd>
                </div>
              </dl>
            ) : c.state === "published" ? (
              <dl className="hero-foot results-foot">
                {c.session && <SessionFoot s={c.session} />}
                {c.families ? (
                  <>
                    <div>
                      <dt>Families told</dt>
                      <dd data-testid="families-told">
                        {c.families.sent + c.families.held + c.families.released - c.families.nobody} of {c.families.sent + c.families.held + c.families.released}
                      </dd>
                    </div>
                    {(!c.session || c.families.held > 0) && (
                      <div>
                        <dt>Held for fees</dt>
                        <dd>{c.families.held}</dd>
                      </div>
                    )}
                  </>
                ) : c.session ? null : (
                  top && (
                    <div>
                      <dt>Top</dt>
                      <dd className="hero-foot-words">
                        {top.name}, {pct(top.average ?? 0)}
                      </dd>
                    </div>
                  )
                )}
                {c.session && c.families && c.families.held > 0 ? null : c.cards ? (
                  <div>
                    <dt>Report cards</dt>
                    <dd className="hero-foot-words">{c.cards.made} made</dd>
                  </div>
                ) : (
                  <div>
                    <dt>Approved by</dt>
                    <dd className="hero-foot-words">{c.approval?.approved_by}</dd>
                  </div>
                )}
                {!c.families && !c.session && (
                  <div>
                    <dt>Corrections</dt>
                    <dd className="hero-foot-words">{correctionsLine(c.corrections)}</dd>
                  </div>
                )}
              </dl>
            ) : (
            <dl className="hero-foot results-foot">
              {top && (
                <div>
                  <dt>Top</dt>
                  <dd className="hero-foot-words">
                    {top.name}, {pct(top.average ?? 0)}
                  </dd>
                </div>
              )}
              {c.session?.average != null ? (
                <div>
                  <dt>Session class average</dt>
                  <dd data-testid="session-average">{pct(c.session.average)}</dd>
                </div>
              ) : (
                low && (
                  <div>
                    <dt>Lowest</dt>
                    <dd>{pct(low.average ?? 0)}</dd>
                  </div>
                )
              )}
              <div>
                <dt>Missed an exam</dt>
                <dd>{r.missed_exam === 1 ? "1 student" : r.missed_exam === 0 ? "No one" : `${r.missed_exam} students`}</dd>
              </div>
            </dl>
            )}
          </>
        ) : (
          <>
            <div className="hero-amount words" data-testid="results-in">
              {c.subjects.length === 0 ? "No subjects yet" : `${c.in} of ${c.subjects.length} ${c.subjects.length === 1 ? "subject" : "subjects"} in`}
            </div>
            <p className="hero-sub">
              {c.students === 1 ? "1 student" : `${c.students} students`}
              {c.in > 0 && waiting.length > 0 && ` · ${namesLine(waiting)} waiting`}
            </p>
            {c.subjects.length > 0 && (
              <div className="hero-bar" role="img" aria-label={`${share}% of subjects in`}>
                <span style={{ width: `${share}%` }} />
              </div>
            )}
          </>
        )}
      </section>

      {correcting && <CorrectionModal c={c} onClose={() => setCorrecting(false)} onDone={onChanged} />}
      {wide && worked ? (
        <div className="run-desk">
          <div>{scores}</div>
          <div>
            {decide}
            {sheets}
          </div>
        </div>
      ) : (
        <>
          {decide}
          {scores}
          {sheets}
        </>
      )}
    </>
  );
}

const FIRST = 8;

/** The class's students, ranked, each opening their own page. */
/** When a student's current report card was made, on a published class's list. */
function cardWhen(c: ClassResult, student: string): string {
  const at = c.cards?.students[student];
  if (!at) return "";
  const made = c.cards?.made_at;
  return made && at !== made ? `card made again ${dateLabel(at.slice(0, 10))}` : `card ${dateLabel(at.slice(0, 10))}`;
}

/** The hero's session figures at the last term (R8). */
function SessionFoot({ s }: { s: ClassSession }) {
  const top = sessionTop(s);
  return (
    <>
      <div>
        <dt>Session class average</dt>
        <dd data-testid="session-average">{s.average == null ? "—" : pct(s.average)}</dd>
      </div>
      {top && top.average != null && (
        <div>
          <dt>Top of the session</dt>
          <dd className="hero-foot-words">
            {top.name}, {pct(top.average)}
          </dd>
        </div>
      )}
    </>
  );
}

/** The way to the comments, attendance and ratings, and how much is in: there
 * before any score is, for the class teacher and those who set results up. */
function RecordsStrip({ c }: { c: ClassResult }) {
  if (!c.records || !c.may_edit_records) return null;
  return (
    <div className="record-strip" data-testid="records-strip">
      <div>
        <p className="record-strip-title">{c.records.traits > 0 ? "Comments, attendance and ratings" : "Comments and attendance"}</p>
        <p className="hint" data-testid="records-line">
          {filledLine(c.records)}
        </p>
        <div className="record-progress" role="progressbar" aria-label="Filled in" aria-valuemin={0} aria-valuemax={c.records.students} aria-valuenow={c.records.done}>
          <span style={{ width: `${c.records.students ? (100 * c.records.done) / c.records.students : 0}%` }} />
        </div>
      </div>
      <Link className="button primary" to={`/schools/results/${c.term.id}/${c.class_id}/records`}>
        Fill in for the class
      </Link>
    </div>
  );
}

function StudentsCard({ c }: { c: ClassResult }) {
  const r = c.results;
  const [q, setQ] = useState("");
  const [all, setAll] = useState(false);
  // Until a tab is picked, the session's once published (also when it is
  // published while the page is open), else the term's.
  const [picked, setTab] = useState<"term" | "session" | null>(null);
  const tab = picked ?? (c.session && c.state === "published" ? "session" : "term");
  const needle = q.trim().toLowerCase();
  const found = needle ? r.students.filter((s) => s.name.toLowerCase().includes(needle) || s.admission_number.toLowerCase().includes(needle)) : r.students;
  const shown = needle || all ? found : found.slice(0, FIRST);
  return (
    <section className="card" aria-labelledby="results-students">
      <div className="results-head">
        <h2 id="results-students">Students</h2>
        <input type="search" className="results-find" aria-label="Find a student" placeholder="Find a student" value={q} onChange={(e) => setQ(e.target.value)} />
      </div>

      <RecordsStrip c={c} />
      {c.session && (
        <div className="segmented results-tabs" role="group" aria-label="Show the students by">
          <button type="button" aria-pressed={tab === "term"} onClick={() => setTab("term")} data-testid="tab-term">
            {c.term.name}
          </button>
          <button type="button" aria-pressed={tab === "session"} onClick={() => setTab("session")} data-testid="tab-session">
            The session
          </button>
        </div>
      )}
      {c.session && tab === "session" ? <SessionStudents c={c} s={c.session} needle={needle} q={q} all={all} onAll={() => setAll(true)} /> : <>
      {shown.length === 0 ? (
        <p className="hint">No student in {c.class} matches “{q}”.</p>
      ) : (
        <Items label="Students">
          {shown.map((s) => (
            <Item
              key={s.student_id}
              to={`/schools/results/${c.term.id}/${c.class_id}/${s.student_id}`}
              icon="members"
              letter={s.position ? ordinal(s.position) : s.name.slice(0, 1).toUpperCase()}
              title={
                <>
                  {s.position ? <span className="sr-only">{ordinal(s.position)}: </span> : null}
                  {s.name}
                </>
              }
              side={s.average == null ? "—" : pct(s.average)}
              sub={<span data-testid="results-student-line">{[studentLine(s), sessionPlace(c.session, s.student_id), cardWhen(c, s.student_id)].filter(Boolean).join(" · ")}</span>}
              testid="results-student"
            />
          ))}
          {!needle && !all && found.length > FIRST && (
            <li>
              <button type="button" className="results-all" onClick={() => setAll(true)}>
                Show all {found.length} students
              </button>
            </li>
          )}
        </Items>
      )}
      </>}
    </section>
  );
}

/** The class ranked by session average, at the session's last term (R8). */
function SessionStudents({ c, s, needle, q, all, onAll }: { c: ClassResult; s: ClassSession; needle: string; q: string; all: boolean; onAll: () => void }) {
  const term = new Map(c.results.students.map((x) => [x.student_id, x]));
  const found = needle
    ? s.students.filter((x) => x.name.toLowerCase().includes(needle) || (term.get(x.student_id)?.admission_number ?? "").toLowerCase().includes(needle))
    : s.students;
  const shown = needle || all ? found : found.slice(0, FIRST);
  return (
    <>
      {shown.length === 0 ? (
        <p className="hint">No student in {c.class} matches “{q}”.</p>
      ) : (
        <Items label="Students by session average">
          {shown.map((x) => {
            const t = term.get(x.student_id);
            const differs = t?.position && x.position && t.position !== x.position;
            return (
              <Item
                key={x.student_id}
                to={`/schools/results/${c.term.id}/${c.class_id}/${x.student_id}`}
                icon="members"
                letter={x.position ? ordinal(x.position) : x.name.slice(0, 1).toUpperCase()}
                title={
                  <>
                    {x.position ? <span className="sr-only">{ordinal(x.position)} in the session: </span> : null}
                    {x.name}
                  </>
                }
                side={x.average == null ? "—" : pct(x.average)}
                sub={<span data-testid="session-student-line">{[sessionLine(x, s.terms), differs ? `${ordinal(t.position ?? 0)} this term` : ""].filter(Boolean).join(" · ")}</span>}
                testid="session-student"
              />
            );
          })}
          {!needle && !all && found.length > FIRST && (
            <li>
              <button type="button" className="results-all" onClick={onAll}>
                Show all {found.length} students
              </button>
            </li>
          )}
        </Items>
      )}
      {s.waiting.length > 0 && (
        <p className="notice warn" data-testid="session-waiting">
          {sessionWaitingWords(s.waiting, c.class)}
        </p>
      )}
      <p className="hint" data-testid="session-hint">
        {c.results.positions
          ? "Ranked by session average: each subject's average over the terms the student sat it, then the average of those. Ties share a place, as the school has set."
          : "Listed by session average: each subject's average over the terms the student sat it, then the average of those. The school doesn't show positions, so none are given."}
      </p>
    </>
  );
}

/** A subject teacher's page: their own subjects' scores only. */
function SubjectView({ c, only, onDownload, onUpload, onChanged }: { c: ClassResult; only: string; onDownload: Open; onUpload: Open; onChanged: () => void }) {
  const r = c.results;
  // A teacher keeps their subjects once the class is approved and no sheet
  // can come in: the server sends the scores of theirs alone.
  const theirs = c.view === "subjects" ? r.subjects.map((s) => s.subject_id) : [];
  const shown = c.subjects.filter((s) => s.may_upload || s.subject_id === only || theirs.includes(s.subject_id));
  const mine = c.view === "class" ? shown.filter((s) => s.subject_id === only) : shown;
  const [sid, setSid] = useState(only && mine.some((s) => s.subject_id === only) ? only : (mine[0]?.subject_id ?? ""));
  const sub = c.subjects.find((s) => s.subject_id === sid);
  const sm = r.subjects.find((x) => x.subject_id === sid);
  if (!sub) {
    return (
      <>
        <PageHeader title={c.class} />
        <EmptyState icon="schools">You are not named for a subject in {c.class} this session.</EmptyState>
      </>
    );
  }
  const rows = r.students
    .map((s) => ({ s, x: s.subjects.find((x) => x.subject_id === sid) }))
    .sort((a, b) => {
      if (!a.x !== !b.x) return a.x ? -1 : 1;
      const pa = a.x?.position ?? 0;
      const pb = b.x?.position ?? 0;
      if (pa && pb && pa !== pb) return pa - pb;
      if (!pa !== !pb) return pa ? -1 : 1;
      return a.s.name.localeCompare(b.s.name);
    });
  const missed = rows.filter((x) => x.x?.missed_exam).length;
  const reads = mayRead(c, sub);
  return (
    <>
      <PageHeader
        title={`${c.class} · ${sub.name}`}
        actions={
          sub.may_upload && !reads ? (
            <>
              <button type="button" onClick={() => onDownload(sid)}>
                Template
              </button>
              <button type="button" className="primary" onClick={() => onUpload(sid)}>
                {sub.in ? "Upload again" : "Upload its sheet"}
              </button>
            </>
          ) : undefined
        }
      />
      <SubmittedLine onChanged={onChanged} />
      {mine.length > 1 && (
        <Field label="Subject">
          <select value={sid} onChange={(e) => setSid(e.target.value)}>
            {mine.map((s) => (
              <option key={s.subject_id} value={s.subject_id}>
                {s.name}
              </option>
            ))}
          </select>
        </Field>
      )}
      <section className="hero" aria-label={`${sub.name} in ${c.class}`} data-testid="results-hero">
        <div className="hero-top">
          <span className="hero-label">{termLabel(c.term)}</span>
          <span className="hero-tag">{sub.in ? "In" : "Waiting"}</span>
        </div>
        <div className="hero-amount words" data-testid="results-subject-average">
          {sm?.average != null ? `${sm.average.toFixed(1)} class average` : "No scores yet"}
        </div>
        <p className="hero-sub">
          {c.students === 1 ? "1 student" : `${c.students} students`}
          {sm && sm.students > 0 && ` · ${sm.passed} passed · highest ${num(sm.highest ?? 0)}, lowest ${num(sm.lowest ?? 0)}`}
        </p>
        {sub.in && (
          <dl className="hero-foot">
            <div>
              <dt>Uploaded</dt>
              <dd className="hero-foot-words">{[sub.by, sub.at ? fmtTime(sub.at) : ""].filter(Boolean).join(", ")}</dd>
            </div>
            <div>
              <dt>Missed the exam</dt>
              <dd>{missed === 0 ? "No one" : missed === 1 ? "1 student" : `${missed} students`}</dd>
            </div>
          </dl>
        )}
      </section>
      <ScoresInCard c={c} sid={sid} />
      {reads && <ReadAloudCard key={sid} c={c} sid={sid} onUpload={() => onUpload(sid)} onDownload={() => onDownload(sid)} />}
      <SubjectUploads c={c} sid={sid} onChanged={onChanged} />
      <section className="card" aria-labelledby="results-students">
        <h2 id="results-students">Students</h2>
        <Items label="Students">
          {rows.map(({ s, x }) => (
            <Row
              key={s.student_id}
              word={x?.position ? ordinal(x.position) : undefined}
              letter={s.name}
              title={
                <>
                  {x?.position ? <span className="sr-only">{ordinal(x.position)}: </span> : null}
                  {s.name}
                </>
              }
              side={<span className="item-figure">{x ? `${num(x.total)} ${x.missed_exam && !x.counted ? "ABS" : x.grade}`.trim() : "—"}</span>}
              sub={<span className="sub">{x ? scoresLine(x, r.assessments) : "No score yet"}</span>}
              testid="results-student"
            />
          ))}
        </Items>
      </section>
      {c.view === "subjects" && <p className="hint">
        You teach {namesLine(mine.map((s) => s.name))} in {c.class}, so you see {mine.length === 1 ? "its" : "their"} scores only. The class teacher and those who set results up see the whole class.
      </p>}
    </>
  );
}

/** The class's results file name, as the server names it. */
function resultsFileName(cls: string, term: ResultTerm): string {
  return templateName(cls, null, term, "csv").replace(/\.csv$/, "-results.csv");
}

function SubjectRow({ s, read, onDownload, onUpload }: { s: SubjectSheet; read: string; onDownload: () => void; onUpload: () => void }) {
  const line = s.in
    ? [s.in_class_sheet ? `${s.by ?? ""}, in a class sheet` : s.by, s.at ? fmtTime(s.at) : ""].filter(Boolean).join(" · ")
    : [partlyIn(s), s.teacher ? `Waiting for ${s.teacher.name}` : "No teacher yet"].filter(Boolean).join(" · ");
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
          {read && (
            <Link className="button small" to={read}>
              Read the scores<span className="sr-only"> for {s.name}</span>
            </Link>
          )}
        </>
      )}
    </Row>
  );
}

/** The sheets this person may take out or bring in: the class's, and their subjects'. */
function SheetChoice({ c, value, onChange }: { c: ClassResult; value: string; onChange: (v: string) => void }) {
  const mine = c.subjects.filter((s) => s.may_upload);
  return (
    <Field label="Which sheet" hint={value === "" ? "Every subject, with days present, the class teacher's comment and the ratings already saved." : "This subject's scores only."}>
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
          {c.class} · {termLabel(c.term)}. It has the class's students in it already: type the scores. A blank exam is absent; any other score left blank counts as 0.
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
                      {absentLine(a, plan.missed_exam_counts)}
                    </span>
                  ))}
                </dd>
              </>
            )}
            {plan.exam_blank.length > 0 && (
              <>
                <dt>Exam</dt>
                <dd data-testid="plan-exam-blank">{examBlankLine(plan.exam_blank)}</dd>
              </>
            )}
            {plan.blank.length > 0 && (
              <>
                <dt>Blank</dt>
                <dd data-testid="plan-blank">
                  {plan.blank.map((a) => (
                    <span key={a.subject} className="sheet-plan-line">
                      {blankLine(a)}
                    </span>
                  ))}
                </dd>
              </>
            )}
            {recordsLines(plan).length > 0 && (
              <>
                <dt>Also</dt>
                <dd data-testid="plan-records">
                  {recordsLines(plan).map((l) => (
                    <span key={l} className="sheet-plan-line">
                      {l}
                    </span>
                  ))}
                  <span className="sheet-plan-line sub">A blank cell leaves what is saved.</span>
                </dd>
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
