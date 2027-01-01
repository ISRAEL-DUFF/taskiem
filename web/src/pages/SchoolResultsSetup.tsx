// Schools > Results > Set-up (docs/spec/school-results.md 4, 11; step R1):
// how the school scores and grades, its subjects, and each class's subjects
// and teachers. Those with school.results.manage change it; the head and
// anyone who sees the school read it.
import { CardSetupSection } from "./SchoolResultsCards";
import { useEffect, useState } from "react";
import { ApiError, del, get, post, put } from "../api";
import { useAuth } from "../auth";
import { EmptyState, ErrorBox, Field, Modal, PageHeader, Row, Items, Skeleton, errorText, useAction, useLoad } from "../ui";
import { plainly } from "./SchoolAccountParts";
import { AreaOff, SchoolTabs } from "./Schools";
import { useConfirm } from "./ConfirmSheet";
import { showSchools, type SchoolClass } from "../lib/schools";
import {
  MAX_TEMPLATES,
  MISSED_EXAM,
  TIES,
  addAssessment,
  moveUp,
  assessmentsTotal,
  examWords,
  fromLastWords,
  thisTermWords,
  termChoiceWords,
  releaseWords,
  classSubjectsLine,
  rolesAddedLine,
  setupForm,
  setupProblem,
  setupRequest,
  type ClassSubjects,
  type HeldNow,
  type LastSession,
  type ResultsSetup,
  type SchoolSubject,
  type SchoolTeacher,
  type SetupForm,
  type SetupInUse,
} from "../lib/schoolresults";
import { VoiceTextarea } from "../voiceType";

export function SchoolResultsSetup() {
  const { me, can } = useAuth();
  const manage = can("school.results.manage");
  // Bumped when a class is saved: its row and the subjects' class counts read again.
  const [saved, setSaved] = useState(0);
  if (!me?.schools) return <AreaOff title="Results set-up" />;
  const full = showSchools(me.schools, can);
  if (!manage && !can("school.results.approve") && !can("school.read"))
    return (
      <>
        <PageHeader title="Results set-up" />
        {full && <SchoolTabs />}
        <p className="notice">You do not have access to this. An owner can give it to you, under Team.</p>
      </>
    );
  return (
    <>
      <PageHeader title="Results set-up" description="How the school scores and grades its students, its subjects, and who teaches each class. A term keeps the set-up it had when its first scores came in." />
      {full && <SchoolTabs />}
      <SetupCard manage={manage} />
      <div className="two-cols">
        <SubjectsCard manage={manage} saved={saved} />
        <ClassesCard manage={manage} saved={saved} onSaved={() => setSaved((n) => n + 1)} />
      </div>
      <CardSetupSection manage={manage} />
    </>
  );
}

// --- how the school scores ---

