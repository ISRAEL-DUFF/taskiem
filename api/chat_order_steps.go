package api

// Steps of an order or a booking that had no words of their own in chat
// (docs/spec/voice.md §44, VT5): taken, turned down, called off, picked up
// by its rider, a customer who did not come; the orders of a day or a
// week; who is free, and where a rider is. Each step is shown and waits
// for Yes, and is then done by the code that does it for the app, with its
// checks. The customer is told only then.

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/riders"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

var (
	// orderStepCmd is "accept order TK-A1B2C3", and its like.
	orderStepCmd = regexp.MustCompile(`^(accept|decline|cancel) order ` + bookingRef + `$`)
	orderGotCmd  = regexp.MustCompile(`^order ` + bookingRef + ` picked up$`)
	noShowCmd    = regexp.MustCompile(`^booking ` + bookingRef + ` no[ -]?show$`)
	// ordersOfCmd are the orders open now, or of a time.
	ordersOfCmd = regexp.MustCompile(`^orders (open|today|yesterday|this week|last week|this month|last month)$`)
	// riderOneCmd is one rider: "rider musa".
	riderOneCmd = regexp.MustCompile(`^rider (.{2,60})$`)
)

// orderStepsSaid are the steps those who work the orders take; a no-show is
// the bookings', the storefront's.
var orderStepsSaid = map[string]bool{"accept": true, "decline": true, "cancel": true, "got": true}

// waOrderStep shows a step, for Yes.
func (s *Server) waOrderStep(ctx context.Context, c *chat, step, ref string) error {
	// As the routes' tenantWide: never with a key limited to one
	// environment.
	if c.p.Environment != "" {
		return c.say(ctx, s, c.t("wa.shop.denied", "org", c.tenant.Name))
	}
	o, ok, err := s.shopGetOrder(ctx, c, ref)
	if !ok || err != nil {
		return err
	}
	status := orderStatusWords(c, o)
	no := func() error { return c.say(ctx, s, c.t("wa.named.cannot_"+step, "ref", ref, "status", status)) }
	args := []string{"ref", ref, "what", whatsapp.SafeText(o.What()), "total", storefront.FormatNaira(o.TotalKobo)}
	switch step {
	case "accept", "decline":
		// A booking, a hire or a space is accepted as an order is.
		if o.Status != "received" || !isOrder(o) && o.Kind != "booking" && o.Kind != "hire" && o.Kind != "space" {
			return no()
		}
	case "cancel":
		switch o.Status {
		case "accepted", "awaiting_payment", "paid", "price_changed", "dispatched", "on_the_way", "arrived":
			if o.Kind == "trade" || o.Kind == "booking" || o.Kind == "enquiry" || o.Kind == "callback" {
				return no()
			}
		case "received":
			if !o.TakenAtOnce() {
				return s.waOrderStep(ctx, c, "decline", ref) // not taken yet
			}
		default:
			return no()
		}
	case "got":
		x, held, err := s.heldBy(ctx, c, o)
		switch {
		case err != nil:
			return err
		case !held:
			return c.say(ctx, s, c.t("wa.named.no_rider", "ref", ref))
		case x.Status != "accepted":
			return c.say(ctx, s, c.t("wa.named.rider_state", "ref", ref, "name", whatsapp.SafeText(x.Rider), "state", c.t("wa.dispatch.state."+x.Status)))
		}
		args = append(args, "name", whatsapp.SafeText(x.Rider))
	case "noshow":
		if o.Kind != "booking" || o.StartsAt == nil {
			return c.say(ctx, s, c.t("wa.booking.not_found", "ref", ref))
		}
		if o.Status != "accepted" && o.Status != "paid" {
			return no()
		}
		if o.StartsAt.After(time.Now()) {
			return c.say(ctx, s, c.t("wa.named.not_yet", "ref", ref, "when", storefront.When(*o.StartsAt)))
		}
		args = append(args, "service", whatsapp.SafeText(o.ServiceName), "when", storefront.When(*o.StartsAt))
	}
	return s.shopAsk(ctx, c, &chatShop{Action: step, Reference: ref}, c.t("wa.named.confirm_"+step, args...))
}

