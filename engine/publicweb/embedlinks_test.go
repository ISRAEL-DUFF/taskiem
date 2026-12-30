package publicweb

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/brand"
	"github.com/israel-duff/taskiem/engine/storefront"
)

func TestEmbedLinks(t *testing.T) {
	for in, want := range map[string]string{
		`<a href="/">x</a>`:                       `<a href="/embed">x</a>`,
		`<a href="/#s1">x</a>`:                    `<a href="/embed#s1">x</a>`,
		`<a class="b" href="/i/7?a=1&amp;b=2">x`:  `<a class="b" href="/embed/i/7?a=1&amp;b=2">x`,
		`<form method="get" action="/a/order">`:   `<form method="get" action="/embed/a/order">`,
		`<a href="/embed/a/order">`:               `<a href="/embed/a/order">`,
		`<a href="#s1">`:                          `<a href="#s1">`,
		`<a href="tel:&#43;234">`:                 `<a href="tel:&#43;234">`,
		`<a href="/report">`:                      `<a href="/report" target="_blank" rel="noopener noreferrer">`,
		`<a href="https://wa.me/234">`:            `<a href="https://wa.me/234" target="_blank" rel="noopener noreferrer">`,
		`<a href="https://x.ng" target="_blank">`: `<a href="https://x.ng" target="_blank">`,
		`<script src="/_static/cart.js" defer data-cart-order="/a/order"></script>`: `<script src="/_static/cart.js" defer data-cart-order="/embed/a/order"></script>`,
		`<link rel="stylesheet" href="/_static/a.css"><p>href="/a"</p>`:             `<link rel="stylesheet" href="/_static/a.css"><p>href="/a"</p>`,
	} {
		if got := string(embedLinks([]byte(in))); got != want {
			t.Errorf("%s:\n got %s\nwant %s", in, got, want)
		}
	}
}

// The whole page on the business's own website: the shop, its fronts and
// its items are shown in the frame, in every look; nothing in it leads to
// a page that refuses to be framed; and the bag, the order and its page
// all stay in the frame.
func TestEmbeddedShop(t *testing.T) {
	p := orderPage()
	home := storefront.PublicFront{Slug: "", Kind: "shop", Name: "Ada's <Kitchen>"}
	for _, a := range p.Model.Actions {
		a.Slug, a.Form = a.Kind, storefront.BuiltinForm(a.Kind)
		home.Actions = append(home.Actions, a)
	}
	snacks := storefront.PublicFront{Slug: "snacks", Kind: "food", Name: "Snacks", Tagline: "Fried fresh",
		Blocks:  []storefront.PublicBlock{{Kind: "list", Config: json.RawMessage(`{"table": "00000000-0000-0000-0000-000000000001", "table_name": "menu", "columns": {"name": "name"}}`)}},
		Actions: []storefront.PublicAction{{Slug: "order", Kind: "order", Label: "Order snacks", Payment: "after_accept", Pickup: true, Form: storefront.BuiltinForm("order")}}}
	p.Model.Fronts = []storefront.PublicFront{home, snacks}
	p.Lists = map[string][]storefront.Item{"menu": {{ID: "1", Name: "Puff puff", PriceKobo: kobo(50000), Available: true}}}
	e := formServer(t, p)
	e.s.Origins = func(context.Context, uuid.UUID) ([]string, error) { return []string{"https://adakitchen.ng"}, nil }

	links := regexp.MustCompile(`<(a|form)\b[^>]* (?:href|action)="([^"]*)"[^>]*>`)
	inFrame := func(path, page string) {
		t.Helper()
		for _, m := range links.FindAllStringSubmatch(page, -1) {
			to := m[2]
			ok := to == "" || strings.HasPrefix(to, "#") || strings.HasPrefix(to, "?") || strings.HasPrefix(to, "tel:") || strings.HasPrefix(to, "mailto:") ||
				to == "/embed" || strings.HasPrefix(to, "/embed/") || strings.HasPrefix(to, "/embed#") || strings.HasPrefix(to, "/embed?") || strings.Contains(m[0], `target="_blank"`)
			if !ok {
				t.Errorf("%s: a link that leaves the frame: %s", path, m[0])
			}
		}
	}
	open := func(path string, wants ...string) string {
		t.Helper()
		w := get(e.h, "GET", sfHost, path)
		page := w.Body.String()
		if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors https://adakitchen.ng") || w.Header().Get("X-Frame-Options") != "" {
			t.Fatalf("%s: %d %v", path, w.Code, w.Header())
		}
		for _, x := range wants {
			if !strings.Contains(page, x) {
				t.Errorf("%s: no %s", path, x)
			}
		}
		if strings.Contains(page, "Coming soon") {
			t.Errorf("%s: says Coming soon", path)
		}
		inFrame(path, page)
		return page
	}
	for _, theme := range brand.Themes {
		withBrand(e.s, brand.Brand{Theme: theme})
		open("/embed", "Dish number 2", `href="/embed/snacks"`, `data-cart-order="/embed/a/order"`, `href="/embed/a/enquiry"`)
		open("/embed/", "Dish number 2")
		open("/embed?q=soups", "Dish number 2")
		open("/embed/snacks", "Puff puff", `data-cart-order="/embed/a/order"`)
		open("/embed/i/2", "Dish number 2", `action="/embed/a/order"`)
		open("/embed/snacks/i/1", "Puff puff")
		open("/embed/a/order?step=bag&q.2=1", "Dish number 2", `href="/embed"`, `data-cart-order="/embed/a/order"`)
		open("/embed/a/order?step=details&q.2=1", `action="/embed/a/order"`, `data-cart-order="/embed/a/order"`)
	}
	// An order form framed alone has no shop to go back to, and no cart.
	if alone := open("/embed/a/order"); strings.Contains(alone, `href="/embed"`) || strings.Contains(alone, "data-cart-order") {
		t.Error("the form alone leads to the shop")
	}
	for path, want := range map[string]int{"/embed/nothing": 404, "/embed/i/99": 404, "/embed/report": 404, "/embed/qr.png": 404} {
		if w := get(e.h, "GET", sfHost, path); w.Code != want {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
	// At the top level nothing changes, and it still may not be framed.
	w := get(e.h, "GET", sfHost, "/")
	if strings.Contains(w.Body.String(), "/embed") || w.Header().Get("X-Frame-Options") != "DENY" {
		t.Error("the page itself changed")
	}

	// Ordered from the frame's bag: its page is in the frame too.
	_, tok := e.form(t, "/embed/a/order?step=details&q.2=1")
	*e.now = e.now.Add(20 * time.Second)
	w = e.post("/embed/a/order", goodOrder(tok))
	loc := w.Header().Get("Location")
	if w.Code != http.StatusSeeOther || !strings.HasPrefix(loc, "/embed/o/") {
		t.Fatalf("sent: %d %q", w.Code, loc)
	}
	open(loc)
}
