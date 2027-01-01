import { useEffect, useRef, useState, type RefObject } from "react";
import { Link, useLocation, useSearchParams } from "react-router-dom";
import { ApiError, get, post, put } from "../api";
import { useAuth } from "../auth";
import { DESK_VIEWS, LAST_CALL, MAX_TRIES, REASON_WORDS, STATE_WORDS, asideWords, awayWords, confirmedWords, deliveryWords, deskBadge, deskViews, holdWords, holderWords, laterDays, openWords, outsideWords, payWords, reasonWords, telHref, toCallFirst, whereWords, type DeskBlocked, type DeskBuyer, type DeskForm, type DeskOrder, type DeskPerson, type DeskView, type SourceNames } from "../lib/desk";
import { del } from "../api";
import { confirmLine, firstCallLine, mineWords, type MyFigures, type ProfitView } from "../lib/profit";
import { moreWords } from "../lib/deskMore";
import { DeskCodes, DeskInbound, FormMoreSheet, useSourceNames } from "./DeskMore";
import { Telegram, WhatsApp } from "./Account";
import { naira } from "../lib/invoices";
import { RowTable, Split, useSplit } from "../frame";
import { Icon } from "../icons";
import { toast } from "../toast";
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

function DeskScreen({ onBlocked }: { onBlocked?: () => void }) {
  const { can } = useAuth();
  const names = useSourceNames(can("desk.manage"));
  const [view, setView] = useState<DeskView>("call");
  const list = useLoad(() => get<DeskList>(`/v1/desk/orders${DESK_VIEWS.find((v) => v[0] === view)?.[2] ?? ""}`), [view], true);
  // The open order is in the address: on a wide window it stands beside the
  // list, narrower over it.
  const split = useSplit();
  const [params, setParams] = useSearchParams();
  const { pathname } = useLocation();
  const open = params.get("order");
  const setOpen = (reference: string | null) =>
    setParams(
      (p) => {
        if (reference) p.set("order", reference);
        else p.delete("order");
        return p;
      },
      { replace: true },
    );
  const tabs = useRef<HTMLElement>(null);
  const data = list.data;
  const orders = data ? toCallFirst(data.orders) : undefined;
  const openNow = useRef(open);
  openNow.current = open;
  // What was half chosen for the open order, kept when the window goes from
  // wide to narrow, or back.
  const half = useRef<HalfAnswer | null>(null);
  useEffect(() => {
    if (!open) half.current = null;
  }, [open]);
  const answered = (reference: string) => {
    list.reload();
    // Another was opened while the answer was on its way: it stays.
    if (openNow.current !== reference) return;
    setOpen(null);
    // The order left the list, and the panel with it: on from the list's top.
    if (split) tabs.current?.querySelector<HTMLElement>('[aria-pressed="true"]')?.focus({ preventScroll: true });
  };
  // How the open one stands in the list: read again when that changes, as
  // when someone else answers it.
  const row = data?.orders.find((o) => o.reference === open);
  const stands = row ? [row.state, row.delivery, row.hold, row.released, row.holder_id, row.attempts].join() : "";
  const opened = open && data && <DeskOrderOpen key={open} reference={open} stands={stands} half={half} beside={split} manages={data.manages} reasons={data.reasons} names={names} onClose={() => setOpen(null)} onChanged={() => answered(open)} onBlocked={onBlocked} />;
  const about = (o: DeskOrder) =>
    [o.state === "new" ? asideWords(o) : "", deliveryWords(o), holdWords(o)].filter(Boolean).map((line) => (
      <span key={line} className="sub block">
        {line}
      </span>
    ));
  const nothing = orders?.length === 0 && (
    <EmptyState icon="phone">
      {view === "call"
        ? data?.manages
          ? "No order is waiting for a call. New orders from the forms on your desk show here."
          : "No order is waiting for you. An order given to you shows here."
        : view === "back"
          ? "No order is put aside. One you could not reach, or whose buyer wants it later, waits here until it is time to call again."
          : view === "failed"
            ? "No delivery is waiting on you. An order a rider could not deliver comes back here, to try again or close."
            : view === "held"
              ? "No order is held. An order from a number on your blocked list waits here until you let it through."
              : "No orders here yet."}
    </EmptyState>
  );
  return (
    <div data-testid="desk-screen">
      <nav className="tabs desk-tabs" aria-label="Orders on the desk" ref={tabs}>
        {deskViews(!!data?.manages).map(([key, label]) => (
          <button
            key={key}
            type="button"
            className={view === key ? "active" : undefined}
            aria-pressed={view === key}
            onClick={() => {
              setView(key);
              if (open) setOpen(null);
            }}
          >
            {label}
          </button>
        ))}
      </nav>
      <ErrorBox error={list.error} />
      {!orders && !list.error && <Skeleton rows={4} label="Loading…" />}
      {!(split && opened) && nothing}
      {split && orders && (orders.length > 0 || opened) && (
        <Split
          at={open ?? ""}
          closed={pathname}
          label="The open order"
          open={opened}
          list={
            nothing || (
              <RowTable
                caption="Orders"
                first="Order"
                cols={[{ label: "Where", under: 860 }, { label: "Came", under: 700 }, ...(data?.manages ? [{ label: "With", under: 700 as const }] : []), { label: "Total", num: true }, { label: "How it stands" }]}
                rows={orders.map((o) => {
                  const badge = deskBadge(o, fmtTime);
                  return {
                    id: o.order_id,
                    to: `${pathname}?order=${encodeURIComponent(o.reference)}`,
                    title: o.summary || o.reference,
                    sub: (
                      <>
                        {o.reference}
                        <span className="then-700">
                          {fmtTime(o.ordered_at)}
                          {data?.manages ? ` · ${holderWords(o)}` : ""}
                        </span>
                        {whereWords(o, names) && <span className="then-860">{whereWords(o, names)}</span>}
                        {about(o)}
                        {o.state === "cancelled" && o.reason && <span className="block">{reasonWords(o.reason)}</span>}
                      </>
                    ),
                    lead: (
                      <span className={`list-icon ${badge.tone}`} aria-hidden="true">
                        <Icon name="phone" />
                      </span>
                    ),
                    cells: [
                      whereWords(o, names),
                      fmtTime(o.ordered_at),
                      ...(data?.manages ? [o.holder_id ? o.holder_name || "Someone who has left" : "Nobody yet"] : []),
                      naira(o.total_kobo),
                      <span key="s" className={`badge sf-status ${badge.tone}`}>
                        {badge.label}
                      </span>,
                    ],
                    current: o.reference === open,
                    testid: `desk-order-${o.reference}`,
                    attrs: { "data-state": o.state },
                  };
                })}
              />
            )
          }
        />
      )}
      {!split && orders && orders.length > 0 && (
        <Items label="Orders">
          {orders.map((o) => {
            const badge = deskBadge(o, fmtTime);
            return (
              <Row
                key={o.order_id}
                icon="phone"
                tone={badge.tone}
                title={o.summary || o.reference}
                testid={`desk-order-${o.reference}`}
                attrs={{ "data-state": o.state }}
                side={<span className={`badge sf-status ${badge.tone}`}>{badge.label}</span>}
                sub={
                  <>
                    <span className="sub">
                      {[naira(o.total_kobo), payWords(o), o.reference, fmtTime(o.ordered_at)].filter(Boolean).join(" · ")}
                    </span>
                    {whereWords(o, names) && <span className="sub">{whereWords(o, names)}</span>}
                    {about(o)}
                    {data?.manages && <span className="sub">{holderWords(o)}</span>}
                    {o.state === "cancelled" && o.reason && <span className="sub">{reasonWords(o.reason)}</span>}
                  </>
                }
              >
                <button
                  type="button"
                  className={o.state === "new" || o.delivery === "failed" ? "primary small" : "small"}
                  onClick={() => setOpen(o.reference)}
                >
                  {openWords(o)}
                </button>
              </Row>
            );
          })}
        </Items>
      )}
      {!split && opened}
    </div>
  );
}

