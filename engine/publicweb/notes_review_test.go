package publicweb

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/variants"
)

// P7 review fixes: the one-page form asks each line's note; a refusal
// names the group with too many only when one has; a note too long, or
// with hidden characters, stays in its box with what to fix; a sized
// product's note follows its size without a script; a front's bag link to
// the shop's form keeps its notes.
func TestNotesReviewFixes(t *testing.T) {
	order := uuid.New()
	p := orderPage()
	home := storefront.PublicFront{Slug: "", Kind: "shop", Name: "Ada's Kitchen"}
	food := storefront.PublicFront{Slug: "food", Kind: "food", Name: "Food", Notes: true,
		Blocks:  []storefront.PublicBlock{{Kind: "list", Config: json.RawMessage(`{"table": "00000000-0000-0000-0000-000000000001", "table_name": "menu", "columns": {"name": "name"}}`)}},
		Actions: []storefront.PublicAction{{ID: &order, Slug: "order", Kind: "order", Label: "Order food", Payment: "after_accept", Pickup: true, Form: storefront.BuiltinForm("order")}}}
	p.Model.Fronts = []storefront.PublicFront{home, food}
	rice := storefront.Item{ID: "1", Name: "Jollof rice", PriceKobo: kobo(150000), Available: true,
		Options: storefront.ParseOptions(`[{"name": "Size", "choices": ["Regular", {"name": "Large", "price": 500}]},
			{"name": "Extras", "any": true, "most": 2, "choices": [{"name": "Plantain", "price": 300}, {"name": "Egg", "price": 200}, {"name": "Chicken", "price": 1000}]}]`)}
	p.Lists = map[string][]storefront.Item{"menu": {rice}}
	e := formServer(t, p)

	body, tok := e.form(t, "/food/a/order")
	if !strings.Contains(body, `<p class="line-note"><label for="n-`) || !strings.Contains(body, `type="text" name="n.1" value="" maxlength="80"`) {
		t.Fatalf("the one-page form asks no note: %s", body)
	}
	// A size the dish does not have: choose again, not "up to 2 extras".
	*e.now = e.now.Add(20 * time.Second)
	v := url.Values{"token": {tok}, "website": {""}, "name": {"Ada Obi"}, "phone": {"0803 123 4567"}, "q.1": {"1"}, "o.1.0": {"5"}, "o.1.1": {"0"}}
	w := e.post("/food/a/order", v)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "Please choose from the options for Jollof rice.") {
		t.Fatalf("a size gone: %d", w.Code)
	}
	// A note in the one-page form is sent with its line.
	_, tok = e.form(t, "/food/a/order")
	*e.now = e.now.Add(20 * time.Second)
	v.Set("token", tok)
	v.Set("o.1.0", "0")
	v.Set("n.1", "Extra hot")
	if w := e.post("/food/a/order", v); w.Code != http.StatusSeeOther {
		t.Fatalf("with a note: %d %s", w.Code, w.Body.String())
	}

	// Too long, or with a hidden character: kept to put right, and said.
	long := strings.Repeat("a", 90)
	bag := get(e.h, "GET", sfHost, "/food/a/order?step=bag&q.1=1&n.1="+long).Body.String()
	if !strings.Contains(bag, `value="`+long+`"`) || !strings.Contains(bag, "Please keep the note for Jollof rice to 80 characters.") {
		t.Fatalf("a long note: %s", bag)
	}
	bag = get(e.h, "GET", sfHost, "/food/a/order?step=bag&q.1=1&n.1=No%07pepper").Body.String()
	if !strings.Contains(bag, `value="No pepper"`) || !strings.Contains(bag, "Please write the note for Jollof rice as plain words.") {
		t.Fatalf("a hidden character: %s", bag)
	}

	// The shop's form keys a front's lines by the front: the note too.
	q := jointQuery("food", url.Values{"q.1": {"1"}, "o.1.0": {"1"}, "n.1": {"No pepper"}})
	if q.Get("n."+jointKey("food", "1")) != "No pepper" || q.Get("n.1") != "" {
		t.Fatalf("the joint query: %v", q)
	}
}

// P7 review fix: without a script, a sized product's note goes to its
// size's line.
func TestSizedProductNote(t *testing.T) {
	order := uuid.New()
	n := func(v int64) *int64 { return &v }
	trainer := storefront.Item{ID: "10", Name: "Air Max 90", PriceKobo: kobo(4500000), Available: true, Stock: n(5), Variants: 2,
		Choices: []variants.Choice{{Name: "Size", Values: []string{"42", "43"}}, {Name: "Colour", Values: []string{"Black"}}},
		Sizes: []storefront.Size{
			{ID: "11", Variant: map[string]string{"Size": "42", "Colour": "Black"}, Stock: n(3)},
			{ID: "12", Variant: map[string]string{"Size": "43", "Colour": "Black"}, Stock: n(2)},
		}}
	p := orderPage()
	home := storefront.PublicFront{Slug: "", Kind: "shop", Name: "Zuri"}
	shoes := storefront.PublicFront{Slug: "shoes", Kind: "shop", Name: "Shoes", Notes: true,
		Blocks:  []storefront.PublicBlock{{Kind: "list", Config: json.RawMessage(`{"table": "00000000-0000-0000-0000-000000000001", "table_name": "shoes", "columns": {"name": "name"}}`)}},
		Actions: []storefront.PublicAction{{ID: &order, Slug: "order", Kind: "order", Label: "Order", Payment: "after_accept", Pickup: true, Form: storefront.BuiltinForm("order")}}}
	p.Model.Fronts = []storefront.PublicFront{home, shoes}
	p.Lists = map[string][]storefront.Item{"shoes": {trainer}}
	e := formServer(t, p)
	bag := get(e.h, "GET", sfHost, "/shoes/a/order?step=bag&q.10=1&z.10.0=43&z.10.1=Black&n.10=Gift+wrap").Body.String()
	if !strings.Contains(bag, `name="q.12" value="1"`) || !strings.Contains(bag, `name="n.12" value="Gift wrap"`) {
		t.Fatalf("the sized line's note: %s", bag)
	}
}
