import { useState } from "react";
import { Sheet, useMediaQuery } from "../kit";
import { useSplit } from "../frame";
import { MenuCard, useActionRun, useCatalogue } from "./ChatMenu";
import { Link } from "react-router-dom";
import { ApiError, get, type Approval, type RunSummary, type WorkflowSummary } from "../api";
import { useAuth } from "../auth";
import { useOnboarding } from "../onboarding";
import { Icon } from "../icons";
import { stepWords } from "../lib/onboarding";
import { moneyToday, ordersToday, runWords, triggerWords, waitsForMe } from "../lib/home";
import type { Order } from "../lib/orders";
import { formatPrice } from "../lib/storefront";
import { greeting, shortWhen } from "../lib/time";
import { isRunning } from "../lib/lists";
import { areaOn } from "../lib/areas";
import { ErrorBox, Item, Items, Skeleton, useCountUp, useLiveRefresh, useLoad } from "../ui";
import type { FormRequest } from "./FormFill";
import { Decide } from "./Approvals";
import { MoneyBars, MoneyCard } from "./MoneyParts";
import { WHO_OWES_PATH } from "./ChatOwing";
import { ORDERS } from "./OrderQueue";
import { channelWords, invoiceAccess, naira, UNMATCHED_PATH, type UnmatchedMoney } from "../lib/invoices";
import { SUMMARY_PATH, lastDaysPath, usualDayPaths, type MoneySummary } from "../lib/money";
import { bestHour, hourTotals, hourWords, usualDay } from "../lib/moneyChart";
import { titleClass } from "../lib/face";
import { boardStages } from "../lib/orderBoard";
import type { OrdersToday } from "../lib/orderQueue";
import { isLate, owedSub, rowLine, type DebtorsList } from "../lib/owing";
import { subjectWords } from "../lib/approvals";
import { Invitations } from "./Account";
import { SignInWayCallout } from "./SignInWay";

const tz = Intl.DateTimeFormat().resolvedOptions().timeZone;
const none = <T,>(): Promise<T | null> => Promise.resolve(null);
// A 404 is a feature this Taskiem has not turned on (storefront orders).
const orNull = <T,>(p: Promise<T>) => p.catch((e: unknown) => (e instanceof ApiError && e.status === 404 ? null : Promise.reject(e)));

// Nor a part this person or business does not have: nothing of it waits.
const noAccess = <T,>(p: Promise<T>) => p.catch((e: unknown) => (e instanceof ApiError && (e.status === 404 || e.status === 403) ? null : Promise.reject(e)));

/** The owner's morning view: money and orders today, what needs them,
 * what happened, and what still runs for them. */
