package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 01521 (the keyed PIN and its lengthening lock) and 01522 (pay keys and
// chat bindings that check their caller) go up, down and up again: down,
// the earlier functions are back and the checked ones gone.
func TestPinKeyedMigrationsUpDownUp(t *testing.T) {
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
	// keyed, hashed: whether the keyed PIN's functions and columns are
	// there, and whether the earlier ones are.
	state := func() (keyed, hashed bool) {
		t.Helper()
		if err := conn.QueryRow(ctx, `SELECT
			to_regprocedure('taskiem_pin_try(uuid, bytea, boolean)') IS NOT NULL
			  AND to_regprocedure('taskiem_wa_unbind_inner(uuid)') IS NOT NULL
			  AND to_regprocedure('taskiem_pay_key_put(uuid, uuid, text, text, bytea, text, bytea)') IS NOT NULL
			  AND EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'whatsapp_pins' AND column_name = 'pin_mac')
			  AND EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'pay_keys' AND column_name = 'attestation'),
			to_regprocedure('taskiem_wa_pin_state(uuid)') IS NOT NULL
			  AND to_regprocedure('taskiem_wa_pin_lock(uuid)') IS NOT NULL
			  AND to_regprocedure('taskiem_pay_key_put(uuid, uuid, text, text, bytea)') IS NOT NULL
			  AND to_regprocedure('taskiem_wa_unbind_inner(uuid)') IS NULL
			  AND EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'whatsapp_pins' AND column_name = 'pin_hash')`).Scan(&keyed, &hashed); err != nil {
			t.Fatal(err)
		}
		return keyed, hashed
	}
	if _, err := p.UpTo(ctx, 1520); err != nil {
		t.Fatal(err)
	}
	if keyed, hashed := state(); keyed || !hashed {
		t.Fatalf("before: keyed %v, hashed %v", keyed, hashed)
	}
	for round := 0; round < 2; round++ {
		if _, err := p.UpTo(ctx, 1522); err != nil {
			t.Fatal(err)
		}
		if keyed, hashed := state(); !keyed || hashed {
			t.Fatalf("round %d, up: keyed %v, hashed %v", round, keyed, hashed)
		}
		// The application may not call what the checked functions wrap.
		var inner bool
		if err := conn.QueryRow(ctx, `SELECT has_function_privilege('taskiem_app', 'taskiem_wa_unbind_inner(uuid)', 'EXECUTE')
			OR has_function_privilege('taskiem_app', 'taskiem_tg_code_issue_inner(uuid, bytea, interval, int)', 'EXECUTE')`).Scan(&inner); err != nil || inner {
			t.Fatalf("round %d: the unchecked functions are the application's to call (%v)", round, err)
		}
		if _, err := p.DownTo(ctx, 1520); err != nil {
			t.Fatal(err)
		}
		if keyed, hashed := state(); keyed || !hashed {
			t.Fatalf("round %d, down: keyed %v, hashed %v", round, keyed, hashed)
		}
	}
}
