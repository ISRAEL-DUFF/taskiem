import { Icon } from "../icons";
import { KitField } from "../kit";
import {
  checkoutWays,
  placeLine,
  zoneLabel,
  type CheckoutChoice,
  type SellerCheckout,
  type Way,
} from "../lib/sellercheckout";

// Pickup or delivery on the review of an order to a linked supplier
// (docs/spec/business-links.md, "Pickup or delivery"; the approved
// drawing): a switch when the seller offers both, its pickup places as
// rows, our delivery address as a card with Change, and its areas with
// their fees. A seller offering neither: nothing (the caller shows none).

const WAY_WORDS: Record<Way, { label: string; icon: string }> = {
  pickup: { label: "Pickup", icon: "bag" },
  delivery: { label: "Delivery", icon: "bike" },
};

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
  return (
    <div className="tk-ways" data-testid="checkout-ways">
      {ways.length > 1 ? (
        <fieldset className="tk-way-switch">
          <legend className="sr-only">How you get it</legend>
          {ways.map((w) => (
            <label key={w} className="tk-way-opt">
              <input
                type="radio"
                name="checkout-way"
                checked={choice.way === w}
                onChange={() => set({ way: w })}
              />
              <Icon name={WAY_WORDS[w].icon} />
              {WAY_WORDS[w].label}
            </label>
          ))}
        </fieldset>
      ) : (
        ways[0] && (
          <p className="tk-form-now" data-testid="checkout-one-way">
            <Icon name={WAY_WORDS[ways[0]].icon} />
            {ways[0] === "pickup"
              ? `You pick it up from ${seller}.`
              : `${seller} delivers it to you.`}
          </p>
        )
      )}

      {choice.way === "pickup" && c.pickup_places.length > 0 && (
        <fieldset className="tk-way-group" data-testid="checkout-places">
          <legend className="tk-way-label">Pick up from</legend>
          {c.pickup_places.map((p) => {
            const line = placeLine(p);
            return (
              <label key={p.id} className="tk-way-row">
                <Icon name="store" />
                <span className="tk-way-words">
                  <b>{p.name}</b>
                  {(line.address || line.hours) && (
                    <small>
                      {line.address}
                      {line.address && line.hours && " · "}
                      {line.hours && (
                        <span className={line.open ? "tk-open" : "tk-shut"}>
                          {line.hours}
                        </span>
                      )}
                    </small>
                  )}
                </span>
                <input
                  type="radio"
                  name="checkout-place"
                  className="tk-dot"
                  checked={choice.placeId === p.id}
                  onChange={() => set({ placeId: p.id })}
                />
              </label>
            );
          })}
        </fieldset>
      )}

      {choice.way === "delivery" && (
        <div className="tk-way-group">
          <h3 className="tk-way-label" id="checkout-deliver-to">
            Deliver to
          </h3>
          {saved && !choice.typing ? (
            <div
              className="tk-addr"
              aria-labelledby="checkout-deliver-to"
              role="group"
              data-testid="checkout-address"
            >
              <Icon name="place" />
              <span className="tk-way-words">
                <b>{c.deliver_to.address}</b>
                {c.deliver_to.phone && <small>{c.deliver_to.phone}</small>}
              </span>
              <button
                type="button"
                className="tk-link"
                onClick={() =>
                  set({
                    typing: true,
                    address: c.deliver_to.address,
                    phone: c.deliver_to.phone,
                  })
                }
              >
                Change<span className="sr-only"> where it is delivered</span>
              </button>
            </div>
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
                hint="Optional. The number a rider calls."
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
