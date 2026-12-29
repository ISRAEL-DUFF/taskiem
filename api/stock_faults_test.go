package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// The faults found while writing the help manual's Stock pages
// (docs/help/problems.md), each as it was met.

func stockFaults(t *testing.T, org, on string) (*waTablesWorld, *client) {
	t.Helper()
	w := shopWorld(t)
	withStock(w.world)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, org, "ada@faults.test")
	w.bind(t, owner, on)
	owner.must(200, "POST", "/v1/stock/setup", nil)
	for name, price := range map[string]int{"Parfait": 250000, "Jollof rice": 350000, "Moi moi": 100000, "Malt 33": 50000} {
		owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": name, "quantity": 50, "price_kobo": price}, "Idempotency-Key", "i-"+strings.ReplaceAll(name, " ", ""))
	}
	return w, owner
}

// A sale on credit with all of it paid is a sale paid; with more than it
// came to, it is said, never dropped.
func TestCreditSalePaidInFull(t *testing.T) {
	const on = "+2348010000191"
	w, owner := stockFaults(t, "Paid Kitchen", on)
	r := w.say(t, on, "sold 1 parfait on credit to Femi Ade, paid 5000 cash")
	if !strings.Contains(r, "₦5,000 is more than the ₦2,500") || strings.Contains(r, "will owe") {
		t.Fatalf("over: %q", r)
	}
	if r := w.yes(t, on); strings.Contains(r, "Recorded") {
		t.Fatalf("recorded anyway: %q", r)
	}
	if r := w.say(t, on, "sold 1 parfait on credit to Femi Ade, paid 2500 cash"); !strings.Contains(r, "Sold 1 Parfait for ₦2,500, in cash?") || strings.Contains(r, "owe") {
		t.Fatalf("in full: %q", r)
	}
	if r := w.yes(t, on); !strings.Contains(r, "Recorded") {
		t.Fatalf("in full, yes: %q", r)
	}
	if r := w.say(t, on, "who owes me"); strings.Contains(r, "Femi") {
		t.Errorf("owes nothing: %q", r)
	}
	if got := owner.must(200, "GET", "/v1/stock/sales", nil)["sales"].([]any); len(got) != 1 || got[0].(map[string]any)["paid_how"] != "cash" {
		t.Errorf("the sale: %v", got)
	}
}

// A sale on credit to a name that is only like a customer's asks which,
// with someone new, before it is written as a debt.
func TestCreditSaleAsksWho(t *testing.T) {
	const on = "+2348010000192"
	w, _ := stockFaults(t, "Which Kitchen", on)
	w.say(t, on, "sold 1 parfait on credit to Lagos Business Hub canteen")
	w.yes(t, on)
	r := w.say(t, on, "sold 3 jollof rice on credit to Bisi Adewale")
	if !strings.Contains(r, "Which Bisi Adewale?") || !strings.Contains(r, "1. Lagos Business Hub canteen") || !strings.Contains(r, "2. Someone new") {
		t.Fatalf("which: %q", r)
	}
	if r := w.say(t, on, "maybe"); !strings.Contains(r, "2") {
		t.Fatalf("not a number: %q", r)
	}
	if r := w.say(t, on, "2"); !strings.Contains(r, "Bisi Adewale will owe ₦10,500 in all.") {
		t.Fatalf("new: %q", r)
	}
	w.yes(t, on)
	if r := w.say(t, on, "who owes me"); !strings.Contains(r, "Bisi Adewale: ₦10,500") || !strings.Contains(r, "canteen: ₦2,500") {
		t.Fatalf("who owes: %q", r)
	}
	w.say(t, on, "sold 1 parfait on credit to Lagos Business")
	if r := w.say(t, on, "1"); !strings.Contains(r, "Lagos Business Hub canteen will owe ₦5,000 in all.") {
		t.Fatalf("the one listed: %q", r)
	}
}

