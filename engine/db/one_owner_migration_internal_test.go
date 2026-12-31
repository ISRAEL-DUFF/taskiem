package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 02010 (one Owner acts alone) goes up, down and up again: everyone on the
// staff before it may approve at once, and Down puts back the functions it
// replaced.
func TestOneOwnerMigrationUpDownUp(t *testing.T) {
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
	if _, err := p.UpTo(ctx, 2000); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	functions := func() (s string) {
		t.Helper()
		if err := conn.QueryRow(ctx, `SELECT string_agg(pg_get_functiondef(oid) || proacl::text || proowner::regrole, '' ORDER BY oid::regprocedure::text) FROM pg_proc
			WHERE proname LIKE 'taskiem\_ops\_%'`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	if _, err := conn.Exec(ctx, `INSERT INTO operators (id, email, created_by, roles, created_at) VALUES (gen_random_uuid(), 'ada@taskiem.test', 'cli', '{owner}', now() - interval '3 days')`); err != nil {
		t.Fatal(err)
	}
	was := functions()
	for round := range 2 {
		if _, err := p.UpTo(ctx, 2010); err != nil {
			t.Fatal(err)
		}
		var ok bool
		if err := conn.QueryRow(ctx, `SELECT s.alone AND s.approves_from < now() FROM operators o, taskiem_ops_standing(o.id) s`).Scan(&ok); err != nil || !ok {
			t.Fatalf("round %d: who was here before may not approve (%v)", round, err)
		}
		if _, err := p.DownTo(ctx, 2000); err != nil {
			t.Fatal(err)
		}
		if functions() != was {
			t.Fatalf("round %d: down leaves other functions than there were", round)
		}
	}
}
