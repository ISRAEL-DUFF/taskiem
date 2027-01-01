import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { voiceNotice, type CustomerVoiceSettings } from "../lib/customervoice";
import {
  Link,
  useNavigate,
  useParams,
  useSearchParams,
} from "react-router-dom";
import { ApiError, del, get, getBlob, post, put, upload } from "../api";
import { useAuth } from "../auth";
import { Split, useSplit } from "../frame";
import { naira } from "../lib/invoices";
import {
  TO_SORT,
  VOICE_API,
  VOICE_MAX_SECONDS,
  answerable,
  reading,
  saidTwice,
  toSort,
  voiceInTab,
  voiceFileName,
  voiceAboutPath,
  voiceAboutWords,
  voiceClock,
  voiceDayWords,
  voiceLinkWords,
  voiceMakeStart,
  voiceNoteOnWords,
  voiceWeekWords,
  voiceFirstOf,
  voicePartWords,
  isSchoolReminder,
  voiceSeePath,
  voiceSeeWords,
  voiceFillPath,
  voiceMadePath,
  voicePayRanOut,
  riderDeliveryPath,
  voiceMonthOver,
  voiceMonthWords,
  voiceSortWords,
  voiceStateWords,
  voiceTitle,
  voiceDoneWords,
  voiceJoinCustomers,
  voiceMakeLacks,
  voiceUndoBody,
  voiceUndoWords,
  type VoiceCommand,
  type VoiceLink,
  type VoiceList,
  type VoiceNames,
  type VoiceMonth,
  type VoiceSettings,
  type VoiceToday,
  heldWords,
} from "../lib/voice";
import {
  EmptyState,
  ErrorBox,
  Field,
  Items,
  Item,
  Modal,
  PageHeader,
  Row,
  Skeleton,
  fmtTime,
  useAction,
  useLoad,
} from "../ui";
import { useVoice } from "../voice";
import type { ChatRef } from "../lib/refs";
import { saveFile } from "../lib/saveFile";
import { toast } from "../toast";
import { useConfirm } from "./ConfirmSheet";
import { RecordingBar, useVoiceNote } from "./VoiceNote";
import { wrongAsk } from "../lib/ridervoice";
import { SaleSheet } from "./ChatSaleCard";
import { VoiceTextarea, useVoiceTypeOn } from "../voiceType";
import { setVoiceTypeOn } from "../lib/voiceType";

// Voice on the web (docs/spec/voice.md §7, §14, §19, §25): everything said
// to Taskiem, with its questions first and the notes it kept; one voice
// note; the notes about one thing; and Settings › Voice. The phone has the
// same pages (mobile/lib/voice/).

/** How many rows a list asks for at once. */
const PAGE = 100;

/** One voice note as a row: a note says what it is about. */
function VoiceRow({ c, current }: { c: VoiceCommand; current?: boolean }) {
  const note = c.state === "note";
  // A question is its sentence, with what was said under it (§25.3).
  const asks = toSort(c) && !!c.question;
  const sub = note
    ? [voiceAboutWords(c), fmtTime(c.said_at), c.by.name]
    : asks
      ? [c.words && `“${c.words}”`, fmtTime(c.said_at), c.by.name]
      : [
          voicePartWords(c),
          fmtTime(c.said_at),
          c.by.name,
          voiceStateWords(c),
          c.reason || (c.state === "nothing" ? "" : c.line),
        ];
  return (
    <Item
      to={`/voice/${c.id}`}
      icon={note ? "note" : toSort(c) ? "inbox" : "mic"}
      title={
        asks
          ? c.question
          : c.words
            ? note
              ? `“${c.words}”`
              : c.words
            : "Voice note"
      }
      sub={sub.filter(Boolean).join(" · ")}
      testid="voice-row"
      current={current}
    />
  );
}

/** /voice and /voice/:id: what was said, and one of them; on a wide window
 * the one beside the list. */
export function VoiceAndOne() {
  const { id } = useParams();
  const split = useSplit();
  // What is done with the open one shows in the list at once.
  const [changed, setChanged] = useState<{ id: string } | null>(null);
  const onChanged = useCallback((of: string) => setChanged({ id: of }), []);
  if (!split) return id ? <VoiceCommandPage /> : <VoiceCommands />;
  return <VoiceCommands openId={id ?? ""} changed={changed} open={id && <VoiceCommandPage key={id} onChanged={onChanged} />} />;
}

type VoiceTab = "to_sort" | "notes" | "all";
const voiceTabOf = (v: string | null): VoiceTab | undefined => (v === "to_sort" || v === "notes" || v === "all" ? v : undefined);

/** Voice: Questions, Notes (with a search), or Everything. */
function VoiceCommands({ openId, changed = null, open }: { /** Set, empty or not, when the open one stands beside the list. */ openId?: string; /** The one something was just done with. */ changed?: { id: string } | null; open?: ReactNode }) {
  const me = useAuth().me?.user?.id;
  // The bell's links name the tab they are about ("/voice?tab=all").
  const asked = voiceTabOf(useSearchParams()[0].get("tab"));
  const [tab, setTab] = useState(asked ?? "to_sort");
  useEffect(() => {
    if (asked) setTab(asked);
  }, [asked]);
  const [q, setQ] = useState("");
  const voice = useVoice();
  const query = `${VOICE_API}?limit=${PAGE}${tab === "to_sort" ? "&tab=to_sort" : tab === "notes" ? `&tab=notes${q.trim() ? `&q=${encodeURIComponent(q.trim())}` : ""}` : ""}`;
  // Asked again when a recording has been read; a tab's rows are shown
  // only for that tab (the old ones go while the new ones load).
  const loaded = useLoad(
    () => get<VoiceList>(query).then((r) => ({ query, r })),
    [query, voice?.heard],
  );
  const list = {
    ...loaded,
    data: loaded.data?.query === query ? loaded.data.r : undefined,
  };
  // Show older (A8): the page before the last row, added under it.
  const [older, setOlder] = useState<{
    query: string;
    rows: VoiceCommand[];
    full: boolean;
  }>({ query: "", rows: [], full: false });
  const olderAct = useAction();
  // Read again; an older one alone, in its place, or gone from the tab
  // it no longer belongs in.
  const reload = loaded.reload;
  const olderIds = older.query === query ? older.rows.map((c) => c.id).join() : "";
  const inOlder = useRef(olderIds);
  inOlder.current = olderIds;
  useEffect(() => {
    if (!changed) return;
    reload();
    if (!inOlder.current.includes(changed.id)) return;
    let live = true;
    get<VoiceList>(`${VOICE_API}?ids=${encodeURIComponent(changed.id)}`).then(
      (r) => {
        if (!live) return;
        const x = r.commands[0];
        setOlder((was) => ({ ...was, rows: was.rows.flatMap((c) => (c.id !== changed.id ? [c] : x && voiceInTab(x, tab) ? [x] : [])) }));
      },
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [changed, reload]);
  // Notes back on their day, and on Mondays last week's (§25.2): the
  // phone shows these on Today.
  const today = useLoad(
    () => get<VoiceToday>("/v1/voice/today").catch(() => null),
    [],
  );
  const back = today.data?.back ?? [];
  const lastWeek = today.data?.last_week;
  const first = list.data?.commands ?? [];
  const more =
    older.query === query ? older : { rows: [], full: first.length >= PAGE };
  const rows = [
    ...first,
    ...more.rows.filter((o) => !first.some((c) => c.id === o.id)),
  ];
  const showOlder = () => {
    const last = rows[rows.length - 1];
    if (!last) return;
    void olderAct.run(async () => {
      const r = await get<VoiceList>(
        `${query}&before=${encodeURIComponent(last.said_at)}`,
      );
      setOlder({
        query,
        rows: [...more.rows, ...r.commands],
        full: r.commands.length >= PAGE,
      });
    }, false);
  };
  const sortWords = voiceSortWords(list.data?.to_sort_by);
  // Messages only: a held run waits for its own Run (VC5).
  const held = rows.filter((c) => c.state === "held" && c.can_sort !== false && c.action !== "auto.run");
  const [sendAll, setSendAll] = useState(false);
  const head = (
      <PageHeader
        title="Voice"
        description="Everything you said to Taskiem: what I recorded, the notes I kept for you, and what I am waiting on you for. Recordings are kept for the business's keeping time; the words stay."
        actions={
          <Link className="button" to="/settings/voice">
            Voice settings
          </Link>
        }
      />
  );
  const said = (
    <>
      {(back.length > 0 || (lastWeek && lastWeek.notes > 0)) && (
        <section aria-label="Today" data-testid="voice-today">
          <h2>Today</h2>
          <Items label="Notes for today">
            {back.map((n) => (
              <Item
                key={n.id}
                to={`/voice/${n.id}`}
                icon="note"
                title={`“${n.words}”`}
                sub={voiceNoteOnWords(n, undefined, me)}
                testid="voice-back"
                current={openId === n.id}
              />
            ))}
            {lastWeek && lastWeek.notes > 0 && (
              <Row
                icon="note"
                title={
                  lastWeek.notes === 1
                    ? "1 note last week"
                    : `${lastWeek.notes} notes last week`
                }
                sub={
                  <span className="sub">{voiceWeekWords(lastWeek.about)}</span>
                }
                testid="voice-last-week"
              >
                <button
                  type="button"
                  className="small"
                  onClick={() => setTab("notes")}
                >
                  See<span className="sr-only"> your notes</span>
                </button>
              </Row>
            )}
          </Items>
        </section>
      )}
      <div className="segmented" role="group" aria-label="Which voice notes">
        <button
          type="button"
          aria-pressed={tab === "to_sort"}
          onClick={() => setTab("to_sort")}
        >
          {list.data && list.data.to_sort > 0
            ? `Questions (${list.data.to_sort})`
            : "Questions"}
        </button>
        <button
          type="button"
          aria-pressed={tab === "notes"}
          onClick={() => setTab("notes")}
        >
          Notes
        </button>
        <button
          type="button"
          aria-pressed={tab === "all"}
          onClick={() => setTab("all")}
        >
          Everything
        </button>
      </div>
      {tab === "notes" && (
        <div className="toolbar">
          <input
            type="search"
            aria-label="Search your notes"
            placeholder="Search your notes"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            data-testid="voice-notes-search"
          />
        </div>
      )}
      {tab === "to_sort" && sortWords && (
        <p className="hint" data-testid="voice-sort-words">
          {sortWords}
        </p>
      )}
      {tab === "to_sort" && held.length > 1 && (
        <div className="toolbar">
          <button
            type="button"
            className="primary"
            onClick={() => setSendAll(true)}
          >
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
        <EmptyState
          icon={tab === "to_sort" ? "inbox" : tab === "notes" ? "note" : "mic"}
        >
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
            <VoiceRow key={c.id} c={c} current={openId === c.id} />
          ))}
        </Items>
      )}
      <ErrorBox error={olderAct.error} />
      {list.data && more.full && (
        <p>
          <button
            type="button"
            disabled={olderAct.busy}
            onClick={showOlder}
            data-testid="voice-older"
          >
            Show older
          </button>
        </p>
      )}
    </>
  );
  if (openId === undefined)
    return (
      <>
        {head}
        {said}
      </>
    );
  return <Split head={head} label="The open voice note" closed="/voice" list={said} open={open} />;
}