function SetupCard({ manage }: { manage: boolean }) {
  const setup = useLoad(() => get<{ setup: ResultsSetup; defaults: ResultsSetup; held: HeldNow; this_term: SetupInUse | null }>("/v1/schools/results/setup"), []);
  const [form, setForm] = useState<SetupForm>();
  const [tried, setTried] = useState(false);
  const [roles, setRoles] = useState("");
  const [withheld, setWithheld] = useState(false);
  const [releasing, setReleasing] = useState<HeldNow>();
  const [inUse, setInUse] = useState<SetupInUse | null>(null);
  const act = useAction();
  useEffect(() => {
    if (!setup.data) return;
    setForm(setupForm(setup.data.setup));
    setWithheld(setup.data.setup.withhold);
    setInUse(setup.data.this_term);
  }, [setup.data]);
  if (!form) {
    return (
      <section className="card" aria-labelledby="scoring-heading">
        <h2 id="scoring-heading">Scores and grades</h2>
        <ErrorBox error={setup.error} />
        {!setup.error && <Skeleton rows={4} label="Loading the set-up…" />}
      </section>
    );
  }
  const problem = setupProblem(form);
  const total = assessmentsTotal(form);
  const set = (f: Partial<SetupForm>) => setForm({ ...form, ...f });
  const setAssessment = (i: number, a: Partial<SetupForm["assessments"][number]>) => set({ assessments: form.assessments.map((x, j) => (j === i ? { ...x, ...a } : x)) });
  const setTemplate = (i: number, t: Partial<SetupForm["templates"][number]>) => set({ templates: form.templates.map((x, j) => (j === i ? { ...x, ...t } : x)) });
  const save = async () => {
    const r = await plainly(put<{ setup: ResultsSetup; roles_added: string[]; this_term: SetupInUse | null }>("/v1/schools/results/setup", setupRequest(form)));
    setForm(setupForm(r.setup));
    setWithheld(r.setup.withhold);
    setInUse(r.this_term);
    setRoles(rolesAddedLine(r.roles_added));
    setTried(false);
  };
  const setBand = (i: number, b: Partial<SetupForm["scale"][number]>) => set({ scale: form.scale.map((x, j) => (j === i ? { ...x, ...b } : x)) });
  return (
    <form
      noValidate
      aria-label="Scores and grades"
      onSubmit={(e) => {
        e.preventDefault();
        setTried(true);
        if (problem) return;
        // Turning the hold off sends every held result: asked first, with
        // the number as it is now.
        if (withheld && !form.withhold) {
          void act.run(async () => {
            const now = (await plainly(get<{ held: HeldNow }>("/v1/schools/results/setup"))).held;
            if (now.results > 0) setReleasing(now);
            else await save();
          }, false);
          return;
        }
        void act.run(save, "Set-up saved");
      }}
    >
      {inUse && <ThisTermCard x={inUse} manage={manage} onUsed={setInUse} />}
      <fieldset disabled={!manage || act.busy} className="bare-set desk-columns">
        <section className="card" aria-labelledby="scoring-heading">
          <h2 id="scoring-heading">Scores</h2>
          {!setup.data?.setup.saved && (
            <p className="hint" data-testid="results-defaults">
              These are the usual Nigerian school settings. Change what your school does differently, then save.
            </p>
          )}
          <ul className="results-lines" aria-label="Assessments">
            {form.assessments.map((a, i) => (
              <li key={i} data-testid="assessment">
                <input aria-label={`Assessment ${i + 1} name`} value={a.name} onChange={(e) => setAssessment(i, { name: e.target.value })} placeholder="CA1" />
                <input aria-label={`${a.name || `Assessment ${i + 1}`} most marks`} value={a.max} inputMode="numeric" onChange={(e) => setAssessment(i, { max: e.target.value })} className="num" />
                {i > 0 && (
                  <button type="button" className="small" onClick={() => set({ assessments: moveUp(form.assessments, i) })}>
                    Move up<span className="sr-only"> {a.name}</span>
                  </button>
                )}
                {form.assessments.length > 1 && (
                  <button type="button" className="small" onClick={() => set({ assessments: form.assessments.filter((_, j) => j !== i) })}>
                    Remove<span className="sr-only"> {a.name}</span>
                  </button>
                )}
              </li>
            ))}
          </ul>
          <p className={total === 100 ? "hint" : "hint warn"} data-testid="assessments-total">
            Adds up to {total}
            {total === 100 ? "" : ": it must be 100"}
          </p>
          <p className="hint" data-testid="exam-words">
            {examWords(form)}
          </p>
          {form.assessments.length < 6 && (
            <button type="button" onClick={() => set({ assessments: addAssessment(form.assessments) })}>
              Add an assessment
            </button>
          )}
        </section>

        <section className="card" aria-labelledby="grades-heading">
          <h2 id="grades-heading">Grades</h2>
          <p className="hint">From the highest down, with no gaps: each grade starts one mark above the next.</p>
          <ul className="results-lines" aria-label="Grades">
            {form.scale.map((b, i) => (
              <li key={i} data-testid="band">
                <input aria-label={`Grade ${i + 1}`} value={b.grade} onChange={(e) => setBand(i, { grade: e.target.value })} className="short" placeholder="A" />
                <input aria-label={`${b.grade || `Grade ${i + 1}`} from`} value={b.from} inputMode="numeric" onChange={(e) => setBand(i, { from: e.target.value })} className="num" />
                <span aria-hidden="true">to</span>
                <input aria-label={`${b.grade || `Grade ${i + 1}`} to`} value={b.to} inputMode="numeric" onChange={(e) => setBand(i, { to: e.target.value })} className="num" />
                <input aria-label={`${b.grade || `Grade ${i + 1}`} word`} value={b.word} onChange={(e) => setBand(i, { word: e.target.value })} placeholder="Excellent" />
                {form.scale.length > 1 && (
                  <button type="button" className="small" onClick={() => set({ scale: form.scale.filter((_, j) => j !== i) })}>
                    Remove<span className="sr-only"> grade {b.grade}</span>
                  </button>
                )}
              </li>
            ))}
          </ul>
          {form.scale.length < 12 && (
            <button type="button" className="results-more" onClick={() => set({ scale: [...form.scale, { from: "", to: "", grade: "", word: "" }] })}>
              Add a grade
            </button>
          )}
          <Field label="Pass mark" hint="A total below this is a fail.">
            <input value={form.pass_mark} inputMode="numeric" onChange={(e) => set({ pass_mark: e.target.value })} className="num" />
          </Field>
        </section>

        <section className="card" aria-labelledby="positions-heading">
          <h2 id="positions-heading">Positions and missed exams</h2>
          <label className="switch-line">
            <input type="checkbox" checked={form.show_positions} onChange={(e) => set({ show_positions: e.target.checked })} aria-label="Show positions in class" />
            <span>Show positions in class</span>
          </label>
          {form.show_positions && (
            <Field label="When two students tie">
              <select value={form.ties} onChange={(e) => set({ ties: e.target.value as SetupForm["ties"] })}>
                {TIES.map((t) => (
                  <option key={t.value} value={t.value}>
                    {t.label}
                  </option>
                ))}
              </select>
            </Field>
          )}
          <Field label="A missed exam">
            <select value={form.missed_exam} onChange={(e) => set({ missed_exam: e.target.value as SetupForm["missed_exam"] })}>
              {MISSED_EXAM.map((t) => (
                <option key={t.value} value={t.value}>
                  {t.label}
                </option>
              ))}
            </select>
          </Field>
          <label className="switch-line">
            <input type="checkbox" checked={form.withhold} onChange={(e) => set({ withhold: e.target.checked })} aria-label="Hold back results until fees are cleared" />
            <span>Hold back results until fees are cleared</span>
          </label>
          <p className="hint" data-testid="withhold-hint">
            {form.withhold
              ? "A family whose child isn't cleared for the term is told \u201cthe result is ready, please see the bursar to collect it\u201d and sees no score, grade or average, in the message or on their page. Cleared means paid, on a plan in good standing, or cleared by override; the result then goes to them by itself."
              : withheld && (setup.data?.held.results ?? 0) > 0
                ? "Every family is sent the result when the class is published, whatever is owed. Results held now go out when you save."
                : "Every family is sent the result when the class is published, whatever is owed."}
          </p>
        </section>

        <section className="card" aria-labelledby="templates-heading">
          <h2 id="templates-heading">Head's comment templates</h2>
          <p className="hint">A blank head's comment takes the template for the student's average when the class is approved. Every comment can still be changed before approving.</p>
          <ul className="results-lines" aria-label="Head's comment templates">
            {form.templates.map((t, i) => (
              <li key={i} data-testid="comment-template" className="results-template">
                <input aria-label={`Template ${i + 1} from`} value={t.from} inputMode="numeric" onChange={(e) => setTemplate(i, { from: e.target.value })} className="num" />
                <span aria-hidden="true">to</span>
                <input aria-label={`Template ${i + 1} to`} value={t.to} inputMode="numeric" onChange={(e) => setTemplate(i, { to: e.target.value })} className="num" />
                <input aria-label={`Template ${i + 1} comment`} value={t.text} onChange={(e) => setTemplate(i, { text: e.target.value })} placeholder="An excellent result. Keep it up." />
                <button type="button" className="small" onClick={() => set({ templates: form.templates.filter((_, j) => j !== i) })}>
                  Remove<span className="sr-only"> template {i + 1}</span>
                </button>
              </li>
            ))}
          </ul>
          {form.templates.length < MAX_TEMPLATES && (
            <button type="button" className="results-more" onClick={() => set({ templates: [...form.templates, { from: "", to: "", text: "" }] })}>
              Add a band
            </button>
          )}
        </section>

        <section className="card" aria-labelledby="ratings-heading">
          <h2 id="ratings-heading">Ratings</h2>
          <Field label="What teachers rate, 1 to 5" hint="One per line, such as Punctuality. Leave empty for none.">
            <VoiceTextarea rows={4} value={form.ratings} onChange={(e) => set({ ratings: e.target.value })} />
          </Field>
        </section>
      </fieldset>
      <div className="results-save">
      {tried && problem && (
        <div className="error" role="alert">
          {problem}
        </div>
      )}
      {roles && (
        <div className="notice" role="status" data-testid="roles-added">
          {roles}
        </div>
      )}
      {!(tried && problem) && <ErrorBox error={act.error} />}
      {manage && (
        <button type="submit" className="primary" disabled={act.busy}>
          Save set-up
        </button>
      )}
      </div>
      {releasing && (
        <Modal title="Stop holding results back?" onClose={() => setReleasing(undefined)}>
          <p className="notice warn" data-testid="release-tells">
            {releaseWords(releasing)}
          </p>
          <ErrorBox error={act.error} />
          <div className="row-actions">
            <button
              type="button"
              className="primary"
              disabled={act.busy}
              onClick={() =>
                void act.run(async () => {
                  await save();
                  setReleasing(undefined);
                }, "Set-up saved")
              }
            >
              Save and send them
            </button>
            <button type="button" onClick={() => setReleasing(undefined)}>
              Cancel
            </button>
          </div>
        </Modal>
      )}
    </form>
  );
}

