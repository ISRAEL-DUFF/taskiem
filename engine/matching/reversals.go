package matching

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Money that went back to the payer (docs/spec/schools.md 18, decided
// 2026-10-23; docs/matching.md#money-that-went-back), for every business.
// A payment the rail returned or reversed (an entry money in with status
// reversed, naming the first: payment.returned, a POS sale reversed), or a
// refund that settled (refund.processed, naming the payment it refunds,
// by its reference or a credit's credit_id, whether or not it was first
// heard as pending or failed), is recorded once against the
// credit it takes back (money_reversals). What the credit counts for is
// then less what went back (taskiem_money_entry_reversed, 00213): its
// matches to invoices are undone, each invoice reopened; what is left of
// it, if any, is matched again by the permanent-account rule when it was
// paid into a customer's account, else waits in To match with the reason.
// The owners are told, and the people who match money. Parts counted
// towards storefront orders are taken back too (storefront.Orders.MoneyBack):
// an order that has not gone on is unpaid again, one that has is marked
// "money went back", and the owners are told either way, except of a
// refund on an order the business itself set to be refunded. What
// a person said of it (money not for an invoice, explain.go) is undone
// too, newest first.
//
// A reversal whose payment the log does not have (heard before the
// payment, or of a payment made before the connection) is recorded as
// taking back nothing and tried again, every RetryEvery for RetryFor;
// then it is closed and the owners told once (AlertUnmatched), so a
// refund Taskiem could never tie to a payment is a person's to check and
// is not looked at for ever.

// Why reversed money is held.
const (
	HeldReversed       = "the money went back to the payer"
	HeldPartlyReversed = "part of this payment went back to the payer; match what is left"
)

// AlertReversed is the kind of the alert a business gets when money it had
// counted towards invoices went back to the payer; once per reversal.
const AlertReversed = "money_reversed"

// AlertOrderReversed is the kind of the alert a business gets when money
// it had counted towards a storefront order went back to the payer; once
// per reversal and order.
const AlertOrderReversed = "order_money_reversed"

// AlertUnmatched is the kind of the alert the owners get when money that
// went back could not be tied to a payment in the money log after
// RetryFor; once per connection a day, however many there are.
const AlertUnmatched = "money_reversal_unmatched"

// How long a reversal without its payment is tried again, and how often.
const (
	RetryFor   = 7 * 24 * time.Hour
	RetryEvery = 15 * time.Minute
)

// Reversals looks at every tenant's money that went back and has not been
// looked at.
func (m *Matcher) Reversals(ctx context.Context) error {
	rows, err := m.Invoices.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_money_unreversed_tenants()`)
	if err != nil {
		return err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, t := range tenants {
		if err := m.TenantReversals(ctx, t); err != nil && ctx.Err() == nil {
			m.log().Warn("matching: reversals", "tenant", t, "err", err)
		}
	}
	return nil
}

// reversal is an entry saying money went back.
type reversal struct {
	id         uuid.UUID
	corrects   *uuid.UUID
	kind       string
	channel    string
	reference  string
	amountKobo *int64
	// credit is the rail's id for the one transfer that went back, where
	// the reversal carries it (a one-time number's).
	credit string
}

const reversalCols = `e.id, e.corrects, e.kind, e.channel, e.reference, e.amount_kobo, COALESCE(e.credit_id, '')`

func scanReversal(r pgx.CollectableRow) (reversal, error) {
	var x reversal
	return x, r.Scan(&x.id, &x.corrects, &x.kind, &x.channel, &x.reference, &x.amountKobo, &x.credit)
}

// TenantReversals looks at up to 100 of a tenant's reversals not yet
// looked at, oldest first, then at up to 100 looked at before whose
// payment was not found, the longest untried first.
func (m *Matcher) TenantReversals(ctx context.Context, tenant uuid.UUID) error {
	var list, again []reversal
	err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+reversalCols+` FROM money_entries e
			WHERE e.tenant_id = $1 AND (e.direction = 'in' AND e.status = 'reversed' OR e.kind = 'refund' AND e.status = 'settled')
			  AND NOT EXISTS (SELECT 1 FROM money_reversals r WHERE r.by_entry = e.id)
			ORDER BY e.recorded_at, e.id LIMIT 100`, tenant)
		if err != nil {
			return err
		}
		if list, err = pgx.CollectRows(rows, scanReversal); err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `SELECT `+reversalCols+` FROM money_reversals r JOIN money_entries e ON e.id = r.by_entry
			WHERE r.tenant_id = $1 AND r.entry_id IS NULL AND r.closed_at IS NULL AND (r.checked_at IS NULL OR r.checked_at < $2)
			ORDER BY r.checked_at NULLS FIRST, r.created_at, r.by_entry LIMIT 100`, tenant, m.now().Add(-RetryEvery))
		if err != nil {
			return err
		}
		again, err = pgx.CollectRows(rows, scanReversal)
		return err
	})
	if err != nil {
		return err
	}
	for _, r := range append(list, again...) {
		if err := m.reverse(ctx, tenant, r); err != nil {
			return err
		}
	}
	return nil
}

// original is the money-in entry a reversal takes back, or nil.
func original(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, r reversal) (*uuid.UUID, error) {
	// The entry it names, when that is the money that came in: a payment
	// the rail returned names it. A refund that settled names the refund's
	// first status instead (pending, failed), never the payment: followed
	// back at most a few steps, then found as a refund heard alone is.
	next := r.corrects
	for i := 0; next != nil && i < 8; i++ {
		var in bool
		var id uuid.UUID
		var corrects *uuid.UUID
		err := tx.QueryRow(ctx, `SELECT id, direction = 'in' AND status = 'settled', corrects FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant, *next).
			Scan(&id, &in, &corrects)
		if errors.Is(err, pgx.ErrNoRows) {
			break
		}
		if err != nil {
			return nil, err
		}
		if in {
			return &id, nil
		}
		next = corrects
	}
	var id uuid.UUID
	err := pgx.ErrNoRows
	if r.credit != "" {
		// The one transfer into an account number the rail names.
		err = tx.QueryRow(ctx, `SELECT id FROM money_entries WHERE tenant_id = $1 AND channel = $2 AND direction = 'in' AND status = 'settled' AND id <> $5
			AND reference = $3 AND credit_id = $4 ORDER BY recorded_at, id LIMIT 1`, tenant, r.channel, r.reference, r.credit, r.id).Scan(&id)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		// A refund (or a reversal naming no entry) names the payment by its
		// reference, or, for a credit to a permanent account, its credit_id.
		err = tx.QueryRow(ctx, `SELECT id FROM money_entries WHERE tenant_id = $1 AND channel = $2 AND direction = 'in' AND status = 'settled' AND id <> $4
			AND (credit_id = $3 OR credit_id IS NULL AND reference = $3) ORDER BY recorded_at, id LIMIT 1`, tenant, r.channel, r.reference, r.id).Scan(&id)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// undoneInvoice is an invoice whose part a reversal undid.
type undoneInvoice struct {
	number string
	part   uuid.UUID
}

// reverse records one reversal and undoes what its credit counted towards.
func (m *Matcher) reverse(ctx context.Context, tenant uuid.UUID, r reversal) error {
	var again *entry
	err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		again = nil
		orig, err := original(ctx, tx, tenant, r)
		if err != nil {
			return err
		}
		if orig != nil {
			if err := moneylog.LockEntry(ctx, tx, *orig); err != nil {
				return err
			}
		}
		now := m.now()
		tag, err := tx.Exec(ctx, `INSERT INTO money_reversals (by_entry, tenant_id, entry_id, amount_kobo, checked_at) VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
			r.id, tenant, orig, r.amountKobo, now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			// Looked at before. Recorded without its payment (the log did
			// not have it then, or the old code missed it), it is tied to
			// the payment now found, once; else tried again later, and
			// after RetryFor closed and a person told.
			var linked, closed bool
			var since time.Time
			if err := tx.QueryRow(ctx, `SELECT entry_id IS NOT NULL, closed_at IS NOT NULL, created_at FROM money_reversals WHERE tenant_id = $1 AND by_entry = $2 FOR UPDATE`,
				tenant, r.id).Scan(&linked, &closed, &since); err != nil {
				return err
			}
			switch {
			case linked || closed:
				return nil // looked at meanwhile
			case orig == nil && now.Sub(since) < RetryFor:
				_, err := tx.Exec(ctx, `UPDATE money_reversals SET checked_at = $2 WHERE by_entry = $1`, r.id, now)
				return err
			case orig == nil:
				if _, err := tx.Exec(ctx, `UPDATE money_reversals SET checked_at = $2, closed_at = $2 WHERE by_entry = $1`, r.id, now); err != nil {
					return err
				}
				return m.tellUnmatched(ctx, tx, tenant, r)
			}
			if _, err := tx.Exec(ctx, `UPDATE money_reversals SET entry_id = $2, checked_at = $3 WHERE by_entry = $1 AND entry_id IS NULL`, r.id, *orig, now); err != nil {
				return err
			}
		}
		if orig == nil {
			return nil // no credit of ours to take back yet
		}
		// Its parts towards invoices, newest first, each undone.
		rows, err := tx.Query(ctx, `SELECT p.id, p.invoice_id, i.number FROM customer_invoice_payments p JOIN customer_invoices i ON i.id = p.invoice_id
			WHERE p.tenant_id = $1 AND p.entry_id = $2 AND p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)
			ORDER BY p.created_at DESC, p.id`, tenant, *orig)
		if err != nil {
			return err
		}
		type part struct {
			id, invoice uuid.UUID
			number      string
		}
		parts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (part, error) {
			var p part
			return p, row.Scan(&p.id, &p.invoice, &p.number)
		})
		if err != nil {
			return err
		}
		var undone []undoneInvoice
		for _, p := range parts {
			if _, err := m.Invoices.UndoPayment(ctx, tx, tenant, p.invoice.String(), p.id, "system:reversal"); err != nil {
				return fmt.Errorf("undoing %s: %w", p.number, err)
			}
			undone = append(undone, undoneInvoice{number: p.number, part: p.id})
		}
		// Its parts towards orders: undone where the order can go back to
		// unpaid, else the order is marked. Before what is left is
		// worked out below.
		var orders []storefront.OrderMoneyBack
		if m.Orders != nil {
			var back *int64
			if r.amountKobo != nil {
				k := *r.amountKobo
				back = &k
			}
			if orders, err = m.Orders.MoneyBack(ctx, tx, tenant, *orig, back, "system:reversal"); err != nil {
				return fmt.Errorf("taking back from orders: %w", err)
			}
		}
		// What was said of it (not for an invoice) is undone with its
		// matches, newest first: the money is never offered again as it was.
		if _, err := undoExplanationsOf(ctx, tx, tenant, *orig, "system:reversal", now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE money_reversals SET undone = $2 WHERE by_entry = $1`, r.id, len(undone)); err != nil {
			return err
		}
		if m.Reversed != nil {
			ids := make([]uuid.UUID, len(undone))
			for i, u := range undone {
				ids[i] = u.part
			}
			if err := m.Reversed(ctx, tx, tenant, *orig, ids); err != nil {
				return err
			}
		}
		// What the credit is now.
		var considered bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_match_state WHERE entry_id = $1)`, *orig).Scan(&considered); err != nil {
			return err
		}
		left, _, err := moneylog.EntryLeft(ctx, tx, *orig)
		if err != nil {
			return err
		}
		if considered {
			// Its suggestions were for what it was: none is offered again.
			if _, err := tx.Exec(ctx, `UPDATE money_suggestions SET status = 'closed', decided_at = now() WHERE tenant_id = $1 AND entry_id = $2 AND status = 'open'`, tenant, *orig); err != nil {
				return err
			}
		}
		switch {
		case !considered:
			// Not looked at yet: matching takes it for what is left.
		case left <= 0:
			if err := setState(ctx, tx, tenant, *orig, "matched", HeldReversed); err != nil {
				return err
			}
		default:
			var how *string
			if err := tx.QueryRow(ctx, `SELECT how FROM money_entry_customers WHERE entry_id = $1`, *orig).Scan(&how); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			if how != nil && *how == "account" {
				// Paid into a customer's account: what is left is matched
				// again, oldest open invoice first, once this commits.
				e := entry{ID: *orig, AmountKobo: left}
				if err := tx.QueryRow(ctx, `SELECT channel, reference, COALESCE(account_number, '') FROM money_entries WHERE id = $1`, *orig).
					Scan(&e.Channel, &e.Reference, &e.AccountNumber); err != nil {
					return err
				}
				again = &e
			} else if err := setState(ctx, tx, tenant, *orig, "unmatched", HeldPartlyReversed); err != nil {
				return err
			}
		}
		for _, o := range orders {
			if err := m.tellOrderReversed(ctx, tx, tenant, r, o); err != nil {
				return err
			}
		}
		if len(undone) == 0 {
			return nil
		}
		return m.tellReversed(ctx, tx, tenant, r, undone)
	})
	if err != nil || again == nil {
		return err
	}
	_, err = m.permanent(ctx, tenant, *again)
	return err
}

func setState(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, state, reason string) error {
	_, err := tx.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state, held_reason) VALUES ($1, $2, $3, $4)
		ON CONFLICT (entry_id) DO UPDATE SET state = $3, held_reason = $4, considered_at = now()`, entry, tenant, state, reason)
	return err
}

