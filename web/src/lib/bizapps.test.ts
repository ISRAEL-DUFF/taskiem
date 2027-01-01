import { describe, expect, it } from "vitest";
import { appCommands, appInside, appNextLook, appOld, appPace, appPaySays, appSeesWords, appSentWords, appStale, appsNamed, appTroubleWords, appTryAgain, appWaits, isFigure, keepChosen, linkHost, parseAppCard, type PersonApp } from "./bizapps";

const gorro: PersonApp = {
  handle: "gorro",
  name: "Gorro",
  about: "Save, borrow and ajo",
  colour: "green",
  company: "Gorro Technologies Ltd",
  status: "live",
  added: true,
  commands: [
    { name: "balance", title: "Balance" },
    { name: "save", title: "Save money", about: "Add to your savings" },
  ],
};

describe("business apps", () => {
  it("finds those added by the start of their word, and one more only by all of it", () => {
    expect(appsNamed("gor", [gorro]).map((s) => s.name)).toEqual(["Gorro"]);
    expect(appsNamed("kudi", [gorro])).toEqual([]);
    const kudi = { ...gorro, handle: "kudi", name: "Kudi", added: false };
    expect(appsNamed("kudi", [gorro], kudi)[0]).toMatchObject({ id: "kudi", sub: "Save, borrow and ajo · Not added yet" });
    expect(appsNamed("gorro", [gorro], gorro)).toHaveLength(1);
  });

  it("offers what an app does after its name", () => {
    expect(appInside("/gorro sa", [gorro])).toMatchObject({ rest: "sa" });
    expect(appInside("/gorro save 500", [gorro])).toBeNull();
    expect(appInside("/kudi ", [gorro])).toBeNull();
    expect(appCommands(gorro, "")[0]?.items.map((s) => s.body)).toEqual(["/gorro", "/gorro balance", "/gorro save"]);
    expect(appCommands(gorro, "sa")[0]?.items.map((s) => s.body)).toEqual(["/gorro save"]);
    expect(appCommands(gorro, "zz")).toEqual([]);
  });

  it("offers the command typed in full first", () => {
    const more = { ...gorro, commands: [{ name: "saved", title: "Saved" }, { name: "save", title: "Save money" }] };
    expect(appCommands(more, "save")[0]?.items.map((s) => s.body)).toEqual(["/gorro save", "/gorro saved"]);
  });

  it("says how old an answer is, what became of a request, and where a link goes", () => {
    const now = Date.parse("2026-12-29T12:00:00Z");
    const c = { at: "2026-12-29T10:00:00Z", reads: true, command: "balance" };
    expect(appStale(c, now)).toBe(true);
    expect(appStale({ ...c, at: "2026-12-29T11:30:00Z" }, now)).toBe(false);
    expect(appStale({ ...c, reads: false }, now)).toBe(false);
    expect(appOld(c, now)).toBe(false);
    expect(appOld({ at: "2026-12-20T10:00:00Z" }, now)).toBe(true);
    expect(appSentWords("trouble", "nonsense")).toBe("It answered something we could not show");
    expect(appSentWords("trouble", "down")).toBe("It did not answer");
    expect(appSentWords("expired")).toBe("It waited too long");
    expect(linkHost("https://www.gorro.example/help")).toBe("gorro.example");
    expect(linkHost("no")).toBe("");
  });

  it("reads a card, and says what is wrong in words", () => {
    expect(parseAppCard("{")).toBeNull();
    expect(parseAppCard('{"view":"answer"}')).toBeNull();
    expect(parseAppCard('{"view":"answer","name":"Gorro"}')).toMatchObject({ view: "answer", handle: "" });
    expect(appTroubleWords({ name: "Gorro", trouble: "slow" })).toBe("Gorro is not answering now.");
    expect(appTroubleWords({ name: "Gorro", trouble: "stopped", note: "People were asked for their PIN." })).toBe("Taskiem has paused Gorro. People were asked for their PIN.");
    expect(appTryAgain({ trouble: "down", command: "balance" })).toBe(true);
    expect(appTryAgain({ trouble: "stopped", command: "balance" })).toBe(false);
    expect(appTroubleWords({ name: "Gorro", trouble: "unheard" })).toBe("Gorro has not confirmed payments for a week, so we stopped its app.");
    // Some of it may have been done: never a button that does it again.
    expect(appTroubleWords({ name: "Gorro", trouble: "unfinished" })).toContain("ask Gorro before you try again");
    expect(appTryAgain({ trouble: "unfinished", command: "book" })).toBe(false);
  });

  it("says what waits for the person, in place of what the app does", () => {
    expect([undefined, 0, 1, 2].map((waits) => appWaits({ waits }))).toEqual(["", "", "Waits for you", "2 wait for you"]);
  });

  it("looks again while a payment may move on, rarer and never given up", () => {
    const pay = (state: string) => ({ view: "pay", state });
    expect(appPace(pay("asked"), false)).toBe("");
    expect(appPace(pay("asked"), true)).toBe("slow");
    expect(["paying", "telling", "checking"].map((s) => appPace(pay(s), false))).toEqual(["quick", "quick", "quick"]);
    expect(["later", "paid", "declined"].map((s) => appPace(pay(s), true))).toEqual(["", "", ""]);
    expect(appPace({ view: "waiting", state: "working" }, false)).toBe("quick");
    expect([0, 10, 41, 4000].map((n) => appNextLook("quick", n))).toEqual([4000, 15_000, 60_000, 60_000]);
    expect([0, 20, 4000].map((n) => appNextLook("slow", n))).toEqual([15_000, 60_000, 60_000]);
  });

  it("says what became of money sent for a payment that is over", () => {
    const p = { id: "p", amount_kobo: 500_000, for: "Rent", to: "Gorro Ltd", until: "" };
    const note = "It came too late, so ₦5,000 went back to your wallet.";
    expect(appPaySays({ name: "Gorro", state: "declined" }, p)).toBe("You said not now. Nothing was paid.");
    expect(appPaySays({ name: "Gorro", state: "declined", note }, p)).toBe(`You said not now. ${note}`);
    expect(appPaySays({ name: "Gorro", state: "cancelled", note }, p)).toBe(`Gorro is not asking for this any more. ${note}`);
  });

  it("clears every list down the line from what changed", () => {
    const live = { city: ["state"], area: ["city"], street: ["area"], time: [] };
    const was = { state: "Lagos", city: "Ikeja", area: "Alausa", street: "s1", time: "9" };
    expect(keepChosen(live, was, { ...was, state: "Oyo" })).toEqual({ state: "Oyo", time: "9" });
    expect(keepChosen(live, was, { ...was, area: "Opebi" })).toEqual({ state: "Lagos", city: "Ikeja", area: "Opebi", time: "9" });
    expect(keepChosen(live, was, { ...was, time: "10" })).toEqual({ ...was, time: "10" });
  });

  it("says what is seen, and which title is a figure", () => {
    expect(appSeesWords([])).toBe("None of your details");
    expect(appSeesWords(["email", "name", "phone"])).toBe("Your name, phone number and email");
    expect(isFigure("₦105,000")).toBe(true);
    expect(isFigure("Waybill 4471")).toBe(false);
  });
});
