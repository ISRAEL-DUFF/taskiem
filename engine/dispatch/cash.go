package dispatch

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Cash with riders (docs/spec/ecommerce.md §10.2): the cash each rider
// took at the door and has not sent back, by how long they have held it;
// what came back today; and the owner told when a rider's oldest cash has
// been with them past the business's limit, once each time it passes.

// AlertLateCash is the kind of the alert the owner gets when a rider's
// oldest cash passes the limit.
const AlertLateCash = "dispatch.late_cash"

// DefaultLateDays is how many days a rider may hold cash before the owner
// is told, until the business sets its own; MaxLateDays the most it may
// set.
const (
	DefaultLateDays = 2
	MaxLateDays     = 30
)

// The ages cash with a rider is told in: under a day, a day to three, and
// over three days.
const (
	ageDay  = 24 * time.Hour
	ageDays = 72 * time.Hour
)

// CashAges is the cash one rider holds, by how long ago they took it: an
// order's cash is as old as its delivery.
type CashAges struct {
	RiderID uuid.UUID `json:"rider_id"`
	// UnderDayKobo was taken in the last day; DaysKobo a day to three days
	// ago; OverDaysKobo over three days ago.
	UnderDayKobo int64 `json:"under_day_kobo"`
	DaysKobo     int64 `json:"days_kobo"`
	OverDaysKobo int64 `json:"over_days_kobo"`
	// Oldest is when they took the oldest of it.
	Oldest time.Time `json:"oldest"`
	// Late: the oldest has been with them longer than the business's limit.
	Late bool `json:"late"`
}

// RiderCash is the business's cash with riders now.
type RiderCash struct {
	// Riders are the riders who hold some, the oldest cash first.
	Riders []CashAges `json:"riders"`
	// InTodayKobo is what riders sent back today, in the business's day:
	// cash handed in and transfers counted (not what was set against their
	// pay).
	InTodayKobo int64 `json:"in_today_kobo"`
	// LateDays is the business's limit: the owner is told of a rider who
	// has held cash longer.
	LateDays int `json:"late_days"`
}

// add puts what is left of one order's cash in its age.
func (c *CashAges) add(kobo int64, age time.Duration) {
	switch {
	case age < ageDay:
		c.UnderDayKobo += kobo
	case age <= ageDays:
		c.DaysKobo += kobo
	default:
		c.OverDaysKobo += kobo
	}
}

// LateDaysTx is the business's limit, in days.
func LateDaysTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (int, error) {
	days := DefaultLateDays
	err := tx.QueryRow(ctx, `SELECT cash_late_days FROM dispatch_settings WHERE tenant_id = $1`, tenant).Scan(&days)
	if errors.Is(err, pgx.ErrNoRows) {
		return DefaultLateDays, nil
	}
	return days, err
}

