package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
)

// Buying from a business without being connected to it
// (docs/spec/business-links.md, §16.12; engine/links, shop.go): its shop
// opened to order from, what a business new to us is shown by, the orders
// of one we block settled, and connecting afterwards.

// openShop is POST /v1/explore/{business}/shop: a business's shop opened to
// order from ({link, connected}), by those who may place orders. Its prices
// are then GET /v1/supplier-prices?link=, and an order goes as any to a
// linked supplier does. 409 when it takes no orders of ours now, for
// whatever reason.
func (s *Server) openShop(w http.ResponseWriter, r *http.Request) {
	business, err := uuid.Parse(chi.URLParam(r, "business"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var out links.Shop
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = links.OpenShopTx(r.Context(), tx, business, actorOf(p))
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	if !out.Connected {
		s.mirrorPrices(r.Context(), business, []uuid.UUID{out.Link})
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, out)
}

// freshShop reads a link whose prices are about to be read, and whether its
// business takes orders of ours; for one we are not connected to, the copy
// of its shop is written again first when it is old.
func (s *Server) freshShop(ctx context.Context, p *Principal, link uuid.UUID) (l links.Link, open bool, err error) {
	stale := false
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		if l, err = links.GetTx(ctx, tx, link); err != nil {
			return err
		}
		if l.Connected {
			open = l.State == links.Active
			return nil
		}
		if open, err = links.TakesOrdersTx(ctx, tx, l.Business); err != nil || !open || !l.ShopStale() {
			return err
		}
		stale = true
		_, err = links.OpenShopTx(ctx, tx, l.Business, actorOf(p))
		return err
	})
	if err == nil && stale {
		s.mirrorPrices(ctx, l.Business, []uuid.UUID{link})
	}
	return l, open, err
}

// linkAbout is GET /v1/links/{id}/about: what the other side of a link is
// known by (its kind, where it is, since when on Taskiem), the first order
// between the two, and what blocking it would do to the orders open now.
func (s *Server) linkAbout(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var out links.Facts
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = links.AboutTx(r.Context(), tx, principalFrom(r.Context()).TenantID, id)
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// settleBlocked settles what was open with a business we blocked: its
// orders not accepted are declined, those accepted and not sent cancelled
// (what was paid goes back by itself), and ours not accepted are called
// off. What is on its way carries on. One that cannot be settled yet (a
// payment of it on its way) stays on the worker's list.
func (s *Server) settleBlocked(ctx context.Context, tenant, link uuid.UUID) error {
	left := func() (out []links.ToSettle, err error) {
		err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			out, err = links.BlockedTx(ctx, tx, tenant, link)
			return err
		})
		return out, err
	}
	list, err := left()
	if err != nil {
		return err
	}
	by, actor := links.Actor{Type: "system", ID: "link-orders"}, "system:link-orders"
	var first error
	for _, x := range list {
		var err error
		if x.Ours != uuid.Nil {
			err = s.callOffOurs(ctx, tenant, x, by, actor)
		} else {
			_, _, err = s.sellerStep(ctx, tenant, x.Order.String(), x.Step, links.StepIn{}, by, actor, nil)
		}
		if err != nil && first == nil {
			first = err
		}
	}
	if len(list) == 0 {
		return nil
	}
	if list, err = left(); err != nil || len(list) == 0 {
		return err
	}
	return errors.Join(errors.New("links: orders of a blocked business still open"), first)
}

// callOffOurs calls off an order of ours to a business we blocked, which it
// had not accepted, or which waited to be paid.
func (s *Server) callOffOurs(ctx context.Context, tenant uuid.UUID, x links.ToSettle, by links.Actor, actor string) error {
	var told *links.Told
	var err error
	if x.ToPay {
		told, err = s.closeToPay(ctx, tenant, x.Ours, false, by, actor, nil)
	} else {
		err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			_, told, err = links.CancelOrderTx(ctx, tx, tenant, x.Ours, by)
			return err
		})
	}
	if err == nil {
		s.tellOrder(ctx, told, links.StepIn{})
	}
	return err
}

// connectedSaid writes into both sides' conversations that two that traded
// without being connected now are.
func (s *Server) connectedSaid(ctx context.Context, link uuid.UUID, sides ...uuid.UUID) {
	for _, t := range sides {
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t}, func(tx pgx.Tx) error {
			l, err := links.GetTx(ctx, tx, link)
			if err != nil {
				return err
			}
			_, err = links.DiaryTx(ctx, tx, t, link, "You are connected with "+l.Name, links.Sender{})
			return err
		}); err != nil {
			s.warn("links: the line of a new connection", "tenant", t, "err", err)
		}
	}
}

// connectWords is linkWords for two that trade without being connected.
func connectWords(step, name string) string {
	switch step {
	case links.Accept:
		return "Connected with " + name
	case links.Decline:
		return "Said not now to connecting with " + name
	case links.Cancel:
		return "Took back the ask to connect with " + name
	}
	return linkWords(step, name)
}
