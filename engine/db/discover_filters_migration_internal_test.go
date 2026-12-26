package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 00800 (Discover's and Explore's filters) goes up, down and up again:
// the index's categories and the two searches taking several categories
// come and go, and the searches of before come back.
func TestDiscoverFiltersMigrationUpDownUp(t *testing.T) {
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
	state := func() (newer, older int) {
		t.Helper()
		if err := conn.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM information_schema.columns WHERE table_name = 'discover_index' AND column_name = 'categories')
			+ (SELECT count(*) FROM pg_proc WHERE oid::regprocedure::text IN
			   ('taskiem_discover_search(text,text,text[],double precision,double precision,integer,integer)', 'taskiem_link_explore_more(text,text[],integer,integer)')),
			(SELECT count(*) FROM pg_proc WHERE oid::regprocedure::text IN
			   ('taskiem_discover_search(text,text,text,double precision,double precision,integer,integer)', 'taskiem_link_explore_more(text,text,integer,integer)'))`).
			Scan(&newer, &older); err != nil {
			t.Fatal(err)
		}
		return newer, older
	}
	for round := 0; round < 2; round++ {
		if _, err := p.UpTo(ctx, 800); err != nil {
			t.Fatal(err)
		}
		if n, o := state(); n != 3 || o != 0 {
			t.Fatalf("round %d, up: %d new, %d old, want 3 and 0", round, n, o)
		}
		if _, err := p.DownTo(ctx, 790); err != nil {
			t.Fatal(err)
		}
		if n, o := state(); n != 0 || o != 2 {
			t.Fatalf("round %d, down: %d new, %d old, want 0 and 2", round, n, o)
		}
	}
}
