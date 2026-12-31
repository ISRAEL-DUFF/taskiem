package stuckwatch_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/stuckwatch"
)

var ctx = context.Background()

func exec(t *testing.T, d *dbtest.DB, sql string, args ...any) {
	t.Helper()
	if _, err := d.Admin.Exec(ctx, sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func counts(t *testing.T, d *dbtest.DB) map[string]int64 {
	t.Helper()
	list, err := stuckwatch.Counts(ctx, d.App)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != len(stuckwatch.Kinds) {
		t.Fatalf("%d kinds", len(list))
	}
	out := map[string]int64{}
	for _, c := range list {
		if c.N > 0 {
			out[c.Name] = c.N
		}
	}
	return out
}

// What has only just come, or fails for the first times, is not stuck.
func TestWhatWaitsTooLong(t *testing.T) {
	d := dbtest.New(t)
	a, b := d.SeedTenant(t, nil).ID, d.SeedTenant(t, nil).ID
	for _, x := range []struct {
		kind, sql   string
		fresh, late string // the interval that makes it one or the other
	}{
		{"form_files", `INSERT INTO form_file_deletions (tenant_id, storage_key, queued_at) VALUES ($1, gen_random_uuid()::text, now() - $2::interval)`, "2 hours", "2 days"},
		{"unread", `INSERT INTO inbox_drops (tenant_id, kind, at) VALUES ($1, 'forms', now() - $2::interval)`, "5 days", "1 hour"},
		{"bill_copies", `INSERT INTO link_mirrors_due (tenant_id, invoice_id, tries) VALUES ($1, gen_random_uuid(), extract(epoch FROM $2::interval)::int)`, "4 seconds", "5 seconds"},
		{"order_copies", `INSERT INTO link_orders_due (tenant_id, kind, object_id, tries) VALUES ($1, 'stock', gen_random_uuid(), extract(epoch FROM $2::interval)::int)`, "4 seconds", "9 seconds"},
		{"refunds", `INSERT INTO link_orders_due (tenant_id, kind, object_id, tries) VALUES ($1, 'refund', gen_random_uuid(), extract(epoch FROM $2::interval)::int)`, "4 seconds", "9 seconds"},
		{"tables", `INSERT INTO data_table_projects (tenant_id, status, project_name, updated_at) VALUES ($1, 'enabling', 'x', now() - $2::interval)`, "2 minutes", "2 hours"},
	} {
		exec(t, d, x.sql, a, x.fresh)
		if n := counts(t, d)[x.kind]; n != 0 {
			t.Errorf("%s: fresh ones count: %d", x.kind, n)
		}
		exec(t, d, x.sql, b, x.late)
		if n := counts(t, d)[x.kind]; n != 1 {
			t.Errorf("%s: %d late", x.kind, n)
		}
	}
	list, err := stuckwatch.Counts(ctx, d.App)
	if err != nil {
		t.Fatal(err)
	}
	if p := stuckwatch.Problems(list); len(p) != 5 || slices.ContainsFunc(p, func(l string) bool { return strings.Contains(l, "data tables") }) {
		t.Errorf("alarms: %v", p)
	}
	// Staff's list is not the app's to read.
	tx, err := d.App.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := stuckwatch.List(ctx, tx, ""); err == nil {
		t.Error("anyone may read whose work waits")
	}
}

// One that fails for good keeps its alarm on: another that begins to fail on
// a later day changes the line, so someone is told again.
func TestAnOldOneHidesNoNewOne(t *testing.T) {
	d := dbtest.New(t)
	a := d.SeedTenant(t, nil).ID
	add := func(since string) string {
		t.Helper()
		exec(t, d, `INSERT INTO link_orders_due (tenant_id, kind, object_id, tries, failing_since) VALUES ($1, 'stock', gen_random_uuid(), 9, $2)`, a, since)
		list, err := stuckwatch.Counts(ctx, d.App)
		if err != nil {
			t.Fatal(err)
		}
		p := stuckwatch.Problems(list)
		if len(p) != 1 {
			t.Fatal(p)
		}
		return p[0]
	}
	old := add("2026-03-02T09:00:00+01:00")
	if !strings.Contains(old, "the last since 2 March") {
		t.Error(old)
	}
	if again := add("2026-03-02T21:00:00+01:00"); again != old {
		t.Errorf("the same day says it again: %s", again)
	}
	if later := add("2026-03-09T00:30:00+01:00"); !strings.Contains(later, "the last since 9 March") {
		t.Errorf("a new one is hidden: %s", later)
	}
}

// A copy that failed for six weeks no longer stops every other.
func TestCopiesGoOnForEver(t *testing.T) {
	d := dbtest.New(t)
	a := d.SeedTenant(t, nil).ID
	exec(t, d, `INSERT INTO link_mirrors_due (tenant_id, invoice_id, tries) VALUES ($1, gen_random_uuid(), 1100), ($1, gen_random_uuid(), 0)`, a)
	exec(t, d, `INSERT INTO link_orders_due (tenant_id, kind, object_id, tries) VALUES ($1, 'stock', gen_random_uuid(), 1100)`, a)
	var n int
	if err := d.App.QueryRow(ctx, `SELECT count(*) FROM taskiem_link_mirrors_claim(50)`).Scan(&n); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if err := d.App.QueryRow(ctx, `SELECT count(*) FROM taskiem_link_orders_claim(50)`).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}

func service(t *testing.T, d *dbtest.DB, name string) stuckwatch.Service {
	t.Helper()
	list, err := stuckwatch.Services(ctx, d.App)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range list {
		if s.Connector == name {
			return s
		}
	}
	t.Fatalf("%s is not known: %v", name, list)
	return stuckwatch.Service{}
}

// A service fails when it does so for more than one business, and is well
// again as soon as it answers.
func TestAServiceThatFails(t *testing.T) {
	d := dbtest.New(t)
	r := &stuckwatch.Recorder{Pool: d.App}
	a, b := uuid.New(), uuid.New()
	down := fmt.Errorf("http 503: %w", effects.ErrRetryable)
	for range 5 {
		r.Error(a, "paystack@1", down)
	}
	r.Error(a, "paystack@1", nil)
	r.Flush()
	if s := service(t, d, "paystack"); s.Failing() || !s.Look() || s.Failed != 5 || s.OK != 1 {
		t.Errorf("one business's: %+v", s)
	}
	r.Error(a, "paystack@1", down)
	r.Flush() // each may be counted by another process
	r.Error(b, "paystack@1", errors.New("dial tcp 10.0.0.1:443: i/o timeout for ada@example.com"))
	r.Error(b, "paystack@1", fmt.Errorf("http 401: %w", effects.ErrFatal))
	r.Flush()
	s := service(t, d, "paystack")
	if !s.Failing() || s.Failed != 7 || s.Refused != 1 || s.Businesses != 2 || s.Fault == nil || *s.Fault != "too slow" {
		t.Fatalf("two businesses': %+v", s)
	}
	if p := stuckwatch.ServiceProblems([]stuckwatch.Service{s}); len(p) != 1 || !strings.HasPrefix(p[0], "services: paystack does not answer") {
		t.Errorf("the alarm: %v", p)
	}
	exec(t, d, `UPDATE connector_calls SET at = at - interval '30 minutes'`)
	for range 3 {
		r.Error(b, "paystack@1", nil)
	}
	r.Flush()
	if s := service(t, d, "paystack"); s.Failing() || s.Look() {
		t.Errorf("answers again: %+v", s)
	}
	(*stuckwatch.Recorder)(nil).Error(a, "x@1", nil) // counts nothing
}

func TestFaultKeepsNoWords(t *testing.T) {
	for words, want := range map[string]string{
		"paystack: http 503: ada@example.com owes ₦500": "http 503", "http 429 slow down": "http 429",
		"context deadline exceeded": "too slow", "connection refused by 08030000042": "no answer",
	} {
		if got := stuckwatch.FaultOf(words); got != want {
			t.Errorf("%q: %q", words, got)
		}
	}
}

func TestTheServersOwnKeys(t *testing.T) {
	d := dbtest.New(t)
	now := func() stuckwatch.Key {
		t.Helper()
		k, err := stuckwatch.Keys(ctx, d.App)
		if err != nil || len(k) != 1 {
			t.Fatal(k, err)
		}
		return k[0]
	}
	in := func(days int) *time.Time { e := time.Now().AddDate(0, 0, days); return &e }
	check := func(err error, ends *time.Time) {
		stuckwatch.Checked(ctx, d.App, nil, stuckwatch.DataTables, err, ends, "")
	}
	check(nil, in(200))
	if k := now(); k.Bad || k.Warns || k.Label == "" {
		t.Errorf("well: %+v", k)
	}
	check(nil, in(20))
	if k := now(); k.Bad || !k.Warns {
		t.Errorf("ends in 20 days: %+v", k)
	}
	check(nil, in(3))
	if k := now(); !k.Bad || k.Down {
		t.Errorf("ends in 3 days: %+v", k)
	}
	check(nil, in(-1))
	if p := stuckwatch.KeyProblems([]stuckwatch.Key{now()}); len(p) != 1 || !strings.Contains(p[0], " ended on ") {
		t.Errorf("ended: %v", p)
	}
	check(nil, in(200))
	check(errors.New("refused"), nil)
	if k := now(); k.Bad || k.EndsAt == nil {
		t.Errorf("a slip: %+v", k)
	}
	check(errors.New("refused for ada@example.com"), nil)
	k := now()
	if !k.Down || strings.Contains(k.Error, "ada@") || k.BadSince == nil {
		t.Errorf("down: %+v", k)
	}
	if p := stuckwatch.KeyProblems([]stuckwatch.Key{k}); len(p) != 1 || !strings.Contains(p[0], "does not work") {
		t.Errorf("the alarm: %v", p)
	}
	stuckwatch.Gone(ctx, d.App, nil, stuckwatch.DataTables)
	if k, err := stuckwatch.Keys(ctx, d.App); err != nil || len(k) != 0 {
		t.Error(k, err)
	}
}
