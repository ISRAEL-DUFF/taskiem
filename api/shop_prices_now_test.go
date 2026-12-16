package api_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/templates"
)

// A price change reaches the shop and the order at once (docs/spec/
// storefronts.md, "Prices at once"): a price changed on the Products page
// is in the person's shop and their order at once, a product's sizes
// following it; an order sent at a price the app showed is charged that
// price when it was the item's within the last two hours, else the price
// now with a note, and a lower price now always wins; a refresh that
// cannot reach the shop tells the owner.
func TestPriceReachesShopAndOrderAtOnce(t *testing.T) {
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
	shirt := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Ankara shirt", "quantity": 0, "unit": "piece", "price_kobo": 650000},
		"Idempotency-Key", "s")["item"].(map[string]any)["id"].(string)
	owner.must(200, "PUT", "/v1/stock/items/"+shirt+"/variants", map[string]any{"choices": []any{
		map[string]any{"name": "Size", "values": []string{"M", "L"}},
	}, "cells": []any{
		map[string]any{"variant": map[string]any{"Size": "M"}},
		map[string]any{"variant": map[string]any{"Size": "L"}},
	}}, "Idempotency-Key", "v")
	tpl, _ := templates.Default().Get("storefront-order")
	def, err := tpl.Instantiate(map[string]any{}, "Orders")
	if err != nil {
		t.Fatal(err)
	}
	publishFlow(t, owner, string(def))
	owner.must(200, "PUT", "/v1/storefront/actions/order", map[string]any{"enabled": true, "payment": "none", "options": map[string]any{"pickup": true}})
	owner.must(200, "POST", "/v1/storefront/publish", nil)
	owner.must(200, "POST", "/v1/storefront/catalogue/refresh", nil)
	biz := tenantIDNamed(t, w.world, "Mama's Kitchen")

	door := &doorShopWorld{waTablesWorld: w, sms: sms, owner: owner, biz: biz}
	tolu, _ := door.personIn(t, "+2348031110077")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": biz})["id"].(string)
	// shop is the person's shop: each item's price, and each size's.
	shop := func() (map[string]float64, map[string]string) {
		t.Helper()
		prices, ids := map[string]float64{}, map[string]string{}
		for _, x := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/shop", nil)["items"].([]any) {
			it := x.(map[string]any)
			name := it["name"].(string)
			ids[name] = it["id"].(string)
			if p, ok := it["price_kobo"].(float64); ok {
				prices[name] = p
			}
			sizes, _ := it["sizes"].([]any)
			for _, z := range sizes {
				zm := z.(map[string]any)
				label := fmt.Sprint(zm["variant"].(map[string]any)["Size"])
				ids[name+" "+label] = zm["id"].(string)
				if p, ok := zm["price_kobo"].(float64); ok {
					prices[name+" "+label] = p
				} else {
					prices[name+" "+label] = prices[name]
				}
			}
		}
		return prices, ids
	}
	before, ids := shop()
	if before["Jollof rice"] != 450000 || before["Ankara shirt M"] != 650000 {
		t.Fatalf("the shop before: %v (%v)", before, tolu.must(200, "GET", "/v1/me/chats/"+chat+"/shop", nil))
	}

	// Changed on the Products page: in the shop at once, its sizes too.
	if out := owner.must(200, "PATCH", "/v1/stock/items/"+jollof, map[string]any{"price_kobo": 500000}); out["shop_note"] != nil {
		t.Fatalf("a refresh that worked tells the owner nothing: %v", out)
	}
	owner.must(200, "PATCH", "/v1/stock/items/"+shirt, map[string]any{"price_kobo": 700000})
	now, _ := shop()
	if now["Jollof rice"] != 500000 || now["Ankara shirt M"] != 700000 || now["Ankara shirt L"] != 700000 {
		t.Fatalf("the shop after the change: %v", now)
	}

	n := 0
	order := func(item string, seen any) map[string]any {
		t.Helper()
		n++
		line := map[string]any{"item_id": ids[item], "quantity": 1}
		if seen != nil {
			line["seen_price_kobo"] = seen
		}
		return tolu.must(201, "POST", "/v1/me/chats/"+chat+"/orders", map[string]any{"lines": []any{line}, "fulfilment": "pickup"},
			"Idempotency-Key", fmt.Sprintf("o%d", n))["order"].(map[string]any)
	}
	// At the new price, with no price shown.
	if o := order("Jollof rice", nil); o["total_kobo"] != float64(500000) || o["price_notes"] != nil {
		t.Fatalf("an order after the change: %v", o)
	}

	// The history: Jollof was ₦4,500 until 30 minutes ago.
	setAt := func(item string, kobo int64, ago time.Duration) {
		t.Helper()
		tag, err := w.env.DB.Admin.Exec(ctx, `UPDATE product_price_history SET set_at = now() - $4 * interval '1 second'
			WHERE tenant_id = $1 AND item_id = $2 AND price_kobo = $3`, biz, item, kobo, int64(ago/time.Second))
		if err != nil || tag.RowsAffected() == 0 {
			t.Fatalf("the price history of %s at %d: %v", item, kobo, err)
		}
	}
	setAt(ids["Jollof rice"], 450000, 5*time.Hour)
	setAt(ids["Jollof rice"], 500000, 30*time.Minute)
	if o := order("Jollof rice", 450000); o["total_kobo"] != float64(450000) || o["price_notes"] != nil {
		t.Fatalf("a price shown 30 minutes ago: %v", o)
	}
	// Until 3 hours ago: the price now, with a note.
	setAt(ids["Jollof rice"], 500000, 3*time.Hour)
	o := order("Jollof rice", 450000)
	if notes, _ := o["price_notes"].([]any); o["total_kobo"] != float64(500000) || len(notes) != 1 || notes[0] != "Jollof rice is now ₦5,000" {
		t.Fatalf("a price shown 3 hours ago: %v", o)
	}
	// A price it never had: the price now.
	if o := order("Jollof rice", 1000); o["total_kobo"] != float64(500000) || o["price_notes"] == nil {
		t.Fatalf("a price it never had: %v", o)
	}
	// A lower price now always wins.
	if o := order("Jollof rice", 900000); o["total_kobo"] != float64(500000) {
		t.Fatalf("a lower price now: %v", o)
	}
	// The order's note says what changed, for the business.
	if err := w.srv.Orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}

	// The shop's copy cannot be refreshed: the owner is told the shop
	// still shows the old price.
	w.srv.FailShopRefresh(true)
	out := owner.must(200, "PATCH", "/v1/stock/items/"+jollof, map[string]any{"price_kobo": 520000})
	if out["shop_note"] != "Saved, but your shop still shows the old price. It will update within 15 minutes." {
		t.Fatalf("a refresh that failed: %v", out)
	}
	w.srv.FailShopRefresh(false)
	if now, _ := shop(); now["Jollof rice"] != 500000 {
		t.Fatalf("the shop's copy, not refreshed: %v", now)
	}
}
