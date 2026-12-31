package publicweb

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/brand"
	"github.com/israel-duff/taskiem/engine/storefront"
)

func kobo(n int64) *int64 { return &n }

func samplePage(template string, items int) StorefrontPage {
	card := storefront.Card{Name: "Ada's <Kitchen>", Tagline: "Jollof & small chops", About: "Cooked fresh every day.", Area: "Yaba, Lagos",
		Address: "12 Herbert Macaulay Way", Phone: "+2348091112222", WhatsApp: "+2348091112222", Template: template, Accent: "orange", Language: "en"}
	card.Hours.Days[0] = []storefront.Span{{Open: "08:00", Close: "18:00"}}
	p := StorefrontPage{Status: "published", Model: storefront.Model{Version: 3, Slug: "ada-kitchen", Card: card, MapLink: card.MapLink(), WhatsLink: card.WhatsAppLink(),
		Logo: storefront.Image{"320": "https://ref.xb.test/storage/v1/public/taskiem-public/images/l/320.jpg", "800": "https://ref.xb.test/l/800.jpg"}, HasCatalog: true}}
	for i := range items {
		it := storefront.Item{ID: fmt.Sprint(i + 1), Name: fmt.Sprintf("Dish number %d", i+1), PriceKobo: kobo(int64(150000 + i*50)), Available: i%7 != 0,
			Description: "Rice, plantain and chicken, with a bottle of water.", Category: []string{"Rice", "Soups", "Drinks"}[i%3],
			Photo: storefront.Image{"320": fmt.Sprintf("https://ref.xb.test/storage/v1/public/taskiem-public/images/h%03d/320.jpg", i), "800": fmt.Sprintf("https://ref.xb.test/storage/v1/public/taskiem-public/images/h%03d/800.jpg", i)}}
		p.Items = append(p.Items, it)
	}
	return p
}

func storefrontServer(t *testing.T, p StorefrontPage, ok bool) (*Server, *fakeHosts) {
	t.Helper()
	id := uuid.New()
	f := &fakeHosts{sites: map[string]Site{"ada-kitchen.shops.test": {Tenant: uuid.New(), Kind: "storefront", ID: id}}}
	s, _ := newServer(f)
	s.Storefronts = func(_ context.Context, _, got uuid.UUID) (StorefrontPage, bool, error) {
		if got != id {
			t.Errorf("asked for storefront %s", got)
		}
		return p, ok, nil
	}
	monday10 := time.Date(2026, 10, 19, 10, 0, 0, 0, storefront.Lagos)
	s.now = func() time.Time { return monday10 }
	return s, f
}

// withBrand gives every business on s the same look.
func withBrand(s *Server, b brand.Brand) {
	s.Brands = func(context.Context, uuid.UUID) (brand.Brand, bool, error) { return b, true, nil }
}

func TestStorefrontPage(t *testing.T) {
	for _, tmpl := range brand.Themes {
		s, _ := storefrontServer(t, samplePage("classic", 4), true)
		withBrand(s, brand.Brand{Theme: tmpl, Color: "#c2410c"})
		w := get(s.Handler(), "GET", "ada-kitchen.shops.test", "/")
		body := w.Body.String()
		wants := []string{
			"<title>Ada&#39;s &lt;Kitchen&gt;</title>", // escaped
			`/_static/theme-` + tmpl + `.`, `href="/_brand/1/c2410c.css"`,
			"₦1,500", "Dish number 2", ">Soups</h", "Unavailable",
			`href="https://wa.me/2348091112222"`, `href="tel:&#43;2348091112222"`, "irections</a>",
			`property="og:image" content="https://ref.xb.test/l/800.jpg"`,
			`srcset="https://ref.xb.test/storage/v1/public/taskiem-public/images/h001/320.jpg 320w`,
			`loading="lazy"`, "Opening hours", "12 Herbert Macaulay Way",
		}
		// Every look says whether it is open now but Fashion, whose design
		// carries no such line (its hours are in Opening hours).
		if tmpl != "fashion" {
			wants = append(wants, "Open now")
		}
		for _, want := range wants {
			if !strings.Contains(body, want) {
				t.Errorf("%s: no %q", tmpl, want)
			}
		}
		if w.Code != 200 || strings.Contains(body, "<Kitchen>") {
			t.Fatalf("%s: %d", tmpl, w.Code)
		}
	}
}

