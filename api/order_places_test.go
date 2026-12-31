package api_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// submitWith puts an order in the business's inbox as the public host
// would, changed by change first, and answers its reference.
func (w *dispatchWorld) submitWith(t *testing.T, change func(*storefront.Submission)) string {
	t.Helper()
	ctx := context.Background()
	ref := storefront.NewReference("ada-stores")
	key, hash := storefront.NewStatusKey()
	sub := storefront.Submission{Kind: "order", Customer: storefront.Customer{Name: "Bola Ade", Phone: fmt.Sprintf("+2348039%06d", time.Now().UnixNano()%1000000)},
		Basket: []storefront.Line{{ID: "1", Name: "Jollof rice", Quantity: 2, PriceKobo: 250000, LineKobo: 500000}}, TotalKobo: 500000,
		Fulfilment: "pickup", Payment: "none", Channel: "direct", Submitted: time.Now(), StatusKey: key}
	change(&sub)
	ct, err := storefront.SealSubmission(w.key, w.sf.ID, ref, sub)
	if err != nil {
		t.Fatal(err)
	}
	idem := make([]byte, 32)
	copy(idem, ref)
	var got *string
	if err := w.env.DB.PublicPool(t, 1).QueryRow(ctx, `SELECT taskiem_public_submit($1, 'order', $2, $3, $4, $5)`, w.sf.ID, ref, idem, hash, ct).Scan(&got); err != nil || got == nil {
		t.Fatalf("submit: %v %v", got, err)
	}
	if err := w.orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	return ref
}

// placeOfOrder is the place an order went to.
func placeOfOrder(t *testing.T, w *dispatchWorld, ref string) string {
	t.Helper()
	var place uuid.UUID
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT place_id FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, w.biz, ref).Scan(&place); err != nil {
		t.Fatal(err)
	}
	return place.String()
}

func refsOf(list []any) []string {
	var out []string
	for _, x := range list {
		out = append(out, x.(map[string]any)["reference"].(string))
	}
	return out
}

