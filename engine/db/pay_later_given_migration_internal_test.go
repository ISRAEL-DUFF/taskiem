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

// 01880 lets every business already buying on credit pay later, on the terms
// it had, and no other; a business whose orders were accepted by themselves
// keeps that for a week, and its seller is on the worker's list to be told.
func TestPayLaterGivenMigration(t *testing.T) {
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
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := conn.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	tenant := func(name string) uuid.UUID {
		t.Helper()
		id := uuid.New()
		exec(`INSERT INTO tenants (id, name, plan_id) VALUES ($1, $2, gen_random_uuid())`, id, name)
		return id
	}
	seller := tenant("Seller")
	type buyer struct{ id, link uuid.UUID }
	link := func(name, status string) buyer {
		t.Helper()
		b := buyer{id: tenant(name), link: uuid.New()}
		x, y := seller, b.id
		if strings.Compare(x.String(), y.String()) > 0 {
			x, y = y, x
		}
		exec(`INSERT INTO business_links (id, a_tenant, b_tenant, status, requested_by, requester_actor, how, role, expires_at)
			VALUES ($1, $2, $3, $4, $2, 'user:x', 'code', 'both', now() + interval '1 day')`, b.link, x, y, status)
		return b
	}
	trade := func(b buyer, auto bool, days, limit any) {
		t.Helper()
		exec(`INSERT INTO trade_settings (tenant_id, link_id, invoice_at, auto_accept, terms_days, credit_limit_kobo, updated_by) VALUES ($1, $2, 'accepted', $3, $4, $5, 'user:x')`,
			seller, b.link, auto, days, limit)
	}
	settled := link("Only when invoiced", "active")
	trade(settled, false, nil, nil)
	terms := link("Terms", "active")
	trade(terms, false, 30, nil)
	limit := link("Limit", "active")
	trade(limit, false, nil, 50000000)
	own := link("Own switch", "active")
	trade(own, true, nil, nil)
	owes := link("Owes", "active")
	fresh := link("New", "active")
	gone := link("Ended", "ended")
	trade(gone, false, 7, nil)
	invoice := func(b buyer, status string) {
		t.Helper()
		exec(`SET session_replication_role = replica`)
		exec(`INSERT INTO customer_invoices (id, tenant_id, number, customer, subject_id, lines, total_kobo, connection, fee_paid_by, allow_part_payments, created_by, status, customer_key)
			VALUES (gen_random_uuid(), $1, $4, '{}', gen_random_uuid(), '[]', 100, '', 'business', false, 'user:x', $3, 'link:' || $2)`, seller, b.id.String(), status, "INV-"+status)
		exec(`SET session_replication_role = origin`)
	}
	invoice(owes, "sent")
	invoice(fresh, "paid")

	// As a real server's schema owner runs it: no superuser, so row-level
	// security, forced, holds for it too.
	owner := "later_owner_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	exec(`CREATE ROLE ` + owner)
	defer func() {
		_, _ = conn.Exec(ctx, `REASSIGN OWNED BY `+owner+` TO CURRENT_USER`)
		_, _ = conn.Exec(ctx, `DROP OWNED BY `+owner)
		if _, err := conn.Exec(ctx, `DROP ROLE `+owner); err != nil {
			t.Error(err)
		}
	}()
	exec(`GRANT USAGE, CREATE ON SCHEMA public TO ` + owner)
	exec(`GRANT SELECT, REFERENCES ON ALL TABLES IN SCHEMA public TO ` + owner)
	exec(`GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO ` + owner)
	for _, table := range []string{"trade_settings", "supplier_terms", "link_orders", "storefront_orders", "customer_invoices", "business_links", "link_orders_due", "bills", "goose_db_version"} {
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
	if _, err := asOwner.UpTo(ctx, 1880); err != nil {
		t.Fatal(err)
	}

	for name, x := range map[string]struct {
		b      buyer
		given  bool
		mirror bool
		until  bool
	}{
		"only an invoice day": {b: settled}, "terms": {b: terms, given: true, mirror: true}, "a limit": {b: limit, given: true, mirror: true},
		"its own switch": {b: own, given: true, mirror: true, until: true}, "an open invoice": {b: owes, given: true, mirror: true},
		"nothing owed": {b: fresh}, "a link that ended": {b: gone, given: true},
	} {
		var given, mirror, until bool
		if err := conn.QueryRow(ctx, `SELECT COALESCE((SELECT pay_later FROM trade_settings WHERE tenant_id = $1 AND link_id = $2), false),
			EXISTS (SELECT 1 FROM supplier_terms t JOIN trade_settings s ON s.link_id = t.link_id AND s.terms_days IS NOT DISTINCT FROM t.terms_days
				AND s.credit_limit_kobo IS NOT DISTINCT FROM t.credit_limit_kobo WHERE t.tenant_id = $3 AND t.link_id = $2),
			COALESCE((SELECT auto_accept_until BETWEEN now() + interval '6 days 23 hours' AND now() + interval '7 days 1 hour' FROM trade_settings WHERE tenant_id = $1 AND link_id = $2), false)`,
			seller, x.b.link, x.b.id).Scan(&given, &mirror, &until); err != nil {
			t.Fatal(err)
		}
		if given != x.given || mirror != x.mirror || until != x.until {
			t.Errorf("%s: pays later %v, its side says so %v, a week more %v", name, given, mirror, until)
		}
	}
	var told int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM link_orders_due WHERE kind = 'switch' AND tenant_id = $1 AND object_id = $1`, seller).Scan(&told); err != nil || told != 1 {
		t.Errorf("to be told: %d %v", told, err)
	}
	// Forced again for every table it lifted it for.
	var loose int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_class WHERE relname IN ('trade_settings', 'supplier_terms', 'link_orders', 'storefront_orders', 'customer_invoices', 'business_links', 'link_orders_due')
		AND NOT relforcerowsecurity`).Scan(&loose); err != nil || loose != 0 {
		t.Errorf("row-level security not forced on %d tables: %v", loose, err)
	}
	// And back.
	if _, err := p.DownTo(ctx, 1870); err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(ctx, 1880); err != nil {
		t.Fatal(err)
	}
}
