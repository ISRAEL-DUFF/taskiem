// Schools > Results > a class > one student (docs/spec/school-results.md
// 6, 7, 14; step R3): their term worked out from the scores (each
// subject's scores, total, grade and position; their average and position
// in the class), what their term record holds, and at the session's last
// term the session's figures. For those who see the whole class. On a
// phone the subjects are rows instead of a table.
import { useState } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { get } from "../api";
import { useAuth } from "../auth";
import { ErrorBox, PageHeader, Skeleton, useLoad } from "../ui";
import { AreaOff } from "./Schools";
import { RecordModal } from "./SchoolResultsRecords";
import { ScoreModal } from "./SchoolResultsCheck";
import { StudentCardButton, StudentCardsCard } from "./SchoolResultsCards";
import { StudentFamilyCard } from "./SchoolResultsFamilies";
import {
  sessionWaitingWords,
  bestSubject,
  namesLine,
  num,
  ordinal,
  pct,
  positionWords,
  scaleLine,
  scoresLine,
  studentSub,
  termLabel,
  type StudentTerm,
  type SubjectScore,
} from "../lib/schoolresults";

export function SchoolResultsStudent() {
  const { term = "", class: classID = "", student = "" } = useParams();
  const { me } = useAuth();
  const base = `/v1/schools/results/terms/${term}/classes/${classID}`;
  const page = useLoad(() => get<StudentTerm>(`${base}/students/${student}`), [base, student]);
  const [params, setParams] = useSearchParams();
  const navigate = useNavigate();
  const [changing, setChanging] = useState(false);
  const [scoring, setScoring] = useState(false);
  if (!me?.schools) return <AreaOff title="Results" />;
  const x = page.data;
  const back = `/schools/results/${term}/${classID}`;
  if (!x) {
    return (
      <>
        <p className="crumbs">
          <Link to={back}>The class</Link>
        </p>
        <PageHeader title="Results" />
        <ErrorBox error={page.error} />
        {!page.error && <Skeleton rows={6} label="Loading the student…" />}
      </>
    );
  }
  const st = x.result;
  const s = x.session;
  // Opened from the student before's "Save and go to".
  const editing = x.may_edit && (changing || params.get("change") === "1") && x.result.student_id === student;
  const close = () => {
    setChanging(false);
    if (params.has("change")) setParams({}, { replace: true });
  };
  const rec = x.record;
  const days = rec.days_present != null ? `${rec.days_present} of ${rec.days_open ?? "—"}` : "";
  const missed = st.subjects.filter((v) => v.missed_exam);
  const best = bestSubject(st);
  const foot: [string, string][] = [];
  if (s) {
    if (s.average != null) foot.push(["Session average", pct(s.average)]);
    if (s.position) foot.push(["Session position", `${ordinal(s.position)} of ${s.of}`]);
  } else if (x.positions && st.position) {
    foot.push(["Position", positionWords(st, x.of)]);
  }
  if (days) foot.push(["Days present", days]);
  if (!s && best) foot.push(["Best subject", best]);
  const link = (to: { id: string; name: string } | null, label: string) =>
    to ? (
      <Link className="button" to={`/schools/results/${term}/${classID}/${to.id}`} rel={label === "Previous" ? "prev" : "next"}>
        {label === "Previous" ? "‹ Previous" : "Next ›"}
        <span className="sr-only">: {to.name}</span>
      </Link>
    ) : null;
  return (
    <>
      <p className="crumbs">
        <Link to={back}>{x.class}</Link>
      </p>
      <PageHeader
        title={st.name}
        description={`${st.admission_number} · ${x.class}`}
        actions={
          (x.prev || x.next || x.cards?.length) && (
            <>
              {link(x.prev, "Previous")}
              {link(x.next, "Next")}
              <StudentCardButton x={x} term={term} classID={classID} student={student} />
            </>
          )
        }
      />
      <section className="hero" aria-label={`${st.name}'s term`} data-testid="student-hero">
        <div className="hero-top">
          <span className="hero-label">{termLabel(x.term)}</span>
          {x.positions && st.position ? <span className="hero-tag">{positionWords(st, x.of, false)}</span> : null}
        </div>
        <div className="hero-amount words" data-testid="student-average">
          {st.average == null ? "No average yet" : `${pct(st.average)} average`}
        </div>
        <p className="hero-sub" data-testid="student-sub">
          {studentSub(st)}
          {st.counted > 0 && missed.length > 0 && ` · missed the ${namesLine(missed.map((m) => m.name))} exam`}
        </p>
        {foot.length > 0 && (
          <dl className="hero-foot results-foot">
            {foot.map(([k, v]) => (
              <div key={k}>
                <dt>{k}</dt>
                <dd className={v.length > 12 ? "hero-foot-words" : undefined}>{v}</dd>
              </div>
            ))}
          </dl>
        )}
      </section>

      <div className="run-desk late-cols">
        <div>
          <section className="card" aria-labelledby="student-subjects">
            <div className="results-head">
              <h2 id="student-subjects">{s ? "This term" : "Subjects"}</h2>
              {x.score_subjects.length > 0 && st.subjects.length > 0 && (
                <button type="button" onClick={() => setScoring(true)} data-testid="score-change">
                  Change a score<span className="sr-only"> for {st.name}</span>
                </button>
              )}
            </div>
            {st.subjects.length === 0 ? (
              <p className="hint">No scores for {st.name} yet this term.</p>
            ) : (
              <>
                <div className="results-table results-wide" tabIndex={0} role="region" aria-label={`${st.name}'s subjects`}>
                  <table className="results-figures">
                    <thead>
                      <tr>
                        <th scope="col">Subject</th>
                        {x.assessments.map((a) => (
                          <th key={a.name} scope="col">
                            {a.name} ({a.max})
                          </th>
                        ))}
                        <th scope="col">Total</th>
                        <th scope="col">Grade</th>
                        {x.positions && <th scope="col">Position</th>}
                      </tr>
                    </thead>
                    <tbody>
                      {st.subjects.map((v) => (
                        <tr key={v.subject_id} data-testid="student-subject">
                          <th scope="row">{v.name}</th>
                          {x.assessments.map((a, i) => (
                            <td key={a.name}>
                              <Score v={v} i={i} last={x.assessments.length - 1} />
                            </td>
                          ))}
                          <td>{num(v.total)}</td>
                          <td className={v.passed || v.exam_waiting ? "results-grade" : "results-grade results-weak"}>{v.exam_waiting ? "—" : v.grade}</td>
                          {x.positions && <td>{v.position ? ordinal(v.position) : "—"}</td>}
                        </tr>
                      ))}
                    </tbody>
                    {!s && (
                      <tfoot>
                        <tr>
                          <th scope="row">Total</th>
                          {x.assessments.map((a) => (
                            <td key={a.name} />
                          ))}
                          <td>{num(st.total)}</td>
                          <td />
                          {x.positions && <td />}
                        </tr>
                      </tfoot>
                    )}
                  </table>
                </div>
                <ul className="results-narrow" aria-label={`${st.name}'s subjects`}>
                  {st.subjects.map((v) => (
                    <li key={v.subject_id}>
                      <div className="item-top">
                        <span className="title">{v.name}</span>
                        <span className="item-figure">
                          {num(v.total)} <span className={v.passed || v.exam_waiting ? undefined : "results-weak"}>{v.grade}</span>
                        </span>
                      </div>
                      <span className="sub">
                        {scoresLine(v, x.assessments)}
                        {x.positions && v.position ? ` · ${ordinal(v.position)} in class` : ""}
                      </span>
                    </li>
                  ))}
                </ul>
              </>
            )}
            {missed.length > 0 && (
              <p className="hint" data-testid="student-missed">
                ABS: missed the exam.{" "}
                {x.missed_exam_counts === "zero"
                  ? `The exam counts as zero, as the school has set.`
                  : `${namesLine(missed.map((m) => m.name))} ${missed.length === 1 ? "is" : "are"} left out of this term's average, as the school has set.`}
              </p>
            )}
          </section>

          {s && (
            <section className="card" aria-labelledby="student-session">
              <h2 id="student-session">The session</h2>
              <div className="results-table results-wide" tabIndex={0} role="region" aria-label={`${st.name}'s session`}>
                <table className="results-figures">
                  <thead>
                    <tr>
                      <th scope="col">Subject</th>
                      {s.terms.map((t) => (
                        <th key={t} scope="col">
                          {t}
                        </th>
                      ))}
                      <th scope="col">Session average</th>
                    </tr>
                  </thead>
                  <tbody>
                    {s.subjects.map((v) => (
                      <tr key={v.subject_id} data-testid="session-subject">
                        <th scope="row">{v.name}</th>
                        {v.totals.map((t, i) => (
                          <td key={i}>{t == null ? "—" : `${num(t)}${v.missed_exam[i] ? " (ABS)" : ""}`}</td>
                        ))}
                        <td>{v.average == null ? "—" : v.average.toFixed(1)}</td>
                      </tr>
                    ))}
                  </tbody>
                  <tfoot>
                    <tr>
                      <th scope="row">Average</th>
                      {s.averages.map((a, i) => (
                        <td key={i}>{a == null ? "—" : a.toFixed(1)}</td>
                      ))}
                      <td data-testid="session-average">{s.average == null ? "—" : s.average.toFixed(1)}</td>
                    </tr>
                  </tfoot>
                </table>
              </div>
              <ul className="results-narrow" aria-label={`${st.name}'s session`}>
                {s.subjects.map((v) => (
                  <li key={v.subject_id}>
                    <div className="item-top">
                      <span className="title">{v.name}</span>
                      <span className="item-figure">{v.average == null ? "—" : v.average.toFixed(1)}</span>
                    </div>
                    <span className="sub">{s.terms.map((t, i) => `${t} ${v.totals[i] == null ? "—" : `${num(v.totals[i] ?? 0)}${v.missed_exam[i] ? " (ABS)" : ""}`}`).join(" · ")}</span>
                  </li>
                ))}
                <li>
                  <div className="item-top">
                    <span className="title">Session average</span>
                    <span className="item-figure">{s.average == null ? "—" : s.average.toFixed(1)}</span>
                  </div>
                  <span className="sub">{s.terms.map((t, i) => `${t} ${s.averages[i] == null ? "—" : (s.averages[i] ?? 0).toFixed(1)}`).join(" · ")}</span>
                </li>
              </ul>
              {s.waiting.length > 0 && <p className="notice warn">{sessionWaitingWords(s.waiting)}</p>}
              <p className="hint">
                A subject's session average is of the terms the student sat it.
                {x.missed_exam_counts === "absent" ? " A term with its exam missed is left out of it, as the school has set." : ""}
              </p>
            </section>
          )}
        </div>
        <div>
          <StudentFamilyCard x={x} />
          <StudentCardsCard x={x} term={term} classID={classID} student={student} />

          <section className="card" aria-labelledby="student-record">
            <div className="results-head">
              <h2 id="student-record">Attendance, comments and ratings</h2>
              {x.may_edit && (
                <button type="button" onClick={() => setChanging(true)} data-testid="record-change">
                  Change<span className="sr-only"> {st.name}'s attendance, comment and ratings</span>
                </button>
              )}
            </div>
            <dl className="sheet-plan student-record">
              <dt>Days present</dt>
              <dd data-testid="student-days">{days ? `${days} days open` : "Not given yet"}</dd>
              <dt>Class teacher's comment</dt>
              <dd data-testid="student-comment">{rec.comment ? `${rec.comment}${rec.class_teacher ? ` (${rec.class_teacher})` : ""}` : "None yet"}</dd>
              {x.traits.length > 0 && (
                <>
                  <dt>Ratings</dt>
                  <dd data-testid="student-ratings">
                    {rec.ratings.length ? rec.ratings.map((r) => `${r.name} ${r.value}`).join(" · ") : "None yet"}
                  </dd>
                </>
              )}
              <dt>Grading</dt>
              <dd>
                {scaleLine(x.scale)} · pass mark {x.pass_mark}
              </dd>
              <dt>Head's comment</dt>
              <dd data-testid="student-head">
                {rec.head_comment || (rec.head_template ? `${rec.head_template} (the template, when the class is approved)` : "Typed when the class is checked")}
              </dd>
            </dl>
          </section>
        </div>
      </div>
      {scoring && (
        <ScoreModal
          x={x}
          onClose={() => setScoring(false)}
          onDone={() => {
            setScoring(false);
            page.reload();
          }}
        />
      )}
      {editing && (
        <RecordModal
          key={st.student_id}
          x={x}
          onClose={close}
          onSaved={(next) => {
            setChanging(false);
            if (next && x.next) navigate(`/schools/results/${term}/${classID}/${x.next.id}?change=1`);
            else {
              close();
              page.reload();
            }
          }}
        />
      )}
    </>
  );
}

/** One assessment's score: blank is ABS on the exam, a dash before it. */
function Score({ v, i, last }: { v: SubjectScore; i: number; last: number }) {
  const n = v.scores[i];
  if (n == null) return i === last ? v.exam_waiting ? <span className="sub">Not in yet</span> : <span className="results-abs">ABS</span> : <span aria-label="blank">–</span>;
  return <>{num(n)}</>;
}
