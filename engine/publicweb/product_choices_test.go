package publicweb

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/variants"
)

// A product of the shop's own in sizes, with a choice of its own (a
// print): its page asks both; a size picked without a script takes the
// choice with it; the order is the size's line, priced with the choice.
func TestSizedProductChoices(t *testing.T) {
	n := func(v int64) *int64 { return &v }
	tee := storefront.Item{ID: "10", Name: "T-shirt", PriceKobo: kobo(800000), Available: true, Stock: n(5), Variants: 2,
		Choices: []variants.Choice{{Name: "Size", Values: []string{"M", "L"}}},
		Sizes:   []storefront.Size{{ID: "11", Variant: map[string]string{"Size": "M"}, Stock: n(3)}, {ID: "12", Variant: map[string]string{"Size": "L"}, Stock: n(2)}},
		Options: storefront.ParseOptions(`[{"name": "Print", "any": true, "choices": [{"name": "A name", "price": 2000}]}]`)}
	p := orderPage()
	p.Items = []storefront.Item{tee}
	e := formServer(t, p)

	page := get(e.h, "GET", sfHost, "/i/10").Body.String()
	if !strings.Contains(page, `name="z.10.0" value="M"`) || !strings.Contains(page, `name="o.10.0" value="0" data-add="200000"`) {
		t.Fatalf("the product's page asks its size and its print: %s", page)
	}
	bag := get(e.h, "GET", sfHost, "/a/order?step=bag&q.10=1&z.10.0=L&o.10.0=0").Body.String()
	if !strings.Contains(bag, `name="q.12" value="1"`) || !strings.Contains(bag, "A name") || !strings.Contains(bag, "₦10,000") {
		t.Fatalf("the size's line with the print: %s", bag)
	}
	_, tok := e.form(t, "/a/order")
	*e.now = e.now.Add(20 * time.Second)
	w := e.post("/a/order", url.Values{"token": {tok}, "website": {""}, "name": {"Ada Obi"}, "phone": {"0803 123 4567"}, "q.12": {"1"}, "o.12.0": {"0"}, "fulfilment": {"pickup"}})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("sent: %d %s", w.Code, w.Body.String())
	}
	ref := regexp.MustCompile(`^/o/(AD-[A-Z2-9]{6})`).FindStringSubmatch(w.Header().Get("Location"))[1]
	sub, err := storefront.OpenSubmission(e.s.InboxKey, e.sf, ref, e.inbox.rows[ref].payload)
	if err != nil || len(sub.Basket) != 1 || sub.Basket[0].ID != "12" || len(sub.Basket[0].Options) != 1 || sub.Basket[0].PriceKobo != 1000000 {
		t.Fatalf("the order: %+v %v", sub.Basket, err)
	}
}
