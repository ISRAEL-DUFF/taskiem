// Package leaks finds money a business may be losing (decision 0045;
// docs/spec/invoices-and-money-log.md 9.1, T6; docs/leaks.md): money in
// that nothing matches after a day, overdue invoices, a payment recorded
// twice, an invoice paid more than it asked or after it was voided, a fee
// above the rate the owner agreed with a connection, and cash a rider owes
// beyond the business's limit.
//
// A leak is opened once per kind and subject (the entry or the invoice),
// shown in naira, can be assigned to a member, and is closed by a person
// as recovered (with the amount), written off or not a leak. A leak whose
// cause goes away before anyone closes it (the money is matched, the
// invoice paid) closes itself as resolved.
package leaks

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/settlements"
	"github.com/israel-duff/taskiem/engine/stock"
)

// NoLongerOwed is the note of a leak about money in that closed itself
// because the money no longer looks owed (docs/spec/
// money-in-not-for-an-invoice.md, Q6): it stays in To match, Not
// explained yet.
const NoLongerOwed = "No longer looks owed"

// UnmatchedAfter is how long money in may wait for a match before it is a
// leak.
const UnmatchedAfter = 24 * time.Hour

// Detector looks for leaks.
type Detector struct {
	Pool   *pgxpool.Pool
	Logger *slog.Logger
	Now    func() time.Time
	// Opened, when set, is told the leaks a look at a tenant opened, once
	// they are kept (the Taskiem chat's leak cards).
	Opened func(ctx context.Context, tenant uuid.UUID, opened []Leak)
}

func (d *Detector) now() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

func (d *Detector) log() *slog.Logger {
	if d.Logger != nil {
		return d.Logger
	}
	return slog.Default()
}

