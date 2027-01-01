import { useState } from "react";
import { del, get, post, postOnce, put } from "../api";
import { useAuth } from "../auth";
import { nairaShort, typedKobo } from "../lib/agents";
import {
  PROFIT_DIMS,
  adLines,
  averageWords,
  cancelWords,
  codeWords,
  countWords,
  extraWords,
  failWords,
  madeWords,
  moneyLines,
  moneyWords,
  nothingIn,
  rateTiles,
  rateWords,
  reasonRows,
  repeatTile,
  repeatWords,
  rowName,
  speedTiles,
  spentOn,
  pct,
  ruleTyped,
  ruleValue,
  ruleWords,
  sourceLink,
  spentAlready,
  spendWords,
  timeWords,
  topFailWords,
  countedFromWords,
  funnelFormName,
  funnelSourceName,
  funnelSteps,
  funnelWords,
  orderedSide,
  overWords,
  type CommissionRule,
  type DeskSource,
  type Funnel,
  type FunnelStep,
  type ProfitDim,
  type ProfitRow,
  type ProfitView,
  type ReasonShare,
  type SourceSpend,
  type SourcesView,
} from "../lib/profit";
import { RowTable } from "../frame";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import { EmptyState, ErrorBox, Field, Items, Modal, PageHeader, Row, Skeleton, useAction, useLoad } from "../ui";

// E-commerce > Profit (docs/ecommerce.md): what the desk made in a period,
// in total and by product, sales person, area, rider and source; what
// sales people earn; and where buyers come from, with what was spent.

const PERIODS: [number, string][] = [
  [7, "Last 7 days"],
  [30, "Last 30 days"],
  [90, "Last 90 days"],
];

const newKey = () => (crypto.randomUUID ? crypto.randomUUID() : String(Date.now()) + Math.random());

