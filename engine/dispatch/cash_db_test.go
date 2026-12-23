package dispatch_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/dispatch"
)

// The cash each rider holds, by its age; what came back today; and the
// owner told once each time a rider's oldest cash passes the limit
// (ecommerce §10.2).
func TestCashWithRiders(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	musa := w.rider("Musa", "+2348031110001", "Lekki")
	chidi := w.rider("Chidi", "+2348031110002", "Lekki")
	now := time.Now()
	w.d.Now = func() time.Time { return now }
	// Musa took cash for three orders: five hours, two days and four days
	// ago. Chidi for one, an hour ago.
	aged := func(rider uuid.UUID, ago time.Duration) {
		t.Helper()
		ref := w.deliver(rider, 50000, true)
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE rider_remittances m SET created_at = $2 FROM deliveries x JOIN storefront_orders o ON o.id = x.order_id
			WHERE m.delivery_id = x.id AND o.reference = $1`, ref, now.Add(-ago)); err != nil {
			t.Fatal(err)
		}
	}
	aged(musa.ID, 5*time.Hour)
	aged(musa.ID, 48*time.Hour)
	aged(musa.ID, 96*time.Hour)
	aged(chidi.ID, time.Hour)

	cash := func() dispatch.RiderCash {
		t.Helper()
		var c dispatch.RiderCash
		w.in(func(tx pgx.Tx) (err error) {
			c, err = dispatch.CashTx(ctx, tx, w.env.Tenant, now, time.UTC)
			return err
		})
		return c
	}
	c := cash()
	if c.LateDays != dispatch.DefaultLateDays || len(c.Riders) != 2 || c.InTodayKobo != 0 {
		t.Fatalf("cash: %+v", c)
	}
	// An order is ₦6,500 in cash: the oldest first.
	m, ch := c.Riders[0], c.Riders[1]
	if m.RiderID != musa.ID || m.UnderDayKobo != 650000 || m.DaysKobo != 650000 || m.OverDaysKobo != 650000 || !m.Late || !m.Oldest.Equal(now.Add(-96*time.Hour).Truncate(time.Microsecond)) {
		t.Fatalf("Musa: %+v", m)
	}
	if ch.RiderID != chidi.ID || ch.UnderDayKobo != 650000 || ch.DaysKobo != 0 || ch.OverDaysKobo != 0 || ch.Late {
		t.Fatalf("Chidi: %+v", ch)
	}

	// The sweep tells the owner of Musa, once; not of Chidi.
	sweep := func() {
		t.Helper()
		if err := w.d.Sweep(ctx); err != nil {
			t.Fatal(err)
		}
	}
	sweep()
	sweep()
	if n := w.alerts(dispatch.AlertLateCash); n != 1 {
		t.Fatalf("told %d times, want once", n)
	}
	var title, body string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT title, body FROM alerts WHERE tenant_id = $1 AND kind = $2`, w.env.Tenant, dispatch.AlertLateCash).Scan(&title, &body); err != nil {
		t.Fatal(err)
	}
	if title != "Musa has held ₦19,500 of your cash for 4 days" || !strings.Contains(body, "past your limit of 2 days") {
		t.Fatalf("the alert: %q %q", title, body)
	}

	// He hands in the two oldest: what is left is under a day, so he is
	// below the limit and forgotten.
	w.in(func(tx pgx.Tx) error {
		_, err := w.d.RemitTx(ctx, tx, w.env.Tenant, musa.ID, 2*650000, "cash", nil, "user:ada")
		return err
	})
	if c := cash(); c.InTodayKobo != 2*650000 || len(c.Riders) != 2 || c.Riders[0].Late || c.Riders[1].Late || c.Riders[0].UnderDayKobo != 650000 {
		t.Fatalf("after handing in: %+v", c)
	}
	sweep()
	if n := w.alerts(dispatch.AlertLateCash); n != 1 {
		t.Fatalf("below the limit: told %d times", n)
	}
	// A day and more on, Chidi's and Musa's are past it again: each told.
	now = now.Add(50 * time.Hour)
	sweep()
	sweep()
	if n := w.alerts(dispatch.AlertLateCash); n != 3 {
		t.Fatalf("passing it again: told %d times, want 3", n)
	}

	// The limit raised past their cash: nobody is late, and nobody told.
	w.in(func(tx pgx.Tx) error { return dispatch.SetLateDaysTx(ctx, tx, w.env.Tenant, 5, "user:ada") })
	sweep()
	if c := cash(); c.LateDays != 5 || c.Riders[0].Late || c.Riders[1].Late {
		t.Fatalf("a limit of 5 days: %+v", c)
	}
	var left int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM rider_cash_late WHERE tenant_id = $1`, w.env.Tenant).Scan(&left); err != nil || left != 0 {
		t.Fatalf("riders still marked late: %d %v", left, err)
	}
	// The limit is 1 to 30 days.
	for _, bad := range []int{0, 31, -1} {
		err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.env.Tenant}, func(tx pgx.Tx) error { return dispatch.SetLateDaysTx(ctx, tx, w.env.Tenant, bad, "user:ada") })
		if !errors.Is(err, dispatch.ErrInvalid) {
			t.Errorf("a limit of %d days: %v", bad, err)
		}
	}
	// Saving the other settings keeps the limit.
	w.in(func(tx pgx.Tx) error {
		s, err := dispatch.GetSettings(ctx, tx, w.env.Tenant)
		if err != nil {
			return err
		}
		_, err = dispatch.SaveSettings(ctx, tx, w.env.Tenant, s, "user:ada")
		return err
	})
	if c := cash(); c.LateDays != 5 {
		t.Fatalf("the limit after other settings were saved: %d", c.LateDays)
	}
}