// Run looks every 15 minutes until ctx ends.
func (d *Detector) Run(ctx context.Context) error {
	for {
		if err := d.Tick(ctx); err != nil && ctx.Err() == nil {
			d.log().Error("leaks", "err", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(15 * time.Minute):
		}
	}
}

// Tick looks at every tenant with money or invoices.
func (d *Detector) Tick(ctx context.Context) error {
	rows, err := d.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_money_leak_tenants()`)
	if err != nil {
		return err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	// Only businesses that use Money (docs/spec/business-areas.md).
	if tenants, err = areas.Only(ctx, d.Pool, tenants, areas.Money); err != nil {
		return err
	}
	for _, t := range tenants {
		if _, err := d.Tenant(ctx, t); err != nil && ctx.Err() == nil {
			d.log().Warn("leaks", "tenant", t, "err", err)
		}
	}
	return nil
}

// naira writes kobo in SQL as the pages do: ₦25,000 or ₦25,000.50.
const naira = `('₦' || to_char(floor(%[1]s / 100), 'FM999,999,999,990') || CASE WHEN %[1]s %% 100 = 0 THEN '' ELSE '.' || lpad((%[1]s %% 100)::text, 2, '0') END)`

func nairaSQL(expr string) string { return fmt.Sprintf(naira, expr) }

// stockCostSQL is a movement's item's cost as shrinkage values it
// (stock.CostSQL), so a leak and the shrinkage report agree.
const stockCostSQL = stock.CostSQL

// A payout's company and its day, in the payout rules (s the payout, r its
// connection's reads); leftOutAfter is settlements.LeftOutAfter.
const (
	settledBy = `COALESCE(NULLIF(r.name, ''), split_part(s.channel, '/', 1))`
	settledTo = `(CASE s.destination WHEN 'balance' THEN 'balance with it' ELSE 'bank' END)`
	settledOn = `to_char(s.settled_at AT TIME ZONE 'Africa/Lagos', 'DD Mon YYYY')`
)

var leftOutAfter = fmt.Sprintf("%d hours", int(settlements.LeftOutAfter.Hours()))

// Tenant opens the tenant's new leaks, updates the amounts of open ones,
// and resolves those whose cause went away. It returns how many it
// opened.
func (d *Detector) Tenant(ctx context.Context, tenant uuid.UUID) (int, error) {
	now := d.now()
	opened := 0
	var found []Leak
	err := db.InTenantTx(ctx, d.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		found = found[:0]
		rules := []struct{ kind, query string }{
			// Money in that could be owed, after a day (docs/spec/
			// money-in-not-for-an-invoice.md 5.1): payments, credits to
			// accounts and statement lines (POS sales and cash are
			// takings), settled, in naira, with something left that
			// nothing counts and nobody explained, that matching suggested
			// an open invoice or order for, that an open invoice or order
			// is due for, whose payer paid for a customer who owes, or that
			// matching held (taskiem_money_could_be_owed). Other money is
			// not explained yet, never a leak.
			{"unmatched", `SELECT e.id::text, e.id, NULL::uuid, l.left_kobo,
				` + nairaSQL("l.left_kobo") + ` || ' came in on ' || e.channel || ' on ' || to_char(COALESCE(e.occurred_at, e.recorded_at) AT TIME ZONE 'Africa/Lagos', 'DD Mon YYYY') || ' and matches no invoice yet. ' || l.why
				FROM money_entries e JOIN money_match_state s ON s.entry_id = e.id
				CROSS JOIN LATERAL (SELECT COALESCE(taskiem_money_entry_left(e.id), 0) AS left_kobo, 
					-- named no invoice picked only for being bigger (matching.OwedWords)
					regexp_replace(taskiem_money_could_be_owed(e.id), '^It could be for .* \(it takes part payments\)\.$', 'It could be part of what a customer owes. Check who paid before you match it.') AS why) l
				WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.status = 'settled' AND e.kind IN ('payment', 'account_credit', 'statement')
				  AND e.currency = 'NGN' AND s.state IN ('unmatched', 'suggested') AND e.recorded_at < $2
				  AND l.left_kobo > 0 AND l.why IS NOT NULL
				  AND NOT EXISTS (SELECT 1 FROM money_entry_customers c WHERE c.entry_id = e.id)
				  -- Money for a voided invoice is its own leak (void_paid).
				  AND NOT EXISTS (SELECT 1 FROM customer_invoice_accounts a JOIN customer_invoices i ON i.id = a.invoice_id
				                  WHERE a.tenant_id = e.tenant_id AND a.payment_id = e.reference AND a.connector || '/' || a.connection = e.channel AND i.status = 'void')`},
			{"overdue", `SELECT i.id::text, NULL::uuid, i.id, i.total_kobo - i.paid_kobo,
				i.number || ' is overdue: ' || ` + nairaSQL("(i.total_kobo - i.paid_kobo)") + ` || ' still due since ' || to_char(i.due_on, 'DD Mon YYYY')
				FROM customer_invoices i WHERE i.tenant_id = $1 AND i.status = 'overdue'`},
			// The same reference and amount twice on one channel: one
			// movement the rail reported as two (each event is kept once by
			// its key, so two rows here are two kinds of event). Statement
			// lines are left out: the same line is kept once, and lines
			// without a reference repeat by nature (bank charges). A credit
			// to a customer's account number is known by its credit_id: the
			// reference is the account's, which takes many equal payments
			// (a student's fees).
			{"duplicate", `SELECT e.channel || '|' || e.direction || '|' || e.movement || '|' || e.amount_kobo, min(e.id::text)::uuid, NULL::uuid,
				e.amount_kobo * (count(*) - 1),
				` + nairaSQL("e.amount_kobo") + ` || ' with reference ' || e.movement || ' is on ' || e.channel || ' ' || count(*) || ' times'
				FROM (SELECT e.*, CASE WHEN e.kind = 'account_credit' THEN COALESCE(e.credit_id, e.reference)
				             -- So is a transfer into a one-time number that takes several.
				             WHEN e.kind = 'payment' AND e.credit_id IS NOT NULL THEN e.reference || ' (' || e.credit_id || ')' ELSE e.reference END AS movement
				      FROM money_entries e WHERE e.tenant_id = $1 AND e.status = 'settled' AND e.amount_kobo > 0
				        AND e.kind IN ('payment', 'account_credit', 'pos_sale', 'pos_withdrawal', 'payout')) e
				GROUP BY e.channel, e.direction, e.movement, e.amount_kobo HAVING count(*) > 1`},
			// An invoice counts no more than its total now, so the first
			// lists invoices over-counted before that (put right by undoing
			// a payment). The second is money paid into an invoice's own
			// account beyond what was due, kept as the customer's credit:
			// open while any of it is unused, so the owner sees that a
			// customer paid twice or too much.
			{"overpaid", `SELECT i.id::text, NULL::uuid, i.id, i.paid_kobo - i.total_kobo,
				i.number || ' was paid ' || ` + nairaSQL("(i.paid_kobo - i.total_kobo)") + ` || ' more than it asked for'
				FROM customer_invoices i WHERE i.tenant_id = $1 AND i.paid_kobo > i.total_kobo
				UNION ALL
				SELECT e.id::text, e.id, i.id, taskiem_money_entry_left(e.id),
				i.number || ' was paid ' || ` + nairaSQL("taskiem_money_entry_left(e.id)") + ` || ' more than it asked for; it is kept as the customer''s credit'
				FROM money_entry_customers c JOIN money_entries e ON e.id = c.entry_id
				JOIN customer_invoice_accounts a ON a.tenant_id = e.tenant_id AND a.payment_id = e.reference AND a.connector || '/' || a.connection = e.channel
				JOIN customer_invoices i ON i.id = a.invoice_id
				WHERE c.tenant_id = $1 AND c.how = 'invoice' AND COALESCE(taskiem_money_entry_left(e.id), 0) > 0`},
			// Money for a void invoice: into an account Taskiem gave for it.
			{"void_paid", `SELECT e.id::text, e.id, i.id, COALESCE(e.amount_kobo, 0),
				` + nairaSQL("COALESCE(e.amount_kobo, 0)") + ` || ' was paid for ' || i.number || ', which was voided'
				FROM money_entries e JOIN customer_invoice_accounts a ON a.tenant_id = e.tenant_id AND a.payment_id = e.reference AND a.connector || '/' || a.connection = e.channel
				JOIN customer_invoices i ON i.id = a.invoice_id
				WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.status = 'settled' AND i.status = 'void'
				-- not a cancelled order's money, gone or going back by itself
				AND NOT EXISTS (SELECT 1 FROM link_refunds r WHERE r.tenant_id = $1 AND r.entry_id = e.id AND r.status <> 'void')`},
			// A fee above the rate agreed for the connection.
			{"fee", `SELECT e.id::text, e.id, NULL::uuid, e.fee_kobo - x.expected,
				'a fee of ' || ` + nairaSQL("e.fee_kobo") + ` || ' on ' || ` + nairaSQL("e.amount_kobo") + ` || ' through ' || e.channel || ', where the agreed rate makes ' || ` + nairaSQL("x.expected") + `
				FROM money_entries e JOIN money_fee_rates r ON r.tenant_id = e.tenant_id AND r.channel = e.channel
				CROSS JOIN LATERAL (SELECT LEAST(COALESCE(r.cap_kobo, 9223372036854775807), (e.amount_kobo * r.percent_bp + 9999) / 10000 + r.flat_kobo) AS expected) x
				WHERE e.tenant_id = $1 AND e.fee_kobo IS NOT NULL AND e.amount_kobo IS NOT NULL AND e.fee_kobo > x.expected
				UNION ALL
				-- The payment did not say its fee; the payout it is in does.
				SELECT m.entry::text, m.entry, NULL::uuid, m.fee_kobo - x.expected,
				'a fee of ' || ` + nairaSQL("m.fee_kobo") + ` || ' on ' || ` + nairaSQL("m.amount_kobo") + ` || ' through ' || m.channel || ', where the agreed rate makes ' || ` + nairaSQL("x.expected") + `
				FROM (SELECT p.*, ` + settlements.EntryOf + ` AS entry FROM money_settlement_payments p WHERE p.tenant_id = $1 AND p.fee_kobo > 0) m
				JOIN money_fee_rates r ON r.tenant_id = $1 AND r.channel = m.channel
				CROSS JOIN LATERAL (SELECT LEAST(COALESCE(r.cap_kobo, 9223372036854775807), (m.amount_kobo * r.percent_bp + 9999) / 10000 + r.flat_kobo) AS expected) x
				WHERE m.fee_kobo > x.expected
				  AND NOT EXISTS (SELECT 1 FROM money_entries e WHERE COALESCE(e.corrects, e.id) = m.entry AND e.tenant_id = $1 AND e.fee_kobo IS NOT NULL)
				  AND m.entry IS NOT NULL`},
			// Cash a rider took at the door and still owes, beyond the
			// business's limit (dispatch D4); the rider's name is sealed, so
			// Riders > Owed names them.
			{"rider_owes", `SELECT m.rider_id::text, NULL::uuid, NULL::uuid, sum(m.amount_kobo - m.paid_kobo),
				'a rider owes ' || ` + nairaSQL("sum(m.amount_kobo - m.paid_kobo)") + ` || ' in cash taken at the door since ' || to_char(min(m.created_at) AT TIME ZONE 'Africa/Lagos', 'DD Mon YYYY') || ', above your limit of ' || ` + nairaSQL("COALESCE(s.owe_limit_kobo, 2000000)") + `
				FROM rider_remittances m LEFT JOIN dispatch_settings s ON s.tenant_id = m.tenant_id
				WHERE m.tenant_id = $1 AND m.settled_at IS NULL
				GROUP BY m.rider_id, s.owe_limit_kobo HAVING sum(m.amount_kobo - m.paid_kobo) > COALESCE(s.owe_limit_kobo, 2000000)`},
			// Stock (stock K4): a sale of more than the shelf had (never a
			// number taken off by hand, where nothing was sold), a count
			// below zero in the table, and a count's loss above the
			// business's limit (₦5,000 unless set), each valued at the
			// item's cost when it moved (else its last known cost; units
			// only where it has none). They stay until closed.
			{"stock_short", `SELECT m.id::text, NULL::uuid, NULL::uuid, m.short * ` + stockCostSQL + `,
				'sold ' || m.short || ' more ' || m.item || ' than the stock held' || COALESCE(' (' || m.reference || ')', '') || ', worth ' || ` + nairaSQL("(m.short * "+stockCostSQL+")") + ` || ' at cost'
				FROM stock_movements m WHERE m.tenant_id = $1 AND m.short > 0 AND m.reason IN ('sale', 'order')`},
			{"stock_negative", `SELECT m.id::text, NULL::uuid, NULL::uuid, -m.count_after * ` + stockCostSQL + `,
				m.item || ' went below zero (' || m.count_after || ') in your table, worth ' || ` + nairaSQL("(-m.count_after * "+stockCostSQL+")") + ` || ' at cost'
				FROM stock_movements m WHERE m.tenant_id = $1 AND m.count_after < 0`},
			{"stock_count", `SELECT m.id::text, NULL::uuid, NULL::uuid, -m.change * ` + stockCostSQL + `,
				'a count found ' || -m.change || ' ' || m.item || ' fewer than recorded' || COALESCE(' (' || m.reference || ')', '') || ', worth ' || ` + nairaSQL("(-m.change * "+stockCostSQL+")") + ` || ' at cost'
				FROM stock_movements m LEFT JOIN stock_settings ss ON ss.tenant_id = m.tenant_id
				WHERE m.tenant_id = $1 AND m.reason = 'count' AND m.change < 0
				  AND (` + stockCostSQL + ` = 0 OR -m.change * ` + stockCostSQL + ` > COALESCE(ss.count_limit_kobo, 500000))`},
			// Payouts to the bank (docs/spec/reconciliation-plan.md, R1): one a
			// working day past its day or that failed, as the payment company
			// itself says; one it says it made and the owner says did not
			// arrive; and a sale in none of its payouts, though payments days
			// newer are.
			{"payout_late", `SELECT s.id::text || ':' || s.status, NULL::uuid, NULL::uuid, s.net_kobo,
				CASE WHEN s.status = 'failed' THEN ` + settledBy + ` || ' says its payout of ' || ` + nairaSQL("s.net_kobo") + ` || ' to your ' || ` + settledTo + ` || ' failed on ' || ` + settledOn + `
				ELSE ` + nairaSQL("s.net_kobo") + ` || ' from ' || ` + settledBy + ` || ' was due in your ' || ` + settledTo + ` || ' on ' || ` + settledOn + ` || ' and it does not say it has paid it' END
				FROM money_settlements s LEFT JOIN money_settlement_reads r ON r.tenant_id = s.tenant_id AND r.channel = s.channel
				WHERE s.tenant_id = $1 AND s.currency = 'NGN' AND s.net_kobo > 0 AND s.read_at > now() - interval '3 days'
				  AND (` + settlements.NotSentAgain + ` OR s.status = 'pending' AND (s.settled_at AT TIME ZONE 'Africa/Lagos')::date < $2::date AND ` + settlements.Connected("s") + `)`},
			{"payout_missing", `SELECT s.id::text || ':' || floor(extract(epoch FROM s.missing_at))::bigint, NULL::uuid, NULL::uuid, s.net_kobo,
				` + settledBy + ` || ' says it paid ' || ` + nairaSQL("s.net_kobo") + ` || ' to your bank on ' || ` + settledOn + ` || ', and you said it did not arrive. Ask it about payout ' || s.settlement_id
				FROM money_settlements s LEFT JOIN money_settlement_reads r ON r.tenant_id = s.tenant_id AND r.channel = s.channel
				WHERE s.tenant_id = $1 AND s.currency = 'NGN' AND s.net_kobo > 0 AND s.missing_at IS NOT NULL AND s.status IN ('paid', 'unknown')`},
			// A sale on a terminal whose company pays each into the business's
			// account with it, that the business says did not reach it.
			{"sale_missing", `SELECT x.entry_id::text || ':' || floor(extract(epoch FROM x.missing_at))::bigint, x.entry_id, NULL::uuid, x.kobo,
				x.name || ' says a sale of ' || ` + nairaSQL("x.kobo") + ` || ' on ' || to_char(x.at AT TIME ZONE 'Africa/Lagos', 'DD Mon YYYY') || ' was paid, and you said it did not reach your ' || x.name || ' account. Ask it about ' || x.reference
				FROM (` + settlements.MissingSQL + `) x`},
			{"not_paid_out", `SELECT u.entry_id::text, u.entry_id, NULL::uuid, u.kobo,
				` + nairaSQL("u.kobo") + ` || ' a customer paid through ' || u.name || ' on ' || to_char(u.at AT TIME ZONE 'Africa/Lagos', 'DD Mon YYYY') || ' (' || u.reference || ') is in none of its payouts, though later payments are'
				FROM (` + settlements.UnpaidSQL + `) u
				WHERE u.at < (SELECT max(p.occurred_at) FROM money_settlement_payments p JOIN money_settlements s ON s.id = p.settlement AND s.status = 'paid'
				               WHERE p.tenant_id = $1 AND p.channel = u.channel) - interval '` + leftOutAfter + `'`},
		}
		// A payout or a sale the company was not heard of lately, or not
		// whole, is not one that is fine now: its leak stays open until it
		// is seen to be. A payout that failed stays until it is sent again,
		// a late one until the company says it paid it or, answering, no
		// longer lists it, and a sale left out until a payout has it. Of a
		// company no longer connected nothing more is heard, so a late one
		// closes, saying so.
		unsure := map[string]string{
			"payout_late": `SELECT s.id::text || ':' || s.status FROM money_settlements s LEFT JOIN money_settlement_reads r ON r.tenant_id = s.tenant_id AND r.channel = s.channel
				WHERE s.tenant_id = $1 AND s.net_kobo > 0 AND (s.status = 'failed' AND NOT ` + settlements.SentAgain + `
				   OR s.status = 'pending' AND (s.settled_at AT TIME ZONE 'Africa/Lagos')::date < $2::date AND s.read_at > r.last_ok_at - interval '3 days' AND ` + settlements.Connected("s") + `)`,
			"not_paid_out": `SELECT u.entry_id::text FROM (` + settlements.MaybeUnpaidSQL + `) u`,
		}
		current := map[string]map[string]bool{}
		for _, f := range rules {
			args := []any{tenant}
			switch {
			case f.kind == "payout_late":
				args = append(args, settlements.LateBefore(now))
			case strings.Contains(f.query, "$2"):
				args = append(args, now.Add(-UnmatchedAfter))
			}
			rows, err := tx.Query(ctx, f.query, args...)
			if err != nil {
				return fmt.Errorf("%s: %w", f.kind, err)
			}
			type hit struct {
				subject string
				entry   *uuid.UUID
				invoice *uuid.UUID
				amount  int64
				detail  string
			}
			hits, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (hit, error) {
				var h hit
				return h, r.Scan(&h.subject, &h.entry, &h.invoice, &h.amount, &h.detail)
			})
			if err != nil {
				return fmt.Errorf("%s: %w", f.kind, err)
			}
			current[f.kind] = map[string]bool{}
			for _, h := range hits {
				current[f.kind][h.subject] = true
				if len(h.detail) > 300 {
					h.detail = h.detail[:300]
				}
				id := uuid.New()
				tag, err := tx.Exec(ctx, `INSERT INTO money_leaks (id, tenant_id, kind, subject, entry_id, invoice_id, amount_kobo, detail, opened_at)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) ON CONFLICT (tenant_id, kind, subject) DO NOTHING`,
					id, tenant, f.kind, h.subject, h.entry, h.invoice, h.amount, h.detail, now)
				if err != nil {
					return err
				}
				if tag.RowsAffected() == 0 && reopens[f.kind] {
					// Closed by itself, and its cause is back.
					l, err := scan(tx.QueryRow(ctx, `UPDATE money_leaks SET status = 'open', closed_at = NULL, closed_by = NULL, note = NULL, amount_kobo = $4, detail = $5
						WHERE tenant_id = $1 AND kind = $2 AND subject = $3 AND status = 'resolved' AND closed_by = 'system:leaks' RETURNING `+plain,
						tenant, f.kind, h.subject, h.amount, h.detail))
					if err == nil {
						if _, err := tx.Exec(ctx, `INSERT INTO money_leak_events (id, tenant_id, leak_id, action, by, at) VALUES ($1, $2, $3, 'reopened', 'system:leaks', $4)`,
							uuid.Must(uuid.NewV7()), tenant, l.ID, now); err != nil {
							return err
						}
						opened++
						found = append(found, l)
						continue
					}
					if !errors.Is(err, pgx.ErrNoRows) {
						return err
					}
				}
				if tag.RowsAffected() == 1 {
					opened++
					found = append(found, Leak{ID: id, Kind: f.kind, EntryID: h.entry, InvoiceID: h.invoice, AmountKobo: h.amount, Detail: h.detail, Status: "open", OpenedAt: now})
					continue
				}
				// Still open: the amount may have moved (a part payment).
				if _, err := tx.Exec(ctx, `UPDATE money_leaks SET amount_kobo = $4, detail = $5 WHERE tenant_id = $1 AND kind = $2 AND subject = $3 AND status = 'open'`,
					tenant, f.kind, h.subject, h.amount, h.detail); err != nil {
					return err
				}
			}
			if q := unsure[f.kind]; q != "" {
				rows, err := tx.Query(ctx, q, args...)
				if err != nil {
					return fmt.Errorf("%s: %w", f.kind, err)
				}
				list, err := pgx.CollectRows(rows, pgx.RowTo[string])
				if err != nil {
					return fmt.Errorf("%s: %w", f.kind, err)
				}
				for _, s := range list {
					current[f.kind][s] = true
				}
			}
		}
		// Open leaks whose cause went away close themselves. A leak about
		// money in says why: someone said what it was, or it no longer
		// looks owed (the leak rule changed, or what it could be for was
		// paid or closed), unless it was matched.
		rows, err := tx.Query(ctx, `SELECT l.id, l.kind, l.subject, COALESCE(x.by, 'system:leaks'), COALESCE(x.note, ''),
				l.kind = 'unmatched' AND l.entry_id IS NOT NULL AND x.by IS NULL AND COALESCE(taskiem_money_entry_left(l.entry_id), 0) > 0
				  AND NOT EXISTS (SELECT 1 FROM money_entry_customers c WHERE c.entry_id = l.entry_id),
				COALESCE(CASE WHEN l.kind = 'payout_late' THEN (SELECT `+settledBy+` || ' is not connected now, so Taskiem cannot see whether it paid this'
					FROM money_settlements s LEFT JOIN money_settlement_reads r ON r.tenant_id = s.tenant_id AND r.channel = s.channel
					WHERE s.tenant_id = l.tenant_id AND s.id::text = split_part(l.subject, ':', 1) AND s.status = 'pending' AND NOT `+settlements.Connected("s")+`) END, '')
			FROM money_leaks l LEFT JOIN LATERAL (
				SELECT r.by, 'Said it was ' || CASE r.reason WHEN 'owner_money' THEN 'the owner''s money' WHEN 'loan' THEN 'a loan'
					WHEN 'own_transfer' THEN 'from our own account' WHEN 'settlement' THEN 'a payout of sales already counted' WHEN 'sale' THEN 'a sale with no invoice'
					WHEN 'not_ours' THEN 'not ours, to send back' ELSE '“' || r.words || '”' END AS note
				FROM money_entry_reasons r WHERE l.kind = 'unmatched' AND r.entry_id = l.entry_id AND r.undoes IS NULL
				  AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.undoes = r.id)
				ORDER BY r.created_at DESC LIMIT 1) x ON true
			WHERE l.tenant_id = $1 AND l.status = 'open'`, tenant)
		if err != nil {
			return err
		}
		type open struct {
			id                      uuid.UUID
			kind, subject, by, note string
			unowed                  bool
			unheard                 string
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (open, error) {
			var o open
			return o, r.Scan(&o.id, &o.kind, &o.subject, &o.by, &o.note, &o.unowed, &o.unheard)
		})
		if err != nil {
			return err
		}
		for _, o := range list {
			if current[o.kind][o.subject] {
				continue
			}
			if o.unowed {
				o.note = NoLongerOwed
			}
			if o.unheard != "" {
				o.note = o.unheard
			}
			if _, err := tx.Exec(ctx, `UPDATE money_leaks SET status = 'resolved', closed_at = $3, closed_by = $4, note = COALESCE(NULLIF($5, ''), note) WHERE tenant_id = $1 AND id = $2`,
				tenant, o.id, now, o.by, o.note); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil && len(found) > 0 && d.Opened != nil {
		d.Opened(ctx, tenant, found)
	}
	return opened, err
}

// Leak is a leak as the pages show it.
type Leak struct {
	ID            uuid.UUID  `json:"id"`
	Kind          string     `json:"kind"`
	EntryID       *uuid.UUID `json:"entry_id,omitempty"`
	InvoiceID     *uuid.UUID `json:"invoice_id,omitempty"`
	AmountKobo    int64      `json:"amount_kobo"`
	Detail        string     `json:"detail"`
	Status        string     `json:"status"`
	AssignedTo    *uuid.UUID `json:"assigned_to,omitempty"`
	RecoveredKobo *int64     `json:"recovered_kobo,omitempty"`
	Note          string     `json:"note,omitempty"`
	OpenedAt      time.Time  `json:"opened_at"`
	ClosedAt      *time.Time `json:"closed_at,omitempty"`
	ClosedBy      string     `json:"closed_by,omitempty"`
	// ReopenedAt and ReopenedBy: the last time a person undid a close of
	// it (Reopen), kept in its history (money_leak_events).
	ReopenedAt *time.Time `json:"reopened_at,omitempty"`
	ReopenedBy string     `json:"reopened_by,omitempty"`
}

const cols = `id, kind, entry_id, invoice_id, amount_kobo, detail, status, assigned_to, recovered_kobo, COALESCE(note, ''), opened_at, closed_at, COALESCE(closed_by, ''),
	r.at, COALESCE(r.by, '')`

// plain is cols without the last reopen.
const plain = `id, kind, entry_id, invoice_id, amount_kobo, detail, status, assigned_to, recovered_kobo, COALESCE(note, ''), opened_at, closed_at, COALESCE(closed_by, ''),
	NULL::timestamptz, ''`

// reopens are the kinds of leak opened again when one that closed by itself
// has its cause back: what a payment company says of a payout can change.
var reopens = map[string]bool{"payout_late": true, "payout_missing": true, "sale_missing": true, "not_paid_out": true}

// from is the leaks with their last reopen.
const from = `money_leaks LEFT JOIN LATERAL (SELECT e.at, e.by FROM money_leak_events e
	WHERE e.tenant_id = money_leaks.tenant_id AND e.leak_id = money_leaks.id AND e.action = 'reopened' ORDER BY e.at DESC LIMIT 1) r ON true`

func scan(r pgx.Row) (Leak, error) {
	var l Leak
	err := r.Scan(&l.ID, &l.Kind, &l.EntryID, &l.InvoiceID, &l.AmountKobo, &l.Detail, &l.Status, &l.AssignedTo, &l.RecoveredKobo, &l.Note, &l.OpenedAt, &l.ClosedAt, &l.ClosedBy,
		&l.ReopenedAt, &l.ReopenedBy)
	return l, err
}

// List lists a tenant's leaks: status "open" (the default), "closed", or
// "all"; newest first.
func List(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, status string, limit int) ([]Leak, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	where := `status = 'open'`
	switch status {
	case "closed":
		where = `status <> 'open'`
	case "all":
		where = `true`
	}
	rows, err := tx.Query(ctx, `SELECT `+cols+` FROM `+from+` WHERE tenant_id = $1 AND `+where+` ORDER BY opened_at DESC, id LIMIT $2`, tenant, limit)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Leak, error) { return scan(r) })
	if out == nil {
		out = []Leak{}
	}
	return out, err
}

// Totals are what the Money page shows of leaks.
type Totals struct {
	Open          int   `json:"open"`
	OpenKobo      int64 `json:"open_kobo"`
	RecoveredKobo int64 `json:"recovered_kobo"`
}

// Sum is a tenant's open leaks and the amount recovered.
func Sum(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (Totals, error) {
	var t Totals
	err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'open'), COALESCE(sum(amount_kobo) FILTER (WHERE status = 'open'), 0),
		COALESCE(sum(recovered_kobo) FILTER (WHERE status = 'recovered'), 0) FROM money_leaks WHERE tenant_id = $1`, tenant).Scan(&t.Open, &t.OpenKobo, &t.RecoveredKobo)
	return t, err
}

