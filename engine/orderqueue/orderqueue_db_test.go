package orderqueue_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/orderqueue"
)

var ctx = context.Background()

type world struct {
	t      *testing.T
	d      *dbtest.DB
	tenant uuid.UUID
}

func newWorld(t *testing.T) *world {
	d := dbtest.New(t)
	return &world{t: t, d: d, tenant: d.SeedTenant(t, nil).ID}
}

func (w *world) in(fn func(tx pgx.Tx) error) {
	w.t.Helper()
	if err := db.InTenantTx(ctx, w.d.App, []uuid.UUID{w.tenant}, fn); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) user(name string) uuid.UUID {
	w.t.Helper()
	id := uuid.New()
	if _, err := w.d.Admin.Exec(ctx, `INSERT INTO users (id, email, name) VALUES ($1, $2, $3)`, id, id.String()+"@q.test", name); err != nil {
		w.t.Fatal(err)
	}
	return id
}

// order places a chat order in status, for total, at created.
func (w *world) order(ref, kind, status string, total int64, created time.Time) {
	w.t.Helper()
	w.in(func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO storefront_orders (id, tenant_id, kind, reference, status_hash, status, customer, subject_id, total_kobo, payment, created_at)
			VALUES (gen_random_uuid(), $1, $2, $3, '\x00', $4, '{}', 'x', $5, 'none', $6)`, w.tenant, kind, ref, status, total, created)
		return err
	})
}

func (w *world) set(ref, sql string, args ...any) {
	w.t.Helper()
	w.in(func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE storefront_orders SET `+sql+` WHERE tenant_id = $1 AND reference = $2`, append([]any{w.tenant, ref}, args...)...)
		return err
	})
}

func (w *world) stage(ref string) string {
	w.t.Helper()
	var s string
	w.in(func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT stage FROM storefront_orders WHERE reference = $1`, ref).Scan(&s)
	})
	return s
}

func (w *world) counts(day time.Time) map[string]orderqueue.Count {
	w.t.Helper()
	var c map[string]orderqueue.Count
	w.in(func(tx pgx.Tx) error {
		var err error
		c, err = orderqueue.CountsTx(ctx, tx, w.tenant, day, nil)
		return err
	})
	return c
}

// Every status an order can be in maps onto its stage, the stage moves as
// the status does, and a person's own moves (preparing to ready) stay
// when the status is written again.
func TestStagesFollowStatus(t *testing.T) {
	w := newWorld(t)
	now := time.Now()
	for status, want := range map[string]string{
		"received": "to_accept", "proposed": "to_accept", "changed": "to_accept",
		"awaiting_payment": "awaiting", "price_changed": "awaiting",
		"accepted": "working", "paid": "working",
		"dispatched": "on_the_way", "on_the_way": "on_the_way", "arrived": "on_the_way",
		"completed": "done", "declined": "cancelled", "cancelled": "cancelled", "expired": "cancelled",
		"refund_due": "cancelled", "refunded": "cancelled", "no_show": "cancelled",
	} {
		w.order("S-"+status, "chat", status, 1000, now)
		if got := w.stage("S-" + status); got != want {
			t.Errorf("a new order %s is in %s, want %s", status, got, want)
		}
	}

	w.order("P-1", "chat", "received", 5000, now)
	w.set("P-1", "status = 'accepted'")
	if got := w.stage("P-1"); got != "working" {
		t.Fatalf("accepted: %s", got)
	}
	w.set("P-1", "stage = 'ready'")
	w.set("P-1", "status = 'paid'") // paid after it was ready
	if got := w.stage("P-1"); got != "ready" {
		t.Errorf("paid while ready moved it to %s", got)
	}
	w.set("P-1", "status = 'dispatched'")
	w.set("P-1", "status = 'accepted'") // the rider let it go
	if got := w.stage("P-1"); got != "ready" {
		t.Errorf("a rider let go: %s, want ready", got)
	}
	// Out with the business itself (no rider), then paid on the way: it
	// stays on the way.
	w.order("W-1", "chat", "accepted", 100, now)
	w.set("W-1", "stage = 'on_the_way'")
	w.set("W-1", "status = 'paid'")
	if got := w.stage("W-1"); got != "on_the_way" {
		t.Errorf("paid while out with the business: %s", got)
	}
	w.set("P-1", "status = 'completed'")
	w.set("P-1", "status = 'refunded'")
	if got := w.stage("P-1"); got != "done" {
		t.Errorf("a delivered order refunded: %s, want done", got)
	}
}

// The counts follow every order through accepting, cancelling and
// refunding, per day by the business's day end.
func TestCountsStayRight(t *testing.T) {
	w := newWorld(t)
	s := orderqueue.Defaults()
	noon := time.Date(2026, 12, 14, 12, 0, 0, 0, orderqueue.Lagos)
	late := time.Date(2026, 12, 14, 22, 30, 0, 0, orderqueue.Lagos)
	today, tomorrow := s.Day(noon), s.Day(late)
	if !tomorrow.After(today) {
		t.Fatalf("an order at 22:30 counts on %s, the day of noon %s", tomorrow, today)
	}

	w.order("C-1", "chat", "received", 1000, noon)
	w.order("C-2", "chat", "received", 2000, noon)
	w.order("C-3", "chat", "received", 4000, noon)
	w.order("C-4", "chat", "received", 8000, late)
	w.set("C-1", "status = 'accepted'")
	w.set("C-2", "status = 'accepted'")
	w.set("C-2", "status = 'completed'")
	w.set("C-3", "status = 'paid'")
	w.set("C-3", "status = 'refund_due'")
	w.set("C-3", "status = 'refunded'")

	got := w.counts(today)
	want := map[string]orderqueue.Count{"working": {Orders: 1, TotalKobo: 1000}, "done": {Orders: 1, TotalKobo: 2000}, "cancelled": {Orders: 1, TotalKobo: 4000}}
	if len(got) != len(want) {
		t.Errorf("today: %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("today %s: %v, want %v", k, got[k], v)
		}
	}
	if got := w.counts(tomorrow); got["to_accept"] != (orderqueue.Count{Orders: 1, TotalKobo: 8000}) || len(got) != 1 {
		t.Errorf("the order after the day's end: %v", got)
	}

	// A price changed on an open order moves its total.
	w.set("C-1", "total_kobo = 1500")
	if got := w.counts(today)["working"]; got.TotalKobo != 1500 {
		t.Errorf("total after a change: %v", got)
	}

	// A business whose day ends at 2am counts 1am on the day before.
	bar := orderqueue.Defaults()
	bar.DayEnd = "02:00"
	if err := bar.Check(); err != nil {
		t.Fatal(err)
	}
	if got := bar.Day(time.Date(2026, 12, 15, 1, 0, 0, 0, orderqueue.Lagos)); !got.Equal(today) {
		t.Errorf("1am at a bar open till 2: %s, want %s", got, today)
	}
	w.in(func(tx pgx.Tx) error {
		_, err := orderqueue.SaveSettingsTx(ctx, tx, w.tenant, bar)
		return err
	})
	w.order("B-1", "chat", "received", 100, time.Date(2026, 12, 15, 1, 0, 0, 0, orderqueue.Lagos))
	if got := w.counts(today)["to_accept"]; got.Orders != 1 {
		t.Errorf("the database counts 1am on %v", got)
	}
}

// One business, one place: every order goes to its main place, made
// with the first order.
func TestOnePlace(t *testing.T) {
	w := newWorld(t)
	w.order("O-1", "chat", "received", 1, time.Now())
	w.order("O-2", "trade", "proposed", 1, time.Now())
	var places []orderqueue.Place
	w.in(func(tx pgx.Tx) error {
		var err error
		places, err = orderqueue.PlacesTx(ctx, tx, w.tenant)
		return err
	})
	if len(places) != 1 || !places[0].Main {
		t.Fatalf("places: %+v", places)
	}
	var n int
	w.in(func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM storefront_orders WHERE place_id = $1`, places[0].ID).Scan(&n)
	})
	if n != 2 {
		t.Errorf("%d orders at the main place", n)
	}
}

