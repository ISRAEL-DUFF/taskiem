// The one queue of reading parts for this tab (lib/readingQueue.ts): kept
// across pages, so a part cut on the reading page is still sent after the
// teacher goes back to the subject. The shell (voice.tsx) says who is
// signed in, in which business; the reading page listens for its reading.

import { upload } from "./api";
import { errorText } from "./ui";
import { PartQueue, browserPartStore, type PartJob } from "./lib/readingQueue";
import { READINGS_API, type Reading } from "./lib/readings";

type Here = { tenant_id: string; user_id: string } | null;

let here: Here = null;
const heard = new Map<string, Set<(r: Reading) => void>>();
const dropped = new Set<(job: PartJob, why: string) => void>();
let shared: PartQueue | null = null;

export function readingParts(): PartQueue {
  if (shared) return shared;
  shared = new PartQueue({
    send: (id, form) => upload<Reading>(`${READINGS_API}/${id}/parts`, form),
    onReading: (r) => heard.get(r.id)?.forEach((fn) => fn(r)),
    onDropped: (job, err) => dropped.forEach((fn) => fn(job, errorText(err))),
    here: () => here,
    store: browserPartStore(),
  });
  void shared.load();
  return shared;
}

/** Who is signed in, in which business: their parts are sent. */
export function setReadingHere(h: Here) {
  here = h;
  if (h) void readingParts().pump();
}

/** Calls fn with the reading each time one of its parts is merged. */
export function onReadingHeard(id: string, fn: (r: Reading) => void): () => void {
  let set = heard.get(id);
  if (!set) heard.set(id, (set = new Set()));
  set.add(fn);
  return () => {
    set.delete(fn);
    if (set.size === 0) heard.delete(id);
  };
}

/** Calls fn when a part is dropped (refused for good, or the reading closed). */
export function onPartDropped(fn: (job: PartJob, why: string) => void): () => void {
  dropped.add(fn);
  return () => dropped.delete(fn);
}
