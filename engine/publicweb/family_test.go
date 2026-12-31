package publicweb

import (
	"bytes"
	"context"
	"encoding/base64"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/time/rate"

	"github.com/israel-duff/taskiem/engine/brand"
	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/schools"
)

const familyToken = "FAMILYfamilyFAMILYfamily01234567"

// fakeFamilies is a family with two children, as the record would give it.
type fakeFamilies struct {
	link     FamilyLink
	students []FamilyStudent
	invoices []FamilyInvoice
	receipts []FamilyReceipt
	requests []FamilyRequest
	asked    []string // kind:student
	payloads [][]byte
	answer   string
	cards    map[uuid.UUID][]byte // family copies by card
	now      []FamilyResultNow
}

func (f *fakeFamilies) Results(context.Context, []byte) ([]FamilyResultNow, error) { return f.now, nil }

func (f *fakeFamilies) Card(_ context.Context, h []byte, card uuid.UUID) (uuid.UUID, []byte, bool, error) {
	if !bytes.Equal(h, schools.FamilyTokenHash(familyToken)) || f.link.ExpiresAt.Before(time.Now()) {
		return uuid.Nil, nil, false, nil
	}
	b, ok := f.cards[card]
	return uuid.Nil, b, ok, nil
}

func (f *fakeFamilies) Link(_ context.Context, h []byte) (FamilyLink, bool, error) {
	if !bytes.Equal(h, schools.FamilyTokenHash(familyToken)) {
		return FamilyLink{}, false, nil
	}
	return f.link, true, nil
}
func (f *fakeFamilies) Students(context.Context, []byte) ([]FamilyStudent, error) {
	return f.students, nil
}
func (f *fakeFamilies) Invoices(context.Context, []byte) ([]FamilyInvoice, error) {
	return f.invoices, nil
}
func (f *fakeFamilies) Receipts(context.Context, []byte) ([]FamilyReceipt, error) {
	return f.receipts, nil
}
func (f *fakeFamilies) Requests(context.Context, []byte) ([]FamilyRequest, error) {
	return f.requests, nil
}
func (f *fakeFamilies) Ask(_ context.Context, h []byte, kind string, student *uuid.UUID, _, payload []byte) (string, error) {
	if !bytes.Equal(h, schools.FamilyTokenHash(familyToken)) {
		return "", nil
	}
	s := ""
	if student != nil {
		s = student.String()
	}
	f.asked = append(f.asked, kind+":"+s)
	f.payloads = append(f.payloads, payload)
	if f.answer == "" {
		return "ok", nil
	}
	return f.answer, nil
}

var inboxKey = bytes.Repeat([]byte{7}, 32)

