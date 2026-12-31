// Partners (docs/operator-console.md#partners): businesses that put Taskiem
// in their own app, for businesses of their own.

import { Link } from "react-router-dom";
import { ErrorBox, useLoad } from "../ui";
import { opsGet, type OpsPartnerRow } from "./client";
import { usedOf } from "./partners";
import { when } from "./work";

export function Partners() {
  const { data, error } = useLoad(() => opsGet<{ partners: OpsPartnerRow[] }>("/partners"), []);
  return (
    <>
      <h1>Partners</h1>
      <p className="hint">
        Businesses that put Taskiem in an app of their own, for businesses of their own. To make one a partner, open it in <Link to="/ops/tenants">All businesses</Link>.
      </p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data?.partners.length === 0 && <div className="empty">No business is a partner yet.</div>}
      {data && data.partners.length > 0 && (
        <table className="cards">
          <thead>
            <tr>
              <th scope="col">Partner</th>
              <th scope="col">Businesses under it</th>
              <th scope="col">Apps on</th>
              <th scope="col">Runs today</th>
              <th scope="col">Runs this month</th>
            </tr>
          </thead>
          <tbody>
            {data.partners.map((p) => (
              <tr key={p.id} data-testid="ops-partner">
                <td className="primary">
                  <span>
                    <Link to={`/ops/partners/${p.id}`}>{p.name}</Link> {p.off_at && <span className="badge sf-status danger">Switched off</span>}
                    {p.status === "suspended" && <span className="badge sf-status warn">Business suspended</span>}
                    {p.off_at && <span className="hint"> {when(p.off_at)}</span>}
                  </span>
                </td>
                <td data-label="Businesses under it">{usedOf(p.children, p.max_children)}</td>
                <td data-label="Apps on">{(p.off_at ? 0 : p.apps).toLocaleString("en-NG")}</td>
                <td data-label="Runs today">{usedOf(p.runs_today, p.runs_per_day)}</td>
                <td data-label="Runs this month">{usedOf(p.runs_month, p.runs_per_month)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  );
}
