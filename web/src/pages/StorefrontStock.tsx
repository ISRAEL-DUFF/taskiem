import { Split, useNew, useSplit } from "../frame";
import { dayLabel, lagosDay } from "../lib/bookings";
import { useEffect, useRef, useState, type ReactNode } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import { get, patch, post, postOnce } from "../api";
import { Icon } from "../icons";
import { toast } from "../toast";
import {
  EmptyState,
  ErrorBox,
  Field,
  Items,
  fmtTime,
  Modal,
  PageHeader,
  Row,
  Skeleton,
  useAction,
  useLoad,
} from "../ui";
import {
  PAID_HOW,
  REASON,
  SHOW,
  UNDO_SALE_BODY,
  addRequest,
  undoSalePath,
  byHowLine,
  emptySale,
  saleProblem,
  saleRequest,
  saleSub,
  saleTitle,
  saleTotal,
  unsoldSale,
  type PaidHow,
  type Sale,
  type SaleForm,
  type SalesDay,
  type UnsoldEntry,
  changeRequest,
  emptyItem,
  itemProblem,
  movePreview,
  moveProblem,
  moveRequest,
  movementMore,
  movementSub,
  movementTitle,
  quantity,
  rowCount,
  rowCounted,
  rowEdit,
  rowForm,
  rowSub,
  searchStock,
  soldAsLine,
  stockLine,
  stockList,
  worthLine,
  type Counted,
  type ItemForm,
  type MoveForm,
  type Movement,
  type MovementReason,
  type StockItem,
  type StockItemRow,
  type StockItemsView,
  type StockShow,
  type StockView,
} from "../lib/stock";
import { formatPrice } from "../lib/storefront";
import { THINGS_PATH, thingsCount, type ThingsView } from "../lib/things";
import { naira } from "../lib/invoices";
import { useAuth } from "../auth";
import { useConfirm } from "./ConfirmSheet";
import { areaOn } from "../lib/areas";
import { itemPage } from "../lib/madeDaily";
import { whenLabel } from "../lib/bookings";
import { sizesWords } from "../lib/variants";
import { CountsCard } from "./StockCounts";
import { DaysLeftCard } from "./StockDaysLeft";
import { PurchasesCard } from "./StockPurchases";
import { StorefrontTabs } from "./Storefront";

/** A shop's stock (docs/stock.md; what a business buys §4.5): what it
 * counts, each stock item with what it is sold as (or Not sold), the low
 * ones first, and every change kept as a movement. */
