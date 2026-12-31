// The words of Background jobs (docs/operator-console.md#background-jobs).

import { many } from "./business";
import type { OpsJob, OpsJobs } from "./client";

/** "40 minutes", "3 hours", "2 days". */
export function duration(seconds: number): string {
  const m = Math.floor(seconds / 60);
  if (m < 1) return "less than a minute";
  if (m < 120) return m === 1 ? "a minute" : `${m} minutes`;
  const h = Math.floor(m / 60);
  return h < 48 ? `${h} hours` : `${Math.floor(h / 24)} days`;
}

export const ago = (seconds: number) => `${duration(seconds)} ago`;

export const sentence = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

/** Stopped, or failing for some businesses in the last day. */
export const inTrouble = (j: OpsJob) => j.state === "stopped" || (j.state === "running" && j.some_failed > 0);

/** What to look at, the stopped ones first and money's before others'. */
export const toLookAt = (jobs: OpsJob[]): OpsJob[] => {
  const rank = (j: OpsJob) => (j.state === "stopped" ? 0 : 2) + (j.money ? 0 : 1);
  return jobs.filter(inTrouble).sort((a, b) => rank(a) - rank(b));
};

/** The jobs by group, in the order they come. */
export function groups(jobs: OpsJob[]): { name: string; jobs: OpsJob[]; stopped: number; running: number }[] {
  const out: { name: string; jobs: OpsJob[]; stopped: number; running: number }[] = [];
  for (const j of jobs) {
    let g = out.find((x) => x.name === j.group);
    if (!g) out.push((g = { name: j.group, jobs: [], stopped: 0, running: 0 }));
    g.jobs.push(j);
    if (j.state === "stopped") g.stopped++;
    if (j.state === "running") g.running++;
  }
  return out;
}

/** One line for all of it. */
export function summary(d: OpsJobs): string {
  const watched = d.jobs.filter((j) => j.state !== "off").length;
  const stopped = d.jobs.filter((j) => j.state === "stopped").length;
  const behind = d.queues.filter((q) => q.state !== "ok").length;
  const said: string[] = [];
  if (stopped > 0) said.push(`${stopped} of ${watched} jobs ${stopped === 1 ? "has" : "have"} stopped`);
  if (behind > 0) said.push(`${many(behind, "queue is", "queues are")} behind`);
  if (d.clean_up.behind) said.push("old runs are not being deleted in time");
  if (said.length > 0) return sentence(said.join(", and ")) + ".";
  if (watched === 0) return "No job has run here yet.";
  const some = d.jobs.filter(inTrouble).length;
  const all = watched === 1 ? "The one job is running" : `All ${watched} jobs are running`;
  return some > 0 ? `${all}, but ${some} ${some === 1 ? "fails" : "fail"} for some businesses.` : `${all}, and every queue keeps up.`;
}
