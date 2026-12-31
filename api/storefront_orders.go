package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/orderqueue"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// The storefront's forms and the orders they bring (Phase 5, S3;
// docs/storefronts.md#orders).

func (s *Server) listStorefrontActions(w http.ResponseWriter, r *http.Request) {
	var list []storefront.Action
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		list, err = storefront.Actions(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return storefrontErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"actions": list})
}

// putStorefrontAction saves a form's settings. On a published storefront
// the page is published again, so its buttons match the forms.
func (s *Server) putStorefrontAction(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled bool                     `json:"enabled"`
		Label   string                   `json:"label"`
		Payment string                   `json:"payment"`
		Options storefront.ActionOptions `json:"options"`
		// PickupAddress is where customers collect, asked for as pickup
		// is turned on (pickup_from.go).
		PickupAddress *string `json:"pickup_address"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var a storefront.Action
	var toTell []string
	warning := ""
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if req.Enabled && (req.Payment == "at_order" || req.Options.CommitmentKobo > 0 && req.Options.PayOnDelivery) {
			// Payment when ordering, or a commitment fee, which is a part
			// of it paid when ordering: a verified business on a plan with it.
			v, err := verificationOf(r.Context(), tx, p.TenantID)
			if err != nil {
				return err
			}
			if err := s.payOnOrderAllowed(r.Context(), p.TenantID, v); err != nil {
				return storefrontErr(err)
			}
		}
		// A built-in form by its kind, another action by its id (fronts F2).
		in := storefront.Action{Kind: chi.URLParam(r, "kind"), Enabled: req.Enabled, Label: req.Label, Payment: req.Payment, Options: req.Options}
		if id, err := uuid.Parse(in.Kind); err == nil {
			in.ID, in.Kind = &id, ""
		}
		if req.PickupAddress != nil && in.Options.Pickup {
			if toTell, err = setPickupAddressTx(r, tx, p.TenantID, nil, *req.PickupAddress); err != nil {
				return err
			}
		}
		if err := pickupTurnedOnTx(r.Context(), tx, p.TenantID, in); err != nil {
			return err
		}
		a, err = storefront.SaveAction(r.Context(), tx, p.TenantID, in)
		if errors.Is(err, storefront.ErrNoWorkflow) {
			return fmt.Errorf("%w: %s", errConflict, plainError(err))
		}
		if err != nil {
			return storefrontErr(err)
		}
		// Paid online (at ordering or after acceptance): said when the
		// business cannot take the money yet, else its customers wait on a
		// way to pay that never comes (stuck orders, 16 December 2026).
		if a.Enabled && (a.Payment == "at_order" || a.Payment == "after_accept") {
			ok, err := storefront.TakesMoneyTx(r.Context(), tx, a.Options.Connection)
			if err != nil {
				return err
			}
			if !ok {
				// Saved, and said plainly: set up halfway, the business
				// finishes it next; an order meanwhile tells its customer
				// to contact them (PaymentLink, ErrNoWayToPay).
				warning = "Customers can't pay online yet. Connect Paystack, or set up your Taskiem wallet to receive money (Money), or take payment on delivery."
			}
		}
		// Paid at the door: the rider gives the customer a one-time account
		// number from the business's Taskiem wallet; with none receiving
		// money, the rider can take cash only (dispatch's door.go).
		if warning == "" && a.Enabled && a.Options.Delivery && a.Options.PayOnDelivery {
			ok, err := storefront.TakesMoneyTx(r.Context(), tx, "iswallet/"+secrets.PlatformName)
			if err != nil {
				return err
			}
			if !ok {
				warning = "Pay on delivery is cash only for now: set up your Taskiem wallet to receive money (Money) so customers can also pay the rider by transfer."
			}
		}
		sf, err := storefront.Get(r.Context(), tx, p.TenantID)
		if err != nil {
			return storefrontErr(err)
		}
		if sf.PublishedVersion > 0 {
			if _, err := s.publishGated(r.Context(), tx, p.TenantID, p.Actor()); err != nil {
				return storefrontErr(err)
			}
		}
		target := a.Kind
		if !a.Builtin && a.Slug != "" {
			target = a.Slug
		}
		return auditTx(r, tx, "storefront.action_save", target, map[string]any{"enabled": a.Enabled, "payment": a.Payment})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.tellWhere(r.Context(), p.TenantID, toTell)
	writeJSON(w, http.StatusOK, struct {
		storefront.Action
		Warning string `json:"warning,omitempty"`
	}{a, warning})
}

func (s *Server) listStorefrontOrders(w http.ResponseWriter, r *http.Request) {
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 50
	}
	var list []storefront.Order
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		// One front's, with ?front= (fronts F3).
		var front *uuid.UUID
		if f := r.URL.Query().Get("front"); f != "" {
			id, err := uuid.Parse(f)
			if err != nil {
				return fmt.Errorf("%w: front is a front's id", errBadRequest)
			}
			front = &id
		}
		// One limited to places lists their places' orders (phase 7).
		mine, err := myPlacesTx(r.Context(), tx, principalFrom(r.Context()))
		if err != nil {
			return err
		}
		list, err = s.Orders.ListOrdersOn(r.Context(), tx, principalFrom(r.Context()).TenantID, front, mine, r.URL.Query().Get("status"), r.URL.Query().Get("kind"), limit)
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
	writeJSON(w, http.StatusOK, map[string]any{"orders": list})
}

// getStorefrontOrder is one order. The customer's details are masked
// unless the caller holds pii.reveal and asks with ?reveal=true, which is
// audited, as for runs (spec 9.4).
func (s *Server) getStorefrontOrder(w http.ResponseWriter, r *http.Request) {
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	reveal := r.URL.Query().Get("reveal") == "true"
	if reveal && !principalFrom(r.Context()).Can(PermPIIReveal) {
		writeErr(w, http.StatusForbidden, "requires "+PermPIIReveal)
		return
	}
	ref := chi.URLParam(r, "reference")
	var o storefront.Order
	var pays []storefront.OrderPayment
	var orders int
	var savedAs string
	var said []dispatch.SaidLine
	var needs orderWants
	var asked map[string]string
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		o, err = s.Orders.GetOrder(r.Context(), tx, principalFrom(r.Context()).TenantID, ref)
		if errors.Is(err, storefront.ErrNoOrder) {
			return pgx.ErrNoRows
		}
		if err != nil {
			return err
		}
		// How many orders its customer has made: one is a new customer's
		// first, which the page offers to save (saved objects S3).
		if orders, err = customerOrdersTx(r.Context(), tx, principalFrom(r.Context()).TenantID, ref); err != nil {
			return err
		}
		if savedAs, err = customerSavedTx(r.Context(), tx, principalFrom(r.Context()).TenantID, o.Customer); err != nil {
			return err
		}
		// The one thing it needs now, as its card asks (order_finish.go).
		if needs, _, _, err = s.orderWantsTx(r.Context(), tx, principalFrom(r.Context()).TenantID, o, principalFrom(r.Context()).Can(access.StorefrontManage)); err != nil {
			return err
		}
		// What a quote asks for, to those who price it (as "quotes" in chat).
		if o.Kind == "quote" && principalFrom(r.Context()).Can(PermStorefrontManage) {
			if details, by := s.Orders.QuoteDetails(r.Context(), tx, principalFrom(r.Context()).TenantID, o); details != "" || by != "" {
				asked = map[string]string{"details": details, "needed_by": by}
			}
		}
		// What its riders said by voice (voice_riders.go).
		if said, err = s.orderSaidTx(r.Context(), tx, principalFrom(r.Context()).TenantID, o.ID); err != nil {
			return err
		}
		// The money matched to it (docs/matching.md), undone with
		// /v1/money/order-payments/{id}/undo.
		// Who is on it ("I'm on it", busy day).
		if on, err := orderqueue.OnItTx(r.Context(), tx, principalFrom(r.Context()).TenantID, o.Reference, principalFrom(r.Context()).UserID); err != nil {
			return err
		} else if on != nil {
			o.OnIt = on
		}
		if pays, err = storefront.PaymentsOf(r.Context(), tx, principalFrom(r.Context()).TenantID, o.ID); err != nil {
			return err
		}
		// Who matched each, by name, never their id.
		for i := range pays {
			if pays[i].By != "" && pays[i].How != "exact" {
				pays[i].ByName = matching.ActorName(r.Context(), tx, principalFrom(r.Context()).TenantID, pays[i].By)
			}
		}
		if !reveal {
			return nil
		}
		return auditTx(r, tx, "pii.reveal", "storefront_order:"+ref, nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !reveal {
		maskCustomer(&o.Customer)
	}
	if o.PlaceID != uuid.Nil {
		place := o.PlaceID
		o.Place = &place // where it is, for Move to another place (phase 7)
	}
	out := map[string]any{"order": o, "payments": pays, "revealed": reveal, "customer_orders": orders, "customer_saved": savedAs}
	if needs.next != "" || len(needs.also) > 0 || needs.self {
		out["needs"] = map[string]any{"next": needs.next, "also": append([]string{}, needs.also...), "self": needs.self}
	}
	if asked != nil {
		out["asked"] = asked
	}
	if len(said) > 0 {
		out["said"] = said
	}
	writeJSON(w, http.StatusOK, out)
}

// maskCustomer leaves enough to recognise a customer: a name's first
// letter, a phone's last four digits, an email's first letter and domain.
func maskCustomer(c *storefront.Customer) {
	if r := []rune(c.Name); len(r) > 0 {
		c.Name = string(r[0]) + "•••"
	}
	if len(c.Phone) > 4 {
		c.Phone = "•••" + c.Phone[len(c.Phone)-4:]
	}
	if at := strings.IndexByte(c.Email, '@'); at > 0 {
		c.Email = c.Email[:1] + "•••" + c.Email[at:]
	}
	for _, f := range []*string{&c.Address, &c.Message, &c.BestTime} {
		if *f != "" {
			*f = "•••"
		}
	}
}

// RunStorefrontOrders takes submissions from the inbox every second, asks
// the payment provider about waiting payments every 30 seconds, and every
// 15 applies customers' and owners' changes, sweeps bookings and moves
// riders' deliveries on (offers that ran out, quiet riders); every hour it
// erases the customer's details of ended orders past retention.
func (s *Server) RunStorefrontOrders(ctx context.Context) error {
	s.chatHooks()
	// Staff: who is late, shifts left open (staff_clock.go).
	s.jobBegan(ctx, jobwatch.StaffClock)
	go every(ctx, time.Minute, func() {
		err := s.StaffTick(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("staff: the job", "err", err)
		}
		s.jobBeat(ctx, jobwatch.StaffClock, err)
	})
	// The order desk: call-backs due, orders nobody opened, cards to send (desk_work.go).
	s.jobBegan(ctx, jobwatch.OrderDesk)
	go every(ctx, 20*time.Second, func() {
		err := s.DeskTick(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("desk: the sweep", "err", err)
		}
		s.jobBeat(ctx, jobwatch.OrderDesk, err)
	})
	// Reminders on saved things' dates, told in the morning (saved_reminders.go).
	s.jobBegan(ctx, jobwatch.Reminders)
	go every(ctx, time.Minute, func() {
		err := s.SavedRemindersTick(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("saved: the reminders", "err", err)
		}
		s.jobBeat(ctx, jobwatch.Reminders, err)
	})
	// The phone index's one-time fill: orders made before it, a few
	// businesses at a time (docs/spec/taskiem-for-everyone.md §13).
	if s.PhoneIndex.Ready() {
		s.jobBegan(ctx, jobwatch.PhoneIndex)
		go every(ctx, 10*time.Minute, func() {
			_, err := s.PhoneIndex.Backfill(ctx, 20)
			if err != nil && ctx.Err() == nil {
				s.Logger.Error("phone index: filling it", "err", err)
			}
			s.jobBeat(ctx, jobwatch.PhoneIndex, err)
		})
	}
	if s.Orders == nil {
		<-ctx.Done()
		return nil
	}
	// The provider lookups run in a loop of their own (as invoices' do,
	// invoices.go): a slow provider must not hold back the order inbox.
	s.jobBegan(ctx, jobwatch.OrderPayments)
	s.jobBegan(ctx, jobwatch.Orders)
	s.jobBegan(ctx, jobwatch.Bookings)
	s.jobBegan(ctx, jobwatch.OrderRetention)
	go every(ctx, 30*time.Second, func() {
		err := s.Orders.CheckPayments(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("storefront: payments", "err", err)
		}
		s.jobBeat(ctx, jobwatch.OrderPayments, err)
	})
	tick, bookings := time.NewTicker(time.Second), time.NewTicker(15*time.Second)
	retention := time.NewTicker(time.Hour)
	defer retention.Stop()
	defer tick.Stop()
	defer bookings.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			err := s.Orders.Drain(ctx)
			if err != nil && ctx.Err() == nil {
				s.Logger.Error("storefront: inbox", "err", err)
			}
			s.jobBeat(ctx, jobwatch.Orders, err)
		case <-retention.C:
			// Ended orders past the business's retention lose their
			// customer's details (docs/storefronts.md, Privacy).
			err := s.Orders.ForgetExpired(ctx)
			if err != nil && ctx.Err() == nil {
				s.Logger.Error("storefront: retention", "err", err)
			}
			s.jobBeat(ctx, jobwatch.OrderRetention, err)
		case <-bookings.C:
			err := s.Orders.CheckBookings(ctx)
			if err != nil && ctx.Err() == nil {
				s.Logger.Error("storefront: bookings", "err", err)
			}
			// Offers that ran out, quiet riders, remittances (dispatch).
			var riders error
			if s.Dispatch.Ready() {
				if riders = s.Dispatch.Sweep(ctx); riders != nil && ctx.Err() == nil {
					s.Logger.Error("dispatch: sweep", "err", riders)
				}
			}
			s.jobBeat(ctx, jobwatch.Bookings, err, riders)
		}
	}
}