export function StorefrontStock() {
  const view = useLoad(() => get<StockView>("/v1/stock"), []);
  // How each product is sold (made daily, to order; out for today), for
  // those who work the orders while Orders is on.
  const { can, me } = useAuth();
  const howSold = can("storefront.manage|order.handle") && areaOn(me?.areas, "orders");
  // Who only looks (an auditor, a viewer) is offered nothing to change.
  const edits = can("table.edit");
  const v = view.data;
  const [show, setShow] = useState<StockShow>("all");
  const counted = useLoad(
    () =>
      v?.keeps_stock
        ? get<StockItemsView>(`/v1/stock/stock-items?show=${show}`)
        : Promise.resolve(null),
    [v?.keeps_stock, show],
  );
  // The low card is of everything counted, whatever the filter shows.
  const everything = useLoad(
    () =>
      v?.keeps_stock && show !== "all"
        ? get<StockItemsView>("/v1/stock/stock-items?show=all")
        : Promise.resolve(null),
    [v?.keeps_stock, show],
  );
  const all = show === "all" ? counted.data : everything.data;
  const [item, setItem] = useState("");
  const [reason, setReason] = useState<MovementReason | "">("");
  const moves = useLoad(
    () =>
      get<{ movements: Movement[] }>(
        `/v1/stock/movements?limit=50${item ? `&item=${encodeURIComponent(item)}` : ""}${reason ? `&reason=${reason}` : ""}`,
      ),
    [item, reason],
  );
  const [q, setQ] = useState("");
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<StockItemRow | null>(null);
  const [moving, setMoving] = useState<StockItemRow | null>(null);
  const [selling, setSelling] = useState<{ entry?: UnsoldEntry } | null>(null);
  const act = useAction();
  // Wide enough, what is counted is a table, and a row opens the item: beside
  // it where there is room, else as a page of its own.
  const { confirm, node: confirmNode } = useConfirm();
  const table = useMediaQuery(COLUMNS_FROM);
  const split = useSplit();
  const [params] = useSearchParams();
  const openId = params.get("item") ?? "";
  const [tick, setTick] = useState(0);
  const sales = useLoad(
    () =>
      v?.keeps_stock ? get<SalesDay>("/v1/stock/sales") : Promise.resolve(null),
    [v?.keeps_stock],
  );
  const reload = () => {
    view.reload();
    counted.reload();
    everything.reload();
    moves.reload();
    sales.reload();
    setTick((n) => n + 1);
  };
  const undoSale = async (x: Sale): Promise<boolean> => {
    if (
      !(await confirm({
        title: `Undo this sale of ${formatPrice(x.amount_kobo)}?`,
        body: UNDO_SALE_BODY,
        ok: "Undo the sale",
        cancel: "Keep it",
      }))
    )
      return false;
    return act.run(
      async () => (await post(undoSalePath(x.id), {}), reload()),
      "Sale undone, and its items are back in stock",
    );
  };
  const low = all?.items.filter((r) => r.low) ?? [];
  // What can be sold: products, not materials.
  const sellable = v?.items.filter((i) => !i.material) ?? [];
  useNew("sale", () => setSelling({}), edits && sellable.length > 0);
  // Its changes are at the foot of the page: the page goes there.
  const changes = useRef<HTMLElement>(null);
  const showHistory = (id: string) => {
    setItem(id);
    changes.current?.scrollIntoView({ block: "start" });
  };
  const named = (id: string) =>
    all?.items.find((r) => r.id === id)?.name ??
    counted.data?.items.find((r) => r.id === id)?.name ??
    "The item";
  const lowCard = (
    <section className="card" aria-labelledby="stock-low">
      <h2 id="stock-low" style={{ marginTop: 0 }}>
        Low on stock
      </h2>
      {low.length === 0 ? (
        <p className="hint">
          {all?.items.some((r) => r.low_level !== null)
            ? "Nothing is at or below its reorder level."
            : "Give your items a reorder level, and they show here when they run low."}
        </p>
      ) : (
        <Items label="Low on stock">
          {low.map((r) => (
            <Row
              key={r.id}
              letter={r.name}
              thing
              title={r.name}
              side={<span className="badge warn">{rowCount(r)}</span>}
              sub={<span className="sub">{rowSub(r)}</span>}
              testid="low-item"
            >
              {edits && (
                <button
                  type="button"
                  className="small"
                  onClick={() => setMoving(r)}
                >
                  Record stock<span className="sr-only"> of {r.name}</span>
                </button>
              )}
            </Row>
          ))}
        </Items>
      )}
    </section>
  );
  const countedCard = (
    <section className="card" aria-labelledby="stock-items">
      <h2 id="stock-items" style={{ marginTop: 0 }}>
        What you count
      </h2>
      <div className="period-bar">
        <div className="segmented" role="group" aria-label="Show">
          {(Object.keys(SHOW) as StockShow[]).map((s) => (
            <button
              key={s}
              type="button"
              aria-pressed={show === s}
              onClick={() => setShow(s)}
            >
              {SHOW[s]}
            </button>
          ))}
        </div>
        {table && (
          <label className="search row-search">
            <span className="sr-only">Search what you count</span>
            <Icon name="search" />
            <input type="search" placeholder="Item, supplier or what it is sold as" value={q} maxLength={100} onChange={(e) => setQ(e.target.value)} />
          </label>
        )}
      </div>
      <ErrorBox error={counted.error} />
      {!counted.data && !counted.error && (
        <Skeleton rows={3} label="Loading what you count…" />
      )}
      {counted.data && counted.data.items.length === 0 && (
        <EmptyState icon="tables">
          {show === "sold"
            ? "Nothing you sell is counted yet."
            : show === "not_sold"
              ? "Nothing counted that you don't sell. Fabric, thread, packaging: add them and answer No to Do you sell it?"
              : "Nothing counted yet. Add what you sell, or what you use, and how many you have."}
        </EmptyState>
      )}
      {counted.data && counted.data.items.length > 0 && (
        <>
          <p className="hint" data-testid="stock-worth">
            {worthLine(counted.data, show)}
          </p>
          {table ? (
            <StockTable rows={searchStock(stockList(counted.data.items), q)} q={q} openId={openId} howSold={howSold} />
          ) : (
            <Items label="What you count">
              {stockList(counted.data.items).map((x) =>
                x.kind === "group" ? (
                  <Row
                    key={`g-${x.id}`}
                    letter={x.name}
                    thing
                    title={x.name}
                    side={
                      <span className={`badge ${x.low ? "warn" : "ok"}`}>
                        {`${sizesWords(x.sizes)} · ${quantity(x.count)} in stock${x.low ? ` · ${x.low} low` : ""}`}
                      </span>
                    }
                    sub={
                      <span className="sub">
                        Each size and colour is counted on its own, below.
                      </span>
                    }
                    testid="stock-group"
                  >
                    {howSold && <HowSoldLink id={x.id} name={x.name} />}
                  </Row>
                ) : (
                  <Row
                    key={x.row.id}
                    letter={x.group ? undefined : x.row.name}
                    thing
                    icon={x.group ? "tables" : undefined}
                    title={x.row.name}
                    side={
                      <span
                        className={`badge ${x.row.low ? "warn" : "ok"}`}
                      >
                        {rowCount(x.row)}
                      </span>
                    }
                    sub={
                      <span className="sub">
                        <span className="block" data-testid="sold-as">
                          {x.group ? `Of ${x.group} · ` : ""}
                          {soldAsLine(x.row)}
                        </span>
                        <span className="block">{rowSub(x.row)}</span>
                      </span>
                    }
                    testid="stock-row"
                  >
                    {edits && (
                      <>
                        <button
                          type="button"
                          className="small"
                          onClick={() => setMoving(x.row)}
                        >
                          Record stock
                          <span className="sr-only"> of {x.row.name}</span>
                        </button>
                        <button
                          type="button"
                          className="small"
                          onClick={() => setEditing(x.row)}
                        >
                          Change<span className="sr-only"> {x.row.name}</span>
                        </button>
                      </>
                    )}
                    <button
                      type="button"
                      className="small"
                      onClick={() => showHistory(x.row.id)}
                    >
                      History<span className="sr-only"> of {x.row.name}</span>
                    </button>
                    {howSold &&
                      soldProducts(x.row).map((p, _, all) => (
                        <HowSoldLink key={p.product_id} id={p.product_id} name={p.name} named={all.length > 1} />
                      ))}
                  </Row>
                ),
              )}
            </Items>
          )}
        </>
      )}
    </section>
  );
  const changesCard = (
    <section className="card" aria-labelledby="stock-moves" ref={changes}>
      <div className="toolbar" style={{ marginBottom: 6 }}>
        <h2 id="stock-moves" className="grow" style={{ margin: 0 }}>
          {item ? `${named(item)}: every change` : "Every change"}
        </h2>
        <label className="sr-only" htmlFor="stock-reason">
          Why
        </label>
        <select
          id="stock-reason"
          value={reason}
          onChange={(e) =>
            setReason(e.target.value as MovementReason | "")
          }
        >
          <option value="">Every reason</option>
          {(Object.keys(REASON) as MovementReason[]).map((r) => (
            <option key={r} value={r}>
              {REASON[r]}
            </option>
          ))}
        </select>
        {item && (
          <button
            type="button"
            className="small"
            onClick={() => setItem("")}
          >
            Every item
          </button>
        )}
      </div>
      <ErrorBox error={moves.error} />
      {moves.data && moves.data.movements.length === 0 && (
        <p className="hint">No changes yet.</p>
      )}
      {table && !!moves.data?.movements.length && <ChangesTable moves={moves.data.movements} />}
      {!table && moves.data && moves.data.movements.length > 0 && (
        <Items label="Every change">
          {moves.data.movements.map((m) => (
            <Row
              key={m.id}
              letter={m.item}
              thing
              title={movementTitle(m)}
              side={<span className="badge muted">{REASON[m.reason]}</span>}
              sub={<span className="sub">{movementSub(m)}</span>}
              testid="movement"
            />
          ))}
        </Items>
      )}
    </section>
  );
  const opened = all?.items.find((r) => r.id === openId);
  const itemOpen: ReactNode = !openId ? undefined : opened ? (
    <StockItemOpen
      key={opened.id}
      row={opened}
      tick={tick}
      howSold={howSold}
      beside={split}
      onRecord={edits ? () => setMoving(opened) : undefined}
      onChange={edits ? () => setEditing(opened) : undefined}
    />
  ) : all ? (
    <EmptyState icon="tables">This item is not counted any more.</EmptyState>
  ) : (
    <Skeleton rows={4} label="Loading the item…" />
  );
  const own = !!openId && !split;
  return (
    <>
      {own ? (
        <p className="crumbs">
          <Link to="/storefront/stock">Stock</Link>
        </p>
      ) : (
        <>
      <PageHeader
        title="Stock"
        description="What you count and how many are left: what you sell, and what you use. Every change is kept, so a count can always be explained."
        actions={
          v?.keeps_stock && edits && (
            <button
              type="button"
              className="primary"
              onClick={() => setAdding(true)}
            >
              Add something to count
            </button>
          )
        }
      />
      <StorefrontTabs />
        </>
      )}
      <ErrorBox error={view.error} />
      {confirmNode}
      {!v && !view.error && <Skeleton rows={4} label="Loading your stock…" />}
      {v && !v.keeps_stock && (
        <section className="card" aria-labelledby="stock-start">
          <h2 id="stock-start" style={{ marginTop: 0 }}>
            Keep your stock here
          </h2>
          <p className="hint">
            {v.catalogue
              ? `Taskiem counts your items itself, each change with its reason. Your ${v.catalogue} table keeps what you sell and its prices.`
              : "Taskiem makes a products table for what you sell, and counts your items itself. You need no page for it."}{" "}
            On WhatsApp, send{" "}
            <strong>add 50 cartons of Indomie at 8,500</strong>.
          </p>
          {can("storefront.manage") ? (
            <div className="toolbar">
              <button
                type="button"
                className="primary"
                disabled={act.busy}
                onClick={() =>
                  void act.run(
                    async () => (await post("/v1/stock/setup"), reload()),
                    "Stock is on",
                  )
                }
              >
                Keep my stock
              </button>
            </div>
          ) : (
            <p className="hint">An owner or an admin turns it on.</p>
          )}
          {/* Beside the button that was pressed, where the person is looking. */}
          <ErrorBox error={act.error} />
        </section>
      )}
      {v?.keeps_stock && own && (
        <>
          <ErrorBox error={counted.error ?? everything.error} />
          {itemOpen}
        </>
      )}
      {v?.keeps_stock && !own && (
        <>
          <ErrorBox error={sales.error} />
          <div className="stock-desk">
            <div>
              {sales.data && (
                <SalesToday
                  day={sales.data}
                  onSell={(entry) => setSelling({ entry })}
                  canSell={edits && sellable.length > 0}
                  onUndo={can("table.edit") ? undoSale : undefined}
                  undoing={act.busy}
                />
              )}
            </div>
            {lowCard}
          </div>
          {table && <Split list={countedCard} open={itemOpen} label={opened?.name ?? "The item"} closed="/storefront/stock" at={openId} />}
          <div className="card-pairs">
            {/* How long it lasts, at the pace orders are delivered. You are
                told when something runs out with E-commerce off too, so it is
                shown then as soon as there is a pace. */}
            <DaysLeftCard quiet={!areaOn(me?.areas, "ecommerce")} />
            <PurchasesCard onChanged={reload} />
            <CountsCard items={v.items} onChanged={reload} />
            <ThingsCard />
          </div>
          {!table && countedCard}
          {changesCard}
        </>
      )}
      {adding && (
        <AddModal
          onClose={() => setAdding(false)}
          onSaved={() => {
            setAdding(false);
            reload();
          }}
        />
      )}
      {editing && (
        <ChangeModal
          row={editing}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            reload();
          }}
        />
      )}
      {selling && v && (
        <SaleModal
          items={sellable}
          entry={selling.entry}
          onClose={() => setSelling(null)}
          onSaved={() => {
            setSelling(null);
            reload();
          }}
        />
      )}
      {moving && (
        <MoveModal
          item={rowCounted(moving)}
          name={moving.name}
          onClose={() => setMoving(null)}
          onSaved={() => {
            setMoving(null);
            reload();
          }}
        />
      )}
    </>
  );
}

