package receipts

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Receipts for the payments counted before receipts were issued
// (docs/spec/invoices-and-money-log.md §6.8; migration 01498): each such
// payment part of an invoice or an order, and each order paid with no
// money log entry, gets its receipt once, in the order they were paid,
// numbered by the year (Lagos's) each was paid in. Nothing is sent into
// any chat: each is written told (and a part since undone, voided and its
// voiding told). A school's term invoice keeps its own receipts and gets
// none here. Running it again issues nothing more.

// Backfilled is what a backfill did.
type Backfilled struct {
	Issued int `json:"issued"`
	Voided int `json:"voided"`
}

// BackfillBy is who a backfilled receipt was issued by.
const BackfillBy = "system:receipts-backfill"

type pastPart struct {
	invoice, order *uuid.UUID
	key            string
	part           *uuid.UUID
	amount, total  int64
	left           int64
	method, detail string
	paidAt         time.Time
	subject        string
	undone         bool
	refunded       bool
}

// ErrTooMany: a business has more past payments than a live receipt
// waits for (catchUp); the sweep issues them.
var ErrTooMany = errors.New("receipts: too many past payments to issue their receipts now")

// CatchUpMost is the most past payments a business's first live receipt
// issues the receipts of first (catchUp); more are left to the sweep.
const CatchUpMost = 500

// catchUp issues the business's past payments' receipts, while it is
// still due them (receipt_backfill_due), before its live receipt is
// numbered: in a savepoint, never failing the payment being counted. Not
// when the sweep is at it (its lock taken: the live number waits for the
// sweep's on the counter's row, so it follows them all the same), nor for
// more than CatchUpMost: those the sweep issues in their own series
// (RCT-YYYY-Pnnnn), so past and live numbers never interleave.
func catchUp(ctx context.Context, tx pgx.Tx, v Sealer, tenant uuid.UUID) {
	sp, err := tx.Begin(ctx)
	if err != nil {
		return
	}
	var before time.Time
	if err := sp.QueryRow(ctx, `SELECT before FROM receipt_backfill_due WHERE tenant_id = $1`, tenant).Scan(&before); err != nil {
		_ = sp.Rollback(ctx) // none due (or not to be read: left to the sweep)
		return
	}
	var got bool
	if err := sp.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(hashtextextended('taskiem receipt backfill ' || $1::text, 0))`, tenant).Scan(&got); err != nil || !got {
		_ = sp.Rollback(ctx)
		return
	}
	if _, err := backfill(ctx, sp, v, tenant, before, CatchUpMost); err != nil {
		_ = sp.Rollback(ctx)
		return
	}
	if _, err := sp.Exec(ctx, `DELETE FROM receipt_backfill_due WHERE tenant_id = $1`, tenant); err != nil {
		_ = sp.Rollback(ctx)
		return
	}
	_ = sp.Commit(ctx)
}

// Backfill issues the receipts of a business's payments counted before
// before (the time the backfill was set to run) that have none. Where a
// live receipt of the business was numbered already, they are numbered
// in their own series, RCT-YYYY-Pnnnn, after it.
func Backfill(ctx context.Context, tx pgx.Tx, v Sealer, tenant uuid.UUID, before time.Time) (Backfilled, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('taskiem receipt backfill ' || $1::text, 0))`, tenant); err != nil {
		return Backfilled{}, err
	}
	return backfill(ctx, tx, v, tenant, before, 0)
}

