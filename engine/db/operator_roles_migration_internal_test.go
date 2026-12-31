package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 01930 makes every operator who can sign in an Owner, so nobody is locked
// out, and gives nothing to one who was turned off; it goes down and up.
func TestOperatorRolesMigration(t *testing.T) {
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
	if _, err := p.UpTo(ctx, 1920); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `SELECT taskiem_ops_operator_add('here@taskiem.test', '', 'cli'), taskiem_ops_operator_add('gone@taskiem.test', '', 'cli')`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `SELECT taskiem_ops_operator_disable('gone@taskiem.test', 'cli')`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := p.UpTo(ctx, 1930); err != nil {
			t.Fatal(err)
		}
		var here, gone []string
		if err := conn.QueryRow(ctx, `SELECT (SELECT roles FROM operators WHERE email = 'here@taskiem.test'), (SELECT roles FROM operators WHERE email = 'gone@taskiem.test')`).Scan(&here, &gone); err != nil {
			t.Fatal(err)
		}
		if len(here) != 1 || here[0] != "owner" || len(gone) != 0 {
			t.Errorf("roles after 01930: active %v, disabled %v", here, gone)
		}
		if _, err := conn.Exec(ctx, `UPDATE operators SET roles = '{boss}'`); err == nil {
			t.Error("a role there is not was kept")
		}
		if _, err := p.DownTo(ctx, 1920); err != nil {
			t.Fatal(err)
		}
	}
}
