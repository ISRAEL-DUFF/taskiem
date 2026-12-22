package api_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

// placeQueueOrder writes an order straight into the business's orders, in
// status, as any door would.
func placeQueueOrder(t *testing.T, w *world, tenant, ref, status string, total int64) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), `INSERT INTO storefront_orders (id, tenant_id, kind, reference, status_hash, status, customer, subject_id, total_kobo, payment)
		VALUES (gen_random_uuid(), $1, 'chat', $2, '\x00', $3, '{}', 'x', $4, 'none')`, tenant, ref, status, total); err != nil {
		t.Fatal(err)
	}
}

// A day of orders through the API: today's counts by the business's own
// stage names, one person on an order at a time, moving it on, letting go
// on clocking out, and a manager seeing who holds what.
func TestOrderQueueDay(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Kitchen", "owner@acme.test")
	tenant := owner.must(200, "GET", "/v1/me", nil)["tenant_id"].(string)
	ada := addMember(t, w, owner, "ada", "cashier")
	tunde := addMember(t, w, owner, "tunde", "cashier")
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE users SET name = initcap(split_part(email, '@', 1)) WHERE email LIKE '%@acme.test'`); err != nil {
		t.Fatal(err)
	}

	// The stages, the business's own names.
	set := owner.must(200, "PUT", "/v1/order-settings", map[string]any{"working_name": "Cooking", "on_the_way_on": false})
	if names := toJSON(set["stages"]); names != `[{"name":"To accept","stage":"to_accept"},{"name":"Waiting for the customer","stage":"awaiting"},{"name":"Cooking","stage":"working"},{"name":"Ready","stage":"ready"},{"name":"Done","stage":"done"},{"name":"Cancelled","stage":"cancelled"}]` {
		t.Errorf("stages: %s", names)
	}
	ada.must(403, "PUT", "/v1/order-settings", map[string]any{"working_name": "Mine"})
	if e := owner.must(400, "PUT", "/v1/order-settings", map[string]any{"day_end": "late"}); e["error"] != "The day's end is a time like 22:00." {
		t.Errorf("bad day end: %v", e)
	}

	placeQueueOrder(t, w, tenant, "Q-1", "received", 300000)
	placeQueueOrder(t, w, tenant, "Q-2", "accepted", 150000)
	placeQueueOrder(t, w, tenant, "Q-3", "dispatched", 50000)
	placeQueueOrder(t, w, tenant, "Q-4", "cancelled", 70000)
	day := ada.must(200, "GET", "/v1/orders/today", nil)
	if day["orders"] != float64(3) || day["total_kobo"] != float64(500000) || day["need_you"] != float64(1) || day["places"] != nil {
		t.Errorf("today: %v", day)
	}
	// On the way is not used here: the order a rider has reads as ready.
	if got := toJSON(day["stages"]); got != `[{"name":"To accept","orders":1,"stage":"to_accept","total_kobo":300000},{"name":"Waiting for the customer","orders":0,"stage":"awaiting","total_kobo":0},{"name":"Cooking","orders":1,"stage":"working","total_kobo":150000},{"name":"Ready","orders":1,"stage":"ready","total_kobo":50000},{"name":"Done","orders":0,"stage":"done","total_kobo":0},{"name":"Cancelled","orders":1,"stage":"cancelled","total_kobo":70000}]` {
		t.Errorf("stages today: %s", got)
	}

	// Ada is on it; Tunde is told so, and cannot move it.
	ada.must(200, "POST", "/v1/orders/Q-2/take", nil)
	if e := tunde.must(409, "POST", "/v1/orders/Q-2/take", nil); e["code"] != "taken" || e["error"] != "Ada is on it." {
		t.Errorf("Tunde taking: %v", e)
	}
	tunde.must(409, "POST", "/v1/orders/Q-2/move", map[string]any{"stage": "ready"})
	if m := ada.must(200, "POST", "/v1/orders/Q-2/move", map[string]any{"stage": "ready"}); m["was"] != "working" {
		t.Errorf("moved: %v", m)
	}
	if e := ada.must(409, "POST", "/v1/orders/Q-2/move", map[string]any{"stage": "working"}); e["error"] != "It is already ready." {
		t.Errorf("moved back without back: %v", e)
	}
	ada.must(200, "POST", "/v1/orders/Q-2/move", map[string]any{"stage": "working", "back": true}) // Undo
	ada.must(409, "POST", "/v1/orders/Q-1/move", map[string]any{"stage": "ready"})                 // not accepted yet
	ada.must(404, "POST", "/v1/orders/NOPE/take", nil)

	// The manager sees who holds what, and moves it to Tunde.
	tunde.must(403, "GET", "/v1/orders/holding", nil)
	held := owner.must(200, "GET", "/v1/orders/holding", nil)["holding"].([]any)
	if len(held) != 1 || held[0].(map[string]any)["orders"] != float64(1) {
		t.Errorf("holding: %v", held)
	}
	tundeID := tunde.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	owner.must(204, "POST", "/v1/orders/Q-2/reassign", map[string]any{"user_id": tundeID})
	owner.must(400, "POST", "/v1/orders/Q-2/reassign", map[string]any{"user_id": uuid.NewString()})
	if e := ada.must(409, "POST", "/v1/orders/Q-2/take", nil); e["error"] != "Tunde is on it." {
		t.Errorf("after reassigning: %v", e)
	}

	// Tunde signs out: the order is free.
	tunde.must(204, "POST", "/v1/auth/logout", nil)
	ada.must(200, "POST", "/v1/orders/Q-2/take", nil)
	ada.must(204, "POST", "/v1/orders/Q-2/let-go", nil)
	if held := owner.must(200, "GET", "/v1/orders/holding", nil)["holding"].([]any); len(held) != 0 {
		t.Errorf("after letting go: %v", held)
	}

	// How an item is sold.
	if k := ada.must(200, "GET", "/v1/order-items/parfait/kind", nil); k["kind"] != "unlimited" || k["set"] != false {
		t.Errorf("an item never set: %v", k)
	}
	owner.must(200, "PUT", "/v1/order-items/parfait/kind", map[string]any{"kind": "to_order", "day_cap": 20})
	owner.must(400, "PUT", "/v1/order-items/parfait/kind", map[string]any{"kind": "counted", "day_cap": 20})
	if k := ada.must(200, "GET", "/v1/order-items/parfait/kind", nil); k["kind"] != "to_order" || k["day_cap"] != float64(20) {
		t.Errorf("parfait: %v", k)
	}
}
