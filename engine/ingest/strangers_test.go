package ingest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

// One address that makes up a new business id for each request is paced
// by its address alone, before anything is looked up, so it cannot spend
// the lookups a business this edge has not seen yet needs for its first
// delivery. What it sends to a business the edge knows is answered as
// before.
func TestAnAddressMakingUpBusinessesIsPacedBeforeTheLookup(t *testing.T) {
	e := runtimetest.New(t)
	h := &Handler{Store: e.Store, Secrets: e.Vault, Connections: e.Vault, Registry: e.Registry}
	post := func(addr string, tenant uuid.UUID) int {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/"+tenant.String()+"/x", strings.NewReader(`{}`))
		r.RemoteAddr = addr + ":40000"
		h.ServeHTTP(w, r)
		return w.Code
	}
	const stranger, provider = "203.0.113.9", "198.51.100.7"
	codes := map[int]int{}
	for range 600 {
		codes[post(stranger, uuid.New())]++
	}
	if codes[http.StatusNotFound] == 0 || codes[http.StatusTooManyRequests] == 0 {
		t.Fatalf("600 made-up businesses from one address: %v; want some not found, then paced", codes)
	}
	// Lookups come back at a hundred a second. The stranger carries on;
	// the business's own first delivery here is still looked up.
	time.Sleep(50 * time.Millisecond)
	for range 20 {
		post(stranger, uuid.New())
	}
	if c := post(provider, e.Tenant); c != http.StatusNotFound { // no webhook at /x, but the business was found
		t.Fatalf("a business's first delivery at this edge while one address makes up ids: %d", c)
	}
	// Nothing was looked up for the paced address's last made-up id.
	id := uuid.New()
	if c := post(stranger, id); c != http.StatusTooManyRequests {
		t.Fatalf("a paced address's next made-up id: %d", c)
	}
	h.tenants.mu.Lock()
	_, looked := h.tenants.entries[id]
	h.tenants.mu.Unlock()
	if looked {
		t.Error("a paced address's made-up id was looked up")
	}
	// A business the edge knows is not closed to that address.
	if c := post(stranger, e.Tenant); c != http.StatusNotFound {
		t.Errorf("the paced address at a known business: %d; want it answered as before", c)
	}
}
