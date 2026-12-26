package db

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 01830 turns reading photos with AI on for every business there is and
// every new one, but not where an owner had turned it off.
func TestAIPhotoReadingOnMigration(t *testing.T) {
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
	if _, err := p.UpTo(ctx, 1820); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	tenant := func(name string) (id uuid.UUID) {
		t.Helper()
		id = uuid.New()
		if _, err := conn.Exec(ctx, `INSERT INTO tenants (id, name, plan_id) VALUES ($1, $2, gen_random_uuid())`, id, name); err != nil {
			t.Fatal(err)
		}
		return id
	}
	on := func(id uuid.UUID) (v bool) {
		t.Helper()
		if err := conn.QueryRow(ctx, `SELECT ai_photo_reading FROM tenants WHERE id = $1`, id).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	never, off := tenant("Never asked"), tenant("Turned off")
	if _, err := conn.Exec(ctx, `SELECT set_config('app.tenant_scope', $1, false)`, Scope(off)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', 'ada', 'settings.ai_photo_reading', $2, '{"ai_photo_reading": false}')`, off, off.String()); err != nil {
		t.Fatal(err)
	}
	if on(never) || on(off) {
		t.Fatal("on before the migration")
	}
	// Run as a real server's schema owner is: no superuser, so row-level
	// security, forced, holds for it too.
	owner := "photo_owner_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	exec := func(sql string) {
		t.Helper()
		if _, err := conn.Exec(ctx, sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`CREATE ROLE ` + owner)
	defer func() {
		_, _ = conn.Exec(ctx, `REASSIGN OWNED BY `+owner+` TO CURRENT_USER`)
		_, _ = conn.Exec(ctx, `DROP OWNED BY `+owner)
		if _, err := conn.Exec(ctx, `DROP ROLE `+owner); err != nil {
			t.Error(err)
		}
	}()
	exec(`GRANT USAGE, CREATE ON SCHEMA public TO ` + owner)
	for _, table := range []string{"tenants", "audit_log", "goose_db_version"} {
		exec(`ALTER TABLE ` + table + ` OWNER TO ` + owner)
	}
	ownerCfg := cfg.Copy()
	ownerCfg.RuntimeParams["role"] = owner
	ownerDB := stdlib.OpenDB(*ownerCfg)
	defer func() { _ = ownerDB.Close() }()
	asOwner, err := goose.NewProvider(goose.DialectPostgres, ownerDB, mustSub(migrations, "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := asOwner.UpTo(ctx, 1830); err != nil {
		t.Fatal(err)
	}
	var forced int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_class WHERE oid IN ('tenants'::regclass, 'audit_log'::regclass) AND relrowsecurity AND relforcerowsecurity`).Scan(&forced); err != nil || forced != 2 {
		t.Fatalf("row-level security forced on %d of the 2 tables after: %v", forced, err)
	}
	if !on(never) || on(off) || !on(tenant("New")) {
		t.Fatalf("after: never asked %v, turned off %v", on(never), on(off))
	}
	if _, err := p.DownTo(ctx, 1820); err != nil {
		t.Fatal(err)
	}
	if on(tenant("After the way back")) {
		t.Fatal("down: still on for a new business")
	}
}
