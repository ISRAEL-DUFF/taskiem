package api_test

import (
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/connectors/xenibase"
	"github.com/israel-duff/taskiem/connectors/xenibase/xenibasetest"
	"github.com/israel-duff/taskiem/engine/datatables"
)

// One Smarto, as the founder teaches it (25 December 2026): with one of
// each, every request takes it and asks nothing; with two, money, airtime,
// a delivery and an invoice each ask which, answered by its name; and which
// one said in the request is taken with no asking.
func TestSmartoOneThenTwo(t *testing.T) {
	w := newBillsWorld(t, "Bisi Cleaning Services")
	pg := xenibasetest.New(t)
	pg.AddToken(xenibasetest.Token{Secret: tablesPlatformToken, Name: "platform", Scopes: []string{"read", "write", "admin"}, ExpiresAt: time.Now().Add(5 * 365 * 24 * time.Hour)})
	if err := w.env.Registry.Register(xenibase.New(xenibase.Options{BaseURL: pg.URL})); err != nil {
		t.Fatal(err)
	}
	w.srv.Tables = &datatables.Service{Pool: w.env.DB.App, Vault: w.env.Vault, Egress: w.env.Egress, Logger: w.srv.Logger,
		Platform: datatables.Platform{URL: pg.URL, Token: tablesPlatformToken, Org: pg.OrgID}, ConnectorURL: pg.URL, PollInterval: time.Millisecond}
	withStock(w.world)
	withPurchases(w.world)
	withLinkedOrders(w.world)
	b := w.owner
	b.must(200, "POST", "/v1/stock/setup", nil)
	x := w.tenant(t, "Mama Nkechi Foods", "n@story.test")
	x.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	b.must(201, "POST", "/v1/links", map[string]any{"business": tenantOf(t, x), "role": "supplier"})
	l := x.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	x.must(200, "POST", "/v1/links/"+l+"/accept", nil)
	w.srv.WaitBackground()
	x.must(200, "POST", "/v1/stock/setup", nil)
	id := x.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Rice", "quantity": 500, "unit": "bag", "price_kobo": 7200000}, "Idempotency-Key", "s-n")["item"].(map[string]any)["id"].(string)
	list := x.must(201, "POST", "/v1/price-lists", map[string]any{"name": "Trade"})["list"].(map[string]any)["id"].(string)
	x.must(200, "PUT", "/v1/price-lists/"+list+"/items", map[string]any{"items": []any{map[string]any{"item_id": id, "price_kobo": 7200000}}})
	x.must(200, "PUT", "/v1/price-lists/"+list+"/links", map[string]any{"links": []string{l}})
	sup := b.must(201, "POST", "/v1/stock/suppliers", map[string]any{"name": "Mama Nkechi Foods", "phone": "0803 123 4610"})["supplier"].(map[string]any)["id"].(string)
	b.must(200, "PUT", "/v1/stock/suppliers/"+sup+"/link", map[string]any{"link_id": b.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"]})
	say := func(text string, want ...string) string {
		t.Helper()
		w.srv.ResetLimiters()
		return saysAll(t, b, text, want...)
	}
	never := func(got, not string) {
		t.Helper()
		if strings.Contains(got, not) {
			t.Fatalf("%q in %q", not, got)
		}
	}

	// One of each, saved one at a time under the one name.
	for _, x := range []string{"GTBank 0123455432", "08031234567", "ade@oluwaseun.example", "12 Allen Avenue, Ikeja"} {
		say("save ade: "+x, "@ade")
		say("yes", "@ade")
	}
	never(say("@ade", "GTB: ", "••5432", "MTN: ••4567", "Email: a•••@oluwaseun.example (@ade-email)", "Ikeja (@ade-ikeja)"), "ade@oluwaseun")

	// Each request takes it, and asks nothing but the Yes or the PIN.
	say("send 20k to @ade for groceries", "Ready to pay ₦20,000", "••5432")
	say("recharge @ade N500 airtime", "Ready to buy ₦500 MTN airtime", "••4567")
	// As the buttons on his card start them (smarto_card.dart, SmartoCard.tsx).
	say("Send ₦20,000 to @ade", "₦20,000", "••5432")
	say("Send ₦500 airtime to @ade", "Ready to buy ₦500 MTN airtime", "••4567")
	say("Invoice @ade 50k for cleaning services rendered", "a•••@oluwaseun.example", "₦50,000")
	say("no")
	say("deliver 2 bags of rice to @ade", "how should we treat it?") // the first time it is bought
	say("just record it", "Label for")
	never(say("1", "Mama Nkechi Foods", "₦144,000", "12 Allen Avenue, Ikeja"), "The rider calls") // his only phone
	say("yes", "Sent P-")
	say("send a 50k invoice to @ade for cleaning services rendered", "a•••@oluwaseun.example", "₦50,000", "cleaning services rendered")
	say("yes", "Sent INV-")

	// A second of each: labelled as people tell them apart.
	for _, x := range []string{"OPay 8129904410", "09051238890", "bookings@adelodge.example", "3 Market Road, Oshodi"} {
		say("save ade: "+x, "group them under @ade")
		say("yes", "Grouped under @ade")
	}
	say("@ade", "Opay: OPay ••4410 (@ade-opay)", "Glo: ••8890 (@ade-glo)", "Email 2: b•••@adelodge.example", "Oshodi (@ade-oshodi)")

	// Which, asked, and answered by what it is called.
	say("send 20k to @ade for groceries", "Which account for @ade?", "1. GTB", "2. Opay")
	say("opay", "Ready to pay ₦20,000", "••4410")
	say("recharge @ade N500 airtime", "Which phone for @ade?", "1. MTN", "2. Glo")
	say("glo", "Ready to buy ₦500 Glo airtime", "••8890")
	say("deliver 2 bags of rice to @ade", "Which address for @ade?", "1. Ikeja\n2. Oshodi")
	say("oshodi", "3 Market Road, Oshodi", "The rider calls MTN ••4567")
	say("yes", "Sent P-")
	say("send a 50k invoice to @ade for cleaning services rendered", "Which email for @ade?", "1. Email: a•••@oluwaseun.example", "2. Email 2: b•••@adelodge.example")
	say("bookings", "b•••@adelodge.example", "₦50,000")
	say("no")

	// Said in the request: taken, with no asking.
	say("send 20k to @ade opay for groceries", "Ready to pay ₦20,000", "••4410")
	say("send 20k to @ade gtb for groceries", "Ready to pay ₦20,000", "••5432")
	say("recharge @ade N500 Glo airtime", "Ready to buy ₦500 Glo airtime", "••8890")
	for _, x := range []string{"deliver 2 bags of rice to @ade oshodi", "Deliver 2 bags of rice to @ade Oshodi", "buy 2 bags of rice from @Mama Nkechi Foods, deliver to @ade oshodi"} {
		say(x, "₦144,000", "3 Market Road, Oshodi")
		say("cancel")
	}
	for _, x := range []string{"send a 50k invoice to @ade bookings for cleaning services rendered", "Send a 50k invoice to @ade Bookings for cleaning services rendered",
		"invoice @ade bookings 50k for cleaning services rendered"} {
		say(x, "b•••@adelodge.example", "₦50,000", "cleaning services rendered")
		say("no")
	}

	// Words after the name that are none of his: never guessed at, and what
	// something is for is not which one.
	never(say("deliver 2 bags of rice to @ade tomorrow"), "₦144,000")
	say("send 20k to @ade for opay charges", "Which account for @ade?")
	say("cancel")
	say("send a 50k invoice to @ade for bookings", "Which email for @ade?")
	say("cancel")
}
