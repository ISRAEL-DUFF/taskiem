import { Fragment, useState } from "react";
import { Link } from "react-router-dom";
import { get, patch, post, postOnce, put } from "../api";
import {
  agentAway,
  agentSub,
  agentsFirst,
  cashAgeWords,
  cashProblem,
  cashWithRiders,
  holdingWords,
  lateDaysProblem,
  lateDaysWords,
  lateWords,
  lossAsk,
  nairaShort,
  owedNow,
  owedWords,
  quantityWords,
  sendProblem,
  sendingWords,
  sentWords,
  sendingsFor,
  statementLines,
  typedKobo,
  type Agent,
  type AgentHolding,
  type AgentMoney,
  type AgentsView,
  type RiderCash,
  type StockSending,
} from "../lib/agents";
import { heldDaysWords, lostLine, lostWords, type ItemDays } from "../lib/daysleft";
import { riderRateWords, riderTimeWords, topFailWords, type ProfitRow, type ProfitView } from "../lib/profit";
import { useAuth } from "../auth";
import { toast } from "../toast";
import { EmptyState, ErrorBox, Field, Items, Modal, PageHeader, Row, Skeleton, fmtTime, useAction, useLoad } from "../ui";

// E-commerce > Agents (docs/ecommerce.md): the riders who hold some of
// your stock and deliver from it. Send stock to one, record that it
// arrived, count what they hold, take some back. And their money: what
// each owes from cash collected, their statement, and the money they send
// back counted against it.

const newKey = () => (crypto.randomUUID ? crypto.randomUUID() : String(Date.now()) + Math.random());

