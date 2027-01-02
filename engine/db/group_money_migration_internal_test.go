package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 02640 (pay together, the group's money) goes up, down and up again: every
// function that leaves out a person's money space leaves out a group's only
// while groups have one.
func TestGroupMoneyMigrationUpDownUp(t *testing.T) {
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
		tables, onlyPersonal, both int
	}
	state := func() (s st) {
		t.Helper()
		// What is asked of one person's money space alone (money in to tell
		// them of) stays so.
		if err := conn.QueryRow(ctx, `SELECT
			(SELECT count(*)::int FROM pg_class WHERE relkind = 'r' AND relname IN ('group_money_spaces', 'group_units', 'group_unit_people', 'togethers', 'together_shares', 'together_backs', 'together_moves', 'group_pay_settings')),
			(SELECT count(*)::int FROM pg_proc WHERE prosrc LIKE '%<> ''personal''%'),
			(SELECT count(*)::int FROM pg_proc WHERE prosrc LIKE '%NOT IN (''personal'', ''group'')%')`).
			Scan(&s.tables, &s.onlyPersonal, &s.both); err != nil {
			t.Fatal(err)
		}
		return s
	}
	for round := range 2 {
		if _, err := p.UpTo(ctx, 2640); err != nil {
			t.Fatal(err)
		}
		if s := state(); s != (st{tables: 8, both: 24}) {
			t.Fatalf("round %d, up: %+v", round, s)
		}
		if _, err := p.DownTo(ctx, 2639); err != nil {
			t.Fatal(err)
		}
		if s := state(); s != (st{onlyPersonal: 24}) {
			t.Fatalf("round %d, down: %+v", round, s)
		}
	}
}
