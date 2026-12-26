package riderstock

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// How long stock lasts (docs/spec/ecommerce.md §10.4): each product's
// stock, the business's whole count (on the shelf, with riders and on the
// way to them), against how many of it were delivered a day over the last
// DaysWindow days; and each rider's, what they hold against what they
// delivered of it. The window is whole days of the business (Lagos), today
// left out, so the figure does not move through the day.

// DaysWindow is how many days the pace of deliveries is taken over.
const DaysWindow = 14

// DefaultLowDays is how many days of stock left the owner is told under,
// until the business sets its own; MaxLowDays the most it may set.
const (
	DefaultLowDays = 5
	MaxLowDays     = 60
)

// DaysLeft is how many whole days count lasts when delivered were
// delivered over DaysWindow days: count ÷ (delivered ÷ DaysWindow),
// rounded down, so "3 days" is never fewer than are left. nil when nothing
// was delivered (the pace is not known); 0 with none left.
func DaysLeft(count, delivered int64) *int {
	if delivered <= 0 {
		return nil
	}
	n := 0
	if count > 0 {
		n = int(count * DaysWindow / delivered)
	}
	return &n
}

// ItemDays is how long one product's stock lasts.
type ItemDays struct {
	StockItemID uuid.UUID `json:"stock_item_id"`
	Item        string    `json:"item"`
	Unit        string    `json:"unit,omitempty"`
	// Count is the business's whole count: on the shelf, with riders and on
	// the way to them.
	Count int64 `json:"count"`
	// Delivered is how many went with orders delivered in the window.
	Delivered int64 `json:"delivered"`
	// Days is how many whole days Count lasts at that pace; absent when
	// nothing was delivered. Low: under the business's number.
	Days *int `json:"days,omitempty"`
	Low  bool `json:"low,omitempty"`
}

// HeldDays is how long what one rider holds of a product lasts, at the
// pace they delivered it.
type HeldDays struct {
	RiderID     uuid.UUID `json:"rider_id"`
	StockItemID uuid.UUID `json:"stock_item_id"`
	Item        string    `json:"item"`
	Unit        string    `json:"unit,omitempty"`
	Count       int64     `json:"count"`
	Delivered   int64     `json:"delivered"`
	Days        *int      `json:"days,omitempty"`
	Low         bool      `json:"low,omitempty"`
}

// Lasts is how long the business's stock lasts, now.
type Lasts struct {
	// From and To are the window the pace is taken over.
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
	// LowDays is the business's number: under it, stock is running low.
	LowDays int        `json:"low_days"`
	Items   []ItemDays `json:"items"`
	Riders  []HeldDays `json:"riders"`
}

// LowDaysTx is the business's number of days.
func LowDaysTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (int, error) {
	days := DefaultLowDays
	err := tx.QueryRow(ctx, `SELECT low_days FROM stock_settings WHERE tenant_id = $1`, tenant).Scan(&days)
	if errors.Is(err, pgx.ErrNoRows) {
		return DefaultLowDays, nil
	}
	return days, err
}

// SetLowDaysTx sets under how many days of stock left the owner is told:
// 1 to MaxLowDays.
func SetLowDaysTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, days int, actor string) error {
	if days < 1 || days > MaxLowDays {
		return fmt.Errorf("%w: you can be told 1 to %d days before stock runs out", ErrInvalid, MaxLowDays)
	}
	_, err := tx.Exec(ctx, `INSERT INTO stock_settings (tenant_id, low_days, updated_by) VALUES ($1, $2, $3)
		ON CONFLICT (tenant_id) DO UPDATE SET low_days = EXCLUDED.low_days, updated_by = EXCLUDED.updated_by, updated_at = now()`, tenant, days, actor)
	return err
}

// Window is the DaysWindow whole days of loc before now's day.
func Window(now time.Time, loc *time.Location) (from, to time.Time) {
	if loc == nil {
		loc = time.UTC
	}
	y, m, d := now.In(loc).Date()
	to = time.Date(y, m, d, 0, 0, 0, 0, loc)
	return to.AddDate(0, 0, -DaysWindow), to
}

