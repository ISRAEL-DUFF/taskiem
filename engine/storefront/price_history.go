package storefront

// A price change reaches the shop and the order at once (docs/spec/
// storefronts.md, "Prices at once"; 16 December 2026). The shop's copy of
// the catalogue (storefront_catalogue) is refreshed after every price
// write: its prices are written into the copy as they are, before the
// moderation a new name or photo waits on (SetCopyPrices), and every price
// an item has had is kept with its time (product_price_history, migration
// 01507), so an order sent with the price the buyer was shown is charged
// that price when it really was the item's price within the last two
// hours (PriceWas).

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// SeenPriceKept is how long a price shown to a buyer stays theirs after
// it changed: an order sent within it is charged what they were shown.
const SeenPriceKept = 2 * time.Hour

// SetCopyPrices writes the prices of items (the catalogue as read now,
// PublicItems) into the shop's copy, item by item, with no moderation: a
// price is not words or a photo. An item not in the copy yet waits for the
// full refresh (SyncCatalogue). It keeps each price in the history
// (KeepPrices) and says how many copied items changed.
func SetCopyPrices(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, items []Item) (int, error) {
	fresh := map[string]Item{}
	for _, it := range items {
		fresh[it.ID] = it
	}
	rows, err := tx.Query(ctx, `SELECT c.storefront_id, c.table_name, c.row_id, c.item FROM storefront_catalogue c JOIN storefronts s ON s.id = c.storefront_id
		WHERE s.tenant_id = $1 AND c.table_name = COALESCE((SELECT d.name FROM data_tables d WHERE d.id = s.catalogue_table), '') FOR UPDATE OF c`, tenant)
	if err != nil {
		return 0, err
	}
	type kept struct {
		sf           uuid.UUID
		table, rowID string
		item         Item
	}
	var copied []kept
	for rows.Next() {
		var k kept
		var raw []byte
		if err := rows.Scan(&k.sf, &k.table, &k.rowID, &raw); err != nil {
			rows.Close()
			return 0, err
		}
		if err := json.Unmarshal(raw, &k.item); err != nil {
			rows.Close()
			return 0, err
		}
		copied = append(copied, k)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	for _, k := range copied {
		f, ok := fresh[k.item.ID]
		if !ok {
			continue
		}
		it, changed := withPrices(k.item, f)
		if !changed {
			continue
		}
		raw, _ := json.Marshal(it)
		if _, err := tx.Exec(ctx, `UPDATE storefront_catalogue SET item = $4 WHERE storefront_id = $1 AND table_name = $2 AND row_id = $3`,
			k.sf, k.table, k.rowID, raw); err != nil {
			return n, err
		}
		n++
	}
	return n, KeepPrices(ctx, tx, tenant, items)
}

// withPrices is a copied item with fresh's prices: its own and its
// sizes', a size known by its id.
func withPrices(it, fresh Item) (Item, bool) {
	changed := !samePrice(it.PriceKobo, fresh.PriceKobo)
	it.PriceKobo = fresh.PriceKobo
	if len(it.Sizes) > 0 {
		byID := map[string]Size{}
		for _, z := range fresh.Sizes {
			byID[z.ID] = z
		}
		sizes := make([]Size, len(it.Sizes))
		for i, z := range it.Sizes {
			if f, ok := byID[z.ID]; ok && !samePrice(z.PriceKobo, f.PriceKobo) {
				z.PriceKobo, changed = f.PriceKobo, true
			}
			sizes[i] = z
		}
		it.Sizes = sizes
	}
	return it, changed
}

func samePrice(a, b *int64) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

// ItemPrices are the prices items are sold at, by id: each product's,
// and each size's own or, with none, its product's.
func ItemPrices(items []Item) map[string]int64 {
	out := map[string]int64{}
	for _, it := range items {
		if it.PriceKobo != nil {
			out[it.ID] = *it.PriceKobo
		}
		for _, z := range it.Sizes {
			switch {
			case z.PriceKobo != nil:
				out[z.ID] = *z.PriceKobo
			case it.PriceKobo != nil:
				out[z.ID] = *it.PriceKobo
			}
		}
	}
	return out
}

// KeepPrices keeps in the price history each item's price that is not
// the last one kept for it (ItemPrices), with the time now.
func KeepPrices(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, items []Item) error {
	return KeepPriceMap(ctx, tx, tenant, ItemPrices(items))
}

// KeepPriceMap keeps in the price history each price of prices (by item
// id) that is not the last one kept for its item.
func KeepPriceMap(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, prices map[string]int64) error {
	if len(prices) == 0 {
		return nil
	}
	ids, kobo := make([]string, 0, len(prices)), make([]int64, 0, len(prices))
	for id, k := range prices {
		ids, kobo = append(ids, id), append(kobo, k)
	}
	_, err := tx.Exec(ctx, `INSERT INTO product_price_history (tenant_id, item_id, price_kobo)
		SELECT $1, x.id, x.kobo FROM unnest($2::text[], $3::bigint[]) AS x (id, kobo)
		WHERE x.kobo IS DISTINCT FROM (SELECT h.price_kobo FROM product_price_history h WHERE h.tenant_id = $1 AND h.item_id = x.id
		                               ORDER BY h.set_at DESC, h.id DESC LIMIT 1)`, tenant, ids, kobo)
	return err
}

// PriceWas reports whether kobo was the item's price at some time within
// the last within: a price kept in its history that was still its price
// then (the next one came later, or none has).
func PriceWas(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, item string, kobo int64, within time.Duration) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM (
			SELECT h.price_kobo, h.set_at, lead(h.set_at) OVER (ORDER BY h.set_at, h.id) AS until
			  FROM product_price_history h WHERE h.tenant_id = $1 AND h.item_id = $2) x
		WHERE x.price_kobo = $3 AND x.set_at <= now() AND (x.until IS NULL OR x.until > now() - $4 * interval '1 second'))`,
		tenant, item, kobo, int64(within/time.Second)).Scan(&ok)
	return ok, err
}

// SeenPrice is what a line is charged when the buyer was shown seen and
// the item is at now (docs/spec/storefronts.md, "Prices at once"): a lower
// price now always wins; a higher one is charged only when what they were
// shown was not the item's price at some time in the last SeenPriceKept
// (was says whether it was), changed says it is not what they were shown.
// A seen price of nothing or less is no price shown.
func SeenPrice(seen *int64, now int64, was bool) (charge int64, changed bool) {
	switch {
	case seen == nil || *seen <= 0 || *seen == now:
		return now, false
	case now < *seen:
		return now, true
	case was:
		return *seen, false
	}
	return now, true
}
