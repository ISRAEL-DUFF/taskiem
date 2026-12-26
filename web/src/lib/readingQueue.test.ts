import { describe, expect, it } from "vitest";
import { LIMIT_RETRY_MS, PartQueue, type PartJob, type PartStore } from "./readingQueue";
import type { Reading } from "./readings";

const fail = (status: number) => Object.assign(new Error(`refused ${status}`), { status, body: {} });

function setup(answers: unknown[] = [], store?: PartStore) {
  const sent: { id: string; seq: string; name: string }[] = [];
  const heard: string[] = [];
  const dropped: string[] = [];
  const waits: number[] = [];
  let t = Date.parse("2026-12-06T10:00:00Z");
  const q = new PartQueue({
    send: async (id, form) => {
      const a = answers.shift();
      sent.push({ id, seq: String(form.get("seq")), name: (form.get("file") as File).name });
      if (a instanceof Error) throw a;
      return { id, parts: [] } as unknown as Reading;
    },
    onReading: (r) => heard.push(r.id),
    onDropped: (job) => dropped.push(job.key),
    here: () => ({ tenant_id: "t1", user_id: "u1" }),
    store,
    now: () => new Date((t += 1000)),
    // A wait with no answers left stops the loop, so a test never spins.
    wait: async (ms) => {
      waits.push(ms);
      if (answers.length === 0) q.stop();
    },
  });
  const blob = (n: string) => new Blob([n], { type: "audio/webm" });
  return { q, sent, heard, dropped, waits, blob };
}

describe("a reading's parts", () => {
  it("are sent in the order they were cut, with their numbers", async () => {
    const { q, sent, heard, blob } = setup();
    q.add("r1", 1, blob("a"), 22, "part.webm");
    q.add("r1", 2, blob("b"), 16, "part.webm");
    q.add("r1", 3, blob("c"), 9, "part.webm");
    await q.pump();
    expect(sent.map((s) => s.seq)).toEqual(["1", "2", "3"]);
    expect(heard).toEqual(["r1", "r1", "r1"]);
    expect(q.waitingFor("r1")).toHaveLength(0);
  });
  it("keep a failed part and try it again before the next one", async () => {
    const { q, sent, waits, blob } = setup([fail(503), undefined, undefined]);
    q.add("r1", 1, blob("a"), 22);
    q.add("r1", 2, blob("b"), 16);
    await q.pump();
    expect(sent.map((s) => s.seq)).toEqual(["1", "1", "2"]);
    expect(waits).toEqual([2000]);
  });
  it("wait longer over the voice allowance, and are kept", async () => {
    const { q, sent, waits, blob } = setup([fail(429)]);
    q.add("r1", 1, blob("a"), 22);
    await q.pump();
    expect(sent).toHaveLength(1);
    expect(waits).toEqual([LIMIT_RETRY_MS]);
    expect(q.waitingFor("r1").map((j) => j.seq)).toEqual([1]);
  });
  it("drop a part refused for good and go on", async () => {
    const { q, sent, dropped, blob } = setup([fail(415), undefined]);
    q.add("r1", 1, blob("a"), 22);
    q.add("r1", 2, blob("b"), 16);
    await q.pump();
    expect(dropped).toEqual(["r1:1"]);
    expect(sent.map((s) => s.seq)).toEqual(["1", "2"]);
  });
  it("drop the rest of a reading no longer a draft", async () => {
    const { q, sent, dropped, blob } = setup([fail(409), undefined]);
    q.add("r1", 1, blob("a"), 22);
    q.add("r1", 2, blob("b"), 16);
    q.add("r2", 1, blob("c"), 10);
    await q.pump();
    expect(dropped).toEqual(["r1:1"]);
    expect(sent.map((s) => `${s.id}:${s.seq}`)).toEqual(["r1:1", "r2:1"]);
  });
  it("number the next part after those heard and those waiting", () => {
    const { q, blob } = setup([fail(503)]);
    expect(q.nextSeq("r1", [])).toBe(1);
    expect(q.nextSeq("r1", [1, 2])).toBe(3);
    q.stop();
    q.add("r1", 3, blob("a"), 10);
    expect(q.nextSeq("r1", [1, 2])).toBe(4);
    expect(q.nextSeq("r2", [])).toBe(1);
  });
  it("are kept across a reload and sent in order", async () => {
    const kept: PartJob[] = [];
    const store: PartStore = {
      load: async () => kept.map((j) => ({ ...j })),
      put: async (j) => void kept.push(j),
      remove: async (k) => void kept.splice(kept.findIndex((j) => j.key === k), 1),
    };
    const first = setup([fail(503)], store);
    first.q.add("r1", 1, first.blob("a"), 22);
    first.q.add("r1", 2, first.blob("b"), 16);
    await first.q.pump();
    await Promise.resolve();
    expect(kept.map((j) => j.key)).toEqual(["r1:1", "r1:2"]);
    const again = setup([], store);
    await again.q.load();
    await again.q.pump();
    expect(again.sent.map((s) => s.seq)).toEqual(["1", "2"]);
    expect(kept).toHaveLength(0);
  });
});