// tellUnmatched tells the owners that money went back and Taskiem could
// not tie it to a payment in the money log: nothing was undone, so an
// invoice that payment paid, if any, still shows it. Once per connection
// a day.
func (m *Matcher) tellUnmatched(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, r reversal) error {
	what := "Money that went back to a payer"
	if r.kind == "refund" {
		what = "A refund"
	}
	if r.amountKobo != nil {
		what += " of " + invoicing.Naira(*r.amountKobo)
	}
	_, err := alerts.TellOwners(ctx, tx, tenant, alerts.Alert{Kind: AlertUnmatched, Dedup: r.channel + ":" + m.now().In(lagos).Format(time.DateOnly),
		Title: what + " could not be matched to a payment",
		Body: fmt.Sprintf("%s on %s (reference %s) names a payment Taskiem's money log does not have, so nothing was changed. "+
			"If that payment was counted towards an invoice some other way, undo it on the invoice.", what, r.channel, clipRef(r.reference)),
		Link: "/money", Detail: map[string]any{"channel": r.channel, "reference": clipRef(r.reference), "entry": r.id.String()}})
	return err
}

var lagos = time.FixedZone("WAT", 3600)

func clipRef(s string) string {
	if len(s) > 100 {
		return s[:100]
	}
	return s
}

