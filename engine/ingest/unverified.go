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

// The place is the caller's to choose: an address that names a business
// that does not exist, a new one each time, would never empty a bucket
// kept by place, and each such request costs a lookup from the one
// budget every business not yet seen by this edge needs for its first
// delivery (gateLookup). So those failures, and the answers that say the
// lookups are spent, also count against the address alone
// (Handler.strangers): strangerRate a second with a burst of
// strangerBurst, half the shared burst. Past that nothing is looked up
// for the address, until it has tokens again. A business the edge already
// knows costs no shared lookup, so the address's requests to it go on as
// before: a provider that still delivers to businesses that have gone is
// not shut out of the ones that remain.
const (
	strangerRate  = 10
	strangerBurst = 50
)

// A webhook that asks for no proof (auth: none) takes calls from anyone,
// so a call there verifies nothing. Each address may make openRate such
// calls a second at one business, with a burst of openBurst (Handler.open);
// past that it gets 429 there. Together they spend at most half the
// business's ceiling (gateEntry.open).
const (
	openRate  = 10
	openBurst = 50
)

// unverifiedGate holds those buckets by address and place. It is bounded
// and per process, as the tenant gate is.
type unverifiedGate struct {
	mu sync.Mutex
	by map[string]*rate.Limiter
	// rate and burst of each bucket; zero is unverifiedRate and
	// unverifiedBurst.
	rate  rate.Limit
	burst int
}

// limits is the rate and burst of the gate's buckets.
func (g *unverifiedGate) limits() (rate.Limit, int) {
	if g.burst == 0 {
		return unverifiedRate, unverifiedBurst
	}
	return g.rate, g.burst
}

// blocked reports whether the key has no failure left to spend.
func (g *unverifiedGate) blocked(key string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	l := g.by[key]
	return l != nil && l.Tokens() < 1
}

// take spends one token of the key's, and reports whether it had one.
func (g *unverifiedGate) take(key string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.bucket(key).Allow()
}

// miss spends one failure.
func (g *unverifiedGate) miss(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.bucket(key).Allow()
}

// bucket is the key's bucket, made full if it is new. The caller holds
// the lock.
func (g *unverifiedGate) bucket(key string) *rate.Limiter {
	if g.by == nil {
		g.by = map[string]*rate.Limiter{}
	}
	l := g.by[key]
	if l == nil {
		if len(g.by) >= unverifiedMax {
			g.evict()
		}
		l = rate.NewLimiter(g.limits())
		g.by[key] = l
	}
	return l
}

// evict makes room: buckets that have refilled first, then any.
func (g *unverifiedGate) evict() {
	now := time.Now()
	_, burst := g.limits()
	for k, l := range g.by {
		if l.TokensAt(now) >= float64(burst) {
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