// How it was paid before who it was to, how many after the thing, and the
// day it was of are read as said.
func TestSaleWordsRead(t *testing.T) {
	const on = "+2348010000193"
	w, owner := stockFaults(t, "Words Kitchen", on)
	for in, want := range map[string]string{
		"sold 1 jollof rice 3000 transfer to Musa":    "Sold 1 Jollof rice for ₦3,000, by transfer?",
		"sold 1 beans porridge 3000 transfer to Musa": "for ₦3,000, by transfer?",
		"sold jollof rice 2, moi moi 1":               "Sold 2 Jollof rice, 1 Moi moi for ₦8,000, in cash?",
		"sold jollof rice 2 and moi moi 1 7,500 cash": "Sold 2 Jollof rice, 1 Moi moi for ₦7,500, in cash?",
		"sold malt 33 cash":                           "Sold 1 Malt 33 for ₦500, in cash?",
		"sold parfait 2400":                           "Sold 1 Parfait for ₦2,400, in cash?",
		"sold 2 jollof rice last week 7000 cash":      "Which day was it?",
	} {
		if r := w.say(t, on, in); !strings.Contains(r, want) {
			t.Errorf("%q: %q", in, r)
		}
		w.say(t, on, "no")
	}
	day := time.Now().In(storefront.Lagos).AddDate(0, 0, -1)
	if r := w.say(t, on, "sold 2 jollof rice yesterday 7000 cash"); !strings.Contains(r, "Sold 2 Jollof rice for ₦7,000, in cash?") || !strings.Contains(r, "It goes under "+day.Format("02/01/2006")) {
		t.Fatalf("yesterday: %q", r)
	}
	if r := w.yes(t, on); !strings.Contains(r, "Recorded") {
		t.Fatalf("yesterday, yes: %q", r)
	}
	x := owner.must(200, "GET", "/v1/stock/sales?day="+day.Format(time.DateOnly), nil)["sales"].([]any)[0].(map[string]any)
	at, _ := time.Parse(time.RFC3339, x["sold_at"].(string))
	if at.In(storefront.Lagos).Format(time.DateOnly) != day.Format(time.DateOnly) {
		t.Errorf("sold at %v", x["sold_at"])
	}
	if it := itemsByName(t, owner.must(200, "GET", "/v1/stock", nil))["Jollof rice"]; it["stock"] != float64(48) {
		t.Errorf("stock: %v", it["stock"])
	}
}

// A sale recorded by mistake, typed or on a form, is undone: its stock
// back, its money and its debt gone. One whose money came in, or counted
// since, is refused with what to do.
func TestUndoSale(t *testing.T) {
	const on = "+2348010000194"
	w, owner := stockFaults(t, "Undo Kitchen", on)
	stock := func(name string) float64 {
		t.Helper()
		return itemsByName(t, owner.must(200, "GET", "/v1/stock", nil))[name]["stock"].(float64)
	}
	last := func() map[string]any {
		t.Helper()
		return owner.must(200, "GET", "/v1/stock/sales", nil)["sales"].([]any)[0].(map[string]any)
	}
	undo := func(x map[string]any) string { return "/v1/stock/sales/" + x["id"].(string) + "/undo" }

	w.say(t, on, "sold 20 jollof rice 70000 cash")
	w.yes(t, on)
	x := last()
	entry := x["entry_id"].(string)
	addMember(t, w.world, owner, "viv", "viewer").must(403, "POST", undo(x), nil)
	if got := owner.must(200, "POST", undo(x), nil)["sale"].(map[string]any); got["undone_at"] == nil {
		t.Fatalf("undone: %v", got)
	}
	if stock("Jollof rice") != 50 {
		t.Errorf("stock: %v", stock("Jollof rice"))
	}
	if d := owner.must(200, "GET", "/v1/stock/sales", nil); d["total_kobo"] != float64(0) || len(d["sales"].([]any)) != 0 {
		t.Errorf("the day: %v", d)
	}
	if s := owner.must(200, "GET", "/v1/money/entries/"+entry, nil)["entry"].(map[string]any)["status"]; s != "reversed" {
		t.Errorf("its cash: %v", s)
	}
	if got := owner.must(409, "POST", undo(x), nil); !strings.Contains(got["error"].(string), "undone already") {
		t.Errorf("twice: %v", got)
	}

	// On credit: its debt goes, and only who manages money may.
	w.say(t, on, "sold 2 parfait on credit to Femi Ade")
	w.yes(t, on)
	x = last()
	if got := addMember(t, w.world, owner, "cash", "cashier").must(403, "POST", undo(x), nil); got["error"] == nil {
		t.Errorf("a cashier: %v", got)
	}
	owner.must(200, "POST", undo(x), nil)
	if r := w.say(t, on, "who owes me"); strings.Contains(r, "Femi") {
		t.Errorf("still owes: %q", r)
	}

	// Counted since: the count has it already.
	parfait := itemsByName(t, owner.must(200, "GET", "/v1/stock", nil))["Parfait"]["id"].(string)
	x = owner.must(201, "POST", "/v1/stock/sales", map[string]any{"lines": []any{map[string]any{"item_id": parfait, "quantity": 1}}, "paid_how": "cash"}, "Idempotency-Key", "c1")["sale"].(map[string]any)
	owner.must(200, "POST", "/v1/stock/movements", map[string]any{"item_id": parfait, "reason": "count", "count": 40}, "Idempotency-Key", "c2")
	if got := owner.must(409, "POST", undo(x), nil); !strings.Contains(got["error"].(string), "Parfait was counted after this sale") {
		t.Errorf("counted since: %v", got)
	}
}