func TestStorefrontClosedAndDraft(t *testing.T) {
	p := samplePage("classic", 3)
	p.Status, p.ClosedMessage = "closed", "Back on Monday"
	s, _ := storefrontServer(t, p, true)
	body := get(s.Handler(), "GET", "ada-kitchen.shops.test", "/").Body.String()
	if !strings.Contains(body, "Back on Monday") || strings.Contains(body, "Dish number 1") || !strings.Contains(body, "https://wa.me/") {
		t.Fatal("a closed storefront shows its message and card, not its catalogue")
	}
	s, _ = storefrontServer(t, StorefrontPage{}, false)
	if body := get(s.Handler(), "GET", "ada-kitchen.shops.test", "/").Body.String(); !strings.Contains(body, "Coming soon") {
		t.Fatal("an unpublished storefront says it is coming")
	}
}

// TestStorefrontBudget: a big catalogue's page. Pages are always served
// compressed (Caddy's encode, the ingress), so what travels over 3G is
// the compressed size; the raw HTML has a ceiling of its own.
func TestStorefrontBudget(t *testing.T) {
	s, _ := storefrontServer(t, samplePage("bold", 100), true)
	body := get(s.Handler(), "GET", "ada-kitchen.shops.test", "/").Body.Bytes()
	var gz bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&gz, gzip.DefaultCompression)
	_, _ = zw.Write(body)
	_ = zw.Close()
	if gz.Len() > maxPageHTML || len(body) > 3*maxPageHTML {
		t.Fatalf("a 100-item storefront is %d bytes, %d compressed (budget %d compressed, %d raw)", len(body), gz.Len(), maxPageHTML, 3*maxPageHTML)
	}
	t.Logf("100 items: %d bytes, %d compressed", len(body), gz.Len())
}

func TestStorefrontQR(t *testing.T) {
	s, f := storefrontServer(t, samplePage("classic", 1), true)
	f.sites["adakitchen.ng"] = f.sites["ada-kitchen.shops.test"]
	want, _ := storefront.QRPNG("https://ada-kitchen.shops.test")
	h := s.Handler()
	// Without a preview domain, the address it was asked on.
	w := get(h, "GET", "ada-kitchen.shops.test", "/qr.png")
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" || !bytes.Equal(w.Body.Bytes(), want) || !strings.Contains(w.Header().Get("Cache-Control"), "public") ||
		w.Header().Get("Set-Cookie") != "" {
		t.Fatalf("%d %v", w.Code, w.Header())
	}
	// With one, always the preview address, whichever host serves it.
	s.PreviewDomain = "shops.test"
	if w := get(h, "GET", "adakitchen.ng", "/qr.png"); w.Code != 200 || !bytes.Equal(w.Body.Bytes(), want) {
		t.Fatalf("own domain: %d", w.Code)
	}
	if w := get(h, "HEAD", "ada-kitchen.shops.test", "/qr.png"); w.Code != 200 || w.Body.Len() != 0 {
		t.Fatalf("HEAD: %d %d", w.Code, w.Body.Len())
	}
	for _, path := range []string{"/embed/qr.png", "/qr.svg", "/qr.png/x"} {
		if w := get(h, "GET", "ada-kitchen.shops.test", path); w.Code == 200 && w.Header().Get("Content-Type") == "image/png" {
			t.Errorf("%s served a QR code", path)
		}
	}
	if w := get(h, "POST", "ada-kitchen.shops.test", "/qr.png"); w.Code != 405 {
		t.Errorf("POST: %d", w.Code)
	}
	// A draft has none.
	s, _ = storefrontServer(t, StorefrontPage{}, false)
	if w := get(s.Handler(), "GET", "ada-kitchen.shops.test", "/qr.png"); w.Code != 404 {
		t.Errorf("draft: %d", w.Code)
	}
}

