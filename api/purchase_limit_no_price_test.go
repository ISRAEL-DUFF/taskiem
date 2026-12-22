package api_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/stock"
)

// secondOwner is an admin of the buyer's business: a person who did not
// draft the order.
func (x *sellersItemWorld) secondOwner(t *testing.T) *client {
	t.Helper()
	return addMember(t, x.w.world, x.buyer, "bisi", "admin")
}

// draftNoPrice drafts, and does not send, an order of the buyer's linked
// item that names no price.
func (x *sellersItemWorld) draftNoPrice(t *testing.T, key string, quantity int) string {
	t.Helper()
	return x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
		"lines": []any{map[string]any{"item_id": x.gen, "quantity": quantity}}}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
}

// An order that names no price totals nothing, and is weighed against
// the buyer's purchase limit at the supplier's price the buyer is shown.
// Above the limit at that price, the person who drafted it does not send
// it alone: a second person does, and the seller's accept at that price
// then stands.
func TestOrderWithNoPriceIsWeighedAtThePriceShown(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	x.price(900000)
	drainLinked(t, x.w.world)
	x.buyer.must(200, "PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 100000}, "Idempotency-Key", "limit")

	po := x.draftNoPrice(t, "three", 3)
	code, out := x.buyer.do("POST", "/v1/stock/purchases/"+po+"/send", nil)
	if code != 409 || !strings.Contains(toJSON(out), "comes to ₦27,000") {
		t.Fatalf("the drafter sends an order of ₦27,000 at the price shown, with a limit of ₦1,000: %d %v", code, out)
	}
	other := x.secondOwner(t)
	ref := other.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, x.w.world)
	x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
	drainLinked(t, x.w.world)
	if o, p := x.order(t, ref), x.purchase(t, ref); o["status"] != "accepted" || p["status"] != "confirmed" || p["total_kobo"] != float64(2700000) {
		t.Fatalf("approved by a second person at the price shown, and accepted at it: seller's %v, buyer's %v at %v", o["status"], p["status"], p["total_kobo"])
	}
}

// A line that names no price and is shown none has no known price: the
// order may come to anything. With a limit set, the drafter does not
// send it alone.
func TestOrderWithNoKnownPriceNeedsASecondPersonUnderALimit(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	drainLinked(t, x.w.world)
	// By hand, an item of the buyer's own that is no item of the seller's.
	own := x.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Cement 50kg", "quantity": 0, "unit": "bag"},
		"Idempotency-Key", "cement")["item"].(map[string]any)["id"].(string)
	draft := func(key string) string {
		return x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
			"lines": []any{map[string]any{"item_id": own, "quantity": 100}}}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
	}
	// No limit: sent as before.
	x.buyer.must(200, "POST", "/v1/stock/purchases/"+draft("free")+"/send", nil)
	x.buyer.must(200, "PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 100000}, "Idempotency-Key", "limit")
	po := draft("limited")
	code, out := x.buyer.do("POST", "/v1/stock/purchases/"+po+"/send", nil)
	if code != 409 || !strings.Contains(toJSON(out), "names no price for Cement 50kg") {
		t.Fatalf("the drafter sends an order with no known price, with a limit set: %d %v", code, out)
	}
	x.secondOwner(t).must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)
}

