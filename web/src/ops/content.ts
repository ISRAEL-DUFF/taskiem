// The words of what staff set for everyone (docs/operator-console.md):
// translations, ready workflows, the terms and the privacy notice.

import type { OpsLanguage, OpsLegalText, OpsSheetRead, OpsWorkflowTemplate } from "./client";

const n = (x: number) => x.toLocaleString("en-NG");

/** How much of a language is reviewed, never rounded up to all of it. */
export function reviewedShare(l: Pick<OpsLanguage, "texts" | "reviewed" | "lists" | "lists_reviewed">): number {
  const all = l.texts + l.lists;
  return all === 0 ? 0 : Math.floor((100 * (l.reviewed + l.lists_reviewed)) / all);
}

/** What loading a sheet would do. */
export function sheetWords(r: Pick<OpsSheetRead, "agreed" | "better" | "empty">): string {
  const parts = [];
  if (r.agreed) parts.push(`${n(r.agreed)} right as ${r.agreed === 1 ? "it is" : "they are"}`);
  if (r.better) parts.push(`${n(r.better)} with better words`);
  if (r.empty) parts.push(`${n(r.empty)} left empty`);
  return parts.length ? `${parts.join(", ")}.` : "Nothing is filled in.";
}

export type Order = "used" | "failing" | "new" | "name";

/** The share of a week's runs that failed, or null when it did not run. */
export const failShare = (t: Pick<OpsWorkflowTemplate, "runs" | "failed">): number | null => (t.runs ? Math.round((100 * t.failed) / t.runs) : null);

export function sortTemplates(list: OpsWorkflowTemplate[], by: Order): OpsWorkflowTemplate[] {
  const name = (a: OpsWorkflowTemplate, b: OpsWorkflowTemplate) => a.title.localeCompare(b.title);
  const down = (f: (t: OpsWorkflowTemplate) => number) => (a: OpsWorkflowTemplate, b: OpsWorkflowTemplate) => f(b) - f(a) || name(a, b);
  const how = { used: down((t) => t.businesses), failing: down((t) => t.failed), new: down((t) => t.lately), name }[by];
  return [...list].sort(how);
}

export const legalTitle = (document: string) => (document === "terms" ? "Terms" : "Privacy notice");

export type LegalStanding = "now" | "later" | "before" | "withdrawn";

/** Where each version of one document stands on a day in Lagos. */
export function legalStanding(t: OpsLegalText, all: OpsLegalText[], today: string): LegalStanding {
  if (t.withdrawn_at) return "withdrawn";
  if (t.starts_on > today) return "later";
  return all.some((o) => o.document === t.document && !o.withdrawn_at && o.starts_on <= today && o.starts_on > t.starts_on) ? "before" : "now";
}

/** The first day a new text can start: two days from today. */
export function firstDay(today: string): string {
  const d = new Date(`${today}T00:00:00Z`);
  d.setUTCDate(d.getUTCDate() + 2);
  return d.toISOString().slice(0, 10);
}
