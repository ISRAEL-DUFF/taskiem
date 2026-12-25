package publicweb

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

const phoneUA = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36"

func TestIsBot(t *testing.T) {
	for _, ua := range []string{"", "  ", "Googlebot/2.1 (+http://www.google.com/bot.html)", "Mozilla/5.0 (compatible; bingbot/2.0)",
		"WhatsApp/2.23.20.0 A", "facebookexternalhit/1.1 (+http://www.facebook.com/externalhit_uatext.php)", "Twitterbot/1.0",
		"Slackbot-LinkExpanding 1.0 (+https://api.slack.com/robots)", "TelegramBot (like TwitterBot)", "Mozilla/5.0 (compatible; Discordbot/2.0)",
		"AhrefsBot/7.0", "Mozilla/5.0 (compatible; YandexSpider)", "SomeCrawler/1.0", "LinkPreview/1.0", "curl/8.4.0", "Go-http-client/1.1",
		"python-requests/2.31", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; Skype)"} {
		if !IsBot(ua) {
			t.Errorf("IsBot(%q) = false, want true", ua)
		}
	}
	for _, ua := range []string{phoneUA, "Mozilla/5.0 (iPhone; CPU iPhone OS 17_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.1 Mobile/15E148 Safari/604.1",
		"Mozilla/5.0 (Linux; U; Android 9; en-US; TECNO KC8) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/78.0 UCBrowser/13.4.0.1306 Mobile Safari/537.36",
		"Opera/9.80 (J2ME/MIDP; Opera Mini/4.2) Presto/2.12 Version/12.16",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"} {
		if IsBot(ua) {
			t.Errorf("IsBot(%q) = true, want false", ua)
		}
	}
}

// recorder stands in for the database's totals.
type recorder struct {
	mu    sync.Mutex
	got   map[VisitKey]int
	fail  bool
	calls int
}

func (r *recorder) write(_ context.Context, counts []VisitCount) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls++
	if r.fail {
		return errors.New("database down")
	}
	if r.got == nil {
		r.got = map[VisitKey]int{}
	}
	for _, c := range counts {
		r.got[c.VisitKey] += c.N
	}
	return nil
}

func (r *recorder) total() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, c := range r.got {
		n += c
	}
	return n
}

func TestVisitsFlushAggregates(t *testing.T) {
	rec := &recorder{}
	v := NewVisits(rec.write, nil)
	day := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	sf, act := uuid.New(), uuid.New()
	a := VisitKey{Storefront: sf, Action: act, Source: "ig-ad1", Day: day}
	b := VisitKey{Storefront: sf, Action: act, Day: day}
	// Many at once, from many requests.
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if (i+j)%2 == 0 {
					v.Add(a)
				} else {
					v.Add(b)
				}
				if j == 50 && i%10 == 0 {
					_ = v.Flush(context.Background())
				}
			}
		}(i)
	}
	wg.Wait()
	if err := v.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if rec.got[a] != 2500 || rec.got[b] != 2500 || v.Pending() != 0 {
		t.Errorf("written %v, pending %d; want 2500 each and none pending", rec.got, v.Pending())
	}
	// Nothing held: nothing written.
	calls := rec.calls
	_ = v.Flush(context.Background())
	if rec.calls != calls {
		t.Error("an empty flush wrote")
	}
}

func TestVisitsFailedFlushKeepsCounts(t *testing.T) {
	rec := &recorder{fail: true}
	v := NewVisits(rec.write, nil)
	k := VisitKey{Storefront: uuid.New(), Action: uuid.New(), Day: time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)}
	v.Add(k)
	v.Add(k)
	if err := v.Flush(context.Background()); err == nil {
		t.Fatal("a failed write said nothing")
	}
	v.Add(k)
	if v.Pending() != 3 {
		t.Fatalf("pending %d after a failed write, want 3", v.Pending())
	}
	rec.fail = false
	if err := v.Flush(context.Background()); err != nil || rec.got[k] != 3 {
		t.Errorf("written %v (%v), want 3", rec.got, err)
	}
}

func TestVisitsBounded(t *testing.T) {
	rec := &recorder{}
	v := NewVisits(rec.write, nil)
	v.max = 3
	sf, act, day := uuid.New(), uuid.New(), time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	v.Add(VisitKey{Storefront: sf, Action: act, Day: day})
	for _, w := range []string{"a1", "a2", "a3", "a4", "a5"} {
		v.Add(VisitKey{Storefront: sf, Action: act, Source: w, Day: day})
	}
	// A new form past the bound is not counted at all.
	v.Add(VisitKey{Storefront: sf, Action: uuid.New(), Source: "x", Day: day})
	_ = v.Flush(context.Background())
	if len(rec.got) != 3 || rec.got[VisitKey{Storefront: sf, Action: act, Day: day}] != 4 || rec.total() != 6 {
		t.Errorf("written %v: want 3 keys, the words past the bound counted as none", rec.got)
	}
}

func TestVisitsRunWritesOnStop(t *testing.T) {
	rec := &recorder{}
	v := NewVisits(rec.write, nil)
	v.Add(VisitKey{Storefront: uuid.New(), Day: time.Now()})
	stop, done := make(chan struct{}), make(chan struct{})
	go func() { v.Run(stop, time.Hour); close(done) }()
	close(stop)
	<-done
	if rec.total() != 1 {
		t.Errorf("written %d on stop, want 1", rec.total())
	}
}

