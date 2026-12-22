package api_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
)

// shopOrderOf45 writes an accepted order of 45 of the seller's reserve
// item from its own shop, whose stock has not been lowered yet.
func shopOrderOf45(t *testing.T, x *sellersItemWorld, reserve, created, decided string) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	tenant := uuid.MustParse(tenantOf(t, x.seller))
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
			basket, total_kobo, decided_at, created_at)
			SELECT gen_random_uuid(), s.tenant_id, s.id, 'order', 'SHOP-45', sha256('SHOP-45'::bytea), 'accepted', $3, $4, 'none',
			  jsonb_build_array(jsonb_build_object('id', $2::text, 'name', 'Reserve stock', 'quantity', 45, 'price_kobo', 2000, 'line_kobo', 90000)), 90000, `+decided+`, `+created+`
			FROM storefronts s WHERE s.tenant_id = $1`, tenant, reserve, customer, subject)
		if err == nil && tag.RowsAffected() != 1 {
			err = errors.New("the seller has no shop")
		}
		return err
	}); err != nil {
		t.Fatalf("the shop order: %v", err)
	}
	return tenant
}

// An accepted order from the seller's own shop holds its stock until
// that stock is taken, whatever its age: a linked order for more than
// what is then left is not accepted by itself. Once the shop order's
// stock is lowered, the order says so and is counted no more.
func TestShopOrderHoldsItsStockUntilItIsTaken(t *testing.T) {
	for name, c := range map[string]struct{ created, decided string }{
		"placed two days ago, accepted now":          {"now() - interval '2 days'", "now()"},
		"accepted an hour ago, its lowering to come": {"now() - interval '1 hour'", "now() - interval '1 hour'"},
	} {
		t.Run(name, func(t *testing.T) {
			x, reserve := offeredWorld(t, false)
			ctx := context.Background()
			own := x.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Reserve stock", "quantity": 0, "unit": "unit"},
				"Idempotency-Key", "own-reserve")["item"].(map[string]any)["id"].(string)
			x.buyer.must(200, "PUT", "/v1/item-links/"+x.link, map[string]any{"seller_item_id": reserve, "item_id": own})
			tenant := shopOrderOf45(t, x, reserve, c.created, c.decided)
			send := func(key string, n int) string {
				po := x.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": x.sup,
					"lines": []any{map[string]any{"item_id": own, "quantity": n, "cost_kobo": 2000}}}, "Idempotency-Key", key)["purchase"].(map[string]any)["id"].(string)
				return x.buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
			}
			six := send("six", 6)
			drainLinked(t, x.w.world)
			if o := x.order(t, six); o["status"] != "received" {
				t.Fatalf("6 with 45 of the 50 held for a shop order: %v, decided by %v", o["status"], o["decided_by"])
			}
			// The worker takes the shop order's stock; the order says so.
			if _, err := x.w.env.DB.Admin.Exec(ctx, `UPDATE link_orders_due SET due_at = now() WHERE kind = 'shop_stock'`); err != nil {
				t.Fatal(err)
			}
			drainLinked(t, x.w.world)
			var taken bool
			var left int64
			if err := x.w.env.DB.Admin.QueryRow(ctx, `SELECT stock_taken_at IS NOT NULL FROM storefront_orders WHERE tenant_id = $1 AND reference = 'SHOP-45'`, tenant).Scan(&taken); err != nil || !taken {
				t.Fatalf("the shop order's stock was not taken by the worker: %v %v", taken, err)
			}
			if err := x.w.env.DB.Admin.QueryRow(ctx, `SELECT i.count FROM stock_items i JOIN product_stock p ON p.tenant_id = i.tenant_id AND p.stock_item_id = i.id
				WHERE p.tenant_id = $1 AND p.product_id = $2`, tenant, reserve).Scan(&left); err != nil || left != 5 {
				t.Fatalf("left after the shop order took its 45: %d %v", left, err)
			}
			// Taken, it is counted once: 5 are left, and 5 are accepted.
			five := send("five", 5)
			drainLinked(t, x.w.world)
			if o := x.order(t, five); o["status"] != "accepted" {
				t.Fatalf("5 of the 5 left: %v", o["status"])
			}
		})
	}
}
