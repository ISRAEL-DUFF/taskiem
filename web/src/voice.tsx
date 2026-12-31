// Talking to Taskiem from the web (docs/spec/voice.md §8): the microphone
// in the side bar's foot (and the top bar on a phone), on every page of a
// business where voice is on and can be heard. Hold it and speak, or tap
// it, speak and tap Done (or the microphone again; a short quiet after
// speaking ends it too); what was said is sent in order and read for the
// business it was said in, and what became of it comes back as quiet
// lines with where to see it, and Undo for what was recorded.

import { createContext, lazy, Suspense, useCallback, useContext, useEffect, useRef, useState, type ReactNode } from "react";
import { Link, useLocation } from "react-router-dom";
import { ApiError, get, post, upload } from "./api";
import { addLeaveCheck, useAuth } from "./auth";
import { Icon } from "./icons";
import {
  VOICE_API,
  VOICE_JUST_SAID_MS,
  VOICE_MAX_SECONDS,
  voiceClock,
  voiceLinesFor,
  voiceMicShown,
  voicePayOpens,
  voiceDoneWords,
  voiceUndoBody,
  voiceUndoWords,
  withVoiceLines,
  voiceWhere,
  type VoiceCommand,
  type VoiceLine,
  type VoiceList,
  type VoiceSettings,
} from "./lib/voice";
import { VOICE_WAITING_MAX, VoiceQueue, type VoiceHere, type VoiceJob } from "./lib/voiceQueue";
import { browserVoiceStore } from "./lib/voiceStore";
import { setReadingHere } from "./readingParts";
import { wrongAsk } from "./lib/ridervoice";
import { useConfirm } from "./pages/ConfirmSheet";
import { useVoiceNote, type VoiceNote } from "./pages/VoiceNote";
import { Modal, errorText } from "./ui";

interface Voice {
  /** The microphone shows: voice is on and heard here, this browser can
   * record, and no PIN is asked on this page. */
  on: boolean;
  /** The business has voice off: nothing said is taken, in the chat
   * either. */
  off: boolean;
  note: VoiceNote;
  /** What waits to be sorted, for the side bar's count. */
  toSort: number;
  /** Recordings not yet with Taskiem, and sent ones still being read. */
  waiting: number;
  reading: number;
  /** Why Taskiem did not take the waiting ones yet, in its words ("" for
   * none, or the network). */
  why: string;
  /** Recordings read since the page opened (the list asks again). */
  heard: number;
  lines: VoiceLine[];
  closeLine: (id: string) => void;
  undoLine: (l: VoiceLine) => void;
  /** Wrong one? on a rider's step: asked sure, then the business is told. */
  wrongLine: (l: VoiceLine) => void;
  /** Asks again whether voice is on and how many wait to be sorted. */
  refresh: () => void;
  /** Whether a press may record now: false shows the first-time note, or
   * says 200 recordings already wait. */
  ready: () => boolean;
  /** Hides the microphone while a PIN is asked; returns what shows it again. */
  hide: () => () => void;
}

// The payment's dialog, loaded only when something is paid by voice.
const VoicePay = lazy(() => import("./pages/VoicePay").then((m) => ({ default: m.VoicePay })));

const Ctx = createContext<Voice | null>(null);

/** The voice state of the shell; null outside it (tests, the embed). */
export const useVoice = () => useContext(Ctx);

/** How long a quiet line that is not a problem stays. */
const LINE_MS = 8000;

/** The pages where a PIN is asked: no microphone there. */
const PIN_PAGE = /^\/payments\/(?!several(\/|$))[^/]+\/?$/;

