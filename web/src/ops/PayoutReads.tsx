// Payouts and terminals (docs/operator-console.md#payouts-and-terminals):
// whose payouts and POS sales the payment companies do not let Taskiem read.

import { ErrorBox, useLoad } from "../ui";
import { many } from "./business";
import { opsGet, type OpsPayoutCompany, type OpsPayoutRead } from "./client";
import { companyName, readWords } from "./everyday";
import { BusinessLink } from "./Orders";
import { when } from "./work";

export function PayoutReads() {
  const { data, error } = useLoad(() => opsGet<{ companies: OpsPayoutCompany[]; failing: OpsPayoutRead[] }>("/payout-reads"), []);
  return (
    <>
      <h1>Payouts and terminals</h1>
      <p className="hint">Taskiem asks each business’s payment company what it paid out, and for the sales on its POS terminals, and compares them with what was recorded. Here is where that fails. The business sees it on its Money page too.</p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && (
        <>
          <h2>Cannot be read</h2>
          {data.failing.length === 0 && <div className="empty">Every connected payment company answers.</div>}
          {data.failing.map((x) => (
            <div className="card" key={`${x.tenant.id}/${x.connector}/${x.account}`} data-testid="payout-read">
              <h3>
                <BusinessLink tenant={x.tenant} />
              </h3>
              <p className="hint">
                {companyName(x.connector)}, connected as “{x.account}”. {x.last_ok_at ? `Last read ${when(x.last_ok_at)}.` : "Never read yet."}
              </p>
              {readWords(x).map((s) => (
                <p key={s}>{s}</p>
              ))}
            </div>
          ))}
          <h2>By payment company</h2>
          {data.companies.length === 0 && <div className="empty">No business has connected a payment company whose payouts are read.</div>}
          {data.companies.length > 0 && (
            <table className="cards">
              <thead>
                <tr>
                  <th scope="col">Company</th>
                  <th scope="col">Connections</th>
                  <th scope="col">Terminals</th>
                  <th scope="col">Last answered</th>
                </tr>
              </thead>
              <tbody>
                {data.companies.map((c) => (
                  <tr key={c.connector} data-testid="payout-company">
                    <td data-label="Company">
                      {companyName(c.connector)} <span className={`badge sf-status ${c.failing ? "warn" : "ok"}`}>{c.failing ? `${c.failing} failing` : "Fine"}</span>
                    </td>
                    <td data-label="Connections">{c.read.toLocaleString("en-NG")}</td>
                    <td data-label="Terminals">{c.terminals ? `${many(c.terminals, "terminal", "terminals")}${c.terminals_failing ? `, ${c.terminals_failing} failing` : ""}` : "None"}</td>
                    <td data-label="Last answered">{c.last_ok_at ? when(c.last_ok_at) : "Never"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </>
      )}
    </>
  );
}
