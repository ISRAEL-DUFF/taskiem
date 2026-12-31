// Orders from customers' messages (docs/spec/chat-five-more-flows.md,
// phase 2): the card above a customer's reply box. What Taskiem read from
// their message, with its questions; staff answer them, change it, ask the
// customer, send it to them to confirm, or confirm it. Nothing goes to the
// customer until a person taps Ask them, Send to them to confirm or Confirm.
import { useEffect, useId, useRef, useState, type RefObject } from "react";
import { flushSync } from "react-dom";
import { ApiError, get, post, put } from "../api";
import { Icon } from "../icons";
import { naira } from "../lib/billing";
import {
  canSendToConfirm,
  confirmAsk,
  CONFIRMED_PAY_WORDS,
  DROP_ASK,
  emptyOrder,
  emptyWords,
  lineKobo,
  lineNote,
  lineWords,
  orderPill,
  orderSource,
  PAY_WORDS,
  payChoices,
  payNow,
  unsentOrder,
  workingOn,
  type OrderDraft,
  type OrderLine,
  newProductName,
  askedFor,
  priceKobo,
  priceProblem,
  saidWords,
  sentState,
  type OrdersOfChat,
  confirmBody,
  unsavedDetails,
  unsavedNote,
  draftPickup,
  type PickItem,
} from "../lib/customerorders";
import { ErrorBox, useAction, useLoad } from "../ui";
import type { ItemOption } from "../lib/fronts";
import { firstPicks, pickLimit } from "../lib/personchat";
import { useConfirm } from "./ConfirmSheet";

export function CustomerOrders({
  chatId,
  name,
  canSend,
  reloadKey = 0,
  voiceDrafts = [],
  onChange,
}: {
  chatId: string;
  /** The customer's name: "Sent to Bola. Their yes confirms it". */
  name?: string;
  /** Changed when the form was filled or opened from elsewhere (Change it
   * on an order said by voice): read again, and opened. */
  reloadKey?: number;
  /** Orders read from a voice note: their card starts folded, so it does
   * not cover the thread; the note's own card offers Make the order. */
  voiceDrafts?: string[];
  /** The order changed here: the thread's own card of it is read again. */
  onChange?: () => void;
  /** The customer can be written to (not stopped, not erased). */
  canSend: boolean;
}) {
  const [tick, setTick] = useState(0);
  // Followed as the thread is: a customer's answer lands on the card.
  useEffect(() => {
    const t = window.setInterval(() => setTick((n) => n + 1), 4000);
    return () => window.clearInterval(t);
  }, []);
  const load = useLoad(
    () =>
      get<OrdersOfChat>(
        `/v1/customer-chats/${encodeURIComponent(chatId)}/orders`,
      ),
    [chatId, tick, reloadKey],
  );
  const act = useAction();
  const [told, setTold] = useState<{ id: string; error: string }>();
  const data = load.data;
  const working = workingOn(data?.orders);
  const unsent = unsentOrder(data?.orders, told?.id);
  const reload = () => {
    setTick((n) => n + 1);
    onChange?.();
  };

  if (!data) return <ErrorBox error={load.error} />;
  return (
    <div className="customer-orders" data-testid="customer-orders">
      <ErrorBox error={act.error} />
      {working ? (
        <OrderCard
          key={working.id}
          d={working}
          startFolded={voiceDrafts.includes(working.id)}
          openKey={reloadKey}
          data={data}
          name={name}
          canSend={canSend}
          onChanged={reload}
          onTold={(id, error) => setTold(error ? { id, error } : undefined)}
        />
      ) : (
        <>
          {told && unsent && (
            <UnsentCard
              d={unsent}
              told={told.error}
              onAgain={() =>
                void act
                  .run(
                    () =>
                      post(
                        `/v1/order-drafts/${encodeURIComponent(unsent.id)}/tell`,
                      ),
                    "Sent to them",
                  )
                  .then((ok) => ok && setTold(undefined))
              }
              busy={act.busy}
            />
          )}
          {canSend && (
            <button
              type="button"
              className="small customer-order-start"
              disabled={act.busy}
              onClick={() =>
                void act
                  .run(
                    () =>
                      post(
                        `/v1/customer-chats/${encodeURIComponent(chatId)}/orders`,
                      ),
                    false,
                  )
                  .then((ok) => ok && reload())
              }
            >
              <Icon name="plus" /> Start an order
            </button>
          )}
        </>
      )}
    </div>
  );
}