// What is a visit: a person's GET of an order form's page, on its first
// step; not a submit, HEAD, a prefetch, a robot or a link preview, an
// asset, a later step, another kind of form, or a closed one. The source
// word is the link's, cleaned as an order keeps it.
func TestVisitCounted(t *testing.T) {
	e := formServer(t, orderPage())
	rec := &recorder{}
	e.s.Visits = NewVisits(rec.write, nil)
	e.h = e.s.Handler()
	ua := []string{"User-Agent", phoneUA}
	counted := func(t *testing.T, want int) {
		t.Helper()
		if err := e.s.Visits.Flush(context.Background()); err != nil {
			t.Fatal(err)
		}
		if rec.total() != want {
			t.Fatalf("counted %d, want %d: %v", rec.total(), want, rec.got)
		}
	}
	if w := get(e.h, "GET", sfHost, "/a/order?src=FaceBook-Dec", ua...); w.Code != 200 {
		t.Fatalf("GET: %d", w.Code)
	}
	counted(t, 1)
	var k VisitKey
	for x := range rec.got {
		k = x
	}
	lagosDay := dayIn(e.s.now(), lagos)
	if k.Source != "facebook-dec" || k.Storefront != e.sf || !k.Day.Equal(lagosDay) {
		t.Errorf("counted under %+v", k)
	}
	get(e.h, "GET", sfHost, "/a/order?src=%22%3E%3Cscript%3E", ua...)
	get(e.h, "GET", sfHost, "/a/order?src="+strings.Repeat("a", 41), ua...)
	counted(t, 3)
	if rec.got[VisitKey{Storefront: e.sf, Day: lagosDay}] != 2 {
		t.Errorf("a word that is not one is not counted as none: %v", rec.got)
	}

	// None of these is a visit.
	get(e.h, "HEAD", sfHost, "/a/order", ua...)
	get(e.h, "GET", sfHost, "/a/order")                                                   // no browser line
	get(e.h, "GET", sfHost, "/a/order", "User-Agent", "WhatsApp/2.23.20.0 A")             // a link preview
	get(e.h, "GET", sfHost, "/a/order", "User-Agent", "facebookexternalhit/1.1")          // a link preview
	get(e.h, "GET", sfHost, "/a/order", "User-Agent", phoneUA, "Sec-Purpose", "prefetch") // fetched ahead
	get(e.h, "GET", sfHost, "/a/order", "User-Agent", phoneUA, "Purpose", "prefetch")
	get(e.h, "GET", sfHost, "/a/order?step=details&q.2=1", ua...) // the next step
	get(e.h, "GET", sfHost, "/a/order?step=bag&q.2=1", "User-Agent", phoneUA, "Referer", "https://"+sfHost+"/a/order")
	get(e.h, "GET", sfHost, "/a/enquiry", ua...) // not an order form
	get(e.h, "GET", sfHost, "/_static/order.js", ua...)
	get(e.h, "GET", sfHost, "/", ua...) // the shop's page itself
	_, tok := e.form(t, "/a/order")     // (no browser line: not counted)
	*e.now = e.now.Add(20 * time.Second)
	if w := e.post("/a/order", goodOrder(tok)); w.Code != 303 {
		t.Fatalf("POST: %d", w.Code)
	}
	counted(t, 3)

	// The bag reached from the shop's page is the form opened.
	get(e.h, "GET", sfHost, "/a/order?step=bag&q.2=1", "User-Agent", phoneUA, "Referer", "https://"+sfHost+"/")
	counted(t, 4)
}

// A count that cannot be written never touches the page.
func TestVisitWriteFailureNeverFailsThePage(t *testing.T) {
	e := formServer(t, orderPage())
	rec := &recorder{fail: true}
	e.s.Visits = NewVisits(rec.write, nil)
	e.h = e.s.Handler()
	for i := 0; i < 3; i++ {
		if w := get(e.h, "GET", sfHost, "/a/order", "User-Agent", phoneUA); w.Code != 200 {
			t.Fatalf("GET with the database down: %d", w.Code)
		}
		_ = e.s.Visits.Flush(context.Background())
	}
	if rec.calls != 3 || e.s.Visits.Pending() != 3 {
		t.Errorf("calls %d, pending %d", rec.calls, e.s.Visits.Pending())
	}
}

// The One product page is its order form: a visit counts under its
// action, and the link's source word goes back with the form so the order
// keeps it.
func TestOneProductVisitAndSource(t *testing.T) {
	left := int64(14)
	p := oneProductPage(&left)
	e := formServer(t, p)
	rec := &recorder{}
	e.s.Visits = NewVisits(rec.write, nil)
	e.h = e.s.Handler()
	w := get(e.h, "GET", sfHost, "/ear-cleaner?src=tiktok-1", "User-Agent", phoneUA)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `name="src" value="tiktok-1"`) {
		t.Fatalf("GET: %d; the source word is not sent back with the form", w.Code)
	}
	_ = e.s.Visits.Flush(context.Background())
	want := VisitKey{Storefront: e.sf, Action: *p.Model.Fronts[1].Actions[0].ID, Source: "tiktok-1", Day: dayIn(e.s.now(), lagos)}
	if rec.got[want] != 1 || rec.total() != 1 {
		t.Errorf("counted %v, want one under %+v", rec.got, want)
	}
}

func TestVisitStep(t *testing.T) {
	for _, c := range []struct {
		path, ref string
		want      bool
	}{
		{"/a/order", "", true}, {"/a/order?step=details", "", false}, {"/a/order?step=bag", "", true},
		{"/a/order?step=bag", "https://x.test/", true}, {"/a/order?step=bag", "https://x.test/a/order?step=details", false},
		{"/a/order?step=other", "", false},
	} {
		r := httptest.NewRequest("GET", "https://x.test"+c.path, nil)
		if c.ref != "" {
			r.Header.Set("Referer", c.ref)
		}
		if got := visitStep(r, "/a/order"); got != c.want {
			t.Errorf("%s from %q: %v, want %v", c.path, c.ref, got, c.want)
		}
	}
}