// receiveAll records all of an order as come.
func receiveAll(c *client, po map[string]any, key string) {
	c.t.Helper()
	var lines []any
	for _, l := range po["lines"].([]any) {
		lines = append(lines, map[string]any{"item_id": l.(map[string]any)["item_id"], "quantity": l.(map[string]any)["quantity"]})
	}
	c.must(200, "POST", "/v1/stock/purchases/"+po["id"].(string)+"/receive", map[string]any{"lines": lines}, "Idempotency-Key", key)
}

// A payment to a supplier recorded by mistake is taken out whole, every
// label's part of it, and the order owes it again.
func TestTakeOutSupplierPayment(t *testing.T) {
	const on = "+2348010000195"
	w, owner := stockFaults(t, "Payback Kitchen", on)
	withPurchases(w.world)
	sup := owner.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Mile 12", "phone": "0803 123 4777"})["supplier"].(map[string]any)["id"].(string)
	label := func(name string) any {
		return owner.must(201, "POST", "/v1/money/labels", map[string]any{"name": name})["id"]
	}
	po := owner.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup, "lines": []any{
		map[string]any{"item": "Rice", "quantity": 2, "cost_kobo": 1000000, "treatment": "record", "label_id": label("Food stuff")},
		map[string]any{"item": "Gas", "quantity": 1, "cost_kobo": 1000000, "treatment": "record", "label_id": label("Fuel")}}}, "Idempotency-Key", "d1")["purchase"].(map[string]any)
	path := "/v1/stock/purchases/" + po["id"].(string)
	owner.must(200, "POST", path+"/send", nil)
	receiveAll(owner, po, "r1")
	owner.must(200, "POST", path+"/pay", map[string]any{"amount_kobo": 3000000, "paid_how": "cash"}, "Idempotency-Key", "p1")
	owed := func() any { return owner.must(200, "GET", path, nil)["purchase"].(map[string]any)["owed_kobo"] }
	if owed() != float64(0) {
		t.Fatalf("paid: %v", owed())
	}
	var parts []string
	for _, x := range owner.must(200, "GET", "/v1/money/entries?kind=expense", nil)["entries"].([]any) {
		parts = append(parts, x.(map[string]any)["id"].(string))
	}
	if len(parts) != 2 {
		t.Fatalf("one expense a label: %v", parts)
	}
	page := owner.must(200, "GET", "/v1/money/entries/"+parts[0], nil)
	if p, _ := page["purchase"].(map[string]any); page["removable"] != true || p == nil || p["reference"] != po["reference"] || p["amount_kobo"] != float64(3000000) {
		t.Fatalf("its page: %v %v", page["removable"], page["purchase"])
	}
	owner.must(200, "POST", "/v1/money/entries/"+parts[0]+"/remove", nil)
	if owed() != float64(3000000) {
		t.Errorf("owed again: %v", owed())
	}
	for _, id := range parts {
		if page := owner.must(200, "GET", "/v1/money/entries/"+id, nil); page["entry"].(map[string]any)["status"] != "reversed" || page["removable"] == true {
			t.Errorf("taken out: %v", page)
		}
	}
	owner.must(409, "POST", "/v1/money/entries/"+parts[1]+"/remove", nil)
	owner.must(200, "POST", path+"/pay", map[string]any{"amount_kobo": 2500000, "paid_how": "transfer"}, "Idempotency-Key", "p2")
	if owed() != float64(500000) {
		t.Errorf("the right one: %v", owed())
	}
}

