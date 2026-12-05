import { useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { del, get, post, put } from "../api";
import { useAuth } from "../auth";
import { naira } from "../lib/invoices";
import {
  TO_SORT,
  VOICE_API,
  saidTwice,
  toSort,
  voiceClock,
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

// Voice commands on the web (docs/spec/voice.md §7, §14, §19): the list of
// what was said with what waits to be sorted first, one command to sort,
// and Settings › Voice. The phone has the same pages (mobile/lib/voice/).

/** Voice commands: To sort, or All. */
export function VoiceCommands() {
  const [tab, setTab] = useState<"to_sort" | "all">("to_sort");
  const list = useLoad(() => get<VoiceList>(`${VOICE_API}?limit=100${tab === "to_sort" ? "&tab=to_sort" : ""}`), [tab]);
  const voice = useVoice();
  const rows = list.data?.commands ?? [];
  const sortWords = voiceSortWords(list.data?.to_sort_by);
  const held = rows.filter((c) => c.state === "held");
  const [sendAll, setSendAll] = useState(false);
  return (
    <>
      <PageHeader
        title="Voice commands"
        description="Everything said to Taskiem: what it recorded, and what waits for you. Recordings are kept for the business's keeping time; the words stay."
        actions={
          <Link className="button" to="/settings/voice">
            Voice settings
          </Link>
        }
      />
      <div className="segmented" role="group" aria-label="Which voice commands">
        <button type="button" aria-pressed={tab === "to_sort"} onClick={() => setTab("to_sort")}>
          {list.data && list.data.to_sort > 0 ? `To sort (${list.data.to_sort})` : "To sort"}
        </button>
        <button type="button" aria-pressed={tab === "all"} onClick={() => setTab("all")}>
          All
        </button>
      </div>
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
        <EmptyState icon={tab === "to_sort" ? "inbox" : "mic"}>
          {tab === "to_sort"
            ? "Nothing to sort."
            : voice?.on
              ? "Nothing said yet. Press Say it and say a sale."
              : "Nothing said yet. Turn voice on in Voice settings, then say a sale."}
        </EmptyState>
      )}
      {rows.length > 0 && (
        <Items label="Voice commands">
          {rows.map((c) => (
            <Item
              key={c.id}
              to={`/voice/${c.id}`}
              icon={toSort(c) ? "inbox" : "mic"}
              tone={toSort(c) ? "warn" : undefined}
              title={c.words || "Voice command"}
              sub={[fmtTime(c.said_at), c.by.name, voiceStateWords(c), c.reason || c.line].filter(Boolean).join(" · ")}
              testid="voice-row"
            />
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
  const act = useAction();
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
  const crumbs = (
    <p className="crumbs">
      <Link to="/voice" aria-label="Back to Voice commands">
        Voice commands
      </Link>
    </p>
  );
  if (load.error || (load.data === null && !now))
    return (
      <>
        {crumbs}
        <PageHeader title="Voice command" />
        {load.error ? <ErrorBox error={load.error} /> : <EmptyState icon="mic">This voice command is not here: it may be someone else's.</EmptyState>}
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
  const made = voiceMadePath(c);
  const waits = TO_SORT.has(c.state);
  const why =
    c.state === "unsorted"
      ? "Listen, then change the words, or fill it in yourself, or leave it with Nothing to do."
      : c.state === "waiting"
        ? "Check it was heard right, then press Do it."
        : null;
  const note =
    c.state === "unsorted"
      ? "Changed words are read again, as if said."
      : c.state === "held"
        ? c.made_id
          ? "It is made; nothing is sent until you send it. Don't send keeps it, unsent."
          : "Nothing is made or sent until you send it. Don't send makes nothing."
        : c.state === "ready_to_pay"
          ? "Paying asks for your PIN."
          : c.state === "waiting"
            ? "Nothing is recorded until you press Do it."
            : twice
              ? "Both were recorded. If one is wrong, change it where it was recorded."
              : null;
  const busy = act.busy;
  return (
    <>
      {crumbs}
      <PageHeader
        title={voiceTitle(c)}
        description="A voice command: what was said, and what became of it. The recording is kept for the business's keeping time; its words stay."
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
        <h2 className="voice-heard-label">What was heard</h2>
        <p className="voice-heard">{c.words ? `“${c.words}”` : "Nothing"}</p>
        {c.reason && waits && (
          <div className="notice warn" data-testid="voice-reason">
            <strong>{c.reason}</strong>
            {why && <div className="hint">{why}</div>}
          </div>
        )}
        {c.line && (
          <>
            <h2 className="voice-heard-label">{c.state === "held" ? (c.made_id ? "Made, waiting to be sent" : "Will be made when you send") : c.state === "waiting" ? "Will be recorded when you press Do it" : c.state === "ready_to_pay" ? "Ready, for you to pay" : "What Taskiem did"}</h2>
            <p data-testid="voice-line-done">{c.line}</p>
          </>
        )}
        {made && c.state !== "ready_to_pay" && (
          <p>
            <Link to={made}>See what it recorded</Link>
          </p>
        )}
        <div className="toolbar voice-acts">
          {c.state === "unsorted" && (
            <button type="button" className="primary" disabled={busy} onClick={() => setChanging(true)}>
              Change the words
            </button>
          )}
          {c.state === "unsorted" && (
            <Link className="button" to={voiceFillPath(c)} data-testid="voice-fill">
              Fill it in
            </Link>
          )}
          {c.state === "waiting" && (
            <button type="button" className="primary" disabled={busy} onClick={() => doIt("send")}>
              Do it
            </button>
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
          {(c.state === "waiting" || c.state === "ready_to_pay") && (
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
          {c.state === "unsorted" && (
            <button type="button" className="link" disabled={busy} onClick={() => doIt("filled")}>
              I filled it in
            </button>
          )}
          {["unsorted", "waiting", "ready_to_pay", "answered"].includes(c.state) && (
            <button type="button" className="link" disabled={busy} onClick={() => doIt("nothing")}>
              Nothing to do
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
function WordsModal({ words, onClose, onSave }: { words: string; onClose: () => void; onSave: (w: string) => void }) {
  const [w, setW] = useState(words);
  return (
    <Modal title="Change the words" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (w.trim()) onSave(w.trim());
        }}
      >
        <Field label="What was said" hint="Read again as you put them.">
          <textarea rows={3} value={w} onChange={(e) => setW(e.target.value)} autoFocus />
        </Field>
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={!w.trim()}>
            Read it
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
      await put("/v1/voice/settings", { on: next.on, at_once: next.at_once, keep_days: next.keep_days, big_figure_kobo: next.big_figure_kobo });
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
