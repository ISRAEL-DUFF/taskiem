// What is made daily (docs/spec/busy-day.md, phase 5; the founder's
// drawing): an item's page with How it is sold and We're out for today,
// the out dialog (keep, remove from or decline the orders that have it),
// To make today, and the money to send back for items taken off paid
// orders, with the Orders page's callout to it.
import { useCallback, useEffect, useId, useRef, useState } from "react";
import { Link, useLocation, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { del, get, post, put } from "../api";
import { useAuth } from "../auth";
import {
  CHANGED_LINE,
  COUNTED_OUT_LINE,
  KIND_CHOICES,
  PART_REFUNDS_PATH,
  capLine,
  countedOut,
  declineAsk,
  declineLabel,
  handLine,
  howSoldKey,
  itemName,
  itemPage,
  kindBody,
  kindPath,
  kindTitle,
  leftLine,
  madeBar,
  madeLine,
  madePath,
  nextLine,
  notMovedLine,
  orderLine,
  ordersPath,
  outBody,
  outNotice,
  outPath,
  outRequest,
  outTitle,
  ordersChanged,
  paidWords,
  refundedPath,
  removeLabel,
  removeLine,
  sendBackLine,
  sendBackWhy,
  soldLine,
  soldOutWords,
  toMakePath,
  toMakeSections,
  withMade,
  type ItemKind,
  type ItemOrders,
  type KindView,
  type MadeNow,
  type OutResult,
  type PartRefund,
  type ToMakeItem,
  type ToMakeView,
} from "../lib/madeDaily";
import { naira } from "../lib/invoices";
import { SETTINGS_PATH, type OrderSettingsView } from "../lib/orderSettings";
import { itemPlaceAt, itemPlaceOptions, myPlaces, toMakeChosen, toMakePlaceOptions } from "../lib/orderPlaces";
import type { StockView } from "../lib/stock";
import { EmptyState, ErrorBox, Field, Items, Modal, PageHeader, Row, Skeleton, fmtTime, useLoad } from "../ui";

/** Who may work the orders (the queue's own permission). */
const ORDERS = "storefront.manage|order.handle";
const MANAGE = "storefront.manage";

function Cannot({ title, line }: { title: string; line: string }) {
  return (
    <>
      <Back />
      <PageHeader title={title} />
      <p className="hint">{line}</p>
    </>
  );
}

function Back({ to = "/orders", name = "Orders" }: { to?: string; name?: string }) {
  return (
    <p className="crumbs">
      <Link to={to} aria-label={`Back to ${name}`}>
        {name}
      </Link>
    </p>
  );
}

/** Back where the person came from when they came from a page of the
 * app; else to Orders. */
function BackWhereFrom() {
  const navigate = useNavigate();
  const came = useLocation().key !== "default";
  return (
    <p className="crumbs">
      <Link
        to="/orders"
        data-testid="md-back"
        onClick={(e) => {
          if (!came) return;
          e.preventDefault();
          navigate(-1);
        }}
      >
        {came ? "Back" : "Orders"}
      </Link>
    </p>
  );
}

/** Reads again every 15 seconds while the page is in view, and on coming
 * back to it. */
function useEvery15s(reload: () => void) {
  useEffect(() => {
    const every = setInterval(() => document.visibilityState === "visible" && reload(), 15_000);
    const back = () => document.visibilityState === "visible" && reload();
    document.addEventListener("visibilitychange", back);
    window.addEventListener("focus", back);
    return () => {
      clearInterval(every);
      document.removeEventListener("visibilitychange", back);
      window.removeEventListener("focus", back);
    };
  }, [reload]);
}

// ---------------------------------------------------------------- an item

/** An item's page for those who work the orders: how it is sold, today's
 * count, and We're out for today. */
export function ItemSoldPage() {
  const { can } = useAuth();
  if (!can(ORDERS)) return <Cannot title="How it is sold" line="You cannot work the orders here. Ask an owner or an admin for the access." />;
  return <ItemSold />;
}

function ItemSold() {
  const { id = "" } = useParams();
  const [params, setParams] = useSearchParams();
  const { can } = useAuth();
  const manage = can(MANAGE);
  const view = useLoad(() => get<KindView>(kindPath(id)), [id]);
  // Its name, from the link that opened it (every link to this page names
  // it); else from the stock list, which also says when its count is 0:
  // a count still sells it out, whichever way it is sold.
  const named = params.get("name")?.trim() || undefined;
  const stock = useLoad(() => get<StockView>("/v1/stock").catch(() => null), []);
  const noneLeft = countedOut(stock.data?.items.find((x) => x.id === id));
  const settings = useLoad(() => get<OrderSettingsView>(SETTINGS_PATH).catch(() => null), []);
  const name = named ?? stock.data?.items.find((x) => x.id === id)?.name ?? "This item";
  const [notice, setNotice] = useState<{ line: string; result?: OutResult } | null>(null);
  const [outOpen, setOutOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const today = view.data?.today ?? [];
  const placeNames = new Map((settings.data?.places ?? []).map((p) => [p.id, p.name]));
  // The place Today acts on: today lists the person's places, first
  // first; with two or more, the one chosen (?place=), else the first.
  const placeOptions = itemPlaceOptions(today, settings.data?.places);
  const day = itemPlaceAt(today, params.get("place") ?? "");
  const at = day?.place_id;
  const atName = placeOptions.length > 0 ? placeOptions.find((o) => o.value === at)?.label : undefined;
  const nameAt = atName ? `${name} at ${atName}` : name;
  const choosePlace = (place: string) => {
    const next = new URLSearchParams(params);
    next.set("place", place);
    setParams(next, { replace: true });
    setNotice(null);
    setError(undefined);
  };
  const daily = view.data?.kind === "daily";

  const backOn = async () => {
    setBusy(true);
    setError(undefined);
    try {
      await del(`${outPath(id)}${at ? `?place=${encodeURIComponent(at)}` : ""}`);
      setNotice({ line: `${nameAt} is back on sale today.` });
      view.reload();
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
    }
  };
  const addMade = async () => {
    setBusy(true);
    setError(undefined);
    try {
      const r = await post<{ made: number }>(madePath(id), { add: 10, ...(at ? { place_id: at } : {}) });
      setNotice({ line: `${r.made} ${name} made today${atName ? ` at ${atName}` : ""}.` });
      view.reload();
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <BackWhereFrom />
      <PageHeader title={name} />
      <div role="status" aria-live="polite">
        {notice && <OutDone notice={notice} />}
      </div>
      <ErrorBox error={view.error} />
      {!view.data && !view.error && <Skeleton rows={4} label="Loading how it is sold…" />}
      {view.data && (
        <div className="run-desk sold-desk">
          <HowSold key={howSoldKey(view.data)} id={id} view={view.data} manage={manage} placeNames={placeNames} onSaved={(l) => (setNotice({ line: l }), view.reload())} />
          <section className="card" aria-labelledby="md-today-h" data-testid="md-today">
            <h2 id="md-today-h">Today</h2>
            {placeOptions.length > 0 && (
              <label className="oq-place" data-testid="md-place-pick">
                <span>Place:</span>
                <select value={at ?? ""} disabled={busy} onChange={(e) => choosePlace(e.target.value)}>
                  {placeOptions.map((o) => (
                    <option key={o.value} value={o.value}>
                      {o.label}
                    </option>
                  ))}
                </select>
              </label>
            )}
            <p className="hint" data-testid="md-out-line">
              {day?.out
                ? `Out for today${atName ? ` at ${atName}` : ""}: it shows sold out in your shop until tomorrow.`
                : noneLeft
                  ? COUNTED_OUT_LINE
                  : "On sale. When you run out, say so and your shop shows it sold out until tomorrow."}
            </p>
            {daily && day && (
              <p className="hint" data-testid="md-made-line">
                {day.made} made · {soldLine({ ...day, out: false })}
              </p>
            )}
            <ErrorBox error={error} />
            <div className="md-actions">
              {day?.out ? (
                <button type="button" disabled={busy} onClick={() => void backOn()}>
                  Back on sale today
                </button>
              ) : (
                <button type="button" className="danger" disabled={busy} onClick={() => setOutOpen(true)}>
                  We're out for today
                </button>
              )}
              {daily && day && (
                <button type="button" className="md-made" disabled={busy} onClick={() => void addMade()}>
                  +10 made<span className="sr-only"> of {name}</span>
                </button>
              )}
            </div>
          </section>
        </div>
      )}
      {outOpen && (
        <OutDialog
          id={id}
          name={name}
          place={at}
          placeName={atName}
          manage={manage}
          onClose={() => setOutOpen(false)}
          onDone={(r) => {
            setOutOpen(false);
            setNotice({ line: outNotice(nameAt, r), result: r });
            view.reload();
          }}
        />
      )}
    </>
  );
}

/** What was done: the notice, what was left alone and why, and the money
 * to send back by hand. */
function OutDone({ notice }: { notice: { line: string; result?: OutResult } }) {
  const r = notice.result;
  return (
    <div className="notice" data-testid="md-notice">
      <p className="md-notice-line">{notice.line}</p>
      {r && r.not_moved.length > 0 && (
        <>
          <p className="md-notice-line">{r.not_moved.length === 1 ? "1 order was left as it is:" : `${r.not_moved.length} orders were left as they are:`}</p>
          <ul className="md-left" data-testid="md-not-moved">
            {r.not_moved.map((x) => (
              <li key={x.reference}>{notMovedLine(x)}</li>
            ))}
          </ul>
        </>
      )}
      {r && r.refund_hand_kobo > 0 && (
        <p className="md-notice-line">
          <Link to="/orders/send-back" data-testid="md-hand">
            {handLine(r.refund_hand_kobo)}
          </Link>
        </p>
      )}
    </div>
  );
}

/** How it is sold: the four ways, a daily limit for each place or the most
 * a day, today's count, and Save (those who run the shop). */
function HowSold({
  id,
  view,
  manage,
  placeNames,
  onSaved,
}: {
  id: string;
  view: KindView;
  manage: boolean;
  placeNames: Map<string, string>;
  onSaved: (line: string) => void;
}) {
  const base = useId();
  const today = view.today ?? [];
  const [kind, setKind] = useState<ItemKind>(view.kind);
  const [limits, setLimits] = useState<Record<string, string>>(() =>
    Object.fromEntries(today.map((d) => [d.place_id, view.limits?.[d.place_id] ? String(view.limits[d.place_id]) : ""])),
  );
  const [cap, setCap] = useState(view.day_cap ? String(view.day_cap) : "");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const body = kindBody(kind, limits, cap);
  const several = today.length > 1;

  const save = async () => {
    if (!body) return;
    setBusy(true);
    setError(undefined);
    try {
      await put(kindPath(id), body);
      onSaved(`Saved: ${kindTitle(kind).toLowerCase()}`);
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
    }
  };

  return (
    <section className="card" aria-labelledby={`${base}-h`} data-testid="md-how">
      <h2 id={`${base}-h`}>How it is sold</h2>
      {!manage && <p className="hint">Only an owner or an admin can change how it is sold.</p>}
      <fieldset className="sf-choices tk-notice-choices md-kinds" disabled={!manage || busy}>
        <legend className="sr-only">How it is sold</legend>
        {KIND_CHOICES.map((c) => (
          <label key={c.kind} className="row" data-testid={`md-kind-${c.kind}`}>
            <input type="radio" name={`${base}-kind`} value={c.kind} checked={kind === c.kind} onChange={() => setKind(c.kind)} />
            <span>
              <span className="tk-notice-title">{c.title}</span>
              <span className="tk-notice-sub">{c.sub}</span>
            </span>
          </label>
        ))}
      </fieldset>
      {kind === "daily" && (
        <div className="md-limits" data-testid="md-limits">
          {today.map((d, i) => (
            <Field
              key={d.place_id}
              label={several ? `Daily limit at ${placeNames.get(d.place_id) ?? `place ${i + 1}`}` : "Daily limit"}
              hint={<span data-testid="md-sold">{soldLine({ ...d, limit: view.kind === "daily" ? d.limit : undefined })}</span>}
            >
              <input
                inputMode="numeric"
                value={limits[d.place_id] ?? ""}
                disabled={!manage || busy}
                placeholder="No limit"
                onChange={(e) => setLimits((l) => ({ ...l, [d.place_id]: e.target.value }))}
              />
            </Field>
          ))}
        </div>
      )}
      {kind === "to_order" && (
        <div className="md-limits">
          <Field label="Most a day" hint={<span data-testid="md-cap">{capLine({ ...(today[0] ?? { sold: 0, out: false }), limit: view.kind === "to_order" ? today[0]?.limit : undefined })}</span>}>
            <input inputMode="numeric" value={cap} disabled={!manage || busy} placeholder="No limit" onChange={(e) => setCap(e.target.value)} />
          </Field>
        </div>
      )}
      {body === null && <p className="field-error" role="alert">Type a whole number from 1, or leave it empty for no limit.</p>}
      <ErrorBox error={error} />
      {manage && (
        <button type="button" className="primary" disabled={busy || body === null} onClick={() => void save()}>
          Save how it is sold
        </button>
      )}
    </section>
  );
}

/** We're out for today: the orders not made yet that have it, kept,
 * taken off (Remove) or declined. Remove and Decline carry what was shown;
 * when the orders changed meanwhile, they are read again and nothing is
 * done. */
function OutDialog({
  id,
  name,
  place,
  placeName,
  manage,
  onClose,
  onDone,
}: {
  id: string;
  name: string;
  place?: string;
  /** The place's name, with several. */
  placeName?: string;
  manage: boolean;
  onClose: () => void;
  onDone: (r: OutResult) => void;
}) {
  const orders = useLoad(() => get<ItemOrders>(ordersPath(id, place)), [id, place]);
  const [all, setAll] = useState(false);
  const [declining, setDeclining] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  // Try again pressed, until the orders are read (or fail again).
  const [trying, setTrying] = useState(false);
  useEffect(() => setTrying(false), [orders.data, orders.error]);
  // The orders changed while they were shown: the list it was said over,
  // until the list is read again.
  const [changed, setChanged] = useState<ItemOrders | undefined>();
  const stale = changed !== undefined && orders.data === changed;
  const notNow = useRef<HTMLButtonElement>(null);
  const listRef = useRef<HTMLUListElement>(null);
  const confirmRef = useRef<HTMLButtonElement>(null);
  const declineRef = useRef<HTMLButtonElement>(null);
  const changedRef = useRef<HTMLDivElement>(null);
  const list = orders.data?.orders ?? [];
  const n = list.length;
  // Not now has the focus first (without scrolling to it).
  useEffect(() => notNow.current?.focus({ preventScroll: true }), []);
  const close = () => !busy && onClose();
  const send = async (how: "keep" | "remove" | "decline") => {
    setBusy(true);
    setError(undefined);
    setChanged(undefined);
    try {
      const r = await post<OutResult>(outPath(id), outRequest(how, list, place));
      onDone(r);
    } catch (e) {
      if (ordersChanged(e)) {
        setChanged(orders.data);
        setDeclining(false);
        orders.reload();
        window.setTimeout(() => changedRef.current?.focus(), 0);
      } else setError(e);
      setBusy(false);
    }
  };
  const seeAll = () => {
    setAll(true);
    window.setTimeout(() => listRef.current?.focus(), 0);
  };
  const askDecline = () => {
    setDeclining(true);
    window.setTimeout(() => confirmRef.current?.focus(), 0);
  };
  const off = busy || stale;
  return (
    <Modal title={outTitle(placeName ? `${name} at ${placeName}` : name)} onClose={close} hold={busy}>
      {changed && (
        <div className="warning" role="alert" tabIndex={-1} ref={changedRef} data-testid="md-changed">
          {CHANGED_LINE}
        </div>
      )}
      <ErrorBox error={orders.error} />
      {!!orders.error && (
        <div className="md-actions">
          <button
            type="button"
            disabled={trying || busy}
            onClick={() => {
              setTrying(true);
              orders.reload();
            }}
          >
            {trying ? "Trying again…" : "Try again"}
          </button>
        </div>
      )}
      <ErrorBox error={error} />
      {!orders.data && !orders.error && <Skeleton rows={3} label="Loading the orders that have it…" />}
      {!orders.data && !!orders.error && (
        <div className="md-out" data-testid="md-out">
          <p>It shows sold out in your shop until tomorrow. The orders that have it could not be read: if you mark it out now, they keep it.</p>
          <div className="md-actions">
            <button type="button" className="primary" disabled={busy} onClick={() => void send("keep")}>
              Mark out for today
            </button>
          </div>
        </div>
      )}
      {orders.data && (
        <div className="md-out" data-testid="md-out">
          <p>{outBody(list)}</p>
          {n > 0 && (
            <>
              <ul className="md-orders" aria-label="Orders that have it" data-testid="md-orders" tabIndex={-1} ref={listRef}>
                {(all ? list : list.slice(0, 3)).map((o) => (
                  <li key={o.reference} data-testid="md-order">
                    <span className="grow">
                      <span className="md-order-line">{orderLine(o, name)}</span>
                      <span className="sub">{o.reference}</span>
                    </span>
                    <span className={`badge sf-status ${o.paid ? "ok" : "muted"}`}>{paidWords(o)}</span>
                  </li>
                ))}
              </ul>
              {n > 3 && !all && (
                <button type="button" className="link" onClick={seeAll}>
                  See all {n}
                </button>
              )}
            </>
          )}
          {declining ? (
            <div className="md-confirm" role="group" aria-label={n === 1 ? "Decline the order?" : "Decline them all?"}>
              <p>{declineAsk(n)}</p>
              <div className="md-actions">
                <button type="button" className="danger" disabled={off} ref={confirmRef} onClick={() => void send("decline")}>
                  Yes, {declineLabel(n).toLowerCase()}
                </button>
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => {
                    setDeclining(false);
                    window.setTimeout(() => declineRef.current?.focus(), 0);
                  }}
                >
                  Back
                </button>
              </div>
            </div>
          ) : n === 0 ? (
            <div className="md-actions">
              <button type="button" className="primary" disabled={off} onClick={() => void send("keep")}>
                Mark out for today
              </button>
            </div>
          ) : manage ? (
            <>
              <div className="md-primary">
                <button type="button" className="primary" disabled={off} onClick={() => void send("remove")} aria-describedby="md-remove-line">
                  {removeLabel(name, n)}
                </button>
                <p className="hint" id="md-remove-line" data-testid="md-remove-line">
                  {removeLine(list)}
                </p>
              </div>
              <div className="md-actions">
                <button type="button" className="danger" disabled={off} ref={declineRef} onClick={askDecline}>
                  {declineLabel(n)}
                </button>
                <button type="button" className="link" disabled={off} onClick={() => void send("keep")}>
                  Only mark it out; keep the orders
                </button>
              </div>
            </>
          ) : (
            <>
              <div className="md-actions">
                <button type="button" className="primary" disabled={off} onClick={() => void send("keep")}>
                  Mark out for today
                </button>
              </div>
              <p className="hint">The orders keep it. An owner or an admin can take it off them.</p>
            </>
          )}
        </div>
      )}
      <div className="md-actions md-close">
        <button type="button" ref={notNow} disabled={busy} onClick={onClose}>
          Not now
        </button>
      </div>
    </Modal>
  );
}

// ---------------------------------------------------------- to make today

export function ToMakePage() {
  const { can } = useAuth();
  if (!can(ORDERS)) return <Cannot title="To make today" line="You cannot work the orders here. Ask an owner or an admin for the access." />;
  return <ToMake />;
}

function ToMake() {
  // The place: ?place= (a place, or "all": every place the person works,
  // together), else the one the answer is for (the person's first).
  const [params, setParams] = useSearchParams();
  const asked = params.get("place") ?? "";
  const view = useLoad(() => get<ToMakeView>(toMakePath(asked || undefined)), [asked]);
  // The places to choose from: those the person works, with two or more.
  const settings = useLoad(() => get<OrderSettingsView>(SETTINGS_PATH).catch(() => null), []);
  const placeOptions = toMakePlaceOptions(myPlaces(settings.data));
  const at = toMakeChosen(placeOptions, asked, view.data);
  // Every place together: counts added up, nothing recorded as made.
  const together = !!view.data?.all;
  const choosePlace = (id: string) => {
    const next = new URLSearchParams(params);
    if (id) next.set("place", id);
    else next.delete("place");
    setParams(next, { replace: true });
  };
  const reload = useCallback(() => view.reload(), [view.reload]);
  useEvery15s(reload);
  // The items with "+10 made" on its way: each its own, so one ending
  // does not free another's button.
  const [busy, setBusy] = useState<ReadonlySet<string>>(() => new Set());
  const [error, setError] = useState<unknown>();
  // What the server said was made, until the list is read again.
  const [made, setMade] = useState<Record<string, MadeNow>>({});
  const shown = useRef(view.data);
  shown.current = view.data;
  const addMade = async (x: ToMakeItem, add: number) => {
    const id = x.product_id;
    // Made is counted at one place: never under every place together.
    if (shown.current?.all) return;
    setBusy((b) => new Set(b).add(id));
    setError(undefined);
    try {
      const place = shown.current?.place_id;
      const r = await post<{ made: number }>(madePath(id), { add, ...(place ? { place_id: place } : {}) });
      setMade((m) => ({ ...m, [id]: { made: r.made, over: shown.current } }));
      view.reload();
    } catch (e) {
      setError(e);
    } finally {
      setBusy((b) => {
        const next = new Set(b);
        next.delete(id);
        return next;
      });
    }
  };
  const sections = toMakeSections(withMade(view.data?.items ?? [], made, view.data));
  // An item's page opens at the place shown here.
  const itemAt = together ? undefined : view.data?.place_id;
  return (
    <>
      <Back />
      <PageHeader title="To make today" description="What is sold today and still to make, for each item made daily or to order, and how many are left of what you count." />
      {placeOptions.length > 0 && (
        <label className="oq-place" data-testid="tm-place-pick">
          <span>Place:</span>
          <select value={at} onChange={(e) => choosePlace(e.target.value)}>
            {placeOptions.map((o) => (
              <option key={o.value} value={o.value}>
                {o.label}
              </option>
            ))}
          </select>
        </label>
      )}
      {together && (
        <p className="hint" data-testid="tm-all-line">
          Every place you work, added up. To count what was made, pick a place.
        </p>
      )}
      <ErrorBox error={view.error ?? error} />
      {!view.data && !view.error && <Skeleton rows={5} label="Loading what to make today…" />}
      {view.data && sections.length === 0 && (
        <EmptyState icon="orders">Nothing to make yet. Items made daily or to order show here with what is sold today.</EmptyState>
      )}
      {sections.map((s) => (
        <section key={s.kind} className="card" aria-labelledby={`tm-${s.kind}`} data-testid={`tm-${s.kind}`}>
          <h2 id={`tm-${s.kind}`}>{s.title}</h2>
          <Items label={s.title} two>
            {s.items.map((x) => (
              <ToMakeRow key={x.product_id} x={x} at={itemAt} busy={busy.has(x.product_id)} onMade={together ? undefined : (n) => void addMade(x, n)} />
            ))}
          </Items>
        </section>
      ))}
    </>
  );
}

/** One item of To make today. Without onMade (every place together) a
 * daily item has no "+10 made". */
function ToMakeRow({ x, at, busy, onMade }: { x: ToMakeItem; at?: string; busy: boolean; onMade?: (n: number) => void }) {
  const name = itemName(x);
  const state = soldOutWords(x);
  const title = <Link to={itemPage(x.product_id, x.name, at)}>{name}</Link>;
  const side = state ? <span className={`badge sf-status ${x.out ? "muted" : "warn"}`}>{state}</span> : undefined;
  if (x.kind === "daily") {
    const bar = madeBar(x);
    return (
      <Row
        icon="orders"
        tone={state ? "warn" : undefined}
        title={title}
        side={side}
        testid="tm-row"
        attrs={{ "data-id": x.product_id }}
        sub={
          <>
            <span className="md-bar" role="img" aria-label={bar.label}>
              <span className="md-bar-made" style={{ width: `${bar.made}%` }} />
              <span className="md-bar-to" style={{ width: `${bar.toMake}%` }} />
            </span>
            <span className="sub" data-testid="tm-line">
              {madeLine(x)}
            </span>
          </>
        }
      >
        {onMade && (
          <button type="button" className="small md-made" disabled={busy} onClick={() => onMade(10)}>
            +10 made<span className="sr-only"> of {name}</span>
          </button>
        )}
      </Row>
    );
  }
  if (x.kind === "to_order")
    return (
      <Row
        icon="clock"
        tone={state ? "warn" : undefined}
        title={title}
        side={side}
        testid="tm-row"
        attrs={{ "data-id": x.product_id }}
        sub={
          <span className="sub" data-testid="tm-line">
            {capLine(x)}
            <span className="block">{nextLine(x.next)}</span>
          </span>
        }
      />
    );
  return (
    <Row
      icon="box"
      tone={state ? "warn" : undefined}
      title={title}
      side={side}
      testid="tm-row"
      attrs={{ "data-id": x.product_id }}
      sub={
        <span className="sub" data-testid="tm-line">
          {leftLine(x)}
        </span>
      }
    />
  );
}

// ------------------------------------------------------ money to send back

const noop = () => undefined;

const loadRefunds = () => get<{ part_refunds: PartRefund[] }>(PART_REFUNDS_PATH).then((r) => r.part_refunds.filter((x) => x.status !== "refunded"));

/** The Orders page's callout, when money is to be sent back. */
export function SendBackCallout() {
  const { can } = useAuth();
  const manage = can(MANAGE);
  const list = useLoad(() => (manage ? loadRefunds().catch(() => []) : Promise.resolve([])), [manage]);
  // Read again as the queue is: every 15 seconds, and on coming back.
  useEvery15s(manage ? list.reload : noop);
  if (!list.data?.length) return null;
  return (
    <div className="warning md-callout" role="note" data-testid="send-back-callout">
      <Link to="/orders/send-back">{sendBackLine(list.data)}</Link>
    </div>
  );
}

export function SendBackPage() {
  const { can } = useAuth();
  if (!can(MANAGE)) return <Cannot title="Money to send back" line="Only an owner or an admin can see the money to send back." />;
  return <SendBack />;
}

function SendBack() {
  const list = useLoad(loadRefunds, []);
  const [sending, setSending] = useState<PartRefund | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [notice, setNotice] = useState("");
  const data = list.data ?? [];
  const total = data.reduce((n, x) => n + x.amount_kobo, 0);
  const people = new Set(data.map((x) => x.reference)).size;
  const sent = async (x: PartRefund) => {
    setBusy(true);
    setError(undefined);
    try {
      await post(refundedPath(x.id));
      setNotice(`${naira(x.amount_kobo)} to ${x.reference}: marked sent`);
      setSending(null);
      list.reload();
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <Back />
      <PageHeader title="Money to send back" description="Items taken off paid orders whose money could not go back by itself. Send it to the customer, then mark it sent." />
      <div role="status" aria-live="polite">
        {notice && (
          <div className="notice" data-testid="sb-notice">
            {notice}
          </div>
        )}
      </div>
      <ErrorBox error={list.error ?? (sending ? undefined : error)} />
      {!list.data && !list.error && <Skeleton rows={3} label="Loading the money to send back…" />}
      {list.data && data.length === 0 && <EmptyState icon="refund">Nothing to send back.</EmptyState>}
      {data.length > 0 && (
        <>
          <section className="hero" aria-label="To send back" data-testid="sb-hero">
            <div className="hero-top">
              <span className="hero-label">To send back</span>
            </div>
            <div className="hero-amount">{naira(total)}</div>
            <p className="hero-sub">
              to {people} {people === 1 ? "customer" : "customers"}
            </p>
          </section>
          <section className="card" aria-labelledby="sb-h">
            <h2 id="sb-h">Each one</h2>
            <Items label="Money to send back">
              {data.map((x) => (
                <Row
                  key={x.id}
                  icon="refund"
                  tone={x.status === "failed" ? "danger" : "warn"}
                  title={x.name || "An item"}
                  side={<span className="item-figure">{naira(x.amount_kobo)}</span>}
                  testid="sb-row"
                  sub={
                    <span className="sub">
                      <Link to={`/storefront/orders/${encodeURIComponent(x.reference)}`}>{x.reference}</Link> · taken off {fmtTime(x.created_at)}
                      <span className="block">{sendBackWhy(x)}</span>
                    </span>
                  }
                >
                  <button type="button" disabled={busy} onClick={() => (setError(undefined), setSending(x))}>
                    Sent<span className="sr-only"> {naira(x.amount_kobo)} for {x.reference}</span>
                  </button>
                </Row>
              ))}
            </Items>
          </section>
        </>
      )}
      {sending && (
        <Modal title={`Sent ${naira(sending.amount_kobo)} back?`} onClose={() => !busy && setSending(null)} hold={busy}>
          <p>
            Only when you have sent {naira(sending.amount_kobo)} for {sending.name || "the item"} on {sending.reference} to the customer. It leaves this list.
          </p>
          <ErrorBox error={error} />
          <div className="md-actions">
            <button type="button" className="primary" disabled={busy} onClick={() => void sent(sending)}>
              Yes, I sent it
            </button>
            <button type="button" disabled={busy} onClick={() => setSending(null)}>
              Not yet
            </button>
          </div>
        </Modal>
      )}
    </>
  );
}
