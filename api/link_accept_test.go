package api_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// byItself turns the seller's main switch on or off.
func (w *payNowWorld) byItself(on bool) {
	w.t.Helper()
	place := w.seller.must(200, "GET", "/v1/order-settings", nil)["places"].([]any)[0].(map[string]any)["id"].(string)
	w.seller.must(200, "PUT", "/v1/order-places/"+place, map[string]any{"auto_accept": on})
	w.srv.WaitBackground()
}

// ordered places an order of n packs at a price a pack (0: the seller's).
func (w *payNowWorld) ordered(pay string, n, price int) (id, ref string) {
	w.t.Helper()
	line := map[string]any{"seller_item_id": w.stocked, "quantity": n, "item_id": w.item}
	in := map[string]any{"lines": []any{line}, "pay": pay}
	if price > 0 {
		in["offer"], in["total_kobo"] = true, n*price
	}
	p := w.buyer.must(201, "POST", "/v1/supplier-prices/"+w.link+"/order", in, "Idempotency-Key", uuid.NewString())["purchase"].(map[string]any)
	id = p["id"].(string)
	ref = w.buyer.must(200, "POST", "/v1/stock/purchases/"+id+"/send", nil)["purchase"].(map[string]any)["reference"].(string)
	drainLinked(w.t, w.world)
	return id, ref
}

func waitsOf(x map[string]any) map[string]any {
	m, _ := x["waits"].(map[string]any)
	if m == nil {
		return map[string]any{}
	}
	return m
}

// Accept every order by itself takes a linked business's order to be paid
// now, at the seller's prices, for no more than is left; any other waits
// for the seller, and says why (docs/spec/business-links.md, §16.11).
func TestPayNowOrderAcceptedByItself(t *testing.T) {
	w := newPayNowWorld(t, true)
	// The switch off: it waits, with nothing to say of it. On, it is taken.
	id, ref := w.order("now")
	_, later := w.order("later")
	w.check("waits", w.sellers(ref)["status"] == "received" && w.sellers(ref)["waits"] == nil, w.sellers(ref))
	w.byItself(true)
	drainLinked(t, w.world)
	o, p := w.sellers(ref), w.buyers(id)
	w.check("taken once the switch is on", o["status"] == "awaiting_payment" && p["seller_status"] == "awaiting_payment" && payOf(p)["bill"] != nil, []any{o, p})
	card := w.cards(w.seller, "order")["auto_accepted"]
	w.check("the seller is told", card != nil && payOf(card)["by"] != nil, w.cards(w.seller, "order"))
	w.check("one paid later still waits", w.sellers(later)["status"] == "received" && waitsOf(w.sellers(later))["why"] == "later", w.sellers(later))

	// As it comes: accepted, its bill there, to be paid; marked so.
	id, ref = w.ordered("now", 10, 0)
	o, p = w.sellers(ref), w.buyers(id)
	w.check("accepted by itself", o["status"] == "awaiting_payment" && o["waits"] == nil && payOf(p)["bill"] != nil, []any{o, p})
	w.check("marked", w.count(`SELECT count(*) FROM storefront_orders WHERE tenant_id = $1 AND accepted_by_itself`, w.sellerID) == 2, nil)
	w.check("the stock", w.shelf() == 70, w.shelf())
	w.fromWallet(id)
	w.check("paid", w.sellers(ref)["status"] == "accepted", w.sellers(ref))

	// Another price suggested: it waits.
	_, ref = w.ordered("now", 1, 200000)
	w.check("another price", w.sellers(ref)["status"] == "received" && waitsOf(w.sellers(ref))["why"] == "price", w.sellers(ref))

	// More than is left: it waits, says how many are left, and is taken by
	// itself once there is enough.
	_, ref = w.ordered("now", 71, 0)
	wt := waitsOf(w.sellers(ref))
	w.check("more than is left", w.sellers(ref)["status"] == "received" && wt["why"] == "stock" && wt["left"] == float64(70) && wt["item"] == "Tissue" && wt["unit"] == "pack", w.sellers(ref))
	card = w.cards(w.seller, "order")["ordered"]
	w.check("its slip says why", waitsOf(card)["left"] == float64(70), card)
	w.check("never on the buyer's", w.cards(w.buyer, "purchase")["ordered"]["waits"] == nil, nil)
	list := w.seller.must(200, "GET", "/v1/trade-orders?open=true", nil)
	w.check("in the list", strings.Contains(stringOf(list), `"why":"stock"`) || strings.Contains(stringOf(list), "why:stock"), list)
	w.seller.must(200, "POST", "/v1/stock/movements", map[string]any{"item_id": w.stocked, "reason": "received", "change": 5}, "Idempotency-Key", "in")
	w.exec(`UPDATE link_orders_due SET due_at = now() - interval '1 second' WHERE kind = 'accept'`)
	drainLinked(t, w.world)
	w.check("taken once there is enough", w.sellers(ref)["status"] == "awaiting_payment" && w.shelf() == 4, []any{w.sellers(ref), w.shelf()})
	w.check("off the list", w.count(`SELECT count(*) FROM link_orders_due WHERE kind = 'accept'`) == 0, nil)

	// The switch off again.
	w.byItself(false)
	_, ref = w.ordered("now", 1, 0)
	w.check("off", w.sellers(ref)["status"] == "received" && w.sellers(ref)["waits"] == nil, w.sellers(ref))

	// The business's own setting never takes more than is left either.
	link := w.seller.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	w.seller.must(200, "PUT", "/v1/links/"+link+"/trade", map[string]any{"auto_accept": true})
	_, ref = w.ordered("later", 5, 0)
	w.check("paid later, more than is left", w.sellers(ref)["status"] == "received" && waitsOf(w.sellers(ref))["why"] == "stock", w.sellers(ref))
	_, ref = w.ordered("later", 4, 0)
	w.check("paid later, enough", w.sellers(ref)["status"] == "accepted" && w.shelf() == 0, []any{w.sellers(ref), w.shelf()})
}