func familyWorld(t *testing.T, expired bool) (*fakeFamilies, *Server) {
	t.Helper()
	ebube, chidi := uuid.New(), uuid.New()
	link := uuid.New()
	inv1, inv2, rc1 := uuid.New(), uuid.New(), uuid.New()
	view := schools.FamilyView{Names: map[string]string{ebube.String(): "Ebube <Eze>", chidi.String(): "Chidi Eze"},
		AccountNames: map[string]string{ebube.String(): "GREENFIELD / EBUBE EZE"},
		InvoiceLinks: map[string]string{inv2.String(): "https://" + formHost + "/i/" + invoiceToken},
		ReceiptLinks: map[string]string{rc1.String(): "https://" + formHost + "/r/" + strings.Repeat("r", 32)}}
	sealed, err := schools.SealFamilyView(familyToken, link, view)
	if err != nil {
		t.Fatal(err)
	}
	expires := time.Now().Add(48 * time.Hour)
	if expired {
		expires = time.Now().Add(-time.Hour)
	}
	due := time.Date(2099, 9, 7, 0, 0, 0, 0, time.UTC)
	f := &fakeFamilies{link: FamilyLink{Tenant: uuid.New(), Family: uuid.New(), Link: link, Business: "Greenfield Court Academy", ExpiresAt: expires, View: sealed, SiblingsShare: true, LinkDays: 3},
		students: []FamilyStudent{{ID: ebube, AdmissionNumber: "GCA/001", Class: "JSS 1 A", Status: "active", CreditKobo: 150000, AccountNumber: "9199711905", BankName: "Wema Bank"},
			{ID: chidi, AdmissionNumber: "GCA/002", Class: "JSS 2 A", Status: "active"}},
		invoices: []FamilyInvoice{
			{ID: inv1, StudentID: ebube, Term: "First term 2026/2027", Current: true, Number: "INV-0007", Status: "part_paid", TotalKobo: 11_800_000, PaidKobo: 2_500_050, DueOn: &due,
				Lines: []invoicing.Line{{Description: "Tuition", Quantity: 1, UnitKobo: 10_000_000}, {Description: "WAEC fee", Quantity: 1, UnitKobo: 1_800_000, PassThroughFor: "WAEC"}}},
			{ID: inv2, StudentID: chidi, Term: "First term 2026/2027", Current: true, Number: "INV-0008", Status: "sent", TotalKobo: 10_000_000, DueOn: &due,
				Lines: []invoicing.Line{{Description: "Tuition", Quantity: 1, UnitKobo: 10_000_000}}},
			{ID: uuid.New(), StudentID: chidi, Term: "Third term 2025/2026", Current: false, Number: "INV-0003", Status: "overdue", TotalKobo: 5_000_000, PaidKobo: 1_000_000,
				Lines: []invoicing.Line{{Description: "Tuition", Quantity: 1, UnitKobo: 5_000_000}}}},
		receipts: []FamilyReceipt{{ID: rc1, StudentID: ebube, InvoiceID: inv1, Number: "RCT-2026T1-0001", AmountKobo: 2_500_050, PaidAt: time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC)}},
		requests: []FamilyRequest{{Kind: "claim", ID: uuid.New(), StudentID: ebube, AmountKobo: 500000, How: "cash", Status: "open", CreatedAt: time.Now()},
			{Kind: "claim", ID: uuid.New(), StudentID: ebube, AmountKobo: 700000, How: "pos", Status: "dismissed", DecisionNote: "No such payment that day", CreatedAt: time.Now()},
			{Kind: "plan", ID: uuid.New(), StudentID: chidi, Status: "approved", Instalments: []schools.Instalment{{AmountKobo: 5_000_000, DueOn: "2099-10-01"}},
				DecidedInstalments: []schools.Instalment{{AmountKobo: 4_000_000, DueOn: "2099-10-01"}, {AmountKobo: 6_000_000, DueOn: "2099-11-01"}}, DecisionNote: "Pay the first part before resumption", CreatedAt: time.Now()}}}
	s := &Server{Lookup: (&fakeHosts{}).lookup, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Views: formguard.NewLimiter(rate.Inf, 1, 100, time.Hour),
		Submissions: formguard.NewLimiter(rate.Inf, 1, 100, time.Hour), FormHost: formHost, Families: f, InboxKey: inboxKey}
	testTheme(s)
	return f, s
}

