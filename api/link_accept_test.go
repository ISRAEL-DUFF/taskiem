package api_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// byItself turns the seller's main switch on or off.
func (w *payNowWorld) byItself(on bool) {
	w.t.Helper()
	byItself(w.t, w.seller, on)
	w.srv.WaitBackground()
}

// byItself turns a business's main switch on or off.
func byItself(t *testing.T, c *client, on bool) {
	t.Helper()
	place := c.must(200, "GET", "/v1/order-settings", nil)["places"].([]any)[0].(map[string]any)["id"].(string)
	c.must(200, "PUT", "/v1/order-places/"+place, map[string]any{"auto_accept": on})
}

// ownSwitchOn puts a link as it was before one switch did it for every
// business: its own switch on, the business buying on credit, for a week.
func ownSwitchOn(t *testing.T, w *world, seller *client, link string) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), `INSERT INTO trade_settings (tenant_id, link_id, invoice_at, auto_accept, updated_by, pay_later, auto_accept_until)
		VALUES ($1, $2, 'delivered', true, 'system:migration', true, now() + interval '7 days')
		ON CONFLICT (tenant_id, link_id) DO UPDATE SET auto_accept = true, pay_later = true, auto_accept_until = EXCLUDED.auto_accept_until`, tenantOf(t, seller), link); err != nil {
		t.Fatal(err)
	}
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
	_, later := w.notGiven(map[string]any{"pay_later": false})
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

	// A business that pays later: never more than is left either.
	w.byItself(true)
	w.give(200, map[string]any{"pay_later": true, "no_limit": true})
	w.check("the ones that waited", w.sellers(later)["status"] == "received" && waitsOf(w.sellers(later))["why"] == "stock", w.sellers(later))
	_, ref = w.ordered("later", 4, 0)
	w.check("paid later, more than is left", w.sellers(ref)["status"] == "received" && waitsOf(w.sellers(ref))["why"] == "stock", w.sellers(ref))
	_, ref = w.ordered("later", 3, 0)
	w.check("paid later, enough", w.sellers(ref)["status"] == "accepted" && w.shelf() == 0, []any{w.sellers(ref), w.shelf()})
}
