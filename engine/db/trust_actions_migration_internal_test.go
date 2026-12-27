package db

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 01890 goes down and up again: down puts back each function it replaced
// word for word, and up leaves none asking whether any report is open.
func TestTrustActionsMigration(t *testing.T) {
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
	replaced := []string{"taskiem_explore_market_home", "taskiem_explore_market_items", "taskiem_link_explore_known", "taskiem_link_explore_open", "taskiem_ops_featured", "taskiem_ops_page_reports"}
	bodies := func() map[string]string {
		t.Helper()
		// Who owns each and who may run it, with its text.
		rows, err := conn.Query(ctx, `SELECT proname, pg_get_functiondef(oid) || pg_get_userbyid(proowner) || COALESCE(array_to_string(ARRAY(SELECT a::text FROM unnest(proacl) a ORDER BY 1), ' '), '')
			FROM pg_proc WHERE proname = ANY ($1)`, replaced)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]string{}
		var name, body string
		if _, err := pgx.ForEachRow(rows, []any{&name, &body}, func() error { out[name] = body; return nil }); err != nil {
			t.Fatal(err)
		}
		if len(out) != len(replaced) {
			t.Fatalf("functions: %d, want %d", len(out), len(replaced))
		}
		return out
	}
	if _, err := p.UpTo(ctx, 1880); err != nil {
		t.Fatal(err)
	}
	before := bodies()
	for range 2 {
		if _, err := p.UpTo(ctx, 1890); err != nil {
			t.Fatal(err)
		}
		for name, body := range bodies() {
			if name != "taskiem_ops_page_reports" && !strings.Contains(body, "taskiem_page_reported") {
				t.Errorf("%s still asks whether any report is open", name)
			}
		}
		if _, err := p.DownTo(ctx, 1880); err != nil {
			t.Fatal(err)
		}
		for name, body := range bodies() {
			if body != before[name] {
				t.Errorf("down left %s changed:\n%s\nwas:\n%s", name, body, before[name])
			}
		}
	}
}
