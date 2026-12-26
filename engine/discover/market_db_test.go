package discover

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// taskiem_hours_open, which the market's open-now filter uses, says what
// Hours.OpenNow says, which the answer's open_now uses.
func TestHoursOpenMatchesOpenNow(t *testing.T) {
	d := dbtest.New(t)
	ctx := context.Background()
	span := func(o, c string) []storefront.Span { return []storefront.Span{{Open: o, Close: c}} }
	var allDay, night, morning, none storefront.Hours
	for i := range 7 {
		allDay.Days[i] = span("00:00", "23:59")
		morning.Days[i] = span("08:00", "12:30")
	}
	night.Days[4] = span("20:00", "02:00")                       // Friday into Saturday
	week := time.Date(2026, 12, 7, 0, 0, 0, 0, storefront.Lagos) // a Monday
	for _, h := range []storefront.Hours{allDay, night, morning, none} {
		raw, _ := json.Marshal(h)
		for m := 0; m < 7*24*60; m += 37 {
			at := week.Add(time.Duration(m) * time.Minute)
			want, _ := h.OpenNow(at)
			var got bool
			if err := d.Admin.QueryRow(ctx, `SELECT taskiem_hours_open($1, $2)`, raw, at).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatalf("%s at %s: the database says %v, OpenNow %v", raw, at, got, want)
			}
		}
	}
	var got bool
	if err := d.Admin.QueryRow(ctx, `SELECT taskiem_hours_open('{"days": [[{"open": "xx:yy", "close": "10:00"}]]}', now())`).Scan(&got); err != nil {
		t.Fatalf("hours that do not read: %v", err)
	}
}

// The sweep writes again a business whose market went stale: a row
// written over a day ago (how few are left changes with no mark), or a
// next free time that has passed.
func TestSweepWritesStaleMarkets(t *testing.T) {
	d := dbtest.New(t)
	ctx := context.Background()
	biz := listedBusiness(t, d, "Bola Bakes")
	refresh(t, d, biz)
	if _, err := d.Admin.Exec(ctx, `DELETE FROM discover_dirty`); err != nil {
		t.Fatal(err)
	}
	// A row as an old refresh left it (no page now, so the next refresh
	// takes it out).
	if _, err := d.Admin.Exec(ctx, `INSERT INTO market_items (tenant_id, kind, item_id, position, name, words, minutes, next_free, refreshed_at)
		VALUES ($1, 'service', 's1', 1, 'Cake class', 'cake class', 60, now() - interval '1 hour', now() - interval '2 hours')`, biz); err != nil {
		t.Fatal(err)
	}
	var marked int
	if err := d.App.QueryRow(ctx, `SELECT taskiem_market_stale(10)`).Scan(&marked); err != nil || marked != 1 {
		t.Fatalf("marked: %d %v", marked, err)
	}
	if err := d.App.QueryRow(ctx, `SELECT taskiem_market_stale(10)`).Scan(&marked); err != nil || marked != 0 {
		t.Fatalf("marked twice: %d %v", marked, err)
	}
	if _, err := (&Sweeper{Pool: d.App}).Sweep(ctx, 10); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM market_items WHERE tenant_id = $1`, biz).Scan(&left); err != nil || left != 0 {
		t.Fatalf("the stale row: %d %v", left, err)
	}
	// A listing taken out takes its market with it.
	if _, err := d.Admin.Exec(ctx, `INSERT INTO market_items (tenant_id, kind, item_id, position, name, words) VALUES ($1, 'product', 'p1', 1, 'Cake', 'cake')`, biz); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(ctx, `DELETE FROM discover_index WHERE tenant_id = $1`, biz); err != nil {
		t.Fatal(err)
	}
	if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM market_items WHERE tenant_id = $1`, biz).Scan(&left); err != nil || left != 0 {
		t.Fatalf("rows of a listing taken out: %d %v", left, err)
	}
}