export function DeskProfitPage() {
  const { can } = useAuth();
  const [days, setDays] = useState(7);
  const view = useLoad(() => get<ProfitView>(`/v1/desk/profit?days=${days}`), [days]);
  const data = view.data;
  const p = data?.profit;
  const money = can("invoice.read");
  const wide = useMediaQuery(COLUMNS_FROM);
  return (
    <>
      <PageHeader
        title="Profit"
        description="What your order desk made: what buyers paid for the orders delivered, less the goods, delivery, adverts and what your sales people earned."
      />
      <div className="profit-period">
        <Field label="Period">
        <select value={days} onChange={(e) => setDays(Number(e.target.value))}>
          {PERIODS.map(([d, words]) => (
            <option key={d} value={d}>
              {words}
            </option>
          ))}
        </select>
        </Field>
      </div>
      <ErrorBox error={view.error} />
      {!p && !view.error && <Skeleton rows={5} label="Loading…" />}
      {p && data && nothingIn(p.total) && (
        <EmptyState icon="reports">
          No order reached your desk in this period.
        </EmptyState>
      )}
      {p && data && !nothingIn(p.total) && (
        <>
          <section aria-labelledby="profit-total-h" className="desk-forms profit-all">
            <h2 id="profit-total-h">In all</h2>
            <p className="sub" data-testid="profit-counts">
              {countWords(p.total)}
            </p>
            {p.total.orders > 0 && rateTiles(p.total).length > 0 && (
              <>
                <p className="sub profit-rates-about">Of the orders that came in these days, as they stand today:</p>
                <div className="stats profit-rates" role="group" aria-label="How the orders went" data-testid="profit-rates">
                  {rateTiles(p.total).map((t) => (
                    <div key={t.name} className="stat">
                      <span className="stat-label">{t.name}</span>
                      <span className="stat-value">{t.value}</span>
                      <span className="stat-hint">{t.of}</span>
                    </div>
                  ))}
                </div>
              </>
            )}
            {(speedTiles(p.total).length > 0 || repeatTile(p.total)) && (
              <div className="stats profit-rates" role="group" aria-label="How fast, and who came back" data-testid="profit-speed">
                {speedTiles(p.total).map((t) => (
                  <div key={t.name} className="stat">
                    <span className="stat-label">{t.name}</span>
                    <span className="stat-value">{t.value}</span>
                    <span className="stat-hint">{t.of}</span>
                  </div>
                ))}
                <RepeatTile tile={repeatTile(p.total)} />
              </div>
            )}
            <dl className="agent-statement" data-testid="profit-total">
              {moneyLines(p.total, data.costs).map(([name, value]) => (
                <div key={name}>
                  <dt>{name}</dt>
                  <dd>{value}</dd>
                </div>
              ))}
              {data.costs && (
                <div className="profit-made">
                  <dt>{p.total.made_kobo < 0 ? "Lost" : "Made"}</dt>
                  <dd>{nairaShort(Math.abs(p.total.made_kobo))}</dd>
                </div>
              )}
            </dl>
            {!data.costs && (
              <p className="sub" role="note">
                Costs and what was made show to people who may see your business's money.
              </p>
            )}
            {data.costs && p.no_cost > 0 && (
              <p className="warning" role="note">
                {p.no_cost === 1 ? "1 delivered order took" : `${p.no_cost} delivered orders took`} goods with no cost here, so those goods count as nothing: they were not taken from Stock, or have no cost price there. Link each package to its item, and give each item its cost price under
                Stock.
              </p>
            )}
          </section>
          <div className="two-cols">
            <Reasons id="cancelled" title="Why orders were cancelled" list={p.cancel_reasons} words={cancelWords} one="order" />
            <Reasons id="failed" title="Why deliveries failed" list={p.fail_reasons} words={failWords} one="delivery" more="deliveries" />
          </div>
          {p.total.orders === 0 && p.total.confirmed === 0 && p.total.delivered === 0 ? (
            <EmptyState icon="reports">No order reached your desk in this period, only what was spent on adverts.</EmptyState>
          ) : (
            PROFIT_DIMS.map(([dim, title]) =>
              (p[dim] ?? []).length === 0 ? null : (
                <section key={dim} aria-labelledby={`profit-by-${dim}-h`} className="desk-forms">
                  <h2 id={`profit-by-${dim}-h`}>{title}</h2>
                  {wide ? (
                    <ProfitTable dim={dim} title={title} rows={p[dim] ?? []} costs={data.costs} />
                  ) : (
                    <Items label={title}>
                      {(p[dim] ?? []).map((r) => (
                        <Row
                          key={r.key || "none"}
                          letter={rowName(dim, r).charAt(0).toUpperCase()}
                          title={rowName(dim, r)}
                          testid={`profit-${dim}`}
                          side={data.costs && dim !== "products" ? <span className={r.made_kobo < 0 ? "profit-side lost" : "profit-side"}>{madeWords(r.made_kobo)}</span> : undefined}
                          sub={<RowLines dim={dim} r={r} costs={data.costs} />}
                        />
                      ))}
                    </Items>
                  )}
                </section>
              ),
            )
          )}
        </>
      )}
      {p && data?.funnel && <VisitFunnel funnel={data.funnel} periodFrom={p.from} />}
      <div className={money ? "two-cols" : undefined}>
        {money && <Commission onSet={view.reload} />}
        <Sources money={money} onChange={view.reload} />
      </div>
    </>
  );
}

/** One way of looking at the profit, as a table on a computer: how its
 * orders went, then its money. The figures are the rows' own (RowLines). */