// backfill is Backfill under its lock; most (when not 0) refuses more
// past payments than that (ErrTooMany), issuing none.
func backfill(ctx context.Context, tx pgx.Tx, v Sealer, tenant uuid.UUID, before time.Time, most int) (Backfilled, error) {
	var out Backfilled
	if v == nil {
		return out, errors.New("receipts: no vault to seal the receipts' tokens")
	}
	var parts []pastPart
	// An invoice's parts: still to pay after each, of the parts counted
	// (not undone) up to it, in the order they were counted.
	rows, err := tx.Query(ctx, `WITH p AS (
			SELECT p.id, p.invoice_id, p.amount_kobo, p.created_at, p.by, p.entry_id, COALESCE(p.connection, '') AS connection, p.payment_id,
			       EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id) AS undone
			  FROM customer_invoice_payments p WHERE p.tenant_id = $1 AND p.undoes IS NULL),
		  q AS (
			SELECT p.*, i.total_kobo, i.subject_id,
			       i.total_kobo - sum(CASE WHEN p.undone THEN 0 ELSE p.amount_kobo END) OVER (PARTITION BY p.invoice_id ORDER BY p.created_at, p.id) AS left_kobo
			  FROM p JOIN customer_invoices i ON i.tenant_id = $1 AND i.id = p.invoice_id)
		SELECT q.id, q.invoice_id, q.amount_kobo, q.total_kobo, GREATEST(q.left_kobo, 0), q.created_at, q.by, q.connection, q.payment_id, q.undone, q.subject_id,
		       COALESCE(e.channel, ''), COALESCE(e.kind, ''), COALESCE(e.occurred_at, e.recorded_at), COALESCE(e.reference, ''),
		       COALESCE((SELECT a.bank_name FROM customer_invoice_accounts a WHERE a.tenant_id = e.tenant_id AND a.payment_id = e.reference AND a.bank_name <> '' LIMIT 1),
		         (SELECT c.bank_name FROM customer_accounts c WHERE c.tenant_id = e.tenant_id AND c.channel = e.channel AND c.bank_name <> ''
		             AND (c.reference = e.reference OR c.account_number = e.account_number) LIMIT 1), '')
		  FROM q LEFT JOIN money_entries e ON e.id = q.entry_id
		 WHERE q.created_at < $2
		   AND NOT EXISTS (SELECT 1 FROM school_term_invoices s WHERE s.tenant_id = $1 AND s.invoice_id = q.invoice_id)
		   AND NOT EXISTS (SELECT 1 FROM customer_receipts r WHERE r.tenant_id = $1 AND (r.part_id = q.id OR r.part_key = 'invoice_part:' || q.id::text))`, tenant, before)
	if err != nil {
		return out, err
	}
	type invRow struct {
		id, invoice            uuid.UUID
		amount, total, left    int64
		created                time.Time
		by, connection, payID  string
		undone                 bool
		subject, channel, kind string
		when                   *time.Time
		reference, bank        string
	}
	inv, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (invRow, error) {
		var x invRow
		err := r.Scan(&x.id, &x.invoice, &x.amount, &x.total, &x.left, &x.created, &x.by, &x.connection, &x.payID, &x.undone, &x.subject, &x.channel, &x.kind, &x.when, &x.reference, &x.bank)
		return x, err
	})
	if err != nil {
		return out, err
	}
	for _, x := range inv {
		channel := x.channel
		if channel == "" {
			channel = x.connection
		}
		p := pastPart{key: InvoicePartKey(x.id), amount: x.amount, total: x.total, left: x.left, undone: x.undone, subject: x.subject,
			method: MethodOf(channel, x.kind, x.by, x.reference, WalletChannel), paidAt: x.created}
		id, invoice := x.id, x.invoice
		p.part, p.invoice = &id, &invoice
		if x.when != nil {
			p.paidAt = *x.when
		}
		if p.method == Transfer {
			p.detail = x.bank
		}
		if p.method == Transfer && x.payID != "" {
			var bank *string
			if err := tx.QueryRow(ctx, `SELECT bank_name FROM customer_invoice_accounts WHERE tenant_id = $1 AND invoice_id = $2 AND payment_id = $3 LIMIT 1`,
				tenant, invoice, x.payID).Scan(&bank); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return out, err
			}
			if bank != nil && *bank != "" {
				p.detail = *bank
			}
		}
		parts = append(parts, p)
	}
	// An order's parts, the same way.
	rows, err = tx.Query(ctx, `WITH p AS (
			SELECT p.id, p.order_id, p.amount_kobo, p.created_at, p.by, p.entry_id,
			       EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id) AS undone
			  FROM storefront_order_payments p WHERE p.tenant_id = $1 AND p.undoes IS NULL),
		  q AS (
			SELECT p.*, o.total_kobo + o.extra_kobo AS total_kobo, o.subject_id,
			       o.total_kobo + o.extra_kobo - sum(CASE WHEN p.undone THEN 0 ELSE p.amount_kobo END) OVER (PARTITION BY p.order_id ORDER BY p.created_at, p.id) AS left_kobo
			  FROM p JOIN storefront_orders o ON o.tenant_id = $1 AND o.id = p.order_id)
		SELECT q.id, q.order_id, q.amount_kobo, q.total_kobo, GREATEST(q.left_kobo, 0), q.created_at, q.by, q.undone, q.subject_id,
		       COALESCE(e.channel, ''), COALESCE(e.kind, ''), COALESCE(e.occurred_at, e.recorded_at), COALESCE(e.reference, ''),
		       COALESCE((SELECT a.bank_name FROM customer_invoice_accounts a WHERE a.tenant_id = e.tenant_id AND a.payment_id = e.reference AND a.bank_name <> '' LIMIT 1),
		         (SELECT c.bank_name FROM customer_accounts c WHERE c.tenant_id = e.tenant_id AND c.channel = e.channel AND c.bank_name <> ''
		             AND (c.reference = e.reference OR c.account_number = e.account_number) LIMIT 1), '')
		  FROM q LEFT JOIN money_entries e ON e.id = q.entry_id
		 WHERE q.created_at < $2
		   AND NOT EXISTS (SELECT 1 FROM customer_receipts r WHERE r.tenant_id = $1 AND (r.part_id = q.id OR r.part_key = 'order_part:' || q.id::text))`, tenant, before)
	if err != nil {
		return out, err
	}
	type ordRow struct {
		id, order              uuid.UUID
		amount, total, left    int64
		created                time.Time
		by                     string
		undone                 bool
		subject, channel, kind string
		when                   *time.Time
		reference, bank        string
	}
	ords, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ordRow, error) {
		var x ordRow
		err := r.Scan(&x.id, &x.order, &x.amount, &x.total, &x.left, &x.created, &x.by, &x.undone, &x.subject, &x.channel, &x.kind, &x.when, &x.reference, &x.bank)
		return x, err
	})
	if err != nil {
		return out, err
	}
	for _, x := range ords {
		p := pastPart{key: OrderPartKey(x.id), amount: x.amount, total: x.total, left: x.left, undone: x.undone, subject: x.subject,
			method: MethodOf(x.channel, x.kind, x.by, x.reference, WalletChannel), paidAt: x.created}
		if p.method == Transfer {
			p.detail = x.bank
		}
		id, order := x.id, x.order
		p.part, p.order = &id, &order
		if x.when != nil {
			p.paidAt = *x.when
		}
		parts = append(parts, p)
	}
	// Orders paid with no money log entry (their checkout, found paid).
	rows, err = tx.Query(ctx, `SELECT o.id, CASE WHEN o.paid_kobo > 0 THEN o.paid_kobo ELSE o.total_kobo + o.extra_kobo END, o.total_kobo + o.extra_kobo,
			o.paid_at, o.subject_id, o.status = 'refunded', o.payment_ref IS NOT NULL
		FROM storefront_orders o WHERE o.tenant_id = $1 AND o.paid_at IS NOT NULL AND o.paid_at < $2
		  AND NOT EXISTS (SELECT 1 FROM storefront_order_payments p WHERE p.tenant_id = $1 AND p.order_id = o.id)
		  AND NOT EXISTS (SELECT 1 FROM customer_receipts r WHERE r.tenant_id = $1 AND (r.order_id = o.id OR r.part_key = 'order_paid:' || o.id::text))`, tenant, before)
	if err != nil {
		return out, err
	}
	paid, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (pastPart, error) {
		var p pastPart
		var order uuid.UUID
		var checkout bool
		if err := r.Scan(&order, &p.amount, &p.total, &p.paidAt, &p.subject, &p.refunded, &checkout); err != nil {
			return p, err
		}
		p.order, p.key, p.method = &order, OrderPaidKey(order), Other
		if checkout {
			p.method = Card // paid at its checkout page
		}
		p.left = max(p.total-p.amount, 0)
		return p, nil
	})
	if err != nil {
		return out, err
	}
	parts = append(parts, paid...)
	if most > 0 && len(parts) > most {
		return out, ErrTooMany
	}
	// The years a live receipt was numbered in already: past payments of
	// those years take their own series.
	live := map[int]bool{}
	if len(parts) > 0 {
		rows, err := tx.Query(ctx, `SELECT DISTINCT substring(number from 5 for 4)::int FROM customer_receipts WHERE tenant_id = $1 AND issued_by <> $2`, tenant, BackfillBy)
		if err != nil {
			return out, err
		}
		years, err := pgx.CollectRows(rows, pgx.RowTo[int])
		if err != nil {
			return out, err
		}
		for _, y := range years {
			live[y] = true
		}
	}
	// In the order they were paid: their numbers follow it, year by year.
	slices.SortStableFunc(parts, func(a, b pastPart) int { return a.paidAt.Compare(b.paidAt) })
	for _, p := range parts {
		if p.amount <= 0 {
			continue
		}
		r, fresh, err := Issue(ctx, tx, v, tenant, In{Invoice: p.invoice, Order: p.order, Key: p.key, Part: p.part, AmountKobo: p.amount, TotalKobo: p.total,
			LeftKobo: p.left, Method: p.method, Detail: p.detail, PaidAt: p.paidAt, By: BackfillBy, Subject: p.subject, past: live[p.paidAt.In(lagos()).Year()]})
		if err != nil {
			return out, err
		}
		if !fresh {
			continue
		}
		out.Issued++
		reason := ""
		switch {
		case p.undone:
			reason = "the payment was undone"
		case p.refunded:
			reason = "the money went back to the payer"
		}
		if reason != "" {
			if _, err := tx.Exec(ctx, `UPDATE customer_receipts SET voided_at = now(), void_reason = $3 WHERE tenant_id = $1 AND id = $2 AND voided_at IS NULL`,
				tenant, r.ID, reason); err != nil {
				return out, err
			}
			out.Voided++
		}
		// Told already: nothing goes into any chat for a past payment.
		if _, err := tx.Exec(ctx, `UPDATE customer_receipts SET told_at = now(), void_told_at = CASE WHEN voided_at IS NOT NULL THEN now() END
			WHERE tenant_id = $1 AND id = $2`, tenant, r.ID); err != nil {
			return out, err
		}
	}
	return out, nil
}
