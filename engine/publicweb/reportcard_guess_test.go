package publicweb

import (
	"context"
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

	"github.com/israel-duff/taskiem/engine/formguard"
	"github.com/israel-duff/taskiem/engine/schools"
)

// cardWorld is a form host with two cards: one with a code of today's
// length, one with an older, shorter code.
type cardWorld struct {
	h      http.Handler
	srv    *Server
	tenant uuid.UUID
	// misses are the misses recorded, by school (uuid.Nil: no school known).
	misses map[uuid.UUID]int
	slept  []time.Duration
}

func newCardWorld(t *testing.T) *cardWorld {
	t.Helper()
	w := &cardWorld{tenant: uuid.New(), misses: map[uuid.UUID]int{}}
	avg := 76.3
	made := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	cards := map[string]ReportCardFound{}
	for code, student := range map[string]string{"7KQ429XM3HPA": "Chidinma Okafor", "4MWT8QPA": "Ngozi Ike"} {
		id := uuid.New()
		v, err := schools.SealCardCheck(code, id, schools.CardCheck{School: "Bright Stars Academy", Student: student, Class: "JSS 1A", Term: "First term 2026/2027", Average: &avg})
		if err != nil {
			t.Fatal(err)
		}
		cards[string(schools.CardCodeHash(nil, code))] = ReportCardFound{Tenant: w.tenant, Business: "Bright Stars Academy", Card: id, MadeAt: made, View: v}
	}
	srv := &Server{FormHost: formHost, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Views: formguard.NewLimiter(rate.Inf, 1, 100, time.Hour),
		CardChecks: formguard.NewLimiter(rate.Inf, 1, 100, time.Hour),
		ReportCards: func(_ context.Context, h []byte) (ReportCardFound, bool, error) {
			c, ok := cards[string(h)]
			return c, ok, nil
		},
		CardMisses: fakeMisses{w}}
	srv.cardWait = func(_ context.Context, d time.Duration) { w.slept = append(w.slept, d) }
	w.h, w.srv = srv.Handler(), srv
	return w
}

type fakeMisses struct{ w *cardWorld }

func (f fakeMisses) Miss(_ context.Context, school uuid.UUID) (CardPressure, error) {
	f.w.misses[school]++
	return f.Pressure(context.Background(), school)
}

func (f fakeMisses) Pressure(_ context.Context, school uuid.UUID) (CardPressure, error) {
	all := 0
	for _, n := range f.w.misses {
		all += n
	}
	p := CardPressure{All: all}
	if school != uuid.Nil {
		p.School = f.w.misses[school]
		return p, nil
	}
	// No school named: the most any one school has.
	for id, n := range f.w.misses {
		if id != uuid.Nil {
			p.School = max(p.School, n)
		}
	}
	return p, nil
}

func (w *cardWorld) get(path string) *httptest.ResponseRecorder {
	return get(w.h, "GET", formHost, path)
}

func (w *cardWorld) name(code, name string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/rc/"+code, strings.NewReader(url.Values{"name": {name}}.Encode()))
	r.Host = formHost
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	w.h.ServeHTTP(rec, r)
	return rec
}

// A new card's code is twelve letters and digits, and opens its check by
// itself.
func TestNewCardCodesAreTwelveCharacters(t *testing.T) {
	w := newCardWorld(t)
	if res := w.get("/rc?code=7kq4-29xm-3hpa"); res.Code != http.StatusSeeOther || res.Header().Get("Location") != "/rc/7KQ429XM3HPA" {
		t.Fatalf("a typed code: %d %v", res.Code, res.Header())
	}
	res := w.get("/rc/7KQ429XM3HPA")
	if res.Code != 200 || !strings.Contains(res.Body.String(), "Chidinma Okafor") || !strings.Contains(res.Body.String(), "7KQ4 29XM 3HPA") {
		t.Fatalf("a twelve-character code: %d %s", res.Code, res.Body.String())
	}
}

