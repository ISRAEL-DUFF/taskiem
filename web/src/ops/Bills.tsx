// Airtime, data, electricity and TV (docs/operator-console.md#airtime-and-bills),
// and riders' pay and cash that stand still (#rider-pay). A meter's token is
// never shown here, only sent again to whoever bought it.

import { useState, type FormEvent } from "react";
import { Link, useParams } from "react-router-dom";
import { naira } from "../lib/invoices";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { betweenWords, billerWords, boughtWords, cameWords, categoryWords, fromWalletWords, purchaseStatus, riderPayWords, whyWords } from "./bills";
import { useCan } from "./can";
import { opsGet, opsPost, withStepUp, type OpsBiller, type OpsLinkBills, type OpsPurchase, type OpsRiderPay, type OpsWalletPays } from "./client";
import { BusinessLink } from "./Orders";
import { Ask, Remind } from "./Remind";
import { mayAsk, when } from "./work";

export function Bills() {
  const { data, error } = useLoad(() => opsGet<{ billers: OpsBiller[]; between: OpsLinkBills; from_wallets: OpsWalletPays }>("/purchases"), []);
  return (
    <>
      <h1>Airtime and bills</h1>
      <FindPurchase />
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && <Billers list={[...data.billers].sort((a, b) => Number(b.failing) - Number(a.failing))} />}
      {data && <Counts title="Orders and invoices paid from a wallet" lines={fromWalletWords(data.from_wallets)} oldest={data.from_wallets.oldest} />}
      {data && <Counts title="Bills between linked businesses" lines={betweenWords(data.between)} oldest={data.between.oldest} unknown={data.between.unknown > 0} />}
    </>
  );
}

function FindPurchase() {
  const [number, setNumber] = useState("");
  const [found, setFound] = useState<OpsPurchase[] | null>(null);
  const act = useAction();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    setFound(null);
    void act.run(async () => setFound((await opsPost<{ purchases: OpsPurchase[] }>("/purchases/find", { number: number.trim() })).purchases), false);
  };
  return (
    <section className="card" aria-labelledby="ops-find-purchase">
      <h2 id="ops-find-purchase">Find a purchase</h2>
      <form onSubmit={submit}>
        <Field label="Number on the receipt" hint="The 12 characters after Reference, or the address of the purchase in Taskiem. Without one, open the business’s wallet or the person’s account: their latest are there.">
          <input value={number} onChange={(e) => setNumber(e.target.value)} maxLength={300} autoComplete="off" />
        </Field>
        <ErrorBox error={act.error} />
        <button type="submit" className="primary" disabled={act.busy || !number.trim()}>
          Find
        </button>
      </form>
      {found?.length === 0 && <p role="status">No purchase of airtime, data, electricity or TV has that number.</p>}
      {found && found.length > 0 && <Purchases list={found} />}
    </section>
  );
}

/** Purchases, each to its page. */
export function Purchases({ list }: { list: OpsPurchase[] }) {
  return (
    <ul data-testid="ops-purchases">
      {list.map((p) => (
        <li key={p.id}>
          <Link to={`/ops/purchases/${p.id}`}>{boughtWords(p)}</Link>, {naira(p.amount_kobo)}. {purchaseStatus(p)}. <span className="hint">{when(p.at)}</span>
        </li>
      ))}
    </ul>
  );
}

