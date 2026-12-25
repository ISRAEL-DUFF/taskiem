import { describe, expect, it } from "vitest";
import {
  VOICE_LINES_MAX,
  voiceLinesFor,
  withVoiceLines,
  type VoiceCommand,
  type VoiceLine,
} from "./voice";
import {
  FOLLOW_FOR_MS,
  VoiceQueue,
  otherBusiness,
  refusedForGood,
  type VoiceHere,
  type VoiceJob,
  type VoiceStore,
} from "./voiceQueue";

const cmd = (over: Partial<VoiceCommand> = {}): VoiceCommand => ({
  id: "c1",
  said_at: "2026-12-05T10:00:00Z",
  state: "recorded",
  words: "sold two bread cash",
  line: "Sale recorded: 2 Bread, ₦1,000 cash",
  reason: "",
  where: "web /home",
  seconds: 4,
  by: { id: "u1", name: "Ada" },
  has_recording: true,
  twice: false,
  twice_seen: false,
  ...over,
});

const fail = (status: number, code?: string) =>
  Object.assign(new Error(`refused ${status}`), {
    status,
    body: code ? { code } : {},
  });

/** A queue with its sends answered from `answers` (an error is thrown,
 * anything else is a 202), its reads from `states`. */
function setup(opts: { here?: VoiceHere | null; store?: VoiceStore } = {}) {
  const sent: FormData[] = [];
  const read: VoiceCommand[][] = [];
  const refused: string[] = [];
  const waits: number[] = [];
  const answers: unknown[] = [];
  let others = 0;
  const hook: { onOther: () => void } = { onOther: () => undefined };
  let n = 0;
  const states = new Map<string, string>();
  const here: { now: VoiceHere | null } = {
    now:
      opts.here === undefined ? { tenant_id: "t1", user_id: "u1" } : opts.here,
  };
  // How many sends to answer before the test looks (a wait stops the
  // loop once the answers are used up, so a test never spins).
  const q = new VoiceQueue({
    send: async (form) => {
      const a = answers.shift();
      if (a instanceof Error) throw a;
      sent.push(form);
    },
    read: async (ids) =>
      ids.map((id) => cmd({ id, state: states.get(id) ?? "heard" })),
    onRead: (cs) => read.push(cs),
    onRefused: (job) => refused.push(job.id),
    onOtherBusiness: () => {
      others++;
      hook.onOther();
    },
    here: () => here.now,
    store: opts.store,
    newId: () => `v${++n}`,
    now: () => new Date(`2026-12-05T10:00:0${n}Z`),
    wait: async (ms) => {
      waits.push(ms);
      // Nothing left to answer: signed out, so the loop ends.
      if (answers.length === 0 && waits.length > 20) here.now = null;
      for (const f of sent) states.set(String(f.get("id")), "recorded");
    },
  });
  return {
    q,
    sent,
    ids: () => sent.map((f) => String(f.get("id"))),
    read,
    refused,
    waits,
    answers,
    states,
    here,
    hook,
    others: () => others,
  };
}

