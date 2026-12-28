import { describe, expect, it } from "vitest";
import type { OpsRecordsDay, OpsRecordsWrong } from "./client";
import { dayName, dayState, dayWords, differenceWords, failWords, nextWords } from "./records";

const day = (x: Partial<OpsRecordsDay>): OpsRecordsDay => ({ day: "2026-12-27", source: "iswallet", looked: 0, agree: 0, differ: 0, failed: 0, waiting: 0, kobo: 0, their_in: 0, their_in_kobo: 0, our_in: 0, our_in_kobo: 0, their_out: 0, their_out_kobo: 0, our_out: 0, our_out_kobo: 0, ...x });
const wrong = (x: Partial<OpsRecordsWrong>): OpsRecordsWrong => ({ day: "2026-12-27", source: "iswallet", tenant_id: "t", tenant_name: "Bisi", person: null, state: "differs", found: [], kobo: 0, fault: null, checked_at: null, again: false, ...x });

describe("the records check, in words", () => {
  it("says how a day stands", () => {
    expect(dayState(day({}))).toBe("waiting");
    expect(dayState(day({ looked: 3, agree: 3 }))).toBe("agrees");
    expect(dayWords(day({ looked: 3, agree: 3 }))).toBe("All 3 wallets looked at agree.");
    expect(dayWords(day({ looked: 3, agree: 1, differ: 1, failed: 1, waiting: 2, kobo: 50000 }))).toBe("1 wallet of 3 does not agree, by ₦500. 1 wallet could not be looked at. 2 wallets will be looked at again.");
    expect(dayWords(day({ source: "paystack", looked: 1, agree: 1 }))).toBe("");
    expect(dayName("2026-12-27")).toBe("Sun 27 Dec");
  });
  it("says each difference, and what to do", () => {
    const d = { what: "not_here", in: true, kobo: 50000, at: "2026-12-27T10:00:00Z" } as const;
    expect(differenceWords(d, "iswallet")).toBe("₦500 in, which iswallet has and Taskiem does not.");
    expect(differenceWords({ ...d, what: "amount", ours: 40000 }, "paystack")).toBe("₦500 paid for a plan at Paystack, and ₦400 here.");
    expect(nextWords(wrong({ found: [d] }))).toContain("missed payments back first");
    expect(nextWords(wrong({ found: [{ ...d, in: false }] }))).toContain("Money alarms");
    expect(nextWords(wrong({ again: true }))).toBe("It is looked at again by itself.");
    expect(nextWords(wrong({ state: "failed" }))).toContain("tell an engineer");
    expect(failWords(wrong({ fault: "down" }))).toBe("iswallet did not answer.");
  });
});