// shopOrderStep takes a step, once Yes is said to it.
func (s *Server) shopOrderStep(ctx context.Context, c *chat, step, ref string) error {
	o, ok, err := s.shopGetOrder(ctx, c, ref)
	if !ok || err != nil {
		return err
	}
	r, err := chatRequest(ctx, c)
	if err != nil {
		return err
	}
	why := ""
	switch step {
	case "accept", "decline":
		why = s.batchOne(r, c.p, ref, step, "")
	case "cancel":
		why = s.subCall(r, s.cancelStorefrontOrder, map[string]string{"reference": ref}, map[string]any{})
	case "got":
		x, held, err := s.heldBy(ctx, c, o)
		if err != nil {
			return err
		}
		if !held {
			c.refused = true
			return c.say(ctx, s, c.t("wa.named.no_rider", "ref", ref))
		}
		if why, err = s.pressFor(ctx, c, x, dispatch.PickedUp); err != nil {
			return err
		}
	case "noshow":
		if why, err = s.noShow(ctx, c, o); err != nil {
			return err
		}
	}
	if why != "" {
		c.refused = true
		return c.say(ctx, s, c.t("wa.named.not_done", "ref", ref, "why", why))
	}
	if step == "cancel" {
		// Paid already: its money is due back, said with how.
		if now, ok, err := s.shopGetOrder(ctx, c, ref); err != nil {
			return err
		} else if ok && now.Status == "refund_due" {
			return c.say(ctx, s, c.t("wa.named.done_cancel_refund", "ref", ref, "paid", storefront.FormatNaira(now.RefundKobo())))
		}
	}
	return c.say(ctx, s, c.t("wa.named.done_"+step, "ref", ref))
}

// noShow marks a booking's customer as not come: by its workflow's own
// question when that is open ("Did they come?"), else on the booking, whose
// workflow then has nothing left to ask.
func (s *Server) noShow(ctx context.Context, c *chat, o storefront.Order) (string, error) {
	if o.RunID != nil && s.approvalOpen(ctx, c.tenant.ID, *o.RunID, "outcome") {
		r, err := chatRequest(ctx, c)
		if err != nil {
			return "", err
		}
		return s.subCall(r, s.decide, map[string]string{"run": o.RunID.String(), "step": "outcome"}, map[string]any{"decision": "rejected"}), nil
	}
	if _, err := s.Orders.Decide(ctx, c.tenant.ID, o.Reference, "no_show", "", c.p.Actor()); err != nil {
		if errors.Is(err, storefront.ErrDecision) {
			return batchWhy(err), nil
		}
		return "", err
	}
	if o.RunID != nil && s.Orders.Cancel != nil {
		if err := s.Orders.Cancel(ctx, runtime.RunRef{ID: *o.RunID, TenantID: c.tenant.ID}, "storefront", false); err != nil {
			s.Logger.Warn("chat: stopping a missed booking's workflow", "reference", o.Reference, "err", err)
		}
	}
	return "", chatTx(ctx, s, c, func(tx pgx.Tx) error {
		return waAudit(ctx, tx, c.ch.Name(), c.p, "storefront.no_show", o.Reference, nil)
	})
}

// heldBy is the delivery an order is on, not done yet; false for one with
// no rider.
func (s *Server) heldBy(ctx context.Context, c *chat, o storefront.Order) (dispatch.Delivery, bool, error) {
	var x dispatch.Delivery
	if !s.Dispatch.Ready() || !isOrder(o) {
		return x, false, nil
	}
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		x, err = s.Dispatch.HeldTx(ctx, tx, c.tenant.ID, o.ID)
		return err
	})
	if errors.Is(err, dispatch.ErrNoDelivery) {
		return x, false, nil
	}
	return x, err == nil && x.Status != "delivered", err
}

// notDelivered is why an order with a rider can't be marked delivered yet;
// "" when it can.
func (s *Server) notDelivered(c *chat, o storefront.Order, x dispatch.Delivery) string {
	switch {
	case x.Status == "offered" || x.Status == "accepted":
		return c.t("wa.named.rider_state", "ref", o.Reference, "name", whatsapp.SafeText(x.Rider), "state", c.t("wa.dispatch.state."+x.Status))
	case o.Payment == "on_delivery" && o.PaidAt == nil:
		return c.t("wa.named.unpaid", "ref", o.Reference)
	}
	return ""
}

// shopDelivered marks an order its rider has as delivered, told by the
// business: the rider's own step, taken for them.
func (s *Server) shopDelivered(ctx context.Context, c *chat, o storefront.Order, x dispatch.Delivery) error {
	if why := s.notDelivered(c, o, x); why != "" {
		c.refused = true
		return c.say(ctx, s, why)
	}
	why, err := s.pressFor(ctx, c, x, dispatch.Delivered)
	if err != nil {
		return err
	}
	if why != "" {
		c.refused = true
		return c.say(ctx, s, c.t("wa.named.not_done", "ref", o.Reference, "why", why))
	}
	return c.say(ctx, s, c.t("wa.shop.completed", "ref", o.Reference))
}

// pressFor takes a rider's step for them, as the business tells it; why it
// could not be.
func (s *Server) pressFor(ctx context.Context, c *chat, x dispatch.Delivery, step string) (string, error) {
	_, err := s.Dispatch.Press(ctx, c.tenant.ID, x.ID, step)
	if errors.Is(err, dispatch.ErrMove) || errors.Is(err, dispatch.ErrNoDelivery) || errors.Is(err, storefront.ErrDecision) {
		return batchWhy(storefront.ErrDecision), nil
	}
	if err != nil {
		return "", err
	}
	return "", chatTx(ctx, s, c, func(tx pgx.Tx) error {
		return waAudit(ctx, tx, c.ch.Name(), c.p, "dispatch.told_by_business", x.Reference, map[string]any{"step": step, "rider": x.RiderID})
	})
}