/** What was chosen for an order and not yet sent. */
interface HalfAnswer {
  reference: string;
  asking: "" | "cancel" | "later" | "retry";
  reason: string;
  day: string;
  to: string;
}

/** One order to call about: beside the list, or in a sheet over it. */
function DeskOrderOpen({ reference, stands, half, beside, manages, reasons, names, onClose, onChanged, onBlocked }: { reference: string; stands: string; half: RefObject<HalfAnswer | null>; beside: boolean; manages: boolean; reasons: string[]; names: SourceNames; onClose: () => void; onChanged: () => void; onBlocked?: () => void }) {
  const one = useLoad(() => get<{ order: DeskOrder; buyer: DeskBuyer }>(`/v1/desk/orders/${encodeURIComponent(reference)}`), [reference]);
  const people = useLoad(() => (manages ? get<{ people: DeskPerson[] }>("/v1/desk/people") : Promise.resolve({ people: [] as DeskPerson[] })), [manages]);
  const act = useAction();
  const { reload } = one;
  const stood = useRef(stands);
  useEffect(() => {
    if (stood.current === stands) return;
    stood.current = stands;
    reload();
  }, [stands, reload]);
  const kept = half.current?.reference === reference ? half.current : null;
  const [asking, setAsking] = useState<HalfAnswer["asking"]>(kept?.asking ?? "");
  const cancelling = asking === "cancel";
  const setCancelling = (on: boolean) => setAsking(on ? "cancel" : "");
  const [reason, setReason] = useState(kept?.reason ?? "");
  const days = laterDays(new Date());
  const [day, setDay] = useState(kept?.day ?? days.min);
  const [to, setTo] = useState(kept?.to ?? "");
  useEffect(() => {
    half.current = { reference, asking, reason, day, to };
  }, [half, reference, asking, reason, day, to]);
  // No longer theirs to see: its old facts and buttons go.
  const o = one.error ? undefined : one.data?.order;
  const b = one.data?.buyer;
  const answer = (a: "confirmed" | "cancelled") =>
    act.run(async () => {
      const out = await post<{ buyer_not_told?: boolean }>(`/v1/desk/orders/${encodeURIComponent(reference)}/answer`, a === "cancelled" ? { answer: a, reason } : { answer: a });
      toast(a === "confirmed" ? confirmedWords(out) : "Cancelled. The customer is told.");
      onChanged();
    }, false);
  const aside = (a: "not_reached" | "not_now") =>
    act.run(async () => {
      const out = await post<{ lapsed: boolean }>(`/v1/desk/orders/${encodeURIComponent(reference)}/answer`, a === "not_now" ? { answer: a, day } : { answer: a });
      toast(out.lapsed ? "Not reached once too often: the order has lapsed, and the customer is told." : a === "not_now" ? "Kept. It comes back to you that morning." : "Kept. It comes back to you to call again.");
      onChanged();
    }, false);
  const delivery = (action: "try_again" | "close", onDay?: string) =>
    act.run(async () => {
      await post(`/v1/desk/orders/${encodeURIComponent(reference)}/delivery`, onDay ? { action, day: onDay } : { action });
      onChanged();
    }, action === "close" ? "Closed. The order is cancelled." : onDay ? "Kept. It goes out again that morning, and the customer is told the day." : "Offered to a rider again.");
  const manage = (what: "release" | "block") =>
    act.run(async () => {
      const out = await post<{ already?: boolean }>(`/v1/desk/orders/${encodeURIComponent(reference)}/${what}`, {});
      if (what === "block") {
        toast(out?.already ? "This number was on your blocked list already." : "This number is on your blocked list now.");
        onBlocked?.();
      } else toast(o?.hold === "again" ? "Kept as two orders. Confirming one no longer closes the other." : "Let through. It is given to a sales person shortly.");
      onChanged();
    }, false);
  const give = () =>
    act.run(async () => {
      await post(`/v1/desk/orders/${encodeURIComponent(reference)}/give`, { to: to === "nobody" ? null : to });
      onChanged();
    }, "Given");
  const title = o ? o.summary || o.reference : "Order";
  const body = (
    <>
      <ErrorBox error={one.error} />
      {!one.data && !one.error && <Skeleton rows={3} label="Loading…" />}
      {o && b && (
        <div className="desk-order" data-testid="desk-order-open">
          <p className="desk-total">
            {naira(o.total_kobo)} <span className="hint">· {o.reference}</span>
          </p>
          {[whereWords(o, names), payWords(o)].some(Boolean) && <p className="hint">{[whereWords(o, names), payWords(o)].filter(Boolean).join(" · ")}</p>}
          {outsideWords(o) && <p className="hint">{outsideWords(o)}</p>}
          {!!o.discount_kobo && (
            <p className="hint">
              {naira(o.discount_kobo)} taken off{o.discount_code ? ` with the code ${o.discount_code}` : ""}
            </p>
          )}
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
            {b.message && (
              <>
                <dt>They wrote</dt>
                <dd className="desk-message">{b.message}</dd>
              </>
            )}
          </dl>
          {holdWords(o) && (
            <p className="warning" role="note">
              {holdWords(o)}
            </p>
          )}
          {manages && o.state === "new" && o.hold === "blocked" && !o.released && (
            <div className="row-actions">
              <button type="button" className="primary" disabled={act.busy} onClick={() => void manage("release")}>
                Let it through
              </button>
            </div>
          )}
          {manages && o.state === "new" && o.hold === "again" && !o.released && (
            <div className="row-actions">
              <button type="button" disabled={act.busy} onClick={() => void manage("release")}>
                They are two orders
              </button>
            </div>
          )}
          {(o.delivery === "failed" || o.delivery === "retry") && (
            <div className="desk-delivery">
              <p role="status">
                <strong>Could not deliver.</strong> {deliveryWords(o)}
                {o.retry_at ? ` ${fmtTime(o.retry_at)}.` : ""}
              </p>
              {o.delivery_tries >= MAX_TRIES && !manages && <p className="hint">It has failed {o.delivery_tries} times. A manager decides whether it goes out again; with no word for a day it is closed.</p>}
              {asking === "retry" ? (
                <>
                  <Field label="Which day should it go out?">
                    <input type="date" value={day} min={days.min} max={days.max} onChange={(e) => setDay(e.target.value)} />
                  </Field>
                  <div className="row-actions">
                    <button type="button" onClick={() => setAsking("")}>
                      Back
                    </button>
                    <button type="button" className="primary" disabled={act.busy || !day} onClick={() => void delivery("try_again", day)}>
                      Send it out that day
                    </button>
                  </div>
                </>
              ) : (
                <div className="row-actions desk-answers">
                  {(o.delivery_tries < MAX_TRIES || manages) && (
                    <>
                      <button type="button" className="primary" disabled={act.busy} onClick={() => void delivery("try_again")}>
                        Try again
                      </button>
                      <button type="button" disabled={act.busy} onClick={() => setAsking("retry")}>
                        Try on a day
                      </button>
                    </>
                  )}
                  <button type="button" className="danger" disabled={act.busy} onClick={() => window.confirm(`Close ${o.reference}? The order is cancelled and the customer is told.`) && void delivery("close")}>
                    Close it
                  </button>
                </div>
              )}
            </div>
          )}
          {o.state !== "new" && (
            <p role="status">
              {STATE_WORDS[o.state].label} {fmtTime(o.answered_at)}
              {o.reason ? `: ${reasonWords(o.reason)}` : ""}
            </p>
          )}
          {o.state === "new" && asideWords(o) && (
            <p className="hint" role="status">
              {asideWords(o)}
              {o.call_at ? `. Comes back ${fmtTime(o.call_at)}.` : "."}
            </p>
          )}
          {o.state === "new" && !asking && !(o.hold === "blocked" && !o.released) && (
            <div className="row-actions desk-answers">
              <button type="button" className="primary" disabled={act.busy} onClick={() => void answer("confirmed")}>
                Confirmed
              </button>
              <button type="button" disabled={act.busy} onClick={() => (o.attempts < LAST_CALL || window.confirm(`This is call ${o.attempts + 1}, the last one. ${o.reference} is cancelled and the customer is told you cannot take it. Go on?`)) && void aside("not_reached")}>
                Not reached
              </button>
              <button type="button" disabled={act.busy} onClick={() => setAsking("later")}>
                Not now
              </button>
              <button type="button" disabled={act.busy} onClick={() => setCancelling(true)}>
                Cancelled
              </button>
            </div>
          )}
          {o.state === "new" && asking === "later" && (
            <>
              <Field label="Which day does the buyer want it?" hint="It comes back to you that morning.">
                <input type="date" value={day} min={days.min} max={days.max} onChange={(e) => setDay(e.target.value)} />
              </Field>
              <div className="row-actions">
                <button type="button" onClick={() => setAsking("")}>
                  Back
                </button>
                <button type="button" className="primary" disabled={act.busy || !day} onClick={() => void aside("not_now")}>
                  Keep it for that day
                </button>
              </div>
            </>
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
          {manages && o.state === "new" && !asking && (
            <div className="desk-give">
              <Field label="Give it to" hint={holderWords(o)}>
                <select value={to} onChange={(e) => setTo(e.target.value)}>
                  <option value="">Choose a person</option>
                  {(people.data?.people ?? [])
                    .filter((p) => p.id !== o.holder_id)
                    .map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.name} ({p.open} to call{p.away ? ", clocked out" : ""})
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
          {manages && o.hold !== "blocked" && (
            <p className="desk-block">
              <button type="button" className="small" disabled={act.busy} onClick={() => void manage("block")}>
                Block this number
              </button>
            </p>
          )}
          <ErrorBox error={act.error} />
        </div>
      )}
    </>
  );
  return beside ? (
    <div className="open-one">
      <h2>{title}</h2>
      {body}
    </div>
  ) : (
    <Modal title={title} onClose={onClose}>
      {body}
    </Modal>
  );
}

/** The order forms and which are on the desk: for those who run the shop. */
function DeskForms() {
  const forms = useLoad(() => get<{ forms: DeskForm[] }>("/v1/desk/forms"), []);
  const people = useLoad(() => get<{ people: DeskPerson[] }>("/v1/desk/people"), []);
  const act = useAction();
  const [asking, setAsking] = useState<{ form: DeskForm; workflow: string } | null>(null);
  const [more, setMore] = useState<DeskForm | null>(null);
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
          Nobody works the desk yet. <Link to="/members">Add a member with the Sales person role</Link>, or orders wait here for you.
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
              sub={
                <>
                  <span className="sub">{f.label}</span>
                  {moreWords(f) && <span className="sub">{moreWords(f)}</span>}
                </>
              }
            >
              <button type="button" className="small" aria-label={`More on this form: ${f.front || "Your shop"}`} onClick={() => setMore(f)}>
                More on this form
              </button>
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
      {more && (
        <FormMoreSheet
          form={more}
          onClose={() => setMore(null)}
          onDone={() => {
            setMore(null);
            forms.reload();
          }}
        />
      )}
      {list && list.length > 0 && <DeskInbound forms={list} />}
    </section>
  );
}

/** The business's blocked list: entries without numbers, and a number added. */
function DeskBlockedList({ asOf }: { asOf: number }) {
  const list = useLoad(() => get<{ blocked: DeskBlocked[] }>("/v1/desk/blocked"), [asOf]);
  const act = useAction();
  const [phone, setPhone] = useState("");
  const [note, setNote] = useState("");
  const rows = list.data?.blocked;
  return (
    <section aria-labelledby="desk-blocked-h" className="desk-forms">
      <h2 id="desk-blocked-h">Blocked numbers</h2>
      <p className="hint">An order from a blocked number is still taken, and held for you; the form tells the buyer nothing. One you do not let through in three days lapses like any unanswered order. The list keeps no number, only where each was blocked from.</p>
      <ErrorBox error={list.error} />
      {rows && rows.length > 0 && (
        <Items label="Blocked numbers">
          {rows.map((b) => (
            <Row key={b.id} icon="lock" title={b.reference ? `Blocked from order ${b.reference}` : "Blocked by its number"} testid="desk-blocked" sub={<span className="sub">{[b.note, fmtTime(b.at)].filter(Boolean).join(" · ")}</span>}>
              <button type="button" className="small" disabled={act.busy} onClick={() => void act.run(async () => (await del(`/v1/desk/blocked/${b.id}`), list.reload()), "Taken off the list")}>
                Take off the list
              </button>
            </Row>
          ))}
        </Items>
      )}
      <form
        className="desk-block-form"
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            const out = await post<{ already?: boolean }>("/v1/desk/blocked", { phone, note: note.trim() });
            toast(out?.already ? "This number was on the list already." : "Blocked");
            setPhone("");
            setNote("");
            list.reload();
          }, false);
        }}
      >
        <Field label="Block a number">
          <input type="tel" value={phone} onChange={(e) => setPhone(e.target.value)} placeholder="0803 123 4567" autoComplete="off" />
        </Field>
        <Field label="A note to know it by (optional)">
          <input type="text" value={note} onChange={(e) => setNote(e.target.value)} maxLength={200} placeholder="Refused three times" autoComplete="off" />
        </Field>
        <button type="submit" disabled={act.busy || !phone.trim()}>
          Block
        </button>
      </form>
      <ErrorBox error={act.error} />
    </section>
  );
}

