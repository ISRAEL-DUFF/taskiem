package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 01860 (paying now for orders between linked businesses) goes up, down
// and up again.
func TestPayNowOrdersMigrationUpDownUp(t *testing.T) {
	dsn := emptyDatabase(t)
	ctx := context.Background()
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB := stdlib.OpenDB(*cfg)
	defer func() { _ = sqlDB.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, mustSub(migrations, "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	state := func() (refunds, cols int) {
		t.Helper()
		if err := conn.QueryRow(ctx, `SELECT
			(SELECT count(*)::int FROM pg_tables WHERE tablename = 'link_refunds'),
			(SELECT count(*)::int FROM information_schema.columns WHERE column_name = 'pay_by'
			   AND table_name IN ('purchase_orders', 'link_orders', 'customer_invoices', 'bills'))`).Scan(&refunds, &cols); err != nil {
			t.Fatal(err)
		}
		return refunds, cols
	}
	for round := 0; round < 2; round++ {
		if _, err := p.UpTo(ctx, 1860); err != nil {
			t.Fatal(err)
		}
		if r, c := state(); r != 1 || c != 4 {
			t.Fatalf("round %d, up: %d %d", round, r, c)
		}
		if _, err := p.DownTo(ctx, 1850); err != nil {
			t.Fatal(err)
		}
		if r, c := state(); r != 0 || c != 0 {
			t.Fatalf("round %d, down: %d %d", round, r, c)
		}
	}
}