/** What this term is scored with, once its first scores are in; and, while
 * no class of it is approved, using the set-up as it is now for it too. */
function ThisTermCard({ x, manage, onUsed }: { x: SetupInUse; manage: boolean; onUsed: (x: SetupInUse) => void }) {
  const act = useAction();
  const { confirm, node } = useConfirm();
  const use = async () => {
    if (!(await confirm({ title: `Use the new set-up for ${x.term} too?`, body: termChoiceWords(x), ok: "Use it this term" }))) return;
    await act.run(async () => onUsed((await plainly(post<{ this_term: SetupInUse }>("/v1/schools/results/setup/this-term"))).this_term), `${x.term} uses the new set-up`);
  };
  return (
    <section className="card" aria-labelledby="this-term-heading" data-testid="setup-this-term">
      <h2 id="this-term-heading">What {x.term} uses</h2>
      <p className="hint">{thisTermWords(x)}</p>
      {x.differs.length > 0 && (
        <dl className="sheet-plan">
          {x.differs.map((d) => (
            <div key={d.what} style={{ display: "contents" }}>
              <dt>{d.what}</dt>
              <dd>
                {d.term}
                <span className="sub">
                  {" "}
                  (from next term: {d.now})
                </span>
              </dd>
            </div>
          ))}
        </dl>
      )}
      {x.differs.length > 0 && x.why && <p className="hint">{x.why}</p>}
      <ErrorBox error={act.error} />
      {manage && x.may_use && (
        <button type="button" disabled={act.busy} onClick={() => void use()}>
          Use the new set-up this term
        </button>
      )}
      {node}
    </section>
  );
}

