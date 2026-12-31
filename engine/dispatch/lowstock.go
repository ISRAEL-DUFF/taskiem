package dispatch

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/riderstock"
)

// Stock running low (docs/spec/ecommerce.md §10.4): the owner is told when
// a product's stock lasts fewer days than the business's number, at the
// pace it was delivered over the last two weeks, and when what a rider
// holds of it does at their own pace. Once each time it falls under: one
// back at or above the number is told of again only on falling under anew.

// AlertLowStock is the kind of the alert the owner gets.
const AlertLowStock = "dispatch.stock_running_low"

// runningLow is one thing under the number: a product (no rider), or what
// a rider holds of it.
type runningLow struct {
	item, rider uuid.UUID
	name, unit  string
	count       int64
	delivered   int64
	days        int
}

// lowStock tells the owner of each product, and each rider's stock of
// one, whose days left fell under the business's number since the sweep
// last looked.
func (d *Dispatch) lowStock(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	now := d.now()
	lasts, err := riderstock.LastsTx(ctx, tx, tenant, now, lagos)
	if err != nil {
		return err
	}
	var low []runningLow
	for _, x := range lasts.Items {
		if x.Low {
			low = append(low, runningLow{item: x.StockItemID, name: x.Item, unit: x.Unit, count: x.Count, delivered: x.Delivered, days: *x.Days})
		}
	}
	for _, x := range lasts.Riders {
		if x.Low {
			low = append(low, runningLow{item: x.StockItemID, rider: x.RiderID, name: x.Item, unit: x.Unit, count: x.Count, delivered: x.Delivered, days: *x.Days})
		}
	}
	items, riders := make([]uuid.UUID, 0, len(low)), make([]uuid.UUID, 0, len(low))
	for _, x := range low {
		items, riders = append(items, x.item), append(riders, x.rider)
	}
	// What is no longer under the number is forgotten: falling under it
	// again tells the owner again.
	if _, err := tx.Exec(ctx, `DELETE FROM stock_running_low s WHERE s.tenant_id = $1 AND NOT EXISTS (
			SELECT 1 FROM unnest($2::uuid[], $3::uuid[]) AS l(item, rider)
			WHERE l.item = s.stock_item_id AND l.rider = COALESCE(s.rider_id, '00000000-0000-0000-0000-000000000000'::uuid))`, tenant, items, riders); err != nil {
		return err
	}
	for _, x := range low {
		var rider *uuid.UUID
		if x.rider != uuid.Nil {
			rider = &x.rider
		}
		var since time.Time
		err := tx.QueryRow(ctx, `INSERT INTO stock_running_low (tenant_id, stock_item_id, rider_id, since) VALUES ($1, $2, $3, $4)
			ON CONFLICT (tenant_id, stock_item_id, (COALESCE(rider_id, '00000000-0000-0000-0000-000000000000'::uuid))) DO NOTHING RETURNING since`,
			tenant, x.item, rider, now).Scan(&since)
		if errors.Is(err, pgx.ErrNoRows) {
			continue // told already, this time it fell under
		}
		if err != nil {
			return err
		}
		al := alerts.Alert{Kind: AlertLowStock, Dedup: x.item.String() + ":" + x.rider.String() + ":" + since.UTC().Format(time.RFC3339Nano),
			Detail: map[string]any{"stock_item": x.item, "count": x.count, "days": x.days, "low_days": lasts.LowDays}}
		pace := fmt.Sprintf("%s delivered in the last %d days", unitsWords(x.delivered, x.unit), riderstock.DaysWindow)
		// A line of its own in the bell for each: one line for all named only
		// the last.
		al.Group = x.item.String() + ":" + x.rider.String()
		if rider == nil {
			al.Title = runsOutWords(x.name, x.count, x.days)
			al.Body = fmt.Sprintf("You have %s, with %s. At that pace it lasts %s, under your %s. Order more, or send less to your riders.",
				unitsWords(x.count, x.unit), pace, daysLeftWords(x.days), daysWords(lasts.LowDays))
			if x.count <= 0 {
				al.Body = fmt.Sprintf("You have none left, with %s. Order more.", pace)
			}
			al.Link = "/storefront/stock"
		} else {
			r, err := d.Riders.GetTx(ctx, tx, tenant, x.rider)
			if err != nil {
				return err
			}
			al.Title = runsOutWords(r.Name+"'s "+x.name, x.count, x.days)
			al.Body = fmt.Sprintf("%s holds %s, with %s by them. At that pace it lasts %s, under your %s. Send them more under Agents.",
				r.Name, unitsWords(x.count, x.unit), pace, daysLeftWords(x.days), daysWords(lasts.LowDays))
			al.Link = "/desk/agents"
			al.Detail["rider"] = x.rider
		}
		if _, err := alerts.TellOwners(ctx, tx, tenant, al); err != nil {
			return err
		}
	}
	return nil
}

// runsOutWords is "Hair Growth Oil runs out in 3 days", "... runs out
// today" with under a day left, "... has run out" with none.
func runsOutWords(name string, count int64, days int) string {
	if count <= 0 {
		return name + " has run out"
	}
	if days <= 0 {
		return name + " runs out today"
	}
	return fmt.Sprintf("%s runs out in %s", name, daysWords(days))
}

// daysLeftWords is "3 days" or "under a day".
func daysLeftWords(days int) string {
	if days <= 0 {
		return "under a day"
	}
	return daysWords(days)
}

// unitsWords is "6 packs", or "6" for an item with no unit.
func unitsWords(n int64, unit string) string {
	if unit == "" {
		return thousands(n)
	}
	if n == 1 {
		return fmt.Sprintf("1 %s", unit)
	}
	return fmt.Sprintf("%s %ss", thousands(n), unit)
}

// thousands writes n with commas: 1,190.
func thousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		return "-" + s
	}
	return s
}
