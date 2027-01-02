package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 02590 (business apps, repeated payments) goes up, down and up again; a
// payment made under an agreement is an ordinary one once it is down.
func TestBusinessAppsRepeatedPaymentsMigrationUpDownUp(t *testing.T) {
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
	type st struct {
		tables, columns int
		kind, with      bool
		due             string
	}
	state := func() (s st) {
		t.Helper()
		if err := conn.QueryRow(ctx, `SELECT
			(SELECT count(*)::int FROM information_schema.tables WHERE table_name LIKE 'app\_agreement%'),
			(SELECT count(*)::int FROM information_schema.columns WHERE table_name = 'app_payments' AND column_name = 'agreement_id'),
			(SELECT pg_get_constraintdef(oid) LIKE '%repeat%' FROM pg_constraint WHERE conname = 'app_requests_kind_check'),
			(SELECT pg_get_constraintdef(oid) LIKE '%agreement%' FROM pg_constraint WHERE conname = 'payments_confirmed_with_check'),
			(SELECT pg_get_userbyid(proowner) FROM pg_proc WHERE proname = 'taskiem_app_money_due')`).Scan(&s.tables, &s.columns, &s.kind, &s.with, &s.due); err != nil {
			t.Fatal(err)
		}
		return s
	}
	for round := range 2 {
		if _, err := p.UpTo(ctx, 2590); err != nil {
			t.Fatal(err)
		}
		if s := state(); s != (st{tables: 3, columns: 1, kind: true, with: true, due: "taskiem_dispatch"}) {
			t.Fatalf("round %d, up: %+v", round, s)
		}
		if _, err := conn.Exec(ctx, `SELECT * FROM taskiem_app_money_due(5)`); err != nil {
			t.Fatal(err)
		}
		if _, err := p.DownTo(ctx, 2589); err != nil {
			t.Fatal(err)
		}
		if s := state(); s != (st{due: "taskiem_dispatch"}) {
			t.Fatalf("round %d, down: %+v", round, s)
		}
		if _, err := conn.Exec(ctx, `SELECT * FROM taskiem_app_money_due(5)`); err != nil {
			t.Fatal(err)
		}
	}
}
