package api

// A busy day of orders, phase 3: auto-accept (docs/spec/busy-day.md). A
// place that accepts by itself has every order accepted the moment it
// comes in, any time, any day: its workflow's approval to accept is
// answered for it, so everything a person's Accept does follows (the
// customer told, a payment link sent where it is paid after acceptance,
// stock taken) and the approval's cards close everywhere. The order is
// marked "Accepted by itself".
//
//	PUT /v1/order-places/{id}  {auto_accept}   (those who run the storefront)

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/orderqueue"
	"github.com/israel-duff/taskiem/engine/runtime"
)

// autoAcceptEvery is how often the orders waiting at places that accept
// by themselves are looked for: an order is accepted within seconds.
const autoAcceptEvery = 3 * time.Second

// autoAcceptActor accepts for a place that accepts by itself.
const autoAcceptActor = "system:auto-accept"

func (s *Server) orderPlaceRoutes(r chi.Router) {
	manage := s.need(PermStorefrontManage)
	r.With(manage, s.tenantWide).Put("/order-places/{id}", s.putOrderPlace)
	r.With(manage, s.tenantWide).Post("/order-places", s.addOrderPlace)           // order_places.go
	r.With(manage, s.tenantWide).Delete("/order-places/{id}", s.retireOrderPlace) // order_places.go
	r.With(manage, s.tenantWide).Put("/order-places", s.orderOrderPlaces)         // order_places.go
	r.With(manage).Get("/order-pickup-address", s.getPickupAddress)               // pickup_from.go
	r.With(manage, s.tenantWide).Put("/order-pickup-address", s.putPickupAddress) // pickup_from.go
	r.With(manage).Get("/order-staff", s.orderStaff)                              // order_places.go
	r.With(manage, s.tenantWide).Put("/order-staff/{user}", s.putOrderStaff)      // order_places.go
}

// putOrderPlace changes a place's settings: auto-accept, whether its
// customers see how long its orders usually take, and (phase 7) its name,
// address, pickup, the delivery areas it serves and its opening hours.
func (s *Server) putOrderPlace(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in struct {
		AutoAccept *bool `json:"auto_accept"`
		// ShowWait: show customers how long orders usually take (phase 6).
		ShowWait *bool `json:"show_wait"`
		placeBody
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	var places []orderqueue.Place
	if err := s.tx(r, func(tx pgx.Tx) error {
		if in.changes() {
			if err := s.changePlaceTx(r, tx, id, in.placeBody); err != nil {
				return err
			}
		}
		if in.AutoAccept != nil {
			if err := orderqueue.SetAutoAcceptTx(r.Context(), tx, p.TenantID, id, *in.AutoAccept); err != nil {
				return err
			}
			if err := auditTx(r, tx, "orders.auto_accept", id.String(), map[string]any{"on": *in.AutoAccept}); err != nil {
				return err
			}
			// Linked businesses' orders waiting there (link_accept.go).
			if *in.AutoAccept {
				if err := links.AcceptWaitingTx(r.Context(), tx, p.TenantID); err != nil {
					return err
				}
			}
		}
		if in.ShowWait != nil {
			if err := orderqueue.SetShowWaitTx(r.Context(), tx, p.TenantID, id, *in.ShowWait); err != nil {
				return err
			}
			if err := auditTx(r, tx, "orders.show_wait", id.String(), map[string]any{"on": *in.ShowWait}); err != nil {
				return err
			}
		}
		var err error
		places, err = orderqueue.PlacesTx(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		if errors.Is(err, orderqueue.ErrNoPlace) {
			err = pgx.ErrNoRows
		}
		s.fail(w, r, queueErr(err))
		return
	}
	if in.AutoAccept != nil && *in.AutoAccept {
		// The orders already waiting there, accepted now.
		go func() {
			if _, err := s.AutoAcceptTick(context.WithoutCancel(r.Context())); err != nil {
				s.Logger.Warn("orders: accepting by themselves", "err", err)
			}
		}()
	}
	writeJSON(w, http.StatusOK, map[string]any{"places": places})
}

// runAutoAccept accepts, every few seconds, the orders waiting at places
// that accept by themselves (RunInvoices, the api role).
func (s *Server) runAutoAccept(ctx context.Context) {
	tick := time.NewTicker(autoAcceptEvery)
	defer tick.Stop()
	s.jobBegan(ctx, jobwatch.AutoAccept)
	for {
		_, err := s.AutoAcceptTick(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("orders: accepting by themselves", "err", err)
		}
		s.jobBeat(ctx, jobwatch.AutoAccept, err)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// AutoAcceptTick answers, for every business, the approval to accept of
// each order waiting at a place that accepts by itself, and marks the
// order accepted by itself. It returns how many it accepted.
func (s *Server) AutoAcceptTick(ctx context.Context) (int, error) {
	type due struct{ tenant, run, order uuid.UUID }
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id, run_id, order_id FROM taskiem_auto_accept_due(200)`)
	if err != nil {
		return 0, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (due, error) {
		var d due
		return d, r.Scan(&d.tenant, &d.run, &d.order)
	})
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, d := range list {
		// Marked first, in its business: the accepting that follows keeps
		// whoever is said to have decided, and the queue shows it.
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{d.tenant}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE storefront_orders SET accepted_by_itself = true WHERE tenant_id = $1 AND id = $2 AND status = 'received'`, d.tenant, d.order)
			return err
		}); err != nil {
			errs = append(errs, err)
			continue
		}
		err := s.Store.DecideApproval(ctx, runtime.RunRef{ID: d.run, TenantID: d.tenant}, "decide", "approved", autoAcceptActor, "auto")
		if err != nil && !errors.Is(err, runtime.ErrNotFound) && !errors.Is(err, runtime.ErrApprovalClosed) && !errors.Is(err, runtime.ErrAlreadyDecided) {
			errs = append(errs, fmt.Errorf("order %s: %w", d.order, err))
			continue
		}
		s.approvalDecided(ctx, d.tenant, d.run, "decide")
		n++
	}
	return n, errors.Join(errs...)
}
