import { useState } from "react";
import { Link } from "react-router-dom";
import { ApiError, get, post } from "../api";
import { useAuth } from "../auth";
import { REASON_WORDS, STATE_WORDS, holderWords, reasonWords, telHref, toCallFirst, whereWords, type DeskBuyer, type DeskForm, type DeskOrder, type DeskPerson, type DeskState } from "../lib/desk";
import { naira } from "../lib/invoices";
import { EmptyState, ErrorBox, Field, Items, Modal, PageHeader, Row, Skeleton, fmtTime, useAction, useLoad } from "../ui";

// The order desk (docs/ecommerce.md): the orders given to me to confirm
// with the buyer, or everyone's for a manager. Confirmed is the order's
// acceptance; Cancelled declines it. A sales person's session is this
// screen and nothing else (DeskHome); the server refuses the rest.

interface DeskList {
  orders: DeskOrder[];
  manages: boolean;
  reasons: string[];
}

const FILTERS: [DeskState | "", string][] = [
  ["new", "To call"],
  ["confirmed", "Confirmed"],
  ["cancelled", "Cancelled"],
  ["", "All"],
];

function DeskScreen() {
  const [state, setState] = useState<DeskState | "">("new");
  const list = useLoad(() => get<DeskList>(`/v1/desk/orders${state ? `?state=${state}` : ""}`), [state], true);
  const [open, setOpen] = useState<string | null>(null);
  const data = list.data;
  const orders = data ? toCallFirst(data.orders) : undefined;
  return (
    <div data-testid="desk-screen">
      <nav className="tabs" aria-label="Orders on the desk">
        {FILTERS.map(([key, label]) => (
          <button key={key} type="button" className={state === key ? "active" : undefined} aria-pressed={state === key} onClick={() => setState(key)}>
            {label}
          </button>
        ))}
      </nav>
      <ErrorBox error={list.error} />
      {!orders && !list.error && <Skeleton rows={4} label="Loading…" />}
      {orders && orders.length === 0 && (
        <EmptyState icon="phone">
          {state === "new"
            ? data?.manages
              ? "No order is waiting for a call. New orders from the forms on your desk show here."
              : "No order is waiting for you. An order given to you shows here."
            : "No orders here yet."}
        </EmptyState>
      )}
      {orders && orders.length > 0 && (
        <Items label="Orders">
          {orders.map((o) => (
            <Row
              key={o.order_id}
              icon="phone"
              tone={STATE_WORDS[o.state].tone}
              title={o.summary || o.reference}
              testid={`desk-order-${o.reference}`}
              attrs={{ "data-state": o.state }}
              side={<span className={`badge sf-status ${STATE_WORDS[o.state].tone}`}>{STATE_WORDS[o.state].label}</span>}
              sub={
                <>
                  <span className="sub">
                    {naira(o.total_kobo)} · {o.reference} · {fmtTime(o.ordered_at)}
                  </span>
                  {whereWords(o) && <span className="sub">{whereWords(o)}</span>}
                  {data?.manages && <span className="sub">{holderWords(o)}</span>}
                  {o.state === "cancelled" && o.reason && <span className="sub">{reasonWords(o.reason)}</span>}
                </>
              }
            >
              <button type="button" className={o.state === "new" ? "primary small" : "small"} onClick={() => setOpen(o.reference)}>
                {o.state === "new" ? "Open and call" : "Open"}
              </button>
            </Row>
          ))}
        </Items>
      )}
      {open && data && (
        <DeskOrderModal
          reference={open}
          manages={data.manages}
          reasons={data.reasons}
          onClose={() => setOpen(null)}
          onChanged={() => {
            setOpen(null);
            list.reload();
          }}
        />
      )}
    </div>
  );
}

