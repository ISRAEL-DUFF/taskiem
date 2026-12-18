package storefront

import (
	"context"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// What is made daily (a busy day of orders, phase 5): an item made daily
// has a limit a day at each place, one made to order a cap a day, and
// anything can be out for today (product_days, migration 01516). Every
// door refuses what is over them as it refuses what is sold out
// (taskiem_product_left); OverDailyTx checks again when an order is
// recorded, with the item's counts locked, so orders sent together never
// both take the last one.

// ProductKeysTx is, for each of ids, the product its limits are kept on:
// a size's or colour's product, else itself.
func ProductKeysTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ids []string) (map[string]string, error) {
	out := make(map[string]string, len(ids))
	for _, id := range ids {
		out[id] = id
	}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT ON (z->>'id') z->>'id', c.row_id
		FROM storefront_catalogue c JOIN storefronts s ON s.id = c.storefront_id,
		     jsonb_array_elements(CASE WHEN jsonb_typeof(c.item->'sizes') = 'array' THEN c.item->'sizes' ELSE '[]'::jsonb END) z
		WHERE s.tenant_id = $1 AND z->>'id' = ANY ($2) ORDER BY z->>'id', c.row_id`, tenant, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var size, product string
		if err := rows.Scan(&size, &product); err != nil {
			return nil, err
		}
		out[size] = product
	}
	return out, rows.Err()
}

// OverDailyTx is the lines of basket (by id) over what is left today at
// place (the one the order goes to) of an item made daily, over the
// business's cap a day of one made to order, or of one out for today
// there, read with those items' counts locked until tx ends.
func OverDailyTx(ctx context.Context, tx pgx.Tx, tenant, place uuid.UUID, basket []Line) (map[string]bool, error) {
	var ids []string
	for _, l := range basket {
		if l.ID != "" && l.Quantity > 0 {
			ids = append(ids, l.ID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	var day string
	err := tx.QueryRow(ctx, `SELECT taskiem_business_day(now(), COALESCE((SELECT day_end FROM order_settings WHERE tenant_id = $1), '22:00'))::text`, tenant).Scan(&day)
	if err != nil {
		return nil, err
	}
	keys, err := ProductKeysTx(ctx, tx, tenant, ids)
	if err != nil {
		return nil, err
	}
	want := map[string]int{}
	for _, l := range basket {
		if l.ID != "" && l.Quantity > 0 {
			want[keys[l.ID]] += l.Quantity
		}
	}
	products := make([]string, 0, len(want))
	for k := range want {
		products = append(products, k)
	}
	sort.Strings(products)
	// A made-to-order cap is the business's across its places: what every
	// place sold today counts, so one lock for the business per such item
	// (in one order, before any of the day's rows) keeps two places'
	// orders from both passing it.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('taskiem:to_order_cap:' || k.tenant_id::text || ':' || k.product_id, 0))
		FROM product_kinds k WHERE k.tenant_id = $1 AND k.product_id = ANY ($2) AND k.kind = 'to_order' AND COALESCE(k.day_cap, 0) > 0
		ORDER BY k.product_id`, tenant, products); err != nil {
		return nil, err
	}
	// The day's rows of the items limited today, made so they can be
	// locked, in one order (the counting trigger takes them in the same).
	if _, err := tx.Exec(ctx, `INSERT INTO product_days (tenant_id, product_id, place_id, day)
		SELECT $1, k.product_id, $2, $3::date FROM product_kinds k
		 WHERE k.tenant_id = $1 AND k.product_id = ANY ($4) AND k.kind IN ('daily', 'to_order')
		 ORDER BY k.product_id
		ON CONFLICT DO NOTHING`, tenant, place, day, products); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT d.product_id,
		CASE WHEN k.kind = 'to_order' THEN (SELECT COALESCE(sum(x.sold), 0) FROM product_days x WHERE x.tenant_id = d.tenant_id AND x.product_id = d.product_id AND x.day = d.day)::int
		     ELSE d.sold END,
		d.out_at IS NOT NULL,
		CASE WHEN k.kind = 'daily' THEN COALESCE(l.daily_limit, 0) WHEN k.kind = 'to_order' THEN COALESCE(k.day_cap, 0) ELSE 0 END
		FROM product_days d
		LEFT JOIN product_kinds k ON k.tenant_id = d.tenant_id AND k.product_id = d.product_id
		LEFT JOIN product_place_limits l ON l.tenant_id = d.tenant_id AND l.product_id = d.product_id AND l.place_id = d.place_id
		WHERE d.tenant_id = $1 AND d.place_id = $2 AND d.day = $3::date AND d.product_id = ANY ($4)
		ORDER BY d.product_id FOR UPDATE OF d`, tenant, place, day, products)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	overKey := map[string]bool{}
	for rows.Next() {
		var product string
		var sold, limit int
		var out bool
		if err := rows.Scan(&product, &sold, &out, &limit); err != nil {
			return nil, err
		}
		if out || (limit > 0 && sold+want[product] > limit) {
			overKey[product] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(overKey) == 0 {
		return nil, nil
	}
	over := map[string]bool{}
	for _, l := range basket {
		if overKey[keys[l.ID]] {
			over[l.ID] = true
		}
	}
	return over, nil
}

// dropOver takes the lines over today's limits off a submission as the
// price check takes off what is gone: the customer is asked to confirm the
// rest (or it is cancelled when nothing is left). A package goes whole.
func dropOver(sub Submission, pc PriceChange, changed bool, over map[string]bool) (PriceChange, bool) {
	base, total := sub.Basket, sub.TotalKobo
	if changed {
		base, total = pc.Basket, pc.TotalKobo
	}
	pkgOver := false
	for _, l := range base {
		if over[l.ID] && l.PackageQty > 0 {
			pkgOver = true
		}
	}
	var keep []Line
	for _, l := range base {
		if over[l.ID] || (pkgOver && l.PackageQty > 0) {
			pc.Gone = append(pc.Gone, l.Name)
			total -= l.LineKobo
			continue
		}
		keep = append(keep, l)
	}
	pc.Basket, pc.TotalKobo = keep, max(total, 0)
	if !changed && sub.DepositKobo > 0 {
		pc.DepositKobo = sub.DepositKobo
	}
	pc.DepositKobo = min(pc.DepositKobo, pc.TotalKobo)
	return pc, true
}