func postForm(h http.Handler, host, path string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "http://"+host+path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.RemoteAddr = "203.0.113.9:4000"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// TestFamilyPage draws the page in every theme: each child switchable
// with the choice in the address, the chosen child's fees line by line
// with the pass-through line labelled, what was paid, the receipts with
// their links, the balance and credit, the account number, the claims and
// plans, and the two forms. The other child's names and numbers stay on
// their own page.
func TestFamilyPage(t *testing.T) {
	f, s := familyWorld(t, false)
	ebube, chidi := f.students[0].ID.String(), f.students[1].ID.String()
	for _, theme := range brand.Themes {
		withBrand(s, brand.Brand{Theme: theme})
		s.brands = nil // the look is cached per business
		res := get(s.Handler(), "GET", formHost, "/s/"+familyToken)
		body := res.Body.String()
		if res.Code != 200 {
			t.Fatalf("%s: %d %s", theme, res.Code, body)
		}
		for _, want := range []string{"theme-" + theme + ".", "Greenfield Court Academy", "Ebube &lt;Eze&gt;", "Chidi Eze", `href="/s/` + familyToken + `?child=` + chidi + `"`,
			"GCA/001", "JSS 1 A", "9199711905", "Wema Bank", "GREENFIELD / EBUBE EZE", "₦1,500", "brothers&#39; and sisters&#39;", "₦92,999.50", "First term 2026/2027", "Tuition", "Collected on behalf of WAEC.",
			"₦25,000.50", "RCT-2026T1-0001", `/r/` + strings.Repeat("r", 32), ">Valid<", "₦5,000 in cash", "The school is looking for it", "₦7,000 by POS", "From the school: No such payment that day", "I have paid some other way", "Ask for a payment plan", "is owed now: if your instalments come to less, the rest is still owed.",
			`action="/s/` + familyToken + `/paid"`, `action="/s/` + familyToken + `/plan"`, `name="child" value="` + ebube + `"`, "copy.", "data-copy"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: no %q", theme, want)
			}
		}
		// The first child has an account: no invoice page link for them.
		if strings.Contains(body, "/i/"+invoiceToken) || strings.Contains(body, "INV-0008") || strings.Contains(body, "earlier term") {
			t.Errorf("%s: the other child's fees are on the first child's page", theme)
		}
		if h := res.Header(); h.Get("Cache-Control") != "no-store" || h.Get("X-Robots-Tag") != "noindex" {
			t.Errorf("%s: headers %v", theme, h)
		}
	}
	// The second child: no account, so each open invoice links its own
	// page; a past term's balance still open; the decided plan.
	body := get(s.Handler(), "GET", formHost, "/s/"+familyToken+"?child="+chidi).Body.String()
	for _, want := range []string{"INV-0008", "/i/" + invoiceToken, "Pay this invoice by transfer or card", "Third term 2025/2026 (earlier term)", "earlier term still open", "₦140,000",
		"has no account number yet", "Approved", "₦40,000 by 1 Oct 2099", "₦60,000 by 1 Nov 2099", "Pay the first part before resumption"} {
		if !strings.Contains(body, want) {
			t.Errorf("child 2: no %q", want)
		}
	}
	if strings.Contains(body, "9199711905") {
		t.Error("child 2 shows child 1's account number")
	}
	// A notice after a form, and an error back on its form.
	if body := get(s.Handler(), "GET", formHost, "/s/"+familyToken+"?done=paid").Body.String(); !strings.Contains(body, "The school will look for your payment") {
		t.Error("no notice after a claim")
	}
	if body := get(s.Handler(), "GET", formHost, "/s/"+familyToken+"?err=amount&for=paid").Body.String(); !strings.Contains(body, "Type the amount in naira") {
		t.Error("no error on the paid form")
	}
	// A token nobody minted: "ask the school for a new link", no number,
	// no button; a shorter one is the status link's not-found.
	res := get(s.Handler(), "GET", formHost, "/s/"+strings.Repeat("A", 32))
	if res.Code != http.StatusGone || !strings.Contains(res.Body.String(), "ask the school for a new link") || strings.Contains(res.Body.String(), "Send me a new link") {
		t.Errorf("unknown token: %d %s", res.Code, res.Body.String())
	}
	if res := get(s.Handler(), "GET", formHost, "/s/short"); res.Code == 200 || res.Code == http.StatusGone {
		t.Errorf("a status reference: %d", res.Code)
	}
	// A wrong token with a right hash cannot happen; a view that does
	// not open (another link's token) is treated as unknown.
	f.link.Link = uuid.New()
	if res := get(s.Handler(), "GET", formHost, "/s/"+familyToken); res.Code != http.StatusGone || strings.Contains(res.Body.String(), "Send me a new link") {
		t.Errorf("a view that does not open: %d", res.Code)
	}
}