// The queue outlives the shell: signed out by a 401, the recordings stay
// (and are sent once the person is back in the business they were said in).
const hooks: {
  here: () => VoiceHere | null;
  onRead: (cs: VoiceCommand[]) => void;
  onRefused: (job: VoiceJob, err: unknown) => void;
  onOther: () => void;
} = { here: () => null, onRead: () => undefined, onRefused: () => undefined, onOther: () => undefined };
let shared: VoiceQueue | null = null;
function theQueue(): VoiceQueue {
  if (shared) return shared;
  shared = new VoiceQueue({
    send: (form) => upload(VOICE_API, form),
    read: (ids) => get<VoiceList>(`${VOICE_API}?ids=${ids.join(",")}`).then((r) => r.commands),
    parts: (first) => get<VoiceList>(`${VOICE_API}?parts_of=${first}`).then((r) => r.commands),
    onRead: (cs) => hooks.onRead(cs),
    onRefused: (job, err) => hooks.onRefused(job, err),
    // How long it took, for Taskiem's own page of it (numbers only). Lost
    // when it cannot go: nothing waits for it.
    onShown: (id, sent_ms, shown_ms) => void post(`${VOICE_API}/${id}/shown`, { sent_ms, shown_ms }).catch(() => undefined),
    onOtherBusiness: () => hooks.onOther(),
    here: () => hooks.here(),
    store: browserVoiceStore(),
  });
  void shared.load();
  return shared;
}

const introKey = (user: string) => `taskiem-voice-intro:${user}`;
const introSeenHere = new Set<string>();
function introSeen(user: string): boolean {
  if (introSeenHere.has(user)) return true;
  try {
    return localStorage.getItem(introKey(user)) === "1";
  } catch {
    return false;
  }
}
function markIntroSeen(user: string) {
  introSeenHere.add(user);
  try {
    localStorage.setItem(introKey(user), "1");
  } catch {
    // Kept for this page only.
  }
}

const recordings = (n: number) => (n === 1 ? "1 recording has" : `${n} recordings have`);