// A busy day of orders, phase 7 (docs/spec/busy-day.md): a second place
// with its own pickup and delivery areas. Orders go where they belong; a
// member limited to Lekki sees, counts, takes and hears of Lekki's orders
// only; those who run the shop always see every place; the shop's form
// asks where to collect; taking a place off sends its orders to the main
// one.
func TestPlaces(t *testing.T) {
	w := orderWaitWorld(t)
	ctx := context.Background()
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, w.biz, storefront.Action{Kind: "order", Enabled: true, Payment: "none",
			Options: storefront.ActionOptions{Pickup: true, Delivery: true, Zones: []storefront.Zone{{Name: "Lekki", FeeKobo: 150000}, {Name: "Yaba"}}}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	w.publishPage(t)

	// One place: nothing new shows.
	set := w.ada.must(200, "GET", "/v1/order-settings", nil)
	if places := set["places"].([]any); len(places) != 1 || fmt.Sprint(set["zones"]) != "[Lekki Yaba]" || set["my_places"] != nil {
		t.Fatalf("one place: %v", set)
	}
	main := set["places"].([]any)[0].(map[string]any)["id"].(string)
	if today := w.ada.must(200, "GET", "/v1/orders/today", nil); today["places"] != nil {
		t.Fatalf("one place lists none: %v", today)
	}
	page := w.at(t, sellStoreAt, "/a/order", nil).Body.String()
	if strings.Contains(page, `name="pickup_place"`) {
		t.Fatal("one place: no choice of where to collect")
	}

	// A second place: Lekki shop, a pickup point serving Lekki.
	w.ada.must(400, "POST", "/v1/order-places", map[string]any{"name": "Mars", "zones": []string{"Mars"}})
	w.ada.must(400, "POST", "/v1/order-places", map[string]any{"address": "no name"})
	places := w.ada.must(201, "POST", "/v1/order-places", map[string]any{"name": "Lekki shop", "address": "4 Admiralty Way", "pickup": true,
		"zones": []string{"Lekki"}, "hours": nil})["places"].([]any)
	if len(places) != 2 {
		t.Fatalf("two places: %v", places)
	}
	lekki := places[1].(map[string]any)["id"].(string)
	w.ada.must(200, "PUT", "/v1/order-places/"+main, map[string]any{"name": "Ikeja kitchen", "pickup": true})

	// Orders go where they belong.
	toLekki := w.submitWith(t, func(s *storefront.Submission) {
		s.Fulfilment, s.Zone, s.DeliveryKobo, s.Customer.Address = "delivery", "Lekki", 150000, "12 Admiralty Way"
	})
	toYaba := w.submitWith(t, func(s *storefront.Submission) {
		s.Fulfilment, s.Zone, s.Customer.Address = "delivery", "Yaba", "3 Herbert Macaulay"
	})
	pickLekki := w.submitWith(t, func(s *storefront.Submission) { s.PickupPlace = lekki })
	pickNone := w.submitWith(t, func(s *storefront.Submission) {})
	pickBad := w.submitWith(t, func(s *storefront.Submission) { s.PickupPlace = uuid.NewString() })
	w.env.Drain(t)
	for ref, want := range map[string]string{toLekki: lekki, toYaba: main, pickLekki: lekki, pickNone: main, pickBad: main} {
		if got := placeOfOrder(t, w.dispatchWorld, ref); got != want {
			t.Errorf("%s went to %s, not %s", ref, got, want)
		}
	}

	// The shop's form asks where to collect, and keeps to its places.
	page = w.at(t, sellStoreAt, "/a/order", nil).Body.String()
	if !strings.Contains(page, `name="pickup_place"`) || !strings.Contains(page, "Lekki shop, 4 Admiralty Way") || !strings.Contains(page, "Ikeja kitchen") {
		t.Fatalf("the form's pickup choice: %s", page)
	}
	tok := regexp.MustCompile(`name="token" value="([A-Za-z0-9_-]+)"`).FindStringSubmatch(page)
	if tok == nil {
		t.Fatal("no token")
	}

	// Staff by place: the counter hand works Lekki only; the owner cannot be
	// limited.
	// A counter hand who works the orders and decides their requests.
	w.ada.must(201, "PUT", "/v1/roles/counter", map[string]any{"permissions": []string{"order.handle", "approval.decide"}})
	cas := addMember(t, w.world, w.ada, "cas", "counter")
	casID := cas.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	adaID := w.ada.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	w.ada.must(400, "PUT", "/v1/order-staff/"+adaID, map[string]any{"place_ids": []string{lekki}})
	w.ada.must(400, "PUT", "/v1/order-staff/"+casID, map[string]any{"place_ids": []string{uuid.NewString()}})
	cas.must(403, "PUT", "/v1/order-staff/"+casID, map[string]any{"place_ids": []string{}})
	if row := w.ada.must(200, "PUT", "/v1/order-staff/"+casID, map[string]any{"place_ids": []string{lekki}}); fmt.Sprint(row["places"]) != "["+lekki+"]" || row["role"] != "counter" {
		t.Fatalf("limited: %v", row)
	}
	for _, x := range w.ada.must(200, "GET", "/v1/order-staff", nil)["staff"].([]any) {
		s := x.(map[string]any)
		switch s["user_id"] {
		case adaID:
			if s["every_place"] != true || len(s["places"].([]any)) != 0 {
				t.Errorf("the owner: %v", s)
			}
		case casID:
			if s["every_place"] != false || fmt.Sprint(s["places"]) != "["+lekki+"]" {
				t.Errorf("the cashier: %v", s)
			}
		}
	}

	// The queue, the day's counts and the settings: Lekki's alone.
	q := cas.must(200, "GET", "/v1/orders/queue?stage=to_accept", nil)
	if got := refsOf(q["orders"].([]any)); len(got) != 2 || !contains(got, toLekki) || !contains(got, pickLekki) {
		t.Fatalf("the cashier's queue: %v", got)
	}
	if tabs := q["tabs"].([]any); tabs[0].(map[string]any)["orders"] != float64(2) {
		t.Errorf("the cashier's tabs: %v", tabs)
	}
	if got := refsOf(w.ada.must(200, "GET", "/v1/orders/queue?stage=to_accept", nil)["orders"].([]any)); len(got) != 5 {
		t.Errorf("the owner's queue: %v", got)
	}
	if got := refsOf(w.ada.must(200, "GET", "/v1/orders/queue?stage=to_accept&place="+lekki, nil)["orders"].([]any)); len(got) != 2 {
		t.Errorf("the owner's queue at Lekki: %v", got)
	}
	cas.must(403, "GET", "/v1/orders/queue?stage=to_accept&place="+main, nil)
	today := cas.must(200, "GET", "/v1/orders/today", nil)
	if today["orders"] != float64(2) || today["need_you"] != float64(2) || today["places"] != nil {
		t.Errorf("the cashier's day: %v", today)
	}
	if today := w.ada.must(200, "GET", "/v1/orders/today", nil); today["orders"] != float64(5) || len(today["places"].([]any)) != 2 {
		t.Errorf("the owner's day: %v", today)
	}
	if set := cas.must(200, "GET", "/v1/order-settings", nil); fmt.Sprint(set["my_places"]) != "["+lekki+"]" {
		t.Errorf("the cashier's settings: %v", set["my_places"])
	}
	if _, err := w.srv.OrderDaysTick(ctx, time.Now()); err != nil {
		t.Fatal(err)
	}
	if cards := dayCards(t, cas); len(cards) != 1 || cards[0]["orders"] != float64(2) {
		t.Errorf("the cashier's day card: %v", cards)
	}
	if got := cas.must(200, "GET", "/v1/orders/to-make", nil); got["place_id"] != lekki {
		t.Errorf("the cashier's To make today: %v", got)
	}
	cas.must(403, "GET", "/v1/orders/to-make?place="+main, nil)

	// Taking and moving: Lekki's only.
	cas.must(403, "POST", "/v1/orders/"+toYaba+"/take", nil)
	cas.must(200, "POST", "/v1/orders/"+toLekki+"/take", nil)
	res := cas.must(200, "POST", "/v1/orders/batch", map[string]any{"action": "take", "references": []string{pickNone, pickLekki}, "key": uuid.NewString()})
	if fmt.Sprint(res) == "" || !strings.Contains(fmt.Sprint(res), "another place's order") {
		t.Errorf("the batch: %v", res)
	}

	// Told of Lekki's requests only.
	cas.must(200, "PUT", "/v1/order-notices", map[string]any{"mode": "every"})
	if err := w.srv.ApprovalBellTick(ctx); err != nil {
		t.Fatal(err)
	}
	rows, err := w.env.DB.Admin.Query(ctx, `SELECT o.reference FROM whatsapp_notices n JOIN storefront_orders o ON o.run_id = n.run_id
		WHERE o.tenant_id = $1 AND n.channel = 'bell' AND n.step_id = 'decide' AND n.user_id = $2 AND n.error IS NULL`, w.biz, casID)
	if err != nil {
		t.Fatal(err)
	}
	told, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if len(told) == 0 {
		t.Error("the cashier was told of nothing")
	}
	for _, ref := range told {
		if ref != toLekki && ref != pickLekki {
			t.Errorf("the cashier was told of %s, at another place", ref)
		}
	}

	// Two places of one name could not be told apart; its own is kept.
	if e := w.ada.must(400, "POST", "/v1/order-places", map[string]any{"name": "lekki SHOP"}); !strings.Contains(fmt.Sprint(e["error"]), "already have a place called") {
		t.Errorf("the same name twice: %v", e)
	}
	w.ada.must(400, "PUT", "/v1/order-places/"+main, map[string]any{"name": "Lekki shop"})
	w.ada.must(200, "PUT", "/v1/order-places/"+lekki, map[string]any{"name": "Lekki shop"})

	// Lekki shop taken off: its open orders go to the main place, and the
	// cashier works every place again. The customer with one to collect
	// there is told where it is now; one still to be accepted is not.
	w.ada.must(200, "PUT", "/v1/order-places/"+main, map[string]any{"address": "12 Allen Avenue"})
	pickNow := w.submitWith(t, func(s *storefront.Submission) { s.PickupPlace = lekki })
	w.env.Drain(t)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE storefront_orders SET status = 'accepted', decided_at = now() WHERE reference = $1`, pickNow); err != nil {
		t.Fatal(err)
	}
	w.ada.must(400, "DELETE", "/v1/order-places/"+main, nil)
	if places := w.ada.must(200, "DELETE", "/v1/order-places/"+lekki, nil)["places"].([]any); len(places) != 1 {
		t.Fatalf("one place again: %v", places)
	}
	if got := placeOfOrder(t, w.dispatchWorld, pickLekki); got != main {
		t.Errorf("Lekki's order now at %s", got)
	}
	var moved, early int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE dedup_key LIKE '%' || $1 || '%'), count(*) FILTER (WHERE dedup_key LIKE '%' || $2 || '%')
		FROM platform_messages WHERE dedup_key LIKE '%moved:%:sms'`, pickNow, pickLekki).Scan(&moved, &early); err != nil || moved != 1 || early != 0 {
		t.Errorf("told where to collect it now: %d, one not accepted: %d %v", moved, early, err)
	}
	if got := refsOf(cas.must(200, "GET", "/v1/orders/queue?stage=to_accept", nil)["orders"].([]any)); len(got) != 5 {
		t.Errorf("the cashier's queue, every place: %v", got)
	}
}
