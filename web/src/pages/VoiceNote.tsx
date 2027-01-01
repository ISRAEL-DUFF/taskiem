import { useCallback, useEffect, useRef, useState } from "react";
import { Icon } from "../icons";

// Voice notes, as WhatsApp records them (business links L3, §5.5): hold
// the microphone to record, release to send, slide left to cancel; a tap
// (or the keyboard) records until Done or Cancel instead.

/** A chat's voice note may be this long (the server takes 5 minutes); a
 * voice command is shorter. */
const MAX_VOICE_SECONDS = 300;
/** A press shorter than this is a tap, not a hold. */
const HOLD_MS = 400;
/** Sliding this far left while holding cancels. */
const SLIDE_CANCEL_PX = 80;
/** Once speech was heard, this long quiet ends a tapped recording. */
const QUIET_MS = 2000;
/** Louder than this (0..1, the sound's level) is speech. */
const SPEECH_LEVEL = 0.04;

export const minsSecs = (s: number) =>
  `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;

export type VoiceNote = ReturnType<typeof useVoiceNote>;

export interface VoiceNoteOptions {
  /** The longest recording, in seconds: it ends by itself then. */
  maxSecs?: number;
  /** A tapped recording ends after a short quiet once speech was heard. */
  quietStop?: boolean;
  /** Told as the microphone starts recording (to take where and who it is
   * said by then, not when it ends). */
  onStart?: () => void;
  /** Leaving the page (the session ending takes it away) keeps what was
   * said, handed to onDone, rather than throwing it away (VF3). */
  keepOnUnmount?: boolean;
}

/** Why the microphone could not start, in words. */
function micProblem(e: unknown): Error {
  const name = (e as { name?: string } | null)?.name;
  return new Error(
    name === "NotAllowedError" || name === "SecurityError"
      ? "The microphone could not be used. Allow it for this page and try again."
      : name === "NotFoundError"
        ? "No microphone was found. Connect one and try again."
        : "The microphone is busy. Close what else is using it and try again.",
  );
}

/** Records a voice note with the browser's microphone: secs counts up
 * while recording; stop(true) hands the note to onDone (send: it was a
 * hold, released, and goes at once), stop(false) throws it away. holding
 * is a hold under way. Unavailable where the browser cannot record. One
 * recording at a time: a second tap while it starts does nothing. */
export function useVoiceNote(
  onDone: (f: File, send: boolean, secs: number) => void,
  onError: (e: unknown) => void,
  { maxSecs = MAX_VOICE_SECONDS, quietStop = false, onStart, keepOnUnmount = false }: VoiceNoteOptions = {},
) {
  const [secs, setSecs] = useState<number>();
  const [holding, setHolding] = useState(false);
  const rec = useRef<MediaRecorder | null>(null);
  const keep = useRef(false);
  const sendNow = useRef(false);
  const cancelled = useRef(false); // stopped before the microphone opened
  const starting = useRef(false);
  const held = useRef(false);
  const pressedAt = useRef(0);
  const releasedAt = useRef(0);
  const startedAt = useRef(0);
  const done = useRef(onDone);
  done.current = onDone;
  const failed = useRef(onError);
  failed.current = onError;
  const can =
    typeof window !== "undefined" &&
    typeof window.MediaRecorder !== "undefined" &&
    !!navigator.mediaDevices?.getUserMedia;
  const hold = (on: boolean) => {
    held.current = on;
    setHolding(on);
  };
  const stop = useCallback((keepIt: boolean, send = false) => {
    keep.current = keepIt;
    sendNow.current = send;
    held.current = false;
    setHolding(false);
    if (rec.current && rec.current.state !== "inactive") rec.current.stop();
    else cancelled.current = true;
  }, []);
  const keepOnLeave = useRef(keepOnUnmount);
  keepOnLeave.current = keepOnUnmount;
  // Thrown away on purpose (signing out): not kept when the page goes.
  const dropped = useRef(false);
  const discard = useCallback(() => {
    dropped.current = true;
    stop(false);
  }, [stop]);
  const started = useRef(onStart);
  started.current = onStart;
  useEffect(() => () => stop(keepOnLeave.current && !dropped.current), [stop]);
  useEffect(() => {
    if (secs === undefined) return;
    if (secs >= maxSecs) {
      // As long as it may be: what was said goes (a hold, at once).
      stop(true, held.current);
      return;
    }
    const t = setTimeout(() => setSecs((s) => (s ?? 0) + 1), 1000);
    return () => clearTimeout(t);
  }, [secs, stop, maxSecs]);
  const start = async () => {
    // One recorder at a time: a double tap starts one.
    if (starting.current || rec.current) return;
    starting.current = true;
    cancelled.current = false;
    let stream: MediaStream | null = null;
    let quiet: (() => void) | null = null;
    try {
      stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      if (cancelled.current) {
        stream.getTracks().forEach((t) => t.stop());
        return;
      }
      const type = [
        "audio/ogg;codecs=opus",
        "audio/webm;codecs=opus",
        "audio/mp4",
      ].find((t) => MediaRecorder.isTypeSupported(t));
      const r = new MediaRecorder(
        stream,
        type ? { mimeType: type } : undefined,
      );
      const chunks: Blob[] = [];
      const live = stream;
      r.ondataavailable = (e) => {
        if (e.data.size > 0) chunks.push(e.data);
      };
      r.onstop = () => {
        live.getTracks().forEach((t) => t.stop());
        quiet?.();
        setSecs(undefined);
        rec.current = null;
        if (!keep.current || chunks.length === 0) return;
        const mime = (r.mimeType || "audio/webm").split(";")[0] ?? "audio/webm";
        const ext = mime.includes("ogg")
          ? "ogg"
          : mime.includes("mp4")
            ? "m4a"
            : "webm";
        const length = Math.min(
          maxSecs,
          (Date.now() - startedAt.current) / 1000,
        );
        done.current(
          new File(chunks, `voice-note.${ext}`, { type: mime }),
          sendNow.current,
          length,
        );
      };
      keep.current = false;
      dropped.current = false;
      r.start();
      rec.current = r;
      startedAt.current = Date.now();
      started.current?.();
      setSecs(0);
      if (quietStop)
        quiet = listenForQuiet(live, () => !held.current && stop(true));
    } catch (e) {
      // Nothing left open: the microphone is let go.
      quiet?.();
      stream?.getTracks().forEach((t) => t.stop());
      rec.current = null;
      setSecs(undefined);
      hold(false);
      failed.current(micProblem(e));
    } finally {
      starting.current = false;
    }
  };
  /** A press on the microphone: recording starts; released after a hold
   * it is sent, slid left it is cancelled, released at once it is a tap
   * (Done or Cancel then). A press the browser takes back (a scroll, the
   * phone's own gesture) leaves it recording, as a tap. */
  const press = (x: number) => {
    pressedAt.current = Date.now();
    hold(true);
    void start();
    const move = (e: PointerEvent) => {
      if (x - e.clientX > SLIDE_CANCEL_PX) {
        off();
        stop(false);
      }
    };
    const up = () => {
      off();
      releasedAt.current = Date.now();
      if (Date.now() - pressedAt.current < HOLD_MS) hold(false);
      else stop(true, true);
    };
    const cancel = () => {
      off();
      releasedAt.current = Date.now();
      hold(false);
    };
    const off = () => {
      window.removeEventListener("pointermove", move);
      window.removeEventListener("pointerup", up);
      window.removeEventListener("pointercancel", cancel);
    };
    window.addEventListener("pointermove", move);
    window.addEventListener("pointerup", up);
    window.addEventListener("pointercancel", cancel);
  };
  /** A click that was not part of a press (the keyboard): a tap. */
  const click = () => {
    if (Date.now() - pressedAt.current < 1000) return;
    void start();
  };
  /** A tap on the microphone that is not the end of a press: starts a
   * recording, or ends (and keeps) the one under way. */
  const toggle = () => {
    if (Date.now() - releasedAt.current < 300) return;
    if (rec.current) stop(true);
    else void start();
  };
  return { can, secs, holding, start, stop, discard, press, click, toggle };
}

/** Calls quiet() once speech was heard and then nothing for a moment;
 * returns what stops listening. Nothing where the browser cannot listen. */
function listenForQuiet(stream: MediaStream, quiet: () => void): () => void {
  const AC =
    window.AudioContext ??
    (window as unknown as { webkitAudioContext?: typeof AudioContext })
      .webkitAudioContext;
  if (!AC) return () => undefined;
  let ctx: AudioContext;
  try {
    ctx = new AC();
  } catch {
    return () => undefined;
  }
  const an = ctx.createAnalyser();
  an.fftSize = 1024;
  try {
    ctx.createMediaStreamSource(stream).connect(an);
  } catch {
    void ctx.close().catch(() => undefined);
    return () => undefined;
  }
  const buf = new Float32Array(an.fftSize);
  let heard = false;
  let loudAt = Date.now();
  const t = setInterval(() => {
    an.getFloatTimeDomainData(buf);
    let sum = 0;
    for (const v of buf) sum += v * v;
    const level = Math.sqrt(sum / buf.length);
    const now = Date.now();
    if (level > SPEECH_LEVEL) {
      heard = true;
      loudAt = now;
    } else if (heard && now - loudAt > QUIET_MS) {
      heard = false;
      quiet();
    }
  }, 100);
  return () => {
    clearInterval(t);
    void ctx.close().catch(() => undefined);
  };
}

/** The microphone: hold to record, or tap. */
export function MicButton({
  voice,
  onStart,
}: {
  voice: VoiceNote;
  onStart?: () => void;
}) {
  return (
    <button
      type="button"
      className="icon-button primary"
      aria-label="Record a voice note"
      title="Hold to record, release to send. Tap to record and send when you are done."
      data-testid="chat-mic"
      onPointerDown={(e) => {
        if (e.button !== 0) return;
        e.preventDefault();
        onStart?.();
        voice.press(e.clientX);
      }}
      onClick={() => {
        onStart?.();
        voice.click();
      }}
    >
      <Icon name="mic" />
    </button>
  );
}

/** The composer while a voice note records: the time, and Cancel and
 * Done, or while held, how to send or cancel it. */
export function RecordingBar({ voice }: { voice: VoiceNote }) {
  const secs = voice.secs ?? 0;
  // Esc cancels the recording (and only that: the chat stays open).
  const { stop } = voice;
  useEffect(() => {
    const esc = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || e.defaultPrevented) return;
      e.preventDefault();
      stop(false);
    };
    document.addEventListener("keydown", esc);
    return () => document.removeEventListener("keydown", esc);
  }, [stop]);
  return (
    <div className="composer" data-testid="chat-recording">
      <span className="recording" role="status">
        <span className="dot" aria-hidden="true" />
        Recording {minsSecs(secs)}
        {voice.holding && (
          <span className="hint"> · release to send, slide left to cancel</span>
        )}
      </span>
      {!voice.holding && (
        <>
          <button
            type="button"
            className="small"
            onClick={() => voice.stop(false)}
          >
            Cancel<span className="sr-only"> the voice note</span>
          </button>
          <button
            type="button"
            className="primary"
            onClick={() => voice.stop(true)}
          >
            Done
          </button>
        </>
      )}
    </div>
  );
}