/** A confirmed order that did not reach the customer: why, and Send it
 * again. */
function UnsentCard({
  d,
  told,
  onAgain,
  busy,
}: {
  d: OrderDraft;
  told: string;
  onAgain: () => void;
  busy: boolean;
}) {
  const pill = orderPill(d);
  return (
    <article
      className="tk-chatcard customer-order done"
      aria-label={`Order ${d.reference ?? ""}`}
      data-testid="customer-order"
    >
      <span className="tk-chatcard-top">
        <span className="tk-kicker">Order {d.reference}</span>
        <span className={`tk-pill ${pill.tone}`}>{pill.word}</span>
      </span>
      <span className="card-title">
        {d.lines.length} item{d.lines.length === 1 ? "" : "s"} ·{" "}
        {naira(d.total_kobo)}
      </span>
      {d.pay && CONFIRMED_PAY_WORDS[d.pay] && <span className="tk-chatcard-sub">{CONFIRMED_PAY_WORDS[d.pay]}</span>}
      <p className="customer-note stop" role="alert">
        Not sent to them: {told}
      </p>
      <span className="tk-chatcard-actions">
        <button
          type="button"
          className="small"
          onClick={onAgain}
          disabled={busy}
        >
          Send it again
        </button>
      </span>
    </article>
  );
}

