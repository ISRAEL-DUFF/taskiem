package api_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/time/rate"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/publicweb"
	"github.com/israel-duff/taskiem/engine/telegram/telegramtest"
)

// olWorld is a reach world whose form host serves "Your orders"
// pages, with an SMS provider for codes.
type olWorld struct {
	*reachWorld
	inv   *invoicing.Invoices
	host  http.Handler
	sms   *fakeSMS
	owner *client
	biz   uuid.UUID
}

func newOLWorld(t *testing.T) *olWorld {
	w := newReachWorld(t)
	inv := &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://" + reachFormHost, Messages: w.srv.Messages,
		Signal: w.env.Store.DeliverSignalOnce, Rails: &chatRails{}, Reach: w.srv.Reach, Chat: []string{"whatsapp", "telegram"}}
	inv.Answered = w.srv.InvoiceAnswered
	w.srv.Invoices = inv
	sms := &fakeSMS{}
	w.srv.CodeSMS = sms
	pp := w.env.DB.PublicPool(t, 2)
	host := &publicweb.Server{Lookup: publicweb.DBLookup(pp), Forms: publicweb.DBForms(pp), Reach: publicweb.DBReach(pp), Invoices: publicweb.DBInvoices(pp),
		OrdersLinks: publicweb.DBOrdersLinks{Pool: pp}, FormHost: reachFormHost, FormKeys: w.srv.ReachKeys, Logger: slog.New(slog.DiscardHandler),
		Views: formguard.NewLimiter(rate.Inf, 1, 100, time.Hour), OrdersCodes: formguard.NewLimiter(rate.Inf, 1, 100, time.Hour),
		OrdersChecks: formguard.NewLimiter(rate.Inf, 1, 100, time.Hour)}
	owner := w.tenant(t, "Ada Stores", "ada@ada.test")
	return &olWorld{reachWorld: w, inv: inv, host: host.Handler(), sms: sms, owner: owner, biz: tenantIDNamed(t, w.world, "Ada Stores")}
}

