// Taskiem's invoices to businesses (docs/operator-console.md#invoices):
// all of them, one of them, and who they are from.

import { useState, type FormEvent } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { naira } from "../lib/invoices";
import { toast } from "../toast";
import { ErrorBox, Field, fmtTime, useAction, useLoad } from "../ui";
import { useCan } from "./can";
import { opsGet, withStepUp, type OpsInvoiceRow, type OpsInvoiceView, type OpsIssuer } from "./client";
import { monthWords } from "./costs";
import { GivenBack } from "./Credits";
import { INVOICE_STATES, invoiceStatus, isExtra, lastMonths, paymentWords, planStatus, unpaidWords } from "./invoices";
import { usePaged } from "./paged";
import { Ask } from "./Remind";
import { when } from "./work";

export function Invoices() {
  const [params, setParams] = useSearchParams();
  const q = { state: params.get("state") ?? "", month: params.get("month") ?? "", number: params.get("number") ?? "" };
  const go = (to: Partial<typeof q>) => setParams(Object.fromEntries(Object.entries({ ...q, ...to }).filter(([, v]) => v)));
  const { first, rows, error, hasMore, more, busy } = usePaged<OpsInvoiceRow, { invoices: OpsInvoiceRow[]; has_more: boolean }>("/invoices", new URLSearchParams(q).toString(), "invoices");
  return (
    <>
      <h1>Taskiem’s invoices</h1>
      <p className="hint">What Taskiem asked businesses to pay for their plans. One that is not finished is for a plan a business chose and has not paid for: nobody owes it.</p>
      <Issuer />
      <Find key={q.number} value={q.number} onFind={(number) => (number ? setParams({ number }) : go({ number: "" }))} />
      {!q.number && (
        <>
          <div className="ops-chips" role="group" aria-label="Show">
            {INVOICE_STATES.map((s) => (
              <button key={s.value} type="button" aria-pressed={q.state === s.value} className={q.state === s.value ? "primary" : ""} onClick={() => go({ state: s.value })}>
                {s.label}
              </button>
            ))}
          </div>
          <Field label="Issued in">
            <select value={q.month} onChange={(e) => go({ month: e.target.value })}>
              <option value="">Any month</option>
              {lastMonths().map((m) => (
                <option key={m} value={m}>
                  {monthWords(m)}
                </option>
              ))}
            </select>
          </Field>
        </>
      )}
      <ErrorBox error={error} />
      {!first && !error && <div className="empty">Loading…</div>}
      {first && rows.length === 0 && <div className="empty">{q.number ? `No invoice has the number ${q.number}.` : "None."}</div>}
      {rows.length > 0 && (
        <table className="cards">
          <thead>
            <tr>
              <th>Invoice</th>
              <th>Business</th>
              <th>Plan</th>
              <th>Total</th>
              <th>Now</th>
              <th>Issued</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((i) => {
              const s = invoiceStatus(i);
              return (
                <tr key={i.id} data-testid="ops-invoice-row">
                  <td className="primary">
                    <Link to={`/ops/invoices/${i.id}`}>{i.number}</Link>
                  </td>
                  <td data-label="Business">
                    <Link to={`/ops/tenants/${i.tenant_id}`}>{i.name}</Link>
                  </td>
                  <td data-label="Plan">{i.plan}</td>
                  <td data-label="Total">{naira(i.total_kobo)}</td>
                  <td data-label="Now">
                    <span className={`badge sf-status ${s.tone}`}>{s.word}</span>
                  </td>
                  <td data-label="Issued">{fmtTime(i.issued_at)}</td>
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

function Find({ value, onFind }: { value: string; onFind: (number: string) => void }) {
  const [number, setNumber] = useState(value);
  return (
    <form
      className="toolbar"
      role="search"
      onSubmit={(e) => {
        e.preventDefault();
        onFind(number.trim().toUpperCase());
      }}
    >
      <input aria-label="Invoice number" type="search" autoComplete="off" autoCapitalize="characters" placeholder="TKM-2026-000123" value={number} maxLength={40} onChange={(e) => setNumber(e.target.value)} />
      <button type="submit">Find</button>
      {value && (
        <button type="button" onClick={() => onFind("")}>
          Show all
        </button>
      )}
    </form>
  );
}

/** Who the invoices are from. */
function Issuer() {
  const { data, error, reload } = useLoad(() => opsGet<{ issuer: OpsIssuer | null }>("/invoice-issuer"), []);
  const manage = useCan()("billing.manage");
  const [open, setOpen] = useState(false);
  if (!data) return <ErrorBox error={error} />;
  const i = data.issuer;
  return (
    <section className="card" aria-labelledby="ops-issuer" data-testid="ops-issuer">
      <h2 id="ops-issuer">Who they are from</h2>
      {i ? (
        <>
          <p style={{ whiteSpace: "pre-line" }}>
            <strong>{i.name}</strong>
            {`\n${i.address}`}
            {i.tin && `\nTax number ${i.tin}`}
            {i.email && `\n${i.email}`}
          </p>
          <p className="hint">
            Set {when(i.at)} by {i.by.replace(/^operator:/, "")}.{!i.tin && " It has no tax number, which an invoice with VAT needs."}
          </p>
        </>
      ) : (
        <p className="warning">Nobody has given Taskiem’s registered name, address and tax number yet, so new invoices say only “Taskiem”.</p>
      )}
      {manage && !open && (
        <button type="button" onClick={() => setOpen(true)}>
          {i ? "Change it" : "Give them"}
        </button>
      )}
      {open && (
        <IssuerForm
          was={i}
          onClose={() => setOpen(false)}
          onDone={() => {
            setOpen(false);
            reload();
          }}
        />
      )}
    </section>
  );
}

function IssuerForm({ was, onDone, onClose }: { was: OpsIssuer | null; onDone: () => void; onClose: () => void }) {
  const [f, setF] = useState({ name: was?.name ?? "", address: was?.address ?? "", tin: was?.tin ?? "", email: was?.email ?? "", reason: "" });
  const set = (x: Partial<typeof f>) => setF((now) => ({ ...now, ...x }));
  const act = useAction();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      await withStepUp("ops.invoice.issuer", "invoices", "/invoice-issuer", { ...f, reason: f.reason.trim() });
      toast("New invoices are from this.");
      onDone();
    }, false);
  };
  return (
    <form onSubmit={submit} aria-label="Who the invoices are from">
      <p className="hint">Printed on every invoice from now on. Those already issued keep what they had.</p>
      <Field label="Registered name">
        <input value={f.name} onChange={(e) => set({ name: e.target.value })} maxLength={200} autoFocus />
      </Field>
      <Field label="Address">
        <textarea rows={3} value={f.address} onChange={(e) => set({ address: e.target.value })} maxLength={500} />
      </Field>
      <Field label="Tax number">
        <input value={f.tin} onChange={(e) => set({ tin: e.target.value })} maxLength={50} />
      </Field>
      <Field label="Email for questions">
        <input type="email" value={f.email} onChange={(e) => set({ email: e.target.value })} maxLength={254} />
      </Field>
      <Field label="Why">
        <input value={f.reason} onChange={(e) => set({ reason: e.target.value })} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !f.name.trim() || !f.address.trim() || !f.reason.trim()}>
          Save with passkey
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </p>
    </form>
  );
}

export function Invoice() {
  const { id = "" } = useParams();
  const { data, error, reload } = useLoad(() => opsGet<OpsInvoiceView>(`/invoices/${id}`), [id]);
  if (!data || data.invoice.id !== id)
    return (
      <>
        <Back />
        <h1>Invoice</h1>
        {error ? <ErrorBox error={error} /> : <div className="empty">Loading…</div>}
      </>
    );
  const { invoice: i } = data;
  const s = invoiceStatus({ ...i, begun: data.begun });
  const open = i.status === "open" && data.billing;
  return (
    <>
      <Back />
      <h1>
        {i.number} <span className={`badge sf-status ${s.tone}`}>{s.word}</span>
      </h1>
      <dl className="kv" data-testid="ops-invoice">
        <dt>Business</dt>
        <dd>
          <Link to={`/ops/tenants/${data.tenant_id}`}>{data.name}</Link>
          {data.closed && " (closed)"}
        </dd>
        <dt>For</dt>
        <dd>
          {fmtTime(i.period_start)} to {fmtTime(i.period_end)}
        </dd>
        <dt>Issued</dt>
        <dd>{fmtTime(i.issued_at)}</dd>
        <dt>{i.paid_at ? "Paid" : "Due"}</dt>
        <dd>{fmtTime(i.paid_at ?? i.due_at)}</dd>
        <dt>Its plan now</dt>
        <dd>{data.plan_status ? planStatus(data.plan_status).word : "None"}</dd>
        {i.meta?.replaces && (
          <>
            <dt>In place of</dt>
            <dd>
              <Link to={`/ops/invoices?number=${encodeURIComponent(i.meta.replaces)}`}>{i.meta.replaces}</Link>
            </dd>
          </>
        )}
      </dl>
      {data.owed && <p className="warning">{unpaidWords(data)}</p>}
      {data.owed && !data.closed && (
        <p>
          <Link to={`/ops/billing-emails?tenant=${data.tenant_id}`}>Remind it, and the reminders it had</Link>
        </p>
      )}

      <table className="cards">
        <thead>
          <tr>
            <th>What for</th>
            <th>Amount</th>
          </tr>
        </thead>
        <tbody>
          {i.lines.map((l, k) => (
            <tr key={k} data-testid="ops-invoice-line">
              <td className="primary">{l.description}</td>
              <td data-label="Amount">{naira(l.amount_kobo)}</td>
            </tr>
          ))}
          <tr>
            <td className="primary">VAT at {i.vat_rate_bp / 100}%</td>
            <td data-label="Amount">{naira(i.vat_kobo)}</td>
          </tr>
          <tr data-testid="ops-invoice-total">
            <td className="primary">
              <strong>Total</strong>
            </td>
            <td data-label="Amount">
              <strong>{naira(i.total_kobo)}</strong>
            </td>
          </tr>
        </tbody>
      </table>
      <p>
        <a className="button" href={`/v1/ops/invoices/${i.id}/pdf`} target="_blank" rel="noreferrer">
          Open as a PDF
        </a>
      </p>

      <GivenBack d={data} onDone={reload} />

      <h2>Payments</h2>
      {data.payments.length === 0 && <p className="hint">Nobody has tried to pay it.</p>}
      {data.payments.length > 0 && (
        <ul className="ops-bills">
          {data.payments.map((p) => (
            <li key={p.id} data-testid="ops-invoice-payment">
              <span>
                <Link to={`/ops/payments/${p.id}`}>{naira(p.amount_kobo)}</Link>. {paymentWords(p)}
              </span>
              <span className="hint">
                {when(p.verified_at ?? p.at)} · {p.reference}
                {p.failure && ` · ${p.failure}`}
              </span>
            </li>
          ))}
        </ul>
      )}

      {!data.closed && (
        <Ask
          needs="billing.remind"
          op="ops.invoice.send"
          target={i.id}
          path={`/invoices/${i.id}/send`}
          button="Email it again"
          hint="It goes, as a PDF, to the business’s owners and the address it gave for its bills."
          done="It is sent."
          onDone={reload}
        />
      )}
      {open && !data.owed && (
        <Ask
          needs="billing.manage"
          op="ops.invoice.cancel"
          target={i.id}
          path={`/invoices/${i.id}/cancel`}
          button="Cancel this invoice"
          hint="The business only began to pay for a plan. Its plan stays as it is, and it can choose again. Its owners are emailed. If one of them has just paid by transfer, wait until that shows."
          done="It is cancelled."
          onDone={reload}
        />
      )}
      {open && data.owed && <CancelOwed d={data} onDone={reload} />}
    </>
  );
}

const Back = () => (
  <p>
    <Link to="/ops/invoices">Taskiem’s invoices</Link>
  </p>
);

/** Cancelling one a business owes: its plan ends, or another takes its place. */
function CancelOwed({ d, onDone }: { d: OpsInvoiceView; onDone: () => void }) {
  const can = useCan();
  const nav = useNavigate();
  const [open, setOpen] = useState(false);
  const [plan, setPlan] = useState(d.plans.some((p) => p.id === d.invoice.plan) ? d.invoice.plan : "");
  const [interval, setInterval] = useState(d.invoice.interval);
  const [without, setWithout] = useState<number[]>([]);
  const [reason, setReason] = useState("");
  const act = useAction();
  if (!can("billing.manage")) return null;
  if (!open)
    return (
      <p>
        <button type="button" onClick={() => setOpen(true)}>
          Cancel this invoice
        </button>
      </p>
    );
  const end = plan === "";
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const target = `${d.invoice.id}/${end ? "end" : [plan, interval, ...without.map((k) => `-${k}`)].join("/")}`;
      const out = await withStepUp<{ next?: string; next_number?: string }>("ops.invoice.cancel", target, `/invoices/${d.invoice.id}/cancel`, { ...(end ? { end } : { plan, interval, without }), reason: reason.trim() });
      toast(out.next_number ? `Cancelled. ${out.next_number} takes its place.` : "Cancelled. Its plan has ended.");
      if (out.next) nav(`/ops/invoices/${out.next}`);
      else onDone();
    }, false);
  };
  return (
    <form className="card" onSubmit={submit} aria-label="Cancel this invoice">
      <p className="hint">
        The business owes this one, so say what follows. A new invoice is for the same time, and gives it the full time to pay again. If its owner has just paid by transfer, wait until that shows. Its owners are emailed.
      </p>
      <Field label="What follows">
        <select value={plan} onChange={(e) => setPlan(e.target.value)}>
          {d.plans.map((p) => (
            <option key={p.id} value={p.id}>
              A new invoice for {p.name}, {naira(interval === "annual" ? p.annual_kobo : p.monthly_kobo)} before VAT
            </option>
          ))}
          <option value="">Nothing: its plan ends</option>
        </select>
      </Field>
      {!end && (
        <Field label="Paid">
          <select value={interval} onChange={(e) => setInterval(e.target.value)}>
            <option value="monthly">By the month</option>
            <option value="annual">By the year</option>
          </select>
        </Field>
      )}
      {!end && d.invoice.lines.some((l) => isExtra(l.kind)) && (
        <fieldset style={{ border: 0, padding: 0, margin: "0 0 14px" }}>
          <legend>Extra use it still pays for</legend>
          {d.invoice.lines.map((l, k) =>
            isExtra(l.kind) ? (
              <label key={k} className="check" style={{ display: "block", margin: "6px 0" }}>
                <input type="checkbox" checked={!without.includes(k)} onChange={(e) => setWithout((was) => (e.target.checked ? was.filter((x) => x !== k) : [...was, k].sort((a, b) => a - b)))} /> {l.description}, {naira(l.amount_kobo)}
              </label>
            ) : null,
          )}
        </fieldset>
      )}
      <Field label="Why (the business can read it in its audit log)">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !reason.trim()}>
          Cancel it with passkey
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Keep it
        </button>
      </p>
    </form>
  );
}
