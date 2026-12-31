// The order queue on the web (docs/spec/busy-day.md, phase 2; the drawing's
// "10 · The queue on the web"): a desk's Orders page. The stages on the
// left with what each holds (by the business's own names) and the full
// lists; in the main part, with two or more places, a Place picker (All
// places, or one, with what the stage holds at each), then one stage's
// orders, oldest first, every kind together, with chips to narrow them.
// Orders are ticked and acted on together from the selection bar, or with
// the keys in the strip under the table (on the ticked ones, else the
// current row). It reads again every 30 seconds, keeping the ticks.
import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { ApiError, get, post } from "../api";
import { useAuth } from "../auth";
import {
  FILTER_CHIPS,
  PAGE,
  batchKey,
  batchNotice,
  keepSelection,
  keyTargets,
  landingStage,
  moveCursor,
  nextMoves,
  openPath,
  paymentTone,
  paymentWords,
  queueKey,
  queuePath,
  rowTags,
  selectionWords,
  stageActions,
  stageHead,
  takenWords,
  toggleFilter,
  waitingWords,
  wholeNaira,
  type BatchAction,
  type BatchResult,
  type OrdersToday,
  type Place,
  type QueueFilter,
  type QueuePage,
  type QueueRow,
  type QueueTab,
  type Stage,
} from "../lib/orderQueue";
import { queuePlaceOptions, rowPlace } from "../lib/orderPlaces";
import { SETTINGS_PATH, emptyStageWords, someAutoAccept, type OrderSettingsView } from "../lib/orderSettings";
import { SendBackCallout } from "./MadeDaily";
import { EmptyState, ErrorBox, Field, Modal, PageHeader, Skeleton, useLiveRefresh, useLoad } from "../ui";

/** Who may work the orders (the queue's own permission). */
export const ORDERS = "storefront.manage|order.handle";

/** A batch as sent: kept with its key so Try again sends the same. */
interface Sent {
  action: BatchAction;
  references: string[];
  key: string;
  note?: string;
  moveName?: string;
}

/** The queue, one stage at a time. `views`: the switch to the board, on a
 * window with room for one. */
