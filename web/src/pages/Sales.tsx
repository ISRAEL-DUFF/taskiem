import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useParams, useSearchParams } from "react-router-dom";
import { get, postOnce } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { naira, newRequestKey } from "../lib/invoices";
import type { LinkRole } from "../lib/links";
import {
  byMonth,
  chatRoute,
  docOpen,
  emptySide,
  emptyWords,
  hasAny,
  invoicedWords,
  landingSide,
  progressOn,
  progressWords,
  SALE_FILTERS,
  saleDo,
  saleDay,
  saleEnd,
  saleHero,
  saleRefs,
  salesNote,
  salesQuery,
  salesPath,
  salesRoute,
  saleStages,
  saleState,
  salesSub,
  salesTiles,
  salesTitle,
  saleWhen,
  saleWhere,
  seeInChat,
  stepBox,
  stepDone,
  type SaleDo,
  type SalePage,
  type SalesList,
  type SalesWith,
  type SaleStep,
  type SaleTotals,
} from "../lib/sales";
import { EmptyState, ErrorBox, Item, Items, PageHeader, Skeleton, useAction, useLoad } from "../ui";
import { useConfirm } from "./ConfirmSheet";
import { MoreRows } from "./MoreRows";

// A chat's sales (docs/spec/invoices-and-money-log.md §6.8; the phone's
// SalesListPage and SaleDetailPage): what was sold to (or bought from) a
// linked business or a customer, and one sale's page. A link both ways
// has Sales | Purchases on one page, landing by the founder's rules
// (`landingSide`).

/** May this person read a chat's sales: a linked business's with
 * invoice.read, a customer's with the orders too (api/sales.go). */
export function useMaySeeSales(kind: SalesWith["kind"]): boolean {
  const { can } = useAuth();
  if (!can("invoice.read")) return false;
  return kind === "link" || can("storefront.manage") || can("order.handle");
}

/** The ⋯ menu's note for a chat's sales ("14 · ₦486,500", or both ways
 * "2 sales · 3 purchases"), read once the chat is open; "" when nothing
 * or not allowed. */
export function useSalesNote(w: SalesWith, twoWay: boolean, on: boolean): string {
  const [note, setNote] = useState("");
  const key = `${w.kind}:${w.id}:${twoWay}`;
  useEffect(() => {
    if (!on) return;
    let live = true;
    const totals = (side?: "seller" | "buyer") =>
      get<SalesList>(salesQuery(w.kind === "link" ? { ...w, side } : w, { summary: true }))
        .then((r): SaleTotals | null => r.totals)
        .catch(() => null);
    void (twoWay ? Promise.all([totals("seller"), totals("buyer")]) : Promise.all([totals(), Promise.resolve(null)])).then(([sold, bought]) => {
      if (live) setNote(salesNote(sold, bought, twoWay));
    });
    return () => {
      live = false;
    };
  }, [key, on]);
  return note;
}

/** The ⋯ menu's Sales entry: a link to the chat's sales, its note under it. */
export function SalesMenuLink({ w, note, onGo }: { w: SalesWith; note: string; onGo: () => void }) {
  return (
    <Link className="menu-link" role="menuitem" to={salesRoute(w)} onClick={onGo} data-testid="chat-sales">
      Sales
      {note && <span className="menu-note">{note}</span>}
    </Link>
  );
}

/** Which chat's sales the address names. */
function useWith(): { w: SalesWith; side?: "seller" | "buyer" } {
  const { link, id } = useParams();
  const [params] = useSearchParams();
  const s = params.get("side");
  const side = s === "seller" || s === "buyer" ? s : undefined;
  return link ? { w: { kind: "link", id: link }, side } : { w: { kind: "customer", id: id ?? "" } };
}

/** Whether a link goes both ways (its role, from the business's links). */
function useTwoWay(w: SalesWith): boolean | undefined {
  const roles = useLoad(
    () =>
      w.kind === "link"
        ? get<{ links: { id: string; role: LinkRole }[] }>("/v1/links").catch(() => ({ links: [] }))
        : Promise.resolve({ links: [] }),
    [w.kind, w.id],
  );
  if (w.kind !== "link") return false;
  if (!roles.data) return undefined;
  return roles.data.links.find((l) => l.id === w.id)?.role === "both";
}

