package api_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
)

// changeUnmirrored writes a seller's change on its own side only: the
// step committed, the copy to the buyer still to come (the worker's).
func (x *sellersItemWorld) changeUnmirrored(t *testing.T, ref string, quantity, kobo int64) {
	t.Helper()
	seller := uuid.MustParse(tenantOf(t, x.seller))
	if err := db.InTenantTx(context.Background(), x.w.env.DB.App, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		_, _, err := links.DecideTx(context.Background(), tx, seller, ref, links.StepChange,
			links.StepIn{Lines: []links.OrderLine{{Item: "Sachet water", Quantity: quantity, PriceKobo: kobo}}}, links.Actor{Type: "user", ID: uuid.NewString()})
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// The buyer takes the seller's change it was shown, or none. A change
// the seller made after it, which has not reached the buyer's copy yet,
// is not taken in its place on either side; once it has reached the
// buyer, the older change's version takes nothing, and the new one's
// takes the new change at its own total on both sides.
func TestBuyerTakesOnlyTheChangeItSaw(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	drainLinked(t, x.w.world)
	ref := x.noPrice(t, "np", 3)
	drainLinked(t, x.w.world)
	x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/change", map[string]any{"lines": []any{map[string]any{"item": "Sachet water", "quantity": 3, "price_kobo": 1900}}})
	drainLinked(t, x.w.world)
	p := x.purchase(t, ref)
	first, _ := p["change_version"].(string)
	if first == "" {
		t.Fatalf("the buyer's order names no version of the change it shows: %v", p)
	}
	id := p["id"].(string)

	// 1,000 at ₦9,000, on the seller's side only.
	x.changeUnmirrored(t, ref, 1000, 900000)
	for name, body := range map[string]any{"no version sent": nil, "the version shown": map[string]any{"change_version": first}} {
		code, out := x.buyer.do("POST", "/v1/stock/purchases/"+id+"/accept-change", body)
		if code != 409 {
			t.Fatalf("%s: the buyer took a change it was not shown: %d %v", name, code, out)
		}
	}
	code, out := x.buyer.do("POST", "/v1/stock/purchases/"+id+"/counter", map[string]any{"prices": []int{1800}, "change_version": first})
	if code != 409 {
		t.Fatalf("the buyer countered a change it was not shown: %d %v", code, out)
	}
	if o, p := x.order(t, ref), x.purchase(t, ref); o["status"] != "changed" || p["status"] != "sent" || p["total_kobo"] != float64(0) {
		t.Fatalf("a refused accept moved the order: the seller's %v, the buyer's %v at %v", o["status"], p["status"], p["total_kobo"])
	}

	// The new change reaches the buyer, who is told of it.
	if _, err := x.w.srv.LinkMirrorTick(context.Background()); err != nil {
		t.Fatal(err)
	}
	x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/change", map[string]any{"lines": []any{map[string]any{"item": "Sachet water", "quantity": 1000, "price_kobo": 900000}}})
	drainLinked(t, x.w.world)
	p = x.purchase(t, ref)
	second, _ := p["change_version"].(string)
	if c := p["change"].([]any)[0].(map[string]any); second == "" || second == first || c["quantity"] != float64(1000) || c["cost_kobo"] != float64(900000) {
		t.Fatalf("the buyer's copy of the new change: version %q (was %q), %v", second, first, c)
	}
	if code, out := x.buyer.do("POST", "/v1/stock/purchases/"+id+"/accept-change", map[string]any{"change_version": first}); code != 409 {
		t.Fatalf("the older change's version took the new change: %d %v", code, out)
	}
	x.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/accept-change", map[string]any{"change_version": second})
	drainLinked(t, x.w.world)
	if o, p := x.order(t, ref), x.purchase(t, ref); o["status"] != "accepted" || o["total_kobo"] != float64(900000000) || p["status"] != "confirmed" || p["total_kobo"] != float64(900000000) {
		t.Fatalf("the change the buyer saw and took: the seller's %v at %v, the buyer's %v at %v", o["status"], o["total_kobo"], p["status"], p["total_kobo"])
	}
}
