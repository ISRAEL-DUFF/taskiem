package db_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
)

// A linked business reads how many are left only of what the seller
// offers it: the products on the price list shared with its link, and
// their sizes; with no list shared, what the seller's storefront
// catalogue holds available. It does not read the count of any other
// product of the seller's by its id.
func TestProductLeftForALinkedBuyerIsWhatItIsOffered(t *testing.T) {
	d := dbtest.New(t)
	shop := d.SeedTenant(t, nil)
	buyer := d.SeedTenant(t, nil)
	other := d.SeedTenant(t, nil)
	item := uuid.Must(uuid.NewV7())
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO stock_items (id, tenant_id, name, created_by) VALUES ($1, $2, 'Malt', 'user:ada')`, item, shop.ID)
	exec(`INSERT INTO product_stock (tenant_id, product_id, stock_item_id, uses) VALUES ($1, 'listed', $2, 1), ($1, 'size', $2, 2), ($1, 'reserve', $2, 1), ($1, 'on-page', $2, 1)`, shop.ID, item)
	exec(`INSERT INTO stock_movements (id, tenant_id, stock_item_id, item, reason, delta, count_before, count_after, change, actor, key)
		VALUES (gen_random_uuid(), $1, $2, 'Malt', 'received', 10, 0, 10, 10, 'user:ada', 'k1')`, shop.ID, item)
	link := func(a, b uuid.UUID) uuid.UUID {
		t.Helper()
		id := uuid.Must(uuid.NewV7())
		lo, hi := a, b
		if hi.String() < lo.String() {
			lo, hi = hi, lo
		}
		exec(`INSERT INTO business_links (id, a_tenant, b_tenant, status, requested_by, requester_actor, how, role, expires_at, answered_at, answered_actor)
			VALUES ($1, $2, $3, 'active', $4, 'user:ada', 'search', 'supplier', now() + interval '30 days', now(), 'user:d')`, id, lo, hi, b)
		return id
	}
	buyerLink, otherLink := link(shop.ID, buyer.ID), link(shop.ID, other.ID)
	read := func(scope uuid.UUID) map[string]int64 {
		t.Helper()
		out := map[string]int64{}
		if err := scoped(t, d, []uuid.UUID{scope}, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `SELECT product_id, sales_left FROM taskiem_product_left($1, $2)`, shop.ID, []string{"listed", "size", "reserve", "on-page"})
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
				out[id] = n
			}
			return rows.Err()
		}); err != nil {
			t.Fatal(err)
		}
		return out
	}
	// Linked, and offered nothing: no list shared, no page online.
	if got := read(buyer.ID); len(got) != 0 {
		t.Errorf("a linked buyer offered nothing read %v", got)
	}
	// A list shared with the buyer's link holds one product and a size of another.
	list := uuid.Must(uuid.NewV7())
	exec(`INSERT INTO price_lists (id, tenant_id, name, created_by) VALUES ($1, $2, 'Trade', 'user:ada')`, list, shop.ID)
	exec(`INSERT INTO price_list_items (tenant_id, list_id, item_id, name, price_kobo) VALUES ($1, $2, 'listed', 'Malt', 2000)`, shop.ID, list)
	exec(`INSERT INTO price_list_items (tenant_id, list_id, item_id, name, price_kobo, sizes) VALUES ($1, $2, 'shirt', 'Shirt', 2000,
		'{"choices": [{"name": "Size", "values": ["M"]}], "sizes": [{"item_id": "size", "name": "Shirt – M", "variant": {"Size": "M"}, "available": true}]}')`, shop.ID, list)
	exec(`INSERT INTO price_list_shares (tenant_id, link_id, list_id, shared_by) VALUES ($1, $2, $3, 'user:ada')`, shop.ID, buyerLink, list)
	if got := read(buyer.ID); len(got) != 2 || got["listed"] != 10 || got["size"] != 5 {
		t.Errorf("the buyer the list is shared with read %v, want what is on the list and its size", got)
	}
	// Another linked business is not offered that list.
	if got := read(other.ID); len(got) != 0 {
		t.Errorf("a linked business the list is not shared with read %v (its link %s)", got, otherLink)
	}
	// With no list shared with its link, a linked business is offered the
	// seller's storefront catalogue, page online or not. The buyer with a
	// list is offered the list alone.
	sf := uuid.Must(uuid.NewV7())
	exec(`INSERT INTO storefronts (id, tenant_id, slug, status, created_by) VALUES ($1, $2, 'malt-house', 'draft', 'user:ada')`, sf, shop.ID)
	exec(`INSERT INTO storefront_catalogue (storefront_id, table_name, row_id, tenant_id, position, item) VALUES
		($1, 'products', 'on-page', $2, 0, '{"id": "on-page", "name": "Malt", "available": true}')`, sf, shop.ID)
	if got := read(other.ID); len(got) != 1 || got["on-page"] != 10 {
		t.Errorf("a linked business with no list read %v, want what the storefront sells", got)
	}
	if got := read(buyer.ID); len(got) != 2 {
		t.Errorf("the buyer with the list read %v, want the list's alone", got)
	}
	// What the seller's page online holds on sale is anyone's to read.
	exec(`UPDATE storefronts SET status = 'published' WHERE id = $1`, sf)
	if got := read(buyer.ID); len(got) != 3 {
		t.Errorf("the buyer with the list read %v, want the list's and the page's", got)
	}
	if _, reserve := read(buyer.ID)["reserve"]; reserve {
		t.Error("the buyer read the count of a product on no list and no page")
	}
	// The seller itself reads all of its own.
	if got := read(shop.ID); len(got) != 4 {
		t.Errorf("the seller read %v of its own", got)
	}
}