export function VoiceProvider({ children }: { children: ReactNode }) {
  const { me, can, refresh: refreshMe } = useAuth();
  const { pathname } = useLocation();
  const inBusiness = !!me?.user && !!me.tenant_id && !me.personal && me.tenant_kind !== "workflows";
  const user = me?.user?.id ?? "";
  const tenant = me?.tenant_id ?? "";
  const [settings, setSettings] = useState<VoiceSettings | null>(null);
  const [settingsTick, setSettingsTick] = useState(0);
  const [toSort, setToSort] = useState(0);
  const [lines, setLines] = useState<VoiceLine[]>([]);
  const [heard, setHeard] = useState(0);
  const [hiders, setHiders] = useState(0);
  const [intro, setIntro] = useState(false);
  const [, setTick] = useState(0);
  const { confirm, node } = useConfirm();
  const where = useRef(pathname);
  where.current = pathname;
  const queue = theQueue();
  // Once the person agreed to leave, the browser does not ask again.
  const leaving = useRef(false);
  // Leaving agreed to (signing out, switching): the tab's close is not
  // asked about. Only for a moment (VF4): a switch that does not happen
  // (refused, a proof not given) or one done in the page leaves the
  // warning on as before.
  const leftNow = useCallback(() => {
    leaving.current = true;
    setTimeout(() => {
      leaving.current = false;
    }, 10_000);
  }, []);
  // A recording under way, for the tab's close (set below, with the note).
  const recording = useRef(false);
  // Throws away a recording under way (set below, with the note).
  const discardRef = useRef<() => void>(() => undefined);

  const countToSort = useCallback(() => {
    if (!inBusiness) return;
    get<VoiceList>(`${VOICE_API}?tab=to_sort&limit=1`).then(
      (r) => setToSort(r.to_sort),
      () => undefined,
    );
  }, [inBusiness]);
  const refresh = useCallback(() => {
    setSettingsTick((n) => n + 1);
    countToSort();
  }, [countToSort]);

  // Whether voice is on and heard here, asked again on each page (an owner
  // may have just turned it on) and when Settings › Voice saves.
  useEffect(() => {
    if (!inBusiness) return setSettings(null);
    let live = true;
    get<VoiceSettings>("/v1/voice/settings").then(
      (s) => live && setSettings(s),
      () => live && setSettings(null),
    );
    return () => {
      live = false;
    };
  }, [inBusiness, tenant, pathname, settingsTick]);
  const settingsOn = voiceMicShown(settings);
  useEffect(() => {
    if (settingsOn) countToSort();
  }, [settingsOn, pathname, countToSort]);

  const addLines = useCallback((add: VoiceLine[]) => setLines((ls) => withVoiceLines(ls, add)), []);
  const errorLine = useCallback(
    (id: string, text: string) => addLines([{ id, text, error: true, at: Date.now() }]),
    [addLines],
  );

  // A payment just said opens its dialog by itself (§38): the last thing
  // said, within half a minute, the person still on the page they said it
  // on, with nothing open, nothing being typed and not talking again.
  // Otherwise its quiet line.
  const [paying, setPaying] = useState<VoiceCommand>();
  // Another business, or signed out: not this one's payment any more.
  useEffect(() => setPaying(undefined), [user, tenant]);
  const lastSaid = useRef<{ id: string; path: string; at: number } | null>(null);
  const paysNow = useRef<(c: VoiceCommand) => boolean>(() => false);
  paysNow.current = (c) => {
    const l = lastSaid.current;
    const typing = document.activeElement instanceof HTMLElement && document.activeElement.matches("input, textarea, select, [contenteditable]");
    return (
      can("money.pay") &&
      voicePayOpens(c) &&
      l?.id === c.id &&
      l.path === where.current &&
      Date.now() - l.at <= VOICE_JUST_SAID_MS &&
      document.visibilityState === "visible" &&
      !recording.current &&
      !typing &&
      !document.querySelector('[aria-modal="true"]')
    );
  };
  // Gone elsewhere, or to another tab: not there any more.
  useEffect(() => {
    lastSaid.current = null;
    const away = () => {
      if (document.visibilityState === "visible") return;
      lastSaid.current = null;
      queue.untime();
    };
    document.addEventListener("visibilitychange", away);
    return () => document.removeEventListener("visibilitychange", away);
  }, [pathname, queue]);

  // What the queue sends and tells goes to this person in this business.
  const countRef = useRef(countToSort);
  countRef.current = countToSort;
  useEffect(() => {
    const here: VoiceHere | null = inBusiness && user && tenant ? { tenant_id: tenant, user_id: user } : null;
    hooks.here = () => here;
    // Scores read aloud wait for the same person in the same business.
    setReadingHere(here);
    hooks.onRead = (cs) => {
      const [c] = cs;
      if (c && cs.length === 1 && paysNow.current(c)) setPaying(c);
      else addLines(voiceLinesFor(cs, Date.now()));
      setHeard((n) => n + 1);
      countRef.current();
    };
    hooks.onRefused = (job, err) => errorLine(job.id, `Not sent: ${errorText(err)}`);
    hooks.onOther = () => void refreshMe();
    void queue.pump();
    if (queue.reading > 0) void queue.follow();
    return () => {
      hooks.here = () => null;
      setReadingHere(null);
      hooks.onRead = () => undefined;
      hooks.onRefused = () => undefined;
      hooks.onOther = () => undefined;
    };
  }, [queue, inBusiness, user, tenant, addLines, errorLine, refreshMe]);
  useEffect(() => queue.subscribe(() => setTick((n) => n + 1)), [queue]);

  // Signing out, or switching business, with recordings not yet sent asks
  // first; a switch keeps them for this business, never sends them to
  // the other one.
  useEffect(
    () =>
      addLeaveCheck(async (why) => {
        if (why === "sign-out") {
          // A recording still being said counts: it is thrown away, never
          // kept on this computer for the next sign-in.
          const live = recording.current;
          const n = queue.waitingFor(user).length + (live ? 1 : 0);
          if (n === 0) return true;
          const yes = await confirm({
            title: `${recordings(n)} not been sent. Sign out anyway?`,
            body: n === 1 ? "It is deleted from this computer when you sign out." : "They are deleted from this computer when you sign out.",
            ok: "Sign out",
            danger: true,
          });
          if (yes) {
            leftNow();
            discardRef.current();
            queue.forget(user);
          }
          return yes;
        }
        const jobs = queue.waiting;
        if (jobs.length === 0) return true;
        const kept = queue.allKept(jobs);
        const yes = await confirm({
          title: `${recordings(jobs.length)} not been sent`,
          body: kept
            ? "They wait on this computer and are sent when you open this business again. They are never sent to another business."
            : "This browser cannot keep them: they are lost if you switch now. They are never sent to another business.",
          ok: "Switch anyway",
          danger: !kept,
        });
        if (yes) leftNow();
        return yes;
      }),
    [queue, user, confirm],
  );

  // A recording this browser could not keep is lost if the tab closes, as
  // is one still being said: the browser asks first.
  useEffect(() => {
    const ask = (e: BeforeUnloadEvent) => {
      const waiting = queue.waiting;
      if (leaving.current) return;
      if (!recording.current && (waiting.length === 0 || queue.allKept(waiting))) return;
      e.preventDefault();
      e.returnValue = "";
    };
    window.addEventListener("beforeunload", ask);
    return () => window.removeEventListener("beforeunload", ask);
  }, [queue]);

  // The network back: what waits goes now, not after the wait (VF4).
  useEffect(() => {
    const back = () => queue.wake();
    window.addEventListener("online", back);
    return () => window.removeEventListener("online", back);
  }, [queue]);

  // A line that is not a problem goes after a while; a problem stays
  // until it is closed.
  useEffect(() => {
    const going = lines.filter((l) => !l.error);
    if (going.length === 0) return;
    const next = Math.min(...going.map((l) => l.at)) + LINE_MS - Date.now();
    const t = setTimeout(() => setLines((ls) => ls.filter((l) => l.error || Date.now() - l.at < LINE_MS)), Math.max(0, next));
    return () => clearTimeout(t);
  }, [lines]);

  // Where it was said, who by and when: as the recording starts, so a
  // rider's step is the page it was said on (VF4), and one that ends after
  // the session did (VF3) is still theirs.
  const startedAs = useRef<{ where: string; path: string; here: VoiceHere | null; at: Date } | null>(null);
  const note = useVoiceNote(
    (file, _send, secs) => {
      void _send;
      const s = startedAs.current;
      startedAs.current = null;
      const job = queue.add(file, s?.where ?? voiceWhere(where.current), secs, file.name, { here: s?.here, at: s?.at });
      lastSaid.current = job && s?.path === where.current ? { id: job.id, path: where.current, at: Date.now() } : null;
      if (!job)
        errorLine("full", `Connect first: ${VOICE_WAITING_MAX} recordings are waiting`);
    },
    (e) => errorLine("microphone", errorText(e)),
    {
      maxSecs: VOICE_MAX_SECONDS,
      quietStop: true,
      onStart: () => {
        startedAs.current = { where: voiceWhere(where.current), path: where.current, here: hooks.here(), at: new Date() };
      },
      keepOnUnmount: true,
    },
  );

  recording.current = note.secs !== undefined;
  discardRef.current = note.discard;

  const undoLine = (l: VoiceLine) => {
    const u = l.undo;
    if (!u) return;
    void (async () => {
      if (!(await confirm({ title: `${voiceUndoWords(u)}?`, body: voiceUndoBody(u), ok: "Undo", danger: true }))) return;
      try {
        const res = await post<VoiceCommand>(`${VOICE_API}/${u.id}/undo`, {});
        addLines([{ id: l.id, text: voiceDoneWords(res), link: { to: `/voice/${res.id}`, text: "See it" }, at: Date.now() }]);
        countToSort();
      } catch (e) {
        // Pressed twice, or undone somewhere else: it is undone.
        const c = e instanceof ApiError && e.status === 409 ? await get<VoiceList>(`${VOICE_API}?ids=${u.id}`).then((r) => r.commands[0], () => undefined) : undefined;
        if (c?.state === "undone") {
          addLines([{ id: l.id, text: "Already undone", link: { to: `/voice/${u.id}`, text: "See it" }, at: Date.now() }]);
          return;
        }
        addLines([{ id: l.id, text: `Not undone: ${errorText(e)}`, link: { to: `/voice/${u.id}`, text: "See it" }, error: true, at: Date.now() }]);
      }
    })();
  };

  const wrongLine = (l: VoiceLine) => {
    const w = l.wrong;
    if (!w) return;
    void (async () => {
      if (!(await confirm(wrongAsk(w)))) return;
      try {
        const res = await post<VoiceCommand>(`${VOICE_API}/${w.id}/wrong`, {});
        addLines([{ id: l.id, text: res.line || `${w.business} was told`, link: l.link, at: Date.now() }]);
      } catch (e) {
        addLines([{ ...l, text: `Not sent: ${errorText(e)}`, error: true, at: Date.now() }]);
      }
    })();
  };

  const hide = useCallback(() => {
    setHiders((n) => n + 1);
    return () => setHiders((n) => n - 1);
  }, []);

  const waiting = queue.waiting.length;
  const value: Voice = {
    on: inBusiness && settingsOn && note.can && hiders === 0 && !PIN_PAGE.test(pathname),
    off: inBusiness && !!settings && !settingsOn,
    note,
    toSort,
    waiting,
    reading: queue.reading,
    why: queue.why,
    heard,
    lines,
    closeLine: (id) => setLines((ls) => ls.filter((l) => l.id !== id)),
    undoLine,
    wrongLine,
    refresh,
    ready: () => {
      if (intro) return false;
      if (user && !introSeen(user)) {
        setIntro(true);
        return false;
      }
      if (queue.waitingFor(user).length >= VOICE_WAITING_MAX) {
        errorLine("full", `Connect first: ${VOICE_WAITING_MAX} recordings are waiting`);
        return false;
      }
      return true;
    },
    hide,
  };
  const closeIntro = (go: boolean) => {
    markIntroSeen(user);
    setIntro(false);
    if (go) void note.start();
  };
  return (
    <Ctx.Provider value={value}>
      {children}
      {intro && <VoiceIntro onClose={closeIntro} />}
      {paying && (
        <Suspense fallback={null}>
          <VoicePay
            key={paying.id}
            command={paying}
            onClose={() => {
              setPaying(undefined);
              setHeard((n) => n + 1);
              countToSort();
            }}
          />
        </Suspense>
      )}
      {node}
    </Ctx.Provider>
  );
}

