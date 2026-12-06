import { describe, expect, it } from "vitest";
import { toSort, voiceAboutPath, voiceAboutWords, voiceClock, voiceDayWords, voiceFillPath, voiceMadePath, voiceMinutes, voiceMonthOver, voiceMonthWords, voiceNotice, voiceSortWords, voiceStateWords, voiceTitle, voiceUndoWords, voicePartWords, voiceSeePath, voiceSeeWords, voiceFirstOf, type VoiceCommand } from "./voice";
import { VoiceQueue, refusedForGood } from "./voiceQueue";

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

describe("voice words", () => {
  it("names what became of a command", () => {
    expect(voiceStateWords(cmd())).toBe("Recorded");
    expect(voiceStateWords(cmd({ state: "held" }))).toBe("Held: not sent yet");
    expect(voiceStateWords(cmd({ state: "heard" }))).toBe("Being read");
  });
  it("titles a command by what it waits for", () => {
    expect(voiceTitle(cmd({ state: "unsorted", reason: "Nothing was heard" }))).toBe("I didn't catch that one");
    expect(voiceTitle(cmd({ state: "unsorted", reason: "No item called Brd" }))).toBe("I have a question");
    expect(voiceTitle(cmd({ state: "held" }))).toBe("Message to check");
    expect(voiceTitle(cmd({ twice: true }))).toBe("Said twice?");
    expect(voiceTitle(cmd({ twice: true, twice_seen: true }))).toBe("Recorded");
  });
  it("says what waits to be sorted", () => {
    expect(voiceSortWords({ unsorted: 2, held: 1, ready_to_pay: 1 })).toBe("2 to answer · 1 message · 1 to pay");
    expect(voiceSortWords({ held: 3, waiting: 1, twice: 1 })).toBe("3 messages · 1 waiting for a tap · 1 said twice?");
    expect(voiceSortWords(undefined)).toBe("");
  });
  it("knows what is to sort", () => {
    expect(toSort(cmd())).toBe(false);
    expect(toSort(cmd({ state: "waiting" }))).toBe(true);
    expect(toSort(cmd({ twice: true }))).toBe(true);
  });
  it("tells a read command in a quiet line", () => {
    expect(voiceNotice(cmd())).toEqual({ text: "Sale recorded: 2 Bread, ₦1,000 cash", kind: "success", linkText: "See it" });
    expect(voiceNotice(cmd({ state: "unsorted", reason: "No item called Brd", words: "sold brd" }))).toEqual({
      text: "A question about “sold brd”",
      kind: "info",
      linkText: "Answer",
    });
    expect(voiceNotice(cmd({ state: "held", reason: "Not sent yet", words: "invoice acme" })).linkText).toBe("Check");
    expect(voiceNotice(cmd({ state: "note", words: "Ada will pay on Friday" }))).toEqual({ text: "Kept as a note: Ada will pay on Friday", kind: "success", linkText: "See it" });
  });
  it("says what a note is about, and what is kept is not a failure (§25)", () => {
    expect(voiceStateWords(cmd({ state: "nothing" }))).toBe("Kept, nothing to do");
    expect(voiceStateWords(cmd({ state: "note" }))).toBe("Kept as a note");
    expect(voiceTitle(cmd({ state: "note" }))).toBe("Note");
    expect(voiceDayWords("2026-12-11")).toBe("Friday 11 December");
    expect(voiceAboutWords({ links: [{ kind: "customer", id: "key:book:1", name: "Ada Obi" }], about_on: "2026-12-11" })).toBe("Ada Obi · Friday 11 December");
    expect(voiceAboutPath({ kind: "customer", id: "key:book:1", name: "Ada Obi" })).toBe("/voice/about?about=customer%3Akey%3Abook%3A1&name=Ada+Obi");
  });
  it("shows lengths, minutes and where a record is", () => {
    expect(voiceClock(7)).toBe("0:07");
    expect(voiceClock(62)).toBe("1:02");
    expect(voiceMinutes(61)).toBe(2);
    expect(voiceMadePath(cmd({ made_kind: "sale", made_id: "s1" }))).toBe("/storefront/stock");
    expect(voiceMadePath(cmd({ state: "ready_to_pay", made_kind: "payment", made_id: "p1" }))).toBe("/payments/p1");
    expect(voiceMadePath(cmd())).toBeNull();
  });
  it("says several things in one, and where an answer is from (§27)", () => {
    expect(voicePartWords({ part: 2, parts: 3 })).toBe("2 of 3");
    expect(voicePartWords({ part: 1, parts: 1 })).toBe("");
    expect(voicePartWords({})).toBe("");
    expect(voiceFirstOf({ id: "b", part_of: "a" })).toBe("a");
    expect(voiceFirstOf({ id: "a" })).toBe("a");
    expect(voiceSeePath("money")).toBe("/money");
    expect(voiceSeePath("bills")).toBe("/bills");
    expect(voiceSeeWords("owing")).toBe("See who owes you");
    expect(voiceSeeWords(undefined)).toBe("See it");
  });
});

