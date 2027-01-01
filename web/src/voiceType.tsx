// The long box (docs/spec/voice.md §11, §31): a textarea that, when it is
// long (3 lines or more, or a limit of 200 or more), has a microphone in
// its corner. Tap it and say it: the box listens (up to five minutes), the
// words go in where the cursor is when you finish, and a quiet line offers
// Take it out. Nothing is kept but the words. Every long box on the pages
// uses it; chat composers do not (voice={false}).

import { forwardRef, useCallback, useContext, useEffect, useId, useImperativeHandle, useRef, useState, useSyncExternalStore, type RefObject, type TextareaHTMLAttributes } from "react";
import { uploadFile } from "./api";
import { Icon } from "./icons";
import { useLeaveWarning } from "./lib/leave";
import { micProblem } from "./lib/partRecorder";
import { voiceClock } from "./lib/voice";
import {
  NO_NETWORK,
  VOICE_TYPE_API,
  VOICE_TYPE_MAX_SECONDS,
  insertWords,
  overBy,
  overWords,
  subscribeVoiceType,
  takeOut,
  voiceTypeBox,
  voiceTypeOn,
  voiceTypeProblem,
  type Inserted,
  type VoiceTyped,
} from "./lib/voiceType";
import { FieldLabel } from "./ui";
import { useVoice } from "./voice";

export type VoiceTextareaProps = TextareaHTMLAttributes<HTMLTextAreaElement> & {
  /** false: no typing by voice here (chat composers). */
  voice?: boolean;
  /** How many characters over its limit the box is (0 within it), each
   * time that changes: a page's Save waits while it is over. */
  onOver?: (over: number) => void;
};

/** This person's own on or off for typing by voice. */
export const useVoiceTypeOn = () => useSyncExternalStore(subscribeVoiceType, voiceTypeOn, () => true);

/** The boxes listening or writing now, for useVoiceTypeBusy. */
const busyBoxes = new Set<string>();
const busyListeners = new Set<() => void>();
const tellBusy = () => busyListeners.forEach((fn) => fn());
const onBusyChange = (fn: () => void) => {
  busyListeners.add(fn);
  return () => {
    busyListeners.delete(fn);
  };
};

/** A box on the page is listening or writing the words down: its page
 * keeps Next (and Save, and moving to another box) waiting until the
 * words are in, so words already said are never lost. */
export const useVoiceTypeBusy = () => useSyncExternalStore(onBusyChange, () => busyBoxes.size > 0, () => false);

/** Asked before leaving a page while a box listens or writes. */
export const LEAVE_WORDS = "Your words are still being written. Leave anyway?";

/** Back (or Forward) while a box listens or writes asks first: on Cancel
 * the page's own address is put back and nothing moves, the box still
 * listening; on Leave the router goes as asked. Heard before the router's
 * own popstate listener (added when this module loads, before the app
 * mounts its router), so the router never sees a Back that was cancelled. */
let backGuard: { href: string; state: unknown } | null = null;
if (typeof window !== "undefined")
  window.addEventListener(
    "popstate",
    (e) => {
      const g = backGuard;
      if (!g || window.location.href === g.href) return;
      if (window.confirm(LEAVE_WORDS)) {
        backGuard = null;
        return;
      }
      e.stopImmediatePropagation();
      window.history.pushState(g.state, "", g.href);
    },
    true,
  );

function useBackWarning(on: boolean) {
  useEffect(() => {
    if (!on) return;
    const g = { href: window.location.href, state: window.history.state as unknown };
    backGuard = g;
    return () => {
      if (backGuard === g) backGuard = null;
    };
  }, [on]);
}

/** A finger or the mouse is down on the page. */
let pressing = false;
if (typeof window !== "undefined") {
  window.addEventListener("pointerdown", () => void (pressing = true), true);
  for (const e of ["pointerup", "pointercancel"]) window.addEventListener(e, () => void (pressing = false), true);
}

/** Runs then once the press that is on now has ended and its click landed;
 * at once when nothing is pressed. A line that goes from the page in the
 * middle of a press moves the button from under the finger. Gives back
 * what stops it. */
function afterPress(then: () => void): () => void {
  if (!pressing) {
    then();
    return () => {};
  }
  let t: ReturnType<typeof setTimeout> | undefined;
  const up = () => {
    t = setTimeout(then, 50);
  };
  for (const e of ["pointerup", "pointercancel"]) window.addEventListener(e, up, { once: true });
  return () => {
    clearTimeout(t);
    for (const e of ["pointerup", "pointercancel"]) window.removeEventListener(e, up);
  };
}