// Something sent to a supplier by text when the month's texts are used up is
// said not to have gone, and an item ordered with no cost price takes one:
// what is owed follows it.
func TestOrderNotToldAndUnpriced(t *testing.T) {
	const on = "+2348010000196"
	w, owner := stockFaults(t, "Quiet Kitchen", on)
	p := withPurchases(w.world)
	sup := owner.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Mile 12", "phone": "0803 123 4778"})["supplier"].(map[string]any)["id"].(string)
	order := func(key string, cost int) (map[string]any, string) {
		t.Helper()
		x := owner.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup, "lines": []any{
			map[string]any{"item": "Pepper", "quantity": 4, "cost_kobo": cost}}}, "Idempotency-Key", key)["purchase"].(map[string]any)
		return x, "/v1/stock/purchases/" + x["id"].(string)
	}
	purchase := func(r map[string]any) map[string]any { return r["purchase"].(map[string]any) }
	bare, path := order("n1", 0)
	if x := purchase(owner.must(200, "POST", path+"/send", nil)); x["not_told"] != nil {
		t.Errorf("told by text: %v", x)
	}
	receiveAll(owner, bare, "nr1")
	price := func(path string, kobo int) map[string]any {
		return map[string]any{"path": path + "/lines/0/price", "body": map[string]any{"cost_kobo": kobo}}
	}
	put := func(st int, x map[string]any) map[string]any {
		t.Helper()
		return owner.must(st, "PUT", x["path"].(string), x["body"])
	}
	put(400, price(path, 0))
	addMember(t, w.world, owner, "tolu", "cashier").must(403, "PUT", path+"/lines/0/price", map[string]any{"cost_kobo": 500000})
	if x := purchase(put(200, price(path, 500000))); x["total_kobo"] != float64(2000000) || x["owed_kobo"] != float64(2000000) {
		t.Fatalf("owed once priced: %v", x)
	}
	if got := put(400, price(path, 600000)); !strings.Contains(got["error"].(string), "went out with Pepper at ₦5,000 each") {
		t.Errorf("priced already: %v", got)
	}
	owner.must(200, "POST", path+"/pay", map[string]any{"amount_kobo": 2000000, "paid_how": "cash"}, "Idempotency-Key", "np1")

	// The month's texts used up.
	hash := bytes.Repeat([]byte{8}, 32)
	p.Messages = &sender.Queue{Vault: w.env.Vault, HashKey: hash, Allowance: func(context.Context, uuid.UUID) (int64, error) { return 1, nil }}
	x, path := order("n2", 100000)
	if got := purchase(owner.must(200, "POST", path+"/send", nil)); got["status"] != "sent" || got["not_told"] != true {
		t.Fatalf("not told: %v", got)
	}
	if got := purchase(owner.must(200, "POST", path+"/confirm", nil)); got["not_told"] != nil {
		t.Errorf("confirmed: %v", got)
	}
	y, _ := order("n3", 100000)
	if r := w.say(t, on, "send "+y["reference"].(string)); !strings.Contains(r, "not told") || strings.Contains(r, "Sent "+y["reference"].(string)) {
		t.Errorf("in chat: %q (%v)", r, x["reference"])
	}
	if got := owner.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Ladi Oils", "phone": "0803 555 0191"})["supplier"].(map[string]any); got["invited_at"] != nil || got["reached"] != "sms" {
		t.Errorf("a supplier added with no texts left: %v", got)
	}
	w.say(t, on, "add supplier Garba Grains 0803 555 0192")
	if r := w.say(t, on, "yes"); !strings.Contains(r, "*not sent*") {
		t.Errorf("a supplier added in chat with no texts left: %q", r)
	}
	p.Now = func() time.Time { return time.Now().Add(time.Hour) } // long enough after the first
	if got := owner.must(400, "POST", "/v1/stock/suppliers/"+sup+"/invite", nil); !strings.Contains(got["error"].(string), "was not sent") {
		t.Errorf("the link: %v", got)
	}
}

