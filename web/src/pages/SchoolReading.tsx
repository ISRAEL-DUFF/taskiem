// Scores read aloud (docs/spec/voice.md §29, the V4 drawings 5 to 8): a
// subject's "Scores in" with Read the scores; the reading page, where the
// register fills as the teacher reads it down; the check, where what is in
// doubt is settled before Submit; and the line after it, with Undo. Each
// part of the recording is sent as it is cut (readingParts.ts), and kept
// in this browser until Taskiem has it.
import { useEffect, useRef, useState, type FormEvent } from "react";
import { Link, useLocation, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { del, get, post, put } from "../api";
import { Icon } from "../icons";
import { NoVoice, useVoice } from "../voice";
import { toast } from "../toast";
import { ErrorBox, Field, Items, Modal, PageHeader, Row, Skeleton, errorText, fmtTime, useAction, useLoad } from "../ui";
import { PartRecorder, canRecordParts } from "../lib/partRecorder";
import { onPartDropped, onReadingHeard, readingParts } from "../readingParts";
import {
  doubtsNote,
  firstToRead,
  forgetDraft,
  lastHeard,
  lastWords,
  mayRead,
  openReadingPath,
  readingPage,
  readingPartAudio,
  readingPath,
  rememberDraft,
  rememberedDraft,
  rowLine,
  rowScore,
  scored,
  scoresIn,
  scoresInLine,
  subjectPage,
  submitWords,
  submittable,
  submittedLine,
  typedScore,
  voiceUploadLine,
  type Reading,
  type ReadingDoubt,
  type ReadingRow,
} from "../lib/readings";
import { uploadChanges, uploadTitle, type ClassResult, type SheetUpload } from "../lib/schoolresults";
import { useConfirm } from "./ConfirmSheet";

const clock = (secs: number) => {
  const s = Math.max(0, Math.floor(secs));
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
};

// --- on the subject's page ---

/** "Scores in": each assessment of the subject, how many are in and from where. */
export function ScoresInCard({ c, sid }: { c: ClassResult; sid: string }) {
  const xs = scoresIn(c, sid);
  return (
    <section className="card" aria-labelledby="scores-in" data-testid="scores-in">
      <h2 id="scores-in">Scores in</h2>
      <Items label="Scores in">
        {xs.map((x) => (
          <Row
            key={x.assessment}
            icon={x.n > 0 && x.n >= x.of ? "check" : x.from === "voice" ? "mic" : "file"}
            tone={x.n > 0 && x.n >= x.of ? "ok" : undefined}
            title={x.assessment}
            side={<span className="item-figure reading-max">out of {x.max}</span>}
            sub={<span className="sub">{scoresInLine(x, fmtTime)}</span>}
            testid="scores-in-row"
            attrs={{ "data-assessment": x.assessment }}
          />
        ))}
      </Items>
    </section>
  );
}

/** "Read CA2 aloud": how to read, and Read the scores, beside Upload a sheet. */
export function ReadAloudCard({ c, sid, onUpload, onDownload }: { c: ClassResult; sid: string; onUpload: () => void; onDownload: () => void }) {
  const navigate = useNavigate();
  const sub = c.subjects.find((s) => s.subject_id === sid);
  const xs = scoresIn(c, sid);
  const [which, setWhich] = useState(() => firstToRead(xs));
  const act = useAction();
  // The viewer's own open draft: the server's word, else what this browser kept.
  const own = xs.find((x) => x.draft);
  const kept = rememberedDraft(c.term.id, c.class_id, sid);
  const draft = own?.draft ? { id: own.draft, assessment: own.assessment } : sub?.assessments ? null : kept;
  // Voice on and heard here (the microphone shows), and a browser that records.
  const voiceOn = !!useVoice()?.on && canRecordParts();
  if (!mayRead(c, sub)) return null;
  const start = () =>
    void act.run(async () => {
      const r = await post<Reading>(openReadingPath(c.term.id, c.class_id), { subject_id: sid, assessment: which });
      rememberDraft(r);
      // A draft already read in part opens on its check; a new one listens.
      navigate(r.parts.length > 0 ? readingPage(r.id) : `${readingPage(r.id)}?read=1`);
    }, false);
  return (
    <section className="card reading-start" aria-labelledby="read-aloud" data-testid="read-aloud">
      <h2 id="read-aloud">Read {which} aloud</h2>
      {xs.length > 1 && (
        <Field label="Which assessment">
          <select value={which} onChange={(e) => setWhich(e.target.value)} data-testid="read-which">
            {xs.map((x) => (
              <option key={x.assessment} value={x.assessment}>
                {x.assessment} · {scoresInLine(x, fmtTime)}
              </option>
            ))}
          </select>
        </Field>
      )}
      <p className="hint">
        Down the register: a name, then a score. “Absent” for one who missed it
        {which === xs[xs.length - 1]?.assessment ? "." : `: a missed ${which} counts as 0.`}
      </p>
      {draft && (
        <p className="notice" role="status" data-testid="reading-draft">
          Your reading of {draft.assessment} is a draft. <Link to={readingPage(draft.id)}>Open it</Link>
        </p>
      )}
      <ErrorBox error={act.error} />
      {voiceOn ? (
        <button type="button" className="primary reading-go" disabled={act.busy} onClick={start}>
          Read the scores
        </button>
      ) : (
        <p className="hint" data-testid="read-off">
          {canRecordParts() ? "Reading scores aloud needs voice on for the school, in Settings › Voice." : "This browser cannot record. Upload a sheet instead."}
        </p>
      )}
      <div className="reading-links">
        <button type="button" className="link" onClick={onUpload}>
          Upload a sheet
        </button>
        <button type="button" className="link" onClick={onDownload}>
          Download template
        </button>
      </div>
    </section>
  );
}

/** After Submit, on the subject's page: "CA2 in: 4 scores, read aloud · Undo". */
export function SubmittedLine({ onChanged }: { onChanged: () => void }) {
  const loc = useLocation();
  const navigate = useNavigate();
  const sent = (loc.state as { submitted?: Reading } | null)?.submitted;
  const act = useAction();
  const { confirm, node } = useConfirm();
  if (!sent) return null;
  const clear = () => navigate(`${loc.pathname}${loc.search}`, { replace: true, state: null });
  return (
    <div className="notice ok reading-in" role="status" data-testid="reading-in">
      <span>{sent.state === "undone" ? `${sent.assessment}: read aloud, undone` : submittedLine(sent)}</span>
      {sent.state === "submitted" && (
        <button
          type="button"
          className="link"
          disabled={act.busy}
          onClick={() =>
            void (async () => {
              const yes = await confirm({
                title: `Undo ${sent.assessment} read aloud?`,
                body: `${sent.assessment}'s scores go back to what they were before you submitted. The reading stays under Uploads.`,
                ok: "Undo",
                danger: true,
              });
              if (!yes) return;
              await act.run(async () => {
                const r = await post<Reading>(`${readingPath(sent.id)}/undo`, {});
                navigate(`${loc.pathname}${loc.search}`, { replace: true, state: { submitted: r } });
                onChanged();
              }, "Undone");
            })()
          }
        >
          Undo
        </button>
      )}
      <button type="button" className="toast-close" aria-label="Close" onClick={clear}>
        ×
      </button>
      <ErrorBox error={act.error} />
      {node}
    </div>
  );
}

/** Plays a reading's parts in order, one after another. */
export function usePlayParts() {
  const [playing, setPlaying] = useState<string | null>(null);
  const audio = useRef<HTMLAudioElement | null>(null);
  const stop = () => {
    audio.current?.pause();
    audio.current = null;
    setPlaying(null);
  };
  useEffect(() => () => audio.current?.pause(), []);
  const play = async (id: string, seqs?: number[]) => {
    if (playing === id) return stop();
    stop();
    setPlaying(id);
    try {
      const list = seqs ?? (await get<Reading>(readingPath(id))).parts.map((p) => p.seq);
      const order = [...list].sort((a, b) => a - b);
      if (order.length === 0) throw new Error("Nothing was recorded yet.");
      const a = new Audio();
      audio.current = a;
      let i = 0;
      const next = () => {
        if (audio.current !== a) return;
        const seq = order[i++];
        if (seq === undefined) return stop();
        a.src = readingPartAudio(id, seq);
        void a.play().catch(() => {
          toast("The recording could not be played.", "error");
          stop();
        });
      };
      a.onended = next;
      a.onerror = () => {
        toast("The recording is no longer kept.", "error");
        stop();
      };
      next();
    } catch (e) {
      toast(errorText(e), "error");
      stop();
    }
  };
  return { playing, play, stop };
}

/** One upload of a class's: a sheet, a change, a correction, or a reading
 * with Play (for those allowed to hear it) and Undo (while it may be). */
export function UploadRow({ u, player, onChanged }: { u: SheetUpload; player: ReturnType<typeof usePlayParts>; onChanged?: () => void }) {
  if (u.kind === "voice") return <VoiceUploadRow u={u} player={player} onChanged={onChanged} />;
  return (
    <Row
      icon="arrow-up"
      testid="results-upload"
      title={uploadTitle(u)}
      sub={
        <span className="sub">
          {(u.kind === "edit" ? [u.by, fmtTime(u.at)] : u.kind === "correction" ? [`approved by ${u.by}`, fmtTime(u.at), u.note ? `“${u.note}”` : ""] : [u.by, fmtTime(u.at), u.file_name, uploadChanges(u.changes)])
            .filter(Boolean)
            .join(" · ")}
        </span>
      }
    />
  );
}

/** A reading under Uploads: Play while this viewer may hear it, Undo
 * while the reading may still be undone (voice V4). */
function VoiceUploadRow({ u, player, onChanged }: { u: SheetUpload; player: ReturnType<typeof usePlayParts>; onChanged?: () => void }) {
  const act = useAction();
  const { confirm, node } = useConfirm();
  const rid = u.reading_id ?? "";
  const undo = async () => {
    const yes = await confirm({
      title: `Undo ${uploadTitle(u)}?`,
      body: "The scores go back to what they were before it was submitted. The reading stays under Uploads.",
      ok: "Undo",
      danger: true,
    });
    if (!yes) return;
    await act.run(async () => {
      await post<Reading>(`${readingPath(rid)}/undo`, {});
      onChanged?.();
    }, "Undone");
  };
  return (
    <Row icon="mic" testid="results-upload" title={uploadTitle(u)} sub={<span className="sub">{voiceUploadLine(u, fmtTime)}</span>} attrs={{ "data-kind": "voice" }}>
      {rid && u.playable && (
        <button type="button" className="small" onClick={() => void player.play(rid)}>
          {player.playing === rid ? "Stop" : "Play"}
          <span className="sr-only"> {uploadTitle(u)}</span>
        </button>
      )}
      {rid && u.can_undo && (
        <button type="button" className="small" disabled={act.busy} onClick={() => void undo()} data-testid="upload-undo">
          Undo<span className="sr-only"> {uploadTitle(u)}</span>
        </button>
      )}
      {node}
    </Row>
  );
}

/** A subject's own uploads, under Scores in. */
export function SubjectUploads({ c, sid, onChanged }: { c: ClassResult; sid: string; onChanged?: () => void }) {
  const player = usePlayParts();
  const name = c.subjects.find((s) => s.subject_id === sid)?.name ?? "";
  const mine = c.uploads.filter((u) => u.subject === name || u.subjects.includes(name));
  if (mine.length === 0) return null;
  return (
    <section className="card" aria-labelledby="subject-uploads">
      <h2 id="subject-uploads">Uploads</h2>
      <Items label="Uploads">
        {mine.map((u) => (
          <UploadRow key={u.id} u={u} player={player} onChanged={onChanged} />
        ))}
      </Items>
    </section>
  );
}

// --- the reading page ---

type Mode = "reading" | "paused" | "check";

/** /schools/results/readings/:id: the register filling as it is read, then the check. */
export function SchoolReadingPage() {
  const { id = "" } = useParams();
  const [params, setParams] = useSearchParams();
  const navigate = useNavigate();
  const load = useLoad(() => get<Reading>(readingPath(id)), [id]);
  const [r, setR] = useState<Reading>();
  const latest = useRef<Reading | undefined>(undefined);
  const [last, setLast] = useState<string | null>(null);
  const [mode, setMode] = useState<Mode>("check");
  const [levels, setLevels] = useState<number[]>([]);
  const [, setTick] = useState(0);
  const rec = useRef<PartRecorder | null>(null);
  const seq = useRef(0);
  const act = useAction();
  const { confirm, node } = useConfirm();
  const player = usePlayParts();
  const queue = readingParts();

  const take = (x: Reading) => {
    setLast(lastHeard(latest.current?.rows, x));
    latest.current = x;
    setR(x);
    rememberDraft(x);
  };
  useEffect(() => {
    if (load.data) {
      latest.current = load.data;
      setR(load.data);
      rememberDraft(load.data);
    }
  }, [load.data]);
  useEffect(() => onReadingHeard(id, take), [id]);
  useEffect(
    () =>
      onPartDropped((job, why) => {
        if (job.reading_id === id) toast(`A part was not kept: ${why}`, "error");
      }),
    [id],
  );
  useEffect(() => queue.subscribe(() => setTick((n) => n + 1)), [queue]);

  const listen = async () => {
    const x = latest.current;
    if (!x || x.state !== "draft" || rec.current) return;
    const p = new PartRecorder({
      onPart: (file, secs) => {
        const at = latest.current;
        if (!at) return;
        const n = Math.max(seq.current, queue.nextSeq(at.id, at.parts.map((q) => q.seq)) - 1) + 1;
        seq.current = n;
        queue.add(at.id, n, file, secs, file.name);
      },
      onError: (e) => {
        toast(errorText(e), "error");
        rec.current = null;
        setMode("check");
      },
      onLevel: (l) => setLevels((ls) => [...ls.slice(-31), l]),
    });
    rec.current = p;
    setMode("reading");
    await p.start();
  };
  const stopListening = (to: Mode) => {
    rec.current?.stop();
    rec.current = null;
    setMode(to);
  };
  // Opened to read (Read the scores): it listens at once, once.
  const started = useRef(false);
  useEffect(() => {
    if (started.current || !r || params.get("read") !== "1") return;
    started.current = true;
    setParams({}, { replace: true });
    if (r.state === "draft") void listen();
  });
  // Leaving the page: what was said so far is sent.
  useEffect(
    () => () => {
      rec.current?.stop();
      rec.current = null;
    },
    [],
  );
  // The clock moves while it listens.
  useEffect(() => {
    if (mode !== "reading") return;
    const t = setInterval(() => setTick((n) => n + 1), 1000);
    return () => clearInterval(t);
  }, [mode]);

  if (!r) {
    return (
      <>
        <p className="crumbs">
          <Link to="/schools/results">Results</Link>
        </p>
        <PageHeader title="Read aloud" />
        <ErrorBox error={load.error} />
        {!load.error && <Skeleton rows={5} label="Loading the reading…" />}
      </>
    );
  }
  const back = subjectPage(r.term_id, r.class_id, r.subject_id);
  const waiting = queue.waitingFor(r.id).length;
  const title = `${r.assessment} · ${r.subject}`;
  const crumbs = (
    <p className="crumbs">
      <Link to={back}>
        {r.class} · {r.subject}
      </Link>
    </p>
  );

  if (r.state !== "draft") {
    return (
      <>
        {crumbs}
        <PageHeader title={title} />
        <p className="notice" role="status" data-testid="reading-done">
          {r.state === "submitted" ? `${submittedLine(r)}${r.submitted_at ? `, ${fmtTime(r.submitted_at)}` : ""}.` : "This reading was undone: the scores went back as they were."}{" "}
          <Link to={back}>Back to {r.subject}</Link>
        </p>
      </>
    );
  }

  if (mode !== "check") {
    const secs = r.seconds + (rec.current?.secs ?? 0) + queue.waitingFor(r.id).reduce((t, j) => t + j.seconds, 0);
    const heardN = scored(r.rows);
    const words = lastWords(r);
    return (
      <>
        <NoVoice />
        {crumbs}
        <PageHeader title={title} />
        <p className="hint reading-sub" data-testid="reading-sub">{`${r.class} · out of ${r.max} · ${mode === "reading" ? "listening" : "paused"}`}</p>
        <section className="card" aria-labelledby="reading-register" data-testid="reading-register">
          <div className="results-head">
            <h2 id="reading-register">The register</h2>
            <span className="reading-count" data-testid="reading-count">
              {heardN} of {r.rows.length}
            </span>
          </div>
          <Items label="The register">
            {r.rows.map((x) => (
              <RegisterRow key={x.student_id} x={x} r={r} last={x.student_id === last} />
            ))}
          </Items>
          <p className="hint reading-saved">Saved as you speak: nothing is lost if you stop.</p>
        </section>
        <section className="reading-foot" aria-label="Listening" data-testid="reading-foot">
          <div className="reading-sound">
            <span className="reading-bars" aria-hidden="true">
              {Array.from({ length: 32 }, (_, i) => {
                const l = levels[levels.length - 32 + i] ?? 0;
                return <span key={i} style={{ height: `${Math.round(4 + Math.min(1, l * 8) * 20)}px` }} />;
              })}
            </span>
            <span className="reading-time">{clock(secs)}</span>
          </div>
          <p className="reading-words" data-testid="reading-words">
            {words ? `“${words}”` : mode === "reading" ? <span role="status">Listening</span> : "Paused"}
          </p>
          {waiting > 0 && <p className="hint">{waiting === 1 ? "Sending what you said…" : `Sending ${waiting} parts…`}</p>}
          <div className="reading-acts">
            {mode === "reading" ? (
              <button type="button" className="link" onClick={() => stopListening("paused")}>
                Pause
              </button>
            ) : (
              <button type="button" className="link" onClick={() => void listen()}>
                Read on
              </button>
            )}
            <button type="button" className="primary" onClick={() => stopListening("check")}>
              <Icon name="check" /> Done
            </button>
          </div>
        </section>
      </>
    );
  }

  // The check: what is in doubt, the register, and Submit.
  const go = submittable(r, waiting);
  const call = (fn: () => Promise<Reading>) =>
    void act.run(async () => {
      take(await fn());
    }, false);
  const discard = async () => {
    const yes = await confirm({
      title: `Discard this reading of ${r.assessment}?`,
      body: "What you read is deleted, its recording too. No score changes.",
      ok: "Discard",
      danger: true,
    });
    if (!yes) return;
    await act.run(async () => {
      await del(readingPath(r.id));
      queue.forget(r.id);
      forgetDraft(r.term_id, r.class_id, r.subject_id);
      navigate(back);
    }, "Reading discarded");
  };
  return (
    <>
      {crumbs}
      <PageHeader
        title={title}
        actions={
          <button type="button" className="danger" disabled={act.busy} onClick={() => void discard()}>
            Discard
          </button>
        }
      />
      <p className="hint reading-sub" data-testid="reading-sub">{`${r.class} · out of ${r.max} · draft, saved ${fmtTime(r.saved_at)}`}</p>
      <ErrorBox error={act.error} />
      {r.doubts.length > 0 && (
        <section className="card" aria-labelledby="reading-doubts" data-testid="reading-doubts">
          <div className="results-head">
            <h2 id="reading-doubts">Look at these</h2>
            <span className="reading-count">{r.doubts.length}</span>
          </div>
          <Items label="Look at these">
            {r.doubts.map((d) => (
              <DoubtRow key={d.id} d={d} r={r} busy={act.busy} onAnswer={(v) => call(() => post<Reading>(`${readingPath(r.id)}/doubts/${d.id}`, { value: v }))} onRow={(sid, body) => call(() => put<Reading>(`${readingPath(r.id)}/rows/${sid}`, body))} />
            ))}
          </Items>
        </section>
      )}
      <section className="card" aria-labelledby="reading-register" data-testid="reading-register">
        <div className="results-head">
          <h2 id="reading-register">The register</h2>
          <span className="reading-count" data-testid="reading-count">
            {r.scores}
          </span>
        </div>
        <Items label="The register">
          {r.rows.map((x) => (
            <RegisterRow key={x.student_id} x={x} r={r} onSave={(body) => call(() => put<Reading>(`${readingPath(r.id)}/rows/${x.student_id}`, body))} busy={act.busy} />
          ))}
        </Items>
      </section>
      <div className="reading-submit">
        <button
          type="button"
          className="primary"
          disabled={!go || act.busy}
          data-testid="reading-submit"
          onClick={() =>
            void act.run(async () => {
              const done = await post<Reading>(`${readingPath(r.id)}/submit`, {});
              forgetDraft(r.term_id, r.class_id, r.subject_id);
              navigate(back, { state: { submitted: done } });
            }, false)
          }
        >
          {submitWords(r.scores)}
        </button>
        <div className="reading-links">
          <button type="button" className="link" disabled={act.busy} onClick={() => void listen()}>
            Read on
          </button>
          {r.parts.length > 0 && (
            <button type="button" className="link" onClick={() => void player.play(r.id, r.parts.map((p) => p.seq))}>
              {player.playing === r.id ? "Stop playing" : "Play it"}
            </button>
          )}
        </div>
        <p className="hint" data-testid="reading-note">
          {waiting > 0
            ? `${waiting === 1 ? "1 part is" : `${waiting} parts are`} still being sent: Submit waits for ${waiting === 1 ? "it" : "them"}.`
            : r.doubts.length > 0
              ? doubtsNote(r.doubts.length)
              : r.scores === 0
                ? "Nothing read yet: Read on, or type a score."
                : "Only Submit puts them in, as an uploaded sheet; until then it is your draft."}
        </p>
      </div>
      {node}
    </>
  );
}

/** One student of the register: their score and what was heard; on the check, Change. */
function RegisterRow({ x, r, last, onSave, busy }: { x: ReadingRow; r: Reading; last?: boolean; onSave?: (body: Record<string, unknown>) => void; busy?: boolean }) {
  const [open, setOpen] = useState(false);
  const line = rowLine(x, r.next_student_id);
  return (
    <Row
      letter={x.name}
      title={x.name}
      className={last ? "reading-last" : x.student_id === r.next_student_id ? "reading-next" : undefined}
      side={<span className={x.doubt ? "item-figure reading-doubt" : "item-figure"}>{rowScore(x)}</span>}
      sub={line ? <span className="sub">{line}</span> : undefined}
      testid="reading-row"
      attrs={{ "data-student": x.student_id, ...(last ? { "data-last": "true" } : {}) }}
    >
      {onSave && (
        <>
          <button type="button" className="small" disabled={busy} onClick={() => setOpen(true)}>
            Change<span className="sr-only"> {x.name}’s score</span>
          </button>
          {open && (
            <ScoreModal
              name={x.name}
              max={r.max}
              start={x.value}
              onClose={() => setOpen(false)}
              onSave={(body) => {
                setOpen(false);
                onSave(body);
              }}
            />
          )}
        </>
      )}
    </Row>
  );
}

/** Type a student's score, or mark them absent, or clear it. */
function ScoreModal({ name, max, start, onClose, onSave }: { name: string; max: number; start: number | null; onClose: () => void; onSave: (body: Record<string, unknown>) => void }) {
  const [text, setText] = useState(start == null ? "" : String(start));
  const [error, setError] = useState("");
  const submit = (e: FormEvent) => {
    e.preventDefault();
    const t = typedScore(text, max);
    if ("error" in t) return setError(t.error);
    onSave({ value: t.value });
  };
  return (
    <Modal title={name} onClose={onClose}>
      <form noValidate aria-label={`${name}’s score`} onSubmit={submit}>
        <Field label={`Score, out of ${max}`}>
          <input inputMode="decimal" autoFocus value={text} aria-invalid={error ? true : undefined} onChange={(e) => setText(e.target.value)} />
        </Field>
        {error && (
          <p className="field-error" role="alert">
            {error}
          </p>
        )}
        <div className="row-actions">
          <button type="submit" className="primary">
            Save
          </button>
          <button type="button" onClick={() => onSave({ absent: true })}>
            Absent
          </button>
          <button type="button" className="link" onClick={() => onSave({ clear: true })}>
            Clear it
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** One thing in doubt: its question, the likely answers as taps, and Type it for a score. */
function DoubtRow({ d, r, busy, onAnswer, onRow }: { d: ReadingDoubt; r: Reading; busy: boolean; onAnswer: (v: string) => void; onRow: (student: string, body: Record<string, unknown>) => void }) {
  const [typing, setTyping] = useState(false);
  const name = r.rows.find((x) => x.student_id === d.student_id)?.name ?? "";
  return (
    <Row icon={d.kind === "over_max" ? "warn" : "info"} tone="warn" title={d.title} sub={<span className="sub">{d.sub}</span>} testid="reading-doubt" attrs={{ "data-kind": d.kind }}>
      <div className="voice-answers reading-choices" role="group" aria-label={d.title}>
        {d.choices.map((ch) => (
          <button key={ch.value} type="button" className="voice-answer" disabled={busy} onClick={() => onAnswer(ch.value)}>
            {ch.label}
          </button>
        ))}
        {d.kind === "over_max" && d.student_id && (
          <button type="button" className="voice-answer" disabled={busy} onClick={() => setTyping(true)}>
            Type it
          </button>
        )}
      </div>
      {typing && d.student_id && (
        <ScoreModal
          name={name || d.title}
          max={r.max}
          start={null}
          onClose={() => setTyping(false)}
          onSave={(body) => {
            setTyping(false);
            onRow(d.student_id ?? "", body);
          }}
        />
      )}
    </Row>
  );
}