export function DeskAgentsPage() {
  const view = useLoad(() => get<AgentsView>("/v1/desk/agents"), [], true);
  // How each rider's deliveries went in the last 30 days (the Profit page's figures).
  const went = useLoad(() => get<ProfitView>("/v1/desk/profit?days=30").catch(() => null), []);
  const riderRow = (id: string) => went.data?.profit.agents.find((r) => r.key === id);
  const [sending, setSending] = useState(false);
  const [arriving, setArriving] = useState<StockSending | null>(null);
  const [changing, setChanging] = useState<{ agent: Agent; holding: AgentHolding; what: "count" | "return" } | null>(null);
  const [money, setMoney] = useState<Agent | null>(null);
  const [limit, setLimit] = useState(false);
  const act = useAction();
  const data = view.data;
  const cashOf = (id: string) => data?.cash?.riders.find((c) => c.rider_id === id);
  const name = (id: string) => data?.agents.find((a) => a.id === id)?.name ?? "";
  // What can be said of a sending: it all came, or how many did. Shown on
  // the sending and on the holding it is on its way to.
  const arrivedButtons = (s: StockSending, of = "") => (
    <>
      {s.status === "sent" && (
        <button type="button" className="small" disabled={act.busy} aria-label={of ? `It all arrived: ${of}` : undefined} onClick={() => void act.run(async () => (await post(`/v1/desk/agents/sendings/${s.id}/arrived`, {}), view.reload()), "Arrived. It is with them now.")}>
          It all arrived
        </button>
      )}
      <button type="button" className="small" disabled={act.busy} aria-label={of ? `${s.status === "asked" ? "Record how many came" : "Not all came"}: ${of}` : undefined} onClick={() => setArriving(s)}>
        {s.status === "asked" ? "Record how many came" : "Not all came"}
      </button>
    </>
  );
  const done = () => {
    setSending(false);
    setArriving(null);
    setChanging(null);
    view.reload();
  };
  return (
    <>
      <PageHeader
        title="Agents"
        description="Your riders who hold some of your stock and deliver from it. An order in an agent's area goes to the one who has the goods."
        actions={
          data && data.agents.some((a) => !a.retired) && data.items.length > 0 ? (
            <button type="button" className="primary" onClick={() => setSending(true)}>
              Send stock
            </button>
          ) : undefined
        }
      />
      <ErrorBox error={view.error} />
      {!data && !view.error && <Skeleton rows={4} label="Loading…" />}
      {data && data.agents.length === 0 && (
        <EmptyState icon="package" action={<Link className="button" to="/storefront/riders">Add a rider</Link>}>
          An agent is one of your riders who holds your stock. Add a rider first, then send them stock from here.
        </EmptyState>
      )}
      {data && data.agents.length > 0 && data.items.length === 0 && (
        <p className="warning" role="note">
          You count no stock yet. <Link to="/storefront/stock">Start counting an item</Link>, then send some to a rider.
        </p>
      )}
      <div className="run-desk flip-cols agents-desk">
        <div>
          {data && data.sendings.length > 0 && (
            <section aria-labelledby="agents-way-h" className="desk-forms">
              <h2 id="agents-way-h">On the way</h2>
              <Items label="Stock on the way">
                {data.sendings.map((s) => (
                  <Row
                    key={s.id}
                    icon="package"
                    tone={s.status === "asked" ? "warn" : "info"}
                    title={`${quantityWords(s.quantity, s.unit)} × ${s.item}`}
                    testid="agent-sending"
                    attrs={{ "data-status": s.status }}
                    side={<span className={`badge sf-status ${s.status === "asked" ? "warn" : "info"}`}>{s.status === "asked" ? "Not all came" : "On the way"}</span>}
                    sub={
                      <>
                        <span className="sub">{sendingWords(s, name(s.rider_id))}</span>
                        <span className="sub">Sent {fmtTime(s.sent_at)}</span>
                      </>
                    }
                  >
                    {arrivedButtons(s)}
                  </Row>
                ))}
              </Items>
            </section>
          )}
          <ErrorBox error={act.error} />
          {data && data.agents.length > 0 && data.cash && <CashWithRiders cash={data.cash} onChange={() => setLimit(true)} />}
        </div>
        <div>
          {data && data.agents.length > 0 && (
            <section aria-labelledby="agents-h" className="desk-forms">
              <h2 id="agents-h">Your riders</h2>
              <Items label="Riders">
                {agentsFirst(data.agents).map((a) => (
                  <Row
                    key={a.id}
                    letter={a.name.charAt(0).toUpperCase() || "R"}
                    title={a.name}
                    tone={a.active ? undefined : "muted"}
                    side={agentAway(a) ? <span className="badge sf-status muted">{agentAway(a)}</span> : undefined}
                    testid="agent"
                    sub={
                      <>
                        <span className="sub">{agentSub(a)}</span>
                        <span className="sub" data-testid="agent-owed">
                          {owedWords(a.owed_kobo)}
                          {a.keeps_fee ? " · Keeps their fee from the cash" : ""}
                        </span>
                        {cashAgeWords(cashOf(a.id)) && (
                          <span className={cashOf(a.id)?.late ? "sub agent-cash-late" : "sub"} data-testid="agent-cash-age">
                            {cashAgeWords(cashOf(a.id))}
                            {cashOf(a.id)?.late && data.cash ? ` · ${lateWords(data.cash.late_days)}` : ""}
                          </span>
                        )}
                        <RiderWent row={riderRow(a.id)} />
                        {lostWords(a.lost) && (
                          <span className="sub" data-testid="agent-lost">
                            {lostWords(a.lost)}
                          </span>
                        )}
                      </>
                    }
                  >
                    <button type="button" className="small" onClick={() => setMoney(a)}>
                      Money
                    </button>
                    {a.holdings.length > 0 && (
                      <ul className="agent-holdings">
                        {a.holdings.map((h) => (
                          <li key={h.stock_item_id} data-testid="agent-holding">
                            <span className="grow">
                              <strong>{h.item}</strong>
                              <span className="sub">{holdingWords(h)}</span>
                              <HeldDays days={a.days_left?.find((x) => x.stock_item_id === h.stock_item_id)} />
                            </span>
                            {h.count === 0 && h.on_way > 0 && sendingsFor(data.sendings, h).map((x) => <Fragment key={x.id}>{arrivedButtons(x, `${quantityWords(x.quantity, x.unit)} × ${x.item} to ${a.name}`)}</Fragment>)}
                            {h.count > 0 && (
                              <>
                                <button type="button" className="small" onClick={() => setChanging({ agent: a, holding: h, what: "count" })}>
                                  Count
                                </button>
                                <button type="button" className="small" onClick={() => setChanging({ agent: a, holding: h, what: "return" })}>
                                  Take back
                                </button>
                              </>
                            )}
                          </li>
                        ))}
                      </ul>
                    )}
                  </Row>
                ))}
              </Items>
            </section>
          )}
        </div>
      </div>
      {sending && data && <SendStock view={data} onClose={() => setSending(false)} onDone={done} />}
      {arriving && <HowManyCame sending={arriving} rider={name(arriving.rider_id)} onClose={() => setArriving(null)} onDone={done} />}
      {changing && <ChangeHolding {...changing} onClose={() => setChanging(null)} onDone={done} />}
      {limit && data?.cash && (
        <LateCashLimit
          days={data.cash.late_days}
          onClose={() => setLimit(false)}
          onDone={() => {
            setLimit(false);
            view.reload();
          }}
        />
      )}
      {money && (
        <RiderMoney
          agent={money}
          onClose={() => {
            setMoney(null);
            view.reload();
          }}
        />
      )}
    </>
  );
}

