// Talking to Taskiem from the web (docs/spec/voice.md §8): the microphone
// in the side bar's foot (and the top bar on a phone), on every page of a
// business where voice is on. Hold it and speak, or tap it, speak and tap
// Done; what was said is sent in order and read for the business, and
// what became of it comes back as a quiet line with where to see it.

import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { Link, useLocation } from "react-router-dom";
import { get, upload } from "./api";
import { useAuth } from "./auth";
import { Icon } from "./icons";
import { VOICE_API, voiceClock, voiceNotice, type VoiceCommand, type VoiceList, type VoiceSettings } from "./lib/voice";
import { VoiceQueue } from "./lib/voiceQueue";
import { useVoiceNote, type VoiceNote } from "./pages/VoiceNote";
import { errorText } from "./ui";

interface Line {
  id: string;
  text: string;
  link?: { to: string; text: string };
  error?: boolean;
}

interface Voice {
  /** Voice is on for this business and this browser can record. */
  on: boolean;
  note: VoiceNote;
  /** What waits to be sorted, for the side bar's count. */
  toSort: number;
  /** Recordings not yet with Taskiem, and sent ones still being read. */
  waiting: number;
  reading: number;
  line: Line | null;
  closeLine: () => void;
  /** Asks again how many wait to be sorted (after sorting one). */
  refresh: () => void;
}

const Ctx = createContext<Voice | null>(null);

/** The voice state of the shell; null outside it (tests, the embed). */
export const useVoice = () => useContext(Ctx);

/** How long a quiet line stays. */
const LINE_MS = 8000;

