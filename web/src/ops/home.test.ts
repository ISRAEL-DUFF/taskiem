import { readFileSync } from "node:fs";
import { expect, test } from "vitest";
import { delta, change, dayWords, needWords, short, split, type Need, triage } from "./home";
import { opens, PAGES } from "./menu";

const need = (key: string, over: Partial<Need> = {}): Need => ({ key, count: 2, more: false, oldest: null, late: 0, ...over });

test("a figure is set against the days before, or against nothing", () => {
  expect(change(112, 100)).toBe("Up 12% from 100");
  expect(change(50, 100)).toBe("Down 50% from 100");
  expect(change(100_100, 100_000)).toBe("Up under 1% from 100,000");
  expect(change(3, 0)).toBe("Up from 0");
  expect(change(900, 3)).toBe("Up from 3");
  expect(change(0, 0)).toBe("Same as before");
  expect(change(5, undefined)).toBe("");
  expect(change(250_000_00, 200_000_00, true)).toBe("Up 25% from ₦200,000");
});

test("a large figure is short on its tile", () => {
  expect(short(1_234_567)).toBe("1.2M");
  expect(short(12_345_678_00, true)).toBe("₦12.3M");
  expect(short(999_999_49, true)).toBe("₦999,999");
  expect(short(1024)).toBe("1,024");
  expect(dayWords("2027-01-04")).toBe("Mon 4 Jan");
});

test("businesses are split by plan, state and part, most first", () => {
  const levels = { businesses: 5, "plan.pro": 1, "plan.self_hosted": 4, "subscription.past_due": 2, "area.schools": 0, "area.orders": 5 };
  expect(split(levels, "plan.")).toEqual([
    { key: "self_hosted", name: "No plan of its own", n: 4 },
    { key: "pro", name: "Pro", n: 1 },
  ]);
  expect(split(levels, "subscription.")[0]?.name).toBe("Unpaid");
  expect(split(levels, "area.").map((x) => x.name)).toEqual(["Orders"]);
});

test("everything the server says waits has words, and a page or a command", () => {
  const go = readFileSync(new URL("../../../api/ops_home.go", import.meta.url), "utf8");
  const keys = new Set([...go.matchAll(/^\t\{"([a-z_]+)", \[\]ops\.Permission|opsNeed\{Key: "([a-z_]+)"/gm)].map((m) => m[1] ?? m[2] ?? ""));
  expect(keys.size).toBeGreaterThan(15);
  for (const key of keys) {
    const w = needWords(need(key));
    expect(w.to ?? w.hint, key).toBeTruthy();
    if (key === "customer_reports") expect(w.to).toMatch(/kind=business$/);
    const path = w.to?.split("?")[0];
    if (path) expect(PAGES.some((p) => p.path === path), key).toBe(true);
  }
  expect(needWords(need("appeals", { count: 1 })).text).toBe("1 appeal to decide");
  expect(needWords(need("page_reports", { count: 200, more: true })).text).toBe("200 or more reports of pages or forms");
  expect(needWords(need("data_requests", { late: 1 })).text).toMatch(/, 1 of them late$/);
});

test("Home is the first page of every role", () => {
  const first = PAGES[0];
  expect(first?.path).toBe("/ops/home");
  expect(first && opens(["signed", "home"], first)).toBe(true);
});

test("a figure's change is good or bad by what is counted, and neither for costs and money leaving", () => {
  expect(delta(120, 100)).toEqual({ moved: "Up 20%", from: "from 100", tone: "good" });
  expect(delta(80, 100)?.tone).toBe("bad");
  expect(delta(120, 100, { more: "bad" })?.tone).toBe("bad");
  expect(delta(80, 100, { more: "bad" })?.tone).toBe("good");
  expect(delta(120, 100, { more: "neither" })?.tone).toBe("same");
  expect(delta(100, 100)?.tone).toBe("same");
  expect(delta(5, undefined)).toBeNull();
});

test("what is broken comes first on Home, and is never folded away", () => {
  const needs = (...keys: string[]) => keys.map((key) => ({ key }));
  expect(triage(needs("cases", "unpaid", "switches", "jobs"), 2)).toEqual({ list: needs("switches", "jobs", "cases", "unpaid"), show: 2 });
  expect(triage(needs("cases", "switches", "jobs", "channels", "unpaid"), 1).show).toBe(3);
  // One more is shown, not hidden behind a button of the same size.
  expect(triage(needs("cases", "unpaid", "photos"), 2).show).toBe(3);
});
