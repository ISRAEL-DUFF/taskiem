package publicweb

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/time/rate"

	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/schools"
)

// A report card's check: the form, a typed code moved to the card's own
// address, a card genuine or replaced (with only what the code opens), a
// code no card has, and too many tries slowed down.
func TestReportCardCheck(t *testing.T) {
	tenant, genuine, replaced, third := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	avg, sess := 76.3, 69.62
	view := func(code string, card uuid.UUID, student string) []byte {
		c := schools.CardCheck{School: "Bright Stars Academy", Student: student, Class: "JSS 1A", Term: "First term 2026/2027", Average: &avg}
		if student == "Ngozi Ike" {
			c.Term, c.SessionAverage = "Third term 2026/2027", &sess
		}
		v, err := schools.SealCardCheck(code, card, c)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	made := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	gone := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	cards := map[string]ReportCardFound{
		string(schools.CardCodeHash(nil, "7KQ429XM3HPA")): {Tenant: tenant, Business: "Bright Stars Academy", Card: genuine, MadeAt: made, View: view("7KQ429XM3HPA", genuine, "Chidinma Okafor")},
		string(schools.CardCodeHash(nil, "4MWT8QPA2B3C")): {Tenant: tenant, Business: "Bright Stars Academy", Card: third, MadeAt: made, View: view("4MWT8QPA2B3C", third, "Ngozi Ike")},
		string(schools.CardCodeHash(nil, "9PLR2WQE4D5F")): {Tenant: tenant, Business: "Bright Stars Academy", Card: uuid.New(), MadeAt: made, View: []byte{}},
		string(schools.CardCodeHash(nil, "3HZD8T2C6G7H")): {Tenant: tenant, Business: "Bright Stars Academy", Card: replaced, MadeAt: made, ReplacedAt: &gone, View: view("3HZD8T2C6G7H", replaced, "Amina Yusuf")},
	}
	srv := &Server{FormHost: formHost, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Views: formguard.NewLimiter(rate.Inf, 1, 100, time.Hour),
		ReportCards: func(_ context.Context, h []byte) (ReportCardFound, bool, error) {
			c, ok := cards[string(h)]
			return c, ok, nil
		}}
	h := srv.Handler()
	check := func(path string, code int, wants ...string) {
		t.Helper()
		res := get(h, "GET", formHost, path)
		if res.Code != code {
			t.Fatalf("%s: status %d, want %d: %s", path, res.Code, code, res.Body.String())
		}
		for _, w := range wants {
			if !strings.Contains(res.Body.String(), w) {
				t.Errorf("%s: no %q in %s", path, w, res.Body.String())
			}
		}
		if res.Header().Get("X-Robots-Tag") != "noindex" {
			t.Errorf("%s: headers %v", path, res.Header())
		}
	}
	check("/rc", 200, "Check a report card", `name="code"`)
	if res := get(h, "GET", formHost, "/rc?code=7kq4-29xm-3hpa"); res.Code != http.StatusSeeOther || res.Header().Get("Location") != "/rc/7KQ429XM3HPA" {
		t.Fatalf("a typed code: %d %v", res.Code, res.Header())
	}
	check("/rc?code=7KQ", 200, "twelve letters and digits")
	check("/rc/7KQ429XM3HPA", 200, "A genuine report card", "Chidinma Okafor", "JSS 1A", "76.3", "2 Dec 2026", "7KQ4 29XM 3HPA", "Bright Stars Academy")
	check("/rc/4MWT8QPA2B3C", 200, "Third term 2026/2027", "Session average", "69.6", "the name and averages match")
	if body := get(h, "GET", formHost, "/rc/7KQ429XM3HPA").Body.String(); strings.Contains(body, "Session average") {
		t.Error("a first term card shows a session average")
	}
	check("/rc/3HZD8T2C6G7H", 200, "This card was replaced", "Amina Yusuf", "13 Dec 2026", "Ask the school for the new card")
	check("/rc/7KQ429XN3HPA", 404, "No report card has this code")
	// A card of a student since erased: published, but no longer whose.
	check("/rc/9PLR2WQE4D5F", 200, "A report card from Bright Stars Academy", "have since been erased", "2 Dec 2026", "9PLR 2WQE 4D5F")
	// The hash is keyed: under another key, no code finds a card.
	if string(schools.CardCodeHash([]byte("another key"), "7KQ429XM3HPA")) == string(schools.CardCodeHash(nil, "7KQ429XM3HPA")) {
		t.Error("the code's hash does not depend on the key")
	}
	check("/rc/0000", 404, "twelve letters and digits")

	// Too many tries from one address are slowed down.
	srv.CardChecks = formguard.NewLimiter(rate.Every(time.Hour), 2, 100, time.Hour)
	h = srv.Handler()
	check("/rc/7KQ429XN3HPA", 404)
	check("/rc/7KQ429XN3HPA", 404)
	check("/rc/7KQ429XM3HPA", 429, "Too many tries")
}
