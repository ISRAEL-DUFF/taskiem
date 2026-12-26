package api_test

import (
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// shopAddress sets the address on a business's shop page, draft and
// published; "" takes it off.
func shopAddress(t *testing.T, sql func(*testing.T, string, ...any), address string) {
	t.Helper()
	sql(t, `UPDATE storefronts SET draft = draft || jsonb_build_object('address', $1::text)`, address)
	sql(t, `UPDATE storefront_snapshots SET model = jsonb_set(model, '{card,address}', to_jsonb($1::text))`, address)
}

func (w *dispatchWorld) adminSQL(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(t.Context(), q, args...); err != nil {
		t.Fatal(err)
	}
}

// TestPickUpFrom: a person choosing pickup is told where: the shop page's
// address by the business's name, before and after ordering, and as the
// order is ready; or, with none said, the business is asked for it and
// the person told once it is.
func TestPickUpFrom(t *testing.T) {
	w := newRatingWorld(t)
	tolu, _ := w.personIn(t, "+2348031110091")
	chat := w.chatOf(t, tolu)
	path := "/v1/me/chats/" + chat + "/messages"
	var name string
	if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT model->'card'->>'name' FROM storefront_snapshots WHERE tenant_id = $1 ORDER BY version DESC LIMIT 1`, w.biz).Scan(&name); err != nil {
		t.Fatal(err)
	}
	at := func() map[string]any {
		t.Helper()
		l := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/shop", nil)["pickup_places"].([]any)
		if len(l) != 1 {
			t.Fatalf("one place: %v", l)
		}
		return l[0].(map[string]any)
	}
	says := func(words string) int {
		n := 0
		for _, x := range tolu.must(200, "GET", path, nil)["messages"].([]any) {
			if s, _ := x.(map[string]any)["body"].(string); s == words {
				n++
			}
		}
		return n
	}

	// No place set up: the shop page's address, by the business's name.
	w.sql(t, `UPDATE business_places SET address = NULL, pickup = false`)
	shopAddress(t, w.sql, "14 Allen Avenue, Ikeja")
	if p := at(); p["name"] != name || p["address"] != "14 Allen Avenue, Ikeja" {
		t.Fatalf("at checkout: %v", p)
	}
	ref := w.order(t, tolu, chat, "p1", "Jollof rice")
	w.sql(t, `UPDATE storefront_orders SET status = 'accepted', decided_at = now() WHERE reference = $1`, ref)
	live, _ := orderCardOf(t, tolu, path, ref)
	if p, _ := live["pickup_from"].(map[string]any); p["name"] != name || p["address"] != "14 Allen Avenue, Ikeja" {
		t.Fatalf("on the card: %v", live)
	}
	w.owner.must(200, "POST", "/v1/orders/"+ref+"/move", map[string]any{"stage": "ready"})
	if n := says("Your order " + ref + " is ready at " + name + ", 14 Allen Avenue, Ikeja."); n != 1 {
		t.Fatalf("ready, told where: %d", n)
	}

	// No address anywhere: they can still order, and are told later.
	shopAddress(t, w.sql, "")
	if p := at(); p["name"] != name || p["address"] != nil {
		t.Fatalf("no address: %v", p)
	}
	next := w.order(t, tolu, chat, "p2", "Chapman")
	waits := w.order(t, tolu, chat, "p3", "Chapman") // not accepted yet
	w.sql(t, `UPDATE storefront_orders SET status = 'accepted', decided_at = now() WHERE reference = $1`, next)
	if live, _ = orderCardOf(t, tolu, path, next); live["pickup_from"] != nil {
		t.Fatalf("nothing to show: %v", live)
	}
	got := w.owner.must(200, "GET", "/v1/order-pickup-address", nil)
	if got["address"] != "" || got["from_shop_page"] != false || got["waiting"] != float64(2) || got["places"] != float64(1) {
		t.Fatalf("to add: %v", got)
	}
	w.owner.must(400, "PUT", "/v1/order-pickup-address", map[string]any{"address": "  "})
	if got = w.owner.must(200, "PUT", "/v1/order-pickup-address", map[string]any{"address": "4 Admiralty Way"}); got["told"] != float64(2) {
		t.Fatalf("told: %v", got)
	}
	if n := says("Collect your order " + next + " from " + name + ", 4 Admiralty Way."); n != 1 {
		t.Fatalf("told where to collect: %d", n)
	}
	if n := says("Collect your order " + waits + " from " + name + ", 4 Admiralty Way."); n != 0 {
		t.Fatal("told of an order not accepted")
	}
	if p := at(); p["address"] != "4 Admiralty Way" {
		t.Fatalf("saved: %v", p)
	}
	// Changed: no one is told again.
	if got = w.owner.must(200, "PUT", "/v1/order-pickup-address", map[string]any{"address": "5 Admiralty Way"}); got["told"] != float64(0) {
		t.Fatalf("told again: %v", got)
	}

	// A second place: they choose, the first by the business's name.
	w.owner.must(201, "POST", "/v1/order-places", map[string]any{"name": "Yaba shop", "address": "9 Herbert Macaulay Way", "pickup": true})
	if l := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/shop", nil)["pickup_places"].([]any); len(l) != 2 ||
		l[0].(map[string]any)["name"] != name || l[1].(map[string]any)["name"] != "Yaba shop" {
		t.Fatalf("two places: %v", l)
	}
}

// TestPickupAddressAsked: a business offering pickup with no address is
// asked for one, once; the card of a pickup says its customer does not
// know where to go; and pickup is not turned on without one.
func TestPickupAddressAsked(t *testing.T) {
	w, ada, _ := finishWorld(t, true)
	w.srv.PublicHosts = []string{"shops.test"}
	const form = "/v1/storefront/actions/order"
	options := func(pickup bool) map[string]any {
		return map[string]any{"enabled": true, "payment": "after_accept", "options": map[string]any{"pickup": pickup, "delivery": true}}
	}
	asked := func() bool {
		t.Helper()
		for _, a := range ada.must(200, "GET", "/v1/chat-alerts", nil)["alerts"].([]any) {
			if a.(map[string]any)["kind"] == "pickup_address" {
				return true
			}
		}
		return false
	}
	shopAddress(t, w.adminSQL, "")
	if asked() {
		t.Fatal("asked with no pickup")
	}
	if e := ada.must(400, "PUT", form, options(true)); !strings.Contains(toJSON(e), "Add the address customers collect from.") {
		t.Fatalf("turned on with no address: %v", e)
	}
	in := options(true)
	in["pickup_address"] = "14 Allen Avenue, Ikeja"
	ada.must(200, "PUT", form, in)
	if asked() {
		t.Fatal("asked with an address")
	}

	// It offered pickup before: kept, and asked for.
	w.adminSQL(t, `UPDATE business_places SET address = NULL`)
	ada.must(200, "PUT", form, options(true))
	if !asked() {
		t.Fatal("not asked")
	}
	ref := w.submitWith(t, func(s *storefront.Submission) {})
	w.acceptOne(t, ada, ref)
	_, c := onlyCard(t, pageOrderCards(t, ada))
	place, _ := c["address_missing"].(string)
	if place == "" || c["next"] != "ready" {
		t.Fatalf("the card: %v", c)
	}
	ada.must(200, "POST", "/v1/chat-alerts/later", map[string]any{"key": "pickup_address"})
	w.adminSQL(t, `UPDATE chat_alerts_later SET until = until - interval '1 year'`)
	if asked() {
		t.Fatal("asked again")
	}
	if got := ada.must(200, "PUT", "/v1/order-pickup-address", map[string]any{"address": "14 Allen Avenue", "place_id": place}); got["told"] != float64(1) {
		t.Fatalf("saved from the card: %v", got)
	}
	if _, c = onlyCard(t, pageOrderCards(t, ada)); c["address_missing"] != nil {
		t.Fatalf("still missing: %v", c)
	}
}
