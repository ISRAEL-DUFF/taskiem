package api_test

import (
	"context"
	"testing"
)

// The order card, fixes from the review (phase 6): each step's time is
// kept however the stage moved (by a status change too); an order waiting
// to be paid at checkout is not "Accepted"; with two pickup points the app
// asks where, and a pickup with none chosen goes to the only place that
// hands orders over.
func TestOrderCardFixes(t *testing.T) {
	ctx := context.Background()
	w := newRatingWorld(t)
	tolu, _ := w.personIn(t, "+2348031110093")
	chat := w.chatOf(t, tolu)
	path := "/v1/me/chats/" + chat + "/messages"

	// Accepted and done by status alone: Preparing and Collected keep when.
	ref := w.order(t, tolu, chat, "f1", "Chapman")
	w.sql(t, `UPDATE storefront_orders SET status = 'accepted', decided_at = now() WHERE reference = $1`, ref)
	if _, err := w.srv.Orders.Decide(ctx, w.biz, ref, "complete", "", "user:owner"); err != nil {
		t.Fatal(err)
	}
	live, _ := orderCardOf(t, tolu, path, ref)
	for _, x := range live["steps"].([]any) {
		s := x.(map[string]any)
		// Ready was skipped (done from Preparing): no time of its own.
		if (s["name"] == "Accepted" || s["name"] == "Preparing" || s["name"] == "Collected") && s["at"] == nil {
			t.Errorf("%s has no time: %v", s["name"], live["steps"])
		}
	}

	// Waiting to be paid at checkout: not accepted.
	unpaid := w.order(t, tolu, chat, "f2", "Chapman")
	w.sql(t, `UPDATE storefront_orders SET status = 'awaiting_payment', decided_at = NULL WHERE reference = $1`, unpaid)
	live, _ = orderCardOf(t, tolu, path, unpaid)
	if live["stage"] != "awaiting" || cardStepsOf(live)["Accepted"][0] {
		t.Fatalf("waiting to be paid: %v", live)
	}

	// Two pickup points: the app asks where; a choice that is not one of
	// them is refused; the one chosen gets it.
	set := w.owner.must(200, "GET", "/v1/order-settings", nil)
	main := set["places"].([]any)[0].(map[string]any)["id"].(string)
	w.owner.must(200, "PUT", "/v1/order-places/"+main, map[string]any{"pickup": true})
	lekki := w.owner.must(201, "POST", "/v1/order-places", map[string]any{"name": "Lekki shop", "address": "4 Admiralty Way", "pickup": true})["places"].([]any)[1].(map[string]any)["id"].(string)
	shop := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/shop", nil)
	if pp, _ := shop["pickup_places"].([]any); len(pp) != 2 {
		t.Fatalf("two pickup points: %v", shop["pickup_places"])
	}
	lines := []any{map[string]any{"item_id": w.items["Chapman"], "quantity": 1}}
	if e := tolu.must(400, "POST", "/v1/me/chats/"+chat+"/orders", map[string]any{"lines": lines, "fulfilment": "pickup"}, "Idempotency-Key", "f3"); e["error"] != "Choose where you'll pick it up." {
		t.Fatalf("no choice: %v", e)
	}
	tolu.must(400, "POST", "/v1/me/chats/"+chat+"/orders", map[string]any{"lines": lines, "fulfilment": "pickup", "pickup_place_id": w.biz.String()}, "Idempotency-Key", "f4")
	o := tolu.must(201, "POST", "/v1/me/chats/"+chat+"/orders", map[string]any{"lines": lines, "fulfilment": "pickup", "pickup_place_id": lekki}, "Idempotency-Key", "f5")["order"].(map[string]any)
	if err := w.srv.Orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT place_id::text FROM storefront_orders WHERE reference = $1`, o["reference"]).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != lekki {
		t.Fatalf("chosen Lekki, went to %s", got)
	}

	// The main place hands nothing over: Lekki is the only pickup point,
	// so a pickup goes there without asking.
	w.owner.must(200, "PUT", "/v1/order-places/"+main, map[string]any{"pickup": false})
	if pp, _ := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/shop", nil)["pickup_places"].([]any); len(pp) != 1 || pp[0].(map[string]any)["id"] != lekki {
		t.Fatalf("one pickup point, said: %v", pp)
	}
	only := w.order(t, tolu, chat, "f6", "Chapman")
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT place_id::text FROM storefront_orders WHERE reference = $1`, only).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != lekki {
		t.Fatalf("the only pickup point: went to %s", got)
	}
}
