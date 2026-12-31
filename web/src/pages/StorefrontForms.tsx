import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { ApiError, get, post, put } from "../api";
import { useAuth } from "../auth";
import { ErrorBox, Field, Skeleton, useAction, useLoad } from "../ui";
import { tidy } from "../lib/storefront";
import { PICKUP_ADDRESS_API, type PickupAddress } from "../lib/orderPlaces";
import { refusalOf } from "../lib/trust";
import { RefusalBox } from "./StorefrontTrust";
import {
  ACTION_LIMITS,
  FORM_INFO,
  actionForm,
  actionProblem,
  actionRequest,
  formURL,
  paidOnline,
  paymentChoices,
  setupLine,
  setupRequest,
  type ActionForm,
  type FormKind,
  type StorefrontAction,
} from "../lib/orders";
import {
  ConnectionPicker,
  pickable,
  type ConnectionName,
} from "../forms/ConnectionPicker";
import {
  TRANSFER_ONLY_LINE,
  ZONE_LIMITS,
  feeKobo,
  formRails,
  paystackLine,
} from "../lib/orders";
import type { ConnectorInfo } from "../api";
import { ActionEmbedCode } from "./SellForm";

/** The storefront's forms (order, question, call-back, booking): each needs
 * a workflow in prod before it can be switched on; a booking also needs the
 * services table (under Bookings). */
export function StorefrontForms({
  previewURL,
  published,
}: {
  previewURL: string;
  published: boolean;
}) {
  const actions = useLoad(
    () => get<{ actions: StorefrontAction[] }>("/v1/storefront/actions"),
    [],
  );
  return (
    <section className="card sf-links" aria-labelledby="sf-forms">
      <h2 id="sf-forms">Forms</h2>
      <p className="hint">
        Buttons on your page for customers to order, book, ask a question or ask
        for a call back. Each form runs a workflow, which asks you to accept in
        WhatsApp or Telegram. See what comes in under{" "}
        <Link to="/storefront/orders">Orders</Link>; set your services and
        booking hours under <Link to="/storefront/bookings">Bookings</Link>.
      </p>
      <ErrorBox error={actions.error} />
      {!actions.data && !actions.error && (
        <Skeleton rows={3} label="Loading your forms…" />
      )}
      <div className="sf-forms">
        {actions.data?.actions.map((a) => (
          <FormCard
            key={`${a.id ?? a.kind}/${a.workflow_id ?? ""}`}
            action={a}
            previewURL={previewURL}
            published={published}
            onReload={actions.reload}
          />
        ))}
      </div>
    </section>
  );
}