// LastsTx is how long each product's stock lasts, and each rider's, now.
// loc is the business's time zone, for its days. Items come soonest out
// first, then those with nothing delivered, each by name; riders' the same.
func LastsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, now time.Time, loc *time.Location) (Lasts, error) {
	out := Lasts{Items: []ItemDays{}, Riders: []HeldDays{}}
	out.From, out.To = Window(now, loc)
	var err error
	if out.LowDays, err = LowDaysTx(ctx, tx, tenant); err != nil {
		return out, err
	}
	// What went with the orders delivered in the window, by item and by
	// the rider who delivered it: an order's stock movements are keyed on
	// it (stock.OrderLines), less any put back.
	rows, err := tx.Query(ctx, `WITH dl AS (
			SELECT DISTINCT ON (order_id) order_id::text AS id, rider_id FROM deliveries
			WHERE tenant_id = $1 AND status = 'delivered' AND delivered_at >= $2 AND delivered_at < $3
			ORDER BY order_id, delivered_at DESC)
		SELECT m.stock_item_id, dl.rider_id, sum(-m.change)::bigint FROM stock_movements m JOIN dl ON dl.id = split_part(m.key, ':', 2)
		WHERE m.tenant_id = $1 AND m.reason = 'order' AND (m.key LIKE 'order:%' OR m.key LIKE 'order-back:%')
		GROUP BY 1, 2`, tenant, out.From, out.To)
	if err != nil {
		return out, err
	}
	type held struct{ rider, item uuid.UUID }
	byItem := map[uuid.UUID]int64{}
	byRider := map[held]int64{}
	for rows.Next() {
		var item uuid.UUID
		var rider *uuid.UUID
		var n int64
		if err := rows.Scan(&item, &rider, &n); err != nil {
			rows.Close()
			return out, err
		}
		byItem[item] += n
		if rider != nil {
			byRider[held{*rider, item}] += n
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}
	low := func(days *int) bool { return days != nil && *days < out.LowDays }
	rows, err = tx.Query(ctx, `SELECT id, name, unit, count FROM stock_items WHERE tenant_id = $1 AND retired_at IS NULL ORDER BY lower(name), id LIMIT 5000`, tenant)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var x ItemDays
		if err := rows.Scan(&x.StockItemID, &x.Item, &x.Unit, &x.Count); err != nil {
			rows.Close()
			return out, err
		}
		x.Delivered = max(byItem[x.StockItemID], 0)
		x.Days = DaysLeft(x.Count, x.Delivered)
		x.Low = low(x.Days)
		out.Items = append(out.Items, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}
	rows, err = tx.Query(ctx, `SELECT h.rider_id, h.stock_item_id, i.name, i.unit, h.count FROM rider_stock h
		JOIN stock_items i ON i.tenant_id = h.tenant_id AND i.id = h.stock_item_id
		JOIN riders r ON r.tenant_id = h.tenant_id AND r.id = h.rider_id
		WHERE h.tenant_id = $1 AND h.count > 0 AND i.retired_at IS NULL AND r.retired_at IS NULL ORDER BY lower(i.name), h.rider_id`, tenant)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var x HeldDays
		if err := rows.Scan(&x.RiderID, &x.StockItemID, &x.Item, &x.Unit, &x.Count); err != nil {
			rows.Close()
			return out, err
		}
		x.Delivered = max(byRider[held{x.RiderID, x.StockItemID}], 0)
		x.Days = DaysLeft(x.Count, x.Delivered)
		x.Low = low(x.Days)
		out.Riders = append(out.Riders, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}
	sortDays(out.Items, func(x ItemDays) (*int, string) { return x.Days, x.Item })
	sortDays(out.Riders, func(x HeldDays) (*int, string) { return x.Days, x.Item })
	return out, nil
}

// RunningOut are the products under the business's number, soonest out
// first.
func (l Lasts) RunningOut() []ItemDays {
	var out []ItemDays
	for _, x := range l.Items {
		if x.Low {
			out = append(out, x)
		}
	}
	return out
}

// Lost is what was lost against a rider in a period: on the way to them,
// and found missing at counts of what they hold; and what it was worth at
// cost, of the items whose cost price is known.
type Lost struct {
	OnWay    int64 `json:"on_way"`
	AtCounts int64 `json:"at_counts"`
	Units    int64 `json:"units"`
	// ValueKobo is the units with a cost price at that price; NoCost how
	// many had none, and count nothing in it.
	ValueKobo int64 `json:"value_kobo"`
	NoCost    int64 `json:"no_cost,omitempty"`
}

// LostTx is what was lost against each rider from a time to another, by
// when it was recorded. A rider who lost nothing is not in it. The cost is
// the item's cost price, else the last a movement of it kept.
func LostTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time) (map[uuid.UUID]Lost, error) {
	rows, err := tx.Query(ctx, `SELECT m.rider_id,
			COALESCE(sum(m.lost) FILTER (WHERE m.kind = 'lost_on_way'), 0)::bigint,
			COALESCE(sum(m.lost) FILTER (WHERE m.kind = 'counted'), 0)::bigint,
			COALESCE(sum(m.lost * c.kobo), 0)::bigint,
			COALESCE(sum(m.lost) FILTER (WHERE c.kobo IS NULL), 0)::bigint
		FROM rider_stock_moves m JOIN stock_items i ON i.tenant_id = m.tenant_id AND i.id = m.stock_item_id
		CROSS JOIN LATERAL (SELECT COALESCE(i.cost_kobo, (SELECT x.cost_kobo FROM stock_movements x WHERE x.tenant_id = m.tenant_id
			AND x.stock_item_id = m.stock_item_id AND x.cost_kobo IS NOT NULL ORDER BY x.created_at DESC LIMIT 1)) AS kobo) c
		WHERE m.tenant_id = $1 AND m.lost > 0 AND m.at >= $2 AND m.at < $3 GROUP BY m.rider_id`, tenant, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[uuid.UUID]Lost{}
	for rows.Next() {
		var rider uuid.UUID
		var l Lost
		if err := rows.Scan(&rider, &l.OnWay, &l.AtCounts, &l.ValueKobo, &l.NoCost); err != nil {
			return nil, err
		}
		l.Units = l.OnWay + l.AtCounts
		out[rider] = l
	}
	return out, rows.Err()
}

// sortDays puts the soonest out first, then those with no pace, each by
// name.
func sortDays[T any](list []T, key func(T) (*int, string)) {
	sort.SliceStable(list, func(i, j int) bool {
		da, na := key(list[i])
		db, nb := key(list[j])
		switch {
		case da != nil && db == nil:
			return true
		case da == nil && db != nil:
			return false
		case da != nil && *da != *db:
			return *da < *db
		}
		return na < nb
	})
}
