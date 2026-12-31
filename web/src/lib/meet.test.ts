import { describe, expect, it } from "vitest";
import { blockWords, factsLine, firstWords, meetPlaces, sinceWords, type LinkFacts } from "./meet";

const facts = (more: Partial<LinkFacts> = {}): LinkFacts => ({
  business: "b",
  name: "Rivers Foods",
  category: "Restaurant",
  area: "Surulere, Lagos",
  since: "2026-03-14T09:00:00Z",
  connected: false,
  first: { reference: "PO-0001", at: "2026-12-28T09:00:00Z", bought: false },
  ...more,
});

describe("what a business not connected is known by", () => {
  it("says what it is, where, and since when", () => {
    expect(factsLine(facts())).toBe("Restaurant · Surulere, Lagos · on Taskiem since March 2026");
    expect(factsLine(facts({ category: undefined, area: "" }))).toBe("On Taskiem since March 2026");
    expect(sinceWords(facts({ since: "" }))).toBe("");
  });
  it("says when it first ordered", () => {
    const now = new Date("2026-12-28T15:00:00Z");
    expect(firstWords(facts(), now)).toBe("first ordered today");
    expect(firstWords(facts({ first: { reference: "PO-1", at: "2026-12-11T09:00:00Z", bought: true } }), now)).toBe("first ordered on 11 Dec");
    expect(firstWords(facts({ first: undefined }), now)).toBe("");
  });
  it("says what blocking does to the orders open", () => {
    const start = "They can’t order from you or message you, and they are not told.";
    expect(blockWords(facts())).toBe(start);
    expect(blockWords(facts({ block: { declined: ["PO-0001"] } }))).toBe(`${start} Order PO-0001 is declined.`);
    expect(blockWords(facts({ block: { cancelled: ["PO-0001"], refund_kobo: 5_600_000 } }))).toBe(`${start} Order PO-0001 is cancelled and ₦56,000 goes back to them.`);
    expect(blockWords(facts({ block: { declined: ["PO-1", "PO-2"], cancelled: ["A", "B", "C"], ours: ["PO-9"] } }))).toBe(
      `${start} Orders PO-1 and PO-2 are declined. 3 orders are cancelled. Your order PO-9 is called off.`,
    );
  });
});

describe("where the slips of the chat go", () => {
  const messages = [
    { id: "m1", created_at: "2026-12-28T09:00:00Z" },
    { id: "m2", created_at: "2026-12-28T10:00:00Z" },
  ];
  const conv = { state: "active", connected: false } as const;
  const at = (more: object) => {
    const p = meetPlaces({ conv, facts: facts(), messages, hasOlder: false, detached: false, ...more });
    return { before: Object.fromEntries(p.before), end: p.end };
  };
  const bought = facts({ first: { reference: "PO-1", at: messages[0]?.created_at ?? "", bought: true } });
  it("puts who they are, or that we are not connected, at the start", () => {
    expect(at({})).toEqual({ before: { m1: ["first"] }, end: [] });
    expect(at({ facts: bought })).toEqual({ before: { m1: ["buying"] }, end: [] });
    expect(at({ hasOlder: true })).toEqual({ before: {}, end: [] });
  });
  it("puts an ask where it was made", () => {
    const asked = { ...conv, connect: "requested" as const };
    const asks = { ...conv, connect: "asked_us" as const };
    expect(at({ conv: asked, askedAt: "2026-12-28T09:30:00.5Z" })).toEqual({ before: { m1: ["first"], m2: ["asked"] }, end: [] });
    expect(at({ conv: asks, facts: bought, askedAt: "2026-12-28T11:00:00Z" })).toEqual({ before: {}, end: ["asks"] });
    // Before what is read so far: not until that is.
    expect(at({ conv: asks, askedAt: "2026-12-28T08:00:00Z", hasOlder: true })).toEqual({ before: {}, end: [] });
    expect(at({ conv: asks, askedAt: "2026-12-28T08:00:00Z" })).toEqual({ before: { m1: ["first", "asks"] }, end: [] });
    // When it was made is not known yet: the newest thing.
    expect(at({ conv: asks }).end).toEqual(["asks"]);
  });
  it("has none once connected, ended, or away from the newest", () => {
    const none = { before: {}, end: [] };
    expect(at({ conv: { state: "active" } })).toEqual(none);
    expect(at({ conv: { ...conv, state: "ended" } })).toEqual(none);
    expect(at({ detached: true })).toEqual(none);
    expect(at({ facts: undefined })).toEqual(none);
    expect(at({ messages: [] })).toEqual(none);
  });
});