/** E-commerce > Desk. */
export function DeskPage() {
  const { can } = useAuth();
  // Counts the numbers blocked from an order, so the list below reads again.
  const [blocked, setBlocked] = useState(0);
  return (
    <>
      <PageHeader title="Desk" description="Orders to confirm with the buyer before anything is sent. Call, then say Confirmed or Cancelled." />
      {!can("desk.manage") && <DeskMine />}
      {can("desk.manage") && <DeskRate />}
      {can("desk.manage") && <DeskAway />}
      <DeskScreen onBlocked={() => setBlocked((n) => n + 1)} />
      {can("desk.manage") && (
        <div className="desk-setup">
          {can("storefront.manage") && <DeskForms />}
          <DeskCodes />
          <DeskBlockedList asOf={blocked} />
        </div>
      )}
    </>
  );
}

/** A sales person's own last thirty days: what they held, confirmed and saw delivered, and earned. */
function DeskMine() {
  const mine = useLoad(() => get<{ mine: MyFigures }>("/v1/desk/profit/mine?days=30").catch(() => null), []);
  if (!mine.data) return null;
  return (
    <p className="sub desk-mine" data-testid="desk-mine">
      Your last 30 days: {mineWords(mine.data.mine)}
    </p>
  );
}

/** A manager's line: how many of the last week's orders, once answered, were confirmed, and how soon they were first called. */
function DeskRate() {
  const view = useLoad(() => get<ProfitView>("/v1/desk/profit?days=7").catch(() => null), []);
  const line = view.data ? confirmLine(view.data.profit.total, 7) : "";
  const call = view.data ? firstCallLine(view.data.profit.total) : "";
  if (!line && !call) return null;
  return (
    <p className="sub desk-mine" data-testid="desk-rate">
      {line}
      {line && call && <br />}
      {call && <span data-testid="desk-first-call">{line ? call : `Last 7 days: ${call.charAt(0).toLowerCase()}${call.slice(1)}`}</span>}
    </p>
  );
}

