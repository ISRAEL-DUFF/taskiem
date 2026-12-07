package matching

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// A family's "I have paid" claim showing money someone explained
// (docs/spec/money-in-not-for-an-invoice.md 6.9; "As built: phase 2
// leftovers (server)"). A claim names no payment: the parent says how
// much, the day and how. When money that could be it was said not to be
// for an invoice ("Other income", "Not ours: to send back"), the claim
// shows it, with who said it and when, so the bursar can undo it and
// match the money to the student's fees.

// Claim matching windows: money that came from a day before the day the
// parent says they paid (a date typed a day late) to three days after (a
// transfer that took its time, a cheque, a weekend).
const (
	ClaimDaysBefore = 1
	ClaimDaysAfter  = 3
)

// ExplainedMoney is money in someone explained that a claim could be
// about: the explanation, and the money's channel, reference, amount and
// when it came.
type ExplainedMoney struct {
	Explanation
	Channel         string    `json:"channel"`
	Reference       string    `json:"reference"`
	ReceivedAt      time.Time `json:"received_at"`
	EntryAmountKobo *int64    `json:"entry_amount_kobo"`
}

// ExplainedNear lists money in that could be what a claim says was paid
// and that someone explained as not for an invoice: settled naira money
// in that came from ClaimDaysBefore before the day paid to ClaimDaysAfter
// after it (Lagos days), of the claimed amount (the payment's, or the
// part explained), with an explanation not undone. At most five, the
// nearest to the day first. paidOn is YYYY-MM-DD.
func ExplainedNear(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, amountKobo int64, paidOn string) ([]ExplainedMoney, error) {
	day, perr := time.Parse(time.DateOnly, paidOn)
	if perr != nil {
		return []ExplainedMoney{}, nil //nolint:nilerr // a claim's date is checked when made; one unreadable finds nothing
	}
	rows, err := tx.Query(ctx, `SELECT `+explanationCols+`, e.channel, e.reference, COALESCE(e.occurred_at, e.recorded_at), e.amount_kobo`+explanationFrom+`
		JOIN money_entries e ON e.id = x.entry_id
		WHERE x.tenant_id = $1 AND x.undoes IS NULL AND u.id IS NULL
		  AND e.direction = 'in' AND e.status = 'settled' AND e.currency = 'NGN'
		  AND (x.amount_kobo = $2 OR taskiem_money_entry_countable(e.amount_kobo, e.fee_kobo, e.net) = $2)
		  AND (COALESCE(e.occurred_at, e.recorded_at) AT TIME ZONE 'Africa/Lagos')::date BETWEEN $3::date - $4::int AND $3::date + $5::int
		ORDER BY abs((COALESCE(e.occurred_at, e.recorded_at) AT TIME ZONE 'Africa/Lagos')::date - $3::date), x.created_at DESC, x.id
		LIMIT 5`, tenant, amountKobo, day, ClaimDaysBefore, ClaimDaysAfter)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ExplainedMoney, error) {
		var m ExplainedMoney
		var d explanationDest
		err := r.Scan(append(d.to(), &m.Channel, &m.Reference, &m.ReceivedAt, &m.EntryAmountKobo)...)
		m.Explanation = d.done()
		return m, err
	})
	if err != nil {
		return nil, err
	}
	ptrs := make([]*Explanation, len(list))
	for i := range list {
		ptrs[i] = &list[i].Explanation
	}
	named(ctx, tx, tenant, ptrs)
	if list == nil {
		list = []ExplainedMoney{}
	}
	return list, nil
}
