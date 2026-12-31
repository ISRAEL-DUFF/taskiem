import { expect, test } from "vitest";
import type { OpsQueueFigures } from "./client";
import { inTime, limitOf, limitWords, mayWords, outcomeWords, reachLink, tookWords, usedOf } from "./partners";

test("a limit is a whole number, or none of its own", () => {
  expect([limitOf(""), limitOf(" 1,000 "), limitOf("0"), limitOf("-1"), limitOf("2.5"), limitOf("many"), limitOf("2000000000")]).toEqual([0, 1000, null, null, null, null, null]);
  expect([limitWords(0), limitWords(50), usedOf(3, 50), usedOf(3, 0)]).toEqual(["Its plan’s, or none", "50", "3 of 50", "3"]);
});

test("a change to a partner says what it was", () => {
  const to = { max_children: 50, runs_per_day: 0, runs_per_month: 0, capabilities: ["white_label"] };
  expect(mayWords(to, undefined).map((x) => x.text)).toEqual(["50", "Its plan’s, or none", "Its plan’s, or none", "Leave out Taskiem’s name"]);
  expect(mayWords(to, { ...to, max_children: 10, capabilities: [] }).map((x) => x.text)).toEqual(["50 (was: 10)", "Its plan’s, or none", "Its plan’s, or none", "Leave out Taskiem’s name (was: None)"]);
});

test("times, shares and outcomes in words", () => {
  expect([0, 1, 59, 130, 60, 700, 3000, 10000].map(tookWords)).toEqual(["Under a minute", "1 minute", "59 minutes", "2 hours 10 minutes", "1 hour", "11 hours", "2 days", "7 days"]);
  expect([inTime(8, 10), inTime(0, 0)]).toEqual(["80% (8 of 10)", ""]);
  expect(outcomeWords({ queue: "held", outcomes: { confirmed: 2, released: 12 } } as unknown as OpsQueueFigures)).toBe("12 let through, 2 kept back");
});

test("only a real number or address becomes a link", () => {
  expect(reachLink("phone", "0803 123 4567")).toEqual({ href: "https://wa.me/2348031234567", text: "Write on WhatsApp" });
  expect(reachLink("email", "ada@kitchen.ng")?.href).toBe("mailto:ada@kitchen.ng");
  for (const [c, v] of [["phone", "javascript:alert(1)"], ["email", "a@b.ng?bcc=all@x.ng"], ["message", "ada@kitchen.ng"], ["phone", "12"]] as const) expect(reachLink(c, v)).toBeNull();
});