export function FormCard({
  action,
  previewURL,
  published,
  onReload,
}: {
  action: StorefrontAction;
  previewURL: string;
  published: boolean;
  onReload: () => void;
}) {
  const { can } = useAuth();
  const kind = action.kind;
  // A copy made for a workflow (fronts F2) is addressed by its slug and
  // saved by its id; the built-in four by their kind.
  const copy = action.builtin === false && !!action.id;
  const ref = copy ? (action.slug ?? kind) : kind;
  const info = copy
    ? {
        ...FORM_INFO[kind],
        title: `${FORM_INFO[kind].title} (another form)`,
      }
    : FORM_INFO[kind];
  const [saved, setSaved] = useState(action);
  const [form, setForm] = useState<ActionForm>(() => actionForm(action));
  const [notice, setNotice] = useState("");
  // A 409 on saving: no workflow is deployed in prod after all.
  const [noWorkflow, setNoWorkflow] = useState(false);
  const act = useAction();
  const setup = useAction();
  const changed =
    JSON.stringify(actionRequest(kind, form)) !==
    JSON.stringify(actionRequest(kind, actionForm(saved)));
  // Pickup needs somewhere to collect from: asked for here, saved with it.
  const asksWhere = kind === "order" && form.pickup;
  const [where, setWhere] = useState<PickupAddress>();
  const [collect, setCollect] = useState("");
  useEffect(() => {
    if (!asksWhere || where) return;
    let live = true;
    get<PickupAddress>(PICKUP_ADDRESS_API).then(
      (r) => {
        if (!live) return;
        setWhere(r);
        setCollect((a) => a || r.address);
      },
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [asksWhere, where]);
  const oneplace = asksWhere && (where?.places ?? 1) < 2;
  const moved = oneplace && collect.trim() !== (where?.address ?? "");
  const dirty = changed || (moved && !!collect.trim());
  const problem =
    actionProblem(kind, form) ??
    (oneplace && where && !collect.trim() && form.enabled && (where.address || !(saved.enabled && saved.options.pickup))
      ? "Add the address customers collect from."
      : null);
  const id = `sf-form-${ref}`;
  // Opened from a link to this form (the Deliveries page's "Open your order
  // form"): brought into view once it is drawn.
  useEffect(() => {
    if (window.location.hash === `#${id}`) document.getElementById(id)?.closest("article")?.scrollIntoView({ block: "start" });
  }, [id]);
  const canSetup = can("workflow.edit") && can("workflow.publish");
  const set = (patch: Partial<ActionForm>) => {
    setNotice("");
    setForm((f) => ({ ...f, ...patch }));
  };

  const save = () =>
    act.run(async () => {
      setNotice("");
      try {
        const out = await tidy(
          put<StorefrontAction>(
            `/v1/storefront/actions/${copy ? action.id : kind}`,
            { ...actionRequest(kind, form), ...(moved && collect.trim() ? { pickup_address: collect.trim() } : {}) },
          ),
        );
        setSaved(out);
        if (moved) setWhere((w) => ({ from_shop_page: false, waiting: 0, places: w?.places ?? 1, address: collect.trim() }));
        setForm(actionForm(out));
        setNoWorkflow(false);
        const saved = published ? "Saved; your page is updated." : "Saved. It shows on your page once you publish it.";
        // Paid online with no way to take the money yet: said with it.
        setNotice(out.warning ? `${saved} ${out.warning}` : saved);
      } catch (e) {
        // A 409 is no workflow in prod, unless it says verification is needed
        // (payment when ordering) or the page is suspended.
        if (e instanceof ApiError && e.status === 409 && !refusalOf(e))
          setNoWorkflow(true);
        throw e;
      }
    }, false);

  const setUp = () =>
    setup.run(async () => {
      setNotice("");
      // A built-in form's workflow from its template; any other action's
      // from its kind's, its trigger naming the action (fronts F3).
      let wfID: string;
      let version = 1;
      if (copy) {
        const made = await tidy(
          post<{ workflow_id: string; version?: number }>(
            `/v1/storefront/actions/${action.id ?? ""}/setup`,
          ),
        );
        wfID = made.workflow_id;
        version = made.version ?? 1; // one stopped before is put back
      } else {
        const req = setupRequest(kind);
        wfID = (await tidy(post<{ id: string }>(req.path, req.body))).id;
      }
      const p = await tidy(
        post<{ state: string }>(`/v1/workflows/${wfID}/versions/${version}/publish`),
      );
      if (p.state !== "published") {
        setNotice(
          "The workflow waits for a second person to publish it under Approvals. Switch the form on once it is published.",
        );
        return;
      }
      onReload();
    }, false);

  const showSetup = !saved.workflow_id || noWorkflow;
  return (
    <article className="sf-form" aria-labelledby={id}>
      <div className="toolbar" style={{ marginBottom: 6 }}>
        <h3 id={id} className="grow" style={{ margin: 0 }}>
          {info.title}
        </h3>
        <span className={`badge ${saved.enabled ? "ok" : "muted"}`}>
          {saved.enabled ? "On" : "Off"}
        </span>
      </div>
      <p className="hint" style={{ marginTop: 0 }}>
        {info.help} Button: “{saved.label}”.{" "}
        {saved.workflow_id ? (
          <>
            <Link to={`/workflows/${saved.workflow_id}`}>
              Open its workflow
              <span className="sr-only"> for {info.title.toLowerCase()}</span>
            </Link>
            .
          </>
        ) : (
          "No workflow set up yet."
        )}
        {published && saved.enabled && previewURL && (
          <>
            {" "}
            <a
              href={formURL(previewURL, ref)}
              target="_blank"
              rel="noreferrer"
            >
              Open the form
              <span className="sr-only"> for {info.title.toLowerCase()}</span>
            </a>
          </>
        )}
      </p>
      {notice && (
        <div className="notice" role="status">
          {notice}
        </div>
      )}
      {published && saved.enabled && action.id && (
        <div className="sell-embed-row">
          <ActionEmbedCode actionId={action.id} label={info.title.toLowerCase()} />
        </div>
      )}
      {kind === "order" && action.id && (
        // Forms left half-filled (forms that sell §6.6): its follow-ups and who left it.
        <p className="hint">
          <Link to={`/storefront/left/${action.id}`}>Left without ordering</Link>: follow up people who type their phone and leave.
        </p>
      )}
      {showSetup && (
        <div className="sf-setup">
          <p style={{ margin: "0 0 8px" }}>
            {setupLine(kind)}
          </p>
          <ErrorBox error={setup.error} />
          {canSetup ? (
            <button
              className="primary"
              disabled={setup.busy}
              onClick={() => void setUp()}
            >
              {setup.busy ? "Setting up…" : "Set up"}
              <span className="sr-only"> {info.title.toLowerCase()}</span>
            </button>
          ) : (
            <p className="hint">
              Setting up a form needs someone who can edit and publish
              workflows.
            </p>
          )}
        </div>
      )}
      {saved.workflow_id && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void save();
          }}
        >
          <label className="sf-toggle">
            <input
              type="checkbox"
              role="switch"
              checked={form.enabled}
              onChange={(e) => set({ enabled: e.target.checked })}
            />
            Show this form on your page
          </label>
          <Field
            label="Button label"
            hint={
              <span
                className={
                  form.label.length > ACTION_LIMITS.label
                    ? "error-text"
                    : undefined
                }
              >{`${form.label.length}/${ACTION_LIMITS.label}`}</span>
            }
          >
            <input
              value={form.label}
              onChange={(e) => set({ label: e.target.value })}
              aria-invalid={form.label.length > ACTION_LIMITS.label}
            />
          </Field>
          {(kind === "order" || kind === "booking") && (
            <PaymentOptions kind={kind} form={form} set={set} />
          )}
          {/* Always paid online: only where the money goes is chosen. */}
          {paidOnline(kind) && (
            <PaymentsConnection value={form.connection} onChange={(connection) => set({ connection })} />
          )}
          {kind === "order" && (
            <OrderOptions
              form={form}
              set={set}
              collect={asksWhere && where ? { places: where.places, address: collect, set: (a) => (setNotice(""), setCollect(a)) } : undefined}
            />
          )}
          {kind === "hire" && <OrderOptions form={form} set={set} hire />}
          {kind === "booking" && (
            <p className="hint sf-links">
              Bookings need your services table and booking hours, set under{" "}
              <Link to="/storefront/bookings">Bookings</Link>.
            </p>
          )}
          {problem && <p className="error-text">{problem}</p>}
          <RefusalBox error={act.error} />
          <div className="toolbar" style={{ marginBottom: 0 }}>
            <button
              type="submit"
              className="primary"
              disabled={act.busy || !dirty || !!problem}
            >
              Save<span className="sr-only"> {info.title.toLowerCase()}</span>
            </button>
          </div>
        </form>
      )}
    </article>
  );
}