describe("voice queue", () => {
  it("sends in the order said, from the web, for the business it was said in", async () => {
    const d = setup();
    d.q.add(new Blob(["a"]), "web /stock", 3);
    d.q.add(new Blob(["b"]), "web /stock", 4);
    await d.q.pump();
    await d.q.follow();
    expect(d.ids()).toEqual(["v1", "v2"]);
    const f = d.sent[0];
    expect(f?.get("channel")).toBe("web");
    expect(f?.get("tenant_id")).toBe("t1");
    expect(f?.get("where")).toBe("web /stock");
    expect(f?.get("seconds")).toBe("3");
    expect(f?.get("file")).toBeInstanceOf(Blob);
    expect(d.read.flat().map((c) => c.id).sort()).toEqual(["v1", "v2"]);
    expect(d.q.waiting.length).toBe(0);
    expect(d.q.reading).toBe(0);
  });

  it("drops a recording only on 400, 413 or 415", () => {
    for (const s of [400, 413, 415]) expect(refusedForGood(fail(s))).toBe(true);
    for (const s of [401, 403, 404, 408, 409, 429, 500, 502, 503])
      expect(refusedForGood(fail(s))).toBe(false);
    expect(refusedForGood(new TypeError("Failed to fetch"))).toBe(false);
    expect(otherBusiness(fail(409, "other_business"))).toBe(true);
    expect(otherBusiness(fail(409))).toBe(false);
  });

  it("gives up on a refusal for good, and goes on with the next", async () => {
    const d = setup();
    d.answers.push(fail(415), undefined);
    d.q.add(new Blob(["a"]), "web /stock", 3);
    d.q.add(new Blob(["b"]), "web /stock", 4);
    await d.q.pump();
    expect(d.refused).toEqual(["v1"]);
    expect(d.ids()).toEqual(["v2"]);
  });

  it("keeps it on 401, 403, 409, 429 and 5xx and tries again, slower each time", async () => {
    const d = setup();
    d.answers.push(fail(401), fail(403), fail(409), fail(429), fail(503), new TypeError("Failed to fetch"), undefined);
    d.q.add(new Blob(["a"]), "web /home", 2);
    await d.q.pump();
    expect(d.refused).toEqual([]);
    expect(d.ids()).toEqual(["v1"]);
    expect(d.waits.slice(0, 6)).toEqual([2_000, 5_000, 15_000, 30_000, 60_000, 60_000]);
  });

  it("a 401 never wipes what waits: it goes once signed in again", async () => {
    const d = setup();
    d.answers.push(fail(401));
    d.q.add(new Blob(["a"]), "web /home", 2);
    // Signed out after the 401: nothing sent, nothing lost.
    d.here.now = null;
    await d.q.pump();
    expect(d.q.waitingFor("u1")).toHaveLength(1);
    d.here.now = { tenant_id: "t1", user_id: "u1" };
    expect(d.q.waiting).toHaveLength(1);
    await d.q.pump();
    expect(d.ids()).toEqual(["v1"]);
  });

  it("keeps another business's recording for it: never sent to the business open now", async () => {
    const d = setup();
    d.answers.push(new TypeError("Failed to fetch")); // the line drops
    d.q.add(new Blob(["a"]), "web /home", 2); // said in t1
    d.here.now = { tenant_id: "t2", user_id: "u1" };
    d.q.add(new Blob(["b"]), "web /home", 2); // said in t2
    await d.q.pump();
    expect(d.ids()).toEqual(["v2"]);
    expect(d.sent[0]?.get("tenant_id")).toBe("t2");
    expect(d.q.waiting).toHaveLength(0);
    expect(d.q.waitingFor("u1").map((j) => j.id)).toEqual(["v1"]);
    // Back in t1: it goes, for t1.
    d.here.now = { tenant_id: "t1", user_id: "u1" };
    await d.q.pump();
    expect(d.ids()).toEqual(["v2", "v1"]);
    expect(d.sent[1]?.get("tenant_id")).toBe("t1");
  });

  it("on 409 other_business keeps it and asks which business is open", async () => {
    const d = setup();
    d.answers.push(fail(409, "other_business"));
    // Asked again, the tab learns another business is open here now.
    d.hook.onOther = () => {
      d.here.now = { tenant_id: "t2", user_id: "u1" };
    };
    d.q.add(new Blob(["a"]), "web /home", 2);
    await d.q.pump();
    expect(d.others()).toBe(1);
    expect(d.refused).toEqual([]);
    expect(d.ids()).toEqual([]);
    expect(d.q.waitingFor("u1").map((j) => j.tenant_id)).toEqual(["t1"]);
  });

  it("sends one said while it is sending", async () => {
    const d = setup();
    d.answers.push(new TypeError("Failed to fetch"));
    d.q.add(new Blob(["a"]), "web /home", 2);
    const going = d.q.pump();
    d.q.add(new Blob(["b"]), "web /home", 2);
    await going;
    expect(d.ids()).toEqual(["v1", "v2"]);
  });

  it("forgets a person's recordings when they sign out", async () => {
    const removed: string[] = [];
    const store: VoiceStore = {
      load: async () => [],
      put: async () => undefined,
      remove: async (id) => void removed.push(id),
    };
    const d = setup({ here: null, store });
    d.here.now = { tenant_id: "t1", user_id: "u1" };
    d.answers.push(new TypeError("Failed to fetch"));
    d.q.add(new Blob(["a"]), "web /home", 2);
    d.here.now = null;
    await d.q.pump();
    d.q.forget("u1");
    expect(d.q.waitingFor("u1")).toHaveLength(0);
    expect(removed).toEqual(["v1"]);
  });

  it("sends what was kept before a reload, and takes it out of the store once sent", async () => {
    const kept: VoiceJob = {
      id: "k1",
      file: new Blob(["k"]),
      name: "voice-note.webm",
      said_at: "2026-12-05T09:00:00Z",
      where: "web /home",
      seconds: 5,
      tries: 0,
      tenant_id: "t1",
      user_id: "u1",
    };
    const removed: string[] = [];
    const store: VoiceStore = {
      load: async () => [kept],
      put: async () => undefined,
      remove: async (id) => void removed.push(id),
    };
    const d = setup({ store });
    await d.q.load();
    expect(d.q.allKept(d.q.waiting)).toBe(true);
    await d.q.pump();
    expect(d.ids()).toEqual(["k1"]);
    expect(removed).toEqual(["k1"]);
  });

  it("tells every thing of a recording with several, once all have been read", async () => {
    const parts = [
      cmd({ id: "v1", part: 1, parts: 2, line: "Sale recorded" }),
      cmd({ id: "p2", part: 2, parts: 2, part_of: "v1", line: "Recorded ₦12,000 spent on diesel" }),
    ];
    const read: VoiceCommand[][] = [];
    const q = new VoiceQueue({
      send: async () => undefined,
      read: async (ids) => ids.map((id) => cmd({ id, part: 1, parts: 2 })),
      parts: async () => [parts[1] as VoiceCommand, parts[0] as VoiceCommand],
      onRead: (cs) => read.push(cs),
      onRefused: () => undefined,
      here: () => ({ tenant_id: "t1", user_id: "u1" }),
      newId: () => "v1",
      wait: async () => undefined,
    });
    q.add(new Blob(["a"]), "web /home", 2);
    await q.pump();
    await q.follow();
    expect(read).toHaveLength(1);
    expect(read[0]?.map((c) => c.id)).toEqual(["v1", "p2"]);
  });

  it("follows a command for two minutes from when its reading started", async () => {
    let clock = 0;
    const realNow = Date.now;
    Date.now = () => clock;
    try {
      let reads = 0;
      const q = new VoiceQueue({
        send: async () => undefined,
        // Not started for five minutes (others before it), then being read.
        read: async (ids) => {
          reads++;
          return ids.map((id) => cmd({ id, state: clock < 300_000 ? "received" : "heard" }));
        },
        onRead: () => undefined,
        onRefused: () => undefined,
        here: () => ({ tenant_id: "t1", user_id: "u1" }),
        newId: () => "v1",
        wait: async () => {
          clock += 30_000;
        },
      });
      q.add(new Blob(["a"]), "web /home", 2);
      await q.pump();
      await q.follow();
      // 5 minutes waiting, then 2 minutes being read, then given up.
      expect(clock).toBeGreaterThan(300_000 + FOLLOW_FOR_MS);
      expect(clock).toBeLessThanOrEqual(300_000 + FOLLOW_FOR_MS + 60_000);
      expect(reads).toBeGreaterThan(10);
      expect(q.reading).toBe(0);
    } finally {
      Date.now = realNow;
    }
  });

  it("sends nothing and tells nothing once stopped", async () => {
    const d = setup();
    d.q.stop();
    d.q.add(new Blob(["a"]), "web /home", 2);
    await d.q.pump();
    expect(d.ids()).toEqual([]);
  });
});

