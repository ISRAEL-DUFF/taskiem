package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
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
