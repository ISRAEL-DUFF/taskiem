// Who pays Taskiem (docs/operator-console.md#who-pays): each business's
// plan, and which are not paid for.

import { Link, useSearchParams } from "react-router-dom";
import { naira } from "../lib/invoices";
import { ErrorBox, fmtTime } from "../ui";
import type { OpsPlanRow, OpsPlanRows } from "./client";
import { nextWords, payingWords, PLAN_STATES, planStatus } from "./invoices";
import { usePaged } from "./paged";

export function Subscriptions() {
  const [params, setParams] = useSearchParams();
  const state = params.get("state") ?? "";
  const { first, rows, error, hasMore, more, busy } = usePaged<OpsPlanRow, OpsPlanRows>("/subscriptions", `state=${encodeURIComponent(state)}`, "subscriptions");
  return (
    <>
      <h1>Who pays Taskiem</h1>
      <p className="hint">Each business’s plan. A business inside another is on that one’s plan, and is not here. Change a plan, a trial or a limit from the business’s own page.</p>
      {first && !first.billing && <p className="warning">Taskiem does not charge for plans yet, so nothing here changes by itself.</p>}
      {first && (
        <p role="status" data-testid="ops-paying">
          <strong>{payingWords(first.counts)}</strong>
        </p>
      )}
      <div className="ops-chips" role="group" aria-label="Show">
        {PLAN_STATES.map((s) => (
          <button key={s.value} type="button" aria-pressed={state === s.value} className={state === s.value ? "primary" : ""} onClick={() => setParams(s.value ? { state: s.value } : {})}>
            {s.label}
          </button>
        ))}
      </div>
      <ErrorBox error={error} />
      {!first && !error && <div className="empty">Loading…</div>}
      {first && rows.length === 0 && <div className="empty">{state === "unpaid" ? "Every business has paid for its plan." : "None."}</div>}
      {rows.length > 0 && (
        <table className="cards">
          <thead>
            <tr>
              <th>Business</th>
              <th>Plan</th>
              <th>Now</th>
              <th>Owes</th>
              <th>Next</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((p) => {
              const s = planStatus(p.status);
              return (
                <tr key={p.tenant_id} data-testid="ops-plan-row">
                  <td className="primary">
                    <Link to={`/ops/tenants/${p.tenant_id}`}>{p.name}</Link> {p.suspended && <span className="badge sf-status danger">Suspended</span>}
                  </td>
                  <td data-label="Plan">
                    {p.plan}, {p.interval === "annual" ? "by the year" : "by the month"}
                  </td>
                  <td data-label="Now">
                    <span>
                      <span className={`badge sf-status ${s.tone}`}>{s.word}</span> {p.past_due_since && ["past_due", "degraded"].includes(p.status) && <span className="hint">since {fmtTime(p.past_due_since)}</span>}
                    </span>
                  </td>
                  <td data-label="Owes">
                    {p.invoice_id && p.owed_kobo != null ? (
                      <span>
                        <Link to={`/ops/invoices/${p.invoice_id}`}>{naira(p.owed_kobo)}</Link>
                      </span>
                    ) : p.credit_kobo > 0 ? (
                      `${naira(p.credit_kobo)} in credit`
                    ) : (
                      "Nothing"
                    )}
                  </td>
                  <td data-label="Next" className="wide">
                    {nextWords(p)}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      )}
      {hasMore && (
        <p>
          <button type="button" onClick={() => void more()} disabled={busy}>
            {busy ? "Loading…" : "Load more"}
          </button>
        </p>
      )}
    </>
  );
}