function ProfitTable({ dim, title, rows, costs }: { dim: ProfitDim; title: string; rows: ProfitRow[]; costs: boolean }) {
  const riders = dim === "agents";
  const codes = dim === "codes";
  const made = costs && dim !== "products";
  const of = (n: number, share: number | undefined, what: string) => (
    <>
      {n}
      {share !== undefined && <span className="profit-share">{`${pct(share)} ${what}`}</span>}
    </>
  );
  return (
    <RowTable
      caption={title}
      first={{ products: "Product", people: "Sales person", states: "Area", agents: "Rider", sources: "Source", codes: "Code" }[dim]}
      cols={[
        ...(dim === "products" ? [{ label: "Sold", num: true, under: 860 as const }] : []),
        ...(riders ? [] : [{ label: "Orders", num: true }, { label: "Confirmed", num: true }]),
        { label: "Delivered", num: true },
        ...(codes ? [{ label: "Taken off", num: true }] : [{ label: "Refused", num: true }]),
        { label: "Sales", num: true },
        ...(costs ? [{ label: "Spent", num: true }] : []),
        ...(made ? [{ label: "Made", num: true }] : []),
      ]}
      rows={rows.map((r) => {
        const spent = spentOn(r, dim);
        const more = [timeWords(r, dim), averageWords(r), dim === "products" ? extraWords(r) : "", dim === "sources" ? repeatWords(r) : "", riders || dim === "states" ? topFailWords(r) : "", ...(dim === "sources" ? adLines(r) : []), costs ? spent.words : ""].filter(Boolean);
        return {
          id: r.key || "none",
          title: rowName(dim, r),
          testid: `profit-${dim}`,
          sub: (
            <>
              {r.marketer && <span className="block">A marketer</span>}
              {dim === "products" && !!r.units && <span className="then-860">{r.units} sold</span>}
              {more.map((line) => (
                <span key={line} className="block">
                  {line}
                </span>
              ))}
            </>
          ),
          cells: [
            ...(dim === "products" ? [r.units ?? 0] : []),
            ...(riders ? [] : [r.orders, of(r.confirmed, r.rates?.confirmation, "of answered")]),
            of(r.delivered, r.rates?.delivery, riders ? "of taken" : "of confirmed"),
            codes ? nairaShort(r.discount_kobo ?? 0) : r.came ? of(r.came.refused, r.rates?.refusal, "of sent out") : "–",
            nairaShort(r.sales_kobo),
            ...(costs ? [nairaShort(spent.kobo)] : []),
            ...(made
              ? [
                  <span key="made" className={r.made_kobo < 0 ? "profit-side lost" : "profit-side"}>
                    {r.made_kobo < 0 ? madeWords(r.made_kobo) : nairaShort(r.made_kobo)}
                  </span>,
                ]
              : []),
          ],
        };
      })}
    />
  );
}

/** From a visit to delivered (ecommerce §10.5): in all, then by form or by source. */
function VisitFunnel({ funnel, periodFrom }: { funnel: Funnel; periodFrom: string }) {
  const [by, setBy] = useState<"forms" | "sources">("forms");
  const note = countedFromWords(funnel, periodFrom);
  const empty = funnel.total.visits === 0 && funnel.total.orders === 0;
  const rows = funnel[by].filter((s) => by === "forms" || s.visits > 0 || s.orders > 0);
  return (
    <section aria-labelledby="profit-funnel-h" className="desk-forms" data-testid="profit-funnel">
      <h2 id="profit-funnel-h">From visit to delivered</h2>
      <p className="sub">
        Each time a person opens one of your order forms from its link. Counted on our server as totals only: no cookie, nothing about the person is kept. Orders from other tools are left out.
      </p>
      {note && (
        <p className="hint funnel-note" role="note" data-testid="funnel-counted-from">
          {note}
        </p>
      )}
      {!empty && (
        <>
          <FunnelBars step={funnel.total} label="In all" testid="funnel-total" />
          <div className="segmented funnel-by" role="group" aria-label="Show the way">
            <button type="button" aria-pressed={by === "forms"} onClick={() => setBy("forms")} data-testid="funnel-by-form">
              By form
            </button>
            <button type="button" aria-pressed={by === "sources"} onClick={() => setBy("sources")} data-testid="funnel-by-source">
              By source
            </button>
          </div>
          <Items label={by === "forms" ? "By form" : "By source"}>
            {rows.map((s) => {
              const title = by === "forms" ? funnelFormName(s) : funnelSourceName(s);
              return (
                <Row
                  key={s.key || "none"}
                  icon={by === "forms" ? "forms" : undefined}
                  letter={by === "sources" ? title.charAt(0).toUpperCase() : undefined}
                  title={title}
                  testid={by === "forms" ? "funnel-form" : "funnel-source"}
                  side={<span className="profit-side">{orderedSide(s)}</span>}
                  sub={
                    <>
                      {by === "forms" && s.label && <span className="sub">{s.label}</span>}
                      {by === "sources" && s.marketer && <span className="sub">A marketer</span>}
                      <FunnelBars step={s} />
                    </>
                  }
                />
              );
            })}
          </Items>
        </>
      )}
    </section>
  );
}

