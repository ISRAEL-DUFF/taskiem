import { describe, expect, it } from "vitest";
import { appSections, exampleSays, listingStands, searchWords, ticksAfter, type AppListing, type FoundApp } from "./discoverapps";

const app = (handle: string, added = false, known = false): FoundApp => ({ handle, name: handle, line: "", company: "", added, known });
const listing = (over: Partial<AppListing> = {}): AppListing => ({
  on: true,
  draft: { kind: "money", line: "Savings", words: [], shown: [] },
  examples: [],
  waiting: false,
  changed: false,
  kinds: [],
  can_example: true,
  app_live: true,
  can_publish: true,
  open: true,
  from: 10,
  ...over,
});
const live = { kind: "money", line: "Savings", words: [], examples: [] };

describe("apps in Discover", () => {
  it("puts yours first, then businesses you know, and says More only after them", () => {
    expect(appSections([app("a"), app("b", true), app("c", false, true)]).map((s) => [s.title, s.apps.map((a) => a.handle)])).toEqual([
      ["Yours", ["b"]],
      ["From businesses you know", ["c"]],
      ["More apps", ["a"]],
    ]);
    expect(appSections([app("a")]).map((s) => s.title)).toEqual(["Apps for your chat"]);
    expect(appSections([])).toEqual([]);
  });
  it("reads the words typed with commas", () => {
    expect(searchWords(" save money, ajo,, \nloan ")).toEqual(["save money", "ajo", "loan"]);
  });
  it("says what an example shows", () => {
    expect(exampleSays({ command: "plan", title: "A saving plan", answer: { type: "progress", title: "Rent", progress: { value: "₦35,000", target: "₦100,000", percent: 35 } } })).toBe("Rent, ₦35,000 of ₦100,000");
    expect(exampleSays({ command: "home", title: "Home", answer: { type: "home", tiles: [{ label: "Savings", value: "₦45,000" }] } })).toBe("Savings ₦45,000");
  });
  it("says where the listing stands", () => {
    expect(listingStands(listing())).toBeUndefined();
    expect(listingStands(listing({ app_live: false }))?.words).toContain("not answering");
    expect(listingStands(listing({ note: "Say what it costs." }))).toEqual({ words: "Taskiem says: Say what it costs.", bad: true });
    expect(listingStands(listing({ waiting: true, note: "Old" }))?.words).toBe("Taskiem is looking at it. We tell you when it is done.");
    expect(listingStands(listing({ live, open: false }))?.words).toContain("once 10 are there");
    expect(listingStands(listing({ live }))?.words).toBe("People can find your app in Discover.");
    expect(listingStands(listing({ live, changed: true }))?.words).toContain("until you send it");
    expect(listingStands(listing({ live, on: false }))?.words).toContain("out of Discover");
  });

  it("keeps the ticks not saved when the examples are made again", () => {
    const ex = (...c: string[]) => c.map((command) => ({ command, title: command, answer: { type: "card" } }));
    const n = { examples: ex("home", "ride"), draft: { kind: "", line: "", words: [], shown: ["home", "ride"] } };
    expect(ticksAfter([], [], n)).toEqual(["home", "ride"]);
    expect(ticksAfter(["ride"], ["home", "ride"], n)).toEqual(["ride"]);
    expect(ticksAfter(["ride", "gone"], ["home"], n)).toEqual(["ride"]);
    expect(ticksAfter([], ["home"], n)).toEqual([]);
    expect(ticksAfter(["gone"], ["home"], n)).toEqual(["home", "ride"]);
  });
});