/** One box listens at a time: starting another stops the first. */
let listening: (() => void) | null = null;

const BARS = 24;

/** Records with the browser's microphone (webm/opus where it can), with
 * the sound's level for the bars. */
class TypeRecorder {
  private stream: MediaStream | null = null;
  private rec: MediaRecorder | null = null;
  private ctx: AudioContext | null = null;
  private an: AnalyserNode | null = null;
  private keep = false;
  /** Stopped (Cancel, Done, the box gone) before or after it started. */
  private stopped = false;
  constructor(private done: (f: File | null) => void) {}

  async start(): Promise<void> {
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
    // Stopped while the browser was asking for the microphone: it is let go
    // at once, and nothing is recorded.
    if (this.stopped) {
      stream.getTracks().forEach((t) => t.stop());
      return;
    }
    this.stream = stream;
    const chunks: Blob[] = [];
    let r: MediaRecorder;
    try {
      const type = ["audio/webm;codecs=opus", "audio/ogg;codecs=opus", "audio/mp4"].find((t) => MediaRecorder.isTypeSupported(t));
      r = new MediaRecorder(stream, type ? { mimeType: type } : undefined);
      r.ondataavailable = (e) => {
        if (e.data.size > 0) chunks.push(e.data);
      };
      r.onstop = () => {
        this.let();
        if (!this.keep || chunks.length === 0) return this.done(null);
        const mime = (r.mimeType || "audio/webm").split(";")[0] ?? "audio/webm";
        const ext = mime.includes("ogg") ? "ogg" : mime.includes("mp4") ? "m4a" : "webm";
        this.done(new File(chunks, `typed.${ext}`, { type: mime }));
      };
      r.start();
    } catch (e) {
      // The recorder could not start: the microphone is let go, never left
      // on with nothing recording (VF4).
      this.let();
      throw e;
    }
    this.rec = r;
    const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
    if (!AC) return;
    try {
      this.ctx = new AC();
      this.an = this.ctx.createAnalyser();
      this.an.fftSize = 512;
      this.ctx.createMediaStreamSource(stream).connect(this.an);
    } catch {
      this.an = null;
    }
  }

  level(): number {
    if (!this.an) return 0;
    const buf = new Float32Array(this.an.fftSize);
    this.an.getFloatTimeDomainData(buf);
    let sum = 0;
    for (const v of buf) sum += v * v;
    return Math.sqrt(sum / buf.length);
  }

  /** Stops: keep hands the recording on, else it is thrown away. Once:
   * a second stop (the five minutes up, then Done) does nothing. */
  stop(keep: boolean) {
    if (this.stopped) return;
    this.stopped = true;
    this.keep = keep;
    if (this.rec && this.rec.state !== "inactive") this.rec.stop();
    else {
      this.let();
      this.done(null);
    }
  }

  private let() {
    this.stream?.getTracks().forEach((t) => t.stop());
    this.stream = null;
    this.rec = null;
    void this.ctx?.close().catch(() => undefined);
    this.ctx = null;
    this.an = null;
  }
}

/** Sets a controlled textarea's value as typing does, so the page's own
 * onChange hears it. */
function typeInto(el: HTMLTextAreaElement, value: string) {
  const set = Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, "value")?.set;
  if (set) set.call(el, value);
  else el.value = value;
  el.dispatchEvent(new Event("input", { bubbles: true }));
}

type Mode = { at: "idle" } | { at: "listening"; secs: number } | { at: "writing" };

/** Where a box's Save is: its form, else its dialog, else its card. */
function saveScope(el: HTMLElement): HTMLElement | null {
  return el.closest("form") ?? el.closest<HTMLElement>('[role="dialog"]') ?? el.closest<HTMLElement>("section, .card");
}

/** A primary, submit or call-to-action button: what saves (never a box's
 * own buttons). */
const SAVES = 'button[type="submit"], input[type="submit"], button.primary, .button.primary, button.tk-cta';

/** While `on`, the box's form does not submit and its Save does nothing
 * (stopped before the page hears it); `stopped` says why to the person. */
