// Recordings not yet sent, kept in this browser (IndexedDB) so a reload,
// a sign-in again or a switch back to their business still sends them
// (docs/spec/voice.md §13, §17: deleted from here once sent). Where the
// browser keeps nothing (a private window), they live only in the page.

import type { VoiceJob, VoiceStore } from "./voiceQueue";

const DB = "taskiem-voice";
const WAITING = "waiting";

function open(): Promise<IDBDatabase> {
  return new Promise((done, fail) => {
    const req = indexedDB.open(DB, 1);
    req.onupgradeneeded = () => {
      if (!req.result.objectStoreNames.contains(WAITING))
        req.result.createObjectStore(WAITING, { keyPath: "id" });
    };
    req.onsuccess = () => done(req.result);
    req.onerror = () => fail(req.error ?? new Error("not kept"));
  });
}

async function run<T>(
  mode: IDBTransactionMode,
  fn: (s: IDBObjectStore) => IDBRequest<T>,
): Promise<T> {
  const db = await open();
  try {
    return await new Promise<T>((done, fail) => {
      const t = db.transaction(WAITING, mode);
      const req = fn(t.objectStore(WAITING));
      t.oncomplete = () => done(req.result);
      t.onerror = () => fail(t.error ?? new Error("not kept"));
      t.onabort = () => fail(t.error ?? new Error("not kept"));
    });
  } finally {
    db.close();
  }
}

/** This browser's store, or null where it has none. */
export function browserVoiceStore(): VoiceStore | null {
  if (typeof indexedDB === "undefined") return null;
  return {
    load: async () => {
      const all = await run<VoiceJob[]>(
        "readonly",
        (s) => s.getAll() as IDBRequest<VoiceJob[]>,
      );
      return all.filter(
        (j) => j && j.id && j.file instanceof Blob && j.tenant_id && j.user_id,
      );
    },
    put: async (job) => {
      await run("readwrite", (s) => s.put(job));
    },
    remove: async (id) => {
      await run("readwrite", (s) => s.delete(id));
    },
  };
}
