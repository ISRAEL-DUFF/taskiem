// Sales on POS terminals paid straight into the business's account with the
// terminal's company (OPay, Moniepoint; docs/spec/reconciliation-plan.md,
// R2): the days, on Money > Paid to your bank; one day; and one sale, with
// "I didn't get this" and the words to send. The app shows the same
// (mobile/lib/chat/terminals_page.dart).
import { useState } from "react";
import { Link, useParams, useSearchParams } from "react-router-dom";
import { get, post } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { dateLabel, naira } from "../lib/invoices";
import { moneyAccess } from "../lib/money";
import {
  TERMINAL_DAYS_PATH, TERMINAL_SALES_PATH, goneTerminalsLine, saleCanBeMissing, saleHead, saleLine, saleMethod, saleState, saleTerminal, saleTime, saleTitle, saleToAsk, terminalDayHead, terminalDayLine, terminalDayLink,
  terminalDayPath, terminalDayState, terminalDaysPath, terminalPendingLine, terminalTitle, unreadTerminalsLine, type TerminalDay, type TerminalDayOne, type TerminalDays, type TerminalSale,
} from "../lib/terminals";
import { payoutDay } from "../lib/payouts";
import { toast } from "../toast";
import { ErrorBox, Item, Items, Modal, PageHeader, Skeleton, fmtTime, useAction, useLoad } from "../ui";

/** The days, once a terminal has a sale. */
export function TerminalDaysSection({ first }: { first: TerminalDays }) {
  const [older, setOlder] = useState<TerminalDay[]>([]);
  const [next, setNext] = useState<string | null>(null);
  const act = useAction();
  const list = [...first.days, ...older];
  const before = next ?? first.next;
  const read = first.sources.map((s) => s.last_ok_at ?? "").sort().at(-1);
  if (list.length === 0) return null;
  return (
    <section aria-labelledby="terminals-h" data-testid="terminal-days">
      <h2 id="terminals-h">{terminalTitle(list)}</h2>
      <p className="hint">Sales on these terminals do not wait for a payout: each one goes straight into your account with the company.</p>
      {first.sources.filter((s) => s.failing).map((s) => (
        <p key={s.channel} className="warning" role="note" data-testid="terminals-failing">
          {s.name} has not answered lately, so a sale it did not tell Taskiem of may be missing here. <Link to="/connections">Check the connection</Link>
        </p>
      ))}
      {first.sources.filter(goneTerminalsLine).map((s) => (
        <p key={s.channel} className="warning" role="note" data-testid="terminals-gone">
          {goneTerminalsLine(s)} <Link to="/connections">Connect it again</Link>
        </p>
      ))}
      {first.sources.filter(unreadTerminalsLine).map((s) => (
        <p key={s.channel} className="warning" role="note" data-testid="terminals-unread">
          {unreadTerminalsLine(s)}
        </p>
      ))}
      <Items label="Days of sales on your terminals">
        {list.map((d) => {
          const st = terminalDayState(d);
          return (
            <Item
              key={`${d.day} ${d.channel}`}
              to={terminalDayLink(d)}
              icon="money"
              tone={st.tone === "danger" ? "danger" : undefined}
              title={d.name}
              side={naira(d.reached_kobo)}
              sub={terminalDayLine(d)}
              sideSub={<span className={`badge sf-status ${st.tone}`}>{st.label}</span>}
              testid="terminal-day"
            />
          );
        })}
      </Items>
      {before && (
        <button
          type="button"
          disabled={act.busy}
          onClick={() =>
            void act.run(async () => {
              const r = await get<TerminalDays>(terminalDaysPath(before));
              setOlder((o) => [...o, ...r.days]);
              setNext(r.next);
            }, false)
          }
        >
          {act.busy ? "Loading…" : "Show older days"}
        </button>
      )}
      <ErrorBox error={act.error} />
      {read && <p className="hint">Last asked for sales it did not tell us of: {fmtTime(read)}</p>}
    </section>
  );
}

const Crumb = ({ to, children }: { to: string; children: string }) => (
  <p className="crumbs">
    <Link to={to} aria-label={`Back to ${children}`}>
      {children}
    </Link>
  </p>
);

