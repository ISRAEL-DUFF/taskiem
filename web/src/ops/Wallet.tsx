// Wallets (docs/operator-console.md#wallets): how Taskiem's do as a whole,
// and one business's. States, dates, counts and kinds of error: never a
// balance, who paid or was paid, or an account number.

import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { naira } from "../lib/invoices";
import { toast } from "../toast";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { many } from "./business";
import { useCan } from "./can";
import { opsGet, withStepUp, type MoneyHealth, type OpsPurchase, type OpsWalletState, type WalletProblem } from "./client";
import { Purchases } from "./Bills";
import { Frozen } from "./Frozen";
import { Holds } from "./Holds";
import { healthLines, lateWords, numberWords, outWords, sentWords, sweepWords, wrongWords } from "./wallet";
import { when } from "./work";

export function Wallets() {
  const can = useCan();
  return (
    <>
      <h1>Wallets</h1>
      <Health />
      {can("wallet.view") && <Holds />}
      {can("wallet.view") && <Frozen />}
      {can("wallet.view") && <Trouble />}
    </>
  );
}

function Health() {
  const can = useCan();
  const { data, error } = useLoad(() => opsGet<MoneyHealth>("/money/health"), []);
  if (!data) return <>{error ? <ErrorBox error={error} /> : <div className="empty">Loading…</div>}</>;
  const late = lateWords(data.late);
  return (
    <section className="card ops-lines" aria-labelledby="ops-wallet-health" data-testid="ops-wallet-health">
      <h2 id="ops-wallet-health">How they are</h2>
      <p>{many(data.wallets.wallets, "wallet")}, businesses’ and people’s.</p>
      <dl className="kv">
        {healthLines(data, when).map((l) => (
          <div key={l.what}>
            <dt>{l.what}</dt>
            <dd>
              <span className={`badge ${l.ok ? "active" : "failed"}`}>{l.ok ? "Fine" : "Look"}</span> {l.text}
            </dd>
          </div>
        ))}
        <div>
          <dt>Payments out, stuck</dt>
          <dd>
            {late.length === 0 ? "None." : `${late.join(", ")}: nobody knows yet how ${late.length === 1 && late[0]?.startsWith("1 ") ? "it" : "they"} ended.`}{" "}
            {late.length > 0 && (can("money.alarms") ? <Link to="/ops/money">Settle them</Link> : "Finance settles them.")}
          </dd>
        </div>
      </dl>
    </section>
  );
}

