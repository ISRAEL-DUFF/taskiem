package api_test

import (
	"strings"
	"testing"
)

// saysAll is Taskiem's answer to words, holding each of want.
func saysAll(t *testing.T, c *client, text string, want ...string) string {
	t.Helper()
	got := taskiemSays(t, c, text)
	for _, x := range want {
		if !strings.Contains(got, x) {
			t.Fatalf("%q: %q lacks %q", text, got, x)
		}
	}
	return got
}

// The words the founder gives a Smarto (24 December 2026), in the chat
// with no model connected: a recharge with the person said first and an
// invoice said as people say it. Each takes the Smarto's own part, and
// nothing is done before Yes.
func TestSmartoRechargeAndInvoiceWords(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withLinkedOrders(w.world)
	buyer := w.tenant(t, "Bisi's Bakes", "b@smartowords.test")
	buyer.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "ade", "title": "Ade",
		"details": map[string]any{"phone": "08031234567", "email": "ade@people.example"}})
	say := func(text string, want ...string) string { t.Helper(); return saysAll(t, buyer, text, want...) }

	// Airtime, his own number, masked.
	if r := say("recharge @ade N500 MTN airtime", "₦500 airtime to @ade: MTN", "4567"); strings.Contains(r, "08031234567") {
		t.Fatalf("in full: %q", r)
	}

	// An invoice, to his own email, for Yes.
	for _, x := range []string{"Send an 50k invoice to @ade for cleaning services rendered", "send @ade a 50k invoice for cleaning services rendered", "create an invoice of 50k to @ade for cleaning services rendered"} {
		say(x, "Ade", "₦50,000", "cleaning services rendered", "@people.example")
		if n := len(buyer.must(200, "GET", "/v1/invoices", nil)["invoices"].([]any)); n != 0 {
			t.Fatalf("%q: %d invoices before Yes", x, n)
		}
		say("no")
	}

	// A payment stays a payment.
	if r := say("send 20k to @ade for groceries"); strings.Contains(r, "invoice") || strings.Contains(r, "airtime") {
		t.Fatalf("a payment: %q", r)
	}
}

// "deliver 2 bags of rice to @ade", no supplier said: the linked supplier
// whose shared prices have it, asked when two do; his address, asked when
// he has two; nothing sent before Yes.
func TestSmartoDeliverWords(t *testing.T) {
	w := shopWorld(t)
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	buyer := w.tenant(t, "Bisi's Bakes", "b@smartowords.test")
	buyer.must(200, "POST", "/v1/stock/setup", nil)
	// A seller linked as the buyer's supplier, its price list shared.
	seller := func(name, email, item string, price int) *client {
		t.Helper()
		x := w.tenant(t, name, email)
		x.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
		buyer.must(201, "POST", "/v1/links", map[string]any{"business": tenantOf(t, x), "role": "supplier"})
		l := x.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
		x.must(200, "POST", "/v1/links/"+l+"/accept", nil)
		w.srv.WaitBackground()
		x.must(200, "POST", "/v1/stock/setup", nil)
		id := x.must(201, "POST", "/v1/stock/items", map[string]any{"name": item, "quantity": 500, "unit": "bag", "price_kobo": price},
			"Idempotency-Key", "s-"+email[:1])["item"].(map[string]any)["id"].(string)
		list := x.must(201, "POST", "/v1/price-lists", map[string]any{"name": "Trade"})["list"].(map[string]any)["id"].(string)
		x.must(200, "PUT", "/v1/price-lists/"+list+"/items", map[string]any{"items": []any{map[string]any{"item_id": id, "price_kobo": price}}})
		x.must(200, "PUT", "/v1/price-lists/"+list+"/links", map[string]any{"links": []string{l}})
		sup := buyer.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": name, "phone": "0803 123 46" + string(email[0]%10+48) + "0"})["supplier"].(map[string]any)["id"].(string)
		for _, y := range buyer.must(200, "GET", "/v1/links", nil)["links"].([]any) {
			if y := y.(map[string]any); y["name"] == name {
				buyer.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": y["id"]})
			}
		}
		return x
	}
	nkechi := seller("Mama Nkechi Foods", "n@smartowords.test", "Big Bull Rice", 7200000)
	buyer.must(201, "POST", "/v1/saved", map[string]any{"kind": "person", "name": "ade", "title": "Ade",
		"details": map[string]any{"phone": "08031234567", "email": "ade@people.example", "address": "12 Allen Avenue, Ikeja"}})
	buyer.must(201, "POST", "/v1/saved/group", map[string]any{"name": "ade", "saved": map[string]any{"kind": "place", "title": "Ade's shop",
		"details": map[string]any{"line": "3 Market Road", "area": "Oshodi"}}})
	say := func(text string, want ...string) string { t.Helper(); return saysAll(t, buyer, text, want...) }
	orders := func() int { return len(nkechi.must(200, "GET", "/v1/trade-orders", nil)["orders"].([]any)) }

	// Delivery: the one supplier who sells it, his address asked of two,
	// read back, and nothing sent before Yes.
	say("deliver 2 bags of rice to @ade", "Which address for @ade?")
	r := say("2")
	if strings.Contains(r, "how should we treat it?") {
		r = say("just record it")
		if strings.Contains(r, "Label for") {
			r = say("1")
		}
	}
	for _, x := range []string{"Mama Nkechi Foods", "₦144,000", "3 Market Road, Oshodi"} {
		if !strings.Contains(r, x) {
			t.Fatalf("read back: %q lacks %q", r, x)
		}
	}
	if n := orders(); n != 0 {
		t.Fatalf("%d orders before Yes", n)
	}
	say("yes", "Mama Nkechi Foods")
	drainLinked(t, w.world)
	if n := orders(); n != 1 {
		t.Fatalf("%d orders after Yes", n)
	}

	// Two who sell it: which, by number, with what each costs.
	seller("Alhaji Grains", "g@smartowords.test", "Big Bull Rice", 7000000)
	r = say("Delivery two 2 bags of Big Bull Rice to @ade", "Who should it come from?", "Mama Nkechi Foods: ₦144,000", "Alhaji Grains: ₦140,000")
	n := "1"
	if strings.Contains(r, "2. Alhaji Grains") {
		n = "2"
	}
	say(n, "Which address for @ade?")
	if r = say("1"); !strings.Contains(r, "Alhaji Grains") {
		t.Fatalf("the one picked: %q", r)
	}
	say("cancel")
	// Said by name, no asking; and any other message lets the ask go.
	say("deliver 2 bags of rice from Alhaji Grains to @ade", "Which address for @ade?")
	say("cancel")
	say("deliver 2 bags of rice to @ade", "Who should it come from?")
	say("@ade", "Ade")

	// None sells it, and nothing saved by the name: said.
	say("deliver 2 bags of cement to @ade", "None of your linked suppliers' price lists has 2 bags of cement", "from @supplier to @ade")
	say("deliver 2 bags of rice to @bola", "@bola")
}