// Errors of the lifecycle.
var (
	ErrNotFound = errors.New("leaks: no such leak")
	ErrState    = errors.New("leaks: the leak is closed")
	ErrInvalid  = errors.New("leaks: invalid")
	// ErrNotReopened is a reopen refused: the leak is open, closed itself,
	// or was closed more than UndoFor ago. Its words say which.
	ErrNotReopened = errors.New("leaks: not reopened")
)

// UndoFor is how long after a person closed a leak the close can be
// undone (Reopen).
const UndoFor = 24 * time.Hour

// Assign gives an open leak to a member (uuid.Nil: to no one).
func Assign(ctx context.Context, tx pgx.Tx, tenant, id, member uuid.UUID) (Leak, error) {
	var to *uuid.UUID
	if member != uuid.Nil {
		to = &member
	}
	return change(ctx, tx, tenant, id, func() (string, []any) {
		return `assigned_to = $3`, []any{to}
	})
}

// Close closes an open leak: recovered (with the amount got back),
// written_off or not_a_leak, with an optional note.
func Close(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, status string, recoveredKobo *int64, note, by string, now time.Time) (Leak, error) {
	switch status {
	case "recovered":
		if recoveredKobo == nil || *recoveredKobo <= 0 {
			return Leak{}, fmt.Errorf("%w: say how much was recovered", ErrInvalid)
		}
	case "written_off", "not_a_leak":
		recoveredKobo = nil
	default:
		return Leak{}, fmt.Errorf("%w: a leak is closed as recovered, written_off or not_a_leak", ErrInvalid)
	}
	if len(note) > 500 {
		return Leak{}, fmt.Errorf("%w: the note is at most 500 characters", ErrInvalid)
	}
	if recoveredKobo != nil {
		var amount int64
		err := tx.QueryRow(ctx, `SELECT amount_kobo FROM money_leaks WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&amount)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Leak{}, err
		}
		if err == nil && amount > 0 && *recoveredKobo > amount {
			return Leak{}, fmt.Errorf("%w: the leak was %s, so no more than that was recovered", ErrInvalid, invoicing.Naira(amount))
		}
	}
	l, err := change(ctx, tx, tenant, id, func() (string, []any) {
		return `status = $3, recovered_kobo = $4, note = NULLIF($5, ''), closed_at = $6, closed_by = $7`, []any{status, recoveredKobo, note, now, by}
	})
	if err != nil {
		return l, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO money_leak_events (id, tenant_id, leak_id, action, status, recovered_kobo, note, by, at)
		VALUES ($1, $2, $3, 'closed', $4, $5, NULLIF($6, ''), $7, $8)`, uuid.Must(uuid.NewV7()), tenant, id, status, recoveredKobo, note, by, now); err != nil {
		return Leak{}, err
	}
	return l, nil
}

// Reopen undoes a person's close of a leak, within UndoFor of it: the
// leak is open again, as it was before (its outcome, amount recovered and
// note cleared from the leak), and the reopen is kept in its history
// beside the close, which stays there.
func Reopen(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, by string, now time.Time) (Leak, error) {
	l, err := scan(tx.QueryRow(ctx, `SELECT `+cols+` FROM `+from+` WHERE tenant_id = $1 AND id = $2 FOR UPDATE OF money_leaks`, tenant, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Leak{}, ErrNotFound
	}
	if err != nil {
		return Leak{}, err
	}
	switch {
	case l.Status == "open":
		return Leak{}, fmt.Errorf("%w: this leak is open, so there is no close to undo", ErrNotReopened)
	case l.Status == "resolved":
		return Leak{}, fmt.Errorf("%w: this leak closed by itself when its cause went away, so there is no close to undo", ErrNotReopened)
	case l.ClosedAt == nil || now.Sub(*l.ClosedAt) > UndoFor:
		return Leak{}, fmt.Errorf("%w: a close can be undone for 24 hours, and this leak was closed more than 24 hours ago", ErrNotReopened)
	}
	if _, err := tx.Exec(ctx, `UPDATE money_leaks SET status = 'open', recovered_kobo = NULL, note = NULL, closed_at = NULL, closed_by = NULL WHERE tenant_id = $1 AND id = $2`,
		tenant, id); err != nil {
		return Leak{}, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO money_leak_events (id, tenant_id, leak_id, action, by, at) VALUES ($1, $2, $3, 'reopened', $4, $5)`,
		uuid.Must(uuid.NewV7()), tenant, id, by, now); err != nil {
		return Leak{}, err
	}
	return Get(ctx, tx, tenant, id)
}

// Get reads one leak.
func Get(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (Leak, error) {
	l, err := scan(tx.QueryRow(ctx, `SELECT `+cols+` FROM `+from+` WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Leak{}, ErrNotFound
	}
	return l, err
}

// Event is a person's close or reopen of a leak, as its history keeps it.
type Event struct {
	Action        string    `json:"action"`
	Status        string    `json:"status,omitempty"`
	RecoveredKobo *int64    `json:"recovered_kobo,omitempty"`
	Note          string    `json:"note,omitempty"`
	By            string    `json:"by"`
	At            time.Time `json:"at"`
}

// History is a leak's closes and reopens, oldest first.
func History(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) ([]Event, error) {
	rows, err := tx.Query(ctx, `SELECT action, COALESCE(status, ''), recovered_kobo, COALESCE(note, ''), by, at FROM money_leak_events
		WHERE tenant_id = $1 AND leak_id = $2 ORDER BY at, id`, tenant, id)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Event, error) {
		var e Event
		return e, r.Scan(&e.Action, &e.Status, &e.RecoveredKobo, &e.Note, &e.By, &e.At)
	})
	if out == nil {
		out = []Event{}
	}
	return out, err
}

