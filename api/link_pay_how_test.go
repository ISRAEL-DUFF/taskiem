package api_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	linkconn "github.com/israel-duff/taskiem/connectors/link"
)

// The same order gets the same answer however it is placed (docs/spec/
// business-links.md, §16.13, the fifth step).

// draft drafts an order of n packs at ₦2,800 without saying how it is paid.
func (w *payNowWorld) draft(n int) string {
	w.t.Helper()
	return w.buyer.must(201, "POST", "/v1/supplier-prices/"+w.link+"/order", map[string]any{
		"lines": []any{map[string]any{"seller_item_id": w.stocked, "quantity": n, "item_id": w.item}}}, "Idempotency-Key", uuid.NewString())["purchase"].(map[string]any)["id"].(string)
}

// sent sends a drafted order, saying how it is paid or not, and is the
// order as its buyer has it once the seller has it.
func (w *payNowWorld) sent(id string, body any) map[string]any {
	w.t.Helper()
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/send", body)
	drainLinked(w.t, w.world)
	return w.buyers(id)
}

func waysOf(x map[string]any) map[string]any {
	m, _ := x["pay_ways"].(map[string]any)
	if m == nil {
		return map[string]any{}
	}
	return m
}

func (w *payNowWorld) how(id string) string {
	w.t.Helper()
	var how string
	if err := w.env.DB.Admin.QueryRow(w.t.Context(), `SELECT COALESCE(pay, '') FROM purchase_orders WHERE id = $1`, id).Scan(&how); err != nil {
		w.t.Fatal(err)
	}
	return how
}

func TestHowAnOrderIsPaid(t *testing.T) {
	w := newPayNowWorld(t, true)

	// Not let pay later: paid once accepted, said or not.
	id := w.draft(1)
	d := w.buyers(id)
	w.check("the ways, now", waysOf(d)["now"] == true && waysOf(d)["later"] == nil && waysOf(d)["default"] == "now", d["pay_ways"])
	d = w.sent(id, nil)
	w.check("sent, no ways left to choose", d["pay_ways"] == nil && w.how(id) == "now", d)
	id = w.draft(1)
	w.buyer.must(400, "POST", "/v1/stock/purchases/"+id+"/send", map[string]any{"pay": "later"})
	w.buyer.must(400, "POST", "/v1/stock/purchases/"+id+"/send", map[string]any{"pay": "tomorrow"})
	w.check("not sent", w.buyers(id)["status"] == "drafted", w.buyers(id))

	// Let, up to ₦10,000: later while it fits, else now; as said, either.
	w.give(200, map[string]any{"pay_later": true, "credit_limit_kobo": 1000000, "terms_days": 14})
	d = w.buyers(id)
	l, _ := waysOf(d)["later"].(map[string]any)
	w.check("the ways, later", waysOf(d)["default"] == "later" && l["terms_days"] == float64(14) && l["left_kobo"] == float64(1000000), d["pay_ways"])
	w.sent(id, nil)
	w.check("within the limit, later", w.how(id) == "later", w.how(id))
	id = w.draft(4)
	w.check("over it, now", waysOf(w.buyers(id))["default"] == "now", w.buyers(id)["pay_ways"])
	w.sent(id, nil)
	w.check("over it, sent to be paid now", w.how(id) == "now", w.how(id))
	id = w.draft(1)
	w.sent(id, map[string]any{"pay": "now"})
	w.check("as said, now", w.how(id) == "now", w.how(id))
	id = w.draft(4)
	w.sent(id, map[string]any{"pay": "later"})
	w.check("as said, later", w.how(id) == "later", w.how(id))

	// A supplier not on Taskiem is paid as it always was.
	w.buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Bala Depot", "phone": "0803 123 4709"})
	out := w.buyer.must(200, "GET", "/v1/stock/suppliers", nil)
	var bala string
	for _, x := range out["suppliers"].([]any) {
		if m := x.(map[string]any); m["name"] == "Bala Depot" {
			bala = m["id"].(string)
		}
	}
	p := w.buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": bala, "lines": []any{map[string]any{"item_id": w.item, "quantity": 1}}},
		"Idempotency-Key", "bala")["purchase"].(map[string]any)
	w.check("no ways", p["pay_ways"] == nil, p)
	w.buyer.must(400, "POST", "/v1/stock/purchases/"+p["id"].(string)+"/send", map[string]any{"pay": "now"})

	// Money off, and not let: as before, the seller answers it.
	w.give(200, map[string]any{"pay_later": false})
	w.buyer.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"money": false}, "confirm": true})
	id = w.draft(1)
	w.check("no way", waysOf(w.buyers(id))["now"] == false && waysOf(w.buyers(id))["default"] == nil, w.buyers(id))
	x := w.sent(id, nil)
	w.check("waits for the seller", w.how(id) == "" && x["seller_status"] == "received", x)
}

