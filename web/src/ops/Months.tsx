// A month of what Taskiem invoiced and was paid, with its VAT, for the
// accountant (docs/operator-console.md#month-end).

import { Link, useSearchParams } from "react-router-dom";
import { actorLabel } from "../lib/ops";
import { ErrorBox, Field, fmtTime, useLoad } from "../ui";
import { opsGet, type OpsMonth, type OpsSales } from "./client";
import { monthWords } from "./costs";
import { lastMonths } from "./invoices";
import { beforeClosing, companyWords, FILES, leftWords, monthStatus, saleRows, signed } from "./months";
import { moneyIn } from "./payments";
import { Ask } from "./Remind";

export function Months() {
  const [params, setParams] = useSearchParams();
  const months = lastMonths();
  const month = params.get("month") ?? months[1] ?? "";
  const { data, error, reload } = useLoad(() => opsGet<OpsMonth>(`/months/${encodeURIComponent(month)}`), [month]);
  const status = data && monthStatus(data);
  const first = data ? beforeClosing(data) : [];
  return (
    <>
      <h1>Month end and VAT</h1>
      <p className="hint">What Taskiem invoiced and was paid in a month, for the accountant. Close a month once its figures are checked: that keeps them, and stops nothing.</p>
      <Field label="Month">
        <select value={month} onChange={(e) => setParams({ month: e.target.value })}>
          {(months.includes(month) ? months : [month, ...months]).map((m) => (
            <option key={m} value={m}>
              {/^\d{4}-\d{2}$/.test(m) ? monthWords(m) : m}
            </option>
          ))}
        </select>
      </Field>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && status && data.month === month && (
        <>
          <p data-testid="ops-month-status">
            <span className={`badge sf-status ${status.tone}`}>{status.word}</span> {status.more}
            {data.closings[0] && !status.more && `By ${actorLabel(data.closings[0].by)}, ${fmtTime(data.closings[0].at)}. “${data.closings[0].note}”`}
          </p>

          {data.open.some((m) => m !== data.month) && (
            <p data-testid="ops-month-open">
              Also not closed:{" "}
              {data.open
                .filter((m) => m !== data.month)
                .map((m, k) => (
                  <span key={m}>
                    {k > 0 && ", "}
                    <Link to={`/ops/months?month=${m}`}>{monthWords(m)}</Link>
                  </span>
                ))}
            </p>
          )}

          <Sales id="ops-month-issued" title="Invoiced" of={data.figures.issued} hint="By the day an invoice was issued. One for a plan a business chose and did not pay for is not counted. One cancelled in a later month is taken off in that month." />
          <Sales id="ops-month-paid" title="Paid" of={data.figures.paid} hint="By the day an invoice was paid. Ask your accountant which of the two Taskiem’s VAT return goes by." />

          <section aria-labelledby="ops-month-money">
            <h2 id="ops-month-money">Money in and back</h2>
            <p className="hint">Before what the payment company keeps for itself. It has payments that paid for nothing too, until they are sent back.</p>
            {data.figures.takings.length === 0 && <div className="empty">None.</div>}
            {data.figures.takings.length > 0 && (
              <table className="cards" aria-labelledby="ops-month-money">
                <thead>
                  <tr>
                    <th>Through</th>
                    <th>Came in</th>
                    <th>Went back</th>
                    <th>Left</th>
                  </tr>
                </thead>
                <tbody>
                  {data.figures.takings.map((t) => (
                    <tr key={`${t.provider}/${t.currency}`} data-testid="ops-month-taking">
                      <td className="primary">{companyWords(t.provider)}</td>
                      <td data-label="Came in">
                        {moneyIn(t.in_kobo, t.currency)} ({t.in.toLocaleString("en-NG")})
                      </td>
                      <td data-label="Went back">
                        {moneyIn(-t.back_kobo, t.currency)} ({t.back.toLocaleString("en-NG")})
                      </td>
                      <td data-label="Left">{leftWords(t)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </section>

          <section aria-labelledby="ops-month-files">
            <h2 id="ops-month-files">For the accountant</h2>
            <p className="hint">Files that open in Excel. They have businesses’ names in them, and each download is in the record.</p>
            <ul className="ops-bills">
              {FILES.map((f) => (
                <li key={f.file}>
                  <a href={`/v1/ops/months/${data.month}/${f.file}`} download>
                    {f.label}
                  </a>
                  <span className="hint">{f.about}</span>
                </li>
              ))}
            </ul>
          </section>

          {data.ended && (data.closings.length === 0 || data.changed) && (
            <section aria-labelledby="ops-month-close">
              <h2 id="ops-month-close">Close {monthWords(data.month)}</h2>
              {first.length > 0 && (
                <>
                  <p>Look at these first. They do not stop you.</p>
                  <ul data-testid="ops-month-first">
                    {first.map((x) => (
                      <li key={x.text}>
                        <Link to={x.to}>{x.text}</Link>
                      </li>
                    ))}
                  </ul>
                </>
              )}
              <Ask
                key={data.month}
                op="ops.month.close"
                target={data.month}
                path={`/months/${data.month}/close`}
                needs="billing.manage"
                body={{ figures: data.figures }}
                hint="Its figures are kept as they are now, with your name and the day. If one changes later, this page says so."
                button={data.closings.length ? "Close it again" : "Close this month"}
                send="Close it with passkey"
                label="What you checked (it stays with the month)"
                done={`${monthWords(data.month)} is closed.`}
                onDone={reload}
              />
            </section>
          )}
          {data.closings.length > 0 && (data.closings.length > 1 || data.changed) && (
            <section aria-labelledby="ops-month-before">
              <h2 id="ops-month-before">When it was closed</h2>
              <ul className="ops-bills">
                {data.closings.map((c) => (
                  <li key={c.at} data-testid="ops-month-closing">
                    {fmtTime(c.at)}, by {actorLabel(c.by)}: invoiced {signed(c.figures.issued.all.total_kobo)}, {signed(c.figures.issued.all.vat_kobo)} of it VAT; paid {signed(c.figures.paid.all.total_kobo)}, {signed(c.figures.paid.all.vat_kobo)} of it VAT. <span className="hint">“{c.note}”</span>
                  </li>
                ))}
              </ul>
            </section>
          )}
        </>
      )}
    </>
  );
}

function Sales({ id, title, hint, of }: { id: string; title: string; hint: string; of: OpsSales }) {
  const rows = saleRows(of);
  const all = rows.length > 1 ? [...rows, { label: "In all", ...of.all }] : rows;
  return (
    <section aria-labelledby={id}>
      <h2 id={id}>{title}</h2>
      <p className="hint">{hint}</p>
      {rows.length === 0 && <div className="empty">Nothing.</div>}
      {rows.length > 0 && (
        <table className="cards" aria-labelledby={id} data-testid={id}>
          <thead>
            <tr>
              <th>What</th>
              <th>How many</th>
              <th>Before VAT</th>
              <th>VAT</th>
              <th>Total</th>
            </tr>
          </thead>
          <tbody>
            {all.map((r) => (
              <tr key={r.label}>
                <td className="primary">{r.label}</td>
                <td data-label="How many">{r.n.toLocaleString("en-NG")}</td>
                <td data-label="Before VAT">{signed(r.subtotal_kobo)}</td>
                <td data-label="VAT">
                  <strong>{signed(r.vat_kobo)}</strong>
                </td>
                <td data-label="Total">{signed(r.total_kobo)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}
