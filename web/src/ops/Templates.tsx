// The shared WhatsApp number's message templates
// (docs/operator-console.md#message-templates): what Meta approved of each,
// and sending one to Meta.

import { metaLine, statusWords, type TemplateStatus, type TemplateView } from "../lib/whatsappTemplates";
import { ErrorBox, fmtTime, useAction, useLoad } from "../ui";
import { many } from "./business";
import { useCan } from "./can";
import { opsGet, opsPost, type OpsTemplates } from "./client";
import { Ask } from "./Remind";

const TONE: Record<TemplateStatus, string> = { approved: "ok", pending: "warn", not_submitted: "warn", rejected: "danger", paused: "danger", disabled: "danger" };
const ORDER: TemplateStatus[] = ["rejected", "disabled", "paused", "not_submitted", "pending", "approved"];

/** One line for all of them. */
export function templateSummary(v: OpsTemplates): string {
  const n = (...s: TemplateStatus[]) => v.templates.filter((t) => s.includes(t.status)).length;
  const approved = n("approved");
  if (approved === v.templates.length) return `All ${approved} templates are approved.`;
  const said = [`${approved} of ${v.templates.length} templates are approved`];
  const [stopped, unsent, waits] = [n("rejected", "paused", "disabled"), n("not_submitted"), n("pending")];
  if (stopped) said.push(`${stopped} refused or stopped by Meta`);
  if (unsent) said.push(`${unsent} not submitted`);
  if (waits) said.push(`${waits} waiting for Meta`);
  return `${said.join(", ")}.`;
}

export function Templates() {
  const can = useCan();
  const { data, error, reload } = useLoad(() => opsGet<OpsTemplates>("/health/templates"), []);
  const act = useAction();
  const unsent = data?.templates.filter((t) => t.status === "not_submitted").length ?? 0;
  const list = data ? [...data.templates].sort((a, b) => ORDER.indexOf(a.status) - ORDER.indexOf(b.status) || a.name.localeCompare(b.name)) : [];
  return (
    <>
      <h1>Message templates</h1>
      <p className="hint">
        WhatsApp takes a message to someone who has not written in the last 24 hours only as a template that Meta approved. These are the ones of Taskiem’s own number. Meta is asked about them every hour.
      </p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && !data.whatsapp && <div className="empty">WhatsApp is not set up on this Taskiem.</div>}
      {data?.whatsapp && !data.tracked && (
        <div className="warning" role="note">
          Taskiem does not know the WhatsApp number’s account at Meta, so it cannot tell what is approved, and nothing can be submitted here. An Engineer sets <code>TASKIEM_WHATSAPP_WABA_ID</code> on the server.
        </div>
      )}
      {data?.tracked && (
        <>
          <p role="status" data-testid="ops-templates-summary">
            <strong>{templateSummary(data)}</strong>
          </p>
          {can("health.manage") && (
            <>
              <p>
                <button type="button" disabled={act.busy} onClick={() => void act.run(async () => (await opsPost("/health/templates/check"), reload()), "Checked with Meta.")}>
                  Check with Meta now
                </button>
              </p>
              <ErrorBox error={act.error} />
              {unsent > 1 && <Submit name="all" button={`Submit the ${many(unsent, "template", "templates")} not submitted`} onDone={reload} />}
            </>
          )}
          <table className="cards" aria-label="Message templates">
            <thead>
              <tr>
                <th>Template</th>
                <th>Now</th>
                <th>Kind</th>
                <th>Submitted</th>
              </tr>
            </thead>
            <tbody>
              {list.map((t) => (
                <Row key={t.name} t={t} onDone={reload} />
              ))}
            </tbody>
          </table>
        </>
      )}
    </>
  );
}

function Row({ t, onDone }: { t: TemplateView; onDone: () => void }) {
  const meta = metaLine(t);
  return (
    <tr>
      <td className="primary">
        <code style={{ overflowWrap: "anywhere" }}>{t.name}</code>
        <div className="hint">{t.purpose}</div>
        {t.reason && <div>Meta says: {t.reason}</div>}
        {["rejected", "paused", "disabled"].includes(t.status) && <div className="hint">It is changed in WhatsApp Manager, where Meta says why.</div>}
        {meta?.warn && <div>{meta.text}</div>}
        {t.status === "not_submitted" && <Submit name={t.name} button="Submit to Meta" onDone={onDone} />}
      </td>
      <td data-label="Now">
        <span className={`badge sf-status ${TONE[t.status]}`}>{statusWords(t.status)}</span>
      </td>
      <td data-label="Kind">{{ authentication: "Sign-in code", utility: "Notice", marketing: "Marketing" }[t.category]}</td>
      <td data-label="Submitted">{t.submitted_at ? fmtTime(t.submitted_at) : "Not yet"}</td>
    </tr>
  );
}

const Submit = ({ name, button, onDone }: { name: string; button: string; onDone: () => void }) => (
  <Ask
    op="ops.template.submit"
    target={name}
    path={`/health/templates/${name}/submit`}
    button={button}
    hint="Meta reads it, and mostly answers within a day. What it says is shown here."
    label="Why"
    done="Submitted to Meta."
    needs="health.manage"
    onDone={onDone}
  />
);
