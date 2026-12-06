import { useState } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { del, get, post, put, upload } from "../api";
import { useAuth } from "../auth";
import { naira } from "../lib/invoices";
import {
  TO_SORT,
  VOICE_API,
  answerable,
  saidTwice,
  toSort,
  voiceAboutPath,
  voiceAboutWords,
  voiceClock,
  voiceDayWords,
  voiceLinkWords,
  voiceFillPath,
  voiceMadePath,
  voiceMonthOver,
  voiceMonthWords,
  voiceSortWords,
  voiceStateWords,
  voiceTitle,
  voiceUndoBody,
  voiceUndoWords,
  type VoiceCommand,
  type VoiceList,
  type VoiceSettings,
} from "../lib/voice";
import { EmptyState, ErrorBox, Field, Items, Item, Modal, PageHeader, Row, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import { useVoice } from "../voice";
import { toast } from "../toast";
import { useConfirm } from "./ConfirmSheet";
import { RecordingBar, useVoiceNote } from "./VoiceNote";

// Voice on the web (docs/spec/voice.md §7, §14, §19, §25): everything said
// to Taskiem, with its questions first and the notes it kept; one voice
// note; the notes about one thing; and Settings › Voice. The phone has the
// same pages (mobile/lib/voice/).

/** One voice note as a row: a note says what it is about. */
function VoiceRow({ c }: { c: VoiceCommand }) {
  const note = c.state === "note";
  // A question is its sentence, with what was said under it (§25.3).
  const asks = toSort(c) && !!c.question;
  const sub = note
    ? [voiceAboutWords(c), fmtTime(c.said_at), c.by.name]
    : asks
      ? [c.words && `“${c.words}”`, fmtTime(c.said_at), c.by.name]
      : [fmtTime(c.said_at), c.by.name, voiceStateWords(c), c.reason || (c.state === "nothing" ? "" : c.line)];
  return (
    <Item
      to={`/voice/${c.id}`}
      icon={note ? "note" : toSort(c) ? "inbox" : "mic"}
      title={asks ? c.question : c.words ? (note ? `“${c.words}”` : c.words) : "Voice note"}
      sub={sub.filter(Boolean).join(" · ")}
      testid="voice-row"
    />
  );
}

/** Voice: Questions, Notes (with a search), or Everything. */
export function VoiceCommands() {
  const [tab, setTab] = useState<"to_sort" | "notes" | "all">("to_sort");
  const [q, setQ] = useState("");
  const list = useLoad(
    () =>
      get<VoiceList>(
        `${VOICE_API}?limit=100${tab === "to_sort" ? "&tab=to_sort" : tab === "notes" ? `&tab=notes${q.trim() ? `&q=${encodeURIComponent(q.trim())}` : ""}` : ""}`,
      ),
    [tab, q],
  );
  const voice = useVoice();
  const rows = list.data?.commands ?? [];
  const sortWords = voiceSortWords(list.data?.to_sort_by);
  const held = rows.filter((c) => c.state === "held");
  const [sendAll, setSendAll] = useState(false);
  return (
    <>
      <PageHeader
        title="Voice"
        description="Everything you said to Taskiem: what I recorded, the notes I kept for you, and what I am waiting on you for. Recordings are kept for the business's keeping time; the words stay."
        actions={
          <Link className="button" to="/settings/voice">
            Voice settings
          </Link>
        }
      />
      <div className="segmented" role="group" aria-label="Which voice notes">
        <button type="button" aria-pressed={tab === "to_sort"} onClick={() => setTab("to_sort")}>
          {list.data && list.data.to_sort > 0 ? `Questions (${list.data.to_sort})` : "Questions"}
        </button>
        <button type="button" aria-pressed={tab === "notes"} onClick={() => setTab("notes")}>
          Notes
        </button>
        <button type="button" aria-pressed={tab === "all"} onClick={() => setTab("all")}>
          Everything
        </button>
      </div>
      {tab === "notes" && (
        <div className="toolbar">
          <input type="search" aria-label="Search your notes" placeholder="Search your notes" value={q} onChange={(e) => setQ(e.target.value)} data-testid="voice-notes-search" />
        </div>
      )}
      {tab === "to_sort" && sortWords && <p className="hint" data-testid="voice-sort-words">{sortWords}</p>}
      {tab === "to_sort" && held.length > 1 && (
        <div className="toolbar">
          <button type="button" className="primary" onClick={() => setSendAll(true)}>
            Send the messages ({held.length})
          </button>
        </div>
      )}
      {sendAll && (
        <SendAllModal
          held={held}
          onClose={() => setSendAll(false)}
          onSent={() => {
            setSendAll(false);
            list.reload();
            voice?.refresh();
          }}
        />
      )}
      <ErrorBox error={list.error} />
      {!list.data && !list.error && <Skeleton rows={4} />}
      {list.data && rows.length === 0 && (
        <EmptyState icon={tab === "to_sort" ? "inbox" : tab === "notes" ? "note" : "mic"}>
          {tab === "to_sort"
            ? "Nothing waiting for you."
            : tab === "notes"
              ? q.trim()
                ? "No note has that."
                : "No notes yet. Say “note…”, or anything you want me to remember."
              : voice?.on
              ? "Nothing said yet. Press Say it and say a sale."
              : "Nothing said yet. Turn voice on in Voice settings, then say a sale."}
        </EmptyState>
      )}
      {rows.length > 0 && (
        <Items label={tab === "notes" ? "Notes" : "Voice notes"}>
          {rows.map((c) => (
            <VoiceRow key={c.id} c={c} />
          ))}
        </Items>
      )}
    </>
  );
}

/** One voice command: its recording, what was heard, why it waits, what
 * Taskiem did, and the one thing to do next. */
export function VoiceCommandPage() {
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const voice = useVoice();
  const load = useLoad(() => get<VoiceList>(`${VOICE_API}?ids=${id}`).then((r) => r.commands[0] ?? null), [id]);
  const [now, setNow] = useState<VoiceCommand | null>(null);
  const [changing, setChanging] = useState(false);
  const [typing, setTyping] = useState(false);
  const act = useAction();
  // Answer by voice: its own recording, sent as the answer, never as a new
  // command (§25.3).
  const answerNote = useVoiceNote(
    (file) =>
      void act.run(async () => {
        const form = new FormData();
        form.append("file", file, file.name);
        const res = await upload<VoiceCommand>(`${VOICE_API}/${id}/answer`, form);
        setNow(res);
        voice?.refresh();
        toast(res.line || voiceStateWords(res));
      }, false),
    (e) => toast(String(e instanceof Error ? e.message : e)),
  );
  const { confirm, node } = useConfirm();
  const c = now ?? load.data ?? null;
  const doIt = (what: string, body?: unknown) =>
    void act.run(async () => {
      const res = await post<VoiceCommand>(`${VOICE_API}/${id}/${what}`, body ?? {});
      setNow(res);
      voice?.refresh();
      toast(res.line || voiceStateWords(res));
    }, false);
  const undo = async () => {
    if (!c || !(await confirm({ title: `${voiceUndoWords(c)}?`, body: voiceUndoBody(c), ok: "Undo", danger: true }))) return;
    doIt("undo");
  };
  const deleteRecording = async () => {
    if (!c || !(await confirm({ title: "Delete the recording?", body: "Its words stay, and what it recorded.", ok: "Delete", danger: true }))) return;
    void act.run(async () => {
      await del(`${VOICE_API}/${id}/recording`);
      setNow({ ...c, has_recording: false });
    }, "Recording deleted");
  };
  const deleteNote = async () => {
    if (!c || !(await confirm({ title: c.state === "note" ? "Delete the note?" : "Delete it?", body: "Its words and its recording go, for everyone.", ok: "Delete", danger: true }))) return;
    void act.run(async () => {
      await del(`${VOICE_API}/${id}`);
      navigate("/voice");
    }, "Deleted");
  };
  const crumbs = (
    <p className="crumbs">
      <Link to="/voice" aria-label="Back to Voice">
        Voice
      </Link>
    </p>
  );
  if (load.error || (load.data === null && !now))
    return (
      <>
        {crumbs}
        <PageHeader title="Voice note" />
        {load.error ? <ErrorBox error={load.error} /> : <EmptyState icon="mic">This voice note is not here: it may be someone else's, or deleted.</EmptyState>}
      </>
    );
  if (!c)
    return (
      <>
        {crumbs}
        <Skeleton rows={3} />
      </>
    );
  const twice = saidTwice(c);
  const asking = answerable(c);
  const made = voiceMadePath(c);
  const waits = TO_SORT.has(c.state);
  const why =
    c.state === "unsorted" ? "Play it, then tell me what you said, or just keep it as a note." : null;
  const note =
    asking
      ? c.state === "waiting"
        ? "Nothing is recorded until you answer. No rush: I keep it and its recording until then."
        : "I’ll finish it when you answer. No rush: I keep it and its recording until then."
      : c.state === "note"
        ? "Change the words and I read them again: a sale said is recorded."
        : c.state === "held"
        ? c.made_id
          ? "It is made; nothing is sent until you send it. Don't send keeps it, unsent."
          : "Nothing is made or sent until you send it. Don't send makes nothing."
        : c.state === "ready_to_pay"
          ? "Paying asks for your PIN."
          : twice
              ? "Both were recorded. If one is wrong, change it where it was recorded."
              : null;
  const busy = act.busy;
  return (
    <>
      {crumbs}
      <PageHeader
        title={voiceTitle(c)}
        description="What you said to Taskiem, and what I did with it. The recording is kept for the business's keeping time; its words stay."
      />
      <p className="hint" data-testid="voice-crumb">
        {[fmtTime(c.said_at), c.by.name, c.seconds > 0 && voiceClock(c.seconds)].filter(Boolean).join(" · ")}
      </p>
      <ErrorBox error={act.error} />
      <section className="card voice-command" data-testid="voice-command" data-state={c.state}>
        {c.has_recording ? (
          <audio className="chat-voice" controls preload="none" src={`${VOICE_API}/${c.id}/recording`} aria-label="What was said" />
        ) : (
          <p className="hint">The recording is no longer kept.</p>
        )}
        <h2 className="voice-heard-label">{asking ? "You said" : c.state === "note" ? "What you said" : "What I heard"}</h2>
        <p className="voice-heard">{c.words ? `“${c.words}”` : asking ? "Nothing I could hear" : "Nothing"}</p>
        {waits && c.question && (
          <h2 className="voice-question" data-testid="voice-question">
            {c.question}
          </h2>
        )}
        {asking && (c.choices ?? []).length > 0 && (
          <div className="voice-answers" role="group" aria-label="Answers" data-testid="voice-answers">
            {(c.choices ?? []).map((ch) => (
              <button key={ch.value} type="button" className="voice-answer" disabled={busy} onClick={() => doIt("answer", { value: ch.value })}>
                {ch.label}
              </button>
            ))}
          </div>
        )}
        {asking && (
          <div className="voice-answer-by">
            {answerNote.secs !== undefined ? (
              <RecordingBar voice={answerNote} />
            ) : (
              <>
                {answerNote.can && (
                  <button type="button" className="primary" disabled={busy} onClick={() => void answerNote.start()}>
                    Answer by voice
                  </button>
                )}
                <button type="button" className={answerNote.can ? "link" : "primary"} disabled={busy} onClick={() => setTyping(true)}>
                  Type it
                </button>
              </>
            )}
          </div>
        )}
        {asking && <h2 className="voice-heard-label">Or</h2>}
        {c.reason && waits && !c.question && (
          <div className="notice warn" data-testid="voice-reason">
            <strong>{c.reason}</strong>
            {why && <div className="hint">{why}</div>}
          </div>
        )}
        {c.state === "note" && (
          <>
            <h2 className="voice-heard-label">About</h2>
            {(c.links ?? []).length === 0 && !c.about_on && <p className="hint">Nothing in particular. Notes still turn up in a search.</p>}
            <ul className="voice-about" data-testid="voice-about">
              {(c.links ?? []).map((l) => (
                <li key={`${l.kind}:${l.id}`}>
                  <Link to={voiceAboutPath(l)}>{l.name}</Link> <span className="hint">{voiceLinkWords(l.kind)}</span>
                </li>
              ))}
              {c.about_on && (
                <li>
                  {voiceDayWords(c.about_on)} <span className="hint">The day it is about</span>
                </li>
              )}
            </ul>
          </>
        )}
        {c.line && c.state !== "note" && (
          <>
            <h2 className="voice-heard-label">{c.state === "held" ? (c.made_id ? "Made, waiting to be sent" : "Will be made when you send") : c.state === "waiting" ? "Will be recorded when you answer" : c.state === "ready_to_pay" ? "Ready, for you to pay" : "What I did"}</h2>
            <p data-testid="voice-line-done">{c.line}</p>
          </>
        )}
        {made && c.state !== "ready_to_pay" && (
          <p>
            <Link to={made}>See what it recorded</Link>
          </p>
        )}
        <div className="toolbar voice-acts">
          {asking && (
            <button type="button" className="link" disabled={busy} onClick={() => setChanging(true)}>
              Change what I heard
            </button>
          )}
          {asking && (
            <Link className="link" to={voiceFillPath(c)} data-testid="voice-fill">
              Do it myself
            </Link>
          )}
          {c.state === "held" && (
            <button type="button" className="primary" disabled={busy} onClick={() => doIt("send")}>
              Send
            </button>
          )}
          {c.state === "ready_to_pay" && made && (
            <button type="button" className="primary" disabled={busy} onClick={() => navigate(made)}>
              Pay
            </button>
          )}
          {!waits && twice && (
            <button type="button" className="primary" disabled={busy} onClick={() => doIt("seen")}>
              It was said twice: fine
            </button>
          )}
          {c.state === "ready_to_pay" && (
            <button type="button" className="link" disabled={busy} onClick={() => setChanging(true)}>
              Change the words
            </button>
          )}
          {c.state === "held" && (
            <button type="button" className="link" disabled={busy} onClick={() => setChanging(true)}>
              Change first
            </button>
          )}
          {c.state === "held" && (
            <button type="button" className="link danger" disabled={busy} onClick={() => doIt("dont-send")}>
              Don't send
            </button>
          )}
          {asking && (
            <button type="button" className="link" disabled={busy} onClick={() => doIt("filled")}>
              I did it myself
            </button>
          )}
          {["unsorted", "waiting", "answered"].includes(c.state) && (
            <button type="button" className="link" disabled={busy} onClick={() => doIt("keep")}>
              Just keep it
            </button>
          )}
          {c.state === "ready_to_pay" && (
            <button type="button" className="link" disabled={busy} onClick={() => doIt("nothing")}>
              Nothing to do
            </button>
          )}
          {c.state === "nothing" && (
            <button type="button" className="link" disabled={busy} onClick={() => doIt("keep")}>
              Keep it as a note
            </button>
          )}
          {(c.state === "note" || c.state === "nothing") && (
            <button type="button" className="link" disabled={busy} onClick={() => setChanging(true)}>
              Change the words
            </button>
          )}
          {c.can_undo && (
            <button type="button" className="link danger" disabled={busy} onClick={() => void undo()}>
              {voiceUndoWords(c)}
            </button>
          )}
        </div>
        {note && <p className="hint">{note}</p>}
      </section>
      {c.has_recording && (
        <Items label="The recording">
          <Row icon="trash" title="Delete the recording" sub={<span className="sub">Its words stay</span>}>
            <button type="button" className="small danger" disabled={busy} onClick={() => void deleteRecording()}>
              Delete<span className="sr-only"> the recording</span>
            </button>
          </Row>
        </Items>
      )}
      {(c.state === "note" || c.state === "nothing") && (
        <Items label="Delete">
          <Row icon="trash" title={c.state === "note" ? "Delete the note" : "Delete it"} sub={<span className="sub">Its words and recording go</span>}>
            <button type="button" className="small danger" disabled={busy} onClick={() => void deleteNote()}>
              Delete<span className="sr-only">{c.state === "note" ? " the note" : " it"}</span>
            </button>
          </Row>
        </Items>
      )}
      {typing && (
        <WordsModal
          words=""
          title="Type it"
          label={c.question || "Your answer"}
          action="Answer"
          onClose={() => setTyping(false)}
          onSave={(words) => {
            setTyping(false);
            doIt("answer", { words });
          }}
        />
      )}
      {changing && (
        <WordsModal
          words={c.words}
          onClose={() => setChanging(false)}
          onSave={(words) => {
            setChanging(false);
            doIt("text", { words });
          }}
        />
      )}
      {node}
    </>
  );
}

/** Send all checked (§7): a day's held messages sent at once, each
 * checked first; one that cannot go says why and the rest go. */
function SendAllModal({ held, onClose, onSent }: { held: VoiceCommand[]; onClose: () => void; onSent: () => void }) {
  const [checked, setChecked] = useState<Set<string>>(() => new Set(held.map((c) => c.id)));
  const act = useAction();
  const flip = (id: string) =>
    setChecked((was) => {
      const next = new Set(was);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  return (
    <Modal title="Send the messages" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            const res = await post<{ sent: number; results: { id: string; sent: boolean; error?: string }[] }>(`${VOICE_API}/send`, { ids: [...checked] });
            const failed = res.results.filter((r) => !r.sent);
            toast(failed.length ? `${res.sent} sent. ${failed.length} not sent: ${failed[0]?.error ?? "open it to see why"}` : res.sent === 1 ? "1 sent" : `${res.sent} sent`);
            onSent();
          }, false);
        }}
      >
        <p className="hint">Each is sent as you see it. Uncheck one to leave it for later.</p>
        <ErrorBox error={act.error} />
        <ul className="check-lines" aria-label="Messages to send">
          {held.map((c) => (
            <li key={c.id}>
              <input type="checkbox" id={`send-${c.id}`} checked={checked.has(c.id)} onChange={() => flip(c.id)} />
              <div>
                <label htmlFor={`send-${c.id}`}>{c.line || c.words}</label>
                <span className="sub">{fmtTime(c.said_at)}</span>
              </div>
            </li>
          ))}
        </ul>
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={act.busy || checked.size === 0}>
            {checked.size === 1 ? "Send 1" : `Send ${checked.size}`}
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** By voice, on a record a voice command made (§7): who said it, Play,
 * and its command. Nothing when the record was not said. */
export function VoiceOrigin({ made }: { made: string | undefined }) {
  const load = useLoad(() => (made ? get<VoiceList>(`${VOICE_API}?made=${made}&limit=1`) : Promise.resolve(null)), [made]);
  const c = load.data?.commands[0];
  if (!c) return null;
  return (
    <section className="card voice-origin" aria-label="Said by voice" data-testid="voice-origin">
      <p>
        <strong>By voice</strong>
        <span className="sub"> · {[c.by.name, fmtTime(c.said_at)].filter(Boolean).join(" · ")}</span>
      </p>
      {c.words && <p className="voice-heard">“{c.words}”</p>}
      {c.has_recording && <audio className="chat-voice" controls preload="none" src={`${VOICE_API}/${c.id}/recording`} aria-label="What was said" />}
      <p>
        <Link to={`/voice/${c.id}`}>What was said</Link>
      </p>
    </section>
  );
}

/** Change the words: typed as they should have been heard, read again. */
function WordsModal({ words, onClose, onSave, title = "Change the words", label = "What was said", action = "Read it" }: {
  words: string;
  onClose: () => void;
  onSave: (w: string) => void;
  title?: string;
  label?: string;
  action?: string;
}) {
  const [w, setW] = useState(words);
  return (
    <Modal title={title} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (w.trim()) onSave(w.trim());
        }}
      >
        <Field label={label} hint={action === "Read it" ? "Read again as you put them." : undefined}>
          <textarea rows={3} value={w} onChange={(e) => setW(e.target.value)} autoFocus />
        </Field>
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={!w.trim()}>
            {action}
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** Settings › Voice: on or off, recording at once, keeping, the big figure, the month. */
export function VoiceSettingsPage() {
  const { can } = useAuth();
  const manages = can("member.manage");
  const load = useLoad(() => get<VoiceSettings>("/v1/voice/settings"), []);
  const [saved, setSaved] = useState<VoiceSettings | null>(null);
  const [own, setOwn] = useState<string | null>(null);
  const act = useAction();
  const voice = useVoice();
  const s = saved ?? load.data;
  const save = (change: Partial<VoiceSettings>) => {
    if (!s) return;
    const next = { ...s, ...change };
    void act.run(async () => {
      await put("/v1/voice/settings", { on: next.on, at_once: next.at_once, keep_days: next.keep_days, big_figure_kobo: next.big_figure_kobo, remind_evening: next.remind_evening !== false });
      setSaved(next);
      voice?.refresh();
    }, "Saved");
  };
  return (
    <>
      <p className="crumbs">
        <Link to="/settings" aria-label="Back to Settings">
          Settings
        </Link>
      </p>
      <PageHeader
        title="Voice"
        description={`Talking to Taskiem: what is said is recorded, kept and read for everyone in the business.${manages ? "" : " Those who manage the business change these."}`}
        actions={
          <Link className="button" to="/voice">
            Voice commands
          </Link>
        }
      />
      <ErrorBox error={load.error ?? act.error} />
      {!s && !load.error && <Skeleton rows={4} />}
      {s && (
        <>
          <section aria-label="Voice">
            <h2>Voice</h2>
            <Items label="Voice">
              <Row icon="mic" title="Use your voice" sub={<span className="sub">The microphone in the side bar, for everyone in the business</span>} testid="voice-on">
                <label className="switch-line">
                  <input type="checkbox" checked={s.on} disabled={!manages || act.busy} onChange={(e) => save({ on: e.target.checked })} />
                  <span>Use your voice</span>
                </label>
              </Row>
              <Row icon="bolt" title="Record at once" sub={<span className="sub">Sales, stock, payments and orders without a tap. Paying always asks.</span>} testid="voice-at-once">
                <label className="switch-line">
                  <input type="checkbox" checked={s.at_once} disabled={!manages || !s.on || act.busy} onChange={(e) => save({ at_once: e.target.checked })} />
                  <span>Record at once</span>
                </label>
              </Row>
              <Row icon="bell" title="Remind me in the evening" sub={<span className="sub">Once, after closing, only when I have a question</span>} testid="voice-evening">
                <label className="switch-line">
                  <input type="checkbox" checked={s.remind_evening !== false} disabled={!manages || !s.on || act.busy} onChange={(e) => save({ remind_evening: e.target.checked })} />
                  <span>Remind me in the evening</span>
                </label>
              </Row>
            </Items>
          </section>
          <section aria-label="Recordings">
            <h2>Recordings</h2>
            <Items label="Recordings">
              <Row icon="clock" title="Keep recordings" sub={<span className="sub">The words stay with the record as long as the record.</span>}>
                <Field label="Keep recordings for">
                  <select value={s.keep_days} disabled={!manages || act.busy} onChange={(e) => save({ keep_days: Number(e.target.value) })}>
                    <option value={30}>30 days</option>
                    <option value={90}>90 days</option>
                    <option value={365}>A year</option>
                  </select>
                </Field>
              </Row>
              <Row
                icon="money"
                title="A big figure waits"
                side={<span className="item-figure">{s.big_figure_kobo == null ? "Learnt" : naira(s.big_figure_kobo)}</span>}
                sub={
                  <span className="sub">
                    An amount over it is not recorded at once: it waits for a tap. Learnt is ten times your usual sale, now {naira(s.big_figure_learnt_kobo)}.
                  </span>
                }
                testid="voice-big-figure"
              >
                {manages && s.big_figure_kobo != null && (
                  <button type="button" className="small" disabled={act.busy} onClick={() => save({ big_figure_kobo: null })}>
                    Use the learnt figure
                  </button>
                )}
                {manages && own === null && (
                  <button type="button" className="small" disabled={act.busy} onClick={() => setOwn(String(Math.round((s.big_figure_kobo ?? s.big_figure_learnt_kobo) / 100) || ""))}>
                    Set your own amount
                  </button>
                )}
              </Row>
            </Items>
            {own !== null && (
              <form
                className="card"
                onSubmit={(e) => {
                  e.preventDefault();
                  const n = Number(own.replace(/[,\s₦]/g, ""));
                  if (!(n > 0)) return;
                  save({ big_figure_kobo: Math.round(n * 100) });
                  setOwn(null);
                }}
              >
                <Field label="A big figure waits over (₦)">
                  <input inputMode="decimal" value={own} onChange={(e) => setOwn(e.target.value)} autoFocus />
                </Field>
                <div className="row-actions">
                  <button type="button" onClick={() => setOwn(null)}>
                    Cancel
                  </button>
                  <button type="submit" className="primary" disabled={!(Number(own.replace(/[,\s₦]/g, "")) > 0)}>
                    Save
                  </button>
                </div>
              </form>
            )}
          </section>
          <section aria-label="This month">
            <h2>This month</h2>
            <Items label="This month">
              <Row
                icon="mic"
                title="Minutes used"
                side={<span className="item-figure" data-testid="voice-minutes">{voiceMonthWords(s.month)}</span>}
                sub={
                  <span className="sub">
                    {s.month.commands === 1 ? "1 voice note" : `${s.month.commands} voice notes`} · {s.month.people === 1 ? "1 person" : `${s.month.people} people`}
                    {s.month.limit_minutes ? ` · your plan has ${s.month.limit_minutes} minutes a month` : ""}
                  </span>
                }
              />
            </Items>
            {voiceMonthOver(s.month) && (
              <div className="notice warn" data-testid="voice-month-over">
                This month's voice is used up. What is said is still kept: play it and fill it in from Voice commands.
              </div>
            )}
          </section>
        </>
      )}
    </>
  );
}

/** The notes about one thing (§25.2): a customer, a product, a supplier or
 * someone on the team, newest first. Opened from a note's About, and from
 * an invoice's customer. */
export function VoiceAbout() {
  const [params] = useSearchParams();
  const about = params.get("about") ?? "";
  const name = params.get("name") || "this";
  const list = useLoad(() => get<VoiceList>(`${VOICE_API}?limit=100&about=${encodeURIComponent(about)}`), [about]);
  const rows = list.data?.commands ?? [];
  return (
    <>
      <p className="crumbs">
        <Link to="/voice" aria-label="Back to Voice">
          Voice
        </Link>
      </p>
      <PageHeader title={`Notes about ${name}`} description={`Everything you said to Taskiem about ${name}, newest first.`} />
      <ErrorBox error={list.error} />
      {!list.data && !list.error && <Skeleton rows={3} />}
      {list.data && rows.length === 0 && <EmptyState icon="note">Nothing said about {name} yet.</EmptyState>}
      {rows.length > 0 && (
        <Items label={`Notes about ${name}`}>
          {rows.map((c) => (
            <VoiceRow key={c.id} c={c} />
          ))}
        </Items>
      )}
    </>
  );
}