export function MoneyTerminalDay() {
  const { day = "" } = useParams();
  const channel = useSearchParams()[0].get("channel") ?? "";
  const path = terminalDayPath(day, channel);
  const r = useLoad(() => get<TerminalDayOne>(path), [path]);
  const d = r.data?.day;
  const sales = r.data?.sales ?? [];
  const n = d ? d.sales + d.withdrawals + d.pending : 0;
  return (
    <>
      <Crumb to="/money/payouts">Paid to your bank</Crumb>
      <PageHeader title={d ? `${d.name}, ${dateLabel(d.day)}` : "Terminal sales"} />
      <ErrorBox error={r.error} />
      {!d && !r.error && <Skeleton rows={4} label="Loading the day…" />}
      {d && (
        <>
          <section className="hero" aria-label="The day" data-testid="terminal-hero">
            <div className="hero-top">
              <span className="hero-label">Into your {d.name} account</span>
              <span className="hero-tag">{terminalDayState(d).label}</span>
            </div>
            <div className="hero-amount">{naira(d.reached_kobo)}</div>
            <p className="hero-sub">{terminalDayHead(d)}</p>
          </section>
          <dl className="money-panel payout-sum" data-testid="terminal-sum">
            <div>
              <dt>Sales ({d.sales})</dt>
              <dd>{naira(d.sales_kobo)}</dd>
            </div>
            {d.withdrawals > 0 && (
              <div>
                <dt>Cash you gave out ({d.withdrawals})</dt>
                <dd>{naira(d.withdrawn_kobo)}</dd>
              </div>
            )}
            {(d.fee_kobo > 0 || d.untold === 0) && (
              <div>
                <dt>{d.name}'s charges</dt>
                <dd>− {naira(d.fee_kobo)}</dd>
              </div>
            )}
            {d.taken_kobo > 0 && (
              <div>
                <dt>Also taken off</dt>
                <dd>− {naira(d.taken_kobo)}</dd>
              </div>
            )}
          </dl>
          {terminalPendingLine(d) && <p className="hint">{terminalPendingLine(d)}</p>}
          <section aria-labelledby="sales-h">
            <h2 id="sales-h">Sales</h2>
            <p className="hint">If one did not reach your {d.name} account, open it and say so.</p>
            <Items label="Sales on this day">
              {sales.map((s) => {
                const st = saleState(s);
                return (
                  <Item
                    key={s.entry_id}
                    to={`/money/payouts/sales/${encodeURIComponent(s.entry_id)}`}
                    icon="transactions"
                    tone={st.tone === "danger" || st.tone === "warn" ? st.tone : undefined}
                    title={saleTitle(s)}
                    side={naira(s.amount_kobo)}
                    sub={saleLine(s)}
                    sideSub={st.tone === "ok" ? undefined : <span className={`badge sf-status ${st.tone}`}>{st.label}</span>}
                    testid="terminal-sale"
                  />
                );
              })}
            </Items>
            {n > sales.length && <p className="hint">The newest {sales.length} of {n} are shown.</p>}
          </section>
        </>
      )}
    </>
  );
}