// Two people taking one order at once: one wins, the other is told who.
// The one on it lets go, someone else takes it; idle past the business's
// time, anyone may; done, nobody is on it.
func TestTaking(t *testing.T) {
	w := newWorld(t)
	ada, tunde := w.user("Ada"), w.user("Tunde")
	w.order("T-1", "chat", "accepted", 1, time.Now())

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, u := range []uuid.UUID{ada, tunde} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = db.InTenantTx(ctx, w.d.App, []uuid.UUID{w.tenant}, func(tx pgx.Tx) error {
				_, err := orderqueue.TakeTx(ctx, tx, w.tenant, "T-1", u)
				return err
			})
		}()
	}
	wg.Wait()
	won := 0
	var lost *orderqueue.TakenError
	for _, err := range errs {
		switch {
		case err == nil:
			won++
		case errors.As(err, &lost):
		default:
			t.Fatal(err)
		}
	}
	if won != 1 || lost == nil {
		t.Fatalf("both took it: %v", errs)
	}
	holder, other := lost.By, ada
	if holder == ada {
		other = tunde
	}
	var by0 uuid.UUID
	w.in(func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT taken_by FROM storefront_orders WHERE reference = 'T-1'`).Scan(&by0)
	})
	if by0 != holder {
		t.Errorf("told %s has it, but %s does", holder, by0)
	}

	// The one on it moves it on, and stays on it; the other cannot.
	w.in(func(tx pgx.Tx) error {
		_, err := orderqueue.MoveTx(ctx, tx, w.tenant, "T-1", orderqueue.Ready, other, false)
		if !errors.Is(err, orderqueue.ErrNotYours) {
			t.Errorf("someone else moved it: %v", err)
		}
		return nil
	})
	w.in(func(tx pgx.Tx) error {
		_, err := orderqueue.MoveTx(ctx, tx, w.tenant, "T-1", orderqueue.Ready, holder, false)
		return err
	})
	if got := w.stage("T-1"); got != "ready" {
		t.Errorf("moved to %s", got)
	}

	var hold []orderqueue.Holding
	w.in(func(tx pgx.Tx) error {
		var err error
		hold, err = orderqueue.HoldingsTx(ctx, tx, w.tenant)
		return err
	})
	if len(hold) != 1 || hold[0].User != holder || hold[0].Orders != 1 {
		t.Errorf("holdings: %+v", hold)
	}

	// Left idle past the business's 30 minutes: anyone may take it.
	w.set("T-1", "taken_active_at = now() - interval '31 minutes'")
	w.in(func(tx pgx.Tx) error {
		_, err := orderqueue.TakeTx(ctx, tx, w.tenant, "T-1", other)
		return err
	})
	// Clocking out lets go of everything.
	w.in(func(tx pgx.Tx) error {
		n, err := orderqueue.ReleaseAllTx(ctx, tx, w.tenant, other)
		if n != 1 {
			t.Errorf("let go of %d", n)
		}
		return err
	})
	// Reassigned by a manager, then done: nobody is on it.
	w.in(func(tx pgx.Tx) error { return orderqueue.ReassignTx(ctx, tx, w.tenant, "T-1", &ada) })
	w.set("T-1", "status = 'completed'")
	var by *uuid.UUID
	w.in(func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT taken_by FROM storefront_orders WHERE reference = 'T-1'`).Scan(&by)
	})
	if by != nil {
		t.Errorf("a done order is still taken by %s", by)
	}
	w.in(func(tx pgx.Tx) error {
		if _, err := orderqueue.TakeTx(ctx, tx, w.tenant, "T-1", ada); !errors.Is(err, orderqueue.ErrClosed) {
			t.Errorf("took a done order: %v", err)
		}
		return nil
	})
}

