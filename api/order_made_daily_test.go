package api_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/variants"
)

// submitBasket sends an order of lines for pickup from the page, as a
// customer does; its run starts.
func (w *dispatchWorld) submitBasket(t *testing.T, payment string, lines []storefront.Line) string {
	t.Helper()
	ctx := context.Background()
	var total int64
	for _, l := range lines {
		total += l.LineKobo
	}
	ref := storefront.NewReference("ada-stores")
	key, hash := storefront.NewStatusKey()
	sub := storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: "Kemi Ade", Phone: fmt.Sprintf("+2348039%06d", time.Now().UnixNano()%1000000)},
		Basket: lines, TotalKobo: total, Fulfilment: "pickup", Payment: payment, Channel: "direct", Submitted: time.Now(), StatusKey: key}
	ct, err := storefront.SealSubmission(w.key, w.sf.ID, ref, sub)
	if err != nil {
		t.Fatal(err)
	}
	idem := make([]byte, 32)
	copy(idem, ref)
	var got *string
	if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT taskiem_public_submit($1, 'order', $2, $3, $4, $5)`, w.sf.ID, ref, idem, hash, ct).Scan(&got); err != nil || got == nil {
		t.Fatalf("submit: %v %v", got, err)
	}
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	return ref
}

var (
	parfait = func(n int) storefront.Line {
		return storefront.Line{ID: "parfait", Name: "Parfait", Quantity: n, PriceKobo: 350000, LineKobo: int64(n) * 350000}
	}
	water = storefront.Line{ID: "water", Name: "Water", Quantity: 1, PriceKobo: 20000, LineKobo: 20000}
)

// TestMadeDaily (phase 5): an item made daily with a limit counts what is
// sold today as orders come; at its limit every door reads it sold out;
// the kitchen counts what it made; To make today says what is left to
// make; We're out for today sells none more, takes it off the orders not
// made yet (the rest of each stays; an order of nothing else is declined)
// and it comes back on sale.
func TestMadeDaily(t *testing.T) {
	w := orderWaitWorld(t)
	ctx := context.Background()
	place := w.ada.must(200, "GET", "/v1/order-settings", nil)["places"].([]any)[0].(map[string]any)["id"].(string)
	w.ada.must(200, "PUT", "/v1/order-items/parfait/kind", map[string]any{"kind": "daily", "limits": map[string]int{place: 5}})
	today := func() map[string]any {
		t.Helper()
		k := w.ada.must(200, "GET", "/v1/order-items/parfait/kind", nil)
		return k["today"].([]any)[0].(map[string]any)
	}
	if d := today(); d["sold"] != float64(0) || d["limit"] != float64(5) || d["out"] != false {
		t.Fatalf("before any order: %v", d)
	}
	left := func() *int64 {
		t.Helper()
		items := []storefront.Item{{ID: "parfait"}, {ID: "water"}}
		if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
			return storefront.LeftTx(ctx, tx, w.biz, items)
		}); err != nil {
			t.Fatal(err)
		}
		if items[1].Stock != nil {
			t.Fatalf("water is not limited: %d", *items[1].Stock)
		}
		return items[0].Stock
	}
	if n := left(); n == nil || *n != 5 {
		t.Fatalf("5 left: %v", n)
	}

	mixed := w.submitBasket(t, "none", []storefront.Line{parfait(2), water})
	only := w.submitBasket(t, "none", []storefront.Line{parfait(3)})
	w.env.Drain(t)
	if d := today(); d["sold"] != float64(5) {
		t.Fatalf("sold today: %v", d)
	}
	if n := left(); n == nil || *n != 0 {
		t.Fatalf("sold out at its limit: %v", n)
	}
	// The public page reads the same.
	var public int64
	if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT COALESCE((SELECT sales_left FROM taskiem_product_left($1, '{parfait}')), -1)`, w.biz).Scan(&public); err != nil {
		t.Fatal(err)
	}
	if public != 0 && public != -1 { // -1: not on a published page, so not told
		t.Fatalf("the public page: %d", public)
	}

	// The kitchen makes them.
	if got := w.ada.must(200, "POST", "/v1/order-items/parfait/made", map[string]any{"add": 10}); got["made"] != float64(10) {
		t.Fatalf("made: %v", got)
	}
	if got := w.ada.must(200, "POST", "/v1/order-items/parfait/made", map[string]any{"add": -8}); got["made"] != float64(2) {
		t.Fatalf("made, corrected: %v", got)
	}
	w.ada.must(400, "POST", "/v1/order-items/parfait/made", map[string]any{"add": 0})
	items := w.ada.must(200, "GET", "/v1/orders/to-make", nil)["items"].([]any)
	if len(items) == 0 {
		t.Fatal("nothing to make")
	}
	p := items[0].(map[string]any)
	if p["product_id"] != "parfait" || p["kind"] != "daily" || p["sold"] != float64(5) || p["made"] != float64(2) || p["to_make"] != float64(3) || p["sold_out"] != true {
		t.Fatalf("to make: %v", p)
	}

	// We're out for today: the orders not made yet that have it.
	list := w.ada.must(200, "GET", "/v1/order-items/parfait/orders", nil)
	if list["count"] != float64(2) {
		t.Fatalf("the orders with it: %v", list)
	}
	byRef := map[string]map[string]any{}
	for _, x := range list["orders"].([]any) {
		byRef[x.(map[string]any)["reference"].(string)] = x.(map[string]any)
	}
	if byRef[mixed]["quantity"] != float64(2) || byRef[mixed]["whole"] == true || byRef[only]["whole"] != true || byRef[mixed]["customer"] != "K•••" {
		t.Fatalf("each: %v", byRef)
	}
	viewer := addMember(t, w.world, w.ada, "vic", "viewer")
	viewer.must(403, "POST", "/v1/order-items/parfait/out", map[string]any{"orders": "keep"})
	w.ada.must(400, "POST", "/v1/order-items/parfait/out", map[string]any{"orders": "all"})
	// What was shown is what is done: changed since, nothing is.
	changed := w.ada.must(409, "POST", "/v1/order-items/parfait/out", map[string]any{"orders": "remove", "expect_count": 3, "expect_refund_kobo": 0})
	if changed["count"] != float64(2) {
		t.Fatalf("the orders as they are: %v", changed)
	}
	if d := today(); d["out"] != false {
		t.Fatalf("refused, yet marked out: %v", d)
	}
	got := w.ada.must(200, "POST", "/v1/order-items/parfait/out", map[string]any{"orders": "remove", "expect_count": 2, "expect_refund_kobo": 0})
	if moved := got["moved"].([]any); len(moved) != 2 || len(got["not_moved"].([]any)) != 0 {
		t.Fatalf("removed from all: %v", got)
	}
	if o := mustOrder(t, w.dispatchWorld, mixed); len(o.Basket) != 1 || o.Basket[0].ID != "water" || o.TotalKobo != 20000 {
		t.Fatalf("the rest stays: %+v", o)
	}
	w.env.Drain(t)
	if o := mustOrder(t, w.dispatchWorld, only); o.Stage != "cancelled" {
		t.Fatalf("an order of only it is declined: %s %s", o.Status, o.Stage)
	}
	if d := today(); d["out"] != true || d["sold"] != float64(0) {
		t.Fatalf("out for today, none sold now: %v", d)
	}
	if n := left(); n == nil || *n != 0 {
		t.Fatalf("out for today sells none: %v", n)
	}
	// Twice: nothing left to do.
	if got := w.ada.must(200, "POST", "/v1/order-items/parfait/out", map[string]any{"orders": "remove"}); len(got["moved"].([]any)) != 0 {
		t.Fatalf("twice: %v", got)
	}

	// Back on sale today.
	w.ada.must(200, "DELETE", "/v1/order-items/parfait/out", nil)
	if n := left(); n == nil || *n != 5 {
		t.Fatalf("back on: %v", n)
	}

	// Orders sent together that each saw the last ones left: checked again
	// as each is recorded, the counts locked; what is over is taken off
	// (the customer asked to agree the rest), or the order cancelled.
	w.submitBasket(t, "none", []storefront.Line{parfait(4)})
	both := w.submitBasket(t, "none", []storefront.Line{parfait(2), water})
	alone := w.submitBasket(t, "none", []storefront.Line{parfait(2)})
	w.env.Drain(t)
	if o := mustOrder(t, w.dispatchWorld, both); o.Status != "price_changed" || o.PriceChange == nil || len(o.PriceChange.Basket) != 1 ||
		o.PriceChange.Basket[0].ID != "water" || o.PriceChange.TotalKobo != 20000 {
		t.Fatalf("over its limit, the rest to agree: %+v %+v", o, o.PriceChange)
	}
	if o := mustOrder(t, w.dispatchWorld, alone); o.Stage != "cancelled" {
		t.Fatalf("over its limit, nothing else: %s %s", o.Status, o.Stage)
	}
	// The order waiting for its customer to agree counts what it now is
	// (water alone), the cancelled one nothing: one parfait is still left.
	if d := today(); d["sold"] != float64(4) {
		t.Fatalf("what is over is never counted: %v", d)
	}
	if n := left(); n == nil || *n != 1 {
		t.Fatalf("one left: %v", n)
	}
}

