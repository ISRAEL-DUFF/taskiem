// What was said on this computer, sent to Taskiem in order (docs/spec/
// voice.md §8): each recording is kept here until Taskiem has it, tried
// again when the line drops, then followed until it has been read, when
// what became of it is told in a quiet line. Nothing waits for it: more
// can be said while the first is still on its way.
//
// A recording belongs to the business it was said in (tenant_id): it is
// sent only while that business is the one open, never to another, and
// kept for it until then (also across a reload, where this browser can
// keep it). It is dropped only when Taskiem refuses it for good (400, 413,
// 415: too long, not sound, too big); anything else, a 401 included, keeps
// it and tries again later.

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
  /** The business it was said in, and who said it. */
  tenant_id: string;
  user_id: string;
  /** Why the server did not take it the last time, in its own words
   * ("voice commands are off for this business"): said on the page while
   * it waits, so "Sending…" is never a mystery (VF4). Not kept across a
   * reload. */
  why?: string;
}

/** Where recordings wait across a reload (IndexedDB; lib/voiceStore.ts). */
export interface VoiceStore {
  load(): Promise<VoiceJob[]>;
  put(job: VoiceJob): Promise<void>;
  remove(id: string): Promise<void>;
}

/** Who is signed in, in which business: what may be sent now. */
export interface VoiceHere {
  tenant_id: string;
  user_id: string;
}

export interface VoiceQueueDeps {
  /** Sends one recording (POST /v1/voice/commands, multipart). */
  send: (form: FormData) => Promise<unknown>;
  /** Reads commands by id (GET /v1/voice/commands?ids=…). */
  read: (ids: string[]) => Promise<VoiceCommand[]>;
  /** Reads the things said in one recording (GET …?parts_of=id). */
  parts?: (first: string) => Promise<VoiceCommand[]>;
  /** A recording has been read: its command, or each of its things. */
  onRead: (cs: VoiceCommand[]) => void;
  /** A recording Taskiem refused for good (too long, not sound, too big). */
  onRefused: (job: VoiceJob, err: unknown) => void;
  /** Taskiem says another business is open here now (409 other_business). */
  onOtherBusiness?: () => void;
  /** The business and person open now; null when signed out. */
  here: () => VoiceHere | null;
  /** What a recording came to is on the screen: how long after the person
   * stopped speaking Taskiem had it (sent) and its line was shown, in
   * milliseconds (VT11). Only one sent at the first try, the person still
   * there: anything else is not how long Taskiem takes. */
  onShown?: (id: string, sent: number, shown: number) => void;
  /** A clock that never jumps, in milliseconds. */
  clock?: () => number;
  store?: VoiceStore | null;
  newId?: () => string;
  now?: () => Date;
  wait?: (ms: number) => Promise<void>;
}

/** How long to wait before trying a recording again, by tries so far;
 * then every minute. */
export const RETRY_MS = [2_000, 5_000, 15_000, 30_000, 60_000];
/** How often a sent command is asked after. */
export const FOLLOW_MS = 2_000;
/** How long a command is followed once its reading started. */
export const FOLLOW_FOR_MS = 120_000;
/** How long one not yet started is followed (others may be before it). */
export const FOLLOW_START_MS = 15 * 60_000;
/** The most that wait on this computer (as the phone). */
export const VOICE_WAITING_MAX = 200;

/** The statuses that refuse a recording for good: too long or not sound
 * (400), too big (413), not a kind of sound Taskiem takes (415). */
const REFUSED = new Set([400, 413, 415]);

/** A refusal that trying again will not change. Everything else (a dropped
 * line, 401, 403, 404, 409, 429, 5xx) keeps the recording. */
export function refusedForGood(err: unknown): boolean {
  const status = (err as { status?: number } | null)?.status;
  return typeof status === "number" && REFUSED.has(status);
}

/** Taskiem has another business open in this session (A1). */
export function otherBusiness(err: unknown): boolean {
  const e = err as { status?: number; body?: { code?: unknown } } | null;
  return e?.status === 409 && e.body?.code === "other_business";
}

/** The form one recording is sent as. */
export function voiceForm(job: VoiceJob): FormData {
  const form = new FormData();
  form.append("file", job.file, job.name);
  form.append("id", job.id);
  form.append("said_at", job.said_at);
  form.append("where", job.where);
  form.append("seconds", String(job.seconds));
  form.append("tenant_id", job.tenant_id);
  form.append("channel", "web");
  return form;
}

interface Followed {
  sent: number;
  /** When its reading started (first seen being read). */
  started?: number;
}

