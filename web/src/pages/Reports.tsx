import { useState } from "react";
import { get } from "../api";
import { ErrorBox, fmtTime, useLoad } from "../ui";

const KINDS: [string, string, string][] = [
  ["approvals", "Approvals", "Every answer to an approval: who gave it, for whom when approvals were handed over, how they confirmed it was them, and how large the amount was."],
  ["effects", "Failed and reconciled effects", "Steps that stopped for a person because it was not known whether they went through, those settled by asking the bank or service, and what people then said happened."],
  ["pii", "Access to personal data", "Every reveal of personal data in run history, and every erasure."],
  ["changes", "Workflow changes", "Every version: who wrote and published it, its commit or pull request, and what changed from the version before."],
  ["chain", "Audit chain", "Whether the audit log is whole: checked now, with the signed copies made in the period."],
  ["secret-use", "Secret use", "How often each secret and connection was read, per day, and those nobody used."],
];

interface Report {
  kind: string;
  columns: string[];
  rows: Record<string, unknown>[];
  summary?: unknown;
  /** What the rows leave out, in words. */
  note?: string;
}

const NAMES: Record<string, string> = { total_naira: "Total", amount_naira: "Amount", pii: "personal data", step_up: "Confirmed with", error_kind: "Kind of error", first_broken: "First entry that does not match" };
const label = (k: string) => NAMES[k] ?? k.replace(/_/g, " ").replace(/^./, (c) => c.toUpperCase());

/** A summary to read: a list of totals as a table, single figures as rows,
 * what holds more under its own name. */
function Summary({ value }: { value: unknown }) {
  if (Array.isArray(value)) {
    if (value.length === 0) return <p className="hint">None.</p>;
    if (typeof value[0] !== "object" || value[0] === null) return <p>{value.map(cell).join(", ")}</p>;
    const cols = [...new Set(value.flatMap((x) => Object.keys(x as object)))];
    return (
      <div style={{ overflowX: "auto" }}>
        <table>
          <thead>
            <tr>
              {cols.map((c) => (
                <th key={c}>{label(c)}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {(value as Record<string, unknown>[]).map((x, i) => (
              <tr key={i}>
                {cols.map((c) => (
                  <td key={c}>{c.endsWith("_naira") && typeof x[c] === "number" ? `₦${(x[c] as number).toLocaleString("en-NG")}` : cell(x[c])}</td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    );
  }
  if (typeof value !== "object" || value === null) return <p>{cell(value)}</p>;
  const all = Object.entries(value as Record<string, unknown>);
  if (all.length === 0) return <p className="hint">None.</p>;
  const plain = all.filter(([, v]) => typeof v !== "object" || v === null);
  return (
    <>
      {plain.length > 0 && (
        <table>
          <tbody>
            {plain.map(([k, v]) => (
              <tr key={k}>
                <td>{label(k)}</td>
                <td>{cell(v)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {all
        .filter(([, v]) => typeof v === "object" && v !== null)
        .map(([k, v]) => (
          <div key={k}>
            <h3>{label(k)}</h3>
            <Summary value={v} />
          </div>
        ))}
    </>
  );
}

function cell(v: unknown): string {
  if (v === null || v === undefined) return "";
  if (Array.isArray(v)) return v.map((x) => (typeof x === "object" ? JSON.stringify(x) : String(x))).join("; ");
  if (typeof v === "boolean") return v ? "yes" : "no";
  if (typeof v === "string" && /^\d{4}-\d\d-\d\dT/.test(v)) return fmtTime(v);
  return String(v);
}

/** Compliance reports (spec 9.6) for examiners and internal audit. */
export function Reports() {
  const today = new Date().toISOString().slice(0, 10);
  const quarterAgo = new Date(Date.now() - 90 * 864e5).toISOString().slice(0, 10);
  const [kind, setKind] = useState("approvals");
  const [from, setFrom] = useState(quarterAgo);
  const [to, setTo] = useState(today);
  const q = `from=${from}&to=${to}`;
  const wrong = from > to;
  const { data, error } = useLoad(() => (wrong ? Promise.resolve(null) : get<Report>(`/v1/reports/${kind}?${q}`)), [kind, q, wrong]);
  const about = KINDS.find(([k]) => k === kind);
  return (
    <>
      <div className="toolbar">
        <h1 className="grow" style={{ margin: 0 }}>
          Reports
        </h1>
        <select aria-label="Report" value={kind} onChange={(e) => setKind(e.target.value)} style={{ width: "auto" }}>
          {KINDS.map(([k, label]) => (
            <option key={k} value={k}>
              {label}
            </option>
          ))}
        </select>
        <input type="date" aria-label="From" value={from} onChange={(e) => setFrom(e.target.value)} style={{ width: "auto" }} />
        <input type="date" aria-label="To" value={to} onChange={(e) => setTo(e.target.value)} style={{ width: "auto" }} />
        {!wrong && (
          <a className="button" href={`/v1/reports/${kind}?${q}&format=csv`} download>
            Download CSV
          </a>
        )}
      </div>
      <p className="hint">{about?.[2]} Viewing and downloading reports is audited.</p>
      {wrong && <p className="warning" role="alert">From is after To. Choose a From date before the To date.</p>}
      <ErrorBox error={error} />
      {data?.note && <p className="hint" data-testid="report-note">{data.note}</p>}
      {data?.summary !== undefined && (
        <section className="card">
          <h2 style={{ marginTop: 0 }}>Summary</h2>
          <Summary value={data.summary} />
        </section>
      )}
      {data && data.rows.length === 0 && <div className="empty card">Nothing in this period.</div>}
      {data && data.rows.length > 0 && (
        <div style={{ overflowX: "auto" }} tabIndex={0} role="region" aria-label="Report rows">
          <table data-testid="report-table">
            <thead>
              <tr>
                {data.columns.map((c) => (
                  <th key={c}>{label(c)}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {data.rows.map((r, i) => (
                <tr key={i}>
                  {data.columns.map((c) => (
                    <td key={c}>{cell(r[c])}</td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  );
}