// --- subjects ---

function SubjectsCard({ manage, saved }: { manage: boolean; saved: number }) {
  const subjects = useLoad(() => get<{ subjects: SchoolSubject[] }>("/v1/schools/results/subjects"), [saved]);
  const [renaming, setRenaming] = useState<SchoolSubject>();
  const act = useAction();
  const list = subjects.data?.subjects;
  return (
    <section className="card" aria-labelledby="subjects-heading">
      <h2 id="subjects-heading">Subjects</h2>
      <ErrorBox error={subjects.error ?? act.error} />
      {list === undefined && !subjects.error && <Skeleton rows={3} label="Loading subjects…" />}
      {list && list.length === 0 && <EmptyState icon="schools">No subjects yet. Add the ones your school teaches, such as Mathematics.</EmptyState>}
      {list && list.length > 0 && (
        <Items label="Subjects">
          {list.map((x) => (
            <Row
              key={x.id}
              icon="schools"
              testid="subject"
              title={x.name}
              side={x.classes === 1 ? "1 class" : `${x.classes} classes`}
              sub={x.short_name ? <span className="sub">Short name: {x.short_name}</span> : undefined}
            >
              {manage && (
                <>
                  <button type="button" className="small" onClick={() => setRenaming(x)}>
                    Rename<span className="sr-only"> {x.name}</span>
                  </button>
                  {x.classes === 0 && (
                    <button
                      type="button"
                      className="small danger"
                      disabled={act.busy}
                      onClick={() => {
                        if (!confirm(`Remove ${x.name}?`)) return;
                        void act.run(async () => (await plainly(del(`/v1/schools/results/subjects/${x.id}`)), subjects.reload()), "Subject removed");
                      }}
                    >
                      Remove<span className="sr-only"> {x.name}</span>
                    </button>
                  )}
                </>
              )}
            </Row>
          ))}
        </Items>
      )}
      {manage && list && <SubjectForm onSaved={subjects.reload} />}
      {renaming && (
        <Modal title={`Rename ${renaming.name}`} onClose={() => setRenaming(undefined)}>
          <SubjectForm
            subject={renaming}
            onSaved={() => {
              setRenaming(undefined);
              subjects.reload();
            }}
          />
        </Modal>
      )}
    </section>
  );
}

