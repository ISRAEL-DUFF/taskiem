// Schools > Results > a class > comments, attendance and ratings
// (docs/spec/school-results.md 7; step R4): typed for the whole class at
// once (a table on a wide screen, one student at a time on a phone) or for
// one student from their page. For the class teacher and those who set
// results up. A class sheet uploaded later changes only the cells filled in
// on it.
import { useEffect, useId, useMemo, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { get, put } from "../api";
import { useAuth } from "../auth";
import { useLeaveWarning } from "../lib/leave";
import { ErrorBox, Modal, PageHeader, Skeleton, useAction, useLoad } from "../ui";
import { AreaOff } from "./Schools";
import {
  MAX_COMMENT,
  daysOf,
  daysProblem,
  draftDone,
  draftOf,
  editOf,
  missedWords,
  ordinal,
  pct,
  ratingScale,
  recordsLockedWords,
  sameDraft,
  saveWords,
  termLabel,
  type ClassRecords,
  type RecordDraft,
  type SavedRecords,
  type StudentTerm,
} from "../lib/schoolresults";
import { VoiceTextarea, useVoiceTypeBusy } from "../voiceType";

const BLANK: RecordDraft = { days: "", comment: "", ratings: {} };

/** Wide enough for the whole class as a table. */
function useWide(): boolean {
  const q = "(min-width: 900px)";
  const [wide, setWide] = useState(() => typeof window.matchMedia !== "function" || window.matchMedia(q).matches);
  useEffect(() => {
    if (typeof window.matchMedia !== "function") return;
    const m = window.matchMedia(q);
    const on = () => setWide(m.matches);
    m.addEventListener("change", on);
    return () => m.removeEventListener("change", on);
  }, []);
  return wide;
}

/** One trait rated 1 to 5: buttons, the one chosen pressed; pressing it again clears it. */
function RatingPick({ who, trait, value, onChange }: { who: string; trait: string; value: number; onChange: (n: number) => void }) {
  return (
    <div className="rating-line">
      <span className="rating-name" aria-hidden="true">
        {trait}
      </span>
      <div className="rating-pick" role="group" aria-label={who ? `${who}: ${trait}` : trait}>
        {[1, 2, 3, 4, 5].map((n) => (
          <button key={n} type="button" aria-pressed={value === n} onClick={() => onChange(value === n ? 0 : n)}>
            {n}
          </button>
        ))}
      </div>
    </div>
  );
}

/** Days present, the class teacher's comment and the ratings for one student. */
function RecordFields({
  who,
  traits,
  draft,
  onChange,
  open,
  openDraft,
  onOpen,
}: {
  who: string;
  traits: string[];
  draft: RecordDraft;
  onChange: (d: RecordDraft) => void;
  /** The days open, when known. */
  open: number | null;
  /** Days open as typed, when it is typed here (no class days open yet). */
  openDraft?: string;
  onOpen?: (s: string) => void;
}) {
  const id = useId();
  const problem = daysProblem(draft.days, open);
  return (
    <div className="record-fields">
      <div className="record-days">
        <label className="field">
          <span>Days present</span>
          <span className="record-days-line">
            <input
              inputMode="numeric"
              value={draft.days}
              onChange={(e) => onChange({ ...draft, days: e.target.value })}
              aria-invalid={problem ? true : undefined}
              aria-describedby={`${id}-days`}
              data-testid="record-days"
            />
            {onOpen ? null : <span className="hint" id={`${id}-days`}>{open == null ? "No days open set yet" : `of ${open} days open`}</span>}
          </span>
        </label>
        {onOpen && (
          <label className="field">
            <span>Days open</span>
            <input inputMode="numeric" value={openDraft ?? ""} onChange={(e) => onOpen(e.target.value)} id={`${id}-days`} />
          </label>
        )}
      </div>
      {problem && (
        <p className="record-problem" role="alert">
          {problem}
        </p>
      )}
      <label className="field">
        <span>Class teacher's comment</span>
        <VoiceTextarea rows={2} maxLength={MAX_COMMENT} value={draft.comment} onChange={(e) => onChange({ ...draft, comment: e.target.value })} data-testid="record-comment" />
        <span className={draft.comment.length > MAX_COMMENT ? "hint record-count over" : "hint record-count"} aria-live="polite">
          {draft.comment.length} of {MAX_COMMENT}
        </span>
      </label>
      {traits.length > 0 && (
        <div className="record-ratings">
          <p className="record-ratings-head">
            Ratings
            <span className="hint">{ratingScale()}</span>
          </p>
          {traits.map((t) => (
            <RatingPick key={t} who={who} trait={t} value={draft.ratings[t] ?? 0} onChange={(n) => onChange({ ...draft, ratings: { ...draft.ratings, [t]: n } })} />
          ))}
        </div>
      )}
    </div>
  );
}

/** One student's record, from their page: Save, or save and go to the next. */
export function RecordModal({ x, onClose, onSaved }: { x: StudentTerm; onClose: () => void; onSaved: (next: boolean) => void }) {
  const rec = x.record;
  const start = useMemo(() => draftOf({ days_present: rec.days_present, comment: rec.comment, ratings: Object.fromEntries(rec.ratings.map((r) => [r.name, r.value])) }), [rec]);
  const [draft, setDraft] = useState(start);
  const [openDraft, setOpenDraft] = useState("");
  const act = useAction();
  const typedOpen = rec.days_open == null;
  const open = typedOpen ? (daysOf(openDraft) ?? null) : rec.days_open;
  // A comment over its limit (typed by voice goes in whole) waits to be shortened.
  useLeaveWarning(!sameDraft(draft, start) || openDraft.trim() !== "");
  const bad = !!daysProblem(draft.days, open) || (typedOpen && daysOf(openDraft) === undefined) || draft.comment.length > MAX_COMMENT;
  const save = (next: boolean) =>
    act.run(async () => {
      const e = editOf(x.result.student_id, draft);
      await put<SavedRecords>(`/v1/schools/results/terms/${x.term.id}/students/${x.result.student_id}`, {
        days_present: e.days_present,
        comment: e.comment,
        ratings: e.ratings,
        ...(typedOpen && open != null ? { days_open: open } : {}),
      });
      onSaved(next);
    }, `${x.result.name}'s record saved`);
  const pos = x.positions && x.result.position ? ` · ${ordinal(x.result.position)} of ${x.of}` : "";
  return (
    <Modal title={`${x.result.name}: attendance, comment and ratings`} onClose={onClose}>
      <form
        noValidate
        aria-label={`${x.result.name}'s record`}
        onSubmit={(e) => {
          e.preventDefault();
          if (!bad) void save(false);
        }}
      >
        <p className="hint record-sub">
          {termLabel(x.term)} · {x.class}
          {pos}
        </p>
        <RecordFields
          who=""
          traits={x.traits}
          draft={draft}
          onChange={setDraft}
          open={open}
          {...(typedOpen ? { openDraft, onOpen: setOpenDraft } : {})}
        />
        <ErrorBox error={act.error} />
        <div className="record-buttons">
          {x.next && (
            <button type="button" className="primary" disabled={act.busy || bad} onClick={() => void save(true)} data-testid="record-save-next">
              Save and go to {x.next.name}
            </button>
          )}
          <button type="submit" className={x.next ? undefined : "primary"} disabled={act.busy || bad} data-testid="record-save">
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

export function SchoolResultsRecords() {
  const { term = "", class: classID = "" } = useParams();
  const { me } = useAuth();
  const path = `/v1/schools/results/terms/${term}/classes/${classID}/records`;
  const page = useLoad(() => get<ClassRecords>(path), [path]);
  const back = `/schools/results/${term}/${classID}`;
  if (!me?.schools) return <AreaOff title="Results" />;
  if (!page.data) {
    return (
      <>
        <p className="crumbs">
          <Link to={back}>The class</Link>
        </p>
        <PageHeader title="Comments, attendance and ratings" />
        <ErrorBox error={page.error} />
        {!page.error && <Skeleton rows={6} label="Loading the class…" />}
      </>
    );
  }
  return <RecordsEditor x={page.data} path={path} back={back} />;
}

function RecordsEditor({ x, path, back }: { x: ClassRecords; path: string; back: string }) {
  const wide = useWide();
  const start = useMemo(() => Object.fromEntries(x.students.map((s) => [s.student_id, draftOf(s)])), [x]);
  const [base, setBase] = useState(start);
  const [drafts, setDrafts] = useState(start);
  const dr = (id: string): RecordDraft => drafts[id] ?? BLANK;
  const [baseOpen, setBaseOpen] = useState(x.days_open == null ? "" : String(x.days_open));
  const [open, setOpen] = useState(baseOpen);
  const [q, setQ] = useState("");
  const [at, setAt] = useState(() => {
    const i = x.students.findIndex((s) => !s.done);
    return i < 0 ? 0 : i;
  });
  const act = useAction();
  // Words on their way into a comment box: Save and moving on wait.
  const typing = useVoiceTypeBusy();
  const openN = daysOf(open);
  const openBad = openN === undefined || openN === 0 || (openN ?? 0) > 366;
  const openNum = openBad ? null : (openN ?? null);
  const changed = x.students.filter((s) => !sameDraft(dr(s.student_id), base[s.student_id] ?? BLANK));
  const openChanged = open.trim() !== baseOpen.trim() && open.trim() !== "";
  const count = changed.length + (openChanged ? 1 : 0);
  const problems = x.students.filter((s) => daysProblem(dr(s.student_id).days, openNum));
  const long = x.students.some((s) => dr(s.student_id).comment.length > MAX_COMMENT);
  const bad = (open.trim() !== "" && openBad) || problems.length > 0 || long;
  useLeaveWarning(count > 0);
  const done = x.students.filter((s) => draftDone(dr(s.student_id), x.traits)).length;
  const set = (id: string, d: RecordDraft) => setDrafts((all) => ({ ...all, [id]: d }));
  const save = (then?: () => void) =>
    act.run(
      async () => {
        if (count > 0) {
          await put<SavedRecords>(path, {
            ...(openChanged && openNum != null ? { days_open: openNum } : {}),
            students: changed.map((s) => editOf(s.student_id, dr(s.student_id))),
          });
          setBase(drafts);
          setBaseOpen(open);
        }
        then?.();
      },
      count > 0 ? `Saved ${count === 1 ? "1 change" : `${count} changes`}` : false,
    );
  const counts = `Comments: ${x.students.filter((s) => dr(s.student_id).comment.trim()).length} of ${x.students.length}${
    x.traits.length ? ` · ratings: ${x.students.filter((s) => x.traits.every((t) => dr(s.student_id).ratings[t])).length} of ${x.students.length}` : ""
  }`;
  const sub = `${termLabel(x.term)} · ${x.class}${x.class_teacher ? ` · class teacher ${x.class_teacher}` : ""}`;
  const openField = (
    <label className="record-open">
      <span>Days open this term</span>
      <input inputMode="numeric" value={open} onChange={(e) => setOpen(e.target.value)} aria-invalid={open.trim() !== "" && openBad ? true : undefined} data-testid="record-open" />
    </label>
  );

  if (x.students.length === 0) {
    return (
      <>
        <p className="crumbs">
          <Link to={back}>{x.class}</Link>
        </p>
        <PageHeader title="Comments, attendance and ratings" description={sub} />
        <p className="hint">No students in {x.class} this term.</p>
      </>
    );
  }

  // Approved or published, or someone who may only read them.
  const locked = !x.may_edit && (
    <p className="notice" data-testid="records-locked">
      {recordsLockedWords(x)}
    </p>
  );

  if (!wide) {
    const s = x.students[Math.min(at, x.students.length - 1)];
    if (!s) return null;
    const d = dr(s.student_id);
    const prev = x.students[at - 1];
    const next = x.students[at + 1];
    const first = (n: string) => n.split(" ")[0];
    return (
      <>
        <p className="crumbs">
          <Link to={back}>{x.class}</Link>
        </p>
        <PageHeader title="Comments, attendance and ratings" />
        <p className="hint record-done" data-testid="record-done">
          {termLabel(x.term)} · {done} of {x.students.length} done
        </p>
        <div className="record-progress" role="progressbar" aria-label="Done" aria-valuemin={0} aria-valuemax={x.students.length} aria-valuenow={done}>
          <span style={{ width: `${(100 * done) / x.students.length}%` }} />
        </div>
        {locked}
        <section className="card record-one" aria-labelledby="record-who">
          <div className="record-who">
            <div>
              <h2 id="record-who">{s.name}</h2>
              <p className="hint">
                {at + 1} of {x.students.length}
                {s.average != null ? ` · ${pct(s.average)}` : ""}
                {s.position ? ` · ${ordinal(s.position)}` : ""}
              </p>
            </div>
            {draftDone(d, x.traits) && <span className="badge results-state ok">Done</span>}
          </div>
          <fieldset className="bare-set" disabled={!x.may_edit}>
            {baseOpen === "" ? openField : null}
            <RecordFields who={s.name} traits={x.traits} draft={d} onChange={(v) => set(s.student_id, v)} open={openNum} />
          </fieldset>
        </section>
        <ErrorBox error={act.error} />
        <div className="record-step">
          {prev ? (
            <button type="button" disabled={typing} onClick={() => setAt(at - 1)} data-testid="record-prev">
              ‹ {first(prev.name)}
              <span className="sr-only">: back to {prev.name}</span>
            </button>
          ) : (
            <span />
          )}
          <button
            type="button"
            className="primary"
            disabled={act.busy || bad || typing}
            onClick={() => void save(next ? () => setAt(at + 1) : undefined)}
            data-testid="record-next"
          >
            {next ? `${x.may_edit ? "Save, next" : "Next"}: ${first(next.name)} ›` : count > 0 ? saveWords(count) : x.may_edit ? "Saved" : "Last student"}
            {next && <span className="sr-only"> ({next.name})</span>}
          </button>
        </div>
      </>
    );
  }

  const needle = q.trim().toLowerCase();
  const shown = needle ? x.students.filter((s) => s.name.toLowerCase().includes(needle) || s.admission_number.toLowerCase().includes(needle)) : x.students;
  return (
    <>
      <p className="crumbs">
        <Link to={back}>{x.class}</Link>
      </p>
      <PageHeader
        title="Comments, attendance and ratings"
        description={sub}
        actions={
          <>
            <Link className="button" to={back}>
              {x.may_edit ? "Cancel" : "Back"}
            </Link>
            {x.may_edit && (
              <button type="button" className="primary" disabled={act.busy || bad || count === 0 || typing} onClick={() => void save()} data-testid="records-save">
                {count === 0 ? "Saved" : saveWords(count)}
              </button>
            )}
          </>
        }
      />
      <ErrorBox error={act.error} />
      {locked}
      <section className="card" aria-label="The class">
        <div className="record-bar">
          <fieldset className="bare-set" disabled={!x.may_edit}>
            {openField}
          </fieldset>
          <p className="hint record-counts">
            {counts}
            {x.traits.length > 0 && ` · ${ratingScale()}`}
          </p>
          <input type="search" className="results-find" aria-label="Find a student" placeholder="Find a student" value={q} onChange={(e) => setQ(e.target.value)} />
        </div>
        {problems.length > 0 && (
          <p className="record-problem" role="alert">
            {problems.length === 1 && problems[0]
              ? `${problems[0].name}: ${daysProblem(dr(problems[0].student_id).days, openNum)}`
              : `${problems.length} students have days present that can't be right`}
          </p>
        )}
        <div className="results-table" tabIndex={0} role="region" aria-label="Each student's record">
          <fieldset className="bare-set" disabled={!x.may_edit}>
          <table className="record-table">
            <thead>
              <tr>
                <th scope="col">Student</th>
                <th scope="col">Days present</th>
                <th scope="col">Class teacher's comment</th>
                {x.traits.map((t) => (
                  <th scope="col" key={t}>
                    {t}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {shown.map((s) => {
                const d = dr(s.student_id);
                const missed = missedWords(daysOf(d.days), openNum);
                const wrong = daysProblem(d.days, openNum);
                return (
                  <tr key={s.student_id} data-testid="record-row">
                    <th scope="row">
                      {s.name}
                      {missed && <span className="record-missed"> · {missed}</span>}
                    </th>
                    <td>
                      <input
                        className="record-days-in"
                        inputMode="numeric"
                        aria-label={`${s.name}: days present`}
                        aria-invalid={wrong ? true : undefined}
                        value={d.days}
                        onChange={(e) => set(s.student_id, { ...d, days: e.target.value })}
                      />
                    </td>
                    <td>
                      <VoiceTextarea
                        className="record-comment-in"
                        rows={2}
                        maxLength={MAX_COMMENT}
                        aria-label={`${s.name}: class teacher's comment`}
                        placeholder="Write a comment"
                        value={d.comment}
                        onChange={(e) => set(s.student_id, { ...d, comment: e.target.value })}
                      />
                    </td>
                    {x.traits.map((t) => (
                      <td key={t}>
                        <select
                          className="record-rate"
                          aria-label={`${s.name}: ${t}`}
                          value={d.ratings[t] ?? 0}
                          onChange={(e) => set(s.student_id, { ...d, ratings: { ...d.ratings, [t]: Number(e.target.value) } })}
                        >
                          <option value={0}>–</option>
                          {[1, 2, 3, 4, 5].map((n) => (
                            <option key={n} value={n}>
                              {n}
                            </option>
                          ))}
                        </select>
                      </td>
                    ))}
                  </tr>
                );
              })}
            </tbody>
          </table>
          </fieldset>
          {shown.length === 0 && <p className="hint">No student in {x.class} matches “{q}”.</p>}
        </div>
        {x.may_edit && <p className="hint">Nothing is saved until you press Save. A class sheet uploaded later changes only the cells filled in on it: a blank one leaves what is here.</p>}
      </section>
    </>
  );
}
