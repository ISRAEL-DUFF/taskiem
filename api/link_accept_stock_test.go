package api_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

// sharedCrates gives the seller a second product, "Reserve twin", counted
// by the stock item that counts "Reserve stock" (50 crates), each sale
// using uses of it, and the buyer an item of its own for each. It
// answers the buyer's two items.
func (x *sellersItemWorld) sharedCrates(t *testing.T, reserve string, uses int) (a, b string) {
	t.Helper()
	var stockItem string
	for _, it := range x.seller.must(200, "GET", "/v1/stock/stock-items", nil)["items"].([]any) {
		if m := it.(map[string]any); m["name"] == "Reserve stock" {
			stockItem = m["id"].(string)
		}
	}
	if stockItem == "" {
		t.Fatal("no stock item for Reserve stock")
	}
	twin := x.seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Reserve twin", "quantity": 0, "unit": "crate", "price_kobo": 2000},
		"Idempotency-Key", "twin")["item"].(map[string]any)["id"].(string)
	x.seller.must(200, "PUT", "/v1/stock/products/"+twin+"/counted-by", map[string]any{"stock_item_id": stockItem, "uses": uses})
	x.seller.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	drainLinked(t, x.w.world)
	item := func(key, name string) string {
		return x.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": name, "quantity": 0, "unit": "unit"},
			"Idempotency-Key", "own-"+key)["item"].(map[string]any)["id"].(string)
	}
	a, b = item("a", "Reserve stock"), item("b", "Reserve twin")
	for own, sellers := range map[string]string{a: reserve, b: twin} {
		x.buyer.must(200, "PUT", "/v1/item-links/"+x.link, map[string]any{"seller_item_id": sellers, "item_id": own})
	}
	return a, b
}

// both sends one order with a line of each of the buyer's two items.
func (x *sellersItemWorld) both(t *testing.T, key, a, b string, qa, qb int) string {
	t.Helper()
	po := x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup, "lines": []any{
		map[string]any{"item_id": a, "quantity": qa, "cost_kobo": 2000},
		map[string]any{"item_id": b, "quantity": qb, "cost_kobo": 2000}}}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
	return x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
}

// Two products counted by one stock item are weighed together: an order
// whose lines each fit what is left, and together do not, waits for a
// person; one that fits together is accepted by itself.
func TestProductsCountedByOneStockItemAreWeighedTogether(t *testing.T) {
	x, reserve := offeredWorld(t, false)
	a, b := x.sharedCrates(t, reserve, 1)
	over := x.both(t, "over", a, b, 40, 40)
	drainLinked(t, x.w.world)
	if o := x.order(t, over); o["status"] != "received" {
		t.Errorf("80 crates of 50: %v, decided by %v", o["status"], o["decided_by"])
	}
	within := x.both(t, "within", a, b, 20, 25)
	drainLinked(t, x.w.world)
	if o := x.order(t, within); o["status"] != "accepted" {
		t.Errorf("45 crates of 50: %v", o["status"])
	}
	// Five are left: the next order of six waits.
	last := x.both(t, "last", a, b, 3, 3)
	drainLinked(t, x.w.world)
	if o := x.order(t, last); o["status"] != "received" {
		t.Errorf("6 crates of the 5 left: %v", o["status"])
	}
}

// A product that uses several of its stock item at a sale is weighed by
// what it uses.
func TestProductsAreWeighedByWhatASaleUses(t *testing.T) {
	x, reserve := offeredWorld(t, false)
	a, b := x.sharedCrates(t, reserve, 4)
	over := x.both(t, "over", a, b, 11, 10) // 11 + 10 x 4 = 51 of 50
	drainLinked(t, x.w.world)
	if o := x.order(t, over); o["status"] != "received" {
		t.Errorf("51 crates of 50: %v", o["status"])
	}
	within := x.both(t, "within", a, b, 10, 10) // 50 of 50
	drainLinked(t, x.w.world)
	if o := x.order(t, within); o["status"] != "accepted" {
		t.Errorf("50 crates of 50: %v", o["status"])
	}
}