export function VoiceProvider({ children }: { children: ReactNode }) {
  const { me } = useAuth();
  const { pathname } = useLocation();
  const inBusiness = !!me?.user && !!me.tenant_id && !me.personal && me.tenant_kind !== "workflows";
  const [settingsOn, setSettingsOn] = useState(false);
  const [toSort, setToSort] = useState(0);
  const [line, setLine] = useState<Line | null>(null);
  const [, setTick] = useState(0);
  const where = useRef(pathname);
  where.current = pathname;

  const refresh = useCallback(() => {
    if (!inBusiness) return;
    get<VoiceList>(`${VOICE_API}?tab=to_sort&limit=1`).then(
      (r) => setToSort(r.to_sort),
      () => undefined,
    );
  }, [inBusiness]);

  // Whether voice is on, asked again on each page (an owner may have just
  // turned it on in Settings).
  useEffect(() => {
    if (!inBusiness) return setSettingsOn(false);
    let live = true;
    get<VoiceSettings>("/v1/voice/settings").then(
      (s) => live && setSettingsOn(s.on),
      () => live && setSettingsOn(false),
    );
    return () => {
      live = false;
    };
  }, [inBusiness, me?.tenant_id, pathname]);
  useEffect(() => {
    if (settingsOn) refresh();
  }, [settingsOn, pathname, refresh]);

  const again = useRef(refresh);
  again.current = refresh;
  const queue = useMemo(
    () =>
      new VoiceQueue({
        send: (form) => upload(VOICE_API, form),
        read: (ids) => get<VoiceList>(`${VOICE_API}?ids=${ids.join(",")}`).then((r) => r.commands),
        onRead: (c: VoiceCommand) => {
          const n = voiceNotice(c);
          setLine({ id: c.id, text: n.text, link: { to: `/voice/${c.id}`, text: n.linkText } });
          again.current();
        },
        onRefused: (job, err) => setLine({ id: job.id, text: `Not sent: ${errorText(err)}`, error: true }),
      }),
    // A new business starts a new queue; one already sent stays sent.
    [me?.tenant_id],
  );
  useEffect(() => queue.subscribe(() => setTick((n) => n + 1)), [queue]);

  // A recording not yet sent is lost if the tab closes: the browser asks first.
  useEffect(() => {
    const ask = (e: BeforeUnloadEvent) => {
      if (queue.waiting.length === 0) return;
      e.preventDefault();
      e.returnValue = "";
    };
    window.addEventListener("beforeunload", ask);
    return () => window.removeEventListener("beforeunload", ask);
  }, [queue]);

  useEffect(() => {
    if (!line || line.error) return;
    const t = setTimeout(() => setLine((l) => (l === line ? null : l)), LINE_MS);
    return () => clearTimeout(t);
  }, [line]);

  const note = useVoiceNote(
    (file, _send) => {
      void _send;
      queue.add(file, `web ${where.current}`, seconds.current, file.name);
    },
    (e) => setLine({ id: "microphone", text: errorText(e), error: true }),
  );
  // The length as the recording ended (secs is cleared as it stops).
  const seconds = useRef(0);
  if (note.secs !== undefined) seconds.current = note.secs;

  const value: Voice = {
    on: inBusiness && settingsOn && note.can,
    note,
    toSort,
    waiting: queue.waiting.length,
    reading: queue.reading,
    line,
    closeLine: () => setLine(null),
    refresh,
  };
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

/** The microphone: hold to speak, or tap, speak and tap Done. */
export function VoiceMic({ place }: { place: "nav" | "top" }) {
  const v = useVoice();
  if (!v?.on) return null;
  const { note } = v;
  const recording = note.secs !== undefined || note.holding;
  const press = {
    onPointerDown: (e: React.PointerEvent) => {
      if (e.button !== 0 || recording) return;
      e.preventDefault();
      note.press(e.clientX);
    },
    onClick: () => {
      if (!recording) note.click();
    },
    "aria-label": "Say it to Taskiem",
    title: "Hold to speak, or tap, speak and tap Done",
    disabled: recording,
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
        Say it
      </button>
      <Link className="voice-list-link" to="/voice" aria-label={v.toSort > 0 ? `Voice, Taskiem has ${v.toSort} ${v.toSort === 1 ? "question" : "questions"}` : "Voice"}>
        <Icon name="inbox" />
        {v.toSort > 0 && <span className="count alert">{v.toSort}</span>}
      </Link>
    </div>
  );
}

/** While speaking: the time, Cancel and Done; after, the quiet line. */
export function VoiceBar() {
  const v = useVoice();
  const stop = v?.note.stop;
  const recording = !!v && (v.note.secs !== undefined || v.note.holding);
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
  if (!v) return null;
  const { note, line } = v;
  if (recording)
    return (
      <div className="voice-bar" data-testid="voice-listening">
        <span className="recording" role="status">
          <span className="dot" aria-hidden="true" />
          Listening {voiceClock(note.secs ?? 0)}
          {note.holding && <span className="hint"> · let go to send</span>}
        </span>
        {!note.holding && (
          <span className="voice-bar-acts">
            <button type="button" className="small" onClick={() => note.stop(false)}>
              Cancel
            </button>
            <button type="button" className="primary small" onClick={() => note.stop(true)}>
              Done
            </button>
          </span>
        )}
      </div>
    );
  const sending = v.waiting > 0 || v.reading > 0;
  if (!line && !sending) return null;
  return (
    <div className="voice-bar" data-testid="voice-line" role="status">
      {line ? (
        <>
          <span className={line.error ? "voice-line danger" : "voice-line"}>{line.text}</span>
          <span className="voice-bar-acts">
            {line.link && (
              <Link className="button small" to={line.link.to} onClick={v.closeLine}>
                {line.link.text}
              </Link>
            )}
            <button type="button" className="toast-close" aria-label="Close" onClick={v.closeLine}>
              ×
            </button>
          </span>
        </>
      ) : (
        <span className="voice-line hint">{v.waiting > 0 ? (v.waiting === 1 ? "Sending what you said…" : `Sending ${v.waiting} voice commands…`) : "Reading what you said…"}</span>
      )}
    </div>
  );
}