func change(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, set func() (string, []any)) (Leak, error) {
	l, err := scan(tx.QueryRow(ctx, `SELECT `+cols+` FROM `+from+` WHERE tenant_id = $1 AND id = $2 FOR UPDATE OF money_leaks`, tenant, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Leak{}, ErrNotFound
	}
	if err != nil {
		return Leak{}, err
	}
	if l.Status != "open" {
		return Leak{}, fmt.Errorf("%w (%s)", ErrState, l.Status)
	}
	q, args := set()
	if _, err := tx.Exec(ctx, `UPDATE money_leaks SET `+q+` WHERE tenant_id = $1 AND id = $2`, append([]any{tenant, id}, args...)...); err != nil {
		return Leak{}, err
	}
	return Get(ctx, tx, tenant, id)
}

// FeeRate is the fee agreed with a connection: percent (in basis points
// of the amount) plus a flat fee, up to a cap.
type FeeRate struct {
	Channel   string `json:"channel"`
	PercentBP int    `json:"percent_bp"`
	FlatKobo  int64  `json:"flat_kobo"`
	CapKobo   *int64 `json:"cap_kobo,omitempty"`
}

// FeeRates lists a tenant's agreed fees.
func FeeRates(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]FeeRate, error) {
	rows, err := tx.Query(ctx, `SELECT channel, percent_bp, flat_kobo, cap_kobo FROM money_fee_rates WHERE tenant_id = $1 ORDER BY channel`, tenant)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (FeeRate, error) {
		var f FeeRate
		return f, r.Scan(&f.Channel, &f.PercentBP, &f.FlatKobo, &f.CapKobo)
	})
	if out == nil {
		out = []FeeRate{}
	}
	return out, err
}

// RemoveFeeRate takes the fee agreed for a connection away: its fees are
// no longer checked, and its open leaks of fees close at the next look.
func RemoveFeeRate(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel string) error {
	tag, err := tx.Exec(ctx, `DELETE FROM money_fee_rates WHERE tenant_id = $1 AND channel = $2`, tenant, channel)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// SetFeeRate sets the fee agreed for a connection.
func SetFeeRate(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, f FeeRate) error {
	if f.Channel == "" || len(f.Channel) > 200 || f.PercentBP < 0 || f.PercentBP > 10000 || f.FlatKobo < 0 || (f.CapKobo != nil && *f.CapKobo < 0) {
		return fmt.Errorf("%w: a rate needs its connection, a percent from 0 to 100, and amounts not below zero", ErrInvalid)
	}
	_, err := tx.Exec(ctx, `INSERT INTO money_fee_rates (tenant_id, channel, percent_bp, flat_kobo, cap_kobo) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (tenant_id, channel) DO UPDATE SET percent_bp = $3, flat_kobo = $4, cap_kobo = $5, updated_at = now()`,
		tenant, f.Channel, f.PercentBP, f.FlatKobo, f.CapKobo)
	return err
}
