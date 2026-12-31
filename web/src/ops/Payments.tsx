// What businesses paid Taskiem (docs/operator-console.md#payments-to-taskiem):
// all of it, one payment, and sending one back.

import { useState, type FormEvent } from "react";
import { Link, useParams, useSearchParams } from "react-router-dom";
import { naira } from "../lib/invoices";
import { toast } from "../toast";
import { ErrorBox, Field, fmtTime, useAction, useLoad } from "../ui";
import { useAlone, useCan } from "./can";
import { opsGet, type OpsPaymentRow, type OpsPaymentView, type OpsRefund } from "./client";
import { monthWords } from "./costs";
import { invoiceStatus, lastMonths, paymentWords } from "./invoices";
import { usePaged } from "./paged";
import { koboOf, maySayEnd, moneyIn, owedWords, PAYMENT_STATES, paymentStatus, refundWords } from "./payments";
import { Ask } from "./Remind";
import { ask, askedWords } from "./Requests";
import { when } from "./work";

export function Payments() {
  const [params, setParams] = useSearchParams();
  const q = { state: params.get("state") ?? "back", month: params.get("month") ?? "", reference: params.get("reference") ?? "" };
  const go = (to: Partial<typeof q>) => setParams(Object.fromEntries(Object.entries({ ...q, ...to }).filter(([k, v]) => (k === "state" ? v !== "back" : v))));
  const query = new URLSearchParams(q.reference ? { reference: q.reference } : { state: q.state, month: q.month }).toString();
  const { first, rows, error, hasMore, more, busy } = usePaged<OpsPaymentRow, { payments: OpsPaymentRow[]; has_more: boolean }>("/payments", query, "payments");
  return (
    <>
      <h1>Payments to Taskiem</h1>
      <p className="hint">What businesses paid for their plans. One paid twice, for a cancelled invoice, or of a wrong amount is theirs, and goes back.</p>
      <Find key={q.reference} value={q.reference} onFind={(reference) => (reference ? setParams({ reference }) : go({ reference: "" }))} />
      {!q.reference && (
        <>
          <div className="ops-chips" role="group" aria-label="Show">
            {PAYMENT_STATES.map((s) => (
              <button key={s.value} type="button" aria-pressed={q.state === s.value} className={q.state === s.value ? "primary" : ""} onClick={() => go({ state: s.value })}>
                {s.label}
              </button>
            ))}
          </div>
          <Field label="Paid in">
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
      {first && rows.length === 0 && <div className="empty">{q.reference ? "No payment has that reference." : q.state === "back" && !q.month ? "Nothing is to be sent back." : "None."}</div>}
      {rows.length > 0 && (
        <table className="cards">
          <thead>
            <tr>
              <th>Business</th>
              <th>Amount</th>
              <th>Invoice</th>
              <th>Now</th>
              <th>To send back</th>
              <th>When</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((p) => {
              const s = paymentStatus(p);
              return (
                <tr key={p.id} data-testid="ops-payment-row">
                  <td className="primary">
                    <Link to={`/ops/payments/${p.id}`}>{p.name}</Link>
                  </td>
                  <td data-label="Amount">{p.paid_kobo > 0 ? moneyIn(p.paid_kobo, p.currency) : naira(p.asked_kobo)}</td>
                  <td data-label="Invoice">
                    <Link to={`/ops/invoices/${p.invoice_id}`}>{p.invoice}</Link>
                  </td>
                  <td data-label="Now">
                    <span className={`badge sf-status ${s.tone}`}>{s.word}</span>
                  </td>
                  <td data-label="To send back">{p.owed_kobo > 0 ? moneyIn(p.owed_kobo, p.currency) : "None"}</td>
                  <td data-label="When">{fmtTime(p.at)}</td>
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

function Find({ value, onFind }: { value: string; onFind: (reference: string) => void }) {
  const [ref, setRef] = useState(value);
  return (
    <form
      className="toolbar"
      role="search"
      onSubmit={(e) => {
        e.preventDefault();
        onFind(ref.trim());
      }}
    >
      <input aria-label="Payment reference" type="search" autoComplete="off" autoCapitalize="none" placeholder="tkm-…" value={ref} maxLength={100} onChange={(e) => setRef(e.target.value)} />
      <button type="submit">Find</button>
      {value && (
        <button type="button" onClick={() => onFind("")}>
          Show all
        </button>
      )}
    </form>
  );
}

const Back = () => (
  <p>
    <Link to="/ops/payments">Payments to Taskiem</Link>
  </p>
);

export function Payment() {
  const { id = "" } = useParams();
  const { data, error, reload } = useLoad(() => opsGet<OpsPaymentView>(`/payments/${id}`), [id]);
  const [told, setTold] = useState("");
  if (!data || data.payment.id !== id)
    return (
      <>
        <Back />
        <h1>Payment</h1>
        {error ? <ErrorBox error={error} /> : <div className="empty">Loading…</div>}
      </>
    );
  const { payment: p, invoice: i, refunds } = data;
  const s = paymentStatus({ ...p, refund_state: refunds[0]?.state ?? null });
  return (
    <>
      <Back />
      <h1>
        {p.paid_kobo > 0 ? moneyIn(p.paid_kobo, p.currency) : naira(p.amount_kobo)} <span className={`badge sf-status ${s.tone}`}>{s.word}</span>
      </h1>
      <dl className="kv" data-testid="ops-payment">
        <dt>Business</dt>
        <dd>
          <Link to={`/ops/tenants/${data.tenant_id}`}>{data.name}</Link>
          {data.closed && " (closed)"}
        </dd>
        <dt>For invoice</dt>
        <dd>
          <Link to={`/ops/invoices/${i.id}`}>{i.number}</Link>, {naira(i.total_kobo)}, {invoiceStatus({ status: i.status, begun: false, due_at: "9999-01-01" }).word.toLowerCase()} now
        </dd>
        <dt>How</dt>
        <dd>{paymentWords(p)}</dd>
        <dt>When</dt>
        <dd>{fmtTime(p.verified_at ?? p.created_at)}</dd>
        <dt>Reference</dt>
        <dd style={{ overflowWrap: "anywhere" }}>{p.reference}</dd>
        {p.failure && p.status !== "mismatch" && p.status !== "success" && (
          <>
            <dt>Why</dt>
            <dd>{p.failure}</dd>
          </>
        )}
      </dl>
      {told && (
        <div className="notice" role="status">
          {told}
        </div>
      )}
      {p.owed_kobo > 0 && (
        <p className="warning">
          {owedWords(p, i)} <strong>{moneyIn(p.owed_kobo, p.currency)} is to be sent back.</strong>
        </p>
      )}
      {refunds.length > 0 && (
        <>
          <h2>Sent back</h2>
          <ul className="ops-bills">
            {refunds.map((r) => (
              <Refund key={r.id} r={r} payment={p.id} onDone={reload} />
            ))}
          </ul>
        </>
      )}
      {data.asked && (
        <p>
          Sending it back waits in <Link to="/ops/requests">Requests</Link>.
        </p>
      )}
      {!data.asked && data.can_count && (
        <Ask
          needs="billing.manage"
          op="ops.refund.count"
          target={p.id}
          path={`/payments/${p.id}/count`}
          button="Count it as paid"
          hint={`It is more than the invoice asks for, so it can pay it: the plan starts or goes on, and only ${naira(p.paid_kobo - i.total_kobo)} is left to send back. Its owners are emailed.`}
          done="The invoice is paid."
          onDone={reload}
        />
      )}
      {!data.asked && p.owed_kobo > 0 && <SendBack key={p.owed_kobo} d={data} onDone={(t) => (setTold(t), reload())} />}
    </>
  );
}

function Refund({ r, payment, onDone }: { r: OpsRefund; payment: string; onDone: () => void }) {
  const w = refundWords(r);
  const target = (went: boolean) => `${r.id}/${went ? "went" : "not"}`;
  const say = { needs: "refund", op: "ops.refund.ended", path: `/payments/${payment}/refunds/${r.id}`, onDone } as const;
  return (
    <li data-testid="ops-refund">
      <span>
        {moneyIn(r.amount_kobo, r.currency)} <span className={`badge sf-status ${w.tone}`}>{w.word}</span>
      </span>
      <span className="hint">
        {when(r.ended_at ?? r.at)} · asked by {r.asked_by}, approved by {r.approved_by.replace(/^operator:/, "")}. {r.reason}
      </span>
      {w.more && <span>{w.more}</span>}
      {maySayEnd(r) && (
        <div>
          <Ask {...say} target={target(true)} body={{ went: true }} button="It went" hint="Say so once the payment company’s dashboard shows that this refund went." done="Written down." />
          <Ask {...say} target={target(false)} body={{ went: false }} button="It did not go" hint="The money can be sent again after this. Be sure: if the first one went too, the business gets it twice." done="Written down. It can be sent again." />
        </div>
      )}
    </li>
  );
}

function SendBack({ d, onDone }: { d: OpsPaymentView; onDone: (told: string) => void }) {
  const can = useCan();
  const alone = useAlone();
  const { payment: p } = d;
  const [open, setOpen] = useState(false);
  const [amount, setAmount] = useState((p.owed_kobo / 100).toFixed(2));
  const [hand, setHand] = useState(d.by_hand_only !== "");
  const [reason, setReason] = useState("");
  const act = useAction();
  if (!can("refund.ask")) return null;
  if (!open)
    return (
      <p>
        <button type="button" className="primary" onClick={() => setOpen(true)}>
          Send it back
        </button>
      </p>
    );
  const kobo = koboOf(amount);
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      const out = await ask("billing.refund", p.id, reason.trim(), { amount_kobo: kobo, by_hand: hand });
      const told = askedWords(out, hand ? "Written down." : "It is on its way.", "Asked. Someone in Finance, or an Owner, approves it in Requests.");
      toast(told);
      onDone(told);
    }, false);
  };
  return (
    <form className="card" onSubmit={submit} aria-label="Send it back">
      <Field label="How">
        <select value={hand ? "hand" : "company"} onChange={(e) => setHand(e.target.value === "hand")}>
          {d.by_hand_only === "" && <option value="company">Taskiem asks {p.provider.charAt(0).toUpperCase() + p.provider.slice(1)} to send it to where it came from</option>}
          <option value="hand">Someone sent it already, by a transfer or on the payment company’s dashboard</option>
        </select>
      </Field>
      {d.by_hand_only && <p className="hint">Taskiem cannot send it by itself: {d.by_hand_only}. Send it first, then write it down here.</p>}
      <Field label={p.currency === "NGN" ? "Amount in naira" : `Amount in ${p.currency}`} hint={`At most ${moneyIn(p.owed_kobo, p.currency)}.`}>
        <input inputMode="decimal" value={amount} onChange={(e) => setAmount(e.target.value)} maxLength={20} />
      </Field>
      <Field label="Why (the business can read it in its audit log)" hint={hand ? "And how it was sent, with the bank’s reference. No account number." : undefined}>
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} autoFocus />
      </Field>
      <p className="hint">
        {hand ? "Its owners are emailed that it was sent." : "Money sent cannot be called back. Its owners are emailed."} {alone ? "You are alone, so it waits a day, and you can take it back until then." : "It takes two people: someone else approves it."}
      </p>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !reason.trim() || kobo <= 0 || kobo > p.owed_kobo}>
          {alone ? "Send with passkey" : "Ask with passkey"}
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}