// tellReversed tells the owners (alerts.TellOwners: their notifications,
// chat, and the business's alert channels) and the people who match money
// (their notifications) that invoices are open again.
func (m *Matcher) tellReversed(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, r reversal, undone []undoneInvoice) error {
	numbers := make([]string, len(undone))
	for i, u := range undone {
		numbers[i] = u.number
	}
	what := "Money went back to the payer"
	if r.kind == "refund" {
		what = "A payment was refunded"
	}
	if r.amountKobo != nil {
		what += " (" + invoicing.Naira(*r.amountKobo) + ")"
	}
	open := strings.Join(numbers, ", ")
	title := what + ": " + open + " is open again"
	if len(numbers) > 1 {
		title = what + ": " + open + " are open again"
	}
	body := "The payment that counted towards " + open + " went back to the payer, so it no longer counts: the invoice's balance is due again. " +
		"Any receipt for it no longer stands. Check the invoice, and ask the family or customer to pay again if they still owe it."
	link := "/invoices/" + numbers[0]
	al := alerts.Alert{Kind: AlertReversed, Dedup: r.id.String(), Title: title, Body: body, Link: link,
		Detail: map[string]any{"invoices": numbers, "entry": r.id.String()}}
	if _, err := alerts.TellOwners(ctx, tx, tenant, al); err != nil {
		return err
	}
	people, err := matchers(ctx, tx, tenant)
	if err != nil {
		return err
	}
	return notices.AddTx(ctx, tx, tenant, people, notices.Notice{Kind: notices.Alert, Level: notices.Warning, Title: title, Body: body, Link: link,
		Group: "reversed:" + r.id.String()})
}

