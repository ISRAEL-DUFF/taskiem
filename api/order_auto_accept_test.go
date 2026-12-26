package api_test

import (
	"context"
	"testing"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Auto-accept at a place (phase 3): off, an order waits to be accepted;
// on, the orders waiting and every one after are accepted by themselves,
// through their workflow (its approval answered, the order accepted), and
// marked so in the queue; off again, they wait again.
func TestAutoAccept(t *testing.T) {
	w := newSellWorld(t)
	ctx := context.Background()
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, w.biz, storefront.Action{Kind: "order", Enabled: true, Payment: "none",
			Options: storefront.ActionOptions{Delivery: true, Zones: []storefront.Zone{{Name: "Lekki", FeeKobo: 150000}}}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	set := w.ada.must(200, "GET", "/v1/order-settings", nil)
	places := set["places"].([]any)
	if len(places) != 1 || places[0].(map[string]any)["auto_accept"] != false {
		t.Fatalf("one place, off: %v", places)
	}
	place := places[0].(map[string]any)["id"].(string)

	waiting := w.submit(t, "none")
	w.env.Drain(t)
	if n, err := w.srv.AutoAcceptTick(ctx); err != nil || n != 0 {
		t.Fatalf("off: accepted %d %v", n, err)
	}
	if o := mustOrder(t, w.dispatchWorld, waiting); o.Status != "received" {
		t.Fatalf("off, it waits: %s", o.Status)
	}

	// On: the one waiting is accepted, and the next.
	w.ada.must(404, "PUT", "/v1/order-places/"+uuid.NewString(), map[string]any{"auto_accept": true})
	if got := w.ada.must(200, "PUT", "/v1/order-places/"+place, map[string]any{"auto_accept": true})["places"].([]any); got[0].(map[string]any)["auto_accept"] != true {
		t.Fatalf("on: %v", got)
	}
	next := w.submit(t, "none")
	w.env.Drain(t)
	w.srv.WaitBackground()
	if _, err := w.srv.AutoAcceptTick(ctx); err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	for _, ref := range []string{waiting, next} {
		o := mustOrder(t, w.dispatchWorld, ref)
		if o.Status != "accepted" || !o.AcceptedByItself || o.Stage != "working" {
			t.Errorf("%s accepted by itself: %s %v %s", ref, o.Status, o.AcceptedByItself, o.Stage)
		}
	}
	var open int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM approvals a JOIN storefront_orders o ON o.run_id = a.run_id
		WHERE a.step_id = 'decide' AND a.status = 'open' AND o.tenant_id = $1`, w.biz).Scan(&open); err != nil {
		t.Fatal(err)
	}
	if open != 0 {
		t.Errorf("%d requests to accept left open", open)
	}
	q := w.ada.must(200, "GET", "/v1/orders/queue?stage=working", nil)["orders"].([]any)
	if len(q) != 2 || q[0].(map[string]any)["accepted_by_itself"] != true {
		t.Errorf("the queue: %v", q)
	}

	// Off again: the next waits.
	w.ada.must(200, "PUT", "/v1/order-places/"+place, map[string]any{"auto_accept": false})
	last := w.submit(t, "none")
	w.env.Drain(t)
	if _, err := w.srv.AutoAcceptTick(ctx); err != nil {
		t.Fatal(err)
	}
	if o := mustOrder(t, w.dispatchWorld, last); o.Status != "received" {
		t.Errorf("off again: %s", o.Status)
	}
	// A cashier cannot turn it on.
	cas := addMember(t, w.world, w.ada, "cas", "cashier")
	cas.must(403, "PUT", "/v1/order-places/"+place, map[string]any{"auto_accept": true})
}
