// Schools > Results: checking, approving and publishing a class, and
// corrections after (docs/spec/school-results.md 8; step R5). The head sees
// what stands out, types or accepts the head's comments and approves;
// someone who brought in a class's scores does not approve it while
// another approver exists. An approved class is locked until it is
// published or sent back with why. After publishing a score changes only
// by a correction a second person who approves results agrees to.
import { PreviewCardLink } from "./SchoolResultsCards";
import { FamiliesPlanLines } from "./SchoolResultsFamilies";
import { useEffect, useMemo, useRef, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { ApiError, get, post, put } from "../api";
import { toast } from "../toast";
import { useAuth } from "../auth";
import { useLeaveWarning } from "../lib/leave";
import { ErrorBox, Field, Items, Modal, PageHeader, Row, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import { plainly } from "./SchoolAccountParts";
import { AreaOff } from "./Schools";
import {
  CORRECTION_WORDS,
  MAX_COMMENT,
  base64Of,
  changeWords,
  correctionTitle,
  effectDone,
  effectWords,
  firstToOpen,
  headRowLine,
  nextStudent,
  nextWords,
  moveWords,
  num,
  ordinal,
  pct,
  problemsTitle,
  publishTells,
  saveWords,
  scoreOf,
  sessionWaitingWords,
  standOuts,
  summaryWords,
  termLabel,
  type ChangeSummary,
  type ClassRecords,
  type ClassResult,
  type Correction,
  type CorrectionPlan,
  type ResultsAssessment,
  type ResultsTerm,
  type SavedRecords,
  type SheetProblem,
  type StudentTerm,
} from "../lib/schoolresults";
import { VoiceTextarea, useVoiceTypeBusy } from "../voiceType";
import { ChatAvatar } from "./ChatAvatar";

/** A reason's limit (send back, decline, a correction): over it, typed by
 * voice, the button waits until it is shortened. */
const REASON_MAX = 500;

const apiBase = (term: string, cls: string) => `/v1/schools/results/terms/${term}/classes/${cls}`;
const plural = (n: number, one: string) => `${n} ${one}${n === 1 ? "" : "s"}`;
const classes = (n: number, what = "") => `${n} ${what}${n === 1 ? "class" : "classes"}`;

// --- a class ready to check ---

/** What stands out, the head's comments, and Approve. */
export function CheckCard({ c, onDone }: { c: ClassResult; onDone: () => void }) {
  const [approving, setApproving] = useState(false);
  const outs = useMemo(() => standOuts(c.results, c.records, { sentBack: c.approval?.state === "sent_back", waiting: c.session?.waiting }), [c]);
  const blocked = c.approve_blocked !== "";
  return (
    <section className="card" aria-labelledby="results-check">
      <div className="results-head">
        <h2 id="results-check">Check and approve</h2>
        <span className="hint">What stands out</span>
      </div>
      {outs.length === 0 ? (
        <p className="hint">Nothing stands out: every subject passed by most of the class.</p>
      ) : (
        <ul className="check-lines" data-testid="check-lines">
          {outs.map((o, i) => (
            <li key={i}>
              <span className={`check-dot ${o.tone}`} aria-hidden="true" />
              <div>
                <span className="check-title">{o.title}</span>
                {o.sub && <span className="sub">{o.sub}</span>}
              </div>
            </li>
          ))}
        </ul>
      )}
      {blocked && (
        <p className="notice warn" data-testid="approve-blocked">
          {c.approve_blocked}
        </p>
      )}
      <div className="row-actions">
        <button type="button" className="primary" disabled={blocked} onClick={() => setApproving(true)}>
          Approve {c.class}
        </button>
        {c.may_head && (
          <Link className="button" to={`/schools/results/${c.term.id}/${c.class_id}/head`}>
            Head's comments
          </Link>
        )}
      </div>
      {approving && <ApproveModal c={c} onClose={() => setApproving(false)} onDone={onDone} />}
    </section>
  );
}

function ApproveModal({ c, onClose, onDone }: { c: ClassResult; onClose: () => void; onDone: () => void }) {
  const act = useAction();
  const r = c.results;
  const typed = c.records?.head_typed ?? 0;
  const lines: [string, string][] = [
    ["Students", String(c.students)],
    ["Class average", r.average == null ? "—" : pct(r.average)],
    ["Subjects in", `${c.in} of ${c.subjects.length}`],
    ["Missed an exam", r.missed_exam === 0 ? "No one" : plural(r.missed_exam, "student")],
  ];
  if (c.records) {
    const left = c.records.students - typed;
    lines.push(["Head's comments", left === 0 ? "All typed" : `${typed} typed · the other ${left} from your templates, or blank`]);
  }
  return (
    <Modal title={`Approve ${c.class}'s ${c.term.name} results?`} onClose={onClose}>
      <dl className="check-sum">
        {lines.map(([k, v]) => (
          <div key={k}>
            <dt>{k}</dt>
            <dd>{v}</dd>
          </div>
        ))}
      </dl>
      <p className="notice">
        Once approved, no sheet, score or comment of {c.class} can change. You or another approver can send it back with a reason, until it is published.
      </p>
      <ErrorBox error={act.error} />
      <div className="row-actions">
        <button
          type="button"
          className="primary"
          disabled={act.busy}
          onClick={() =>
            void act.run(async () => {
              await plainly(post(`${apiBase(c.term.id, c.class_id)}/approve`));
              onClose();
              onDone();
            }, `${c.class} approved`)
          }
        >
          Approve
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

// --- approved: publish or send back ---

export function ApprovedCard({ c, onDone }: { c: ClassResult; onDone: () => void }) {
  const [sending, setSending] = useState(false);
  const [publishing, setPublishing] = useState(false);
  const a = c.approval;
  return (
    <section className="card" aria-labelledby="results-approved" data-testid="approved-card">
      <h2 id="results-approved">Approved</h2>
      <p>
        {a?.approved_by || "Someone"} approved it{a?.approved_at ? ` ${fmtTime(a.approved_at)}` : ""}. Sheets, scores and comments are locked. Publishing makes it final: staff who see the school see it, and a score changed after
        needs a correction approved by a second person. Publishing makes a report card for each student, each with its own code to check it is genuine
        {c.families_plan ? ", and tells their families:" : "."}
      </p>
      {c.families_plan && <FamiliesPlanLines p={c.families_plan} />}
      {(c.session?.waiting.length ?? 0) > 0 && (
        <p className="notice warn" data-testid="session-waiting">
          {sessionWaitingWords(c.session?.waiting ?? [], c.class)}
        </p>
      )}
      {c.may_publish && (
        <div className="row-actions">
          <button type="button" className="primary" onClick={() => setPublishing(true)}>
            {c.families_plan ? `Publish ${c.class} and tell families` : `Publish ${c.class}`}
          </button>
          <button type="button" onClick={() => setSending(true)}>
            Send back
          </button>
          <PreviewCardLink c={c} />
        </div>
      )}
      {c.may_publish && <p className="hint">A preview says PREVIEW across it and has no code: it can't be passed off as the real card.</p>}
      {sending && <SendBackModal c={c} onClose={() => setSending(false)} onDone={onDone} />}
      {publishing && <PublishModal c={c} onClose={() => setPublishing(false)} onDone={onDone} />}
    </section>
  );
}

/** Asked before a class is published: whom it messages, and that it stays. */
function PublishModal({ c, onClose, onDone }: { c: ClassResult; onClose: () => void; onDone: () => void }) {
  const act = useAction();
  return (
    <Modal title={`Publish ${c.class}'s ${c.term.name} results?`} onClose={onClose}>
      <p className="hint">A report card is made for each student. A score changed after needs a correction approved by a second person.</p>
      {c.families_plan && <FamiliesPlanLines p={c.families_plan} />}
      {c.families_plan && (
        <p className="notice warn" data-testid="publish-tells">
          {publishTells(c.families_plan.families)}
        </p>
      )}
      <ErrorBox error={act.error} />
      <div className="row-actions">
        <button
          type="button"
          className="primary"
          disabled={act.busy}
          onClick={() =>
            void act.run(async () => {
              await plainly(post(`${apiBase(c.term.id, c.class_id)}/publish`));
              onClose();
              onDone();
            }, `${c.class} published`)
          }
          data-testid="publish"
        >
          Publish
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

function SendBackModal({ c, onClose, onDone }: { c: ClassResult; onClose: () => void; onDone: () => void }) {
  const [reason, setReason] = useState("");
  const [tried, setTried] = useState(false);
  const act = useAction();
  return (
    <Modal title={`Send ${c.class} back?`} onClose={onClose}>
      <form
        noValidate
        aria-label={`Send ${c.class} back`}
        onSubmit={(e) => {
          e.preventDefault();
          setTried(true);
          if (!reason.trim() || reason.length > REASON_MAX) return;
          void act.run(async () => {
            await plainly(post(`${apiBase(c.term.id, c.class_id)}/reopen`, { reason: reason.trim() }));
            onClose();
            onDone();
          }, `${c.class} sent back`);
        }}
      >
        <p className="hint">It goes back to collecting: sheets, scores and comments can change again, and it is checked and approved again after.</p>
        <Field label="Why" hint="Everyone who uploaded sheets for it, and the class teacher, sees this.">
          <VoiceTextarea rows={3} maxLength={REASON_MAX} value={reason} onChange={(e) => setReason(e.target.value)} />
        </Field>
        {tried && !reason.trim() && <p className="error">Say why it goes back</p>}
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="submit" className="primary" disabled={act.busy || reason.length > REASON_MAX} data-testid="send-back">
            Send back
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

// --- published: corrections ---

export function CorrectionsCard({ c, onDone }: { c: ClassResult; onDone: () => void }) {
  const [declining, setDeclining] = useState<Correction>();
  const [approving, setApproving] = useState<Correction>();
  const act = useAction();
  if (c.corrections.length === 0) return null;
  const decline = (k: Correction, reason: string) =>
    act.run(async () => {
      await plainly(post(`/v1/schools/results/corrections/${k.id}`, { decision: "decline", reason }));
      setDeclining(undefined);
      onDone();
    }, "Correction declined");
  return (
    <section className="card" aria-labelledby="results-corrections">
      <h2 id="results-corrections">Corrections</h2>
      <ErrorBox error={act.error} />
      <Items label="Corrections">
        {c.corrections.map((k) => {
          const w = CORRECTION_WORDS[k.state];
          const move = k.summary.changes.map(moveWords).find(Boolean);
          const who =
            k.state === "waiting"
              ? `Asked by ${k.asked_by}, ${fmtTime(k.asked_at)}`
              : `Asked by ${k.asked_by}, ${k.state} by ${k.decided_by}${k.decided_at ? `, ${fmtTime(k.decided_at)}` : ""}${k.decision_reason ? `: “${k.decision_reason}”` : ""}`;
          return (
            <Row
              key={k.id}
              icon={k.state === "approved" ? "check" : "pencil"}
              tone={k.state === "waiting" ? "warn" : k.state === "approved" ? "ok" : "muted"}
              title={correctionTitle(k)}
              side={<span className={`badge results-state ${w.tone}`}>{w.label}</span>}
              sub={
                <>
                  <span className="sub" data-testid="correction-line">
                    {summaryWords(k.summary)} · “{k.reason}”
                  </span>
                  <span className="sub">
                    {who}
                    {k.state === "waiting" && move ? ` · ${move}` : ""}
                  </span>
                </>
              }
              testid="correction"
              attrs={{ "data-state": k.state }}
            >
              {k.may_decide && (
                <>
                  <button type="button" className="small primary" disabled={act.busy} onClick={() => setApproving(k)}>
                    Approve<span className="sr-only"> the correction to {correctionTitle(k)}</span>
                  </button>
                  <button type="button" className="small" disabled={act.busy} onClick={() => setDeclining(k)}>
                    Decline<span className="sr-only"> the correction to {correctionTitle(k)}</span>
                  </button>
                </>
              )}
            </Row>
          );
        })}
      </Items>
      {declining && <DeclineModal k={declining} busy={act.busy} onClose={() => setDeclining(undefined)} onDecline={(r) => void decline(declining, r)} />}
      {approving && <ApproveCorrectionModal k={approving} onClose={() => setApproving(undefined)} onDone={onDone} />}
    </section>
  );
}

/** Asked before a correction is approved: what it changes, the new report
 * cards, and how many families are messaged, worked out by the server. */
function ApproveCorrectionModal({ k, onClose, onDone }: { k: Correction; onClose: () => void; onDone: () => void }) {
  const url = `/v1/schools/results/corrections/${k.id}`;
  const plan = useLoad(() => plainly(post<Correction>(url, { decision: "check", reason: "" })), [url]);
  const act = useAction();
  const effect = plan.data?.effect;
  return (
    <Modal title="Approve the correction?" onClose={onClose}>
      <p className="hint">
        {correctionTitle(k)}: {summaryWords(k.summary)}.
      </p>
      {effect && (
        <p className="notice warn" data-testid="correction-effect">
          {effectWords(effect)}
        </p>
      )}
      {!effect && !plan.error && <Skeleton rows={1} label="Working out what it changes…" />}
      <ErrorBox error={plan.error ?? act.error} />
      <div className="row-actions">
        <button
          type="button"
          className="primary"
          disabled={act.busy || !effect}
          onClick={() =>
            void act.run(async () => {
              const done = await plainly(post<Correction>(url, { decision: "approve", reason: "" }));
              toast(effectDone(done.effect));
              onClose();
              onDone();
            }, false)
          }
          data-testid="approve-correction"
        >
          Approve
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

function DeclineModal({ k, busy, onClose, onDecline }: { k: Correction; busy: boolean; onClose: () => void; onDecline: (reason: string) => void }) {
  const [reason, setReason] = useState("");
  return (
    <Modal title="Decline the correction?" onClose={onClose}>
      <p className="hint">
        {correctionTitle(k)}: {summaryWords(k.summary)}. Nothing changes; {k.asked_by} is told.
      </p>
      <Field label="Why">
        <VoiceTextarea rows={2} maxLength={REASON_MAX} value={reason} onChange={(e) => setReason(e.target.value)} />
      </Field>
      <div className="row-actions">
        <button type="button" className="primary" disabled={busy || !reason.trim() || reason.length > REASON_MAX} onClick={() => onDecline(reason.trim())} data-testid="decline">
          Decline
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

/** The change a correction or score change makes, under its form. */
function ChangeNote({ s }: { s: ChangeSummary }) {
  const records = s.records ?? [];
  if (s.changes.length === 0 && records.length === 0) return null;
  return (
    <div className="notice" data-testid="change-note">
      {s.changes.slice(0, 3).map((x) => (
        <span key={`${x.student_id}:${x.subject_id}`} className="sheet-plan-line">
          {s.changes.length > 1 ? `${x.student}, ${x.subject}: ` : ""}
          {changeWords(x)}
          {moveWords(x) ? ` · class position ${ordinal(x.was_position)} → ${ordinal(x.now_position)}${x.now_tied ? " (tied)" : ""}` : ""}
        </span>
      ))}
      {s.changes.length + s.more > 3 && <span className="sheet-plan-line">And {plural(s.changes.length + s.more - 3, "more change")}.</span>}
      {records.slice(0, 3).map((r) => (
        <span key={`r:${r.student_id}`} className="sheet-plan-line" data-testid="change-record">
          {r.student}: {r.what.join(", ")} changed
        </span>
      ))}
      {s.record_students > 3 && <span className="sheet-plan-line">And the records of {plural(s.record_students - 3, "more student")}.</span>}
    </div>
  );
}

/** One subject's scores as typed, by assessment, each with what it was. */
function ScoreFields({ assessments, was, values, onChange }: { assessments: ResultsAssessment[]; was: (number | null)[]; values: string[]; onChange: (v: string[]) => void }) {
  return (
    <div className="score-fields">
      {assessments.map((a, i) => {
        const bad = scoreOf(values[i] ?? "", a.max) === undefined;
        return (
          <label key={a.name} className="score-field">
            <span className="score-name">
              {a.name} ({a.max})
            </span>
            <input inputMode="decimal" value={values[i] ?? ""} aria-invalid={bad || undefined} onChange={(e) => onChange(values.map((v, j) => (j === i ? e.target.value : v)))} />
            <span className="score-was">was {was[i] == null ? "blank" : num(was[i] as number)}</span>
          </label>
        );
      })}
    </div>
  );
}

const typedScores = (vals: string[], assessments: ResultsAssessment[]) => assessments.map((a, i) => scoreOf(vals[i] ?? "", a.max));
const asText = (xs: (number | null)[]) => xs.map((x) => (x == null ? "" : num(x)));

type Sheet = { name: string; file: string };

/** Ask for a correction: a score, or a corrected sheet. */
export function CorrectionModal({ c, onClose, onDone }: { c: ClassResult; onClose: () => void; onDone: () => void }) {
  const students = c.results.students;
  const assessments = c.results.assessments;
  const [mode, setMode] = useState<"score" | "sheet">("score");
  const [student, setStudent] = useState(students[0]?.student_id ?? "");
  const [subject, setSubject] = useState(c.subjects[0]?.subject_id ?? "");
  const st = students.find((s) => s.student_id === student);
  const now = st?.subjects.find((x) => x.subject_id === subject)?.scores ?? assessments.map(() => null);
  const [values, setValues] = useState<string[]>(() => asText(now));
  const [reason, setReason] = useState("");
  const [sheet, setSheet] = useState<Sheet>();
  const [plan, setPlan] = useState<CorrectionPlan>();
  const [problems, setProblems] = useState<{ list: SheetProblem[]; total: number }>();
  const [tried, setTried] = useState(false);
  const act = useAction();
  const pick = useRef<HTMLInputElement>(null);
  const url = `/v1/schools/results/terms/${c.term.id}/corrections`;
  const scores = typedScores(values, assessments);
  const bad = scores.some((x) => x === undefined);
  const body = () =>
    mode === "score"
      ? { kind: "score", student_id: student, subject_id: subject, scores, reason: reason.trim() }
      : { kind: "sheet", class_id: c.class_id, subject_id: subject || null, file_name: sheet?.name ?? "", file: sheet?.file ?? "", reason: reason.trim() };
  const check = async () => {
    setProblems(undefined);
    try {
      setPlan(await plainly(post<CorrectionPlan>(url, body())));
    } catch (e) {
      setPlan(undefined);
      if (e instanceof ApiError && e.body.code === "sheet_unreadable" && Array.isArray(e.body.problems)) {
        setProblems({ list: e.body.problems as SheetProblem[], total: Number(e.body.total) || e.body.problems.length });
        return;
      }
      throw e;
    }
  };
  const reset = (f: () => void) => {
    f();
    setPlan(undefined);
    setProblems(undefined);
  };
  const choose = (sid: string, sub: string) => {
    const x = students.find((s) => s.student_id === sid)?.subjects.find((v) => v.subject_id === sub);
    reset(() => {
      setStudent(sid);
      setSubject(sub);
      setValues(asText(x?.scores ?? assessments.map(() => null)));
    });
  };
  const read = (f: File | undefined) => {
    if (!f) return;
    const r = new FileReader();
    r.onload = () => reset(() => setSheet({ name: f.name, file: base64Of(String(r.result)) }));
    r.readAsDataURL(f);
  };
  return (
    <Modal title="Ask for a correction" onClose={onClose}>
      <form
        noValidate
        aria-label="Ask for a correction"
        onSubmit={(e) => {
          e.preventDefault();
          setTried(true);
          if (!reason.trim() || reason.length > REASON_MAX || (mode === "score" && bad) || (mode === "sheet" && !sheet)) return;
          void act.run(async () => {
            if (!plan) return check();
            await plainly(post<CorrectionPlan>(url, { ...body(), confirm: plan.hash }));
            onClose();
            onDone();
          }, plan ? "Correction asked for: a second person decides it" : false);
        }}
      >
        <p className="hint">{c.class} is published. A correction changes it once a second person who approves results agrees.</p>
        {mode === "score" ? (
          <>
            <Field label="Student">
              <select value={student} onChange={(e) => choose(e.target.value, subject)}>
                {students.map((s) => (
                  <option key={s.student_id} value={s.student_id}>
                    {s.name}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Subject">
              <select value={subject} onChange={(e) => choose(student, e.target.value)}>
                {c.subjects.map((s) => (
                  <option key={s.subject_id} value={s.subject_id}>
                    {s.name}
                  </option>
                ))}
              </select>
            </Field>
            <ScoreFields assessments={assessments} was={now} values={values} onChange={(v) => reset(() => setValues(v))} />
            {tried && bad && <p className="error">Type each score as a number up to its most marks, or leave it blank.</p>}
          </>
        ) : (
          <>
            <Field label="Which sheet">
              <select value={subject} onChange={(e) => reset(() => setSubject(e.target.value))}>
                <option value="">The class sheet: all subjects</option>
                {c.subjects.map((s) => (
                  <option key={s.subject_id} value={s.subject_id}>
                    {s.name} only
                  </option>
                ))}
              </select>
            </Field>
            <Field label="The corrected sheet" hint="Excel (.xlsx) or CSV, up to 2 MB.">
              <input ref={pick} type="file" accept=".xlsx,.csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet,text/csv" onChange={(e) => read(e.target.files?.[0])} />
            </Field>
        {tried && !sheet && <p className="error">Choose the corrected sheet</p>}
          </>
        )}
        {plan && <ChangeNote s={plan.summary} />}
        {problems && (
          <div className="notice danger" role="alert" data-testid="sheet-problems">
            <strong>{problemsTitle(problems.total)}</strong>
            {problems.list.slice(0, 5).map((p, i) => (
              <span key={i} className="sheet-plan-line">
                {[p.row, p.column, p.why].filter(Boolean).join(" · ")}
              </span>
            ))}
          </div>
        )}
        <Field label="Why">
          <VoiceTextarea rows={2} maxLength={REASON_MAX} value={reason} onChange={(e) => setReason(e.target.value)} />
        </Field>
        {tried && !reason.trim() && <p className="error">Say why the correction is needed</p>}
        <button
          type="button"
          className="link"
          onClick={() =>
            reset(() => {
              setMode(mode === "score" ? "sheet" : "score");
              setTried(false);
              if (mode === "score") setSubject("");
              else choose(student, c.subjects[0]?.subject_id ?? "");
            })
          }
        >
          {mode === "score" ? "Or upload a corrected sheet" : "Or correct one score"}
        </button>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="submit" className="primary" disabled={act.busy || reason.length > REASON_MAX} data-testid="correction-ask">
            {plan ? "Ask for this correction" : "Check the correction"}
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

// --- the results list: publish every approved class ---

export function PublishAllModal({ data, onClose, onDone }: { data: ResultsTerm; onClose: () => void; onDone: () => void }) {
  const act = useAction();
  const names = data.classes.filter((c) => c.state === "approved").map((c) => c.class);
  return (
    <Modal title={`Publish ${classes(data.approved, "approved ")}?`} onClose={onClose}>
      <p className="hint">
        {termLabel(data.term)}: {names.join(", ")}. Publishing makes them final: a score changed after needs a correction approved by a second person. Publishing makes a report card for each student, each with its own code to check it is genuine.
      </p>
      <p className="notice warn" data-testid="publish-tells">
        {publishTells(data.publish_families)} Each class's page says whose family gets the result and whose is told to see the bursar.
      </p>
      <ErrorBox error={act.error} />
      <div className="row-actions">
        <button
          type="button"
          className="primary"
          disabled={act.busy}
          onClick={() =>
            void act.run(async () => {
              await plainly(post(`/v1/schools/results/terms/${data.term.id}/publish`));
              onClose();
              onDone();
            }, `${classes(data.approved)} published`)
          }
        >
          Publish
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

// --- the student page: change a score before approving ---

export function ScoreModal({ x, onClose, onDone }: { x: StudentTerm; onClose: () => void; onDone: () => void }) {
  const subjects = x.result.subjects.filter((s) => x.score_subjects.includes(s.subject_id));
  const [sid, setSid] = useState(subjects[0]?.subject_id ?? x.score_subjects[0] ?? "");
  const was = x.result.subjects.find((s) => s.subject_id === sid)?.scores ?? x.assessments.map(() => null);
  const [values, setValues] = useState<string[]>(() => asText(was));
  const [tried, setTried] = useState(false);
  const act = useAction();
  const scores = typedScores(values, x.assessments);
  const bad = scores.some((v) => v === undefined);
  return (
    <Modal title={`Change ${x.result.name}'s scores`} onClose={onClose}>
      <form
        noValidate
        aria-label="Change a score"
        onSubmit={(e) => {
          e.preventDefault();
          setTried(true);
          if (bad) return;
          void act.run(async () => {
            await plainly(put(`/v1/schools/results/terms/${x.term.id}/students/${x.result.student_id}/scores`, { subject_id: sid, scores }));
            onClose();
            onDone();
          }, "Scores saved");
        }}
      >
        <p className="hint">Kept in {x.class}'s history as a change of its own. A sheet uploaded later replaces it.</p>
        {subjects.length > 1 && (
          <Field label="Subject">
            <select
              value={sid}
              onChange={(e) => {
                setSid(e.target.value);
                setValues(asText(x.result.subjects.find((s) => s.subject_id === e.target.value)?.scores ?? x.assessments.map(() => null)));
              }}
            >
              {subjects.map((s) => (
                <option key={s.subject_id} value={s.subject_id}>
                  {s.name}
                </option>
              ))}
            </select>
          </Field>
        )}
        {subjects.length === 1 && <p className="check-title">{subjects[0]?.name}</p>}
        <ScoreFields assessments={x.assessments} was={was} values={values} onChange={setValues} />
        {tried && bad && <p className="error">Type each score as a number up to its most marks, or leave it blank.</p>}
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="submit" className="primary" disabled={act.busy}>
            Save
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

// --- the head's comments page ---

export function SchoolResultsHead() {
  const { term = "", class: classID = "" } = useParams();
  const { me } = useAuth();
  const base = apiBase(term, classID);
  const page = useLoad(() => get<ClassRecords>(`${base}/records`), [base]);
  if (!me?.schools) return <AreaOff title="Results" />;
  const back = `/schools/results/${term}/${classID}`;
  if (!page.data) {
    return (
      <>
        <p className="crumbs">
          <Link to={back}>The class</Link>
        </p>
        <PageHeader title="Head's comments" />
        <ErrorBox error={page.error} />
        {!page.error && <Skeleton rows={6} label="Loading the class…" />}
      </>
    );
  }
  return <HeadEditor key={page.data.students.map((s) => s.head_comment).join("|")} x={page.data} base={base} back={back} onSaved={page.reload} />;
}

function HeadEditor({ x, base, back, onSaved }: { x: ClassRecords; base: string; back: string; onSaved: () => void }) {
  const start = useMemo(() => Object.fromEntries(x.students.map((s) => [s.student_id, s.head_comment])), [x]);
  const [draft, setDraft] = useState<Record<string, string>>(start);
  const [q, setQ] = useState("");
  // One student open at a time (docs/spec/voice.md §31 item 5): the first
  // with no comment typed; Next opens the next, ready to type or say it.
  const [open, setOpen] = useState<string | null>(() => (x.may_head ? firstToOpen(x.students, start) : null));
  const box = useRef<HTMLTextAreaElement>(null);
  const ready = useRef(false);
  const show = (id: string | null) => {
    ready.current = id != null;
    setOpen(id);
  };
  useEffect(() => {
    if (!ready.current || !box.current) return;
    ready.current = false;
    // Focused, never listening: the microphone starts only when tapped.
    box.current.focus();
    box.current.scrollIntoView({ block: "nearest" });
  }, [open]);
  const act = useAction();
  // Words on their way into the open box (listening, writing): Next, the
  // other rows and Save wait, so the box never goes with them.
  const typing = useVoiceTypeBusy();
  const changed = x.students.filter((s) => (draft[s.student_id] ?? "").trim() !== (start[s.student_id] ?? "").trim());
  useLeaveWarning(changed.length > 0);
  const settled = x.state === "approved" || x.state === "published";
  const typed = x.students.filter((s) => (draft[s.student_id] ?? "").trim() !== "").length;
  // A comment over its limit (typed by voice goes in whole) waits to be shortened.
  const long = x.students.some((s) => (draft[s.student_id] ?? "").length > MAX_COMMENT);
  const needle = q.trim().toLowerCase();
  const shown = needle ? x.students.filter((s) => s.name.toLowerCase().includes(needle)) : x.students;
  const save = () =>
    act.run(async () => {
      await plainly(put<SavedRecords>(`${base}/head-comments`, { students: changed.map((s) => ({ student_id: s.student_id, comment: (draft[s.student_id] ?? "").trim() })) }));
      onSaved();
    }, "Head's comments saved");
  return (
    <>
      <p className="crumbs">
        <Link to={back}>{x.class}</Link>
      </p>
      <PageHeader
        title="Head's comments"
        description={`${x.class} · ${termLabel(x.term)}`}
        actions={
          x.may_head && (
            <button type="button" className="primary" disabled={act.busy || changed.length === 0 || long || typing} onClick={() => void save()} data-testid="head-save">
              {saveWords(changed.length)}
            </button>
          )
        }
      />
      <p className="record-done" data-testid="head-done">
        {/* Once approved, those the templates filled are written too. */}
        {typed} {settled ? "written" : "typed"} · {x.students.length - typed} {!settled && x.templates.length ? "from templates" : "blank"}
      </p>
      {!x.may_head && (
        <p className="notice">
          {x.state === "approved" || x.state === "published" ? `${x.class} is ${x.state}: its comments are locked.` : "Only those who approve results type the head's comments."}
        </p>
      )}
      <ErrorBox error={act.error} />
      <section className="card" aria-labelledby="head-list">
        <div className="results-head">
          <h2 id="head-list" className="sr-only">
            Students
          </h2>
          <p className="hint">A template fills a blank comment by the student's average when you approve. Typing over it makes it yours.</p>
          <input type="search" className="results-find" aria-label="Find a student" placeholder="Find a student" value={q} onChange={(e) => setQ(e.target.value)} />
        </div>
        <ul className="head-rows" aria-label="Students">
          {shown.map((s, i) => {
            const v = draft[s.student_id] ?? "";
            const avg = s.average == null ? "" : s.average.toFixed(1);
            if (x.may_head && open === s.student_id) {
              const next = nextStudent(shown, s.student_id);
              const blank = v.trim() === "";
              return (
                <li key={s.student_id} className="head-open" data-testid="head-row" data-open="true">
                  <label className="head-field">
                    <span className="head-open-top">
                      <span className="head-open-name">{[s.name, avg].filter(Boolean).join(" · ")}</span>
                      <span className={v.length > MAX_COMMENT ? "head-count over" : "head-count"}>
                        {v.length} / {MAX_COMMENT}
                      </span>
                    </span>
                    <VoiceTextarea
                      ref={box}
                      rows={2}
                      maxLength={MAX_COMMENT}
                      value={v}
                      aria-label={`Head's comment for ${s.name}`}
                      placeholder={s.head_template || "Type the head's comment"}
                      onChange={(e) => setDraft({ ...draft, [s.student_id]: e.target.value })}
                      data-testid="head-comment"
                    />
                  </label>
                  <p className="head-teacher hint">
                    {s.comment ? `Class teacher: “${s.comment}”` : "No class teacher's comment yet"}
                    {blank && s.head_template && !s.head_comment ? " · from the template when you approve" : ""}
                  </p>
                  <div className="head-next">
                    {s.head_template && (
                      <button
                        type="button"
                        className="link"
                        disabled={typing}
                        aria-label={`Use the template for ${s.name}`}
                        onClick={() => {
                          // Blank: the template fills it when the class is approved.
                          setDraft({ ...draft, [s.student_id]: "" });
                          show(next?.student_id ?? null);
                        }}
                        data-testid="head-template"
                      >
                        Use the template
                      </button>
                    )}
                    <button type="button" className="link head-next-go" disabled={typing} onClick={() => show(next?.student_id ?? null)} data-testid="head-next">
                      {nextWords(next)}
                    </button>
                  </div>
                </li>
              );
            }
            const line = headRowLine(s, v);
            const inner = (
              <>
                <ChatAvatar name={s.name} className="head-face" />
                <span className="head-who">
                  <span className="check-title">{s.name}</span>
                  <span className={line.quiet ? "sub head-line quiet" : "sub head-line"}>{line.text}</span>
                </span>
                {avg && <span className="head-avg">{avg}</span>}
              </>
            );
            return (
              <li key={s.student_id} data-testid="head-row" className={i === 0 ? "first" : undefined}>
                {x.may_head ? (
                  <button type="button" className="head-pick" disabled={typing} onClick={() => show(s.student_id)}>
                    {inner}
                  </button>
                ) : (
                  <div className="head-pick">{inner}</div>
                )}
              </li>
            );
          })}
        </ul>
      </section>
    </>
  );
}