// The buyer's rule goes with the order. Where an accept would take the
// order above the buyer's limit and above what it was approved at when
// sent, the accept is put to the buyer as the seller's change, and a
// person who did not draft the order takes it.
func TestAcceptAboveWhatTheBuyerApprovedIsPutToTheBuyer(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	x.seller.must(200, "PUT", "/v1/links/"+x.sellerLink+"/trade", map[string]any{"auto_accept": false})
	drainLinked(t, x.w.world)
	x.buyer.must(200, "PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 100000}, "Idempotency-Key", "limit")
	// 60 at the N20 shown: N1,200, above the limit, sent by a second person.
	po := x.draftNoPrice(t, "sixty", 60)
	other := x.secondOwner(t)
	ref := other.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, x.w.world)
	ctx := context.Background()
	var approved, to int64
	if err := x.w.env.DB.Admin.QueryRow(ctx, `SELECT p.approved_kobo, o.approved_to_kobo FROM purchase_orders p JOIN link_orders o ON o.source_id = p.id
		WHERE p.reference = $1`, ref).Scan(&approved, &to); err != nil || approved != 120000 || to != 120000 {
		t.Fatalf("approved at %d, accepted with no new step up to %d: %v", approved, to, err)
	}
	if o := x.order(t, ref); o["approved_to_kobo"] != nil {
		t.Errorf("the seller is shown the buyer's rule: %v", o["approved_to_kobo"])
	}
	// The order as the buyer sent it was approved at N1,200. Were it
	// approved at less, the same accept would be above it.
	if _, err := x.w.env.DB.Admin.Exec(ctx, `UPDATE link_orders SET approved_to_kobo = 100000 WHERE purchase_reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	if _, err := x.w.env.DB.Admin.Exec(ctx, `UPDATE purchase_orders SET approved_kobo = 0 WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	x.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", map[string]any{})
	drainLinked(t, x.w.world)
	if o, p := x.order(t, ref), x.purchase(t, ref); o["status"] != "changed" || p["status"] != "sent" {
		t.Fatalf("an accept above what the buyer approved: seller's %v, buyer's %v at %v", o["status"], p["status"], p["total_kobo"])
	}
	if code, out := x.acceptChange(t, ref); code != 409 || !strings.Contains(toJSON(out), "you drafted it") {
		t.Fatalf("the drafter takes the change alone: %d %v", code, out)
	}
	if code, out := other.do("POST", "/v1/stock/purchases/"+po+"/accept-change", nil); code != 200 {
		t.Fatalf("a second person takes the change: %d %v", code, out)
	}
}

// An order the seller drafted for the buyer has no drafter at the buyer:
// a person there confirms it. Above the buyer's limit only a person
// does, never a workflow or Taskiem itself.
func TestOrderTheSellerDraftedAboveTheBuyersLimitTakesAPerson(t *testing.T) {
	x := newSellersItemWorld(t, 1, true)
	drainLinked(t, x.w.world)
	x.buyer.must(200, "PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 100000}, "Idempotency-Key", "limit")
	place := func(quantity int) uuid.UUID {
		ref := x.seller.must(201, "POST", "/v1/trade-orders", map[string]any{"link": x.sellerLink,
			"lines": []any{map[string]any{"item": "Palm oil", "quantity": quantity, "price_kobo": 3000000}}})["order"].(map[string]any)["reference"].(string)
		drainLinked(t, x.w.world)
		return uuid.MustParse(x.purchase(t, ref)["id"].(string))
	}
	buyer := uuid.MustParse(tenantOf(t, x.buyer))
	confirm := func(po uuid.UUID, by links.Actor) error {
		return db.InTenantTx(context.Background(), x.w.env.DB.App, []uuid.UUID{buyer}, func(tx pgx.Tx) error {
			_, err := links.ConfirmProposedTx(context.Background(), tx, x.w.env.Vault, buyer, po, nil, by.Type+":"+by.ID, by)
			return err
		})
	}
	po := place(2) // N60,000, above the limit of N1,000
	for _, by := range []links.Actor{{Type: "system", ID: "workflow:" + uuid.NewString()}, {Type: "system", ID: "link-orders"}} {
		if err := confirm(po, by); !errors.Is(err, stock.ErrSecondApproval) {
			t.Errorf("%s:%s confirmed an order above the limit: %v", by.Type, by.ID, err)
		}
	}
	if p := x.buyer.must(200, "POST", "/v1/stock/purchases/"+po.String()+"/confirm-proposed", map[string]any{})["purchase"].(map[string]any); p["status"] != "confirmed" {
		t.Errorf("a person confirms it: %v", p["status"])
	}
	// Within the limit the rule asks nothing.
	x.buyer.must(200, "PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 10000000}, "Idempotency-Key", "higher")
	if err := confirm(place(2), links.Actor{Type: "system", ID: "link-orders"}); err != nil {
		t.Errorf("within the limit: %v", err)
	}
}
