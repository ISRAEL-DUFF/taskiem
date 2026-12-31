// Money > Paid to your bank (docs/spec/reconciliation-plan.md, R1): what
// each payment company says it paid to the business's bank, what it still
// holds, and "I didn't get this" on one payout, with the words to send the
// company. No bank statement is asked for. The app shows the same
// (mobile/lib/chat/payouts_page.dart).
import { useCallback, useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { get, post } from "../api";
import { useAuth } from "../auth";
import { Split, useSplit } from "../frame";
import { Icon } from "../icons";
import { naira } from "../lib/invoices";
import { moneyAccess } from "../lib/money";
import { PAYOUTS_PATH, canBeMissing, goneLine, heldLine, listedLine, payoutAmount, payoutDay, payoutHead, payoutLine, payoutState, payoutTo, payoutsPath, toAsk, unheardLine, unlistedLine, type Payout, type PayoutList, type PayoutOne } from "../lib/payouts";
import { toast } from "../toast";
import { EmptyState, ErrorBox, Item, Items, Modal, PageHeader, Row, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import { TERMINAL_DAYS_PATH, type TerminalDays } from "../lib/terminals";
import { MoneyTabs } from "./Money";
import { TerminalDaysSection } from "./MoneyTerminals";

/** /money/payouts and /money/payouts/:id: the payouts, and one of them; on a
 * wide window the one beside the list. */
export function PayoutsPage() {
  const { id } = useParams();
  const split = useSplit();
  // "I didn't get this" on the open one shows on its row at once.
  const [changed, setChanged] = useState(0);
  const onChanged = useCallback(() => setChanged((n) => n + 1), []);
  if (!split) return id ? <MoneyPayout /> : <MoneyPayouts />;
  return <Split head={<PayoutsHead />} list={<MoneyPayouts openId={id} changed={changed} beside />} open={id && <MoneyPayout key={id} onChanged={onChanged} />} label="The open payout" closed="/money/payouts" />;
}

function PayoutsHead() {
  return (
    <>
      <PageHeader title="Paid to your bank" description="What each payment company says it paid to your bank account, and what it still holds for you. You do not need a bank statement. If a payout did not arrive, open it and say so." />
      <MoneyTabs />
    </>
  );
}

function MoneyPayouts({ openId, changed = 0, beside }: { openId?: string; changed?: number; beside?: boolean }) {
  const { can } = useAuth();
  const first = useLoad(() => get<PayoutList>(PAYOUTS_PATH), []);
  const terminals = useLoad(() => get<TerminalDays>(TERMINAL_DAYS_PATH), []);
  useEffect(() => {
    if (changed) first.reload();
  }, [changed, first.reload]);
  const onTerminals = (terminals.data?.days.length ?? 0) > 0;
  const [older, setOlder] = useState<Payout[]>([]);
  const [more, setMore] = useState<boolean | null>(null);
  const act = useAction();
  const d = first.data;
  const list = d ? [...d.settlements, ...older] : [];
  const read = d?.sources.map((s) => s.last_ok_at ?? "").sort().at(-1);
  return (
    <>
      {!beside && <PayoutsHead />}
      <ErrorBox error={first.error ?? terminals.error} />
      {!d && !first.error && <Skeleton rows={4} label="Loading the payouts…" />}
      {d?.sources.filter((s) => s.failing).map((s) => (
        <p key={s.channel} className="warning" role="note" data-testid="payouts-failing">
          {s.name} has not answered lately, so what is here may be old. <Link to="/connections">Check the connection</Link>
        </p>
      ))}
      {d?.sources.filter(goneLine).map((s) => (
        <p key={s.channel} className="warning" role="note" data-testid="payouts-gone">
          {goneLine(s)} <Link to="/connections">Connect it again</Link>
        </p>
      ))}
      {d && d.held.length > 0 && (
        <section aria-labelledby="held-h" data-testid="payouts-held">
          <h2 id="held-h">Not paid out yet</h2>
          <Items label="Held by payment companies">
            {d.held.map((h) => (
              <Row key={h.channel} icon="money" title={h.name} side={<span className="item-figure">{naira(h.kobo)}</span>} sub={<span className="sub">{heldLine(h)}, before charges</span>} />
            ))}
          </Items>
        </section>
      )}
      {d?.sources.filter(unlistedLine).map((s) => (
        <p key={s.channel} className="hint" data-testid="payouts-unlisted">
          {unlistedLine(s)}
        </p>
      ))}
      {d && list.length > 0 && (
        <section aria-labelledby="payouts-h">
          <h2 id="payouts-h">Payouts</h2>
          <Items label="Payouts to your bank">
            {list.map((p) => {
              const st = payoutState(p);
              return (
                <Item
                  key={p.id}
                  to={`/money/payouts/${encodeURIComponent(p.id)}`}
                  icon="money"
                  tone={st.tone === "danger" || st.tone === "warn" ? st.tone : undefined}
                  title={p.name}
                  side={payoutAmount(p.net_kobo, p.currency)}
                  sub={payoutLine(p)}
                  sideSub={<span className={`badge sf-status ${st.tone}`}>{st.label}</span>}
                  testid="payout-row"
                  current={p.id === openId}
                />
              );
            })}
          </Items>
          {(more ?? d.more) && (
            <button
              type="button"
              disabled={act.busy}
              onClick={() =>
                void act.run(async () => {
                  const next = await get<PayoutList>(payoutsPath(list.at(-1)?.id));
                  setOlder((o) => [...o, ...next.settlements]);
                  setMore(next.more);
                }, false)
              }
            >
              {act.busy ? "Loading…" : "Show older"}
            </button>
          )}
          <ErrorBox error={act.error} />
        </section>
      )}
      {terminals.data && <TerminalDaysSection first={terminals.data} />}
      {d && list.length === 0 && (terminals.data || terminals.error) && !(onTerminals && d.sources.length === 0) && (
        <EmptyState
          icon="money"
          action={
            d.sources.length === 0 && can("connection.manage") ? (
              <Link className="button" to="/connections">
                Connect a payment company
              </Link>
            ) : undefined
          }
        >
          {d.sources.length === 0 ? "Connect Paystack, Flutterwave, Moniepoint or OPay, and what each one paid you shows here, with the sales in it." : "No payouts yet. Each one shows here when it is made."}
        </EmptyState>
      )}
      {read && <p className="hint">Last checked: {fmtTime(read)}</p>}
    </>
  );
}

function MoneyPayout({ onChanged }: { onChanged?: () => void }) {
  const { id = "" } = useParams();
  const { can } = useAuth();
  const manage = moneyAccess(can).manage;
  const path = `${PAYOUTS_PATH}/${encodeURIComponent(id)}`;
  const r = useLoad(() => get<PayoutOne>(path), [path]);
  const [asking, setAsking] = useState(false);
  const act = useAction();
  const p = r.data?.settlement;
  const st = p && payoutState(p);
  const say = (missing: boolean) =>
    act.run(async () => {
      await post(`${path}/missing`, { missing });
      setAsking(false);
      toast(missing ? "Kept. Send the message below to get an answer." : "Taken back");
      r.reload();
      onChanged?.();
    }, false);
  return (
    <>
      <p className="crumbs">
        <Link to="/money/payouts" aria-label="Back to Paid to your bank">
          Paid to your bank
        </Link>
      </p>
      <PageHeader title={p ? `Payout from ${p.name}` : "Payout"} />
      <ErrorBox error={r.error} />
      {!p && !r.error && <Skeleton rows={4} label="Loading the payout…" />}
      {p && st && r.data && (
        <>
          <section className="hero" aria-label="The payout" data-testid="payout-hero">
            <div className="hero-top">
              <span className="hero-label">{p.status === "paid" && !p.missing_at ? "Paid to" : "To"} {payoutTo(p)}</span>
              <span className="hero-tag">{st.label}</span>
            </div>
            <div className="hero-amount">{payoutAmount(p.net_kobo, p.currency)}</div>
            <p className="hero-sub">{payoutHead(p)}</p>
          </section>
          <dl className="money-panel payout-sum" data-testid="payout-sum">
            {p.gross_kobo !== undefined && (
              <div>
                <dt>Customers paid</dt>
                <dd>{payoutAmount(p.gross_kobo, p.currency)}</dd>
              </div>
            )}
            {p.fee_kobo !== undefined && (
              <div>
                <dt>{p.name}'s charges</dt>
                <dd>− {payoutAmount(p.fee_kobo, p.currency)}</dd>
              </div>
            )}
            {p.taken_kobo > 0 && (
              <div>
                <dt>Also taken off, such as refunds</dt>
                <dd>− {payoutAmount(p.taken_kobo, p.currency)}</dd>
              </div>
            )}
            <div>
              <dt>Payout number</dt>
              <dd>{p.payout_id}</dd>
            </div>
          </dl>
          {toAsk(p) && (
            <section className="card" aria-labelledby="ask-h" data-testid="payout-ask">
              <h2 id="ask-h">Ask {p.name}</h2>
              <p>{r.data.ask}</p>
              <div className="toolbar">
                <button
                  type="button"
                  className="primary"
                  onClick={() =>
                    void act.run(async () => {
                      await navigator.clipboard.writeText(r.data?.ask ?? "");
                      toast("Message copied");
                    }, false)
                  }
                >
                  Copy message
                </button>
                {p.missing_at && manage && (
                  <button type="button" disabled={act.busy} onClick={() => void say(false)}>
                    It has arrived
                  </button>
                )}
              </div>
            </section>
          )}
          {manage && canBeMissing(p) && (
            <button type="button" onClick={() => setAsking(true)} data-testid="payout-missing">
              I didn't get this
            </button>
          )}
          {!asking && <ErrorBox error={act.error} />}
          <section aria-labelledby="payments-h">
            <h2 id="payments-h">Sales in it</h2>
            {unheardLine(p) && <p className="hint">{unheardLine(p)}</p>}
            {r.data.payments.length > 0 && listedLine(p) && <p className="hint">{listedLine(p)}</p>}
            {r.data.payments.length === 0 ? (
              <p className="hint">{listedLine(p) || `${p.name} has not listed the sales in this payout.`}</p>
            ) : (
              <Items label="Sales in this payout">
                {r.data.payments.map((x) =>
                  x.entry_id ? (
                    <Item key={x.reference} to={`/money/transactions/${encodeURIComponent(x.entry_id)}`} icon="transactions" title={x.occurred_at ? payoutDay(x.occurred_at) : "Payment"} side={payoutAmount(x.amount_kobo, p.currency)} sub={x.reference} testid="payout-sale" />
                  ) : (
                    <Row key={x.reference} icon="transactions" title={x.occurred_at ? payoutDay(x.occurred_at) : "Payment"} side={<span className="item-figure">{payoutAmount(x.amount_kobo, p.currency)}</span>} sub={<span className="sub">{x.reference}</span>} testid="payout-sale" />
                  ),
                )}
              </Items>
            )}
            {p.payments > r.data.payments.length && <p className="hint">The newest {r.data.payments.length} of {p.payments} are shown.</p>}
          </section>
        </>
      )}
      {asking && p && (
        <Modal title="Didn't get this payout?" onClose={() => setAsking(false)}>
          <p>
            Check your bank for {payoutAmount(p.net_kobo, p.currency)} around {payoutDay(p.settled_at)} first. If it is not there, Taskiem keeps it under Leaks until it arrives, and gives you a message to send {p.name}.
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

/** The overview's line to this page: the last payout, once there is one. */
export function LastPayoutLine() {
  const r = useLoad(() => get<PayoutList>(PAYOUTS_PATH).catch(() => undefined), []);
  const p = r.data?.settlements[0];
  if (!p) return null;
  const st = payoutState(p);
  return (
    <Link className="list-row" to="/money/payouts" data-testid="overview-payouts">
      <span className={st.tone === "danger" || st.tone === "warn" ? "list-icon warn" : "list-icon"}>
        <Icon name="money" />
      </span>
      <span className="grow">
        <span className="title">Paid to {payoutTo(p)}</span>
        <span className="sub">
          {payoutAmount(p.net_kobo, p.currency)} from {p.name}, {payoutDay(p.settled_at)}: {st.label.toLowerCase()}
        </span>
      </span>
      <Icon name="chevron" className="go" />
    </Link>
  );
}
