// The parts of a reading read aloud (docs/spec/voice.md §29), sent in
// order as they are cut. Each part is kept here (and in this browser, as
// voice recordings are: lib/voiceStore.ts) until Taskiem has it, and tried
// again when the line drops or the voice allowance is over (429), in the
// order it was said. Refused for good (400, 413, 415) it is dropped and
// said; a reading no longer a draft (409) or gone (404) drops its parts.

import { RETRY_MS, refusedForGood } from "./voiceQueue";
import type { Reading } from "./readings";

export interface PartJob {
  /** reading_id:seq */
  key: string;
  reading_id: string;
  seq: number;
  file: Blob;
  name: string;
  said_at: string;
  seconds: number;
  tries: number;
  tenant_id: string;
  user_id: string;
}

export interface PartStore {
  load(): Promise<PartJob[]>;
  put(job: PartJob): Promise<void>;
  remove(key: string): Promise<void>;
}

export interface PartQueueDeps {
  /** POST …/readings/{id}/parts (multipart). */
  send: (readingID: string, form: FormData) => Promise<Reading>;
  /** A part was heard and merged: the reading as it is now. */
  onReading: (r: Reading) => void;
  /** A part dropped: refused for good, or its reading is no longer a draft. */
  onDropped: (job: PartJob, err: unknown) => void;
  here: () => { tenant_id: string; user_id: string } | null;
  store?: PartStore | null;
  now?: () => Date;
  wait?: (ms: number) => Promise<void>;
}

/** Over the voice allowance: tried again after this long. */
export const LIMIT_RETRY_MS = 5 * 60_000;

const statusOf = (err: unknown) => (err as { status?: number } | null)?.status;

/** The form one part is sent as. */
export function partForm(job: PartJob): FormData {
  const form = new FormData();
  form.append("file", job.file, job.name);
  form.append("seq", String(job.seq));
  form.append("said_at", job.said_at);
  return form;
}

const order = (a: PartJob, b: PartJob) => a.said_at.localeCompare(b.said_at) || a.seq - b.seq;

export class PartQueue {
  private jobs: PartJob[] = [];
  private sending: Promise<void> | null = null;
  private listeners = new Set<() => void>();
  private stopped = false;
  constructor(private deps: PartQueueDeps) {}

  private mine(j: PartJob, here = this.deps.here()) {
    return !!here && j.tenant_id === here.tenant_id && j.user_id === here.user_id;
  }

  /** This person's parts of a reading not yet with Taskiem. */
  waitingFor(readingID: string): readonly PartJob[] {
    const here = this.deps.here();
    return this.jobs.filter((j) => j.reading_id === readingID && this.mine(j, here));
  }

  /** The next part's number: after the reading's own and those waiting. */
  nextSeq(readingID: string, heard: number[]): number {
    const seqs = [...heard, ...this.jobs.filter((j) => j.reading_id === readingID).map((j) => j.seq)];
    return seqs.length === 0 ? 1 : Math.max(...seqs) + 1;
  }

  subscribe(fn: () => void): () => void {
    this.listeners.add(fn);
    return () => this.listeners.delete(fn);
  }

  private changed() {
    if (!this.stopped) this.listeners.forEach((fn) => fn());
  }

  stop() {
    this.stopped = true;
    this.listeners.clear();
  }

  /** Parts kept from before (a reload): added, then sent. */
  async load(): Promise<void> {
    if (!this.deps.store) return;
    let got: PartJob[];
    try {
      got = await this.deps.store.load();
    } catch {
      return;
    }
    for (const j of got) if (!this.jobs.some((x) => x.key === j.key)) this.jobs.push(j);
    this.jobs.sort(order);
    this.changed();
    void this.pump();
  }