/** How the customer pays: for an order or a booking, with the Paystack connection, and a booking's deposit. */
function PaymentOptions({
  kind,
  form,
  set,
}: {
  kind: FormKind;
  form: ActionForm;
  set: (p: Partial<ActionForm>) => void;
}) {
  const depositBad =
    (kind === "booking" || kind === "order") &&
    form.deposit.trim() !== "" &&
    !/^(100|[1-9][0-9]?)$/.test(form.deposit.trim());
  return (
    <>
      <fieldset className="sf-choices">
        <legend>Payment</legend>
        {paymentChoices(kind).map((c) => (
          <label key={c.value} className="sf-radio">
            <input
              type="radio"
              name={`sf-payment-${kind}`}
              value={c.value}
              checked={form.payment === c.value}
              onChange={() => set({ payment: c.value })}
            />
            <span>
              {c.label}
              <span className="hint"> {c.help}</span>
            </span>
          </label>
        ))}
      </fieldset>
      {form.payment === "at_order" && (
        <p className="hint">
          Taking payment {kind === "booking" ? "when booking" : "when ordering"}{" "}
          needs a business verified by Taskiem (see Trust above) and a plan that
          includes it.
        </p>
      )}
      {form.payment !== "none" && (
        <PaymentsConnection
          value={form.connection}
          onChange={(connection) => set({ connection })}
        />
      )}
      {(kind === "booking" || kind === "order") && form.payment !== "none" && (
        <Field
          label="Deposit (per cent)"
          hint={
            <span className={depositBad ? "error-text" : undefined}>
              {kind === "order"
                ? form.payment === "after_accept"
                  ? "Paid online once you accept; the rest when the order is ready or delivered. Leave it empty, or 100, for the full price. A deposit under ₦1 is not asked for."
                  : "Paid online when ordering; the rest when the order is ready or delivered. Leave it empty, or 100, for the full price. A deposit under ₦1 is not asked for."
                : form.payment === "after_accept"
                  ? "Paid online once you accept; the rest at the appointment. Leave it empty for the full price."
                  : "Paid online when booking; the rest at the appointment. Leave it empty for the full price."}
            </span>
          }
        >
          <input
            type="number"
            min={1}
            max={100}
            step={1}
            inputMode="numeric"
            value={form.deposit}
            placeholder="100"
            onChange={(e) => set({ deposit: e.target.value })}
            aria-invalid={depositBad}
          />
        </Field>
      )}
      {kind === "booking" && form.payment !== "none" && (
        <label className="sf-radio">
          <input
            type="checkbox"
            checked={form.keepDeposit}
            onChange={(e) => set({ keepDeposit: e.target.checked })}
          />
          Keep the deposit when a customer cancels a paid booking (otherwise
          they are refunded in full)
        </label>
      )}
    </>
  );
}

