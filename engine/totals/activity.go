package totals

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
)

// activity is one business's row (migration 02340): which days it did
// anything, and when it began and first paid. Days only, never what it did.
type activity struct {
	Tenant       uuid.UUID `json:"tenant_id"`
	ActiveDays   int       `json:"active_days"` // of the last Days
	LastDay      *string   `json:"last_day"`
	Used         []string  `json:"used"`
	TrialStarted *string   `json:"trial_started"`
	FirstPaid    *string   `json:"first_paid"`
}

// usesSQL is the days a business used each part of Taskiem, from $2 to $3.
// Orders by phone and the like are the orders part; the shop's are those a
// customer placed on it.
const usesSQL = `
	SELECT 'storefront', (created_at AT TIME ZONE 'Africa/Lagos')::date::text FROM storefront_orders WHERE tenant_id = $1 AND created_at >= $2 AND created_at < $3 AND kind NOT IN ('chat', 'trade') GROUP BY 2
	UNION ALL SELECT 'orders', (decided_at AT TIME ZONE 'Africa/Lagos')::date::text FROM storefront_orders WHERE tenant_id = $1 AND decided_at >= $2 AND decided_at < $3 GROUP BY 2
	UNION ALL SELECT 'stock', (created_at AT TIME ZONE 'Africa/Lagos')::date::text FROM stock_movements WHERE tenant_id = $1 AND created_at >= $2 AND created_at < $3 GROUP BY 2
	UNION ALL SELECT 'stock', (sold_at AT TIME ZONE 'Africa/Lagos')::date::text FROM stock_sales WHERE tenant_id = $1 AND sold_at >= $2 AND sold_at < $3 GROUP BY 2
	UNION ALL SELECT 'money', (created_at AT TIME ZONE 'Africa/Lagos')::date::text FROM customer_invoices WHERE tenant_id = $1 AND created_at >= $2 AND created_at < $3 GROUP BY 2
	UNION ALL SELECT 'money', (recorded_at AT TIME ZONE 'Africa/Lagos')::date::text FROM money_entries WHERE tenant_id = $1 AND recorded_at >= $2 AND recorded_at < $3 GROUP BY 2
	UNION ALL SELECT 'links', (created_at AT TIME ZONE 'Africa/Lagos')::date::text FROM link_messages WHERE tenant_id = $1 AND mine AND created_at >= $2 AND created_at < $3 GROUP BY 2
	UNION ALL SELECT 'links', (created_at AT TIME ZONE 'Africa/Lagos')::date::text FROM link_orders WHERE tenant_id = $1 AND created_at >= $2 AND created_at < $3 GROUP BY 2
	UNION ALL SELECT 'schools', (issued_at AT TIME ZONE 'Africa/Lagos')::date::text FROM school_receipts WHERE tenant_id = $1 AND issued_at >= $2 AND issued_at < $3 GROUP BY 2
	UNION ALL SELECT 'schools', (updated_at AT TIME ZONE 'Africa/Lagos')::date::text FROM school_scores WHERE tenant_id = $1 AND updated_at >= $2 AND updated_at < $3 GROUP BY 2
	UNION ALL SELECT 'schools', (updated_at AT TIME ZONE 'Africa/Lagos')::date::text FROM school_students WHERE tenant_id = $1 AND updated_at >= $2 AND updated_at < $3 GROUP BY 2
	UNION ALL SELECT 'ecommerce', (created_at AT TIME ZONE 'Africa/Lagos')::date::text FROM desk_orders WHERE tenant_id = $1 AND created_at >= $2 AND created_at < $3 GROUP BY 2`

// uses is the days a business used each part of Taskiem; one it did not use
// is absent.
func uses(ctx context.Context, tx pgx.Tx, id uuid.UUID, from, to time.Time) (map[areas.Area][]string, error) {
	rows, err := tx.Query(ctx, usesSQL, id, from, to)
	if err != nil {
		return nil, err
	}
	out := map[areas.Area][]string{}
	var a, day string
	_, err = pgx.ForEachRow(rows, []any{&a, &day}, func() error {
		out[areas.Area(a)] = append(out[areas.Area(a)], day)
		return nil
	})
	return out, err
}

// active marks the days a business did anything.
func active(days map[string]Figures, used map[areas.Area][]string) {
	for _, f := range days {
		if f.busy() {
			f[Active] = 1
		}
	}
	for a, on := range used {
		// A customer ordering is not the business doing anything: one that
		// answers nobody has gone quiet.
		if a == areas.Storefront {
			continue
		}
		for _, d := range on {
			if days[d] == nil {
				days[d] = Figures{}
			}
			days[d][Active] = 1
		}
	}
}

func activityOf(ctx context.Context, tx pgx.Tx, id uuid.UUID, days map[string]Figures, used map[areas.Area][]string) (*activity, error) {
	a := &activity{Tenant: id, Used: []string{}}
	for d, f := range days {
		if f[Active] != 0 {
			a.ActiveDays++
			if a.LastDay == nil || d > *a.LastDay {
				a.LastDay = &d
			}
		}
	}
	for _, x := range areas.All {
		if len(used[x]) > 0 {
			a.Used = append(a.Used, string(x))
		}
	}
	// Every subscription begins as a trial (billing.Service.Ensure). An
	// invoice of nothing, all of it credit, is not a payment.
	return a, tx.QueryRow(ctx, `SELECT
		(SELECT (created_at AT TIME ZONE 'Africa/Lagos')::date::text FROM subscriptions WHERE tenant_id = $1),
		(SELECT (min(paid_at) AT TIME ZONE 'Africa/Lagos')::date::text FROM invoices WHERE tenant_id = $1 AND status = 'paid' AND total_kobo > 0)`, id).
		Scan(&a.TrialStarted, &a.FirstPaid)
}

// Use is one part of Taskiem: businesses with it on, and those of them that
// used it in 30 days; then is 30 days before, null when that was not counted.
type Use struct {
	Area     areas.Area `json:"area"`
	On       int64      `json:"on"`
	Used     int64      `json:"used"`
	OnThen   *int64     `json:"on_then"`
	UsedThen *int64     `json:"used_then"`
}

// Uses is how many use each part, from a report over 30 days, most used first.
func (r *Report) Uses() []Use {
	out := []Use{}
	if r.Levels == nil {
		return out
	}
	for _, a := range areas.All {
		on, used := AreaPrefix+string(a), UsedPrefix+string(a)
		u := Use{Area: a, On: r.Levels[on], Used: r.Levels[used]}
		if r.LevelsThen != nil {
			n := r.LevelsThen[on]
			u.OnThen = &n
			// A figure with nobody in it is not written; a day from before
			// use was counted has it for no part.
			if slices.ContainsFunc(areas.All, func(x areas.Area) bool { _, ok := r.LevelsThen[UsedPrefix+string(x)]; return ok }) {
				m := r.LevelsThen[used]
				u.UsedThen = &m
			}
		}
		out = append(out, u)
	}
	slices.SortStableFunc(out, func(a, b Use) int { return int(b.Used - a.Used) })
	return out
}
