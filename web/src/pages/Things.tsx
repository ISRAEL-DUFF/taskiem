import { useCallback, useEffect, useId, useRef, useState, type ReactNode } from "react";
import { Link, useLocation, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { ApiError, del, get, patch, post, sendWith } from "../api";
import { useAuth } from "../auth";
import { RowTable, Split, useSplit } from "../frame";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import { dateLabel, koboInput, naira } from "../lib/invoices";
import { lagosDate } from "../lib/money";
import {
  STATUSES,
  THING_SUPPLIERS_PATH,
  THINGS_PATH,
  byLabel,
  cameOn,
  detailsRequest,
  emptyThing,
  hadOf,
  keyFor,
  priceProblem,
  rowsOf,
  searchThings,
  statusRequest,
  statusSaid,
  statusSavable,
  statusTone,
  statusWords,
  thingLine,
  thingProblem,
  thingRemovable,
  thingRequest,
  thingsCount,
  thingsPath,
  type Thing,
  type ThingForm,
  type ThingStatus,
  type ThingsView,
} from "../lib/things";
import {
  fitting,
  knownLabel,
  labelChoices,
  type LabelSuggestion,
  type LabelsView,
  type SpendLabel,
} from "../lib/treat";
import { feeKobo } from "../lib/orders";
import {
  EmptyState,
  ErrorBox,
  Field,
  Item,
  Items,
  Modal,
  PageHeader,
  Skeleton,
  useAction,
  useLoad,
} from "../ui";
import { Icon } from "../icons";
import { useConfirm } from "./ConfirmSheet";
import { MoneyTabs } from "./Money";
import { LabelPick, useLabels } from "./TreatLine";
import { VoiceTextarea } from "../voiceType";

// Things we have (what a business buys §5.3), a page under Money: what the
// business keeps track of, one row each, grouped by label; a row's page
// with what happened to it (sold, broken, given away, gone: out of the
// totals, kept in the history); and Add something we have, for what was
// bought before Taskiem or outside it.

/** A server's refusal as a sentence. */
const plain = (e: unknown) => {
  if (e instanceof ApiError && (e.status === 400 || e.status === 409))
    e.message = e.message.replace(/^[a-z_]+: /, "");
  throw e;
};

/** The label of that name, found or made (none for ""). */
async function labelIdOf(
  name: string,
  labels: SpendLabel[] | undefined,
): Promise<string | undefined> {
  const n = name.trim();
  if (!n) return undefined;
  return (
    knownLabel(labels, n) ??
    (await post<SpendLabel>("/v1/money/labels", { name: n })).id
  );
}

/** /money/things and /money/things/:id: the list, and one of them; on a wide
 * window the one beside the list. */
export function ThingsAndOne() {
  const { id } = useParams();
  const { search } = useLocation();
  const split = useSplit();
  const { can } = useAuth();
  // What is changed on the open one shows on its row at once.
  const [changed, setChanged] = useState(0);
  const onChanged = useCallback(() => setChanged((n) => n + 1), []);
  if (!split || !can("table.read")) return id ? <ThingPage /> : <ThingsPage />;
  return <ThingsPage openId={id ?? ""} changed={changed} open={id && <ThingPage key={id} onChanged={onChanged} />} closed={`/money/things${search}`} />;
}

function ThingsPage({ openId, changed = 0, open, closed }: { /** Set, empty or not, when the open one stands beside the list. */ openId?: string; changed?: number; open?: ReactNode; closed?: string }) {
  const { can } = useAuth();
  const table = useMediaQuery(COLUMNS_FROM);
  const [params, setParams] = useSearchParams();
  const all = params.get("all") === "true";
  const line = params.get("line");
  const read = can("table.read");
  const path = thingsPath(all, line);
  // Only for those who may see them; each answer kept with what it is of,
  // so the totals of the last filter are not shown while the next loads.
  const view = useLoad(
    () =>
      read
        ? get<ThingsView>(path).then((v) => ({ path, v }))
        : Promise.resolve(undefined),
    [read, path],
  );
  useEffect(() => {
    if (changed) view.reload();
  }, [changed, view.reload]);
  const [adding, setAdding] = useState(false);
  const kept = params.size > 0 ? `?${params}` : "";
  const q = params.get("q") ?? "";
  const v = view.data?.path === path ? view.data.v : undefined;
  const rows = v ? rowsOf(v.things, line) : [];
  // A search keeps the rows it finds, each under its label, with their
  // own count and cost; the hero stays what the business has.
  const found = q.trim() ? searchThings(rows, q) : rows;
  // One order line's: its sections and hero of its own rows still had.
  const groups = v ? byLabel(found, line || q.trim() ? undefined : v.groups) : [];
  const had = line ? hadOf(rows) : v;
  const setQ = (s: string) => {
    const next = new URLSearchParams(params);
    if (s) next.set("q", s);
    else next.delete("q");
    setParams(next, { replace: true });
  };
  const head = (
    <>
      <PageHeader
        title="Things we have"
        description="What the business keeps track of, one row each: what it cost, when it came and from whom."
        actions={
          can("table.edit") && (
            <button type="button" className="primary" onClick={() => setAdding(true)}>
              Add something we have
            </button>
          )
        }
      />
      <MoneyTabs />
    </>
  );
  const list = !read ? (
        <p className="notice">Someone who may see your stock can see Things we have.</p>
      ) : (
        <>
          <ErrorBox error={view.error} />
          {!v && !view.error && <Skeleton rows={3} label="Loading Things we have…" />}
          {v && had && (
            <>
              <section className="hero" aria-label="What you have" data-testid="things-hero">
                <div className="hero-top">
                  <span className="hero-label">{line ? "What they cost, from this order line" : "What they cost"}</span>
                  <span className="hero-tag">{thingsCount(had.count)}</span>
                </div>
                <div className="hero-amount">{naira(had.total_kobo)}</div>
                <p className="hero-sub">
                  {line ? "Those from this order line you still have." : "Those you still have."} Sold, broken, given away or gone leave the totals.
                </p>
              </section>
              {line ? (
                <p className="notice" data-testid="things-of-line">
                  The rows from one order line.{" "}
                  <Link to="/money/things">See them all</Link>
                </p>
              ) : (
                <label className="sf-toggle">
                  <input
                    type="checkbox"
                    checked={all}
                    onChange={(e) => {
                      const next = new URLSearchParams(params);
                      if (e.target.checked) next.set("all", "true");
                      else next.delete("all");
                      setParams(next, { replace: true });
                    }}
                  />
                  Show those no longer had
                </label>
              )}
              {rows.length > 0 && (
                <label className="field things-search">
                  <span className="sr-only">Search Things we have</span>
                  <input
                    type="search"
                    value={q}
                    placeholder="Search by name, label, supplier or serial"
                    aria-label="Search Things we have"
                    data-testid="things-search"
                    onChange={(e) => setQ(e.target.value)}
                  />
                </label>
              )}
              {groups.length === 0 ? (
                q.trim() && rows.length > 0 ? (
                  <EmptyState icon="search">
                    Nothing on Things we have matches “{q.trim()}”.
                  </EmptyState>
                ) : (
                  <EmptyState icon="tag">
                    Nothing yet. What you buy and keep track of comes here when it arrives, or add something by hand.
                  </EmptyState>
                )
              ) : table ? (
                <RowTable
                  caption="Things we have, by label"
                  first="Thing"
                  cols={[{ label: "From", under: 700 }, { label: "Came", under: 700 }, { label: "Status" }, { label: "Cost", num: true }]}
                  days={groups.map((g) => ({
                    key: g.key,
                    testid: "things-group",
                    label: (
                      <>
                        {g.label}
                        <span className="hint">
                          {" "}
                          {thingsCount(g.count)}, {naira(g.total_kobo)}
                        </span>
                      </>
                    ),
                    rows: g.rows.map((t) => ({
                      id: t.id,
                      to: `/money/things/${t.id}${kept}`,
                      title: t.name,
                      sub: <span className="then-700">{thingLine(t, dateLabel)}</span>,
                      lead: (
                        <span className={`list-icon${t.status === "have" ? "" : " muted"}`} aria-hidden="true">
                          <Icon name="tag" />
                        </span>
                      ),
                      cells: [
                        t.supplier || "–",
                        dateLabel(cameOn(t)),
                        <span key="s" className={`badge ${statusTone(t.status)}`}>
                          {statusWords(t.status)}
                        </span>,
                        t.cost_kobo !== undefined ? naira(t.cost_kobo) : "–",
                      ],
                      current: t.id === openId,
                      testid: "thing-row",
                    })),
                  }))}
                />
              ) : (
                groups.map((g) => (
                  <section key={g.key} aria-label={g.label} data-testid="things-group">
                    <h2 className="things-head">
                      {g.label}
                      <span className="hint">
                        {" "}
                        {thingsCount(g.count)}, {naira(g.total_kobo)}
                      </span>
                    </h2>
                    <Items label={`${g.label}: things`}>
                      {g.rows.map((t) => (
                        <Item
                          key={t.id}
                          to={`/money/things/${t.id}`}
                          icon="tag"
                          tone={t.status === "have" ? undefined : "muted"}
                          title={t.name}
                          side={t.cost_kobo !== undefined ? naira(t.cost_kobo) : undefined}
                          sub={thingLine(t, dateLabel)}
                          sideSub={<span className={`badge ${statusTone(t.status)}`}>{statusWords(t.status)}</span>}
                          testid="thing-row"
                        />
                      ))}
                    </Items>
                  </section>
                ))
              )}
            </>
          )}
        </>
      );
  return (
    <>
      {openId === undefined ? (
        <>
          {head}
          {list}
        </>
      ) : (
        <Split head={head} list={list} open={open} label="The open one" closed={closed} />
      )}
      {adding && (
        <AddThingModal
          onClose={() => setAdding(false)}
          onAdded={() => {
            setAdding(false);
            view.reload();
          }}
        />
      )}
    </>
  );
}

/** The business's suppliers, for From whom. */
function useSuppliers() {
  return useLoad(
    () => get<{ suppliers: { id: string; name: string }[] }>(THING_SUPPLIERS_PATH).then((v) => v.suppliers, () => []),
    [],
  );
}

/** From whom: one of the business's suppliers, or Not said. */
function SupplierSelect({
  value,
  suppliers,
  onChange,
}: {
  value: string;
  suppliers: { id: string; name: string }[] | undefined;
  onChange: (id: string) => void;
}) {
  return (
    <select value={value} onChange={(e) => onChange(e.target.value)}>
      <option value="">Not said</option>
      {(suppliers ?? []).map((s) => (
        <option key={s.id} value={s.id}>
          {s.name}
        </option>
      ))}
    </select>
  );
}

/** Add something we have: anything bought before Taskiem or outside it. */
function AddThingModal({ onClose, onAdded }: { onClose: () => void; onAdded: () => void }) {
  const [f, setF] = useState<ThingForm>(emptyThing);
  const [tried, setTried] = useState(false);
  const labels = useLabels();
  const suppliers = useSuppliers();
  const act = useAction();
  const today = lagosDate(new Date());
  const problem = thingProblem(f, today);
  // The label: a suggestion from the name, as the order's question makes
  // it (GET /v1/money/labels?item=), once the name settles; pre-selected
  // while the person has not typed or picked one. A new name is made when
  // the row is added.
  const [named, setNamed] = useState("");
  const touched = useRef(false);
  useEffect(() => {
    const t = setTimeout(() => setNamed(f.name.trim()), 600);
    return () => clearTimeout(t);
  }, [f.name]);
  const sugg = useLoad(
    () =>
      named
        ? get<LabelsView>(`/v1/money/labels?item=${encodeURIComponent(named)}`).then(
            (r) => r.suggestions,
            (): LabelSuggestion[] => [],
          )
        : Promise.resolve(undefined),
    [named],
  );
  const first = fitting(sugg.data);
  useEffect(() => {
    if (!touched.current) setF((x) => ({ ...x, label: first }));
  }, [first]);
  const set = (p: Partial<ThingForm>) => setF((x) => ({ ...x, ...p }));
  return (
    <Modal title="Add something we have" onClose={onClose}>
      <form
        data-testid="add-thing"
        onSubmit={(e) => {
          e.preventDefault();
          setTried(true);
          if (problem) return;
          void act.run(async () => {
            const labelId = await labelIdOf(f.label, labels.data);
            await post(THINGS_PATH, thingRequest(f, labelId)).catch(plain);
            onAdded();
          }, `${f.name.trim()} is on Things we have`);
        }}
      >
        <Field label="What is it?">
          <input value={f.name} maxLength={200} autoFocus onChange={(e) => set({ name: e.target.value })} />
        </Field>
        <LabelPick
          item={f.name.trim() || "it"}
          value={f.label}
          picks={labelChoices(labels.data, sugg.data)}
          onChange={(label) => {
            touched.current = true;
            set({ label });
          }}
        />
        <Field label="From whom" hint="Optional">
          <SupplierSelect value={f.supplierId} suppliers={suppliers.data} onChange={(supplierId) => set({ supplierId })} />
        </Field>
        <Field label="What it cost" hint="In naira, like 250,000">
          <input inputMode="decimal" value={f.cost} onChange={(e) => set({ cost: e.target.value })} />
        </Field>
        <Field label="When it came" hint="Today when left empty">
          <input type="date" value={f.came} max={today} onChange={(e) => set({ came: e.target.value })} />
        </Field>
        <Field label="Serial number" hint="Optional">
          <input value={f.serial} maxLength={100} onChange={(e) => set({ serial: e.target.value })} />
        </Field>
        <Field label="Warranty ends" hint="Optional">
          <input type="date" value={f.warranty} onChange={(e) => set({ warranty: e.target.value })} />
        </Field>
        <Field label="Note" hint="Optional">
          <VoiceTextarea value={f.note} maxLength={500} rows={2} onChange={(e) => set({ note: e.target.value })} />
        </Field>
        {tried && problem && (
          <div className="error" role="alert">
            {problem}
          </div>
        )}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy}>
            Add it
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** One of Things we have: what happened to it, its details, the order it
 * came on. */
function ThingPage({ onChanged }: { /** Beside the list, which reads again. */ onChanged?: () => void }) {
  const { id = "" } = useParams();
  const { can } = useAuth();
  const read = can("table.read");
  const view = useLoad(
    () =>
      read
        ? get<{ thing: Thing }>(`${THINGS_PATH}/${encodeURIComponent(id)}`)
        : Promise.resolve(undefined),
    [read, id],
  );
  const [editing, setEditing] = useState(false);
  const { confirm, node } = useConfirm();
  const removing = useAction();
  const navigate = useNavigate();
  const remove = async (x: Thing) =>
    (await confirm({ title: `Take ${x.name} off?`, body: "It is gone from Things we have, its history too. For one you had and no longer have, choose Sold, Broken, Given away or Gone instead.", ok: "Take it off", cancel: "Keep it" })) &&
    removing.run(async () => {
      await del(`${THINGS_PATH}/${encodeURIComponent(x.id)}`).catch(plain);
      onChanged?.();
      navigate("/money/things");
    }, `${x.name} is off Things we have`);
  const t = view.data?.thing;
  const saved = () => {
    view.reload();
    onChanged?.();
  };
  const { search } = useLocation();
  const edit = can("table.edit");
  if (!read)
    return (
      <>
        <p className="crumbs">
          <Link to="/money/things" aria-label="Back to Things we have">
            Things we have
          </Link>
        </p>
        <PageHeader title="Something we have" />
        <p className="notice">Someone who may see your stock can see Things we have.</p>
      </>
    );
  return (
    <>
      <p className="crumbs">
        <Link to={`/money/things${search}`} aria-label="Back to Things we have">
          Things we have
        </Link>
      </p>
      <PageHeader title={t?.name ?? "Something we have"} />
      <ErrorBox error={view.error} />
      {!t ? (
        !view.error && <Skeleton rows={3} label="Loading it…" />
      ) : (
        <div className={onChanged ? undefined : "run-desk"}>
          <div>
          <section className="hero" aria-label="What it cost" data-testid="thing-hero">
            <div className="hero-top">
              <span className="hero-label">What it cost</span>
              <span className="hero-tag" data-testid="thing-status">
                {statusWords(t.status)}
              </span>
            </div>
            <div className={t.cost_kobo !== undefined ? "hero-amount" : "hero-amount words"}>
              {t.cost_kobo !== undefined ? naira(t.cost_kobo) : "Not said"}
            </div>
            <p className="hero-sub">
              {t.status === "have"
                ? "You have it."
                : `${statusWords(t.status)} on ${dateLabel(lagosDate(new Date(t.status_at)))}. Kept in the history, out of the totals.`}
            </p>
          </section>
          <section className="card" aria-labelledby="thing-about">
            <h2 id="thing-about">About it</h2>
            <dl className="kv" data-testid="thing-facts">
                <dt>Label</dt>
                <dd>{t.label || "Not labelled"}</dd>
                <dt>From</dt>
                <dd>{t.supplier || "Not said"}</dd>
                <dt>Came</dt>
                <dd>{dateLabel(cameOn(t))}</dd>
                <dt>Order</dt>
                <dd>
                  {t.purchase_order_id ? (
                    <Link to={`/purchases/${t.purchase_order_id}`}>{t.order_reference || "The order it came on"}</Link>
                  ) : (
                    "Added by hand"
                  )}
                </dd>
                <dt>Serial number</dt>
                <dd>{t.serial || "None"}</dd>
                <dt>Warranty ends</dt>
                <dd>{t.warranty_until ? dateLabel(t.warranty_until) : "None"}</dd>
                <dt>Note</dt>
                <dd>{t.note || "None"}</dd>
            </dl>
            {edit && (
              <div className="toolbar">
                <button type="button" onClick={() => setEditing(true)}>
                  Change the details
                </button>
                {thingRemovable(t) && (
                  <button type="button" disabled={removing.busy} onClick={() => void remove(t)} data-testid="thing-remove">
                    Added by mistake? Take it off
                  </button>
                )}
              </div>
            )}
            <ErrorBox error={removing.error} />
            {node}
          </section>
          </div>
          <div>
          {edit ? (
            <StatusCard key={`${t.status}-${t.sale_entry_id ?? ""}`} thing={t} onSaved={saved} />
          ) : (
            <p className="notice">Someone who may buy for the business can change it.</p>
          )}
          </div>
        </div>
      )}
      {editing && t && (
        <DetailsModal
          thing={t}
          onClose={() => setEditing(false)}
          onSaved={() => {
            setEditing(false);
            saved();
          }}
        />
      )}
    </>
  );
}

/** What happened to it: Have, Sold (with what it sold for, money in, for
 * those who manage money), Broken, Given away, Gone. */
function StatusCard({ thing: t, onSaved }: { thing: Thing; onSaved: () => void }) {
  const { can } = useAuth();
  const money = can("invoice.manage");
  const [status, setStatus] = useState<ThingStatus>(t.status);
  const [price, setPrice] = useState("");
  const [how, setHow] = useState<"cash" | "transfer">("cash");
  // Kept for the same change tried again; new when the change differs.
  const key = useRef<{ body: string; key: string }>(undefined);
  const act = useAction();
  const navigate = useNavigate();
  const priceId = useId();
  // A sale recorded already is not recorded again.
  const pricing = status === "sold" && !t.sale_entry_id;
  // Sold with its money recorded: it stays sold (the server refuses).
  const soldWithMoney = t.status === "sold" && !!t.sale_entry_id;
  const problem = pricing ? priceProblem(price, money) : "";
  const kobo = pricing && price.trim() ? feeKobo(price) : undefined;
  return (
    <section className="card" aria-labelledby="thing-status-h" data-testid="thing-change">
      <h2 id="thing-status-h">What happened to it</h2>
      <div
        role="radiogroup"
        aria-label="What happened to it"
        aria-describedby={soldWithMoney ? `${priceId}-kept` : undefined}
      >
        {STATUSES.map((s) => (
          <label key={s.value} className="sf-radio">
            <input
              type="radio"
              name="thing-status"
              checked={status === s.value}
              disabled={soldWithMoney && s.value !== "sold"}
              onChange={() => setStatus(s.value)}
            />
            {s.label}
          </label>
        ))}
      </div>
      {pricing && (
        <>
          <label className="field" htmlFor={priceId}>
            <span>What it sold for (optional)</span>
            <input
              id={priceId}
              inputMode="decimal"
              value={price}
              disabled={!money}
              aria-describedby={money ? undefined : `${priceId}-why`}
              onChange={(e) => setPrice(e.target.value)}
            />
          </label>
          {money ? (
            <>
              <p className="hint">With a price it is money in, Sale of things we had.</p>
              {price.trim() !== "" && (
                <Field label="Paid">
                  <select value={how} onChange={(e) => setHow(e.target.value as "cash" | "transfer")}>
                    <option value="cash">In cash</option>
                    <option value="transfer">By transfer</option>
                  </select>
                </Field>
              )}
            </>
          ) : (
            <p className="hint" id={`${priceId}-why`} data-testid="sale-price-why">
              Only someone who manages money can record what it sold for, since it is money in. You can mark it sold without a price.
            </p>
          )}
        </>
      )}
      {soldWithMoney ? (
        <p className="hint" id={`${priceId}-kept`} data-testid="sold-kept">
          What it sold for is recorded, as money in, so it stays sold.
        </p>
      ) : (
        status === "sold" &&
        t.sale_entry_id && <p className="hint">What it sold for is recorded, as money in.</p>
      )}
      {problem && price.trim() !== "" && (
        <div className="error" role="alert">
          {problem}
        </div>
      )}
      <ErrorBox error={act.error} />
      <div className="toolbar">
        <button
          type="button"
          className="primary"
          disabled={act.busy || !!problem || !statusSavable(t, status, price, money)}
          onClick={() =>
            void act.run(async () => {
              const body = statusRequest(status, pricing ? price : "", how);
              key.current = keyFor(key.current, body);
              await sendWith("PATCH", `${THINGS_PATH}/${t.id}`, body, {
                "Idempotency-Key": key.current.key,
              }).catch(plain);
              onSaved();
            }, statusSaid(t.name, status, kobo))
          }
        >
          Save
        </button>
        {t.sale_entry_id && (
          <button type="button" onClick={() => navigate(`/money/transactions/${encodeURIComponent(t.sale_entry_id ?? "")}`)}>
            See money in
          </button>
        )}
      </div>
    </section>
  );
}

/** Its name, what it cost, when it came, its serial, warranty, note and label. */
function DetailsModal({ thing: t, onClose, onSaved }: { thing: Thing; onClose: () => void; onSaved: () => void }) {
  const today = lagosDate(new Date());
  // What one that came on an order cost is the order's.
  const byHand = !t.purchase_order_id;
  const [f, setF] = useState({
    name: t.name,
    cost: t.cost_kobo !== undefined ? koboInput(t.cost_kobo) : "",
    came: cameOn(t),
    serial: t.serial ?? "",
    warranty: (t.warranty_until ?? "").slice(0, 10),
    note: t.note ?? "",
    label: t.label ?? "",
    supplierId: t.supplier_id ?? "",
  });
  const labels = useLabels();
  const suppliers = useSuppliers();
  const act = useAction();
  const set = (p: Partial<typeof f>) => setF((x) => ({ ...x, ...p }));
  const problem = thingProblem(f, today);
  return (
    <Modal title={`Change ${t.name}`} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (problem) return;
          void act.run(async () => {
            const body = detailsRequest(t, byHand ? f : { ...f, cost: undefined });
            if (f.label.trim() !== (t.label ?? "")) {
              const id = await labelIdOf(f.label, labels.data);
              if (id) body.label_id = id;
              else body.clear_label = true;
            }
            if (Object.keys(body).length > 0) await patch(`${THINGS_PATH}/${t.id}`, body).catch(plain);
            onSaved();
          }, "Saved");
        }}
      >
        <Field label="What is it?">
          <input value={f.name} maxLength={200} onChange={(e) => set({ name: e.target.value })} />
        </Field>
        {byHand ? (
          <Field label="What it cost" hint="In naira, like 250,000">
            <input inputMode="decimal" value={f.cost} onChange={(e) => set({ cost: e.target.value })} />
          </Field>
        ) : (
          <p className="hint">What it cost is the order's: change it there.</p>
        )}
        <Field label="When it came">
          <input type="date" value={f.came} max={today} onChange={(e) => set({ came: e.target.value })} />
        </Field>
        <LabelPick
          item={t.name}
          value={f.label}
          picks={labelChoices(labels.data, undefined)}
          onChange={(label) => set({ label })}
        />
        <Field label="From whom">
          <SupplierSelect value={f.supplierId} suppliers={suppliers.data} onChange={(supplierId) => set({ supplierId })} />
        </Field>
        <Field label="Serial number">
          <input value={f.serial} maxLength={100} onChange={(e) => set({ serial: e.target.value })} />
        </Field>
        <Field label="Warranty ends">
          <input type="date" value={f.warranty} onChange={(e) => set({ warranty: e.target.value })} />
        </Field>
        <Field label="Note">
          <VoiceTextarea value={f.note} maxLength={500} rows={2} onChange={(e) => set({ note: e.target.value })} />
        </Field>
        {problem && (
          <div className="error" role="alert">
            {problem}
          </div>
        )}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || !!problem}>
            Save
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}
