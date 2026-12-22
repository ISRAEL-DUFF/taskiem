package api_test

import (
	"strings"
	"testing"

	linkconn "github.com/israel-duff/taskiem/connectors/link"
)

// cheaply is a world where the seller's list says ₦9,000 a sachet and
// the buyer's order by hand says 3 at ₦20, with nothing accepted by
// itself. It answers the order.
func cheaply(t *testing.T, x *sellersItemWorld) string {
	t.Helper()
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	x.price(900000)
	drainLinked(t, x.w.world)
	return x.byHand(t, "cheap", 3) // ₦60 proposed
}

// proposedOnly checks that the seller's accept of ref bound the buyer to
// nothing: the order is the seller's change at its price, and the
// buyer's purchase order is as the buyer sent it, with the change to
// take.
func proposedOnly(t *testing.T, x *sellersItemWorld, ref string) {
	t.Helper()
	o, p := x.order(t, ref), x.purchase(t, ref)
	if o["status"] != "changed" {
		t.Fatalf("the seller's order: %v at %v", o["status"], o["total_kobo"])
	}
	if p["status"] != "sent" || p["seller_status"] != "changed" || p["total_kobo"] != float64(6000) {
		t.Fatalf("the buyer's order: %v, %v, total %v", p["status"], p["seller_status"], p["total_kobo"])
	}
	ch, _ := p["change"].([]any)
	if len(ch) != 1 || ch[0].(map[string]any)["cost_kobo"] != float64(900000) {
		t.Fatalf("the change put to the buyer: %v", p["change"])
	}
}

// A person at the seller accepts an order at a price the buyer did not
// propose: the buyer is bound only once it takes the seller's price.
func TestPersonsAcceptAtAnotherPriceIsPutToTheBuyer(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	ref := cheaply(t, x)
	drainLinked(t, x.w.world)
	out := x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
	if out["order"].(map[string]any)["status"] != "changed" {
		t.Fatalf("the accept answered: %v", out["order"])
	}
	drainLinked(t, x.w.world)
	proposedOnly(t, x, ref)
	// The buyer takes it: accepted on both sides, at the seller's price.
	if st, body := x.acceptChange(t, ref); st != 200 {
		t.Fatalf("the buyer takes the seller's price: %d %v", st, body)
	}
	drainLinked(t, x.w.world)
	if o, p := x.order(t, ref), x.purchase(t, ref); o["status"] != "accepted" || o["total_kobo"] != float64(2700000) || p["status"] != "confirmed" || p["total_kobo"] != float64(2700000) {
		t.Errorf("taken: the seller's %v at %v, the buyer's %v at %v", o["status"], o["total_kobo"], p["status"], p["total_kobo"])
	}
}

// An order at the price the buyer proposed is accepted as before.
func TestPersonsAcceptAtTheProposedPriceAccepts(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	ref := x.byHand(t, "same", 3)
	drainLinked(t, x.w.world)
	x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
	drainLinked(t, x.w.world)
	if o, p := x.order(t, ref), x.purchase(t, ref); o["status"] != "accepted" || p["status"] != "confirmed" || p["total_kobo"] != float64(6000) {
		t.Errorf("the seller's %v, the buyer's %v at %v", o["status"], p["status"], p["total_kobo"])
	}
}

// A seller's run accepts an order at a price the buyer did not propose:
// the same. The buyer takes the run's change with the link not accepting
// by itself: that the workflow runs in prod stood in for the switch when
// the run answered.
func TestRunsAcceptAtAnotherPriceIsPutToTheBuyer(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	if err := x.w.env.Registry.Register(linkconn.New(x.w.srv)); err != nil {
		t.Fatal(err)
	}
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	drainLinked(t, x.w.world)
	publishFlow(t, x.seller, acceptsLinkedOrders)
	ref := cheaply(t, x)
	settleRuns(t, x.w)
	proposedOnly(t, x, ref)
	if st, body := x.acceptChange(t, ref); st != 200 {
		t.Fatalf("the buyer takes the run's change: %d %v", st, body)
	}
	drainLinked(t, x.w.world)
	if o, p := x.order(t, ref), x.purchase(t, ref); o["status"] != "accepted" || p["status"] != "confirmed" || p["total_kobo"] != float64(2700000) {
		t.Errorf("taken: the seller's %v, the buyer's %v at %v", o["status"], p["status"], p["total_kobo"])
	}
}

// The buyer's own purchase limit holds when it takes a seller's change:
// above the limit, and above what the order came to when it was sent,
// the person who drafted the order does not take it alone.
func TestBuyersLimitHoldsWhenItTakesAChange(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.buyer.must(200, "PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 100000}, "Idempotency-Key", "limit")
	ref := cheaply(t, x) // drafted and sent by the buyer's owner, ₦60
	drainLinked(t, x.w.world)
	x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
	drainLinked(t, x.w.world)
	proposedOnly(t, x, ref)
	st, body := x.acceptChange(t, ref)
	if st != 409 || !strings.Contains(toJSON(body), "above your limit of ₦1,000") {
		t.Fatalf("the drafter took ₦27,000 against a limit of ₦1,000: %d %v", st, body)
	}
	proposedOnly(t, x, ref)
	second := addMember(t, x.w.world, x.buyer, "bisi", "admin")
	po := x.purchase(t, ref)["id"].(string)
	if st, body := second.do("POST", "/v1/stock/purchases/"+po+"/accept-change", nil); st != 200 {
		t.Fatalf("a second person takes it: %d %v", st, body)
	}
	drainLinked(t, x.w.world)
	if o := x.order(t, ref); o["status"] != "accepted" {
		t.Errorf("after a second person took it: %v", o["status"])
	}
}