describe("quiet lines", () => {
  const line = (id: string, error = false): VoiceLine => ({ id, text: id, error, at: 0 });

  it("one line per thing read, up to three, Undo on what was recorded", () => {
    const one = voiceLinesFor([cmd({ id: "a", can_undo: true, made_kind: "sale" })], 1);
    expect(one).toHaveLength(1);
    expect(one[0]?.text).toBe("Sale recorded: 2 Bread, ₦1,000 cash");
    expect(one[0]?.undo).toEqual({ id: "a", made_kind: "sale" });
    expect(one[0]?.link).toEqual({ to: "/voice/a", text: "See it" });
    // Someone else's may not be undone from here.
    expect(voiceLinesFor([cmd({ can_undo: true, can_sort: false })], 1)[0]?.undo).toBeUndefined();
    // A question links to its command.
    const q = voiceLinesFor([cmd({ id: "q", state: "unsorted", words: "sold rice" })], 1)[0];
    expect(q?.link).toEqual({ to: "/voice/q", text: "Answer" });
    expect(q?.undo).toBeUndefined();
  });

  it("the head's words open the class with what was said (V4 gap 7)", () => {
    const head = voiceLinesFor([cmd({ id: "h", state: "answered", words: "approve JSS 1 results", answer: { lines: ["2 classes to check first"], see: "school_results", see_query: "class=c1&term=t1" } })], 1)[0];
    expect(head?.link).toEqual({ to: "/schools/results/t1/c1?said=approve%20JSS%201%20results", text: "Check" });
  });

  it("says each thing of one voice note, and how many more", () => {
    const two = voiceLinesFor(
      [cmd({ id: "a", part: 1, parts: 2 }), cmd({ id: "b", part: 2, parts: 2, part_of: "a", line: "Recorded ₦12,000 spent on diesel" })],
      1,
    );
    expect(two.map((l) => l.text)).toEqual([
      "From one voice note, 1 of 2: Sale recorded: 2 Bread, ₦1,000 cash",
      "From one voice note, 2 of 2: Recorded ₦12,000 spent on diesel",
    ]);
    const five = voiceLinesFor(
      [1, 2, 3, 4, 5].map((i) => cmd({ id: `p${i}`, part: i, parts: 5, part_of: i > 1 ? "p1" : undefined })),
      1,
    );
    expect(five).toHaveLength(VOICE_LINES_MAX);
    expect(five[2]?.text).toBe("From one voice note: 3 more things");
    expect(five[2]?.link?.to).toBe("/voice/p1");
  });

  it("a line saying something was not sent stays: a later one never takes its place", () => {
    let ls = withVoiceLines([], [line("bad", true)]);
    ls = withVoiceLines(ls, [line("a"), line("b")]);
    ls = withVoiceLines(ls, [line("c")]);
    expect(ls.map((l) => l.id)).toEqual(["bad", "b", "c"]);
    // The same one again is replaced, not added.
    ls = withVoiceLines(ls, [{ ...line("c"), text: "Undone" }]);
    expect(ls.map((l) => l.text)).toEqual(["bad", "b", "Undone"]);
  });
});

