// Businesses in the operator console: finding one, and its page
// (docs/operator-console.md#one-business). States, times, counts and
// sums; never what is in a message, an order or a run.

import { useState, type ReactNode } from "react";
import { Link, useParams, useSearchParams } from "react-router-dom";
import { naira } from "../lib/invoices";
import { Badge, ErrorBox, fmtTime, useLoad } from "../ui";
import { against, FILTERS, foundBy, limitName, limitValue, nextWords, many, pausedWords, planWords, toLookAt, waiting } from "./business";
import { useCan } from "./can";
import { Delta } from "./Home";
import { short, type Measure } from "./home";
import { CasesAbout, Notes } from "./Cases";
import { opsGet, type BusinessCards, type BusinessView, type FoundRow } from "./client";
import { ChangeCard, Raises } from "./Plans";
import { StopCards } from "./Closing";
import { OwnersCard } from "./Owners";
import { ContactCard } from "./Contact";
import { DiscoverListing, FormsFound, VerificationCard } from "./Trust";

type Page = { tenants: FoundRow[]; has_more: boolean };

export function Businesses() {
  const [params, setParams] = useSearchParams();
  const query = params.get("q") ?? "";
  const filter = params.get("filter") ?? "";
  // The search is in the address, so that going back to it finds it again.
  return <Found key={`${query} ${filter}`} query={query} filter={filter} go={(q, f) => setParams({ ...(q && { q }), ...(f && { filter: f }) })} />;
}

