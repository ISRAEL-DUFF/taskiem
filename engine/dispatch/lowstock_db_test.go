package dispatch_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/dispatch"
	"github.com/israel-duff/taskiem/engine/riderstock"
	"github.com/israel-duff/taskiem/engine/stock"
)

// How many days of stock are left, the business's and each rider's, at
// the pace it was delivered over the last 14 days; what was lost against
// riders; and the owner told once each time stock falls under the
// business's number (ecommerce §10.4).
func TestStockDaysLeft(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	lagos, _ := time.LoadLocation("Africa/Lagos")
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, lagos)
	w.d.Now = func() time.Time { return now }
	musa := w.rider("Musa", "+2348031110001", "Lekki")
	chidi := w.rider("Chidi", "+2348031110002", "Lekki")
	owner := uuid.New()
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO users (id, email, name) VALUES ($1, $2, 'Ada Obi')`, owner, owner.String()+"@own.test"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'owner')`, w.env.Tenant, owner); err != nil {
		t.Fatal(err)
	}

	n := 0
	move := func(product, name, reason string, delta int64, cost *int64) {
		t.Helper()
		n++
		w.in(func(tx pgx.Tx) error {
			_, err := stock.RecordTx(ctx, tx, w.env.Tenant, stock.Move{ItemID: product, Item: name, Reason: reason, Delta: &delta, Actor: "user:ada",
				Key: "test:" + uuid.NewString(), CostKobo: cost})
			return err
		})
	}
	cost := int64(50000)
	move("1", "Jollof rice", stock.Received, 100, &cost)
	move("2", "Shea butter", stock.Received, 10, nil)
	var rice, shea uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM stock_items WHERE tenant_id = $1 AND name = 'Jollof rice'`, w.env.Tenant).Scan(&rice); err != nil {
		t.Fatal(err)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM stock_items WHERE tenant_id = $1 AND name = 'Shea butter'`, w.env.Tenant).Scan(&shea); err != nil {
		t.Fatal(err)
	}
	lasts := func() riderstock.Lasts {
		t.Helper()
		var l riderstock.Lasts
		w.in(func(tx pgx.Tx) (err error) {
			l, err = riderstock.LastsTx(ctx, tx, w.env.Tenant, now, lagos)
			return err
		})
		return l
	}
	item := func(l riderstock.Lasts, id uuid.UUID) riderstock.ItemDays {
		for _, x := range l.Items {
			if x.StockItemID == id {
				return x
			}
		}
		t.Fatalf("no item %s in %+v", id, l.Items)
		return riderstock.ItemDays{}
	}
	held := func(l riderstock.Lasts, rider uuid.UUID) *riderstock.HeldDays {
		for _, x := range l.Riders {
			if x.RiderID == rider && x.StockItemID == rice {
				return &x
			}
		}
		return nil
	}
	// Nothing delivered: no pace, so no days.
	if x := item(lasts(), rice); x.Count != 100 || x.Delivered != 0 || x.Days != nil || x.Low {
		t.Fatalf("nothing delivered: %+v", x)
	}

	// Musa delivers rice: 3 yesterday and 4 three days ago, in the window;
	// 5 twenty days ago and 6 today, out of it.
	delivered := func(units int64, at time.Time) {
		t.Helper()
		ref := w.deliver(musa.ID, 100000, false)
		o := w.get(ref)
		n++
		w.in(func(tx pgx.Tx) error {
			d := -units
			_, err := stock.RecordTx(ctx, tx, w.env.Tenant, stock.Move{ItemID: "1", Item: "Jollof rice", Reason: stock.Order, Delta: &d, Actor: "order",
				Key: "order:" + o.ID.String() + ":1"})
			return err
		})
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE deliveries SET delivered_at = $2 WHERE order_id = $1 AND status = 'delivered'`, o.ID, at); err != nil {
			t.Fatal(err)
		}
	}
	delivered(3, now.AddDate(0, 0, -1))
	delivered(4, now.AddDate(0, 0, -3))
	delivered(5, now.AddDate(0, 0, -20))
	delivered(6, now.Add(-time.Hour))
	// 82 left, 7 delivered in 14 days (half a day): 164 days.
	l := lasts()
	if x := item(l, rice); x.Count != 82 || x.Delivered != 7 || x.Days == nil || *x.Days != 164 || x.Low {
		t.Fatalf("rice: %+v", x)
	}
	if l.LowDays != riderstock.DefaultLowDays || !l.From.Equal(time.Date(2026, 12, 8, 0, 0, 0, 0, lagos)) || !l.To.Equal(time.Date(2026, 12, 22, 0, 0, 0, 0, lagos)) {
		t.Fatalf("window: %+v", l)
	}
	if x := item(l, shea); x.Days != nil {
		t.Fatalf("shea, never delivered: %+v", x)
	}

	// Stock sent to riders is still the business's: the days do not move.
	send := func(rider uuid.UUID, product uuid.UUID, q int64, arrived *int64) {
		t.Helper()
		w.in(func(tx pgx.Tx) error {
			s, err := riderstock.SendTx(ctx, tx, w.env.Tenant, riderstock.SendIn{Rider: rider, Item: product, Quantity: q, By: "user:ada"})
			if err != nil {
				return err
			}
			_, err = riderstock.ArriveTx(ctx, tx, w.env.Tenant, s.ID, arrived, "user:ada")
			return err
		})
	}
	send(musa.ID, rice, 10, nil)
	three := int64(3)
	send(chidi.ID, rice, 4, &three)
	one := int64(1)
	send(chidi.ID, shea, 2, &one)
	l = lasts()
	// Chidi's lost one on the way: 81 left.
	if x := item(l, rice); x.Count != 81 || *x.Days != 162 {
		t.Fatalf("rice with riders: %+v", x)
	}
	// Musa holds 10 at his pace of 7 in 14 days: 20 days. Chidi delivered
	// none: no days.
	if x := held(l, musa.ID); x == nil || x.Count != 10 || x.Delivered != 7 || x.Days == nil || *x.Days != 20 || x.Low {
		t.Fatalf("Musa: %+v", x)
	}
	if x := held(l, chidi.ID); x == nil || x.Count != 3 || x.Days != nil {
		t.Fatalf("Chidi: %+v", x)
	}

	sweep := func() {
		t.Helper()
		now = now.Add(time.Minute) // each sweep at its own time, as the clock goes
		if err := w.d.Sweep(ctx); err != nil {
			t.Fatal(err)
		}
	}
	titles := func() []string {
		t.Helper()
		rows, err := w.env.DB.Admin.Query(ctx, `SELECT title FROM alerts WHERE tenant_id = $1 AND kind = $2 ORDER BY created_at, id`, w.env.Tenant, dispatch.AlertLowStock)
		if err != nil {
			t.Fatal(err)
		}
		out, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	sweep()
	if got := titles(); len(got) != 0 {
		t.Fatalf("nothing under 5 days, told %v", got)
	}

	// A count of Musa's finds 2 of 10: 4 days at his pace, under 5. Told
	// once, however often the sweep looks.
	w.in(func(tx pgx.Tx) error {
		_, err := riderstock.CountTx(ctx, tx, w.env.Tenant, musa.ID, rice, 2, "user:ada", "c1")
		return err
	})
	sweep()
	sweep()
	if got := titles(); len(got) != 1 || got[0] != "Musa's Jollof rice runs out in 4 days" {
		t.Fatalf("Musa under: %v", got)
	}

	// The business's own falls to 2: 4 days. Then 10 come in (24 days),
	// which clears it, and it falls again: told again.
	move("1", "Jollof rice", stock.Adjustment, -71, nil)
	sweep()
	sweep()
	if got := titles(); len(got) != 2 || got[1] != "Jollof rice runs out in 4 days" {
		t.Fatalf("rice under: %v", got)
	}
	// Each has its own line in an owner's bell: none hides another.
	var lines, owners int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*), count(DISTINCT user_id) FROM notifications WHERE tenant_id = $1 AND group_key LIKE 'setup:' || $2 || ':%'`,
		w.env.Tenant, dispatch.AlertLowStock).Scan(&lines, &owners); err != nil || owners != 1 || lines != 2 {
		t.Fatalf("%d lines in the bell of %d owners: %v", lines, owners, err)
	}
	var body string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT body FROM alerts WHERE tenant_id = $1 AND kind = $2 AND title = $3`, w.env.Tenant, dispatch.AlertLowStock, "Jollof rice runs out in 4 days").Scan(&body); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "You have 2, with 7 delivered in the last 14 days") || !strings.Contains(body, "under your 5 days") {
		t.Fatalf("body: %s", body)
	}
	move("1", "Jollof rice", stock.Received, 10, nil)
	sweep()
	if got := titles(); len(got) != 2 {
		t.Fatalf("back above, told %v", got)
	}
	move("1", "Jollof rice", stock.Adjustment, -10, nil)
	sweep()
	if got := titles(); len(got) != 3 {
		t.Fatalf("under again, told %v", got)
	}

	// The number lowered to 3: neither is under it, and both are forgotten;
	// raised to 7, both are told of again.
	setLow := func(days int) {
		t.Helper()
		w.in(func(tx pgx.Tx) error { return riderstock.SetLowDaysTx(ctx, tx, w.env.Tenant, days, "user:ada") })
	}
	setLow(3)
	sweep()
	if got := titles(); len(got) != 3 {
		t.Fatalf("under 3, told %v", got)
	}
	setLow(7)
	sweep()
	if got := titles(); len(got) != 5 {
		t.Fatalf("under 7, told %v", got)
	}
	w.in(func(tx pgx.Tx) error {
		if err := riderstock.SetLowDaysTx(ctx, tx, w.env.Tenant, 0, "user:ada"); err == nil {
			t.Error("0 days was kept")
		}
		return nil
	})

	// What was lost against each rider, at cost where it is known: Musa 8
	// at a count (₦500 each); Chidi 1 of rice on the way, and 1 of shea
	// butter, which has no cost.
	var lost map[uuid.UUID]riderstock.Lost
	w.in(func(tx pgx.Tx) (err error) {
		lost, err = riderstock.LostTx(ctx, tx, w.env.Tenant, now.AddDate(0, 0, -30), now.Add(time.Hour*24*365))
		return err
	})
	if m := lost[musa.ID]; m.AtCounts != 8 || m.OnWay != 0 || m.Units != 8 || m.ValueKobo != 400000 || m.NoCost != 0 {
		t.Fatalf("Musa lost: %+v", m)
	}
	if c := lost[chidi.ID]; c.OnWay != 2 || c.AtCounts != 0 || c.Units != 2 || c.ValueKobo != 50000 || c.NoCost != 1 {
		t.Fatalf("Chidi lost: %+v", c)
	}
	w.in(func(tx pgx.Tx) (err error) {
		lost, err = riderstock.LostTx(ctx, tx, w.env.Tenant, now.Add(24*time.Hour*365), now.Add(24*time.Hour*366))
		return err
	})
	if len(lost) != 0 {
		t.Fatalf("lost in a period with none: %+v", lost)
	}
}