export function Home() {
  const { me, can } = useAuth();
  // Today's menu: the topic open in a sheet, and a row's answer.
  const [topic, setTopic] = useState<string>();
  const { topics } = useCatalogue();
  const action = useActionRun();
  const onboarding = useOnboarding().data;
  // A part the business turned off is not asked for (docs/spec/business-areas.md).
  // Anyone who takes orders sees the ones waiting; their money and refunds
  // are for who manages the shop.
  const manages = can("storefront.manage");
  const shop = can("storefront.manage|order.handle") && areaOn(me?.areas, "orders");
  const runsOK = can("run.read");
  const orders = useLoad(() => (shop ? orNull(get<{ orders: Order[] }>("/v1/storefront/orders?limit=200")) : none<{ orders: Order[] }>()), [shop]);
  const runs = useLoad(() => (runsOK ? get<{ runs: RunSummary[] }>("/v1/runs?limit=6") : none<{ runs: RunSummary[] }>()), [runsOK]);
  const week = useLoad(
    () => (runsOK ? get<{ runs: { total: number; failed: number } }>(`/v1/dashboard?environment=prod&days=7&tz=${encodeURIComponent(tz)}`) : none<{ runs: { total: number; failed: number } }>()),
    [runsOK],
  );
  const decides = can("approval.decide") || can("workflow.publish") || !!me?.decides;
  const approvals = useLoad(() => (decides ? get<{ approvals: Approval[] }>("/v1/approvals") : none<{ approvals: Approval[] }>()), [decides]);
  const toFill = useLoad(() => noAccess(get<{ requests: FormRequest[] }>("/v1/form-requests")), []);
  const workflows = useLoad(() => (can("workflow.read") ? get<{ workflows: WorkflowSummary[] }>(`/v1/workflows?tz=${encodeURIComponent(tz)}`) : none<{ workflows: WorkflowSummary[] }>()), []);
  // Money in today from the money log, for people who may see the business's money.
  const moneyOK = invoiceAccess(can).see && areaOn(me?.areas, "money");
  const day = useLoad(() => (moneyOK ? get<MoneySummary>(SUMMARY_PATH) : none<MoneySummary>()), [moneyOK]);
  // A usual day like today, under today's line; a week that cannot be read is left out.
  const usual = useLoad(
    async () =>
      moneyOK
        ? usualDay(
            await Promise.all(
              usualDayPaths().map((p) =>
                get<MoneySummary>(p).then(
                  (s) => (s.unit === "hour" ? hourTotals(s.buckets ?? []) : []),
                  () => [],
                ),
              ),
            ),
          )
        : null,
    [moneyOK],
  );
  const unmatched = useLoad(
    () => (moneyOK ? noAccess(get<{ payments: UnmatchedMoney[] | null }>(UNMATCHED_PATH)) : none<{ payments: UnmatchedMoney[] | null }>()),
    [moneyOK],
  );
  // On a computer only: where today's orders are, the week's money, and who
  // owes. A phone keeps to the morning's one column.
  const desk = useMediaQuery("(min-width: 861px)");
  const wide = useSplit();
  const works = desk && can(ORDERS) && areaOn(me?.areas, "orders");
  const now = useLoad(() => (works ? get<OrdersToday>("/v1/orders/today").catch(() => null) : none<OrdersToday>()), [works]);
  const stagesNow = boardStages(now.data?.stages ?? []);
  const days = useLoad(() => (desk && moneyOK ? get<MoneySummary>(lastDaysPath(7)).catch(() => null) : none<MoneySummary>()), [desk, moneyOK]);
  const owed = useLoad(() => (desk && moneyOK ? get<DebtorsList>("/v1/debtors").catch(() => null) : none<DebtorsList>()), [desk, moneyOK]);
  useLiveRefresh(now.reload);
  useLiveRefresh(runs.reload);
  useLiveRefresh(orders.reload);
  useLiveRefresh(day.reload);
  const [deciding, setDeciding] = useState<Approval | null>(null);

  const first = (me?.user?.name || "").split(" ")[0];
  const hello = `${greeting()}${first ? `, ${first}` : ""}`;
  const green = moneyOK || shop;
  const today = new Date().toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "long" });
  const money = orders.data && manages ? moneyToday(orders.data.orders) : null;
  const counts = orders.data ? ordersToday(orders.data.orders, new Date(), manages) : null;
  const waitingOrders = orders.data?.orders.filter((o) => waitsForMe(o, manages)) ?? [];
  const toMatch = unmatched.data?.payments ?? [];
  const needs = (approvals.data?.approvals.length ?? 0) + (toFill.data?.requests.length ?? 0) + waitingOrders.length + toMatch.length;
  // "Nothing needs you" is said only once every part has answered.
  const parts = [approvals, toFill, orders, unmatched];
  const unread = parts.find((p) => p.error)?.error;
  const reading = !unread && parts.some((p) => p.data === undefined);
  const paymentsToday = day.data?.buckets?.reduce((n, b) => n + b.payments, 0) ?? 0;
  const best = day.data?.unit === "hour" ? bestHour(day.data.buckets ?? []) : null;
  const glance = !!counts || !!best || !!week.data || !!workflows.data;
  const setup = onboarding && onboarding.self_serve && !onboarding.complete && !onboarding.dismissed ? onboarding : null;
  const live = workflows.data?.workflows.filter(isRunning) ?? [];

  const needsYou = (
    <section className="panel" aria-labelledby="needs">
      <div className="panel-head">
        <h2 id="needs">Needs you</h2>
        {needs > 0 && <span className="pill-count">{needs}</span>}
        <span className="grow" />
        {(approvals.data?.approvals.length ?? 0) > 0 && <Link to="/approvals">See all</Link>}
      </div>
      <ErrorBox error={unread} />
      {reading && needs === 0 && <Skeleton rows={2} />}
      {!reading && !unread && needs === 0 && <p className="panel-body hint">Nothing needs you right now.</p>}
      {approvals.data?.approvals.slice(0, 5).map((a) => (
        // The row opens Approvals; Approve decides here, in a confirm sheet.
        <div key={`${a.run_id}/${a.step_id}`} className="list-row has-action">
          <span className={a.first_payment ? "list-icon warn" : "list-icon"}>
            <Icon name="approvals" />
          </span>
          <Link className="grow row-link" to="/approvals">
            <span className="title">{approvalTitle(a.step_name, a.subject)}</span>
            <span className="sub">
              {a.first_payment ? "First payment to this account" : a.workflow} · asked {shortWhen(new Date(a.requested_at))}
            </span>
          </Link>
          <button type="button" className="primary" aria-label={`Approve ${a.step_name}`} onClick={() => setDeciding(a)}>
            Approve
          </button>
        </div>
      ))}
      {deciding && <Decide a={deciding} decision="approved" showSubject onClose={() => setDeciding(null)} onDone={() => (setDeciding(null), approvals.reload())} />}
      {toFill.data?.requests.slice(0, 3).map((f) => (
        <Link key={f.id} className="list-row" to={`/forms/requests/${f.id}`}>
          <span className="list-icon">
            <Icon name="forms" />
          </span>
          <span className="grow">
            <span className="title">{f.title}</span>
            <span className="sub">To fill in · {shortWhen(new Date(f.created_at))}</span>
          </span>
          <span className="button">Fill in</span>
        </Link>
      ))}
      {toMatch.slice(0, 3).map((p) => (
        <Link key={p.entry_id} className="list-row" to="/invoices/match">
          <span className="list-icon warn">
            <Icon name="money" />
          </span>
          <span className="grow">
            <span className="title">Match {p.amount_kobo === null ? "a payment" : naira(p.left_kobo ?? p.amount_kobo)}</span>
            <span className="sub">
              {channelWords(p.channel)} · {shortWhen(new Date(p.received_at))} · no invoice found yet
            </span>
          </span>
          <Icon name="chevron" className="go" />
        </Link>
      ))}
      {waitingOrders.slice(0, 3).map((o) => (
        <Link key={o.id} className="list-row" to={`/storefront/orders/${o.reference}`}>
          <span className={o.status === "refund_due" ? "list-icon warn" : "list-icon"}>
            <Icon name={o.status === "refund_due" ? "refund" : "orders"} />
          </span>
          <span className="grow">
            <span className="title">
              {o.status === "refund_due" ? "Refund" : "Order"} from {o.customer.name || o.customer.phone || "a customer"}
            </span>
            <span className="sub">
              #{o.reference} · {formatPrice(o.total_kobo)} · {shortWhen(new Date(o.created_at))}
            </span>
          </span>
          <span className="button">Open</span>
        </Link>
      ))}
    </section>
  );
  const activity = runsOK && (
    <section className="panel" aria-labelledby="activity">
      <div className="panel-head">
        <h2 id="activity">Activity</h2>
        <span className="grow" />
        <Link to="/runs">See all</Link>
      </div>
      <ErrorBox error={runs.error} />
      {!runs.data && !runs.error && <Skeleton rows={3} />}
      {runs.data?.runs.length === 0 && <p className="panel-body hint">Nothing has run yet. Publish a workflow and its runs show here.</p>}
      {runs.data?.runs.map((r) => (
        <Link key={r.id} className="list-row" to={`/runs/${r.id}`}>
          <span className={`dot ${r.status}`} aria-hidden="true" />
          <span className="grow">
            <span className="title" style={{ fontWeight: 400 }}>
              {r.workflow} {runWords(r.status)}
            </span>
          </span>
          <span className="when">{shortWhen(new Date(r.started_at))}</span>
        </Link>
      ))}
    </section>
  );
  const glanceAt = glance && (
    <section className="panel" aria-labelledby="glance">
      <div className="panel-head">
        <h2 id="glance">Today</h2>
      </div>
      <div className="stats cross">
        {counts && (
          <Link className="stat" to="/orders">
            <span className="stat-label">Orders today</span>
            <span className="stat-value">
              <Count value={counts.count} />
            </span>
            <span className={counts.waiting > 0 ? "stat-hint strong" : "stat-hint"}>{counts.waiting > 0 ? `${counts.waiting} waiting for you` : "None waiting for you"}</span>
          </Link>
        )}
        {best && (
          <Link className="stat" to="/money">
            <span className="stat-label">Best hour, {hourWords(best.hour)}</span>
            <span className="stat-value">{naira(best.kobo)}</span>
            <span className="stat-hint">{paymentsToday === 1 ? "1 payment today" : `${paymentsToday} payments today`}</span>
          </Link>
        )}
        {week.data && (
          <Link className="stat" to="/runs">
            <span className="stat-label">Jobs done this week</span>
            <span className="stat-value">
              <Count value={week.data.runs.total} />
            </span>
            {week.data.runs.failed > 0 ? (
              <span className="stat-hint warn">
                <Icon name="alerts" />
                {week.data.runs.failed === 1 ? "1 needs a look" : `${week.data.runs.failed} need a look`}
              </span>
            ) : (
              <span className="stat-hint">{week.data.runs.total > 0 ? "All went well" : "Nothing yet"}</span>
            )}
          </Link>
        )}
        {workflows.data && !counts && (
          <Link className="stat" to="/workflows">
            <span className="stat-label">Working for you</span>
            <span className="stat-value">
              <Count value={live.length} />
            </span>
            <span className="stat-hint">{live.length === 1 ? "workflow is live" : "workflows are live"}</span>
          </Link>
        )}
      </div>
    </section>
  );
  const finish = setup && (
    <section className="panel" aria-labelledby="setup">
      <div className="panel-head">
        <h2 id="setup">Finish setting up</h2>
        <span className="grow" />
        <span className="hint">
          {setup.done} of {setup.total}
        </span>
      </div>
      <div className="panel-body">
        <div className="progress" role="progressbar" aria-label="Set-up progress" aria-valuemin={0} aria-valuemax={setup.total} aria-valuenow={setup.done}>
          <span style={{ width: `${(100 * setup.done) / Math.max(1, setup.total)}%` }} />
        </div>
        <div style={{ marginTop: 10 }}>
          {setup.items
            .filter((it) => !it.done)
            .slice(0, 3)
            .map((it) => (
              <Link key={it.id} className="setup-item" to={stepWords(it.id, setup).href}>
                <span className="ring" aria-hidden="true" />
                {stepWords(it.id, setup).title}
                <span className="go" aria-hidden="true">
                  →
                </span>
              </Link>
            ))}
        </div>
        <Link to="/start" className="panel-more">
          See every step
        </Link>
      </div>
    </section>
  );
  // For those who may see the workflows: it was empty, its link refused.
  const running = can("workflow.read") && (
    <section className="panel" aria-labelledby="running">
      <div className="panel-head">
        <h2 id="running">Running for you</h2>
        <span className="grow" />
        <Link to="/workflows">All</Link>
      </div>
      {workflows.data && live.length === 0 && (
        <p className="panel-body hint">
          Nothing yet. <Link to="/templates">Pick a template</Link> to get started.
        </p>
      )}
      {live.slice(0, 5).map((w) => {
        const n = w.recent?.reduce((a, b) => a + b, 0) ?? 0;
        return (
          <Link key={w.id} className="list-row" to={`/workflows/${w.id}`}>
            <span className="grow">
              <span className="title">{w.name}</span>
              <span className="sub">
                {triggerWords(w.trigger)} · {n === 0 ? "no runs in 2 weeks" : n === 1 ? "ran once in 2 weeks" : `ran ${n} times in 2 weeks`}
              </span>
            </span>
          </Link>
        );
      })}
    </section>
  );
  const ordersNow = desk && stagesNow.some((t) => t.orders > 0) && (
    <section className="orders-now" aria-labelledby="orders-now" data-testid="orders-now">
      <div className="panel-head">
        <h2 id="orders-now">Orders now</h2>
        <span className="grow" />
        <Link to="/orders">Open the orders</Link>
      </div>
      <ul>
        {stagesNow.map((t) => (
          <li key={t.stage}>
            <Link to={`/orders?stage=${t.stage}`} className={t.stage === "to_accept" && t.orders > 0 ? "asks" : undefined}>
              <span>{t.name}</span> <strong>{t.orders}</strong>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
  const buckets = days.data?.unit === "day" ? (days.data.buckets ?? []) : [];
  const weekMoney = desk && days.data && buckets.length > 0 && (
    <section className="panel" aria-labelledby="week" data-testid="home-week">
      <div className="panel-head">
        <h2 id="week">Money, last 7 days</h2>
        <span className="grow" />
        <Link to="/money">See all</Link>
      </div>
      {buckets.every((b) => !b.in_settled_kobo && !b.out_settled_kobo) ? (
        <p className="panel-body hint">No money in or out yet.</p>
      ) : (
        <>
          <p className="home-figure">
            {naira(days.data.in_settled_kobo)} <span className="hint">came in</span>
          </p>
          <MoneyBars buckets={buckets} unit="day" caption="Money in and out, each of the last 7 days" />
        </>
      )}
    </section>
  );
  const owing = desk && owed.data && (
    <section className="panel" aria-labelledby="owing" data-testid="home-owed">
      <div className="panel-head">
        <h2 id="owing">Owed to you</h2>
        <span className="grow" />
        {owed.data.debtors.length > 0 && <Link to={WHO_OWES_PATH}>See all</Link>}
      </div>
      {owed.data.debtors.length === 0 ? (
        <p className="panel-body hint">Nobody owes you now.</p>
      ) : (
        <>
          <p className="home-figure">
            {naira(owed.data.total_kobo)} <span className="hint">{owedSub(owed.data.debtors.length, owed.data.debtors.filter(isLate).length)}</span>
          </p>
          <Items label="Who owes you">
            {owed.data.debtors.slice(0, 4).map((d) => (
              <Item key={d.customer_id} to={WHO_OWES_PATH} icon="members" face={d.name} title={d.name} side={naira(d.owed_kobo)} sub={rowLine(d)} className={isLate(d) ? "is-late" : undefined} />
            ))}
          </Items>
        </>
      )}
    </section>
  );
  const top = (
    <>
      {/* The green, where there is money to show: whose day it is on it too. */}
      <div className={green ? "day-hero" : "today-plain"}>
        <div className="today-head">
          <div className="greeting grow">
            <p>
              {today}
              {me?.tenant_name ? ` · ${me.tenant_name}` : ""}
            </p>
            <h1 className={titleClass(hello)}>{hello}</h1>
          </div>
          {/* Search everywhere (menus-everywhere.md §6). */}
          <Link className="head-search greeting-search" to="/search" aria-label="Search everything">
            <Icon name="search" />
          </Link>
        </div>
        {day.data ? (
          <MoneyCard inKobo={day.data.in_settled_kobo} payments={paymentsToday} outKobo={day.data.out_settled_kobo} buckets={day.data.unit === "hour" ? day.data.buckets : undefined} usual={usual.data ?? null} toMatch={unmatched.data ? toMatch.length : undefined} />
        ) : (
          money && !(moneyOK && !day.error) && <MoneyCard inKobo={money.kobo} payments={money.count} to="/orders" />
        )}
      </div>
      <SignInWayCallout to="/account#sign-in-way" />
      {/* Another business asking them to join: its email says it waits here. */}
      <Invitations />

      {/* What would you like to do? (menus-everywhere.md §5): the topics
          used most, two rows of tiles; a tile's rows in a sheet, done
          through the Taskiem chat. */}
      <section className="home-actions" aria-labelledby="todo" data-testid="today-menu">
        <h2 id="todo">What would you like to do?</h2>
        <MenuCard
          menu={{}}
          open
          head={false}
          busy={false}
          tiles={7}
          onTopic={(id) => (setTopic(id), true)}
          onReply={action.run}
        />
        {action.error && <p className="error" role="alert">{action.error}</p>}
      </section>
      {topic && (
        <Sheet title={topics?.find((x) => x.id === topic)?.name ?? ""} onClose={() => setTopic(undefined)} testid="today-topic">
          <MenuCard
            menu={{ topic }}
            open
            head={false}
            busy={false}
            onReply={(reply, text) => (setTopic(undefined), action.run(reply, text))}
          />
        </Sheet>
      )}
      {action.sheet}
      {ordersNow}
    </>
  );
  // On a wide window what needs an answer has a column of its own, in view
  // all the way down (docs/spec/web-desktop-redesign.md, phase 2).
  if (wide)
    return (
      <div className="home-desk" data-testid="home-desk">
        <div className="home-main">
          {top}
          <div className="home-pair">
            {weekMoney}
            {owing}
            {glanceAt}
            {running}
          </div>
        </div>
        <div className="home-side">
          {needsYou}
          {finish}
          {activity}
        </div>
      </div>
    );
  return (
    <>
      {top}
      <div className="home-grid">
        <div className="home-col">
          {needsYou}
          {weekMoney}
          {activity}
        </div>
        <div className="home-col">
          {glanceAt}
          {owing}
          {finish}
          {running}
        </div>
      </div>
    </>
  );
}

/** A figure on Home: counts up when the page opens. */
function Count({ value, money }: { value: number; money?: boolean }) {
  const n = useCountUp(value);
  return <>{money ? formatPrice(n) : n}</>;
}

/** A Needs you row's title: the step's name, with the amount when the approval names one and the name does not. */
function approvalTitle(step: string, subject: unknown): string {
  const w = subjectWords(subject);
  return w.amount && !step.includes(w.amount) ? `${step} ${w.amount}` : step;
}