function Found({ query, filter, go }: { query: string; filter: string; go: (q: string, filter: string) => void }) {
  const [q, setQ] = useState(query);
  const path = `/tenants?q=${encodeURIComponent(query)}&filter=${encodeURIComponent(filter)}`;
  const { data, error } = useLoad(() => opsGet<Page>(path), [path]);
  // Pages after the first, fetched by "Load more".
  const [more, setMore] = useState<{ rows: FoundRow[]; hasMore: boolean } | null>(null);
  const [loading, setLoading] = useState(false);
  const [moreError, setMoreError] = useState<unknown>();
  // A business registered while the list is open shifts the pages by one, so
  // a row can arrive twice: keep the first.
  const rows = data ? [...new Map([...data.tenants, ...(more?.rows ?? [])].map((t) => [t.id, t])).values()] : [];
  const hasMore = more ? more.hasMore : (data?.has_more ?? false);
  async function loadMore() {
    setLoading(true);
    setMoreError(undefined);
    try {
      const page = await opsGet<Page>(`${path}&offset=${rows.length}`);
      setMore({ rows: [...(more?.rows ?? []), ...page.tenants], hasMore: page.has_more });
    } catch (e) {
      setMoreError(e);
    } finally {
      setLoading(false);
    }
  }
  return (
    <>
      <h1>Businesses</h1>
      <form
        className="toolbar ops-find"
        role="search"
        onSubmit={(e) => {
          e.preventDefault();
          go(q.trim(), filter);
        }}
      >
        <input aria-label="Find a business" type="search" placeholder="Name, address or number" value={q} onChange={(e) => setQ(e.target.value)} />
        <button type="submit">Search</button>
        <p className="hint">Part of its name, or the whole of its page’s address, website, WhatsApp number, the account it is paid into, or its id.</p>
      </form>
      <div className="ops-chips" role="group" aria-label="Show">
        {FILTERS.map((f) => (
          <button key={f.value} type="button" aria-pressed={filter === f.value} onClick={() => go(query, f.value)}>
            {f.label}
          </button>
        ))}
      </div>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && rows.length === 0 && <div className="empty">{query ? `No business found for “${query}”.` : "None."}</div>}
      {rows.length > 0 && (
        <table className="cards">
          <thead>
            <tr>
              <th>Business</th>
              <th>Status</th>
              <th>Plan</th>
              <th>Joined</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((t) => (
              <tr key={t.id}>
                <td className="primary">
                  <div className="ops-named">
                    <Letter name={t.name} />
                    <div>
                      <Link to={`/ops/tenants/${t.id}`}>{t.name}</Link>
                      {foundBy(t.found) && <div className="hint">{foundBy(t.found)}</div>}
                    </div>
                  </div>
                </td>
                <td data-label="Status">
                  <Badge value={t.status} />
                </td>
                <td data-label="Plan">
                  {t.plan ?? "—"} {t.subscription_status && <Badge value={t.subscription_status} />}
                </td>
                <td data-label="Joined">{fmtTime(t.created_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <ErrorBox error={moreError} />
      {hasMore && (
        <p>
          <button type="button" onClick={() => void loadMore()} disabled={loading}>
            {loading ? "Loading…" : "Load more"}
          </button>
        </p>
      )}
    </>
  );
}

/** A business's first letter, on a tint that stays its own. */
function Letter({ name, big = false }: { name: string; big?: boolean }) {
  return (
    <span className={`ops-letter tint-${[...name].reduce((n, c) => (n * 31 + (c.codePointAt(0) ?? 0)) % 5, 0)}${big ? " big" : ""}`} aria-hidden="true">
      {[...name.trim()][0]?.toUpperCase() ?? "?"}
    </span>
  );
}

/** What a tenant is, in an operator's words. */
export function tenantKind(kind: string | undefined): string {
  switch (kind) {
    case "personal":
      return "Personal wallet";
    case "group":
      return "Group wallet";
    case "workflows":
      return "Workflows";
    default:
      return "Business";
  }
}

export function Business() {
  const { id = "" } = useParams();
  // Afresh for each: a reason typed for one never waits on the next.
  return <OneBusiness key={id} id={id} />;
}

function OneBusiness({ id }: { id: string }) {
  const can = useCan();
  const { data, error, reload } = useLoad(() => opsGet<BusinessView>(`/tenants/${id}`), [id]);
  if (error) return <ErrorBox error={error} />;
  if (!data) return <div className="empty">Loading…</div>;
  const t = data.tenant;
  // A person's wallet, or a group's: no business.
  const personal = t.kind === "personal" || t.kind === "group";
  const look = toLookAt(data);
  return (
    <>
      <p className="crumbs">
        <Link to="/ops/tenants" aria-label="Back to Businesses">
          Businesses
        </Link>
      </p>
      <header className="ops-who">
        <Letter name={t.name} big />
        <div>
          <h1>{t.name}</h1>
          <p>
        <span data-testid="ops-tenant-status">
          <Badge value={t.status} />
        </span>{" "}
        {data.verified && <span className="badge active">Verified</span>} {tenantKind(t.kind)} · since {fmtTime(t.created_at).replace(/^(To|Yester)day/, (d) => d.toLowerCase())}
        {t.parent_id && (
          <>
            , under <Link to={`/ops/tenants/${t.parent_id}`}>its partner</Link>
          </>
        )}
          </p>
        </div>
        <div className="ops-who-links">
          {data.cards?.selling.page?.url && (
            <a className="button" href={data.cards.selling.page.url} target="_blank" rel="noreferrer">
              Open its page
            </a>
          )}
          {!personal && t.status !== "deleted" && can("business.inside") && (
            <Link className="button" to={`/ops/tenants/${t.id}/inside`}>
              Look inside, if the owner says yes
            </Link>
          )}
          {!personal && !t.parent_id && t.status !== "deleted" && can("partners") && (
            <Link className="button" to={`/ops/partners/${t.id}`}>
              As a partner: what it may do in its own app
            </Link>
          )}
        </div>
      </header>
      {t.kind === "group" && (
        <p className="hint">
          The wallet of a people’s group that pays bills together, not a business: nothing in it is shown here. Suspending it holds the group’s money: no share is
          taken and none goes back until it is resumed.
        </p>
      )}
      {t.kind === "personal" && (
        <p className="hint">
          A person’s own wallet on You, not a business: nothing in it is shown here. Suspending it holds their money (no withdrawals, no deposits told, their
          wallet pages refuse) until it is resumed.
        </p>
      )}
      {look.length > 0 && (
        <section className="card ops-look-card" aria-labelledby="ops-look" data-testid="ops-look">
          <h2 id="ops-look">To look at</h2>
          <ul className="ops-look">
            {look.map((l) => (
              <li key={l.about + l.text}>
                <strong>{l.about}</strong> {l.text}
              </li>
            ))}
          </ul>
        </section>
      )}
      {data.cards && <Cards view={data} cards={data.cards} />}
      {data.limits && <Limits view={data} onDone={reload} />}
      {data.plans && t.status !== "deleted" && <ChangeCard tenant={t.id} name={t.name} side={data.plans} onDone={reload} />}
      {!personal && can("trust") && data.verification && <VerificationCard tenant={t.id} business={t.name} v={data.verification} onDone={reload} />}
      {!personal && t.status !== "deleted" && <ContactCard tenant={t.id} />}
      {!personal && can("trust") && (
        <>
          {t.status !== "deleted" && <DiscoverListing tenant={t.id} business={t.name} />}
          <h2>Public forms</h2>
          <p className="hint">Forms anyone can open. Stop one that harms people; the business’s own forms for its staff are not shown.</p>
          <FormsFound q={t.id} />
        </>
      )}
      {!personal && can("case.view") && (
        <div className="ops-cards">
          <CasesAbout kind="tenant" id={t.id} name={t.name} />
          <Notes kind="business" id={t.id} />
        </div>
      )}
      {!personal && t.status !== "deleted" && <OwnersCard tenant={t.id} active={t.status === "active"} names={Object.fromEntries((data.cards?.team.owners ?? []).map((o) => [o.id, o.name]))} />}
      <StopCards tenant={t.id} name={t.name} status={t.status} personal={personal} onDone={reload} />
      <p className="hint">
        Id <code>{t.id}</code> · worker pool {t.pool}
        {can("audit") && (
          <>
            {" "}
            · <Link to={`/ops/audit?about=${t.id}`}>What staff did and looked at here</Link>
          </>
        )}
      </p>
    </>
  );
}

function Figure({ name, now = 0, before = 0, money = false, more }: { name: string; now?: number; before?: number; money?: boolean; more?: Measure["more"] }) {
  return (
    <div>
      <span className="stat-label">{name}</span>
      <span className="stat-value">{short(now, money)}</span>
      <Delta now={now} before={before} m={{ key: name, name, money, more }} />
    </div>
  );
}

function Card({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="card" aria-label={title}>
      <h2>{title}</h2>
      {children}
    </section>
  );
}

/** Whether its page takes orders, once it was ever live. */
function takesOrders(page: BusinessCards["selling"]["page"]): string | null {
  if (page?.status === "closed") return page.reopen_at ? `No: closed until ${fmtTime(page.reopen_at)}` : "No: closed";
  if (page?.status !== "published") return null;
  return page.paused ? `No: ${pausedWords(page.paused)}` : "Yes";
}

/** Rows of a card; one with nothing to say is left out. */
function Rows({ rows }: { rows: [string, ReactNode][] }) {
  return (
    <dl className="kv">
      {rows
        .filter(([, v]) => v !== null && v !== undefined && v !== false && v !== "")
        .map(([k, v]) => (
          <div key={k}>
            <dt>{k}</dt>
            <dd>{v}</dd>
          </div>
        ))}
    </dl>
  );
}

const roleName = (r: string) => r.charAt(0).toUpperCase() + r.slice(1).replaceAll("_", " ");

function Cards({ view, cards: c }: { view: BusinessView; cards: BusinessCards }) {
  const can = useCan();
  const s = view.subscription;
  const { now, before } = c.period;
  const { selling, money, automation: a, channels: ch, team } = c;
  const page = selling.page;
  const on = (view.areas ?? []).filter((x) => x.enabled).map((x) => x.name);
  const off = a.connections.filter((x) => x.status !== "active");
  const linked = a.connections.filter((x) => x.status === "active");
  return (
    <>
      <section className="ops-levels" aria-label="The last 30 days, against the 30 before">
        <Figure name="Sales" now={now.sales_kobo} before={before.sales_kobo} money />
        <Figure name="Orders" now={now.orders} before={before.orders} />
        {money.wallet && <Figure name="Into its wallet" now={now.wallet_in_kobo} before={before.wallet_in_kobo} money />}
        <Figure name="Workflow runs" now={now.runs} before={before.runs} more="neither" />
      </section>
      <p className="hint">Figures are for the last 30 days, against the 30 before.</p>
      <div className="ops-flow">
        <Card title="Plan">
          <Rows
            rows={[
              ["Plan", s?.plan ?? view.tenant.plan ?? "—"],
              ["State", planWords(s)],
              ["Then", view.plans?.next && nextWords(view.plans.next, fmtTime(view.plans.next.at))],
              ["Paid", s && s.status !== "trial" && s.status !== "comped" ? (s.interval === "annual" ? "Every year" : "Every month") : null],
              ["Uses", on.length ? on.join(", ") : "No part of Taskiem yet"],
            ]}
          />
        </Card>
        <Card title="Team">
          <Rows
            rows={[
              [
                "Owners",
                team.owners.length
                  ? team.owners.map((o, i) => (
                      <span key={o.id}>
                        {i > 0 && ", "}
                        {can("person.view") ? <Link to={`/ops/accounts/${o.id}`}>{o.name || "(no name)"}</Link> : o.name || "(no name)"}
                        {o.status === "active" ? "" : " (turned off)"}
                      </span>
                    ))
                  : "None",
              ],
              ["Members", team.roles.map((r) => `${r.role ? roleName(r.role) : "Its own roles"} ${r.count}`).join(", ") || "None"],
              ["Invited", team.invited > 0 && many(team.invited, "person", "people")],
              ["Riders", team.riders > 0 && team.riders],
              ["Last here", team.last_seen ? fmtTime(team.last_seen) : "Nobody has signed in lately"],
            ]}
          />
        </Card>
        <Card title="Selling">
          <Rows
            rows={[
              ["Sales", against(now.sales_kobo, before.sales_kobo, true)],
              ["Orders", against(now.orders, before.orders)],
              ["To accept", waiting(selling.to_accept)],
              ["Page", page ? `${roleName(page.status)}${page.published_at ? `, last published ${fmtTime(page.published_at)}` : ""}` : "None"],
              [
                "Address",
                page?.url ? (
                  <a href={page.url} target="_blank" rel="noreferrer">
                    {page.url.replace("https://", "")}
                  </a>
                ) : (
                  page?.address
                ),
              ],
              ["Takes orders", takesOrders(page)],
              ["Sells as", selling.fronts.length > 0 && [...new Set(selling.fronts)].map((f) => roleName(f.replaceAll("-", " "))).join(", ")],
              ["Shows", (selling.items > 0 || selling.services > 0) && `${many(selling.items, "product")}, ${many(selling.services, "service")}`],
              ["Discount codes", selling.discount_codes > 0 && selling.discount_codes],
              ["Places", selling.places > 0 && selling.places],
              ["Websites", selling.websites.length > 0 && selling.websites.map((w) => `${w.host}${w.failing_since ? " (not working)" : w.verified_at ? "" : " (not set up)"}`).join(", ")],
            ]}
          />
        </Card>
        <Card title="Money">
          <Rows
            rows={[
              ["Wallet", money.wallet ? (money.wallet.has_number ? "Has an account number" : "No account number yet") + (money.wallet.mode === "test" ? " (test)" : "") : "None"],
              ["Came in", money.wallet && against(now.wallet_in_kobo, before.wallet_in_kobo, true)],
              ["Went out", money.wallet && against(now.wallet_out_kobo, before.wallet_out_kobo, true)],
              ["Withdrawals waiting", money.wallet && waiting(money.withdrawals_waiting)],
              ["Withdrawals failed", money.withdrawals_failed > 0 && money.withdrawals_failed],
              ["Payments not known", money.payments_unknown.count > 0 && waiting(money.payments_unknown)],
              ["Payments failed", money.payments_failed > 0 && money.payments_failed],
              ["Its bank account", money.bank_set_at ? `Last changed ${fmtTime(money.bank_set_at)}` : "Not given"],
              [
                "Unpaid invoices",
                money.invoices_open
                  ? `${money.invoices_open}, ${money.invoices_overdue} overdue${money.invoices_disputed ? `, ${money.invoices_disputed} disputed` : ""}`
                  : "None",
              ],
            ]}
          />
          {can("wallet.view") && money.wallet && (
            <p>
              <Link to={`/ops/tenants/${view.tenant.id}/wallet`}>Its wallet, and its withdrawals</Link>
            </p>
          )}
        </Card>
        {c.schools && (
          <Card title="School">
            <Rows
              rows={[
                ["Pupils", c.schools.pupils],
                ["Classes", c.schools.classes],
                ["Term", c.schools.term ? `${c.schools.term}${c.schools.term_ends ? `, ends ${c.schools.term_ends}` : ""}` : "None is current"],
                ["Instalments missed", `${c.schools.behind} in 30 days`],
              ]}
            />
            {can("work.view") && (
              <p>
                <Link to={`/ops/tenants/${view.tenant.id}/school`}>What is missing, and its payments</Link>
              </p>
            )}
          </Card>
        )}
        <Card title="Automation">
          <Rows
            rows={[
              ["Workflows", a.workflows ? `${a.workflows}, ${a.live} live` : "None"],
              ["Runs", against(now.runs, before.runs)],
              ["Failed this week", a.runs > 0 && `${a.failed} of ${a.runs}`],
              ["To check", a.to_check.count > 0 && waiting(a.to_check)],
              ["Waiting for a yes", waiting(a.approvals)],
              ["Connected to", linked.length > 0 && linked.map((x) => (x.count > 1 ? `${x.service} (${x.count})` : x.service)).join(", ")],
              ["Not connected", off.length > 0 && off.map((x) => `${x.service} (${x.status})`).join(", ")],
              ["Refused this week", a.refused.length > 0 && `${many(a.refused.reduce((sum, x) => sum + x.hits, 0), "call")} while it was suspended`],
            ]}
          />
          {can("work.view") && (
            <p>
              <Link to={`/ops/tenants/${view.tenant.id}/work`}>Its workflows, runs and connections</Link>
            </p>
          )}
        </Card>
        <Card title="Channels">
          <Rows
            rows={[
              ["WhatsApp", ch.whatsapp.length ? ch.whatsapp.map((w) => (w.status === "active" ? "Its own number" : "Its own number, turned off")).join(", ") : "Taskiem’s number"],
              ["Messages to customers", `${many(ch.sent, "message")}${ch.failed ? `, ${ch.failed} not sent` : ""}`],
              ["To staff, not sent", ch.staff_failed > 0 && ch.staff_failed],
              ["Invoices and notices, not sent", ch.notices_failed > 0 && ch.notices_failed],
              ["Websites", ch.sites > 0 && `${ch.sites}${ch.sites_failing ? `, ${ch.sites_failing} not working` : ""}`],
              ["Email addresses", (ch.email_addresses > 0 || ch.email_addresses_stopped > 0) && `${ch.email_addresses}${ch.email_addresses_stopped ? `, ${ch.email_addresses_stopped} stopped` : ""}`],
              ["USSD codes", ch.ussd > 0 && ch.ussd],
            ]}
          />
          {can("work.view") && (
            <p>
              <Link to={`/ops/tenants/${view.tenant.id}/reach`}>Its messages, addresses and forms</Link>
            </p>
          )}
        </Card>
        {c.bills && (
          <Card title="Taskiem’s invoices to it">
            {c.bills.length === 0 ? (
              <p className="hint">None.</p>
            ) : (
              <ul className="ops-bills">
                {c.bills.map((b) => (
                  <li key={b.number}>
                    <span>
                      {naira(b.total_kobo)} <Badge value={b.status} />
                    </span>
                    <span className="hint">
                      <Link to={`/ops/invoices/${b.id}`}>{b.number}</Link> · {b.plan} · {b.paid_at ? `paid ${fmtTime(b.paid_at)}` : `due ${fmtTime(b.due_at)}`}
                    </span>
                  </li>
                ))}
              </ul>
            )}
            {can("revenue.view") && (
              <p>
                <Link to={`/ops/billing-emails?tenant=${view.tenant.id}`}>Emails about its plan, and reminding it</Link>
              </p>
            )}
          </Card>
        )}
      </div>
    </>
  );
}

/** What it has used of a limit, where that is counted. */
const USED: Record<string, string> = {
  runs_per_day: "runs_today",
  runs_per_month: "runs_this_month",
  max_running_runs: "running_runs",
  max_queued_runs: "queued_runs",
  max_workflows: "workflows",
  max_secrets: "secrets",
  max_connections: "connections",
  ai_monthly_tokens: "ai_tokens_this_month",
};

function Limits({ view, onDone }: { view: BusinessView; onDone: () => void }) {
  const limits = view.limits;
  if (!limits) return null;
  const own = limits.overrides ?? {};
  const raised = new Set(view.plans?.raises.map((x) => x.key));
  const hits = new Map<string, number>();
  for (const h of limits.recent_hits) hits.set(h.limit, (hits.get(h.limit) ?? 0) + 1);
  return (
    <section className="card" aria-labelledby="ops-limits">
      <h2 id="ops-limits">Limits and use</h2>
      <p className="hint">{hits.size ? `Reached in the last 30 days: ${[...hits].map(([k, days]) => `${limitName(k)} (${many(days, "day")})`).join(", ")}.` : "None reached in the last 30 days."}</p>
      {view.plans && <Raises tenant={view.tenant.id} side={view.plans} onDone={onDone} />}
      <details>
        <summary>Every limit</summary>
        <table aria-label="Limits" className="cards">
          <thead>
            <tr>
              <th>Limit</th>
              <th>Allowed</th>
              <th>Used</th>
              <th>From</th>
            </tr>
          </thead>
          <tbody>
            {(view.plans?.limits ?? []).map(({ key, what }) => {
              const used = limits.usage[USED[key] ?? ""];
              return (
                <tr key={key}>
                  <td className="primary">
                    {limitName(key)}
                    <div className="hint">{what}</div>
                  </td>
                  <td data-label="Allowed">{limitValue(limits.limits[key], what)}</td>
                  <td data-label="Used">{typeof used === "number" ? used.toLocaleString("en-NG") : "—"}</td>
                  <td data-label="From">{raised.has(key) ? "Raised until a date" : key in own ? "Set for this business" : "Its plan, or the default"}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </details>
    </section>
  );
}
