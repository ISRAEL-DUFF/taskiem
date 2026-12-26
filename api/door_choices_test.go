package api_test

import (
	"context"
	"fmt"
	"testing"

	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/templates"
)

// Choices in an order placed in the Taskiem app (PR 307 review): the
// person's shop lists a product's choices, a line names its picks, and the
// order is priced with them and kept at the price check, a size with its
// product's; a pick the product has not is refused.
func TestDoorOrderWithChoices(t *testing.T) {
	ctx := context.Background()
	w := shopWorld(t)
	withStock(w.world)
	withLinkedOrders(w.world)
	sms := &fakeSMS{}
	w.srv.CodeSMS = sms
	w.srv.LoginBurst = 100
	w.srv.Orders.ChatNotify = w.srv.ChatNotify
	if err := w.env.Registry.Register(sfconn.New(w.srv.Orders)); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Mama's Kitchen", "owner@mamas.test")
	verifyPhone(t, w.world, owner, "phone", "business")
	owner.must(200, "PUT", "/v1/storefront", map[string]any{"slug": "mamas-kitchen", "draft": map[string]any{"name": "Mama's Kitchen", "hours": hoursOpen(true)}})
	owner.must(200, "POST", "/v1/stock/setup", nil)
	jollof := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Jollof rice", "quantity": 50, "unit": "plate", "price_kobo": 450000},
		"Idempotency-Key", "j")["item"].(map[string]any)["id"].(string)
	owner.must(200, "PATCH", "/v1/stock/items/"+jollof, map[string]any{"options": []any{
		map[string]any{"name": "Size", "choices": []any{map[string]any{"name": "Regular"}, map[string]any{"name": "Large", "price_kobo": 100000}}},
		map[string]any{"name": "Extras", "any": true, "most": 2, "choices": []any{
			map[string]any{"name": "Plantain", "price_kobo": 30000}, map[string]any{"name": "Egg", "price_kobo": 20000}, map[string]any{"name": "Chicken", "price_kobo": 80000}}},
	}})
	shirt := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Ankara shirt", "quantity": 0, "unit": "piece", "price_kobo": 650000},
		"Idempotency-Key", "s")["item"].(map[string]any)["id"].(string)
	owner.must(200, "PUT", "/v1/stock/items/"+shirt+"/variants", map[string]any{"choices": []any{
		map[string]any{"name": "Size", "values": []string{"M", "L"}},
	}, "cells": []any{
		map[string]any{"variant": map[string]any{"Size": "M"}, "count": 4},
		map[string]any{"variant": map[string]any{"Size": "L"}, "count": 4},
	}}, "Idempotency-Key", "v")
	owner.must(200, "PATCH", "/v1/stock/items/"+shirt, map[string]any{"options": []any{
		map[string]any{"name": "Print", "any": true, "choices": []any{map[string]any{"name": "A name", "price_kobo": 200000}}}}})
	tpl, _ := templates.Default().Get("storefront-order")
	def, err := tpl.Instantiate(map[string]any{}, "Orders")
	if err != nil {
		t.Fatal(err)
	}
	publishFlow(t, owner, string(def))
	owner.must(200, "PUT", "/v1/storefront/actions/order", map[string]any{"enabled": true, "payment": "none", "pickup_address": "14 Allen Avenue, Ikeja", "options": map[string]any{"pickup": true}})
	owner.must(200, "POST", "/v1/storefront/publish", nil)
	owner.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	biz := tenantIDNamed(t, w.world, "Mama's Kitchen")

	door := &doorShopWorld{waTablesWorld: w, sms: sms, owner: owner, biz: biz}
	tolu, _ := door.personIn(t, "+2348031110078")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": biz})["id"].(string)
	var sizeM string
	for _, x := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/shop", nil)["items"].([]any) {
		it := x.(map[string]any)
		opts, _ := it["options"].([]any)
		switch it["name"] {
		case "Jollof rice":
			if len(opts) != 2 || opts[1].(map[string]any)["most"] != float64(2) {
				t.Fatalf("the shop's choices: %v", it)
			}
		case "Ankara shirt":
			if len(opts) != 1 {
				t.Fatalf("the shirt's choices: %v", it)
			}
			sizeM = it["sizes"].([]any)[0].(map[string]any)["id"].(string)
		}
	}
	n := 0
	order := func(status int, lines ...any) map[string]any {
		t.Helper()
		n++
		return tolu.must(status, "POST", "/v1/me/chats/"+chat+"/orders", map[string]any{"lines": lines, "fulfilment": "pickup"},
			"Idempotency-Key", fmt.Sprintf("c%d", n))
	}
	// Large, with plantain and egg: ₦4,500 + ₦1,000 + ₦300 + ₦200; the
	// shirt in M with a name printed: ₦6,500 + ₦2,000.
	o := order(201,
		map[string]any{"item_id": jollof, "quantity": 1, "options": []any{[]int{1}, []int{0, 1}}, "seen_price_kobo": 600000},
		map[string]any{"item_id": sizeM, "quantity": 1, "options": []any{[]int{}, []int{0}}[1:]},
	)["order"].(map[string]any)
	if o["total_kobo"] != float64(600000+850000) || o["price_notes"] != nil {
		t.Fatalf("priced with its choices: %v", o)
	}
	// Three extras where two are taken, or a choice it has not: refused.
	order(422, map[string]any{"item_id": jollof, "quantity": 1, "options": []any{[]int{0}, []int{0, 1, 2}}})
	order(422, map[string]any{"item_id": jollof, "quantity": 1, "options": []any{[]int{5}}})
	// None given: its first size, no extras.
	if o := order(201, map[string]any{"item_id": jollof, "quantity": 1})["order"].(map[string]any); o["total_kobo"] != float64(450000) {
		t.Fatalf("no choices given: %v", o)
	}

	// Kept at the price check: the lines are the order's, their choices on
	// them.
	if err := w.srv.Orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	so := owner.must(200, "GET", "/v1/storefront/orders/"+o["reference"].(string), nil)["order"].(map[string]any)
	basket := so["basket"].([]any)
	if so["status"] == "price_changed" || len(basket) != 2 || len(basket[0].(map[string]any)["options"].([]any)) != 3 ||
		len(basket[1].(map[string]any)["options"].([]any)) != 1 {
		t.Fatalf("the order at the business: %v", so)
	}

	// Staff's New order: the items carry their choices; a line takes
	// picks, priced in, changed later; the order placed keeps them.
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	thread := door.threadOf(t, personID(t, tolu))
	d := owner.must(201, "POST", "/v1/customer-chats/"+thread+"/orders", nil)
	draft := d["id"].(string)
	for _, x := range owner.must(200, "GET", "/v1/customer-chats/"+thread+"/orders", nil)["items"].([]any) {
		if it := x.(map[string]any); it["id"] == jollof {
			if o, _ := it["options"].([]any); len(o) != 2 {
				t.Fatalf("staff's items with their choices: %v", it)
			}
		}
	}
	put := func(status int, change map[string]any) map[string]any {
		t.Helper()
		change["version"] = d["version"]
		out := owner.must(status, "PUT", "/v1/order-drafts/"+draft, change)
		if status == 200 {
			d = out
		}
		return out
	}
	put(400, map[string]any{"op": "add", "item_id": jollof, "quantity": 2, "options": []any{[]int{0}, []int{0, 1, 2}}})
	put(200, map[string]any{"op": "add", "item_id": jollof, "quantity": 2, "options": []any{[]int{1}, []int{0}}})
	line := d["lines"].([]any)[0].(map[string]any)
	if line["price_kobo"] != float64(580000) || len(line["options"].([]any)) != 2 || d["items_kobo"] != float64(1160000) {
		t.Fatalf("a line with its choices: %v", d)
	}
	put(200, map[string]any{"op": "options", "line": 0, "options": []any{[]int{0}, []int{}}})
	if line := d["lines"].([]any)[0].(map[string]any); line["price_kobo"] != float64(450000) || len(line["options"].([]any)) != 1 {
		t.Fatalf("its choices changed: %v", line)
	}
	put(400, map[string]any{"op": "options", "line": 0, "options": []any{[]int{7}}})
	// None picked on an item with choices: as the shop takes it.
	put(200, map[string]any{"op": "add", "item_id": sizeM, "quantity": 1})
	if line := d["lines"].([]any)[1].(map[string]any); line["price_kobo"] != float64(650000) || line["options"] != nil {
		t.Fatalf("a shirt with no print picked: %v", line)
	}
	put(200, map[string]any{"op": "details", "fulfilment": "pickup", "pay": "later"})
	ref := owner.must(200, "POST", "/v1/order-drafts/"+draft+"/confirm", map[string]any{"version": d["version"]})["order"].(map[string]any)["reference"].(string)
	staff := owner.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any)
	if b := staff["basket"].([]any); len(b) != 2 || b[0].(map[string]any)["options"].([]any)[0].(map[string]any)["choice"] != "Regular" || staff["total_kobo"] != float64(900000+650000) {
		t.Fatalf("the order staff placed: %v", staff)
	}
}