func TestStorefrontTrustStates(t *testing.T) {
	// Suspended: every path says the page is unavailable.
	p := samplePage("classic", 2)
	p.Status = "suspended"
	s, _ := storefrontServer(t, p, true)
	for _, path := range []string{"/", "/a/order", "/qr.png", "/report"} {
		w := get(s.Handler(), "GET", "ada-kitchen.shops.test", path)
		if w.Code != 410 || !strings.Contains(w.Body.String(), "This page is unavailable") || strings.Contains(w.Body.String(), "Dish number") {
			t.Fatalf("suspended %s: %d %s", path, w.Code, w.Body.String())
		}
	}
	// Verified: the badge. And the footer's report link and safety line.
	p = samplePage("bold", 2)
	p.Verified = true
	s, _ = storefrontServer(t, p, true)
	body := get(s.Handler(), "GET", "ada-kitchen.shops.test", "/").Body.String()
	for _, want := range []string{"Verified business", `href="/report"`, "never asks for card details, PINs or OTPs"} {
		if !strings.Contains(body, want) {
			t.Errorf("no %q", want)
		}
	}
	// The report form, and a report taken.
	var got Report
	s.Reports = func(_ context.Context, r Report) (bool, error) { got = r; return true, nil }
	if w := get(s.Handler(), "GET", "ada-kitchen.shops.test", "/report"); w.Code != 200 || !strings.Contains(w.Body.String(), "It looks like a scam") {
		t.Fatalf("report form: %d", w.Code)
	}
	w := post(s.Handler(), "ada-kitchen.shops.test", "/report", "reason=scam&message=asked+for+my+OTP")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Thank you") || got.Reason != "scam" || got.Kind != "storefront" || len(got.IPHash) != 32 {
		t.Fatalf("report: %d %+v", w.Code, got)
	}
	if w := post(s.Handler(), "ada-kitchen.shops.test", "/report", "reason=nonsense"); w.Code != 400 {
		t.Fatalf("a made-up reason: %d", w.Code)
	}
	// Orders paused: the order form says so instead of taking orders.
	p = samplePage("classic", 2)
	p.OrdersPaused = true
	p.Model.Actions = []storefront.PublicAction{{Kind: "order", Label: "Order"}}
	s, _ = storefrontServer(t, p, true)
	if w := get(s.Handler(), "GET", "ada-kitchen.shops.test", "/a/order"); !strings.Contains(w.Body.String(), "not taking orders online right now") {
		t.Fatalf("paused: %d %s", w.Code, w.Body.String())
	}
	// A plan's month closes orders and bookings only; one unpaid too long,
	// every form, sent as well as opened.
	p = samplePage("classic", 2)
	p.OrdersPaused = true
	p.Model.Actions = []storefront.PublicAction{{Kind: "enquiry", Label: "Ask us"}, {Kind: "order", Label: "Order"}}
	s, _ = storefrontServer(t, p, true)
	if w := get(s.Handler(), "GET", "ada-kitchen.shops.test", "/a/enquiry"); strings.Contains(w.Body.String(), "online right now") {
		t.Fatalf("an enquiry in a full month: %d", w.Code)
	}
	p.Unpaid = true
	s, _ = storefrontServer(t, p, true)
	for path, what := range map[string]string{"/a/enquiry": "messages", "/a/order": "orders"} {
		if w := get(s.Handler(), "GET", "ada-kitchen.shops.test", path); !strings.Contains(w.Body.String(), "not taking "+what+" online right now") {
			t.Errorf("unpaid, %s: %d %s", path, w.Code, w.Body.String())
		}
		if w := post(s.Handler(), "ada-kitchen.shops.test", path, "name=Bola&phone=08031234567"); w.Code != 409 {
			t.Errorf("unpaid, sent to %s: %d", path, w.Code)
		}
	}
}