// A seller whose count cannot be answered (the business is suspended)
// has no order accepted by itself: the buyer's taking of the seller's
// own prices is refused.
func TestSuspendedSellersOrderIsNotAcceptedByItself(t *testing.T) {
	x, _ := offeredWorld(t, false)
	ref := x.handOrder(t, "s", "Reserve stock", 10, 1500)
	drainLinked(t, x.w.world)
	if o := x.order(t, ref); o["status"] != "changed" {
		t.Fatalf("setup: %v", o["status"])
	}
	po := x.purchase(t, ref)["id"].(string)
	if _, err := x.w.env.DB.Admin.Exec(context.Background(), `UPDATE tenants SET status = 'suspended' WHERE id = $1`, tenantOf(t, x.seller)); err != nil {
		t.Fatal(err)
	}
	st, body := x.buyer.do("POST", "/v1/stock/purchases/"+po+"/accept-change", nil)
	var status string
	if err := x.w.env.DB.Admin.QueryRow(context.Background(), `SELECT s.status FROM storefront_orders s JOIN link_orders o ON o.order_id = s.id
		WHERE o.purchase_reference = $1`, ref).Scan(&status); err != nil {
		t.Fatal(err)
	}
	t.Logf("answer: %d %v", st, body)
	if st < 400 || status == "accepted" {
		t.Errorf("a suspended seller's order: %d %v; the order is %s", st, body, status)
	}
}

// An order from the seller's own shop accepted a moment ago takes its
// stock once the accept commits. Until it has, what it is about to take
// is not there for a linked order to be accepted against by itself.
func TestShopOrderAcceptedAMomentAgoIsCountedBeforeItsStockIsLowered(t *testing.T) {
	x, reserve := offeredWorld(t, false)
	ctx := context.Background()
	seller := tenantOf(t, x.seller)
	own := x.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Reserve stock", "quantity": 0, "unit": "unit"},
		"Idempotency-Key", "own-reserve")["item"].(map[string]any)["id"].(string)
	x.buyer.must(200, "PUT", "/v1/item-links/"+x.link, map[string]any{"seller_item_id": reserve, "item_id": own})
	order := func(key string, quantity int) string {
		po := x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
			"lines": []any{map[string]any{"item_id": own, "quantity": quantity, "cost_kobo": 2000}}}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
		return x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	}
	// 45 of the 50 crates on a shop order just accepted, its stock not
	// yet lowered.
	tenant := uuid.MustParse(seller)
	if err := db.InTenantTx(ctx, x.w.env.DB.App, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		phone, err := x.w.env.Vault.SealTx(ctx, tx, tenant, "phone", "+2348031234567")
		if err != nil {
			return err
		}
		subject := phone["subject"].(string)
		customer, err := x.w.env.Vault.SealUnderTx(ctx, tx, tenant, subject, "customer", map[string]any{"name": "Bola Ade", "phone": "+2348031234567"})
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO storefront_orders (id, tenant_id, storefront_id, kind, reference, status_hash, status, customer, subject_id, payment,
			basket, total_kobo, decided_at)
			SELECT gen_random_uuid(), s.tenant_id, s.id, 'order', 'SHOP-45', sha256('SHOP-45'::bytea), 'accepted', $3, $4, 'none',
			  jsonb_build_array(jsonb_build_object('id', $2::text, 'name', 'Reserve stock', 'quantity', 45, 'price_kobo', 2000, 'line_kobo', 90000)), 90000, now()
			FROM storefronts s WHERE s.tenant_id = $1`, tenant, reserve, customer, subject)
		if err == nil && tag.RowsAffected() != 1 {
			err = errors.New("the seller has no shop")
		}
		return err
	}); err != nil {
		t.Fatalf("the shop order: %v", err)
	}
	six := order("six", 6)
	drainLinked(t, x.w.world)
	if o := x.order(t, six); o["status"] != "received" {
		t.Errorf("6 crates with 45 of the 50 about to go: %v, decided by %v", o["status"], o["decided_by"])
	}
	five := order("five", 5)
	drainLinked(t, x.w.world)
	if o := x.order(t, five); o["status"] != "accepted" {
		t.Errorf("5 crates with 45 of the 50 about to go: %v", o["status"])
	}
	// Once the shop order's stock is lowered it is counted once, in the
	// count itself.
	if _, err := x.w.srv.Orders.LowerStock(ctx, tenant, "SHOP-45"); err != nil {
		t.Fatal(err)
	}
	one := order("one", 1)
	drainLinked(t, x.w.world)
	if o := x.order(t, one); o["status"] != "received" {
		t.Errorf("1 crate with none left: %v", o["status"])
	}
}