// TestFamilyForms: I have paid and the plan request are checked, sealed
// for the inbox under the key and bound to the child; the parent is sent
// back to the page. An expired link's page offers a new link and asks the
// inbox for one, saying the same whatever the answer.
func TestFamilyForms(t *testing.T) {
	f, s := familyWorld(t, false)
	ebube := f.students[0].ID.String()
	h := s.Handler()
	res := postForm(h, formHost, "/s/"+familyToken+"/paid", url.Values{"child": {ebube}, "idem": {"abc"}, "amount": {"25,000.50"}, "date": {"2026-10-20"}, "how": {"transfer"}, "reference": {"TRF/123"}, "note": {"Paid at GTBank"}})
	if res.Code != http.StatusSeeOther || !strings.Contains(res.Header().Get("Location"), "done=paid") {
		t.Fatalf("claim: %d %s", res.Code, res.Header().Get("Location"))
	}
	if len(f.asked) != 1 || f.asked[0] != "claim:"+ebube {
		t.Fatalf("asked %v", f.asked)
	}
	ask, err := schools.OpenFamilyAsk(inboxKey, f.payloads[0][:32], f.payloads[0][32:])
	if err != nil || ask.Kind != "claim" || ask.AmountKobo != 2_500_050 || ask.PaidOn != "2026-10-20" || ask.How != "transfer" || ask.Reference != "TRF/123" || ask.Note != "Paid at GTBank" || ask.StudentID.String() != ebube {
		t.Errorf("claim payload: %+v %v", ask, err)
	}
	// The same idem again is the same ask (the inbox keeps one).
	if !bytes.Equal(familyIdem(familyToken, "claim", "abc"), f.payloads[0][:32]) {
		t.Error("the idem is not the payload's prefix")
	}
	// Bad input goes back to the form, not to the inbox, with the words for
	// it and what was typed still there.
	for _, c := range []struct {
		form url.Values
		code string
	}{
		{url.Values{"child": {ebube}, "idem": {"x"}, "amount": {"5000"}, "date": {time.Now().AddDate(-1, 0, -3).Format(time.DateOnly)}, "how": {"cash"}, "reference": {"T/9"}, "note": {"At the gate"}}, "date"},
		{url.Values{"child": {ebube}, "idem": {"x"}, "amount": {"99999999999999"}, "date": {"2026-10-20"}, "how": {"cash"}}, "amount"},
		{url.Values{"child": {ebube}, "idem": {"x"}, "amount": {"nothing"}, "date": {"2026-10-20"}, "how": {"cash"}}, "amount"},
		{url.Values{"child": {ebube}, "idem": {"x"}, "amount": {"5000"}, "date": {"yesterday"}, "how": {"cash"}}, "date"},
		{url.Values{"child": {ebube}, "idem": {"x"}, "amount": {"5000"}, "date": {"2026-10-20"}, "how": {"crypto"}}, "how"},
		{url.Values{"child": {"nobody"}, "idem": {"x"}, "amount": {"5000"}, "date": {"2026-10-20"}, "how": {"cash"}}, "child"},
	} {
		res := postForm(h, formHost, "/s/"+familyToken+"/paid", c.form)
		if c.code == "child" {
			if res.Code != http.StatusSeeOther || !strings.Contains(res.Header().Get("Location"), "err=child") {
				t.Errorf("%s: %d %s", c.code, res.Code, res.Header().Get("Location"))
			}
			continue
		}
		body := html.UnescapeString(res.Body.String())
		if res.Code != http.StatusUnprocessableEntity || !strings.Contains(body, familyErrors[c.code]) || !strings.Contains(body, `value="`+c.form.Get("amount")+`"`) {
			t.Errorf("%s: %d, not with its words and what was typed", c.code, res.Code)
		}
		if n := c.form.Get("note"); n != "" && (!strings.Contains(body, ">"+n+"</textarea>") || !strings.Contains(body, `value="T/9"`) || !strings.Contains(body, `<option value="cash" selected>`)) {
			t.Errorf("%s: the note, the reference or how it was paid is gone", c.code)
		}
	}
	if len(f.asked) != 1 {
		t.Errorf("bad input reached the inbox: %v", f.asked)
	}
	// A plan: rows in order, empty rows skipped.
	d1, d2 := time.Now().AddDate(0, 1, 0).Format(time.DateOnly), time.Now().AddDate(0, 2, 0).Format(time.DateOnly)
	res = postForm(h, formHost, "/s/"+familyToken+"/plan", url.Values{"child": {ebube}, "idem": {"p1"}, "amount1": {"40,000"}, "date1": {d1}, "amount3": {"53000"}, "date3": {d2}, "message": {"Salary comes monthly"}})
	if res.Code != http.StatusSeeOther || !strings.Contains(res.Header().Get("Location"), "done=plan") {
		t.Fatalf("plan: %d %s", res.Code, res.Header().Get("Location"))
	}
	ask, err = schools.OpenFamilyAsk(inboxKey, f.payloads[1][:32], f.payloads[1][32:])
	if err != nil || ask.Kind != "plan" || len(ask.Instalments) != 2 || ask.Instalments[1].AmountKobo != 5_300_000 || ask.Instalments[1].DueOn != d2 || ask.Message != "Salary comes monthly" {
		t.Errorf("plan payload: %+v %v", ask, err)
	}
	if res := postForm(h, formHost, "/s/"+familyToken+"/plan", url.Values{"child": {ebube}, "idem": {"p2"}, "amount1": {"40,000"}, "date1": {d2}, "amount2": {"1"}, "date2": {d1}}); res.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(res.Body.String(), familyErrors["instalments"]) || !strings.Contains(res.Body.String(), `value="40,000"`) || !strings.Contains(res.Body.String(), `value="`+d1+`"`) {
		t.Errorf("out of order: %d", res.Code)
	}
	// What the record refuses comes back as its own words.
	f.answer = "pending"
	if res := postForm(h, formHost, "/s/"+familyToken+"/plan", url.Values{"child": {ebube}, "idem": {"p3"}, "amount1": {"40,000"}, "date1": {d1}}); !strings.Contains(res.Body.String(), familyErrors["pending"]) {
		t.Errorf("pending: %d", res.Code)
	}
	f.answer = "limited"
	res = postForm(h, formHost, "/s/"+familyToken+"/paid", url.Values{"child": {ebube}, "idem": {"l"}, "amount": {"5000"}, "date": {"2026-10-20"}, "how": {"cash"}})
	if !strings.Contains(res.Body.String(), familyErrors["limited"]) {
		t.Errorf("limited: %d", res.Code)
	}
	if body := get(h, "GET", formHost, "/s/"+familyToken+"?err=limited&for=paid").Body.String(); !strings.Contains(body, "Too many were sent from this page") {
		t.Error("no limit message")
	}
	// Without the inbox key the forms are not open; the page still is.
	s.InboxKey = nil
	if res := postForm(s.Handler(), formHost, "/s/"+familyToken+"/paid", url.Values{"child": {ebube}, "idem": {"k"}, "amount": {"5000"}, "date": {"2026-10-20"}, "how": {"cash"}}); res.Code != http.StatusServiceUnavailable {
		t.Errorf("no key: %d", res.Code)
	}

	// Expired: the page says so and offers a new link, never "not found";
	// asking sends the parent back with the same words whatever happened.
	f, s = familyWorld(t, true)
	f.answer = ""
	h = s.Handler()
	for _, theme := range brand.Themes {
		withBrand(s, brand.Brand{Theme: theme})
		s.brands = nil
		res := get(h, "GET", formHost, "/s/"+familyToken)
		body := res.Body.String()
		if res.Code != http.StatusGone || !strings.Contains(body, "This link has expired") || !strings.Contains(body, "work for 3 days") || !strings.Contains(body, "Send me a new link") || strings.Contains(body, "not found") {
			t.Errorf("%s: expired page: %d %s", theme, res.Code, body)
		}
		if strings.Contains(body, "Ebube") || strings.Contains(body, "9199711905") || strings.Contains(body, "8031234567") {
			t.Errorf("%s: the expired page shows the family's data", theme)
		}
	}
	for _, answer := range []string{"ok", "limited"} {
		f.answer = answer
		res := postForm(h, formHost, "/s/"+familyToken+"/link", url.Values{"idem": {"n-" + answer}})
		if res.Code != http.StatusSeeOther || !strings.Contains(res.Header().Get("Location"), "done=link") {
			t.Errorf("new link (%s): %d %s", answer, res.Code, res.Header().Get("Location"))
		}
	}
	if len(f.asked) != 2 || f.asked[0] != "link:" {
		t.Errorf("asked %v", f.asked)
	}
	if body := get(h, "GET", formHost, "/s/"+familyToken+"?done=link").Body.String(); !strings.Contains(body, "a new link is on its way") {
		t.Error("no notice after asking for a link")
	}
	// A claim on an expired link is refused by the record: back to the
	// expired page.
	f.answer = "expired"
	if res := postForm(h, formHost, "/s/"+familyToken+"/paid", url.Values{"child": {f.students[0].ID.String()}, "idem": {"e"}, "amount": {"5000"}, "date": {"2026-10-20"}, "how": {"cash"}}); res.Code != http.StatusSeeOther {
		t.Errorf("claim on an expired link: %d", res.Code)
	}
}

