import { expect, test } from "vitest";
import type { OpsJob, OpsJobs } from "./client";
import { ago, groups, inTrouble, summary, toLookAt } from "./jobs";

const job = (over: Partial<OpsJob> = {}): OpsJob => ({
  job: "orders", group: "Money", what: "taking in orders", money: true, state: "running", last_ok_at: "2026-12-01T10:00:00Z",
  idle_seconds: 20, late_seconds: 900, some_failed: 0, some_at: null, off_at: null, ...over,
});
const all = (jobs: OpsJob[], over: Partial<OpsJobs> = {}): OpsJobs => ({
  jobs, queues: [], clean_up: { on: true, runs: 0, failing: 0, oldest_seconds: 0, behind: false }, grafana_url: "", ...over,
});

test("how long since a job's last round", () => {
  expect([20, 60, 600, 7300, 200_000].map(ago)).toEqual(["less than a minute ago", "a minute ago", "10 minutes ago", "2 hours ago", "2 days ago"]);
});

test("one line says what is wrong, and a job switched off on purpose is not", () => {
  expect(summary(all([]))).toBe("No job has run here yet.");
  expect(summary(all([job(), job({ job: "x", state: "off" })]))).toBe("The one job is running, and every queue keeps up.");
  expect(summary(all([job(), job({ state: "stopped" })]))).toBe("1 of 2 jobs has stopped.");
  const queue = { pool: "shared", queue: "ai", workers: 0, waiting: 3, working: 0, oldest_seconds: 900, state: "nobody" as const };
  expect(summary(all([job(), job()], { queues: [queue], clean_up: { on: true, runs: 3, failing: 0, oldest_seconds: 90000, behind: true } }))).toBe("1 queue is behind, and old runs are not being deleted in time.");
});

test("fails for some is said, and what stopped comes first", () => {
  const some = job({ job: "a", some_failed: 2 });
  const stopped = job({ job: "b", state: "stopped", money: false });
  expect(summary(all([job(), some]))).toBe("All 2 jobs are running, but 1 fails for some businesses.");
  expect(toLookAt([some, job(), stopped]).map((j) => j.job)).toEqual(["b", "a"]);
});

test("what to look at, and the groups in their order", () => {
  expect([job(), job({ state: "stopped" }), job({ some_failed: 2 }), job({ state: "off", some_failed: 2 })].map(inTrouble)).toEqual([false, true, true, false]);
  expect(groups([job(), job({ group: "Messages", state: "stopped" }), job({ state: "off" })]).map((g) => [g.name, g.jobs.length, g.running, g.stopped])).toEqual([["Money", 2, 1, 0], ["Messages", 1, 0, 1]]);
});