export class VoiceQueue {
  private jobs: VoiceJob[] = [];
  private kept = new Set<string>();
  private following = new Map<string, Followed>();
  private sending: Promise<void> | null = null;
  private followingLoop: Promise<void> | null = null;
  private listeners = new Set<() => void>();
  private stopped = false;
  /** When each one still timed ended, and when Taskiem had it. */
  private timed = new Map<string, { ended: number; sent?: number }>();
  constructor(private deps: VoiceQueueDeps) {}

  private mine(j: VoiceJob, here = this.deps.here()): boolean {
    return (
      !!here && j.tenant_id === here.tenant_id && j.user_id === here.user_id
    );
  }

  /** Recordings of the business open now not yet with Taskiem. */
  get waiting(): readonly VoiceJob[] {
    const here = this.deps.here();
    return this.jobs.filter((j) => this.mine(j, here));
  }

  /** This person's recordings not yet sent, in any of their businesses. */
  waitingFor(user: string): readonly VoiceJob[] {
    return this.jobs.filter((j) => j.user_id === user);
  }

  /** Whether each of these is kept across a reload. */
  allKept(jobs: readonly VoiceJob[]): boolean {
    return jobs.every((j) => this.kept.has(j.id));
  }

  /** Why the first of the open business's waiting ones was not taken, in
   * the server's words ("" when none was refused, or it is the network). */
  get why(): string {
    return this.waiting.find((j) => j.why)?.why ?? "";
  }

  /** The network is back (the browser says it is online): what waits is
   * tried again now, not after the wait (VF4). */
  wake() {
    const w = this.waking;
    this.waking = null;
    w?.();
  }

  private waking: (() => void) | null = null;

  /** Sent and still being read. */
  get reading(): number {
    return this.following.size;
  }

  private clock(): number {
    return this.deps.clock?.() ?? performance.now();
  }

  /** The person went elsewhere (another tab): what is on its way is no
   * longer timed. */
  untime() {
    this.timed.clear();
  }

  private shown(id: string) {
    const t = this.timed.get(id);
    this.timed.delete(id);
    if (t?.sent === undefined || this.stopped) return;
    this.deps.onShown?.(id, Math.round(t.sent - t.ended), Math.round(this.clock() - t.ended));
  }

  subscribe(fn: () => void): () => void {
    this.listeners.add(fn);
    return () => this.listeners.delete(fn);
  }

  private changed() {
    if (this.stopped) return;
    this.listeners.forEach((fn) => fn());
  }

  /** No more sending, asking or telling (the page that held it went). */
  stop() {
    this.stopped = true;
    this.listeners.clear();
  }

  /** Recordings kept from before (a reload): added, then sent. */
  async load(): Promise<void> {
    if (!this.deps.store) return;
    let got: VoiceJob[];
    try {
      got = await this.deps.store.load();
    } catch {
      return;
    }
    if (this.stopped) return;
    for (const j of got) {
      this.kept.add(j.id);
      if (!this.jobs.some((x) => x.id === j.id)) this.jobs.push(j);
    }
    this.jobs.sort((a, b) => a.said_at.localeCompare(b.said_at));
    this.changed();
    void this.pump();
  }

  /** A recording just ended: kept, then sent. Null when nobody is signed in
   * to a business, or 200 already wait. */
  add(
    file: Blob,
    where: string,
    seconds: number,
    name = "voice-command.webm",
    /** Who it was said by and when, as it started (VF3, VF4): a recording
     * that ends after the session did (a 401 took the page away) or on
     * another page keeps whose it is and when it was said. */
    started?: { here?: VoiceHere | null; at?: Date },
  ): VoiceJob | null {
    const here = started?.here ?? this.deps.here();
    // This person's own count (VF4): another's kept on the same browser
    // never stops them.
    if (!here || this.waitingFor(here.user_id).length >= VOICE_WAITING_MAX) return null;
    const job: VoiceJob = {
      id: this.deps.newId?.() ?? crypto.randomUUID(),
      file,
      name,
      said_at: (started?.at ?? this.deps.now?.() ?? new Date()).toISOString(),
      where: where.slice(0, 40),
      seconds: Math.max(0, Math.round(seconds)),
      tries: 0,
      tenant_id: here.tenant_id,
      user_id: here.user_id,
    };
    this.jobs.push(job);
    this.timed.set(job.id, { ended: this.clock() });
    this.changed();
    const store = this.deps.store;
    if (store)
      void store.put(job).then(
        () => {
          // Sent before it was kept: not kept after all.
          if (this.jobs.includes(job)) this.kept.add(job.id);
          else void store.remove(job.id).catch(() => undefined);
          this.changed();
        },
        () => undefined,
      );
    void this.pump();
    return job;
  }