// An older, eight-character code shows nothing by itself: the check asks
// for the student's surname too, and a wrong name gets the same answer as
// a code no card has.
func TestAnOlderCodeNeedsTheStudentsName(t *testing.T) {
	w := newCardWorld(t)
	res := w.get("/rc/4MWT8QPA")
	if body := res.Body.String(); res.Code != 200 || strings.Contains(body, "Ngozi") || strings.Contains(body, "JSS 1A") || !strings.Contains(body, `name="name"`) {
		t.Fatalf("an older code by itself: %d %s", res.Code, body)
	}
	// A code no card has asks the same, so the question says nothing.
	if other := w.get("/rc/4MWT8QPB"); other.Code != res.Code || !strings.Contains(other.Body.String(), `name="name"`) {
		t.Fatalf("an older code no card has: %d", other.Code)
	}
	wrong, none := w.name("4MWT8QPA", "Okafor"), w.name("4MWT8QPB", "Ike")
	if wrong.Code != http.StatusNotFound || strings.Contains(wrong.Body.String(), "Ngozi") || none.Code != http.StatusNotFound {
		t.Fatalf("a wrong name: %d; no such code: %d", wrong.Code, none.Code)
	}
	strip := func(s, code string) string {
		return strings.ReplaceAll(strings.ReplaceAll(s, schools.ShowCode(code), ""), code, "")
	}
	if strip(wrong.Body.String(), "4MWT8QPA") != strip(none.Body.String(), "4MWT8QPB") {
		t.Error("a wrong name and a code no card has are answered differently")
	}
	for _, typed := range []string{"Ike", " ike ", "Ngozi Ike", "IKE"} {
		if ok := w.name("4MWT8QPA", typed); ok.Code != 200 || !strings.Contains(ok.Body.String(), "Ngozi Ike") || !strings.Contains(ok.Body.String(), "76.3") {
			t.Fatalf("the surname %q: %d %s", typed, ok.Code, ok.Body.String())
		}
	}
	// A list of likely names in one try is not a name.
	if many := w.name("4MWT8QPA", "Okafor Ade Bello Musa Ike Obi"); many.Code != http.StatusNotFound {
		t.Fatalf("many names at once: %d", many.Code)
	}
	// The wrong names were counted against the school; the unknown code overall.
	if w.misses[w.tenant] != 2 || w.misses[uuid.Nil] != 1 {
		t.Errorf("misses counted: %v", w.misses)
	}
}

// Misses are counted where every form host sees them. Past the ceiling,
// overall or for one school, every check is slowed, hits included.
func TestManyMissesSlowEveryCheck(t *testing.T) {
	w := newCardWorld(t)
	if res := w.get("/rc/7KQ429XM3HPA"); res.Code != 200 || len(w.slept) != 0 {
		t.Fatalf("a quiet check: %d, slept %v", res.Code, w.slept)
	}
	if res := w.get("/rc/7KQ429XM3HPB"); res.Code != http.StatusNotFound || w.misses[uuid.Nil] != 1 {
		t.Fatalf("a miss: %d, counted %v", res.Code, w.misses)
	}
	w.misses[uuid.Nil] = CardMissCeiling + 1
	if res := w.get("/rc/7KQ429XM3HPA"); res.Code != 200 || len(w.slept) != 1 || w.slept[0] != CardSlowBy {
		t.Fatalf("a check past the ceiling: %d, slept %v", res.Code, w.slept)
	}
	// One school's cards guessed at: its checks are slowed, others' are not.
	w = newCardWorld(t)
	w.misses[w.tenant] = CardSchoolMissCeiling + 1
	if res := w.name("4MWT8QPA", "Ike"); res.Code != 200 || len(w.slept) != 1 {
		t.Fatalf("a check of a school past its ceiling: %d, slept %v", res.Code, w.slept)
	}
}

// While a school's cards are being guessed at, a wrong name for an older
// code waits as long as an older code no card has: how long the answer
// takes does not say which codes exist.
func TestAnOlderCodesWaitDoesNotSayWhetherACardHasIt(t *testing.T) {
	w := newCardWorld(t)
	w.misses[w.tenant] = CardSchoolMissCeiling + 1
	waits := func(code string) int {
		before := len(w.slept)
		if res := w.name(code, "Wrongname"); res.Code != http.StatusNotFound {
			t.Fatalf("a wrong name for %s: %d", code, res.Code)
		}
		return len(w.slept) - before
	}
	has, none := waits("4MWT8QPA"), waits("4MWT8QPB")
	if has != none {
		t.Errorf("a wrong name for a code a card has waited %d time(s), for a code no card has %d", has, none)
	}
	if has == 0 {
		t.Error("guessing at a school's older codes is no longer slowed")
	}
}

// An older code is answered only with the student's surname. A card whose
// student was erased has no name left to check, so its older code is
// answered as a code no card has, whatever name is typed.
func TestAnOlderCodeOfAnErasedStudentIsAnsweredAsNoCard(t *testing.T) {
	w := newCardWorld(t)
	tenant := uuid.New()
	hash := string(schools.CardCodeHash(nil, "5NXT9RQB"))
	found := w.srv.ReportCards
	w.srv.ReportCards = func(ctx context.Context, h []byte) (ReportCardFound, bool, error) {
		if string(h) == hash {
			return ReportCardFound{Tenant: tenant, Business: "Hilltop College", Card: uuid.New(), MadeAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}, true, nil
		}
		return found(ctx, h)
	}
	erased, none := w.name("5NXT9RQB", "Zz"), w.name("4MWT8QPB", "Zz")
	if erased.Code != http.StatusNotFound || strings.Contains(erased.Body.String(), "Hilltop College") || strings.Contains(erased.Body.String(), "2 Dec 2026") {
		t.Fatalf("an erased student's older code with a made-up name: %d %s", erased.Code, erased.Body.String())
	}
	strip := func(s, code string) string {
		return strings.ReplaceAll(strings.ReplaceAll(s, schools.ShowCode(code), ""), code, "")
	}
	if strip(erased.Body.String(), "5NXT9RQB") != strip(none.Body.String(), "4MWT8QPB") {
		t.Error("an erased student's older code and a code no card has are answered differently")
	}
}