// --- the list ---

export function SalesListPage() {
  const { w: base, side: asked } = useWith();
  const twoWay = useTwoWay(base);
  if (twoWay === undefined) return <Skeleton rows={4} label="Loading the sales…" />;
  return <SalesList key={`${base.kind}:${base.id}:${twoWay}`} base={base} asked={asked} twoWay={twoWay} />;
}

function SalesList({ base, asked, twoWay }: { base: SalesWith; asked?: "seller" | "buyer"; twoWay: boolean }) {
  const [filter, setFilter] = useState("all");
  const [q, setQ] = useState("");
  const [head, setHead] = useState<SalesList>();
  const [sales, setSales] = useState<SalesList["sales"]>([]);
  const [next, setNext] = useState<string>();
  const [more, setMore] = useState(false);
  const [paging, setPaging] = useState(false);
  const [error, setError] = useState<unknown>();
  const [side, setSide] = useState<"seller" | "buyer" | undefined>(asked);
  const [firsts, setFirsts] = useState<{ seller?: SalesList; buyer?: SalesList }>({});
  const asks = useRef(0);
  const plain = filter === "all" && q.trim() === "";
  const on = (s?: "seller" | "buyer"): SalesWith => (base.kind === "link" && twoWay ? { ...base, side: s ?? "seller" } : base);
  const show = (r: SalesList) => (setHead(r), setSales(r.sales), setNext(r.next), setMore(r.more), setError(undefined));

  // Both sides read at once the first time; the side to show chosen once
  // (the document's, else landingSide) and kept after.
  const load = useCallback(
    async (f: string, words: string, s?: "seller" | "buyer") => {
      const n = ++asks.current;
      try {
        if (twoWay && base.kind === "link" && !s) {
          const read = (x: "seller" | "buyer") => get<SalesList>(salesQuery({ ...base, side: x }, { filter: f, q: words })).catch(() => null);
          const [sold, bought] = await Promise.all([read("seller"), read("buyer")]);
          if (n !== asks.current) return;
          if (f === "all" && words.trim() === "") setFirsts({ seller: sold ?? undefined, buyer: bought ?? undefined });
          const land = landingSide(sold, bought);
          setSide(land);
          const r = land === "buyer" ? bought : sold;
          if (r) show(r);
          else setError(new Error("The sales could not be read just now."));
          return;
        }
        const r = await get<SalesList>(salesQuery(twoWay ? { ...base, side: s } as SalesWith : base, { filter: f, q: words }));
        if (n !== asks.current) return;
        if (twoWay && s && f === "all" && words.trim() === "") setFirsts((x) => ({ ...x, [s]: r }));
        show(r);
      } catch (e) {
        if (n === asks.current) setError(e);
      }
    },
    [base.kind, base.id, twoWay],
  );

  // On opening: both sides (a link both ways with no document's side), else one.
  useEffect(() => {
    if (twoWay && asked) {
      // Opened from a document: its side, the other read for the head.
      void load("all", "", asked);
      const other = asked === "buyer" ? "seller" : "buyer";
      void get<SalesList>(salesQuery({ ...base, side: other } as SalesWith))
        .then((r) => setFirsts((x) => ({ ...x, [other]: r })))
        .catch(() => undefined);
    } else void load("all", "", undefined);
  }, [load]);

  // Typing narrows after a short pause; a filter at once.
  const typed = useRef<ReturnType<typeof setTimeout>>(undefined);
  const narrow = (f: string, words: string) => {
    clearTimeout(typed.current);
    typed.current = setTimeout(() => void load(f, words, twoWay ? side : undefined), words === q ? 0 : 350);
  };
  useEffect(() => () => clearTimeout(typed.current), []);

  const pick = (s: "seller" | "buyer") => {
    if (s === side) return;
    setSide(s);
    const kept = plain ? firsts[s] : undefined;
    if (kept) show(kept);
    else void load(filter, q, s);
  };

  const showMore = async () => {
    if (paging || !next) return;
    const n = asks.current;
    setPaging(true);
    try {
      const r = await get<SalesList>(salesQuery(on(side), { filter, q, cursor: next }));
      if (n === asks.current) {
        setSales((x) => [...x, ...r.sales]);
        setNext(r.next);
        setMore(r.more);
      }
    } catch (e) {
      setError(e);
    } finally {
      setPaging(false);
    }
  };

  const h = head;
  const shownSide = h?.side ?? "seller";
  const party = h?.title_party ?? "";
  const none = twoWay && !!h && plain && !hasAny(firsts.seller) && !hasAny(firsts.buyer);
  const empty = twoWay && !!h && !none && plain && !hasAny(firsts[shownSide === "buyer" ? "buyer" : "seller"]);
  const title = h ? salesTitle(h, twoWay) : "Sales";
  const sub = h ? salesSub(h, twoWay, firsts.seller, firsts.buyer) : "";
  const chat = chatRoute(base);
  return (
    <div className="sales-page">
      <p className="crumbs">
        <Link to={chat} aria-label={party ? `Back to the chat with ${party}` : "Back to the chat"}>
          {party || "Chat"}
        </Link>
      </p>
      <PageHeader title={title} />
      {sub && (
        <p className="sales-sub" data-testid="sales-sub">
          {sub}
        </p>
      )}
      <ErrorBox error={error} />
      {!h ? (
        !error && <Skeleton rows={5} label="Loading the sales…" />
      ) : none ? (
        <EmptyState icon="bag">No sales or purchases with {party} yet.</EmptyState>
      ) : (
        <>
          {twoWay && (
            <div className="segmented sales-switch" role="group" aria-label="Sales or purchases" data-testid="sales-switch">
              {(["seller", "buyer"] as const).map((s) => (
                <button key={s} type="button" aria-pressed={shownSide === s} onClick={() => pick(s)}>
                  {s === "seller" ? "Sales" : "Purchases"}
                </button>
              ))}
            </div>
          )}
          {empty ? (
            <EmptyState icon={shownSide === "buyer" ? "package" : "bag"}>{emptySide(shownSide === "buyer" ? "buyer" : "seller", party)}.</EmptyState>
          ) : (
            <>
              <section className="stats sales-tiles" aria-label="Totals" data-testid="sales-totals">
                {salesTiles(shownSide, h.totals).map((t) => (
                  <div key={t.label} className="stat">
                    <span className="stat-label">{t.label}</span>
                    <span className={t.warn ? "stat-value warn" : "stat-value"}>{t.value}</span>
                    <span className="stat-hint">{t.line}</span>
                  </div>
                ))}
              </section>
              <div className="filters sales-filters" role="search" aria-label="Find a sale">
                <label className="search">
                  <span className="sr-only">Search a reference, item or amount</span>
                  <Icon name="search" />
                  <input
                    type="search"
                    value={q}
                    placeholder="Search a reference, item or amount"
                    onChange={(e) => (setQ(e.target.value), narrow(filter, e.target.value))}
                    data-testid="sales-search"
                  />
                </label>
                <div className="segmented" role="group" aria-label="Show">
                  {SALE_FILTERS.map((f) => (
                    <button
                      key={f.value}
                      type="button"
                      aria-pressed={filter === f.value}
                      onClick={() => {
                        if (f.value === filter) return;
                        setFilter(f.value);
                        void load(f.value, q, twoWay ? side : undefined);
                      }}
                    >
                      {f.label}
                    </button>
                  ))}
                </div>
              </div>
              {sales.length === 0 ? (
                <EmptyState icon="bag">{emptyWords(filter, q)}.</EmptyState>
              ) : (
                byMonth(sales).map(([month, list]) => (
                  <section key={month} className="sales-month" aria-label={month}>
                    <h2>{month}</h2>
                    <Items label={`Sales in ${month}`}>
                      {list.map((s) => {
                        const st = saleState(s);
                        const refs = saleRefs(s, shownSide);
                        return (
                          <Item
                            key={s.id}
                            testid="sale"
                            className="sales-row"
                            to={salesRoute(on(side) as SalesWith, s.id)}
                            icon={s.kind === "order" ? (shownSide === "buyer" ? "package" : "bag") : "invoices"}
                            tone={st.tone === "warn" ? "warn" : st.tone === "muted" ? "muted" : undefined}
                            title={s.what}
                            sub={refs ? `${refs} · ${saleDay(s.at)}` : saleDay(s.at)}
                            side={<span className={s.state === "cancelled" ? "sale-amount struck" : "sale-amount"}>{naira(s.amount_kobo)}</span>}
                            sideSub={<span className={`sale-state ${st.tone}`}>{st.words}</span>}
                          />
                        );
                      })}
                    </Items>
                  </section>
                ))
              )}
              <MoreRows more={more} busy={paging} onMore={() => void showMore()} count={sales.length} testid="sales-more" />
            </>
          )}
        </>
      )}
    </div>
  );
}

