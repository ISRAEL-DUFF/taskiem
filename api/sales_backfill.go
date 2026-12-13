package api

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/receipts"
)

// Receipts for payments counted before receipts were issued
// (docs/spec/invoices-and-money-log.md §6.8; migration 01498 named the
// businesses with any): each business's are issued once, in the order they
// were paid, told already so nothing goes into any chat
// (receipts.Backfill), and its row is then deleted. Run soon after the
// server starts, and every ten minutes while any is left.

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
			if tries >= 20 {
				return nil // left for a person to look at (logged each time)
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
			_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t}, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `UPDATE receipt_backfill_due SET tries = tries + 1 WHERE tenant_id = $1`, t)
				return err
			})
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
		if _, err := s.BackfillReceipts(ctx); err != nil && ctx.Err() == nil {
			s.Logger.Error("invoices: receipts for past payments", "err", err)
		}
	}
	select {
	case <-ctx.Done():
		return
	case <-time.After(time.Minute):
	}
	run()
	every(ctx, 10*time.Minute, run)
}
