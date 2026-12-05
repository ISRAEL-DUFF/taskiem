// What was said on this computer, sent to Taskiem in order (docs/spec/
// voice.md §8): each recording is kept here until Taskiem has it, tried
// again when the line drops, then followed until it has been read, when
// what became of it is told in a quiet line. Nothing waits for it: more
// can be said while the first is still on its way.

import type { VoiceCommand } from "./voice";
import { reading } from "./voice";

export interface VoiceJob {
  id: string;
  file: Blob;
  name: string;
  said_at: string;
  where: string;
  seconds: number;
  tries: number;
}

export interface VoiceQueueDeps {
  /** Sends one recording (POST /v1/voice/commands, multipart). */
  send: (form: FormData) => Promise<unknown>;
  /** Reads commands by id (GET /v1/voice/commands?ids=…). */
  read: (ids: string[]) => Promise<VoiceCommand[]>;
  /** A command has been read. */
  onRead: (c: VoiceCommand) => void;
  /** A recording Taskiem refused (too long, not sound). */
  onRefused: (job: VoiceJob, err: unknown) => void;
  newId?: () => string;
  now?: () => Date;
  wait?: (ms: number) => Promise<void>;
}

/** How long to wait before trying a recording again, by tries so far. */
export const RETRY_MS = [2_000, 5_000, 15_000, 30_000];
/** How often a sent command is asked after, and for how long. */
export const FOLLOW_MS = 2_000;
export const FOLLOW_FOR_MS = 120_000;

/** A refusal that trying again will not change (not a dropped line, not busy). */
export function refusedForGood(err: unknown): boolean {
  const status = (err as { status?: number } | null)?.status;
  return (
    typeof status === "number" &&
    status >= 400 &&
    status < 500 &&
    status !== 408 &&
    status !== 429
  );
}

export class VoiceQueue {
  private jobs: VoiceJob[] = [];
  private following = new Map<string, number>();
  private sending: Promise<void> | null = null;
  private followingLoop: Promise<void> | null = null;
  private listeners = new Set<() => void>();
  constructor(private deps: VoiceQueueDeps) {}

  /** Recordings not yet with Taskiem. */
  get waiting(): readonly VoiceJob[] {
    return this.jobs;
  }

  /** Sent and still being read. */
  get reading(): number {
    return this.following.size;
  }

  subscribe(fn: () => void): () => void {
    this.listeners.add(fn);
    return () => this.listeners.delete(fn);
  }

  private changed() {
    this.listeners.forEach((fn) => fn());
  }

  /** A recording just ended: kept, then sent. */
  add(
    file: Blob,
    where: string,
    seconds: number,
    name = "voice-command.webm",
  ): VoiceJob {
    const job: VoiceJob = {
      id: this.deps.newId?.() ?? crypto.randomUUID(),
      file,
      name,
      said_at: (this.deps.now?.() ?? new Date()).toISOString(),
      where: where.slice(0, 40),
      seconds: Math.max(0, Math.round(seconds)),
      tries: 0,
    };
    this.jobs.push(job);
    this.changed();
    void this.pump();
    return job;
  }

  private wait(ms: number) {
    return this.deps.wait?.(ms) ?? new Promise<void>((r) => setTimeout(r, ms));
  }

  /** Sends the recordings in the order they were said; resolves when none are left. */
  pump(): Promise<void> {
    this.sending ??= this.send().finally(() => {
      this.sending = null;
      if (this.jobs.length > 0) void this.pump();
    });
    return this.sending;
  }

  private async send(): Promise<void> {
    for (let job = this.jobs[0]; job; job = this.jobs[0]) {
      const form = new FormData();
      form.append("file", job.file, job.name);
      form.append("id", job.id);
      form.append("said_at", job.said_at);
      form.append("where", job.where);
      form.append("seconds", String(job.seconds));
      try {
        await this.deps.send(form);
        this.jobs.shift();
        this.following.set(job.id, Date.now());
        this.changed();
        void this.follow();
      } catch (err) {
        if (refusedForGood(err)) {
          this.jobs.shift();
          this.changed();
          this.deps.onRefused(job, err);
          continue;
        }
        job.tries++;
        this.changed();
        await this.wait(
          RETRY_MS[Math.min(job.tries - 1, RETRY_MS.length - 1)] ?? 30_000,
        );
      }
    }
  }

  /** Asks after sent commands until each has been read; resolves when all have. */
  follow(): Promise<void> {
    this.followingLoop ??= this.ask().finally(() => {
      this.followingLoop = null;
      if (this.following.size > 0) void this.follow();
    });
    return this.followingLoop;
  }

  private async ask(): Promise<void> {
    while (this.following.size > 0) {
      await this.wait(FOLLOW_MS);
      const ids = [...this.following.keys()];
      let got: VoiceCommand[] = [];
      try {
        got = await this.deps.read(ids);
      } catch {
        // Asked again next time.
      }
      for (const c of got) {
        if (!this.following.has(c.id) || reading(c)) continue;
        this.following.delete(c.id);
        this.deps.onRead(c);
      }
      const now = Date.now();
      for (const [id, at] of this.following)
        if (now - at > FOLLOW_FOR_MS) this.following.delete(id);
      this.changed();
    }
  }
}
