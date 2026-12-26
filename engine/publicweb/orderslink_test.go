package publicweb

import (
	"bytes"
	"context"
	"encoding/base64"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/time/rate"

	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/forms"
	"github.com/israel-duff/taskiem/engine/orderslink"
)

// fakeOrders is OrdersLinks in memory: one link, its codes by hash.
type fakeOrders struct {
	token string
	link  OrdersLink
	codes map[string]bool // code hashes waiting
	asked int
	pdfs  map[string][]byte
	keys  forms.Keys
	last  string // the last code asked for, as the api role opens it
}

func (f *fakeOrders) Link(_ context.Context, h []byte) (OrdersLink, bool, error) {
	if !bytes.Equal(h, orderslink.TokenHash(f.token)) {
		return OrdersLink{}, false, nil
	}
	return f.link, true, nil
}

func (f *fakeOrders) AskCode(_ context.Context, h, code, payload, _ []byte) (string, error) {
	f.asked++
	var c orderslink.Code
	if err := f.keys.Open(orderslink.CodeAAD(f.link.ID), payload, &c); err != nil {
		return "", err
	}
	f.last = c.Code
	if f.codes == nil {
		f.codes = map[string]bool{}
	}
	f.codes[string(code)] = true
	now := time.Now()
	f.link.CodeAt, f.link.CodeLive = &now, true
	return "ok", nil
}

func (f *fakeOrders) CheckCode(_ context.Context, h, code []byte) (string, error) {
	if f.codes[string(code)] {
		delete(f.codes, string(code))
		return "ok", nil
	}
	return "wrong", nil
}

func (f *fakeOrders) Refresh(context.Context, []byte) error { return nil }

func (f *fakeOrders) PDF(_ context.Context, _ []byte, what string) ([]byte, string, bool, bool, error) {
	p, ok := f.pdfs[what]
	return p, "Invoice-INV-0024", ok, false, nil
}

