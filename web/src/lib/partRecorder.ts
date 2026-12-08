// Records a reading aloud in parts (docs/spec/voice.md §29): one
// microphone, kept open, and a new recorder started on it as the last one
// is cut, so nothing said is lost between parts. A part is cut at a pause
// after 8 s, or at 55 s (shouldCut). Every part is sent, a quiet one too:
// a teacher who reads softly loses nothing (the server keeps an empty part
// as nothing heard).

import { shouldCut } from "./readings";

/** Louder than this (0..1) is speech (as voice notes, pages/VoiceNote.tsx). */
const SPEECH_LEVEL = 0.04;
const TICK_MS = 100;

export interface PartRecorderOptions {
  onPart: (file: File, secs: number) => void;
  onError: (e: unknown) => void;
  /** The sound's level, about ten times a second (for the sound line). */
  onLevel?: (level: number) => void;
}

export const canRecordParts = () => typeof window !== "undefined" && typeof window.MediaRecorder !== "undefined" && !!navigator.mediaDevices?.getUserMedia;

/** Why the microphone could not start, in words. */
export function micProblem(e: unknown): Error {
  const name = (e as { name?: string } | null)?.name;
  return new Error(
    name === "NotAllowedError" || name === "SecurityError"
      ? "The microphone could not be used. Allow it for this page and try again."
      : name === "NotFoundError"
        ? "No microphone was found. Connect one and try again."
        : "The microphone is busy. Close what else is using it and try again.",
  );
}

export class PartRecorder {
  private stream: MediaStream | null = null;
  private rec: MediaRecorder | null = null;
  private ctx: AudioContext | null = null;
  private an: AnalyserNode | null = null;
  private timer: ReturnType<typeof setInterval> | null = null;
  private partAt = 0;
  private loudAt = 0;
  private heard = false;
  private mime: string | undefined;
  /** Seconds recorded in parts already cut. */
  private before = 0;
  constructor(private o: PartRecorderOptions) {}

  get recording() {
    return !!this.rec;
  }

  /** Seconds recorded since start. */
  get secs() {
    return this.before + (this.rec ? (Date.now() - this.partAt) / 1000 : 0);
  }

  async start(): Promise<void> {
    if (this.stream) return;
    try {
      this.stream = await navigator.mediaDevices.getUserMedia({ audio: true });
    } catch (e) {
      this.o.onError(micProblem(e));
      return;
    }
    this.mime = ["audio/ogg;codecs=opus", "audio/webm;codecs=opus", "audio/mp4"].find((t) => MediaRecorder.isTypeSupported(t));
    this.listen(this.stream);
    this.before = 0;
    this.part();
    this.timer = setInterval(() => this.tick(), TICK_MS);
  }

  private listen(stream: MediaStream) {
    const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
    if (!AC) return;
    try {
      this.ctx = new AC();
      this.an = this.ctx.createAnalyser();
      this.an.fftSize = 1024;
      this.ctx.createMediaStreamSource(stream).connect(this.an);
    } catch {
      void this.ctx?.close().catch(() => undefined);
      this.ctx = null;
      this.an = null;
    }
  }

  /** Starts a new part on the open microphone. */
  private part() {
    if (!this.stream) return;
    const r = new MediaRecorder(this.stream, this.mime ? { mimeType: this.mime } : undefined);
    const chunks: Blob[] = [];
    const at = Date.now();
    r.ondataavailable = (e) => {
      if (e.data.size > 0) chunks.push(e.data);
    };
    r.onstop = () => {
      const secs = (Date.now() - at) / 1000;
      if (chunks.length === 0 || this.dropping) return;
      const mime = (r.mimeType || "audio/webm").split(";")[0] ?? "audio/webm";
      const ext = mime.includes("ogg") ? "ogg" : mime.includes("mp4") ? "m4a" : "webm";
      this.o.onPart(new File(chunks, `part.${ext}`, { type: mime }), Math.min(60, secs));
    };
    r.start();
    this.rec = r;
    this.partAt = at;
    this.loudAt = at;
    this.heard = false;
  }
  private dropping = false;

  private level(): number | null {
    if (!this.an) return null;
    const buf = new Float32Array(this.an.fftSize);
    this.an.getFloatTimeDomainData(buf);
    let sum = 0;
    for (const v of buf) sum += v * v;
    return Math.sqrt(sum / buf.length);
  }

  private tick() {
    if (!this.rec) return;
    const now = Date.now();
    const level = this.level();
    if (level != null) {
      this.o.onLevel?.(level);
      if (level > SPEECH_LEVEL) {
        this.heard = true;
        this.loudAt = now;
      }
    }
    const partSecs = (now - this.partAt) / 1000;
    const quiet = this.heard ? now - this.loudAt : 0;
    if (shouldCut(partSecs, quiet)) this.cut();
  }

  /** The part so far is sent; the next one starts at once, on the same microphone. */
  cut() {
    const old = this.rec;
    if (!old) return;
    this.before += (Date.now() - this.partAt) / 1000;
    this.part();
    old.stop();
  }

  /** Stops: the part so far is sent and the microphone let go (Pause, Done). */
  stop() {
    if (this.timer) clearInterval(this.timer);
    this.timer = null;
    const r = this.rec;
    if (r) this.before += (Date.now() - this.partAt) / 1000;
    this.rec = null;
    const stream = this.stream;
    this.stream = null;
    if (r && r.state !== "inactive") {
      const done = r.onstop;
      r.onstop = (e) => {
        done?.call(r, e);
        stream?.getTracks().forEach((t) => t.stop());
      };
      r.stop();
    } else stream?.getTracks().forEach((t) => t.stop());
    void this.ctx?.close().catch(() => undefined);
    this.ctx = null;
    this.an = null;
  }

  /** Stops and throws away the part under way (the page left). */
  drop() {
    this.dropping = true;
    this.stop();
  }
}
