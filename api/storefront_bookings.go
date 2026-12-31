package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Storefront bookings (docs/storefronts.md#bookings): the services table
// and availability, the services copy, the bookings list, and the owner's
// changes from the web app (the same as from chat).

// tableColumns reads a table's column types for checking a mapping;
// personal columns read as "personal", which no mapping accepts.
func tableColumns(t datatables.Table) func(string) (string, bool) {
	return func(name string) (string, bool) {
		for _, c := range t.Columns {
			if c.Name == name {
				if c.Personal {
					return "personal", true
				}
				return c.Type, true
			}
		}
		return "", false
	}
}

// putStorefrontBookings sets the services table, its mapping and the
// availability, refreshes the services copy, and republishes a published
// storefront so its page lists them.
func (s *Server) putStorefrontBookings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ServicesTable   *uuid.UUID              `json:"services_table"`
		ServicesColumns storefront.Columns      `json:"services_columns"`
		Availability    storefront.Availability `json:"availability"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var sf storefront.Storefront
	err := s.tx(r, func(tx pgx.Tx) error {
		if req.ServicesTable != nil {
			if err := agentTable(r.Context(), tx, p, *req.ServicesTable); err != nil {
				return fmt.Errorf("%w: the services table: %w", errBadRequest, err)
			}
			t, err := datatables.GetTable(r.Context(), tx, *req.ServicesTable)
			if err != nil {
				return fmt.Errorf("%w: the services table: %w", errBadRequest, err)
			}
			if t.Kept() {
				return fmt.Errorf("%w: the services cannot be a table Taskiem keeps (%s)", errBadRequest, t.Name)
			}
			if err := req.ServicesColumns.CheckServices(tableColumns(t)); err != nil {
				return storefrontErr(err)
			}
		} else {
			req.ServicesColumns = storefront.Columns{}
		}
		if d := req.Availability.Overlap(); d != "" {
			return fmt.Errorf("%w: Two booking periods on %s overlap. Give them times that do not cross", errBadRequest, d)
		}
		var err error
		if sf, err = storefront.SaveBookings(r.Context(), tx, p.TenantID, req.ServicesTable, req.ServicesColumns, req.Availability); err != nil {
			return storefrontErr(err)
		}
		return auditTx(r, tx, "storefront.bookings_save", sf.Slug, map[string]any{"auto_confirm": req.Availability.AutoConfirm})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.SyncStorefront(r.Context(), p.TenantID); err != nil {
		s.fail(w, r, storefrontErr(fmt.Errorf("%w: the services could not be read: %w", errConflict, err)))
		return
	}
	s.prewarmPublish(r.Context(), p.TenantID, true)
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if sf, err = storefront.Get(r.Context(), tx, p.TenantID); err != nil || sf.PublishedVersion == 0 {
			return storefrontErr(err)
		}
		res, err := s.publishGated(r.Context(), tx, p.TenantID, p.Actor())
		sf = res.Storefront
		return storefrontErr(err)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.storefrontOut(sf))
}

func (s *Server) getStorefrontServices(w http.ResponseWriter, r *http.Request) {
	var sf storefront.Storefront
	var items []storefront.Item
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		tenant := principalFrom(r.Context()).TenantID
		if sf, err = storefront.Get(r.Context(), tx, tenant); err != nil {
			return storefrontErr(err)
		}
		items, err = storefront.Services(r.Context(), tx, tenant)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if items == nil {
		items = []storefront.Item{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "availability": sf.Availability.Effective(sf.Draft.Hours), "synced_at": sf.CatalogueSynced,
		"error": sf.CatalogueError})
}

// listStorefrontBookings lists the bookings holding their time between
// from and to (default: today and the next 30 days), customers masked.
func (s *Server) listStorefrontBookings(w http.ResponseWriter, r *http.Request) {
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	now := time.Now().In(storefront.Lagos)
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, storefront.Lagos)
	to := from.AddDate(0, 0, 31)
	for _, f := range []struct {
		name string
		v    *time.Time
	}{{"from", &from}, {"to", &to}} {
		if q := r.URL.Query().Get(f.name); q != "" {
			t, err := time.ParseInLocation(time.DateOnly, q, storefront.Lagos)
			if err != nil {
				writeErr(w, http.StatusBadRequest, f.name+" is a date like 2026-10-24")
				return
			}
			*f.v = t
		}
	}
	if !to.After(from) || to.Sub(from) > 92*24*time.Hour {
		writeErr(w, http.StatusBadRequest, "to must be after from, at most 92 days on")
		return
	}
	var list []storefront.Order
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		list, err = s.Orders.Bookings(r.Context(), tx, principalFrom(r.Context()).TenantID, from, to)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	for i := range list {
		maskCustomer(&list[i].Customer)
	}
	if list == nil {
		list = []storefront.Order{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"bookings": list})
}

// cancelStorefrontBooking and moveStorefrontBooking are the owner's
// changes; the run is moved on and the customer told by the order sweeper.
func (s *Server) cancelStorefrontBooking(w http.ResponseWriter, r *http.Request) {
	// Why, told to the customer with the cancellation; optional.
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decodeBody(r, &req); err != nil && !errors.Is(err, io.EOF) {
		s.fail(w, r, err)
		return
	}
	s.changeBooking(w, r, func(ctx context.Context, tenant uuid.UUID, ref, actor string) (storefront.Order, error) {
		return s.Orders.OwnerCancel(ctx, tenant, ref, actor, req.Reason)
	})
}

func (s *Server) moveStorefrontBooking(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StartsAt time.Time `json:"starts_at"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	s.changeBooking(w, r, func(ctx context.Context, tenant uuid.UUID, ref, actor string) (storefront.Order, error) {
		return s.Orders.OwnerMove(ctx, tenant, ref, req.StartsAt, actor)
	})
}

