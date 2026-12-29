package storefront

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
)

// The steps an order's customer hears of (a busy day of orders, phase 6:
// what the customer sees). In the Taskiem app (an order placed in their
// chat with the business) the order is one card that moves through the
// business's stages, so no step is a message of its own there but a
// pickup's "ready", which says where to go. Elsewhere
// (WhatsApp, SMS, email), where a message cannot change once sent, only
// the steps that matter are: accepted, paid, ready (for pickup: an order
// for delivery hears "on its way" next instead), on its way, delivered.
// A rider at the door asking to be paid is not a step: it is always sent.
const (
	StepAccepted  = "accepted"
	StepPaid      = "paid"
	StepReady     = "ready"
	StepOnTheWay  = "on_the_way"
	StepArrived   = "arrived"
	StepDelivered = "delivered"
)

// StepOfSay is the step a customer message (its catalogue name, without
// "customer.") tells of, for those that tell of one.
var StepOfSay = map[string]string{
	"order_confirmed_delivery": StepAccepted, "order_confirmed_pickup": StepAccepted,
	"order_paid_delivery": StepPaid, "order_paid_pickup": StepPaid, "chat_paid": StepPaid,
	"order_ready": StepReady, "order_on_way": StepOnTheWay, "delivery_on_way": StepOnTheWay,
	"delivery_arrived": StepArrived,
	"delivery_done":    StepDelivered, "delivery_done_rate": StepDelivered, "order_done_delivery": StepDelivered, "order_done_pickup": StepDelivered,
}

// OnCard reports whether ord's customer follows it on its card in the
// Taskiem app (an order they placed there), told by message of no step but
// a pickup being ready.
func OnCard(ord Order) bool { return ord.Kind == "app" }

// StepTold reports whether ord's customer is told of step by a message.
func StepTold(ord Order, step string) bool {
	if OnCard(ord) {
		// Ready to collect is theirs to act on: told, with where to go.
		return step == StepReady && ord.Fulfilment == "pickup"
	}
	switch step {
	case StepArrived:
		return false
	case StepReady:
		return ord.Fulfilment != "delivery"
	}
	return true
}

// NotifyStep tells reference's customer of step with text, when they are
// told of it by message at all (StepTold), under key (by default one per
// step and order, so a step told by two paths is told once).
func (o *Orders) NotifyStep(ctx context.Context, tenant uuid.UUID, reference, step, text, subject, key string) (map[string]any, error) {
	var ord Order
	if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		ord, err = o.GetOrder(ctx, tx, tenant, reference)
		return err
	}); err != nil {
		return nil, err
	}
	if !StepTold(ord, step) {
		return map[string]any{"reference": reference, "told": false, "why": "shown on the order's card"}, nil
	}
	if key == "" {
		key = "step:" + step + ":" + reference
	}
	out, err := o.NotifyCustomer(ctx, tenant, reference, text, subject, key)
	if step == StepReady {
		// Kept whether or not it could be sent: the business has said it
		// is ready, and is not asked to say so again.
		if merr := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE storefront_orders SET ready_told_at = now() WHERE tenant_id = $1 AND reference = $2 AND ready_told_at IS NULL`, tenant, reference)
			return err
		}); merr != nil && err == nil {
			return out, merr
		}
	}
	return out, err
}

// NotifySay tells reference's customer one of the catalogue's messages
// (customer.<say>, in the business's customer language): a step's only
// when it is told (NotifyStep), any other always.
func (o *Orders) NotifySay(ctx context.Context, tenant uuid.UUID, reference, say, key string, kv ...string) (map[string]any, error) {
	text := lang.Default().Text(o.CustomerLanguage(ctx, tenant), "customer."+strings.TrimPrefix(say, "customer."), kv...)
	if step, ok := StepOfSay[strings.TrimPrefix(say, "customer.")]; ok {
		return o.NotifyStep(ctx, tenant, reference, step, text, "", key)
	}
	return o.NotifyCustomer(ctx, tenant, reference, text, "", key)
}
