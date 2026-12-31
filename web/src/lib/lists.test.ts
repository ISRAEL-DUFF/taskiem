import { describe, expect, it } from "vitest";
import type { RunSummary, WorkflowSummary } from "../api";
import { dayAfter, dayGroups, filterRuns, filterWorkflows, isRunning, isStopped, promoteWords, runLook, stepCounts, waitsForPromote } from "./lists";

const wf = (name: string, active: number | null): WorkflowSummary => ({ id: name, name, key: name.toLowerCase().replace(/\s/g, "_"), active_version: active, latest_version: 1, created_at: "", git_path: null });
const run = (workflow: string, started_at: string, started_by: string | null = null): RunSummary => ({
  id: `r_${workflow}`,
  workflow_id: "w",
  workflow,
  version: 1,
  environment: "prod",
  status: "completed",
  started_by,
  started_at,
  ended_at: null,
});

describe("filterWorkflows", () => {
  const all = [wf("Payroll run", 2), wf("Loan intake", null)];
  it("matches every word, in any case", () => {
    expect(filterWorkflows(all, "payroll RUN", "").map((w) => w.name)).toEqual(["Payroll run"]);
    expect(filterWorkflows(all, "loan payroll", "")).toEqual([]);
  });
  it("filters by published state", () => {
    expect(filterWorkflows(all, "", "published").map((w) => w.name)).toEqual(["Payroll run"]);
    expect(filterWorkflows(all, "", "draft").map((w) => w.name)).toEqual(["Loan intake"]);
    expect(filterWorkflows(all, "", "")).toHaveLength(2);
  });
});

describe("filterRuns", () => {
  const day = (d: number) => new Date(2026, 9, d, 12).toISOString();
  const runs = [run("Payroll", day(8), "ann@bank.test"), run("Intake", day(5))];
  it("searches workflow, run ID and starter", () => {
    expect(filterRuns(runs, "ann", "").map((r) => r.workflow)).toEqual(["Payroll"]);
    const named = [run("Stock count", day(8), "9b1c")];
    expect(filterRuns(named, "bola", "", new Map([["9b1c", "Bola Ade"]]))).toHaveLength(1);
    expect(filterRuns(named, "bola", "")).toHaveLength(0);
    expect(filterRuns(runs, "r_intake", "").map((r) => r.workflow)).toEqual(["Intake"]);
  });
  it("keeps runs started on or after the first day", () => {
    expect(filterRuns(runs, "", "2026-10-06").map((r) => r.workflow)).toEqual(["Payroll"]);
    expect(filterRuns(runs, "", "2026-10-05")).toHaveLength(2);
  });
});

describe("dayAfter", () => {
  it("is local midnight after the day", () => {
    expect(new Date(dayAfter("2026-10-31")).getTime()).toBe(new Date(2026, 10, 1).getTime());
  });
});

describe("runs by day", () => {
  it("groups newest first under Today, Yesterday and the date", () => {
    const now = new Date(2026, 9, 25, 15, 0);
    const at = (d: number, h: number) => ({ started_at: new Date(2026, 9, d, h).toISOString() });
    const g = dayGroups([at(25, 14), at(25, 9), at(24, 18), at(19, 8)], now);
    expect(g.map((x) => [x.label, x.runs.length])).toEqual([
      ["Today", 2],
      ["Yesterday", 1],
      ["Monday 19 October", 1],
    ]);
    expect(dayGroups([], now)).toEqual([]);
  });
});

describe("a run's page", () => {
  it("counts its steps by how they stand", () => {
    expect(stepCounts(["completed", "skipped", "running", "waiting", "failed", "cancelled"])).toBe("2 done · 1 running · 1 waiting · 1 stuck · 1 stopped");
    expect(stepCounts(["completed", "retrying", "scheduled"])).toBe("1 done · 2 running");
    expect(stepCounts([])).toBe("");
  });
  it("tints its icon by status", () => {
    expect(runLook("completed").tone).toBe("ok");
    expect(runLook("needs_reconciliation").tone).toBe("danger");
    expect(runLook("cancelled").tone).toBe("muted");
  });
});

describe("a published workflow", () => {
  it("is running until it is taken out of use", () => {
    expect([isRunning(wf("A", 1)), isStopped(wf("A", 1))]).toEqual([true, false]);
    expect([isRunning({ ...wf("A", 1), prod: "stopped" }), isStopped({ ...wf("A", 1), prod: "stopped" })]).toEqual([false, true]);
    expect([isRunning(wf("B", null)), isStopped(wf("B", null))]).toEqual([false, false]);
  });
});

describe("a published version that waits for Promote", () => {
  const envs = [{ name: "dev" }, { name: "prod", promotion_from: "dev" }];
  it("waits until prod has it", () => {
    expect(waitsForPromote(2, [{ environment: "dev", version: 2 }], envs)).toEqual({ runs: undefined });
    expect(waitsForPromote(2, [{ environment: "prod", version: 1 }], envs)).toEqual({ runs: 1 });
    expect(waitsForPromote(2, [{ environment: "prod", version: 2 }], envs)).toBeUndefined();
    // Prod takes what is published: nothing waits.
    expect(waitsForPromote(2, [], [{ name: "prod", promotion_from: null }])).toBeUndefined();
    expect(promoteWords(2, { runs: 1 })).toBe("Version 2 is published, but it does not run yet: version 1 still does. Prod takes only what is promoted to it: press Promote on the Settings tab.");
  });
});
