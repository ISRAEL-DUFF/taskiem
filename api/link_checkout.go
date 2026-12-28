package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// A business ordering from a linked business chooses how it gets the order
// (docs/spec/business-links.md, "Pickup or delivery"): pickup, at one of the
// seller's pickup places when it has two or more (busy-day phase 7), or
// delivery to an address in one of the seller's areas, its fee on the
// order and its invoice.

// orderChoiceIn is the buyer's choice on an order from a linked business.
type orderChoiceIn struct {
	Fulfilment    string           `json:"fulfilment"`
	Zone          string           `json:"zone"`
	PickupPlaceID *uuid.UUID       `json:"pickup_place_id"`
	DeliverTo     *links.DeliverTo `json:"deliver_to"`
	SaveDeliverTo bool             `json:"save_deliver_to"`
	// Pay is when it is paid: now, right after the seller accepts, or later,
	// on the seller's terms, for a business it lets pay later. Empty is
	// later, for the seller to decide (apps from before the choice).
	Pay string `json:"pay"`
}

// sellerCheckout is GET /v1/supplier-prices/{link}/checkout: what the
// seller offers (pickup, delivery to its areas with their fees, the pickup
// places to choose from when there are two or more, with the areas each
// place delivers to) and where the business has its orders delivered.
func (s *Server) sellerCheckout(w http.ResponseWriter, r *http.Request) {
	if !s.purchasesReady(w) {
		return
	}
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var c links.Checkout
	var d links.DeliverTo
	var later *links.PayLater
	now := false
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if c, err = links.SellerCheckoutTx(r.Context(), tx, p.TenantID, link); err != nil {
			return err
		}
		if later, err = links.PayLaterTx(r.Context(), tx, p.TenantID, link); err != nil {
			return err
		}
		// Paid now through its bill, which only a business using Money gets.
		if now, err = areas.Enabled(r.Context(), tx, p.TenantID, areas.Money); err != nil {
			return err
		}
		d, err = links.DeliverToTx(r.Context(), tx, s.Vault, p.TenantID)
		return err
	}); err != nil {
		if errors.Is(err, links.ErrNotFound) {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		s.fail(w, r, err)
		return
	}
	zones := c.Zones
	if zones == nil {
		zones = []storefront.Zone{}
	}
	places := c.PickupFrom
	if places == nil {
		places = []links.SellerPlace{}
	}
	for i := range places {
		if places[i].Zones == nil {
			places[i].Zones = []string{}
		}
	}
	// Each area with the place it comes from: the first serving it.
	from := map[string]string{}
	for _, pl := range c.Places {
		for _, z := range pl.Zones {
			if _, ok := from[strings.ToLower(z)]; !ok {
				from[strings.ToLower(z)] = pl.Name
			}
		}
	}
	type zoneOut struct {
		Name    string `json:"name"`
		FeeKobo int64  `json:"fee_kobo"`
		From    string `json:"from,omitempty"`
	}
	out := make([]zoneOut, len(zones))
	for i, z := range zones {
		out[i] = zoneOut{Name: z.Name, FeeKobo: z.FeeKobo}
		if len(c.Places) > 1 {
			out[i].From = from[strings.ToLower(z.Name)]
		}
	}
	// How it can be paid: right after it is accepted, or on the seller's
	// terms, where it lets the business pay later.
	pay := map[string]any{"now": now}
	if later != nil {
		pay["later"] = later
	}
	writeJSON(w, http.StatusOK, map[string]any{"pickup": c.Pickup, "delivery": c.Delivery, "zones": out, "pickup_places": places,
		"deliver_to": map[string]any{"address": d.Address, "phone": d.Phone},
		"pay":        pay})
}

// cleanChoice checks the choice's own shape and puts its phone in E.164.
func (s *Server) cleanChoice(c *orderChoiceIn) error {
	c.Fulfilment, c.Zone = strings.TrimSpace(c.Fulfilment), strings.TrimSpace(c.Zone)
	switch c.Fulfilment {
	case "", "pickup", "delivery":
	default:
		return fmt.Errorf("%w: fulfilment is pickup or delivery", errBadRequest)
	}
	switch c.Pay = strings.TrimSpace(c.Pay); c.Pay {
	case "", stock.PayNow, stock.PayLater:
	default:
		return fmt.Errorf("%w: pay is now or later", errBadRequest)
	}
	if c.DeliverTo != nil && strings.TrimSpace(c.DeliverTo.Address) != "" {
		e164, err := s.Purchases.Book.Phone(c.DeliverTo.Phone)
		if err != nil {
			return fmt.Errorf("%w: %s is not a mobile number Taskiem can reach (like 0803 123 4567)", errBadRequest, strings.TrimSpace(c.DeliverTo.Phone))
		}
		c.DeliverTo.Phone = e164
	}
	return nil
}

// applyChoiceTx keeps the buyer's choice on its new purchase x, checked
// against what the seller offers now, and where it is delivered (saved as
// the business's address too when asked): a delivery needs an address,
// given or saved. A seller offering no choice takes the order as before.
func (s *Server) applyChoiceTx(r *http.Request, tx pgx.Tx, buyer, link uuid.UUID, x *stock.Purchase, in orderChoiceIn) error {
	ctx := r.Context()
	if in.Pay != "" {
		if err := links.SetPurchasePayTx(ctx, tx, buyer, x.ID, in.Pay); err != nil {
			return err
		}
		got, err := stock.PurchaseTx(ctx, tx, buyer, x.ID, false)
		if err != nil {
			return err
		}
		*x = got
	}
	c, err := links.SellerCheckoutTx(ctx, tx, buyer, link)
	if errors.Is(err, links.ErrNotFound) || (err == nil && !c.Offered()) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := links.SetPurchaseFulfilmentTx(ctx, tx, buyer, x.ID, c, in.Fulfilment, in.Zone, in.PickupPlaceID); err != nil {
		return err
	}
	got, err := stock.PurchaseTx(ctx, tx, buyer, x.ID, false)
	if err != nil {
		return err
	}
	*x = got
	if x.Fulfilment == nil || *x.Fulfilment != "delivery" {
		return nil
	}
	if in.DeliverTo != nil && strings.TrimSpace(in.DeliverTo.Address) != "" {
		if err := links.SetPurchaseDeliverToTx(ctx, tx, s.Vault, buyer, x.ID, *in.DeliverTo); err != nil {
			return err
		}
		if in.SaveDeliverTo {
			if err := links.SetDeliverToTx(ctx, tx, s.Vault, buyer, *in.DeliverTo, principalFrom(ctx).Actor()); err != nil {
				return err
			}
		}
		return auditTx(r, tx, "purchase.deliver_to", x.ID.String(), map[string]any{"own": true, "saved": in.SaveDeliverTo})
	}
	d, err := links.DeliverToTx(ctx, tx, s.Vault, buyer)
	if err != nil {
		return err
	}
	if d.Address == "" {
		return fmt.Errorf("%w: add the address to deliver to", links.ErrInvalid)
	}
	return nil
}