// SetLateDaysTx sets how many days a rider may hold cash before the owner
// is told: 1 to MaxLateDays.
func SetLateDaysTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, days int, actor string) error {
	if days < 1 || days > MaxLateDays {
		return fmt.Errorf("%w: a rider may hold cash 1 to %d days before you are told", ErrInvalid, MaxLateDays)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO dispatch_settings (tenant_id, cash_late_days) VALUES ($1, $2)
		ON CONFLICT (tenant_id) DO UPDATE SET cash_late_days = EXCLUDED.cash_late_days, updated_at = now()`, tenant, days); err != nil {
		return err
	}
	return audit(ctx, tx, tenant, "dispatch.cash_late_days", tenant.String(), map[string]any{"by": actor, "days": days})
}

// CashTx is the cash with each rider now, by its age, and what came back
// today. loc is the business's time zone, for its day.
func CashTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, now time.Time, loc *time.Location) (RiderCash, error) {
	out := RiderCash{Riders: []CashAges{}}
	var err error
	if out.LateDays, err = LateDaysTx(ctx, tx, tenant); err != nil {
		return out, err
	}
	rows, err := tx.Query(ctx, `SELECT rider_id, amount_kobo - paid_kobo, created_at FROM rider_remittances
		WHERE tenant_id = $1 AND settled_at IS NULL AND amount_kobo > paid_kobo ORDER BY created_at, id`, tenant)
	if err != nil {
		return out, err
	}
	at := map[uuid.UUID]int{}
	limit := time.Duration(out.LateDays) * 24 * time.Hour
	for rows.Next() {
		var rider uuid.UUID
		var kobo int64
		var taken time.Time
		if err := rows.Scan(&rider, &kobo, &taken); err != nil {
			rows.Close()
			return out, err
		}
		i, ok := at[rider]
		if !ok {
			i = len(out.Riders)
			at[rider] = i
			out.Riders = append(out.Riders, CashAges{RiderID: rider, Oldest: taken, Late: now.Sub(taken) > limit})
		}
		out.Riders[i].add(kobo, now.Sub(taken))
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}
	if loc == nil {
		loc = time.UTC
	}
	y, m, d := now.In(loc).Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, loc)
	err = tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_kobo), 0)::bigint FROM rider_remittance_parts
		WHERE tenant_id = $1 AND how IN ('cash', 'transfer') AND created_at >= $2 AND created_at < $3`, tenant, day, day.AddDate(0, 0, 1)).Scan(&out.InTodayKobo)
	return out, err
}

// lateCash tells the owner of each rider whose oldest cash has been with
// them longer than the business's limit: once when it passes, and again
// only after they were below it (paid it, or the limit was raised).
func (d *Dispatch) lateCash(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	now := d.now()
	cash, err := CashTx(ctx, tx, tenant, now, nil)
	if err != nil {
		return err
	}
	late := []uuid.UUID{}
	for _, c := range cash.Riders {
		if c.Late {
			late = append(late, c.RiderID)
		}
	}
	// A rider no longer late is forgotten: passing the limit again tells
	// the owner again.
	if _, err := tx.Exec(ctx, `DELETE FROM rider_cash_late WHERE tenant_id = $1 AND NOT (rider_id = ANY ($2))`, tenant, late); err != nil {
		return err
	}
	for _, c := range cash.Riders {
		if !c.Late {
			continue
		}
		var since time.Time
		err := tx.QueryRow(ctx, `INSERT INTO rider_cash_late (tenant_id, rider_id, since) VALUES ($1, $2, $3) ON CONFLICT (tenant_id, rider_id) DO NOTHING RETURNING since`,
			tenant, c.RiderID, now).Scan(&since)
		if errors.Is(err, pgx.ErrNoRows) {
			continue // told already, this time it passed
		}
		if err != nil {
			return err
		}
		r, err := d.Riders.GetTx(ctx, tx, tenant, c.RiderID)
		if err != nil {
			return err
		}
		owed := c.UnderDayKobo + c.DaysKobo + c.OverDaysKobo
		days := int(now.Sub(c.Oldest) / (24 * time.Hour))
		if _, err := alerts.TellOwners(ctx, tx, tenant, alerts.Alert{Kind: AlertLateCash, Dedup: c.RiderID.String() + ":" + since.UTC().Format(time.RFC3339Nano),
			Title: fmt.Sprintf("%s has held %s of your cash for %s", r.Name, storefront.FormatNaira(owed), daysWords(days)),
			Body: fmt.Sprintf("%s has not sent back the cash they collected at the door since %s, past your limit of %s. Ask them to send it, and record it under Agents when it comes.",
				r.Name, c.Oldest.In(lagos).Format("2 January"), daysWords(cash.LateDays)),
			Link: "/desk/agents", Detail: map[string]any{"rider": c.RiderID, "owed_kobo": owed, "days": days}}); err != nil {
			return err
		}
	}
	return nil
}

// daysWords is "1 day" or "3 days".
func daysWords(n int) string {
	if n == 1 {
		return "1 day"
	}
	return fmt.Sprintf("%d days", n)
}