/** A manager's line: who is clocked out, and so given no orders. */
function DeskAway() {
  const view = useLoad(() => get<{ people: DeskPerson[] }>("/v1/desk/people").catch(() => null), []);
  const words = awayWords(view.data?.people ?? []);
  if (!words) return null;
  return (
    <p className="sub desk-mine" data-testid="desk-away">
      {words}
    </p>
  );
}

/** A sales person's own morning summary: on or off. Their screen has no Settings. */
function DeskBriefing() {
  const view = useLoad(() => get<{ on: boolean }>("/v1/desk/briefing").catch(() => null), []);
  const act = useAction();
  if (!view.data) return null;
  return (
    <>
      <label className="agent-keeps">
        <input
          type="checkbox"
          checked={view.data.on}
          disabled={act.busy}
          onChange={(e) => {
            const on = e.target.checked;
            void act.run(async () => (await put("/v1/desk/briefing", { on }), view.reload()), on ? "On. It comes each morning." : "Off. It no longer comes.");
          }}
        />
        <span>
          Send me the morning summary
          <span className="sub">One message a day in the chat you linked. Your orders still come when this is off.</span>
        </span>
      </label>
      <ErrorBox error={act.error} />
    </>
  );
}

// A sales person links a chat to get their orders' cards, not to approve
// or start anything: the words say that, not the owner's.
const SALES_CARD = "The card has the buyer's number, and your answers as buttons, such as Confirmed and Not reached. Only orders given to you are sent.";
const SALES_WHATSAPP = { lead: "Link your WhatsApp number to get each order given to you as a card in your chat", tail: SALES_CARD };
const SALES_TELEGRAM = { lead: "Link your Telegram account to get each order given to you as a card in your chat", tail: SALES_CARD };

/** A sales person's home: the desk and nothing else; any address shows it. */
export function DeskHome() {
  const { me, logout } = useAuth();
  // On a wide window it is a page as any other's, its list with the open one beside.
  const split = useSplit();
  return (
    <main className={split ? "desk-main main" : "desk-main"} id="main">
      <div className="desk-alone">
        <header className="gate-head">
          <h1>
            {me?.tenant_name || "The business"} <span className="gate-dot">·</span> Desk
          </h1>
          <Link className="button small quiet gate-signout" to="/payroll/me" data-testid="own-pay-link">
            My pay
          </Link>
          <button type="button" className="secondary gate-signout" onClick={() => void logout()}>
            Sign out
          </button>
        </header>
        <DeskMine />
        <DeskScreen />
        <details className="desk-chat">
          <summary>
            <span className="desk-chat-title">
              Get your orders in your chat
              <span className="sub">Each order given to you, in WhatsApp or Telegram</span>
            </span>
            <Icon name="chevron" className="desk-chat-chevron" />
          </summary>
          <WhatsApp about={SALES_WHATSAPP} />
          <Telegram about={SALES_TELEGRAM} />
          <DeskBriefing />
        </details>
      </div>
    </main>
  );
}