// --- one sale ---

export function SaleDetailPage() {
  const { w: base, side } = useWith();
  const { sale = "" } = useParams();
  const w: SalesWith = base.kind === "link" && side ? { ...base, side } : base;
  const page = useLoad(() => get<SalePage>(salesPath(w, sale) + (w.kind === "link" && w.side ? `?side=${w.side}` : "")), [w.kind, w.id, side, sale]);
  const p = page.data;
  const list = salesRoute(w);
  const back = p ? (p.side === "buyer" ? `Purchases from ${p.title_party}` : `Sales to ${p.title_party}`) : "Sales";
  return (
    <div className="sales-page">
      <p className="crumbs">
        <Link to={list} aria-label={`Back to ${back}`}>
          {back}
        </Link>
      </p>
      <PageHeader title={p?.title ?? "Sale"} />
      {p && (
        <p className="sales-sub" data-testid="sale-where">
          {saleWhere(p)}
        </p>
      )}
      <ErrorBox error={page.error} />
      {!p ? !page.error && <Skeleton rows={4} label="Loading the sale…" /> : <SaleBody p={p} w={w} onDone={page.reload} />}
    </div>
  );
}

function SaleBody({ p, w, onDone }: { p: SalePage; w: SalesWith; onDone: () => void }) {
  const act = useAction();
  const { confirm, node: asking } = useConfirm();
  // A second press of the same thing sends nothing more.
  const [key, setKey] = useState(newRequestKey);
  const [said, setSaid] = useState("");
  const todo = saleDo(p);
  const doIt = async (d: SaleDo) => {
    if (!(await confirm({ title: d.title, body: d.body, ok: d.ok }))) return;
    await act.run(async () => {
      const r = await postOnce<{ invoice: { number: string }; sent: boolean; problem?: string }>(d.path, key);
      setKey(newRequestKey());
      setSaid(d.done || invoicedWords(r));
      onDone();
    }, false);
  };
  const h = saleHero(p);
  const stages = saleStages(p);
  const end = saleEnd(p);
  const message = seeInChat(p.steps);
  return (
    <>
      <section className="hero" aria-label="What is left to pay" data-testid="sale-hero">
        <div className="hero-top">
          <span className="hero-label">{h.label}</span>
          <span className="hero-tag">{h.tag}</span>
        </div>
        <div className={h.struck ? "hero-amount struck" : "hero-amount"}>{naira(h.amount)}</div>
        <p className="hero-sub">
          {p.what} · {h.sub}
        </p>
      </section>
      <div className="sale-stages" role="img" aria-label={stages.map((s) => s.label).join(", ")} data-testid="sale-stages">
        {stages.map((s) => (
          <div key={s.label} className={s.faint ? "sale-stage faint" : "sale-stage"}>
            <span className="sale-stage-bar">
              <span style={{ width: `${s.fill * 100}%` }} />
            </span>
            <span className="sale-stage-label" aria-hidden="true">
              {s.label}
            </span>
          </div>
        ))}
      </div>
      {said && (
        <p className="notice" role="status" data-testid="sale-said">
          {said}
        </p>
      )}
      <ErrorBox error={act.error} />
      <div className="page-actions sale-actions">
        {todo && (
          <button type="button" className="primary" disabled={act.busy} onClick={() => void doIt(todo)} data-testid="sale-do">
            {todo.label}
          </button>
        )}
        {p.chat?.id && (
          message || w.kind === "customer" ? (
            <Link className="button" to={chatRoute(w, message)} data-testid="sale-see-in-chat">
              <Icon name="chat" /> See in chat
            </Link>
          ) : (
            <button type="button" disabled title="No step of it came in a message" data-testid="sale-see-in-chat">
              <Icon name="chat" /> See in chat
            </button>
          )
        )}
        <a className="button" href={p.pdf_path} target="_blank" rel="noopener noreferrer" data-testid="sale-download">
          <Icon name="file" /> Download all
        </a>
      </div>
      <section className="card" aria-labelledby="sale-happened">
        <h2 id="sale-happened">What happened</h2>
        <ol className="sale-steps" data-testid="sale-steps">
          {p.steps.map((s, i) => (
            <SaleStepRow key={`${s.kind}:${s.at}:${i}`} p={p} s={s} />
          ))}
          {end && (
            <li className={p.state === "paid" || p.left_kobo <= 0 ? "sale-step done end" : "sale-step owed end"} data-testid="sale-end">
              <span className="sale-step-mark" aria-hidden="true">
                <Icon name={p.state === "paid" || p.left_kobo <= 0 ? "tick" : "money"} />
              </span>
              <div className="sale-step-body">
                <div className="sale-step-head">
                  <strong>{end}</strong>
                </div>
              </div>
            </li>
          )}
        </ol>
      </section>
      {asking}
    </>
  );
}