describe("a recording that ends after it started (VF3, VF4)", () => {
  it("keeps who said it and when, as it started, though the session ended meanwhile", () => {
    const { q, here } = setup();
    const startedAt = new Date("2026-12-21T09:00:00Z");
    const as = { here: here.now, at: startedAt };
    here.now = null; // a 401: the page that knew who it was is gone
    expect(q.add(new Blob(["x"]), "delivery TK-AAAA1", 3)).toBeNull();
    const job = q.add(new Blob(["x"]), "delivery TK-AAAA1", 3, "voice-command.webm", as);
    expect(job?.tenant_id).toBe("t1");
    expect(job?.user_id).toBe("u1");
    expect(job?.said_at).toBe("2026-12-21T09:00:00.000Z");
    expect(job?.where).toBe("delivery TK-AAAA1");
  });
});

describe("VF4: the web's queue says why, counts its own, wakes with the network", () => {
  it("keeps the server's words while it waits, and clears them once sent", async () => {
    let tries = 0;
    const said: string[] = [];
    const q: VoiceQueue = new VoiceQueue({
      send: async () => {
        if (tries++ === 0) throw Object.assign(new Error("voice commands are off for this business (Settings, Voice)"), { status: 409, body: {} });
      },
      read: async (ids) => ids.map((id) => cmd({ id })),
      onRead: () => undefined,
      onRefused: () => undefined,
      here: () => ({ tenant_id: "t1", user_id: "u1" }),
      newId: () => "w1",
      wait: async () => {
        said.push(q.why);
      },
    });
    q.add(new Blob(["a"]), "web /home", 3);
    await q.pump();
    expect(said[0]).toBe("voice commands are off for this business (Settings, Voice)");
    expect(q.waiting.length).toBe(0);
    expect(q.why).toBe("");
  });

  it("counts only this person's recordings toward the 200", () => {
    const d = setup();
    const at = new Date("2026-12-21T09:00:00Z");
    const others = { here: { tenant_id: "t1", user_id: "u2" }, at };
    for (let i = 0; i < 200; i++) expect(d.q.add(new Blob(["x"]), "web /home", 1, "voice-command.webm", others)).not.toBeNull();
    expect(d.q.add(new Blob(["x"]), "web /home", 1, "voice-command.webm", others)).toBeNull();
    expect(d.q.add(new Blob(["y"]), "web /home", 1, "voice-command.webm", { at })).not.toBeNull();
  });

  it("wakes its wait when the network is back", async () => {
    let first = true;
    const sent: string[] = [];
    const q = new VoiceQueue({
      send: async (form) => {
        if (first) {
          first = false;
          throw Object.assign(new Error("offline"), { status: 0 });
        }
        sent.push(String(form.get("id")));
      },
      read: async (ids) => ids.map((id) => cmd({ id })),
      onRead: () => undefined,
      onRefused: () => undefined,
      here: () => ({ tenant_id: "t1", user_id: "u1" }),
      newId: () => "w1",
    });
    q.add(new Blob(["a"]), "web /home", 3);
    const pumped = q.pump();
    await new Promise((r) => setTimeout(r, 20));
    expect(sent).toEqual([]);
    q.wake();
    await pumped;
    expect(sent).toEqual(["w1"]);
    q.stop?.();
  });
});

