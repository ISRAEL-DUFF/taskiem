package moneydigest

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneyreport"
	"github.com/israel-duff/taskiem/engine/push"
)

// The morning's money on a phone (docs/spec/chat-push.md, "What a phone
// shows"): what came in and went out yesterday and the bills due soon, at
// 08:00, on the phones and browsers it is turned on (push.KindSummary, off
// until then), whichever chat apps the summary also goes to. Nothing is
// sent on a quiet morning with no bill due.

// dailyPush is the push's row in money_digests; pushHours how long after
// 08:00 it may still go: turned on in the afternoon, it starts tomorrow.
const (
	dailyPush = "daily_push"
	pushHours = 2
)

// pushDaily sends the summary to the devices that take it, and answers to
// how many businesses' it went.
func (d *Digester) pushDaily(ctx context.Context, now time.Time) (int, error) {
	if now.Hour() < DailyHour || now.Hour() >= DailyHour+pushHours {
		return 0, nil
	}
	rows, err := d.Pool.Query(ctx, `SELECT taskiem_push_summary_tenants()`)
	if err != nil {
		return 0, err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return 0, err
	}
	if tenants, err = areas.Only(ctx, d.Pool, tenants, areas.Money); err != nil {
		return 0, err
	}
	today, _ := moneyreport.Day(now)
	n := 0
	for _, t := range tenants {
		sent, err := d.pushOf(ctx, t, today.AddDate(0, 0, -1))
		if err != nil {
			if ctx.Err() != nil {
				return n, ctx.Err()
			}
			d.log().Warn("money digests: push", "tenant", t, "err", err)
		}
		if sent {
			n++
		}
	}
	return n, nil
}

func (d *Digester) pushOf(ctx context.Context, tenant uuid.UUID, day time.Time) (bool, error) {
	sent := false
	err := db.InTenantTx(ctx, d.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		name, err := activeName(ctx, tx, tenant)
		if err != nil || name == "" {
			return err
		}
		if done, err := taken(ctx, tx, tenant, dailyPush, day); err != nil || done {
			return err
		}
		s, err := moneyreport.Summarise(ctx, tx, tenant, day, day.AddDate(0, 0, 1))
		if err != nil {
			return err
		}
		bills, late, owed, err := billsDue(ctx, tx, tenant)
		if err != nil {
			return err
		}
		q := PushWords(s, bills, late, owed)
		us, err := readers(ctx, tx, tenant)
		if err != nil {
			return err
		}
		outcome := "sent"
		switch {
		case q.Title == "":
			outcome = "quiet"
		case len(us) == 0:
			outcome = "no_one"
		}
		if _, ok, err := take(ctx, tx, tenant, dailyPush, day, outcome); err != nil || !ok || outcome != "sent" {
			return err
		}
		sent = true
		return push.EnqueueTx(ctx, tx, tenant, us, q)
	})
	return sent && err == nil, err
}

// billsDue is how many bills are due within three days and how many are
// late, and what is left to pay on them all (BillsDue).
func billsDue(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (soon, late int, kobo int64, err error) {
	const today = `(now() AT TIME ZONE 'Africa/Lagos')::date`
	err = tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE due_on >= `+today+`), count(*) FILTER (WHERE due_on < `+today+`), COALESCE(sum(amount_kobo - paid_kobo), 0)::bigint FROM bills WHERE tenant_id = $1 AND status NOT IN ('paid', 'void') AND NOT voided AND pay_by IS NULL
		AND due_on IS NOT NULL AND due_on <= (now() AT TIME ZONE 'Africa/Lagos')::date + 3`, tenant).Scan(&soon, &late, &kobo)
	return soon, late, kobo, err
}

// PushWords is the summary as a phone says it: "₦214,000 came in
// yesterday", "₦96,500 went out · 4 invoices paid", "2 bills due soon,
// ₦180,000", "1 bill due soon and 2 late, ₦500,000"; no title when there is nothing to say.
func PushWords(s moneyreport.Summary, bills, late int, owed int64) push.Queued {
	q := push.Queued{Kind: push.KindSummary, Link: "/money", Tag: "money_daily", Look: push.Look{Sign: push.SignBars, Buttons: []push.Button{{Label: "See money", Link: "/money"}}}}
	var said []string
	if s.InSettled > 0 {
		said = append(said, invoicing.Naira(s.InSettled)+" came in")
	}
	if s.OutSettled > 0 {
		said = append(said, invoicing.Naira(s.OutSettled)+" went out")
	}
	switch {
	case s.InvoicesPaid == 1:
		said = append(said, "1 invoice paid")
	case s.InvoicesPaid > 1:
		said = append(said, fmt.Sprintf("%d invoices paid", s.InvoicesPaid))
	}
	many := func(n int) string {
		if n == 1 {
			return "1 bill"
		}
		return fmt.Sprintf("%d bills", n)
	}
	due := ""
	switch {
	case bills > 0 && late > 0:
		due = fmt.Sprintf("%s due soon and %d late", many(bills), late)
	case bills > 0:
		due = many(bills) + " due soon"
	case late > 0:
		due = many(late) + " late"
	}
	switch {
	case len(said) > 0:
		q.Title, q.Body = said[0]+" yesterday", strings.Join(said[1:], " · ")
		if due != "" {
			q.Look.More = due + ", " + invoicing.Naira(owed)
		}
		if q.Body == "" {
			q.Body, q.Look.More = q.Look.More, ""
		}
	case due != "":
		q.Title, q.Body = due, invoicing.Naira(owed)+" to pay"
	}
	return q
}
