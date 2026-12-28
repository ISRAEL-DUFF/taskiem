import { readFileSync } from "node:fs";
import { expect, test } from "vitest";
import { ABOUT, caseStands, sentWords, SOURCE } from "./cases";
import { TOPICS } from "../pages/Help";

test("where a case stands", () => {
  const at = (s: string) => s;
  const c = { state: "open" as const, late: false, replied_at: null, reply_due_at: "D" };
  expect(caseStands(c, at)).toBe("To answer by D");
  expect(caseStands({ ...c, late: true }, at)).toBe("Late: was to be answered by D");
  expect(caseStands({ ...c, replied_at: "x" }, at)).toBe("They wrote again");
  expect(caseStands({ ...c, state: "waiting" }, at)).toBe("Answered: waiting for them");
  expect(caseStands({ ...c, state: "closed", late: true }, at)).toBe("Closed");
});

test("how an answer went, or what to do", () => {
  expect(sentWords(["app", "whatsapp", "email"], true)).toBe("Sent to their phone or browser, WhatsApp and email.");
  expect(sentWords(["email"], false)).toBe("Sent to email.");
  expect(sentWords([], true)).toContain("when they open Help");
  expect(sentWords([], false)).toContain("yourself");
  expect(sentWords(null, true)).toContain("not known");
});

test("what a case is about and where it came from are the database's", () => {
  const sql = readFileSync(new URL("../../../engine/db/migrations/02030_support_cases.sql", import.meta.url), "utf8");
  const list = (col: string) => [...(sql.match(new RegExp(`CHECK \\(${col} IN \\(([^)]*)\\)`))?.[1] ?? "").matchAll(/'(\w+)'/g)].map((m) => m[1]).sort();
  expect(Object.keys(ABOUT).sort()).toEqual(list("about"));
  expect(Object.keys(SOURCE).sort()).toEqual(list("source"));
  expect(TOPICS.map(([k]) => k).sort()).toEqual(list("about"));
});