describe("voice queue", () => {
  const deps = () => {
    const sent: string[] = [];
    const read: VoiceCommand[] = [];
    const refused: string[] = [];
    let fail: unknown[] = [];
    let n = 0;
    const states = new Map<string, string>();
    const q = new VoiceQueue({
      send: async (form) => {
        const f = fail.shift();
        if (f) throw f;
        sent.push(String(form.get("id")));
        expect(form.get("where")).toBe("web /stock");
        expect(form.get("file")).toBeInstanceOf(Blob);
      },
      read: async (ids) => ids.map((id) => cmd({ id, state: states.get(id) ?? "heard" })),
      onRead: (c) => read.push(c),
      onRefused: (job) => refused.push(job.id),
      newId: () => `v${++n}`,
      now: () => new Date("2026-12-05T10:00:00Z"),
      wait: async () => {
        // Read once a wait has passed.
        for (const id of sent) states.set(id, "recorded");
      },
    });
    return { q, sent, read, refused, setFail: (f: unknown[]) => (fail = f) };
  };

  it("sends in the order said, then tells each once read", async () => {
    const d = deps();
    d.q.add(new Blob(["a"]), "web /stock", 3);
    d.q.add(new Blob(["b"]), "web /stock", 4);
    await d.q.pump();
    await d.q.follow();
    expect(d.sent).toEqual(["v1", "v2"]);
    expect(d.read.map((c) => c.id).sort()).toEqual(["v1", "v2"]);
    expect(d.q.waiting.length).toBe(0);
    expect(d.q.reading).toBe(0);
  });

  it("tries again when the line drops, and gives up on a refusal", async () => {
    const d = deps();
    d.setFail([new TypeError("Failed to fetch"), Object.assign(new Error("Too long"), { status: 413 })]);
    d.q.add(new Blob(["a"]), "web /stock", 3);
    d.q.add(new Blob(["b"]), "web /stock", 4);
    await d.q.pump();
    expect(d.refused).toEqual(["v1"]);
    expect(d.sent).toEqual(["v2"]);
  });

  it("knows which refusals are for good", () => {
    expect(refusedForGood({ status: 413 })).toBe(true);
    expect(refusedForGood({ status: 429 })).toBe(false);
    expect(refusedForGood({ status: 502 })).toBe(false);
    expect(refusedForGood(new TypeError("Failed to fetch"))).toBe(false);
  });
});

describe("what a command made, undone, filled in", () => {
  it("opens each kind of record on its own page", () => {
    expect(voiceMadePath(cmd({ made_kind: "invoice", made_id: "i1" }))).toBe("/invoices/i1");
    expect(voiceMadePath(cmd({ made_kind: "debt", made_id: "i2" }))).toBe("/invoices/i2");
    expect(voiceMadePath(cmd({ made_kind: "money", made_id: "e1" }))).toBe("/money/transactions/e1");
    expect(voiceMadePath(cmd({ made_kind: "debt_payment", made_id: "e2" }))).toBe("/money/transactions/e2");
    expect(voiceMadePath(cmd({ made_kind: "stock", made_id: "m1" }))).toBe("/storefront/stock");
    expect(voiceMadePath(cmd({ made_kind: "", made_id: undefined }))).toBeNull();
  });

  it("says what Undo puts back", () => {
    expect(voiceUndoWords(cmd({ made_kind: "sale" }))).toBe("Undo this sale");
    expect(voiceUndoWords(cmd({ made_kind: "invoice" }))).toBe("Undo this invoice");
    expect(voiceUndoWords(cmd({ made_kind: "debt_payment" }))).toBe("Undo this payment");
  });

  it("fills a command in on the page its action is made on", () => {
    expect(voiceFillPath({ action: "sales.sell" })).toBe("/storefront/stock");
    expect(voiceFillPath({ action: "money.spent" })).toBe("/money/entries");
    expect(voiceFillPath({ action: "money.invoice" })).toBe("/invoices/new");
    expect(voiceFillPath({})).toBe("/home");
  });

  it("says the month against the plan's minutes", () => {
    expect(voiceMonthWords({ seconds: 61, commands: 3, people: 1, limit_minutes: 300 })).toBe("2 of 300");
    expect(voiceMonthWords({ seconds: 61, commands: 3, people: 1 })).toBe("2");
    expect(voiceMonthOver({ seconds: 18_000, commands: 3, people: 1, limit_minutes: 300 })).toBe(true);
    expect(voiceMonthOver({ seconds: 18_000, commands: 3, people: 1, limit_minutes: 0 })).toBe(false);
  });
});