/** How long a rider's stock of an item lasts at their pace, warned when under your number. */
function HeldDays({ days }: { days?: ItemDays }) {
  const words = heldDaysWords(days);
  if (!words) return null;
  return (
    <span className={days?.low ? "sub agent-cash-late" : "sub"} data-testid="agent-days-left">
      {words}
    </span>
  );
}

/** The cash with riders now: what came back today, what is still out, and when you are told. */
function CashWithRiders({ cash, onChange }: { cash: RiderCash; onChange: () => void }) {
  const { can } = useAuth();
  const late = cash.riders.filter((c) => c.late).length;
  return (
    <section aria-labelledby="agents-cash-h" className="desk-forms">
      <h2 id="agents-cash-h">Cash with riders</h2>
      <div className="stats profit-rates" role="group" aria-label="Cash with riders" data-testid="agents-cash">
        <div className="stat">
          <span className="stat-label">Back today</span>
          <span className="stat-value">{nairaShort(cash.in_today_kobo)}</span>
          <span className="stat-hint">Cash handed in and transfers counted</span>
        </div>
        <div className="stat">
          <span className="stat-label">Still with riders</span>
          <span className="stat-value">{nairaShort(cashWithRiders(cash))}</span>
          <span className="stat-hint">{late > 0 ? `${late === 1 ? "1 rider has" : `${late} riders have`} held some too long` : "None held too long"}</span>
        </div>
      </div>
      <p className="sub" data-testid="agents-late-days">
        {lateDaysWords(cash.late_days)}
      </p>
      {can("desk.manage") && (
        <p>
          <button type="button" className="small" onClick={onChange}>
            Change when you are told
          </button>
        </p>
      )}
    </section>
  );
}

function LateCashLimit({ days, onClose, onDone }: { days: number; onClose: () => void; onDone: () => void }) {
  const [raw, setRaw] = useState(String(days));
  const act = useAction();
  const problem = lateDaysProblem(raw);
  return (
    <Modal title="When to tell you of cash held too long" onClose={onClose}>
      <p>When a rider has not sent back cash they collected at the door for this long, you get a notice here and in your chat, once.</p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            await put("/v1/desk/agents/late-cash", { days: Number(raw) });
            onDone();
          }, "Saved.");
        }}
      >
        <Field label="Days a rider may hold cash" hint={problem || "From 1 to 30 days."}>
          <input type="text" inputMode="numeric" value={raw} onChange={(e) => setRaw(e.target.value)} required />
        </Field>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={act.busy || !!problem || raw.trim() === ""}>
            Save
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** A rider's last 30 days: delivered and refused of what they took, how long they take to deliver, and why theirs failed most. */
function RiderWent({ row }: { row?: ProfitRow }) {
  const rates = row ? riderRateWords(row) : "";
  const time = row ? riderTimeWords(row) : "";
  if (!row || (!rates && !time)) return null;
  const fails = topFailWords(row);
  return (
    <>
      {rates && (
        <span className="sub" data-testid="agent-rates">
          Last 30 days: {rates}
        </span>
      )}
      {time && (
        <span className="sub" data-testid="agent-time">
          {time}
        </span>
      )}
      {fails && (
        <span className="sub" data-testid="agent-fails">
          {fails}
        </span>
      )}
    </>
  );
}

