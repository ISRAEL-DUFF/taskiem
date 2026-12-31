import { describe, expect, it } from "vitest";
import { appCommands, appInside, appSeesWords, appsNamed, appTroubleWords, appTryAgain, isFigure, parseAppCard, type PersonApp } from "./bizapps";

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

  it("reads a card, and says what is wrong in words", () => {
    expect(parseAppCard("{")).toBeNull();
    expect(parseAppCard('{"view":"answer"}')).toBeNull();
    expect(parseAppCard('{"view":"answer","name":"Gorro"}')).toMatchObject({ view: "answer", handle: "" });
    expect(appTroubleWords({ name: "Gorro", trouble: "slow" })).toBe("Gorro is not answering now.");
    expect(appTroubleWords({ name: "Gorro", trouble: "stopped", note: "People were asked for their PIN." })).toBe("Taskiem has paused Gorro. People were asked for their PIN.");
    expect(appTryAgain({ trouble: "down", command: "balance" })).toBe(true);
    expect(appTryAgain({ trouble: "stopped", command: "balance" })).toBe(false);
    // Some of it may have been done: never a button that does it again.
    expect(appTroubleWords({ name: "Gorro", trouble: "unfinished" })).toContain("ask Gorro before you try again");
    expect(appTryAgain({ trouble: "unfinished", command: "book" })).toBe(false);
  });

  it("says what is seen, and which title is a figure", () => {
    expect(appSeesWords([])).toBe("None of your details");
    expect(appSeesWords(["email", "name", "phone"])).toBe("Your name, phone number and email");
    expect(isFigure("₦105,000")).toBe(true);
    expect(isFigure("Waybill 4471")).toBe(false);
  });
});