function DeskOrderModal({ reference, manages, reasons, onClose, onChanged }: { reference: string; manages: boolean; reasons: string[]; onClose: () => void; onChanged: () => void }) {
  const one = useLoad(() => get<{ order: DeskOrder; buyer: DeskBuyer }>(`/v1/desk/orders/${encodeURIComponent(reference)}`), [reference]);
  const people = useLoad(() => (manages ? get<{ people: DeskPerson[] }>("/v1/desk/people") : Promise.resolve({ people: [] as DeskPerson[] })), [manages]);
  const act = useAction();
  const [cancelling, setCancelling] = useState(false);
  const [reason, setReason] = useState("");
  const [to, setTo] = useState("");
  const o = one.data?.order;
  const b = one.data?.buyer;
  const answer = (a: "confirmed" | "cancelled") =>
    act.run(async () => {
      await post(`/v1/desk/orders/${encodeURIComponent(reference)}/answer`, a === "cancelled" ? { answer: a, reason } : { answer: a });
      onChanged();
    }, a === "confirmed" ? "Confirmed. The customer is told." : "Cancelled. The customer is told.");
  const give = () =>
    act.run(async () => {
      await post(`/v1/desk/orders/${encodeURIComponent(reference)}/give`, { to: to === "nobody" ? null : to });
      onChanged();
    }, "Given");
  return (
    <Modal title={o ? o.summary || o.reference : "Order"} onClose={onClose}>
      <ErrorBox error={one.error} />
      {!one.data && !one.error && <Skeleton rows={3} label="Loading…" />}
      {o && b && (
        <div className="desk-order" data-testid="desk-order-open">
          <p className="desk-total">
            {naira(o.total_kobo)} <span className="hint">· {o.reference}</span>
          </p>
          {whereWords(o) && <p className="hint">{whereWords(o)}</p>}
          <dl className="desk-buyer">
            <dt>Buyer</dt>
            <dd>{b.name}</dd>
            <dt>Phone</dt>
            <dd>
              <a href={telHref(b.phone)}>{b.phone}</a>
            </dd>
            {b.address && (
              <>
                <dt>Address</dt>
                <dd>
                  {b.address}
                  {b.landmark ? ` (${b.landmark})` : ""}
                </dd>
              </>
            )}
            {b.email && (
              <>
                <dt>Email</dt>
                <dd>{b.email}</dd>
              </>
            )}
          </dl>
          {o.state !== "new" && (
            <p role="status">
              {STATE_WORDS[o.state].label} {fmtTime(o.answered_at)}
              {o.reason ? `: ${reasonWords(o.reason)}` : ""}
            </p>
          )}
          {o.state === "new" && !cancelling && (
            <div className="row-actions">
              <button type="button" className="primary" disabled={act.busy} onClick={() => void answer("confirmed")}>
                Confirmed
              </button>
              <button type="button" disabled={act.busy} onClick={() => setCancelling(true)}>
                Cancelled
              </button>
            </div>
          )}
          {o.state === "new" && cancelling && (
            <>
              <Field label="Why was it cancelled?">
                <select value={reason} onChange={(e) => setReason(e.target.value)}>
                  <option value="">Choose a reason</option>
                  {reasons.map((r) => (
                    <option key={r} value={r}>
                      {REASON_WORDS[r] ?? r}
                    </option>
                  ))}
                </select>
              </Field>
              <div className="row-actions">
                <button type="button" onClick={() => setCancelling(false)}>
                  Back
                </button>
                <button type="button" className="danger" disabled={act.busy || !reason} onClick={() => void answer("cancelled")}>
                  Cancel the order
                </button>
              </div>
            </>
          )}
          {manages && o.state === "new" && !cancelling && (
            <div className="desk-give">
              <Field label="Give it to" hint={holderWords(o)}>
                <select value={to} onChange={(e) => setTo(e.target.value)}>
                  <option value="">Choose a person</option>
                  {(people.data?.people ?? [])
                    .filter((p) => p.id !== o.holder_id)
                    .map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.name} ({p.open} to call)
                      </option>
                    ))}
                  {o.holder_id && <option value="nobody">Nobody, take it back</option>}
                </select>
              </Field>
              <button type="button" disabled={act.busy || !to} onClick={() => void give()}>
                Give
              </button>
            </div>
          )}
          <ErrorBox error={act.error} />
        </div>
      )}
    </Modal>
  );
}