export function Queue({ views }: { views?: ReactNode }) {
  const navigate = useNavigate();
  const [params, setParams] = useSearchParams();
  const stage = (params.get("stage") as Stage | null) ?? null;
  const place = params.get("place") ?? "";
  // "1 needs a rider" on the chat's bar: those orders, of every stage.
  const needsRider = params.get("needs") === "rider";
  const [filter, setFilter] = useState<QueueFilter>({});
  const [rows, setRows] = useState<QueueRow[] | undefined>();
  const [tabs, setTabs] = useState<QueueTab[]>([]);
  const [cursorAt, setCursorAt] = useState<string | undefined>();
  const [error, setError] = useState<unknown>();
  const [missing, setMissing] = useState(false);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [cursor, setCursor] = useState(0);
  const [notice, setNotice] = useState("");
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState<{ sent: Sent; error: unknown } | null>(null);
  const [declining, setDeclining] = useState<string[] | null>(null);
  const [more, setMore] = useState(false);
  const [now, setNow] = useState(() => Date.now());
  const seq = useRef(0);
  const loaded = useRef(0);

  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 30_000);
    return () => clearInterval(t);
  }, []);

  const setStage = useCallback(
    (s: Stage, replace = false) => {
      const next = new URLSearchParams(params);
      next.set("stage", s);
      next.delete("needs");
      setParams(next, { replace });
    },
    [params, setParams],
  );

  // The first page of the stage (or as many as were shown, on a reread).
  const load = useCallback(
    async (fresh: boolean) => {
      const n = ++seq.current;
      const limit = fresh ? PAGE : Math.min(200, Math.max(PAGE, Math.ceil(loaded.current / PAGE) * PAGE));
      try {
        let page = await get<QueuePage>(queuePath({ stage: stage ?? undefined, place, ...filter, limit, needsRider }));
        if (n !== seq.current) return;
        // No stage chosen: land where the work is.
        if (!stage && !needsRider) {
          const land = landingStage(page.tabs);
          if (land !== page.stage) {
            page = await get<QueuePage>(queuePath({ stage: land, place, ...filter, limit }));
            if (n !== seq.current) return;
          }
          setStage(land, true);
        }
        loaded.current = page.orders.length;
        setRows(page.orders);
        setTabs(page.tabs);
        setCursorAt(page.next_cursor);
        setError(undefined);
        setMissing(false);
        setSelected((s) => (fresh ? new Set() : keepSelection(s, page.orders)));
        setCursor((c) => (fresh ? 0 : moveCursor(c, 0, page.orders.length)));
      } catch (e) {
        if (n !== seq.current) return;
        if (e instanceof ApiError && e.status === 404) setMissing(true);
        else setError(e);
      }
    },
    [stage, place, filter, needsRider, setStage],
  );

  useEffect(() => {
    void load(true);
    // The stage, the place and the chips start the list again.
  }, [stage, place, filter, needsRider]);

  const reread = useCallback(() => void load(false), [load]);
  useLiveRefresh(reread);

  const showMore = async () => {
    if (!cursorAt || (!stage && !needsRider)) return;
    setMore(true);
    const n = seq.current;
    try {
      const page = await get<QueuePage>(queuePath({ stage: stage ?? undefined, place, ...filter, cursor: cursorAt, limit: PAGE, needsRider }));
      if (n !== seq.current) return;
      setRows((r) => {
        const have = new Set((r ?? []).map((x) => x.reference));
        const all = [...(r ?? []), ...page.orders.filter((x) => !have.has(x.reference))];
        loaded.current = all.length;
        return all;
      });
      setTabs(page.tabs);
      setCursorAt(page.next_cursor);
    } catch (e) {
      setError(e);
    } finally {
      setMore(false);
    }
  };

  // The places, when the business has more than one, with what the stage
  // holds at each (in the Place picker).
  // One place's day when a place is chosen (the places are listed either way).
  const today = useLoad(() => get<OrdersToday>(`/v1/orders/today${place ? `?place=${encodeURIComponent(place)}` : ""}`).catch(() => null), [place]);
  // Whether some place accepts by itself, for To accept's empty line.
  const settings = useLoad(() => get<OrderSettingsView>(SETTINGS_PATH).catch(() => null), []);
  const autoAccept = someAutoAccept(settings.data?.places);
  const all = today.data?.places ?? [];
  const places: Place[] = all.length > 1 ? all : [];
  const [placeCounts, setPlaceCounts] = useState<Record<string, number>>({});
  // The picker: All places and each (with what this stage holds there),
  // with two or more.
  const placeOptions = queuePlaceOptions(places, placeCounts);
  useEffect(() => {
    if (!stage || places.length === 0) return;
    let live = true;
    void Promise.all(
      places.map((p) =>
        get<QueuePage>(queuePath({ stage, place: p.id, limit: 1 }))
          .then((q) => [p.id, q.tabs.find((t) => t.stage === stage)?.orders ?? 0] as const)
          .catch(() => [p.id, -1] as const),
      ),
    ).then((list) => live && setPlaceCounts(Object.fromEntries(list.filter(([, c]) => c >= 0))));
    return () => {
      live = false;
    };
    // Read again when the list is.
  }, [stage, places.length, tabs]);

  // Whether a batch is on its way now, read when a key is pressed (the
  // state of the render that made the listener may be old: R sends each
  // stage's orders in turn).
  const sending = useRef(false);
  const send = async (s: Sent) => {
    sending.current = true;
    setBusy(true);
    setFailed(null);
    try {
      const res = await post<BatchResult>("/v1/orders/batch", {
        action: s.action,
        references: s.references,
        key: s.key,
        ...(s.note ? { note: s.note } : {}),
      });
      setNotice(batchNotice(res, s.moveName));
      const moved = new Set(res.moved);
      if (s.action !== "take" && s.action !== "let_go") setSelected((sel) => new Set([...sel].filter((x) => !moved.has(x))));
      await load(false);
    } catch (e) {
      setFailed({ sent: s, error: e });
    } finally {
      sending.current = false;
      setBusy(false);
    }
  };
  const act = (action: BatchAction, references: string[], extra: { note?: string; moveName?: string } = {}) =>
    references.length > 0 && !sending.current ? send({ action, references, key: batchKey(), ...extra }) : Promise.resolve();

  const list = rows ?? [];
  const chosen = list.filter((r) => selected.has(r.reference));
  const tab = tabs.find((t) => t.stage === stage);

  // The keys, read through a ref so the listener stays put.
  const state = useRef({ list, selected, cursor, stage, busy });
  state.current = { list, selected, cursor, stage, busy };
  const actRef = useRef(act);
  actRef.current = act;
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.defaultPrevented || document.querySelector(".modal-backdrop")) return;
      const k = queueKey({ key: e.key, ctrlKey: e.ctrlKey, altKey: e.altKey, metaKey: e.metaKey, target: e.target as HTMLElement | null });
      if (!k) return;
      const { list, selected, cursor, stage } = state.current;
      if (list.length === 0) return;
      const targets = keyTargets(list, selected, cursor);
      e.preventDefault();
      switch (k) {
        case "up":
        case "down": {
          const c = moveCursor(cursor, k === "up" ? -1 : 1, list.length);
          setCursor(c);
          document.querySelector(`[data-row="${c}"]`)?.scrollIntoView?.({ block: "nearest" });
          return;
        }
        case "select": {
          const r = list[cursor];
          if (r) setSelected((s) => toggled(s, r.reference));
          return;
        }
        case "accept":
          if (stage === "to_accept") void actRef.current("accept", targets.map((r) => r.reference));
          return;
        case "decline":
          if (stage === "to_accept" && targets.length > 0) setDeclining(targets.map((r) => r.reference));
          return;
        case "ready":
          void (async () => {
            for (const m of nextMoves(targets)) await actRef.current(m.action, m.references, { moveName: m.name });
          })();
          return;
        case "take": {
          const mine = targets.length > 0 && targets.every((r) => r.taken?.mine);
          void actRef.current(mine ? "let_go" : "take", targets.map((r) => r.reference));
          return;
        }
        case "open": {
          const r = list[cursor];
          if (r) navigate(openPath(r));
          return;
        }
      }
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [navigate]);

  const allTicked = list.length > 0 && list.every((r) => selected.has(r.reference));
  const choosePlace = (id: string) => {
    const next = new URLSearchParams(params);
    if (id && id !== place) next.set("place", id);
    else next.delete("place");
    setParams(next);
  };

  return (
    <>
      <OrdersHeader toMake={today.data?.to_make} views={views} />
      <SendBackCallout />
      <div className="oq">
        <aside className="oq-side" aria-label="Order stages">
          <nav aria-label="Stages">
            <ul className="oq-stages">
              {tabs.map((t) => (
                <li key={t.stage}>
                  <button
                    type="button"
                    aria-pressed={t.stage === stage}
                    onClick={(e) => {
                      letGoOfKeys(e);
                      setStage(t.stage);
                    }}
                    data-testid="queue-tab"
                    data-stage={t.stage}
                  >
                    <span className="grow">{t.name}</span>
                    <span className="oq-count">{t.orders}</span>
                  </button>
                </li>
              ))}
            </ul>
          </nav>
          <OrdersLinks needRider={today.data?.need_rider} />
        </aside>

        <section className="oq-main" aria-labelledby="oq-head" aria-busy={busy} data-testid="queue-main">
          <h2 id="oq-head" className="oq-head" data-testid="queue-head">
            {needsRider ? "Needs a rider" : tab ? stageHead(tab.name, tab.orders) : "Orders"}
          </h2>
          <OrdersNarrow options={placeOptions} place={place} onPlace={choosePlace} filter={filter} onFilter={setFilter} />

          <div role="status" aria-live="polite">
            {notice && (
              <div className="notice" data-testid="queue-notice">
                {notice}
              </div>
            )}
          </div>
          {failed && (
            <div data-testid="queue-failed">
              <ErrorBox error={failed.error} />
              <button type="button" disabled={busy} onClick={() => void send(failed.sent)}>
                Try again
              </button>
            </div>
          )}

          {chosen.length > 0 && (stage || needsRider) && (
            <div className="oq-bar" role="region" aria-label="Selected orders" data-testid="queue-bar">
              <span className="grow" data-testid="queue-selected">
                {selectionWords(chosen)}
              </span>
              <button type="button" className="link" onClick={() => setSelected(new Set())}>
                Clear
              </button>
              {stageActions(needsRider ? "ready" : (stage ?? "to_accept"), chosen, tabs).map((a) => (
                <button
                  key={a.label}
                  type="button"
                  className={a.kind}
                  disabled={busy}
                  onClick={() =>
                    a.action === "decline"
                      ? setDeclining(a.references)
                      : void act(a.action, a.references, { moveName: tabs.find((t) => t.stage === a.action)?.name })
                  }
                >
                  {a.label}
                </button>
              ))}
            </div>
          )}

          <ErrorBox error={error} />
          {missing && <EmptyState icon="orders">This Taskiem does not take orders yet.</EmptyState>}
          {!missing && rows === undefined && !error && <Skeleton rows={6} label="Loading the orders…" />}
          {rows && rows.length === 0 && (
            <EmptyState icon="orders">{needsRider ? "No order needs a rider now." : emptyStageWords(stage ?? undefined, tab?.name, autoAccept)}</EmptyState>
          )}
          {rows && rows.length > 0 && (
            <table className="cards oq-table" data-testid="queue">
              <thead>
                <tr>
                  <th className="oq-tick">
                    <input
                      type="checkbox"
                      aria-label="Select all shown"
                      checked={allTicked}
                      onChange={() => setSelected(allTicked ? new Set() : new Set(list.map((r) => r.reference)))}
                    />
                  </th>
                  <th>Order</th>
                  <th>Customer</th>
                  <th>Items</th>
                  <th>Payment</th>
                  <th className="num">Amount</th>
                  <th>Waiting</th>
                  <th>
                    <span className="sr-only">Who and notes</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {rows.map((r, i) => (
                  <tr
                    key={r.reference}
                    className={i === cursor ? "current" : undefined}
                    aria-current={i === cursor ? "true" : undefined}
                    data-row={i}
                    data-testid="queue-row"
                    data-reference={r.reference}
                    onClick={() => setCursor(i)}
                  >
                    <td className="oq-tick">
                      <input
                        type="checkbox"
                        aria-label={`Select ${r.reference}`}
                        checked={selected.has(r.reference)}
                        onChange={() => setSelected((s) => toggled(s, r.reference))}
                      />
                    </td>
                    <td className="primary" data-label="Order">
                      <Link to={openPath(r)}>{r.reference}</Link>
                      {rowPlace(r.place_id, place, places) && (
                        <span className="oq-row-place" data-testid="queue-row-place">
                          {rowPlace(r.place_id, place, places)}
                        </span>
                      )}
                    </td>
                    <td data-label="Customer">{r.who || "—"}</td>
                    <td data-label="Items" className="oq-items">
                      {r.items}
                    </td>
                    <td data-label="Payment">
                      <span className={`badge sf-status ${paymentTone(r.payment)}`}>{paymentWords(r.payment)}</span>
                    </td>
                    <td data-label="Amount" className="num">
                      {wholeNaira(r.total_kobo)}
                    </td>
                    <td data-label="Waiting" className="oq-wait">
                      {waitingWords(r.created_at, now)}
                    </td>
                    <td className="oq-tags">
                      {rowTags(r).length > 0 && (
                        <span className="oq-tags-in">
                          {rowTags(r).map((t) => (
                            <span key={t.label} className={`badge sf-status ${t.tone}`}>
                              {t.label}
                            </span>
                          ))}
                        </span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
          {cursorAt && rows && rows.length > 0 && (
            <p className="oq-more">
              <button type="button" disabled={more} onClick={() => void showMore()}>
                Show more
              </button>
            </p>
          )}
          <p className="oq-keys kbd-only" data-testid="queue-keys">
            <span>
              <kbd>↑</kbd> <kbd>↓</kbd> move
            </span>
            <span>
              <kbd>X</kbd> select
            </span>
            <span>
              <kbd>A</kbd> accept
            </span>
            <span>
              <kbd>D</kbd> decline
            </span>
            <span>
              <kbd>R</kbd> ready
            </span>
            <span>
              <kbd>T</kbd> I'm on it
            </span>
            <span>
              <kbd>Enter</kbd> open
            </span>
          </p>
        </section>
      </div>
      {declining && (
        <Decline
          count={declining.length}
          onCancel={() => setDeclining(null)}
          onDecline={(note) => {
            const refs = declining;
            setDeclining(null);
            void act("decline", refs, { note });
          }}
        />
      )}
    </>
  );
}

function toggled(s: Set<string>, ref: string): Set<string> {
  const n = new Set(s);
  if (n.has(ref)) n.delete(ref);
  else n.add(ref);
  return n;
}

/** The page's title: the board or the list, and what is to be made today. */
export function OrdersHeader({ toMake, views }: { toMake?: boolean; views?: ReactNode }) {
  return (
    <PageHeader
      title="Orders"
      actions={
        // To make today, only for a business with items made daily or to order.
        (toMake || views) && (
          <>
            {toMake && (
              <Link className="button" to="/orders/to-make" data-testid="to-make-link">
                To make today
              </Link>
            )}
            {views}
          </>
        )
      }
    />
  );
}

/** The full lists, and how orders are worked. */
export function OrdersLinks({ children, needRider = 0 }: { children?: ReactNode; /** Paid deliveries nobody carries yet. */ needRider?: number }) {
  const { can } = useAuth();
  return (
    <p className="oq-links">
      {children}
      {needRider > 0 && (
        <Link to="/orders?needs=rider" data-testid="orders-need-rider">
          Needs a rider ({needRider})
        </Link>
      )}
      <Link to="/storefront/orders">All customer orders</Link>
      <Link to="/trade-orders">All linked orders</Link>
      {can("storefront.manage") && <Link to="/orders/settings">Settings</Link>}
    </p>
  );
}

/** After a press with the mouse or a finger the control lets go of the keys,
 * so the arrows and Enter work the list; one reached by Tab keeps them. */
const letGoOfKeys = (e: { detail: number; currentTarget: HTMLElement }) => {
  if (e.detail > 0) e.currentTarget.blur();
};

/** One place or all, and the chips that narrow the orders shown. */
export function OrdersNarrow({ options, place, onPlace, filter, onFilter }: {
  options: { value: string; label: string }[];
  place: string;
  onPlace: (id: string) => void;
  filter: QueueFilter;
  onFilter: (next: (f: QueueFilter) => QueueFilter) => void;
}) {
  // The Place list opened with the mouse, not with the keys.
  const pointed = useRef(false);
  return (
    <>
      {options.length > 0 && (
        <label className="oq-place" data-testid="queue-place-pick">
          <span>Place:</span>
          <select value={options.some((o) => o.value === place) ? place : ""} 
            onPointerDown={() => (pointed.current = true)}
            onKeyDown={() => (pointed.current = false)}
            onChange={(e) => {
              if (pointed.current) e.currentTarget.blur();
              onPlace(e.target.value);
            }}
          >
            {options.map((o) => (
              <option key={o.value || "all"} value={o.value}>
                {o.label}
              </option>
            ))}
          </select>
        </label>
      )}
      <div className="oq-chips" role="group" aria-label="Show only">
        {FILTER_CHIPS.map((c) => (
          <button key={c.label} type="button" aria-pressed={filter[c.key] === c.value} onClick={(e) => {
              letGoOfKeys(e);
              onFilter((f) => toggleFilter(f, c.key, c.value));
            }}
          >
            {c.label}
          </button>
        ))}
      </div>
    </>
  );
}

/** Decline asks first, with a reason the customer is sent if one is given. */
export function Decline({ count, onCancel, onDecline }: { count: number; onCancel: () => void; onDecline: (note: string) => void }) {
  const [note, setNote] = useState("");
  const what = count === 1 ? "this order" : `these ${count} orders`;
  return (
    <Modal title={`Decline ${what}?`} onClose={onCancel}>
      <p>The customer is told. This cannot be undone.</p>
      <Field label="Why (if you want to say)" hint="Kept with the order for your team. The customer is told it is declined, not why.">
        <textarea rows={2} maxLength={500} value={note} onChange={(e) => setNote(e.target.value)} />
      </Field>
      <div className="row-actions">
        <button type="button" autoFocus onClick={onCancel}>
          Cancel
        </button>
        <button type="button" className="danger" onClick={() => onDecline(note.trim())}>
          {count === 1 ? "Decline" : `Decline ${count}`}
        </button>
      </div>
    </Modal>
  );
}

/** I'm on it and Let go, on an open order's own page: one person works an
 * order at a time. The page does not say who is on it, so it starts at
 * I'm on it and says what the server answers. */
/** Who is on an order, as its page's data says (`taken`). */
export type OnItNow = { user_id: string; name: string; mine: boolean; since: string };

/** What the box says of who is on the order, as its page's data says. */
function onItWords(taken?: OnItNow): string {
  if (!taken) return "";
  if (taken.mine) return "You are on it.";
  return `${taken.name.split(" ")[0] || "Someone else"} is on it.`;
}

export function OnIt({ reference, taken }: { reference: string; taken?: OnItNow }) {
  const [mine, setMine] = useState(taken?.mine ?? false);
  const [words, setWords] = useState(onItWords(taken));
  // The page read the order again (a refresh, someone else took it or
  // let go): its word wins over what the box last said.
  const seen = `${taken?.user_id ?? ""}|${taken?.mine ?? ""}|${taken?.since ?? ""}`;
  useEffect(() => {
    setMine(taken?.mine ?? false);
    setWords(onItWords(taken));
    // seen is taken's identity: read again only when it changes.
  }, [seen]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const path = `/v1/orders/${encodeURIComponent(reference)}`;
  const run = async (take: boolean) => {
    setBusy(true);
    setError(undefined);
    try {
      await post(`${path}/${take ? "take" : "let-go"}`);
      setMine(take);
      setWords(take ? "You are on it." : "You let it go; anyone may take it.");
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) setWords(takenWords(e.body, e.message));
      else setError(e);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="oq-onit" data-testid="on-it">
      <div className="toolbar">
        {mine ? (
          <button type="button" disabled={busy} onClick={() => void run(false)}>
            Let go
          </button>
        ) : (
          <button type="button" disabled={busy} onClick={() => void run(true)}>
            I'm on it
          </button>
        )}
        <span className="hint" role="status" data-testid="on-it-words">
          {words}
        </span>
      </div>
      <ErrorBox error={error} />
    </div>
  );
}
