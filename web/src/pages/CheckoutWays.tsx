import type { ReactNode } from "react";
import { Icon } from "../icons";
import { KitField } from "../kit";
import {
  checkoutWays,
  deliveryWords,
  placeLine,
  zoneLabel,
  type CheckoutChoice,
  type SellerCheckout,
  type Way,
} from "../lib/sellercheckout";
import { onlyPickup } from "../lib/orderPlaces";
import { formatPrice } from "../lib/storefront";

// Pickup or delivery at a checkout, in the approved drawing (docs/spec/
// business-links.md, "Pickup or delivery"): a switch when both are
// offered, the pickup places as rows with their hours and a round tick,
// the address as a soft card with Change, the area with its fee, and the
// foot's Items / Delivery · area / Total. The parts are shared: a
// business's order to a linked supplier (CheckoutWays, below), a person's
// order from a shop (ShopSheet in PersonTools.tsx) and a basket people
// order together (Basket.tsx). Put them inside a `.tk-ways`.

export const WAY_WORDS: Record<Way, { label: string; icon: string }> = {
  pickup: { label: "Pickup", icon: "bag" },
  delivery: { label: "Delivery", icon: "bike" },
};

/** Pickup | Delivery: radios drawn as a segmented switch. */
export function WaySwitch({
  ways,
  way,
  onWay,
  name,
  disabled,
  testid,
}: {
  ways: Way[];
  way: Way | "" | undefined;
  onWay: (w: Way) => void;
  /** The radios' group name, unique on the page. */
  name: string;
  disabled?: boolean;
  testid?: string;
}) {
  return (
    <fieldset
      className={`tk-way-switch${ways.length === 1 ? " one" : ""}`}
      disabled={disabled}
      data-testid={testid}
    >
      <legend className="sr-only">How you get it</legend>
      {ways.map((w) => (
        <label key={w} className="tk-way-opt">
          <input
            type="radio"
            name={name}
            checked={way === w}
            onChange={() => onWay(w)}
          />
          <Icon name={WAY_WORDS[w].icon} />
          {WAY_WORDS[w].label}
        </label>
      ))}
    </fieldset>
  );
}

/** The one way offered, said: "You pick it up from Mama's Kitchen." */
export function OneWay({
  way,
  children,
  testid,
}: {
  way: Way;
  children: ReactNode;
  testid?: string;
}) {
  return (
    <p className="tk-form-now" data-testid={testid}>
      <Icon name={WAY_WORDS[way].icon} />
      {children}
    </p>
  );
}

/** A row to choose: a place, a saved address, another address. */
export interface WayRow {
  id: string;
  name: string;
  /** The line under its name: an address. */
  line?: string;
  /** Its hours now ("Open now, closes at 18:00"), green when open. */
  hours?: string;
  open?: boolean;
  icon?: string;
  /** The row's radio, for tests. */
  testid?: string;
}

/** A pickup place as a row, its hours from now. */
export function placeRow(
  p: { id: string; name: string } & Parameters<typeof placeLine>[0],
): WayRow {
  const l = placeLine(p);
  return {
    id: p.id,
    name: p.name,
    line: l.address,
    hours: l.hours,
    open: l.open,
  };
}

/** Rows with a round tick, one chosen. */
export function TickRows({
  legend,
  rows,
  chosen,
  onPick,
  name,
  disabled,
  testid,
  icon = "store",
}: {
  legend: string;
  rows: WayRow[];
  chosen: string | undefined;
  onPick: (id: string) => void;
  name: string;
  disabled?: boolean;
  testid?: string;
  icon?: string;
}) {
  return (
    <fieldset className="tk-way-group" disabled={disabled} data-testid={testid}>
      <legend className="tk-way-label">{legend}</legend>
      {rows.map((r) => (
        <label key={r.id} className="tk-way-row">
          <Icon name={r.icon ?? icon} />
          <span className="tk-way-words">
            <b>{r.name}</b>
            {(r.line || r.hours) && (
              <small>
                {r.line}
                {r.line && r.hours && " · "}
                {r.hours && (
                  <span className={r.open ? "tk-open" : "tk-shut"}>
                    {r.hours}
                  </span>
                )}
              </small>
            )}
          </span>
          <input
            type="radio"
            name={name}
            className="tk-dot"
            checked={chosen === r.id}
            onChange={() => onPick(r.id)}
            data-testid={r.testid}
          />
        </label>
      ))}
    </fieldset>
  );
}

/** "Pick up from" with one place: where it is, nothing to choose; with no
 * address, that the business says it in the chat. */
export function PickupAt({ place, business, testid }: { place: { id: string; name: string } & Parameters<typeof placeLine>[0]; business: string; testid?: string }) {
  const r = placeRow(place);
  return (
    <div className="tk-way-group" data-testid={testid}>
      <h3 className="tk-way-label">Pick up from</h3>
      {r.line ? (
        <div className="tk-way-row still">
          <Icon name="store" />
          <span className="tk-way-words">
            <b>{r.name}</b>
            <small>
              {r.line}
              {r.hours && (
                <>
                  {" · "}
                  <span className={r.open ? "tk-open" : "tk-shut"}>{r.hours}</span>
                </>
              )}
            </small>
          </span>
        </div>
      ) : (
        <p className="tk-pickup-tell">{business} will tell you here in the chat where to collect it.</p>
      )}
    </div>
  );
}

