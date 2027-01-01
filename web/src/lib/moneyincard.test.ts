import { describe, expect, it } from "vitest";
import {
  alertsBesides,
  matchBody,
  moneyInLine,
  moneyInQuestion,
  moneyInTitle,
  nearestOptions,
  parseMatched,
  parseMoneyIn,
  showMatchedWords,
  type MoneyInCard,
} from "./moneyincard";

const sug = { id: "s1", kind: "invoice" as const, number: "INV-0002", customer: "L•••", due_kobo: 8500000 };
const card: MoneyInCard = {
  entry_id: "e1",
  amount_kobo: 8500000,
  from: "A•••",
  into: "Paystack (main)",
  at: "2026-12-10T09:42:00Z",
  state: "ask",
  suggestion: sug,
};
const now = new Date("2026-12-10T12:00:00Z");

describe("money in, in the chat", () => {
  it("reads its cards, and refuses what is not one", () => {
    expect(parseMoneyIn(JSON.stringify(card))?.suggestion?.number).toBe("INV-0002");
    expect(parseMoneyIn("Matched to INV-0002")).toBeUndefined();
    expect(parseMoneyIn(JSON.stringify({ amount_kobo: 1 }))).toBeUndefined();
    const m = { entry_id: "e1", amount_kobo: 1, kind: "invoice", number: "INV-1", payment_id: "p", words: "Matched to INV-1. It is now paid.", state: "matched" };
    expect(parseMatched(JSON.stringify(m))?.words).toBe("Matched to INV-1. It is now paid.");
    expect(parseMatched("{}")).toBeUndefined();
  });

  it("says it as drawn: the title, who from, into where, when", () => {
    expect(moneyInTitle(card)).toBe("₦85,000 came in");
    expect(moneyInLine(card, now)).toBe("From A••• · into Paystack (main) · 10:42");
    // Another day: the day too; no payer named: no From; fits nothing.
    expect(moneyInLine({ ...card, from: "", state: "none", at: "2026-12-08T10:05:00Z" }, now)).toBe("into Paystack (main) · 8 Dec, 11:05 · fits no invoice");
    expect(moneyInQuestion(sug)).toBe("Is this for INV-0002, ₦85,000 due from L•••?");
    expect(moneyInQuestion({ ...sug, kind: "order", number: "AK-7QX4KD", customer: "" })).toBe("Is this for order AK-7QX4KD, ₦85,000 due?");
  });

  it("does not ask twice about one payment while its card asks", () => {
    const alerts = [{ key: "unmatched:e1" }, { key: "unmatched:e2" }, { key: "overdue:i1" }];
    const at = (state: MoneyInCard["state"]) => [{ kind: "money_in", text: JSON.stringify({ ...card, state }) }, { kind: "text", text: "Hello" }];
    expect(alertsBesides(alerts, at("ask"))?.map((a) => a.key)).toEqual(["unmatched:e2", "overdue:i1"]);
    expect(alertsBesides(alerts, at("none"))).toHaveLength(2);
    // Put off, or answered: the alert is what is left to ask.
    expect(alertsBesides(alerts, at("later"))).toHaveLength(3);
    expect(alertsBesides(alerts, undefined)).toHaveLength(3);
    expect(alertsBesides(undefined, at("ask"))).toBeUndefined();
  });

  it("puts the nearest amounts first and keeps two", () => {
    const opts = [
      { kind: "invoice" as const, number: "INV-0007", customer: "K•••", due_kobo: 3250000 },
      { kind: "invoice" as const, number: "INV-0003", customer: "M•••", due_kobo: 9000000 },
      { kind: "invoice" as const, number: "INV-0001", customer: "L•••", due_kobo: 3000000 },
    ];
    expect(nearestOptions(opts, 3000000, 2).map((x) => x.number)).toEqual(["INV-0001", "INV-0007"]);
    expect(nearestOptions([], 3000000, 2)).toEqual([]);
    // The list given is left as it was.
    expect(opts[0]?.number).toBe("INV-0007");
  });

  it("matches an invoice or an order", () => {
    expect(matchBody("e1", { kind: "invoice", number: "INV-1" })).toEqual({ entry: "e1", invoice: "INV-1" });
    expect(matchBody("e1", { kind: "order", number: "AK-1" })).toEqual({ entry: "e1", order: "AK-1" });
  });

  it("counts many at once on one card", () => {
    const more: MoneyInCard = { entry_id: "00000000-0000-0000-0000-000000000000", amount_kobo: 2100000, from: "", into: "", at: "2026-12-10T09:44:00Z", state: "more", more: 3 };
    expect(moneyInTitle(more)).toBe("3 more payments came in");
    expect(moneyInLine(more, new Date("2026-12-10T10:00:00Z"))).toBe("₦21,000 in all · the last at 10:44");
    expect(moneyInTitle({ ...more, more: 1 })).toBe("1 more payment came in");
  });

  it("says the setting in plain words", () => {
    expect(showMatchedWords(5000000)).toBe("Show money that matched by itself from ₦50,000");
    expect(showMatchedWords(0)).toBe("Show all money that matched by itself");
  });
});
