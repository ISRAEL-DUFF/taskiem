// Finding an order by its number, and the refunds businesses owe
// (docs/operator-console.md#find-an-order). Read only: staff never change an
// order, and see nothing of its customer or what is in it.

import { useState, type FormEvent, type ReactNode } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { ApiError } from "../api";
import { naira } from "../lib/invoices";
import { KIND_LABEL, orderStatus } from "../lib/orders";
import { ErrorBox, useLoad } from "../ui";
import { many } from "./business";
import { useCan } from "./can";
import { opsGet, type OpsOrder, type OpsRefundsOwed } from "./client";
import { BY, deliveryWords, HOW, MESSAGE, paid, payWords, whatHolds } from "./orders";
import { Remind } from "./Remind";
import { faultWords, runWords, when } from "./work";

type Found = { tenant: { id: string; name: string; status: string }; order: OpsOrder; refund_asked_at: string | null };

/** The search, on its own page and above an order. */
function Search({ value = "" }: { value?: string }) {
  const nav = useNavigate();
  const [ref, setRef] = useState(value);
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (ref.trim()) nav(`/ops/orders/${encodeURIComponent(ref.trim().toUpperCase())}`);
  };
  return (
    <form className="toolbar" role="search" onSubmit={submit}>
      <input aria-label="Order number" type="search" autoComplete="off" autoCapitalize="characters" placeholder="AK-7QX4KD" value={ref} maxLength={60} onChange={(e) => setRef(e.target.value)} />
      <button type="submit" disabled={!ref.trim()}>
        Find
      </button>
    </form>
  );
}

export function FindOrder() {
  return (
    <>
      <h1>Find an order</h1>
      <p className="hint">All of its number, as the customer or the business has it. Bookings, hires, tickets and trade orders have one too. Every look is recorded with your name.</p>
      <Search />
    </>
  );
}

export function Order() {
  const { reference = "" } = useParams();
  return <OneOrder key={reference} reference={reference} />;
}

function OneOrder({ reference }: { reference: string }) {
  const { data, error, reload } = useLoad(() => opsGet<Found>(`/orders/${encodeURIComponent(reference)}`), [reference]);
  if (!data)
    return (
      <>
        <h1>Find an order</h1>
        <Search value={reference} />
        {error instanceof ApiError && error.status === 404 ? (
          <div className="empty">No order has the number {reference}. Type all of it, as it is written.</div>
        ) : error ? (
          <ErrorBox error={error} />
        ) : (
          <div className="empty">Loading…</div>
        )}
      </>
    );
  const { order: x, tenant } = data;
  const status = orderStatus(x.status);
  const holds = whatHolds(x);
  const owes = x.refund_kobo > 0 || x.refunds.some((r) => r.kind === "item" && r.status !== "refunded");
  return (
    <>
      <p className="crumbs">
        <Link to="/ops/orders">Find an order</Link>
      </p>
      <h1>{x.reference}</h1>
      <p>
        <span className={`badge sf-status ${status.tone}`} data-testid="ops-order-status">
          {status.label}
        </span>{" "}
        {KIND_LABEL[x.kind as keyof typeof KIND_LABEL] ?? x.kind}
        {x.in_app && x.kind !== "app" ? ", from the app" : ""} · with <BusinessLink tenant={tenant} /> · made {when(x.created_at)}
      </p>
      {tenant.status !== "active" && <p className="hint">The business is {tenant.status}.</p>}
      <section className="card" aria-labelledby="ops-order-holds">
        <h2 id="ops-order-holds">Where it is</h2>
        {holds.length > 0 ? (
          <ul data-testid="ops-order-holds">
            {holds.map((h) => (
              <li key={h}>{h}</li>
            ))}
          </ul>
        ) : (
          <p data-testid="ops-order-holds">{x.status === "completed" ? `Finished${x.completed_at ? ` ${when(x.completed_at)}` : ""}.` : "Nothing here says it is held up: it waits for the business."}</p>
        )}
        <p className="hint">Who ordered and what they ordered are not shown. {x.forgotten ? "Its customer’s details have been removed." : ""}</p>
      </section>
      {owes && <RemindRefunds tenant={tenant.id} askedAt={data.refund_asked_at} onDone={reload} />}
      <div className="ops-cards">
        <Section title="Money">
          <Money x={x} />
        </Section>
        <Section title="Delivery">
          <Delivery x={x} />
        </Section>
        <Section title="What happened">
          <ul>
            {x.steps.map((s, i) => (
              <li key={i}>
                {orderStatus(s.status).label} <span className="hint">{[when(s.at), BY[s.by]].filter(Boolean).join(", ")}</span>
              </li>
            ))}
          </ul>
        </Section>
        <Section title="Workflow and messages">
          {x.run ? (
            <p>
              {runWords(x.run)} <Link to={`/ops/runs/${x.run.id}`}>Open the run</Link>
            </p>
          ) : <p className="hint">{x.run_gone ? "It ran a workflow, too long ago to be kept." : "No workflow runs for it."}</p>}
          {x.messages.length > 0 ? (
            <ul aria-label="Messages to the customer since it was made">
              {x.messages.map((m, i) => (
                <li key={i}>
                  {m.channel === "sms" ? "SMS" : "Email"}: {MESSAGE[m.status] ?? m.status} <span className="hint">{when(m.done_at ?? m.at)}</span>
                  {m.fault && <div className="hint">{faultWords({ ...m.fault, connector: m.fault.connector || (m.channel === "sms" ? "the SMS service" : "the email service") })}</div>}
                </li>
              ))}
            </ul>
          ) : (
            <p className="hint">No SMS or email went to the customer since it was made.</p>
          )}
        </Section>
      </div>
    </>
  );
}

