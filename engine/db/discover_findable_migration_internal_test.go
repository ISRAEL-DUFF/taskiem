package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 00810 (Discover lists findable businesses) marks for the sweep every
// business findable in Explore that is not in the index, except one that
// turned Discover off; Explore's "findable" choice marks the sweep from
// then on. It goes down (the trigger gone) and up again.
func TestDiscoverFindableMigrationUpDownUp(t *testing.T) {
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
	if _, err := p.UpTo(ctx, 800); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := conn.Exec(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	const findable, off, plain = "00000000-0000-0000-0000-0000000000a1", "00000000-0000-0000-0000-0000000000a2", "00000000-0000-0000-0000-0000000000a3"
	for _, id := range []string{findable, off, plain} {
		exec(`INSERT INTO tenants (id, name, plan_id) VALUES ($1, 'Shop', gen_random_uuid())`, id)
	}
	exec(`INSERT INTO link_settings (tenant_id, findable, updated_by) VALUES ($1, true, 'user:a'), ($2, true, 'user:a')`, findable, off)
	exec(`INSERT INTO discover_settings (tenant_id, listed, updated_by) VALUES ($1, false, 'user:a')`, off)
	exec(`DELETE FROM discover_dirty`)
	marked := func(id string) bool {
		t.Helper()
		var n int
		if err := conn.QueryRow(ctx, `SELECT count(*) FROM discover_dirty WHERE tenant_id = $1`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n == 1
	}
	triggers := func() int {
		t.Helper()
		var n int
		if err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_trigger WHERE tgname = 'discover_touch' AND tgrelid = 'link_settings'::regclass`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for round := 0; round < 2; round++ {
		if _, err := p.UpTo(ctx, 810); err != nil {
			t.Fatal(err)
		}
		if triggers() != 1 {
			t.Fatalf("round %d: no trigger on link_settings", round)
		}
		if !marked(findable) || marked(off) || marked(plain) {
			t.Fatalf("round %d: marked findable %v, off %v, plain %v; want only the findable one", round, marked(findable), marked(off), marked(plain))
		}
		exec(`INSERT INTO link_settings (tenant_id, findable, updated_by) VALUES ($1, true, 'user:a')
			ON CONFLICT (tenant_id) DO UPDATE SET findable = NOT COALESCE(link_settings.findable, false)`, plain)
		if !marked(plain) {
			t.Fatalf("round %d: Explore's choice did not mark the sweep", round)
		}
		exec(`UPDATE link_settings SET findable = false WHERE tenant_id = $1`, plain)
		if _, err := p.DownTo(ctx, 800); err != nil {
			t.Fatal(err)
		}
		if triggers() != 0 {
			t.Fatalf("round %d, down: the trigger is still there", round)
		}
		exec(`DELETE FROM discover_dirty`)
	}
}
