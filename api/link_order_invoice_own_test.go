package api_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

// An order's invoice is the one Taskiem raises for it, at what the order
// was accepted at. An invoice the seller makes itself with a request key
// spelt as the order's own key is its own invoice and no more: the
// order's invoice, and the buyer's bill for the order, charge the order.
// The request key still makes that invoice once.
func TestOrdersInvoiceIsNotOneTheSellerMadeUnderItsKey(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false, "invoice_at": "accepted"})
	drainLinked(t, x.w.world)
	ref := x.noPrice(t, "np", 3) // 3 at the ₦20 shown: ₦60
	drainLinked(t, x.w.world)
	o := x.order(t, ref)
	key := "link-order:" + o["id"].(string)
	body := map[string]any{"customer": map[string]any{"name": "Ada's Kitchen", "key": "link:" + tenantOf(t, x.buyer)}, "amount_kobo": 900000000}
	made := x.seller.must(201, "POST", "/v1/invoices", body, "Idempotency-Key", key)
	if again := x.seller.must(201, "POST", "/v1/invoices", body, "Idempotency-Key", key); again["id"] != made["id"] {
		t.Fatalf("the same request key made a second invoice: %v and %v", made["id"], again["id"])
	}
	x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
	drainLinked(t, x.w.world)
	o = x.order(t, ref)
	if o["status"] != "accepted" || o["total_kobo"] != float64(6000) || o["invoice_id"] == nil {
		t.Fatalf("the order: %v at %v, invoice %v", o["status"], o["total_kobo"], o["invoice_id"])
	}
	if o["invoice_id"] == made["id"] {
		t.Fatalf("the order's invoice is the one the seller made itself, of ₦9,000,000")
	}
	inv := x.seller.must(200, "GET", "/v1/invoices/"+o["invoice_id"].(string), nil)["invoice"].(map[string]any)
	if inv["total_kobo"] != float64(6000) || inv["created_by"] != "system:link-orders" {
		t.Fatalf("the invoice of an order accepted at 6000 kobo: %v kobo, made by %v", inv["total_kobo"], inv["created_by"])
	}
}

// An invoice already standing under an order's own key that Taskiem did
// not raise for it (made before request keys were kept apart) is not
// taken as the order's: the right one is raised beside it.
func TestOrdersInvoiceIsRaisedBesideAnotherUnderItsKey(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false, "invoice_at": "accepted"})
	drainLinked(t, x.w.world)
	ref := x.noPrice(t, "np", 3)
	drainLinked(t, x.w.world)
	o := x.order(t, ref)
	made := x.seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Ada's Kitchen", "key": "link:" + tenantOf(t, x.buyer)},
		"amount_kobo": 900000000}, "Idempotency-Key", "older")
	if _, err := x.w.env.DB.Admin.Exec(context.Background(), `UPDATE customer_invoices SET created_key = $2 WHERE id = $1`,
		uuid.MustParse(made["id"].(string)), "link-order:"+o["id"].(string)); err != nil {
		t.Fatal(err)
	}
	x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
	drainLinked(t, x.w.world)
	o = x.order(t, ref)
	if o["invoice_id"] == nil || o["invoice_id"] == made["id"] {
		t.Fatalf("the order's invoice: %v (the seller's own is %v)", o["invoice_id"], made["id"])
	}
	if inv := x.seller.must(200, "GET", "/v1/invoices/"+o["invoice_id"].(string), nil)["invoice"].(map[string]any); inv["total_kobo"] != float64(6000) {
		t.Fatalf("the invoice of an order accepted at 6000 kobo charges %v", inv["total_kobo"])
	}
}
