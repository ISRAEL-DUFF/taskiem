package storefront

import (
	"context"
	"fmt"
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
// step and order, so a step told by two paths is told once; an order that
// goes out again, after a rider took it and did not deliver it, is on its
// way again, and that is told once for each trip).
func (o *Orders) NotifyStep(ctx context.Context, tenant uuid.UUID, reference, step, text, subject, key string) (map[string]any, error) {
	var ord Order
	if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		ord, err = o.GetOrder(ctx, tx, tenant, reference)
		return err
	}); err != nil {
		return nil, err
	}
	told := StepTold(ord, step)
	// Ready, or on its way: the rest after a deposit is asked for with it.
	if step == StepReady || step == StepOnTheWay {
		if ask := o.askRest(ctx, tenant, ord); ask != "" && told {
			text += " " + ask
		} else if ask != "" && !OnCard(ord) {
			// For delivery, "ready" is told by "on its way" next: what is
			// left to pay is asked now, before it leaves.
			if _, err := o.NotifyCustomer(ctx, tenant, reference, lang.Default().Text(o.CustomerLanguage(ctx, tenant), "customer.order_ready_rest", "reference", reference)+" "+ask, "", "rest:"+reference); err != nil {
				o.log().Warn("storefront: asking a customer for the rest", "reference", reference, "err", err)
			}
		}
	}
	if !told {
		return map[string]any{"reference": reference, "told": false, "why": "shown on the order's card"}, nil
	}
	if key == "" {
		key = "step:" + step + ":" + reference
		if step == StepOnTheWay {
			var before int
			if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
				return tx.QueryRow(ctx, `SELECT count(*) FROM deliveries WHERE tenant_id = $1 AND order_id = $2 AND picked_up_at IS NOT NULL AND status IN ('failed', 'released')`,
					tenant, ord.ID).Scan(&before)
			}); err != nil {
				return nil, err
			}
			if before > 0 {
				key = fmt.Sprintf("%s:%d", key, before+1)
			}
		}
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

// askRest is what a customer is told of the rest after their deposit, with
// where to pay it: the order's next payment (stepLink), or, with no way to
// take it online, that it is paid as they get the order. "" when nothing
// is left, or it was invoiced for.
func (o *Orders) askRest(ctx context.Context, tenant uuid.UUID, ord Order) string {
	asked := ord.PayToKobo != nil && ord.Matchable() && (ord.Kind == "order" || ord.Kind == "chat")
	if !asked && !ord.RestOwed() || ord.Kind == "booking" {
		return ""
	}
	l := o.CustomerLanguage(ctx, tenant)
	var connection string
	takes, invoiced := true, false
	if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT options->>'connection' FROM storefront_actions WHERE id = $2), ''),
			EXISTS (SELECT 1 FROM customer_invoices WHERE tenant_id = $1 AND order_id = $3 AND voided_at IS NULL AND status NOT IN ('draft', 'void'))`,
			tenant, ord.action, ord.ID).Scan(&connection, &invoiced); err != nil || o.TakesMoney == nil {
			return err
		}
		var err error
		takes, err = o.TakesMoney(ctx, tx, connection)
		return err
	}); err != nil {
		o.log().Warn("storefront: how the rest of an order is paid", "reference", ord.Reference, "err", err)
		takes = false
	}
	if invoiced {
		return ""
	}
	left := FormatNaira(ord.AskedKobo())
	if takes && ord.Kind == "order" {
		link, err := o.PaymentLink(ctx, tenant, ord.Reference, 0)
		if url, _ := link["url"].(string); err == nil && url != "" {
			return lang.Default().Text(l, "customer.order_rest_pay", "left", left, "url", url)
		}
		o.log().Warn("storefront: a payment link for the rest of an order", "reference", ord.Reference, "err", err)
	}
	if ord.Fulfilment == "delivery" {
		return lang.Default().Text(l, "customer.order_rest_delivery", "left", left)
	}
	return lang.Default().Text(l, "customer.order_rest_pickup", "left", left)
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

// RefundWords is what an order that is refund_due gives back to its
// customer ("₦500"), "" when it gives none.
func (o *Orders) RefundWords(ctx context.Context, tenant uuid.UUID, reference string) (string, error) {
	var ord Order
	if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		ord, err = o.GetOrder(ctx, tx, tenant, reference)
		return err
	}); err != nil {
		return "", err
	}
	if ord.Status != "refund_due" {
		return "", nil
	}
	return FormatNaira(ord.RefundKobo()), nil
}

// NoWayToPayTx reports whether an accepted order's customer is to pay now
// and cannot be asked to: their form takes payment once an order is
// accepted, and the business has no way to take it (PaymentLink refuses).
func (o *Orders) NoWayToPayTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string) (bool, error) {
	if o.TakesMoney == nil {
		return false, nil
	}
	ord, err := o.GetOrder(ctx, tx, tenant, reference)
	if err != nil || ord.Kind != "order" || ord.Payment != "after_accept" || ord.PaidAt != nil {
		return false, err
	}
	var connection string
	if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT options->>'connection' FROM storefront_actions WHERE id = $1), '')`, ord.action).Scan(&connection); err != nil {
		return false, err
	}
	takes, err := o.TakesMoney(ctx, tx, connection)
	return !takes && err == nil, err
}

// SayOf is the message a step of an order's workflow means to send its
// customer (a name without "customer."), and what fills it: an order closed
// as the same one sent again is told as that, not as one the business
// cannot take. Anything else is say itself.
func (o *Orders) SayOf(ctx context.Context, tenant uuid.UUID, reference, say string) (string, []string, error) {
	if say != "order_cancelled" && say != "order_declined" {
		return say, nil, nil
	}
	var of string
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COALESCE((SELECT e.detail->>'of' FROM desk_orders d JOIN desk_events e ON e.tenant_id = d.tenant_id AND e.order_id = d.order_id AND e.kind = 'duplicate'
			WHERE d.tenant_id = $1 AND d.reference = $2 AND d.state = 'cancelled' AND d.reason = 'duplicate' ORDER BY e.at DESC LIMIT 1), '')`, tenant, reference).Scan(&of)
	})
	if err != nil || of == "" {
		return say, nil, err
	}
	return "order_duplicate", []string{"other", of}, nil
}
