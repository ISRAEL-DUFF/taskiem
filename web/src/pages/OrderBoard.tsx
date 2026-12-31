// Orders on a wide window (docs/spec/web-desktop-redesign.md, phase 2): a
// column for each stage the business uses, each order a card with its next
// step as one button, and the open one beside the board, on an address of
// its own. List is the queue (OrderQueue.tsx); a narrower window has only
// that. It reads again every 30 seconds, as the queue does.
import { useCallback, useEffect, useRef, useState, type KeyboardEvent as ReactKeyboardEvent, type ReactNode } from "react";
import { Link, Navigate, useNavigate, useSearchParams } from "react-router-dom";
import { ApiError, get, post } from "../api";
import { useAuth } from "../auth";
import { Split, useSplit } from "../frame";
import { faceClass, faceLetters } from "../lib/face";
import { boardMove, boardPath, boardStages, columnPath, endedStages, isOpenOrder, keepView, keptView, nextStep, openOrder, ownPage, viewFor, type OpenOrder, type OrdersView } from "../lib/orderBoard";
import { batchKey, batchNotice, paymentTone, paymentWords, rowTags, waitingWords, wholeNaira, type BatchAction, type BatchResult, type OrdersToday, type QueueFilter, type QueuePage, type QueueRow, type QueueTab, type Stage } from "../lib/orderQueue";
import { queuePlaceOptions, rowPlace } from "../lib/orderPlaces";
import { EmptyState, ErrorBox, PageHeader, Skeleton, useLiveRefresh, useLoad } from "../ui";
import { SendBackCallout } from "./MadeDaily";
import { Decline, ORDERS, OrdersHeader, OrdersLinks, OrdersNarrow, Queue } from "./OrderQueue";
import { StorefrontOrder } from "./StorefrontOrders";
import { TradeOrderPage } from "./TradeOrders";

/** /orders: the board, or the queue as a list. */
export function OrdersPage() {
  const { can } = useAuth();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const wide = useSplit();
  const [kept, setKept] = useState(keptView);
  if (!can(ORDERS))
    return (
      <>
        <PageHeader title="Orders" />
        <p className="hint">You cannot work the orders here. Ask an owner or a manager for the access.</p>
      </>
    );
  const open = openOrder(params);
  // Opened beside the board, on a window with no room for it now.
  if (open && !wide) return <Navigate replace to={ownPage(open)} />;
  const view = viewFor(params, kept, wide);
  const choose = (v: OrdersView) => {
    if (v === view) return;
    keepView(v);
    setKept(v);
    navigate(boardPath(params.get("place") ?? ""));
  };
  const views = wide ? (
    <div className="view-switch" role="group" aria-label="Show orders as">
      {(["board", "list"] as const).map((v) => (
        <button key={v} type="button" aria-pressed={view === v} onClick={() => choose(v)}>
          {v === "board" ? "Board" : "List"}
        </button>
      ))}
    </div>
  ) : undefined;
  return view === "board" ? <Board open={open} views={views} /> : <Queue views={views} />;
}

interface Column {
  tab: QueueTab;
  rows: QueueRow[];
  more: boolean;
}

/** A press on its way or refused, kept with its key: Try again sends the same. */
interface Sent {
  action: BatchAction;
  reference: string;
  key: string;
  label: string;
  note?: string;
}

