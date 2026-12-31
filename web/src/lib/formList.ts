// The Forms page and a form's own page (docs/forms.md, In the web app): how
// a form stands in plain words, the forms not published yet, and finding one.
import type { FormInfo } from "../pages/Forms";
import type { WorkflowSummary } from "../api";

export type FormTone = "ok" | "warn" | "danger" | "info" | "muted";

/** The groups the list can show. */
export type FormGroup = "open" | "shut" | "draft";

export interface FormState {
  words: string;
  tone: FormTone;
  group: FormGroup;
}

type Stands = Pick<FormInfo, "status" | "opens_at" | "closes_at" | "max_submissions" | "submissions" | "sells_as" | "deleted_at">;

/** How a form stands now. A form may be on and still take no answers: it
 * opens later, its time is past or it has all it takes. */
export function formState(f: Stands, now: Date, time: (s: string) => string): FormState {
  if (f.deleted_at) return { words: `Deleted ${time(f.deleted_at)}`, tone: "muted", group: "shut" };
  if (f.status === "suspended") return { words: "Suspended", tone: "danger", group: "shut" };
  if (f.sells_as) return { words: "Selling", tone: "ok", group: "open" };
  if (f.status === "closed") return { words: "Closed", tone: "muted", group: "shut" };
  if (f.status === "paused") return { words: "Paused", tone: "warn", group: "shut" };
  if (f.closes_at && new Date(f.closes_at) <= now) return { words: `Ended ${time(f.closes_at)}`, tone: "muted", group: "shut" };
  if (f.max_submissions && f.submissions >= f.max_submissions) return { words: "Full", tone: "warn", group: "shut" };
  if (f.opens_at && new Date(f.opens_at) > now) return { words: `Opens ${time(f.opens_at)}`, tone: "info", group: "shut" };
  return { words: "Taking answers", tone: "ok", group: "open" };
}

/** The forms to list. Publishing a workflow makes its form twice, one to
 * try and the live one; each is listed once, by its live one, unless the
 * person works with environments (Advanced). */
export function listedForms(forms: FormInfo[], advanced: boolean): FormInfo[] {
  if (advanced) return forms;
  const live = new Set(forms.filter((f) => f.environment === "prod").map((f) => f.workflow_id));
  return forms.filter((f) => f.environment === "prod" || !live.has(f.workflow_id));
}

/** A form being made: its workflow has never been published, so it has no
 * link and no answers yet. */
export interface FormDraft {
  workflow_id: string;
  title: string;
  created_at: string;
}

/** The forms not published yet, newest first. */
export function formDrafts(workflows: Pick<WorkflowSummary, "id" | "name" | "active_version" | "trigger" | "created_at" | "form_deleted_at">[], forms: Pick<FormInfo, "workflow_id">[]): FormDraft[] {
  const live = new Set(forms.map((f) => f.workflow_id));
  return workflows
    .filter((w) => w.trigger?.type === "form" && !w.active_version && !w.form_deleted_at && !live.has(w.id))
    .map((w) => ({ workflow_id: w.id, title: titleOf(w.trigger) || w.name, created_at: w.created_at }))
    .sort((a, b) => b.created_at.localeCompare(a.created_at));
}

const titleOf = (t: unknown) => {
  const title = (t as { config?: { title?: unknown } } | null)?.config?.title;
  return typeof title === "string" ? title.trim() : "";
};

/** Whether a form's names hold every word searched. */
export function formMatches(q: string, ...names: string[]): boolean {
  const text = names.join(" ").toLowerCase();
  return q.toLowerCase().split(/\s+/).every((w) => text.includes(w));
}

/** Where a form's questions are changed. */
export const formEditor = (workflow: string) => `/workflows/${workflow}?tab=settings`;

/** A form's own page. (/forms/:id is where members fill it in.) */
export const formPage = (id: string) => `/forms/${id}/manage`;
