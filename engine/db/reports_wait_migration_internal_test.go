package db

import (
	"context"
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// 01625 (reports wait for a person): pages suspended by the count of
// reports alone go back to what they were; a page a person suspended, or
// whose suspension a person upheld, stays suspended. After it, one
// address reporting one page counts once, one address leaves ten reports
// a day, and a page holds thirty open reports. It goes down and up again.
func TestReportsWaitForAPersonMigration(t *testing.T) {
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
	if _, err := p.UpTo(ctx, 1624); err != nil {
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
	id := func(kind string, n int) string { return fmt.Sprintf("00000000-0000-0000-0000-%04s%08d", kind, n) }
	hash := func(n int) []byte { h := sha256.Sum256([]byte{byte(n), byte(n >> 8)}); return h[:] }
	// Pages: 1 suspended by the count, as it was closed; 2 suspended by the
	// count and upheld by a person; 3 suspended by an operator; 4 suspended
	// by the count, its review still waiting; 5 to 16 live.
	for n := 1; n <= 16; n++ {
		exec(`INSERT INTO tenants (id, name, plan_id) VALUES ($1, $2, gen_random_uuid())`, id("aaaa", n), fmt.Sprintf("Shop %d", n))
		exec(`INSERT INTO storefronts (id, tenant_id, slug, created_by, status) VALUES ($1, $2, $3, 'test', 'published')`, id("bbbb", n), id("aaaa", n), fmt.Sprintf("shop-%d", n))
	}
	suspend := func(n int, before, by string) {
		exec(`UPDATE storefronts SET status = 'suspended', status_before_suspension = $2, suspended_by = $3, suspended_reason = 'Reported',
			suspended_at = now() - interval '1 hour' WHERE id = $1`, id("bbbb", n), before, by)
	}
	suspend(1, "closed", "system:reports")
	suspend(2, "published", "system:reports")
	suspend(3, "published", "operator:ada@taskiem.test")
	suspend(4, "published", "system:reports")
	exec(`INSERT INTO storefront_reviews (id, tenant_id, storefront_id, kind, status, created_by, decided_by, decision_note, decided_at)
		VALUES (gen_random_uuid(), $1, $2, 'reports', 'rejected', 'system:reports', 'operator:ada@taskiem.test', 'It is a scam.', now())`, id("aaaa", 2), id("bbbb", 2))
	exec(`INSERT INTO storefront_reviews (id, tenant_id, storefront_id, kind, created_by) VALUES (gen_random_uuid(), $1, $2, 'reports', 'system:reports')`,
		id("aaaa", 4), id("bbbb", 4))
	// One address left three open reports on page 5, as it could.
	for range 3 {
		exec(`INSERT INTO page_reports (id, tenant_id, kind, site_id, reason, ip_hash) VALUES (gen_random_uuid(), $1, 'storefront', $2, 'scam', $3)`,
			id("aaaa", 5), id("bbbb", 5), hash(900))
	}

	if _, err := p.UpTo(ctx, 1625); err != nil {
		t.Fatal(err)
	}
	for n, want := range map[int]string{1: "closed", 2: "suspended", 3: "suspended", 4: "published", 5: "published"} {
		var got string
		var by *string
		if err := conn.QueryRow(ctx, `SELECT status, suspended_by FROM storefronts WHERE id = $1`, id("bbbb", n)).Scan(&got, &by); err != nil {
			t.Fatal(err)
		}
		if got != want || (got != "suspended") != (by == nil) {
			t.Errorf("page %d is %s (suspended by %v), want %s", n, got, by, want)
		}
	}
	var n int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action = 'storefront.restore' AND actor_id = 'system:reports'`).Scan(&n); err != nil || n != 2 {
		t.Errorf("%d restores in the audit log, want 2 (%v)", n, err)
	}
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM storefront_reviews WHERE kind = 'reports' AND status = 'pending'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d reviews of reports still waiting (%v)", n, err)
	}
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM page_reports WHERE site_id = $1 AND status = 'open'`, id("bbbb", 5)).Scan(&n); err != nil || n != 1 {
		t.Errorf("%d open reports from one address on one page, want 1 (%v)", n, err)
	}
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_proc WHERE proname = 'taskiem_reported_pages'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("the function that counted reports to suspend is still there (%d, %v)", n, err)
	}

	report := func(who, page int) bool {
		t.Helper()
		var ok bool
		if err := conn.QueryRow(ctx, `SELECT taskiem_public_report('storefront', $1, 'scam', '', NULL, $2)`, id("bbbb", page), hash(who)).Scan(&ok); err != nil {
			t.Fatal(err)
		}
		return ok
	}
	// One address, one page: once. Not again while it is open, nor soon after it is handled.
	if !report(1, 6) || report(1, 6) {
		t.Error("one address reporting one page twice was not counted once")
	}
	exec(`UPDATE page_reports SET status = 'dismissed' WHERE site_id = $1`, id("bbbb", 6))
	if report(1, 6) {
		t.Error("a dismissed report was left again at once")
	}
	if report(900, 5) {
		t.Error("an address with an open report from before left another")
	}
	// One address across pages: ten a day.
	took := 0
	for page := 5; page <= 16; page++ {
		if report(2, page) {
			took++
		}
	}
	if took != 10 {
		t.Errorf("one address left %d reports in a day, want 10", took)
	}
	// One page: thirty open, then no more until a person handles some.
	took = 0
	for who := 100; who < 150; who++ {
		if report(who, 7) {
			took++
		}
	}
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM page_reports WHERE site_id = $1 AND status = 'open'`, id("bbbb", 7)).Scan(&n); err != nil || n != 30 {
		t.Errorf("%d open reports on one page, want 30 (%v)", n, err)
	}
	exec(`UPDATE page_reports SET status = 'dismissed' WHERE site_id = $1`, id("bbbb", 7))
	if !report(200, 7) {
		t.Error("a page whose reports were handled takes no new one")
	}

	// Down and up again; nothing is suspended again on the way.
	exec(`DELETE FROM page_reports`)
	if _, err := p.DownTo(ctx, 1624); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_proc p WHERE p.proname = 'taskiem_reported_pages' AND has_function_privilege('taskiem_app', p.oid, 'EXECUTE')`).Scan(&n); err != nil || n != 1 {
		t.Errorf("down: taskiem_reported_pages for taskiem_app: %d %v", n, err)
	}
	if _, err := p.UpTo(ctx, 1625); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM storefronts WHERE status = 'suspended'`).Scan(&n); err != nil || n != 2 {
		t.Errorf("%d pages suspended after down and up, want 2 (%v)", n, err)
	}
}