  /** Forgets a person's recordings not yet sent (they signed out). */
  forget(user: string) {
    const gone = this.jobs.filter((j) => j.user_id === user);
    this.jobs = this.jobs.filter((j) => j.user_id !== user);
    for (const j of gone) this.drop(j.id);
    this.changed();
  }

  private drop(id: string) {
    this.kept.delete(id);
    void this.deps.store?.remove(id).catch(() => undefined);
  }

  private wait(ms: number) {
    return (
      this.deps.wait?.(ms) ??
      new Promise<void>((r) => {
        const t = setTimeout(done, ms);
        function done() {
          clearTimeout(t);
          r();
        }
        this.waking = done;
      })
    );
  }

  /** Sends the open business's recordings in the order they were said;
   * resolves when none of them are left (or the business changed). */
  pump(): Promise<void> {
    if (this.stopped) return Promise.resolve();
    this.sending ??= this.send().finally(() => {
      this.sending = null;
      if (!this.stopped && this.waiting.length > 0) void this.pump();
    });
    return this.sending;
  }

  private async send(): Promise<void> {
    // The list is read again each turn: one said while this runs is sent
    // by it, and a business changed meanwhile stops it.
    for (;;) {
      if (this.stopped) return;
      const here = this.deps.here();
      const job = this.jobs.find((j) => this.mine(j, here));
      if (!job) return;
      try {
        await this.deps.send(voiceForm(job));
        const t = this.timed.get(job.id);
        if (t) t.sent = this.clock();
        job.why = undefined;
        this.remove(job);
        this.following.set(job.id, { sent: Date.now() });
        this.changed();
        void this.follow();
      } catch (err) {
        // Nor, unless it is refused for good, do those behind it go now.
        for (const [id, t] of this.timed)
          if (id === job.id || (t.sent === undefined && !refusedForGood(err))) this.timed.delete(id);
        if (refusedForGood(err)) {
          this.remove(job);
          this.changed();
          if (!this.stopped) this.deps.onRefused(job, err);
          continue;
        }
        job.tries++;
        // A refusal (4xx) says why in the server's words; the network or
        // a passing fault on the server (5xx) is just "Sending…".
        const status = (err as { status?: unknown } | null)?.status;
        job.why = err instanceof Error && typeof status === "number" && status >= 400 && status < 500 ? err.message : undefined;
        this.changed();
        if (otherBusiness(err)) {
          // Kept for its own business; this tab learns which one is open.
          this.deps.onOtherBusiness?.();
        }
        await this.wait(
          RETRY_MS[Math.min(job.tries - 1, RETRY_MS.length - 1)] ?? 60_000,
        );
      }
    }
  }

  private remove(job: VoiceJob) {
    this.jobs = this.jobs.filter((j) => j !== job);
    this.drop(job.id);
  }

  /** Asks after sent commands until each has been read; resolves when all have. */
  follow(): Promise<void> {
    if (this.stopped) return Promise.resolve();
    this.followingLoop ??= this.ask().finally(() => {
      this.followingLoop = null;
      if (!this.stopped && this.following.size > 0) void this.follow();
    });
    return this.followingLoop;
  }

  private async ask(): Promise<void> {
    while (this.following.size > 0 && !this.stopped) {
      await this.wait(FOLLOW_MS);
      if (this.stopped) return;
      const ids = [...this.following.keys()];
      let got: VoiceCommand[] = [];
      try {
        got = await this.deps.read(ids);
      } catch {
        // Asked again next time.
      }
      const now = Date.now();
      for (const c of got) {
        const f = this.following.get(c.id);
        if (!f) continue;
        if (reading(c)) {
          if (c.state === "heard") f.started ??= now;
          continue;
        }
        let all = [c];
        if ((c.parts ?? 1) > 1 && this.deps.parts) {
          try {
            all = [...(await this.deps.parts(c.id))].sort(
              (a, b) => (a.part ?? 1) - (b.part ?? 1),
            );
          } catch {
            continue; // asked again next time
          }
          // Each of its things told once all have been read.
          if (all.length === 0) all = [c];
          if (all.some(reading)) {
            f.started ??= now;
            continue;
          }
        }
        this.following.delete(c.id);
        if (!this.stopped) this.deps.onRead(all);
        this.shown(c.id);
      }
      for (const [id, f] of this.following)
        if (
          f.started !== undefined
            ? now - f.started > FOLLOW_FOR_MS
            : now - f.sent > FOLLOW_START_MS
        ) {
          this.following.delete(id);
          this.timed.delete(id);
        }
      this.changed();
    }
  }
}