/** A funnel's four steps as bars, the figures beside them; read as one line by a screen reader. */
function FunnelBars({ step, label, testid }: { step: FunnelStep; label?: string; testid?: string }) {
  const over = overWords(step);
  return (
    <div className={label ? "funnel funnel-total" : "funnel"} data-testid={testid}>
      {label && <h3 className="funnel-h">{label}</h3>}
      <p className="sr-only">{funnelWords(step)}</p>
      <dl className="funnel-steps" aria-hidden="true">
        {funnelSteps(step).map((x) => (
          <div key={x.name} className="funnel-step">
            <dt>{x.name}</dt>
            <dd className="funnel-bar">
              <span style={{ width: `${x.width}%` }} />
            </dd>
            <dd className="funnel-figure">
              {x.figure}
              {x.share && <span className="funnel-share"> · {x.share}</span>}
            </dd>
          </div>
        ))}
      </dl>
      {over && <span className="sub funnel-over">{over}</span>}
    </div>
  );
}

/** Repeat buyers in all: of the orders delivered, those from a phone that had one delivered before. */
function RepeatTile({ tile }: { tile?: { name: string; value: string; of: string } }) {
  if (!tile) return null;
  return (
    <div className="stat" data-testid="profit-repeat">
      <span className="stat-label">{tile.name}</span>
      <span className="stat-value">{tile.value}</span>
      <span className="stat-hint">{tile.of}</span>
    </div>
  );
}

/** A row's lines: its counts, its rates, why its deliveries failed, its money, and what its adverts brought. */
function RowLines({ dim, r, costs }: { dim: ProfitDim; r: ProfitRow; costs: boolean }) {
  const rates = rateWords(r, dim);
  const fails = dim === "agents" || dim === "states" ? topFailWords(r) : "";
  const money = moneyWords(r, costs, dim);
  const times = timeWords(r, dim);
  const extra = dim === "products" ? extraWords(r) : "";
  const repeat = dim === "sources" ? repeatWords(r) : "";
  return (
    <>
      <span className="sub">
        {countWords(r, dim)}
        {r.marketer ? " · A marketer" : ""}
      </span>
      {dim === "codes" ? (
        <span className="sub profit-row-rates" data-testid="profit-code">
          {codeWords(r)}
        </span>
      ) : (
        rates && (
          <span className="sub profit-row-rates" data-testid="profit-row-rates">
            {rates}
          </span>
        )
      )}
      {times && (
        <span className="sub" data-testid="profit-times">
          {times}
        </span>
      )}
      {extra && (
        <span className="sub" data-testid="profit-extra">
          {extra}
        </span>
      )}
      {repeat && (
        <span className="sub" data-testid="profit-repeat-row">
          {repeat}
        </span>
      )}
      {fails && <span className="sub">{fails}</span>}
      {money && <span className="sub">{money}</span>}
      {dim === "sources" &&
        adLines(r).map((line) => (
          <span key={line} className="sub" data-testid="profit-ads">
            {line}
          </span>
        ))}
    </>
  );
}

/** Reasons ranked, each with its share of them all; nothing when none was given. */
function Reasons({ id, title, list, words, one, more }: { id: string; title: string; list?: ReasonShare[]; words: (r: string) => string; one: string; more?: string }) {
  const rows = reasonRows(list, words, one, more);
  if (rows.length === 0) return null;
  return (
    <section aria-labelledby={`profit-${id}-h`} className="desk-forms">
      <h2 id={`profit-${id}-h`}>{title}</h2>
      <p className="sub">Of the orders that came in these days.</p>
      <Items label={title}>
        {rows.map((x) => (
          <Row
            key={x.reason || "none"}
            icon={id === "failed" ? "package" : "close"}
            title={x.name}
            testid={`profit-${id}`}
            side={<span className="profit-side">{x.share}</span>}
            sub={<span className="sub">{x.count}</span>}
          />
        ))}
      </Items>
    </section>
  );
}

/** The rule that is not one person's: it is for every sales person without their own. */
const ALL_SALES = "All sales people";