// An order the seller writes is paid as any other: as the buyer confirms it.
func TestWrittenOrderPaidHow(t *testing.T) {
	w := newPayNowWorld(t, true)
	write := func(n int) (id, ref string) {
		t.Helper()
		ref = w.seller.must(201, "POST", "/v1/trade-orders", map[string]any{"link": w.sellerLink(), "lines": []any{map[string]any{"item_id": w.stocked, "quantity": n}}})["order"].(map[string]any)["order_reference"].(string)
		drainLinked(t, w.world)
		for _, x := range w.buyer.must(200, "GET", "/v1/stock/purchases", nil)["purchases"].([]any) {
			if m := x.(map[string]any); m["reference"] == ref {
				return m["id"].(string), ref
			}
		}
		t.Fatal("not at the buyer")
		return "", ""
	}
	confirm := func(status int, id string, more map[string]any) map[string]any {
		t.Helper()
		in := map[string]any{"items": []string{w.item}}
		for k, v := range more {
			in[k] = v
		}
		out := w.buyer.must(status, "POST", "/v1/stock/purchases/"+id+"/confirm-proposed", in)
		drainLinked(t, w.world)
		return out
	}
	// Not let pay later: confirmed, it is to be paid, not on credit.
	id, ref := write(2)
	w.check("its ways", waysOf(w.buyers(id))["default"] == "now", w.buyers(id))
	// Both sides' cards say it is paid as it is confirmed.
	for doc, c := range map[string]*client{"purchase": w.buyer, "order": w.seller} {
		x := w.cards(c, doc)["proposed"]
		pay, _ := x["pay"].(map[string]any)
		w.check(doc+"'s card", pay["how"] == "now" && x["later"] == nil, x)
	}
	confirm(400, id, map[string]any{"pay": "later"})
	confirm(200, id, nil)
	o, p := w.sellers(ref), w.buyers(id)
	w.check("to be paid", o["status"] == "awaiting_payment" && payOf(p)["bill"] != nil, []any{o, p})
	w.fromWallet(id)
	w.check("paid", w.sellers(ref)["status"] == "accepted", w.sellers(ref))
	// Let: later, or now when said.
	w.give(200, map[string]any{"pay_later": true, "no_limit": true, "terms_days": 14})
	id, ref = write(2)
	x := w.cards(w.buyer, "purchase")["proposed"]
	w.check("its card: now, or later", x["pay"] != nil && x["later"] != nil, x)
	confirm(200, id, nil)
	w.check("later", w.sellers(ref)["status"] == "accepted" && w.how(id) == "later", w.sellers(ref))
	id, ref = write(2)
	confirm(200, id, map[string]any{"pay": "now"})
	w.check("now, as said", w.sellers(ref)["status"] == "awaiting_payment", w.sellers(ref))
	// Money off and not let: nobody's credit is taken, the seller answers.
	w.give(200, map[string]any{"pay_later": false})
	w.buyer.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"money": false}, "confirm": true})
	id, ref = write(1)
	confirm(200, id, nil)
	w.check("the seller answers it", w.sellers(ref)["status"] == "received", w.sellers(ref))
}