/** What is counted, as a table: a row opens the item by the link that names
 * it, with its history and what can be done to it. */
function StockTable({ rows, q, openId, howSold }: { rows: ReturnType<typeof stockList>; q: string; openId: string; howSold: boolean }) {
  if (rows.length === 0) return <p className="hint">Nothing you count matches “{q.trim()}”.</p>;
  return (
    <div className="row-table stock-table">
      <table>
        <caption className="sr-only">What you count</caption>
        <thead>
          <tr>
            <th scope="col">Item</th>
            <th scope="col" className="stock-sold">
              Sold as
            </th>
            <th scope="col" className="num stock-cost">
              Cost
            </th>
            <th scope="col" className="num">
              Reorder at
            </th>
            <th scope="col" className="num">
              Left
            </th>
          </tr>
        </thead>
        <tbody>
          {rows.map((x) =>
            x.kind === "group" ? (
              <tr key={`g-${x.id}`} className="stock-group-row" data-testid="stock-group">
                <th scope="rowgroup" colSpan={5}>
                  <span className="stock-group-name">{x.name}</span>{" "}
                  <span className="sub">{`${sizesWords(x.sizes)} · ${quantity(x.count)} in stock${x.low ? ` · ${x.low} low` : ""}`}</span>
                  {howSold && <HowSoldLink id={x.id} name={x.name} />}
                </th>
              </tr>
            ) : (
              <tr key={x.row.id} data-testid="stock-row" className={["open-row", x.row.id === openId ? "is-open" : "", x.group ? "is-size" : ""].filter(Boolean).join(" ")}>
                <th scope="row">
                  <span className="tx-what">
                    <span className="grow">
                      <Link to={`/storefront/stock?item=${encodeURIComponent(x.row.id)}`} className="split-row" aria-current={x.row.id === openId ? "true" : undefined}>
                        {x.row.name}
                      </Link>
                      {(x.row.category || x.row.supplier) && <span className="sub">{[x.row.category, x.row.supplier].filter(Boolean).join(" · ")}</span>}
                    </span>
                  </span>
                </th>
                <td className="stock-sold" data-testid="sold-as">
                  {soldAsLine(x.row)}
                </td>
                <td className="num stock-cost">{x.row.cost_kobo === null ? "–" : formatPrice(x.row.cost_kobo)}</td>
                <td className="num">{x.row.low_level ?? "–"}</td>
                <td className="num stock-left">
                  {x.row.low && <span className="badge warn">Low</span>} {rowCount(x.row)}
                </td>
              </tr>
            ),
          )}
        </tbody>
      </table>
    </div>
  );
}

