import { expect, test } from "vitest";
import type { OpsCosts, OpsPrice } from "./client";
import { costSummary, costWords, countryWords, itemWords, naira, priceOn, priceWords, readPrice, tokens, usedWords } from "./costs";

const price = (p: Partial<OpsPrice>): OpsPrice => ({ kind: "sms", item: "termii", country: "", from: "2026-12-01", currency: "NGN", prices: { unit: 5 }, by: "", at: "", ...p });
const cost = { done: 1, failed: 0, units: 1, output: 0, naira: 0, whole: true };

test("money, and what has no price", () => {
  expect(naira(1234.6)).toBe("₦1,235");
  expect(naira(4.5)).toBe("₦4.50");
  expect(naira(0)).toBe("₦0");
  expect(naira(0.001)).toBe("Under 1 kobo");
  expect(costWords({ naira: 5, whole: true })).toBe("₦5");
  expect(costWords({ naira: 0, whole: false })).toBe("No price yet");
  expect(costWords({ naira: 700, whole: false })).toBe("₦700, and part has no price");
});

test("things by name", () => {
  expect(itemWords("ai", "anthropic/some-model")).toBe("some-model (Anthropic)");
  expect(itemWords("sms", "africastalking")).toBe("Africa’s Talking");
  expect(itemWords("whatsapp", "authentication")).toBe("WhatsApp codes");
  expect(countryWords("234")).toBe("Nigeria (+234)");
  expect(countryWords("999")).toBe("+999");
  expect(countryWords("")).toBe("Country not known");
  expect(tokens(1)).toBe("1 token");
  expect(tokens(12_400)).toBe("12 thousand tokens");
  expect(tokens(2_340_000)).toBe("2.3 million tokens");
  expect(usedWords({ ...cost, kind: "sms", item: "termii", country: "234", done: 2, units: 5, failed: 1 })).toBe("2 texts, 5 parts, 1 failed");
  expect(usedWords({ ...cost, kind: "speech", item: "openai/x", country: "", done: 1, units: 120 })).toBe("1 voice note, 2 minutes");
});

test("the price on a day is the country’s own, or else any country’s", () => {
  const list = [price({ from: "2026-12-10", prices: { unit: 6 } }), price({}), price({ country: "44", currency: "USD", prices: { unit: 0.05 } })];
  expect(priceOn(list, "sms", "termii", "234", "2026-12-05")?.prices.unit).toBe(5);
  expect(priceOn(list, "sms", "termii", "234", "2026-12-20")?.prices.unit).toBe(6);
  expect(priceOn(list, "sms", "termii", "44", "2026-12-20")?.prices.unit).toBe(0.05);
  expect(priceOn(list, "sms", "termii", "44", "2026-11-30")).toBeUndefined();
  expect(priceWords(price({ currency: "USD", prices: { unit: 0.0045 } }))).toBe("$0.0045 a part");
});

test("a typed price", () => {
  expect(readPrice(" ₦1,500 ")).toEqual({ value: 1500 });
  expect(readPrice("$0.006")).toEqual({ value: 0.006 });
  expect(readPrice("0")).toEqual({ value: 0 });
  for (const bad of ["", "free", "-1", "1.2.3", "1e5", "0.0000001"]) expect(readPrice(bad), bad).toHaveProperty("error");
});

test("the month in a line", () => {
  const d = { month: "2026-12", today: "2026-12-29", naira: 1200, things: [{ ...cost, kind: "sms", item: "termii", country: "" }] } as unknown as OpsCosts;
  expect(costSummary(d)).toBe("₦1,200 so far this month.");
  expect(costSummary({ ...d, month: "2026-11" })).toBe("₦1,200 in November 2026.");
  expect(costSummary({ ...d, things: d.things.map((t) => ({ ...t, whole: false })) })).toBe("₦1,200 so far this month, without 1 thing that has no full price.");
  expect(costSummary({ ...d, things: [] })).toBe("Nothing was used in December 2026.");
});