function SendStock({ view, onClose, onDone }: { view: AgentsView; onClose: () => void; onDone: () => void }) {
  const riders = view.agents.filter((a) => a.active && !a.retired);
  const [rider, setRider] = useState(riders[0]?.id ?? "");
  const [item, setItem] = useState(view.items[0]?.stock_item_id ?? "");
  const [quantity, setQuantity] = useState("");
  const [carrier, setCarrier] = useState("");
  const [waybill, setWaybill] = useState("");
  const act = useAction();
  const chosen = view.items.find((i) => i.stock_item_id === item);
  const problem = sendProblem(quantity, chosen);
  return (
    <Modal title="Send stock to a rider" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            const out = await post<{ told?: boolean }>("/v1/desk/agents/sendings", { rider_id: rider, stock_item_id: item, quantity: Number(quantity), carrier, waybill });
            toast(sentWords(out, riders.find((a) => a.id === rider)?.name));
            onDone();
          }, false);
        }}
      >
        <Field label="Rider">
          <select value={rider} onChange={(e) => setRider(e.target.value)} required>
            {riders.map((a) => (
              <option key={a.id} value={a.id}>
                {a.name}
              </option>
            ))}
          </select>
        </Field>
        <Field label="What" hint={chosen ? `${quantityWords(Math.max(chosen.shelf, 0), chosen.unit)} on your shelf` : undefined}>
          <select value={item} onChange={(e) => setItem(e.target.value)} required>
            {view.items.map((i) => (
              <option key={i.stock_item_id} value={i.stock_item_id}>
                {i.item}
              </option>
            ))}
          </select>
        </Field>
        <Field label="How many" hint={problem || undefined}>
          <input type="number" inputMode="numeric" min={1} step={1} value={quantity} onChange={(e) => setQuantity(e.target.value)} required />
        </Field>
        <Field label="Sent by (optional)" hint="The transport company or person carrying it.">
          <input type="text" value={carrier} maxLength={80} onChange={(e) => setCarrier(e.target.value)} />
        </Field>
        <Field label="Waybill number (optional)">
          <input type="text" value={waybill} maxLength={80} onChange={(e) => setWaybill(e.target.value)} />
        </Field>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={act.busy || !rider || !item || !quantity || !!problem}>
            Send
          </button>
        </div>
      </form>
    </Modal>
  );
}

function HowManyCame({ sending, rider, onClose, onDone }: { sending: StockSending; rider: string; onClose: () => void; onDone: () => void }) {
  const [arrived, setArrived] = useState("");
  const act = useAction();
  const n = Number(arrived);
  const ok = arrived.trim() !== "" && Number.isInteger(n) && n >= 0 && n <= sending.quantity;
  return (
    <Modal title="How many arrived?" onClose={onClose}>
      <p>
        You sent {quantityWords(sending.quantity, sending.unit)} × {sending.item} to {rider || "your rider"}. What did not arrive is recorded as lost.
      </p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (n < sending.quantity && !window.confirm(lossAsk(sending.quantity - n, sending, rider || "your rider"))) return;
          void act.run(async () => {
            await post(`/v1/desk/agents/sendings/${sending.id}/arrived`, { arrived: n });
            onDone();
          }, n < sending.quantity ? `Recorded. ${sending.quantity - n} lost on the way.` : "Arrived. It is with them now.");
        }}
      >
        <Field label="How many arrived">
          <input type="number" inputMode="numeric" min={0} max={sending.quantity} step={1} value={arrived} onChange={(e) => setArrived(e.target.value)} required />
        </Field>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={act.busy || !ok}>
            Record
          </button>
        </div>
      </form>
    </Modal>
  );
}

