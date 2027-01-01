import { useEffect, useRef, useState } from "react";
import { DocThread } from "./Conversation";
import { PurchaseButtons } from "./StockPurchases";
import { OnIt } from "./OrderQueue";
import {
  LineTreatMark,
  OrderLinesTreat,
  orderBodies,
  orderLineKeys,
  saveOrderLines,
  useLabels,
  useSheetTreat,
  type Choices,
} from "./TreatLine";
import { Link, Navigate, useParams, useSearchParams } from "react-router-dom";
import { Split, useSplit } from "../frame";
import { allDeliveries, withSaid, type SaidLine } from "../lib/ridervoice";
import { RiderDeliveriesList, RiderDeliveryPage, useVoicePlace } from "./RiderDeliveries";
import { ApiError, get, post, postOnce, put, whenOff } from "../api";
import { toast } from "../toast";
import { SavedFill } from "./SavedFill";
import { placeAddressFit, placeOffer, type PlaceOffer } from "../lib/saved";
import { PlaceSaveOffer } from "./SaveAfter";
import { useAuth } from "../auth";
import { naira, toKobo } from "../lib/invoices";
import { overLimitWords, payBody, refundLine, refundOf, orderToBePaid, writtenPays, type PayHow } from "../lib/orderpay";
import { PAY_LATER_PATH, type PayLaterView } from "../lib/paylater";
import { ConfirmPays, OrderPaySheet, confirmedOrder, confirmedWords, paysOnConfirm, type OrderToPay } from "./OrderPay";
import { OrderPayRows } from "./ChatBuyer";
import { FirstOrderCard } from "./Meet";
import { BuyerTerms } from "./PayLater";
import { deliveryWords } from "../lib/sellercheckout";
import {
  buyerSteps,
  linesTotal,
  handlerAsk,
  sellerAsk,
  sellerLine,
  stepsFor,
  tradeStatus,
  type TradeLine,
  type TradeOrder,
} from "../lib/tradeorders";
import {
  deliverToOpen,
  deliverToSub,
  linesWords,
  purchaseActions,
  sizeParents,
  STATUS,
  unpriced,
  type Purchase,
  type PurchaseLine,
  type PurchaseDeliverTo,
} from "../lib/purchases";
import type { LinksView } from "../lib/links";
import { quantity, type StockItem, type StockView } from "../lib/stock";
import {
  EmptyState,
  ErrorBox,
  Field,
  fmtTime,
  Item,
  Items,
  Modal,
  PageHeader,
  Row,
  Skeleton,
  useAction,
  useLoad,
} from "../ui";
import { VoiceTextarea } from "../voiceType";

// Orders between linked businesses (business links L2;
// docs/spec/business-links.md §7). The seller's side: a linked buyer's
// purchase order as an order here, with Accept, Change, Decline and its
// delivery. The buyer's side: its purchase order with the seller's
// progress, Accept the change, Cancel, All came and Not all came.

function TradePill({ status, paid }: { status: TradeOrder["status"]; paid: boolean }) {
  const s = tradeStatus(status, paid);
  return <span className={`badge sf-status ${s.tone}`}>{s.label}</span>;
}

const tradePath = (id: string) => `/v1/trade-orders/${encodeURIComponent(id)}`;

/** The business's own items, when it keeps its stock on Taskiem; none
 * otherwise. */
function useOwnItems() {
  return useLoad(
    () =>
      get<StockView>("/v1/stock")
        .then((v) => (v.keeps_stock ? v.items : []))
        .catch((): StockItem[] => []),
    [],
  );
}

/** On the Orders page, where linked businesses' orders are among the
 * rest: the way to their own page (a change, what was delivered, an order
 * drafted for a business); nothing while there are none. */
export function TradeOrdersCard() {
  const list = useLoad(
    () =>
      get<{ orders: TradeOrder[] }>("/v1/trade-orders").catch(() => ({
        orders: [],
      })),
    [],
  );
  if ((list.data?.orders.length ?? 0) === 0) return null;
  return (
    <p className="hint" data-testid="trade-open">
      Orders from businesses you are linked with are among these.{" "}
      <Link to="/trade-orders">Orders from linked businesses</Link> has what is
      theirs alone.
    </p>
  );
}

function TradeRow({
  o,
  parents,
  current,
}: {
  o: TradeOrder;
  parents?: Map<string, string>;
  current?: boolean;
}) {
  return (
    <Item
      to={`/trade-orders/${encodeURIComponent(o.id)}`}
      icon="orders"
      tone={tradeStatus(o.status, !!o.pay?.paid_at).tone}
      title={o.buyer_name}
      side={naira(o.total_kobo)}
      sub={`${o.reference} · ${linesWords(o.lines, parents)}`}
      sideSub={<TradePill status={o.status} paid={!!o.pay?.paid_at} />}
      testid="trade-order"
      current={current}
    />
  );
}

/** /trade-orders and /trade-orders/:id: the list, and one of them; on a wide
 * window the one beside the list (frame.tsx, Split). */
export function TradeOrdersRoute() {
  const { id } = useParams();
  const split = useSplit();
  const [changed, setChanged] = useState(0);
  if (!split) return id ? <TradeOrderPage /> : <TradeOrdersPage />;
  return (
    <Split
      list={<TradeOrdersPage openId={id} changed={changed} />}
      open={id && <TradeOrderPage key={id} onChanged={() => setChanged((n) => n + 1)} />}
      label="The open order"
      closed="/trade-orders"
    />
  );
}

/** Every order linked businesses sent us: those needing us first. */
export function TradeOrdersPage({ openId, changed = 0 }: { openId?: string; changed?: number } = {}) {
  const list = useLoad(
    () => get<{ orders: TradeOrder[] }>("/v1/trade-orders"),
    [changed],
  );
  // A product's sizes are told together on a row (linesWords).
  const parents = sizeParents(useOwnItems().data ?? []);
  const [drafting, setDrafting] = useState(false);
  const orders = list.data?.orders;
  const { can } = useAuth();
  const [params] = useSearchParams();
  const rider = !!orders && allDeliveries(orders);
  useVoicePlace(rider ? "deliveries" : null);
  // A voice note's delivery, by its reference (see "delivery", V6).
  const ref = params.get("ref");
  const to = ref
    ? orders?.find((o) => o.order_reference === ref || o.reference === ref)
    : undefined;
  if (to)
    return (
      <Navigate
        replace
        to={`/trade-orders/${encodeURIComponent(to.id)}${params.get("photo") === "1" ? "?photo=1" : ""}`}
      />
    );
  if (rider)
    return (
      <>
        <PageHeader
          title="Deliveries"
          description="Deliveries businesses you ride for gave you. Tap a step, or say it: what you say goes through at once, as your tap does."
        />
        <ErrorBox error={list.error} />
        <RiderDeliveriesList orders={orders} onAnswered={list.reload} />
      </>
    );
  return (
    <>
      <p className="crumbs">
        <Link to="/storefront/orders" aria-label="Back to Orders">
          Orders
        </Link>
      </p>
      <PageHeader
        title="Orders from linked businesses"
        description="Purchase orders businesses you are linked with on Taskiem sent you. What you do here reaches their order at once."
        actions={
          can("storefront.manage") && (
            <button
              type="button"
              className="primary"
              onClick={() => setDrafting(true)}
            >
              Draft an order for them
            </button>
          )
        }
      />
      <ErrorBox error={list.error} />
      {drafting && (
        <DraftOrder
          onClose={() => setDrafting(false)}
          onDone={() => {
            setDrafting(false);
            list.reload();
          }}
        />
      )}
      {!orders ? (
        <Skeleton rows={3} label="Loading the orders…" />
      ) : orders.length === 0 ? (
        <EmptyState
          icon="orders"
          action={
            <Link className="button" to="/chat">
              Linked businesses
            </Link>
          }
        >
          No orders yet. When a business that buys from you orders on Taskiem,
          it arrives here.
        </EmptyState>
      ) : (
        <Items label="Orders from linked businesses">
          {orders.map((o) => (
            <TradeRow key={o.id} o={o} parents={parents} current={!!openId && (o.id === openId || o.order_reference === openId)} />
          ))}
        </Items>
      )}
    </>
  );
}