/** The first-time note (voice.md §17, the phone's drawing 4): what voice
 * does, and what is kept and where it goes. */
function VoiceIntro({ onClose }: { onClose: (go: boolean) => void }) {
  const said: [Parameters<typeof Icon>[0]["name"], string][] = [
    ["note", "Say “note” or just say it: what isn’t a sale or a payment, I keep as a note for you."],
    ["undo", "Most of what I record can be undone. A school payment can’t be undone here."],
    ["reply", "Paying, and a message you ask me to send, wait for your tap. But say a customer paid you, and they may get their receipt at once."],
    ["clock", "Your recording is kept for your business’s keeping time so you can play it back; you can delete it."],
    ["lock", "It is sent to a speech service outside Taskiem to be put in words."],
  ];
  return (
    <Modal title="I’m listening" onClose={() => onClose(false)}>
      <div className="voice-intro" data-testid="voice-intro">
        <p>
          Tell me your sales, stock and payments, or anything you want to remember, and keep going. I record what I can, keep your notes, and
          ask you when I’m not sure.
        </p>
        <ul className="voice-intro-lines">
          {said.map(([icon, words]) => (
            <li key={icon}>
              <Icon name={icon} />
              <span>{words}</span>
            </li>
          ))}
        </ul>
        <div className="row-actions">
          <button type="button" onClick={() => onClose(false)}>
            Not now
          </button>
          <button type="button" className="primary" onClick={() => onClose(true)}>
            Start talking
          </button>
        </div>
      </div>
    </Modal>
  );
}

