import { useState, type ReactNode } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { ApiError, get, patch, post } from "../api";
import { EmptyState, ErrorBox, Field, Items, Modal, PageHeader, Row, Skeleton, useAction, useLoad } from "../ui";
import { Face, RowTable, Split, useSplit, type RowTableCol } from "../frame";
import { zoneLine } from "../lib/orders";
import { formatPrice } from "../lib/storefront";
import {
  RIDER_LIMITS,
  emptyRider,
  reachedLine,
  riderForm,
  riderProblem,
  riderRequest,
  riderSub,
  shareRiderText,
  stateLine,
  stateTone,
  type Rider,
  type RiderForm,
  type RidersView,
} from "../lib/riders";
import { Copy } from "./Forms";
import { StorefrontTabs } from "./Storefront";
import { SavedFill } from "./SavedFill";
import { useAuth } from "../auth";
import { PaySheet } from "./PaySheet";
import { RIDER_PAY_FIELDS, riderFill } from "../lib/paymessage";

/** The business's own riders (dispatch D1): who delivers its orders, the
 * areas they cover, where Taskiem reaches them and whether they are free. */
export function StorefrontRiders() {
  const [retired, setRetired] = useState(false);
  const view = useLoad(() => get<RidersView>(`/v1/riders${retired ? "?retired=true" : ""}`), [retired]);
  const [editing, setEditing] = useState<Rider | "new" | null>(null);
  const act = useAction();
  // Pay one rider, to the bank account kept for their pay.
  const { can } = useAuth();
  const mayPay = can("money.pay");
  // Riders are kept by who manages the shop; who handles orders only reads them.
  const manages = can("storefront.manage");
  const [paying, setPaying] = useState<{ rider: Rider; from: DOMRect }>();
  const v = view.data;
  // Riders are reached by text message; a Taskiem without them has none.
  const off = view.error instanceof ApiError && view.error.status === 409;
  // Wide enough, the riders are a table with the open one beside it.
  const split = useSplit();
  const [params] = useSearchParams();
  const open = v?.riders.find((r) => r.id === params.get("rider"));
  /** What can be done to a rider: small on their row, plain beside the list. */
  const actions = (r: Rider, at: string | undefined = "small") =>
    !retired && (manages || (mayPay && !!r.bank)) && (
      <>
      {mayPay && r.bank && (
        <button
          type="button"
          className={at || undefined}
          onClick={(e) => setPaying({ rider: r, from: e.currentTarget.getBoundingClientRect() })}
          data-testid="rider-pay"
        >
          Pay<span className="sr-only"> {r.name}</span>
        </button>
      )}
      {manages && (
        <button type="button" className={at || undefined} onClick={() => setEditing(r)}>
          Change<span className="sr-only"> {r.name}</span>
        </button>
      )}
      {manages && r.reached === "sms" && (
        <button
          type="button"
          className={at || undefined}
          disabled={act.busy}
          onClick={() => void act.run(async () => (await post(`/v1/riders/${r.id}/invite`), view.reload()), `Link sent to ${r.name}`)}
        >
          Send the link again<span className="sr-only"> to {r.name}</span>
        </button>
      )}
      {manages && (
      <button
        type="button"
        className={`${at} danger`}
        disabled={act.busy}
        onClick={() =>
          confirm(`Retire ${r.name}? They are offered no more deliveries, and keep the ones they made.`) &&
          void act.run(async () => (await post(`/v1/riders/${r.id}/retire`), view.reload()), `${r.name} retired`)
        }
      >
        Retire<span className="sr-only"> {r.name}</span>
      </button>
      )}
      </>
    );
  const linkCard = v?.tap_in_url && (
    <section className="card" aria-labelledby="riders-link">
      <h2 id="riders-link" style={{ marginTop: 0 }}>
        The link for riders
      </h2>
      <p className="hint">
        A rider you add gets this link by SMS. One tap opens WhatsApp with a message ready to send; after that, your deliveries reach them there. You can
        also share it yourself.
      </p>
      <div className="email-address">
        <code>{v.tap_in_url}</code>
        <Copy text={v.tap_in_url} label="Copy the link for riders" />
        <a className="button small" href={`https://wa.me/?text=${encodeURIComponent(shareRiderText(v.tap_in_url))}`} target="_blank" rel="noopener noreferrer">
          Share on WhatsApp
        </a>
      </div>
    </section>
  );
  const list = v && (
    <section className="card" aria-labelledby="riders-list">
      <div className="toolbar" style={{ marginBottom: 6 }}>
        <h2 id="riders-list" className="grow" style={{ margin: 0 }}>
          {retired ? "Retired riders" : "Your riders"}
        </h2>
        <button type="button" className="small" onClick={() => setRetired(!retired)}>
          {retired ? "Show current riders" : "Show retired riders"}
        </button>
      </div>
      {!retired && (
        <p className="hint">
          Riders say <strong>off</strong>, <strong>on</strong> or <strong>busy till 3pm</strong> to Taskiem on WhatsApp; it counts for every business they
          ride for, and you never see which.
        </p>
      )}
      {v.riders.length === 0 ? (
        <EmptyState icon="members">{retired ? "No retired riders." : manages ? "No riders yet. Add the people who deliver your orders." : "No riders yet. An owner or a manager adds them."}</EmptyState>
      ) : (
        split ? (
          <RowTable
            caption={retired ? "Retired riders" : "Your riders"}
            first="Rider"
            cols={[{ label: "Areas", under: 700 }, { label: "Fee a delivery", num: true, under: 560 }, { label: "Today", num: true, under: 860 }, { label: retired ? "" : "Now" }].slice(0, retired ? 3 : 4) as RowTableCol[]}
            rows={v.riders.map((r) => ({
              id: r.id,
              to: `/storefront/riders?rider=${encodeURIComponent(r.id)}`,
              lead: <Face name={r.name} />,
              title: r.name,
              sub: r.phone,
              current: r.id === open?.id,
              testid: "rider",
              cells: [
                r.zones.join(", ") || "All areas",
                r.fee_kobo > 0 ? formatPrice(r.fee_kobo) : "–",
                r.today ?? 0,
                <span key="now" className={`badge ${stateTone(r)}`}>
                  {stateLine(r)}
                </span>,
              ].slice(0, retired ? 3 : 4),
            }))}
          />
        ) : (
        <Items label={retired ? "Retired riders" : "Your riders"}>
          {v.riders.map((r) => (
            <Row
              key={r.id}
              letter={r.name}
              title={r.name}
              side={!retired && <span className={`badge ${stateTone(r)}`}>{stateLine(r)}</span>}
              sub={
                <span className="sub">
                  {r.phone} · {riderSub(r)}
                  {r.bank && <span className="block">Paid to {r.bank}</span>}
                </span>
              }
              testid="rider"
            >
              {actions(r)}
            </Row>
          ))}
        </Items>
        )
      )}
    </section>
  );
  return (
    <>
      <PageHeader
        title="Riders"
        description="The people who deliver your orders. They get your deliveries on WhatsApp, and tell Taskiem when they are working."
        actions={
          v && manages && (
            <>
              <Link className="button" to="/storefront/riders/pay">
                Pay riders
              </Link>
              <button type="button" className="primary" onClick={() => setEditing("new")}>
                Add a rider
              </button>
            </>
          )
        }
      />
      <StorefrontTabs />
      {off ? (
        <EmptyState icon="members">Riders need text messages, which are not set up on this Taskiem yet.</EmptyState>
      ) : (
        <ErrorBox error={view.error ?? act.error} />
      )}
      {!v && !view.error && <Skeleton rows={4} label="Loading your riders…" />}
      {v && (
        <>
          {!split && linkCard}
          {split ? (
            <Split
              list={list}
              open={open && <RiderOpen rider={open} retired={retired} actions={actions(open, "")} />}
              rest={linkCard}
              label={open?.name ?? "The rider"}
              closed="/storefront/riders"
              at={open?.id ?? ""}
            />
          ) : (
            list
          )}
        </>
      )}
      {paying && (
        <PaySheet
          title={`Pay ${paying.rider.name}`}
          actionId="pay.person"
          fields={RIDER_PAY_FIELDS}
          initial={riderFill(paying.rider.id, 0)}
          from="tools"
          rect={paying.from}
          lead={
            <p className="pay-lead" data-testid="pay-rider-lead">
              To {paying.rider.name}'s bank account, the one kept for their pay: {paying.rider.bank}
            </p>
          }
          onClose={() => setPaying(undefined)}
        />
      )}
      {editing && v && (
        <RiderModal
          rider={editing === "new" ? null : editing}
          zones={v.zones.map((z) => z.name)}
          zoneLines={v.zones.map(zoneLine)}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            if (retired) setRetired(false);
            else view.reload();
          }}
        />
      )}
    </>
  );
}