// waOrdersOf answers "how many orders did we get this week?": how many, how
// many still open, what they come to, and the newest.
func (s *Server) waOrdersOf(ctx context.Context, c *chat, period string) error {
	var n storefront.OrdersCount
	var list []storefront.Order
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		mine, err := myPlacesTx(ctx, tx, c.p)
		if err != nil {
			return err
		}
		from, to := time.Time{}, time.Time{}
		if period != "open" {
			from, to = spendingSpan(period, time.Now())
		}
		n, list, err = s.Orders.OrdersBetween(ctx, tx, c.tenant.ID, from, to, mine, shopOrdersShown)
		return err
	}); err != nil {
		return err
	}
	if period == "open" && n.N == 0 {
		return c.say(ctx, s, c.t("wa.shop.no_orders"))
	}
	key := "wa.named.orders"
	switch n.N {
	case 0:
		key += "_none"
	case 1:
		key += "_one"
	}
	if period == "open" {
		key += "_open"
	}
	when := ""
	if period != "open" {
		when = whenWords(c, period)
	}
	lines := []string{c.t(key, "when", when, "count", strconv.Itoa(n.N), "open", strconv.Itoa(n.Open), "total", storefront.FormatNaira(n.TotalKobo))}
	for _, o := range list {
		lines = append(lines, s.shopOrderLine(c, o))
	}
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

// waRidersFree answers "who is free to deliver?": those free now, else what
// each is on.
func (s *Server) waRidersFree(ctx context.Context, c *chat) error {
	list, err := s.ridersNamed(ctx, c, "")
	if err != nil {
		return err
	}
	if len(list) == 0 {
		return c.say(ctx, s, c.t("wa.riders.none"))
	}
	free := slices.DeleteFunc(slices.Clone(list), func(r riders.Rider) bool { return r.Presence.State != "free" })
	head := c.t("wa.named.riders_free")
	if len(free) == 0 {
		head, free = c.t("wa.named.riders_none_free"), list
	}
	lines := []string{head}
	for _, r := range free {
		lines = append(lines, riderLine(c, r))
	}
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

// ridersNamed are the active riders a name may be; all, for no name.
func (s *Server) ridersNamed(ctx context.Context, c *chat, name string) ([]riders.Rider, error) {
	if !c.p.Can(PermOrders) && !c.p.Can(PermStorefrontManage) {
		return nil, nil
	}
	var list []riders.Rider
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		list, err = s.Riders.ListTx(ctx, tx, c.tenant.ID, riders.Filter{ActiveOnly: true})
		return err
	}); err != nil || name == "" {
		return list, err
	}
	found, _ := namedRiders(list, name)
	return found, nil
}

// waRiderNow answers "where is Musa?": free, busy or off, and what is with
// them.
func (s *Server) waRiderNow(ctx context.Context, c *chat, list []riders.Rider) error {
	var out []dispatch.Delivery
	if s.Dispatch.Ready() {
		if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
			mine, err := myPlacesTx(ctx, tx, c.p)
			if err != nil {
				return err
			}
			if out, err = s.Dispatch.ListTx(ctx, tx, c.tenant.ID, dispatch.ListFilter{Open: true}); err != nil || mine == nil {
				return err
			}
			// Another place's order is not theirs to be told of.
			var seen []uuid.UUID
			rows, err := tx.Query(ctx, `SELECT id FROM storefront_orders WHERE tenant_id = $1 AND (place_id IS NULL OR place_id = ANY ($2))
				AND id = ANY ($3)`, c.tenant.ID, mine, orderIDs(out))
			if err != nil {
				return err
			}
			if seen, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil {
				return err
			}
			out = slices.DeleteFunc(out, func(x dispatch.Delivery) bool { return !slices.Contains(seen, x.OrderID) })
			return nil
		}); err != nil {
			return err
		}
	}
	var lines []string
	for _, r := range list[:min(len(list), namedAsked)] {
		lines = append(lines, riderLine(c, r))
		none := true
		for _, x := range out {
			if x.RiderID != r.ID {
				continue
			}
			none = false
			line := "   " + x.Reference
			if x.Zone != "" {
				line += ", " + whatsapp.SafeText(x.Zone)
			}
			line += ": " + c.t("wa.dispatch.state."+x.Status)
			if x.Late != "" {
				line += ", " + c.t("wa.dispatch.late_"+x.Late)
			}
			lines = append(lines, line)
		}
		if none && len(list) == 1 {
			lines = append(lines, c.t("wa.named.rider_nothing"))
		}
	}
	return c.say(ctx, s, strings.Join(lines, "\n"))
}

func orderIDs(list []dispatch.Delivery) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(list))
	for _, x := range list {
		out = append(out, x.OrderID)
	}
	return out
}
