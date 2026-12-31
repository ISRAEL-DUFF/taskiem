package storefront

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// An order for delivery is finished (delivered) only once someone took it
// out: a rider who picked it up, or the business itself ("I'll deliver it
// myself", which puts it on the way with no rider). The same everywhere it
// can be said: the chat's card, the Orders tab, the order's page, the
// Approvals page, WhatsApp and Telegram.

// Why an order for delivery cannot be marked delivered yet.
const (
	// NeedsAccepting: nobody has accepted it.
	NeedsAccepting = "needs_accepting"
	// NeedsTaking: no rider has it, and the business has not said it is
	// delivering it itself.
	NeedsTaking = "needs_taking"
	// RiderAsked: a rider was asked and has not accepted it.
	RiderAsked = "rider_asked"
	// NotPickedUp: a rider has it and has not picked it up.
	NotPickedUp = "not_picked_up"
	// StillFull: the class a waiting order wants a place in is full.
	StillFull = "still_full"
)

// NotOutError refuses to finish an order for delivery nobody has taken
// out. It is an ErrDecision.
type NotOutError struct {
	Reference string
	// Why is NeedsAccepting, NeedsTaking, RiderAsked or NotPickedUp; Rider their name,
	// when the caller knows it (names are kept sealed).
	Why   string
	Rider string
}

// Words is the refusal as a person reads it.
func (e *NotOutError) Words() string {
	who := e.Rider
	if who == "" {
		who = "The rider"
	}
	switch e.Why {
	case NeedsAccepting:
		return "Accept it first."
	case RiderAsked:
		return who + " has been asked to take it and has not accepted yet."
	case NotPickedUp:
		return who + " has not picked it up yet."
	case StillFull:
		return "That class is still full. This request stays here: approve it when a place is free."
	}
	return "Give it to a rider first, or say you will deliver it yourself."
}

func (e *NotOutError) Error() string {
	if e.Why == StillFull {
		return e.Words()
	}
	return e.Reference + " is not delivered yet: " + e.Words()
}

// Is makes it one of the refusals a decision gives.
func (e *NotOutError) Is(target error) bool { return target == ErrDecision }

// takenOutKinds are the orders the rule is for: those the business
// delivers from its page, its chats or the Taskiem app. A linked
// business's order (trade) has steps of its own.
var takenOutKinds = map[string]bool{"order": true, "app": true, "chat": true}

// TakenOut reports whether an order goes out for delivery by a rider or
// the business itself, before it can be delivered.
func TakenOut(o Order) bool { return takenOutKinds[o.Kind] && o.Fulfilment == "delivery" }

// CanFinishTx refuses, with a NotOutError, an order nobody accepted, and
// one for delivery nobody took out yet.
func CanFinishTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ord Order) error {
	if takenOutKinds[ord.Kind] && ord.Status == "received" {
		return &NotOutError{Reference: ord.Reference, Why: NeedsAccepting}
	}
	if !TakenOut(ord) || ord.Status == "completed" {
		return nil
	}
	var status string
	err := tx.QueryRow(ctx, `SELECT status FROM deliveries WHERE tenant_id = $1 AND order_id = $2
		AND status IN ('offered', 'accepted', 'picked_up', 'arrived', 'delivered') ORDER BY offered_at DESC LIMIT 1`, tenant, ord.ID).Scan(&status)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		if ord.Stage == "on_the_way" {
			return nil // out with the business itself
		}
		return &NotOutError{Reference: ord.Reference, Why: NeedsTaking}
	case err != nil:
		return fmt.Errorf("storefront: reading %s's delivery: %w", ord.Reference, err)
	}
	switch status {
	case "offered":
		return &NotOutError{Reference: ord.Reference, Why: RiderAsked}
	case "accepted":
		return &NotOutError{Reference: ord.Reference, Why: NotPickedUp}
	}
	return nil
}

// ownDelivery reports whether actor finishes an order by the delivery
// itself: a rider's tap, or a workflow the business drew (its approval was
// held to the rule already).
func ownDelivery(actor string) bool {
	return strings.HasPrefix(actor, "rider:") || strings.HasPrefix(actor, "workflow:")
}