// ordersSample is a view as drawn: Ada's Kitchen's sales to Chidi.
func ordersSample(t *testing.T) orderslink.View {
	t.Helper()
	at := func(s string) time.Time {
		x, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	inv := uuid.MustParse("6b1f0b52-79b4-4b1e-9a51-0e2d5d0c1a01")
	rct := uuid.MustParse("6b1f0b52-79b4-4b1e-9a51-0e2d5d0c1a02")
	return orderslink.View{At: time.Now(), Customer: "Chidi O.", WhatsApp: "https://wa.me/2348031234567",
		Totals: orderslink.Totals{Sales: 9, SoldKobo: 15270000, PaidKobo: 14070000, Receipts: 11, OwedKobo: 1200000, OwedSales: 1},
		Sales: []orderslink.Sale{
			{ID: uuid.NewString(), Kind: "invoice", Title: "Invoice INV-0031", Reference: "INV-0031", What: "Party tray for 50 guests", At: at("2026-12-12T11:14:00Z"),
				AmountKobo: 8500000, PaidKobo: 8500000, State: "paid", Search: "inv-0031 party tray", Invoiced: true, PaidBar: "full"},
			{ID: uuid.NewString(), Kind: "order", Title: "Order P-W4N8T2", Reference: "P-W4N8T2", What: "Jollof rice & chicken × 2", At: at("2026-12-09T11:14:00Z"),
				AmountKobo: 1000000, PaidKobo: 1000000, State: "paid", Search: "p-w4n8t2 jollof", Ordered: true, PaidBar: "full"},
			{ID: inv.String(), Kind: "invoice", Title: "Invoice INV-0024", Reference: "INV-0024", What: "Small chops, office party", At: at("2026-11-28T09:15:00Z"),
				AmountKobo: 4200000, PaidKobo: 3000000, LeftKobo: 1200000, State: "part_paid", Search: "inv-0024 small chops", Invoiced: true, PaidBar: "part",
				Pay: "https://forms.taskiem.test/i/abc",
				Steps: []orderslink.Step{
					{Kind: "invoice", At: at("2026-11-28T09:15:00Z"), Title: "Invoice INV-0024", Words: "Sent · due 5 Dec 2026",
						Rows: []orderslink.Row{{Label: "Small chops × 120", AmountKobo: 3600000}, {Label: "Delivery", AmountKobo: 600000}},
						Doc:  &orderslink.Doc{Type: "invoice", Number: "INV-0024", What: "invoice/" + inv.String()}},
					{Kind: "payment", At: at("2026-11-30T15:02:00Z"), Title: "Paid · receipt RCT-2026-0098", Words: "₦30,000 · by transfer, Wema Bank",
						Rows: []orderslink.Row{{Label: "Still to pay after", AmountKobo: 1200000}},
						Doc:  &orderslink.Doc{Type: "receipt", Number: "RCT-2026-0098", What: "receipt/" + rct.String()}},
				}},
			{ID: uuid.NewString(), Kind: "order", Title: "Order P-C2J7M5", Reference: "P-C2J7M5", What: "Pepper soup × 3", At: at("2026-11-15T11:14:00Z"),
				AmountKobo: 1050000, PaidKobo: 1050000, State: "paid", Ordered: true, PaidBar: "full"},
			{ID: uuid.NewString(), Kind: "order", Title: "Order P-L9D3Q8", Reference: "P-L9D3Q8", What: "Fried rice & turkey", At: at("2026-11-02T11:14:00Z"),
				AmountKobo: 520000, State: "cancelled", Ordered: true, PaidBar: "none"},
		}}
}

func ordersServer(t *testing.T) (*Server, *fakeOrders, forms.Keys) {
	t.Helper()
	keys, err := forms.NewKeys(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	token, _ := orderslink.NewToken()
	f := &fakeOrders{token: token, pdfs: map[string][]byte{}, keys: keys}
	f.link = OrdersLink{ID: uuid.New(), Tenant: uuid.New(), Business: "Ada’s Kitchen"}
	face, _ := keys.Seal(orderslink.FaceAAD(f.link.ID), orderslink.Face{Customer: "Chidi O.", Channel: "whatsapp", Hint: "2222"})
	f.link.Face = face
	view, err := keys.Seal(orderslink.ViewAAD(f.link.ID), ordersSample(t))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	f.link.View, f.link.ViewAt = view, &now
	s := &Server{Lookup: func(context.Context, string) (Site, bool, error) { return Site{}, false, nil }, FormHost: formHost, FormKeys: &keys,
		OrdersLinks: f, Logger: slog.New(slog.DiscardHandler), Views: formguard.NewLimiter(rate.Inf, 1, 100, time.Hour)}
	return s, f, keys
}

func ordersDo(t *testing.T, h http.Handler, method, path, host string, form url.Values, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if form != nil {
		r = httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	r.Host = host
	for _, c := range cookies {
		r.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

// TestOrdersLinkPages: the code page shows who and where, never sales; a
// right code sets the page's one cookie (only on the form host, for the
// link's own path); a forged or another link's cookie opens nothing; the
// list, a sale and its PDF are as drawn. With ORDERS_RENDER_DIR set, the
// pages are written there to be looked at.
func TestOrdersLinkPages(t *testing.T) {
	s, f, keys := ordersServer(t)
	h := s.Handler()
	base := "/s/" + f.token
	dir := os.Getenv("ORDERS_RENDER_DIR")
	save := func(name, body string) {
		// The public policy runs no inline style or script.
		if strings.Contains(body, " style=") || strings.Contains(body, "<script>") || len(body) > maxPageHTML {
			t.Fatalf("%s: inline style or script, or too big", name)
		}
		if dir == "" {
			return
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	rec := ordersDo(t, h, "GET", base, formHost, nil)
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "Is this you?") || !strings.Contains(body, "Ada’s Kitchen") || !strings.Contains(body, "Your orders · Chidi O.") ||
		!strings.Contains(body, "We will send a 6-digit code to your WhatsApp, the number ending 2222") || strings.Contains(body, "INV-0024") {
		t.Fatalf("the code page: %d %s", rec.Code, body)
	}
	save("code-ask.html", body)
	// The code is sent and never shown.
	rec = ordersDo(t, h, "POST", base+"/code", formHost, url.Values{})
	if rec.Code != http.StatusSeeOther || f.asked != 1 {
		t.Fatalf("send: %d %d", rec.Code, f.asked)
	}
	rec = ordersDo(t, h, "GET", base+"?sent=1", formHost, nil)
	body = rec.Body.String()
	if !strings.Contains(body, "We sent a 6-digit code to your WhatsApp, the number ending 2222. Enter it to see your orders.") ||
		!strings.Contains(body, `autocomplete="one-time-code"`) || !strings.Contains(body, "Send again") || !strings.Contains(body, "in 1:00") && !strings.Contains(body, "in 0:5") {
		t.Fatalf("the code sent: %s", body)
	}
	save("code.html", body)
	// The right code: the cookie.
	code := f.last
	if !f.codes[string(keys.CodeHash(orderslink.CodeScope(f.link.ID), code))] || strings.Contains(body, code) {
		t.Fatalf("the code %q", code)
	}
	rec = ordersDo(t, h, "POST", base+"/verify", formHost, url.Values{"code": {"12 34 5"}})
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "The code is the 6 digits we sent you.") {
		t.Fatalf("a short code: %d", rec.Code)
	}
	rec = ordersDo(t, h, "POST", base+"/verify", formHost, url.Values{"code": {code}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("verify: %d %s", rec.Code, rec.Body.String())
	}
	var cookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == ordersCookie {
			cookie = c
		}
	}
	if cookie == nil || cookie.Path != base || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie: %+v", rec.Header())
	}
	// The list, as drawn.
	rec = ordersDo(t, h, "GET", base, formHost, nil, cookie)
	body = rec.Body.String()
	for _, want := range []string{"₦152,700", "9 sales", "₦140,700", "11 receipts", "tile warn", "₦12,000", "December 2026", "November 2026",
		"Party tray for 50 guests", "INV-0031 · 12 Dec", "₦12,000 left", `class="struck"`, "Cancelled", "Get the Taskiem app"} {
		if !strings.Contains(body, want) {
			t.Fatalf("the list lacks %q: %s", want, body)
		}
	}
	save("list.html", body)
	if b := ordersDo(t, h, "GET", base+"?f=to_pay", formHost, nil, cookie).Body.String(); strings.Contains(b, "INV-0031") || !strings.Contains(b, "INV-0024") {
		t.Fatalf("to pay: %s", b)
	}
	if b := ordersDo(t, h, "GET", base+"?q=jollof", formHost, nil, cookie).Body.String(); !strings.Contains(b, "P-W4N8T2") || strings.Contains(b, "INV-0024") {
		t.Fatalf("search: %s", b)
	}
	if b := ordersDo(t, h, "GET", base+"?q=12000", formHost, nil, cookie).Body.String(); !strings.Contains(b, "INV-0024") {
		t.Fatalf("an amount: %s", b)
	}
	// A sale.
	sale := ordersSample(t).Sales[2].ID
	rec = ordersDo(t, h, "GET", base+"/sales/"+sale, formHost, nil, cookie)
	body = rec.Body.String()
	for _, want := range []string{"Ada’s Kitchen · invoice INV-0024 · 28 Nov", "Small chops, office party", "₦42,000", "₦12,000 still to pay", "Invoiced", "Part paid",
		"What happened", "View invoice PDF", "View receipt PDF", "Still to pay", "https://wa.me/2348031234567", "Pay ₦12,000", "https://forms.taskiem.test/i/abc"} {
		if !strings.Contains(body, want) {
			t.Fatalf("the sale lacks %q: %s", want, body)
		}
	}
	save("sale.html", body)
	// Its PDF: waiting, then made.
	what := sale + "/invoice/" + sale
	rec = ordersDo(t, h, "GET", base+"/sales/"+what+"/pdf", formHost, nil, cookie)
	if rec.Code != http.StatusAccepted || !strings.Contains(rec.Body.String(), "Preparing your PDF") {
		t.Fatalf("pdf waiting: %d %s", rec.Code, rec.Body.String())
	}
	save("pdf-wait.html", rec.Body.String())
	sealed, _ := keys.SealBytes(orderslink.PDFAAD(f.link.ID, what), []byte("%PDF-1.4 x"))
	f.pdfs[what] = sealed
	rec = ordersDo(t, h, "GET", base+"/sales/"+what+"/pdf", formHost, nil, cookie)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/pdf" || rec.Body.String() != "%PDF-1.4 x" {
		t.Fatalf("pdf: %d %v", rec.Code, rec.Header())
	}
	// A document not of the sale: none.
	if rec := ordersDo(t, h, "GET", base+"/sales/"+sale+"/receipt/"+uuid.NewString()+"/pdf", formHost, nil, cookie); rec.Code != http.StatusNotFound {
		t.Fatalf("another receipt: %d", rec.Code)
	}

	// A forged cookie, one expired, one for another link: the code page.
	// The forged one flips every bit of a byte of the MAC, so it never
	// spells the same cookie (changing the last characters to "AA" did,
	// when the MAC's last byte was 0).
	forged := *cookie
	raw, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil || len(raw) != 40 {
		t.Fatalf("the cookie: %v %d", err, len(raw))
	}
	raw[20] ^= 0xff
	forged.Value = base64.RawURLEncoding.EncodeToString(raw)
	other := *cookie
	exp := time.Now().Add(time.Hour).Unix()
	other.Value = cookieValue(exp, s.ordersCookieMAC(orderslink.TokenHash("x"), f.link.ID, exp))
	old := *cookie
	past := time.Now().Add(-time.Minute).Unix()
	old.Value = cookieValue(past, s.ordersCookieMAC(orderslink.TokenHash(f.token), f.link.ID, past))
	for name, c := range map[string]*http.Cookie{"forged": &forged, "another link's": &other, "expired": &old} {
		if b := ordersDo(t, h, "GET", base, formHost, nil, c).Body.String(); !strings.Contains(b, "Is this you?") {
			t.Fatalf("a %s cookie: %s", name, b)
		}
		if rec := ordersDo(t, h, "GET", base+"/sales/"+sale, formHost, nil, c); rec.Code != http.StatusSeeOther {
			t.Fatalf("a %s cookie on a sale: %d", name, rec.Code)
		}
	}

	// Locked, off, unknown.
	until := time.Now().Add(40 * time.Minute)
	f.link.LockedUntil = &until
	rec = ordersDo(t, h, "GET", base, formHost, nil)
	if !strings.Contains(rec.Body.String(), "Too many wrong codes. This link is locked for 40 minutes") || strings.Contains(rec.Body.String(), "Send me a code") {
		t.Fatalf("locked: %s", rec.Body.String())
	}
	save("locked.html", rec.Body.String())
	f.link.LockedUntil = nil
	f.link.Off = true
	rec = ordersDo(t, h, "GET", base, formHost, nil, cookie)
	if rec.Code != http.StatusGone || !strings.Contains(rec.Body.String(), "This link is off") || !strings.Contains(rec.Body.String(), "Ask Ada’s Kitchen on WhatsApp.") {
		t.Fatalf("off: %d %s", rec.Code, rec.Body.String())
	}
	save("off.html", rec.Body.String())
	if rec := ordersDo(t, h, "GET", "/s/"+strings.Repeat("A", 27), formHost, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown: %d", rec.Code)
	}
}

// TestOrdersLinkCookieOnlyThere: the public host lets its one cookie
// through on the form host's /s/ pages only; any other is dropped.
func TestOrdersLinkCookieOnlyThere(t *testing.T) {
	s := &Server{Logger: slog.New(slog.DiscardHandler), FormHost: formHost}
	set := func(name string) http.Handler {
		return s.noCookies(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.SetCookie(w, &http.Cookie{Name: name, Value: "1"})
			http.SetCookie(w, &http.Cookie{Name: "track", Value: "1"})
			_, _ = w.Write([]byte("ok"))
		}))
	}
	for _, c := range []struct {
		host, path, name string
		want             int
	}{
		{formHost, "/s/abc", ordersCookie, 1},
		{formHost, "/f/abc", ordersCookie, 0},
		{"shop.example.com", "/s/abc", ordersCookie, 0},
		{formHost, "/s/abc", "track2", 0},
	} {
		rec := ordersDo(t, set(c.name), "GET", c.path, c.host, nil)
		if got := len(rec.Result().Cookies()); got != c.want {
			t.Fatalf("%+v: %d cookies %v", c, got, rec.Header())
		}
	}
}

func cookieValue(exp int64, mac []byte) string {
	raw := make([]byte, 8, 40)
	for i := 7; i >= 0; i-- {
		raw[i] = byte(exp)
		exp >>= 8
	}
	raw = append(raw, mac...)
	return base64.RawURLEncoding.EncodeToString(raw)
}