export function BusinessLink({ tenant }: { tenant: { id: string; name: string } }) {
  return useCan()("business.view") ? <Link to={`/ops/tenants/${tenant.id}`}>{tenant.name}</Link> : <>{tenant.name}</>;
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="card" aria-label={title}>
      <h2>{title}</h2>
      {children}
    </section>
  );
}

function Money({ x }: { x: OpsOrder }) {
  const rows: [string, ReactNode][] = [
    ["Total", naira(x.total_kobo + x.extra_kobo)],
    ["Deposit", x.deposit_kobo !== null && naira(x.deposit_kobo)],
    ["To be paid", payWords(x.payment)],
    ["Paid", `${naira(paid(x))}${x.paid_at ? `, ${when(x.paid_at)}` : ""}`],
    ["Shares", x.shares.count > 0 && `${x.shares.paid} of ${x.shares.count} paid`],
    ["Given back", x.part_refunded_kobo > 0 && naira(x.part_refunded_kobo)],
    ["Owed to the customer", x.refund_kobo > 0 && naira(x.refund_kobo)],
  ];
  return (
    <>
      <dl className="kv">
        {rows
          .filter(([, v]) => v)
          .map(([k, v]) => (
            <div key={k}>
              <dt>{k}</dt>
              <dd>{v}</dd>
            </div>
          ))}
      </dl>
      {x.payments.length > 0 && (
        <ul aria-label="Payments">
          {x.payments.map((p, i) => (
            <li key={i}>
              {naira(p.kobo)}, {HOW[p.how] ?? p.how.replaceAll("_", " ")}
              {p.undone && ", taken off again"} <span className="hint">{when(p.at)}</span>
            </li>
          ))}
        </ul>
      )}
      {x.refunds.length > 0 && (
        <ul aria-label="Refunds">
          {x.refunds.map((r, i) => (
            <li key={i}>
              {naira(r.kobo)} back{r.kind === "item" ? " for an item" : ""}: {r.status.replaceAll("_", " ")} <span className="hint">{when(r.done_at ?? r.at)}</span>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}

function Delivery({ x }: { x: OpsOrder }) {
  const t = x.trade;
  const trade: [string, string | null | undefined][] = [
    ["Ready", t?.ready_at],
    ["Picked up", t?.picked_up_at],
    ["Delivered", t?.delivered_at],
    ["The buyer received it", t?.receipt_at],
  ];
  return (
    <>
      <p>{x.fulfilment === "delivery" ? "To be delivered." : x.fulfilment === "pickup" ? "To be picked up." : x.starts_at ? `For ${when(x.starts_at)}.` : "It has no delivery."}</p>
      {x.deliveries.length > 0 && (
        <ol aria-label="Riders, the latest first">
          {x.deliveries.map((d, i) => (
            <li key={i}>
              {deliveryWords(d)}
              {d.paid_how && d.paid_how !== "none" && <span className="hint"> Paid at the door: {d.paid_how.replaceAll("_", " ")}.</span>}
            </li>
          ))}
        </ol>
      )}
      {x.fulfilment === "delivery" && x.deliveries.length === 0 && !t && <p className="hint">No rider was offered it.</p>}
      <ul>
        {trade.map(
          ([k, at]) =>
            at && (
              <li key={k}>
                {k} <span className="hint">{when(at)}</span>
              </li>
            ),
        )}
      </ul>
    </>
  );
}

/** Asking a business to send refunds. Taskiem sends none for it. */
const RemindRefunds = ({ tenant, ...p }: { tenant: string; askedAt: string | null; onDone: () => void }) => (
  <Remind
    {...p}
    op="ops.refunds.remind"
    target={tenant}
    path={`/tenants/${tenant}/refunds/remind`}
    hint="Those who look after its orders are told how many refunds wait and how much, in Taskiem and on their chats. It is about all its refunds, once a day at most."
  />
);

type Owed = { businesses: OpsRefundsOwed[]; has_more: boolean };

/** The businesses that owe their customers money back. */
export function Refunds() {
  const [offset, setOffset] = useState(0);
  const { data, error, reload } = useLoad(() => opsGet<Owed>(`/refunds?offset=${offset}`), [offset]);
  return (
    <>
      <h1>Refunds owed</h1>
      <p className="hint">Businesses that owe a customer money back, those who have waited longest first. The business sends it: you can remind it.</p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data?.businesses.length === 0 && <div className="empty">{offset ? "No more." : "No business owes a refund."}</div>}
      {data?.businesses.map((b) => (
        <section className="card" key={b.tenant_id} aria-label={b.tenant_name} data-testid="ops-refunds-row">
          <h2>
            <BusinessLink tenant={{ id: b.tenant_id, name: b.tenant_name }} />
          </h2>
          <p>
            {many(b.owed, "refund")}, {naira(b.kobo)} in all. The oldest has waited since {when(b.oldest)}.{b.tenant_status !== "active" && ` The business is ${b.tenant_status}.`}
          </p>
          <p>
            {b.orders.map((o, i) => (
              <span key={o}>
                {i > 0 && ", "}
                <Link to={`/ops/orders/${encodeURIComponent(o)}`}>{o}</Link>
              </span>
            ))}
            {b.orders.length === 20 && " and maybe more"}
          </p>
          <RemindRefunds tenant={b.tenant_id} askedAt={b.asked_at} onDone={reload} />
        </section>
      ))}
      {(offset > 0 || data?.has_more) && (
        <div className="toolbar">
          <button disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - 50))}>
            Before
          </button>
          <button disabled={!data?.has_more} onClick={() => setOffset(offset + 50)}>
            Next
          </button>
        </div>
      )}
    </>
  );
}
