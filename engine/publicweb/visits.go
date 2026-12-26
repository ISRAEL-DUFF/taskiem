package publicweb

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// Visits to order forms (docs/spec/ecommerce.md §10.5): each time the
// public host serves an order form's page to a person, one is added to a
// count kept in memory for the form, the link's source word and the Lagos
// day, and the counts are written as totals every few seconds. Nothing of
// the visitor is read into them or kept: no address, no browser, no
// cookie. They are page views: a person who opens the form twice counts
// twice. Counting a person once would mean telling people apart, and
// phones on one network often share an address and the same browser line.
//
// Not counted: a submit (POST), HEAD, a browser's prefetch or preview, a
// later step of the same form (the bag or details reached from the form
// itself), the free-dates lookups a form's script makes, a form that is
// closed or paused, and robots, including the apps that fetch a shared
// link to draw its preview (WhatsApp, Facebook, X, Slack, Telegram).

// VisitKey is what one count is of. Action is uuid.Nil for a snapshot's
// home order form that has no id; Source is "" for none; Day is the Lagos
// day, as a date at midnight UTC.
type VisitKey struct {
	Storefront uuid.UUID
	Action     uuid.UUID
	Source     string
	Day        time.Time
}

// VisitCount is a key and how many visits it had since the last write.
type VisitCount struct {
	VisitKey
	N int
}

// WriteVisits adds counts to the database's totals.
type WriteVisits func(ctx context.Context, counts []VisitCount) error

// DBWriteVisits writes them with taskiem_public_form_visits, all in one
// round trip.
func DBWriteVisits(pool *pgxpool.Pool) WriteVisits {
	return func(ctx context.Context, counts []VisitCount) error {
		if len(counts) == 0 {
			return nil
		}
		b := &pgx.Batch{}
		for _, c := range counts {
			var action *uuid.UUID
			if c.Action != uuid.Nil {
				a := c.Action
				action = &a
			}
			b.Queue(`SELECT taskiem_public_form_visits($1, $2, $3, $4, $5)`, c.Storefront, action, c.Source, c.Day, c.N)
		}
		res := pool.SendBatch(ctx, b)
		var first error
		for range counts {
			var ok bool
			if err := res.QueryRow().Scan(&ok); err != nil && first == nil {
				first = err
			}
		}
		if err := res.Close(); err != nil && first == nil {
			first = err
		}
		return first
	}
}

// MaxVisitKeys bounds the counts held between two writes: past it, a new
// source word is counted as none, and a new form is not counted, so a
// flood of made-up links cannot grow the server's memory.
const MaxVisitKeys = 10000

// VisitFlushEvery is how often counts are written unless the server is
// told otherwise.
const VisitFlushEvery = 10 * time.Second

// Visits holds counts in memory between writes. Add never waits on the
// database, and a write that fails never reaches a page.
type Visits struct {
	write  WriteVisits
	log    *slog.Logger
	mu     sync.Mutex
	counts map[VisitKey]int
	max    int
}

// NewVisits counts visits and writes them with write.
func NewVisits(write WriteVisits, log *slog.Logger) *Visits {
	if log == nil {
		log = slog.Default()
	}
	return &Visits{write: write, log: log, counts: map[VisitKey]int{}, max: MaxVisitKeys}
}

// Add counts one visit.
func (v *Visits) Add(k VisitKey) { v.addN(k, 1) }

func (v *Visits) addN(k VisitKey, n int) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if _, ok := v.counts[k]; !ok && len(v.counts) >= v.max {
		k.Source = ""
		if _, ok := v.counts[k]; !ok {
			return
		}
	}
	v.counts[k] += n
}

// Pending is how many visits are held, not yet written.
func (v *Visits) Pending() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	n := 0
	for _, c := range v.counts {
		n += c
	}
	return n
}