const STEP_ICON: Record<SaleStep["kind"], string> = { order: "bag", invoice: "invoices", payment: "money", credit: "card", cancel: "close" };

function SaleStepRow({ p, s }: { p: SalePage; s: SaleStep }) {
  const done = stepDone(s);
  const box = stepBox(p, s);
  const doc = s.doc;
  const open = doc ? docOpen(p.side, doc) : undefined;
  const notSent = s.kind === "invoice" && s.state === "not_sent";
  return (
    <li className={done ? "sale-step done" : "sale-step"} data-testid="sale-step" data-kind={s.kind}>
      <span className="sale-step-mark" aria-hidden="true">
        <Icon name={done ? "tick" : STEP_ICON[s.kind]} />
      </span>
      <div className="sale-step-body">
        <div className="sale-step-head">
          <strong>{s.title}</strong>
          <time dateTime={s.at}>{saleWhen(s.at)}</time>
        </div>
        {notSent && <p className="sale-step-words warn">Not sent yet</p>}
        {s.words && s.words !== "Not sent yet" && <p className="sale-step-words">{s.words}</p>}
        {(s.progress ?? []).length > 0 && (
          <ul className="sale-chips" aria-label="Its progress">
            {(s.progress ?? []).map((x, i) => (
              <li key={`${x.status}:${x.at}`} className={progressOn(x.status) ? "on" : ""}>
                {progressWords(x, i === 0)}
              </li>
            ))}
          </ul>
        )}
        {(box.length > 0 || open) && (
          <div className={s.doc?.voided ? "sale-doc voided" : "sale-doc"}>
            {s.doc?.voided && <p className="sale-doc-void">Voided</p>}
            {box.length > 0 && (
              <dl>
                {box.map((r, i) => (
                  <div key={`${r.label}:${i}`}>
                    <dt>{r.label}</dt>
                    <dd>{r.value}</dd>
                  </div>
                ))}
              </dl>
            )}
            {open && (open.to || open.href) && (
              <div className="sale-doc-open">
                {open.to ? (
                  <Link to={open.to}>
                    {open.words}
                    <span className="sr-only"> {doc?.number}</span>
                  </Link>
                ) : (
                  <a href={open.href} target="_blank" rel="noopener noreferrer">
                    {open.words}
                    <span className="sr-only"> {doc?.number} (PDF)</span>
                  </a>
                )}
              </div>
            )}
          </div>
        )}
      </div>
    </li>
  );
}
