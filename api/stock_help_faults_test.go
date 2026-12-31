package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// The faults found in Stock while the help manual was gone over again
// (docs/help/problems.md), each as it was met.

// belled is how many notifications of a group a client has.
func belled(t *testing.T, w *world, title string, c *client) int {
	t.Helper()
	w.srv.WaitBackground()
	n := 0
	for _, x := range c.must(200, "GET", "/v1/notifications", nil)["notifications"].([]any) {
		if strings.Contains(x.(map[string]any)["title"].(string), title) {
			n++
		}
	}
	return n
}

// The words of stock in chat: a cashier counts with "stock rice 12", a
// thing only used is counted so by anyone, a unit said before "of" is a
// unit, several matches are named, and one thing changed is one.
func TestStockWordsUnderstood(t *testing.T) {
	const on, cash = "+2348010000771", "+2348010000772"
	w, owner := stockFaults(t, "Words Kitchen", on)
	w.bind(t, w.member(t, owner, "kemi@faults.test", "cashier"), cash)
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Fish", "quantity": 30, "unit": "kilo", "material": true}, "Idempotency-Key", "fish")
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Chapman", "quantity": 40, "unit": "glass", "price_kobo": 150000}, "Idempotency-Key", "chap")
	owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Malt 50", "quantity": 5, "price_kobo": 50000}, "Idempotency-Key", "malt50")

	for _, x := range []struct{ who, say, want string }{
		{cash, "stock parfait 44", "Count of 1 item:\n• Parfait: 50 → 44"},
		{on, "stock fish 28", "Count of 1 item:\n• Fish: 30 → 28 kilos"},
		{on, "count malt 4", "More than one item matches *malt*: Malt 33, Malt 50."},
		{on, "lost 1 glass of chapman", "Change *Chapman* by -1 glass (40 glasses → 39 glasses)"},
	} {
		if r := w.say(t, x.who, x.say); !strings.Contains(r, x.want) {
			t.Errorf("%s: %q, want %q", x.say, r, x.want)
		}
		if x.say == "stock parfait 44" {
			if r := w.yes(t, x.who); !strings.Contains(r, "1 item changed.") {
				t.Errorf("one changed: %q", r)
			}
			continue
		}
		w.say(t, x.who, "cancel")
	}
	// What is sold is still the shop's word for whoever runs the shop.
	if r := w.say(t, on, "stock parfait 40"); !strings.Contains(r, "from 44 to 40") {
		t.Errorf("the shop's word: %q", r)
	}
	w.say(t, on, "cancel")
	// Taken off by hand is said to be taken off.
	w.say(t, on, "adjust chapman -2 broken")
	w.yes(t, on)
	if r := w.say(t, on, "how many chapman do I have?"); !strings.Contains(r, "Last: 2 glasses taken off") {
		t.Errorf("last: %q", r)
	}
	// Who did it, by name, on every change.
	ms := owner.must(200, "GET", "/v1/stock/movements", nil)["movements"].([]any)
	for _, m := range ms {
		if m := m.(map[string]any); m["by_name"] == nil || m["by_name"] == "" {
			t.Fatalf("who: %v", m)
		}
	}
}

// Two things of one name cannot be told apart: renaming one to another's
// name is refused, as adding it is.
func TestRenameToATakenName(t *testing.T) {
	_, owner := stockFaults(t, "Twice Kitchen", "+2348010000773")
	id := itemsByName(t, owner.must(200, "GET", "/v1/stock", nil))["Malt 33"]["id"].(string)
	if out := owner.must(409, "PATCH", "/v1/stock/items/"+id, map[string]any{"name": "parfait"}); !strings.Contains(fmt.Sprint(out["error"]), "Another item is named Parfait already") {
		t.Errorf("why: %v", out)
	}
	owner.must(200, "PATCH", "/v1/stock/items/"+id, map[string]any{"name": "MALT 33"}) // its own name
	owner.must(200, "PATCH", "/v1/stock/items/"+id, map[string]any{"name": "Malt can"})
}

// With the Stock part off, stock's words say so, and to whom to turn.
func TestStockWordsWithStockOff(t *testing.T) {
	const on = "+2348010000774"
	w, owner := stockFaults(t, "Off Kitchen", on)
	owner.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"stock": false}, "confirm": true})
	for _, say := range []string{"stock", "add 5 bags of salt", "stock parfait"} {
		if r := w.say(t, on, say); !strings.Contains(r, "The Stock part of Taskiem is off in Off Kitchen") {
			t.Errorf("%s: %q", say, r)
		}
	}
}

