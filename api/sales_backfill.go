package api

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/receipts"
)

// Receipts for payments counted before receipts were issued
// (docs/spec/invoices-and-money-log.md §6.8; migration 01498 named the
// businesses with any): each business's are issued once, in the order they
// were paid, told already so nothing goes into any chat
// (receipts.Backfill), and its row is then deleted. Run soon after the
// server starts, and every ten minutes while any is left: fewest tries
// first, each failure logged, a business given up on after twenty tries
// with an error logged. A business's first live receipt issues its past
// ones first where it can (receipts.Issue), so the numbers keep the order
// things were paid in; past receipts numbered after a live one take their
// own series, RCT-YYYY-Pnnnn.

// backfillTries is how often a business's backfill is tried before it is
// given up on (taskiem_receipt_backfill_due leaves it out from then).
const backfillTries = 20

// BackfillReceipts issues the past payments' receipts of every business
// still due them; it answers what it did.
func (s *Server) BackfillReceipts(ctx context.Context) (receipts.Backfilled, error) {
	var total receipts.Backfilled
	if s.Store == nil || s.Store.Pool == nil || s.Vault == nil {
		return total, nil
	}
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_receipt_backfill_due(100)`)
	if err != nil {
		return total, err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return total, err
	}
	var errs []error
	for _, t := range tenants {
		var did receipts.Backfilled
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t}, func(tx pgx.Tx) error {
			var before time.Time
			var tries int
			if err := tx.QueryRow(ctx, `SELECT before, tries FROM receipt_backfill_due WHERE tenant_id = $1 FOR UPDATE SKIP LOCKED`, t).Scan(&before, &tries); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil // done, or another server is at it
				}
				return err
			}
			if tries >= backfillTries {
				return nil // given up: left for a person to look at (logged when it was)
			}
			var err error
			if did, err = receipts.Backfill(ctx, tx, s.Vault, t, before); err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `DELETE FROM receipt_backfill_due WHERE tenant_id = $1`, t)
			return err
		})
		if err != nil {
			if ctx.Err() != nil {
				return total, ctx.Err()
			}
			errs = append(errs, fmt.Errorf("tenant %s: %w", t, err))
			tries := 0
			if uerr := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t}, func(tx pgx.Tx) error {
				return tx.QueryRow(ctx, `UPDATE receipt_backfill_due SET tries = tries + 1 WHERE tenant_id = $1 RETURNING tries`, t).Scan(&tries)
			}); uerr != nil {
				s.Logger.Warn("receipts: counting a failed backfill", "tenant", t, "err", uerr)
			}
			if tries >= backfillTries {
				s.Logger.Error("receipts: given up issuing receipts for past payments; a person should look", "tenant", t, "tries", tries, "err", err)
			} else {
				s.Logger.Warn("receipts: receipts for past payments failed; tried again later", "tenant", t, "tries", tries, "err", err)
			}
			continue
		}
		total.Issued += did.Issued
		total.Voided += did.Voided
		if did.Issued > 0 {
			s.Logger.Info("receipts: issued for past payments", "tenant", t, "issued", did.Issued, "voided", did.Voided)
		}
	}
	return total, errors.Join(errs...)
}

// runReceiptBackfill runs BackfillReceipts a minute after the start, then
// every ten minutes.
func (s *Server) runReceiptBackfill(ctx context.Context) {
	run := func() {
		_, err := s.BackfillReceipts(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("invoices: receipts for past payments", "err", err)
		}
		s.jobBeat(ctx, jobwatch.ReceiptBackfill, err)
	}
	s.jobBegan(ctx, jobwatch.ReceiptBackfill)
	select {
	case <-ctx.Done():
		return
	case <-time.After(time.Minute):
	}
	run()
	every(ctx, 10*time.Minute, run)
}