/** The address it goes to, as a soft card with Change. */
export function AddressCard({
  labelledBy,
  title,
  sub,
  onChange,
  testid,
}: {
  /** The id of the heading over it ("Deliver to"). */
  labelledBy: string;
  title: ReactNode;
  sub?: ReactNode;
  onChange?: () => void;
  testid?: string;
}) {
  return (
    <div
      className="tk-addr"
      aria-labelledby={labelledBy}
      role="group"
      data-testid={testid}
    >
      <Icon name="place" />
      <span className="tk-way-words">
        <b>{title}</b>
        {sub && <small>{sub}</small>}
      </span>
      {onChange && (
        <button type="button" className="tk-link" onClick={onChange}>
          Change<span className="sr-only"> where it is delivered</span>
        </button>
      )}
    </div>
  );
}

/** The foot's lines over the total: Items, then Delivery · area with its
 * fee; nothing without a fee. */
export function OrderSum({
  items,
  fee,
  zone,
  testid = "order-sum",
}: {
  items: number;
  fee: number;
  zone: string | null | undefined;
  testid?: string;
}) {
  if (fee <= 0) return null;
  return (
    <ul className="tk-review-sum" data-testid={testid}>
      <li>
        <span>Items</span>
        <span>{formatPrice(items)}</span>
      </li>
      <li>
        <span>{deliveryWords(zone)}</span>
        <span>{formatPrice(fee)}</span>
      </li>
    </ul>
  );
}

/** The foot's Total line. */
export function OrderTotal({
  total,
  label = "Total",
  testid,
}: {
  total: ReactNode;
  label?: string;
  testid?: string;
}) {
  return (
    <div className="tk-review-total" data-testid={testid}>
      <span>{label}</span>
      <b>{total}</b>
    </div>
  );
}

// A business's order to a linked supplier: what the seller offers, its
// pickup places, our delivery address and its areas. A seller offering
// neither: nothing (the caller shows none).
export function CheckoutWays({
  checkout: c,
  choice,
  onChange,
  seller,
}: {
  checkout: SellerCheckout;
  choice: CheckoutChoice;
  onChange: (next: CheckoutChoice) => void;
  seller: string;
}) {
  const ways = checkoutWays(c);
  const set = (part: Partial<CheckoutChoice>) =>
    onChange({ ...choice, ...part });
  const saved = c.deliver_to.address.trim() !== "";
  const first = ways[0];
  const only = onlyPickup(c.pickup_places);
  return (
    <div className="tk-ways" data-testid="checkout-ways">
      {ways.length > 1 ? (
        <WaySwitch
          ways={ways}
          way={choice.way}
          onWay={(w) => set({ way: w })}
          name="checkout-way"
        />
      ) : (
        first &&
        !(first === "pickup" && only) && (
          <OneWay way={first} testid="checkout-one-way">
            {first === "pickup"
              ? `You pick it up from ${seller}.`
              : `${seller} delivers it to you.`}
          </OneWay>
        )
      )}

      {choice.way === "pickup" && only && <PickupAt place={only} business={seller} testid="checkout-pickup-at" />}
      {choice.way === "pickup" && c.pickup_places.length > 1 && (
        <TickRows
          legend="Pick up from"
          rows={c.pickup_places.map(placeRow)}
          chosen={choice.placeId}
          onPick={(id) => set({ placeId: id })}
          name="checkout-place"
          testid="checkout-places"
        />
      )}

      {choice.way === "delivery" && (
        <div className="tk-way-group">
          <h3 className="tk-way-label" id="checkout-deliver-to">
            Deliver to
          </h3>
          {saved && !choice.typing ? (
            <AddressCard
              labelledBy="checkout-deliver-to"
              title={c.deliver_to.address}
              sub={c.deliver_to.phone}
              testid="checkout-address"
              onChange={() =>
                set({
                  typing: true,
                  address: c.deliver_to.address,
                  phone: c.deliver_to.phone,
                })
              }
            />
          ) : (
            <div className="tk-addr-form" data-testid="checkout-address-form">
              <KitField
                label="Address"
                hint="Street, area and a landmark a rider can find."
              >
                <input
                  type="text"
                  autoComplete="street-address"
                  maxLength={300}
                  value={choice.address}
                  onChange={(e) => set({ address: e.target.value })}
                />
              </KitField>
              <KitField
                label="Phone at the door"
                hint="The number the rider calls. A delivery needs one."
              >
                <input
                  type="tel"
                  autoComplete="tel"
                  maxLength={40}
                  value={choice.phone}
                  onChange={(e) => set({ phone: e.target.value })}
                />
              </KitField>
              <label className="switch-line">
                <input
                  type="checkbox"
                  checked={choice.save}
                  onChange={(e) => set({ save: e.target.checked })}
                />{" "}
                <span>Save as our delivery address</span>
              </label>
              {saved && (
                <button
                  type="button"
                  className="tk-link"
                  onClick={() => set({ typing: false })}
                >
                  Use our saved address
                </button>
              )}
            </div>
          )}
          {c.zones.length > 0 && (
            <KitField label="Delivery area">
              <select
                value={choice.zone}
                onChange={(e) => set({ zone: e.target.value })}
              >
                <option value="">Choose an area</option>
                {c.zones.map((z) => (
                  <option key={z.name} value={z.name}>
                    {zoneLabel(z)}
                  </option>
                ))}
              </select>
            </KitField>
          )}
        </div>
      )}
    </div>
  );
}
