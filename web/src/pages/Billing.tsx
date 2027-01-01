import { useEffect, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { ApiError, del, get, post } from "../api";
import { ErrorBox, Items, PageHeader, Row, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import {
  blockerLines,
  featureNames,
  isUpgrade,
  meters,
  paidWords,
  naira,
  statusText,
  tiers,
  type Banner,
  type BillingOverview,
  type PaymentStatus,
  type Plan,
} from "../lib/billing";

interface Checkout {
  checkout_url?: string;
  paid: boolean;
}

interface Change {
  effective: "now" | "on_payment" | "period_end";
  checkout_url?: string;
  card_refused?: boolean;
}

/** How the payment named in the address stands (the payment page sends a
 * person back with it), asked until the bank has answered. */
function usePayment(settled: () => void): PaymentStatus | "late" | null {
  const [params] = useSearchParams();
  const ref = params.get("reference") ?? "";
  const [status, setStatus] = useState<PaymentStatus | "late" | null>(ref ? "pending" : null);
  useEffect(() => {
    if (!ref) return;
    let gone = false;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const ask = async (n: number) => {
      const got = await post<{ status: PaymentStatus }>(`/v1/billing/payments/${encodeURIComponent(ref)}/check`, {}).catch((e) => (e instanceof ApiError && e.status === 404 ? { status: null } : { status: "pending" as const }));
      if (gone) return;
      if (got.status !== "pending") {
        setStatus(got.status);
        settled();
        return;
      }
      if (n === 10) setStatus("late");
      if (n < 60) timer = setTimeout(() => void ask(n + 1), n < 10 ? 3000 : 20000);
    };
    void ask(1);
    return () => {
      gone = true;
      clearTimeout(timer);
    };
    // Once for each payment: settled reads the page again.
  }, [ref]);
  return status;
}

const day = (s?: string) => (s ? new Date(s).toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" }) : "—");

/** Settings > Billing: plan, usage, invoices and payment (docs/billing.md). */
export function Billing() {
  const { data, error, reload } = useLoad(() => get<BillingOverview>("/v1/billing"), []);
  const [interval, setInterval] = useState<"monthly" | "annual">("monthly");
  const [blockers, setBlockers] = useState<string[]>([]);
  const [note, setNote] = useState("");
  const [another, setAnother] = useState(""); // where to pay when the saved card was refused
  const act = useAction();
  const paid = usePayment(reload);
  if (!data) return error ? <ErrorBox error={error} /> : <Skeleton />;
  const sub = data.subscription;

  const go = (url?: string) => {
    if (url) window.location.assign(url);
  };
  const choose = (p: Plan) =>
    act.run(async () => {
      setBlockers([]);
      setNote("");
      setAnother("");
      try {
        if (sub && sub.status !== "active") {
          // From a trial, after cancelling, or with a bill unpaid, choosing a
          // plan is paying for it.
          const r = await post<Checkout>("/v1/billing/checkout", { plan: p.id, interval });
          if (r.paid) reload();
          else go(r.checkout_url);
          return;
        }
        const card = data.payment_method;
        if (sub && card && isUpgrade(tiers, data.plan, sub.interval, p, interval)) {
          const price = naira(Math.round((interval === "annual" ? p.annual_kobo : p.monthly_kobo) * (1 + data.vat_percent / 100)));
          if (
            !window.confirm(
              `Move to ${p.name} now? It is ${price} a ${interval === "annual" ? "year" : "month"} with VAT, less what is left of your present plan. It is taken now from your ${card.brand} card ending ${card.last4}.`,
            )
          )
            return;
        }
        const r = await post<Change>("/v1/billing/plan", { plan: p.id, interval });
        if (r.card_refused) {
          setNote("Your card was refused, so nothing was taken and your plan has not changed.");
          setAnother(r.checkout_url ?? "");
          reload();
        } else if (r.effective === "on_payment" && !r.checkout_url) {
          setNote("Your bank has not answered yet. Your plan changes when it does. Do not press again: look here in a few minutes.");
          reload();
        } else if (r.effective === "on_payment") go(r.checkout_url);
        else {
          setNote(r.effective === "period_end" ? `The ${p.name} plan starts at the end of this period (${day(sub?.period_end)}).` : `You are now on ${p.name}.`);
          reload();
        }
      } catch (e) {
        if (e instanceof ApiError && e.body.code === "downgrade_blocked") {
          setBlockers(blockerLines(e.body));
          return;
        }
        throw e;
      }
    }, false);
  const pay = () =>
    act.run(async () => {
      const r = await post<Checkout>("/v1/billing/checkout", data.open_invoice ? { invoice: data.open_invoice.id } : {});
      if (r.paid) reload();
      else go(r.checkout_url);
    }, false);

  const owing = sub?.status === "past_due" || sub?.status === "degraded";
  const waiting = paid === "pending" || paid === "late";
  const stay = () => act.run(async () => (await post<Change>("/v1/billing/plan", { plan: sub?.plan, interval: sub?.interval }), reload()), `You stay on ${data.plan.name}`);

  return (
    <>
      <PageHeader title="Billing" description="Your plan, what you have used this period, and your invoices." />
      {paid && (
        <div className={paid === "success" ? "notice" : "warning"} role="status" data-testid="payment-status">
          {paidWords[paid]}
        </div>
      )}
      {data.banner && !waiting && <BillingBannerView banner={data.banner} />}
      <ErrorBox error={act.error} />
      {note && (
        <p className="hint" role="status">
          {note}{" "}
          {another && (
            <button className="primary" onClick={() => go(another)}>
              Pay another way
            </button>
          )}
        </p>
      )}
      {blockers.length > 0 && (
        <div className="error" role="alert" data-testid="blockers">
          This plan is smaller than what you use. First:
          <ul>
            {blockers.map((b) => (
              <li key={b}>{b}</li>
            ))}
          </ul>
        </div>
      )}

      <section className="card">
        <h2 style={{ marginTop: 0 }}>Your plan: {data.plan.name}</h2>
        {!data.enabled ? (
          <p className="hint">Billing is off on this deployment: every limit is your operator&apos;s and every feature is on.</p>
        ) : data.inherited ? (
          <p className="hint">Your business is on its partner&apos;s plan.</p>
        ) : sub ? (
          <dl className="kv">
            <dt>Status</dt>
            <dd data-testid="billing-status">{statusText[sub.status]}</dd>
            {sub.status === "trial" && (
              <>
                <dt>Trial ends</dt>
                <dd>{day(sub.trial_end)}</dd>
              </>
            )}
            {sub.status !== "trial" && (
              <>
                <dt>Period</dt>
                <dd>
                  {day(sub.period_start)} to {day(sub.period_end)} ({sub.interval})
                </dd>
              </>
            )}
            {data.pending_plan && !sub.cancel_at_period_end && (
              <>
                <dt>From {day(sub.period_end)}</dt>
                <dd>{data.pending_plan.name}</dd>
              </>
            )}
            {sub.cancel_at_period_end && (
              <>
                <dt>Ends</dt>
                <dd>
                  {day(sub.status === "trial" ? sub.trial_end : sub.period_end)}{" "}
                  <button disabled={act.busy} onClick={() => void act.run(async () => (await post("/v1/billing/cancel", { resume: true }), reload()), "Your plan goes on")}>
                    Keep my subscription
                  </button>
                </dd>
              </>
            )}
            {sub.credit_kobo > 0 && (
              <>
                <dt>Credit</dt>
                <dd>{naira(sub.credit_kobo)}</dd>
              </>
            )}
            <dt>Payment method</dt>
            <dd>{data.payment_method ? `${data.payment_method.brand} ending ${data.payment_method.last4} (expires ${data.payment_method.exp})` : "none saved: you pay each invoice"}
              {data.payment_method && (
                <>
                  {" "}
                  <button
                    disabled={act.busy}
                    onClick={() =>
                      confirm("Remove the saved card? Taskiem stops charging it. From the next bill on, you pay each one here yourself before it is due. To save another card, pay a bill with it.") &&
                      void act.run(async () => (await del("/v1/billing/card"), reload()), "Card removed")
                    }
                  >
                    Remove card
                  </button>
                </>
              )}
            </dd>
          </dl>
        ) : null}
        {data.open_invoice && !waiting && (
          <p>
            Invoice {data.open_invoice.number} for {naira(data.open_invoice.total_kobo)} is due {day(data.open_invoice.due_at)}.{" "}
            {(sub?.status === "past_due" || sub?.status === "degraded") && <>It pays for {day(data.open_invoice.period_start)} to {day(data.open_invoice.period_end)}, any days your work was paused too. </>}
            <button className="primary" disabled={act.busy} onClick={() => void pay()}>
              Pay now
            </button>
          </p>
        )}
      </section>

      <section className="card">
        <h2 style={{ marginTop: 0 }}>Usage</h2>
        <table>
          <tbody>
            {meters(data.limits, data.usage).map((m) => (
              <tr key={m.key}>
                <td>{m.label}</td>
                <td style={{ width: "40%" }}>
                  {m.fraction !== null && (
                    <div className="meter" role="meter" aria-label={m.label} aria-valuenow={m.used} aria-valuemin={0} aria-valuemax={m.limit}>
                      <div className={`meter-fill ${m.level}`} style={{ width: `${Math.round(m.fraction * 100)}%` }} />
                    </div>
                  )}
                </td>
                <td className="mono">
                  {m.used.toLocaleString()} {m.limit > 0 ? `of ${m.limit.toLocaleString()}` : "(no limit)"}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {(data.limits.max_retention_days ?? 0) > 0 && <p className="hint">What each automatic job did is kept for {data.limits.max_retention_days} days after it ends.</p>}
        {data.history.length > 0 && <History rows={data.history} title="Last days" />}
        {data.subtenant_usage && data.subtenant_usage.length > 0 && <History rows={data.subtenant_usage} title="Your customers (sub-tenants), summed" />}
      </section>

      {data.enabled && !data.inherited && sub && sub.status !== "comped" && (
        <section className="card">
          <div className="toolbar">
            <h2 className="grow" style={{ margin: 0 }}>
              Plans
            </h2>
            <label>
              Billed{" "}
              <select aria-label="Billing interval" value={interval} onChange={(e) => setInterval(e.target.value as "monthly" | "annual")}>
                <option value="monthly">monthly</option>
                <option value="annual">annually</option>
              </select>
            </label>
          </div>
          {data.placeholder_prices && <p className="hint">Prices shown are placeholders while pricing is finalised.</p>}
          <div className="plan-cards">
            {data.plans.map((p) => {
              const current = sub.status === "active" && p.id === sub.plan && interval === sub.interval;
              const billed = owing && p.id === data.open_invoice?.plan && interval === data.open_invoice.interval;
              const up = isUpgrade(tiers, data.plan, sub.interval, p, interval);
              return (
                <div key={p.id} className={`card plan-card${current || billed ? " current" : ""}`} data-testid={`plan-${p.id}`}>
                  <h3 style={{ marginTop: 0 }}>{p.name}</h3>
                  <p className="price">
                    {naira(interval === "annual" ? p.annual_kobo : p.monthly_kobo)}
                    <span className="hint"> / {interval === "annual" ? "year" : "month"} + VAT {data.vat_percent}%</span>
                  </p>
                  <ul className="hint">
                    {p.limits.max_running_runs !== undefined && <li>{p.limits.max_running_runs ? `${p.limits.max_running_runs} automatic jobs at the same moment` : "Any number of automatic jobs at once"}</li>}
                    {p.limits.max_workflows !== undefined && <li>{p.limits.max_workflows || "Unlimited"} workflows</li>}
                    {p.limits.max_retention_days !== undefined && <li>{p.limits.max_retention_days} days of history</li>}
                    {p.limits.whatsapp_templates_monthly !== undefined && <li>{p.limits.whatsapp_templates_monthly.toLocaleString()} WhatsApp messages a month to people who have not written lately</li>}
                    {Object.entries(p.features)
                      .filter(([, on]) => on)
                      .map(([f]) => (
                        <li key={f}>{featureNames[f] ?? f}</li>
                      ))}
                  </ul>
                  {current ? (
                    <>
                      <strong>Current plan</strong>
                      {data.pending_plan && (
                        <button disabled={act.busy} onClick={() => void stay()}>
                          Stay on {p.name}
                        </button>
                      )}
                    </>
                  ) : billed ? (
                    <strong>Your bill is for this plan</strong>
                  ) : (
                    <button className={up && !owing ? "primary" : ""} disabled={act.busy || waiting} onClick={() => void choose(p)}>
                      {owing ? `Pay for ${p.name} instead` : sub.status !== "active" ? `Choose ${p.name}` : up ? `Upgrade to ${p.name}` : `Move to ${p.name} at period end`}
                    </button>
                  )}
                </div>
              );
            })}
          </div>
          {sub.status !== "cancelled" && !sub.cancel_at_period_end && !waiting && (
            <p>
              <button
                disabled={act.busy}
                onClick={() => {
                  const last = day(sub.status === "trial" ? sub.trial_end : sub.period_end);
                  if (
                    window.confirm(
                      owing
                        ? "Stop your plan now? The unpaid bill is closed and you owe nothing for it. Paying people, reports and automations stop until you choose a plan again. Customer orders keep working for 30 days after your last paid day, and withdrawals always work. Everything you have is kept."
                        : `Stop your plan on ${last}? Everything works until then. After that, paying people, reports and automations stop. Customer orders keep working for 30 more days, and withdrawals always work. Everything you have is kept.`,
                    )
                  )
                    void act.run(async () => (await post("/v1/billing/cancel", {}), reload()), owing ? "Your plan has stopped" : `Your plan stops on ${last}`);
                }}
              >
                Cancel subscription
              </button>
            </p>
          )}
        </section>
      )}

      {data.invoices.length > 0 && (
        <section className="card">
          <h2 style={{ marginTop: 0 }}>Invoices</h2>
          <Items label="Invoices">
            {data.invoices.map((i) => (
              <Row
                key={i.id}
                icon="invoices"
                tone={i.status === "paid" ? "ok" : i.status === "open" ? "warn" : "muted"}
                title={i.number}
                side={<span className="item-figure">{naira(i.total_kobo)}</span>}
                sub={
                  <span className="sub">
                    {day(i.period_start)} to {day(i.period_end)} · issued {fmtTime(i.issued_at)} · VAT included{" "}
                    <span className={`badge ${i.status === "paid" ? "ok" : i.status === "open" ? "open" : "skipped"}`}>{i.status}</span>
                  </span>
                }
                testid="billing-invoice"
              >
                <a className="button small" href={`/v1/billing/invoices/${i.id}?format=html`} target="_blank" rel="noreferrer">
                  Open {i.number}
                </a>
              </Row>
            ))}
          </Items>
        </section>
      )}

      <p className="hint">
        Charged twice, or something wrong with a bill? <Link to="/you/help">Ask a person at Taskiem</Link>.
      </p>

      {!!data.credit_notes?.length && (
        <section className="card">
          <h2 style={{ marginTop: 0 }}>Credit notes</h2>
          <Items label="Credit notes">
            {data.credit_notes.map((c) => (
              <Row
                key={c.id}
                icon="invoices"
                tone="ok"
                title={c.number}
                side={<span className="item-figure">{naira(c.total_kobo)}</span>}
                sub={
                  <span className="sub">
                    {fmtTime(c.at)} · off invoice {c.invoice}
                  </span>
                }
                testid="billing-credit-note"
              >
                <a className="button small" href={`/v1/billing/credit-notes/${c.id}`} target="_blank" rel="noreferrer">
                  Open {c.number}
                </a>
              </Row>
            ))}
          </Items>
        </section>
      )}

      {!!data.refunds?.length && (
        <section className="card">
          <h2 style={{ marginTop: 0 }}>Sent back to you</h2>
          <Items label="Sent back to you">
            {data.refunds.map((r) => (
              <Row
                key={r.id}
                icon="money"
                tone={r.done ? "ok" : "warn"}
                title={r.invoice}
                side={<span className="item-figure">{r.currency === "NGN" ? naira(r.amount_kobo) : `${(r.amount_kobo / 100).toFixed(2)} ${r.currency}`}</span>}
                sub={
                  <span className="sub">
                    {fmtTime(r.at)} <span className={`badge ${r.done ? "ok" : "open"}`}>{r.done ? "Sent back" : "On its way"}</span>
                  </span>
                }
                testid="billing-refund"
              />
            ))}
          </Items>
        </section>
      )}
    </>
  );
}

function History({ rows, title }: { rows: BillingOverview["history"]; title: string }) {
  return (
    <>
      <h3>{title}</h3>
      <table>
        <thead>
          <tr>
            <th>Day</th>
            <th>Runs</th>
            <th>Steps</th>
            <th>Running</th>
            <th>WhatsApp templates (month)</th>
            <th>AI tokens (month)</th>
          </tr>
        </thead>
        <tbody>
          {rows.slice(-14).map((r) => (
            <tr key={r.day}>
              <td>{r.day}</td>
              <td>{r.runs_started.toLocaleString()}</td>
              <td>{r.steps.toLocaleString()}</td>
              <td>{r.running_runs}</td>
              <td>
                {r.whatsapp_templates.toLocaleString()}
                {r.whatsapp_overage > 0 ? ` (${r.whatsapp_overage.toLocaleString()} beyond the allowance)` : ""}
              </td>
              <td>{r.ai_tokens.toLocaleString()}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </>
  );
}

export function BillingBannerView({ banner, link = false }: { banner: Banner; link?: boolean }) {
  return (
    <div className={banner.level === "error" ? "error" : "warning"} role="status" data-testid="billing-banner">
      {banner.message} {link && <a href="/settings/billing">Billing</a>}
    </div>
  );
}

interface BillingStatus {
  enabled: boolean;
  banner?: Banner;
}

/** The past-due banner for every member, at the top of every page. */
export function BillingBanner() {
  const { data } = useLoad(() => get<BillingStatus>("/v1/billing/status").catch(() => ({ enabled: false }) as BillingStatus), []);
  if (!data?.banner) return null;
  return <BillingBannerView banner={data.banner} link />;
}