/** One order from a linked business: its total first, what it needs from
 * us, its lines, and the steps its status allows. */
export function TradeOrderPage({ id: of, moved = 0, onChanged }: { /** Beside the orders board: which, read again after the board's presses. */ id?: string; moved?: number; onChanged?: () => void } = {}) {
  const params = useParams();
  const id = of ?? params.id ?? "";
  // Beside a list there is one column: what it needs comes first.
  const beside = useSplit();
  const { data, error, reload: read } = useLoad(
    () =>
      get<{ order: TradeOrder; said?: SaidLine[] }>(tradePath(id)).then(
        (r) => ({ order: withSaid(r) }),
      ),
    [id, moved],
  );
  const reload = () => {
    read();
    onChanged?.();
  };
  const { can } = useAuth();
  const o = data?.order;
  const steps = o && can("storefront.manage|order.handle") && <SellerActions o={o} prices={can("storefront.manage")} onDone={reload} />;
  // A rider's delivery (voice V6, §33): its own page.
  if (o?.delivery) return <RiderDeliveryPage o={o} reload={reload} />;
  return (
    <>
      <p className="crumbs">
        <Link
          to="/trade-orders"
          aria-label="Back to Orders from linked businesses"
        >
          Orders from linked businesses
        </Link>
      </p>
      <PageHeader title={o ? `${o.reference} from ${o.buyer_name}` : "Order"} />
      <ErrorBox error={error} />
      {!o ? (
        !error && <Skeleton rows={3} label="Loading the order…" />
      ) : (
        <>
          <section
            className="hero"
            aria-label="The order"
            data-testid="trade-hero"
          >
            <div className="hero-top">
              <span className="hero-label">Order total</span>
              <span className="hero-tag">{tradeStatus(o.status, !!o.pay?.paid_at).label}</span>
            </div>
            <div className="hero-amount">{naira(o.total_kobo)}</div>
            <p className="hero-sub">From {o.buyer_name}</p>
            <dl className="hero-foot">
              <div>
                <dt>Ordered</dt>
                <dd>{fmtTime(o.created_at)}</dd>
              </div>
              <div>
                <dt>Invoiced</dt>
                <dd>
                  {o.invoice_id
                    ? "Yes"
                    : o.pay || o.invoice_at === "accepted"
                      ? "When accepted"
                      : "When received"}
                </dd>
              </div>
            </dl>
          </section>
          {o.order_reference && !["delivered", "declined", "cancelled"].includes(o.status) && can("storefront.manage|order.handle") && (
            <OnIt reference={o.order_reference} taken={o.taken} />
          )}
          <SellerPay o={o} onDone={reload} />
          {sellerAsk(o) && (
            <div className="notice" role="status" data-testid="trade-ask">
              {!can("storefront.manage") && can("order.handle") ? handlerAsk(o) : sellerAsk(o)}
            </div>
          )}
          {o.over_limit_at && o.status === "received" && (
            <div
              className="notice warn"
              role="status"
              data-testid="trade-over-limit"
            >
              {overLimitWords(o.later, o.buyer_name)}{" "}
              {o.connected !== false && <Link to={`/links/${o.link}/statement`}>Their statement</Link>}
            </div>
          )}
          {o.note && <p className="hint">Their note: “{o.note}”</p>}
          {beside && steps}
          <div className="order-cols">
            <div>
              <LinesCard
                lines={o.lines}
                short={o.short}
                buyer={o.buyer_name}
                zone={o.zone}
                deliveryKobo={o.delivery_kobo ?? 0}
              />
              {can("storefront.manage") && o.status === "received" && (
                <OwnItems o={o} onDone={reload} />
              )}
              {o.change && (
                <section className="card" aria-labelledby="trade-change">
                  <h2 id="trade-change">Your change</h2>
                  <LinesTable lines={o.change} />
                </section>
              )}
              {(o.status === "accepted" ||
                o.status === "awaiting_payment" ||
                o.status === "ready" ||
                o.status === "dispatched" ||
                o.status === "delivered") && (
                <p>
                  <Link
                    to={`/storefront/orders/${encodeURIComponent(o.order_reference)}`}
                  >
                    {o.fulfilment === "delivery"
                      ? "Its delivery and riders"
                      : "See it on the Orders page"}
                  </Link>
                  {o.fulfilment === "delivery"
                    ? `: a rider takes it to where ${o.buyer_name} said.`
                    : "."}
                </p>
              )}
              {o.invoice_id && (
                <p>
                  <Link to={`/invoices/${o.invoice_id}`}>Its invoice</Link>, which
                  is {o.buyer_name}'s bill on Taskiem.
                </p>
              )}
            </div>
            <div>
              {!beside && steps}
              <DocThread doc="order" reference={o.reference} other={o.buyer_name} />
              {o.connected === false ? (
                <FirstOrderCard link={o.link} name={o.buyer_name} reference={o.reference} onDone={reload} />
              ) : (
                can("link.manage") && <BuyerTerms link={o.link} name={o.buyer_name} onDone={reload} />
              )}
            </div>
          </div>
        </>
      )}
    </>
  );
}

