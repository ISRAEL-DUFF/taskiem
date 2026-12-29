package api

// A busy day of orders, phase 6: what the customer sees
// (docs/spec/busy-day.md). An order placed in a person's chat with a
// business is one card there that moves through the business's stages,
// never a new message per step (storefront.StepTold): each time the chat
// is read the card is given the order as it is now (liveOrderCardsTx):
// its steps with the business's names for them and when each was reached
// (Accepted · Preparing · Ready · On the way · Delivered), where it is now
// in words ("Ready for pickup at Lekki", "Waiting for a rider", "On the
// way with Bayo"), what was taken off it ("Parfait was sold out, ₦3,000
// refunded"), how long the place's orders usually take to be ready when
// it shows that (off unless turned on, per place), and, once it is
// delivered, its rating or Rate your order. The business sees the same
// card in the same chat.

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/orderqueue"
	"github.com/israel-duff/taskiem/engine/pii"
)

// orderCardLive is an order card's order as it is now. Never kept.
type orderCardLive struct {
	// Stage is the order's stage (orderqueue.Stages), Name what the
	// business calls it, Line where it is in words.
	Stage string `json:"stage"`
	Name  string `json:"name"`
	Line  string `json:"line,omitempty"`
	// Steps are the business's steps for this order, in order; none once
	// it was declined or cancelled.
	Steps []orderCardStep `json:"steps,omitempty"`
	// Rider is the first name of the rider taking it.
	Rider string `json:"rider,omitempty"`
	// RiderPhone is the rider's number, to the customer, while the rider
	// has it.
	RiderPhone string `json:"rider_phone,omitempty"`
	// Removed are the items taken off it, with what went back.
	Removed []orderCardRemoved `json:"removed,omitempty"`
	// UsualMinutes is how long its place's orders usually take to be ready,
	// while it is being made, where the place shows that.
	UsualMinutes int `json:"usual_minutes,omitempty"`
	// CanRate (the person's side): delivered and theirs to rate now;
	// Rated once they have, Stars their stars for the business (0 when
	// they rated only its items).
	CanRate bool `json:"can_rate,omitempty"`
	Rated   bool `json:"rated,omitempty"`
	Stars   int  `json:"stars,omitempty"`
	// PickupFrom is where a pickup is collected, until it is: its name,
	// address and opening hours; none when the business has said no
	// address.
	PickupFrom *pickupPlace `json:"pickup_from,omitempty"`
}

// orderCardStep is one step of an order's way.
type orderCardStep struct {
	Stage string     `json:"stage"`
	Name  string     `json:"name"`
	Done  bool       `json:"done"`
	Now   bool       `json:"now,omitempty"`
	At    *time.Time `json:"at,omitempty"`
}

// orderCardRemoved is an item taken off an order.
type orderCardRemoved struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
	// RefundKobo is what goes back for it; Refunded once it has.
	RefundKobo int64 `json:"refund_kobo,omitempty"`
	Refunded   bool  `json:"refunded,omitempty"`
}

// usualWaitDays is how far back a place's usual time is worked out, and
// usualWaitLeast how many orders it needs to say anything.
const (
	usualWaitDays  = 30
	usualWaitLeast = 5
)

