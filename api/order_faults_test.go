package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/storefront"
)

func pickupOrder(s *storefront.Submission) {
	s.Fulfilment, s.Zone, s.DeliveryKobo, s.TotalKobo, s.Payment = "pickup", "", 0, 500000, "none"
}

func memberOf(t *testing.T, w *dispatchWorld, owner *client, email string, roles ...string) *client {
	t.Helper()
	owner.must(201, "POST", "/v1/members", map[string]any{"email": email, "password": testPassword, "roles": roles})
	return w.login(t, email, testPassword)
}

// TestNewOrderTold: an order waiting to be accepted is told, in the bell
// and on their chat app, to everyone who works the orders (an admin, a
// shift manager, a cashier), not the owner alone, and to nobody else; the
// buttons they are sent accept it. A cashier limited to another place is
// not told.
func TestNewOrderTold(t *testing.T) {
	w, ada, _ := finishWorld(t, false)
	ctx := context.Background()
	memberOf(t, w, ada, "admin@ada.test", "admin")
	cashier := memberOf(t, w, ada, "cashier@ada.test", "cashier")
	memberOf(t, w, ada, "shift@ada.test", "shift_manager")
	memberOf(t, w, ada, "viewer@ada.test", "viewer")
	const cashierWA = "+2348031110077"
	w.bindWA(t, cashier, cashierWA)
	w.whatsapp(t, cashierWA, "help")

	ref := w.submitWith(t, pickupOrder)
	w.env.Drain(t)
	if err := w.srv.ApprovalBellTick(ctx); err != nil {
		t.Fatal(err)
	}
	var told string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT COALESCE(string_agg(split_part(u.email, '@', 1), ' ' ORDER BY u.email), '') FROM notifications n JOIN users u ON u.id = n.user_id
		WHERE n.tenant_id = $1 AND n.title = $2 AND n.link = $3`, w.biz, "New order "+ref+" · ₦5,000", "/storefront/orders/"+ref).Scan(&told); err != nil {
		t.Fatal(err)
	}
	if n := strings.Fields(told); len(n) != 4 || strings.Contains(told, "viewer") || !strings.Contains(told, "cashier") {
		t.Fatalf("told in the bell: %q", told)
	}
	w.tick(t)
	m := w.graph.Last(t, cashierWA)
	if len(m.Buttons) < 2 {
		t.Fatalf("the cashier on WhatsApp: %+v", m)
	}
	// Asked again, they are sent it again.
	w.whatsapp(t, cashierWA, "approvals")
	if m = w.graph.Last(t, cashierWA); len(m.Buttons) < 2 {
		t.Fatalf("approvals, asked by the cashier: %+v", m)
	}
	w.press(t, cashierWA, m.Buttons[0].ID)
	w.env.Drain(t)
	if o := ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any); o["status"] != "accepted" {
		t.Fatalf("accepted by the cashier: %v (%s)", o["status"], w.graph.Last(t, cashierWA).Text)
	}
}

// TestChatOrdersOfMyPlaces: "orders" in chat shows one limited to a place
// that place's open orders only, and the list of all orders reads theirs,
// not the newest of every place with the others taken out.
func TestChatOrdersOfMyPlaces(t *testing.T) {
	w, ada, _ := finishWorld(t, false)
	cashier := memberOf(t, w, ada, "cashier@ada.test", "cashier")
	const cashierWA = "+2348031110077"
	w.bindWA(t, cashier, cashierWA)
	places := ada.must(201, "POST", "/v1/order-places", map[string]any{"name": "Lekki shop", "address": "4 Admiralty Way", "pickup": true, "zones": []string{}})["places"].([]any)
	main := places[0].(map[string]any)["id"].(string)
	ada.must(200, "PUT", "/v1/order-places/"+main, map[string]any{"name": "Main shop", "pickup": true})
	lekki := places[1].(map[string]any)["id"].(string)
	ada.must(200, "PUT", "/v1/order-staff/"+cashier.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string), map[string]any{"place_ids": []string{lekki}})
	theirs := w.submitWith(t, func(s *storefront.Submission) { pickupOrder(s); s.PickupPlace = lekki })
	other := w.submitWith(t, pickupOrder)
	w.env.Drain(t)
	w.whatsapp(t, cashierWA, "orders")
	if got := w.graph.Last(t, cashierWA).Text; !strings.Contains(got, theirs) || strings.Contains(got, other) {
		t.Fatalf("orders in chat: %s", got)
	}
	if got := refsOf(cashier.must(200, "GET", "/v1/storefront/orders?limit=1", nil)["orders"].([]any)); len(got) != 1 || got[0] != theirs {
		t.Fatalf("the newest order of theirs: %v", got)
	}
}

// TestChatFinishesTheOrderMeant: "order … delivered" does not finish an
// order nobody accepted, and a yes answers only the order asked about
// last: another order's command leaves the one waiting as it was.
func TestChatFinishesTheOrderMeant(t *testing.T) {
	w, ada, adaWA := finishWorld(t, false)
	last := func() string { t.Helper(); return w.graph.Last(t, adaWA).Text }
	status := func(ref string) string {
		t.Helper()
		return ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any)["status"].(string)
	}
	first := w.submitWith(t, pickupOrder)
	w.env.Drain(t)
	w.whatsapp(t, adaWA, "order "+first+" collected")
	if got := last(); !strings.Contains(got, "is not accepted yet") || !strings.Contains(got, "accept order "+first) {
		t.Fatalf("finishing one not accepted: %s", got)
	}
	w.whatsapp(t, adaWA, "yes")
	if s := status(first); s != "received" {
		t.Fatalf("after a yes: %s", s)
	}
	w.acceptOne(t, ada, first)
	second := w.submitWith(t, pickupOrder)
	w.acceptOne(t, ada, second)

	w.whatsapp(t, adaWA, "order "+first+" collected")
	// Something else: the question again, naming its order.
	w.whatsapp(t, adaWA, "hmm")
	if got := last(); !strings.Contains(got, first) || !strings.Contains(got, "*yes*") {
		t.Fatalf("the question again: %s", got)
	}
	w.whatsapp(t, adaWA, "order "+second+" collected")
	if got := last(); !strings.Contains(got, first+" is left as it was") || !strings.Contains(got, "Mark order "+second) {
		t.Fatalf("another order's command: %s", got)
	}
	w.whatsapp(t, adaWA, "yes")
	if a, b := status(first), status(second); a != "accepted" || b != "completed" {
		t.Fatalf("first %s, second %s", a, b)
	}
}

// TestReadyToldWithoutTheStage: a customer who collects is told their
// order is ready, once, at a business that does not use Ready, and at one
// that goes straight there: the Orders tab asks it before Collected.
func TestReadyToldWithoutTheStage(t *testing.T) {
	for name, set := range map[string]map[string]any{"no ready": {"ready_on": false}, "no working": {"working_on": false}} {
		t.Run(name, func(t *testing.T) {
			w, ada, adaWA := finishWorld(t, true)
			ada.must(200, "PUT", "/v1/order-settings", set)
			ref := w.submitWith(t, pickupOrder)
			w.acceptOne(t, ada, ref)
			row := func() map[string]any {
				t.Helper()
				for _, st := range []string{"working", "ready", "on_the_way"} {
					code, res := ada.do("GET", "/v1/orders/queue?stage="+st, nil)
					if code != 200 {
						continue
					}
					for _, x := range res["orders"].([]any) {
						return x.(map[string]any)
					}
				}
				t.Fatal("not in the queue")
				return nil
			}
			next := func() any { t.Helper(); _, c := onlyCard(t, pageOrderCards(t, ada)); return c["next"] }
			told := func() (n int) {
				t.Helper()
				if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM platform_messages WHERE tenant_id = $1 AND dedup_key LIKE $2`, w.biz, "ready:"+ref+"%").Scan(&n); err != nil {
					t.Fatal(err)
				}
				return n
			}
			if r := row(); r["next"] != "tell_ready" || next() != "ready" || told() != 0 {
				t.Fatalf("accepted: %v, the card %v, told %d", r, next(), told())
			}
			if name == "no ready" {
				w.whatsapp(t, adaWA, "order "+ref+" ready")
				w.whatsapp(t, adaWA, "yes")
			} else if why := doBatch(ada, "tell_ready", ref); why != "" {
				t.Fatal(why)
			}
			// Said again, it is told once.
			if why := doBatch(ada, "ready", ref); why != "" && !strings.Contains(why, "already") {
				t.Fatal(why)
			}
			if r := row(); r["next"] != "done" || next() != "collected" || told() != 1 {
				t.Fatalf("told: %v, the card %v, told %d", r, next(), told())
			}
			if why := doBatch(ada, "done", ref); why != "" {
				t.Fatal(why)
			}
		})
	}
}

// TestRefundDueIsWhatWasPaid: an order part paid and closed owes back what
// was paid, less what was given back already, not its total.
func TestRefundDueIsWhatWasPaid(t *testing.T) {
	w, ada, _ := finishWorld(t, false)
	ref := w.submitWith(t, pickupOrder)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE storefront_orders SET status = 'refund_due', paid_kobo = 300000, part_refunded_kobo = 50000 WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	if o := ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any); o["refund_due_kobo"] != float64(250000) {
		t.Fatalf("owed back: %v of %v", o["refund_due_kobo"], o["total_kobo"])
	}
}
