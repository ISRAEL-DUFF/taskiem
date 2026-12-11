package moneydigest

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/moneyreport"
)

// The weekly money card (the Taskiem chat's money cards, decided with the
// founder on 10 December 2026): each Monday from 08:00 Lagos, last week's
// money, Monday to Sunday, as a card in the Taskiem chat of each person
// who gets the daily summary (Recipients, Daily: who may read invoices and
// wants the money summaries on chat). A week with no money in or out at
// all sends nothing. The week is taken once per business (money_digests,
// kind weekly, its Monday as the period), in the transaction that writes
// the cards; the api role writes them (api/chat_money_week.go), since a
// card is sealed under its member as the chat keeps every message.

// Weekly is the weekly card's digest kind.
const Weekly = "weekly"

// WeeklyDays is how many days into the week last week's card may still go
// out, when nothing ran on Monday: Monday and Tuesday.
const WeeklyDays = 2

// WeekDue is the week whose card is due at now: last week's Monday and the
// Monday after it (from, to), from 08:00 Lagos on Monday until the end of
// Tuesday; ok false otherwise.
func WeekDue(now time.Time) (from, to time.Time, ok bool) {
	now = now.In(moneyreport.Lagos)
	today, _ := moneyreport.Day(now)
	back := (int(today.Weekday()) + 6) % 7 // days since Monday
	if back >= WeeklyDays || (back == 0 && now.Hour() < DailyHour) {
		return time.Time{}, time.Time{}, false
	}
	monday := today.AddDate(0, 0, -back)
	return monday.AddDate(0, 0, -7), monday, true
}

// Silent says a week had no money in or out at all.
func Silent(s moneyreport.Summary) bool {
	return s.InSettled == 0 && s.InPending == 0 && s.OutSettled == 0 && s.OutPending == 0
}

// MoneyTenants are the active businesses that use Money: those whose
// summaries are sent.
func MoneyTenants(ctx context.Context, pool *pgxpool.Pool) ([]uuid.UUID, error) {
	rows, err := pool.Query(ctx, `SELECT tenant_id FROM taskiem_money_leak_tenants()`)
	if err != nil {
		return nil, err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	return areas.Only(ctx, pool, tenants, areas.Money)
}

// WeekTaken reports whether the business's card of the week starting
// monday was taken already.
func WeekTaken(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, monday time.Time) (bool, error) {
	return taken(ctx, tx, tenant, Weekly, monday)
}

// TakeWeek records the week's card with its outcome ("sent", "quiet" or
// "no_one"); fresh false when another replica took it first.
func TakeWeek(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, monday time.Time, outcome string) (id uuid.UUID, fresh bool, err error) {
	return take(ctx, tx, tenant, Weekly, monday, outcome)
}

// ActiveName is the business's name, or "" when it is not active.
func ActiveName(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (string, error) {
	return activeName(ctx, tx, tenant)
}