func (s *Server) changeBooking(w http.ResponseWriter, r *http.Request, fn func(context.Context, uuid.UUID, string, string) (storefront.Order, error)) {
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	o, err := fn(r.Context(), p.TenantID, chi.URLParam(r, "reference"), p.Actor())
	switch {
	case errors.Is(err, storefront.ErrNoOrder):
		err = pgx.ErrNoRows
	case errors.Is(err, storefront.ErrSlotTaken), errors.Is(err, storefront.ErrDecision):
		err = fmt.Errorf("%w: %s", errConflict, plainError(err))
	default:
		err = storefrontErr(err)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	maskCustomer(&o.Customer)
	writeJSON(w, http.StatusOK, map[string]any{"booking": o})
}

// syncServices refreshes the services copy from the services table; a
// failure keeps the old copy and is recorded beside the catalogue's.
func (s *Server) syncServices(ctx context.Context, tenant uuid.UUID, sf storefront.Storefront) error {
	if sf.ServicesTable == nil {
		return nil
	}
	var table datatables.Table
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		table, err = datatables.GetTable(ctx, tx, *sf.ServicesTable)
		return err
	}); err != nil {
		return err
	}
	rows, rerr := s.readAllRows(ctx, tenant, table, storefront.MaxItems+1)
	var items []storefront.Item
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if rerr != nil {
			_ = storefront.CatalogueFailed(ctx, tx, tenant, fmt.Errorf("the services: %w", rerr))
			return rerr
		}
		var err error
		if items, err = storefront.Items(ctx, tx, tenant, rows, sf.ServicesColumns); err != nil {
			_ = storefront.CatalogueFailed(ctx, tx, tenant, fmt.Errorf("the services: %w", err))
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	checked, err := s.moderateItems(ctx, tenant, items)
	if err != nil {
		return err
	}
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := checked.record(ctx, tx, tenant); err != nil {
			return err
		}
		return storefront.SyncServices(ctx, tx, tenant, checked.items)
	})
}