function OrderCard({
  d,
  data,
  name,
  canSend,
  onChanged,
  onTold,
  startFolded = false,
  openKey = 0,
}: {
  d: OrderDraft;
  startFolded?: boolean;
  openKey?: number;
  data: OrdersOfChat;
  name?: string;
  canSend: boolean;
  onChanged: () => void;
  onTold: (id: string, error?: string) => void;
}) {
  const act = useAction();
  const sure = useConfirm();
  const [open, setOpen] = useState(!startFolded);
  // Folded once it is known to come from a voice note (the thread may load
  // after the orders), unless someone opened it; Change it opens it.
  const touched = useRef(false);
  useEffect(() => {
    if (startFolded && !touched.current) setOpen(false);
  }, [startFolded]);
  const opened = useRef(openKey);
  useEffect(() => {
    if (openKey === opened.current) return;
    opened.current = openKey;
    touched.current = true;
    setOpen(true);
  }, [openKey]);
  const ids = useId();
  const pill = orderPill(d);
  const base = `/v1/order-drafts/${encodeURIComponent(d.id)}`;
  // One change on the version shown; a change someone made since reloads.
  const change = (
    body: Record<string, unknown>,
    done: string | false = false,
  ) =>
    void act
      .run(async () => {
        try {
          await put(base, { version: d.version, ...body });
        } finally {
          onChanged();
        }
      }, done)
      .then(() => undefined);
  // An address or fee typed and not saved goes with the order: it is saved
  // before the order is confirmed or sent, so what goes is what is shown.
  const typed = useRef<Record<string, unknown> | null>(null);
  const step = async (path: string, done: string) => {
    if (path === "confirm" && !(await sure.confirm(confirmAsk(d, naira, pay, name)))) return;
    if (path === "drop" && !(await sure.confirm({ ...DROP_ASK, danger: true }))) return;
    void act
      .run(async () => {
        try {
          let version = d.version;
          if (typed.current && (path === "confirm" || path === "ask")) {
            const now = await put<OrderDraft>(base, { version, ...typed.current });
            if (now && !now.ready && path === "confirm") {
              onChanged();
              throw new Error(now.waits ?? "This order can't be confirmed yet.");
            }
            version = now?.version ?? version;
          }
          const out = await post<{ told?: boolean; told_error?: string }>(
            `${base}/${path}`,
            path === "confirm" ? { ...confirmBody(d, data), version } : { version },
          );
          if (path === "confirm")
            onTold(d.id, out?.told === false ? out.told_error : undefined);
        } catch (e) {
          if (e instanceof ApiError && e.status === 409) onChanged();
          throw e;
        }
        onChanged();
      }, done)
      .then(() => undefined);
  };
  const saved = payNow(d, data.pay_page);
  const [pay, setPay] = useState(saved);
  useEffect(() => setPay(saved), [saved]);
  // A pickup with two or more shops is confirmed only once one is chosen.
  const pickup = draftPickup(d, data);
  // Just started: no warning, but what to do, with Add items to do it.
  const empty = emptyOrder(d);
  const picker = useRef<HTMLSelectElement>(null);
  const addItems = () => {
    touched.current = true;
    flushSync(() => setOpen(true));
    picker.current?.focus();
    try {
      picker.current?.showPicker();
    } catch {
      // A browser that will not open the list: it has the focus.
    }
  };
  const waitsWhy = d.ready
    ? pickup.missing
      ? "Choose the shop they pick it up from."
      : ""
    : empty
      ? emptyWords(data.items.length)
      : (d.waits ?? "");
  // Sent to them to confirm: their yes confirms it; changed since, to be
  // sent again as it is now.
  const sent = sentState(d, name);
  const changed = sent?.kind === "changed";
  const said = saidWords(d);

  return (
    <article
      className="tk-chatcard customer-order"
      aria-labelledby={`${ids}-title`}
      data-testid="customer-order"
    >
      <span className="tk-chatcard-top">
        <span className="tk-kicker" id={`${ids}-title`}>
          {orderSource(d)}
        </span>
        <span className={`tk-pill ${pill.tone}`}>{pill.word}</span>
        <button
          type="button"
          className="icon-button small customer-order-fold"
          aria-expanded={open}
          aria-controls={`${ids}-body`}
          onClick={() => {
            touched.current = true;
            setOpen((o) => !o);
          }}
        >
          <Icon name="chevron" />
          <span className="sr-only">
            {open ? "Fold the order" : "Open the order"}
          </span>
        </button>
      </span>
      <span className="card-title">
        {d.lines.length} item{d.lines.length === 1 ? "" : "s"} ·{" "}
        {naira(d.total_kobo)}
      </span>
      {empty && (
        <span className="customer-order-start-with" id={`${ids}-why`}>
          <Icon name="bag" /> {waitsWhy}
        </span>
      )}
      {open && (
        <div className="customer-order-body" id={`${ids}-body`}>
          <ErrorBox error={act.error} />
          <ul className="customer-order-lines">
            {d.lines.map((l, i) => (
              <LineRow
                key={l.id ?? `${i}-${l.item_id ?? l.said}`}
                l={l}
                i={i}
                items={data.items}
                busy={act.busy}
                change={change}
              />
            ))}
          </ul>
          {d.not_sold && d.not_sold.length > 0 && (
            <p
              className="customer-order-said"
              data-testid="customer-order-not-sold"
            >
              Not sold here, they will be told: {d.not_sold.join(", ")}
            </p>
          )}
          <AddItem items={data.items} busy={act.busy} change={change} picker={picker} />
          <Details d={d} data={data} busy={act.busy} change={change} typed={typed} />
          <fieldset className="customer-order-pay">
            <legend>How they pay</legend>
            {payChoices(d, data.pay_page).map((p) => (
              <label key={p} className="check">
                <input
                  type="radio"
                  name={`${ids}-pay`}
                  checked={pay === p}
                  disabled={act.busy}
                  onChange={() => {
                    setPay(p);
                    change({ op: "details", pay: p });
                  }}
                />
                {PAY_WORDS[p]}
              </label>
            ))}
          </fieldset>
          {said && <p className="customer-order-said">{said}</p>}
          <dl className="customer-order-sums">
            <dt>Items</dt>
            <dd>{naira(d.items_kobo)}</dd>
            {d.fulfilment === "delivery" && (
              <>
                <dt>Delivery</dt>
                <dd>{naira(d.delivery_kobo)}</dd>
              </>
            )}
            <dt>Total</dt>
            <dd>
              <strong>{naira(d.total_kobo)}</strong>
            </dd>
          </dl>
        </div>
      )}
      <span className="tk-chatcard-actions">
        {d.questions > 0 && canSend && (
          <button
            type="button"
            className="small"
            disabled={act.busy}
            onClick={() => void step("ask", "Asked them")}
          >
            Ask them
          </button>
        )}
        {empty && data.items.length > 0 && (
          <button
            type="button"
            className="small primary"
            disabled={act.busy}
            onClick={addItems}
          >
            Add items
          </button>
        )}
        {changed && canSend && (
          <button
            type="button"
            className="small primary"
            disabled={act.busy || !d.ready}
            onClick={() => void step("ask", "Sent again")}
          >
            Send again
          </button>
        )}
        {canSendToConfirm(d) && canSend && (
          <button
            type="button"
            className="small"
            disabled={act.busy}
            onClick={() => void step("ask", "Sent to them to confirm")}
          >
            Send to them to confirm
          </button>
        )}
        <button
          type="button"
          className={changed || empty ? "small" : "small primary"}
          disabled={act.busy || !d.ready || pickup.missing || !canSend}
          aria-describedby={waitsWhy ? `${ids}-why` : undefined}
          onClick={() => void step("confirm", "Order confirmed")}
        >
          Confirm
        </button>
        <button
          type="button"
          className="small"
          disabled={act.busy}
          onClick={() => void step("drop", "Order dropped")}
        >
          Drop
        </button>
      </span>
      {sure.node}
      {waitsWhy && !empty && (
        <span className="tk-chatcard-sub" id={`${ids}-why`}>
          {waitsWhy}
        </span>
      )}
      {sent && (
        <span
          className={`tk-chatcard-sub${changed ? " customer-order-changed" : ""}`}
          data-testid="customer-order-sent"
        >
          {sent.words}
        </span>
      )}
    </article>
  );
}