func post(h http.Handler, host, path, form string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "https://"+host+path, strings.NewReader(form))
	r.Host = host
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// TestOwnDomain: once the storefront's own domain is live, its other
// hosts send page views there with a 301 kept for an hour; forms being
// sent and /embed/ pages stay where they are; the page names the domain
// as its address.
func TestOwnDomain(t *testing.T) {
	s, f := storefrontServer(t, samplePage("classic", 2), true)
	s.PreviewDomain = "shops.test"
	preview := f.sites["ada-kitchen.shops.test"]
	h := s.Handler()

	// No domain yet: the preview address serves and is the page's address.
	w := get(h, "GET", "ada-kitchen.shops.test", "/")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `property="og:url" content="https://ada-kitchen.shops.test"`) {
		t.Fatalf("preview: %d", w.Code)
	}

	live := preview
	live.Primary = "adakitchen.ng"
	s2, f2 := storefrontServer(t, samplePage("classic", 2), true)
	s2.PreviewDomain = "shops.test"
	id := f2.sites["ada-kitchen.shops.test"].ID
	live.ID = id
	f2.sites = map[string]Site{"ada-kitchen.shops.test": live, "adakitchen.ng": live, "www.adakitchen.ng": live}
	h = s2.Handler()
	for _, host := range []string{"ada-kitchen.shops.test", "www.adakitchen.ng"} {
		for _, method := range []string{"GET", "HEAD"} {
			w := get(h, method, host, "/o/ABC123?k=x")
			if w.Code != 301 || w.Header().Get("Location") != "https://adakitchen.ng/o/ABC123?k=x" || w.Header().Get("Cache-Control") != "public, max-age=3600" {
				t.Errorf("%s %s: %d %v", method, host, w.Code, w.Header())
			}
			if w.Header().Get("Set-Cookie") != "" || w.Header().Get("Content-Security-Policy") == "" {
				t.Errorf("%s: the redirect lacks the public headers", host)
			}
		}
	}
	w = get(h, "GET", "adakitchen.ng", "/")
	body := w.Body.String()
	if w.Code != 200 || !strings.Contains(body, `property="og:url" content="https://adakitchen.ng"`) || !strings.Contains(body, `rel="canonical" href="https://adakitchen.ng"`) {
		t.Fatalf("own domain: %d", w.Code)
	}
	if w.Header().Get("Set-Cookie") != "" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatalf("own domain headers: %v", w.Header())
	}
	// A form sent on the preview address, and an embedded view, stay.
	if w := get(h, "POST", "ada-kitchen.shops.test", "/a/order"); w.Code == 301 {
		t.Error("a form sent was redirected")
	}
	if w := get(h, "GET", "ada-kitchen.shops.test", "/embed/"); w.Code == 301 {
		t.Error("an embedded view was redirected")
	}
	// The QR code is the own domain's address.
	if w := get(h, "GET", "adakitchen.ng", "/qr.png"); w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("qr: %d", w.Code)
	}
	want, _ := storefront.QRPNG("https://adakitchen.ng")
	if w := get(h, "GET", "adakitchen.ng", "/qr.png"); !bytes.Equal(w.Body.Bytes(), want) {
		t.Error("the QR code is not the own domain's address")
	}
	// A suspended page does not redirect.
	sus := live
	sus.Suspended = true
	f2.sites["ada-kitchen.shops.test"] = sus
	s3, _ := storefrontServer(t, samplePage("classic", 2), true)
	s3.Lookup = f2.lookup
	if w := get(s3.Handler(), "GET", "ada-kitchen.shops.test", "/"); w.Code != 410 {
		t.Errorf("suspended: %d", w.Code)
	}
}