function Trouble() {
  const { data, error } = useLoad(() => opsGet<{ wallets: WalletProblem[]; more: boolean }>("/money/wallets"), []);
  return (
    <section aria-labelledby="ops-wallet-trouble">
      <h2 id="ops-wallet-trouble">Businesses to look at</h2>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data?.wallets.length === 0 && <div className="empty">Every business’s wallet does what it should.</div>}
      {data && data.wallets.length > 0 && (
        <table className="cards" aria-label="Businesses whose wallet has something wrong">
          <thead>
            <tr>
              <th>Business</th>
              <th>What is wrong</th>
              <th>Since</th>
            </tr>
          </thead>
          <tbody>
            {data.wallets.map((p) => (
              <tr key={p.business + p.what + p.since}>
                <td className="primary">
                  <Link to={`/ops/tenants/${p.business}/wallet`}>{p.business_name}</Link>
                </td>
                <td data-label="What is wrong">{wrongWords(p.what)}</td>
                <td data-label="Since">{when(p.since)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {data?.more && <p className="hint">There are more than these 500.</p>}
    </section>
  );
}

/** One business's wallet. */
export function Wallet() {
  const { id = "" } = useParams();
  const can = useCan();
  const { data, error, reload } = useLoad(() => opsGet<{ tenant: { id: string; name: string }; wallet: OpsWalletState | null; purchases: OpsPurchase[] }>(`/tenants/${id}/wallet`), [id]);
  if (!data) return <>{error ? <ErrorBox error={error} /> : <div className="empty">Loading…</div>}</>;
  const { tenant, wallet: x } = data;
  return (
    <>
      <p className="crumbs">
        <Link to={`/ops/tenants/${tenant.id}`}>{tenant.name}</Link>
      </p>
      <h1>Wallet</h1>
      {!x ? (
        <>
          <div className="empty">It has no Taskiem wallet. Its owner opens one in Payments.</div>
          <Holds tenant={tenant.id} />
          <Frozen of={{ tenant: tenant.id }} />
        </>
      ) : (
        <>
          <p className="hint">What it holds, who paid it and its account numbers are not shown: its owner sees them in Payments.</p>
          <ErrorBox error={error} />
          <div className="ops-cards">
            <State x={x} id={tenant.id} onDone={reload} />
            <Reading x={x} id={tenant.id} onDone={reload} />
            <Out x={x} alarms={can("money.alarms")} />
            <Holds tenant={tenant.id} onDone={reload} />
            <Frozen of={{ tenant: tenant.id }} />
          </div>
        </>
      )}
      {data.purchases.length > 0 && (
        <section className="card" aria-label="Airtime and bills">
          <h2>Airtime and bills</h2>
          <p className="hint">The latest 10 of the last 30 days.</p>
          <Purchases list={data.purchases} />
        </section>
      )}
    </>
  );
}

function State({ x, id, onDone }: { x: OpsWalletState; id: string; onDone: () => void }) {
  const rows: [string, string | false][] = [
    ["Opened", when(x.opened_at)],
    ["For", x.mode === "test" && "Test money only"],
    ["Tier", x.tier ?? false],
    ["Account number", x.has_number ? `Yes${x.bank ? `, at ${x.bank}` : ""}` : `None. ${numberWords(x.problem)}`],
    ["Withdraws to", x.bank_set ? "A bank account it gave" : "No bank account given yet"],
    ["By itself", sweepWords(x)],
    ["Large withdrawals", x.two_approvers && "Take two people in the business"],
    ["Waiting", x.change_waiting && "A change to its withdrawals waits for someone in the business. Until then the old way stays."],
  ];
  return (
    <section className="card" aria-label="State">
      <h2>State</h2>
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
      {!x.has_number && <AskNumber id={id} onDone={onDone} />}
    </section>
  );
}

type Act = { id: string; onDone: () => void };

function AskNumber({ id, onDone }: Act) {
  const can = useCan();
  const [reason, setReason] = useState("");
  const [open, setOpen] = useState(false);
  const act = useAction();
  if (!can("wallet.help")) return null;
  if (!open)
    return (
      <p>
        <button type="button" onClick={() => setOpen(true)}>
          Ask iswallet for the number again
        </button>
      </p>
    );
  return (
    <form
      aria-label="Ask iswallet for the number again"
      onSubmit={(e) => {
        e.preventDefault();
        void act.run(async () => {
          const out = await withStepUp<{ came: string }>("ops.wallet.number", id, `/tenants/${id}/wallet/number`, { reason: reason.trim() });
          toast(out.came === "issued" ? "It has an account number now. Its owner sees it in Payments." : "iswallet refused again. Why is on this page.");
          setOpen(false);
          onDone();
        }, false);
      }}
    >
      <Field label="Why (the business can read it in its audit log)" hint="There is never a second number: asking twice is safe.">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} autoFocus />
      </Field>
      <ErrorBox error={act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !reason.trim()}>
          Ask with passkey
        </button>
        <button type="button" onClick={() => setOpen(false)}>
          Cancel
        </button>
      </p>
    </form>
  );
}

const BACK = [7, 30, 90];

function Reading({ x, id, onDone }: { x: OpsWalletState } & Act) {
  const can = useCan();
  const [days, setDays] = useState(7);
  const [reason, setReason] = useState("");
  const [came, setCame] = useState("");
  const act = useAction();
  const r = x.read_back;
  return (
    <section className="card" aria-label="Payments into it">
      <h2>Payments into it</h2>
      <p>iswallet tells Taskiem of each at once. In case it does not, Taskiem reads the last two days back every 15 minutes.</p>
      {r && (
        <dl className="kv">
          <div>
            <dt>Last read back</dt>
            <dd>{r.last_ok_at ? when(r.last_ok_at) : "Never yet"}</dd>
          </div>
          {r.failures > 0 && (
            <div>
              <dt>Since then</dt>
              <dd>
                Failed {r.failures === 1 ? "once" : `${r.failures} times`}. {r.fault?.http ? `iswallet answered ${r.fault.http}.` : "iswallet did not answer."}
              </dd>
            </div>
          )}
          <div>
            <dt>Found this way</dt>
            <dd>{r.found ? many(r.found, "payment") : "None"}</dd>
          </div>
          {r.missed_on && (
            <div>
              <dt>Last not told of</dt>
              <dd>{r.missed_on}</dd>
            </div>
          )}
        </dl>
      )}
      {came && (
        <p role="status">
          <strong>{came}</strong>
        </p>
      )}
      {can("wallet.help") && (
        <form
          aria-label="Read back further"
          onSubmit={(e) => {
            e.preventDefault();
            setCame("");
            void act.run(async () => {
              const out = await withStepUp<{ read: number; found: number; all: boolean }>("ops.wallet.read_back", `${id}/${days}`, `/tenants/${id}/wallet/read-back`, { days, reason: reason.trim() });
              setCame(
                `iswallet has ${many(out.read, "payment")} in ${days} days. ${out.found ? `${many(out.found, "was", "were")} missing here, and recorded now.` : "All were recorded already."}${out.all ? "" : " There were more than it can list at once: some were not read."}`,
              );
              setReason("");
              onDone();
            }, false);
          }}
        >
          <Field label="Read back" hint="When someone paid it and the payment does not show. What is recorded already stays as it is.">
            <select value={days} onChange={(e) => setDays(Number(e.target.value))}>
              {BACK.map((d) => (
                <option key={d} value={d}>
                  The last {d} days
                </option>
              ))}
            </select>
          </Field>
          <Field label="Why (the business can read it in its audit log)">
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
          </Field>
          <ErrorBox error={act.error} />
          <button type="submit" disabled={act.busy || !reason.trim()}>
            {act.busy ? "Reading…" : "Read back with passkey"}
          </button>
        </form>
      )}
    </section>
  );
}

function Out({ x, alarms }: { x: OpsWalletState; alarms: boolean }) {
  return (
    <section className="card" aria-label="Withdrawals">
      <h2>Withdrawals</h2>
      <p>
        {x.withdrawals_waiting.count ? `${many(x.withdrawals_waiting.count, "withdrawal")} on the way${x.withdrawals_waiting.oldest ? `, the oldest since ${when(x.withdrawals_waiting.oldest)}` : ""}.` : "None on the way."}
        {x.withdrawals_failed > 0 && ` ${x.withdrawals_failed} not paid in 30 days.`}
      </p>
      {x.trouble.length > 0 && (
        <>
          <h3>Failed or stopped, in 30 days</h3>
          <ul data-testid="ops-wallet-trouble">
            {x.trouble.map((t) => (
              <li key={t.run_id}>
                <Link to={`/ops/runs/${t.run_id}`}>{t.sweep ? "Automatic sweep" : "Withdrawal"}</Link>, {when(t.started_at)}:{" "}
                {t.status === "needs_reconciliation" ? <>nobody knows if it was paid. {alarms ? <Link to="/ops/money">Settle it</Link> : "Finance settles it."}</> : t.fault ? outWords(t.fault) : "failed."}
              </li>
            ))}
          </ul>
        </>
      )}
      {x.withdrawals.length > 0 && (
        <>
          <h3>The last ones sent</h3>
          <ul className="ops-bills">
            {x.withdrawals.map((s, i) => (
              <li key={i}>
                <span>
                  {s.amount_kobo === null ? "Amount not known" : naira(s.amount_kobo)} <span className={`badge ${s.status === "settled" ? "completed" : s.status === "pending" ? "running" : "failed"}`}>{sentWords(s.status)}</span>
                </span>
                <span className="hint">{when(s.at)}</span>
              </li>
            ))}
          </ul>
        </>
      )}
    </section>
  );
}