type Change = (body: Record<string, unknown>, done?: string | false) => void;

function LineRow({
  l,
  i,
  items,
  busy,
  change,
}: {
  l: OrderLine;
  i: number;
  items: PickItem[];
  busy: boolean;
  change: Change;
}) {
  const kobo = lineKobo(l);
  const note = lineNote(l);
  const what = l.name ?? l.said ?? "this line";
  const item = l.item_id ? items.find((x) => x.id === l.item_id) : undefined;
  const [howMany, setHowMany] = useState("");
  const [price, setPrice] = useState("");
  const ids = useId();
  return (
    <li className="customer-order-line" data-testid="customer-order-line">
      <span className="customer-order-row">
        <span className="grow">{lineWords(l)}</span>
        {kobo !== undefined && <span>{naira(kobo)}</span>}
      </span>
      {l.said && l.item_id && (
        <span className="customer-order-said">They wrote “{l.said}”</span>
      )}
      {askedFor(l) && (
        <span className="customer-order-said">{askedFor(l)}</span>
      )}
      {l.own && <span className="customer-order-said">On this order only</span>}
      {item?.options?.length ? <LineChoices l={l} i={i} options={item.options} busy={busy} change={change} /> : null}
      {note && <span className="customer-order-warn">{note}</span>}
      {l.ask && (
        <span
          className="customer-order-ask"
          role="group"
          aria-label={l.ask.text}
        >
          <span>{l.ask.text}</span>
          {l.ask.kind === "how_many" ? (
            <span className="customer-order-row">
              <label className="sr-only" htmlFor={`${ids}-n`}>
                How many {l.name}
              </label>
              <input
                id={`${ids}-n`}
                inputMode="numeric"
                value={howMany}
                onChange={(e) => setHowMany(e.target.value.replace(/\D/g, ""))}
              />
              <button
                type="button"
                className="small"
                disabled={busy || !Number(howMany)}
                onClick={() =>
                  change({ op: "quantity", line: i, quantity: Number(howMany) })
                }
              >
                Set
              </button>
            </span>
          ) : (
            <span className="tk-chatcard-actions">
              {l.ask.choices?.map((c) => (
                <button
                  key={c.item_id}
                  type="button"
                  className="small"
                  disabled={busy}
                  onClick={() =>
                    change({ op: "choose", line: i, item_id: c.item_id })
                  }
                >
                  {c.name}
                  {c.price_kobo !== undefined
                    ? ` · ${naira(c.price_kobo)}`
                    : ""}
                </button>
              ))}
            </span>
          )}
        </span>
      )}
      {!l.item_id && !l.own && !l.ask && (
        <span className="customer-order-row">
          <label className="sr-only" htmlFor={`${ids}-pick`}>
            The item for “{l.said}”
          </label>
          <select
            id={`${ids}-pick`}
            value=""
            disabled={busy}
            onChange={(e) =>
              e.target.value &&
              change({ op: "choose", line: i, item_id: e.target.value })
            }
          >
            <option value="">Pick the item…</option>
            {items.map((it) => (
              <option key={it.id} value={it.id}>
                {it.name}
              </option>
            ))}
          </select>
        </span>
      )}
      {!l.item_id && !l.own && !l.ask && (
        <NotInCatalogue l={l} i={i} busy={busy} change={change} />
      )}
      {l.item_id && l.no_price && (
        <span className="customer-order-row">
          <label htmlFor={`${ids}-price`}>Price, ₦</label>
          <input
            id={`${ids}-price`}
            value={price}
            aria-describedby={
              priceProblem(price) ? `${ids}-price-why` : undefined
            }
            onChange={(e) => setPrice(e.target.value)}
          />
          <button
            type="button"
            className="small"
            disabled={busy || !!priceProblem(price) || !priceKobo(price)}
            onClick={() =>
              change({
                op: "price",
                line: i,
                price_kobo: priceKobo(price),
              })
            }
          >
            Set
          </button>
        </span>
      )}
      {l.item_id && l.no_price && priceProblem(price) && (
        <span className="customer-order-warn" id={`${ids}-price-why`}>
          {priceProblem(price)}
        </span>
      )}
      <span className="customer-order-row customer-order-tools">
        {(l.item_id || l.own) && (l.quantity ?? 0) > 0 && (
          <>
            <button
              type="button"
              className="icon-button small"
              disabled={busy || (l.quantity ?? 0) <= 1}
              onClick={() =>
                change({
                  op: "quantity",
                  line: i,
                  quantity: (l.quantity ?? 1) - 1,
                })
              }
            >
              <Icon name="minus" />
              <span className="sr-only">One fewer {what}</span>
            </button>
            <button
              type="button"
              className="icon-button small"
              disabled={busy}
              onClick={() =>
                change({
                  op: "quantity",
                  line: i,
                  quantity: (l.quantity ?? 0) + 1,
                })
              }
            >
              <Icon name="plus" />
              <span className="sr-only">One more {what}</span>
            </button>
          </>
        )}
        <button
          type="button"
          className="icon-button small"
          disabled={busy}
          onClick={() => change({ op: "remove", line: i })}
        >
          <Icon name="trash" />
          <span className="sr-only">Remove {what}</span>
        </button>
      </span>
    </li>
  );
}

