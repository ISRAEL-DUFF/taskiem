package db

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Pay together, phase 2 (docs/spec/pay-together.md): 02650 goes down with
// bills in every state, to rows the rules before it accept, and up again,
// twice.
func TestGroupRepairMigrationUpDownUp(t *testing.T) {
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
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := conn.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	for round := range 2 {
		if _, err := p.UpTo(ctx, 2650); err != nil {
			t.Fatal(err)
		}
		if round == 0 {
			tenant := uuid.New()
			// No triggers and no keys: the rows' own rules are what counts.
			exec(`SET session_replication_role = replica`)
			for i, state := range []string{"collecting", "short", "waiting_yes", "sending", "done", "stuck", "returning", "returned"} {
				bill, share, pay, entry := uuid.New(), uuid.New(), uuid.New(), uuid.New()
				var why *string
				if state == "returning" || state == "returned" {
					w := []string{"given_back", "silence"}[i%2]
					why = &w
				}
				exec(`INSERT INTO togethers (id, tenant_id, title, total_kobo, request_sum, pay_kobo, payee_kind, payee_name, payee_tenant, state, why) VALUES ($1, $2, $3, 100, repeat('0', 64), 100, 'wallet', 'Ada', $2, $4, $5)`,
					bill, tenant, fmt.Sprint("bill ", i), state, why)
				exec(`INSERT INTO together_shares (id, tenant_id, together_id, unit_id, amount_kobo, state) VALUES ($1, $2, $3, $4, 100, 'left_out')`, share, tenant, bill, uuid.New())
				if state != "done" {
					continue
				}
				back := uuid.New()
				exec(`INSERT INTO together_backs (id, tenant_id, together_id, share_id, payment_id, to_tenant, amount_kobo, reason) VALUES ($1, $2, $3, $4, $5, $2, 10, 'change')`, back, tenant, bill, share, pay)
				exec(`INSERT INTO together_moves (id, tenant_id, together_id, direction, amount_kobo, payment_id, back_id) VALUES ($1, $2, $3, 'back', 10, $4, $5)`, uuid.New(), tenant, bill, pay, back)
				for _, d := range []string{"out", "undone"} {
					exec(`INSERT INTO together_moves (id, tenant_id, together_id, direction, amount_kobo, entry_id, payout_ref) VALUES ($1, $2, $3, $4, 90, $5, 'out_1')`, uuid.New(), tenant, bill, d, entry)
				}
			}
			exec(`SET session_replication_role = origin`)
		}
		if _, err := p.DownTo(ctx, 2640); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := conn.QueryRow(ctx, `SELECT (SELECT string_agg(state, ' ' ORDER BY title) FROM togethers) || ' | ' || (SELECT string_agg(DISTINCT why, ' ') FROM togethers) || ' | ' ||
			(SELECT string_agg(DISTINCT state, ' ') FROM together_shares) || ' | ' || (SELECT string_agg(direction, ' ') FROM together_moves) || ' | ' || (SELECT count(*) FROM together_backs) || ' | ' ||
			(SELECT count(*) FROM pg_class WHERE relkind = 'r' AND relname IN ('together_yeses', 'together_outs', 'together_news'))`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if want := "collecting collecting complete complete complete complete returning returned | cancelled | asked | out | 0 | 0"; got != want {
			t.Fatalf("round %d, down: %s, want %s", round, got, want)
		}
	}
}