function SubjectForm({ subject, onSaved }: { subject?: SchoolSubject; onSaved: () => void }) {
  const [name, setName] = useState(subject?.name ?? "");
  const [short, setShort] = useState(subject?.short_name ?? "");
  const [tried, setTried] = useState(false);
  const act = useAction();
  const problem =
    name.trim() === ""
      ? "Give the subject a name, such as Mathematics."
      : short.trim().length > 20
        ? `The short name is ${short.trim().length} letters: it can be up to 20.`
        : "";
  return (
    <form
      noValidate
      aria-label={subject ? "Rename the subject" : "Add a subject"}
      onSubmit={(e) => {
        e.preventDefault();
        setTried(true);
        if (problem) return;
        const body = { name: name.trim(), short_name: short.trim() };
        void act.run(async () => {
          await plainly(subject ? put(`/v1/schools/results/subjects/${subject.id}`, body) : post("/v1/schools/results/subjects", body));
          if (!subject) {
            setName("");
            setShort("");
          }
          setTried(false);
          onSaved();
        }, subject ? "Subject renamed" : "Subject added");
      }}
    >
      {!subject && <h3>Add a subject</h3>}
      <div className="row" style={{ flexWrap: "wrap" }}>
        <Field label="Name">
          <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Mathematics" />
        </Field>
        <Field label="Short name (optional)" hint="Such as Maths. Up to 20 letters. A sheet may use it in its headings.">
          <input value={short} onChange={(e) => setShort(e.target.value)} />
        </Field>
      </div>
      {tried && problem && (
        <div className="error" role="alert">
          {problem}
        </div>
      )}
      <ErrorBox error={act.error} />
      <button type="submit" className={subject ? "primary" : undefined} disabled={act.busy}>
        {subject ? "Save" : "Add subject"}
      </button>
    </form>
  );
}