function Board({ open, views }: { open: OpenOrder | null; views?: ReactNode }) {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const place = params.get("place") ?? "";
  const [filter, setFilter] = useState<QueueFilter>({});
  const [columns, setColumns] = useState<Column[]>();
  const [ended, setEnded] = useState<QueueTab[]>([]);
  const [error, setError] = useState<unknown>();
  const [missing, setMissing] = useState(false);
  const [notice, setNotice] = useState("");
  const [failed, setFailed] = useState<{ sent: Sent; error: unknown } | null>(null);
  const [busy, setBusy] = useState("");
  const [declining, setDeclining] = useState("");
  const [now, setNow] = useState(() => Date.now());
  const box = useRef<HTMLDivElement>(null);
  const seq = useRef(0);

  const load = useCallback(async () => {
    const n = ++seq.current;
    try {
      // To accept first: it says which stages the business uses, and how
      // many each holds.
      const first = await get<QueuePage>(columnPath("to_accept", place, filter));
      const tabs = boardStages(first.tabs);
      const pages = await Promise.all(tabs.map((t) => (t.stage === "to_accept" ? first : get<QueuePage>(columnPath(t.stage, place, filter)))));
      if (n !== seq.current) return;
      setColumns(tabs.map((tab, i) => ({ tab, rows: pages[i]?.orders ?? [], more: !!pages[i]?.next_cursor })));
      setEnded(endedStages(first.tabs));
      setNow(Date.now());
      setError(undefined);
      setMissing(false);
    } catch (e) {
      if (n !== seq.current) return;
      if (e instanceof ApiError && e.status === 404) setMissing(true);
      else setError(e);
    }
  }, [place, filter]);
  useEffect(() => void load(), [load]);
  const reread = useCallback(() => void load(), [load]);
  useLiveRefresh(reread);

  const today = useLoad(() => get<OrdersToday>(`/v1/orders/today${place ? `?place=${encodeURIComponent(place)}` : ""}`).catch(() => null), [place]);
  const places = (today.data?.places?.length ?? 0) > 1 ? (today.data?.places ?? []) : [];

  // The open order reads itself again after a press on the board.
  const [moved, setMoved] = useState(0);
  // The order pressed, until its card is drawn where it went: a reader on
  // the keyboard goes with it.
  const follow = useRef("");
  const sending = useRef(false);
  const send = async (s: Sent) => {
    if (sending.current) return;
    sending.current = true;
    setBusy(s.reference);
    setFailed(null);
    if (box.current?.contains(document.activeElement)) follow.current = s.reference;
    try {
      const res = await post<BatchResult>("/v1/orders/batch", { action: s.action, references: [s.reference], key: s.key, ...(s.note ? { note: s.note } : {}) });
      setNotice(`${s.reference}: ${batchNotice(res, s.label)}`);
      await load();
      setMoved((x) => x + 1);
    } catch (e) {
      follow.current = "";
      setFailed({ sent: s, error: e });
    } finally {
      sending.current = false;
      setBusy("");
    }
  };
  const act = (r: QueueRow, action: BatchAction, note?: string) => void send({ action, reference: r.reference, key: batchKey(), label: r.next_name ?? "", ...(note ? { note } : {}) });
  useEffect(() => {
    if (busy || !follow.current) return;
    const ref = follow.current;
    follow.current = "";
    if (document.activeElement && document.activeElement !== document.body) return;
    box.current?.querySelector<HTMLElement>(`[data-reference="${CSS.escape(ref)}"] a`)?.focus();
  }, [busy, columns]);

  const rows = columns?.flatMap((c) => c.rows) ?? [];
  const current = rows.find((r) => isOpenOrder(r, open));
  const at = open ? `${open.linked ? "linked" : "order"} ${open.at}` : "";
  // The open one's card in sight, however it was opened.
  useEffect(() => {
    if (current) box.current?.querySelector('.split-row[aria-current="true"]')?.scrollIntoView?.({ block: "nearest", inline: "nearest" });
  }, [at, !current]);

  const arrows = (e: ReactKeyboardEvent) => {
    const card = (e.target as HTMLElement).closest<HTMLElement>("[data-at]");
    if (!card || !columns || e.altKey || e.ctrlKey || e.metaKey) return;
    const [col = 0, row = 0] = (card.dataset.at ?? "").split("/").map(Number);
    const to = boardMove(columns.map((c) => c.rows.length), { col, row }, e.key);
    if (!to) return;
    e.preventDefault();
    box.current?.querySelector<HTMLElement>(`[data-at="${to.col}/${to.row}"] a`)?.focus();
  };

  const declined = rows.find((r) => r.reference === declining);
  const board = (
    <>
      <OrdersHeader toMake={today.data?.to_make} views={views} />
      <SendBackCallout />
      <div className="board-bar">
        <OrdersNarrow options={queuePlaceOptions(places)} place={place} onPlace={(id) => navigate(boardPath(id))} filter={filter} onFilter={setFilter} />
        <OrdersLinks needRider={today.data?.need_rider}>
          {ended.map((t) => (
            <Link key={t.stage} to={`/orders?stage=${t.stage}${place ? `&place=${encodeURIComponent(place)}` : ""}`}>
              {t.name} {t.orders}
            </Link>
          ))}
        </OrdersLinks>
      </div>
      <div role="status" aria-live="polite">
        {notice && (
          <div className="notice" data-testid="board-notice">
            {notice}
          </div>
        )}
      </div>
      {failed && (
        <div data-testid="board-failed">
          <ErrorBox error={failed.error} />
          <button type="button" disabled={!!busy} onClick={() => void send(failed.sent)}>
            Try again
          </button>
        </div>
      )}
      <ErrorBox error={error} />
      {missing && <EmptyState icon="orders">This Taskiem does not take orders yet.</EmptyState>}
      {!missing && !columns && !error && <Skeleton rows={6} label="Loading the orders…" />}
      {columns && (
        <div className="board" ref={box} onKeyDown={arrows} data-testid="board">
          {columns.map((c, col) => (
            <section key={c.tab.stage} className="board-col" aria-labelledby={`board-${c.tab.stage}`} data-testid="board-col" data-stage={c.tab.stage}>
              <h2 id={`board-${c.tab.stage}`}>
                {c.tab.name} <span className="board-count">{c.tab.orders}</span>
              </h2>
              {c.rows.length === 0 ? (
                <p className="board-none">{emptyWords(c.tab.stage, filter)}</p>
              ) : (
                <ul>
                  {c.rows.map((r, i) => (
                    <Card
                      key={r.reference}
                      r={r}
                      at={`${col}/${i}`}
                      to={boardPath(place, r)}
                      open={isOpenOrder(r, open)}
                      now={now}
                      where={rowPlace(r.place_id, place, places)}
                      busy={busy === r.reference}
                      onStep={(a) => act(r, a)}
                    />
                  ))}
                </ul>
              )}
              {c.more && (
                <Link className="board-more" to={`/orders?stage=${c.tab.stage}${place ? `&place=${encodeURIComponent(place)}` : ""}`}>
                  See all in the list
                </Link>
              )}
            </section>
          ))}
        </div>
      )}
      {declined && (
        <Decline
          count={1}
          onCancel={() => setDeclining("")}
          onDecline={(note) => {
            setDeclining("");
            act(declined, "decline", note);
          }}
        />
      )}
    </>
  );
  // A linked business's order asks to be accepted, changed or declined on
  // its own page; a customer's is answered here, as in the list.
  const answer = current && !current.linked && current.stage === "to_accept" && (
    <div className="board-answer" data-testid="board-answer">
      <button type="button" className="primary" disabled={!!busy} onClick={() => act(current, "accept")}>
        Accept
      </button>
      <button type="button" className="danger" disabled={!!busy} onClick={() => setDeclining(current.reference)}>
        Decline
      </button>
    </div>
  );
  return (
    <Split
      className="board-split"
      list={board}
      open={
        open &&
        (open.linked ? (
          <TradeOrderPage key={at} id={open.at} moved={moved} onChanged={reread} />
        ) : (
          <StorefrontOrder key={at} of={open.at} moved={moved} onChanged={reread} answer={answer || undefined} />
        ))
      }
      label="The open order"
      closed={boardPath(place)}
      at={at}
    />
  );
}