/** A line that names nothing in the catalogue: add it as a new product,
 *  or say it is not sold here (the customer is told with the order). */
function NotInCatalogue({
  l,
  i,
  busy,
  change,
}: {
  l: OrderLine;
  i: number;
  busy: boolean;
  change: Change;
}) {
  const [adding, setAdding] = useState(false);
  const [name, setName] = useState(() => newProductName(l.said));
  const [price, setPrice] = useState("");
  const ids = useId();
  if (!adding) {
    return (
      <span
        className="tk-chatcard-actions"
        data-testid="customer-order-unlisted"
      >
        <button
          type="button"
          className="small"
          disabled={busy}
          onClick={() => setAdding(true)}
        >
          Add as a product
        </button>
        <button
          type="button"
          className="small"
          disabled={busy}
          onClick={() =>
            change({ op: "not_sold", line: i }, "Taken off: they will be told")
          }
        >
          We don’t sell it
        </button>
      </span>
    );
  }
  return (
    <form
      className="customer-order-row customer-order-new"
      onSubmit={(e) => {
        e.preventDefault();
        change(
          {
            op: "new_product",
            line: i,
            name: name.trim(),
            price_kobo: priceKobo(price),
          },
          `${name.trim()} added to your products`,
        );
      }}
    >
      <label htmlFor={`${ids}-name`}>Product name</label>
      <input
        id={`${ids}-name`}
        value={name}
        maxLength={120}
        onChange={(e) => setName(e.target.value)}
      />
      <label htmlFor={`${ids}-price`}>Price for one, ₦</label>
      <input
        id={`${ids}-price`}
        value={price}
        aria-describedby={priceProblem(price) ? `${ids}-price-why` : undefined}
        onChange={(e) => setPrice(e.target.value)}
      />
      {priceProblem(price) && (
        <span className="customer-order-warn" id={`${ids}-price-why`}>
          {priceProblem(price)}
        </span>
      )}
      <span className="tk-chatcard-actions">
        <button
          type="submit"
          className="small primary"
          disabled={
            busy || !name.trim() || !!priceProblem(price) || !priceKobo(price)
          }
        >
          Add
        </button>
        <button
          type="button"
          className="small"
          disabled={busy}
          onClick={() => setAdding(false)}
        >
          Cancel
        </button>
      </span>
    </form>
  );
}

