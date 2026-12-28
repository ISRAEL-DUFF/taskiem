import { describe, expect, it } from "vitest";
import type { OpsSchool, OpsSignupCode } from "./client";
import { closeWords, schoolSteps, signupCodeWords, signupWays, termsWords } from "./signups";

const time = (s: string) => `at ${s}`;
const now = Date.parse("2026-12-28T12:00:00Z");

describe("sign-ups", () => {
  it("adds up each way in, with why the rest did not", () => {
    const [web, chat] = signupWays([
      { way: "whatsapp", outcome: "begun", week: 4, month: 9 },
      { way: "whatsapp", outcome: "created", week: 1, month: 5 },
      { way: "whatsapp", outcome: "linked", week: 1, month: 1 },
      { way: "signup", outcome: "exists", week: 0, month: 1 },
      { way: "signup", outcome: "bad_password", week: 0, month: 3 },
    ]);
    expect([web?.way, web?.month, web?.not.map((x) => x.outcome)]).toEqual(["signup", 0, ["bad_password", "exists"]]);
    expect([chat?.way, chat?.week, chat?.month, chat?.begun, chat?.not]).toEqual(["whatsapp", 2, 6, 9, []]);
  });

  it("says how a code went, and what to do", () => {
    const c: OpsSignupCode = { via: "sms", at: "a", expires_at: "2026-12-28T12:05:00Z", sends: 1, failures: 0, locked_until: null, proven: false, went: true };
    expect(signupCodeWords(c, now, time)).toBe("It was handed on, which is not proof that it arrived. It still works.");
    expect(signupCodeWords({ ...c, went: false, sends: 3 }, now, time)).toMatch(/could not be sent.*asked for 3 times\.$/);
    expect(signupCodeWords({ ...c, locked_until: "2026-12-28T12:30:00Z" }, now, time)).toMatch(/^Locked until at 2026/);
  });

  it("says when the terms were agreed to", () => {
    const t = { document: "terms", version: "1", channel: "whatsapp", asked_at: "a", accepted_at: "b", current: true };
    expect(termsWords(t, time)).toBe("Agreed at b, on WhatsApp");
    expect(termsWords({ ...t, accepted_at: null }, time)).toBe("Asked at a, on WhatsApp, and has not agreed");
  });
});

describe("a school", () => {
  const empty: OpsSchool["setup"] = { classes: 0, term: null, term_ends: null, term_over: false, fees: 0, pupils: 0, no_parent: 0, enrolled: 0, invoiced: 0, accounts: false, results: false, teachers: 0 };
  it("says what is missing", () => {
    expect(schoolSteps(empty).filter((s) => s.done)).toEqual([]);
    const full = { ...empty, classes: 2, term: "First Term 2026/2027", term_ends: "2026-12-18", fees: 3, pupils: 10, enrolled: 10, invoiced: 10 };
    expect(schoolSteps(full).filter((s) => !s.done && !s.extra)).toEqual([]);
    expect(schoolSteps({ ...full, term_over: true, no_parent: 1, invoiced: 8 }).filter((s) => !s.done && !s.extra).map((s) => s.words)).toEqual([
      "First Term 2026/2027 ended on 2026-12-18: they start the next one",
      "1 pupil has no parent to write to",
      "2 of 10 have no invoice for the term",
    ]);
  });
  it("says how the last close went", () => {
    expect(closeWords(null)).toContain("No day");
    expect(closeWords({ day: "2026-12-27", ran_at: "r", reconciles: false, problems: 1, unmatched: 0 }, time)).toBe("2026-12-27, closed at r: 1 thing does not agree");
  });
});
