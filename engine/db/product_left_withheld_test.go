package db_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
)

// A list holds an item, or one size of an item, as not available: the
// buyer it is shared with is not offered it, and does not read how many
// are left of it.
func TestProductLeftForALinkedBuyerLeavesOutWhatTheListHoldsBack(t *testing.T) {
	d := dbtest.New(t)
	shop := d.SeedTenant(t, nil)
	buyer := d.SeedTenant(t, nil)
	item := uuid.Must(uuid.NewV7())
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO stock_items (id, tenant_id, name, created_by) VALUES ($1, $2, 'Malt', 'user:ada')`, item, shop.ID)
	exec(`INSERT INTO product_stock (tenant_id, product_id, stock_item_id, uses)
		VALUES ($1, 'listed', $2, 1), ($1, 'withheld', $2, 1), ($1, 'size-m', $2, 1), ($1, 'size-l', $2, 1), ($1, 'off-size', $2, 1)`, shop.ID, item)
	exec(`INSERT INTO stock_movements (id, tenant_id, stock_item_id, item, reason, delta, count_before, count_after, change, actor, key)
		VALUES (gen_random_uuid(), $1, $2, 'Malt', 'received', 10, 0, 10, 10, 'user:ada', 'k1')`, shop.ID, item)
	link := uuid.Must(uuid.NewV7())
	lo, hi := shop.ID, buyer.ID
	if hi.String() < lo.String() {
		lo, hi = hi, lo
	}
	exec(`INSERT INTO business_links (id, a_tenant, b_tenant, status, requested_by, requester_actor, how, role, expires_at, answered_at, answered_actor)
		VALUES ($1, $2, $3, 'active', $4, 'user:ada', 'search', 'supplier', now() + interval '30 days', now(), 'user:d')`, link, lo, hi, buyer.ID)
	list := uuid.Must(uuid.NewV7())
	exec(`INSERT INTO price_lists (id, tenant_id, name, created_by) VALUES ($1, $2, 'Trade', 'user:ada')`, list, shop.ID)
	exec(`INSERT INTO price_list_items (tenant_id, list_id, item_id, name, price_kobo) VALUES ($1, $2, 'listed', 'Malt', 2000)`, shop.ID, list)
	exec(`INSERT INTO price_list_items (tenant_id, list_id, item_id, name, price_kobo, available) VALUES ($1, $2, 'withheld', 'Malt, held back', 2000, false)`, shop.ID, list)
	exec(`INSERT INTO price_list_items (tenant_id, list_id, item_id, name, price_kobo, sizes) VALUES ($1, $2, 'shirt', 'Shirt', 2000,
		'{"choices": [{"name": "Size", "values": ["M", "L"]}], "sizes": [
		   {"item_id": "size-m", "name": "Shirt – M", "variant": {"Size": "M"}, "available": true},
		   {"item_id": "size-l", "name": "Shirt – L", "variant": {"Size": "L"}, "available": false}]}')`, shop.ID, list)
	exec(`INSERT INTO price_list_items (tenant_id, list_id, item_id, name, price_kobo, available, sizes) VALUES ($1, $2, 'cap', 'Cap', 2000, false,
		'{"choices": [{"name": "Size", "values": ["M"]}], "sizes": [{"item_id": "off-size", "name": "Cap – M", "variant": {"Size": "M"}, "available": true}]}')`, shop.ID, list)
	exec(`INSERT INTO price_list_shares (tenant_id, link_id, list_id, shared_by) VALUES ($1, $2, $3, 'user:ada')`, shop.ID, link, list)

	got := map[string]int64{}
	if err := scoped(t, d, []uuid.UUID{buyer.ID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT product_id, sales_left FROM taskiem_product_left($1, $2)`, shop.ID, []string{"listed", "withheld", "size-m", "size-l", "off-size"})
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			var n int64
			if err := rows.Scan(&id, &n); err != nil {
				return err
			}
			got[id] = n
		}
		return rows.Err()
	}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["listed"] != 10 || got["size-m"] != 10 {
		t.Errorf("the buyer read %v, want the item and the size the list offers it and nothing held back", got)
	}
}