function ChangeHolding({ agent, holding, what, onClose, onDone }: { agent: Agent; holding: AgentHolding; what: "count" | "return"; onClose: () => void; onDone: () => void }) {
  const [value, setValue] = useState("");
  const [key] = useState(newKey);
  const act = useAction();
  const n = Number(value);
  const whole = value.trim() !== "" && Number.isInteger(n);
  const ok = what === "count" ? whole && n >= 0 && n <= holding.count : whole && n >= 1 && n <= holding.count;
  const lost = what === "count" && ok ? holding.count - n : 0;
  return (
    <Modal title={what === "count" ? `Count ${agent.name}'s stock` : `Take stock back from ${agent.name}`} onClose={onClose}>
      <p>
        {agent.name} holds {quantityWords(holding.count, holding.unit)} × {holding.item}.{" "}
        {what === "count" ? "Say how many they have. Fewer is recorded as lost with them." : "What you take back goes on your shelf."}
      </p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (lost > 0 && !window.confirm(lossAsk(lost, holding, agent.name))) return;
          void act.run(async () => {
            await postOnce(`/v1/desk/agents/${agent.id}/${what}`, key, what === "count" ? { stock_item_id: holding.stock_item_id, counted: n } : { stock_item_id: holding.stock_item_id, quantity: n });
            onDone();
          }, what === "count" ? (lost > 0 ? `Counted. ${lost} lost.` : "Counted. Nothing is missing.") : "Taken back.");
        }}
      >
        <Field label={what === "count" ? "How many they have" : "How many to take back"} hint={lost > 0 ? `${lost} will be recorded as lost.` : undefined}>
          <input type="number" inputMode="numeric" min={what === "count" ? 0 : 1} max={holding.count} step={1} value={value} onChange={(e) => setValue(e.target.value)} required />
        </Field>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className={lost > 0 ? "danger" : "primary"} disabled={act.busy || !ok}>
            {what === "count" ? "Record the count" : "Take back"}
          </button>
        </div>
      </form>
    </Modal>
  );
}

const PERIODS: [number, string][] = [
  [7, "Last 7 days"],
  [30, "Last 30 days"],
  [90, "Last 90 days"],
];

