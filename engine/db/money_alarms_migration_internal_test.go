package db

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 01880 brings in what was only logged until then (a payment owed back, a
// transfer to a closed wallet, an account moderators closed with a wallet),
// goes down and up again, and leaves row-level security forced.
func TestMoneyAlarmsMigration(t *testing.T) {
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
	if _, err := p.UpTo(ctx, 1870); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	const live, test = "00000000-0000-0000-0000-0000000000a1", "00000000-0000-0000-0000-0000000000a2"
	// Only what the migration reads: other tables' rules are not its concern.
	if _, err := conn.Exec(ctx, `SET session_replication_role = replica;
		INSERT INTO tenants (id, name, plan_id) VALUES ('`+live+`', 'Live', gen_random_uuid()), ('`+test+`', 'Test', gen_random_uuid());
		INSERT INTO receive_money (tenant_id, connection_id, mode, wallet_id, owner_type, account_reference, created_by)
			VALUES ('`+live+`', gen_random_uuid(), 'live', 'W-1', 'client_end_business', 'r1', 't'), ('`+test+`', gen_random_uuid(), 'test', 'W-2', 'client_end_business', 'r2', 't');
		INSERT INTO wallet_transfers_in (tenant_id, transfer_id, to_wallet, amount_kobo, done_at, outcome)
			VALUES ('`+live+`', 'T1', 'W-9', 700, now(), 'dropped'), ('`+live+`', 'T2', 'W-8', 800, now(), 'written'), ('`+test+`', 'T3', 'W-9', 900, now(), 'dropped');
		INSERT INTO audit_log (tenant_id, chain_seq, actor_type, actor_id, action, target, detail, prev_hash, hash, at)
			SELECT x.t::uuid, x.n, 'system', 's', x.action, x.target, x.detail::jsonb, decode(repeat('00', 32), 'hex'), decode(repeat('00', 32), 'hex'), now() FROM (VALUES
				('`+live+`', 1, 'billing.payment.unapplied', 'tkm-1', '{"invoice":"I-1","amount_kobo":1500,"reason":"already_paid","paid_reference":"tkm-0"}'),
				('`+live+`', 2, 'you.wallet.close', '`+live+`', '{"how":"closed_by_moderators","wallet":true}'),
				('`+test+`', 1, 'you.wallet.close', '`+test+`', '{"how":"closed_by_moderators","wallet":true}')) x (t, n, action, target, detail);
		SET session_replication_role = origin`); err != nil {
		t.Fatal(err)
	}
	for round := range 2 {
		if _, err := p.UpTo(ctx, 1880); err != nil {
			t.Fatal(err)
		}
		rows, err := conn.Query(ctx, `SELECT kind || ' ' || ref || ' ' || COALESCE(amount_kobo::text, '-') || ' ' || COALESCE(detail->>'why', detail->>'wallet') FROM money_alarms ORDER BY 1`)
		if err != nil {
			t.Fatal(err)
		}
		got, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"charged_twice tkm-1 1500 already_paid", "closed_wallet " + live + " - W-1", "no_owner transfer:T1 700 W-9"}
		if len(got) != len(want) {
			t.Fatalf("round %d: %q", round, got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("round %d: %q, want %q", round, got[i], want[i])
			}
		}
		var open int
		if err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_class WHERE relname IN ('audit_log', 'wallet_transfers_in', 'receive_money', 'money_alarms', 'money_jobs') AND NOT (relrowsecurity AND relforcerowsecurity)`).
			Scan(&open); err != nil || open != 0 {
			t.Fatalf("tables left open: %d %v", open, err)
		}
		if _, err := p.DownTo(ctx, 1870); err != nil {
			t.Fatal(err)
		}
	}
}