/** Put on a page or sheet where a PIN is asked: no microphone while it shows. */
export function NoVoice() {
  const hide = useVoice()?.hide;
  useEffect(() => hide?.(), [hide]);
  return null;
}

/** The microphone: hold to speak, or tap, speak and tap Done (or tap it again). */
export function VoiceMic({ place }: { place: "nav" | "top" }) {
  const v = useVoice();
  if (!v?.on) return null;
  const { note } = v;
  const recording = note.secs !== undefined || note.holding;
  const press = {
    onPointerDown: (e: React.PointerEvent) => {
      if (e.button !== 0 || recording) return;
      e.preventDefault();
      if (!v.ready()) return;
      note.press(e.clientX);
    },
    onClick: () => {
      if (!recording && !v.ready()) return;
      note.toggle();
    },
    // A long press on a phone is a hold, not the browser's own menu.
    onContextMenu: (e: React.MouseEvent) => e.preventDefault(),
    "aria-label": recording ? "Stop and send what you said" : "Say it to Taskiem",
    title: recording ? "Tap to stop and send" : "Hold to speak, or tap, speak and tap Done",
  };
  if (place === "top")
    return (
      <button type="button" className="icon-button voice-mic" data-testid="voice-mic-top" {...press}>
        <Icon name="mic" />
      </button>
    );
  return (
    <div className="nav-voice">
      <button type="button" className="nav-toggle voice-say" data-testid="voice-mic" {...press}>
        <Icon name="mic" />
        {recording ? "Stop" : "Say it"}
      </button>
      <Link className="voice-list-link" to="/voice" aria-label={v.toSort > 0 ? `Voice, Taskiem has ${v.toSort} ${v.toSort === 1 ? "question" : "questions"}` : "Voice"}>
        <Icon name="inbox" />
        {v.toSort > 0 && <span className="count alert">{v.toSort}</span>}
      </Link>
    </div>
  );
}