function useWaitWhile(box: RefObject<HTMLTextAreaElement | null>, on: boolean, stopped: () => void) {
  const said = useRef(stopped);
  said.current = stopped;
  useEffect(() => {
    const el = box.current;
    if (!on || !el) return;
    const scope = saveScope(el);
    if (!scope) return;
    const form = el.form;
    const hold = (e: Event) => {
      e.preventDefault();
      e.stopPropagation();
      said.current();
    };
    const onSubmit = (e: Event) => {
      if (e.target === form) hold(e);
    };
    const onClick = (e: Event) => {
      const t = e.target instanceof Element ? e.target.closest(SAVES) : null;
      if (!t || !scope.contains(t) || t.closest(".vt")) return;
      // A button of another form (form="…") is not this box's Save.
      if (t instanceof HTMLButtonElement && t.form && form && t.form !== form) return;
      hold(e);
    };
    form?.addEventListener("submit", onSubmit, true);
    scope.addEventListener("click", onClick, true);
    return () => {
      form?.removeEventListener("submit", onSubmit, true);
      scope.removeEventListener("click", onClick, true);
    };
  }, [box, on]);
}

/** A textarea; a long one has the microphone for typing by voice. */
export const VoiceTextarea = forwardRef<HTMLTextAreaElement, VoiceTextareaProps>(function VoiceTextarea({ voice: allowed = true, className, onOver, ...props }, ref) {
  const v = useVoice();
  const own = useVoiceTypeOn();
  const labelId = useContext(FieldLabel);
  const id = useId();
  const box = useRef<HTMLTextAreaElement>(null);
  useImperativeHandle(ref, () => box.current as HTMLTextAreaElement);
  const [mode, setMode] = useState<Mode>({ at: "idle" });
  const [levels, setLevels] = useState<number[]>([]);
  const [problem, setProblem] = useState("");
  /** Said, but the network or the speech service failed: kept in this box
   * only, to send again or throw away. */
  const [kept, setKept] = useState<File | null>(null);
  const [ins, setIns] = useState<Inserted | null>(null);
  const [flash, setFlash] = useState(false);
  const [focused, setFocused] = useState(false);
  /** Stops the hint going, while it waits for a press to end (afterPress). */
  const left = useRef<(() => void) | null>(null);
  useEffect(() => () => left.current?.(), []);
  const rec = useRef<TypeRecorder | null>(null);
  const cursor = useRef<[number, number] | null>(null);
  const touched = useRef(false);
  const doneBtn = useRef<HTMLButtonElement>(null);
  const live = useRef(true);
  useEffect(() => {
    live.current = true;
    return () => {
      live.current = false;
      rec.current?.stop(false);
    };
  }, []);

  const value = typeof props.value === "string" ? props.value : String(props.value ?? "");
  const long = voiceTypeBox({ rows: props.rows, maxLength: props.maxLength });
  const shown = allowed && long && own && !!v?.on && !props.readOnly && !props.disabled;
  const over = overBy(value, props.maxLength);
  const canTakeOut = takeOut(value, ins) !== null;

  // Over the limit, a form waits as it would for typed words.
  useEffect(() => {
    box.current?.setCustomValidity(over > 0 ? overWords(over) : "");
  }, [over]);
  const busy = mode.at !== "idle";
  // Another box on the page listening or writing: this one's microphone
  // hides until it is done, one at a time, as on the phone (§32, VF5).
  const anyBusy = useVoiceTypeBusy();
  const othersBusy = anyBusy && !busy;
  // Told to the page, whose Save (or Next) waits.
  const overTold = useRef(onOver);
  overTold.current = onOver;
  useEffect(() => overTold.current?.(over), [over]);
  // Listening or writing: the page's Next and Save wait (useVoiceTypeBusy),
  // so words on their way are never thrown away by the box going.
  useEffect(() => {
    if (!busy) return;
    busyBoxes.add(id);
    tellBusy();
    return () => {
      busyBoxes.delete(id);
      tellBusy();
    };
  }, [busy, id]);
  // Leaving the page while the words are on their way asks first (a link
  // in the app, closing or reloading the tab), so they are never dropped
  // without a word.
  useLeaveWarning(busy, LEAVE_WORDS);
  useBackWarning(busy);
  // And whatever the page does: while the box is over its limit, or its
  // words are still coming, its form's submit and the Save beside it
  // (a primary or submit button in the same form or dialog) wait.
  useWaitWhile(box, over > 0 || busy, () => {
    if (over > 0) box.current?.focus();
  });

  // While listening: the clock, the sound, and five minutes at most.
  const secs = mode.at === "listening" ? mode.secs : 0;
  useEffect(() => {
    if (mode.at !== "listening") return;
    if (mode.secs >= VOICE_TYPE_MAX_SECONDS) {
      rec.current?.stop(true);
      return;
    }
    const t = setTimeout(() => setMode((m) => (m.at === "listening" ? { at: "listening", secs: m.secs + 1 } : m)), 1000);
    return () => clearTimeout(t);
  }, [mode]);
  useEffect(() => {
    if (mode.at !== "listening") return;
    const t = setInterval(() => {
      const l = rec.current?.level() ?? 0;
      setLevels((ls) => [...ls.slice(-(BARS - 1)), l]);
    }, 120);
    return () => clearInterval(t);
  }, [mode.at]);
  useEffect(() => {
    if (mode.at === "listening") doneBtn.current?.focus();
  }, [mode.at]);
  useEffect(() => {
    if (!flash) return;
    const t = setTimeout(() => setFlash(false), 2400);
    return () => clearTimeout(t);
  }, [flash]);

  const put = useCallback(
    (words: string) => {
      const el = box.current;
      if (!el) return;
      const [s, e] = cursor.current ?? [el.value.length, el.value.length];
      // The server's words as they come: it has made the spoken marks
      // (engine/voice), and its own punctuation is not touched again.
      const r = insertWords(el.value, s, e, words);
      typeInto(el, r.value);
      setIns(r.inserted);
      setFlash(true);
      requestAnimationFrame(() => {
        el.focus();
        el.setSelectionRange(r.inserted.to, r.inserted.to);
      });
    },
    [],
  );

  const heard = useCallback(
    async (file: File | null) => {
      if (listening === stopHere.current) listening = null;
      if (!live.current) return;
      if (!file) {
        setMode({ at: "idle" });
        requestAnimationFrame(() => box.current?.focus());
        return;
      }
      setMode({ at: "writing" });
      setKept(null);
      try {
        const r = await uploadFile<VoiceTyped>(VOICE_TYPE_API, file);
        if (!live.current) return;
        setMode({ at: "idle" });
        if (!r.text?.trim()) setProblem("Nothing heard: try again closer to the microphone.");
        else put(r.text);
      } catch (e) {
        if (!live.current) return;
        const p = voiceTypeProblem(e);
        setMode({ at: "idle" });
        setProblem(p.text);
        if (p.again) setKept(file);
        if (p.off) v?.refresh();
        requestAnimationFrame(() => box.current?.focus());
      }
    },
    [put, v],
  );

  const stopHere = useRef<() => void>(() => undefined);
  // Another box's microphone started: this one's words, said so far, go
  // into this box, never thrown away (VF5 vf-type-two).
  stopHere.current = () => rec.current?.stop(true);

  /** The recording kept, sent again: its words go in where the cursor is
   * now. */
  const again = () => {
    if (!kept) return;
    const el = box.current;
    cursor.current = el && touched.current ? [el.selectionStart, el.selectionEnd] : null;
    setProblem("");
    void heard(kept);
  };

  const start = async () => {
    setProblem("");
    if (typeof navigator !== "undefined" && navigator.onLine === false) {
      setProblem(NO_NETWORK);
      return;
    }
    const el = box.current;
    cursor.current = el && touched.current ? [el.selectionStart, el.selectionEnd] : null;
    listening?.();
    setKept(null);
    const r = new TypeRecorder((f) => {
      rec.current = null;
      void heard(f);
    });
    rec.current = r;
    setLevels([]);
    setMode({ at: "listening", secs: 0 });
    listening = stopHere.current;
    try {
      await r.start();
    } catch (e) {
      rec.current = null;
      if (listening === stopHere.current) listening = null;
      if (!live.current) return;
      setMode({ at: "idle" });
      setProblem(micProblem(e).message);
    }
  };

  const takeItOut = () => {
    const el = box.current;
    const next = takeOut(value, ins);
    if (!el || next === null || !ins) return;
    typeInto(el, next);
    setIns(null);
    // What the words replaced is back, selected as it was.
    requestAnimationFrame(() => {
      el.focus();
      el.setSelectionRange(ins.from, ins.from + (ins.replaced?.length ?? 0));
    });
  };

  const named = props["aria-label"] || props["aria-labelledby"] ? {} : labelId ? { "aria-labelledby": labelId } : {};
  const notes = [over > 0 && `${id}-over`, props["aria-describedby"]].filter(Boolean).join(" ") || undefined;
  const classes = ["vt", shown && "vt-mic-on", busy && "vt-busy", over > 0 && "vt-over", flash && "vt-flash"].filter(Boolean).join(" ");
  return (
    <span className={classes} data-voice-type={shown ? "on" : undefined}>
      <span className="vt-box">
        <textarea
          {...named}
          {...props}
          ref={box}
          className={className}
          hidden={busy}
          aria-invalid={over > 0 ? true : props["aria-invalid"]}
          aria-describedby={notes}
          onFocus={(e) => {
            left.current?.();
            setFocused(true);
            props.onFocus?.(e);
          }}
          onBlur={(e) => {
            left.current?.();
            left.current = afterPress(() => setFocused(false));
            props.onBlur?.(e);
          }}
          onSelect={(e) => {
            touched.current = true;
            props.onSelect?.(e);
          }}
          onChange={(e) => {
            touched.current = true;
            if (problem && !kept) setProblem("");
            props.onChange?.(e);
          }}
        />
        {shown && !busy && !othersBusy && (
          <button
            type="button"
            className="vt-mic"
            aria-label="Type by voice"
            title="Tap the microphone and say it. “Full stop”, “comma” and “new line” are made the marks: pause after “new line”."
            // The box keeps its focus (and its hint) while pressed: else the
            // hint goes on the press, a centred dialog moves up under the
            // finger, and the tap lands beside the microphone.
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => void start()}
            data-testid="voice-type-mic"
          >
            <Icon name="mic" />
          </button>
        )}
        {mode.at === "listening" && (
          <span
            className="vt-listen"
            data-testid="voice-type-listening"
            onKeyDown={(e) => {
              if (e.key !== "Escape") return;
              e.preventDefault();
              e.stopPropagation();
              rec.current?.stop(false);
            }}
          >
            <span className="vt-listen-words" role="status">
              Listening… the words go in when you finish.
            </span>
            <span className="vt-listen-row">
              <span className="vt-dot" aria-hidden="true" />
              <span className="vt-bars" aria-hidden="true">
                {Array.from({ length: BARS }, (_, i) => {
                  const l = levels[levels.length - BARS + i] ?? 0;
                  return <span key={i} style={{ height: `${Math.round(4 + Math.min(1, l * 8) * 16)}px` }} />;
                })}
              </span>
              <span className="vt-time" data-testid="voice-type-time">
                {voiceClock(secs)} / {voiceClock(VOICE_TYPE_MAX_SECONDS)}
              </span>
              <button type="button" className="link vt-cancel" onClick={() => rec.current?.stop(false)}>
                Cancel
              </button>
              <button ref={doneBtn} type="button" className="primary vt-done" onClick={() => rec.current?.stop(true)}>
                <Icon name="tick" />
                Done
              </button>
            </span>
          </span>
        )}
        {mode.at === "writing" && (
          <span className="vt-listen vt-writing" data-testid="voice-type-writing">
            <span className="vt-listen-words" role="status">
              Writing it down…
            </span>
          </span>
        )}
      </span>
      {mode.at === "listening" && <span className="vt-note hint">Up to five minutes. Nothing is kept but the words.</span>}
      {shown && !busy && focused && !value && !problem && (
        <span className="vt-note hint">Tap the microphone and say it. “Full stop”, “comma” and “new line” are made the marks: pause after “new line”.</span>
      )}
      {over > 0 && (
        <span className="vt-note vt-over-words" id={`${id}-over`} data-testid="voice-type-over">
          {overWords(over)}
        </span>
      )}
      {problem && (
        <span className="vt-note vt-problem" role="alert" data-testid="voice-type-problem">
          {problem}
        </span>
      )}
      {kept && !busy && (
        <span className="vt-typed" data-testid="voice-type-kept">
          <button type="button" className="link" onClick={again}>
            Try again
          </button>
          <button
            type="button"
            className="link"
            onClick={() => {
              setKept(null);
              setProblem("");
            }}
          >
            Throw it away
          </button>
        </span>
      )}
      {canTakeOut && !busy && (
        <span className="vt-typed" role="status" data-testid="voice-type-typed">
          <span>Typed by voice</span>
          <button type="button" className="link" onClick={takeItOut}>
            Take it out
          </button>
        </span>
      )}
    </span>
  );
});
