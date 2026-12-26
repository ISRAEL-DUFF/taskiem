package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Places, fixes from the review (phase 7): a member limited to Lekki
// cannot open, cancel or decide Ikeja's orders by any road (the order's
// page, its list, the Approvals page); an order is handed to another place
// with its counts; a place's own hours are cleared with null; closing
// Lekki keeps its staff limited (to the main place); renaming a delivery
// area renames it on the places; To make today adds up all of a person's
// places.
func TestPlacesFixes(t *testing.T) {
	w := orderWaitWorld(t)
	ctx := context.Background()
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, w.biz, storefront.Action{Kind: "order", Enabled: true, Payment: "none",
			Options: storefront.ActionOptions{Pickup: true, Delivery: true, Zones: []storefront.Zone{{Name: "Lekki", FeeKobo: 150000}, {Name: "Yaba"}}}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	set := w.ada.must(200, "GET", "/v1/order-settings", nil)
	main := set["places"].([]any)[0].(map[string]any)["id"].(string)
	places := w.ada.must(201, "POST", "/v1/order-places", map[string]any{"name": "Lekki shop", "pickup": true, "zones": []string{"Lekki"},
		"hours": map[string]any{"mon": []any{map[string]any{"open": "08:00", "close": "21:00"}}}})["places"].([]any)
	lekki := places[1].(map[string]any)["id"].(string)

	// Hours: null is the shop's hours again.
	if h := places[1].(map[string]any)["hours"]; h == nil {
		t.Fatalf("its own hours: %v", places[1])
	}
	if got := w.ada.must(200, "PUT", "/v1/order-places/"+lekki, map[string]any{"hours": nil})["places"].([]any); got[1].(map[string]any)["hours"] != nil {
		t.Fatalf("hours cleared: %v", got[1])
	}

	toLekki := w.submitWith(t, func(s *storefront.Submission) { s.PickupPlace = lekki })
	toMain := w.submitWith(t, func(s *storefront.Submission) {
		s.Fulfilment, s.Zone, s.Customer.Address = "delivery", "Yaba", "3 Herbert Macaulay"
	})
	w.env.Drain(t)

	w.ada.must(201, "PUT", "/v1/roles/counter", map[string]any{"permissions": []string{"order.handle", "approval.decide"}})
	cas := addMember(t, w.world, w.ada, "cas", "counter")
	casID := cas.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	w.ada.must(200, "PUT", "/v1/order-staff/"+casID, map[string]any{"place_ids": []string{lekki}})

	// No road to Ikeja's orders.
	cas.must(403, "GET", "/v1/storefront/orders/"+toMain, nil)
	cas.must(403, "POST", "/v1/storefront/orders/"+toMain+"/cancel", map[string]any{})
	cas.must(403, "POST", "/v1/orders/"+toMain+"/let-go", nil)
	cas.must(403, "POST", "/v1/orders/"+toMain+"/place", map[string]any{"place_id": lekki})
	cas.must(200, "GET", "/v1/storefront/orders/"+toLekki, nil)
	for _, x := range cas.must(200, "GET", "/v1/storefront/orders", nil)["orders"].([]any) {
		if x.(map[string]any)["reference"] == toMain {
			t.Errorf("Ikeja's order listed for Lekki's counter hand")
		}
	}
	var mainRun uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT run_id FROM storefront_orders WHERE reference = $1`, toMain).Scan(&mainRun); err != nil {
		t.Fatal(err)
	}
	asked := fmt.Sprint(cas.must(200, "GET", "/v1/approvals", nil)["approvals"])
	if strings.Contains(asked, mainRun.String()) {
		t.Errorf("Ikeja's request on the counter hand's Approvals")
	}
	cas.must(403, "POST", "/v1/approvals/"+mainRun.String()+"/decide", map[string]any{"decision": "approved"})

	// Handed to Lekki: now theirs, its counts with it.
	w.ada.must(400, "POST", "/v1/orders/"+toMain+"/place", map[string]any{"place_id": uuid.NewString()})
	if got := w.ada.must(200, "POST", "/v1/orders/"+toMain+"/place", map[string]any{"place_id": lekki}); got["place_id"] != lekki {
		t.Fatalf("handed over: %v", got)
	}
	cas.must(200, "GET", "/v1/storefront/orders/"+toMain, nil)
	if today := cas.must(200, "GET", "/v1/orders/today", nil); today["orders"] != float64(2) {
		t.Errorf("Lekki's day, the order handed over counted: %v", today)
	}

	// To make today, every place together.
	if got := w.ada.must(200, "GET", "/v1/orders/to-make?place=all", nil); got["all"] != true || got["place_id"] != nil {
		t.Errorf("all places: %v", got)
	}

	// A delivery area renamed where it stands: renamed on Lekki shop too.
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, w.biz, storefront.Action{Kind: "order", Enabled: true, Payment: "none",
			Options: storefront.ActionOptions{Pickup: true, Delivery: true, Zones: []storefront.Zone{{Name: "Lekki Phase 1", FeeKobo: 150000}, {Name: "Yaba"}}}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	pl := w.ada.must(200, "GET", "/v1/order-settings", nil)["places"].([]any)
	if fmt.Sprint(pl[1].(map[string]any)["zones"]) != "[Lekki Phase 1]" {
		t.Fatalf("the area renamed on the place: %v", pl[1])
	}
	toPhase1 := w.submitWith(t, func(s *storefront.Submission) {
		s.Fulfilment, s.Zone, s.Customer.Address = "delivery", "Lekki Phase 1", "12 Admiralty Way"
	})
	if got := placeOfOrder(t, w.dispatchWorld, toPhase1); got != lekki {
		t.Errorf("the renamed area routes to %s", got)
	}
	// An area taken off the shop is taken off the place.
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, w.biz, storefront.Action{Kind: "order", Enabled: true, Payment: "none",
			Options: storefront.ActionOptions{Pickup: true, Delivery: true, Zones: []storefront.Zone{{Name: "Yaba"}}}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if pl := w.ada.must(200, "GET", "/v1/order-settings", nil)["places"].([]any); len(pl[1].(map[string]any)["zones"].([]any)) != 0 {
		t.Fatalf("the area taken off: %v", pl[1])
	}

	// Lekki closed: the counter hand works the main place, not every place.
	w.ada.must(200, "DELETE", "/v1/order-places/"+lekki, nil)
	for _, x := range w.ada.must(200, "GET", "/v1/order-staff", nil)["staff"].([]any) {
		if s := x.(map[string]any); s["user_id"] == casID && fmt.Sprint(s["places"]) != "["+main+"]" {
			t.Errorf("after Lekki closed: %v", s)
		}
	}
	if set := cas.must(200, "GET", "/v1/order-settings", nil); fmt.Sprint(set["my_places"]) != "["+main+"]" {
		t.Errorf("the counter hand's places after Lekki closed: %v", set["my_places"])
	}
}