interface CommissionView {
  rules: CommissionRule[];
  people: { id: string; name: string }[];
}

function Commission({ onSet }: { onSet: () => void }) {
  const view = useLoad(() => get<CommissionView>("/v1/desk/commission"), []);
  const [changing, setChanging] = useState(false);
  const data = view.data;
  const who = (r: CommissionRule) => (r.user_id === null ? ALL_SALES : (data?.people.find((x) => x.id === r.user_id)?.name ?? "Someone who has left"));
  return (
    <section aria-labelledby="profit-commission-h" className="desk-forms">
      <h2 id="profit-commission-h">What sales people earn</h2>
      <p className="sub">For each order that was delivered and paid for. Nothing is earned for an order that was only confirmed.</p>
      <ErrorBox error={view.error} />
      {data && data.rules.length === 0 && <p className="sub">No rule yet: sales people earn nothing here.</p>}
      {data && data.rules.length > 0 && (
        <Items label="What sales people earn">
          {data.rules.map((r) => (
            <Row key={r.user_id ?? "all"} icon="members" title={who(r)} testid="profit-rule" sub={<span className="sub">{ruleWords(r)}</span>} />
          ))}
        </Items>
      )}
      {data && (
        <p>
          <button type="button" onClick={() => setChanging(true)}>
            Change what they earn
          </button>
        </p>
      )}
      {changing && data && (
        <CommissionForm
          view={data}
          onClose={() => setChanging(false)}
          onDone={() => {
            setChanging(false);
            view.reload();
            onSet();
          }}
        />
      )}
    </section>
  );
}

type RuleDraft = { kind: "none" | "amount" | "percent"; raw: string };
const NO_RULE: RuleDraft = { kind: "none", raw: "" };

function CommissionForm({ view, onClose, onDone }: { view: CommissionView; onClose: () => void; onDone: () => void }) {
  const start = (id: string | null): RuleDraft => {
    const r = view.rules.find((x) => x.user_id === id);
    return r ? { kind: r.kind, raw: ruleTyped(r) } : { kind: "none", raw: "" };
  };
  const [drafts, setDrafts] = useState<Record<string, RuleDraft>>(() => Object.fromEntries([["", start(null)], ...view.people.map((x) => [x.id, start(x.id)] as [string, RuleDraft])]));
  const act = useAction();
  const set = (id: string, d: Partial<RuleDraft>) => setDrafts((all) => ({ ...all, [id]: { ...(all[id] ?? NO_RULE), ...d } }));
  const problems = Object.entries(drafts).map(([id, d]) => [id, d.kind === "none" || d.raw.trim() === "" ? "" : ruleValue(d.kind, d.raw).problem] as [string, string]);
  const missing = Object.values(drafts).some((d) => d.kind !== "none" && d.raw.trim() === "");
  const bad = missing || problems.some(([, p]) => p !== "");
  // The rule for all sales people is asked of "each sales person"; a
  // person's own, of them by name.
  const one = (id: string, label: string, none: string, whom = label) => {
    const d = drafts[id] ?? NO_RULE;
    const problem = problems.find(([x]) => x === id)?.[1];
    return (
      <fieldset key={id} className="profit-rule">
        <legend>{label}</legend>
        <Field label={`How ${whom} earns`}>
          <select value={d.kind} onChange={(e) => set(id, { kind: e.target.value as RuleDraft["kind"] })}>
            <option value="none">{none}</option>
            <option value="amount">An amount for each order</option>
            <option value="percent">A percent of what the buyer paid</option>
          </select>
        </Field>
        {d.kind !== "none" && (
          <Field label={d.kind === "amount" ? `Amount for ${whom} (₦)` : `Percent for ${whom}`} hint={problem || undefined}>
            <input type="text" inputMode="decimal" value={d.raw} onChange={(e) => set(id, { raw: e.target.value })} required />
          </Field>
        )}
      </fieldset>
    );
  };
  return (
    <Modal title="What sales people earn" onClose={onClose}>
      <p>For each order delivered and paid for. A person's own rule is used in place of the one for all sales people.</p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const rules: CommissionRule[] = Object.entries(drafts)
            .filter(([, d]) => d.kind !== "none")
            .map(([id, d]) => ({ user_id: id === "" ? null : id, kind: d.kind as "amount" | "percent", value: ruleValue(d.kind as "amount" | "percent", d.raw).value }));
          void act.run(async () => {
            await put("/v1/desk/commission", { rules });
            onDone();
          }, "Saved.");
        }}
      >
        {one("", ALL_SALES, "Nothing", "each sales person")}
        {view.people.map((x) => one(x.id, x.name, "The same as all sales people"))}
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={act.busy || bad}>
            Save
          </button>
        </div>
      </form>
    </Modal>
  );
}

