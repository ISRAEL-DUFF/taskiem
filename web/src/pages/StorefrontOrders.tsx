import { Fragment, useEffect, useState, type ReactNode } from "react";
import { TradeOrdersCard } from "./TradeOrders";
import { WaitingOrders } from "./WaitingOrders";
import { OnIt } from "./OrderQueue";
import { isOpen } from "../lib/orderQueue";
import { movePlaceOptions, movedLine, orderPlacePath, worksAt } from "../lib/orderPlaces";
import { SETTINGS_PATH, type OrderSettingsView } from "../lib/orderSettings";
import { Link, useLocation, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { Split, useSplit } from "../frame";
import { customerKey } from "../lib/customerchat";
import { ApiError, get, post } from "../api";
import { useAuth } from "../auth";
import {
  EmptyState,
  ErrorBox,
  Item,
  Items,
  PageHeader,
  Skeleton,
  fmtTime,
  useAction,
  useLiveRefresh,
  useLoad,
} from "../ui";
import { formatPrice, type Storefront } from "../lib/storefront";
import { OrderDelivery } from "./Dispatch";
import { OrderNext } from "./OrderNext";
import type { OrderNeeds } from "../lib/pageorder";
import type { SaidLine } from "../lib/ridervoice";
import {
  KIND_LABEL,
  canCancel,
  isShopOrder,
  ridersCarry,
  ORDER_FILTERS,
  ORDERS_FIRST,
  ORDERS_MOST,
  ordersPath,
  isMasked,
  lineExtras,
  orderStatus,
  orderTotal,
  daysWords,
  hireDays,
  lineWords,
  orderWhat,
  paymentSummary,
  priceChangeLine,
  refundDue,
  refundLine,
  refundWaits,
  tradeRefundLine,
  relativeAge,
  telLink,
  timeLeft,
  whatsappLink,
  type Customer,
  type Order,
  deciderWords,
} from "../lib/orders";
import { timeSpan, whenLabel } from "../lib/bookings";
import type { Front, FrontsView } from "../lib/fronts";
import {
  howMatchedOrder,
  orderPaymentRows,
  orderPaymentUndoPath,
  type OrderPayment,
} from "../lib/invoices";
import { StorefrontTabs } from "./Storefront";
import { BookingActions } from "./StorefrontBookings";
import { SaveAfter, SavedDone } from "./SaveAfter";
import { PaySheet } from "./PaySheet";
import { nairaTyped, PAY_FIELDS } from "../lib/payments";
import { customerOffer, type SavedThing } from "../lib/saved";

/** The money matched to an order (docs/matching.md), each with how; a wrong match is undone here while the order has not gone on. */
function OrderMoney({
  payments,
  manage,
  onUndone,
}: {
  payments?: OrderPayment[] | null;
  manage: boolean;
  onUndone: () => void;
}) {
  const act = useAction();
  const rows = orderPaymentRows(payments);
  if (rows.length === 0) return null;
  return (
    <section className="card" aria-labelledby="order-money">
      <h2 id="order-money">Money matched</h2>
      <ul className="match-candidates">
        {rows.map(({ payment: p, undone }) => (
          <li key={p.id} data-testid="order-payment">
            <div className="match-head">
              <span className="sf-price">{formatPrice(p.amount_kobo)}</span>{" "}
              <span data-testid="how-matched">
                {howMatchedOrder(p.how, p.by_name)}
              </span>{" "}
              <span className="hint">{fmtTime(p.created_at)}</span>
              {undone && <span className="badge sf-status muted"> Undone</span>}
            </div>
            {(p.reasons ?? []).length > 0 && (
              <ul className="match-reasons" aria-label="Why it was matched">
                {(p.reasons ?? []).map((r) => (
                  <li key={r}>{r}</li>
                ))}
              </ul>
            )}
            {manage && !undone && p.undoable && (
              <button
                type="button"
                disabled={act.busy}
                onClick={() =>
                  confirm(
                    "Undo this match? The order goes back to unpaid, and the money waits to be matched again.",
                  ) &&
                  void act.run(
                    async () => (
                      await post(orderPaymentUndoPath(p.id)),
                      onUndone()
                    ),
                    "Match undone",
                  )
                }
              >
                Undo the match
              </button>
            )}
          </li>
        ))}
      </ul>
      <ErrorBox error={act.error} />
    </section>
  );
}

/** Orders waiting on the owner or the customer: their icon is tinted amber. */
const WAITING = new Set(["received", "awaiting_payment", "price_changed"]);

function StatusBadge({ status }: { status: string }) {
  const s = orderStatus(status);
  return <span className={`badge sf-status ${s.tone}`}>{s.label}</span>;
}

const header = (
  <PageHeader
    title="Orders"
    description="Orders, bookings, questions and call-back requests from your storefront, newest first. The list refreshes itself."
  />
);

/** Where orders and bookings are accepted and declined. */
function DecideWhere() {
  return (
    <p className="hint sf-links">
      Accept or decline on <Link to="/orders">Orders</Link>, on the{" "}
      <Link to="/approvals">Approvals</Link> page, or in the request Taskiem
      sends you in WhatsApp or Telegram.
    </p>
  );
}

/** /storefront/orders and /storefront/orders/:reference: the list, and one
 * of them; on a wide window the one beside the list (frame.tsx, Split). */
export function StorefrontOrdersPage() {
  const { reference } = useParams();
  const { search } = useLocation();
  const split = useSplit();
  // A press on the open one shows on its row at once.
  const [changed, setChanged] = useState(0);
  if (!split) return reference ? <StorefrontOrder /> : <StorefrontOrders />;
  return (
    <Split
      list={<StorefrontOrders openRef={reference} changed={changed} />}
      open={reference && <StorefrontOrder key={reference} onChanged={() => setChanged((n) => n + 1)} />}
      label="The open order"
      closed={`/storefront/orders${search}`}
    />
  );
}

/** The storefront's orders (GET /v1/storefront/orders), customers masked. */
export function StorefrontOrders({ openRef, changed = 0 }: { openRef?: string; changed?: number } = {}) {
  const [params, setParams] = useSearchParams();
  // Beside the open one the list keeps what it shows.
  const kept = useSplit() && params.size > 0 ? `?${params}` : "";
  const status = params.get("status") ?? "open";
  const front = params.get("front") ?? "";
  // The newest fifty, then as many as the server lists (Show more).
  const [limit, setLimit] = useState(ORDERS_FIRST);
  // A 404: this Taskiem takes no storefront orders (no public host key).
  const list = useLoad(
    () =>
      get<{ orders: Order[] }>(ordersPath(status, front, limit)).catch((e: unknown) => {
        if (e instanceof ApiError && e.status === 404) return null;
        throw e;
      }),
    [status, front, limit],
  );
  // The fronts, to filter by and to name each submission's (fronts F3);
  // with one front there is nothing to choose.
  const fronts = useLoad(
    () =>
      get<FrontsView>("/v1/storefront/fronts")
        .then((v) => v.fronts)
        .catch(() => [] as Front[]),
    [],
  );
  const frontList = fronts.data ?? [];
  const frontName = (id?: string) =>
    frontList.length > 1 ? frontList.find((f) => f.id === id)?.name : undefined;
  const setFilter = (next: { status?: string; front?: string }) => {
    const s = next.status ?? status;
    const f = next.front ?? front;
    setParams(
      { ...(s === "open" ? {} : { status: s }), ...(f ? { front: f } : {}) },
      { replace: true },
    );
  };
  const sf = useLoad(
    () =>
      get<Storefront>("/v1/storefront").catch((e: unknown) => {
        if (e instanceof ApiError && e.status === 404) return null;
        throw e;
      }),
    [],
  );
  useLiveRefresh(list.reload);
  useEffect(() => {
    if (changed) list.reload();
  }, [changed, list.reload]);
  // Refresh reads Waiting for the customer again too.
  const [refreshed, setRefreshed] = useState(0);
  // Ages count on between refreshes.
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 30_000);
    return () => clearInterval(t);
  }, [list.data]);
  const orders = list.data?.orders;
  const share = sf.data && sf.data.published_version > 0 && sf.data.preview_url;
  return (
    <>
      {header}
      <StorefrontTabs />
      {(status === "open" || status === "all") && (
        <WaitingOrders reloadKey={refreshed} />
      )}
      <DecideWhere />
      <TradeOrdersCard />
      <div className="filters" role="search" aria-label="Filter orders">
        <label>
          Show{" "}
          <select
            value={status}
            onChange={(e) => setFilter({ status: e.target.value })}
          >
            {ORDER_FILTERS.map((f) => (
              <option key={f.label} value={f.value}>
                {f.label}
              </option>
            ))}
          </select>
        </label>
        {frontList.length > 1 && (
          <label>
            From{" "}
            <select
              value={front}
              onChange={(e) => setFilter({ front: e.target.value })}
            >
              <option value="">Every front</option>
              {frontList.map((f) => (
                <option key={f.id} value={f.id}>
                  {f.name}
                </option>
              ))}
            </select>
          </label>
        )}
        <button
          type="button"
          onClick={() => (list.reload(), setRefreshed((n) => n + 1))}
        >
          Refresh
        </button>
      </div>
      <ErrorBox error={list.error} />
      {orders === undefined && !list.error && (
        <Skeleton rows={5} label="Loading orders…" />
      )}
      {orders === null && (
        <EmptyState icon="storefront">
          This Taskiem does not take storefront orders yet.
        </EmptyState>
      )}
      {orders && orders.length === 0 && (
        <EmptyState icon="storefront">
          <span className="sf-links">
            {status === "open" || status === "all" ? (
              share ? (
                <>
                  No orders yet. Share your page:{" "}
                  <a
                    href={sf.data?.preview_url}
                    target="_blank"
                    rel="noreferrer"
                  >
                    {sf.data?.preview_url.replace(/^https?:\/\//, "")}
                  </a>
                </>
              ) : (
                <>
                  No orders yet.{" "}
                  <Link to="/storefront">Publish your storefront</Link> and
                  switch on its forms to take orders.
                </>
              )
            ) : (
              "Nothing with this status."
            )}
          </span>
        </EmptyState>
      )}
      {orders && orders.length > 0 && (
        <Items label="Orders">
          {orders.map((o) => (
            <Item
              key={o.id}
              testid="order"
              className={refundWaits(o) ? "sf-refund" : undefined}
              to={`/storefront/orders/${encodeURIComponent(o.reference)}${kept}`}
              current={o.reference === openRef}
              icon={
                o.status === "refund_due"
                  ? "refund"
                  : o.kind === "booking"
                    ? "clock"
                    : ridersCarry(o.kind)
                      ? "orders"
                      : "inbox"
              }
              tone={
                refundWaits(o)
                  ? "danger"
                  : WAITING.has(o.status)
                    ? "warn"
                    : undefined
              }
              title={
                <>
                  {o.customer.name || o.customer.phone || "A customer"}{" "}
                  <span className="hint">
                    · {KIND_LABEL[o.kind] ?? o.kind}
                    {frontName(o.front_id) ? ` · ${frontName(o.front_id)}` : ""}
                  </span>
                </>
              }
              sub={
                <>
                  {o.customer.name && o.customer.phone
                    ? `${o.customer.phone} · `
                    : ""}
                  {o.reference}
                  {orderWhat(o) ? ` · ${orderWhat(o)}` : ""} ·{" "}
                  <time dateTime={o.created_at} title={fmtTime(o.created_at)}>
                    {relativeAge(o.created_at, now)}
                  </time>
                </>
              }
              extra={
                <>
                  <span className="sub">{paymentSummary(o)}</span>
                  {o.status === "awaiting_payment" && o.expires_at && (
                    <span className="sub">
                      Expires {timeLeft(o.expires_at, now)}
                    </span>
                  )}
                  {o.status === "price_changed" && o.price_change && (
                    <span className="sub">
                      {priceChangeLine(o.price_change)}
                    </span>
                  )}
                  {o.note && <span className="sub">{o.note}</span>}
                  {o.status === "refund_due" && (
                    <span className="sf-refund-line">
                      {o.trade_pay ? tradeRefundLine(o.total_kobo, o.trade_pay) : refundLine(refundDue(o), o.paid_by)}
                    </span>
                  )}
                </>
              }
              side={orderTotal(o)}
              sideSub={<StatusBadge status={o.status} />}
            />
          ))}
        </Items>
      )}
      {orders && limit < ORDERS_MOST && orders.length >= limit && (
        <p className="oq-more">
          <button type="button" onClick={() => setLimit(ORDERS_MOST)} data-testid="orders-more">
            Show more
          </button>
        </p>
      )}
      {orders && orders.length >= ORDERS_MOST && (
        <p className="hint">The newest {ORDERS_MOST} are shown. Choose what to show above to find an older one.</p>
      )}
    </>
  );
}

/** An order or booking made in the Taskiem app (`in_app`): write to its
 * customer there (taskiem-for-everyone §8.1), their app conversation
 * opened if need be. */
function WriteInApp({ reference, booking }: { reference: string; booking: boolean }) {
  const act = useAction();
  const nav = useNavigate();
  return (
    <section className="card" aria-labelledby="write-in-app" data-testid="write-in-app">
      <h2 id="write-in-app">Chat with them</h2>
      <p className="hint">
        They {booking ? "booked" : "ordered"} in the Taskiem app: write to them there. No 24-hour wait, and they see your {booking ? "booking" : "order"} card.
      </p>
      <ErrorBox error={act.error} />
      <button
        type="button"
        className="primary"
        disabled={act.busy}
        onClick={() =>
          void act.run(async () => {
            const c = await post<{ id: string }>("/v1/customer-chats/app", { reference });
            nav(`/chat?with=${customerKey(c.id)}`);
          }, false)
        }
      >
        Write to them in the app
      </button>
    </section>
  );
}

/** One order (GET /v1/storefront/orders/{reference}), and its customer's details for those who may see them. Beside the orders board
 * (OrderBoard.tsx): `of` is which, `moved` counts the board's presses, so it
 * is read again, `onChanged` has the board read again after one here, and
 * `answer` is what the board asks of it. */
export function StorefrontOrder({ of, moved = 0, onChanged, answer }: { of?: string; moved?: number; onChanged?: () => void; answer?: ReactNode } = {}) {
  const params = useParams();
  const reference = of ?? params.reference ?? "";
  // Beside a list there is one column: what it needs comes first.
  const beside = useSplit();
  const { can, me } = useAuth();
  const [revealed, setRevealed] = useState<Order>();
  const [changed, setChanged] = useState("");
  // The customer saved here: said until the page is left.
  const [savedAs, setSavedAs] = useState("");
  const reveal = useAction();
  const refund = useAction();
  const cancel = useAction();
  const [payBack, setPayBack] = useState(false);
  // Handed to a place the person does not work: no longer theirs to see.
  const [movedAway, setMovedAway] = useState("");
  const { data, error, reload: read } = useLoad(
    () =>
      get<{
        order: Order;
        payments?: OrderPayment[] | null;
        revealed: boolean;
        /** How many orders its customer has made here, this one with them. */
        customer_orders?: number;
        /** The business's saved person the customer is, by name; "". */
        customer_saved?: string;
        /** What it needs now, as its card in the Taskiem chat asks. */
        needs?: OrderNeeds;
        /** What a quote asks for, to those who may price it. */
        asked?: { details: string; needed_by: string };
        /** What its riders said by voice (voice V6). */
        said?: SaidLine[];
      }>(`/v1/storefront/orders/${encodeURIComponent(reference)}`),
    [reference],
  );
  useLiveRefresh(read);
  useEffect(() => {
    if (moved) read();
  }, [moved, read]);
  const reload = () => {
    read();
    onChanged?.();
  };
  const o = data?.order;
  // A new customer's first order (saved objects S3): saved for next time
  // with one click, by whoever may manage the business's saved things and
  // see personal data (saving reads the customer's details whole).
  const offer =
    o &&
    customerOffer({
      customerOrders: data?.customer_orders,
      customerSaved: data?.customer_saved,
      kind: o.kind,
      may: can("saved.manage") && can("pii.reveal"),
      name: (revealed?.customer ?? o.customer).name ?? "",
    });
  const next = o && data?.needs && <OrderNext reference={o.reference} needs={data.needs} onChanged={reload} />;
  return (
    <>
      <p className="crumbs">
        <Link to="/storefront/orders" aria-label="Back to Orders">
          Orders
        </Link>
      </p>
      <PageHeader
        title={`${o ? (KIND_LABEL[o.kind] ?? "Order") : "Order"} ${reference}`}
      />
      {movedAway && (
        <div className="notice" role="status" data-testid="order-moved-away">
          {movedAway} <Link to="/orders">Back to Orders</Link>
        </div>
      )}
      {!movedAway && <ErrorBox error={error} />}
      {!o && !error && !movedAway && <Skeleton rows={4} label="Loading the order…" />}
      {o && !movedAway && (
        <>
          <OrderHero o={o} />
          {answer}
          {beside && next}
          {o.stage && isOpen(o.stage) && can("storefront.manage|order.handle") && <OnIt reference={o.reference} taken={o.taken} />}
          {o.stage && isOpen(o.stage) && o.kind !== "booking" && can("storefront.manage|order.handle") && (
            <MoveToPlace reference={o.reference} current={o.place_id} onMoved={(away) => (away ? setMovedAway(away) : reload())} />
          )}
          {/* Taken, and can no longer be fulfilled (no way for the customer
              to pay, out of stock): cancelled, the customer told, never left
              stuck waiting. */}
          {canCancel(o) && can("storefront.manage|order.handle") && (
              <div className="toolbar" data-testid="order-cancel">
                {o.note && <span className="hint">{o.note}</span>}
                <button
                  type="button"
                  className="danger"
                  disabled={cancel.busy}
                  onClick={() =>
                    confirm(`Cancel order ${o.reference}? The customer is told. If they paid, the money is due back to them, refunded from the order.`) &&
                    void cancel.run(async () => (await post(`/v1/storefront/orders/${encodeURIComponent(o.reference)}/cancel`), reload()), "Cancelled. The customer is told.")
                  }
                >
                  Cancel order
                </button>
                <ErrorBox error={cancel.error} />
              </div>
            )}
          {o.status === "refund_due" && o.trade_pay && (
            <div className="sf-refund-note" role="status" data-testid="trade-refund">
              {tradeRefundLine(o.total_kobo, o.trade_pay)}
              <div className="toolbar">
                <Link className="button" to={`/trade-orders/${encodeURIComponent(o.reference)}`}>
                  Open the order
                </Link>
              </div>
            </div>
          )}
          {o.status === "refund_due" && !o.trade_pay && (
            <div className="sf-refund-note" role="status">
              {refundLine(refundDue(o), o.paid_by)}
              {o.note && <div className="hint">{o.note}</div>}
              {!can("storefront.manage") && <div className="hint">An owner or an admin gives it back.</div>}
              {can("storefront.manage") && (
              <div className="toolbar">
                {(!o.paid_by || o.paid_by === "card") && (
                  <button
                    type="button"
                    disabled={refund.busy}
                    onClick={() =>
                      confirm(
                        `Refund ${formatPrice(refundDue(o))} to the customer now? It comes from your Paystack balance.`,
                      ) &&
                      void refund.run(
                        async () => (
                          await post(
                            `/v1/storefront/orders/${encodeURIComponent(o.reference)}/refund`,
                          ),
                          reload()
                        ),
                        "Refunded",
                      )
                    }
                  >
                    Refund through Paystack
                  </button>
                )}
                {/* Pay on a refund (paying people H7): the Pay sheet, filled in
                    with the amount and "a refund", to the customer's account. */}
                {o.paid_by && o.paid_by !== "card" && can("money.pay") && me?.roles.includes("owner") && (
                  <button
                    type="button"
                    className="primary"
                    disabled={refund.busy}
                    onClick={() => setPayBack(true)}
                    data-testid="refund-pay"
                  >
                    Pay it back
                  </button>
                )}
                <button
                  type="button"
                  className={
                    o.paid_by && o.paid_by !== "card" && !can("money.pay") ? "primary" : undefined
                  }
                  disabled={refund.busy}
                  onClick={() =>
                    confirm(
                      `Mark ${o.reference} refunded? Only once you have sent ${formatPrice(refundDue(o))} back to the customer. They will be told.`,
                    ) &&
                    void refund.run(
                      async () => (
                        await post(
                          `/v1/storefront/orders/${encodeURIComponent(o.reference)}/refunded`,
                          {},
                        ),
                        reload()
                      ),
                      "Marked refunded",
                    )
                  }
                >
                  Mark refunded
                </button>
              </div>
              )}
              <ErrorBox error={refund.error} />
              {payBack && (
                <PaySheet
                  title={`Pay back ${o.reference}`}
                  actionId="pay.account"
                  fields={PAY_FIELDS.account}
                  initial={{ amount: nairaTyped(refundDue(o)), for: "a refund" }}
                  orderReference={o.reference}
                  from="tools"
                  lead={
                    <p className="hint" data-testid="refund-pay-lead">
                      Write their account number and choose their bank. You see the
                      account's name before you confirm. When it goes through, the
                      order is marked refunded and the customer is told.
                    </p>
                  }
                  onClose={() => setPayBack(false)}
                />
              )}
            </div>
          )}
          {(o.in_app || o.kind === "app") && can("order.handle") && <WriteInApp reference={o.reference} booking={o.kind === "booking"} />}
          <div className="order-cols">
            <div>
              <section className="card" aria-labelledby="order-summary">
                <h2 id="order-summary">Details</h2>
                <dl className="kv">
                  <dt>Status</dt>
                  <dd>
                    <StatusBadge status={o.status} />
                  </dd>
                  <dt>Received</dt>
                  <dd>
                    {relativeAge(o.created_at)}{" "}
                    <span className="hint">({fmtTime(o.created_at)})</span>
                  </dd>
                  {data?.asked && (
                    <>
                      <dt>What they need</dt>
                      <dd style={{ whiteSpace: "pre-wrap" }}>{data.asked.details || <span className="hint">They gave no details</span>}</dd>
                      {data.asked.needed_by && (
                        <>
                          <dt>Needed by</dt>
                          <dd>{data.asked.needed_by}</dd>
                        </>
                      )}
                      {o.status === "received" && (
                        <>
                          <dt>Your price</dt>
                          <dd>
                            Not sent yet. In <Link to="/chat?with=taskiem">your chat with Taskiem</Link>, type <b>quote {o.reference}</b> and the price, such as{" "}
                            <b>quote {o.reference} 45000</b>.
                          </dd>
                        </>
                      )}
                    </>
                  )}
                  {o.kind === "booking" && (
                    <>
                      <dt>Service</dt>
                      <dd>{o.service_name || <span className="hint">—</span>}</dd>
                      <dt>When</dt>
                      <dd>
                        {o.starts_at ? (
                          <>
                            {whenLabel(o.starts_at)}{" "}
                            <span className="hint">
                              ({timeSpan(o)}, Lagos time)
                            </span>
                          </>
                        ) : (
                          <span className="hint">—</span>
                        )}
                      </dd>
                      <dt>Price</dt>
                      <dd className="sf-price">{orderTotal(o)}</dd>
                    </>
                  )}
                  {o.status === "price_changed" && o.price_change && (
                    <>
                      <dt>New prices</dt>
                      <dd>
                        {priceChangeLine(o.price_change)}
                        <div className="hint">
                          The customer is asked to agree to the new total before the
                          order goes on.
                        </div>
                      </dd>
                    </>
                  )}
                  {o.basket && o.basket.length > 0 && o.kind !== "booking" && (
                    <>
                      <dt>Items</dt>
                      <dd>
                        {hireDays(o) > 0 && <div>For {daysWords(hireDays(o))}</div>}
                        <ul className="sf-lines">
                          {o.basket.map((l, i) => (
                            <li key={l.id ?? i}>
                              {lineWords(o, l)}
                              {lineExtras(l) && <span className="hint"> ({lineExtras(l)})</span>}
                              {l.package_qty ? <span className="hint"> (package of {l.package_qty} for {formatPrice(l.package_kobo ?? 0)})</span> : null}
                              {l.line_kobo !== undefined && (
                                <span className="sf-price">
                                  {" "}
                                  {formatPrice(l.line_kobo)}
                                </span>
                              )}
                            </li>
                          ))}
                          {o.zone && (
                            <li>
                              Delivery to {o.zone}
                              <span className="sf-price">
                                {" "}
                                {formatPrice(o.delivery_kobo ?? 0)}
                              </span>
                            </li>
                          )}
                        </ul>
                      </dd>
                      <dt>Total</dt>
                      <dd className="sf-price">{formatPrice(o.total_kobo)}</dd>
                    </>
                  )}
                  {o.fulfilment && (
                    <>
                      <dt>Fulfilment</dt>
                      <dd className="capitalize">{o.fulfilment}</dd>
                    </>
                  )}
                  {(isShopOrder(o.kind) || o.kind === "booking") && (
                    <>
                      <dt>Payment</dt>
                      <dd>
                        {paymentSummary(o)}
                        {o.paid_at && (
                          <span className="hint"> ({fmtTime(o.paid_at)})</span>
                        )}
                      </dd>
                    </>
                  )}
                  {o.status === "awaiting_payment" && o.expires_at && (
                    <>
                      <dt>Payment expires</dt>
                      <dd>{fmtTime(o.expires_at)}</dd>
                    </>
                  )}
                  {o.note && (
                    <>
                      <dt>Note</dt>
                      <dd>{o.note}</dd>
                    </>
                  )}
                  {o.decided_at && (
                    <>
                      <dt>Decided</dt>
                      <dd>
                        {fmtTime(o.decided_at)}
                        {o.decided_by && deciderWords(o.decided_by)}
                      </dd>
                    </>
                  )}
                  <dt>Workflow</dt>
                  <dd>
                    {o.run_id && !can("run.read") ? (
                      <span className="hint">Started</span>
                    ) : o.run_id ? (
                      <Link to={`/runs/${o.run_id}`}>
                        See where the workflow is
                      </Link>
                    ) : (
                      <span className="hint">Not started yet</span>
                    )}
                  </dd>
                </dl>
                {!answer && <DecideWhere />}
                {o.kind === "booking" && (
                  <>
                    {changed && (
                      <div className="notice" role="status">
                        {changed}
                      </div>
                    )}
                    <BookingActions
                      booking={o}
                      onChanged={(msg) => {
                        setChanged(msg);
                        reload();
                      }}
                    />
                  </>
                )}
              </section>
              {o.kind === "trade" && (
                <section className="card" aria-labelledby="order-linked" data-testid="order-linked">
                  <h2 id="order-linked">From a linked business</h2>
                  <p className="hint">
                    {o.customer.name || "A business"} ordered on Taskiem. Its items, a change to them, and what was delivered of each are on the linked order.
                  </p>
                  <Link className="button" to={`/trade-orders/${encodeURIComponent(o.reference)}`}>
                    Open the linked order
                  </Link>
                </section>
              )}
              {ridersCarry(o.kind) && (
                <OrderDelivery
                  reference={o.reference}
                  delivery={o.fulfilment === "delivery"}
                  orderSaid={data?.said}
                  self={data?.needs?.self}
                  mayOffer={data?.needs?.next !== "deliver_self"}
                  onChanged={reload}
                />
              )}
            </div>
            <div>
              {!beside && next}
              <OrderMoney
                payments={data?.payments}
                manage={can("invoice.manage")}
                onUndone={reload}
              />
              <section className="card" aria-labelledby="order-customer">
                <h2 id="order-customer">Customer</h2>
                <CustomerDetails c={revealed?.customer ?? o.customer} />
                {savedAs ? (
                  <SavedDone name={savedAs} what="people" testid="save-customer" />
                ) : offer && (
                  <SaveAfter
                    onSaved={setSavedAs}
                    title={offer.title}
                    sub={offer.sub}
                    icon="members"
                    name={offer.name}
                    what="people"
                    testid="save-customer"
                    save={async (name) =>
                      (
                        await post<{ saved: SavedThing }>(
                          `/v1/storefront/orders/${encodeURIComponent(o.reference)}/save-customer`,
                          name ? { name } : {},
                        )
                      ).saved
                    }
                  />
                )}
                {!revealed && can("pii.reveal") && (
                  <>
                    <ErrorBox error={reveal.error} />
                    <button
                      disabled={reveal.busy}
                      onClick={() =>
                        void reveal.run(async () => {
                          const r = await get<{ order: Order; revealed: boolean }>(
                            `/v1/storefront/orders/${encodeURIComponent(reference)}?reveal=true`,
                          );
                          setRevealed(r.order);
                        }, false)
                      }
                    >
                      Show customer's details
                    </button>
                    <p className="hint">
                      Showing them is recorded in the audit log.
                    </p>
                  </>
                )}
                {!revealed && !can("pii.reveal") && (
                  <p className="hint">
                    The customer's details are hidden. Someone who may see personal
                    data can show them.
                  </p>
                )}
              </section>
            </div>
          </div>
        </>
      )}
    </>
  );
}

/** Move to another place (busy-day.md, phase 7): an open order handed to
 * another of the business's places, with two or more; then read again. */
function MoveToPlace({ reference, current, onMoved }: { reference: string; current?: string; onMoved: (away?: string) => void }) {
  const settings = useLoad(() => get<OrderSettingsView>(SETTINGS_PATH).catch(() => null), []);
  const places = settings.data?.places ?? [];
  const options = movePlaceOptions(places, current);
  const [to, setTo] = useState("");
  const [said, setSaid] = useState("");
  const move = useAction();
  if (options.length === 0) return null;
  return (
    <div className="toolbar sf-move-place" data-testid="order-move-place">
      <label className="oq-place">
        <span>Move to another place:</span>
        <select value={options.some((x) => x.value === to) ? to : ""} disabled={move.busy} onChange={(e) => (setTo(e.target.value), setSaid(""))}>
          <option value="">Choose a place</option>
          {options.map((x) => (
            <option key={x.value} value={x.value}>
              {x.label}
            </option>
          ))}
        </select>
      </label>
      <button
        type="button"
        disabled={move.busy || !to}
        onClick={() =>
          void move.run(async () => {
            await post(orderPlacePath(reference), { place_id: to });
            const line = movedLine(places, to);
            setTo("");
            // To a place the person does not work: it leaves their orders.
            if (!worksAt(settings.data, to)) return onMoved(`${line} It is no longer among your orders.`);
            setSaid(line);
            onMoved();
          }, false)
        }
      >
        Move
      </button>
      <span className="hint" role="status" data-testid="order-move-place-said">
        {said}
      </span>
      <ErrorBox error={move.error} />
    </div>
  );
}

/** The top of an order's or a booking's page, on pine: its total, how it is
 * paid, the customer and when. Questions and call-backs carry no money and have none. */
function OrderHero({ o }: { o: Order }) {
  if (!ridersCarry(o.kind) && o.kind !== "booking") return null;
  const booking = o.kind === "booking";
  const total = orderTotal(o);
  return (
    <section
      className="hero"
      aria-label={booking ? "The booking" : "The order"}
      data-testid="order-hero"
    >
      <div className="hero-top">
        <span className="hero-label">
          {booking ? o.service_name || "Booking" : "Order total"}
        </span>
        <span className="hero-tag">{orderStatus(o.status).label}</span>
      </div>
      <div
        className={total.startsWith("₦") ? "hero-amount" : "hero-amount words"}
      >
        {total}
      </div>
      <p className="hero-sub">{paymentSummary(o)}</p>
      <dl className="hero-foot">
        <div>
          <dt>Customer</dt>
          <dd>{o.customer.name || "—"}</dd>
        </div>
        <div>
          <dt>{booking ? "When" : "Received"}</dt>
          <dd>
            {booking
              ? o.starts_at
                ? whenLabel(o.starts_at)
                : "—"
              : relativeAge(o.created_at)}
          </dd>
        </div>
      </dl>
    </section>
  );
}

function CustomerDetails({ c }: { c: Customer }) {
  const tel = telLink(c.phone);
  const wa = whatsappLink(c.phone);
  const rows: [string, ReactNode][] = [];
  if (c.name) rows.push(["Name", c.name]);
  if (c.phone)
    rows.push([
      "Phone",
      tel ? (
        <>
          <a href={tel}>{c.phone}</a>
          {wa && (
            <>
              {" · "}
              <a href={wa} target="_blank" rel="noreferrer">
                WhatsApp
              </a>
            </>
          )}
        </>
      ) : (
        c.phone
      ),
    ]);
  if (c.email)
    rows.push([
      "Email",
      isMasked(c.email) ? c.email : <a href={`mailto:${c.email}`}>{c.email}</a>,
    ]);
  if (c.address) rows.push(["Address", c.address]);
  if (c.landmark) rows.push(["Landmark", c.landmark]);
  if (c.pin)
    rows.push([
      "Location",
      c.pin.startsWith("https://") ? (
        <a href={c.pin} target="_blank" rel="noreferrer">
          Open the map
        </a>
      ) : (
        c.pin
      ),
    ]);
  if (c.message) rows.push(["Message", c.message]);
  if (c.best_time) rows.push(["Best time", c.best_time]);
  if (rows.length === 0) return <p className="hint">No details given.</p>;
  return (
    <dl className="kv sf-links" style={{ marginBottom: 12 }}>
      {rows.map(([k, v]) => (
        <Fragment key={k}>
          <dt>{k}</dt>
          <dd style={{ whiteSpace: "pre-wrap" }}>{v}</dd>
        </Fragment>
      ))}
    </dl>
  );
}
