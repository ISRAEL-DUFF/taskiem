package db

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 01890 leaves every link as it was: made, it is connected. Taken back, two
// that traded without being connected read as a link that ended, never as
// one that was agreed, and the migration goes on again after.
func TestBuyWithoutConnectingMigration(t *testing.T) {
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
	if _, err := p.UpTo(ctx, 1880); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := conn.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	tenant := func() uuid.UUID {
		t.Helper()
		id := uuid.New()
		exec(`INSERT INTO tenants (id, name, plan_id) VALUES ($1, 'A business', gen_random_uuid())`, id)
		return id
	}
	// The functions as a business sees its links, in its own scope.
	states := func(tn uuid.UUID) (out []string) {
		t.Helper()
		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_scope', $1, true)`, "{"+tn.String()+"}"); err != nil {
			t.Fatal(err)
		}
		rows, err := tx.Query(ctx, `SELECT state FROM taskiem_links_of() ORDER BY state`)
		if err != nil {
			t.Fatal(err)
		}
		if out, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			t.Fatal(err)
		}
		return out
	}
	us, other := tenant(), tenant()
	insert := func(with uuid.UUID, status string) uuid.UUID {
		t.Helper()
		id := uuid.New()
		exec(`INSERT INTO business_links (id, a_tenant, b_tenant, status, requested_by, requester_actor, how, role, expires_at)
			VALUES ($1, LEAST($2::uuid, $3::uuid), GREATEST($2::uuid, $3::uuid), $4, $2, 'user:x', 'code', 'both', now() + interval '1 day')`, id, us, with, status)
		return id
	}
	linked := insert(other, "active")
	insert(tenant(), "requested")
	if _, err := p.UpTo(ctx, 1890); err != nil {
		t.Fatal(err)
	}
	var connected, begun bool
	if err := conn.QueryRow(ctx, `SELECT connected, begun_at IS NOT NULL FROM business_links WHERE id = $1`, linked).Scan(&connected, &begun); err != nil || !connected || begun {
		t.Errorf("a link made before: connected %v, begun %v: %v", connected, begun, err)
	}
	if got := states(us); len(got) != 2 || got[0] != "active" || got[1] != "requested" {
		t.Errorf("our links: %v", got)
	}

	// Two that trade without being connected, taken back and put on again.
	trading := insert(tenant(), "active")
	exec(`UPDATE business_links SET connected = false, how = 'order', begun_at = now(), opened_at = now() WHERE id = $1`, trading)
	if _, err := p.DownTo(ctx, 1880); err != nil {
		t.Fatal(err)
	}
	if got := states(us); len(got) != 3 || got[0] != "active" || got[1] != "ended" || got[2] != "requested" {
		t.Errorf("our links, taken back: %v", got)
	}
	var loose bool
	if err := conn.QueryRow(ctx, `SELECT NOT relforcerowsecurity FROM pg_class WHERE relname = 'business_links'`).Scan(&loose); err != nil || loose {
		t.Errorf("row-level security not forced: %v", err)
	}
	if _, err := p.UpTo(ctx, 1890); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow(ctx, `SELECT status = 'ended' AND ended_by IS NOT NULL FROM business_links WHERE id = $1`, trading).Scan(&connected); err != nil || !connected {
		t.Errorf("the two that traded: %v", err)
	}
}
