import { describe, expect, it } from "vitest";
import { formDrafts, formMatches, formState, listedForms } from "./formList";

const now = new Date("2026-12-30T12:00:00Z");
const base = { status: "live" as const, opens_at: null, closes_at: null, max_submissions: null, submissions: 0, sells_as: null };
const words = (f: Partial<Parameters<typeof formState>[0]>) => formState({ ...base, ...f }, now, (s) => s.slice(0, 10));

describe("how a form stands", () => {
  it("takes answers only while the server would", () => {
    expect(words({})).toEqual({ words: "Taking answers", tone: "ok", group: "open" });
    expect(words({ opens_at: "2027-01-03T08:00:00Z" })).toMatchObject({ words: "Opens 2027-01-03", group: "shut" });
    expect(words({ closes_at: "2026-12-30T12:00:00Z" })).toMatchObject({ words: "Ended 2026-12-30", group: "shut" });
    expect(words({ max_submissions: 2, submissions: 2 })).toMatchObject({ words: "Full", group: "shut" });
    expect(words({ max_submissions: 2, submissions: 1 }).group).toBe("open");
    expect(words({ status: "paused" })).toMatchObject({ words: "Paused", group: "shut" });
    expect(words({ status: "closed" }).words).toBe("Closed");
    expect(words({ status: "suspended", sells_as: "a" }).words).toBe("Suspended");
    expect(words({ status: "closed", sells_as: "a" }).words).toBe("Selling");
  });
});

describe("forms not published yet", () => {
  const wf = (id: string, type: string, active: number | null, title?: unknown, at = "2026-12-01T00:00:00Z") => ({ id, name: `wf ${id}`, active_version: active, created_at: at, trigger: { type, config: { title } } as never });
  it("are form workflows with no form of their own, newest first", () => {
    const got = formDrafts([wf("a", "form", null, "Join"), wf("b", "form", 1, "Live"), wf("c", "manual", null), wf("d", "form", null, 7, "2026-12-02T00:00:00Z"), wf("e", "form", null, "In dev")], [{ workflow_id: "e" }]);
    expect(got.map((d) => [d.workflow_id, d.title])).toEqual([
      ["d", "wf d"],
      ["a", "Join"],
    ]);
  });
});

it("finds a form by every word of its names", () => {
  expect(formMatches("", "Leave request")).toBe(true);
  expect(formMatches("leave HR", "Leave request", "HR flow")).toBe(true);
  expect(formMatches("leave pay", "Leave request")).toBe(false);
});

it("lists a form once, by its live one, unless environments are shown", () => {
  const f = (id: string, workflow_id: string, environment: string) => ({ id, workflow_id, environment }) as Parameters<typeof listedForms>[0][number];
  const all = [f("1", "a", "dev"), f("2", "a", "prod"), f("3", "b", "dev")];
  expect(listedForms(all, false).map((x) => x.id)).toEqual(["2", "3"]);
  expect(listedForms(all, true)).toEqual(all);
});