function Sources({ money, onChange }: { money: boolean; onChange: () => void }) {
  const view = useLoad(() => get<SourcesView>("/v1/desk/sources"), []);
  const [adding, setAdding] = useState(false);
  const [spending, setSpending] = useState<DeskSource | null>(null);
  const [renaming, setRenaming] = useState<DeskSource | null>(null);
  const act = useAction();
  const data = view.data;
  const done = () => {
    setAdding(false);
    setSpending(null);
    setRenaming(null);
    view.reload();
    onChange();
  };
  const copy = (text: string) => void act.run(async () => navigator.clipboard.writeText(text), "Copied.");
  return (
    <section aria-labelledby="profit-where-h" className="desk-forms">
      <h2 id="profit-where-h">Where buyers come from</h2>
      <p className="sub">Give each advert or marketer a link of its own. An order made through the link is counted under it.</p>
      <ErrorBox error={view.error} />
      <ErrorBox error={act.error} />
      {data && data.sources.length > 0 && (
        <Items label="Sources">
          {data.sources.map((s) => {
            const spent = data.spend.filter((x) => x.word === s.word);
            return (
              <Row key={s.word} icon={s.marketer ? "members" : "link"} title={s.name} testid="profit-source" sub={<span className="sub">{s.marketer ? "A marketer · " : ""}Word: {s.word}</span>}>
                <ul className="agent-holdings">
                  {data.links.map((l) => (
                    <li key={l.url}>
                      <span className="grow">
                        <strong>{l.label}</strong>
                        <span className="sub profit-link">{sourceLink(l.url, s.word)}</span>
                      </span>
                      <button type="button" className="small" aria-label={`Copy link to ${l.label} for ${s.name}`} onClick={() => copy(sourceLink(l.url, s.word))}>
                        Copy link
                      </button>
                    </li>
                  ))}
                  {data.links.length === 0 && (
                    <li>
                      <span className="sub">Publish your page, then its link shows here. Until then, add ?src={s.word} to the end of a form's address.</span>
                    </li>
                  )}
                  {money && spent.map((x) => (
                    <li key={x.id} data-testid="profit-spend">
                      <span className="grow">
                        <span className="sub">Spent {spendWords(x)}</span>
                      </span>
                      <button
                        type="button"
                        className="small"
                        disabled={act.busy}
                        aria-label={`Remove ${spendWords(x)} from ${s.name}`}
                        onClick={() => void act.run(async () => (await del(`/v1/desk/sources/spend/${x.id}`), done()), "Removed.")}
                      >
                        Remove
                      </button>
                    </li>
                  ))}
                </ul>
                {money && (
                  <button type="button" className="small" onClick={() => setSpending(s)}>
                    Enter spending
                  </button>
                )}
                <button type="button" className="small" aria-label={`Rename ${s.name}`} onClick={() => setRenaming(s)}>
                  Rename
                </button>
                {money && (
                  <button
                    type="button"
                    className="small"
                    disabled={act.busy}
                    aria-label={`Remove ${s.name}`}
                    onClick={() => {
                      if (window.confirm(`Remove ${s.name}? What you entered as spent on it goes too. Orders keep its word.`)) void act.run(async () => (await del(`/v1/desk/sources/${s.word}`), done()), "Removed.");
                    }}
                  >
                    Remove
                  </button>
                )}
              </Row>
            );
          })}
        </Items>
      )}
      {data && (
        <p>
          <button type="button" onClick={() => setAdding(true)}>
            Add a source
          </button>
        </p>
      )}
      {adding && <AddSource onClose={() => setAdding(false)} onDone={done} />}
      {renaming && <AddSource source={renaming} onClose={() => setRenaming(null)} onDone={done} />}
      {spending && <EnterSpend source={spending} spend={data?.spend ?? []} onClose={() => setSpending(null)} onDone={done} />}
    </section>
  );
}