// get asks the form host for path with the cookies (a browser).
func (w *olWorld) get(t *testing.T, path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("GET", path, nil)
	r.Host = reachFormHost
	for _, c := range cookies {
		r.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	w.host.ServeHTTP(rec, r)
	return rec
}

func (w *olWorld) post(t *testing.T, path string, v url.Values, hdr ...string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("POST", path, strings.NewReader(v.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	r.Host = reachFormHost
	rec := httptest.NewRecorder()
	w.host.ServeHTTP(rec, r)
	return rec
}

func (w *olWorld) work(t *testing.T) {
	t.Helper()
	if err := w.srv.OrdersLinksTick(context.Background()); err != nil {
		t.Fatalf("orders links: %v", err)
	}
}

// linkUp makes phone ask Ada for updates on WhatsApp.
func (w *olWorld) linkWhatsApp(t *testing.T, phone string) {
	t.Helper()
	pageURL, _ := w.owner.must(200, "GET", "/v1/reach", nil)["page_url"].(string)
	path := strings.TrimPrefix(pageURL, "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/whatsapp", nil).Header().Get("Location"))
	if sent := w.whatsapp(t, phone, loc.Query().Get("text")); len(sent) != 1 {
		t.Fatalf("%s links: %+v", phone, sent)
	}
}

var (
	ordersLinkRe = regexp.MustCompile(`https://` + regexp.QuoteMeta(reachFormHost) + `/s/([A-Za-z0-9_-]{27})`)
	otpRe        = regexp.MustCompile(`^(\d{6}) is your verification code`)
)

func ordersToken(t *testing.T, text string) string {
	t.Helper()
	m := ordersLinkRe.FindStringSubmatch(text)
	if m == nil {
		t.Fatalf("no orders link in %q", text)
	}
	return m[1]
}

// sendInvoice makes and sends an invoice to phone, and answers its id.
func (w *olWorld) sendInvoice(t *testing.T, name, phone string, kobo int64, key string) string {
	t.Helper()
	x := w.owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": name, "phone": phone}, "amount_kobo": kobo})
	w.owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", key)
	return x["id"].(string)
}

func (w *olWorld) pay(t *testing.T, id string, kobo int64, ref string) {
	t.Helper()
	ctx := context.Background()
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, err := w.inv.CountPayment(ctx, tx, w.biz, id, invoicing.PaymentIn{AmountKobo: kobo, PaymentID: ref, How: "manual", By: "user:ada"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.srv.TellReceipts(ctx); err != nil {
		t.Fatal(err)
	}
}

// waCode is the last code WhatsApp sent phone.
func (w *olWorld) waCode(t *testing.T, phone string) string {
	t.Helper()
	msg := w.graph.Last(t, phone)
	m := otpRe.FindStringSubmatch(msg.Text)
	if msg.Type != "template" || msg.Template != "taskiem_otp" || m == nil {
		t.Fatalf("no code to %s: %+v", phone, msg)
	}
	return m[1]
}

func cookieOf(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == "__Secure-tko" {
			return c
		}
	}
	t.Fatalf("no cookie: %v", rec.Header())
	return nil
}

func (w *olWorld) audits(t *testing.T, action string) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = $2`, w.biz, action).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestOrdersLinkOnWhatsApp (invoices-and-money-log §6.9): a customer who
// takes a business's updates on WhatsApp gets their own orders link under
// its invoices and receipts and when they write "my orders"; a browser
// sees their sales only with the code sent to that WhatsApp, is then
// remembered, and another browser needs its own code.
func TestOrdersLinkOnWhatsApp(t *testing.T) {
	w := newOLWorld(t)
	ctx := context.Background()
	const chidi = "+2348039998888"
	w.linkWhatsApp(t, chidi)

	// The invoice on WhatsApp carries the link on its own line; its two
	// reply buttons stay.
	id := w.sendInvoice(t, "Chidi Okafor", "0803 999 8888", 4200000, "send-chidi")
	w.tick(t)
	msg := w.graph.Last(t, chidi)
	if len(msg.Buttons) != 2 || !strings.Contains(msg.Text, "Your orders with Ada Stores: https://"+reachFormHost+"/s/") {
		t.Fatalf("the invoice: %+v", msg)
	}
	token := ordersToken(t, msg.Text)
	// The receipt too: the same link, one per customer.
	w.pay(t, id, 3000000, "cash-1")
	w.tick(t)
	msg = w.graph.Last(t, chidi)
	if !strings.Contains(msg.Text, "View receipt: ") || ordersToken(t, msg.Text) != token {
		t.Fatalf("the receipt: %+v", msg)
	}
	// "my orders" (and its other words) answers with it.
	for _, words := range []string{"my orders", "Receipts?", "abeg my orders"} {
		got := w.whatsapp(t, chidi, words)
		if len(got) != 1 || !strings.Contains(got[0].Text, "Here are all your orders, invoices and receipts with Ada Stores. The link is for you only.") ||
			ordersToken(t, got[0].Text) != token {
			t.Fatalf("%q: %+v", words, got)
		}
	}
	var links int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM orders_links WHERE tenant_id = $1`, w.biz).Scan(&links); err != nil || links != 1 {
		t.Fatalf("links %d %v", links, err)
	}
	if w.audits(t, "orders_link.made") != 1 {
		t.Fatal("the link's making is not audited")
	}

	base := "/s/" + token
	// A browser with no cookie: who it is for, where the code goes; no
	// sale.
	rec := w.get(t, base)
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "Is this you?") || !strings.Contains(body, "Your orders · Chidi O.") ||
		!strings.Contains(body, "your WhatsApp, the number ending 8888") || strings.Contains(body, "INV-0001") || strings.Contains(body, "42,000") {
		t.Fatalf("the code page %d: %s", rec.Code, body)
	}
	if rec.Header().Get("Set-Cookie") != "" || rec.Header().Get("X-Robots-Tag") != "noindex" {
		t.Fatalf("headers: %v", rec.Header())
	}
	// A sale's page, a PDF: the code first.
	if rec := w.get(t, base+"/sales/"+id); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != base {
		t.Fatalf("a sale without the code: %d %v", rec.Code, rec.Header())
	}
	// A form from another site does nothing.
	if rec := w.post(t, base+"/code", url.Values{}, "Sec-Fetch-Site", "cross-site"); rec.Code != http.StatusSeeOther {
		t.Fatalf("cross-site: %d", rec.Code)
	}
	// The code goes to Chidi's WhatsApp, never on the page.
	if rec := w.post(t, base+"/code", url.Values{}); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != base+"?sent=1" {
		t.Fatalf("send: %d %v", rec.Code, rec.Header())
	}
	w.work(t)
	code := w.waCode(t, chidi)
	rec = w.get(t, base+"?sent=1")
	if body := rec.Body.String(); !strings.Contains(body, "We sent a 6-digit code to your WhatsApp, the number ending 8888") || strings.Contains(body, code) ||
		!strings.Contains(body, `data-wait="`) || !strings.Contains(body, "This phone will be remembered for 30 days.") {
		t.Fatalf("the code sent: %s", body)
	}
	// Another within the minute: no new code.
	before := len(w.graph.Sent(chidi))
	w.post(t, base+"/code", url.Values{})
	w.work(t)
	if len(w.graph.Sent(chidi)) != before {
		t.Fatal("a second code within the minute")
	}
	// A wrong code; the right one remembers the browser.
	if rec := w.post(t, base+"/verify", url.Values{"code": {ordersWrongCode(code)}}); rec.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(rec.Body.String(), "That code is not right") {
		t.Fatalf("wrong: %d %s", rec.Code, rec.Body.String())
	}
	rec = w.post(t, base+"/verify", url.Values{"code": {code}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("right: %d %s", rec.Code, rec.Body.String())
	}
	cookie := cookieOf(t, rec)
	if cookie.Path != base || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != 30*24*3600 {
		t.Fatalf("cookie: %+v", cookie)
	}
	// The code is used once.
	if rec := w.post(t, base+"/verify", url.Values{"code": {code}}); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("a used code: %d", rec.Code)
	}
	// The sales were worked out by the api role while the code went.
	rec = w.get(t, base, cookie)
	body = rec.Body.String()
	for _, want := range []string{"Ordered", "₦42,000", "Paid", "₦30,000", "Still to pay", "₦12,000", "Your credit", "INV-0001", "₦12,000 left",
		"Search a reference or item", ">To pay<", ">Cancelled<", "Get the Taskiem app", "Your orders · Chidi O."} {
		if !strings.Contains(body, want) {
			t.Fatalf("the list lacks %q: %s", want, body)
		}
	}
	// Filters and search.
	if b := w.get(t, base+"?f=paid", cookie).Body.String(); strings.Contains(b, "INV-0001") || !strings.Contains(b, "Nothing here.") {
		t.Fatalf("paid: %s", b)
	}
	if b := w.get(t, base+"?f=to_pay&q=inv-0001", cookie).Body.String(); !strings.Contains(b, "INV-0001") {
		t.Fatalf("to pay, searched: %s", b)
	}
	if b := w.get(t, base+"?q=nothing-like-it", cookie).Body.String(); !strings.Contains(b, "Nothing found") {
		t.Fatalf("searched: %s", b)
	}
	// The sale: what happened, its PDFs, Pay on the invoice's own page.
	rec = w.get(t, base+"/sales/"+id, cookie)
	body = rec.Body.String()
	for _, want := range []string{"Ada Stores · invoice INV-0001", "₦42,000", "₦12,000 still to pay", "Invoiced", "Part paid", "What happened",
		"View invoice PDF", "View receipt PDF", "Pay ₦12,000", "https://" + reachFormHost + "/i/", "Download all"} {
		if !strings.Contains(body, want) {
			t.Fatalf("the sale lacks %q: %s", want, body)
		}
	}
	// A PDF is drawn when asked.
	pdfPath := base + "/sales/" + id + "/invoice/" + id + "/pdf"
	if rec := w.get(t, pdfPath, cookie); rec.Code != http.StatusAccepted || !strings.Contains(rec.Body.String(), "Preparing your PDF") {
		t.Fatalf("pdf asked: %d %s", rec.Code, rec.Body.String())
	}
	w.work(t)
	rec = w.get(t, pdfPath, cookie)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/pdf" || !strings.HasPrefix(rec.Body.String(), "%PDF") {
		t.Fatalf("pdf: %d %v", rec.Code, rec.Header())
	}
	w.get(t, base+"/sales/"+id+"/pdf", cookie)
	w.work(t)
	if rec := w.get(t, base+"/sales/"+id+"/pdf", cookie); rec.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("download all: %d %s", rec.Code, rec.Body.String())
	}
	// Another sale's id, another document: nothing.
	if rec := w.get(t, base+"/sales/"+uuid.NewString(), cookie); rec.Code != http.StatusNotFound {
		t.Fatalf("another sale: %d", rec.Code)
	}
	if rec := w.get(t, base+"/sales/"+id+"/receipt/"+uuid.NewString()+"/pdf", cookie); rec.Code != http.StatusNotFound {
		t.Fatalf("another receipt: %d", rec.Code)
	}

	// Efe's sales are not Chidi's: her link is her own, and Chidi's
	// cookie does not open it.
	const efe = "+2348031112222"
	w.linkWhatsApp(t, efe)
	w.sendInvoice(t, "Efe Bello", "0803 111 2222", 500000, "send-efe")
	w.tick(t)
	efeToken := ordersToken(t, w.graph.Last(t, efe).Text)
	if efeToken == token {
		t.Fatal("one link for two customers")
	}
	forged := *cookie
	forged.Path = "/s/" + efeToken
	if rec := w.get(t, "/s/"+efeToken, &forged); !strings.Contains(rec.Body.String(), "Is this you?") || strings.Contains(rec.Body.String(), "INV-0002") {
		t.Fatalf("Chidi's cookie on Efe's link: %s", rec.Body.String())
	}
	if b := w.get(t, base, cookie).Body.String(); strings.Contains(b, "INV-0002") {
		t.Fatalf("Efe's invoice on Chidi's page: %s", b)
	}

	// Another browser needs its own code; five wrong codes lock the link's
	// codes for an hour (Chidi's own browser still opens it).
	w.post(t, base+"/code", url.Values{})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE orders_link_codes SET created_at = created_at - interval '2 minutes'`); err != nil {
		t.Fatal(err)
	}
	if rec := w.post(t, base+"/code", url.Values{}); rec.Header().Get("Location") != base+"?sent=1" {
		t.Fatalf("a new code: %d %v", rec.Code, rec.Header())
	}
	w.work(t)
	code = w.waCode(t, chidi)
	for i := range 4 {
		rec := w.post(t, base+"/verify", url.Values{"code": {ordersWrongCode(code)}})
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("wrong %d: %d", i, rec.Code)
		}
		if i == 3 && !strings.Contains(rec.Body.String(), "One more wrong code and this link locks for an hour") {
			t.Fatalf("the fourth: %s", rec.Body.String())
		}
	}
	rec = w.post(t, base+"/verify", url.Values{"code": {ordersWrongCode(code)}})
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "This link is locked for") {
		t.Fatalf("the fifth: %d %s", rec.Code, rec.Body.String())
	}
	if rec := w.post(t, base+"/verify", url.Values{"code": {code}}); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("the right code while locked: %d", rec.Code)
	}
	if rec := w.post(t, base+"/code", url.Values{}); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("a code while locked: %d", rec.Code)
	}
	if b := w.get(t, base, cookie).Body.String(); !strings.Contains(b, "INV-0001") {
		t.Fatalf("the remembered browser while locked: %s", b)
	}
	// An hour later: codes again; one left over ten minutes is expired.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE orders_links SET locked_until = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE orders_link_codes SET created_at = created_at - interval '2 minutes'`); err != nil {
		t.Fatal(err)
	}
	w.post(t, base+"/code", url.Values{})
	w.work(t)
	code = w.waCode(t, chidi)
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE orders_link_codes SET expires_at = now() - interval '1 second' WHERE used_at IS NULL`); err != nil {
		t.Fatal(err)
	}
	if rec := w.post(t, base+"/verify", url.Values{"code": {code}}); !strings.Contains(rec.Body.String(), "That code has expired") {
		t.Fatalf("expired: %d %s", rec.Code, rec.Body.String())
	}
	w.work(t)
	if w.audits(t, "orders_link.code_sent") < 3 || w.audits(t, "orders_link.opened") != 1 || w.audits(t, "orders_link.locked") != 1 {
		t.Fatalf("audit: sent %d, opened %d, locked %d", w.audits(t, "orders_link.code_sent"), w.audits(t, "orders_link.opened"), w.audits(t, "orders_link.locked"))
	}

	// The business turns Chidi's link off: the page says so, "my orders"
	// is answered as before, no message carries it.
	who := "/v1/customer-sales/invoice:" + id + "/orders-link"
	if got := w.owner.must(200, "GET", who, nil); got["available"] != true || got["on"] != true || got["made"] != true {
		t.Fatalf("the switch: %v", got)
	}
	if got := w.owner.must(200, "PUT", who, map[string]any{"on": false}); got["on"] != false {
		t.Fatalf("off: %v", got)
	}
	rec = w.get(t, base, cookie)
	if rec.Code != http.StatusGone || !strings.Contains(rec.Body.String(), "This link is off") || !strings.Contains(rec.Body.String(), "Ask Ada Stores on WhatsApp.") || strings.Contains(rec.Body.String(), "INV-0001") {
		t.Fatalf("off: %d %s", rec.Code, rec.Body.String())
	}
	if got := w.whatsapp(t, chidi, "my orders"); len(got) != 1 || strings.Contains(got[0].Text, "/s/") {
		t.Fatalf("my orders, off: %+v", got)
	}
	w.sendInvoice(t, "Chidi Okafor", "0803 999 8888", 100000, "send-chidi-2")
	w.tick(t)
	if msg := w.graph.Last(t, chidi); strings.Contains(msg.Text, "/s/") {
		t.Fatalf("an invoice while off: %+v", msg)
	}
	// On again: a new link; the old one and its browsers open nothing.
	w.owner.must(200, "PUT", who, map[string]any{"on": true})
	got := w.whatsapp(t, chidi, "my orders")
	if len(got) != 1 || ordersToken(t, got[0].Text) == token {
		t.Fatalf("on again: %+v", got)
	}
	if rec := w.get(t, base, cookie); rec.Code != http.StatusNotFound {
		t.Fatalf("the old link: %d", rec.Code)
	}
	newBase := "/s/" + ordersToken(t, got[0].Text)
	moved := *cookie
	moved.Path = newBase
	if b := w.get(t, newBase, &moved).Body.String(); !strings.Contains(b, "Is this you?") {
		t.Fatalf("the old cookie on the new link: %s", b)
	}
	if w.audits(t, "orders_link.off") != 1 || w.audits(t, "orders_link.on") != 1 {
		t.Fatal("the switch is not audited")
	}
}

// wrongCode is a six-digit code that is not code.
func ordersWrongCode(code string) string {
	if code == "000000" {
		return "111111"
	}
	return "000000"
}

// TestOrdersLinkOnTelegramAndBySMS: Telegram's messages carry the link as
// a button and its codes go to the chat; a customer reached by SMS gets it
// in the receipt's words and its codes by SMS.
func TestOrdersLinkOnTelegramAndBySMS(t *testing.T) {
	w := newOLWorld(t)
	ctx := context.Background()
	pageURL, _ := w.owner.must(200, "GET", "/v1/reach", nil)["page_url"].(string)
	path := strings.TrimPrefix(pageURL, "https://"+reachFormHost)
	loc, _ := url.Parse(w.page(t, path+"/telegram", nil).Header().Get("Location"))
	const bola = int64(7002)
	w.telegram(t, bola, func(id int64) []byte { return telegramtest.Start(id, bola, "", loc.Query().Get("start")) })
	w.telegram(t, bola, func(id int64) []byte { return telegramtest.ContactMessage(id, bola, "+2348031234567", bola) })

	id := w.sendInvoice(t, "Bola Ade", "08031234567", 1000000, "send-bola")
	w.tick(t)
	call := w.bot.Last(t, bola)
	if len(call.Keyboard) != 3 || call.Keyboard[2][0].Text != "Your orders with Ada Stores" || !ordersLinkRe.MatchString(call.Keyboard[2][0].URL) {
		t.Fatalf("the invoice on Telegram: %+v", call)
	}
	token := ordersLinkRe.FindStringSubmatch(call.Keyboard[2][0].URL)[1]
	w.pay(t, id, 1000000, "cash-bola")
	w.tick(t)
	call = w.bot.Last(t, bola)
	if n := len(call.Keyboard); n < 2 || call.Keyboard[n-1][0].Text != "Your orders with Ada Stores" || call.Keyboard[n-2][0].Text != "View receipt" {
		t.Fatalf("the receipt on Telegram: %+v", call)
	}
	got := w.telegram(t, bola, func(id int64) []byte { return telegramtest.Message(id, bola, "", "My orders") })
	if len(got) != 1 || !strings.Contains(got[0].Text, "Here are all your orders, invoices and receipts with Ada Stores") || len(got[0].Keyboard) != 1 ||
		ordersLinkRe.FindStringSubmatch(got[0].Keyboard[0][0].URL)[1] != token {
		t.Fatalf("my orders on Telegram: %+v", got)
	}
	base := "/s/" + token
	if b := w.get(t, base).Body.String(); !strings.Contains(b, "your Telegram") || strings.Contains(b, "ending") {
		t.Fatalf("Telegram's code page: %s", b)
	}
	w.post(t, base+"/code", url.Values{})
	w.work(t)
	last := w.bot.Last(t, bola)
	code := regexp.MustCompile(`^\[?.*?(\d{6}) is your code to see your orders with Ada Stores`).FindStringSubmatch(last.Text)
	if code == nil {
		t.Fatalf("the code on Telegram: %+v", last)
	}
	rec := w.post(t, base+"/verify", url.Values{"code": {code[1]}})
	cookie := cookieOf(t, rec)
	w.work(t)
	if b := w.get(t, base, cookie).Body.String(); !strings.Contains(b, "INV-0001") || !strings.Contains(b, "Paid") {
		t.Fatalf("Bola's list: %s", b)
	}

	// Efe is reached by no chat: the receipt by SMS has her link, and her
	// codes go by SMS.
	y := w.sendInvoice(t, "Efe Bello", "0803 111 2222", 500000, "send-efe")
	w.pay(t, y, 500000, "cash-efe")
	var text string
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		var raw []byte
		if err := tx.QueryRow(ctx, `SELECT body FROM platform_messages WHERE channel = 'sms' AND dedup_key LIKE 'rct:%' ORDER BY created_at DESC LIMIT 1`).Scan(&raw); err != nil {
			rows, _ := w.env.DB.Admin.Query(ctx, `SELECT channel, purpose, dedup_key, body IS NOT NULL FROM platform_messages`)
			for rows.Next() {
				var a, b, c string
				var d bool
				_ = rows.Scan(&a, &b, &c, &d)
				t.Log(a, b, c, d)
			}
			return err
		}
		var env map[string]any
		if err := json.Unmarshal(raw, &env); err != nil {
			return err
		}
		v, err := w.env.Vault.OpenTx(ctx, tx, w.biz, env)
		if err != nil {
			return err
		}
		text, _ = v.(map[string]any)["text"].(string)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "Your orders with Ada Stores: https://"+reachFormHost+"/s/") {
		t.Fatalf("the SMS receipt: %q", text)
	}
	efe := "/s/" + ordersToken(t, text)
	if b := w.get(t, efe).Body.String(); !strings.Contains(b, "your phone by SMS, the number ending 2222") || !strings.Contains(b, "Your orders · Efe B.") {
		t.Fatalf("Efe's code page: %s", b)
	}
	w.post(t, efe+"/code", url.Values{})
	w.work(t)
	if c := w.sms.code(t, "+2348031112222"); len(c) != 6 {
		t.Fatalf("Efe's code by SMS: %q", c)
	}
}

// TestOrdersLinkCodesPerAddress: one client address asks for at most five
// codes in ten minutes across links (the database counts it, for every
// replica of the form host).
func TestOrdersLinkCodesPerAddress(t *testing.T) {
	w := newOLWorld(t)
	var bases []string
	for i, phone := range []string{"+2348030000011", "+2348030000012", "+2348030000013", "+2348030000014", "+2348030000015", "+2348030000016"} {
		w.linkWhatsApp(t, phone)
		w.sendInvoice(t, "Customer", phone, 100000, "s"+phone)
		w.tick(t)
		bases = append(bases, "/s/"+ordersToken(t, w.graph.Last(t, phone).Text))
		_ = i
	}
	for i, b := range bases {
		rec := w.post(t, b+"/code", url.Values{})
		if i < 5 && rec.Code != http.StatusSeeOther {
			t.Fatalf("code %d: %d %s", i, rec.Code, rec.Body.String())
		}
		if i == 5 && (rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "Too many codes have been asked for from this connection")) {
			t.Fatalf("the sixth: %d %s", rec.Code, rec.Body.String())
		}
	}
}

// TestOrdersLinkIsolation: the public role reads links only through their
// functions, a link by its token's hash alone; a business sees only its
// own links, and never a token or an address in the clear.
func TestOrdersLinkIsolation(t *testing.T) {
	w := newOLWorld(t)
	ctx := context.Background()
	const chidi = "+2348039998888"
	w.linkWhatsApp(t, chidi)
	w.sendInvoice(t, "Chidi Okafor", "0803 999 8888", 100000, "send-chidi")
	w.tick(t)
	token := ordersToken(t, w.graph.Last(t, chidi).Text)
	pp := w.env.DB.PublicPool(t, 1)
	for _, table := range []string{"orders_links", "orders_link_codes", "orders_link_pdfs", "orders_link_events"} {
		if _, err := pp.Exec(ctx, `SELECT count(*) FROM `+table); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Fatalf("the public role reads %s: %v", table, err)
		}
	}
	var n int
	if err := pp.QueryRow(ctx, `SELECT count(*) FROM taskiem_public_orders_link($1)`, []byte("0123456789abcdef0123456789abcdef")).Scan(&n); err != nil || n != 0 {
		t.Fatalf("a made-up hash: %d %v", n, err)
	}
	// The worker's functions are not the public role's.
	if _, err := pp.Exec(ctx, `SELECT * FROM taskiem_orders_link_codes_claim(1)`); err == nil {
		t.Fatal("the public role claims codes")
	}
	// Sealed at rest.
	var raw string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT token::text || address::text FROM orders_links`).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(raw, token) || strings.Contains(raw, "8039998888") {
		t.Fatalf("in the clear: %s", raw)
	}
	// Another business sees none of Ada's.
	w.tenant(t, "Other", "o@other.test")
	other := tenantIDNamed(t, w.world, "Other")
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{other}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM orders_links`).Scan(&n)
	}); err != nil || n != 0 {
		t.Fatalf("another business sees %d links: %v", n, err)
	}
	// The switch is the business's: a customer with no phone has none.
	chat := w.owner.must(200, "GET", "/v1/customer-sales/invoice:INV-0001/orders-link", nil)
	if chat["available"] != true || chat["on"] != true {
		t.Fatalf("the switch: %v", chat)
	}
}
