import { useState } from "react";
import { Link } from "react-router-dom";
import { get, post, postOnce } from "../api";
import { agentSub, agentsFirst, holdingWords, quantityWords, sendProblem, sendingWords, type Agent, type AgentHolding, type AgentsView, type StockSending } from "../lib/agents";
import { EmptyState, ErrorBox, Field, Items, Modal, PageHeader, Row, Skeleton, fmtTime, useAction, useLoad } from "../ui";

// E-commerce > Agents (docs/ecommerce.md): the riders who hold some of
// your stock and deliver from it. Send stock to one, record that it
// arrived, count what they hold, take some back.

const newKey = () => (crypto.randomUUID ? crypto.randomUUID() : String(Date.now()) + Math.random());

export function DeskAgentsPage() {
  const view = useLoad(() => get<AgentsView>("/v1/desk/agents"), [], true);
  const [sending, setSending] = useState(false);
  const [arriving, setArriving] = useState<StockSending | null>(null);
  const [changing, setChanging] = useState<{ agent: Agent; holding: AgentHolding; what: "count" | "return" } | null>(null);
  const act = useAction();
  const data = view.data;
  const name = (id: string) => data?.agents.find((a) => a.id === id)?.name ?? "";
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
          data && data.agents.length > 0 && data.items.length > 0 ? (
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
                {s.status === "sent" && (
                  <button type="button" className="small" disabled={act.busy} onClick={() => void act.run(async () => (await post(`/v1/desk/agents/sendings/${s.id}/arrived`, {}), view.reload()), "Arrived. It is with them now.")}>
                    It all arrived
                  </button>
                )}
                <button type="button" className="small" disabled={act.busy} onClick={() => setArriving(s)}>
                  {s.status === "asked" ? "Record how many came" : "Not all came"}
                </button>
              </Row>
            ))}
          </Items>
        </section>
      )}
      <ErrorBox error={act.error} />
      {data && data.agents.length > 0 && (
        <section aria-labelledby="agents-h" className="desk-forms">
          <h2 id="agents-h">Your riders</h2>
          <Items label="Riders">
            {agentsFirst(data.agents).map((a) => (
              <Row key={a.id} letter={a.name.charAt(0).toUpperCase() || "R"} title={a.name} tone={a.active ? undefined : "muted"} testid="agent" sub={<span className="sub">{agentSub(a)}</span>}>
                {a.holdings.length > 0 && (
                  <ul className="agent-holdings">
                    {a.holdings.map((h) => (
                      <li key={h.stock_item_id} data-testid="agent-holding">
                        <span className="grow">
                          <strong>{h.item}</strong>
                          <span className="sub">{holdingWords(h)}</span>
                        </span>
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
      {sending && data && <SendStock view={data} onClose={() => setSending(false)} onDone={done} />}
      {arriving && <HowManyCame sending={arriving} rider={name(arriving.rider_id)} onClose={() => setArriving(null)} onDone={done} />}
      {changing && <ChangeHolding {...changing} onClose={() => setChanging(null)} onDone={done} />}
    </>
  );
}

function SendStock({ view, onClose, onDone }: { view: AgentsView; onClose: () => void; onDone: () => void }) {
  const riders = view.agents.filter((a) => a.active);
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
            await post("/v1/desk/agents/sendings", { rider_id: rider, stock_item_id: item, quantity: Number(quantity), carrier, waybill });
            onDone();
          }, "Sent. It is on the way until they say it arrived.");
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
