package storefront

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// QueueQuery is one page of the business's order queue (the Orders tab,
// busy day phase 2; engine/orderqueue): every kind of order in one list,
// in stages, oldest waiting first.
type QueueQuery struct {
	// Stages are the stages listed (orderqueue's names). An open stage
	// lists every day's; done and cancelled only Day's.
	Stages []string
	Day    time.Time
	// Places: only these places' orders; nil, every place's.
	Places []uuid.UUID
	// Linked: only linked businesses' orders (true), only customers'
	// (false), or both (nil).
	Linked *bool
	// Payment: paid (paid in full or part), on_delivery, credit (a linked
	// business's, not paid), unpaid, or "" for any.
	Payment string
	// NeedsRider: only those for delivery ready to go with no rider asked
	// yet, nor out with the business itself (NeedsRiderSQL).
	NeedsRider bool
	// After is the last row of the page before: its time and id.
	AfterAt *time.Time
	AfterID *uuid.UUID
	Limit   int
}

// NeedsRiderSQL is whether an order of storefront_orders needs a rider: for
// delivery, accepted, its money settled, nobody asked or on the way, at a
// business with riders to ask.
const NeedsRiderSQL = `(storefront_orders.fulfilment = 'delivery' AND storefront_orders.status IN ('paid', 'accepted')
	AND storefront_orders.created_at > now() - interval '14 days'
	AND (storefront_orders.paid_at IS NOT NULL OR storefront_orders.payment IN ('none', 'on_delivery'))
	AND storefront_orders.stage <> 'on_the_way'
	AND EXISTS (SELECT 1 FROM riders x WHERE x.tenant_id = storefront_orders.tenant_id AND x.retired_at IS NULL AND x.active)
	AND NOT EXISTS (SELECT 1 FROM deliveries d WHERE d.tenant_id = storefront_orders.tenant_id AND d.order_id = storefront_orders.id
	                AND d.status IN ('offered', 'accepted', 'picked_up', 'arrived', 'delivered')))`

// QueueRow is an order as the queue lists it.
type QueueRow struct {
	Order
	// BuyerName: a linked business's order, the business that placed it.
	BuyerName string
}

// QueueTx is a page of the queue, with each order's customer opened.
func (o *Orders) QueueTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, q QueueQuery) ([]QueueRow, error) {
	if len(q.Stages) == 0 {
		return nil, nil
	}
	args := []any{tenant, q.Stages, q.Day}
	where := []string{`tenant_id = $1`, `stage = ANY ($2)`, `(stage NOT IN ('done', 'cancelled') OR business_day = $3)`,
		`kind NOT IN ('enquiry', 'callback')`, `NOT waitlist`}
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if q.Places != nil {
		where = append(where, `place_id = ANY (`+arg(q.Places)+`)`)
	}
	if q.Linked != nil {
		if *q.Linked {
			where = append(where, `kind = 'trade'`)
		} else {
			where = append(where, `kind <> 'trade'`)
		}
	}
	if q.NeedsRider {
		where = append(where, NeedsRiderSQL)
	}
	switch q.Payment {
	case "":
	case "paid":
		where = append(where, `(paid_at IS NOT NULL OR paid_kobo > 0 OR `+tradePaidSQL+`)`)
	case "on_delivery":
		where = append(where, `payment = 'on_delivery' AND paid_at IS NULL`)
	case "credit":
		where = append(where, `kind = 'trade' AND paid_at IS NULL AND paid_kobo = 0 AND NOT `+tradePayNowSQL)
	case "unpaid":
		where = append(where, `paid_at IS NULL AND paid_kobo = 0 AND payment <> 'on_delivery' AND (kind <> 'trade' OR `+tradePayNowSQL+` AND NOT `+tradePaidSQL+`)`)
	default:
		return nil, fmt.Errorf("%w: payment is paid, on_delivery, credit or unpaid", ErrDecision)
	}
	if q.AfterAt != nil && q.AfterID != nil {
		where = append(where, `(created_at, id) > (`+arg(*q.AfterAt)+`, `+arg(*q.AfterID)+`)`)
	}
	limit := q.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := tx.Query(ctx, `SELECT `+orderCols+`, COALESCE((SELECT lo.buyer_name FROM link_orders lo WHERE lo.order_id = storefront_orders.id), '')
		FROM storefront_orders WHERE `+strings.Join(where, " AND ")+fmt.Sprintf(` ORDER BY created_at, id LIMIT %d`, limit), args...)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (QueueRow, error) {
		var x QueueRow
		var err error
		x.Order, err = scanOrder(queueRow{r, &x.BuyerName})
		return x, err
	})
	if err != nil {
		return nil, err
	}
	for i := range list {
		if err := o.open(ctx, tx, tenant, &list[i].Order); err != nil {
			return nil, err
		}
	}
	return list, nil
}

// queueRow scans an order's columns and, after them, the buyer's name.
type queueRow struct {
	pgx.Row
	buyer *string
}

func (r queueRow) Scan(dest ...any) error { return r.Row.Scan(append(dest, r.buyer)...) }