// --- each class's subjects and teachers ---

function ClassesCard({ manage, saved, onSaved }: { manage: boolean; saved: number; onSaved: () => void }) {
  const classes = useLoad(() => get<{ classes: SchoolClass[] }>("/v1/schools/classes"), []);
  const subjects = useLoad(() => get<{ last_session: LastSession | null }>("/v1/schools/results/subjects"), [saved]);
  const [open, setOpen] = useState<SchoolClass>();
  const act = useAction();
  const { confirm, node } = useConfirm();
  const list = classes.data?.classes;
  const last = subjects.data?.last_session;
  const start = async (x: LastSession) => {
    if (!(await confirm({ title: `Start from ${x.from}?`, body: fromLastWords(x), ok: "Start from last session" }))) return;
    await act.run(async () => {
      await plainly(post("/v1/schools/results/subjects/from-last-session"));
      onSaved();
    }, "Subjects and teachers set");
  };
  return (
    <section className="card" aria-labelledby="class-subjects-heading">
      <h2 id="class-subjects-heading">Classes, subjects and teachers</h2>
      <ErrorBox error={classes.error} />
      {list === undefined && !classes.error && <Skeleton rows={3} label="Loading classes…" />}
      {list && list.length === 0 && <EmptyState icon="schools">No classes yet. Add them under Classes and terms.</EmptyState>}
      {manage && last && (
        <div className="record-strip" data-testid="from-last-session">
          <div>
            <p className="record-strip-title">Same as last session?</p>
            <p className="hint">
              {last.classes === 1 ? "1 class has" : `${last.classes} classes have`} no subjects yet for {last.session}.
            </p>
          </div>
          <button type="button" className="primary" disabled={act.busy} onClick={() => void start(last)}>
            Start from {last.from}
          </button>
        </div>
      )}
      <ErrorBox error={act.error} />
      {node}
      {list && list.length > 0 && (
        <Items label="Classes">
          {list.map((c) => (
            <ClassRow key={c.id} c={c} saved={saved} onOpen={() => setOpen(c)} />
          ))}
        </Items>
      )}
      {open && (
        <ClassSubjectsSheet
          c={open}
          manage={manage}
          onClose={() => setOpen(undefined)}
          onSaved={() => {
            setOpen(undefined);
            onSaved();
          }}
        />
      )}
    </section>
  );
}

function ClassRow({ c, saved, onOpen }: { c: SchoolClass; saved: number; onOpen: () => void }) {
  const x = useLoad(() => get<ClassSubjects>(`/v1/schools/results/classes/${c.id}/subjects`), [c.id, saved]);
  // 409: there is no session yet. Anything else (a lost connection) says itself.
  const wrong = x.error instanceof ApiError && x.error.status === 409 ? "Add a session first, under Classes and terms" : x.error ? errorText(x.error) : "…";
  return (
    <Row icon="schools" testid="class-subjects" title={c.label} sub={<span className="sub">{x.data ? classSubjectsLine(x.data) : wrong}</span>}>
      <button type="button" className="small" onClick={onOpen} disabled={!x.data}>
        Subjects and teachers<span className="sr-only"> of {c.label}</span>
      </button>
    </Row>
  );
}