/** While speaking: the time, Cancel and Done; after, the quiet lines. */
export function VoiceBar() {
  const v = useVoice();
  const stop = v?.note.stop;
  const holding = !!v?.note.holding;
  const recording = !!v && (v.note.secs !== undefined || holding);
  const tapping = recording && !holding;
  const done = useRef<HTMLButtonElement>(null);
  const back = useRef<HTMLElement | null>(null);
  useEffect(() => {
    if (!recording || !stop) return;
    const esc = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || e.defaultPrevented) return;
      e.preventDefault();
      stop(false);
    };
    document.addEventListener("keydown", esc);
    return () => document.removeEventListener("keydown", esc);
  }, [recording, stop]);
  // The keyboard goes to Done while recording, and back after.
  useEffect(() => {
    if (tapping) {
      back.current ??= document.activeElement instanceof HTMLElement ? document.activeElement : null;
      done.current?.focus();
      return;
    }
    if (recording) return;
    const el = back.current;
    back.current = null;
    const lost = !document.activeElement || document.activeElement === document.body;
    if (el && el.isConnected && lost) el.focus();
  }, [tapping, recording]);
  if (!v) return null;
  const { note, lines } = v;
  if (recording)
    return (
      <section className="voice-bar" aria-label="Recording" data-testid="voice-listening">
        <span className="recording">
          <span className="dot" aria-hidden="true" />
          {/* Said once; the time is not read out each second. */}
          <span role="status">Listening</span> <span>{voiceClock(note.secs ?? 0)}</span>
          {note.holding && <span className="hint"> · let go to send</span>}
        </span>
        {!note.holding && (
          <span className="voice-bar-acts">
            <button type="button" className="small" onClick={() => note.stop(false)}>
              Cancel
            </button>
            <button ref={done} type="button" className="primary small" onClick={() => note.stop(true)}>
              Done
            </button>
          </span>
        )}
      </section>
    );
  const sending = v.waiting > 0 || v.reading > 0;
  if (lines.length === 0 && !sending) return null;
  return (
    <div className="voice-bar voice-lines" role="status">
      {lines.map((line) => (
        <div className="voice-line-row" key={line.id} data-testid="voice-line">
          <span className={line.error ? "voice-line danger" : "voice-line"}>{line.text}</span>
          <span className="voice-bar-acts">
            {line.undo && (
              <button type="button" className="small" onClick={() => v.undoLine(line)}>
                Undo
              </button>
            )}
            {line.wrong && (
              <button type="button" className="small" onClick={() => v.wrongLine(line)}>
                Wrong one?
              </button>
            )}
            {line.link && (
              <Link className="button small" to={line.link.to} onClick={() => v.closeLine(line.id)}>
                {line.link.text}
              </Link>
            )}
            <button type="button" className="toast-close" aria-label="Close" onClick={() => v.closeLine(line.id)}>
              ×
            </button>
          </span>
        </div>
      ))}
      {v.waiting > 0 && v.why ? (
        // Refused, not the network: the server's words, whatever else is
        // shown (VF4).
        <div className="voice-line-row" data-testid="voice-line">
          <span className="voice-line danger">{`Not sent yet: ${v.why}`}</span>
        </div>
      ) : (
        lines.length === 0 && (
          <div className="voice-line-row" data-testid="voice-line">
            <span className="voice-line hint">
              {v.waiting > 0 ? (v.waiting === 1 ? "Sending what you said…" : `Sending ${v.waiting} voice commands…`) : "Reading what you said…"}
            </span>
          </div>
        )
      )}
    </div>
  );
}