const emptyWords = (stage: Stage, f: QueueFilter) => (f.kind || f.payment ? "None of these." : stage === "to_accept" ? "Nothing to accept." : "Nothing here.");

function Card({ r, at, to, open, now, where, busy, onStep }: { r: QueueRow; at: string; to: string; open: boolean; now: number; where?: string; busy: boolean; onStep: (a: BatchAction) => void }) {
  const step = nextStep(r);
  const tags = rowTags(r);
  return (
    <li className="board-card" data-testid="board-card" data-reference={r.reference} data-at={at}>
      <div className="board-who">
        <span className={`list-icon ${faceClass(r.who || r.reference)}`} aria-hidden="true">
          {faceLetters(r.who || r.reference)}
        </span>
        <span className="grow">
          <Link className="split-row" to={to} aria-current={open ? "true" : undefined}>
            {r.who || "A customer"}
          </Link>
          <span className="sub">{r.reference}</span>
        </span>
        <span className="board-wait">{waitingWords(r.created_at, now)}</span>
      </div>
      <p className="board-items">{r.items}</p>
      <p className="board-money">
        <strong>{wholeNaira(r.total_kobo)}</strong> <span className={`badge sf-status ${paymentTone(r.payment)}`}>{paymentWords(r.payment)}</span>
      </p>
      {(tags.length > 0 || where) && (
        <p className="board-tags">
          {tags.map((t) => (
            <span key={t.label} className={`badge sf-status ${t.tone}`}>
              {t.label}
            </span>
          ))}
          {where && <span className="sub">{where}</span>}
        </p>
      )}
      {step && (
        <button type="button" className={step.action === "accept" ? "primary" : undefined} disabled={busy} onClick={() => onStep(step.action)}>
          {step.label}
          <span className="sr-only"> {r.reference}</span>
        </button>
      )}
    </li>
  );
}