/** A source added, or one renamed: its word, and so its links and orders, stay. */
function AddSource({ source, onClose, onDone }: { source?: DeskSource; onClose: () => void; onDone: () => void }) {
  const [name, setName] = useState(source?.name ?? "");
  const [marketer, setMarketer] = useState(source?.marketer ?? false);
  const act = useAction();
  return (
    <Modal title={source ? `Rename ${source.name}` : "Add a source"} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            await post("/v1/desk/sources", source ? { word: source.word, name, marketer } : { name, marketer });
            onDone();
          }, source ? "Renamed. Its link and its orders are the same." : "Added. Copy its link and use it in the advert.");
        }}
      >
        <Field label="Name" hint="What you call it: Facebook December, or a marketer's name.">
          <input type="text" value={name} maxLength={80} onChange={(e) => setName(e.target.value)} required />
        </Field>
        <label className="agent-keeps">
          <input type="checkbox" checked={marketer} onChange={(e) => setMarketer(e.target.checked)} />
          <span>
            This is a marketer
            <span className="sub">A person who brings you buyers.</span>
          </span>
        </label>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={act.busy || !name.trim()}>
            {source ? "Save" : "Add"}
          </button>
        </div>
      </form>
    </Modal>
  );
}

function EnterSpend({ source, spend, onClose, onDone }: { source: DeskSource; spend: SourceSpend[]; onClose: () => void; onDone: () => void }) {
  const today = new Date(Date.now() + 3600000).toISOString().slice(0, 10);
  const [day, setDay] = useState(today);
  const [month, setMonth] = useState(false);
  const [amount, setAmount] = useState("");
  const [key] = useState(newKey);
  const act = useAction();
  const kobo = typedKobo(amount);
  const ok = /^[₦,\d\s]+(\.\d{1,2})?$/.test(amount.trim()) && kobo > 0;
  // One amount is kept for a day or a month: a second is added to it, or takes its place.
  const had = spentAlready(spend, source.word, day, month);
  const enter = (amount_kobo: number, how: string, said: string) =>
    act.run(async () => {
      await postOnce(`/v1/desk/sources/${source.word}/spend`, `${key}-${how}-${amount_kobo}`, { day, whole_month: month, amount_kobo });
      onDone();
    }, said);
  return (
    <Modal title={`Spending on ${source.name}`} onClose={onClose}>
      <p>What you paid for this advert or to this marketer. It is taken off what the source made.</p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void enter(kobo + (had?.amount_kobo ?? 0), "add", had ? "Added to what was entered." : "Entered.");
        }}
      >
        <Field label={month ? "A day in the month" : "Day"}>
          <input type="date" value={day} max={today} onChange={(e) => setDay(e.target.value)} required />
        </Field>
        <label className="agent-keeps">
          <input type="checkbox" checked={month} onChange={(e) => setMonth(e.target.checked)} />
          <span>
            This is for the whole month
            <span className="sub">It is spread over the month's days.</span>
          </span>
        </label>
        <Field label="Amount spent (₦)" hint={amount.trim() !== "" && !ok ? "Enter an amount in naira." : undefined}>
          <input type="text" inputMode="decimal" value={amount} onChange={(e) => setAmount(e.target.value)} required />
        </Field>
        {had && (
          <p className="warning" role="note">
            {nairaShort(had.amount_kobo)} is entered already for this {month ? "month" : "day"}. Add this to it{ok ? `, which makes ${nairaShort(had.amount_kobo + kobo)}` : ""}, or put this in its place.
          </p>
        )}
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          {had && (
            <button type="button" disabled={act.busy || !ok || !day} onClick={() => void enter(kobo, "replace", "Entered in place of the amount before.")}>
              Replace it
            </button>
          )}
          <button type="submit" className="primary" disabled={act.busy || !ok || !day}>
            {had ? "Add to it" : "Enter"}
          </button>
        </div>
      </form>
    </Modal>
  );
}