// A rider's money: the statement for a period, the transfers that could be
// theirs to count, cash handed in, and whether they keep their fee.
function RiderMoney({ agent, onClose }: { agent: Agent; onClose: () => void }) {
  const [days, setDays] = useState(30);
  const [keeps, setKeeps] = useState(agent.keeps_fee);
  const [cash, setCash] = useState("");
  const [key, setKey] = useState(newKey);
  const view = useLoad(() => get<AgentMoney>(`/v1/desk/agents/${agent.id}/statement?days=${days}`), [agent.id, days], true);
  const act = useAction();
  const st = view.data?.statement;
  const problem = st ? cashProblem(cash, st.owed_kobo) : "";
  const after = () => {
    setCash("");
    setKey(newKey());
    view.reload();
  };
  return (
    <Modal title={`${agent.name}'s money`} onClose={onClose}>
      <Field label="Period">
        <select value={days} onChange={(e) => setDays(Number(e.target.value))}>
          {PERIODS.map(([d, words]) => (
            <option key={d} value={d}>
              {words}
            </option>
          ))}
        </select>
      </Field>
      <ErrorBox error={view.error} />
      {!st && !view.error && <Skeleton rows={4} label="Loading…" />}
      {st && (
        <>
          <dl className="agent-statement" data-testid="agent-statement">
            {statementLines(st).map(([name, value]) => (
              <div key={name}>
                <dt>{name}</dt>
                <dd>{value}</dd>
              </div>
            ))}
            {lostLine(view.data?.lost) && (
              <div data-testid="agent-statement-lost">
                <dt>{lostLine(view.data?.lost)?.[0]}</dt>
                <dd>{lostLine(view.data?.lost)?.[1]}</dd>
              </div>
            )}
          </dl>
          <p className={st.owed_kobo > 0 ? "agent-owed warn" : "agent-owed"} data-testid="agent-owed-now">
            <strong>{owedNow(st)}</strong>
            {st.owed_kobo > 0 && st.owed_since ? ` The oldest was delivered ${fmtTime(st.owed_since)}.` : ""}
          </p>
          {view.data && view.data.transfers.length > 0 && (
            <section aria-labelledby="agent-transfers-h">
              <h3 id="agent-transfers-h">Did they send one of these?</h3>
              <p className="sub">Transfers you received lately that are not counted for anything yet. Counting one clears the orders it covers, oldest first.</p>
              <ul className="agent-holdings">
                {view.data.transfers.map((t) => (
                  <li key={t.entry_id} data-testid="agent-transfer">
                    <span className="grow">
                      <strong>
                        {nairaShort(t.left_kobo)}
                        {t.exact ? " · Just what they owe" : ""}
                      </strong>
                      <span className="sub">
                        {t.description ? `${t.description} · ` : ""}
                        {fmtTime(t.at)}
                      </span>
                    </span>
                    <button
                      type="button"
                      className={t.exact ? "small primary" : "small"}
                      disabled={act.busy}
                      onClick={() =>
                        window.confirm(`Count this transfer of ${nairaShort(t.left_kobo)} as money ${agent.name} sent back? It cannot be undone here.`) &&
                        void act.run(async () => (await postOnce(`/v1/desk/agents/${agent.id}/remit`, key, { entry_id: t.entry_id }), after()), "Counted.")
                      }
                    >
                      Count this transfer
                    </button>
                  </li>
                ))}
              </ul>
            </section>
          )}
          {st.owed_kobo > 0 && (
            <form
              className="agent-cash"
              onSubmit={(e) => {
                e.preventDefault();
                if (!window.confirm(`Record that ${agent.name} handed in ${nairaShort(typedKobo(cash))} in cash? It cannot be undone here.`)) return;
                void act.run(async () => (await postOnce(`/v1/desk/agents/${agent.id}/remit`, key, { amount_kobo: typedKobo(cash), how: "cash" }), after()), "Recorded.");
              }}
            >
              <Field label="Cash they handed in (₦)" hint={problem || undefined}>
                <input type="text" inputMode="decimal" value={cash} onChange={(e) => setCash(e.target.value)} />
              </Field>
              <button type="submit" disabled={act.busy || cash.trim() === "" || !!problem}>
                Record cash
              </button>
            </form>
          )}
        </>
      )}
      <label className="agent-keeps">
        <input
          type="checkbox"
          checked={keeps}
          disabled={act.busy}
          onChange={(e) => {
            const on = e.target.checked;
            setKeeps(on);
            void act.run(async () => {
              try {
                await patch(`/v1/desk/agents/${agent.id}`, { keeps_fee: on });
              } catch (err) {
                setKeeps(!on);
                throw err;
              }
              view.reload();
            }, on ? "From now on they keep their fee and send back the rest." : "From now on they send back all the cash, and you pay their fee.");
          }}
        />
        <span>
          Keeps their delivery fee from the cash
          <span className="sub">They send back the rest. You do not pay that fee again.</span>
        </span>
      </label>
      <ErrorBox error={act.error} />
      <div className="row-actions">
        <button type="button" onClick={onClose}>
          Close
        </button>
        <button
          type="button"
          className="primary"
          disabled={act.busy || !st}
          onClick={() =>
            void act.run(async () => {
              const out = await post<{ sent: boolean }>(`/v1/desk/agents/${agent.id}/statement/send?days=${days}`, {});
              if (!out.sent) throw new Error(`${agent.name} is on no chat app yet, so nothing was sent.`);
            }, "Sent to their chat.")
          }
        >
          Send to their chat
        </button>
      </div>
    </Modal>
  );
}
