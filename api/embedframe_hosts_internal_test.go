package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Requests under made-up Host names cost a bounded number of lookups,
// and do not push a real custom domain out of what the server remembers:
// it is still served as that app's, without a lookup for each request.
func TestMadeUpHostsCostABoundedNumberOfLookups(t *testing.T) {
	app := uuid.New()
	lookups := map[string]int{}
	s := &Server{PublicURL: "https://app.taskiem.test"}
	s.hostLookup = func(_ context.Context, host string) (uuid.UUID, error) {
		lookups[host]++
		if host == "portal.partner.test" {
			return app, nil
		}
		return uuid.Nil, nil
	}
	var served uuid.UUID
	h := s.customDomains(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served, _ = hostAppFrom(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))
	get := func(host string) int {
		r := httptest.NewRequest(http.MethodGet, "/embed/x.js", nil)
		r.Host = host
		w := httptest.NewRecorder()
		served = uuid.Nil
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := get("portal.partner.test"); c != http.StatusNoContent || served != app {
		t.Fatalf("the custom domain: %d %v", c, served)
	}
	start := time.Now()
	codes := map[int]int{}
	for i := range 30000 {
		codes[get(fmt.Sprintf("made-up-%d.example", i))]++
	}
	total := 0
	for host, n := range lookups {
		if host != "portal.partner.test" {
			total += n
		}
	}
	allowed := hostLookupBurst + int(time.Since(start).Seconds()*hostLookupRate) + 1
	if total > allowed {
		t.Errorf("%d lookups for made-up hosts in %v; want at most %d", total, time.Since(start), allowed)
	}
	if codes[http.StatusServiceUnavailable] == 0 {
		t.Errorf("made-up hosts past the budget: %v; want them told to try again", codes)
	}
	if n := len(s.hosts.m); n > hostCacheMax {
		t.Errorf("%d hosts remembered; want at most %d", n, hostCacheMax)
	}
	// The real domain was not forgotten, and is not looked up again.
	if c := get("portal.partner.test"); c != http.StatusNoContent || served != app || lookups["portal.partner.test"] != 1 {
		t.Fatalf("the custom domain after the flood: %d %v, %d lookups", c, served, lookups["portal.partner.test"])
	}
	// Its answer has aged and the shared budget is spent: it is checked
	// again from its own budget, and never served as the platform's host.
	s.hosts.mu.Lock()
	e := s.hosts.m["portal.partner.test"]
	e.at = time.Now().Add(-2 * hostCacheTTL)
	s.hosts.m["portal.partner.test"] = e
	s.hosts.mu.Unlock()
	if c := get("portal.partner.test"); c != http.StatusNoContent || served != app {
		t.Fatalf("the custom domain once its answer aged: %d %v", c, served)
	}
}

// floodedHosts is a server one caller has sent made-up Host names to,
// past what looking hosts up may cost, with a verified custom domain it
// has not served yet.
func floodedHosts(t *testing.T, s *Server, app uuid.UUID, whole bool) (get func(host string) (int, uuid.UUID), lookups map[string]int) {
	t.Helper()
	lookups = map[string]int{} // by host; "" counts the times the set was read
	s.hostLookup = func(_ context.Context, host string) (uuid.UUID, error) {
		lookups[host]++
		if host == "portal.partner.test" {
			return app, nil
		}
		return uuid.Nil, nil
	}
	s.hostList = func(context.Context, int) (map[string]uuid.UUID, bool, error) {
		lookups[""]++
		return map[string]uuid.UUID{"portal.partner.test": app}, whole, nil
	}
	var served uuid.UUID
	h := s.customDomains(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served, _ = hostAppFrom(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))
	get = func(host string) (int, uuid.UUID) {
		r := httptest.NewRequest(http.MethodGet, "/embed/x.js", nil)
		r.Host = host
		w := httptest.NewRecorder()
		served = uuid.Nil
		h.ServeHTTP(w, r)
		return w.Code, served
	}
	for i := range 5000 {
		get(fmt.Sprintf("made-up-%d.example", i))
	}
	return get, lookups
}

// Made-up Host names do not keep out a verified custom domain this
// server has not served yet (after a restart), nor a name the platform
// itself is reached by: the verified domains are known as a set, which
// made-up names cannot spend, and the platform's names are a list.
func TestMadeUpHostsDoNotShutOutAVerifiedDomainOrThePlatformsNames(t *testing.T) {
	app := uuid.New()
	s := &Server{PublicURL: "https://app.taskiem.test", HooksURL: "https://hooks.taskiem.test/hooks", PlatformHosts: []string{"API.taskiem.test"}}
	get, lookups := floodedHosts(t, s, app, true)
	refused := map[string]int{}
	for i := range 50 {
		get(fmt.Sprintf("made-up-more-%d.example", i))
		if c, served := get("portal.partner.test"); c != http.StatusNoContent || served != app {
			refused["portal.partner.test"]++
		}
		for _, host := range []string{"api.taskiem.test", "hooks.taskiem.test", "app.taskiem.test"} {
			if c, served := get(host); c != http.StatusNoContent || served != uuid.Nil {
				refused[host]++
			}
		}
	}
	if len(refused) > 0 {
		t.Errorf("while one caller made up Host names, of 50 requests each these were not served: %v", refused)
	}
	// With every verified domain known, a made-up name is no custom domain
	// without the database being asked.
	if len(lookups) != 1 || lookups[""] != 1 {
		t.Errorf("with the verified domains known, read once: %d hosts looked up one by one, the set read %d times", len(lookups)-1, lookups[""])
	}
	// A domain verified or removed here: the set is read afresh at once.
	s.hosts.forget("new.partner.test")
	if get("new.partner.test"); lookups[""] != 2 {
		t.Errorf("after a domain changed here the set was read %d times in all; want it read again", lookups[""])
	}
}

// With more verified domains than the server keeps as a set, a domain in
// the set is still served whatever made-up names cost, and a name outside
// it is looked up within the shared bound as before.
func TestMadeUpHostsWithMoreVerifiedDomainsThanAreKept(t *testing.T) {
	app := uuid.New()
	s := &Server{PublicURL: "https://app.taskiem.test"}
	start := time.Now()
	get, lookups := floodedHosts(t, s, app, false)
	for i := range 50 {
		get(fmt.Sprintf("made-up-more-%d.example", i))
		if c, served := get("portal.partner.test"); c != http.StatusNoContent || served != app {
			t.Fatalf("the verified domain, request %d: %d %v", i+1, c, served)
		}
	}
	if allowed := hostLookupBurst + int(time.Since(start).Seconds()*hostLookupRate) + 2; len(lookups) > allowed {
		t.Errorf("%d made-up hosts looked up in %v; want at most %d", len(lookups), time.Since(start), allowed)
	}
	if lookups["portal.partner.test"] != 0 {
		t.Errorf("a domain in the set was looked up by itself %d times", lookups["portal.partner.test"])
	}
}

// logged keeps what a server logs.
type logged struct {
	mu      sync.Mutex
	records []map[string]string
}

func (l *logged) Enabled(context.Context, slog.Level) bool { return true }
func (l *logged) WithAttrs([]slog.Attr) slog.Handler       { return l }
func (l *logged) WithGroup(string) slog.Handler            { return l }
func (l *logged) Handle(_ context.Context, r slog.Record) error {
	m := map[string]string{"msg": r.Message}
	r.Attrs(func(a slog.Attr) bool { m[a.Key] = a.Value.String(); return true })
	l.mu.Lock()
	defer l.mu.Unlock()
	l.records = append(l.records, m)
	return nil
}

// When a host cannot be looked up, the Host the caller sent is logged
// cleaned and cut short: it is the caller's text, of any length.
func TestAHostThatCannotBeLookedUpIsLoggedCleanedAndShort(t *testing.T) {
	out := &logged{}
	s := &Server{PublicURL: "https://app.taskiem.test", Logger: slog.New(out)}
	s.hostLookup = func(context.Context, string) (uuid.UUID, error) { return uuid.Nil, errors.New("the database is away") }
	h := s.customDomains(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	r := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	r.Host = "evil.example\x1b[31m level=ERROR msg=\"all is lost\"\n" + strings.Repeat("a", 5000)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusServiceUnavailable || len(out.records) != 1 {
		t.Fatalf("answered %d, logged %d times", w.Code, len(out.records))
	}
	host := out.records[0]["host"]
	if len(host) > 100 {
		t.Errorf("the host is logged at %d characters", len(host))
	}
	if strings.ContainsFunc(host, func(c rune) bool {
		return !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-' || c == '?' || c == '…')
	}) {
		t.Errorf("the host is logged with what is no part of a name: it starts %q", host[:min(len(host), 40)])
	}
	if !strings.HasPrefix(host, "evil.example") {
		t.Errorf("the host's own name is lost: %q", host)
	}
}