/** One voice command: its recording, what was heard, why it waits, what
 * Taskiem did, and the one thing to do next. */
function VoiceCommandPage({ onChanged }: { /** Given beside the list, which it tells of what was done. */ onChanged?: (id: string) => void }) {
  const { me: signedIn, can } = useAuth();
  const me = signedIn?.user?.id;
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const voice = useVoice();
  const load = useLoad(
    () =>
      get<VoiceList>(`${VOICE_API}?ids=${id}`).then(
        (r) => r.commands[0] ?? null,
      ),
    [id],
  );
  // What an action answered, for this command only (a part's link opens
  // another on the same page).
  const [nowOf, setNowOf] = useState<VoiceCommand | null>(null);
  const setNow = (x: VoiceCommand | null) => {
    setNowOf(x);
    onChanged?.(id);
  };
  const now = nowOf?.id === id ? nowOf : null;
  // Left, or another opened: what is still being done here moves nobody.
  const here = useRef(true);
  useEffect(() => {
    here.current = true;
    return () => {
      here.current = false;
    };
  }, []);
  const [changing, setChanging] = useState(false);
  const [joining, setJoining] = useState(false);
  // The sale it made, shown over the page as the chat's Sale card shows it.
  const [sale, setSale] = useState(false);
  const [typing, setTyping] = useState(false);
  const [making, setMaking] = useState(false);
  const act = useAction();
  // The notes an answer came from, and what a note was made into (§25.2).
  const [madeNow, setMadeNow] = useState<VoiceCommand[]>([]);
  const fromIds = (now ?? load.data)?.from_notes?.join(",") ?? "";
  const fromNotes = useLoad(
    () =>
      fromIds
        ? get<VoiceList>(`${VOICE_API}?ids=${fromIds}`).then((r) => r.commands)
        : Promise.resolve([]),
    [fromIds],
  );
  const madeFrom = useLoad(
    () =>
      get<VoiceList>(`${VOICE_API}?from_note=${id}`)
        .then((r) => r.commands)
        .catch(() => []),
    [id],
  );
  // Several things said in one recording (§27): each its own, listed in
  // the order said.
  const cur = now ?? load.data;
  const firstId = cur && (cur.parts ?? 1) > 1 ? voiceFirstOf(cur) : "";
  const parts = useLoad(
    () =>
      firstId
        ? get<VoiceList>(`${VOICE_API}?parts_of=${firstId}`).then((r) =>
            [...r.commands].sort((a, b) => (a.part ?? 1) - (b.part ?? 1)),
          )
        : Promise.resolve([]),
    [firstId],
  );
  // Answer by voice: its own recording, sent as the answer, never as a new
  // command (§25.3). It goes to the command it was started on (VF4: a
  // part's link opens another on this same page), and a send that fails
  // keeps it, with Try again, as the phone does.
  const answerFor = useRef(id);
  const [retry, setRetry] = useState<{ id: string; file: File } | null>(null);
  const sendAnswer = (forId: string, file: File) =>
    void act.run(async () => {
      const form = new FormData();
      form.append("file", file, file.name);
      let res: VoiceCommand;
      try {
        res = await upload<VoiceCommand>(`${VOICE_API}/${forId}/answer`, form);
      } catch (e) {
        setRetry({ id: forId, file });
        throw e;
      }
      setRetry(null);
      setNow(res);
      voice?.refresh();
      toast(voiceDoneWords(res));
    }, false);
  const answerNote = useVoiceNote(
    (file) => sendAnswer(answerFor.current, file),
    (e) => toast(String(e instanceof Error ? e.message : e)),
    {
      maxSecs: VOICE_MAX_SECONDS,
      onStart: () => {
        answerFor.current = id;
      },
    },
  );
  // Another command opened while an answer is being said: the answer is
  // finished there and sent to the one it was started on; the microphone
  // never stays open with no Done on the page.
  const stopAnswer = answerNote.stop;
  useEffect(() => {
    if (answerFor.current !== id) stopAnswer(true);
  }, [id, stopAnswer]);
  const { confirm, node } = useConfirm();
  const c = now ?? load.data ?? null;
  const changedRef = useRef(onChanged);
  changedRef.current = onChanged;
  // Being read: asked again until it has been, so the page shows it.
  const beingRead = !!c && reading(c);
  useEffect(() => {
    if (!beingRead) return;
    let live = true;
    const t = setInterval(() => {
      get<VoiceList>(`${VOICE_API}?ids=${id}`).then(
        (r) => {
          const x = r.commands[0];
          if (live && x) setNowOf(x);
          if (live && x && !reading(x)) changedRef.current?.(id);
        },
        () => undefined,
      );
    }, 2000);
    return () => {
      live = false;
      clearInterval(t);
    };
  }, [beingRead, id]);
  const doIt = (what: string, body?: unknown) =>
    void act
      .run(async () => {
        let res: VoiceCommand;
        try {
          res = await post<VoiceCommand>(
            `${VOICE_API}/${id}/${what}`,
            body ?? {},
          );
        } catch (e) {
          // Pressed twice, or sorted somewhere else meanwhile: how it
          // stands now, not a refusal.
          const fresh =
            e instanceof ApiError && e.status === 409
              ? await get<VoiceList>(`${VOICE_API}?ids=${id}`).then(
                  (r) => r.commands[0],
                  () => undefined,
                )
              : undefined;
          if (!fresh || !c || fresh.state === c.state) throw e;
          setNow(fresh);
          voice?.refresh();
          toast(`Already done. ${voiceDoneWords(fresh)}`);
          return;
        }
        setNow(res);
        voice?.refresh();
        toast(voiceDoneWords(res));
        // Continue in chat (option B): what was said went on in the
        // Taskiem chat, its question waiting there.
        if (res.continued === "web" && here.current) navigate("/chat?with=taskiem");
      }, false)
      .then((ok) => {
        // Refused (someone else sorted it first): read again, so what can
        // no longer be done goes.
        if (!ok) {
          setNow(null);
          load.reload();
        }
      });
  const link = (l: Pick<VoiceLink, "kind" | "id">, remove: boolean) =>
    void act.run(
      async () => {
        const res = await post<VoiceCommand>(`${VOICE_API}/${id}/links`, {
          kind: l.kind,
          id: l.id,
          remove,
        });
        setNow(res);
      },
      remove ? "Taken off" : "Joined",
    );
  const undo = async () => {
    if (
      !c ||
      !(await confirm({
        title: `${voiceUndoWords(c)}?`,
        body: voiceUndoBody(c),
        ok: "Undo",
        danger: true,
      }))
    )
      return;
    doIt("undo");
  };
  const wrong = async () => {
    const d = c?.delivery;
    if (!d || !(await confirm(wrongAsk(d)))) return;
    doIt("wrong");
  };
  // Saved to this computer or phone, by whoever may play it (§14).
  const saveRecording = () => {
    if (!c) return;
    void act.run(async () => {
      const blob = await getBlob(`${VOICE_API}/${c.id}/recording`);
      saveFile(blob, voiceFileName(c.said_at, blob.type));
    }, "Recording saved");
  };
  const deleteRecording = async () => {
    if (
      !c ||
      !(await confirm({
        title: "Delete the recording?",
        body:
          (c.parts ?? 1) > 1
            ? `The recording goes for all ${c.parts} things said in it. Their words stay, and what they recorded.`
            : "Its words stay, and what it recorded.",
        ok: "Delete",
        danger: true,
      }))
    )
      return;
    void act.run(async () => {
      await del(`${VOICE_API}/${id}/recording`);
      setNow({ ...c, has_recording: false });
    }, "Recording deleted");
  };
  const deleteNote = async () => {
    if (
      !c ||
      !(await confirm({
        title: c.state === "note" ? "Delete the note?" : "Delete it?",
        body:
          (c.parts ?? 1) > 1 && c.has_recording
            ? (c.part ?? 1) === 1
              ? `Its words go, for everyone. The recording goes for all ${c.parts} things said in it.`
              : "Its words go, for everyone. The recording stays, for the other things said in it."
            : "Its words and its recording go, for everyone.",
        ok: "Delete",
        danger: true,
      }))
    )
      return;
    void act.run(async () => {
      await del(`${VOICE_API}/${id}`);
      if (here.current) navigate("/voice");
      onChanged?.(id);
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
        {load.error ? (
          <ErrorBox error={load.error} />
        ) : (
          <EmptyState icon="mic">
            This voice note is not here: it may be someone else's, or deleted.
          </EmptyState>
        )}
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
  // Someone else's (D11): seen and played; sorted only by who said it, or
  // by who manages the business.
  const sorts = c.can_sort !== false;
  const asking = sorts && answerable(c);
  const made = voiceMadePath(c);
  const waits = TO_SORT.has(c.state);
  const why =
    c.state === "unsorted"
      ? "Play it, then tell me what you said, or just keep it as a note."
      : null;
  const note = !sorts
    ? `${c.by.name || "Someone else"} said it: only they, or who manages the business, can change or undo it.`
    : asking
      ? c.state === "waiting"
        ? "Nothing is recorded until you answer. No rush: I keep it and its recording until then."
        : "I’ll finish it when you answer. No rush: I keep it and its recording until then."
      : c.state === "held"
        ? c.action === "auto.run"
          ? "Nothing runs until you tap Run. Don't run lets it go."
          : c.made_id
          ? "It is made; nothing is sent until you send it. Don't send keeps it, unsent."
          : "Nothing is made or sent until you send it. Don't send makes nothing."
        : c.state === "ready_to_pay"
          ? voicePayRanOut(c)
            ? "This payment ran out: one you say waits 1 hour. Nothing was sent."
            : "Paying asks for your PIN or passkey."
          : twice
            ? "Both were recorded. If one is wrong, change it where it was recorded."
            : c.delivery && c.state === "recorded"
              ? `The customer was told at once, so there is no Undo. Wrong one? tells ${c.delivery.business}, who puts it right.`
              : null;
  const busy = act.busy;
  const answer = c.state === "answered" ? c.answer : undefined;
  const several = (c.parts ?? 1) > 1;
  // A school's reminder held for Send (§29, drawing 4).
  const reminder = c.state === "held" && isSchoolReminder(c);
  // Joined by hand to a customer or product (§25.2, A7).
  const joins =
    c.can_sort === true && (c.state === "note" || c.state === "nothing");
  // On a page of its own, what was said at the left and what came of it at the right.
  return (
    <>
      {crumbs}
      <PageHeader
        title={answer ? "You asked" : reminder ? "Reminder" : voiceTitle(c)}
        description="What you said to Taskiem, and what I did with it. The recording is kept for the business's keeping time; its words stay."
      />
      <p className="hint" data-testid="voice-crumb">
        {[fmtTime(c.said_at), c.by.name, c.seconds > 0 && voiceClock(c.seconds)]
          .filter(Boolean)
          .join(" · ")}
      </p>
      <ErrorBox error={act.error} />
      <div className={onChanged ? undefined : "run-desk voice-desk"}>
      <section
        className="card voice-command"
        data-testid="voice-command"
        data-state={c.state}
      >
        {c.has_recording ? (
          <audio
            className="chat-voice"
            controls
            preload="none"
            src={`${VOICE_API}/${c.id}/recording`}
            aria-label="What was said"
          />
        ) : (
          // Typed, or made from a note: there never was one of its own.
          c.seconds > 0 && <p className="hint">The recording is no longer kept.</p>
        )}
        {several && c.all_words && (
          <>
            <h2 className="voice-heard-label">All that was said</h2>
            <p className="voice-heard" data-testid="voice-all-words">
              “{c.all_words}”
            </p>
          </>
        )}
        <h2 className="voice-heard-label">
          {asking
            ? "You said"
            : c.state === "note"
              ? "What you said"
              : "What I heard"}
        </h2>
        <p className="voice-heard">
          {c.words
            ? `“${c.words}”`
            : asking
              ? "Nothing I could hear"
              : "Nothing"}
        </p>
        {c.continued === "web" && (
          <p data-testid="voice-continued">
            <Link to="/chat?with=taskiem">Open the chat</Link>
          </p>
        )}
        {waits && c.question && (
          <h2 className="voice-question" data-testid="voice-question">
            {c.question}
          </h2>
        )}
        {asking && (c.choices ?? []).length > 0 && (
          <div
            className="voice-answers"
            role="group"
            aria-label="Answers"
            data-testid="voice-answers"
          >
            {(c.choices ?? []).map((ch) => (
              <button
                key={ch.value}
                type="button"
                className="voice-answer"
                disabled={busy}
                onClick={() =>
                  ch.value === "type"
                    ? setTyping(true)
                    : doIt("answer", { value: ch.value })
                }
              >
                {ch.label}
              </button>
            ))}
          </div>
        )}
        {retry && retry.id === id && answerNote.secs === undefined && (
          <div className="voice-answer-by">
            <button type="button" className="primary" disabled={busy} onClick={() => sendAnswer(retry.id, retry.file)}>
              Try again
            </button>
            <button type="button" disabled={busy} onClick={() => setRetry(null)}>
              Let it go
            </button>
          </div>
        )}
        {asking && !(retry && retry.id === id) && (
          <div className="voice-answer-by">
            {answerNote.secs !== undefined ? (
              <RecordingBar voice={answerNote} />
            ) : (
              <>
                {answerNote.can && (
                  <button
                    type="button"
                    className="primary"
                    disabled={busy}
                    onClick={() => void answerNote.start()}
                  >
                    Answer by voice
                  </button>
                )}
                <button
                  type="button"
                  className={answerNote.can ? "link" : "primary"}
                  disabled={busy}
                  onClick={() => setTyping(true)}
                >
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
        {(c.state === "note" ||
          (c.state === "nothing" && (joins || (c.links ?? []).length > 0))) && (
          <>
            <h2 className="voice-heard-label">About</h2>
            {(c.links ?? []).length === 0 && !c.about_on && (
              <p className="hint">
                Nothing in particular. Notes still turn up in a search.
              </p>
            )}
            <ul className="voice-about" data-testid="voice-about">
              {(c.links ?? []).map((l) => (
                <li key={`${l.kind}:${l.id}`}>
                  <Link to={voiceAboutPath(l)}>{l.name}</Link>{" "}
                  <span className="hint">{voiceLinkWords(l.kind)}</span>
                  {joins && (l.kind === "customer" || l.kind === "product") && (
                    <button
                      type="button"
                      className="link"
                      disabled={busy}
                      onClick={() => link(l, true)}
                    >
                      Take off<span className="sr-only"> {l.name}</span>
                    </button>
                  )}
                </li>
              ))}
              {c.about_on && (
                <li>
                  {voiceDayWords(c.about_on)}{" "}
                  <span className="hint">The day it is about</span>
                </li>
              )}
              {joins && (
                <li>
                  <button
                    type="button"
                    className="link"
                    disabled={busy}
                    onClick={() => setJoining(true)}
                    data-testid="voice-join"
                  >
                    Join it to a customer or product
                  </button>
                </li>
              )}
            </ul>
          </>
        )}
        {answer && (
          <div className="voice-answer-block" data-testid="voice-answer">
            {answer.figure && (
              <p className="voice-answer-figure">{answer.figure}</p>
            )}
            {(answer.lines ?? []).length > 0 && (
              <p className="hint">{answer.lines?.[0]}</p>
            )}
          </div>
        )}
        {reminder && <ReminderHeld c={c} />}
        {c.line && c.state !== "note" && !answer && !several && !reminder && (
          <>
            <h2 className="voice-heard-label">
              {c.state === "held"
                ? c.action === "auto.run"
                  ? "Runs when you tap Run"
                  : c.made_id
                  ? "Made, waiting to be sent"
                  : "Will be made when you send"
                : c.state === "waiting"
                  ? "Will be recorded when you answer"
                  : c.state === "ready_to_pay"
                    ? "Ready, for you to pay"
                    : "What I did"}
            </h2>
            <p data-testid="voice-line-done">{voiceDoneWords(c)}</p>
          </>
        )}
        {c.state === "needs_photo" && (
          <div className="notice" role="status" data-testid="voice-needs-photo">
            <strong>
              {c.delivery?.short_kobo ? "The cash was short" : "Delivered needs a photo"}
            </strong>
            <div className="hint">
              {c.delivery?.short_kobo
                ? c.question
                : `${c.delivery?.business ?? "The business"} asks for one on every delivery. Take the photo and it is done.`}
            </div>
            <p>
              <Link className="button primary" to={riderDeliveryPath(c, !c.delivery?.short_kobo)}>
                {c.delivery?.short_kobo ? "See the delivery" : "Take the photo"}
              </Link>
            </p>
          </div>
        )}
        {c.made_kind === "sale" && c.made_id && can("table.read") && (
          <p>
            <button type="button" className="link" onClick={() => setSale(true)} data-testid="voice-sale">
              See this sale
            </button>
          </p>
        )}
        {made && !(c.made_kind === "sale" && can("table.read")) && c.state !== "ready_to_pay" && (
          <p>
            <Link to={made}>
              {c.made_kind === "delivery_step"
                ? "See the delivery"
                : "See what it recorded"}
            </Link>
          </p>
        )}
        {sorts && (
          <div className="toolbar voice-acts">
            {asking && (
              <button
                type="button"
                className="link"
                disabled={busy}
                onClick={() => setChanging(true)}
              >
                Change what I heard
              </button>
            )}
            {asking && (
              <Link
                className="link"
                to={voiceFillPath(c)}
                data-testid="voice-fill"
              >
                Do it myself
              </Link>
            )}
            {c.state === "held" && (
              <button
                type="button"
                className="primary"
                disabled={busy}
                onClick={() => doIt("send")}
              >
                {heldWords(c).go}
              </button>
            )}
            {c.state === "ready_to_pay" && made && (
              <button
                type="button"
                className="primary"
                disabled={busy}
                onClick={() => navigate(made)}
              >
                {voicePayRanOut(c) ? "Prepare it again" : "Pay"}
              </button>
            )}
            {!waits && twice && c.can_sort === true && (
              <button
                type="button"
                className="primary"
                disabled={busy}
                onClick={() => doIt("seen")}
              >
                It was said twice: fine
              </button>
            )}
            {c.state === "ready_to_pay" && (
              <button
                type="button"
                className="link"
                disabled={busy}
                onClick={() => setChanging(true)}
              >
                Change the words
              </button>
            )}
            {c.state === "held" && (
              <button
                type="button"
                className="link"
                disabled={busy}
                onClick={() => setChanging(true)}
              >
                {reminder ? "Change what I heard" : "Change first"}
              </button>
            )}
            {c.state === "held" && (
              <button
                type="button"
                className="link danger"
                disabled={busy}
                onClick={() => doIt("dont-send")}
              >
                {heldWords(c).stop}
              </button>
            )}
            {asking && (
              <button
                type="button"
                className="link"
                disabled={busy}
                onClick={() => doIt("filled")}
              >
                I did it myself
              </button>
            )}
            {["unsorted", "waiting", "answered"].includes(c.state) && (
              <button
                type="button"
                className="link"
                disabled={busy}
                onClick={() => doIt("keep")}
              >
                Just keep it
              </button>
            )}
            {c.state === "ready_to_pay" && (
              <button
                type="button"
                className="link"
                disabled={busy}
                onClick={() => doIt("nothing")}
              >
                Nothing to do
              </button>
            )}
            {c.state === "nothing" && (
              <button
                type="button"
                className="link"
                disabled={busy}
                onClick={() => doIt("keep")}
              >
                Keep it as a note
              </button>
            )}
            {c.can_undo && (
              <button
                type="button"
                className="link danger"
                disabled={busy}
                onClick={() => void undo()}
              >
                {voiceUndoWords(c)}
              </button>
            )}
            {c.wrong && c.delivery && (
              <button
                type="button"
                className="link danger"
                disabled={busy}
                onClick={() => void wrong()}
                data-testid="voice-wrong"
              >
                Wrong one?
              </button>
            )}
          </div>
        )}
        {note && <p className="hint">{note}</p>}
      </section>
      <div>
      {answer && (answer.lines ?? []).length > 1 && (
        <section aria-label="In it">
          <h2>In it</h2>
          <Items label="In it">
            {(answer.lines ?? []).slice(1).map((l, i) => (
              <Row key={i} icon="file" title={l} />
            ))}
          </Items>
        </section>
      )}
      {answer && (
        <>
          {answer.see && (
            <p>
              <Link
                className="button primary"
                to={voiceSeePath(answer.see, answer.see_query, c.words)}
                data-testid="voice-see"
              >
                {voiceSeeWords(answer.see, answer.see_query)}
              </Link>
            </p>
          )}
          <p className="hint">Only shown: nothing is recorded when you ask.</p>
        </>
      )}
      {several && (parts.data ?? []).length > 0 && (
        <section aria-label="In this voice note" data-testid="voice-parts">
          <h2>{`${c.parts} things in this voice note`}</h2>
          <Items label="In this voice note">
            {(parts.data ?? []).map((p) => {
              const icon =
                p.state === "recorded" ? "check" : toSort(p) ? "inbox" : "mic";
              const title = p.line || (p.words ? `“${p.words}”` : "Being read");
              return p.id === c.id ? (
                <Row
                  key={p.id}
                  icon={icon}
                  title={title}
                  sub={
                    <span className="sub">{`This one · ${voiceStateWords(p)}`}</span>
                  }
                />
              ) : (
                <Item
                  key={p.id}
                  to={`/voice/${p.id}`}
                  icon={icon}
                  title={title}
                  sub={[voicePartWords(p), voiceStateWords(p)].join(" · ")}
                />
              );
            })}
          </Items>
        </section>
      )}
      {c.has_recording && (
        <Items label="The recording">
          <Row
            icon="download"
            title="Save the recording"
            sub={
              <span className="sub">
                {several ? `A sound file of all ${c.parts} things said in it` : "A sound file, to keep or send"}
              </span>
            }
          >
            <button type="button" className="small" disabled={busy} onClick={saveRecording}>
              Save<span className="sr-only"> the recording</span>
            </button>
          </Row>
          {sorts && (
          <Row
            icon="trash"
            title="Delete the recording"
            sub={<span className="sub">Its words stay</span>}
          >
            <button
              type="button"
              className="small danger"
              disabled={busy}
              onClick={() => void deleteRecording()}
            >
              Delete<span className="sr-only"> the recording</span>
            </button>
          </Row>
          )}
        </Items>
      )}
      {(fromNotes.data ?? []).length > 0 && (
        <section aria-label="From your notes" data-testid="voice-from-notes">
          <h2>From your notes</h2>
          <Items label="From your notes">
            {(fromNotes.data ?? []).map((n) => (
              <Item
                key={n.id}
                to={`/voice/${n.id}`}
                icon="note"
                title={`“${n.words}”`}
                sub={voiceNoteOnWords(n, undefined, me)}
              />
            ))}
          </Items>
        </section>
      )}
      {sorts && (c.state === "note" || c.state === "nothing") && (
        <section aria-label="Do something with it">
          <h2>Do something with it</h2>
          <Items label="Do something with it">
            <Row
              icon="note"
              title="Make it into something"
              sub={
                <span className="sub">
                  A debt, a task or a reminder, with what you said
                </span>
              }
              testid="voice-make"
            >
              <button
                type="button"
                className="small"
                disabled={busy}
                onClick={() => setMaking(true)}
              >
                Make<span className="sr-only"> it into something</span>
              </button>
            </Row>
            <Row
              icon="pencil"
              title="Change the words"
              sub={<span className="sub">Read again as you put them</span>}
            >
              <button
                type="button"
                className="small"
                disabled={busy}
                onClick={() => setChanging(true)}
              >
                Change<span className="sr-only"> the words</span>
              </button>
            </Row>
            <Row
              icon="trash"
              title={c.state === "note" ? "Delete the note" : "Delete it"}
              sub={<span className="sub">Its words and recording go</span>}
            >
              <button
                type="button"
                className="small danger"
                disabled={busy}
                onClick={() => void deleteNote()}
              >
                Delete
                <span className="sr-only">
                  {c.state === "note" ? " the note" : " it"}
                </span>
              </button>
            </Row>
          </Items>
        </section>
      )}
      {[
        ...madeNow,
        ...(madeFrom.data ?? []).filter(
          (m) => !madeNow.some((x) => x.id === m.id),
        ),
      ].length > 0 && (
        <section aria-label="Made from this note" data-testid="voice-made-from">
          <h2>Made from this note</h2>
          <Items label="Made from this note">
            {[
              ...madeNow,
              ...(madeFrom.data ?? []).filter(
                (m) => !madeNow.some((x) => x.id === m.id),
              ),
            ].map((m) => (
              <Item
                key={m.id}
                to={`/voice/${m.id}`}
                icon={m.state === "recorded" ? "check" : "mic"}
                title={m.line || `“${m.words}”`}
                sub={[fmtTime(m.said_at), voiceStateWords(m)].join(" · ")}
              />
            ))}
          </Items>
        </section>
      )}
      </div>
      </div>
      {making && (
        <MakeModal
          note={c}
          onClose={() => setMaking(false)}
          onMake={(words) => {
            setMaking(false);
            void act.run(async () => {
              const res = await post<VoiceCommand>(`${VOICE_API}/${id}/make`, {
                words,
              });
              setMadeNow((m) => [res, ...m]);
              toast(voiceDoneWords(res));
            }, false);
          }}
        />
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
      {sale && c.made_id && <SaleSheet id={c.made_id} onClose={() => (setSale(false), load.reload())} />}
      {joining && (
        <JoinModal
          onClose={() => setJoining(false)}
          onPick={(l) => {
            setJoining(false);
            link(l, false);
          }}
        />
      )}
      {changing && (
        <WordsModal
          words={c.words}
          hint={
            several
              ? "Only this one is read again; the others stay as they are."
              : undefined
          }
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

/** A school reminder held for Send: to whom, the children and what they
 * owe, and the message as it will go (§29, drawing 4). */
function ReminderHeld({ c }: { c: VoiceCommand }) {
  const r = c.reminder;
  const kids = r?.students ?? [];
  const message = r?.message || c.line;
  const families = r?.families ?? 1;
  return (
    <div className="voice-reminder" data-testid="voice-reminder">
      {r && (
        <>
          <h2 className="voice-heard-label">To {r.to}</h2>
          <Items label={`To ${r.to}`}>
            {families > 1 && (
              <Row
                icon="members"
                title={`${families} families`}
                sub={<span className="sub">Each gets its own message</span>}
                testid="voice-reminder-families"
              />
            )}
            {families <= 1 && r.guardian && (
              <Row
                icon="members"
                title={r.guardian.name}
                sub={
                  <span className="sub">
                    {[r.guardian.via && `by ${r.guardian.via}`, "the family’s guardian"].filter(Boolean).join(" · ")}
                  </span>
                }
              />
            )}
            {kids.length > 0 && (
              <Row
                icon="schools"
                title={kids.length === 1 ? "1 child" : `${kids.length} children`}
                side={r.owed_kobo != null ? <span className="item-figure">{naira(r.owed_kobo)}</span> : undefined}
                sub={<span className="sub">{[...kids.slice(0, 6).map((k) => [k.name, k.class].filter(Boolean).join(" ")), ...(kids.length > 6 ? [`and ${kids.length - 6} more`] : [])].join(" · ")}</span>}
                testid="voice-reminder-children"
              />
            )}
          </Items>
        </>
      )}
      {message && (
        <>
          <h2 className="voice-heard-label">{families > 1 && r?.guardian ? `The message to ${r.guardian.name}` : "The message"}</h2>
          <p className="voice-reminder-message" data-testid="voice-reminder-message">
            {message}
          </p>
        </>
      )}
      <p className="hint">Reminders by voice wait for Send, as every message does.</p>
    </div>
  );
}

/** Send all checked (§7): a day's held messages sent at once, each
 * checked first; one that cannot go says why and the rest go. */
function SendAllModal({
  held,
  onClose,
  onSent,
}: {
  held: VoiceCommand[];
  onClose: () => void;
  onSent: () => void;
}) {
  const [checked, setChecked] = useState<Set<string>>(
    () => new Set(held.map((c) => c.id)),
  );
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
            const res = await post<{
              sent: number;
              results: { id: string; sent: boolean; error?: string }[];
            }>(`${VOICE_API}/send`, { ids: [...checked] });
            const failed = res.results.filter((r) => !r.sent);
            toast(
              failed.length
                ? `${res.sent} sent. ${failed.length} not sent: ${failed[0]?.error ?? "open it to see why"}`
                : res.sent === 1
                  ? "1 sent"
                  : `${res.sent} sent`,
            );
            onSent();
          }, false);
        }}
      >
        <p className="hint">
          Each is sent as you see it. Uncheck one to leave it for later.
        </p>
        <ErrorBox error={act.error} />
        <ul className="check-lines" aria-label="Messages to send">
          {held.map((c) => (
            <li key={c.id}>
              <input
                type="checkbox"
                id={`send-${c.id}`}
                checked={checked.has(c.id)}
                onChange={() => flip(c.id)}
              />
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
          <button
            type="submit"
            className="primary"
            disabled={act.busy || checked.size === 0}
          >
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
  const load = useLoad(
    () =>
      made
        ? get<VoiceList>(`${VOICE_API}?made=${made}&limit=1`)
        : Promise.resolve(null),
    [made],
  );
  const c = load.data?.commands[0];
  if (!c) return null;
  return (
    <section
      className="card voice-origin"
      aria-label="Said by voice"
      data-testid="voice-origin"
    >
      <p>
        <strong>By voice</strong>
        <span className="sub">
          {" "}
          · {[c.by.name, fmtTime(c.said_at)].filter(Boolean).join(" · ")}
        </span>
      </p>
      {c.words && <p className="voice-heard">“{c.words}”</p>}
      {c.has_recording && (
        <audio
          className="chat-voice"
          controls
          preload="none"
          src={`${VOICE_API}/${c.id}/recording`}
          aria-label="What was said"
        />
      )}
      <p>
        <Link to={`/voice/${c.id}`}>What was said</Link>
      </p>
    </section>
  );
}

/** Join a note to a customer or a product by hand (§25.2, A7): the
 * customers found as the chat's picker finds them, the shop's products. */
function JoinModal({
  onClose,
  onPick,
}: {
  onClose: () => void;
  onPick: (l: Pick<VoiceLink, "kind" | "id" | "name">) => void;
}) {
  const [kind, setKind] = useState<"customer" | "product">("customer");
  const [q, setQ] = useState("");
  const words = q.trim();
  // Those who owe, for one who keeps the debts: they may never have written.
  const { can } = useAuth();
  const books = can("invoice.manage");
  // The customers are for who works with orders or keeps the debts.
  const sees = books || can("storefront.manage") || can("order.handle");
  const owing = useLoad(
    () =>
      books
        ? get<{ debtors: { customer_id: string; name: string }[] }>(
            "/v1/debtors",
          )
            .then((r) => r.debtors ?? [])
            .catch(() => [])
        : Promise.resolve([]),
    [books],
  );
  const customers = useLoad(
    () =>
      kind === "customer" && words
        ? get<{ refs: ChatRef[] }>(
            `/v1/chat-refs?${new URLSearchParams({ q: words, kind: "customer", limit: "20" })}`,
          ).then((r) =>
            (r.refs ?? [])
              .filter((x) => x.kind === "customer")
              .map((x) => ({ id: x.id, name: x.name, sub: x.party ?? "" })),
          )
        : Promise.resolve([]),
    [kind, words],
  );
  const stock = useLoad(
    () =>
      kind === "product"
        ? get<{ items: { id: string; name: string; unit?: string }[] }>(
            "/v1/stock",
          ).then((r) => r.items ?? [])
        : Promise.resolve([]),
    [kind],
  );
  const found =
    kind === "customer"
      ? voiceJoinCustomers(customers.data ?? [], owing.data ?? [], words)
      : (stock.data ?? [])
          .filter((p) => p.name.toLowerCase().includes(words.toLowerCase()))
          .slice(0, 20)
          .map((p) => ({ id: p.id, name: p.name, sub: p.unit ?? "" }));
  const error = kind === "customer" ? customers.error : stock.error;
  return (
    <Modal title="Join it to a customer or product" onClose={onClose}>
      <div className="segmented" role="group" aria-label="Join it to">
        {(
          [
            ["customer", "A customer"],
            ["product", "A product"],
          ] as const
        ).map(([k, label]) => (
          <button
            key={k}
            type="button"
            aria-pressed={kind === k}
            onClick={() => setKind(k)}
          >
            {label}
          </button>
        ))}
      </div>
      <Field label={kind === "customer" ? "Find a customer" : "Find a product"}>
        <input
          type="search"
          value={q}
          onChange={(e) => setQ(e.target.value)}
          autoFocus
          data-testid="voice-join-search"
        />
      </Field>
      <ErrorBox error={error} />
      {kind === "customer" && !sees ? (
        <p className="hint">Your role does not show customers. Ask who manages the business to join it, or join a product.</p>
      ) : kind === "customer" && !words ? (
        <p className="hint">Type a name to find them.</p>
      ) : found.length === 0 ? (
        <p className="hint">Nothing found.</p>
      ) : (
        <ul className="voice-join-list" aria-label="Found">
          {found.map((f) => (
            <li key={f.id}>
              <button
                type="button"
                className="switch-row"
                onClick={() => onPick({ kind, id: f.id, name: f.name })}
              >
                <span className="grow">
                  <span className="title">{f.name}</span>
                  {f.sub && <span className="sub">{f.sub}</span>}
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
      <div className="row-actions">
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

/** Make it into something (§25.2): a debt, a task or a reminder, its
 * words put as they should be read. The note stays. */
function MakeModal({
  note,
  onClose,
  onMake,
}: {
  note: VoiceCommand;
  onClose: () => void;
  onMake: (w: string) => void;
}) {
  const [what, setWhat] = useState<"debt" | "task" | "reminder">("debt");
  const [w, setW] = useState(voiceMakeStart("debt", note));
  const lacks = voiceMakeLacks(w);
  const box = useRef<HTMLTextAreaElement>(null);
  const pick = (x: typeof what) => {
    setWhat(x);
    setW(voiceMakeStart(x, note));
  };
  // The cursor where the words are still to go.
  useEffect(() => {
    const el = box.current;
    if (!el) return;
    const at = voiceMakeLacks(el.value)?.at ?? el.value.length;
    el.focus();
    el.setSelectionRange(at, at);
  }, [what]);
  return (
    <Modal title="Make it into something" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (w.trim() && !lacks) onMake(w.trim());
        }}
      >
        <p className="hint">“{note.words}”</p>
        <div className="segmented" role="group" aria-label="Make it into">
          {(
            [
              ["debt", "A debt"],
              ["task", "A task"],
              ["reminder", "A reminder"],
            ] as const
          ).map(([k, label]) => (
            <button
              key={k}
              type="button"
              aria-pressed={what === k}
              onClick={() => pick(k)}
            >
              {label}
            </button>
          ))}
        </div>
        <Field
          label="Say it as I should read it"
          hint={lacks?.hint ?? "The note stays, joined to what it makes."}
        >
          <VoiceTextarea
            ref={box}
            rows={3}
            value={w}
            onChange={(e) => setW(e.target.value)}
            autoFocus
          />
        </Field>
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button
            type="submit"
            className="primary"
            disabled={!w.trim() || !!lacks}
          >
            Make it
          </button>
        </div>
      </form>
    </Modal>
  );
}

function WordsModal({
  words,
  onClose,
  onSave,
  title = "Change the words",
  label = "What was said",
  action = "Read it",
  hint,
}: {
  words: string;
  hint?: string;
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
        <Field
          label={label}
          hint={
            hint ??
            (action === "Read it" ? "Read again as you put them." : undefined)
          }
        >
          <VoiceTextarea
            rows={3}
            value={w}
            onChange={(e) => setW(e.target.value)}
            autoFocus
          />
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
  const save = (change: Partial<VoiceSettings>): Promise<boolean> => {
    if (!s) return Promise.resolve(false);
    const next = { ...s, ...change };
    return act.run(async () => {
      await put("/v1/voice/settings", {
        on: next.on,
        at_once: next.at_once,
        keep_days: next.keep_days,
        big_figure_kobo: next.big_figure_kobo,
        remind_evening: next.remind_evening !== false,
        bring_back: next.bring_back !== false,
        ...(next.customers ? { customers: { answer_at_once: next.customers.answer_at_once, keep_days: next.customers.keep_days } } : {}),
      });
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
              <Row
                icon="mic"
                title="Use your voice"
                sub={
                  <span className="sub">
                    {s.on && s.available === false
                      ? "Not heard here yet: the microphone shows once it can be"
                      : "The microphone in the side bar, for everyone but those who work only the order desk"}
                  </span>
                }
                testid="voice-on"
              >
                <label className="switch-line">
                  <input
                    type="checkbox"
                    checked={s.on}
                    disabled={!manages || act.busy}
                    onChange={(e) => void save({ on: e.target.checked })}
                  />
                  <span>Use your voice</span>
                </label>
              </Row>
              <Row
                icon="bolt"
                title="Record at once"
                sub={
                  <span className="sub">
                    Sales, stock, payments and orders without a tap. Paying
                    always asks.
                  </span>
                }
                testid="voice-at-once"
              >
                <label className="switch-line">
                  <input
                    type="checkbox"
                    checked={s.at_once}
                    disabled={!manages || !s.on || act.busy}
                    onChange={(e) => void save({ at_once: e.target.checked })}
                  />
                  <span>Record at once</span>
                </label>
              </Row>
              <Row
                icon="bell"
                title="Remind me in the evening"
                sub={
                  <span className="sub">
                    Once, after closing, only when I have a question. On or off
                    for everyone in the business
                  </span>
                }
                testid="voice-evening"
              >
                <label className="switch-line">
                  <input
                    type="checkbox"
                    checked={s.remind_evening !== false}
                    disabled={!manages || !s.on || act.busy}
                    onChange={(e) =>
                      void save({ remind_evening: e.target.checked })
                    }
                  />
                  <span>Remind me in the evening</span>
                </label>
              </Row>
              <Row
                icon="note"
                title="Bring notes back on their day"
                sub={
                  <span className="sub">
                    A note about a day shows on Today that morning
                  </span>
                }
                testid="voice-bring-back"
              >
                <label className="switch-line">
                  <input
                    type="checkbox"
                    checked={s.bring_back !== false}
                    disabled={!manages || !s.on || act.busy}
                    onChange={(e) =>
                      void save({ bring_back: e.target.checked })
                    }
                  />
                  <span>Bring notes back on their day</span>
                </label>
              </Row>
            </Items>
          </section>
          <TypingByVoice s={s} />
          <section aria-label="Hearing">
            <h2>Hearing</h2>
            <Items label="Hearing">
              <Item
                to="/settings/voice/names"
                icon="members"
                title="Names I listen for"
                sub="Your products and your team's first names, so I hear them right"
                testid="voice-names"
              />
              {s.can_languages && (
                <Item
                  to="/settings/voice/languages"
                  icon="chat"
                  title="Languages"
                  sub="What I hear, write and answer in, also in your chats"
                  testid="voice-languages"
                />
              )}
            </Items>
          </section>
          <section aria-label="Recordings">
            <h2>Recordings</h2>
            <Items label="Recordings">
              <Row
                icon="clock"
                title="Keep recordings"
                sub={
                  <span className="sub">
                    The words stay with the record as long as the record.
                  </span>
                }
              >
                <Field label="Keep recordings for">
                  <select
                    value={s.keep_days}
                    disabled={!manages || act.busy}
                    onChange={(e) =>
                      void save({ keep_days: Number(e.target.value) })
                    }
                  >
                    <option value={30}>30 days</option>
                    <option value={90}>90 days</option>
                    <option value={365}>A year</option>
                  </select>
                </Field>
              </Row>
              <Row
                icon="money"
                title="A big figure waits"
                side={
                  <span className="item-figure">
                    {s.big_figure_kobo == null
                      ? "Learnt"
                      : naira(s.big_figure_kobo)}
                  </span>
                }
                sub={
                  <span className="sub">
                    An amount over it is not recorded at once: it waits for a
                    tap. Learnt is ten times your usual sale, now{" "}
                    {naira(s.big_figure_learnt_kobo)}.
                  </span>
                }
                testid="voice-big-figure"
              >
                {manages && s.big_figure_kobo != null && (
                  <button
                    type="button"
                    className="small"
                    disabled={act.busy}
                    onClick={() => void save({ big_figure_kobo: null })}
                  >
                    Use the learnt figure
                  </button>
                )}
                {manages && own === null && (
                  <button
                    type="button"
                    className="small"
                    disabled={act.busy}
                    onClick={() =>
                      setOwn(
                        String(
                          Math.round(
                            (s.big_figure_kobo ?? s.big_figure_learnt_kobo) /
                              100,
                          ) || "",
                        ),
                      )
                    }
                  >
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
                  // What was typed stays until it is saved.
                  void save({ big_figure_kobo: Math.round(n * 100) }).then(
                    (ok) => ok && setOwn(null),
                  );
                }}
              >
                <Field label="A big figure waits over (₦)">
                  <input
                    inputMode="decimal"
                    value={own}
                    onChange={(e) => setOwn(e.target.value)}
                    autoFocus
                  />
                </Field>
                <div className="row-actions">
                  <button type="button" onClick={() => setOwn(null)}>
                    Cancel
                  </button>
                  <button
                    type="submit"
                    className="primary"
                    disabled={
                      act.busy || !(Number(own.replace(/[,\s₦]/g, "")) > 0)
                    }
                  >
                    Save
                  </button>
                </div>
              </form>
            )}
          </section>
          {s.customers && (
            <CustomersVoice
              s={s}
              c={s.customers}
              disabled={!manages || act.busy}
              onChange={(c) => void save({ customers: c })}
            />
          )}
          {s.month && <MonthSection month={s.month} />}
        </>
      )}
    </>
  );
}

/** Settings › Voice › Typing by voice (§11, §31 drawing 9): on or off for
 * this person, on this browser; what it hears, keeps and counts. */
function TypingByVoice({ s }: { s: VoiceSettings }) {
  const on = useVoiceTypeOn();
  const usable = s.on && s.available !== false;
  return (
    <section aria-label="Typing by voice" data-testid="voice-type">
      <h2>Typing by voice</h2>
      <Items label="Typing by voice">
        <Row
          icon="mic"
          title="In long boxes"
          sub={
            <span className="sub">
              {usable
                ? `${on ? "On" : "Off"} · comments, notes, descriptions, reasons and messages, for you on this browser`
                : "Off while voice is off for the business"}
            </span>
          }
          testid="voice-type-on"
        >
          <label className="switch-line">
            <input type="checkbox" checked={on} onChange={(e) => setVoiceTypeOn(e.target.checked)} />
            <span>Typing by voice</span>
          </label>
        </Row>
        <Row icon="chat" title="Language" sub={<span className="sub">As the app: English · Pidgin, Yorùbá, Hausa and Igbo in beta</span>} />
        <Row icon="lock" title="Kept" sub={<span className="sub">Only the words you keep in the box. The recording is not kept.</span>} />
        <Row
          icon="clock"
          title="Counted"
          sub={
            <span className="sub">
              In this month's voice minutes{s.month ? ` · ${voiceMonthWords(s.month)} used` : ""}
            </span>
          }
        />
      </Items>
      <p className="hint">Voice off for the business turns this off too.</p>
    </section>
  );
}

/** Settings › Voice › Customers' voice notes (§35, V7, drawing 4): kept
 * to play back for the business's keeping time, what customers are told
 * once, their own questions answered at once (on or off), everything else
 * to staff, and counted in the month's voice minutes. */
function CustomersVoice({ s, c, disabled, onChange }: { s: VoiceSettings; c: CustomerVoiceSettings; disabled: boolean; onChange: (c: CustomerVoiceSettings) => void }) {
  const days = c.keep_days || s.keep_days;
  return (
    <section aria-labelledby="voice-customers-head" data-testid="voice-customers">
      <h2 id="voice-customers-head">Customers’ voice notes</h2>
      <Items label="Customers’ voice notes">
        <Row
          icon="clock"
          title="Kept to play back"
          sub={<span className="sub">In the customer’s thread, for you to play back. Then the recording is deleted; the words stay.</span>}
          testid="voice-customers-kept"
        >
          <Field label="Keep customers’ voice notes for">
            <select value={days} disabled={disabled} onChange={(e) => onChange({ ...c, keep_days: Number(e.target.value) })}>
              <option value={30}>30 days</option>
              <option value={90}>90 days</option>
              <option value={365}>A year</option>
            </select>
          </Field>
        </Row>
        <Row
          icon="send"
          title="Customers are told"
          sub={<span className="sub">Once, the first time: “{voiceNotice("we", days)}”</span>}
          testid="voice-customers-told"
        />
        <Row
          icon="check"
          title="Their own questions answered at once"
          sub={
            <span className="sub">
              {s.on
                ? "What they owe, is my order ready, where is my delivery: from their own records only"
                : "Voice is off for the business, but the questions they type are still answered while this is on"}
            </span>
          }
          testid="voice-customers-answer"
        >
          <label className="switch-line">
            <input type="checkbox" checked={c.answer_at_once} disabled={disabled} onChange={(e) => onChange({ ...c, answer_at_once: e.target.checked })} />
            <span>Answer their own questions at once</span>
          </label>
        </Row>
        <Row icon="members" title="Everything else" sub={<span className="sub">Comes to you, in words, with Play. On your WhatsApp number, an order or a promise to pay said in one also waits for your tap.</span>} />
        <Row
          icon="activity"
          title="Counted"
          sub={<span className="sub">In this month’s voice minutes. Over them, a voice note is kept but not put in words.</span>}
        />
      </Items>
    </section>
  );
}

/** Settings › Voice › This month: for who manages the business (A4). */
function MonthSection({ month }: { month: VoiceMonth }) {
  return (
    <section aria-label="This month">
      <h2>This month</h2>
      <Items label="This month">
        <Row
          icon="mic"
          title="Minutes used"
          side={
            <span className="item-figure" data-testid="voice-minutes">
              {voiceMonthWords(month)}
            </span>
          }
          sub={
            <span className="sub">
              {month.commands === 1
                ? "1 voice note"
                : `${month.commands} voice notes`}{" "}
              · {month.people === 1 ? "1 person" : `${month.people} people`}
              {month.limit_minutes
                ? ` · your plan has ${month.limit_minutes} minutes a month`
                : ""}
            </span>
          }
        />
      </Items>
      {voiceMonthOver(month) && (
        <div className="notice warn" data-testid="voice-month-over">
          This month's voice is used up. What is said is still kept: play it and
          fill it in under Voice.
        </div>
      )}
    </section>
  );
}

/** The notes about one thing (§25.2): a customer, a product, a supplier or
 * someone on the team, newest first. Opened from a note's About, and from
 * an invoice's customer. */
export function VoiceAbout() {
  const [params] = useSearchParams();
  const about = params.get("about") ?? "";
  const name = params.get("name") || "this";
  const list = useLoad(
    () =>
      get<VoiceList>(
        `${VOICE_API}?limit=100&about=${encodeURIComponent(about)}`,
      ),
    [about],
  );
  const rows = list.data?.commands ?? [];
  return (
    <>
      <p className="crumbs">
        <Link to="/voice" aria-label="Back to Voice">
          Voice
        </Link>
      </p>
      <PageHeader
        title={`Notes about ${name}`}
        description={`Everything you said to Taskiem about ${name}, newest first.`}
      />
      <ErrorBox error={list.error} />
      {!list.data && !list.error && <Skeleton rows={3} />}
      {list.data && rows.length === 0 && (
        <EmptyState icon="note">Nothing said about {name} yet.</EmptyState>
      )}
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

/** Settings › Voice › Names I listen for (D16, §27): the names sent with
 * each recording so the speech service hears them right. No list of
 * customers' or suppliers' names is sent; a name said aloud is in the
 * recording. */
export function VoiceNamesPage() {
  const load = useLoad(() => get<VoiceNames>("/v1/voice/names"), []);
  const n = load.data;
  const chips = (names: string[], count: number) => (
    <ul className="voice-names">
      {names.map((x) => (
        <li key={x}>{x}</li>
      ))}
      {count > names.length && (
        <li className="more">+{count - names.length}</li>
      )}
    </ul>
  );
  return (
    <>
      <p className="crumbs">
        <Link to="/settings/voice" aria-label="Back to Voice settings">
          Voice
        </Link>
      </p>
      <PageHeader
        title="Names I listen for"
        description="Sent with each recording, so your products and your team are heard right. When there are many, only as many as fit are sent."
      />
      <ErrorBox error={load.error} />
      {!n && !load.error && <Skeleton rows={3} />}
      {n && (
        <>
          <section
            aria-label="Your products"
            data-testid="voice-names-products"
          >
            <h2>{`Your products · ${n.products_count}`}</h2>
            {n.products_count === 0 ? (
              <p className="hint">No products yet.</p>
            ) : (
              chips(n.products, n.products_count)
            )}
          </section>
          <section
            aria-label="Staff and riders"
            data-testid="voice-names-people"
          >
            <h2>{`Staff and riders, first names only · ${n.people_count}`}</h2>
            {n.people_count === 0 ? (
              <p className="hint">Nobody yet.</p>
            ) : (
              chips(n.people, n.people_count)
            )}
          </section>
          <section aria-label="Banks">
            <h2>Banks</h2>
            <p className="hint">
              For those who may pay from the business, the names of the banks
              people pay most are sent too, such as OPay, Moniepoint and GTBank.
            </p>
          </section>
          {n.school_words && (
            <section
              aria-label="School words"
              data-testid="voice-names-school"
            >
              <h2>
                School words · <span className="voice-names-sent">sent</span>
              </h2>
              {n.school_words.length === 0 ? (
                <p className="hint">No classes, subjects or fees yet.</p>
              ) : (
                chips(n.school_words, n.school_words.length)
              )}
            </section>
          )}
          {n.rider_words && (
            <section aria-label="For a rider" data-testid="voice-names-rider">
              <h2>
                For a rider · <span className="voice-names-sent">sent</span>
              </h2>
              {n.rider_words.length === 0 ? (
                <p className="hint">No deliveries held yet.</p>
              ) : (
                chips(n.rider_words, n.rider_words.length)
              )}
            </section>
          )}
          {(n.rider_words || n.customers_never_sent) && (
            <section
              aria-label="Customers’ names"
              data-testid="voice-names-customers"
            >
              <h2>Customers’ names</h2>
              <Items label="Customers’ names">
                <Row
                  icon="lock"
                  title="No list of them is sent"
                  sub={
                    <span className="sub">
                      Matched here, after the words come back, to the
                      deliveries you hold. A name you say aloud is in the
                      recording, which is sent
                    </span>
                  }
                />
                <Row
                  icon="tag"
                  title="References said as you say them"
                  sub={
                    <span className="sub">
                      “Q7R8”, “Q-seven-R-eight”, “the Yaba one”
                    </span>
                  }
                />
              </Items>
            </section>
          )}
          {n.students_never_sent && (
            <section
              aria-label="Students’ and families’ names"
              data-testid="voice-names-students"
            >
              <h2>Students’ and families’ names</h2>
              <Items label="Students’ and families’ names">
                <Row
                  icon="lock"
                  title="No list of them is sent"
                  sub={
                    <span className="sub">
                      Matched here, after the words come back: to the class
                      register for scores, to the school’s students for fees.
                      A name you say aloud is in the recording, which is sent
                    </span>
                  }
                />
                <Row
                  icon="members"
                  title="One I can’t place is asked"
                  sub={
                    <span className="sub">
                      “Chinedu”: not in SS 1 Science · Who is it?
                    </span>
                  }
                />
              </Items>
            </section>
          )}
          {n.students_never_sent && (
            <section aria-label="Scores" data-testid="voice-names-scores">
              <h2>Scores</h2>
              <Items label="Scores">
                <Row
                  icon="note"
                  title="Said as you say them"
                  sub={
                    <span className="sub">
                      “eight”, “seven and a half”, “ten over ten”, “absent”
                    </span>
                  }
                />
                <Row
                  icon="warn"
                  title="Over the column’s top mark is asked"
                  sub={
                    <span className="sub">
                      12 for a CA out of 10: 1.2, 10, or type it
                    </span>
                  }
                />
              </Items>
            </section>
          )}
          <section aria-label="What is not sent">
            <h2>What is not sent</h2>
            <Items label="What is not sent">
              <Row
                icon="lock"
                title="No list of them is sent"
                sub={
                  <span className="sub">
                    Customers' and suppliers' names are matched here, after
                    the words come back. A name you say aloud is in the
                    recording, which is sent
                  </span>
                }
              />
              <Row
                icon="money"
                title="Numbers"
                sub={
                  <span className="sub">
                    Said in words, written as figures: “forty-five thousand” is
                    ₦45,000
                  </span>
                }
              />
            </Items>
          </section>
        </>
      )}
    </>
  );
}

/** The languages Taskiem knows, as a person says them. */
const LANGUAGE_NAMES: Record<string, string> = {
  en: "English",
  pcm: "Pidgin",
  yo: "Yoruba",
  ha: "Hausa",
  ig: "Igbo",
};

interface LanguagesView {
  operator: string[];
  languages: string[];
  on: string[];
  default_language: string;
  voice_notes: boolean;
  voice_available: boolean;
  catalogues: { language: string; reviewed: boolean }[];
}

/** Settings › Voice › Hearing › Languages (voice.md §15, V3): each
 * language on or off with its state, and the one Taskiem answers in.
 * Voice notes follow Voice's own switch (no "on WhatsApp" switch of their
 * own, 23 December 2026). */
export function VoiceLanguagesPage() {
  const load = useLoad(() => get<LanguagesView>("/v1/languages"), []);
  const [saved, setSaved] = useState<LanguagesView | null>(null);
  const act = useAction();
  const l = saved ?? load.data;
  const save = (
    change: Partial<
      Pick<LanguagesView, "languages" | "default_language">
    >,
  ) => {
    if (!l) return;
    void act.run(async () => {
      const res = await put<LanguagesView>("/v1/languages", {
        languages: l.languages,
        default_language: l.default_language,
        ...change,
      });
      setSaved(res);
    }, "Saved");
  };
  const ready = (t: string) =>
    t === "en" ||
    (l?.catalogues ?? []).some((c) => c.language === t && c.reviewed);
  const state = (t: string) =>
    ready(t) ? "Ready" : t === "pcm" ? "Beta: a sale is recorded at once, as in English" : "Beta: more waits for you to check";
  return (
    <>
      <p className="crumbs">
        <Link to="/settings/voice" aria-label="Back to Voice settings">
          Voice
        </Link>
      </p>
      <PageHeader
        title="Languages"
        description="The languages I hear and answer in. In Yorùbá, Hausa and Igbo, more of what you say waits for you to check."
      />
      <ErrorBox error={load.error ?? act.error} />
      {!l && !load.error && <Skeleton rows={3} />}
      {l && (
        <>
          <section aria-label="Languages">
            <h2>Languages</h2>
            <Items label="Languages">
              {Object.entries(LANGUAGE_NAMES).map(([t, name]) => {
                const always = t === "en" || l.operator.includes(t);
                const on = l.languages.includes(t);
                return (
                  <Row
                    key={t}
                    icon="chat"
                    title={name}
                    sub={
                      <span className="sub">
                        {always ? `${state(t)} · Always on` : state(t)}
                      </span>
                    }
                    testid={`voice-language-${t}`}
                  >
                    {!always && (
                      <label className="switch-line">
                        <input
                          type="checkbox"
                          checked={on}
                          disabled={act.busy}
                          onChange={(e) =>
                            save({
                              languages: e.target.checked
                                ? [...l.languages, t]
                                : l.languages.filter((x) => x !== t),
                              ...(!e.target.checked && l.default_language === t
                                ? { default_language: "en" }
                                : {}),
                            })
                          }
                        />
                        <span>{name}</span>
                      </label>
                    )}
                  </Row>
                );
              })}
            </Items>
          </section>
          <section aria-label="Answers">
            <h2>Answers</h2>
            <Items label="Answers">
              <Row
                icon="reply"
                title="I answer in"
                sub={
                  <span className="sub">
                    Each person can still choose their own in their chat
                  </span>
                }
              >
                <select
                  aria-label="I answer in"
                  value={l.default_language}
                  disabled={act.busy}
                  onChange={(e) => save({ default_language: e.target.value })}
                >
                  {l.on.map((t) => (
                    <option key={t} value={t}>
                      {LANGUAGE_NAMES[t] ?? t}
                    </option>
                  ))}
                </select>
              </Row>
            </Items>
          </section>
        </>
      )}
    </>
  );
}
