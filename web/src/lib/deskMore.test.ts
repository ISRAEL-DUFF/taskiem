import { describe, expect, it } from "vitest";
import { codeOff, codeProblem, codeState, codeValue, codeWords, hookKind, hookWords, importWords, koboTyped, moreWords, type DiscountCode, type FormMore, type InboundHook } from "./deskMore";

const form = (over: Partial<FormMore> = {}): FormMore => ({ front_id: "f", extra: null, codes: false, commitment_kobo: 0, pay_on_delivery: true, packages: true, ...over });
const code = (over: Partial<DiscountCode> = {}): DiscountCode => ({
  code: "SAVE10", kind: "percent", value: 1000, items: [], last_day: null, max_uses: null, source: "", active: true, uses: 0, created_at: "", ...over,
});

describe("more on the desk", () => {
  it("reads naira typed", () => {
    expect(koboTyped("3,000")).toBe(300000);
    expect(koboTyped("₦1,500.50")).toBe(150050);
    expect(koboTyped("0")).toBeNull();
    expect(koboTyped("abc")).toBeNull();
    expect(koboTyped("")).toBeNull();
  });
  it("says what a form has", () => {
    expect(moreWords(form())).toBe("");
    expect(moreWords(form({ extra: { item: "3", price_kobo: 300000 }, codes: true, commitment_kobo: 100000 }))).toBe(
      "Offers an extra for ₦3,000 · Takes codes · ₦1,000 to confirm when paying on delivery",
    );
  });
  it("says a code", () => {
    expect(codeOff(code())).toBe("10% off");
    expect(codeOff(code({ kind: "amount", value: 50000 }))).toBe("₦500 off");
    expect(codeWords(code({ uses: 1 }), "2026-12-08")).toBe("10% off · Used 1 time");
    expect(codeWords(code({ uses: 3, max_uses: 50, last_day: "2026-12-31", source: "tunde" }), "2026-12-08")).toBe("10% off · Used 3 of 50 · Until 31 Dec 2026 · Counts under tunde");
    expect(codeWords(code({ last_day: "2026-11-30" }), "2026-12-08")).toContain("Ended 30 Nov 2026");
    expect(codeWords(code({ source: "tunde" }), "2026-12-08", { tunde: "Tunde the marketer" })).toBe("10% off · Used 0 times · Counts under Tunde the marketer");
  });
  it("says whether a code can still be used", () => {
    expect(codeState(code(), "2026-12-08")).toEqual({ label: "On", tone: "ok" });
    expect(codeState(code({ active: false }), "2026-12-08").label).toBe("Off");
    expect(codeState(code({ last_day: "2026-12-07" }), "2026-12-08").label).toBe("Ended");
    expect(codeState(code({ last_day: "2026-12-08" }), "2026-12-08").label).toBe("On");
    expect(codeState(code({ max_uses: 2, uses: 2 }), "2026-12-08").label).toBe("Used up");
  });
  it("checks a code as it is typed", () => {
    expect(codeProblem("")).toBe("");
    expect(codeProblem("save10")).toBe("");
    expect(codeProblem("a b")).toContain("3 to 20 letters");
    expect(codeProblem("ab")).toContain("3 to 20 letters");
    expect(codeValue("percent", "10")).toEqual({ value: 1000, problem: "" });
    expect(codeValue("percent", "101").problem).toBe("A percent is 100 at most.");
    expect(codeValue("amount", "₦500")).toEqual({ value: 50000, problem: "" });
    expect(codeValue("amount", "0").problem).toBe("Enter an amount in naira.");
  });
  it("says a webhook and a file brought in", () => {
    const h: InboundHook = { id: "1", name: "My shop", kind: "woocommerce", action_id: null, url: "", created_at: "", last_at: null, orders: 0 };
    expect(hookKind("plain")).toBe("Another tool");
    expect(hookWords(h, () => "today")).toBe("WooCommerce · No order yet");
    expect(hookWords({ ...h, orders: 3, last_at: "x" }, () => "today")).toBe("WooCommerce · 3 orders · Last heard from today");
    expect(importWords({ imported: 2, already: 0, problems: [] })).toBe("2 orders brought in");
    expect(importWords({ imported: 1, already: 2, problems: [{ row: 4, problem: "x" }] })).toBe("1 order brought in · 2 already here · 1 could not be read");
  });
});
