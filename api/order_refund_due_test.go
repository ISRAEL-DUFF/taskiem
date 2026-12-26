package api_test

import (
	"context"
	"testing"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// Money of a customer's waiting to go back with nobody having decided it
// reaches the business's people at once, opening the order.
func TestOrderRefundDueNotice(t *testing.T) {
	w := newPay5World(t)
	ctx := context.Background()
	ord := storefront.Order{Reference: "ORD-RD1", TotalKobo: 300000, PaidKobo: 100000, Customer: storefront.Customer{Name: "Tolu Ade"}}
	w.srv.OrderRefundDue(ctx, w.biz, ord, 0)
	got := w.one(t, `SELECT title || ' | ' || body || ' | ' || link FROM notifications WHERE tenant_id = $1 AND group_key = 'order:refund_due:ORD-RD1'`, w.biz)
	if want := "Send back ₦1,000 for ORD-RD1 | Tolu Ade paid ₦1,000 but not the whole order in time, so it closed. Send it back, then mark it refunded. | /storefront/orders/ORD-RD1"; got != want {
		t.Fatalf("lapsed:\n got %v\nwant %v", got, want)
	}
	// No name: the customer.
	ord.Reference, ord.Customer.Name = "ORD-RD2", ""
	w.srv.OrderRefundDue(ctx, w.biz, ord, 0)
	if got := w.one(t, `SELECT body FROM notifications WHERE tenant_id = $1 AND group_key = 'order:refund_due:ORD-RD2'`, w.biz); got != "The customer paid ₦1,000 but not the whole order in time, so it closed. Send it back, then mark it refunded." {
		t.Fatalf("no name: %v", got)
	}
	// A share paid after the order closed.
	w.srv.OrderRefundDue(ctx, w.biz, ord, 200000)
	if got := w.one(t, `SELECT title || ' | ' || body FROM notifications WHERE tenant_id = $1 AND group_key = 'order:late_share:ORD-RD2:200000'`, w.biz); got != "Send back ₦2,000 for ORD-RD2 | A share of ₦2,000 was paid after ORD-RD2 closed, so it could not count. Send it back to whoever paid it; the money log has the payment." {
		t.Fatalf("late share: %v", got)
	}
}
