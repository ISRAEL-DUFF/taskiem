package publicweb

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/variants"
)

// The second review of the shopping plan: a product offered by the shop
// and by a Shop front of the catalogue's own table is held to its stock
// once; that front's sized product is ordered without a script through
// the shop's form; a line's card number is never kept.
func TestReview2SharedRows(t *testing.T) {
	n := func(v int64) *int64 { return &v }
	sock := storefront.Item{ID: "20", Name: "Sock", PriceKobo: kobo(100000), Available: true, Stock: n(3)}
	trainer := storefront.Item{ID: "10", Name: "Air Max 90", PriceKobo: kobo(4500000), Available: true, Stock: n(5), Variants: 2,
		Choices: []variants.Choice{{Name: "Size", Values: []string{"42", "43"}}, {Name: "Colour", Values: []string{"Black"}}},
		Sizes: []storefront.Size{
			{ID: "11", Variant: map[string]string{"Size": "42", "Colour": "Black"}, Stock: n(3)},
			{ID: "12", Variant: map[string]string{"Size": "43", "Colour": "Black"}, Stock: n(2)},
		}}
	p := orderPage()
	home := storefront.PublicFront{Slug: "", Kind: "shop", Name: "Zuri", Notes: true,
		Blocks: []storefront.PublicBlock{{Kind: "list", Config: json.RawMessage(`{"table_name": "products", "role": "catalogue", "columns": {"name": "name"}}`)}}}
	for _, a := range p.Model.Actions {
		a.Slug, a.Form = a.Kind, storefront.BuiltinForm(a.Kind)
		home.Actions = append(home.Actions, a)
	}
	order := uuid.New()
	shoes := storefront.PublicFront{Slug: "shoes", Kind: "shop", Name: "Shoes",
		Blocks:  []storefront.PublicBlock{{Kind: "list", Config: json.RawMessage(`{"table_name": "products", "columns": {"name": "name"}}`)}},
		Actions: []storefront.PublicAction{{ID: &order, Slug: "order", Kind: "order", Label: "Order", Payment: "after_accept", Pickup: true, Form: storefront.BuiltinForm("order")}}}
	p.Model.Fronts = []storefront.PublicFront{home, shoes}
	p.Items = []storefront.Item{sock, trainer}
	p.Lists = map[string][]storefront.Item{"products": {sock, trainer}}
	e := formServer(t, p)

	// Three socks left: three from the shop and three from the front are
	// more than that.
	_, tok := e.form(t, "/a/order")
	*e.now = e.now.Add(20 * time.Second)
	w := e.post("/a/order", url.Values{"token": {tok}, "website": {""}, "name": {"Ada Obi"}, "phone": {"0803 123 4567"},
		"q.20": {"3"}, "q.shoes:20": {"3"}})
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "Only 3 of Sock left") {
		t.Fatalf("six of three socks: %d %s", w.Code, w.Body.String())
	}

	// The front's trainer, picked without a script: the redirect to the
	// shop's form keeps the pick, which names the front's size.
	r := get(e.h, "GET", sfHost, "/shoes/a/order?step=bag&q.10=1&z.10.0=43&z.10.1=Black")
	if r.Code != http.StatusSeeOther {
		t.Fatalf("to the shop's form: %d", r.Code)
	}
	bag := get(e.h, "GET", sfHost, r.Header().Get("Location")).Body.String()
	if !strings.Contains(bag, `name="q.shoes:12" value="1"`) || strings.Contains(bag, "Please choose a size") {
		t.Fatalf("the front's size in the shop's bag: %s", bag)
	}

	// A card number in a line's note: refused, and not kept on the page.
	page := get(e.h, "GET", sfHost, "/a/order?step=bag&q.20=1&n.20=card+4111+1111+1111+1111").Body.String()
	if strings.Contains(page, "4111") || !strings.Contains(page, "Please do not put card numbers") {
		t.Fatalf("a card number kept: %s", page)
	}
}

// A class with places left is booked, not waited for; one full asked of
// is said full. "00" of an item is none of it.
func TestReview2Classes(t *testing.T) {
	order := uuid.New()
	starts := time.Now().Add(72 * time.Hour)
	yoga := storefront.Item{ID: "2", Name: "Yoga", PriceKobo: kobo(500000), Available: true, Capacity: 3, Starts: &starts}
	p := orderPage()
	classes := storefront.PublicFront{Slug: "classes", Kind: "classes", Name: "Classes",
		Blocks:  []storefront.PublicBlock{{Kind: "list", Config: json.RawMessage(`{"table_name": "classes", "columns": {"name": "name"}}`)}},
		Actions: []storefront.PublicAction{{ID: &order, Slug: "book", Kind: "class", Label: "Book", Payment: "none", WaitingList: true, Form: storefront.BuiltinForm("class")}}}
	p.Model.Fronts = []storefront.PublicFront{{Slug: "", Kind: "shop", Name: "Zuri"}, classes}
	p.Lists = map[string][]storefront.Item{"classes": {yoga}}
	e := formServer(t, p)
	taken := 2
	e.s.Taken = func(context.Context, uuid.UUID, time.Time, time.Time) (map[string]int, error) {
		return map[string]int{"2": taken}, nil
	}
	e.h = e.s.Handler()
	send := func(v url.Values) *httptest.ResponseRecorder {
		t.Helper()
		_, tok := e.form(t, "/classes/a/book")
		*e.now = e.now.Add(20 * time.Second)
		v.Set("token", tok)
		v.Set("website", "")
		v.Set("name", "Ada Obi")
		v.Set("phone", "0803 123 4567")
		return e.post("/classes/a/book", v)
	}
	// One place left: a waiting list is refused.
	if w := send(url.Values{"h.2": {"1"}, "waitlist": {"1"}}); w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "That class still has places") {
		t.Fatalf("a waiting list with a place left: %d %s", w.Code, w.Body.String())
	}
	// "00": none of it.
	if w := send(url.Values{"h.2": {"00"}}); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("00 places: %d", w.Code)
	}
	// Full: the waiting list is taken, nothing paid.
	taken = 3
	if w := send(url.Values{"h.2": {"1"}, "waitlist": {"1"}}); w.Code != http.StatusSeeOther {
		t.Fatalf("a full class's waiting list: %d %s", w.Code, w.Body.String())
	}
}

// A hire the customer cancelled is said as theirs, and holds no days.
func TestReview2CancelledHireWords(t *testing.T) {
	d := &statusData{Business: "Ada"}
	statusWords(d, OrderState{Kind: "hire", Status: "refund_due"})
	if d.Headline != "Your payment will be refunded" || len(d.Lines) == 0 || d.Lines[0] != "Your hire was cancelled, so your payment is being returned." {
		t.Fatalf("refund due: %q %q", d.Headline, d.Lines)
	}
	d = &statusData{Business: "Ada"}
	statusWords(d, OrderState{Kind: "space", Status: "cancelled"})
	if d.Headline != "Your booking was cancelled" {
		t.Fatalf("cancelled: %q", d.Headline)
	}
}
