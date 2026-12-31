package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 02570 (a voided term invoice made again, a promise part paid) goes up, down and up again.
func TestSchoolMoneyFaultsMigrationUpDownUp(t *testing.T) {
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
	has := func() bool {
		t.Helper()
		var n int
		if err := conn.QueryRow(ctx, `SELECT count(*)::int FROM pg_indexes WHERE indexname = 'school_term_invoices_live'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n == 1
	}
	for round := 0; round < 2; round++ {
		if _, err := p.UpTo(ctx, 2570); err != nil {
			t.Fatal(err)
		}
		if !has() {
			t.Fatalf("round %d, up: no school_term_invoices_live", round)
		}
		if _, err := p.DownTo(ctx, 2569); err != nil {
			t.Fatal(err)
		}
		if has() {
			t.Fatalf("round %d, down: school_term_invoices_live kept", round)
		}
	}
}