// TestOutForTodayWithSizes: a product with sizes is out for today on the
// orders of its sizes too: they are listed, each size taken off, an order
// of nothing else declined; and To make today names a size by its product.
func TestOutForTodayWithSizes(t *testing.T) {
	w := orderWaitWorld(t)
	ctx := context.Background()
	price := int64(4500000)
	drink := int64(20000)
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		return storefront.SyncCatalogue(ctx, tx, w.biz, []storefront.Item{
			{ID: "shoe", Name: "Trainers", PriceKobo: &price, Available: true, Choices: []variants.Choice{{Name: "Size", Values: []string{"41", "42"}}},
				Sizes: []storefront.Size{{ID: "shoe-41", Variant: map[string]string{"Size": "41"}, PriceKobo: &price}, {ID: "shoe-42", Variant: map[string]string{"Size": "42"}, PriceKobo: &price}}},
			{ID: "water", Name: "Water", PriceKobo: &drink, Available: true}})
	}); err != nil {
		t.Fatal(err)
	}
	size := func(n string, q int) storefront.Line {
		return storefront.Line{ID: "shoe-" + n, Name: "Trainers – " + n, Quantity: q, PriceKobo: price, LineKobo: int64(q) * price}
	}
	w.ada.must(200, "PUT", "/v1/order-items/shoe-42/kind", map[string]any{"kind": "to_order"}) // from when it was a product of its own
	mixed := w.submitBasket(t, "none", []storefront.Line{size("41", 1), size("42", 2), water})
	only := w.submitBasket(t, "none", []storefront.Line{size("41", 1), size("42", 1)})
	w.env.Drain(t)
	list := w.ada.must(200, "GET", "/v1/order-items/shoe/orders", nil)
	if list["count"] != float64(2) {
		t.Fatalf("the orders with its sizes: %v", list)
	}
	for _, x := range list["orders"].([]any) {
		o := x.(map[string]any)
		if o["reference"] == mixed && (o["quantity"] != float64(3) || o["whole"] == true) || o["reference"] == only && o["whole"] != true {
			t.Fatalf("each: %v", o)
		}
	}
	var named bool
	for _, x := range w.ada.must(200, "GET", "/v1/orders/to-make", nil)["items"].([]any) {
		it := x.(map[string]any)
		named = named || it["product_id"] == "shoe-42" && it["name"] == "Trainers – 42"
	}
	if !named {
		t.Fatal("a size is named by its product")
	}
	got := w.ada.must(200, "POST", "/v1/order-items/shoe/out", map[string]any{"orders": "remove", "expect_count": 2, "expect_refund_kobo": 0})
	if len(got["moved"].([]any)) != 2 || len(got["not_moved"].([]any)) != 0 {
		t.Fatalf("taken off both: %v", got)
	}
	if o := mustOrder(t, w.dispatchWorld, mixed); len(o.Basket) != 1 || o.Basket[0].ID != "water" || o.TotalKobo != 20000 {
		t.Fatalf("the rest stays: %+v", o)
	}
	w.env.Drain(t)
	if o := mustOrder(t, w.dispatchWorld, only); o.Stage != "cancelled" {
		t.Fatalf("an order of only its sizes is declined: %s", o.Stage)
	}
}