function LinesTable({
  lines,
  short,
}: {
  lines: TradeLine[];
  short?: number[];
}) {
  const delivered = lines.some((l) => l.delivered !== undefined);
  const proposed = lines.some(
    (l) => l.proposed_kobo !== undefined && l.proposed_kobo !== l.price_kobo,
  );
  return (
    <table className="cards">
      <thead>
        <tr>
          <th scope="col">Item</th>
          <th scope="col">Quantity</th>
          <th scope="col">Price each</th>
          {proposed && <th scope="col">They proposed</th>}
          {delivered && <th scope="col">Delivered</th>}
          {short && <th scope="col">They counted</th>}
        </tr>
      </thead>
      <tbody>
        {lines.map((l, i) => (
          <tr key={i}>
            <td data-label="Item">{l.item}</td>
            <td data-label="Quantity">{quantity(l.quantity, l.unit)}</td>
            <td className="sf-price" data-label="Price each">
              {l.price_kobo > 0 ? naira(l.price_kobo) : "No price yet"}
            </td>
            {proposed && (
              <td className="sf-price" data-label="They proposed">
                {naira(l.proposed_kobo ?? 0)}
              </td>
            )}
            {delivered && <td data-label="Delivered">{l.delivered ?? 0}</td>}
            {short && <td data-label="They counted">{short[i] ?? 0}</td>}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function LinesCard({
  lines,
  short,
  buyer,
  zone,
  deliveryKobo,
}: {
  lines: TradeLine[];
  short?: number[];
  buyer: string;
  /** The delivery they chose, at its area's fee: on top of the lines. */
  zone?: string;
  deliveryKobo: number;
}) {
  return (
    <section className="card" aria-labelledby="trade-lines">
      <h2 id="trade-lines">What {buyer} ordered</h2>
      <LinesTable lines={lines} short={short} />
      {deliveryKobo > 0 && (
        <p className="lines-total lines-fee" data-testid="trade-delivery">
          <span>{deliveryWords(zone)}</span>
          <span className="sf-price">{naira(deliveryKobo)}</span>
        </p>
      )}
      <p className="lines-total">
        <span>Total</span>
        <strong className="sf-price">
          {naira(linesTotal(lines) + deliveryKobo)}
        </strong>
      </p>
    </section>
  );
}

type SellerStep =
  | "accept"
  | "decline"
  | "change"
  | "ready"
  | "dispatched"
  | "delivered"
  | "cancel"
  | "keep"
  | "agree";

/** The seller's steps on an order, as its status allows. */
function SellerActions({ o, prices, onDone }: { o: TradeOrder; prices: boolean; onDone: () => void }) {
  const can = stepsFor(o, prices);
  const act = useAction();
  const [open, setOpen] = useState<"change" | "decline" | "delivered" | "cancel">();
  const [note, setNote] = useState("");
  // Each dialog's form is filled as it opens, from the order as it is then.
  const [lines, setLines] = useState<{ quantity: string; price: string }[]>([]);
  const [got, setGot] = useState<string[]>([]);
  const step = (s: SellerStep, body: object | undefined, done: string) =>
    act
      .run(
        async () => (await post(`${tradePath(o.id)}/${s}`, body), onDone()),
        done,
      )
      .then((ok) => ok && (setOpen(undefined), setNote("")));
  const close = () => (setOpen(undefined), act.clear());
  const whole = (v: string) =>
    /^\d+$/.test(v.trim()) ? Number(v.trim()) : NaN;
  if (!Object.values(can).some(Boolean)) return null;
  return (
    <section className="card" aria-labelledby="trade-steps">
      <h2 id="trade-steps">Answer {o.buyer_name}</h2>
      <ErrorBox error={open ? undefined : act.error} />
      <div className="row-actions">
        {can.accept && (
          <button
            type="button"
            className="primary"
            disabled={act.busy}
            onClick={() =>
              void step("accept", undefined, `${o.reference} accepted`)
            }
          >
            Accept
          </button>
        )}
        {can.change && (
          <button
            type="button"
            onClick={() => (
              setLines(
                o.lines.map((l) => ({
                  quantity: String(l.quantity),
                  price: String(l.price_kobo / 100),
                })),
              ),
              setOpen("change")
            )}
          >
            Change
          </button>
        )}
        {can.ready && (
          <button
            type="button"
            disabled={act.busy}
            onClick={() =>
              void step("ready", undefined, "They are told it is ready")
            }
          >
            It is ready
          </button>
        )}
        {can.dispatched && (
          <button
            type="button"
            disabled={act.busy}
            onClick={() =>
              void step(
                "dispatched",
                undefined,
                "They are told it is on its way",
              )
            }
          >
            Sent on its way
          </button>
        )}
        {can.delivered && (
          <button
            type="button"
            className="primary"
            onClick={() => (
              setGot(o.lines.map((l) => String(l.quantity))),
              setOpen("delivered")
            )}
          >
            Delivered
          </button>
        )}
        {can.keep && (
          <button
            type="button"
            disabled={act.busy}
            onClick={() =>
              void step("keep", undefined, "Kept, and they are told")
            }
          >
            Keep the order
          </button>
        )}
        {can.agree && (
          <button
            type="button"
            className="primary"
            disabled={act.busy}
            onClick={() =>
              void step("agree", undefined, "Agreed, and they are told")
            }
          >
            Agree their count
          </button>
        )}
        {can.cancel && (
          <button
            type="button"
            className="danger"
            disabled={act.busy}
            onClick={() => (setNote(""), setOpen("cancel"))}
          >
            {o.pay?.paid_at ? "Cancel and refund" : "Cancel the order"}
          </button>
        )}
        {can.decline && (
          <button
            type="button"
            className="danger"
            onClick={() => (setNote(""), setOpen("decline"))}
          >
            Decline
          </button>
        )}
      </div>
      {open === "change" && (
        <Modal title={`Change ${o.reference}`} onClose={close}>
          <p className="hint">
            What you can supply, at your prices. {o.buyer_name} accepts it, or
            cancels. Put 0 for what you cannot supply.
          </p>
          {o.lines.map((l, i) => (
            <fieldset key={i} className="sf-choices">
              <legend>{l.item}</legend>
              <Field label="How many">
                <input
                  inputMode="numeric"
                  value={lines[i]?.quantity ?? ""}
                  onChange={(e) =>
                    setLines(
                      lines.map((x, j) =>
                        j === i ? { ...x, quantity: e.target.value } : x,
                      ),
                    )
                  }
                />
              </Field>
              <Field label="Price each (₦)">
                <input
                  inputMode="decimal"
                  value={lines[i]?.price ?? ""}
                  onChange={(e) =>
                    setLines(
                      lines.map((x, j) =>
                        j === i ? { ...x, price: e.target.value } : x,
                      ),
                    )
                  }
                />
              </Field>
            </fieldset>
          ))}
          <Field label="A word for them (optional)">
            <input
              maxLength={500}
              value={note}
              onChange={(e) => setNote(e.target.value)}
            />
          </Field>
          <ErrorBox error={act.error} />
          <button
            type="button"
            className="primary"
            disabled={act.busy}
            onClick={() =>
              void step(
                "change",
                {
                  lines: o.lines.map((l, i) => ({
                    item: l.item,
                    unit: l.unit,
                    quantity: whole(lines[i]?.quantity ?? ""),
                    price_kobo: toKobo(lines[i]?.price ?? "") ?? 0,
                  })),
                  note: note.trim(),
                },
                "Your change is sent",
              )
            }
          >
            Send the change
          </button>
        </Modal>
      )}
      {open === "decline" && (
        <Modal title={`Decline ${o.reference}`} onClose={close}>
          <Field label="Why (they are told)">
            <VoiceTextarea
              rows={3}
              maxLength={500}
              value={note}
              onChange={(e) => setNote(e.target.value)}
            />
          </Field>
          <ErrorBox error={act.error} />
          <button
            type="button"
            className="danger"
            disabled={act.busy || note.length > 500}
            onClick={() =>
              void step(
                "decline",
                { note: note.trim() },
                `${o.reference} declined`,
              )
            }
          >
            Decline the order
          </button>
        </Modal>
      )}
      {open === "cancel" && (
        <Modal
          title={
            o.pay?.paid_at
              ? `Cancel and refund ${o.reference}?`
              : `Cancel ${o.reference} for ${o.buyer_name}?`
          }
          onClose={close}
        >
          <p className="hint">
            {o.pay?.paid_at
              ? `${o.buyer_name} paid ${naira(o.total_kobo)} for it. The money goes back to them from your wallet.`
              : "It cannot be undone."}
          </p>
          <Field label="Why (optional, they are told)">
            <VoiceTextarea
              rows={3}
              maxLength={500}
              value={note}
              onChange={(e) => setNote(e.target.value)}
            />
          </Field>
          <ErrorBox error={act.error} />
          <div className="row-actions">
            <button
              type="button"
              className="danger"
              disabled={act.busy || note.length > 500}
              onClick={() =>
                void step(
                  "cancel",
                  { note: note.trim() },
                  `${o.reference} cancelled`,
                )
              }
            >
              {o.pay?.paid_at ? "Cancel and refund it" : "Cancel it"}
            </button>
            <button type="button" onClick={close}>
              Keep it
            </button>
          </div>
        </Modal>
      )}
      {open === "delivered" && (
        <Modal title={`Delivered ${o.reference}`} onClose={close}>
          <p className="hint">
            What you delivered of each. {o.buyer_name} says All came or Not all
            came within a day; after that, your count is taken.
          </p>
          {o.lines.map((l, i) => (
            <Field
              key={i}
              label={`${l.item} (ordered ${quantity(l.quantity, l.unit)})`}
            >
              <input
                inputMode="numeric"
                value={got[i] ?? ""}
                onChange={(e) =>
                  setGot(got.map((x, j) => (j === i ? e.target.value : x)))
                }
              />
            </Field>
          ))}
          <ErrorBox error={act.error} />
          <button
            type="button"
            className="primary"
            disabled={act.busy || got.some((g) => Number.isNaN(whole(g)))}
            onClick={() =>
              void step(
                "delivered",
                { delivered: got.map(whole) },
                "Delivered, and they are told",
              )
            }
          >
            Record the delivery
          </button>
        </Modal>
      )}
    </section>
  );
}

/** Which of our own items each line of a new order is: matched by a match
 * we confirmed, or by the same name, to confirm. Our price applies, and
 * accepting lowers our stock. */
function OwnItems({ o, onDone }: { o: TradeOrder; onDone: () => void }) {
  const items = useOwnItems();
  const act = useAction();
  const list = items.data ?? [];
  if (list.length === 0) return null;
  const set = (i: number, id: string) =>
    void act.run(
      async () => (
        await put(`${tradePath(o.id)}/lines/${i}/item`, { item_id: id }),
        onDone()
      ),
      "Remembered for their next orders",
    );
  return (
    <section
      className="card"
      aria-labelledby="trade-items"
      data-testid="trade-items"
    >
      <h2 id="trade-items">Your items</h2>
      <p className="hint">
        Which of your items each is. Your price applies, accepting takes it off
        your stock, and Taskiem remembers it for {o.buyer_name}'s next orders.
      </p>
      <ErrorBox error={act.error} />
      {o.lines.map((l, i) => (
        <div key={i} className="toolbar">
          <Field label={`Their ${l.item}`}>
            <select
              value={l.item_id ?? ""}
              disabled={act.busy}
              onChange={(e) => e.target.value && set(i, e.target.value)}
            >
              <option value="">Not one of mine</option>
              {list.map((it) => (
                <option key={it.id} value={it.id}>
                  {it.name}
                </option>
              ))}
            </select>
          </Field>
          {l.matched === "name" && l.item_id && (
            <button
              type="button"
              className="small"
              disabled={act.busy}
              onClick={() => set(i, l.item_id ?? "")}
            >
              Yes, that is it<span className="sr-only"> for {l.item}</span>
            </button>
          )}
        </div>
      ))}
    </section>
  );
}

/** An order we draft for a linked business that buys from us (a phone
 * order): it reaches them as a purchase order waiting for their Confirm. */
function DraftOrder({
  onClose,
  onDone,
}: {
  onClose: () => void;
  onDone: () => void;
}) {
  const links = useLoad(
    () => whenOff(get<LinksView>("/v1/links"), { links: [], sent: [] }),
    [],
  );
  const items = useOwnItems();
  const act = useAction();
  const buyers = (links.data?.links ?? []).filter(
    (l) => l.state === "active" && (l.role === "customer" || l.role === "both"),
  );
  const own = items.data ?? [];
  // Who may pay later, and what they have left: how each pays is told
  // before the order goes.
  const pays = useLoad(() => get<PayLaterView>(PAY_LATER_PATH), []);
  const [link, setLink] = useState("");
  const [lines, setLines] = useState([
    { item_id: "", item: "", quantity: "1", price: "" },
  ]);
  const [note, setNote] = useState("");
  const buyer = buyers.find((b) => b.id === link) ?? buyers[0];
  const whole = (v: string) =>
    /^\d+$/.test(v.trim()) ? Number(v.trim()) : NaN;
  const setLine = (i: number, p: Partial<(typeof lines)[number]>) =>
    setLines(lines.map((x, j) => (j === i ? { ...x, ...p } : x)));
  const unpriced = (id: string) =>
    !!id && !own.find((it) => it.id === id)?.price_kobo;
  const body = {
    link: link || buyers[0]?.id,
    lines: lines.map((l) =>
      l.item_id
        ? {
            item_id: l.item_id,
            quantity: whole(l.quantity),
            // One of ours with no price of its own is given one here.
            ...(unpriced(l.item_id) && { price_kobo: toKobo(l.price) ?? 0 }),
          }
        : {
            item: l.item.trim(),
            quantity: whole(l.quantity),
            price_kobo: toKobo(l.price) ?? 0,
          },
    ),
    note: note.trim(),
  };
  // One key for each draft as it stands: sent again after a request that
  // never came back, it is the same order; changed, it is another.
  const keys = useRef<Record<string, string>>({});
  const send = async () => {
    const what = JSON.stringify(body);
    keys.current[what] ??= `order-${crypto.randomUUID()}`;
    await postOnce("/v1/trade-orders", keys.current[what], body);
    onDone();
  };
  return (
    <Modal title="Draft an order for them" onClose={onClose}>
      <ErrorBox error={links.error ?? act.error} />
      {links.data && buyers.length === 0 ? (
        <p className="hint">
          You are not linked with a business that buys from you yet.{" "}
          <Link to="/chat">Find them</Link>
        </p>
      ) : (
        <>
          <p className="hint">
            They confirm it, or cancel it, in their Taskiem; until then it goes
            no further.
          </p>
          <Field label="Which business">
            <select
              value={link || buyers[0]?.id || ""}
              onChange={(e) => setLink(e.target.value)}
            >
              {buyers.map((b) => (
                <option key={b.id} value={b.id}>
                  {b.name}
                </option>
              ))}
            </select>
          </Field>
          {lines.map((l, i) => (
            <fieldset key={i} className="sf-choices">
              <legend>Item {i + 1}</legend>
              {own.length > 0 && (
                <Field label="Your item">
                  <select
                    value={l.item_id}
                    onChange={(e) => setLine(i, { item_id: e.target.value })}
                  >
                    <option value="">Another, named here</option>
                    {own.map((it) => (
                      <option key={it.id} value={it.id}>
                        {it.name}
                      </option>
                    ))}
                  </select>
                </Field>
              )}
              {!l.item_id && (
                <Field label="What it is">
                  <input
                    maxLength={120}
                    value={l.item}
                    onChange={(e) => setLine(i, { item: e.target.value })}
                  />
                </Field>
              )}
              {(!l.item_id || unpriced(l.item_id)) && (
                <Field label="Price each (₦)">
                  <input
                    inputMode="decimal"
                    value={l.price}
                    onChange={(e) => setLine(i, { price: e.target.value })}
                  />
                </Field>
              )}
              <Field label="How many">
                <input
                  inputMode="numeric"
                  value={l.quantity}
                  onChange={(e) => setLine(i, { quantity: e.target.value })}
                />
              </Field>
            </fieldset>
          ))}
          <div className="toolbar">
            <button
              type="button"
              className="small"
              disabled={lines.length >= 50}
              onClick={() =>
                setLines([
                  ...lines,
                  { item_id: "", item: "", quantity: "1", price: "" },
                ])
              }
            >
              Add an item
            </button>
          </div>
          {buyer && pays.data && (
            <p className="hint" data-testid="written-pays">
              {writtenPays(buyer.name, pays.data.later.find((x) => x.link === buyer.id))}
            </p>
          )}
          <Field label="A word for them (optional)">
            <input
              maxLength={500}
              value={note}
              onChange={(e) => setNote(e.target.value)}
            />
          </Field>
          <button
            type="button"
            className="primary"
            disabled={
              act.busy ||
              !body.link ||
              lines.some((l) => Number.isNaN(whole(l.quantity)))
            }
            onClick={() =>
              void act.run(send, "Sent for them to confirm")
            }
          >
            Send for them to confirm
          </button>
        </>
      )}
    </Modal>
  );
}

// --- the buyer's side ---

/** One purchase order of ours, with a linked supplier's progress on it and
 * what we may do: accept its change, cancel or ask to, say what came. */
/** Where one purchase from a linked supplier is delivered (saved objects
 * S2): its own place or the business's, changed (from a saved place too)
 * until the supplier has it, then only shown. */
function PurchaseDeliverToCard({ p }: { p: Purchase }) {
  const path = `/v1/stock/purchases/${encodeURIComponent(p.id)}/deliver-to`;
  const view = useLoad(() => get<PurchaseDeliverTo>(path), [path]);
  const [changing, setChanging] = useState(false);
  // The server's word that the supplier has it now (409): only shown after.
  const [closed, setClosed] = useState("");
  // A typed address just saved for it (saved objects S3): offered as a place.
  const [offer, setOffer] = useState<PlaceOffer | null>(null);
  const d = view.data;
  const open = deliverToOpen(p) && !closed;
  return (
    <section
      className="card"
      aria-labelledby="purchase-deliver"
      data-testid="purchase-deliver-to"
    >
      <h2 id="purchase-deliver">Delivered to</h2>
      <ErrorBox error={view.error} />
      {!d ? (
        !view.error && <Skeleton rows={1} label="Loading where it goes…" />
      ) : (
        <Items label="Delivered to">
          <Row
            icon="place"
            title={d.address || "Picked up"}
            sub={
              <span className="sub">
                {[d.phone, deliverToSub(d)].filter(Boolean).join(" · ")}
              </span>
            }
            testid="purchase-deliver-place"
          >
            {open && (
              <button
                type="button"
                className="small"
                onClick={() => setChanging(true)}
              >
                Change<span className="sr-only"> where it is delivered</span>
              </button>
            )}
          </Row>
        </Items>
      )}
      {closed ? (
        <p className="hint" role="status" data-testid="purchase-deliver-closed">
          {closed}
        </p>
      ) : (
        !deliverToOpen(p) && (
          <p className="hint">
            {p.supplier} has the order: to change where it goes, tell them in
            your conversation with them.
          </p>
        )
      )}
      {changing && d && (
        <DeliverToModal
          p={p}
          path={path}
          initial={d}
          onClose={() => setChanging(false)}
          onClosed={(why) => (setChanging(false), setClosed(why))}
          onDone={(next) => (setChanging(false), setOffer(next), view.reload())}
        />
      )}
      {offer && <PlaceSaveOffer key={offer.address} offer={offer} />}
    </section>
  );
}

function DeliverToModal({
  p,
  path,
  initial,
  onClose,
  onClosed,
  onDone,
}: {
  p: Purchase;
  path: string;
  initial: PurchaseDeliverTo;
  onClose: () => void;
  onClosed: (why: string) => void;
  /** Saved: with the place to offer saving, when it was typed and new. */
  onDone: (offer: PlaceOffer | null) => void;
}) {
  const [address, setAddress] = useState(initial.address);
  const [phone, setPhone] = useState(initial.phone);
  const [fitHint, setFitHint] = useState("");
  // The address a saved place filled, until it is typed in: not offered.
  const [picked, setPicked] = useState<string>();
  const { can } = useAuth();
  const act = useAction();
  return (
    <Modal title={`Where ${p.reference} is delivered`} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            const body = { address: address.trim(), phone: phone.trim() };
            try {
              await put(path, body);
            } catch (err) {
              // The supplier has it now: say so where it was, read-only.
              if (err instanceof ApiError && err.status === 409)
                return onClosed(err.message);
              throw err;
            }
            toast("Saved");
            onDone(placeOffer({ ...body, was: initial.address, picked, may: can("saved.manage") }));
          }, false);
        }}
      >
        <p className="hint">
          For this order only. {p.supplier}'s rider brings it here.
        </p>
        <div className="saved-fill-line">
          <SavedFill
            kind="place"
            label="where it is delivered"
            onPick={(x) => {
              const fit = placeAddressFit(x.details, 300);
              setAddress(fit.address);
              setPicked(fit.address);
              setFitHint(fit.hint);
              if (x.details.phone?.trim()) setPhone(x.details.phone.trim());
            }}
          />
        </div>
        <Field label="Address">
          <input
            value={address}
            maxLength={300}
            placeholder="12 Admiralty Way, Lekki"
            onChange={(e) => {
              setAddress(e.target.value);
              setPicked(undefined);
              setFitHint("");
            }}
            autoComplete="street-address"
          />
        </Field>
        <p className="hint saved-fill-note" role="status" data-testid="saved-fill-note">
          {fitHint}
        </p>
        <Field label="Number the rider calls at the door">
          <input
            value={phone}
            type="tel"
            inputMode="tel"
            placeholder="0803 123 4567"
            onChange={(e) => setPhone(e.target.value)}
            autoComplete="tel"
          />
        </Field>
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button
            type="submit"
            className="primary"
            disabled={act.busy || !address.trim() || !phone.trim()}
          >
            Save
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

export function PurchasePage() {
  const { id = "" } = useParams();
  const { data, error, reload } = useLoad(
    () =>
      get<{ purchase: Purchase }>(
        `/v1/stock/purchases/${encodeURIComponent(id)}`,
      ),
    [id],
  );
  const { can } = useAuth();
  const p = data?.purchase;
  const labels = useLabels();
  // Opened to pay it (the link WhatsApp and Telegram give for Pay from
  // wallet): the ways come up once, where it is still to be paid.
  const [params, setParams] = useSearchParams();
  const way = params.get("pay");
  const [toPay, setToPay] = useState<{ order: OrderToPay; start?: "wallet" | "transfer" }>();
  const mayPay = can("invoice.manage");
  useEffect(() => {
    if (!p || !way) return;
    setParams((q) => (q.delete("pay"), q), { replace: true });
    if (orderToBePaid(p) && mayPay)
      setToPay({ order: { ...confirmedOrder(p), sub: undefined }, start: way === "wallet" || way === "transfer" ? way : undefined });
  }, [p, way, mayPay, setParams]);
  return (
    <>
      <p className="crumbs">
        <Link to="/storefront/stock" aria-label="Back to Stock">
          Stock
        </Link>
      </p>
      <PageHeader title={p ? `${p.reference} to ${p.supplier}` : "Order"} />
      <ErrorBox error={error} />
      {!p ? (
        !error && <Skeleton rows={3} label="Loading the order…" />
      ) : (
        <>
          <div className="run-desk buy-desk">
            <div>
              <section
                className="hero"
                aria-label="The order"
                data-testid="purchase-hero"
              >
                <div className="hero-top">
                  <span className="hero-label">Order total</span>
                  <span className="hero-tag">{STATUS[p.status].label}</span>
                </div>
                <div className="hero-amount">{naira(p.total_kobo)}</div>
                <p className="hero-sub">To {p.supplier}</p>
                <dl className="hero-foot">
                  <div>
                    <dt>Received</dt>
                    <dd>{naira(p.received_kobo)}</dd>
                  </div>
                  <div>
                    <dt>Owed</dt>
                    <dd>{naira(p.owed_kobo)}</dd>
                  </div>
                </dl>
              </section>
              {p.pickup_place && (
                <p className="hint" data-testid="purchase-pickup">
                  Pick up from {p.pickup_place}
                </p>
              )}
              {sellerLine(p) && (
                <div className="notice" role="status" data-testid="purchase-seller">
                  {sellerLine(p)}
                  {p.seller_note ? ` “${p.seller_note}”` : ""}
                </div>
              )}
              {p.cancel_asked_at && (
                <p className="hint">
                  You asked {p.supplier} to cancel it; they cancel it or keep it.
                </p>
              )}
              <BuyerPay p={p} onDone={reload} />
              {can("storefront.manage") &&
                p.link_id &&
                p.status !== "cancelled" && <PurchaseDeliverToCard p={p} />}
              <section className="card" aria-labelledby="purchase-lines">
                <h2 id="purchase-lines">What you ordered</h2>
                <table className="cards">
                  <thead>
                    <tr>
                      <th scope="col">Item</th>
                      <th scope="col">Ordered</th>
                      <th scope="col">Price each</th>
                      {p.delivered_at && <th scope="col">Delivered</th>}
                      <th scope="col">Received</th>
                    </tr>
                  </thead>
                  <tbody>
                    {p.lines.map((l) => (
                      <tr key={l.item_id}>
                        <td data-label="Item">
                          {l.item}
                          {l.treatment && (
                            <LineTreatMark line={l} labels={labels.data} />
                          )}
                        </td>
                        <td data-label="Ordered">{quantity(l.quantity, l.unit)}</td>
                        <td className="sf-price" data-label="Price each">
                          {can("storefront.manage") && unpriced(p).includes(l) ? <SetPrice p={p} line={l} onDone={reload} /> : naira(l.cost_kobo)}
                        </td>
                        {p.delivered_at && (
                          <td data-label="Delivered">{l.delivered ?? 0}</td>
                        )}
                        <td data-label="Received">{l.received}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
                {(p.delivery_kobo ?? 0) > 0 && (
                  <p
                    className="lines-total lines-fee"
                    data-testid="purchase-delivery"
                  >
                    <span>{deliveryWords(p.zone)}</span>
                    <span className="sf-price">{naira(p.delivery_kobo ?? 0)}</span>
                  </p>
                )}
              </section>
              {p.change && p.seller_status === "changed" && (
                <section
                  className="card"
                  aria-labelledby="purchase-change"
                  data-testid="purchase-change"
                >
                  <h2 id="purchase-change">{p.supplier} can supply it like this</h2>
                  <table className="cards">
                    <thead>
                      <tr>
                        <th scope="col">Item</th>
                        <th scope="col">Quantity</th>
                        <th scope="col">Price each</th>
                      </tr>
                    </thead>
                    <tbody>
                      {p.change.map((l) => (
                        <tr key={l.item_id}>
                          <td data-label="Item">{l.item}</td>
                          <td data-label="Quantity">
                            {l.quantity === 0
                              ? "None"
                              : quantity(l.quantity, l.unit)}
                          </td>
                          <td className="sf-price" data-label="Price each">
                            {can("storefront.manage") && unpriced(p).includes(l) ? <SetPrice p={p} line={l} onDone={reload} /> : naira(l.cost_kobo)}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                  <p className="lines-total">
                    <span>New total</span>
                    <strong className="sf-price">
                      {naira(
                        p.change.reduce((n, l) => n + l.quantity * l.cost_kobo, 0),
                      )}
                    </strong>
                  </p>
                </section>
              )}
            </div>
            <div>
              {can("storefront.manage") && buyerSteps(p).confirmProposed && (
                <ConfirmProposed p={p} onDone={reload} onPay={(order) => setToPay({ order })} />
              )}
              {can("table.edit") &&
                !buyerSteps(p).confirmProposed &&
                p.status !== "cancelled" && (
                  <LinesTreatCard key={p.lines.map((l) => `${l.treatment}${l.label_id}${l.received}`).join()} p={p} onDone={reload} />
                )}
              <OwnSteps p={p} onDone={reload} />
              <BuyerActions
                p={p}
                onDone={reload}
                manage={can("storefront.manage")}
                receive={can("table.edit")}
              />
              {p.link_id && <DocThread doc="purchase" reference={p.reference} other={p.supplier} />}
            </div>
          </div>
          {toPay && (
            <OrderPaySheet
              order={toPay.order}
              start={toPay.start}
              onClose={() => {
                setToPay(undefined);
                reload();
              }}
            />
          )}
        </>
      )}
    </>
  );
}

/** Confirming an order a linked supplier drafted for us: how each line is
 * treated (what a business buys §6), remembered for next time. */
function ConfirmProposed({ p, onDone, onPay }: { p: Purchase; onDone: () => void; /** Confirmed, and to be paid now. */ onPay: (o: OrderToPay) => void }) {
  const treat = useSheetTreat();
  const { can } = useAuth();
  const mayPay = can("invoice.manage");
  const [picked, setPicked] = useState<PayHow>();
  const how = picked ?? p.pay_ways?.default ?? "now";
  const act = useAction();
  const answered = treat.ready(orderLineKeys(p));
  const confirm = (cs?: Choices) =>
    void act.run(async () => {
      const lines = await orderBodies(p, treat, cs);
      try {
        const { purchase: now } = await post<{ purchase: Purchase }>(`/v1/stock/purchases/${p.id}/confirm-proposed`, { lines, ...payBody(p.pay_ways, how) });
        // Said here, not by run: a many-to-track question returns with
        // nothing confirmed.
        if (orderToBePaid(now) && mayPay) onPay(confirmedOrder(now));
        else toast(confirmedWords(now, mayPay));
      } catch (e) {
        if (treat.refused(e, orderLineKeys(p).map((x) => x.key))) return;
        throw e;
      }
      onDone();
    }, false);
  return (
    <section
      className="card"
      aria-labelledby="purchase-confirm"
      data-testid="purchase-confirm"
    >
      <h2 id="purchase-confirm">Confirm it</h2>
      <p className="hint">
        How should we treat each? Said once, it is remembered for next time.
      </p>
      {!treat.data.ready ? (
        <Skeleton rows={2} label="Loading your labels and stock…" />
      ) : (
        <OrderLinesTreat
          purchase={p}
          treat={treat}
          rememberable={false}
          onAsked={confirm}
        />
      )}
      <ConfirmPays ways={p.pay_ways} how={how} onHow={setPicked} total={p.total_kobo} seller={p.supplier} pays={mayPay} />
      <ErrorBox error={act.error} />
      <button
        type="button"
        className="primary"
        disabled={act.busy || !answered}
        onClick={() => confirm()}
      >
        {paysOnConfirm(p.pay_ways, how, mayPay) ? `Confirm and pay ${naira(p.total_kobo)}` : "Confirm the order"}
      </button>
    </section>
  );
}

/** How each line of an order is treated when it comes: those not yet
 * confirmed asked, the others changed for this order (or remembered), each
 * locked once something on it came. */
/** What one of a line costs, where it was ordered with no cost price. */
function SetPrice({ p, line, onDone }: { p: Purchase; line: PurchaseLine; onDone: () => void }) {
  const [open, setOpen] = useState(false);
  const [price, setPrice] = useState("");
  const act = useAction();
  const kobo = toKobo(price);
  return (
    <>
      <button type="button" className="small" onClick={() => setOpen(true)}>
        Set the price<span className="sr-only"> of {line.item}</span>
      </button>
      {open && (
        <Modal title={`What does ${line.item} cost?`} onClose={() => setOpen(false)}>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void act
                .run(() => put(`/v1/stock/purchases/${encodeURIComponent(p.id)}/lines/${line.position ?? p.lines.indexOf(line)}/price`, { cost_kobo: kobo }), "Price set")
                .then((ok) => ok && (setOpen(false), onDone()));
            }}
          >
            <p className="hint">
              It was ordered with no cost price. What you owe {p.supplier} follows it: {quantity(line.quantity, line.unit)} ordered, {line.received} received.
            </p>
            <Field label="Price of one (₦)">
              <input value={price} inputMode="decimal" placeholder="8500" autoFocus onChange={(e) => setPrice(e.target.value)} />
            </Field>
            <ErrorBox error={act.error} />
            <div className="toolbar">
              <button type="submit" className="primary" disabled={act.busy || !kobo}>
                Set the price
              </button>
              <button type="button" onClick={() => setOpen(false)}>
                Cancel
              </button>
            </div>
          </form>
        </Modal>
      )}
    </>
  );
}

function LinesTreatCard({ p, onDone }: { p: Purchase; onDone: () => void }) {
  const treat = useSheetTreat();
  const act = useAction();
  const waiting = p.lines.filter((l) => l.unconfirmed).length;
  const changed = Object.values(treat.choices).some(Boolean);
  const answered = treat.ready(orderLineKeys(p));
  const save = (cs?: Choices) =>
    void act.run(async () => {
      // A many-to-track question stops part way: not "Saved".
      if (!(await saveOrderLines(p, treat, cs))) return;
      toast("Saved");
      onDone();
    }, false);
  return (
    <section
      className="card"
      aria-labelledby="purchase-treat"
      data-testid="purchase-treat"
    >
      <h2 id="purchase-treat">How each is treated</h2>
      <p className="hint">
        {waiting > 0
          ? "Say how to treat what is new from this supplier. It is remembered for next time."
          : "As you said for each item. A change here is for this order, unless you remember it."}
      </p>
      {!treat.data.ready ? (
        <Skeleton rows={2} label="Loading your labels and stock…" />
      ) : (
        <OrderLinesTreat purchase={p} treat={treat} onAsked={save} />
      )}
      <ErrorBox error={act.error} />
      {(waiting > 0 || changed) && (
        <button
          type="button"
          className="primary"
          disabled={act.busy || !answered || (!changed && waiting === 0)}
          onClick={() => save()}
        >
          Save
        </button>
      )}
    </section>
  );
}

/** An order the buyer pays for as soon as it is accepted: paid, and money
 * going back of one cancelled, with what is left for us to do. */
function SellerPay({ o, onDone }: { o: TradeOrder; onDone: () => void }) {
  const { can } = useAuth();
  const act = useAction();
  const pay = o.pay;
  const r = refundOf(o);
  if (!pay?.paid_at && !r) return null;
  const how = pay?.paid_how === "wallet" ? "from their wallet" : pay?.paid_how === "transfer" ? "by transfer" : "";
  return (
    <section className="card" aria-labelledby="trade-pay" data-testid="trade-pay">
      <h2 id="trade-pay">Payment</h2>
      <Items label="Payment">
        {pay?.paid_at && (
          <Row icon="check" tone="ok" title={["Paid", how].filter(Boolean).join(" ")} sub={<span className="sub">{fmtTime(pay.paid_at)}</span>} />
        )}
        {r && (
          <Row
            icon="undo"
            tone={r.status === "sent" ? "ok" : r.status === "due" ? undefined : "warn"}
            title={r.status === "sent" ? "Refunded" : "Refund"}
            sub={<span className="sub">{refundLine(r, true, o.buyer_name)}</span>}
          >
            {r.status === "short" && can("storefront.manage") && (
              <Link className="button small primary" to="/money/wallet?add=1">
                Add money
              </Link>
            )}
            {r.status === "by_hand" && can("storefront.manage") && (
              <button
                type="button"
                className="small primary"
                disabled={act.busy}
                onClick={() =>
                  confirm(`Have you sent ${naira(r.amount_kobo)} back to ${o.buyer_name}?`) &&
                  void act.run(
                    async () => (await post(`/v1/storefront/orders/${encodeURIComponent(o.order_reference)}/refunded`, {}), onDone()),
                    `${o.buyer_name} is told`,
                  )
                }
              >
                Mark it sent
              </button>
            )}
          </Row>
        )}
      </Items>
      <ErrorBox error={act.error} />
    </section>
  );
}

/** Pay for our order once it is accepted. */
function BuyerPay({ p, onDone }: { p: Purchase; onDone: () => void }) {
  const { can } = useAuth();
  const [open, setOpen] = useState(false);
  // Paid later, there is still the money back for what did not come.
  if (!p.pay && !refundOf(p)) return null;
  return (
    <>
      <OrderPayRows p={p} />
      {orderToBePaid(p) && can("invoice.manage") && (
        <div className="row-actions">
          <button type="button" className="primary" onClick={() => setOpen(true)} data-testid="purchase-pay">
            Pay {naira(p.total_kobo)}
          </button>
        </div>
      )}
      {open && (
        <OrderPaySheet
          order={{ id: p.id, reference: p.reference, seller: p.supplier, amount_kobo: p.total_kobo, by: p.pay?.by, bill: p.pay?.bill }}
          onClose={() => (setOpen(false), onDone())}
        />
      )}
    </>
  );
}

/** What is done here to an order no linked supplier has: one to a supplier
 * not on Taskiem, or a draft not sent yet. As in Orders to suppliers. */
function OwnSteps({ p, onDone }: { p: Purchase; onDone: () => void }) {
  const act = useAction();
  const { can } = useAuth();
  if (p.link_id && (p.status !== "drafted" || p.seller_status)) return null;
  const steps = purchaseActions(p);
  const manage = can("storefront.manage");
  if (!(manage && (steps.send || steps.confirm || steps.cancel || (steps.pay && p.owed_kobo > 0))) && !(can("table.edit") && steps.receive)) return null;
  return (
    <section className="card" aria-labelledby="purchase-own-steps" data-testid="purchase-own-steps">
      <h2 id="purchase-own-steps">What to do</h2>
      <ErrorBox error={act.error} />
      <div className="row-actions">
        <PurchaseButtons p={p} act={act} onDone={onDone} />
      </div>
    </section>
  );
}

function BuyerActions({
  p,
  onDone,
  manage,
  receive,
}: {
  p: Purchase;
  onDone: () => void;
  manage: boolean;
  receive: boolean;
}) {
  const can = buyerSteps(p);
  const act = useAction();
  const [short, setShort] = useState(false);
  const [counts, setCounts] = useState<string[]>([]);
  const go = (what: string, body: object | undefined, done: string) =>
    act
      .run(
        async () => (
          await post(`/v1/stock/purchases/${p.id}/${what}`, body),
          onDone()
        ),
        done,
      )
      .then((ok) => ok && setShort(false));
  const whole = (v: string) =>
    /^\d+$/.test(v.trim()) ? Number(v.trim()) : NaN;
  const shown =
    (manage && (can.acceptChange || can.cancel)) ||
    (receive && can.answerDelivery);
  const asking =
    p.seller_status === "accepted" ||
    p.seller_status === "ready" ||
    p.seller_status === "dispatched";
  if (!shown) return null;
  return (
    <section className="card" aria-labelledby="purchase-steps">
      <h2 id="purchase-steps">Answer {p.supplier}</h2>
      <ErrorBox error={short ? undefined : act.error} />
      {receive && can.answerDelivery && (
        <p className="hint">
          {can.allCame
            ? `Within a day of the delivery; after that, ${p.supplier}'s count is taken.`
            : `You can still say that not all of it came. ${p.supplier} then agrees your count, or talks to you.`}
        </p>
      )}
      <div className="row-actions">
        {manage && can.acceptChange && (
          <button
            type="button"
            className="primary"
            disabled={act.busy}
            onClick={() =>
              void go("accept-change", undefined, "Change accepted")
            }
          >
            Accept the change
          </button>
        )}
        {receive && can.answerDelivery && (
          <>
            {can.allCame && (
              <button
                type="button"
                className="primary"
                disabled={act.busy}
                onClick={() =>
                  void go("all-came", undefined, "Received, and your stock is up")
                }
              >
                All came
              </button>
            )}
            <button
              type="button"
              onClick={() => (
                setCounts(p.lines.map((l) => String(l.delivered ?? 0))),
                setShort(true)
              )}
            >
              Not all came
            </button>
          </>
        )}
        {manage && can.cancel && (
          <button
            type="button"
            className="danger"
            disabled={act.busy}
            onClick={() =>
              confirm(
                p.pay?.paid_at
                  ? `Ask to cancel ${p.reference}? You paid ${naira(p.total_kobo)} for it. If ${p.supplier} agrees, the money comes back to your wallet.`
                  : asking
                  ? `Ask ${p.supplier} to cancel ${p.reference}?`
                  : `Cancel ${p.reference}?`,
              ) &&
              void go("cancel", undefined, "Done, and the supplier is told")
            }
          >
            Cancel the order
          </button>
        )}
      </div>
      {short && (
        <Modal
          title="Not all came"
          onClose={() => (setShort(false), act.clear())}
        >
          <p className="hint">
            How many came of each. Your stock goes up by your count, and{" "}
            {p.supplier} is told.
          </p>
          {p.lines.map((l, i) => (
            <Field
              key={l.item_id}
              label={`${l.item} (delivered ${l.delivered ?? 0})`}
            >
              <input
                inputMode="numeric"
                value={counts[i] ?? ""}
                onChange={(e) =>
                  setCounts(
                    counts.map((x, j) => (j === i ? e.target.value : x)),
                  )
                }
              />
            </Field>
          ))}
          <ErrorBox error={act.error} />
          <button
            type="button"
            className="primary"
            disabled={act.busy || counts.some((c) => Number.isNaN(whole(c)))}
            onClick={() =>
              void go(
                "not-all-came",
                { counts: counts.map(whole) },
                "Recorded, and the supplier is told",
              )
            }
          >
            Record what came
          </button>
        </Modal>
      )}
    </section>
  );
}