/** One rider beside the list: whether they are free, how they work for the
 * business, and what can be done. */
function RiderOpen({ rider: r, retired, actions }: { rider: Rider; retired: boolean; actions: ReactNode }) {
  return (
    <div className="open-one" data-testid="rider-open">
      <h2>{r.name}</h2>
      <p className="open-state">{retired ? "Retired" : <span className={`badge ${stateTone(r)}`}>{stateLine(r)}</span>}</p>
      {actions && <div className="toolbar">{actions}</div>}
      <dl className="kv">
        <dt>Phone</dt>
        <dd>{r.phone}</dd>
        <dt>Areas</dt>
        <dd>{r.zones.join(", ") || "All areas"}</dd>
        <dt>Fee a delivery</dt>
        <dd>{r.fee_kobo > 0 ? formatPrice(r.fee_kobo) : "Not set"}</dd>
        <dt>Deliveries today</dt>
        <dd>{r.today ?? 0}</dd>
        <dt>Reached</dt>
        <dd>{reachedLine(r)}</dd>
        {r.rating != null && !!r.ratings && (
          <>
            <dt>Customers' rating</dt>
            <dd>
              {r.rating.toFixed(1)} of 5 ({r.ratings})
            </dd>
          </>
        )}
        <dt>Paid to</dt>
        <dd>{r.bank ?? "No bank account yet: add it under Pay riders"}</dd>
      </dl>
      {r.not_answering && <p className="notice">Not answering offers today: passed over until they tap anything.</p>}
    </div>
  );
}

