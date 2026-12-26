package links

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// Checkout is what a linked seller offers a business ordering from it
// (docs/spec/business-links.md, "Pickup or delivery"): pickup, delivery to
// its areas with their fees, and its places (busy-day phase 7).
type Checkout struct {
	Pickup   bool              `json:"pickup"`
	Delivery bool              `json:"delivery"`
	Zones    []storefront.Zone `json:"zones"`
	Places   []SellerPlace     `json:"places"`
	// PickupFrom is where the seller's orders are collected, as its
	// customers read it: its pickup places, or its main place.
	PickupFrom []SellerPlace `json:"pickup_from,omitempty"`
}

// SellerPlace is one of a seller's live places: where it is, its opening
// hours, whether orders are collected there, and the areas it delivers to.
type SellerPlace struct {
	ID      uuid.UUID      `json:"id"`
	Name    string         `json:"name"`
	Address string         `json:"address"`
	Hours   map[string]any `json:"hours,omitempty"`
	Pickup  bool           `json:"pickup"`
	Zones   []string       `json:"zones"`
}

// words is the place as an order names it: "Lekki shop, 4 Admiralty Way".
func (p SellerPlace) words() string {
	w := p.Name
	if p.Address != "" {
		w += ", " + p.Address
	}
	if r := []rune(w); len(r) > 200 {
		w = strings.TrimSpace(string(r[:199])) + "…"
	}
	return w
}

// Offered reports whether the seller offers any choice at all: a seller
// who turned neither on is ordered from as before (delivery to the buyer's
// saved address, else pickup).
func (c Checkout) Offered() bool { return c.Pickup || c.Delivery }

// Zone finds one of the seller's delivery areas by name.
func (c Checkout) Zone(name string) (storefront.Zone, bool) {
	for _, z := range c.Zones {
		if strings.EqualFold(strings.TrimSpace(z.Name), strings.TrimSpace(name)) {
			return z, true
		}
	}
	return storefront.Zone{}, false
}

// SellerCheckoutTx reads what the seller on the other side of link offers
// the business in scope (buyer), through taskiem_link_seller_checkout:
// ErrNotFound when the link is not the buyer's or not active.
func SellerCheckoutTx(ctx context.Context, tx pgx.Tx, buyer, link uuid.UUID) (Checkout, error) {
	var raw []byte
	if err := tx.QueryRow(ctx, `SELECT taskiem_link_seller_checkout($1, $2)`, buyer, link).Scan(&raw); err != nil {
		return Checkout{}, err
	}
	if raw == nil {
		return Checkout{}, fmt.Errorf("%w: no such linked business", ErrNotFound)
	}
	var c Checkout
	if err := json.Unmarshal(raw, &c); err != nil {
		return c, err
	}
	if !c.Delivery {
		c.Zones = nil
	}
	return c, nil
}

// SellerZoneFeeTx is the fee the business in scope (the seller) asks for a
// delivery to zone, from its built-in order form's areas: ok false when it
// does not deliver there.
func SellerZoneFeeTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, zone string) (int64, bool, error) {
	var raw []byte
	err := tx.QueryRow(ctx, `SELECT a.options FROM storefront_actions a JOIN storefronts s ON s.id = a.storefront_id
		WHERE s.tenant_id = $1 AND a.kind = 'order' AND a.builtin ORDER BY a.id LIMIT 1`, seller).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	var opts storefront.ActionOptions
	_ = json.Unmarshal(raw, &opts)
	if !opts.Delivery {
		return 0, false, nil
	}
	z, ok := Checkout{Zones: opts.Zones}.Zone(zone)
	return z.FeeKobo, ok, nil
}

// SetPurchaseFulfilmentTx keeps the buyer's choice on a purchase not yet
// sent, in its scope (Purchase): pickup (at one of the seller's pickup
// places when it has several) or delivery (to one of its areas, the fee
// as it asks it on top of the lines' total), checked against what the
// seller offers. A seller offering nothing takes no choice.
func SetPurchaseFulfilmentTx(ctx context.Context, tx pgx.Tx, buyer, id uuid.UUID, c Checkout, how, zone string, pickup *uuid.UUID) error {
	if !c.Offered() {
		return nil
	}
	if how == "" {
		switch {
		case c.Pickup && !c.Delivery:
			how = "pickup"
		case c.Delivery && !c.Pickup:
			how = "delivery"
		default:
			return fmt.Errorf("%w: choose pickup or delivery", ErrInvalid)
		}
	}
	var place *uuid.UUID
	var placeName, area *string
	var fee int64
	switch how {
	case "pickup":
		if !c.Pickup {
			return fmt.Errorf("%w: they do not take pickups; choose delivery", ErrInvalid)
		}
		if len(c.PickupFrom) == 1 && c.PickupFrom[0].Address != "" {
			// The one place: nothing to choose, only where it is.
			words := c.PickupFrom[0].words()
			placeName = &words
		}
		if len(c.PickupFrom) > 1 {
			if pickup == nil {
				return fmt.Errorf("%w: choose where you pick it up", ErrInvalid)
			}
			for _, p := range c.PickupFrom {
				if p.ID == *pickup {
					words := p.words()
					placeName = &words
				}
			}
			if placeName == nil {
				return fmt.Errorf("%w: that is not one of their pickup places", ErrInvalid)
			}
			place = pickup
		}
	case "delivery":
		if !c.Delivery {
			return fmt.Errorf("%w: they do not deliver; choose pickup", ErrInvalid)
		}
		if len(c.Zones) > 0 {
			z, ok := c.Zone(zone)
			if !ok {
				return fmt.Errorf("%w: choose one of the areas they deliver to", ErrInvalid)
			}
			area, fee = &z.Name, z.FeeKobo
		}
	default:
		return fmt.Errorf("%w: pickup or delivery", ErrInvalid)
	}
	tag, err := tx.Exec(ctx, `UPDATE purchase_orders SET fulfilment = $3, zone = $4, pickup_place_id = $5, pickup_place = $7,
		total_kobo = total_kobo - delivery_kobo + $6, delivery_kobo = $6, updated_at = now()
		WHERE tenant_id = $1 AND id = $2 AND status = 'drafted'`, buyer, id, how, area, place, fee, placeName)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: it has gone to them already", ErrState)
	}
	return nil
}
