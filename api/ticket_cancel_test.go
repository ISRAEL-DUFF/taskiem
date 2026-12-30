package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// A paid ticket or class place is nobody's to accept, so it stays received
// until its day: the business cancels it from its page and from chat, and
// its money is due back. An order still to accept is declined instead.
func TestCancelPaidTicket(t *testing.T) {
	ctx := context.Background()
	w := ordersWorld(t)
	place := func(kind string) string {
		t.Helper()
		o := w.placeByPhone(t, w.biz, "+2348031140177", storefront.ChatPayTransfer, nil)
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET kind = $2, status = 'received', paid_at = now(), paid_kobo = total_kobo WHERE id = $1`, o.ID, kind); err != nil {
			t.Fatal(err)
		}
		return o.Reference
	}
	status := func(ref string) (s string) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM storefront_orders WHERE reference = $1`, ref).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	ref := place("tickets")
	if o := w.owner.must(200, "POST", "/v1/storefront/orders/"+ref+"/cancel", nil)["order"].(map[string]any); o["status"] != "refund_due" {
		t.Fatalf("cancelled: %v", o)
	}
	w.owner.must(409, "POST", "/v1/storefront/orders/"+ref+"/cancel", nil)
	order := place("order")
	if e := w.owner.must(409, "POST", "/v1/storefront/orders/"+order+"/cancel", nil); !strings.Contains(e["error"].(string), "decline it instead") {
		t.Fatalf("an order to accept: %v", e)
	}
	if status(order) != "received" {
		t.Fatal("an order to accept was cancelled")
	}
}
