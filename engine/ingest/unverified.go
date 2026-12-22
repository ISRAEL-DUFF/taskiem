package ingest

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/israel-duff/taskiem/engine/formguard"
)

// A request that does not verify (no such business or webhook, a bad
// signature or token, a body over the limit) spends none of the rate a
// business's or an app's own deliveries need. It spends this instead:
// each address may fail unverifiedRate times a second, with a burst of
// unverifiedBurst, at one business's address or one app's. Past that,
// its requests there are refused with 429 before anything is read or
// looked up, until it has tokens again. Requests that verify spend
// nothing here, so a provider with one wrongly set secret is slowed only
// at that business.
const (
	unverifiedRate  = 10
	unverifiedBurst = 100
	unverifiedMax   = 20000 // buckets remembered at once
)

// unverifiedGate holds those buckets by address and place. It is bounded
// and per process, as the tenant gate is.
type unverifiedGate struct {
	mu sync.Mutex
	by map[string]*rate.Limiter
}

// blocked reports whether the key has no failure left to spend.
func (g *unverifiedGate) blocked(key string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	l := g.by[key]
	return l != nil && l.Tokens() < 1
}

// miss spends one failure.
func (g *unverifiedGate) miss(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.by == nil {
		g.by = map[string]*rate.Limiter{}
	}
	l := g.by[key]
	if l == nil {
		if len(g.by) >= unverifiedMax {
			g.evict()
		}
		l = rate.NewLimiter(unverifiedRate, unverifiedBurst)
		g.by[key] = l
	}
	l.Allow()
}

// evict makes room: buckets that have refilled first, then any.
func (g *unverifiedGate) evict() {
	now := time.Now()
	for k, l := range g.by {
		if l.TokensAt(now) >= unverifiedBurst {
			delete(g.by, k)
		}
	}
	for k := range g.by {
		if len(g.by) < unverifiedMax {
			return
		}
		delete(g.by, k)
	}
}

// caller is the request's client address as limits key it: the last
// X-Forwarded-For entry when the handler trusts its proxy, the peer
// address otherwise; an IPv6 address cut to its /64.
func (h *Handler) caller(r *http.Request) string {
	if h.TrustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			hops := strings.Split(xff, ",")
			if ip := net.ParseIP(strings.TrimSpace(hops[len(hops)-1])); ip != nil {
				return formguard.ClientKey(ip.String())
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return formguard.ClientKey(host)
}

// paced refuses a request from an address that has spent its failures at
// this place.
func (h *Handler) paced(w http.ResponseWriter, key string) bool {
	if !h.unverified.blocked(key) {
		return false
	}
	w.Header().Set("Retry-After", "1")
	replyErr(w, http.StatusTooManyRequests, "ingest rate exceeded")
	return true
}

// refuse answers a request that did not verify, and counts it against
// its address.
func (h *Handler) refuse(w http.ResponseWriter, key string, status int, msg string) {
	h.unverified.miss(key)
	replyErr(w, status, msg)
}

// notFound is the one answer for a caller that has proved nothing,
// whether the business is unknown, has no webhook at the path, or is
// suspended.
func (h *Handler) notFound(w http.ResponseWriter, key string) {
	h.refuse(w, key, http.StatusNotFound, "not found")
}
