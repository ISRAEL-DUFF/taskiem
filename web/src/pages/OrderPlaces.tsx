// Places (docs/spec/busy-day.md, phase 7; the drawing "Places"): the
// business's branches and pickup points. Settings › Places lists them on
// the Orders settings page (PlacesSection); a place's page names it, says
// whether customers collect there, the delivery areas it serves, its hours,
// whether it accepts by itself and shows the usual wait, and closes it;
// Staff by place chooses the places each member works. The words and what
// is sent are in lib/orderPlaces.ts.
import { useEffect, useId, useRef, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { del, get, post, put } from "../api";
import { useAuth } from "../auth";
import {
  NEW_PLACE,
  PLACES_PATH,
  STAFF_PAGE,
  STAFF_PATH,
  areasLine,
  canMovePlace,
  closeLine,
  hoursShort,
  movePlaceInOrder,
  orderedLine,
  placeBody,
  placeForm,
  placeLine,
  placeName,
  placePage,
  placeProblem,
  placesInOrder,
  routeLine,
  staffAt,
  staffBody,
  staffLine,
  staffPath,
  staffPlacesWords,
  toggleZone,
  type OrderStaff,
  type PlaceForm,
} from "../lib/orderPlaces";
import { AUTO_ACCEPT_ASK, SETTINGS_PATH, autoAcceptLine, placePath, showWaitLine, type OrderPlace, type OrderSettingsView } from "../lib/orderSettings";
import { hoursErrors, hoursFromForm, hoursToForm, type HoursForm } from "../lib/storefront";
import { ErrorBox, Field, Item, Items, Modal, PageHeader, Row, Skeleton, useLoad } from "../ui";
import { HoursEditor } from "./Storefront";

type PlacesAnswer = { places: OrderPlace[] };

const loadStaff = () => get<{ staff: OrderStaff[] }>(STAFF_PATH).then((r) => r.staff ?? []);

/** Settings › Places, on the Orders settings page: each place with its
 * address, whether customers collect there, its areas and staff. With two
 * or more, Put in order turns the list into rows with Up and Down (an
 * area two places serve goes to the first): each move is saved at once
 * (PUT /v1/order-places {order}). */
export function PlacesSection({
  places,
  setPlaces,
  onNotice,
}: {
  places: OrderPlace[];
  setPlaces?: (f: (cur: OrderPlace[]) => OrderPlace[]) => void;
  onNotice?: (line: string) => void;
}) {
  const staff = useLoad(() => loadStaff().catch(() => null), []);
  const base = useId();
  const [ordering, setOrdering] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const canOrder = !!setPlaces && places.length > 1;
  // The place just moved keeps the focus: its same button, else (now at
  // an end) its other one.
  const refocus = useRef<{ id: string; by: -1 | 1 } | null>(null);
  useEffect(() => {
    const f = refocus.current;
    if (busy || !f) return;
    refocus.current = null;
    const mine = [...document.querySelectorAll<HTMLButtonElement>("[data-move]")].filter((b) => b.dataset.move === f.id && !b.disabled);
    (mine.find((b) => b.dataset.by === String(f.by)) ?? mine[0])?.focus();
  }, [busy, places]);
  const move = async (p: OrderPlace, by: -1 | 1) => {
    if (!setPlaces || busy) return;
    const was = places.map((x) => x.id);
    const order = movePlaceInOrder(was, p.id, by);
    if (order === was) return;
    setBusy(true);
    setError(undefined);
    setPlaces((cur) => placesInOrder(cur, order));
    try {
      const got = await put<PlacesAnswer>(PLACES_PATH, { order });
      if (got?.places) setPlaces(() => got.places);
      onNotice?.(orderedLine(p, by));
      refocus.current = { id: p.id, by };
    } catch (e) {
      setPlaces((cur) => placesInOrder(cur, was));
      setError(e);
    } finally {
      setBusy(false);
    }
  };
  return (
    <section className="card" aria-labelledby={`${base}-h`} data-testid="os-places">
      <h2 id={`${base}-h`}>Places</h2>
      <p className="hint">Where you make and hand over orders</p>
      {places.length > 0 && !ordering && (
        <Items label="Places">
          {places.map((p) => (
            <Item
              key={p.id}
              to={placePage(p.id)}
              icon="store"
              title={
                <>
                  {placeName(p)}
                  {p.main && <span className="badge ok op-main">Main</span>}
                </>
              }
              sub={placeLine(p)}
              extra={<span className="sub">{areasLine(p, staff.data ? staffAt(staff.data, p.id).length : undefined)}</span>}
              testid="os-place"
            />
          ))}
        </Items>
      )}
      {ordering && (
        <Items label="Places in order">
          {places.map((p, i) => (
            <Row
              key={p.id}
              icon="store"
              title={
                <>
                  {i + 1}. {placeName(p)}
                  {p.main && <span className="badge ok op-main">Main</span>}
                </>
              }
              sub={<span className="sub">{areasLine(p)}</span>}
              testid="os-place-order"
            >
              <button type="button" className="small" data-move={p.id} data-by={-1} disabled={busy || !canMovePlace(places, i, -1)} onClick={() => void move(p, -1)}>
                Up<span className="sr-only"> {placeName(p)}</span>
              </button>
              <button type="button" className="small" data-move={p.id} data-by={1} disabled={busy || !canMovePlace(places, i, 1)} onClick={() => void move(p, 1)}>
                Down<span className="sr-only"> {placeName(p)}</span>
              </button>
            </Row>
          ))}
        </Items>
      )}
      <ErrorBox error={error} />
      {places.length > 1 && <p className="hint op-route">{ordering ? "An area two places serve goes to the first of them. Your main place is always first." : routeLine(places)}</p>}
      {!ordering && (
        <Items label="More about places">
          <Item to={STAFF_PAGE} icon="members" title="Staff by place" sub="Who sees which place's orders" testid="os-staff-link" />
        </Items>
      )}
      <div className="row-actions">
        {!ordering && (
          <Link className="button" to={NEW_PLACE} data-testid="os-add-place">
            Add a place
          </Link>
        )}
        {canOrder && (
          <button type="button" disabled={busy} onClick={() => setOrdering((o) => !o)} data-testid="os-order-places">
            {ordering ? "Done" : "Put in order"}
          </button>
        )}
      </div>
    </section>
  );
}

function Back() {
  return (
    <p className="crumbs">
      <Link to="/orders/settings" aria-label="Back to Orders settings">
        Orders settings
      </Link>
    </p>
  );
}

function OnlyManagers({ title }: { title: string }) {
  return (
    <>
      <Back />
      <PageHeader title={title} />
      <p className="hint">Only an owner or a manager can change your places.</p>
    </>
  );
}

// ---------------------------------------------------------- a place's page

export function OrderPlacePage() {
  const { can } = useAuth();
  const { id = "" } = useParams();
  if (!can("storefront.manage")) return <OnlyManagers title={id === "new" ? "Add a place" : "A place"} />;
  return <PlaceLoader key={id} id={id} />;
}

function PlaceLoader({ id }: { id: string }) {
  const view = useLoad(() => get<OrderSettingsView>(SETTINGS_PATH), []);
  const staff = useLoad(() => (id === "new" ? Promise.resolve([]) : loadStaff().catch(() => [])), [id]);
  if (view.error)
    return (
      <>
        <Back />
        <ErrorBox error={view.error} />
      </>
    );
  if (!view.data)
    return (
      <>
        <Back />
        <Skeleton rows={6} label="Loading the place…" />
      </>
    );
  const places = view.data.places ?? [];
  const place = id === "new" ? undefined : places.find((p) => p.id === id);
  if (id !== "new" && !place)
    return (
      <>
        <Back />
        <PageHeader title="Place not found" />
        <p className="hint">It may have been closed. Your places are on Orders settings.</p>
      </>
    );
  return <PlaceEditor place={place} places={places} zones={view.data.zones ?? []} staff={staff.data ?? []} />;
}

function PlaceEditor({ place, places: start, zones, staff }: { place?: OrderPlace; places: OrderPlace[]; zones: string[]; staff: OrderStaff[] }) {
  const navigate = useNavigate();
  const base = useId();
  const [places, setPlaces] = useState(start);
  const now = place ? (places.find((p) => p.id === place.id) ?? place) : undefined;
  const [form, setForm] = useState<PlaceForm>(() => placeForm(place));
  // Its own hours, being changed; the shop's while none.
  const [hours, setHours] = useState<HoursForm | null>(() => (place?.hours ? hoursToForm(place.hours) : null));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [notice, setNotice] = useState("");
  const [closing, setClosing] = useState(false);
  // The shop's areas, and any the place still has that the shop no longer lists.
  const areas = [...zones, ...form.zones.filter((z) => !zones.includes(z))];
  const problem = placeProblem(form);
  const hourProblems = hours ? hoursErrors(hours) : [];
  const set = (patch: Partial<PlaceForm>) => setForm((f) => ({ ...f, ...patch }));
  const title = place ? placeName(now) : "Add a place";

  const save = async () => {
    if (problem || hourProblems.length > 0 || busy) return;
    setBusy(true);
    setError(undefined);
    setNotice("");
    try {
      const body = placeBody({ ...form, hours: hours ? hoursFromForm(hours) : null });
      if (!place) {
        await post<PlacesAnswer>(PLACES_PATH, body);
        navigate("/orders/settings");
        return;
      }
      const got = await put<PlacesAnswer>(placePath(place.id), body);
      if (got?.places) setPlaces(got.places);
      setNotice("Saved");
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
    }
  };

  const flip = async (field: "auto_accept" | "show_wait", on: boolean) => {
    if (!place) return;
    if (field === "auto_accept" && on && !confirm(AUTO_ACCEPT_ASK)) return;
    setBusy(true);
    setError(undefined);
    setNotice("");
    setPlaces((list) => list.map((x) => (x.id === place.id ? { ...x, [field]: on } : x)));
    try {
      const got = await put<PlacesAnswer>(placePath(place.id), { [field]: on });
      if (got?.places) setPlaces(got.places);
      setNotice(field === "auto_accept" ? (on ? "Auto-accept on" : "Auto-accept off") : on ? "Customers now see the usual wait" : "Customers now see the stage only");
    } catch (e) {
      setPlaces((list) => list.map((x) => (x.id === place.id ? { ...x, [field]: !on } : x)));
      setError(e);
    } finally {
      setBusy(false);
    }
  };

  const close = async () => {
    if (!place) return;
    setBusy(true);
    setError(undefined);
    try {
      await del<PlacesAnswer>(placePath(place.id));
      navigate("/orders/settings");
    } catch (e) {
      setClosing(false);
      setError(e);
      setBusy(false);
    }
  };

  const here = place ? staffAt(staff, place.id) : [];
  const autoOn = now?.auto_accept === true;
  const waitOn = now?.show_wait === true;

  return (
    <>
      <Back />
      <PageHeader title={title} />
      <div className="os" data-testid="place-editor">
        <div role="status" aria-live="polite">
          {notice && (
            <div className="notice" data-testid="place-notice">
              {notice}
            </div>
          )}
        </div>
        <form
          className="os"
          onSubmit={(e) => {
            e.preventDefault();
            void save();
          }}
        >
          <section className="card" aria-labelledby={`${base}-n`}>
            <h2 id={`${base}-n`} className="sr-only">
              Name and address
            </h2>
            <Field label="Name">
              <input value={form.name} maxLength={60} onChange={(e) => set({ name: e.target.value })} required data-testid="place-name" />
            </Field>
            <Field label="Address" hint="Shown to customers who pick up here.">
              <input value={form.address} maxLength={200} onChange={(e) => set({ address: e.target.value })} data-testid="place-address" />
            </Field>
          </section>

          <section className="card" aria-labelledby={`${base}-o`}>
            <h2 id={`${base}-o`}>Orders it takes</h2>
            <Items label="Orders it takes">
              <Row
                icon="bag"
                tone={form.pickup ? "ok" : undefined}
                title={<span id={`${base}-pt`}>Customers can pick up here</span>}
                side={
                  <input
                    type="checkbox"
                    role="switch"
                    className="tk-switch"
                    aria-labelledby={`${base}-pt`}
                    aria-describedby={`${base}-ps`}
                    checked={form.pickup}
                    onChange={(e) => set({ pickup: e.target.checked })}
                    data-testid="place-pickup"
                  />
                }
                sub={
                  <span className="sub" id={`${base}-ps`}>
                    {form.pickup ? "Shown as a pickup point at checkout" : "Delivery only"}
                  </span>
                }
              />
            </Items>
            <h3 id={`${base}-z`} className="op-sub">
              Delivery areas it serves
            </h3>
            {areas.length === 0 ? (
              <p className="hint">
                Your shop has no delivery areas yet. Add them to your order form, on your <Link to="/storefront">Storefront</Link> page.
              </p>
            ) : (
              <>
                <p className="hint">From your delivery areas</p>
                <div className="oq-chips" role="group" aria-labelledby={`${base}-z`} data-testid="place-zones">
                  {areas.map((z) => (
                    <button key={z} type="button" aria-pressed={form.zones.includes(z)} onClick={() => set({ zones: toggleZone(form.zones, z, areas) })}>
                      {z}
                    </button>
                  ))}
                </div>
              </>
            )}
          </section>

          <section className="card" aria-labelledby={`${base}-h`}>
            <h2 id={`${base}-h`}>Opening hours</h2>
            {hours ? (
              <>
                <HoursEditor value={hours} onChange={setHours} />
                {hourProblems.map((p) => (
                  <p key={`${p.day}-${p.message}`} className="error" role="alert">
                    {p.message}
                  </p>
                ))}
                <div className="row-actions">
                  <button type="button" onClick={() => setHours(null)} data-testid="place-shop-hours">
                    Use the shop's hours
                  </button>
                </div>
              </>
            ) : (
              <>
                <p className="hint">{now?.hours ? hoursShort(now.hours) : "The same as your shop's."}</p>
                <div className="row-actions">
                  <button type="button" onClick={() => setHours(hoursToForm(now?.hours))} data-testid="place-own-hours">
                    Set its own hours
                  </button>
                </div>
              </>
            )}
          </section>

          <ErrorBox error={error} />
          <div className="row-actions">
            <button type="submit" className="primary" disabled={busy || !!problem || hourProblems.length > 0} data-testid="place-save">
              {place ? "Save" : "Add the place"}
            </button>
            {problem && form.name.trim() === "" && <span className="hint">{problem}</span>}
          </div>
        </form>

        {place && (
          <section className="card" aria-labelledby={`${base}-r`} data-testid="place-runs">
            <h2 id={`${base}-r`}>How it runs</h2>
            <Items label="How it runs">
              <Row
                icon="bolt"
                tone={autoOn ? "ok" : undefined}
                title={<span id={`${base}-at`}>Accept orders by itself</span>}
                side={
                  <input
                    type="checkbox"
                    role="switch"
                    className="tk-switch"
                    aria-labelledby={`${base}-at`}
                    aria-describedby={`${base}-as`}
                    checked={autoOn}
                    disabled={busy}
                    onChange={(e) => void flip("auto_accept", e.target.checked)}
                    data-testid="place-auto"
                  />
                }
                sub={
                  <span className="sub" id={`${base}-as`}>
                    {autoAcceptLine(autoOn)}
                  </span>
                }
              />
              <Row
                icon="clock"
                tone={waitOn ? "ok" : undefined}
                title={<span id={`${base}-wt`}>Show customers the usual wait</span>}
                side={
                  <input
                    type="checkbox"
                    role="switch"
                    className="tk-switch"
                    aria-labelledby={`${base}-wt`}
                    aria-describedby={`${base}-ws`}
                    checked={waitOn}
                    disabled={busy}
                    onChange={(e) => void flip("show_wait", e.target.checked)}
                    data-testid="place-wait"
                  />
                }
                sub={
                  <span className="sub" id={`${base}-ws`}>
                    {showWaitLine(waitOn)}
                  </span>
                }
              />
              <Item
                to={STAFF_PAGE}
                icon="members"
                title="Staff here"
                sub={here.length > 0 ? here.map((s) => s.name).join(", ") : "Only those who run the shop"}
                testid="place-staff"
              />
            </Items>
          </section>
        )}

        {place && !place.main && (
          <section className="card" aria-labelledby={`${base}-c`}>
            <h2 id={`${base}-c`}>Close this place</h2>
            <p className="hint">{closeLine(places)}</p>
            <div className="row-actions">
              <button type="button" className="danger" disabled={busy} onClick={() => setClosing(true)} data-testid="place-close">
                Close this place
              </button>
            </div>
          </section>
        )}
        {place?.main && <p className="hint">This is your main place: orders no other place takes come here. It can't be closed.</p>}
      </div>
      {closing && place && (
        <Modal title={`Close ${placeName(now)}?`} onClose={() => setClosing(false)} hold={busy}>
          <p>{closeLine(places)} Customers with an accepted order to collect here are sent your main place’s address.</p>
          <div className="row-actions">
            <button type="button" autoFocus disabled={busy} onClick={() => setClosing(false)}>
              Cancel
            </button>
            <button type="button" className="danger" disabled={busy} onClick={() => void close()} data-testid="place-close-yes">
              Close the place
            </button>
          </div>
        </Modal>
      )}
    </>
  );
}

// ---------------------------------------------------------- staff by place

export function OrderStaffPage() {
  const { can } = useAuth();
  if (!can("storefront.manage")) return <OnlyManagers title="Staff by place" />;
  return <StaffByPlace />;
}

function StaffByPlace() {
  const view = useLoad(() => get<OrderSettingsView>(SETTINGS_PATH), []);
  const staff = useLoad(loadStaff, []);
  const [rows, setRows] = useState<OrderStaff[] | null>(null);
  const [editing, setEditing] = useState<OrderStaff | null>(null);
  const [notice, setNotice] = useState("");
  const list = rows ?? staff.data;
  const places = view.data?.places ?? [];
  return (
    <>
      <Back />
      <PageHeader title="Staff by place" description="Staff see orders, counts and alerts for their places only." />
      <div role="status" aria-live="polite">
        {notice && (
          <div className="notice" data-testid="staff-notice">
            {notice}
          </div>
        )}
      </div>
      <ErrorBox error={view.error ?? staff.error} />
      {!list && !staff.error && <Skeleton rows={5} label="Loading your staff…" />}
      {list && list.length === 0 && <p className="hint">No one works the orders yet but those who run the shop.</p>}
      {list && list.length > 0 && (
        <Items label="Staff">
          {list.map((s) => (
            <Row key={s.user_id} letter={s.name} title={s.name} sub={<span className="sub">{staffLine(s, places)}</span>} testid="staff-row" attrs={{ "data-user": s.user_id }}>
              {!s.every_place && places.length > 1 && (
                <button type="button" onClick={() => setEditing(s)} data-testid="staff-change">
                  Change places<span className="sr-only"> for {s.name}</span>
                </button>
              )}
            </Row>
          ))}
        </Items>
      )}
      {places.length < 2 && list && list.length > 0 && <p className="hint">With one place everyone sees every order. Add a place on Orders settings to choose who works where.</p>}
      <p className="hint">Owners and managers always see every place.</p>
      {editing && (
        <StaffPlaces
          member={editing}
          places={places}
          onClose={() => setEditing(null)}
          onSaved={(row) => {
            setRows((cur) => (cur ?? staff.data ?? []).map((x) => (x.user_id === row.user_id ? row : x)));
            setNotice(`${row.name}: ${staffPlacesWords(row, places)}`);
            setEditing(null);
          }}
        />
      )}
    </>
  );
}

function StaffPlaces({ member, places, onClose, onSaved }: { member: OrderStaff; places: OrderPlace[]; onClose: () => void; onSaved: (row: OrderStaff) => void }) {
  const [ticked, setTicked] = useState<Set<string>>(() => new Set(member.places));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const all = ticked.size === 0;
  const tick = (id: string, on: boolean) =>
    setTicked((t) => {
      const n = new Set(t);
      if (on) n.add(id);
      else n.delete(id);
      return n;
    });
  const save = async () => {
    setBusy(true);
    setError(undefined);
    try {
      const body = staffBody(ticked, places);
      const row = await put<OrderStaff>(staffPath(member.user_id), body);
      onSaved(row ?? { ...member, places: body.place_ids });
    } catch (e) {
      setError(e);
      setBusy(false);
    }
  };
  const first = member.name.trim().split(/\s+/)[0] || member.name;
  return (
    <Modal title={`${first}'s places`} onClose={onClose} hold={busy}>
      <fieldset className="op-checks" data-testid="staff-places">
        <legend className="sr-only">Places {first} works</legend>
        <label className="switch-line">
          <input type="checkbox" checked={all} onChange={(e) => e.target.checked && setTicked(new Set())} /> <span>All places</span>
        </label>
        {places.map((p) => (
          <label key={p.id} className="switch-line">
            <input type="checkbox" checked={ticked.has(p.id)} onChange={(e) => tick(p.id, e.target.checked)} data-testid="staff-place" /> <span>{placeName(p)}</span>
          </label>
        ))}
      </fieldset>
      <ErrorBox error={error} />
      <div className="row-actions">
        <button type="button" disabled={busy} onClick={onClose}>
          Cancel
        </button>
        <button type="button" className="primary" disabled={busy} onClick={() => void save()} data-testid="staff-save">
          Save
        </button>
      </div>
    </Modal>
  );
}