describe("how long it took (VT11)", () => {
  /** A queue on a clock of its own: sending takes 400 ms, each asking after 2 s. */
  function timedQueue() {
    const told: [string, number, number][] = [];
    const fails: Error[] = [];
    let ms = 1_000;
    let n = 0;
    const d = {
      told,
      fails,
      q: null as unknown as VoiceQueue,
    };
    d.q = new VoiceQueue({
      send: async () => {
        ms += 400;
        const f = fails.shift();
        if (f) throw f;
      },
      read: async (ids) => ids.map((id) => cmd({ id, state: "recorded" })),
      onRead: () => undefined,
      onRefused: () => undefined,
      onShown: (id, sent, shown) => told.push([id, sent, shown]),
      here: () => ({ tenant_id: "t1", user_id: "u1" }),
      newId: () => `v${++n}`,
      clock: () => ms,
      wait: async (by) => {
        ms += by;
      },
    });
    return d;
  }

  it("tells from the end of speaking to sent and to its line, once", async () => {
    const d = timedQueue();
    d.q.add(new Blob(["a"]), "web /home", 3);
    await d.q.pump();
    await d.q.follow();
    await d.q.follow();
    expect(d.told).toEqual([["v1", 400, 2_400]]);
  });

  it("does not time one that did not go at the first try, nor those behind it", async () => {
    const d = timedQueue();
    d.fails.push(fail(503));
    d.q.add(new Blob(["a"]), "web /home", 3);
    d.q.add(new Blob(["b"]), "web /home", 3);
    await d.q.pump();
    await d.q.follow();
    expect(d.told).toEqual([]);
    d.q.add(new Blob(["c"]), "web /home", 3);
    await d.q.pump();
    await d.q.follow();
    expect(d.told.map((t) => t[0])).toEqual(["v3"]);
  });

  it("does not time one the person walked away from", async () => {
    const d = timedQueue();
    d.q.add(new Blob(["a"]), "web /home", 3);
    d.q.untime();
    await d.q.pump();
    await d.q.follow();
    expect(d.told).toEqual([]);
  });
});