// Flush writes the counts held. Those of a failed write are held again,
// to be tried with the next (as far as MaxVisitKeys allows).
func (v *Visits) Flush(ctx context.Context) error {
	v.mu.Lock()
	held := v.counts
	v.counts = map[VisitKey]int{}
	v.mu.Unlock()
	if len(held) == 0 {
		return nil
	}
	out := make([]VisitCount, 0, len(held))
	for k, n := range held {
		out = append(out, VisitCount{VisitKey: k, N: n})
	}
	err := v.write(ctx, out)
	if err != nil {
		for _, c := range out {
			v.addN(c.VisitKey, c.N)
		}
	}
	return err
}

// Run writes the counts every interval until stop is closed, then once
// more, so a server shutting down keeps what it counted.
func (v *Visits) Run(stop <-chan struct{}, every time.Duration) {
	if every <= 0 {
		every = VisitFlushEvery
	}
	t := time.NewTicker(every)
	defer t.Stop()
	flush := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := v.Flush(ctx); err != nil && !errors.Is(err, context.Canceled) {
			v.log.Warn("public host: form visits not written yet", "err", err)
		}
	}
	for {
		select {
		case <-stop:
			flush()
			return
		case <-t.C:
			flush()
		}
	}
}

// botWords are in the browser line of robots and of the apps that fetch a
// shared link to draw its preview; none is in a person's browser's.
var botWords = []string{
	"bot", "crawl", "spider", "slurp", "preview", "facebookexternalhit", "facebookcatalog", "meta-externalagent",
	"whatsapp", "telegram", "skype", "discord", "embedly", "pinterest", "vkshare", "w3c_validator",
	"lighthouse", "pagespeed", "curl/", "wget/", "python-", "go-http-client", "okhttp", "java/", "axios/", "node-fetch",
	"httpclient", "libwww", "scrapy", "monitor", "uptime", "pingdom",
}

// IsBot reports whether a browser line is a robot's or a link preview's,
// or missing.
func IsBot(ua string) bool {
	ua = strings.ToLower(strings.TrimSpace(ua))
	if ua == "" {
		return true
	}
	for _, w := range botWords {
		if strings.Contains(ua, w) {
			return true
		}
	}
	return false
}

// prefetched reports whether a request is a browser fetching a page
// ahead, before (or without) the person opening it.
func prefetched(h http.Header) bool {
	for _, name := range []string{"Sec-Purpose", "Purpose", "X-Purpose", "X-Moz"} {
		v := strings.ToLower(h.Get(name))
		if strings.Contains(v, "prefetch") || strings.Contains(v, "preview") || strings.Contains(v, "prerender") {
			return true
		}
	}
	return false
}

// visitStep reports whether an order form's GET opens the form, rather
// than a later step of it: no step, or the bag reached from elsewhere
// (the shop's page), not from the form's own pages (a line removed, the
// bag changed from the details).
func visitStep(r *http.Request, action string) bool {
	switch r.URL.Query().Get("step") {
	case "":
		return true
	case stepBag:
		ref, err := url.Parse(r.Referer())
		if err != nil || ref.Path == "" {
			return true
		}
		return ref.Path != action
	}
	return false
}

// countVisit counts r as a visit to the order form act, when it is one:
// a person's GET of the page.
func (s *Server) countVisit(r *http.Request, site Site, act storefront.PublicAction, src string) {
	if s.Visits == nil || r.Method != http.MethodGet || act.Kind != "order" || site.Kind != "storefront" || site.ID == uuid.Nil {
		return
	}
	if IsBot(r.UserAgent()) || prefetched(r.Header) {
		return
	}
	k := VisitKey{Storefront: site.ID, Source: storefront.CleanSource(src), Day: dayIn(s.now(), lagos)}
	if act.ID != nil {
		k.Action = *act.ID
	}
	s.Visits.Add(k)
}

// dayIn is t's day in loc, as a date at midnight UTC.
func dayIn(t time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
