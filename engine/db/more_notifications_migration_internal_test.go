package db

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 02430 goes back and comes again with a phone that takes the daily money
// summary, and one of those queued.
func TestMoreNotificationsMigration(t *testing.T) {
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
	if _, err := p.UpTo(ctx, 2430); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	tenant, user := uuid.New(), uuid.New()
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenants (id, name, plan_id) VALUES ($1, 'Rivers Foods', gen_random_uuid())`, []any{tenant}},
		{`INSERT INTO users (id, email, name) VALUES ($1, 'ada@rivers.test', 'Ada')`, []any{user}},
		{`INSERT INTO push_subscriptions (id, tenant_id, user_id, kind, endpoint, endpoint_hash, platform, label, kinds)
			VALUES (gen_random_uuid(), $1, $2, 'fcm', 'token', sha256('token'::bytea), 'android', 'Phone', '{orders,summary}')`, []any{tenant, user}},
		{`INSERT INTO push_outbox (id, tenant_id, user_id, kind, title, body, link, tag) VALUES (gen_random_uuid(), $1, $2, 'summary', 'Yesterday', '', '/', 'summary')`, []any{tenant, user}},
	} {
		if _, err := conn.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatalf("%s: %v", q.sql, err)
		}
	}
	if _, err := p.DownTo(ctx, 2420); err != nil {
		t.Fatal(err)
	}
	var kinds string
	var queued int
	if err := conn.QueryRow(ctx, `SELECT array_to_string(kinds, ','), (SELECT count(*) FROM push_outbox) FROM push_subscriptions`).Scan(&kinds, &queued); err != nil || kinds != "orders" || queued != 0 {
		t.Fatal(kinds, queued, err)
	}
	if _, err := p.UpTo(ctx, 2430); err != nil {
		t.Fatal(err)
	}
}