function OrderOptions({
  form,
  set,
  hire = false,
  collect,
}: {
  form: ActionForm;
  set: (p: Partial<ActionForm>) => void;
  /** A hire's: how the items get to the customer, with no paying at the
   * door and no line above the button. */
  hire?: boolean;
  /** Where a pickup is collected, once Pickup is ticked. */
  collect?: { places: number; address: string; set: (a: string) => void };
}) {
  return (
    <>
      <fieldset className="sf-choices">
        <legend>{hire ? "How customers get what they hire" : "How customers get their order"}</legend>
        <label className="sf-radio">
          <input
            type="checkbox"
            checked={form.pickup}
            onChange={(e) => set({ pickup: e.target.checked })}
          />
          Pickup
        </label>
        <label className="sf-radio">
          <input
            type="checkbox"
            checked={form.delivery}
            onChange={(e) => set({ delivery: e.target.checked })}
          />
          Delivery
        </label>
      </fieldset>
      {collect &&
        (collect.places > 1 ? (
          <p className="hint">
            Customers choose one of your {collect.places} places. <Link to="/orders/settings">See your places</Link>
          </p>
        ) : (
          <Field
            label="Where do they collect?"
            hint={
              <>
                Customers see this before they order. <Link to="/orders/settings">More than one place?</Link>
              </>
            }
          >
            <input value={collect.address} maxLength={300} autoComplete="street-address" onChange={(e) => collect.set(e.target.value)} data-testid="sf-pickup-address" />
          </Field>
        ))}
      {form.delivery && (
        <Field
          label="Delivery note"
          hint={
            <span
              className={
                form.deliveryNote.length > ACTION_LIMITS.delivery_note
                  ? "error-text"
                  : undefined
              }
            >
              Where you deliver and what it costs, such as Yaba and Surulere
              only.{" "}
              {`${form.deliveryNote.length}/${ACTION_LIMITS.delivery_note}`}
            </span>
          }
        >
          <input
            value={form.deliveryNote}
            onChange={(e) => set({ deliveryNote: e.target.value })}
            aria-invalid={
              form.deliveryNote.length > ACTION_LIMITS.delivery_note
            }
          />
        </Field>
      )}
      {form.delivery && <DeliveryAreas form={form} set={set} />}
      {form.delivery && !hire && form.payment === "none" && (
        <p className="hint">
          With no online payment, customers pay you when their order comes.
        </p>
      )}
      {form.delivery && !hire && form.payment !== "none" && (
        <label className="sf-radio">
          <input
            type="checkbox"
            checked={form.payOnDelivery}
            onChange={(e) => set({ payOnDelivery: e.target.checked })}
          />
          Customers may pay at the door: by bank transfer to an account
          number the rider gets for the order, or in cash
        </label>
      )}
      {!hire && (
      <Field
        label="Line above the button"
        hint={`A warning customers read before they order, such as “Do not order if you are not ready to receive it in 2 to 4 days.” A form selling one product shows “Please order only when you are ready to receive it.” until you write your own; type - for none. ${form.notice.length}/160`}
      >
        <input value={form.notice} maxLength={160} onChange={(e) => set({ notice: e.target.value })} />
      </Field>
      )}
    </>
  );
}