// What things sell for, and what shows, are for who manages the storefront,
// as in chat; a product added with no price shows once it has one, and a
// hidden one stays hidden when its price changes.
func TestPricesAreTheOwners(t *testing.T) {
	const on = "+2348010000197"
	w, owner := stockFaults(t, "Prices Kitchen", on)
	cashier := addMember(t, w.world, owner, "tolu", "cashier")
	item := func(name string) map[string]any {
		t.Helper()
		return itemsByName(t, owner.must(200, "GET", "/v1/stock", nil))[name]
	}
	parfait := "/v1/stock/items/" + item("Parfait")["id"].(string)
	for _, body := range []map[string]any{{"price_kobo": 100}, {"available": false}, {"options": []any{map[string]any{"name": "Cup", "choices": []any{map[string]any{"name": "Large", "price_kobo": 100}}}}}} {
		if got := cashier.must(403, "PATCH", parfait, body); !strings.Contains(got["error"].(string), "what things sell for") {
			t.Errorf("a cashier's %v: %v", body, got)
		}
	}
	cashier.must(200, "PATCH", parfait, map[string]any{"price_kobo": 250000, "available": true, "unit": "cup"}) // nothing new but the unit
	sizes := func(price any) map[string]any {
		c := map[string]any{"variant": map[string]any{"Size": "Big"}, "count": 3}
		if price != nil {
			c["price_kobo"] = price
		}
		return map[string]any{"choices": []any{map[string]any{"name": "Size", "values": []string{"Big"}}}, "cells": []any{c}}
	}
	cashier.must(403, "PUT", parfait+"/variants", sizes(100), "Idempotency-Key", "z1")
	cashier.must(200, "PUT", parfait+"/variants", sizes(nil), "Idempotency-Key", "z2")

	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Zobo", "quantity": 5}, "Idempotency-Key", "zobo")
	if item("Zobo")["available"] != false {
		t.Fatalf("no price, not shown: %v", item("Zobo"))
	}
	owner.must(200, "PATCH", "/v1/stock/items/"+item("Zobo")["id"].(string), map[string]any{"price_kobo": 60000})
	if x := item("Zobo"); x["available"] != true || x["price_kobo"] != float64(60000) {
		t.Errorf("priced: %v", x)
	}
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Kunu", "quantity": 5}, "Idempotency-Key", "kunu")
	w.say(t, on, "price Kunu 700")
	w.yes(t, on)
	if x := item("Kunu"); x["available"] != true || x["price_kobo"] != float64(70000) {
		t.Errorf("priced in chat: %v", x)
	}
	malt := "/v1/stock/items/" + item("Malt 33")["id"].(string)
	owner.must(200, "PATCH", malt, map[string]any{"available": false})
	owner.must(200, "PATCH", malt, map[string]any{"price_kobo": 80000})
	if item("Malt 33")["available"] != false {
		t.Errorf("hidden stays hidden: %v", item("Malt 33"))
	}
}

// No longer sold in sizes, a product counts what was left of them, so its
// page never offers more than there is.
func TestStopSizesKeepsTheCount(t *testing.T) {
	_, owner := stockFaults(t, "Sizes Kitchen", "+2348010000198")
	stockOf := func(name string) map[string]any {
		t.Helper()
		return itemsByName(t, owner.must(200, "GET", "/v1/stock", nil))[name]
	}
	id := stockOf("Moi moi")["id"].(string)
	path := "/v1/stock/items/" + id + "/variants"
	cell := func(v string, n int) any { return map[string]any{"variant": map[string]any{"Size": v}, "count": n} }
	owner.must(200, "PUT", path, map[string]any{"choices": []any{map[string]any{"name": "Size", "values": []string{"Small", "Big"}}},
		"cells": []any{cell("Small", 20), cell("Big", 12)}}, "Idempotency-Key", "s1")
	for i := 0; i < 2; i++ { // sent again, it answers the same
		owner.must(200, "PUT", path, map[string]any{"choices": []any{}, "cells": []any{}}, "Idempotency-Key", "s2")
		if x := stockOf("Moi moi"); x["stock"] != float64(32) || x["available"] != true {
			t.Fatalf("counted together: %v", x)
		}
	}
}