function ClassSubjectsSheet({ c, manage, onClose, onSaved }: { c: SchoolClass; manage: boolean; onClose: () => void; onSaved: () => void }) {
  const current = useLoad(() => get<ClassSubjects>(`/v1/schools/results/classes/${c.id}/subjects`), [c.id]);
  const subjects = useLoad(() => get<{ subjects: SchoolSubject[] }>("/v1/schools/results/subjects"), []);
  const staff = useLoad(() => (manage ? get<{ staff: SchoolTeacher[] }>("/v1/schools/results/staff") : Promise.resolve({ staff: [] as SchoolTeacher[] })), [manage]);
  const [taken, setTaken] = useState<Record<string, string | null>>();
  const [classTeacher, setClassTeacher] = useState("");
  const act = useAction();
  useEffect(() => {
    if (!current.data) return;
    setTaken(Object.fromEntries(current.data.subjects.map((s) => [s.subject_id, s.teacher?.user_id ?? null])));
    setClassTeacher(current.data.class_teacher?.user_id ?? "");
  }, [current.data]);
  const all = subjects.data?.subjects;
  const data = current.data;
  const people = staff.data?.staff ?? [];
  // A teacher already named but not in the list (not loaded for readers).
  const named = (id: string | null, fallback?: SchoolTeacher | null) => people.find((p) => p.user_id === id)?.name ?? fallback?.name ?? "";
  return (
    <Modal title={`${c.label}: subjects and teachers`} onClose={onClose}>
      <ErrorBox error={current.error ?? subjects.error ?? staff.error} />
      {(!taken || !all) && !current.error && <Skeleton rows={4} label="Loading the class…" />}
      {taken && all && data && (
        <form
          noValidate
          aria-label={`Subjects and teachers of ${c.label}`}
          onSubmit={(e) => {
            e.preventDefault();
            const body = {
              class_teacher_user_id: classTeacher || null,
              subjects: all.filter((s) => s.id in taken).map((s) => ({ subject_id: s.id, teacher_user_id: taken[s.id] || null })),
            };
            void act.run(async () => {
              await plainly(put(`/v1/schools/results/classes/${c.id}/subjects?session=${data.session_id}`, body));
              onSaved();
            }, "Class saved");
          }}
        >
          <p className="hint">For the {data.session} session.</p>
          {all.length === 0 && <p className="hint">Add the school's subjects first, above.</p>}
          <fieldset disabled={!manage || act.busy} className="bare-set">
            <Field label="Class teacher" hint="Writes the class's comments, attendance and ratings.">
              <select value={classTeacher} onChange={(e) => setClassTeacher(e.target.value)}>
                <option value="">No one yet</option>
                {!people.some((p) => p.user_id === classTeacher) && classTeacher && <option value={classTeacher}>{named(classTeacher, data.class_teacher)}</option>}
                {people.map((p) => (
                  <option key={p.user_id} value={p.user_id}>
                    {p.name}
                  </option>
                ))}
              </select>
            </Field>
            <ul className="results-lines" aria-label="Subjects">
              {all.map((s) => {
                const on = s.id in taken;
                const teacher = taken[s.id] ?? "";
                const was = data.subjects.find((x) => x.subject_id === s.id)?.teacher;
                return (
                  <li key={s.id} data-testid="class-subject">
                    <label className="switch-line">
                      <input
                        type="checkbox"
                        checked={on}
                        aria-label={`${c.label} takes ${s.name}`}
                        onChange={(e) => {
                          setTaken(e.target.checked ? { ...taken, [s.id]: null } : Object.fromEntries(Object.entries(taken).filter(([id]) => id !== s.id)));
                        }}
                      />
                      <span>{s.name}</span>
                    </label>
                    {on && (
                      <select aria-label={`${s.name} teacher`} value={teacher} onChange={(e) => setTaken({ ...taken, [s.id]: e.target.value || null })}>
                        <option value="">No teacher yet</option>
                        {!people.some((p) => p.user_id === teacher) && teacher && <option value={teacher}>{named(teacher, was)}</option>}
                        {people.map((p) => (
                          <option key={p.user_id} value={p.user_id}>
                            {p.name}
                          </option>
                        ))}
                      </select>
                    )}
                  </li>
                );
              })}
            </ul>
          </fieldset>
          <ErrorBox error={act.error} />
          {manage && (
            <button type="submit" className="primary" disabled={act.busy}>
              Save {c.label}
            </button>
          )}
        </form>
      )}
    </Modal>
  );
}