// The morning's reorder: later where it was given, else paid once the
// supplier accepts; the approval says so, in the chat app and on its card,
// and the card says how each went.
func TestReorderPaidHow(t *testing.T) {
	w := newPayNowWorld(t, true)
	if err := w.env.Registry.Register(linkconn.New(w.srv)); err != nil {
		t.Fatal(err)
	}
	const on = "+2348010000371"
	w.bind(t, w.buyer, on)
	w.say(t, on, "links") // the window is open
	w.give(200, map[string]any{"pay_later": true, "credit_limit_kobo": 5000000, "terms_days": 14})
	wipes := w.seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Wipes", "quantity": 100, "unit": "carton", "price_kobo": 100000}, "Idempotency-Key", "sw")["item"].(map[string]any)["id"].(string)
	list := w.seller.must(200, "GET", "/v1/price-lists", nil)["lists"].([]any)[0].(map[string]any)["id"].(string)
	w.seller.must(200, "PUT", "/v1/price-lists/"+list+"/items", map[string]any{"items": []any{map[string]any{"item_id": w.stocked, "price_kobo": 280000}, map[string]any{"item_id": wipes, "price_kobo": 100000}}})
	own := w.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Wipes", "quantity": 1, "unit": "carton", "reorder_level": 5, "target_level": 11}, "Idempotency-Key", "bw")["item"].(map[string]any)["id"].(string)
	w.buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Tomato paste", "quantity": 0, "unit": "carton", "reorder_level": 2, "target_level": 6}, "Idempotency-Key", "tp")
	w.buyer.must(200, "PUT", "/v1/item-links/"+w.link, map[string]any{"item_id": own, "seller_item_id": wipes})
	drainLinked(t, w.world)
	wf := w.buyer.must(201, "POST", "/v1/templates/reorder-from-linked-suppliers/instantiate", map[string]any{"params": map[string]any{}, "name": "Reorder"})["id"].(string)
	w.buyer.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)

	run := w.buyer.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{}})["run_id"].(string)
	w.env.Drain(t)
	w.tick(t)
	asked := w.graph.Last(t, on).Text
	for _, want := range []string{"*Approve these orders?* ₦10,000", "*Dangote Stores*, ₦10,000", "10 Wipes, carton\nPay later: 14 days, ₦50,000 left", "No supplier for Tomato paste.", "Expires "} {
		w.check("the request says "+want, strings.Contains(asked, want), asked)
	}
	card := func() map[string]any {
		t.Helper()
		for _, m := range w.buyer.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
			if a, _ := m.(map[string]any)["approval"].(map[string]any); a != nil && a["run_id"] == run {
				return a
			}
		}
		t.Fatal("no card")
		return nil
	}
	r := card()["reorder"].(map[string]any)
	first := r["orders"].([]any)[0].(map[string]any)
	w.check("its card", r["when"] == "Every morning" && r["items"] == float64(1) && r["total_kobo"] == float64(1000000) && r["not_listed"] == "Tomato paste" &&
		first["pay"] == "later" && first["terms_days"] == float64(14) && first["left_kobo"] == float64(5000000) && first["status"] == nil, r)
	w.buyer.must(200, "POST", "/v1/approvals/"+run+"/approve", map[string]any{"decision": "approved"})
	w.env.Drain(t)
	drainLinked(t, w.world)
	a := card()
	first = a["reorder"].(map[string]any)["orders"].([]any)[0].(map[string]any)
	w.check("how it went", a["state"] == "approved" && first["status"] == "sent" && first["pay"] == "later" && first["reference"] != nil, a)
	w.seller.must(200, "POST", "/v1/trade-orders/"+first["reference"].(string)+"/accept", nil)
	w.seller.must(200, "POST", "/v1/trade-orders/"+first["reference"].(string)+"/dispatched", nil)
	w.deliver(first["reference"].(string), 10)

	// Stopped: the next is paid once accepted.
	w.give(200, map[string]any{"pay_later": false})
	w.buyer.must(200, "POST", "/v1/stock/purchases/"+w.purchase(first["reference"].(string))+"/all-came", nil)
	w.buyer.must(200, "POST", "/v1/stock/movements", map[string]any{"item_id": own, "reason": "count", "count": 1}, "Idempotency-Key", "c")
	run = w.buyer.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"input": map[string]any{}})["run_id"].(string)
	w.env.Drain(t)
	w.tick(t)
	first = card()["reorder"].(map[string]any)["orders"].([]any)[0].(map[string]any)
	w.check("to be paid now", first["pay"] == "now" && first["terms_days"] == nil, first)
	w.buyer.must(200, "POST", "/v1/approvals/"+run+"/approve", map[string]any{"decision": "approved"})
	w.env.Drain(t)
	drainLinked(t, w.world)
	first = card()["reorder"].(map[string]any)["orders"].([]any)[0].(map[string]any)
	ref := first["reference"].(string)
	w.accept(ref)
	w.check("the business is asked to pay", w.sellers(ref)["status"] == "awaiting_payment" && payOf(w.buyers(w.purchase(ref)))["bill"] != nil, w.sellers(ref))
}

// purchase is the id of the buyer's order of a reference.
func (w *payNowWorld) purchase(ref string) string {
	w.t.Helper()
	var id string
	if err := w.env.DB.Admin.QueryRow(w.t.Context(), `SELECT id::text FROM purchase_orders WHERE tenant_id = $1 AND reference = $2`, w.buyerID, ref).Scan(&id); err != nil {
		w.t.Fatal(err)
	}
	return id
}