/** A line's choices (a dish's size, extras), each group's as buttons
 * pressed for those picked: one in a group of one, extras up to their
 * most; a press changes the line at once, priced with them. */
function LineChoices({ l, i, options, busy, change }: { l: OrderLine; i: number; options: ItemOption[]; busy: boolean; change: Change }) {
  const picks = options.map((g, gi) => l.picks?.[gi] ?? firstPicks([g])[0] ?? []);
  const press = (gi: number, ci: number) => {
    const g = options[gi];
    if (!g) return;
    const now = picks[gi] ?? [];
    const next = !g.any ? [ci] : now.includes(ci) ? now.filter((x) => x !== ci) : [...now, ci].sort((a, b) => a - b);
    if (g.any && next.length > pickLimit(g)) return;
    change({ op: "options", line: i, options: picks.map((p, k) => (k === gi ? next : p)) });
  };
  return (
    <>
      {options.map((g, gi) => (
        <span key={gi} className="customer-order-ask" role="group" aria-label={`${g.name} of ${l.name ?? "this line"}`}>
          <span>
            {g.name}
            {g.any ? <span className="hint"> {pickLimit(g) < g.choices.length ? `Up to ${pickLimit(g)}` : "Any"}</span> : null}
          </span>
          <span className="tk-chatcard-actions">
            {g.choices.map((c, ci) => {
              const on = (picks[gi] ?? []).includes(ci);
              const full = !!g.any && !on && (picks[gi]?.length ?? 0) >= pickLimit(g);
              return (
                <button key={ci} type="button" className="small" aria-pressed={on} disabled={busy || full || (on && !g.any)} onClick={() => press(gi, ci)}>
                  {[c.name, c.price_kobo ? `+${naira(c.price_kobo)}` : ""].filter(Boolean).join(" · ")}
                </button>
              );
            })}
          </span>
        </span>
      ))}
    </>
  );
}

function AddItem({
  items,
  busy,
  change,
  picker,
}: {
  items: PickItem[];
  busy: boolean;
  change: Change;
  picker?: RefObject<HTMLSelectElement | null>;
}) {
  const id = useId();
  if (!items.length) return null;
  return (
    <span className="customer-order-row">
      <label className="sr-only" htmlFor={id}>
        Add an item
      </label>
      <select
        id={id}
        ref={picker}
        value=""
        disabled={busy}
        onChange={(e) =>
          e.target.value &&
          change({ op: "add", item_id: e.target.value, quantity: 1 })
        }
      >
        <option value="">Add an item…</option>
        {items.map((it) => (
          <option key={it.id} value={it.id}>
            {it.name}
            {it.price_kobo !== undefined ? ` · ${naira(it.price_kobo)}` : ""}
          </option>
        ))}
      </select>
    </span>
  );
}