export function MoneyTerminalSale() {
  const { entry = "" } = useParams();
  const { can } = useAuth();
  const manage = moneyAccess(can).manage;
  const path = `${TERMINAL_SALES_PATH}/${encodeURIComponent(entry)}`;
  const r = useLoad(() => get<TerminalSale>(path), [path]);
  const [asking, setAsking] = useState(false);
  const act = useAction();
  const s = r.data;
  const day = s && new Date(Date.parse(s.occurred_at) + 3_600_000).toISOString().slice(0, 10);
  const say = (missing: boolean) =>
    act.run(async () => {
      await post(`${path}/missing`, { missing });
      setAsking(false);
      toast(missing ? "Kept. Send the message below to get an answer." : "Taken back");
      r.reload();
    }, false);
  return (
    <>
      {s && day ? <Crumb to={terminalDayLink({ day, channel: s.channel })}>{`${s.name}, ${dateLabel(day)}`}</Crumb> : <Crumb to="/money/payouts">Paid to your bank</Crumb>}
      <PageHeader title={s?.kind === "pos_withdrawal" ? "Cash withdrawal on a terminal" : "Sale on a terminal"} />
      <ErrorBox error={r.error} />
      {!s && !r.error && <Skeleton rows={4} label="Loading the sale…" />}
      {s && (
        <>
          <section className="hero" aria-label="The sale" data-testid="sale-hero">
            <div className="hero-top">
              <span className="hero-label">{s.name}</span>
              <span className="hero-tag">{saleState(s).label}</span>
            </div>
            <div className="hero-amount">{naira(s.amount_kobo)}</div>
            <p className="hero-sub">{saleHead(s)}</p>
          </section>
          <dl className="money-panel payout-sum" data-testid="sale-sum">
            {s.fee_kobo !== undefined && (
              <div>
                <dt>{s.name}'s charge</dt>
                <dd>− {naira(s.fee_kobo)}</dd>
              </div>
            )}
            {saleMethod(s) && (
              <div>
                <dt>Paid by</dt>
                <dd>{saleMethod(s)}</dd>
              </div>
            )}
            {saleTerminal(s) && (
              <div>
                <dt>Terminal</dt>
                <dd>{s.terminal_name && s.terminal ? `${s.terminal_name} (${s.terminal})` : s.terminal}</dd>
              </div>
            )}
            <div>
              <dt>When</dt>
              <dd>
                {payoutDay(s.occurred_at)}, {saleTime(s.occurred_at)}
              </dd>
            </div>
            <div>
              <dt>Reference</dt>
              <dd>{s.reference}</dd>
            </div>
          </dl>
          {saleToAsk(s) && (
            <section className="card" aria-labelledby="ask-h" data-testid="sale-ask">
              <h2 id="ask-h">Ask {s.name}</h2>
              <p>{s.ask}</p>
              <div className="toolbar">
                <button
                  type="button"
                  className="primary"
                  onClick={() =>
                    void act.run(async () => {
                      await navigator.clipboard.writeText(s.ask ?? "");
                      toast("Message copied");
                    }, false)
                  }
                >
                  Copy message
                </button>
                {s.missing_at && manage && (
                  <button type="button" disabled={act.busy} onClick={() => void say(false)}>
                    It has arrived
                  </button>
                )}
              </div>
            </section>
          )}
          {!asking && <ErrorBox error={act.error} />}
          <div className="toolbar">
            {manage && saleCanBeMissing(s) && (
              <button type="button" onClick={() => setAsking(true)} data-testid="sale-missing">
                I didn't get this
              </button>
            )}
            <Link to={`/money/transactions/${encodeURIComponent(s.entry_id)}`}>See it in Transactions</Link>
          </div>
        </>
      )}
      {asking && s && (
        <Modal title="Didn't get this sale?" onClose={() => setAsking(false)}>
          <p>
            Look for {naira(s.reached_kobo ?? s.amount_kobo)} in your {s.name} app around {saleTime(s.occurred_at)} on {payoutDay(s.occurred_at)} first. If it is not there, Taskiem keeps it under Leaks until it arrives, and gives you a message to send {s.name}.
          </p>
          <ErrorBox error={act.error} />
          <div className="toolbar">
            <button type="button" onClick={() => setAsking(false)}>
              Cancel
            </button>
            <button type="button" className="primary" disabled={act.busy} onClick={() => void say(true)}>
              It did not arrive
            </button>
          </div>
        </Modal>
      )}
    </>
  );
}

/** The overview's line for the terminals' last day, once there is one. */
export function LastTerminalDayLine() {
  const r = useLoad(() => get<TerminalDays>(TERMINAL_DAYS_PATH).catch(() => undefined), []);
  const d = r.data?.days[0];
  if (!d) return null;
  const st = terminalDayState(d);
  return (
    <Link className="list-row" to="/money/payouts" data-testid="overview-terminals">
      <span className={st.tone === "danger" ? "list-icon warn" : "list-icon"}>
        <Icon name="money" />
      </span>
      <span className="grow">
        <span className="title">Into your {d.name} account</span>
        <span className="sub">
          {naira(d.reached_kobo)}, {dateLabel(d.day)}: {st.label.toLowerCase()}
        </span>
      </span>
      <Icon name="chevron" className="go" />
    </Link>
  );
}