// refundStorefrontOrder refunds a paid order or booking that was declined
// or cancelled, in full through the business's Paystack connection: the
// owner's confirmation, as from chat.
func (s *Server) refundStorefrontOrder(w http.ResponseWriter, r *http.Request) {
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	o, err := s.Orders.Refund(r.Context(), p.TenantID, chi.URLParam(r, "reference"), p.Actor())
	switch {
	case errors.Is(err, storefront.ErrNoOrder):
		err = pgx.ErrNoRows
	case errors.Is(err, storefront.ErrDecision), errors.Is(err, storefront.ErrRefund), errors.Is(err, storefront.ErrRefundByHand):
		err = fmt.Errorf("%w: %s", errConflict, plainError(err))
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	maskCustomer(&o.Customer)
	writeJSON(w, http.StatusOK, map[string]any{"order": o})
}

// cancelStorefrontOrder is POST /v1/storefront/orders/{reference}/cancel
// {reason}: the business cancels an order it took and can no longer
// fulfil (accepted, waiting for its payment, paid, or with a rider): it
// is cancelled (refund due when paid), its workflow stopped, and the
// customer told. Not a linked business's order (its own steps cancel
// it) nor a booking (its own Cancel). An order still to accept is
// declined from its approval, as before.
func (s *Server) cancelStorefrontOrder(w http.ResponseWriter, r *http.Request) {
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if r.ContentLength != 0 {
		if err := decodeBody(r, &req); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	if len([]rune(req.Reason)) > 300 {
		s.fail(w, r, fmt.Errorf("%w: a reason is at most 300 letters", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	ref := chi.URLParam(r, "reference")
	var o storefront.Order
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		o, err = s.Orders.GetOrder(r.Context(), tx, p.TenantID, ref)
		return err
	}); err != nil {
		if errors.Is(err, storefront.ErrNoOrder) {
			err = pgx.ErrNoRows
		}
		s.fail(w, r, err)
		return
	}
	switch {
	case o.Kind == "trade":
		s.fail(w, r, fmt.Errorf("%w: %s", errConflict, "A linked business's order is cancelled from the order itself."))
		return
	case o.Kind == "booking":
		s.fail(w, r, fmt.Errorf("%w: %s", errConflict, "A booking is cancelled from Bookings."))
		return
	case o.Status == "received" && o.TakenAtOnce():
		// A ticket or a class place, paid for and nobody's to accept:
		// cancelled here until its day.
	case o.Status == "received" || o.Status == "proposed" || o.Status == "changed":
		s.fail(w, r, fmt.Errorf("%w: %s", errConflict, "This order is still to accept: decline it instead."))
		return
	case o.Status != "accepted" && o.Status != "awaiting_payment" && o.Status != "paid" && o.Status != "price_changed" &&
		o.Status != "dispatched" && o.Status != "on_the_way" && o.Status != "arrived":
		s.fail(w, r, fmt.Errorf("%w: %s", errConflict, "This order is "+strings.ReplaceAll(o.Status, "_", " ")+" already."))
		return
	}
	decision := "cancel"
	if o.Status == "paid" {
		decision = "decline" // paid: its money is due back
	}
	if _, err := s.Orders.Decide(r.Context(), p.TenantID, ref, decision, req.Reason, p.Actor()); err != nil {
		if errors.Is(err, storefront.ErrDecision) {
			err = fmt.Errorf("%w: %s", errConflict, "This order can't be cancelled now: it is "+strings.ReplaceAll(o.Status, "_", " ")+".")
		}
		s.fail(w, r, err)
		return
	}
	// Its workflow no longer waits on it (a payment, a delivery).
	if o.RunID != nil && s.Orders.Cancel != nil {
		if err := s.Orders.Cancel(r.Context(), runtime.RunRef{ID: *o.RunID, TenantID: p.TenantID}, "storefront", false); err != nil {
			s.Logger.Warn("storefront: stopping a cancelled order's workflow", "reference", ref, "err", err)
		}
	}
	var now storefront.Order
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if now, err = s.Orders.GetOrder(r.Context(), tx, p.TenantID, ref); err != nil {
			return err
		}
		return auditTx(r, tx, "storefront.order_cancel", ref, map[string]any{"status": now.Status, "reason": req.Reason != ""})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	// The customer told, in the business's language for its customers.
	key, args := "customer.order_declined", []string{"reference", ref}
	if now.Status == "refund_due" {
		key, args = "customer.order_declined_refund", []string{"reference", ref, "total", storefront.FormatNaira(now.PaidKobo + paidWhole(now))}
	}
	if _, err := s.Orders.NotifyCustomer(r.Context(), p.TenantID, ref, tr(s.Orders.CustomerLanguage(r.Context(), p.TenantID), key, args...), "", "cancelled:"+ref); err != nil {
		s.Logger.Warn("storefront: telling a customer their order is cancelled", "reference", ref, "err", err)
	}
	maskCustomer(&now.Customer)
	writeJSON(w, http.StatusOK, map[string]any{"order": now})
}

// paidWhole is what was paid on an order paid in full outside its part
// payments (paid_kobo counts only parts).
func paidWhole(o storefront.Order) int64 {
	if o.PaidKobo == 0 && o.PaidAt != nil {
		return o.TotalKobo
	}
	return 0
}

// markStorefrontRefunded answers POST /v1/storefront/orders/{reference}/refunded:
// the owner sent a refund_due order's money back themselves (one paid by
// bank transfer, N3), so it is marked refunded and the customer told.
func (s *Server) markStorefrontRefunded(w http.ResponseWriter, r *http.Request) {
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	o, err := s.Orders.MarkRefunded(r.Context(), p.TenantID, chi.URLParam(r, "reference"), p.Actor(), req.Note)
	switch {
	case errors.Is(err, storefront.ErrNoOrder):
		err = pgx.ErrNoRows
	case errors.Is(err, storefront.ErrDecision):
		err = fmt.Errorf("%w: %s", errConflict, plainError(err))
	case errors.Is(err, storefront.ErrInvalid):
		err = fmt.Errorf("%w: %s", errBadRequest, plainError(err))
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	maskCustomer(&o.Customer)
	writeJSON(w, http.StatusOK, map[string]any{"order": o})
}

// storefrontBookingTimes is GET /v1/storefront/bookings/{reference}/times?day=:
// the days with a free time for the booking's service, and the free times
// of one day (?day=, or the first with any), the booking's own time free
// to it and not offered. It lets the owner move a booking to a time that
// can be had, as the customer's own page does.
func (s *Server) storefrontBookingTimes(w http.ResponseWriter, r *http.Request) {
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	day := r.URL.Query().Get("day")
	if day != "" {
		if _, err := time.ParseInLocation(time.DateOnly, day, storefront.Lagos); err != nil {
			writeErr(w, http.StatusBadRequest, "day is a date like 2026-11-13")
			return
		}
	}
	tenant := principalFrom(r.Context()).TenantID
	out := linkTimesOut{Days: []string{}, Times: []time.Time{}}
	err := s.tx(r, func(tx pgx.Tx) error {
		o, err := s.Orders.GetOrder(r.Context(), tx, tenant, chi.URLParam(r, "reference"))
		if err != nil {
			return err
		}
		if o.ServiceID == "" || o.StartsAt == nil {
			return fmt.Errorf("%w: this order is not a booking", errConflict)
		}
		b, err := theirBookingTx(r.Context(), tx, tenant, "")
		if err != nil {
			return err
		}
		it, svc, ok := findLinkService(b.services, o.ServiceID)
		if !ok {
			return fmt.Errorf("%w: its service is no longer offered", errConflict)
		}
		out.Service = serviceOut(it)
		now := time.Now()
		from, to := bookingWindow(b.avail, now)
		busy, err := busyTx(r.Context(), tx, b.storefront, from, to)
		if err != nil {
			return err
		}
		busy = withoutOwn(busy, o.ServiceID, *o.StartsAt)
		for _, date := range b.avail.Dates(now) {
			var slots []time.Time
			for _, t := range b.avail.Slots(svc, date, now, busy) {
				if !t.Equal(*o.StartsAt) {
					slots = append(slots, t)
				}
			}
			if len(slots) == 0 {
				continue
			}
			key := date.Format(time.DateOnly)
			if key == day || (day == "" && len(out.Days) == 0) {
				out.Day = key
				for _, t := range slots {
					out.Times = append(out.Times, t.UTC())
				}
			}
			out.Days = append(out.Days, key)
		}
		return nil
	})
	if errors.Is(err, storefront.ErrNoOrder) {
		err = pgx.ErrNoRows
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// withoutOwn is busy with one booking at service and start taken out:
// its own time is free to it when it moves.
func withoutOwn(busy []storefront.Busy, service string, start time.Time) []storefront.Busy {
	out := make([]storefront.Busy, 0, len(busy))
	done := false
	for _, b := range busy {
		if !done && b.Service == service && b.Start.Equal(start) {
			done = true
			if b.Count <= 1 {
				continue
			}
			b.Count--
		}
		out = append(out, b)
	}
	return out
}