function Billers({ list }: { list: OpsBiller[] }) {
  return (
    <section aria-labelledby="ops-billers">
      <h2 id="ops-billers">How billers do</h2>
      {list.length === 0 ? (
        <div className="empty">Nothing was bought in the last 7 days.</div>
      ) : (
        <table className="cards" aria-label="Billers, over the last 7 days">
          <thead>
            <tr>
              <th>Biller</th>
              <th>Last 24 hours</th>
              <th>Last 7 days</th>
              <th>On the way over an hour</th>
            </tr>
          </thead>
          <tbody>
            {list.map((b) => (
              <tr key={b.category + b.biller}>
                <td className="primary">
                  {b.biller} <span className="hint">{categoryWords(b.category)}</span> {b.failing && <span className="badge failed">Failing</span>}
                </td>
                <td data-label="Last 24 hours">{billerWords(b.day, b.day_failed, b.day_theirs)}</td>
                <td data-label="Last 7 days">{billerWords(b.week, b.week_failed, b.week_theirs)}</td>
                <td data-label="On the way over an hour">{b.waiting ? `${b.waiting}, the oldest since ${when(b.oldest ?? "")}` : "None"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <p className="hint">Failing: more than half of five or more in a day. Purchases stopped by the buyer’s side (too little money, a limit, a wrong number, a hold) are left out of that.</p>
    </section>
  );
}

function Counts({ title, lines, oldest, unknown }: { title: string; lines: string[]; oldest: string | null; unknown?: boolean }) {
  const can = useCan();
  return (
    <section className="card" aria-label={title}>
      <h2>{title}</h2>
      {lines.map((l) => (
        <p key={l}>{l}</p>
      ))}
      {oldest && <p className="hint">The oldest of those that wait is from {when(oldest)}.</p>}
      {unknown && <p>{can("money.alarms") ? <Link to="/ops/money">Settle those nobody knows the end of</Link> : "Finance settles those nobody knows the end of."}</p>}
    </section>
  );
}

/** One purchase. */
export function Purchase() {
  const { id = "" } = useParams();
  const can = useCan();
  const { data, error, reload } = useLoad(() => opsGet<{ purchase: OpsPurchase }>(`/purchases/${id}`), [id]);
  const [came, setCame] = useState("");
  if (!data) return <>{error ? <ErrorBox error={error} /> : <div className="empty">Loading…</div>}</>;
  const p = data.purchase;
  const rows: [string, React.ReactNode][] = [
    ["Bought by", p.business ? <Link to={`/ops/tenants/${p.business.id}/wallet`}>{p.business.name}</Link> : can("person.view") ? <Link to={`/ops/accounts/${p.person}`}>A person, from their own wallet</Link> : "A person, from their own wallet"],
    ["Amount", naira(p.amount_kobo)],
    ["When", when(p.at)],
    ["How it stands", purchaseStatus(p) + (p.ended_at && p.status !== "sending" ? `, ${when(p.ended_at)}` : "")],
    ["Why", whyWords(p)],
    ["Token", p.category === "electricity" && p.prepaid && p.status === "paid" && (p.has_token ? "Kept for its buyer. It is not shown here." : "None came. Ask iswallet again.")],
    ["Run", p.business && p.run_id && can("work.view") && <Link to={`/ops/runs/${p.run_id}`}>Its workflow run</Link>],
  ];
  const look = p.run_id && p.status !== "rejected" && p.status !== "waiting_ok";
  return (
    <>
      <p className="crumbs">
        <Link to="/ops/bills">Airtime and bills</Link>
      </p>
      <h1>{boughtWords(p)}</h1>
      <p className="hint">Reference {p.reference}. Whose number it was bought for is not shown.</p>
      <ErrorBox error={error} />
      <section className="card" aria-label="Purchase">
        <dl className="kv">
          {rows.map(
            ([k, v]) =>
              v && (
                <div key={k}>
                  <dt>{k}</dt>
                  <dd>{v}</dd>
                </div>
              ),
          )}
        </dl>
        {p.stuck && (
          <p>
            Nobody knows how it ended. {can("money.alarms") ? <Link to="/ops/money">Two people settle it in Money alarms</Link> : "Finance settles it."}
          </p>
        )}
        {came && (
          <p role="status">
            <strong>{came}</strong>
          </p>
        )}
        {look && <LookAgain id={p.id} onDone={(words) => (setCame(words), reload())} />}
        {p.has_token && p.status === "paid" && <TokenAgain p={p} onDone={reload} />}
      </section>
    </>
  );
}

function LookAgain({ id, onDone }: { id: string; onDone: (words: string) => void }) {
  const can = useCan();
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const act = useAction();
  if (!can("wallet.help")) return null;
  if (!open)
    return (
      <p>
        <button type="button" onClick={() => setOpen(true)}>
          Ask iswallet again
        </button>
      </p>
    );
  return (
    <form
      aria-label="Ask iswallet again"
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => {
          const out = await withStepUp<{ came: string; did: string; provider: string }>("ops.purchase.look", id, `/purchases/${id}/look`, { reason: reason.trim() });
          setOpen(false);
          setReason("");
          onDone(cameWords(out));
        }, false);
      }}
    >
      <Field label="Why (the buyer’s own log keeps it)" hint="Nothing is bought twice. When iswallet knows how it ended, the purchase goes on and its buyer is told.">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} autoFocus />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !reason.trim()}>
          {act.busy ? "Asking…" : "Ask with passkey"}
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}

function TokenAgain({ p, onDone }: { p: OpsPurchase; onDone: () => void }) {
  if (p.token_sent_again_at && !mayAsk(p.token_sent_again_at)) return <p className="hint">The token was sent again {when(p.token_sent_again_at)}. It can be sent again a day later.</p>;
  return (
    <Ask
      op="ops.purchase.token"
      target={p.id}
      path={`/purchases/${p.id}/token`}
      needs="wallet.help"
      button="Send the token again"
      hint="It goes to whoever bought it, in their chat with Taskiem and as a notice that opens the purchase. You do not see it."
      label="Why (the buyer’s own log keeps it)"
      send="Send with passkey"
      done="Its token is on its way to the buyer."
      onDone={onDone}
    />
  );
}

type Stuck = { businesses: OpsRiderPay[]; has_more: boolean };

/** Businesses whose riders' pay, or the cash their riders hold, stands still. */
export function RiderPay() {
  const can = useCan();
  const [offset, setOffset] = useState(0);
  const { data, error, reload } = useLoad(() => opsGet<Stuck>(`/rider-pay?offset=${offset}`), [offset]);
  return (
    <>
      <h1>Rider pay</h1>
      <p className="hint">Businesses whose payouts to riders stopped, or whose riders hold cash past the business’s own limit, the longest first. Only the business can say a payout was not paid, or take the cash in: you can remind it.</p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data?.businesses.length === 0 && <div className="empty">{offset ? "No more." : "No rider’s pay or cash stands still."}</div>}
      {data?.businesses.map((b) => (
        <section className="card" key={b.tenant_id} aria-label={b.tenant_name} data-testid="ops-rider-pay-row">
          <h2>
            <BusinessLink tenant={{ id: b.tenant_id, name: b.tenant_name }} />
          </h2>
          <ul>
            {riderPayWords(b).map((l) => (
              <li key={l}>{l}</li>
            ))}
          </ul>
          <p className="hint">
            The oldest since {when(b.oldest)}.{b.tenant_status !== "active" && ` The business is ${b.tenant_status}.`}
          </p>
          {b.unsure > 0 && <p>{can("money.alarms") ? <Link to="/ops/money">Settle those nobody knows the end of</Link> : "Finance settles those nobody knows the end of."}</p>}
          {b.stopped + b.riders_late > 0 && (
            <Remind
              op="ops.rider_pay.remind"
              target={b.tenant_id}
              path={`/tenants/${b.tenant_id}/rider-pay/remind`}
              needs="wallet.help"
              askedAt={b.asked_at}
              onDone={reload}
              hint="Those who look after its riders are told what waits for them, in Taskiem and on their chats. Once a day at most."
            />
          )}
        </section>
      ))}
      {(offset > 0 || data?.has_more) && (
        <div className="toolbar">
          <button disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - 50))}>
            Before
          </button>
          <button disabled={!data?.has_more} onClick={() => setOffset(offset + 50)}>
            Next
          </button>
        </div>
      )}
    </>
  );
}