/** Every change as a table: what, why, by how many, what the count became. */
function ChangesTable({ moves }: { moves: Movement[] }) {
  return (
    <div className="row-table changes-table">
      <table>
        <caption className="sr-only">Every change, newest first</caption>
        <thead>
          <tr>
            <th scope="col">Item</th>
            <th scope="col">Why</th>
            <th scope="col">When</th>
            <th scope="col" className="num">
              Change
            </th>
            <th scope="col" className="num">
              Count after
            </th>
          </tr>
        </thead>
        <tbody>
          {moves.map((m) => {
            const n = m.change ?? m.delta;
            const more = movementMore(m);
            return (
              <tr key={m.id} data-testid="movement">
                <th scope="row">
                  {m.item}
                  {more && <span className="sub">{more}</span>}
                </th>
                <td>{REASON[m.reason]}</td>
                <td>{whenLabel(m.done_at ?? m.created_at)}</td>
                <td className="num">{n === null || n === undefined ? "–" : n > 0 ? `+${n}` : n}</td>
                <td className="num">{m.after ?? "–"}</td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

/** One stock item: how many are left, what can be done to it, its levels,
 * and every change of its count. Beside the table, or a page of its own. */
function StockItemOpen({
  row: r,
  tick,
  howSold,
  beside,
  onRecord,
  onChange,
}: {
  row: StockItemRow;
  /** Changes when a count may have: its history is read again. */
  tick: number;
  howSold: boolean;
  beside: boolean;
  /** Not given to who only looks. */
  onRecord?: () => void;
  onChange?: () => void;
}) {
  const moves = useLoad(
    () => get<{ movements: Movement[] }>(`/v1/stock/movements?limit=50&item=${encodeURIComponent(r.id)}`),
    [r.id, tick],
  );
  const Name = beside ? "h2" : "h1";
  // Opened by an address, not from its row: the page is brought to it, as
  // the table is under the day's sales.
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (beside && !document.querySelector('.stock-table a[aria-current="true"]:focus') && window.scrollY === 0) box.current?.scrollIntoView({ block: "center" });
  }, [beside]);
  return (
    <div className="stock-open" data-testid="stock-open" ref={box}>
      <Name className="stock-open-name">{r.name}</Name>
      <p className="stock-open-count">
        {rowCount(r)} {r.low && <span className="badge warn">Low</span>}
      </p>
      <p className="hint">{soldAsLine(r)}.</p>
      <div className="toolbar">
        {onRecord && (
          <button type="button" className="primary" onClick={onRecord}>
            Record stock<span className="sr-only"> of {r.name}</span>
          </button>
        )}
        {onChange && (
          <button type="button" onClick={onChange}>
            Change<span className="sr-only"> {r.name}</span>
          </button>
        )}
        {howSold && soldProducts(r).map((p, _, all) => <HowSoldLink key={p.product_id} id={p.product_id} name={p.name} named={all.length > 1} />)}
      </div>
      <dl className="kv">
        <dt>Reorder at</dt>
        <dd>{r.low_level ?? "Not set"}</dd>
        <dt>Order up to</dt>
        <dd>{r.target_level ?? "Not set"}</dd>
        {r.low && !!r.suggest && (
          <>
            <dt>To order now</dt>
            <dd>{quantity(r.suggest, r.unit)}</dd>
          </>
        )}
        <dt>Cost</dt>
        <dd>{r.cost_kobo === null ? "Not set" : formatPrice(r.cost_kobo)}</dd>
        {r.cost_kobo !== null && (
          <>
            <dt>Worth at cost</dt>
            <dd>{formatPrice(r.value_kobo)}</dd>
          </>
        )}
        <dt>Supplier</dt>
        <dd>{r.supplier || "None"}</dd>
      </dl>
      {beside ? <h3>History</h3> : <h2>History</h2>}
      <ErrorBox error={moves.error} />
      {!moves.data && !moves.error && <Skeleton rows={2} label="Loading its history…" />}
      {moves.data?.movements.length === 0 && <p className="hint">No changes yet.</p>}
      {!!moves.data?.movements.length && (
        <Items label={`History of ${r.name}`}>
          {moves.data.movements.map((m) => (
            <Row key={m.id} icon="clock" title={movementTitle(m).slice(m.item.length + 2).replace(/^./, (c) => c.toUpperCase())} sub={<span className="sub">{movementSub(m)}</span>} testid="item-movement" />
          ))}
        </Items>
      )}
    </div>
  );
}

/** The products a counted row is sold as, each once (a size's is its
 * product's, on the product's row). */
function soldProducts(r: StockItemRow): { product_id: string; name: string }[] {
  const seen = new Set<string>();
  return r.sold_as.filter((p) => !p.variant && !seen.has(p.product_id) && !!seen.add(p.product_id));
}

/** How it is sold: the product's page under Orders, named in the link. */
function HowSoldLink({ id, name, named = false }: { id: string; name: string; named?: boolean }) {
  return (
    <Link className="button small" to={itemPage(id, name)} data-testid="stock-how-sold">
      {named ? (
        `How ${name} is sold`
      ) : (
        <>
          How it is sold<span className="sr-only"> for {name}</span>
        </>
      )}
    </Link>
  );
}

/** Today's sales (docs/stock.md "Sales"): the total in a pine card with
 * Record a sale, the terminal's sales with no items, then each sale. */
/** Things we have, from the Stock page (what a business buys §5.3): what
 * the business keeps track of rather than counts, how many and what they
 * cost, for those who may see them (table.read). */
function ThingsCard() {
  const { can } = useAuth();
  const read = can("table.read");
  const view = useLoad(
    () => (read ? get<ThingsView>(THINGS_PATH).catch(() => undefined) : Promise.resolve(undefined)),
    [read],
  );
  if (!read) return null;
  const v = view.data;
  return (
    <section className="card" aria-labelledby="stock-things" data-testid="stock-things">
      <h2 id="stock-things" style={{ marginTop: 0 }}>
        Things we have
      </h2>
      <p className="hint">
        {v
          ? v.count === 0
            ? "What you keep track of rather than count, one row each, like machines and tools. Nothing yet."
            : `${thingsCount(v.count)} you keep track of, one row each, that cost ${naira(v.total_kobo)}.`
          : "What you keep track of rather than count, one row each, like machines and tools."}
      </p>
      <div className="toolbar">
        <Link className="button small" to="/money/things">
          See Things we have
        </Link>
      </div>
    </section>
  );
}

function SalesToday({
  day,
  onSell,
  canSell,
  onUndo,
  undoing,
}: {
  day: SalesDay;
  onSell: (entry?: UnsoldEntry) => void;
  canSell: boolean;
  /** Undo a sale recorded by mistake; none for who may not. */
  onUndo?: (x: Sale) => Promise<boolean>;
  undoing: boolean;
}) {
  const by = byHowLine(day);
  const sells = useAuth().can("table.edit"); // who only looks records none
  // Another day's sales, to look at or to undo a wrong one of them.
  const today = lagosDay(Date.now());
  const [on, setOn] = useState(today);
  const other = useLoad(
    () =>
      on === today
        ? Promise.resolve(null)
        : get<SalesDay>(`/v1/stock/sales?day=${on}`),
    [on, today],
  );
  const shown = on === today ? day : other.data;
  const heading = on === today ? "Sold today" : `Sold on ${dayLabel(on)}`;
  return (
    <>
      <section
        className="hero"
        aria-label="Today's sales"
        data-testid="sales-hero"
      >
        <div className="hero-top">
          <span className="hero-label">Today's sales</span>
          {day.waiting > 0 && (
            <span className="hero-tag">{day.waiting} waiting for money</span>
          )}
        </div>
        <div className="hero-amount">{formatPrice(day.total_kobo)}</div>
        <p className="hero-sub">
          {day.count === 0
            ? "No sales recorded today."
            : `${day.count === 1 ? "1 sale" : `${day.count} sales`}${by ? ` · ${by}` : ""}`}
        </p>
        <div className="toolbar">
          {sells && (
            <button
              type="button"
              className="primary"
              disabled={!canSell}
              onClick={() => onSell()}
            >
              Record a sale
            </button>
          )}
        </div>
      </section>
      {day.unsold.length > 0 && (
        <section className="card" aria-labelledby="sales-unsold">
          <h2 id="sales-unsold" style={{ marginTop: 0 }}>
            Terminal sales with no items
          </h2>
          <p className="hint">
            Your terminal reported these, but nobody said what was sold. Say it,
            and the items come off your stock.
          </p>
          <Items label="Terminal sales with no items">
            {day.unsold.map((u) => (
              <Row
                key={u.entry_id}
                letter="₦"
                thing
                title={formatPrice(u.amount_kobo)}
                sub={
                  <span className="sub">On the terminal · {fmtTime(u.at)}</span>
                }
                testid="unsold"
              >
                {sells && (
                  <button
                    type="button"
                    className="small"
                    disabled={!canSell}
                    onClick={() => onSell(u)}
                  >
                    Say what was sold
                    <span className="sr-only">
                      {" "}
                      for {formatPrice(u.amount_kobo)}
                    </span>
                  </button>
                )}
              </Row>
            ))}
          </Items>
        </section>
      )}
      <section className="card" aria-labelledby="sales-list">
          <h2 id="sales-list" style={{ marginTop: 0 }}>
            {heading}
          </h2>
          <Field label="Day">
            <input
              type="date"
              value={on}
              max={today}
              onChange={(e) => e.target.value && setOn(e.target.value)}
            />
          </Field>
          <ErrorBox error={other.error} />
          {shown && shown.sales.length === 0 && (
            <p className="hint">
              {on === today ? "Nothing recorded yet today." : "No sale was recorded on this day."}
            </p>
          )}
          {shown && shown.sales.length > 0 && (
          <Items label={heading}>
            {shown.sales.map((x) => (
              <Row
                key={x.id}
                letter={x.lines[0]?.item ?? "₦"}
                thing
                title={saleTitle(x)}
                side={
                  <span
                    className={`badge ${x.status === "waiting" ? "warn" : "ok"}`}
                  >
                    {formatPrice(x.amount_kobo)}
                  </span>
                }
                sub={
                  <span className="sub">
                    {saleSub(x)}
                    {shown.by_voice?.[x.id] && " · by voice"}
                  </span>
                }
                testid="sale"
              >
                {onUndo && (
                  <button
                    type="button"
                    className="small"
                    disabled={undoing}
                    onClick={() => void onUndo(x).then((ok) => ok && on !== today && other.reload())}
                  >
                    Undo<span className="sr-only"> the sale {saleTitle(x)}</span>
                  </button>
                )}
                {shown.by_voice?.[x.id] && (
                  <Link to={`/voice/${shown.by_voice[x.id]}`}>
                    What was said
                    <span className="sr-only"> for {saleTitle(x)}</span>
                  </Link>
                )}
              </Row>
            ))}
          </Items>
          )}
      </section>
    </>
  );
}

/** Record a sale: the items, how many, how it was paid; or say what a
 * terminal's sale was. */
function SaleModal({
  items,
  entry,
  onClose,
  onSaved,
}: {
  items: StockItem[];
  entry?: UnsoldEntry;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [f, setF] = useState<SaleForm>(() =>
    entry ? unsoldSale(entry) : emptySale(),
  );
  const [key] = useState(() => crypto.randomUUID());
  const act = useAction();
  const set = (p: Partial<SaleForm>) => setF((x) => ({ ...x, ...p }));
  const setLine = (i: number, p: Partial<SaleForm["lines"][number]>) =>
    setF((x) => ({
      ...x,
      lines: x.lines.map((l, j) => (j === i ? { ...l, ...p } : l)),
    }));
  const problem = saleProblem(items, f);
  const total = saleTotal(items, f);
  const touched = f.lines.some((l) => l.item_id !== "");
  return (
    <Modal
      title={
        entry
          ? `What was sold for ${formatPrice(entry.amount_kobo)}`
          : "Record a sale"
      }
      onClose={onClose}
    >
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(
            async () => (
              await postOnce("/v1/stock/sales", key, saleRequest(f, entry)),
              onSaved()
            ),
            "Sale recorded",
          );
        }}
      >
        {f.lines.map((l, i) => {
          const it = items.find((x) => x.id === l.item_id);
          return (
            <fieldset key={i} className="sf-choices" data-testid="sale-line">
              <legend>{f.lines.length > 1 ? `Item ${i + 1}` : "Item"}</legend>
              <Field label="What was sold">
                <select
                  value={l.item_id}
                  onChange={(e) => setLine(i, { item_id: e.target.value })}
                >
                  <option value="">Choose an item</option>
                  {items.map((x) => (
                    <option key={x.id} value={x.id}>
                      {x.name} ({stockLine(x)})
                    </option>
                  ))}
                </select>
              </Field>
              <Field label="How many">
                <input
                  value={l.quantity}
                  inputMode="numeric"
                  onChange={(e) => setLine(i, { quantity: e.target.value })}
                />
              </Field>
              <Field
                label="Price for one (₦)"
                hint={
                  it?.price_kobo !== undefined
                    ? `Leave it empty for ${formatPrice(it.price_kobo)}.`
                    : undefined
                }
              >
                <input
                  value={l.price}
                  inputMode="decimal"
                  placeholder={
                    it?.price_kobo !== undefined
                      ? String(it.price_kobo / 100)
                      : ""
                  }
                  onChange={(e) => setLine(i, { price: e.target.value })}
                />
              </Field>
              {f.lines.length > 1 && (
                <button
                  type="button"
                  className="small"
                  onClick={() =>
                    set({ lines: f.lines.filter((_, j) => j !== i) })
                  }
                >
                  Take this item off<span className="sr-only"> {i + 1}</span>
                </button>
              )}
            </fieldset>
          );
        })}
        <div className="toolbar">
          <button
            type="button"
            className="small"
            onClick={() =>
              set({
                lines: [...f.lines, { item_id: "", quantity: "1", price: "" }],
              })
            }
          >
            Add another item
          </button>
        </div>
        {!entry && (
          <>
            <fieldset className="sf-choices">
              <legend>How it was paid</legend>
              {(Object.keys(PAID_HOW) as PaidHow[]).map((h) => (
                <label key={h} className="sf-radio">
                  <input
                    type="radio"
                    name="how"
                    checked={f.how === h}
                    onChange={() => set({ how: h })}
                  />
                  {PAID_HOW[h]}
                </label>
              ))}
            </fieldset>
            <Field
              label="Amount taken (₦)"
              hint={
                total !== null
                  ? `Leave it empty for ${formatPrice(total)}, the items' prices.`
                  : "Needed when an item has no price."
              }
            >
              <input
                value={f.amount}
                inputMode="decimal"
                onChange={(e) => set({ amount: e.target.value })}
              />
            </Field>
          </>
        )}
        <Field label="Note">
          <input
            value={f.note}
            maxLength={200}
            onChange={(e) => set({ note: e.target.value })}
          />
        </Field>
        {!entry && f.how !== "cash" && (
          <p className="hint">
            The sale waits for its money, and is matched when the{" "}
            {f.how === "pos" ? "terminal reports it" : "transfer comes in"}.
          </p>
        )}
        {problem && touched && <p className="error-text">{problem}</p>}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button
            type="submit"
            className="primary"
            disabled={act.busy || !!problem}
          >
            Record the sale
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** Add something to count (what a business buys §4.5): its name, then Do
 * you sell it? Yes makes its product too, counted by it (with a selling
 * price, when there is one); No makes a material only. */
function AddModal({
  onClose,
  onSaved,
}: {
  onClose: () => void;
  onSaved: () => void;
}) {
  const [f, setF] = useState<ItemForm>(emptyItem);
  const [sells, setSells] = useState<boolean | null>(null);
  // Selling prices are set by who manages the storefront.
  const prices = useAuth().can("storefront.manage");
  const [key] = useState(() => crypto.randomUUID());
  const act = useAction();
  const set = (p: Partial<ItemForm>) => setF((x) => ({ ...x, ...p }));
  const problem =
    itemProblem(sells ? f : { ...f, price: "" }, true) ??
    (sells === null ? "Say whether you sell it." : null);
  return (
    <Modal title="Add something to count" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (sells === null) return;
          void act.run(
            async () => (
              await postOnce("/v1/stock/items", key, addRequest(f, sells)),
              onSaved()
            ),
            sells
              ? `${f.name.trim()} added to your products`
              : `Now counting ${f.name.trim()}`,
          );
        }}
      >
        <Field label="What is it">
          <input
            value={f.name}
            maxLength={120}
            placeholder="Ankara fabric"
            onChange={(e) => set({ name: e.target.value })}
            autoFocus
            autoComplete="off"
          />
        </Field>
        <fieldset className="sf-choices">
          <legend>Do you sell it?</legend>
          <label className="sf-radio">
            <input
              type="radio"
              name="sells"
              checked={sells === true}
              onChange={() => setSells(true)}
            />
            Yes, I sell it
          </label>
          <label className="sf-radio">
            <input
              type="radio"
              name="sells"
              checked={sells === false}
              onChange={() => setSells(false)}
            />
            No, I don't
          </label>
        </fieldset>
        {sells !== null && (
          <p className="hint" data-testid="sells-hint">
            {sells
              ? "It is added to your products too, and selling it lowers its count."
              : "Only counted: it is not added to your products, and customers never see it."}
          </p>
        )}
        <Field
          label="How many you have"
          hint="Recorded as goods received, so the count is explained from the start."
        >
          <input
            value={f.quantity}
            inputMode="numeric"
            placeholder="50"
            onChange={(e) => set({ quantity: e.target.value })}
          />
        </Field>
        <Field
          label="Unit"
          hint="One word: yard, bag, carton, piece. Leave it empty to count pieces."
        >
          <input
            value={f.unit}
            maxLength={30}
            placeholder="carton"
            onChange={(e) => set({ unit: e.target.value })}
          />
        </Field>
        <Field
          label="Cost price (₦)"
          hint="What you pay for one, for the value of your stock and what you lose."
        >
          <input
            value={f.cost}
            inputMode="decimal"
            placeholder="8500"
            onChange={(e) => set({ cost: e.target.value })}
          />
        </Field>
        {sells && !prices && (
          <p className="hint">
            It is not on your page yet: an owner or an admin sets its selling
            price.
          </p>
        )}
        {sells && prices && (
          <Field
            label="Selling price (₦)"
            hint="Shown on your page once it is published. Without one, it is not shown."
          >
            <input
              value={f.price}
              inputMode="decimal"
              placeholder="9500"
              onChange={(e) => set({ price: e.target.value })}
            />
          </Field>
        )}
        <LevelFields f={f} set={set} />
        {problem && f.name !== "" && <p className="error-text">{problem}</p>}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button
            type="submit"
            className="primary"
            disabled={act.busy || !!problem}
          >
            Add it
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** Reorder at, order up to and the supplier, in the add and change forms. */
function LevelFields({
  f,
  set,
}: {
  f: ItemForm;
  set: (p: Partial<ItemForm>) => void;
}) {
  return (
    <>
      <Field
        label="Reorder at"
        hint="When the count is this or less, it is low and you are told each morning."
      >
        <input
          value={f.reorder}
          inputMode="numeric"
          placeholder="10"
          onChange={(e) => set({ reorder: e.target.value })}
        />
      </Field>
      <Field label="Order up to" hint="What to order a low one back up to.">
        <input
          value={f.target}
          inputMode="numeric"
          placeholder="50"
          onChange={(e) => set({ target: e.target.value })}
        />
      </Field>
      <Field label="Supplier" hint="One of your suppliers, by name.">
        <input
          value={f.supplier}
          maxLength={120}
          placeholder="Dangote Depot"
          onChange={(e) => set({ supplier: e.target.value })}
        />
      </Field>
    </>
  );
}

/** Change a stock item: its unit, cost, levels and supplier; its name
 * (a material's, or with its one product's); its selling price when it is
 * sold as one product, one for one. */
function ChangeModal({
  row,
  onClose,
  onSaved,
}: {
  row: StockItemRow;
  onClose: () => void;
  onSaved: () => void;
}) {
  const edit = rowEdit(row);
  // What things sell for is for who manages the storefront.
  const { can } = useAuth();
  const mayPrice = can("storefront.manage");
  const [before] = useState(() => rowForm(row));
  const [f, setF] = useState<ItemForm>(before);
  const act = useAction();
  const set = (p: Partial<ItemForm>) => setF((x) => ({ ...x, ...p }));
  const problem = itemProblem(f, false, before);
  return (
    <Modal title={`Change ${row.name}`} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            const r = await patch<{ shop_note?: string }>(
              `/v1/stock/items/${encodeURIComponent(edit.id)}`,
              changeRequest(before, f),
            );
            onSaved();
            // A price saved that the shop does not show yet: said so.
            toast(r?.shop_note || "Saved");
          }, false);
        }}
      >
        <p className="hint">{soldAsLine(row)}.</p>
        {edit.name ? (
          <Field label="Name">
            <input
              value={f.name}
              maxLength={120}
              onChange={(e) => set({ name: e.target.value })}
              autoFocus
              autoComplete="off"
            />
          </Field>
        ) : (
          <p className="hint">
            {row.group_of
              ? `Its name follows ${row.group_name || "its product"}.`
              : "Its products' names and prices are changed in Products."}
          </p>
        )}
        <Field
          label="Unit"
          hint="One word: yard, bag, carton, piece. Leave it empty to count pieces."
        >
          <input
            value={f.unit}
            maxLength={30}
            placeholder="carton"
            onChange={(e) => set({ unit: e.target.value })}
          />
        </Field>
        <Field label="Cost price (₦)" hint="What you pay for one.">
          <input
            value={f.cost}
            inputMode="decimal"
            placeholder="8500"
            onChange={(e) => set({ cost: e.target.value })}
          />
        </Field>
        {edit.price && (
          <Field
            label="Selling price (₦)"
            hint={
              mayPrice
                ? "Shown on your page once it is published. Without one, it is not shown."
                : "An owner or an admin changes what things sell for."
            }
          >
            <input
              disabled={!mayPrice}
              value={f.price}
              inputMode="decimal"
              placeholder="9500"
              onChange={(e) => set({ price: e.target.value })}
            />
          </Field>
        )}
        <LevelFields f={f} set={set} />
        <Field label="Barcode" hint="What Scan reads on it. Leave it empty for none.">
          <input
            value={f.code ?? ""}
            maxLength={64}
            autoComplete="off"
            onChange={(e) => set({ code: e.target.value })}
          />
        </Field>
        {problem && <p className="error-text">{problem}</p>}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button
            type="submit"
            className="primary"
            disabled={act.busy || !!problem}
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

/** Goods received, an adjustment with a reason, or a count. */
function MoveModal({
  item,
  name,
  onClose,
  onSaved,
}: {
  item: Counted;
  name: string;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [f, setF] = useState<MoveForm>({
    kind: "received",
    amount: "",
    off: true,
    note: "",
  });
  const [key] = useState(() => crypto.randomUUID());
  const act = useAction();
  const set = (p: Partial<MoveForm>) => setF((x) => ({ ...x, ...p }));
  const problem = moveProblem(f);
  const preview = movePreview(item, f);
  return (
    <Modal title={`Record stock of ${name}`} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(
            async () => (
              await postOnce(
                `/v1/stock/movements`,
                `${key}-${f.kind}`,
                moveRequest(item, f),
              ),
              onSaved()
            ),
            "Recorded",
          );
        }}
      >
        <p className="hint">Now: {item.stock === null ? "no count yet" : quantity(item.stock, item.unit)}.</p>
        <fieldset className="sf-choices">
          <legend>What happened</legend>
          {(
            [
              ["received", "Goods came in"],
              ["adjustment", "Some were spoilt, lost or found"],
              ["count", "I counted what is on the shelf"],
            ] as const
          ).map(([k, label]) => (
            <label key={k} className="sf-radio">
              <input
                type="radio"
                name="kind"
                checked={f.kind === k}
                onChange={() => set({ kind: k })}
              />
              {label}
            </label>
          ))}
        </fieldset>
        {f.kind === "adjustment" && (
          <fieldset className="sf-choices">
            <legend>Take off or add</legend>
            <label className="sf-radio">
              <input
                type="radio"
                name="off"
                checked={f.off}
                onChange={() => set({ off: true })}
              />
              Take them off
            </label>
            <label className="sf-radio">
              <input
                type="radio"
                name="off"
                checked={!f.off}
                onChange={() => set({ off: false })}
              />
              Add them
            </label>
          </fieldset>
        )}
        <Field label={f.kind === "count" ? "How many you counted" : "How many"}>
          <input
            value={f.amount}
            inputMode="numeric"
            placeholder={f.kind === "count" ? "12" : "5"}
            onChange={(e) => set({ amount: e.target.value })}
            autoFocus
          />
        </Field>
        <Field
          label={f.kind === "adjustment" ? "Why" : "Note"}
          hint={
            f.kind === "adjustment" ? "Spoilt, lost, found, a gift." : undefined
          }
        >
          <input
            value={f.note}
            maxLength={200}
            onChange={(e) => set({ note: e.target.value })}
          />
        </Field>
        {preview && !problem && (
          <p className="hint">The count goes from {preview}.</p>
        )}
        {problem && f.amount !== "" && <p className="error-text">{problem}</p>}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button
            type="submit"
            className="primary"
            disabled={act.busy || !!problem}
          >
            Record
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** Get started's offer (docs/stock.md): Keep my stock, to a business with
 * no items keeping stock yet, as it offers a page. */
export function StockOffer() {
  const view = useLoad(() => get<StockView>("/v1/stock"), []);
  const v = view.data;
  if (!v || (v.keeps_stock && v.items.length > 0)) return null;
  return (
    <section aria-labelledby="stock-offer">
      <h2 id="stock-offer">Keep my stock</h2>
      <ul className="checklist">
        <li data-testid="first-stock">
          <span className="list-icon">
            <Icon name="tables" />
          </span>
          <div className="grow">
            <strong>Know what is on your shelf</strong>
            <div className="hint">
              Taskiem keeps how many of each item you have, and tells you each
              morning what is low. On WhatsApp, send add 50 cartons of Indomie
              at 8,500.
            </div>
          </div>
          <Link className="button small" to="/storefront/stock">
            Keep my stock
          </Link>
        </li>
      </ul>
    </section>
  );
}