  /** A part just cut: kept, then sent after those before it. */
  add(readingID: string, seq: number, file: Blob, seconds: number, name = "part.webm"): PartJob | null {
    const here = this.deps.here();
    if (!here) return null;
    const job: PartJob = {
      key: `${readingID}:${seq}`,
      reading_id: readingID,
      seq,
      file,
      name,
      said_at: (this.deps.now?.() ?? new Date()).toISOString(),
      seconds: Math.max(0, Math.round(seconds)),
      tries: 0,
      tenant_id: here.tenant_id,
      user_id: here.user_id,
    };
    this.jobs = this.jobs.filter((j) => j.key !== job.key);
    this.jobs.push(job);
    this.jobs.sort(order);
    this.changed();
    void this.deps.store?.put(job).catch(() => undefined);
    void this.pump();
    return job;
  }

  /** Drops a reading's parts not yet sent (it was discarded). */
  forget(readingID: string) {
    for (const j of this.jobs.filter((x) => x.reading_id === readingID)) this.remove(j);
    this.changed();
  }

  private remove(job: PartJob) {
    this.jobs = this.jobs.filter((j) => j !== job);
    void this.deps.store?.remove(job.key).catch(() => undefined);
  }

  private wait(ms: number) {
    return this.deps.wait?.(ms) ?? new Promise<void>((r) => setTimeout(r, ms));
  }

  /** Sends the parts in order; resolves when none of this person's are left. */
  pump(): Promise<void> {
    if (this.stopped) return Promise.resolve();
    this.sending ??= this.send().finally(() => {
      this.sending = null;
    });
    return this.sending;
  }

  private async send(): Promise<void> {
    for (;;) {
      if (this.stopped) return;
      const here = this.deps.here();
      const job = this.jobs.find((j) => this.mine(j, here));
      if (!job) return;
      try {
        const r = await this.deps.send(job.reading_id, partForm(job));
        this.remove(job);
        this.changed();
        if (!this.stopped) this.deps.onReading(r);
      } catch (err) {
        const status = statusOf(err);
        if (refusedForGood(err) || status === 404 || status === 409) {
          // Not this part again; a reading no longer a draft takes none of its parts.
          if (status === 404 || status === 409) for (const j of this.jobs.filter((x) => x.reading_id === job.reading_id)) this.remove(j);
          else this.remove(job);
          this.changed();
          if (!this.stopped) this.deps.onDropped(job, err);
          continue;
        }
        job.tries++;
        this.changed();
        await this.wait(status === 429 ? LIMIT_RETRY_MS : (RETRY_MS[Math.min(job.tries - 1, RETRY_MS.length - 1)] ?? 60_000));
      }
    }
  }
}

// --- kept in this browser ---

const DB = "taskiem-readings";
const PARTS = "parts";

function open(): Promise<IDBDatabase> {
  return new Promise((done, fail) => {
    const req = indexedDB.open(DB, 1);
    req.onupgradeneeded = () => {
      if (!req.result.objectStoreNames.contains(PARTS)) req.result.createObjectStore(PARTS, { keyPath: "key" });
    };
    req.onsuccess = () => done(req.result);
    req.onerror = () => fail(req.error ?? new Error("not kept"));
  });
}

async function run<T>(mode: IDBTransactionMode, fn: (s: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  const db = await open();
  try {
    return await new Promise<T>((done, fail) => {
      const t = db.transaction(PARTS, mode);
      const req = fn(t.objectStore(PARTS));
      t.oncomplete = () => done(req.result);
      t.onerror = () => fail(t.error ?? new Error("not kept"));
      t.onabort = () => fail(t.error ?? new Error("not kept"));
    });
  } finally {
    db.close();
  }
}

/** This browser's store for parts, or null where it has none. */
export function browserPartStore(): PartStore | null {
  if (typeof indexedDB === "undefined") return null;
  return {
    load: async () => {
      const all = await run<PartJob[]>("readonly", (s) => s.getAll() as IDBRequest<PartJob[]>);
      return all.filter((j) => j && j.key && j.reading_id && j.file instanceof Blob && j.tenant_id && j.user_id);
    },
    put: async (job) => {
      await run("readwrite", (s) => s.put(job));
    },
    remove: async (key) => {
      await run("readwrite", (s) => s.delete(key));
    },
  };
}