// Taken off the shop, or out of the catalogue, a product is off the price
// lists linked businesses order from until it shows again; and a price kept
// for some days still ends once Their prices is saved. An order for two
// things typed in Taskiem's chat is an order, never a message.
func TestPriceListFollowsTheShop(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, sellerID, _ := linkedPair(t, w.waWorld)
	buyer.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	seller.must(200, "POST", "/v1/stock/setup", nil)
	buyer.must(200, "POST", "/v1/stock/setup", nil)
	id := map[string]string{}
	var items []any
	for name, kobo := range map[string]int{"Jasmine rice": 4500000, "Brown rice": 3500000, "Garri": 1500000} {
		id[name] = seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": name, "quantity": 50, "unit": "bag", "price_kobo": kobo},
			"Idempotency-Key", "i-"+strings.ReplaceAll(name, " ", ""))["item"].(map[string]any)["id"].(string)
		items = append(items, map[string]any{"item_id": id[name], "price_kobo": kobo - 100000})
	}
	link := seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	list := seller.must(201, "POST", "/v1/price-lists", map[string]any{"name": "Trade prices"})["list"].(map[string]any)["id"].(string)
	seller.must(200, "PUT", "/v1/price-lists/"+list+"/items", map[string]any{"items": items})
	seller.must(200, "PUT", "/v1/price-lists/"+list+"/links", map[string]any{"links": []string{link}})
	offered := func() map[string]float64 {
		t.Helper()
		out := map[string]float64{}
		for _, s := range buyer.must(200, "GET", "/v1/supplier-prices", nil)["suppliers"].([]any) {
			for _, x := range s.(map[string]any)["items"].([]any) {
				out[x.(map[string]any)["name"].(string)] = x.(map[string]any)["price_kobo"].(float64)
			}
		}
		return out
	}
	if o := offered(); len(o) != 3 {
		t.Fatalf("all offered: %v", o)
	}
	garri := "/v1/stock/items/" + id["Garri"]
	seller.must(200, "PATCH", garri, map[string]any{"available": false})
	if o := offered(); len(o) != 2 || o["Garri"] != 0 {
		t.Fatalf("hidden: %v", o)
	}
	for _, x := range seller.must(200, "GET", "/v1/price-lists", nil)["lists"].([]any)[0].(map[string]any)["items"].([]any) {
		if m := x.(map[string]any); (m["hidden"] == true) != (m["name"] == "Garri") {
			t.Errorf("the seller's list says so: %v", m)
		}
	}
	seller.must(200, "PATCH", garri, map[string]any{"available": true})
	if o := offered(); o["Garri"] != 1400000 {
		t.Fatalf("back: %v", o)
	}

	// A price kept for some days, and Their prices saved over it.
	if err := db.InTenantTx(context.Background(), w.env.DB.App, []uuid.UUID{uuid.MustParse(sellerID)}, func(tx pgx.Tx) error {
		return links.KeepPricesTx(context.Background(), tx, uuid.MustParse(sellerID), uuid.MustParse(link), map[string]int64{id["Garri"]: 1200000}, time.Now().Add(7*24*time.Hour), "user:ada")
	}); err != nil {
		t.Fatal(err)
	}
	kept := func() any {
		t.Helper()
		for _, x := range seller.must(200, "GET", "/v1/link-prices/"+link, nil)["items"].([]any) {
			if m := x.(map[string]any); m["item_id"] == id["Garri"] {
				return m["kept_until"]
			}
		}
		return nil
	}
	if kept() == nil {
		t.Fatal("kept until, not said")
	}
	seller.must(200, "PUT", "/v1/link-prices/"+link, map[string]any{"prices": map[string]any{id["Garri"]: 1200000, id["Brown rice"]: 3000000}})
	if kept() == nil {
		t.Error("saved with the rest, it no longer ends")
	}
	seller.must(200, "PUT", "/v1/link-prices/"+link, map[string]any{"prices": map[string]any{id["Garri"]: 1100000}})
	if kept() != nil {
		t.Error("a new price stands until it is changed")
	}

	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote", "phone": "0803 123 4602"})["supplier"].(map[string]any)["id"].(string)
	buyerLink := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": buyerLink})
	before := len(buyer.must(200, "GET", "/v1/link-chats/"+buyerLink+"/messages", nil)["messages"].([]any))
	for _, text := range []string{"order 10 jasmine rice and 5 brown rice from Dangote", "order 10 jasmine rice, 5 brown rice from Dangote"} {
		// What it does not know yet it asks of each; one answered before is
		// remembered.
		r := taskiemSays(t, buyer, text)
		for range 4 {
			switch {
			case strings.Contains(r, "how should we treat it?"):
				r = taskiemSays(t, buyer, "just record it")
			case strings.HasPrefix(r, "Label for"):
				r = taskiemSays(t, buyer, "no label")
			}
		}
		if !strings.Contains(r, "10 bags Jasmine rice, 5 bags Brown rice, ₦610,000") {
			t.Errorf("%s: %q", text, r)
		}
		taskiemSays(t, buyer, "cancel")
	}
	if after := len(buyer.must(200, "GET", "/v1/link-chats/"+buyerLink+"/messages", nil)["messages"].([]any)); after != before {
		t.Errorf("sent as a message: %d, was %d", after, before)
	}
}
