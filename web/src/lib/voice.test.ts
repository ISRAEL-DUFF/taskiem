import { describe, expect, it } from "vitest";
import { voiceNoteOnWords, voiceDoneWords, voiceJoinCustomers, voiceMakeLacks, voiceMakeStart, groupedNumber, accountProblem, numberProblem, nameWritten, payAskOf, payAskWords, voicePayChoices, voicePayOpens, voicePayRanOut, heldWords, toSort, voiceInTab, voiceAboutPath, voiceAboutWords, voiceClock, voiceDayWords, voiceFillPath, voiceMadePath, voiceMinutes, voiceMonthOver, voiceMonthWords, voiceNotice, voiceSortWords, voiceStateWords, voiceTitle, voiceUndoWords, voicePartWords, voiceSeePath, voiceSeeWords, voiceFileName, voiceFirstOf, type VoiceCommand } from "./voice";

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
    expect(voiceTitle(cmd({ state: "held", action: "auto.run" }))).toBe("Run to check");
    expect(voiceTitle(cmd({ twice: true }))).toBe("Said twice?");
    expect(voiceTitle(cmd({ twice: true, twice_seen: true }))).toBe("Recorded");
  });
  it("says what waits to be sorted", () => {
    expect(voiceSortWords({ unsorted: 2, held: 1, ready_to_pay: 1 })).toBe("2 to answer · 1 message · 1 to pay");
    expect(voiceSortWords({ held: 3, waiting: 1, twice: 1 })).toBe("3 messages · 1 waiting for a tap · 1 said twice?");
    expect(voiceSortWords({ held: 1, to_run: 2 })).toBe("1 message · 2 to run");
    expect(voiceSortWords(undefined)).toBe("");
  });
  it("knows what is to sort", () => {
    expect(toSort(cmd())).toBe(false);
    expect(toSort(cmd({ state: "waiting" }))).toBe(true);
    expect(toSort(cmd({ twice: true }))).toBe(true);
    expect([cmd(), cmd({ state: "note" }), cmd({ state: "held" })].map((c) => (["to_sort", "notes", "all"] as const).filter((t) => voiceInTab(c, t)))).toEqual([["all"], ["notes", "all"], ["to_sort", "all"]]);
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
    expect(voiceSeeWords("owing")).toBe("See your debtors");
    expect(voiceSeeWords(undefined)).toBe("See it");
    // A page asked for by name (VT7), and only one of this app's.
    expect(voiceSeePath("page", "name=Payroll&path=%2Fpayroll")).toBe("/payroll");
    expect(voiceSeePath("page", "name=Hand+over&path=%2Fchat%3Ftool%3Dhandover%26with%3Dtaskiem")).toBe("/chat?tool=handover&with=taskiem");
    expect(voiceSeeWords("page", "name=Hand+over&path=%2Fchat")).toBe("Open Hand over");
    for (const bad of ["", "path=https%3A%2F%2Fevil.test", "path=%2F%2Fevil.test", "path=%2F%5Cevil.test", "path=javascript%3Aalert(1)"]) expect(voiceSeePath("page", bad)).toBe("/home");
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

describe("heldWords", () => {
  it("names a held run Run, a held message Send (VC5)", () => {
    expect(heldWords({ action: "auto.run" })).toEqual({ go: "Run", stop: "Don't run" });
    expect(heldWords({ action: "owe.send" })).toEqual({ go: "Send", stop: "Don't send" });
  });
});

describe("paying by voice (§38)", () => {
  const pay = cmd({ state: "ready_to_pay", action: "pay.person", made_kind: "payment", made_id: "p1", line: "Ready to pay ₦2,000 to Mum.\nThe bank says GRACE OKAFOR.", words: "send 2k to mum" });
  const which = cmd({
    state: "unsorted",
    action: "pay.person",
    question: "Which account for @mum?",
    choices: [
      { label: "GTB: ••6789", value: "t:1" },
      { label: "Continue in chat", value: "continue" },
    ],
  });
  it("opens for a payment, or the question of which account", () => {
    expect(voicePayOpens(pay)).toBe(true);
    expect(voicePayOpens(which)).toBe(true);
    expect(voicePayChoices(which).map((c) => c.value)).toEqual(["t:1"]);
    expect(voicePayOpens(cmd())).toBe(false);
    expect(voicePayOpens({ ...pay, can_sort: false })).toBe(false);
    expect(voicePayOpens({ ...pay, parts: 2 })).toBe(false);
    expect(voicePayOpens({ ...which, choices: [{ label: "Continue in chat", value: "continue" }] })).toBe(false);
  });
  it("asks for the one thing missing (§39)", () => {
    const ask = { need: "number", why: "digits", amount_kobo: 300000, number: "012345678", bank: "Access Bank" } as const;
    const c = { ...which, choices: [{ label: "Continue in chat", value: "continue" }], pay_ask: ask };
    expect(voicePayOpens(c)).toBe(true);
    expect(payAskOf({ ...c, state: "ready_to_pay" })).toBeUndefined();
    expect(payAskWords(ask)).toEqual({ title: "A digit is missing", sub: "₦3,000 · Access Bank", why: "I heard 9 digits. Account numbers have 10." });
    expect(payAskWords({ ...ask, number: "01234567890" }).title).toBe("Check the number");
    expect(payAskWords({ ...ask, why: "bank", number: "0123456789" }).why).toBe("This is not an Access Bank number. One digit may be wrong.");
    expect(payAskWords({ ...ask, why: "bank", bank: "UBA" }).why).toBe("This is not a UBA number. One digit may be wrong.");
    expect(payAskWords({ ...ask, why: "none" }).why).toBe("Access Bank has no account with this number. One digit may be wrong.");
    expect(payAskWords({ need: "bank", amount_kobo: 300000, number: "0123456784" })).toEqual({ title: "Which bank?", sub: "₦3,000 to 0123 456 784", why: "" });
    expect(payAskWords({ need: "amount", category: "airtime", number: "08031234567" }).title).toBe("How much airtime?");
    expect(payAskWords({ need: "number", category: "airtime", amount_kobo: 50000, number: "0803123456" })).toEqual({ title: "Check the phone number", sub: "₦500 airtime", why: "" });
    expect(payAskWords({ need: "number", category: "electricity" }).title).toBe("Which meter number?");
    expect(numberProblem("0803123456", "airtime")).toBe("That is 10 digits. Phone numbers have 11.");
    expect(numberProblem("08031234567", "airtime")).toBeUndefined();
    expect(numberProblem("012345678")).toBe("That is 9 digits. Account numbers have 10.");
    expect(numberProblem("45012345678", "electricity")).toBeUndefined();
    expect(accountProblem("0123 456 789 GTBank")).toBeUndefined();
    expect(accountProblem("0123456789 9PSB")).toBeUndefined();
    expect(accountProblem("@tunde")).toBeUndefined();
    expect(accountProblem("012345678 GTBank")).toBe("That is 9 digits. Account numbers have 10.");
    expect(accountProblem("0123456789")).toBe("Add the bank after the number, like 0123456789 GTBank.");
    expect(accountProblem("Tunde")).toBe("Type the account number and the bank, like 0123456789 GTBank.");
  });
  it("writes a number and a name as people do", () => {
    expect(groupedNumber("08031234567")).toBe("0803 123 4567");
    expect(groupedNumber("012345678")).toBe("0123 456 78");
    expect(nameWritten("BAYO RICE-MILLS (NIG) LTD")).toBe("Bayo Rice-Mills (Nig) Ltd");
    expect(nameWritten("Mum")).toBe("Mum");
  });
  it("says so in its quiet line, and when it ran out", () => {
    expect(voiceNotice(pay)).toEqual({ text: "Ready to pay ₦2,000 to Mum.", kind: "info", linkText: "Pay" });
    expect(voicePayRanOut(pay)).toBe(false);
    expect(voicePayRanOut({ ...pay, payment: { status: "prepared", amount_kobo: 200000, ran_out: true } })).toBe(true);
  });
});

describe("voiceFileName", () => {
  it("is when it was said, with the ending its type plays by", () => {
    const said = new Date(2026, 11, 26, 9, 5).toISOString();
    expect(voiceFileName(said, "audio/webm;codecs=opus")).toBe("voice-2026-12-26-0905.webm");
    expect(voiceFileName(said, "audio/mp4")).toBe("voice-2026-12-26-0905.m4a");
    expect(voiceFileName(said, "")).toBe("voice-2026-12-26-0905.m4a");
  });
});

describe("a note made into something", () => {
  const now = new Date(2026, 11, 31, 10);
  const note = (o = {}) => ({ words: "note the caterer wants the big cooler", links: [], ...o }) as Parameters<typeof voiceMakeStart>[1];
  it("starts with words the server makes one of", () => {
    expect(voiceMakeStart("debt", note({ links: [{ kind: "customer", id: "1", name: "Ada Obi" }] }), now)).toBe("Ada Obi owes ");
    expect(voiceMakeStart("task", note({ links: [{ kind: "staff", id: "2", name: "Sam" }] }), now)).toBe("Tell Sam to the caterer wants the big cooler");
    expect(voiceMakeStart("reminder", note(), now)).toBe("Remind me to the caterer wants the big cooler");
    expect(voiceMakeStart("reminder", note({ about_on: "2027-01-05" }), now)).toBe("Remind me on 5 January: the caterer wants the big cooler");
    expect(voiceMakeStart("reminder", note({ about_on: "2026-12-30" }), now)).toBe("Remind me to the caterer wants the big cooler");
    expect(voiceMakeStart("reminder", note({ words: "noted that the gas is low" }), now)).toBe("Remind me to noted that the gas is low");
  });
  it("asks for the name they lack", () => {
    expect(voiceMakeLacks(voiceMakeStart("debt", note(), now))?.at).toBe(0);
    expect(voiceMakeLacks(voiceMakeStart("task", note(), now))?.at).toBe(5);
    expect(voiceMakeLacks("Bisi owes 3,000")).toBeNull();
    expect(voiceMakeLacks("Tell Sam to buy ice")).toBeNull();
  });
  it("finds those who owe too, each name once", () => {
    const chats = [{ id: "c1", name: "Zainab Musa", sub: "" }];
    const owing = [{ customer_id: "k1", name: "Zainab Musa" }, { customer_id: "k2", name: "Musa Bello" }, { customer_id: "k3", name: "Halima" }];
    expect(voiceJoinCustomers(chats, owing, "musa").map((c) => c.id)).toEqual(["c1", "k2"]);
  });
});

describe("what was done, in words", () => {
  it("one undone never reads as recorded", () => {
    expect(voiceDoneWords({ state: "undone", line: "Recorded S-1: 1 asun, ₦5,000 in cash." })).toBe("Undone: Recorded S-1: 1 asun, ₦5,000 in cash.");
    expect(voiceDoneWords({ state: "undone", line: "Undone: 1 asun" })).toBe("Undone: 1 asun");
    expect(voiceDoneWords({ state: "undone", line: "" })).toBe("Undone");
  });
  it("a payment let go never reads as ready", () => {
    expect(voiceDoneWords({ state: "nothing", line: "Ready to pay ₦1,100 to Bayo.\nThe fee shows after paying." })).toBe("Let go, nothing was paid: pay ₦1,100 to Bayo.");
    expect(voiceDoneWords({ state: "ready_to_pay", line: "Ready to pay ₦1,100 to Bayo." })).toBe("Ready to pay ₦1,100 to Bayo.");
  });
  it("a note is by who said it", () => {
    const n = { said_at: new Date(2026, 11, 31, 9).toISOString(), links: [], by: { id: "u2", name: "Sam" } };
    expect(voiceNoteOnWords(n, new Date(2026, 11, 31, 10), "u1")).toBe("Sam’s note today");
    expect(voiceNoteOnWords(n, new Date(2026, 11, 31, 10), "u2")).toBe("Your note today");
  });
});
