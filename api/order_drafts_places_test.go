package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Where an order from a chat is collected (docs/spec/busy-day.md, phase
// 7; api/order_drafts_places.go): a business with two or more pickup
// places asks the customer which shop, staff choose one as they confirm,
// one pickup place takes its pickups without asking, and a delivery goes
// by its area.

// placesWorld is the New order business with delivery areas (Lekki,
// Yaba) and its places: the main place, Ikeja kitchen, and, when two,
// Lekki shop (serving Lekki); pickups at each it is asked to.
type placesWorld struct {
	*newOrderWorld
	main, lekki string
}

func newPlacesWorld(t *testing.T, twoPickups bool) *placesWorld {
	t.Helper()
	w := &placesWorld{newOrderWorld: newOrderSetup(t, false)}
	ctx := context.Background()
	biz := tenantUUID(t, w.alpha)
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{biz}, func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, biz, storefront.Action{Kind: "order", Payment: "none",
			Options: storefront.ActionOptions{Pickup: true, Delivery: true, Zones: []storefront.Zone{{Name: "Lekki", FeeKobo: 150000}, {Name: "Yaba"}}}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	places := w.alpha.must(201, "POST", "/v1/order-places", map[string]any{"name": "Lekki shop", "address": "4 Admiralty Way", "pickup": true,
		"zones": []string{"Lekki"}})["places"].([]any)
	if len(places) != 2 {
		t.Fatalf("places: %v", places)
	}
	w.main = places[0].(map[string]any)["id"].(string)
	w.lekki = places[1].(map[string]any)["id"].(string)
	w.alpha.must(200, "PUT", "/v1/order-places/"+w.main, map[string]any{"name": "Ikeja kitchen", "address": "12 Allen Avenue", "pickup": twoPickups})
	return w
}

// pickup is a started order of two Chapman, picked up.
func (w *placesWorld) pickup(t *testing.T) map[string]any {
	t.Helper()
	d := w.cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil)
	d = w.change(t, d, map[string]any{"op": "add", "item_id": w.chapman, "quantity": 2})
	return w.change(t, d, map[string]any{"op": "details", "fulfilment": "pickup"})
}

// placeOf is the place the draft's order went to.
func (w *placesWorld) placeOf(t *testing.T, id string) string {
	t.Helper()
	ref, _ := w.draft(t, id)["reference"].(string)
	if ref == "" {
		t.Fatalf("not confirmed: %s", toJSON(w.draft(t, id)))
	}
	var place uuid.UUID
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT place_id FROM storefront_orders WHERE reference = $1`, ref).Scan(&place); err != nil {
		t.Fatal(err)
	}
	return place.String()
}

// With two pickup places, the order sent to confirm asks which shop, with
// the shops numbered and a button for each; a plain yes is asked again
// (nothing placed); the shop's number is their yes, and the order goes
// there, the customer told where they collect it.
func TestChatOrderAsksWhichShop(t *testing.T) {
	w := newPlacesWorld(t, true)
	list := w.cashier.must(200, "GET", "/v1/customer-chats/"+w.chat+"/orders", nil)
	if pp, _ := list["pickup_places"].([]any); len(pp) != 2 || pp[0].(map[string]any)["name"] != "Ikeja kitchen" {
		t.Fatalf("pickup places: %s", toJSON(list["pickup_places"]))
	}
	id := w.pickup(t)["id"].(string)
	buttons := w.sentButtons(t, id)
	last := w.graph.Last(t, newOrderCustomer)
	for _, want := range []string{"Here is your order:", "You pick it up", "Which shop will you pick up from?", "1. Ikeja kitchen, 12 Allen Avenue",
		"2. Lekki shop, 4 Admiralty Way", "Reply with the shop's number to confirm your order, or tell us what to change."} {
		if !strings.Contains(last.Text, want) {
			t.Fatalf("sent lacks %q: %q", want, last.Text)
		}
	}
	if strings.Contains(last.Text, "Reply YES") || len(buttons) != 2 {
		t.Fatalf("sent: %q %v", last.Text, buttons)
	}
	buttonID(t, buttons, "Ikeja kitchen")
	buttonID(t, buttons, "Lekki shop")

	// Their yes, with no shop: asked again, still waiting on them.
	before := len(w.graph.Sent(newOrderCustomer))
	w.say(t, "yes")
	got := w.draft(t, id)
	if got["status"] != "asked" || got["reference"] != nil || w.chatOrders(t) != 0 {
		t.Fatalf("a yes with no shop placed it: %s", toJSON(got))
	}
	again := w.graph.Sent(newOrderCustomer)[before:]
	if len(again) != 1 || !strings.Contains(again[0].Text, "Which shop will you pick up from?") || len(again[0].Buttons) != 2 {
		t.Fatalf("asked again: %+v", again)
	}

	// The shop's number: their yes, collected there.
	before = len(w.graph.Sent(newOrderCustomer))
	w.say(t, "2")
	got = w.draft(t, id)
	if got["status"] != "confirmed" || got["pickup_place_id"] != w.lekki || got["pickup_place"] != "Lekki shop" {
		t.Fatalf("their shop: %s", toJSON(got))
	}
	if p := w.placeOf(t, id); p != w.lekki {
		t.Fatalf("went to %s, not Lekki %s", p, w.lekki)
	}
	told := w.graph.Sent(newOrderCustomer)[before:]
	if len(told) != 1 || !strings.Contains(told[0].Text, "Pickup at Lekki shop, 4 Admiralty Way") {
		t.Fatalf("told: %+v", told)
	}
}

// A shop's button, pressed, is their yes collected there; its name typed
// is too.
func TestChatOrderShopButtonAndName(t *testing.T) {
	w := newPlacesWorld(t, true)
	id := w.pickup(t)["id"].(string)
	buttons := w.sentButtons(t, id)
	w.press(t, buttonID(t, buttons, "Ikeja kitchen"), "Ikeja kitchen")
	if got := w.draft(t, id); got["status"] != "confirmed" || got["pickup_place_id"] != w.main {
		t.Fatalf("pressed: %s", toJSON(got))
	}
	if p := w.placeOf(t, id); p != w.main {
		t.Fatalf("went to %s, not Ikeja %s", p, w.main)
	}

	id = w.pickup(t)["id"].(string)
	w.sent(t, id)
	w.say(t, "Lekki shop please")
	if p := w.placeOf(t, id); p != w.lekki {
		t.Fatalf("went to %s, not Lekki %s", p, w.lekki)
	}
}

// Staff confirming a pickup of a business with two pickup places choose
// the shop: refused without one, or with one that takes no pickups; with
// pickup_place_id it goes there; one chosen on the order beforehand is
// used.
func TestChatOrderStaffChooseShop(t *testing.T) {
	w := newPlacesWorld(t, true)
	d := w.pickup(t)
	id := d["id"].(string)
	if e := w.cashier.must(400, "POST", "/v1/order-drafts/"+id+"/confirm", map[string]any{"version": d["version"]}); !strings.Contains(e["error"].(string), "choose the shop") {
		t.Fatalf("confirmed with no shop: %v", e)
	}
	w.cashier.must(400, "POST", "/v1/order-drafts/"+id+"/confirm", map[string]any{"version": d["version"], "pickup_place_id": uuid.NewString()})
	w.cashier.must(400, "POST", "/v1/order-drafts/"+id+"/confirm", map[string]any{"version": d["version"], "pickup_place_id": "nope"})
	if n := w.chatOrders(t); n != 0 {
		t.Fatalf("orders: %d", n)
	}
	c := w.cashier.must(200, "POST", "/v1/order-drafts/"+id+"/confirm", map[string]any{"version": d["version"], "pickup_place_id": w.lekki})
	if o := c["order"].(map[string]any); o["status"] != "confirmed" || o["pickup_place_id"] != w.lekki {
		t.Fatalf("confirmed: %s", toJSON(c))
	}
	if p := w.placeOf(t, id); p != w.lekki {
		t.Fatalf("went to %s, not Lekki %s", p, w.lekki)
	}

	// Chosen on the order (details), then confirmed: there, and sent to
	// confirm it is not asked.
	d = w.pickup(t)
	id = d["id"].(string)
	w.cashier.must(400, "PUT", "/v1/order-drafts/"+id, map[string]any{"version": d["version"], "op": "details", "pickup_place_id": uuid.NewString()})
	d = w.change(t, d, map[string]any{"op": "details", "pickup_place_id": w.main})
	if d["pickup_place_id"] != w.main || d["pickup_place"] != "Ikeja kitchen" {
		t.Fatalf("chosen: %s", toJSON(d))
	}
	buttons := w.sentButtons(t, id)
	if last := w.graph.Last(t, newOrderCustomer); strings.Contains(last.Text, "Which shop") || !strings.Contains(last.Text, "Pickup at Ikeja kitchen, 12 Allen Avenue") ||
		len(buttons) != 1 {
		t.Fatalf("sent: %q %v", last.Text, buttons)
	}
	w.say(t, "yes")
	if p := w.placeOf(t, id); p != w.main {
		t.Fatalf("went to %s, not Ikeja %s", p, w.main)
	}

	// Made a delivery: no shop on it.
	d = w.pickup(t)
	d = w.change(t, d, map[string]any{"op": "details", "pickup_place_id": w.lekki})
	d = w.change(t, d, map[string]any{"op": "details", "fulfilment": "delivery", "zone": "Yaba", "address": "3 Herbert Macaulay"})
	if d["pickup_place_id"] != nil {
		t.Fatalf("a delivery kept its shop: %s", toJSON(d))
	}
	w.cashier.must(400, "PUT", "/v1/order-drafts/"+d["id"].(string), map[string]any{"version": d["version"], "op": "details", "pickup_place_id": w.lekki})
}

// One pickup place: the order goes there, with no question and no shop to
// choose.
func TestChatOrderOnePickupPlace(t *testing.T) {
	w := newPlacesWorld(t, false)
	if pp, _ := w.cashier.must(200, "GET", "/v1/customer-chats/"+w.chat+"/orders", nil)["pickup_places"].([]any); len(pp) != 0 {
		t.Fatalf("one place to choose from: %v", pp)
	}
	d := w.pickup(t)
	id := d["id"].(string)
	buttons := w.sentButtons(t, id)
	if last := w.graph.Last(t, newOrderCustomer); strings.Contains(last.Text, "Which shop") || len(buttons) != 1 {
		t.Fatalf("asked: %q %v", last.Text, buttons)
	}
	w.say(t, "yes")
	if p := w.placeOf(t, id); p != w.lekki {
		t.Fatalf("went to %s, not the only pickup place %s", p, w.lekki)
	}

	// Staff confirm one: there too.
	d = w.pickup(t)
	w.cashier.must(200, "POST", "/v1/order-drafts/"+d["id"].(string)+"/confirm", map[string]any{"version": d["version"]})
	if p := w.placeOf(t, d["id"].(string)); p != w.lekki {
		t.Fatalf("went to %s, not the only pickup place %s", p, w.lekki)
	}
}

// A delivery goes to the place serving its area, never asked a shop.
func TestChatOrderDeliveryByArea(t *testing.T) {
	w := newPlacesWorld(t, true)
	d := w.cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil)
	d = w.change(t, d, map[string]any{"op": "add", "item_id": w.chapman, "quantity": 1})
	d = w.change(t, d, map[string]any{"op": "details", "fulfilment": "delivery", "zone": "Lekki", "address": "12 Admiralty Way", "delivery_kobo": 150000})
	w.cashier.must(200, "POST", "/v1/order-drafts/"+d["id"].(string)+"/confirm", map[string]any{"version": d["version"]})
	if p := w.placeOf(t, d["id"].(string)); p != w.lekki {
		t.Fatalf("Lekki delivery went to %s, not %s", p, w.lekki)
	}

	d = w.cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil)
	d = w.change(t, d, map[string]any{"op": "add", "item_id": w.chapman, "quantity": 1})
	d = w.change(t, d, map[string]any{"op": "details", "fulfilment": "delivery", "zone": "Yaba", "address": "3 Herbert Macaulay"})
	id := d["id"].(string)
	w.sent(t, id)
	if last := w.graph.Last(t, newOrderCustomer); strings.Contains(last.Text, "Which shop") {
		t.Fatalf("a delivery asked a shop: %q", last.Text)
	}
	w.say(t, "yes")
	if p := w.placeOf(t, id); p != w.main {
		t.Fatalf("Yaba delivery went to %s, not the main place %s", p, w.main)
	}
}

// In the app, an order of a business with two pickup places, sent to
// confirm, carries a button for each shop: Confirm alone asks which
// (choose_place, asked in the chat); a shop's button is their yes,
// kept as their message by the shop's name, and the order goes there.
func TestChatOrderAppShopButtons(t *testing.T) {
	w := newDoorShopWorld(t)
	w.srv.OrderReadInline = true
	w.owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	places := w.owner.must(201, "POST", "/v1/order-places", map[string]any{"name": "Yaba shop", "address": "3 Herbert Macaulay", "pickup": true})["places"].([]any)
	main, yaba := places[0].(map[string]any)["id"].(string), places[1].(map[string]any)["id"].(string)
	w.owner.must(200, "PUT", "/v1/order-places/"+main, map[string]any{"name": "Surulere kitchen", "pickup": true})

	tolu, _ := w.personIn(t, "+2348031120094")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz})["id"].(string)
	tolu.must(201, "POST", "/v1/me/chats/"+chat+"/messages", map[string]any{"text": "Good evening"})
	var item string
	for _, x := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/shop", nil)["items"].([]any) {
		if x.(map[string]any)["name"] == "Chapman" {
			item = x.(map[string]any)["id"].(string)
		}
	}
	thread := w.threadOf(t, personID(t, tolu))
	d := w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/orders", nil)
	did := d["id"].(string)
	d = w.owner.must(200, "PUT", "/v1/order-drafts/"+did, map[string]any{"version": d["version"], "op": "add", "item_id": item, "quantity": 2})
	d = w.owner.must(200, "PUT", "/v1/order-drafts/"+did, map[string]any{"version": d["version"], "op": "details", "fulfilment": "pickup"})
	w.owner.must(200, "POST", "/v1/order-drafts/"+did+"/ask", map[string]any{"version": d["version"]})

	confirmOf := func() map[string]any {
		var last map[string]any
		for _, m := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil)["messages"].([]any) {
			if c, ok := m.(map[string]any)["confirm"].(map[string]any); ok {
				last = c
			}
		}
		return last
	}
	c := confirmOf()
	if c == nil {
		t.Fatal("no buttons")
	}
	shops, _ := c["places"].([]any)
	if len(shops) != 2 || c["pay_button"] != nil {
		t.Fatalf("the shops: %v", c)
	}
	var yabaButton string
	for _, s := range shops {
		if s := s.(map[string]any); s["id"] == yaba && s["name"] == "Yaba shop" && s["address"] == "3 Herbert Macaulay" {
			yabaButton = s["button"].(string)
		}
	}
	if yabaButton == "" {
		t.Fatalf("no Yaba shop: %v", shops)
	}

	// Confirm with no shop: asked which, nothing placed.
	got := tolu.must(200, "POST", "/v1/me/chats/"+chat+"/orders/confirm", map[string]any{"button": c["button"]})
	if got["status"] != "choose_place" {
		t.Fatalf("confirm with no shop: %v", got)
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM storefront_orders WHERE kind = 'chat'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("orders: %d %v", n, err)
	}
	if again := confirmOf(); again == nil || len(again["places"].([]any)) != 2 {
		t.Fatalf("asked again: %v", again)
	}

	got = tolu.must(200, "POST", "/v1/me/chats/"+chat+"/orders/confirm", map[string]any{"button": yabaButton, "client_id": "shop-1"})
	if got["status"] != "confirmed" || got["message"].(map[string]any)["body"] != "Yaba shop" {
		t.Fatalf("pressed: %v", got)
	}
	var place uuid.UUID
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT place_id FROM storefront_orders WHERE reference = $1`, got["reference"]).Scan(&place); err != nil || place.String() != yaba {
		t.Fatalf("went to %s, not Yaba %s (%v)", place, yaba, err)
	}
	if c := confirmOf(); c != nil {
		t.Fatalf("buttons once confirmed: %v", c)
	}
}