// liveOrderCardsTx gives each order card its order's way as it is now.
func (s *Server) liveOrderCardsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, cards []*customerCard, person bool) error {
	var refs []string
	for _, c := range cards {
		if c != nil && c.Type == "order" && c.Reference != "" {
			refs = append(refs, c.Reference)
		}
	}
	if len(refs) == 0 {
		return nil
	}
	type row struct {
		id                  uuid.UUID
		stage, status, kind string
		fulfilment          string
		place               uuid.UUID
		decided, completed  *time.Time
		showWait            bool
	}
	rows, err := tx.Query(ctx, `SELECT o.id, o.reference, o.stage, o.status, o.kind, COALESCE(o.fulfilment, ''), o.place_id, o.decided_at, o.completed_at,
		COALESCE(b.show_wait, false)
		FROM storefront_orders o LEFT JOIN business_places b ON b.tenant_id = o.tenant_id AND b.id = o.place_id
		WHERE o.tenant_id = $1 AND o.reference = ANY ($2)`, tenant, refs)
	if err != nil {
		return err
	}
	byRef := map[string]row{}
	var ids []uuid.UUID
	for rows.Next() {
		var x row
		var ref string
		if err := rows.Scan(&x.id, &ref, &x.stage, &x.status, &x.kind, &x.fulfilment, &x.place, &x.decided, &x.completed, &x.showWait); err != nil {
			rows.Close()
			return err
		}
		byRef[ref] = x
		ids = append(ids, x.id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	set, err := orderqueue.SettingsTx(ctx, tx, tenant)
	if err != nil {
		return err
	}
	var places int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM business_places WHERE tenant_id = $1 AND retired_at IS NULL`, tenant).Scan(&places); err != nil {
		return err
	}
	shown, err := placesShownTx(ctx, tx, tenant)
	if err != nil {
		return err
	}
	// When each order first reached each stage.
	reached := map[uuid.UUID]map[string]time.Time{}
	st, err := tx.Query(ctx, `SELECT order_id, stage, min(at) FROM storefront_order_stages WHERE tenant_id = $1 AND order_id = ANY ($2) GROUP BY 1, 2`, tenant, ids)
	if err != nil {
		return err
	}
	for st.Next() {
		var id uuid.UUID
		var stage string
		var at time.Time
		if err := st.Scan(&id, &stage, &at); err != nil {
			st.Close()
			return err
		}
		if reached[id] == nil {
			reached[id] = map[string]time.Time{}
		}
		reached[id][stage] = at
	}
	st.Close()
	if err := st.Err(); err != nil {
		return err
	}
	// What was taken off, and what went back for it.
	removed := map[uuid.UUID][]orderCardRemoved{}
	rm, err := tx.Query(ctx, `SELECT x.order_id, x.name, x.quantity, COALESCE(r.amount_kobo, 0), COALESCE(r.status = 'refunded', false)
		FROM order_item_removals x LEFT JOIN order_part_refunds r ON r.order_id = x.order_id AND r.product_id = x.product_id
		WHERE x.tenant_id = $1 AND x.order_id = ANY ($2) ORDER BY x.created_at`, tenant, ids)
	if err != nil {
		return err
	}
	for rm.Next() {
		var id uuid.UUID
		var x orderCardRemoved
		if err := rm.Scan(&id, &x.Name, &x.Quantity, &x.RefundKobo, &x.Refunded); err != nil {
			rm.Close()
			return err
		}
		removed[id] = append(removed[id], x)
	}
	rm.Close()
	if err := rm.Err(); err != nil {
		return err
	}
	// Ratings, on the person's side.
	stars := map[uuid.UUID]int{}
	if person {
		rt, err := tx.Query(ctx, `SELECT order_id, COALESCE(business_stars, 0) FROM order_ratings WHERE tenant_id = $1 AND order_id = ANY ($2)`, tenant, ids)
		if err != nil {
			return err
		}
		for rt.Next() {
			var id uuid.UUID
			var n int
			if err := rt.Scan(&id, &n); err != nil {
				rt.Close()
				return err
			}
			stars[id] = n
		}
		rt.Close()
		if err := rt.Err(); err != nil {
			return err
		}
	}
	usual := map[uuid.UUID]int{}
	for _, c := range cards {
		if c == nil || c.Type != "order" {
			continue
		}
		x, ok := byRef[c.Reference]
		if !ok {
			continue
		}
		n, rated := stars[x.id]
		live := &orderCardLive{Stage: x.stage, Name: set.Name(set.Shown(x.stage)), Removed: removed[x.id], Rated: rated, Stars: n}
		switch x.stage {
		case orderqueue.Cancelled:
			live.Name = cancelledName(x.status)
		case orderqueue.Done:
			live.Name = doneName(x.fulfilment)
		case orderqueue.ToAccept:
			if person {
				live.Name = "Waiting for them to accept"
			}
		}
		if x.stage != orderqueue.Cancelled {
			live.Steps = orderSteps(set, x.stage, x.fulfilment, x.decided, reached[x.id])
		}
		var rider string
		if s.Dispatch != nil && x.fulfilment == "delivery" && (x.stage == orderqueue.Ready || x.stage == orderqueue.OnTheWay) {
			d, err := s.Dispatch.HeldTx(ctx, tx, tenant, x.id)
			switch {
			case errors.Is(err, pgx.ErrNoRows):
			case err != nil:
				return err
			case d.Status != "offered":
				// A rider's name erased or empty: no name, never a failed read.
				if f := strings.Fields(d.Rider); len(f) > 0 && d.Rider != pii.Erased {
					rider = f[0]
				}
				// The customer can call the rider on the way, as the message
				// on its way told them before the card did (phase 6).
				if person && d.RiderPhone != "" && d.RiderPhone != pii.Erased {
					live.RiderPhone = d.RiderPhone
				}
			}
		}
		live.Rider = rider
		at, _ := shownAt(shown, x.place)
		live.Line = orderWhereLine(x.stage, x.fulfilment, rider, at.Name, places > 1)
		if x.fulfilment == "pickup" && at.Address != "" && x.stage != orderqueue.Done && x.stage != orderqueue.Cancelled {
			live.PickupFrom = &at.pickupPlace
		}
		if x.showWait && (x.stage == orderqueue.ToAccept || x.stage == orderqueue.Awaiting || x.stage == orderqueue.Working || x.stage == orderqueue.Working2) {
			m, seen := usual[x.place]
			if !seen {
				if m, err = usualMinutesTx(ctx, tx, tenant, x.place); err != nil {
					return err
				}
				usual[x.place] = m
			}
			live.UsualMinutes = m
		}
		if person && x.status == "completed" && !rated && x.completed != nil &&
			time.Since(*x.completed) <= ratingDays*24*time.Hour && (x.kind == "order" || x.kind == "app" || x.kind == "chat") {
			live.CanRate = true
		}
		c.Order = live
	}
	return nil
}

// orderSteps are an order's steps through the stages the business uses:
// accepted, its working steps, ready, on the way (delivery only), and
// delivered or collected; each done once the order is at or past it, with
// when it got there.
func orderSteps(set orderqueue.Settings, stage, fulfilment string, decided *time.Time, reached map[string]time.Time) []orderCardStep {
	type step struct{ stage, name string }
	steps := []step{{orderqueue.Awaiting, "Accepted"}}
	for _, st := range set.Used() {
		switch st {
		case orderqueue.Working, orderqueue.Working2, orderqueue.Ready:
			steps = append(steps, step{st, set.Name(st)})
		case orderqueue.OnTheWay:
			if fulfilment == "delivery" {
				steps = append(steps, step{st, set.Name(st)})
			}
		}
	}
	steps = append(steps, step{orderqueue.Done, doneName(fulfilment)})
	rank := func(st string) int {
		for i, x := range orderqueue.Stages {
			if x == st {
				return i
			}
		}
		return -1
	}
	now := rank(stage)
	out := make([]orderCardStep, 0, len(steps))
	current := -1
	for i, st := range steps {
		r := rank(st.stage)
		x := orderCardStep{Stage: st.stage, Name: st.name, Done: stage != orderqueue.ToAccept && now >= r}
		if st.stage == orderqueue.Awaiting {
			// Accepted: once someone (or the place by itself) accepted it.
			// Waiting to be paid at checkout, or for the customer to agree a
			// changed price, is not accepted yet.
			x.Done = stage != orderqueue.ToAccept && (decided != nil || now > rank(orderqueue.Awaiting))
			if decided != nil {
				t := *decided
				x.At = &t
			}
		} else if at, ok := reached[st.stage]; ok && x.Done {
			x.At = &at
		}
		if x.Done {
			current = i
		}
		out = append(out, x)
	}
	if current >= 0 {
		out[current].Now = true
	}
	return out
}

// doneName is what a done order is to its customer.
func doneName(fulfilment string) string {
	if fulfilment == "delivery" {
		return "Delivered"
	}
	return "Collected"
}

// cancelledName is what an order that did not go ahead is to its customer.
func cancelledName(status string) string {
	switch status {
	case "declined":
		return "Declined"
	case "expired":
		return "Not paid in time"
	case "refund_due", "refunded":
		return "Cancelled and refunded"
	}
	return "Cancelled"
}

// orderWhereLine is where an order is, in words, where its stage's name does
// not say it all: ready for pickup (at a place, where there are several),
// waiting for a rider, on its way with one.
func orderWhereLine(stage, fulfilment, rider, place string, places bool) string {
	switch stage {
	case orderqueue.Ready:
		if fulfilment == "delivery" {
			if rider != "" {
				return "Ready. " + rider + " is taking it to you"
			}
			return "Ready. Waiting for a rider"
		}
		if places && place != "" {
			return "Ready for pickup at " + place
		}
		return "Ready for pickup"
	case orderqueue.OnTheWay:
		if rider != "" {
			return "On the way with " + rider
		}
		return "On the way to you"
	}
	return ""
}

// usualMinutesTx is how long a place's orders usually take from being
// placed to being ready (the middle of its last usualWaitDays days'
// orders), rounded to five minutes; 0 with fewer than usualWaitLeast.
func usualMinutesTx(ctx context.Context, tx pgx.Tx, tenant, place uuid.UUID) (int, error) {
	var n int
	var mid *float64
	err := tx.QueryRow(ctx, `SELECT count(*), percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM s.at - o.created_at) / 60)
		FROM storefront_order_stages s JOIN storefront_orders o ON o.id = s.order_id
		WHERE s.tenant_id = $1 AND s.place_id = $2 AND s.stage = 'ready' AND s.at > now() - make_interval(days => $3)
		  AND s.at > o.created_at`, tenant, place, usualWaitDays).Scan(&n, &mid)
	if err != nil || n < usualWaitLeast || mid == nil {
		return 0, err
	}
	return max(5, int(math.Round(*mid/5))*5), nil
}