// TestFamilyResults (R7): the Results part shows a cleared child's latest
// term with its card, earlier terms below; a held child's says only to see
// the bursar, with no figure and no card. The card opens with the key in
// the view and from no other link; one replaced since sends the parent
// back to the page.
func TestFamilyResults(t *testing.T) {
	f, s := familyWorld(t, false)
	ebube, chidi := f.students[0].ID, f.students[1].ID
	card, old, held := uuid.New(), uuid.New(), uuid.New()
	pdf := []byte("%PDF-1.7 Ebube's card")
	ct, key, err := schools.SealFamilyPDF(card, pdf)
	if err != nil {
		t.Fatal(err)
	}
	ct2, key2, _ := schools.SealFamilyPDF(old, []byte("%PDF-1.7 earlier"))
	avg, avg2, sess := 76.25, 74.0, 72.84
	published := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	view := schools.FamilyView{Names: map[string]string{ebube.String(): "Ebube Eze", chidi.String(): "Chidi Eze"}, Results: map[string][]schools.FamilyResult{
		ebube.String(): {
			{TermID: uuid.New(), Term: "First term 2026/2027", Class: "JSS 1 A", Published: published, CardID: card, Key: base64.RawURLEncoding.EncodeToString(key),
				Average: &avg, Positions: true, Position: 2, Of: 32, Passed: 11, Counted: 11},
			{TermID: uuid.New(), Term: "Third term 2025/2026", Class: "Primary 6", Published: published.AddDate(0, -4, 0), CardID: old, Key: base64.RawURLEncoding.EncodeToString(key2),
				Average: &avg2, Positions: true, Position: 3, Tied: true, Of: 30, Passed: 9, Counted: 10,
				Session: &schools.FamilySession{Average: &sess, Position: 4, Of: 30}}},
		chidi.String(): {{TermID: uuid.New(), Term: "First term 2026/2027", Class: "JSS 2 A", Published: published, Held: true}}}}
	if f.link.View, err = schools.SealFamilyView(familyToken, f.link.Link, view); err != nil {
		t.Fatal(err)
	}
	f.cards = map[uuid.UUID][]byte{card: ct, old: ct2, held: []byte("x")}
	for _, theme := range brand.Themes {
		withBrand(s, brand.Brand{Theme: theme})
		s.brands = nil
		body := get(s.Handler(), "GET", formHost, "/s/"+familyToken).Body.String()
		for _, want := range []string{"<h1>Fees and results</h1>", ">Results<", "First term 2026/2027 · JSS 1 A", "Published 2 Dec", "76.2% average", "2nd of 32 · 11 of 11 subjects passed",
			`href="/s/` + familyToken + `/card/` + card.String() + `"`, "Open the report card", formHost + "/rc", "Earlier terms", "Third term 2025/2026 · Primary 6", "3rd (tied) of 30 · 9 of 10 subjects passed",
			"the session 72.8% average · 4th of 30", `/card/` + old.String()} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: no %q", theme, want)
			}
		}
		body = get(s.Handler(), "GET", formHost, "/s/"+familyToken+"?child="+chidi.String()).Body.String()
		for _, want := range []string{"Chidi Eze's First term 2026/2027 result is ready.", "Please see the bursar to collect it.", "send it to you here by itself", "Pay the balance"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s held: no %q", theme, want)
			}
		}
		if strings.Contains(body, "average") || strings.Contains(body, "/card/") || strings.Contains(body, "subjects passed") {
			t.Errorf("%s: a held result shows something of it", theme)
		}
	}
	// The card itself.
	res := get(s.Handler(), "GET", formHost, "/s/"+familyToken+"/card/"+card.String())
	if res.Code != 200 || res.Body.String() != string(pdf) || res.Header().Get("Content-Type") != "application/pdf" || !strings.Contains(res.Header().Get("Content-Disposition"), "Ebube%20Eze") {
		t.Fatalf("card: %d %q %v", res.Code, res.Body.String(), res.Header())
	}
	// A card the view holds no key for (held, or another family's) is not found.
	if res := get(s.Handler(), "GET", formHost, "/s/"+familyToken+"/card/"+held.String()); res.Code != http.StatusNotFound {
		t.Errorf("a card with no key: %d", res.Code)
	}
	// Changed since the link was sent: the old figures and the old card are
	// not shown, a held result released is not said to be held, and a new
	// link is asked for from the page.
	fresh := uuid.New()
	first, third, chidis := view.Results[ebube.String()][0].TermID, view.Results[ebube.String()][1].TermID, view.Results[chidi.String()][0].TermID
	f.now = []FamilyResultNow{{Student: ebube, Term: first, State: "sent", Card: &fresh}, {Student: ebube, Term: third, State: "sent", Card: &old}, {Student: chidi, Term: chidis, State: "released", Card: &fresh}}
	for _, theme := range brand.Themes {
		withBrand(s, brand.Brand{Theme: theme})
		s.brands = nil
		body := get(s.Handler(), "GET", formHost, "/s/"+familyToken).Body.String()
		for _, want := range []string{"Ebube Eze's First term 2026/2027 result was put right after this link was sent.", `action="/s/` + familyToken + `/link"`, "Send me a new link", "74.0% average", `/card/` + old.String()} {
			if !strings.Contains(body, want) {
				t.Errorf("%s corrected since: no %q", theme, want)
			}
		}
		if strings.Contains(body, "76.2%") || strings.Contains(body, card.String()) || strings.Contains(body, fresh.String()) {
			t.Errorf("%s: a corrected result still shows the old one", theme)
		}
		body = get(s.Handler(), "GET", formHost, "/s/"+familyToken+"?child="+chidi.String()).Body.String()
		if !strings.Contains(body, "Chidi Eze's First term 2026/2027 result is out.") || !strings.Contains(body, "Send me a new link") || strings.Contains(body, "see the bursar") {
			t.Errorf("%s: a released result still says to see the bursar", theme)
		}
	}
	body := postForm(s.Handler(), formHost, "/s/"+familyToken+"/ask", url.Values{"q": {"Is Ebube's result out?"}}).Body.String()
	if !strings.Contains(body, "It was put right after this link was sent") || !strings.Contains(body, "Get a new link") || strings.Contains(body, "76.2") {
		t.Errorf("asked about a corrected result: %s", body)
	}
	if res := postForm(s.Handler(), formHost, "/s/"+familyToken+"/link", url.Values{"idem": {"n1"}, "child": {ebube.String()}}); res.Code != http.StatusSeeOther || !strings.Contains(res.Header().Get("Location"), "done=link") {
		t.Errorf("asking for a new link: %d %v", res.Code, res.Header())
	}
	f.now = []FamilyResultNow{{Student: ebube, Term: first, State: "sent", Card: &card}, {Student: ebube, Term: third, State: "sent", Card: &old}, {Student: chidi, Term: chidis, State: "held"}}
	if body := get(s.Handler(), "GET", formHost, "/s/"+familyToken).Body.String(); !strings.Contains(body, "76.2% average") || strings.Contains(body, "Send me a new link") {
		t.Error("nothing changed: the result does not show as it is")
	}
	// Replaced since (the record has no current card): back to the page.
	delete(f.cards, card)
	if res := get(s.Handler(), "GET", formHost, "/s/"+familyToken+"/card/"+card.String()); res.Code != http.StatusSeeOther {
		t.Errorf("a replaced card: %d", res.Code)
	}
	// Another link's token: nothing.
	if res := get(s.Handler(), "GET", formHost, "/s/"+strings.Repeat("B", 32)+"/card/"+old.String()); res.Code == 200 {
		t.Errorf("another token: %d", res.Code)
	}
	// An expired link: back to the page, which says so.
	f.link.ExpiresAt = time.Now().Add(-time.Hour)
	if res := get(s.Handler(), "GET", formHost, "/s/"+familyToken+"/card/"+old.String()); res.Code != http.StatusSeeOther {
		t.Errorf("expired: %d", res.Code)
	}
}
