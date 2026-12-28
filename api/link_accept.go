package api

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
)

// Linked businesses' orders accepted by themselves
// (docs/spec/business-links.md, §16.11; engine/links, accept.go), at a place
// that accepts every order by itself: one to be paid now, and one paid later
// by a business the seller lets pay later, within its limit. Only at the
// seller's prices, never for more than it has left.

// errWaits is an order not accepted by itself: something holds it for the
// seller after all.
var errWaits = errors.New("the order waits for the seller")

// acceptByItself accepts an order just written, or waiting, where the
// seller accepts such orders by themselves and nothing holds it; at another
// price than the buyer proposed, a business whose orders are all accepted
// is sent the seller's prices instead, to accept. It answers what to tell
// ("auto_accepted", "auto_changed"), "" when the order waits: for more
// stock, it is looked at again by the worker.
func (s *Server) acceptByItself(ctx context.Context, seller uuid.UUID, o links.Order) string {
	if o.Status != links.OrderReceived || !o.ByItself() {
		return ""
	}
	var w *links.Waits
	later := func(again bool) error {
		return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error { return links.AcceptAgainTx(ctx, tx, seller, o.ID, again) })
	}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		w, err = links.WaitsTx(ctx, tx, seller, o)
		return err
	})
	if err == nil && w != nil {
		if err = later(w.Why == links.WaitsStock); err == nil {
			return ""
		}
	}
	event := ""
	if err == nil {
		if links.AsProposed(o.Lines) {
			event, err = "auto_accepted", s.acceptWithinCredit(ctx, seller, o)
		} else {
			event = "auto_changed"
			_, _, err = s.sellerStep(ctx, seller, o.ID.String(), links.StepChange, links.StepIn{Lines: o.Lines, Note: "Our prices"},
				links.Actor{Type: "system", ID: "link-orders"}, "system:link-orders", nil)
		}
	}
	if err != nil {
		event = ""
		if !errors.Is(err, errWaits) { // else another order took the last of it
			s.warn("links: accepting an order by itself", "tenant", seller, "err", err)
		}
	}
	// Over the buyer's limit, the hourly check looks at it again.
	if err := later(err != nil && !errors.Is(err, errOverCredit)); err != nil {
		s.warn("links: an order to accept by itself later", "tenant", seller, "err", err)
	}
	return event
}

// acceptWaiting is the worker's: an order that waited is accepted by itself
// now, where the seller's switch was turned on meanwhile or stock came in,
// and the seller told as of one accepted as it came.
func (s *Server) acceptWaiting(ctx context.Context, seller, id uuid.UUID) error {
	var o links.Order
	gone := false
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		if o, err = links.GetOrderTx(ctx, tx, id.String(), false); err != nil && !errors.Is(err, links.ErrNotFound) {
			return err
		}
		// Decided meanwhile, over the buyer's limit (the hourly check's), or
		// the switch off again.
		if gone = err != nil || o.Status != links.OrderReceived || o.OverLimitAt != nil || !o.ByItself(); gone {
			return links.Undue(ctx, tx, seller, "accept", id)
		}
		return nil
	}); err != nil || gone {
		return err
	}
	event := s.acceptByItself(ctx, seller, o)
	if event == "" {
		return nil
	}
	s.tellOrder(ctx, &links.Told{Tenant: seller, Event: event, Reference: o.Reference, From: o.BuyerName, Order: o.ID, Purchase: o.Purchase, Link: o.LinkID, FromTenant: o.Buyer},
		links.StepIn{Note: s.orderNews(ctx, seller, o)})
	return nil
}
