package sales

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// From is what a business's sales by day are counted from.
type From struct{ Counter, Orders, Invoices bool }

// Everything a sale can come from.
var Everything = From{Counter: true, Orders: true, Invoices: true}

// Any reports whether anything is counted.
func (f From) Any() bool { return f.Counter || f.Orders || f.Invoices }

// DaySum is what one Lagos day came to.
type DaySum struct {
	Kobo int64
	// Orders and OrdersKobo are the part of it that is orders.
	Orders, OrdersKobo int64
}

// orderKindsSQL is the orders (o) counted as orders: bookings, hire and
// tickets are not.
const orderKindsSQL = `o.kind IN ('order', 'chat', 'app', 'trade')`

// AcceptedSQL is an order (o) that counts as a sale once decided.
const AcceptedSQL = orderKindsSQL + `
	AND o.status NOT IN ('declined', 'cancelled', 'expired', 'refunded', 'refund_due', 'proposed', 'changed', 'price_changed', 'received')
	-- One a business agreed to and the other has not paid yet.
	AND NOT (o.kind = 'trade' AND o.status = 'awaiting_payment')`

// ByDay is a business's sales from one time to another, by Lagos day
// (2006-01-02); a day with none is absent. The business's
// own briefing and Taskiem's totals (engine/totals) both read it.
//   - counter sales, unless undone;
//   - orders accepted that day (decided), from the page, a customer's
//     message or a linked business, unless declined, cancelled, lapsed or
//     refunded;
//   - invoices sent (or recorded) that day, but not a debt noted for a sale
//     (kind credit: the counter sale counts it), nor, when orders are
//     counted, one made for an order that was decided: the order says
//     whether it is a sale, and an order cancelled later leaves its invoice
//     behind.
func ByDay(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, f From) (map[string]DaySum, error) {
	rows, err := tx.Query(ctx, `
		SELECT to_char(at AT TIME ZONE 'Africa/Lagos', 'YYYY-MM-DD'), sum(kobo)::bigint,
		       count(*) FILTER (WHERE is_order), COALESCE(sum(kobo) FILTER (WHERE is_order), 0)::bigint
		  FROM (
			SELECT sold_at AS at, amount_kobo AS kobo, false AS is_order FROM stock_sales
			 WHERE $4 AND tenant_id = $1 AND sold_at >= $2 AND sold_at < $3 AND undone_at IS NULL
			UNION ALL
			SELECT decided_at, total_kobo, true FROM storefront_orders o
			 WHERE $5 AND tenant_id = $1 AND decided_at >= $2 AND decided_at < $3 AND `+AcceptedSQL+`
			UNION ALL
			SELECT COALESCE(sent_at, recorded_at), total_kobo, false FROM customer_invoices i
			 WHERE $6 AND tenant_id = $1 AND kind = 'invoice' AND status NOT IN ('draft', 'void')
			   AND COALESCE(sent_at, recorded_at) >= $2 AND COALESCE(sent_at, recorded_at) < $3
			   AND (created_key IS NULL OR created_key NOT LIKE 'link-order:%')
			   AND NOT ($5 AND i.order_id IS NOT NULL AND EXISTS (SELECT 1 FROM storefront_orders o
			            WHERE o.tenant_id = $1 AND o.id = i.order_id AND o.decided_at IS NOT NULL AND `+orderKindsSQL+`))) s
		 GROUP BY 1`, tenant, from, to, f.Counter, f.Orders, f.Invoices)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]DaySum{}
	for rows.Next() {
		var day string
		var d DaySum
		if err := rows.Scan(&day, &d.Kobo, &d.Orders, &d.OrdersKobo); err != nil {
			return nil, err
		}
		out[day] = d
	}
	return out, rows.Err()
}