/** Delivered or picked up; where, the delivery fee, and the note. */
function Details({
  d,
  data,
  busy,
  change,
  typed,
}: {
  d: OrderDraft;
  data: OrdersOfChat;
  busy: boolean;
  change: Change;
  /** What is typed and not saved, for the card's Confirm to save first. */
  typed: { current: Record<string, unknown> | null };
}) {
  const ids = useId();
  // Pick up from: shown once the order is a pickup, with two or more shops.
  const pickup = draftPickup({ ...d, fulfilment: "pickup" }, data);
  // The choice shows at once; the saved order follows.
  const [getBy, setGetBy] = useState(d.fulfilment);
  useEffect(() => setGetBy(d.fulfilment), [d.fulfilment]);
  const [address, setAddress] = useState(d.address ?? "");
  const [fee, setFee] = useState(
    d.delivery_kobo ? String(d.delivery_kobo / 100) : "",
  );
  useEffect(() => setAddress(d.address ?? ""), [d.address]);
  useEffect(
    () => setFee(d.delivery_kobo ? String(d.delivery_kobo / 100) : ""),
    [d.delivery_kobo],
  );
  const [note, setNote] = useState(d.note ?? "");
  useEffect(() => setNote(d.note ?? ""), [d.note]);
  const unsaved = unsavedDetails(d, address, fee);
  const newNote = unsavedNote(d, note);
  useEffect(() => {
    const there = getBy === "delivery" ? unsaved : null;
    typed.current = there || newNote ? { ...there, ...newNote } : null;
    return () => {
      typed.current = null;
    };
  });
  return (
    <div className="customer-order-details">
      <fieldset>
        <legend>How they get it</legend>
        {(["delivery", "pickup"] as const).map((f) => (
          <label key={f} className="check">
            <input
              type="radio"
              name={`${ids}-get`}
              checked={getBy === f}
              disabled={busy}
              onChange={() => {
                setGetBy(f);
                change({ op: "details", fulfilment: f });
              }}
            />
            {f === "delivery" ? "Delivered" : "They pick it up"}
          </label>
        ))}
      </fieldset>
      {getBy === "pickup" && pickup.choices.length > 0 && (
        <>
          <label htmlFor={`${ids}-pickup`}>Pick up from</label>
          <select
            id={`${ids}-pickup`}
            value={pickup.chosen?.id ?? ""}
            disabled={busy}
            required
            aria-invalid={pickup.missing || undefined}
            data-testid="customer-order-pickup"
            onChange={(e) =>
              change({ op: "details", pickup_place_id: e.target.value })
            }
          >
            <option value="">Choose the shop…</option>
            {pickup.choices.map((p) => (
              <option key={p.id} value={p.id}>
                {p.address ? `${p.name} · ${p.address}` : p.name}
              </option>
            ))}
          </select>
        </>
      )}
      {getBy === "delivery" && (
        <>
          <label htmlFor={`${ids}-address`}>Deliver to</label>
          <input
            id={`${ids}-address`}
            value={address}
            maxLength={300}
            onChange={(e) => setAddress(e.target.value)}
          />
          {data.zones.length > 0 && (
            <>
              <label htmlFor={`${ids}-zone`}>Delivery area</label>
              <select
                id={`${ids}-zone`}
                value={d.zone ?? ""}
                disabled={busy}
                onChange={(e) => {
                  const z = data.zones.find((x) => x.name === e.target.value);
                  change({
                    op: "details",
                    zone: e.target.value,
                    delivery_kobo: z?.fee_kobo ?? 0,
                  });
                }}
              >
                <option value="">Pick the area…</option>
                {data.zones.map((z) => (
                  <option key={z.name} value={z.name}>
                    {z.name} · {naira(z.fee_kobo)}
                  </option>
                ))}
              </select>
            </>
          )}
          <label htmlFor={`${ids}-fee`}>Delivery fee, ₦</label>
          <input
            id={`${ids}-fee`}
            inputMode="decimal"
            value={fee}
            aria-describedby={d.fee_ask ? `${ids}-fee-ask` : undefined}
            onChange={(e) => setFee(e.target.value.replace(/[^\d.]/g, ""))}
          />
          {d.fee_ask && (
            <p className="hint" id={`${ids}-fee-ask`}>
              Not in your delivery areas. Set the fee, 0 if it is free.
            </p>
          )}
          {unsaved && (
            <button
              type="button"
              className="small"
              disabled={busy}
              onClick={() => change(unsaved)}
            >
              Save
            </button>
          )}
        </>
      )}
      <label htmlFor={`${ids}-note`}>Note, they see it on the order</label>
      <input
        id={`${ids}-note`}
        value={note}
        maxLength={500}
        onChange={(e) => setNote(e.target.value)}
      />
      {newNote && (
        <button
          type="button"
          className="small"
          disabled={busy}
          onClick={() => change(newNote)}
        >
          Save the note
        </button>
      )}
    </div>
  );
}
