package storefront_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/templates"
)

// hireShop adds a hire front with three canopies and the hire workflow,
// and returns a function that submits a hire of one canopy for a day n
// days ahead, as the public host does, and records it.
func hireShop(t *testing.T, w *world, options string) func(n int) string {
	t.Helper()
	ctx := context.Background()
	tpl, ok := templates.Default().Get("storefront-hire")
	if !ok {
		t.Fatal("no storefront-hire template")
	}
	def, err := tpl.Instantiate(map[string]any{}, "Hire")
	if err != nil {
		t.Fatal(err)
	}
	wf := w.env.Publish(t, string(def))
	front, block, action := uuid.New(), uuid.New(), uuid.New()
	canopy, _ := json.Marshal(storefront.Item{ID: "1", Name: "Canopy", PriceKobo: kobo(500000), Available: true, Capacity: 3})
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO storefront_fronts (id, tenant_id, storefront_id, slug, kind, name, enabled) VALUES ($1, $2, $3, 'tools', 'hire', 'Tools', true)`, []any{front, w.env.Tenant, w.sf.ID}},
		{`INSERT INTO storefront_blocks (id, tenant_id, front_id, kind, config) VALUES ($1, $2, $3, 'list', '{"table_name": "hire_items"}')`, []any{block, w.env.Tenant, front}},
		{`INSERT INTO storefront_actions (id, storefront_id, kind, tenant_id, enabled, label, payment, front_id, slug, builtin, options)
			VALUES ($1, $2, 'hire', $3, true, 'Hire now', 'after_accept', $4, 'hire', false, $5)`, []any{action, w.sf.ID, w.env.Tenant, front, options}},
		{`INSERT INTO storefront_catalogue (storefront_id, table_name, row_id, tenant_id, position, item) VALUES ($1, 'hire_items', '1', $2, 0, $3)`, []any{w.sf.ID, w.env.Tenant, canopy}},
		{`INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, storefront_action, storefront_action_id) VALUES ($1, $2, $3, 1, 'prod', 'storefront', 'hire', $4)`,
			[]any{uuid.New(), w.env.Tenant, wf, action}},
	} {
		if _, err := w.env.DB.Admin.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}
	public := w.env.DB.PublicPool(t, 1)
	today := time.Now().In(storefront.Lagos)
	return func(n int) string {
		t.Helper()
		from := time.Date(today.Year(), today.Month(), today.Day()+n, 0, 0, 0, 0, storefront.Lagos)
		h := storefront.Hired{ItemID: "1", Item: "Canopy", Qty: 1, From: from, To: from, Until: from.AddDate(0, 0, 1), Days: 1}
		ref := storefront.NewReference("ada-kitchen")
		key, hash := storefront.NewStatusKey()
		sub := storefront.Submission{Kind: "hire", Customer: storefront.Customer{Name: "Bola", Phone: "+2348031234567"}, Hire: &h,
			Basket: []storefront.Line{{ID: "1", Name: "Canopy", Quantity: 1, PriceKobo: 500000, LineKobo: 500000}}, TotalKobo: 500000,
			Fulfilment: "pickup", Payment: "after_accept", Channel: "direct", Submitted: time.Now(), StatusKey: key}
		ct, err := storefront.SealSubmission(w.key, w.sf.ID, ref, sub)
		if err != nil {
			t.Fatal(err)
		}
		idem := make([]byte, 32)
		copy(idem, ref)
		var got *string
		if err := public.QueryRow(ctx, `SELECT taskiem_public_claim($1, $2, $3, $4, $5, '1', 1, $6, $7)`, action, ref, idem, hash, ct, h.From, h.Until).
			Scan(&got); err != nil || got == nil || *got != ref {
			t.Fatalf("claim: %v %v", got, err)
		}
		if err := w.orders.Drain(ctx); err != nil {
			t.Fatal(err)
		}
		return ref
	}
}

// held is an order's status and what its claim says: whether it is
// there, and when it lapses.
func (w *world) held(ref string) (status string, claimed bool, expires *time.Time) {
	w.t.Helper()
	ctx := context.Background()
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM storefront_orders WHERE reference = $1`, ref).Scan(&status); err != nil {
		w.t.Fatal(err)
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*), max(expires_at) FROM storefront_claims WHERE reference = $1`, ref).Scan(&n, &expires); err != nil {
		w.t.Fatal(err)
	}
	return status, n == 1, expires
}

// A hire the owner has not answered holds its canopies for two days and
// no longer: then they are free again and the order has lapsed. One the
// owner accepted in time keeps them for as long as it lives.
func TestUnansweredHireLapsesAndAnAcceptedOneNeverDoes(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	hire := hireShop(t, w, `{}`)
	left, kept := hire(3), hire(5)

	status, claimed, expires := w.held(left)
	if status != "received" || !claimed || expires == nil || time.Until(*expires) < 47*time.Hour || time.Until(*expires) > 49*time.Hour {
		t.Fatalf("an unanswered hire: %s, claimed %v until %v; want held for two days", status, claimed, expires)
	}
	if _, err := w.orders.Decide(ctx, w.env.Tenant, kept, "accept", "", "user:ada"); err != nil {
		t.Fatal(err)
	}
	if status, claimed, expires := w.held(kept); status != "accepted" || !claimed || expires != nil {
		t.Fatalf("an accepted hire: %s, claimed %v until %v; want held with no end", status, claimed, expires)
	}

	// Before the two days are up nothing changes.
	w.orders.Now = func() time.Time { return time.Now().Add(47 * time.Hour) }
	if err := w.orders.CheckBookings(ctx); err != nil {
		t.Fatal(err)
	}
	if status, claimed, _ := w.held(left); status != "received" || !claimed {
		t.Fatalf("before its time: %s, claimed %v", status, claimed)
	}
	// After: the unanswered one lapses, the accepted one stays.
	w.orders.Now = func() time.Time { return time.Now().Add(49 * time.Hour) }
	if err := w.orders.CheckBookings(ctx); err != nil {
		t.Fatal(err)
	}
	if status, claimed, _ := w.held(left); status != "expired" || claimed {
		t.Errorf("an unanswered hire after two days: %s, claimed %v; want expired and released", status, claimed)
	}
	if status, claimed, expires := w.held(kept); status != "accepted" || !claimed || expires != nil {
		t.Errorf("an accepted hire after two days: %s, claimed %v until %v; want untouched", status, claimed, expires)
	}
	// Too late to accept what has lapsed.
	if _, err := w.orders.Decide(ctx, w.env.Tenant, left, "accept", "", "user:ada"); !errors.Is(err, storefront.ErrDecision) {
		t.Errorf("accepting a lapsed hire: %v", err)
	}
}

// The owner sets how long an unanswered request is held.
func TestTheOwnerSetsHowLongAnUnansweredRequestIsHeld(t *testing.T) {
	w := newWorld(t)
	ref := hireShop(t, w, `{"hold_hours": 6}`)(3)
	if _, claimed, expires := w.held(ref); !claimed || expires == nil || time.Until(*expires) < 5*time.Hour || time.Until(*expires) > 7*time.Hour {
		t.Fatalf("held until %v; want six hours", expires)
	}
}

// A request whose time ran out while the owner was deciding is not
// accepted over whoever took the canopies since.
func TestAcceptingAfterTheHoldRanOutIsRefused(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	ref := hireShop(t, w, `{}`)(3)
	w.orders.Now = func() time.Time { return time.Now().Add(49 * time.Hour) }
	if _, err := w.orders.Decide(ctx, w.env.Tenant, ref, "accept", "", "user:ada"); !errors.Is(err, storefront.ErrDecision) {
		t.Fatalf("accepting after the hold ran out: %v", err)
	}
}

// A booking the owner has not answered holds its slot until its time, as
// it lapses then; accepted, the slot is its own.
func TestAnUnansweredBookingHoldsItsSlotUntilItsTime(t *testing.T) {
	ctx := context.Background()
	w := bookingWorld(t, false, "none")
	at := slot(2, 10, 0)
	ref, _, err := w.book(haircut, at)
	if err != nil {
		t.Fatal(err)
	}
	w.drain()
	if status, claimed, expires := w.held(ref); status != "received" || !claimed || expires == nil || !expires.Equal(at) {
		t.Fatalf("an unanswered booking: %s, claimed %v until %v; want until %v", status, claimed, expires, at)
	}
	if _, err := w.orders.Decide(ctx, w.env.Tenant, ref, "accept", "", "user:ada"); err != nil {
		t.Fatal(err)
	}
	if status, claimed, expires := w.held(ref); status != "accepted" || !claimed || expires != nil {
		t.Fatalf("an accepted booking: %s, claimed %v until %v", status, claimed, expires)
	}
}