/** Add a rider, or change one: their name, areas, fee and whether they are on leave. */
function RiderModal({
  rider,
  zones,
  zoneLines,
  onClose,
  onSaved,
}: {
  rider: Rider | null;
  zones: string[];
  zoneLines: string[];
  onClose: () => void;
  onSaved: () => void;
}) {
  const adding = rider === null;
  const [f, setF] = useState<RiderForm>(() => (rider ? riderForm(rider) : emptyRider()));
  const [leave, setLeave] = useState(rider ? !rider.active : false);
  const [labels, setLabels] = useState(rider && zones.length === 0 ? rider.zones.join(", ") : "");
  const act = useAction();
  const set = (p: Partial<RiderForm>) => setF((x) => ({ ...x, ...p }));
  const form: RiderForm = zones.length > 0 ? f : { ...f, zones: labels.split(",").map((z) => z.trim()).filter(Boolean) };
  const problem = riderProblem(form, adding);
  const save = () =>
    act.run(
      async () => {
        if (adding) await post("/v1/riders", riderRequest(form, true));
        else await patch(`/v1/riders/${rider.id}`, { ...riderRequest(form, false), active: !leave });
        onSaved();
      },
      adding ? `${form.name.trim()} added; the link is on its way by SMS` : "Saved",
    );
  return (
    <Modal title={adding ? "Add a rider" : `Change ${rider.name}`} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void save();
        }}
      >
        <Field label="Name">
          <input value={f.name} maxLength={RIDER_LIMITS.name} onChange={(e) => set({ name: e.target.value })} autoFocus autoComplete="off" />
        </Field>
        {adding && (
          <div className="saved-fill-line">
            <SavedFill kind="phone" label="their mobile number" onPick={(_, p) => set({ phone: p })} />
          </div>
        )}
        {adding ? (
          <Field label="Mobile number" hint="They get the link to your deliveries by SMS on this number.">
            <input value={f.phone} type="tel" inputMode="tel" placeholder="0803 123 4567" onChange={(e) => set({ phone: e.target.value })} />
          </Field>
        ) : (
          <p className="hint">
            Mobile number: {rider.phone}. To use another number, retire {rider.name} and add the new one.
          </p>
        )}
        {zones.length > 0 ? (
          <fieldset className="sf-choices">
            <legend>Areas they cover</legend>
            {zones.map((z, i) => (
              <label key={z} className="sf-radio">
                <input
                  type="checkbox"
                  checked={f.zones.includes(z)}
                  onChange={(e) => set({ zones: e.target.checked ? [...f.zones, z] : f.zones.filter((x) => x !== z) })}
                />
                {zoneLines[i]}
              </label>
            ))}
          </fieldset>
        ) : (
          <Field
            label="Areas they cover"
            hint={
              <span className="sf-links">
                Separated by commas. List the areas you deliver to, with their fees, on the order form under <Link to="/storefront">Page</Link>.
              </span>
            }
          >
            <input value={labels} placeholder="Lekki, Ajah" onChange={(e) => setLabels(e.target.value)} />
          </Field>
        )}
        <Field label="Fee per delivery (₦)" hint="What you pay them for each delivery. Leave it empty if you pay them another way.">
          <input value={f.fee} inputMode="decimal" placeholder="1000" onChange={(e) => set({ fee: e.target.value })} />
        </Field>
        {!adding && (
          <label className="sf-radio">
            <input type="checkbox" checked={leave} onChange={(e) => setLeave(e.target.checked)} />
            On leave: keep them, but offer them nothing
          </label>
        )}
        {problem && f.name !== "" && <p className="error-text">{problem}</p>}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || !!problem}>
            {adding ? "Add the rider" : "Save"}
          </button>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  );
}