// Suppliers in chat: one of the name already is said before the Yes, an
// order shown and not sent is said to stay a draft, and one above the limit
// tells those who may approve it, once, and not who asked.
func TestSupplierOrderWords(t *testing.T) {
	const on = "+2348010000775"
	w, owner := stockFaults(t, "Order Kitchen", on)
	withPurchases(w.world)
	bisi := w.member(t, owner, "bisi@faults.test", "admin")
	kemi := w.member(t, owner, "kemi2@faults.test", "cashier")
	rice := owner.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 3, "unit": "bag", "cost_kobo": 4000000, "reorder_level": 5, "target_level": 20},
		"Idempotency-Key", "rice")["item"].(map[string]any)["id"].(string)
	sup := owner.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote Depot", "phone": "0803 123 4777", "items": []string{rice}})["supplier"].(map[string]any)["id"].(string)

	if r := w.say(t, on, "add supplier dangote depot 0803 123 4778"); !strings.Contains(r, "*Dangote Depot* is already your supplier") {
		t.Errorf("said at once: %q", r)
	}
	// The refusal never shows the other's number.
	if out := owner.must(409, "POST", "/v1/stock/suppliers", map[string]any{"name": "Other", "phone": "0803 123 4777"}); strings.Contains(fmt.Sprint(out), "4777") {
		t.Errorf("a number shown: %v", out)
	}
	if r := w.say(t, on, "order from dangote"); !strings.Contains(r, "Send it to them?") {
		t.Fatalf("order: %q", r)
	}
	if r := w.say(t, on, "cancel"); !strings.Contains(r, "stays a draft in Orders to suppliers") {
		t.Errorf("not sent: %q", r)
	}

	owner.must(200, "PUT", "/v1/stock/settings", map[string]any{"purchase_limit_kobo": 100000})
	id := owner.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup, "lines": []any{map[string]any{"item_id": rice, "quantity": 2}}},
		"Idempotency-Key", "d-1")["purchase"].(map[string]any)["id"].(string)
	owner.must(409, "POST", "/v1/stock/purchases/"+id+"/send", nil)
	owner.must(409, "POST", "/v1/stock/purchases/"+id+"/send", nil)
	if n := belled(t, w.world, "waits for you to approve it", bisi); n != 1 {
		t.Errorf("the other admin told %d times", n)
	}
	if n := belled(t, w.world, "waits for you to approve it", owner); n != 0 {
		t.Errorf("the one who asked told %d times", n)
	}
	if n := belled(t, w.world, "waits for you to approve it", kemi); n != 0 {
		t.Errorf("a cashier told %d times", n)
	}
	bisi.must(200, "POST", "/v1/stock/purchases/"+id+"/send", nil)
}

// A delivery nobody answered in a day: the buyer is told that the count was
// taken, and the seller that nobody said so.
func TestReceiptByItselfTold(t *testing.T) {
	ctx := context.Background()
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	seller, buyer, _, _ := linkedPair(t, w.waWorld)
	letPayLater(t, seller)
	seller.must(200, "POST", "/v1/stock/setup", nil)
	seller.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 100, "unit": "bag", "price_kobo": 4500000}, "Idempotency-Key", "sr")
	buyer.must(200, "POST", "/v1/stock/setup", nil)
	rice := buyer.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 1, "unit": "bag", "cost_kobo": 4500000}, "Idempotency-Key", "r")["item"].(map[string]any)["id"].(string)
	link := buyer.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Dangote", "phone": "0803 123 4801"})["supplier"].(map[string]any)["id"].(string)
	buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": link})
	po := buyer.must(201, "POST", "/v1/stock/purchases", map[string]any{"supplier_id": sup, "lines": []any{map[string]any{"item_id": rice, "quantity": 4}}},
		"Idempotency-Key", "p")["purchase"].(map[string]any)["id"].(string)
	ref := buyer.must(200, "POST", "/v1/stock/purchases/"+po+"/send", map[string]any{"pay": "later"})["purchase"].(map[string]any)["reference"].(string)
	drainLinked(t, w.world)
	if o := seller.must(200, "GET", "/v1/trade-orders/"+ref, nil)["order"].(map[string]any); o["status"] == "received" {
		seller.must(200, "POST", "/v1/trade-orders/"+ref+"/accept", nil)
	}
	drainLinked(t, w.world)
	seller.must(200, "POST", "/v1/trade-orders/"+ref+"/delivered", nil)
	w.srv.WaitBackground()
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE link_orders_due SET due_at = now() WHERE kind = 'receipt' AND object_id = $1`, uuid.MustParse(po)); err != nil {
		t.Fatal(err)
	}
	drainLinked(t, w.world)
	if n := belled(t, w.world, ref+" was counted as received", buyer); n != 1 {
		t.Errorf("the buyer told %d times", n)
	}
	var said bool
	for _, x := range seller.must(200, "GET", "/v1/notifications", nil)["notifications"].([]any) {
		said = said || strings.Contains(fmt.Sprint(x), "did not say what came of order "+ref)
	}
	if !said {
		t.Error("the seller is told that nobody said so")
	}
}