// tellOrderReversed tells the owners that money counted towards an order
// went back. A refund of an order the business itself set to be refunded
// is its own doing and is not told.
func (m *Matcher) tellOrderReversed(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, r reversal, o storefront.OrderMoneyBack) error {
	if r.kind == "refund" && (o.Order.Status == "refunded" || o.Order.Status == "refund_due") {
		return nil
	}
	ref := o.Order.Reference
	what := "Money went back to the payer"
	if r.kind == "refund" {
		what = "A payment was refunded"
	}
	what += " (" + invoicing.Naira(o.Kobo) + ")"
	title := what + ": order " + ref + " is unpaid again"
	body := "The payment that counted towards order " + ref + " went back to the payer, so it no longer counts and the order is unpaid again. " +
		"Ask the customer to pay again before you go on with it."
	if !o.Reopened {
		title = what + ": order " + ref + " was already under way"
		body = "The payment that counted towards order " + ref + " went back to the payer after the order had gone on, so the order was left as it is and marked. " +
			"If it has not been handed over, hold it; ask the customer to pay again, or cancel the order."
	}
	_, err := alerts.TellOwners(ctx, tx, tenant, alerts.Alert{Kind: AlertOrderReversed, Dedup: r.id.String() + ":" + ref, Title: title, Body: body,
		Link: "/storefront/orders/" + ref, Detail: map[string]any{"order": ref, "entry": r.id.String(), "amount_kobo": o.Kobo, "reopened": o.Reopened}})
	return err
}

// matchers are the tenant's active members, not owners (told already), who
// match money: a built-in role holding invoice.manage, or a custom role
// (the Bursar) whose permissions say so.
func matchers(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]uuid.UUID, error) {
	builtin, manage := access.BuiltinNames(), access.Holding(access.InvoiceManage)
	rows, err := tx.Query(ctx, `SELECT DISTINCT ms.user_id FROM memberships ms JOIN users u ON u.id = ms.user_id
		WHERE ms.tenant_id = $1 AND u.status = 'active' AND ms.role <> 'owner'
		  AND NOT EXISTS (SELECT 1 FROM memberships o WHERE o.tenant_id = ms.tenant_id AND o.user_id = ms.user_id AND o.role = 'owner')
		  AND CASE WHEN ms.role = ANY ($2) THEN ms.role = ANY ($3)
		      ELSE EXISTS (SELECT 1 FROM roles r WHERE r.tenant_id = ms.tenant_id AND r.name = ms.role AND $4 = ANY (r.permissions)) END
		ORDER BY ms.user_id`, tenant, builtin, manage, access.InvoiceManage)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}