// A business's own stage names and the stages it skips.
func TestSettings(t *testing.T) {
	s := orderqueue.Defaults()
	s.WorkingName, s.Working2Name, s.ReadyOn = "Cutting", "Sewing", false
	if err := s.Check(); err != nil {
		t.Fatal(err)
	}
	if got := s.Next(orderqueue.Working, false); got != orderqueue.Working2 {
		t.Errorf("after cutting: %s", got)
	}
	if got := s.Next(orderqueue.Working2, true); got != orderqueue.Done {
		t.Errorf("a pickup after sewing, with no ready: %s", got)
	}
	if got := s.Shown(orderqueue.Ready); got != orderqueue.OnTheWay {
		t.Errorf("ready, unused, shows as %s", got)
	}
	if s.Name(orderqueue.Working2) != "Sewing" {
		t.Errorf("name %q", s.Name(orderqueue.Working2))
	}
	none := orderqueue.Defaults()
	none.WorkingOn, none.ReadyOn, none.OnTheWayOn = false, false, false
	if err := none.Check(); !errors.Is(err, orderqueue.ErrSettings) {
		t.Errorf("no stage between accepting and done: %v", err)
	}
	bad := orderqueue.Defaults()
	bad.WorkingOn, bad.Working2Name = false, "Sewing"
	if err := bad.Check(); !errors.Is(err, orderqueue.ErrSettings) {
		t.Errorf("a second step with no first: %v", err)
	}

	w := newWorld(t)
	w.in(func(tx pgx.Tx) error {
		if _, err := orderqueue.SaveSettingsTx(ctx, tx, w.tenant, s); err != nil {
			return err
		}
		got, err := orderqueue.SettingsTx(ctx, tx, w.tenant)
		if got.Working2Name != "Sewing" || got.ReadyOn || got.DayEnd != "22:00" {
			t.Errorf("read back %+v", got)
		}
		return err
	})
}

// Items never set work as before; a made-daily item keeps a limit per
// place.
func TestKinds(t *testing.T) {
	w := newWorld(t)
	w.order("K-1", "chat", "received", 1, time.Now()) // makes the main place
	var place uuid.UUID
	w.in(func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM business_places WHERE main`).Scan(&place)
	})
	w.in(func(tx pgx.Tx) error {
		if err := orderqueue.SetKindTx(ctx, tx, w.tenant, "parfait", orderqueue.Kind{Kind: orderqueue.KindDaily, Limits: map[uuid.UUID]int{place: 200}}); err != nil {
			return err
		}
		if err := orderqueue.SetKindTx(ctx, tx, w.tenant, "cake", orderqueue.Kind{Kind: orderqueue.KindCounted, DayCap: 3}); !errors.Is(err, orderqueue.ErrSettings) {
			t.Errorf("a cap on a counted item: %v", err)
		}
		k, err := orderqueue.KindsTx(ctx, tx, w.tenant, []string{"parfait", "rice"})
		if err != nil {
			return err
		}
		if k["parfait"].Kind != orderqueue.KindDaily || k["parfait"].Limits[place] != 200 || !k["parfait"].Set {
			t.Errorf("parfait %+v", k["parfait"])
		}
		if k["rice"].Kind != orderqueue.KindUnlimited || k["rice"].Set {
			t.Errorf("rice %+v", k["rice"])
		}
		return nil
	})
}
