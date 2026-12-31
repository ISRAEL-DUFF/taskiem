import { useEffect, useId, useState } from "react";
import { VoiceOrigin } from "./Voice";
import { Link, useLocation, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { get, post, put } from "../api";
import { toast } from "../toast";
import { useConfirm } from "./ConfirmSheet";
import { useAuth } from "../auth";
import { Split, useSplit } from "../frame";
import { Icon } from "../icons";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import { EmptyState, ErrorBox, Item, Items, Modal, PageHeader, Row, Skeleton, fmtClock, fmtTime, useAction, useLiveRefresh, useLoad } from "../ui";
import { naira } from "../lib/invoices";
import { askAgainPath, entryAgain, entryLabelPath, periodWords, removeEntryPath } from "../lib/money";
import { labelChoices } from "../lib/treat";
import { LabelPick, useLabels } from "./TreatLine";
import {
  DIRECTIONS,
  MATCHED,
  REASON_FILTERS,
  SALES,
  SALES_WORDS,
  STATUSES,
  TX_PERIODS,
  byDay,
  countPath,
  countTitle,
  kindWords,
  narrowed,
  movedLine,
  otherLine,
  pendingLine,
  shownReference,
  sourceWords,
  statusWord,
  totalsHero,
  txAmount,
  txEntryPath,
  txExportName,
  txExportPath,
  txFilter,
  txHero,
  txParams,
  txPath,
  txPeriod,
  txPeriodWords,
  txProblem,
  txStatus,
  txSub,
  txTitle,
  whereWords,
  type Movement,
  type MovementAnswer,
  type MovementDetail,
  type MovementPage,
  type TxFilter,
  type TxPeriod,
} from "../lib/transactions";
import { MoneyTabs } from "./Money";
import { ExplainSheet, WhatItWas } from "./MoneyIn";
import { explainAccess, explainedLine } from "../lib/moneyIn";
import { apiHref, pageLink, youMoneyOn } from "../lib/youMoney";

/** The periods one press away; the rest are under "Other". */
const QUICK = TX_PERIODS.filter((c) => c.value === "today" || c.value === "week" || c.value === "month");

function TxBadge({ m }: { m: Movement }) {
  const s = txStatus(m);
  return <span className={`badge sf-status ${s.tone}`}>{s.label}</span>;
}

/** /money/transactions and /money/transactions/:id: the list, and one of
 * them; on a wide window the one beside the list (frame.tsx, Split). */
export function TransactionsPage() {
  const { id } = useParams();
  const { search } = useLocation();
  const split = useSplit();
  if (!split) return id ? <MoneyTransaction /> : <MoneyTransactions />;
  return (
    <Split
      head={<TransactionsHead />}
      list={<MoneyTransactions openId={id} beside />}
      open={id && <MoneyTransaction key={id} />}
      label="The open transaction"
      closed={`/money/transactions${search}`}
    />
  );
}

function TransactionsHead({ you }: { you?: boolean }) {
  return (
    <>
      <PageHeader
        title="Transactions"
        description={
          you
            ? "Every movement of your Taskiem wallet, newest first. Open one to see its fee, its reference and its receipt."
            : "Every payment in and out of the business, newest first. Open one to see its fee, its reference and what it paid for."
        }
      />
      {!you && <MoneyTabs />}
    </>
  );
}

/** Money › Transactions (GET /v1/money/entries?movements=true): every
 * movement of the money log, newest first, filtered and searched, with
 * the totals for the filter and the period's CSV. */
export function MoneyTransactions({ openId, beside }: { openId?: string; /** In a Split, which has the page's head over it. */ beside?: boolean } = {}) {
  // On You (personal-money.md §7): the person's own wallet, without the
  // business's filters (which account, matched).
  const you = youMoneyOn();
  const { can } = useAuth();
  const table = useMediaQuery(COLUMNS_FROM) && !you;
  const [params, setParams] = useSearchParams();
  // Beside the open one the list keeps its filters; on its own page they
  // are the list's address, which Back returns to.
  const kept = useSplit() && !you && params.size > 0 ? `?${params}` : "";
  const f = txFilter(params);
  const problem = txProblem(f);
  const key = problem ? "" : txPath(f);
  const first = useLoad(() => (key ? get<MovementPage>(key) : Promise.resolve(undefined)), [key]);
  useLiveRefresh(first.reload);
  // Later pages, read on "Show more"; dropped when the filter changes.
  const [more, setMore] = useState<{ key: string; rows: Movement[]; next?: string }>({ key: "", rows: [] });
  const [busy, setBusy] = useState(false);
  const [moreError, setMoreError] = useState<unknown>();
  const [typed, setTyped] = useState(f.q);
  const searchId = useId();
  const fromId = useId();
  const toId = useId();
  const set = (patch: Partial<TxFilter>) => setParams(txParams({ ...f, ...patch }), { replace: true });
  // The search is sent a moment after typing stops.
  useEffect(() => {
    if (typed === f.q) return;
    const t = setTimeout(() => setParams(txParams({ ...f, q: typed }), { replace: true }), 350);
    return () => clearTimeout(t);
  }, [typed, f, setParams]);
  const page = first.data;
  const extra = more.key === key ? more : { key, rows: [], next: undefined };
  const rows = page ? [...page.entries, ...extra.rows] : undefined;
  const next = extra.rows.length ? extra.next : page?.next;
  const loadMore = async () => {
    if (!next) return;
    setBusy(true);
    setMoreError(undefined);
    try {
      const r = await get<MovementPage>(txPath(f, next));
      setMore({ key, rows: [...extra.rows, ...r.entries], next: r.next });
    } catch (e) {
      setMoreError(e);
    } finally {
      setBusy(false);
    }
  };
  const choose = (v: TxPeriod) => {
    if (v === "custom") {
      const p = txPeriod(f) ?? txPeriod({ ...f, period: "month" });
      set({ period: v, from: f.from || p?.from || "", to: f.to || p?.to || "" });
    } else set({ period: v, from: "", to: "" });
  };
  const period = txPeriod(f);
  const t = page?.totals;
  const hero = t ? totalsHero(t, f) : undefined;
  const channels = page?.channels ?? [];
  return (
    <>
      {you && (
        <p className="crumbs">
          <Link to="/you/wallet" aria-label="Back to Wallet">
            Wallet
          </Link>
        </p>
      )}
      {!beside && <TransactionsHead you={you} />}
      <div className="period-bar">
        <div className="segmented" role="group" aria-label="Period">
          {QUICK.map((c) => (
            <button key={c.value} type="button" aria-pressed={f.period === c.value} onClick={() => choose(c.value)}>
              {c.label}
            </button>
          ))}
        </div>
        <label>
          <span className="sr-only">Other period</span>
          <select aria-label="Other period" value={QUICK.some((c) => c.value === f.period) ? "" : f.period} onChange={(e) => e.target.value && choose(e.target.value as TxPeriod)}>
            <option value="">Other…</option>
            {TX_PERIODS.filter((c) => !QUICK.some((q) => q.value === c.value)).map((c) => (
              <option key={c.value} value={c.value}>
                {c.label}
              </option>
            ))}
          </select>
        </label>
        {f.period === "custom" && (
          <>
            <label htmlFor={fromId}>From</label>
            <input id={fromId} type="date" value={f.from} max={f.to || undefined} onChange={(e) => set({ from: e.target.value })} />
            <label htmlFor={toId}>To</label>
            <input id={toId} type="date" value={f.to} min={f.from || undefined} onChange={(e) => set({ to: e.target.value })} />
          </>
        )}
      </div>
      <div className="filters" role="search" aria-label="Filter transactions">
        <label className="search" htmlFor={searchId}>
          <span className="sr-only">Search</span>
          <Icon name="search" />
          <input id={searchId} type="search" placeholder={you || can("pii.reveal") ? "Who, reference or amount" : "Description, reference or amount"} value={typed} maxLength={100} onChange={(e) => setTyped(e.target.value)} />
        </label>
        <label>
          <span className="sr-only">In or out</span>
          <select aria-label="In or out" value={f.direction} onChange={(e) => set({ direction: e.target.value as TxFilter["direction"] })}>
            {DIRECTIONS.map((d) => (
              <option key={d.value} value={d.value}>
                {d.label}
              </option>
            ))}
          </select>
        </label>
        <label>
          <span className="sr-only">Status</span>
          <select aria-label="Status" value={f.status} onChange={(e) => set({ status: e.target.value as TxFilter["status"] })}>
            {STATUSES.map((s) => (
              <option key={s.value} value={s.value}>
                {s.label}
              </option>
            ))}
          </select>
        </label>
        {!you && (<>
        <label>
          <span className="sr-only">Where</span>
          <select aria-label="Where" value={f.channel} onChange={(e) => set({ channel: e.target.value })}>
            <option value="">Every account</option>
            {[...new Set([...channels, ...(f.channel ? [f.channel] : [])])].map((c) => (
              <option key={c} value={c}>
                {whereWords(c)}
              </option>
            ))}
          </select>
        </label>
        <label>
          <span className="sr-only">Matched</span>
          <select aria-label="Matched" value={f.matched} onChange={(e) => set({ matched: e.target.value as TxFilter["matched"], reason: "" })}>
            {MATCHED.map((m) => (
              <option key={m.value} value={m.value}>
                {m.label}
              </option>
            ))}
          </select>
        </label>
        {f.matched === "explained" && (
          <label>
            <span className="sr-only">Reason</span>
            <select aria-label="Reason" value={f.reason ?? ""} onChange={(e) => set({ reason: e.target.value })}>
              {REASON_FILTERS.map((r) => (
                <option key={r.value} value={r.value}>
                  {r.label}
                </option>
              ))}
            </select>
          </label>
        )}
        <label>
          <span className="sr-only">Sales</span>
          <select aria-label="Sales" value={f.sales ?? ""} onChange={(e) => set(e.target.value === "all" ? { sales: "all", direction: "in" } : { sales: undefined })}>
            {SALES.map((x) => (
              <option key={x.value} value={x.value}>
                {x.label}
              </option>
            ))}
          </select>
        </label>
        </>)}
      </div>
      {!you && f.sales && (
        <p className="hint" data-testid="tx-sales-words">
          {SALES_WORDS}
        </p>
      )}
      {problem && (
        <div className="error" role="alert">
          {problem}
        </div>
      )}
      <ErrorBox error={first.error} />
      {hero && t && (
        <section className="hero" aria-label={`${hero.label}, ${txPeriodWords(f)}`} data-testid="tx-totals">
          <div className="hero-top">
            <span className="hero-label">
              {hero.label} · {txPeriodWords(f)}
            </span>
            {narrowed(f) && <span className="hero-tag">Filtered</span>}
          </div>
          <div className="hero-amount">{hero.amount}</div>
          <p className="hero-sub">{hero.sub}</p>
          {(pendingLine(t) || otherLine(t)) && <p className="hero-sub">{[pendingLine(t), otherLine(t)].filter(Boolean).join(". ")}</p>}
          {movedLine(t) && <p className="hero-sub" data-testid="tx-moved">{movedLine(t)}</p>}
        </section>
      )}
      {!problem && !rows && !first.error && <Skeleton rows={5} label="Loading the transactions…" />}
      {rows && rows.length === 0 && (
        <EmptyState icon="money">{narrowed(f) ? "Nothing matches these filters." : "No money moved in this period."}</EmptyState>
      )}
      {rows && rows.length > 0 && table && <TxTable days={byDay(rows)} to={(m) => pageLink(`/money/transactions/${encodeURIComponent(m.id)}`) + kept} openId={openId} />}
      {rows &&
        !table &&
        byDay(rows).map((g) => (
          <section key={g.day} aria-label={g.day} className="tx-day">
            <h2 className="tx-day-head">{g.day}</h2>
            <Items label={`Transactions, ${g.day}`}>
              {g.rows.map((m) => {
                const s = txStatus(m);
                return (
                  <Item
                    key={m.movement}
                    testid="tx-row"
                    to={pageLink(`/money/transactions/${encodeURIComponent(m.id)}`) + kept}
                    current={m.id === openId}
                    icon={m.direction === "in" ? "money-in" : "money-out"}
                    tone={s.tone === "ok" ? undefined : s.tone}
                    title={txTitle(m)}
                    side={<span className={m.direction === "in" ? "tx-in" : undefined}>{txAmount(m)}</span>}
                    sub={[txSub(m), fmtTime(m.when)].filter(Boolean).join(" · ")}
                    sideSub={<TxBadge m={m} />}
                  />
                );
              })}
            </Items>
          </section>
        ))}
      <ErrorBox error={moreError} />
      {next && (
        <p className="tx-more">
          <button type="button" onClick={() => void loadMore()} disabled={busy}>
            {busy ? "Loading…" : "Show more"}
          </button>
        </p>
      )}
      {!period && !problem && (
        <section className="card" aria-labelledby="tx-nocsv-h" data-testid="tx-no-csv">
          <h2 id="tx-nocsv-h">Download</h2>
          <p className="hint">A statement or a CSV file is of one period: choose one above, such as This month, or Choose dates.</p>
        </section>
      )}
      {period && !problem && (
        <section className="card" aria-labelledby="tx-csv-h" data-testid="tx-csv">
          <h2 id="tx-csv-h">Download</h2>
          <p className="hint">
            {narrowed(f) ? "What the filters show" : "Every transaction"} of {periodWords(period)}: a PDF statement to send or print, or a CSV file {you ? "for a spreadsheet" : "for your accountant or a spreadsheet"}.
          </p>
          <p className="toolbar">
            <a className="button primary" href={apiHref(txExportPath(f, period, "pdf"))} download={txExportName(period, "pdf")}>
              PDF statement
            </a>{" "}
            <a className="button" href={apiHref(txExportPath(f, period, "csv"))} download={txExportName(period, "csv")}>
              CSV spreadsheet
            </a>
          </p>
        </section>
      )}
    </>
  );
}

/** The list on a computer: a table, its days one under the other. A row opens
 * its transaction, by the link that names it. */
function TxTable({ days, to, openId }: { days: { day: string; rows: Movement[] }[]; to: (m: Movement) => string; openId?: string }) {
  return (
    <div className="row-table">
      <table>
        <caption className="sr-only">Transactions, newest first</caption>
        <thead>
          <tr>
            <th scope="col">What</th>
            <th scope="col" className="tx-account">
              Account
            </th>
            <th scope="col">Time</th>
            <th scope="col">Status</th>
            <th scope="col" className="num">
              Amount
            </th>
          </tr>
        </thead>
        {days.map((g) => (
          <tbody key={g.day}>
            <tr className="tx-day-row">
              <th scope="rowgroup" colSpan={5}>
                {g.day}
              </th>
            </tr>
            {g.rows.map((m) => (
              <tr key={m.movement} data-testid="tx-row" className={m.id === openId ? "open-row is-open" : "open-row"}>
                <th scope="row">
                  <span className="tx-what">
                    <Icon name={m.direction === "in" ? "money-in" : "money-out"} />
                    <span className="grow">
                      <Link to={to(m)} className="split-row" aria-current={m.id === openId ? "true" : undefined}>
                        {txTitle(m)}
                      </Link>
                      <span className="sub">{txSub(m, false)}</span>
                    </span>
                  </span>
                </th>
                <td className="tx-account">{whereWords(m.channel)}</td>
                <td>{fmtClock(m.when)}</td>
                <td>
                  <TxBadge m={m} />
                </td>
                <td className={m.direction === "in" ? "num tx-in" : "num"}>{txAmount(m)}</td>
              </tr>
            ))}
          </tbody>
        ))}
      </table>
    </div>
  );
}

/** One transaction (GET /v1/money/entries/{id}): its amount on a hero, its
 * details, what it counts towards and each status it had. */
export function MoneyTransaction() {
  const { id = "" } = useParams();
  const { can } = useAuth();
  const you = youMoneyOn();
  const [reveal, setReveal] = useState(false);
  const [explaining, setExplaining] = useState(false);
  const [said, setSaid] = useState("");
  const one = useLoad(() => get<MovementAnswer>(txEntryPath(id, reveal)), [id, reveal]);
  const undoing = useAction();
  const { confirm, node: confirmNode } = useConfirm();
  // A sale matched to the wrong money: both wait again, and the two are not
  // put together by themselves a second time.
  const undoSale = async (c: { id: string; number: string; amount_kobo: number }) =>
    (await confirm({
      title: `Undo sale ${c.number}?`,
      body: `${naira(c.amount_kobo)} no longer pays this sale. The money goes back to To match, and the sale waits for its money again. A sale recorded by saying what this money was for is undone, and its stock comes back.`,
      ok: "Undo",
      cancel: "Keep it",
    })) &&
    undoing.run(async () => {
      const r = await post<{ sale?: { undone_at?: string } }>(`/v1/money/sales/${encodeURIComponent(c.id)}/undo`, {});
      toast(r?.sale?.undone_at ? `Sale ${c.number} is undone, and its stock is back` : `Sale ${c.number} waits for its money again`);
      one.reload();
    }, false);
  const go = useNavigate();
  const [again, setAgain] = useState(false);
  const [labelling, setLabelling] = useState(false);
  const a = one.data;
  const m = a?.entry;
  // Money someone added by mistake: a slip in the amount, the wrong file.
  const takeOut = async () =>
    m &&
    (await confirm({
      title: `Take out ${naira(a?.purchase?.amount_kobo ?? m.amount_kobo ?? 0)}?`,
      body: (a?.purchase ? `This paid ${a.purchase.supplier} for order ${a.purchase.reference}: the whole payment is taken out, and the order owes it again. ` : "") + "It counts in no figure any more. It stays in Transactions as reversed, so everyone can see what happened. This cannot be undone, but you can add the right one after.",
      ok: "Take it out",
      cancel: "Keep it",
    })) &&
    undoing.run(async () => {
      await post(removeEntryPath(m.id), {});
      setAgain(!!entryAgain(m));
      setSaid("Taken out. It counts in no figure any more.");
      one.reload();
    }, false);
  // A bank line said to be this money, or money of its own, wrongly.
  const askAgain = async () =>
    m &&
    (await confirm({
      title: "Ask again about the bank line?",
      body: "The line of your statement waits again on Upload a statement, to be marked Same money or Different money. It is counted once you have marked it.",
      ok: "Ask me again",
      cancel: "Leave it",
    })) &&
    undoing.run(async () => {
      await post(askAgainPath(m.id), {});
      go("/money/statements");
    }, false);
  const hero = m ? txHero(m) : undefined;
  const who = a?.payer || m?.vendor || "";
  return (
    <>
      <p className="crumbs">
        <Link to={pageLink("/money/transactions")} aria-label="Back to Transactions">
          Transactions
        </Link>
      </p>
      <PageHeader title={m ? txTitle(m) : "Transaction"} />
      <ErrorBox error={one.error} />
      {!m && !one.error && <Skeleton rows={4} label="Loading the transaction…" />}
      {m && hero && (
        <>
          <section className="hero" aria-label={`${hero.label}: ${hero.amount}`} data-testid="tx-hero">
            <div className="hero-top">
              <span className="hero-label">{hero.label}</span>
              <span className="hero-tag">{hero.tag}</span>
            </div>
            <div className="hero-amount">{hero.amount}</div>
            <p className="hero-sub">{hero.sub}</p>
            <dl className="hero-foot">
              <div>
                <dt>When</dt>
                <dd className="hero-foot-words">{fmtTime(m.when)}</dd>
              </div>
              <div>
                <dt>Fee</dt>
                <dd className="hero-foot-words">{m.fee_kobo ? naira(m.fee_kobo) : "None"}</dd>
              </div>
            </dl>
          </section>
          <div role="status" data-testid="tx-status">
            {said && <div className="notice">{said}</div>}
          </div>
          {again && (
            <p className="toolbar">
              <button type="button" className="primary" onClick={() => go("/money/entries", { state: { again: entryAgain(m) } })}>
                Write it again, put right
              </button>
            </p>
          )}
          {m.to_match && explainAccess(can).act && (
            <p className="toolbar">
              <Link className="button primary" to="/invoices/match">
                Match it to an invoice
              </Link>
              {m.direction === "in" && (
                <button type="button" onClick={() => setExplaining(true)}>
                  Not for an invoice…
                </button>
              )}
            </p>
          )}
          {!!undoing.error && <ErrorBox error={undoing.error} />}
          {confirmNode}
          {labelling && (
            <LabelModal
              m={m}
              onClose={() => setLabelling(false)}
              onDone={(label) => {
                setLabelling(false);
                setSaid(`Now under ${label}.`);
                one.reload();
              }}
            />
          )}
          {explaining && (
            <ExplainSheet
              payment={{ entry_id: m.id, amount_kobo: m.amount_kobo ?? null, left_kobo: m.left_kobo, currency: m.currency, received_at: m.when, kind: m.kind, hasPayer: !!(a?.payer || a?.payer_account) }}
              onClose={() => setExplaining(false)}
              onDone={(x) => {
                setExplaining(false);
                setSaid(explainedLine(x, m.left_kobo ?? m.amount_kobo).replace(" Undo it on the transaction's page.", " Undo it under What it was."));
                one.reload();
              }}
            />
          )}
          <section className="card" aria-labelledby="tx-details-h" data-testid="tx-details">
            <h2 id="tx-details-h">Details</h2>
            <dl className="kv">
              <dt>What</dt>
              <dd>{kindWords(m.kind)}</dd>
              {m.paid_for && (
                <>
                  <dt>What for</dt>
                  <dd>{m.paid_for}</dd>
                </>
              )}
              {m.paid_to && (
                <>
                  <dt>To</dt>
                  <dd>{[m.paid_to, m.paid_into].filter(Boolean).join(" · ")}</dd>
                </>
              )}
              {who && !m.paid_to && (
                <>
                  <dt>{m.direction === "in" ? "From" : "To"}</dt>
                  <dd data-testid="tx-who">
                    {who}
                    {a?.payer_account ? ` · ${a.payer_account}` : ""}
                    {a?.payer && !a.revealed && can("pii.reveal") && (
                      <>
                        {" "}
                        <button type="button" className="link" onClick={() => setReveal(true)} title="Seeing who paid is recorded in the audit log">
                          Show who paid
                        </button>
                      </>
                    )}
                  </dd>
                </>
              )}
              {!you && (
                <>
                  <dt>Where</dt>
                  <dd>{whereWords(m.channel) || "—"}</dd>
                </>
              )}
              {shownReference(m.reference) && (
                <>
                  <dt>Reference</dt>
                  <dd>{shownReference(m.reference)}</dd>
                </>
              )}
              {m.description && m.description !== txTitle(m) ? (
                <>
                  <dt>Description</dt>
                  <dd>{m.description}</dd>
                </>
              ) : null}
              {m.category && m.category.toLowerCase() !== m.paid_for?.toLowerCase() && (
                <>
                  <dt>Label</dt>
                  <dd>{m.category}</dd>
                </>
              )}
              {m.note && (
                <>
                  <dt>Note</dt>
                  <dd>{m.note}</dd>
                </>
              )}
              {m.direction === "in" && !m.currency && m.left_kobo !== undefined && m.left_kobo > 0 && (
                <>
                  <dt>Not counted yet</dt>
                  <dd>{naira(m.left_kobo)}</dd>
                </>
              )}
              {m.currency && (
                <>
                  <dt>Currency</dt>
                  <dd>{m.currency}: not in your naira totals</dd>
                </>
              )}
              <dt>Heard</dt>
              <dd>
                {fmtTime(m.recorded_at)} · {sourceWords(m.source)}
              </dd>
            </dl>
            {!you && a?.can_label && explainAccess(can).act && (
              <p className="toolbar tx-take-out">
                <button type="button" disabled={undoing.busy} onClick={() => setLabelling(true)} data-testid="tx-label">
                  {m.category ? "Change its label" : "Give it a label"}
                </button>
              </p>
            )}
            {!you && a?.ask_again && explainAccess(can).act && (
              <p className="toolbar tx-take-out">
                <button type="button" disabled={undoing.busy} onClick={() => void askAgain()} data-testid="tx-ask-again">
                  Bank line matched wrongly? Ask me again
                </button>
              </p>
            )}
            {!you && a?.removable && explainAccess(can).act && (
              <p className="toolbar tx-take-out">
                <button type="button" disabled={undoing.busy} onClick={() => void takeOut()} data-testid="tx-take-out">
                  Added by mistake? Take it out
                </button>
              </p>
            )}
          </section>
          <div className={(a?.explanations ?? []).length > 0 && m.counts.length > 0 ? "tx-pair" : undefined}>
          {!you && (
            <WhatItWas
              list={a?.explanations}
              manage={explainAccess(can).act}
              onChange={(line) => {
                setSaid(line);
                one.reload();
              }}
            />
          )}
          {!you && (m.counts.length > 0 || !(a?.explanations ?? []).some((x) => !x.undone_at)) && <section className="card" aria-labelledby="tx-counts-h" data-testid="tx-counts">
            <h2 id="tx-counts-h">What it paid for</h2>
            {m.counts.length === 0 ? (
              <p className="hint">{m.direction === "in" ? "Not matched to an invoice or order yet." : "Nothing: money out is not matched."}</p>
            ) : (
              <Items label="What it paid for">
                {m.counts.map((c) => {
                  const to = countPath(c);
                  return to ? (
                    <Item key={c.id} to={to} icon={c.what === "invoice" ? "invoices" : "orders"} title={countTitle(c)} side={naira(c.amount_kobo)} testid="tx-count" />
                  ) : (
                    <Row key={c.id} icon="tag" title={countTitle(c)} side={naira(c.amount_kobo)} testid="tx-count">
                      {c.can_undo && explainAccess(can).act && (
                        <button type="button" className="small" disabled={undoing.busy} onClick={() => void undoSale(c)} aria-label={`Undo: this money did not pay sale ${c.number}`}>
                          Undo
                        </button>
                      )}
                    </Row>
                  );
                })}
              </Items>
            )}
          </section>}
          </div>
          {m.history.length > 1 && (
            <section className="card" aria-labelledby="tx-history-h" data-testid="tx-history">
              <h2 id="tx-history-h">What happened</h2>
              <Items label="What happened">
                {m.history.map((h, i) => (
                  <Row
                    key={i}
                    icon="clock"
                    tone={h.status === "failed" ? "danger" : h.status === "pending" ? "info" : h.status === "reversed" ? "muted" : "ok"}
                    title={statusWord(h.status)}
                    side={h.amount_kobo !== undefined ? naira(h.amount_kobo) : undefined}
                    sub={<span className="sub">{fmtTime(h.at)}</span>}
                  />
                ))}
              </Items>
            </section>
          )}
          {/* Voice commands are a business's: none made a person's own. */}
          {!you && <VoiceOrigin made={m.movement} />}
        </>
      )}
    </>
  );
}

/** An expense's label, given or changed after it was written down. */
function LabelModal({ m, onClose, onDone }: { m: MovementDetail; onClose: () => void; onDone: (label: string) => void }) {
  const labels = useLabels();
  const [label, setLabel] = useState(m.category ?? "");
  const act = useAction();
  const name = label.trim();
  return (
    <Modal title="What was it for?" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (!name) return;
          void act.run(async () => {
            const r = await put<{ label: string }>(entryLabelPath(m.id), { label: name });
            onDone(r.label);
          }, false);
        }}
      >
        <LabelPick item={m.description || "it"} value={label} picks={labelChoices(labels.data, undefined)} onChange={setLabel} />
        <p className="hint">Your reports move it to this label. What was written before stays in its history.</p>
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || !name || name === (m.category ?? "")}>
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
