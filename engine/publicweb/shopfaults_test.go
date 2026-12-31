package publicweb

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/brand"
	"github.com/israel-duff/taskiem/engine/forms"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// A closed shop says "Closed now" in its opening hours too, and its items'
// pages give its message and send nobody to order another way.
func TestClosedShopSaysClosed(t *testing.T) {
	p := orderPage()
	p.Status, p.ClosedMessage = "closed", "Back on Monday"
	e := formServer(t, p)
	for _, th := range brand.Themes {
		withBrand(e.s, brand.Brand{Theme: th})
		e.s.brands = nil
		if body := get(e.h, "GET", sfHost, "/").Body.String(); strings.Contains(body, "Open now") || th != "fashion" && !strings.Contains(body, "Closed now") {
			t.Errorf("%s: a closed shop says it is open", th)
		}
	}
	body := get(e.h, "GET", sfHost, "/i/2").Body.String()
	if !strings.Contains(body, "is closed right now. Back on Monday") || strings.Contains(body, "to order.") {
		t.Fatalf("an item of a closed shop: %s", body)
	}
}

// With orders paused no page offers Order now: it says so instead, and the
// forms that are still taken stay.
func TestPausedShopOffersNoOrder(t *testing.T) {
	p := orderPage()
	p.OrdersPaused = true
	e := formServer(t, p)
	for _, th := range brand.Themes {
		withBrand(e.s, brand.Brand{Theme: th})
		e.s.brands = nil
		body := get(e.h, "GET", sfHost, "/").Body.String()
		if strings.Contains(body, `/a/order`) || !strings.Contains(body, "is not taking orders online right now.") || !strings.Contains(body, "₦1,500") {
			t.Errorf("%s: a paused shop still offers its order form", th)
		}
	}
	d := storefrontData{Forms: []storefront.PublicAction{{Kind: "order"}, {Kind: "enquiry"}}, Ordering: true}
	d.pause(p)
	if len(d.Forms) != 1 || d.Forms[0].Kind != "enquiry" || d.Ordering || d.Paused == "" {
		t.Fatalf("paused: %+v", d)
	}
	p.Unpaid = true
	d.pause(p)
	if len(d.Forms) != 0 {
		t.Fatalf("an unpaid plan closes every form: %+v", d.Forms)
	}
	d = storefrontData{Forms: []storefront.PublicAction{{Kind: "order"}}, Ordering: true}
	if d.pause(orderPage()); len(d.Forms) != 1 || !d.Ordering || d.Paused != "" {
		t.Fatalf("not paused: %+v", d)
	}
}

// The cover chosen on Look is the picture of a shared link when there is
// no logo.
func TestSharedPictureIsTheLook(t *testing.T) {
	s, _ := storefrontServer(t, samplePage("classic", 1), true)
	withBrand(s, brand.Brand{Cover: "x", CoverURLs: map[string]string{"800": "https://ref.xb.test/c/800.jpg", "2000": "https://ref.xb.test/c/2000.jpg"}})
	if body := get(s.Handler(), "GET", sfHost, "/").Body.String(); !strings.Contains(body, `property="og:image" content="https://ref.xb.test/c/2000.jpg"`) {
		t.Fatal("the shared picture is not the cover chosen on Look")
	}
}

// A follow-up's link brings back every item kept, and how many of each.
func TestRestoreBringsBackTheWholeBasket(t *testing.T) {
	p := orderPage()
	i := slices.IndexFunc(p.Model.Actions, func(a storefront.PublicAction) bool { return a.Kind == "order" })
	id := uuid.New()
	p.Model.Actions[i].ID = &id
	p.Model.Fronts = []storefront.PublicFront{{Actions: p.Model.Actions}}
	loc, ok := restoreURL(p, Restored{Action: &id, Choice: forms.Choice{Lines: []forms.ChoiceLine{{ID: "2", Qty: 3}, {ID: "3", Qty: 1}}}})
	if !ok || !strings.Contains(loc, "q.2=3") || !strings.Contains(loc, "q.3=1") {
		t.Fatalf("restored to %q %v", loc, ok)
	}
	e := formServer(t, orderPage())
	body, _ := e.form(t, "/a/order?q.2=3&q.3=1")
	for _, want := range []string{`name="q.2" value="3"`, `name="q.3" value="1"`, `name="q.4" value="0"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the form does not keep the basket: no %s", want)
		}
	}
}

// What a customer who cancels a paid booking is told of the money, and
// the words of a status that had none.
func TestMoneyAndStatusWords(t *testing.T) {
	if got := cancelMoney("Ada", OrderState{PaidKobo: 500000}); got != "Your payment will be refunded." {
		t.Fatal(got)
	}
	if got := cancelMoney("Ada", OrderState{PaidKobo: 500000, KeepsPayment: true}); got != "The ₦5,000 you paid will not be refunded: Ada keeps it when a customer cancels." {
		t.Fatal(got)
	}
	d := &statusData{Business: "Ada"}
	bookingWords(d, BookingState{Status: "refunded", ServiceName: "Haircut"})
	if d.Headline != "Your payment was refunded" {
		t.Fatalf("a refunded booking: %+v", d)
	}
	d = &statusData{Business: "Ada"}
	statusWords(d, OrderState{Kind: "quote", Status: "received", PriceTaken: true})
	if d.Headline != "You accepted the price" || !d.Refresh {
		t.Fatalf("a price taken: %+v", d)
	}
	d = &statusData{Business: "Ada"}
	statusWords(d, OrderState{Kind: "class", Status: "received", Waitlist: true})
	if d.Headline != "You are on the waiting list" {
		t.Fatalf("a waiting list: %+v", d)
	}
}
