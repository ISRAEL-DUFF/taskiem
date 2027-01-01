package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 02540 and 02550 (business apps, easier and in Discover) go up, down and
// up again: what Taskiem's people read of an app has the licence and the
// day to look again only while they are there, and the app's own role never
// writes either.
func TestBusinessAppsEasierMigrationUpDownUp(t *testing.T) {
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
		columns, results int
		owner            string
		ours             bool
	}
	state := func() (s st) {
		t.Helper()
		if err := conn.QueryRow(ctx, `SELECT
			(SELECT count(*)::int FROM information_schema.columns WHERE table_name = 'business_apps' AND column_name IN ('licence', 'look_again', 'started', 'closed_now_at')),
			(SELECT cardinality(proallargtypes) FROM pg_proc WHERE proname = 'taskiem_ops_apps'),
			(SELECT pg_get_userbyid(proowner) FROM pg_proc WHERE proname = 'taskiem_ops_apps'),
			EXISTS (SELECT 1 FROM information_schema.column_privileges WHERE table_name = 'business_apps' AND column_name IN ('licence', 'look_again')
			         AND grantee = 'taskiem_app' AND privilege_type IN ('INSERT', 'UPDATE'))`).Scan(&s.columns, &s.results, &s.owner, &s.ours); err != nil {
			t.Fatal(err)
		}
		return s
	}
	for round := range 2 {
		if _, err := p.UpTo(ctx, 2550); err != nil {
			t.Fatal(err)
		}
		if s := state(); s != (st{columns: 4, results: 22, owner: "taskiem_dispatch"}) {
			t.Fatalf("round %d, up: %+v", round, s)
		}
		if _, err := p.DownTo(ctx, 2439); err != nil {
			t.Fatal(err)
		}
		if s := state(); s != (st{results: 17, owner: "taskiem_dispatch"}) {
			t.Fatalf("round %d, down: %+v", round, s)
		}
	}
}
