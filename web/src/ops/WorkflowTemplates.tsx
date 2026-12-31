// The ready workflows (docs/operator-console.md#ready-workflows): how much
// each is used, and taking a broken one down.

import { useState } from "react";
import { ErrorBox, Field, useLoad } from "../ui";
import { many } from "./business";
import { opsGet, type OpsWorkflowTemplate } from "./client";
import { failShare, sortTemplates, type Order } from "./content";
import { Ask } from "./Remind";
import { when } from "./work";

const n = (x: number) => x.toLocaleString("en-NG");

/** How many show before the rest are asked for. */
const FIRST = 25;

export function WorkflowTemplates() {
  const { data, error, reload } = useLoad(() => opsGet<{ templates: OpsWorkflowTemplate[] }>("/workflow-templates"), []);
  const [order, setOrder] = useState<Order>("used");
  const [find, setFind] = useState("");
  const [all, setAll] = useState(false);
  const words = find.trim().toLowerCase();
  const down = data?.templates.filter((t) => t.hidden) ?? [];
  const list = sortTemplates(data?.templates.filter((t) => !t.hidden && (!words || `${t.title} ${t.id}`.toLowerCase().includes(words))) ?? [], order);
  return (
    <>
      <h1>Ready workflows</h1>
      <p className="hint">The workflows a business can start from, and how many use each. Failed runs can be the business’s own doing: many businesses failing on one is a sign that it is broken.</p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {down.length > 0 && (
        <>
          <h2>Taken down</h2>
          {down.map((t) => (
            <One key={t.id} t={t} onDone={reload} />
          ))}
          <h2>Offered</h2>
        </>
      )}
      {data && (
        <>
          <div className="row">
            <Field label="Find">
              <input type="search" value={find} onChange={(e) => setFind(e.target.value)} />
            </Field>
            <Field label="First">
              <select value={order} onChange={(e) => setOrder(e.target.value as Order)}>
                <option value="used">Used by most businesses</option>
                <option value="new">Made most in 30 days</option>
                <option value="failing">Most failed runs</option>
                <option value="name">By name</option>
              </select>
            </Field>
          </div>
          {list.length === 0 && <div className="empty">No ready workflow is called that.</div>}
          {(all ? list : list.slice(0, FIRST)).map((t) => (
            <One key={t.id} t={t} onDone={reload} />
          ))}
          {!all && list.length > FIRST && (
            <p>
              <button type="button" onClick={() => setAll(true)}>
                Show the other {n(list.length - FIRST)}
              </button>
            </p>
          )}
        </>
      )}
    </>
  );
}

function One({ t, onDone }: { t: OpsWorkflowTemplate; onDone: () => void }) {
  const failed = failShare(t);
  return (
    <div className="card" data-testid="ready-workflow">
      <h3>
        {t.title} {t.hidden && <span className="badge sf-status danger">Taken down</span>} {t.replaced_by && <span className="badge">Replaced by a newer one</span>}
      </h3>
      <p className="hint">
        {t.summary} <code>{t.id}</code>
      </p>
      {t.workflows === 0 ? (
        <p>Nobody has used it.</p>
      ) : (
        <p>
          <strong>{many(t.businesses, "business", "businesses")}</strong>, {many(t.workflows, "workflow", "workflows")}, {n(t.live)} live. {n(t.lately)} made in 30 days.{" "}
          {failed === null ? "No runs in 7 days." : `${many(t.runs, "run", "runs")} in 7 days, ${n(t.failed)} failed (${failed}%).`}
        </p>
      )}
      {t.hidden && (
        <p>
          Taken down {when(t.hidden.at)} by {t.hidden.by.replace(/^operator:/, "")}: {t.hidden.reason}
        </p>
      )}
      {t.hidden ? (
        <Ask
          op="ops.workflow_template.show"
          target={t.id}
          path={`/workflow-templates/${t.id}/show`}
          button="Offer it again"
          hint="Businesses can start from it again within a minute."
          label="Why"
          send="Offer it with passkey"
          done="Offered again."
          needs="templates"
          onDone={onDone}
        />
      ) : (
        !t.replaced_by && (
          <Ask
            op="ops.workflow_template.hide"
            target={t.id}
            path={`/workflow-templates/${t.id}/hide`}
            button="Take it down"
            hint="Nobody can start from it, and the assistant does not suggest it. Workflows made from it go on. You can offer it again."
            label="Why"
            send="Take it down with passkey"
            done="Taken down."
            needs="templates"
            onDone={onDone}
          />
        )
      )}
    </div>
  );
}
