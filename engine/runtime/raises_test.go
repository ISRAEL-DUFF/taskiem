package runtime_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/runtime"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

func raise(t *testing.T, e *rt.Env, tenant uuid.UUID, key string, value float64, until time.Time) error {
	t.Helper()
	err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := e.Store.RaiseLimitTx(ctx, tx, tenant, key, value, until, "busy week", "operator:op")
		return err
	})
	e.Store.ForgetLimits(tenant)
	return err
}

func queued(t *testing.T, e *rt.Env, tenant uuid.UUID) int {
	t.Helper()
	e.Store.ForgetLimits(tenant)
	l, err := e.Store.LimitsFor(ctx, tenant)
	if err != nil {
		t.Fatal(err)
	}
	return l.MaxQueuedRuns
}

// come makes every raise's date come.
func come(t *testing.T, e *rt.Env) {
	t.Helper()
	if _, err := e.DB.Admin.Exec(ctx, `UPDATE limit_raises SET until = now() - interval '1 minute' WHERE ended_at IS NULL`); err != nil {
		t.Fatal(err)
	}
	if err := e.Store.EndRaises(ctx); err != nil {
		t.Fatal(err)
	}
}

func how(t *testing.T, e *rt.Env, tenant uuid.UUID) (out string) {
	t.Helper()
	if err := e.DB.Admin.QueryRow(ctx, `SELECT coalesce(string_agg(coalesce(ended_how, 'open'), ' ' ORDER BY raised_at), '') FROM limit_raises WHERE tenant_id = $1`, tenant).Scan(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

// A raised limit goes back to what it was, however often it was raised,
// and to nothing set at all when nothing was.
func TestARaisedLimitGoesBack(t *testing.T) {
	e := rt.New(t)
	week := time.Now().Add(7 * 24 * time.Hour)
	first := queued(t, e, e.Tenant)
	for _, v := range []int{first * 2, first * 3} {
		if err := raise(t, e, e.Tenant, "max_queued_runs", float64(v), week); err != nil {
			t.Fatal(err)
		}
		if got := queued(t, e, e.Tenant); got != v {
			t.Fatalf("raised to %d, want %d", got, v)
		}
	}
	if err := e.Store.EndRaises(ctx); err != nil || queued(t, e, e.Tenant) != first*3 {
		t.Fatalf("ended before its day: %v", err)
	}
	come(t, e)
	if got := queued(t, e, e.Tenant); got != first {
		t.Errorf("back to %d, want %d", got, first)
	}
	var set bool
	if err := e.DB.Admin.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tenant_limits WHERE tenant_id = $1 AND max_queued_runs IS NOT NULL)`, e.Tenant).Scan(&set); err != nil || set {
		t.Errorf("a value was left set (%v)", err)
	}
	if got := how(t, e, e.Tenant); got != "replaced over" {
		t.Errorf("ended: %s", got)
	}

	// Its own value comes back too.
	setLimits(t, e, e.Tenant, map[string]any{"max_queued_runs": first + 7})
	if err := raise(t, e, e.Tenant, "max_queued_runs", float64(first+10), week); err != nil {
		t.Fatal(err)
	}
	come(t, e)
	if got := queued(t, e, e.Tenant); got != first+7 {
		t.Errorf("back to %d, want its own %d", got, first+7)
	}
}

// A limit set for good while it is raised stays: nothing puts it back.
func TestALimitSetWhileRaisedStays(t *testing.T) {
	e := rt.New(t)
	first := queued(t, e, e.Tenant)
	if err := raise(t, e, e.Tenant, "max_queued_runs", float64(first*2), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	setLimits(t, e, e.Tenant, map[string]any{"max_queued_runs": first * 2}) // the very same number
	come(t, e)
	if got := queued(t, e, e.Tenant); got != first*2 {
		t.Errorf("went back to %d", got)
	}
	if got := how(t, e, e.Tenant); got != "replaced" {
		t.Errorf("ended: %s", got)
	}
}

// What cannot be raised, and what takes two people.
func TestRaisesRefused(t *testing.T) {
	e := rt.New(t)
	now := float64(queued(t, e, e.Tenant))
	week := time.Now().Add(7 * 24 * time.Hour)
	for name, c := range map[string]struct {
		value float64
		until time.Time
	}{
		"the same":     {now, week},
		"less":         {now - 1, week},
		"in the past":  {now * 2, time.Now().Add(-time.Hour)},
		"for too long": {now * 2, time.Now().AddDate(2, 0, 0)},
	} {
		if err := raise(t, e, e.Tenant, "max_queued_runs", c.value, c.until); !errors.Is(err, runtime.ErrRaise) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Already without a limit.
	setLimits(t, e, e.Tenant, map[string]any{"runs_per_day": 0})
	if err := raise(t, e, e.Tenant, "runs_per_day", 5, week); !errors.Is(err, runtime.ErrRaise) {
		t.Errorf("no limit already: %v", err)
	}
	const day = 24 * time.Hour
	for _, c := range []struct {
		now, value float64
		lasts      time.Duration
		small      bool
	}{{100, 200, 31 * day, true}, {100, 201, day, false}, {100, 0, day, false}, {0, 5, day, false}, {100, 150, 32 * day, false}} {
		if got := runtime.SmallRaise(c.now, c.value, c.lasts); got != c.small {
			t.Errorf("%v to %v for %v: small %v", c.now, c.value, c.lasts, got)
		}
	}
}

// Some limits have no "no limit": 0 is a small default, and is refused.
// A raise in force is not lowered by a smaller one.
func TestRaisesThatWouldLower(t *testing.T) {
	e := rt.New(t)
	week := time.Now().Add(7 * 24 * time.Hour)
	for _, k := range []string{"ingest_burst", "ingest_ceiling_burst", "container_concurrency", "container_minutes_monthly"} {
		if err := raise(t, e, e.Tenant, k, 0, week); !errors.Is(err, runtime.ErrRaise) {
			t.Errorf("%s to 0: %v", k, err)
		}
	}
	first := queued(t, e, e.Tenant)
	if err := raise(t, e, e.Tenant, "max_queued_runs", float64(first*9), week); err != nil {
		t.Fatal(err)
	}
	if err := raise(t, e, e.Tenant, "max_queued_runs", float64(first*2), week); !errors.Is(err, runtime.ErrRaise) {
		t.Errorf("a smaller raise over a bigger one: %v", err)
	}
	if err := raise(t, e, e.Tenant, "max_queued_runs", 0, week); err != nil {
		t.Errorf("lifted altogether: %v", err)
	}
	if err := raise(t, e, e.Tenant, "max_queued_runs", float64(first*9), week); !errors.Is(err, runtime.ErrRaise) {
		t.Errorf("a number over none: %v", err)
	}
	come(t, e)
	if got := queued(t, e, e.Tenant); got != first {
		t.Errorf("back to %d, want %d", got, first)
	}
}

// A limit a partner sets while staff have it raised stays, as an operator's.
func TestALimitAPartnerSetsWhileRaisedStays(t *testing.T) {
	e := rt.New(t)
	sub := uuid.Must(uuid.NewV7())
	if _, err := e.DB.Admin.Exec(ctx, `INSERT INTO tenants (id, name, parent_id, plan_id) SELECT $1, 'Sub', id, plan_id FROM tenants WHERE id = $2`, sub, e.Tenant); err != nil {
		t.Fatal(err)
	}
	first := queued(t, e, sub)
	if err := raise(t, e, sub, "max_queued_runs", float64(first+5), time.Now().Add(time.Hour)); err == nil {
		t.Error("raised above its partner")
	}
	setLimits(t, e, sub, map[string]any{"max_queued_runs": 10})
	if err := raise(t, e, sub, "max_queued_runs", 20, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{sub}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT taskiem_set_tenant_limits($1, '{"max_queued_runs": 20}', 'partner')`, sub)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	come(t, e)
	if got := queued(t, e, sub); got != 20 {
		t.Errorf("went back to %d", got)
	}
}