/** The order forms and which are on the desk: for those who run the shop. */
function DeskForms() {
  const forms = useLoad(() => get<{ forms: DeskForm[] }>("/v1/desk/forms"), []);
  const people = useLoad(() => get<{ people: DeskPerson[] }>("/v1/desk/people"), []);
  const act = useAction();
  const [asking, setAsking] = useState<{ form: DeskForm; workflow: string } | null>(null);
  const use = (f: DeskForm, replace: boolean) =>
    act.run(async () => {
      try {
        await post("/v1/desk/forms", { action_id: f.action_id, replace });
      } catch (e) {
        // The form starts a workflow of the business's own: ask first.
        if (e instanceof ApiError && e.status === 409 && e.body.code === "replaces_workflow" && !replace) {
          setAsking({ form: f, workflow: String(e.body.workflow ?? "") });
          return;
        }
        throw e;
      }
      setAsking(null);
      forms.reload();
    }, false);
  const list = forms.data?.forms;
  const nobody = people.data && people.data.people.length === 0;
  return (
    <section aria-labelledby="desk-forms-h" className="desk-forms">
      <h2 id="desk-forms-h">Order forms</h2>
      <p className="hint">A form on the desk gives each order to one sales person. Their Confirmed accepts the order, as your own Accept does.</p>
      {nobody && (
        <p className="warning" role="note">
          Nobody works the desk yet. <Link to="/settings">Add a member with the Sales person role</Link>, or orders wait here for you.
        </p>
      )}
      <ErrorBox error={forms.error} />
      {list && list.length === 0 && <p className="hint">You have no order form yet. Turn on orders for your shop or a page first.</p>}
      {list && list.length > 0 && (
        <Items label="Order forms">
          {list.map((f) => (
            <Row
              key={f.action_id ?? "home"}
              icon="forms"
              title={f.front || "Your shop"}
              tone={f.on_desk ? "ok" : undefined}
              testid={`desk-form-${f.action_id ?? "home"}`}
              attrs={{ "data-on": String(f.on_desk) }}
              side={<span className={f.on_desk ? "badge sf-status ok" : "badge sf-status muted"}>{f.on_desk ? "On the desk" : "Not on the desk"}</span>}
              sub={<span className="sub">{f.label}</span>}
            >
              {!f.on_desk && (
                <button type="button" className="small" disabled={act.busy} onClick={() => void use(f, false)}>
                  Use the order desk
                </button>
              )}
            </Row>
          ))}
        </Items>
      )}
      <ErrorBox error={act.error} />
      {asking && (
        <Modal title="Replace this form's workflow?" onClose={() => setAsking(null)}>
          <p>
            This form starts a workflow you made yourself{asking.workflow ? ` (${asking.workflow})` : ""}. Putting the form on the desk takes that workflow out of use. It is not deleted.
          </p>
          <div className="row-actions">
            <button type="button" onClick={() => setAsking(null)}>
              Keep it
            </button>
            <button type="button" className="primary" disabled={act.busy} onClick={() => void use(asking.form, true)}>
              Use the order desk
            </button>
          </div>
        </Modal>
      )}
    </section>
  );
}

/** E-commerce > Desk. */
export function DeskPage() {
  const { can } = useAuth();
  return (
    <>
      <PageHeader title="Desk" description="Orders to confirm with the buyer before anything is sent. Call, then say Confirmed or Cancelled." />
      <DeskScreen />
      {can("storefront.manage") && can("desk.manage") && <DeskForms />}
    </>
  );
}

/** Agents and Profit: named in the menu, built in the plan's later phases. */
export function DeskSoon({ title, children }: { title: string; children: string }) {
  return (
    <>
      <PageHeader title={title} />
      <EmptyState icon={title === "Profit" ? "reports" : "package"}>{children}</EmptyState>
    </>
  );
}

/** A sales person's home: the desk and nothing else; any address shows it. */
export function DeskHome() {
  const { me, logout } = useAuth();
  return (
    <main className="desk-main" id="main">
      <div className="desk-alone">
        <header className="gate-head">
          <h1>
            {me?.tenant_name || "The business"} <span className="gate-dot">·</span> Desk
          </h1>
          <button type="button" className="secondary gate-signout" onClick={() => void logout()}>
            Sign out
          </button>
        </header>
        <DeskScreen />
      </div>
    </main>
  );
}