/** The areas an order is delivered to, each with its fee: the order form
 * asks for one and adds the fee to the total (dispatch D1). */
function DeliveryAreas({
  form,
  set,
}: {
  form: ActionForm;
  set: (p: Partial<ActionForm>) => void;
}) {
  const rows = form.zones;
  const change = (i: number, patch: Partial<{ name: string; fee: string }>) =>
    set({ zones: rows.map((r, j) => (j === i ? { ...r, ...patch } : r)) });
  return (
    <fieldset className="sf-choices">
      <legend>Areas you deliver to</legend>
      <p className="hint" style={{ marginTop: 0 }}>
        Customers choose their area and see its delivery fee before they
        order; the fee is added to the total. Leave the fee empty for free
        delivery. Your riders cover these areas.
      </p>
      {rows.map((r, i) => (
        <div key={i} className="toolbar" style={{ alignItems: "flex-end" }}>
          <Field label={`Area ${i + 1}`}>
            <input
              value={r.name}
              placeholder="Lekki Phase 1"
              maxLength={ZONE_LIMITS.name}
              onChange={(e) => change(i, { name: e.target.value })}
            />
          </Field>
          <Field label={`Fee for area ${i + 1} (₦)`}>
            <input
              value={r.fee}
              inputMode="decimal"
              placeholder="1500"
              onChange={(e) => change(i, { fee: e.target.value })}
              aria-invalid={Number.isNaN(feeKobo(r.fee))}
            />
          </Field>
          <button
            type="button"
            onClick={() => set({ zones: rows.filter((_, j) => j !== i) })}
          >
            Remove<span className="sr-only"> area {i + 1}</span>
          </button>
        </div>
      ))}
      {rows.length < ZONE_LIMITS.zones && (
        <button
          type="button"
          onClick={() => set({ zones: [...rows, { name: "", fee: "" }] })}
        >
          Add an area
        </button>
      )}
    </fieldset>
  );
}

/** Where a form's payments go: a Paystack connection (card or bank
 * transfer), or another rail that opens account numbers (bank transfer
 * only, N3). With no other rail, the Paystack picker as before. */
function PaymentsConnection({
  value: chosen,
  onChange,
}: {
  value: string;
  onChange: (connection: string) => void;
}) {
  const names = useLoad(
    () => get<{ connections: ConnectionName[] }>("/v1/connection-names"),
    [],
  );
  const connectors = useLoad(
    () => get<{ connectors: ConnectorInfo[] }>("/v1/connectors"),
    [],
  );
  const rails = formRails(
    names.data?.connections ?? [],
    connectors.data?.connectors ?? [],
  );
  const other = rails.some((r) => !r.card);
  // None chosen yet: the wallet where there is no Paystack, as saving does.
  const value = chosen || (rails.some((r) => r.card) ? "main" : (rails[0]?.value ?? "main"));
  const card = !value.includes("/") || value.startsWith("paystack/");
  if (!other && card) {
    return (
      <Field label="Paystack" hint={<PaystackState name={value} />}>
        <ConnectionPicker
          label="Paystack"
          connector="paystack"
          value={value}
          onChange={onChange}
        />
      </Field>
    );
  }
  return (
    <Field
      label="Payments connection"
      hint={
        card ? (
          <PaystackState name={value.replace(/^paystack\//, "")} />
        ) : (
          TRANSFER_ONLY_LINE
        )
      }
    >
      <select
        aria-label="Payments connection"
        value={value}
        onChange={(e) => onChange(e.target.value)}
      >
        {!rails.some((r) => r.value === value) && (
          <option value={value}>{value} (not connected)</option>
        )}
        {rails.map((r) => (
          <option key={r.value} value={r.value}>
            {r.label}
          </option>
        ))}
      </select>
    </Field>
  );
}

/** Whether customers' payments are real: the chosen Paystack connection's state (N7). */
function PaystackState({ name }: { name: string }) {
  const names = useLoad(
    () =>
      get<{ connections: ConnectionName[] }>(
        "/v1/connection-names?connector=paystack",
      ),
    [name],
  );
  const c = pickable(names.data?.connections ?? [], "paystack").find(
    (x) => x.name === name,
  );
  if (!names.data) return null;
  return (
    <span className={c && c.status === "active" ? undefined : "error-text"}>
      {paystackLine(c)}
    </span>
  );
}
