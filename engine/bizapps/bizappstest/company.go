// Package bizappstest is a company with its own system, for tests: Gorro,
// which keeps people's savings in a map of its own and answers Taskiem's
// requests as docs/contracts/app-v1.md says, checking the signature first
// and deciding whose data to show by customer alone. It can also behave
// badly, as real systems do.
package bizappstest

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/egress"
)

// Host is the company's address, on a name nobody has.
const Host = "api.gorro.example"

// Company is a running system.
type Company struct {
	T      testing.TB
	Server *httptest.Server

	mu    sync.Mutex
	keys  []string
	saved map[string]int64 // by phone, as the company knew them before
	done  map[string]any   // by Taskiem-Request
	seen  []bizapps.Request
	ids   []string
	// Bad, when set, answers in place of the company.
	bad   func(w http.ResponseWriter, r *http.Request, q bizapps.Request) bool
	relay http.Handler
	two   twoWay
}

// New starts a company that accepts keys.
func New(t testing.TB, keys ...string) *Company {
	c := &Company{T: t, keys: keys, saved: map[string]int64{}, done: map[string]any{}, two: newTwoWay()}
	c.Server = httptest.NewTLSServer(http.HandlerFunc(c.serve))
	t.Cleanup(c.Server.Close)
	return c
}

// URL is the address in the app's document.
func (c *Company) URL() string { return "https://" + net.JoinHostPort(Host, c.port()) + "/taskiem" }

func (c *Company) port() string {
	u, _ := url.Parse(c.Server.URL)
	return u.Port()
}

type names struct{}

func (names) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	if host == Host {
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

// Guard lets business apps' calls reach this company, and nothing else.
func (c *Company) Guard() *egress.Guard {
	pool := x509.NewCertPool()
	pool.AddCert(c.Server.Certificate())
	return &egress.Guard{Resolver: names{}, Loopback: map[string]string{"business_app": c.port()},
		TLS: &tls.Config{RootCAs: pool, ServerName: "example.com", MinVersion: tls.VersionTLS12}}
}

// Keys sets the keys it accepts.
func (c *Company) Keys(keys ...string) { c.mu.Lock(); c.keys = keys; c.mu.Unlock() }

// Save gives a customer of the company's money there.
func (c *Company) Save(phone string, naira int64) {
	c.mu.Lock()
	c.saved[phone] = naira
	c.mu.Unlock()
}

// Behave has fn answer first: true when it did.
func (c *Company) Behave(fn func(w http.ResponseWriter, r *http.Request, q bizapps.Request) bool) {
	c.mu.Lock()
	c.bad = fn
	c.mu.Unlock()
}

// Relay has another server answer in its place, over its own address.
func (c *Company) Relay(to http.Handler) {
	c.mu.Lock()
	c.relay = to
	c.mu.Unlock()
}

// Seen are the requests it accepted, and their numbers.
func (c *Company) Seen() ([]bizapps.Request, []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]bizapps.Request(nil), c.seen...), append([]string(nil), c.ids...)
}

// Forget empties Seen.
func (c *Company) Forget() { c.mu.Lock(); c.seen, c.ids = nil, nil; c.mu.Unlock() }

func (c *Company) serve(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/class.png":
		img := image.NewRGBA(image.Rect(0, 0, 1200, 600))
		_ = png.Encode(w, img)
		return
	case "/not-one.png":
		_, _ = io.WriteString(w, "<svg onload=alert(1)>")
		return
	}
	c.mu.Lock()
	relay := c.relay
	c.mu.Unlock()
	if relay != nil {
		relay.ServeHTTP(w, r)
		return
	}
	body, _ := io.ReadAll(r.Body)
	c.mu.Lock()
	keys, bad := c.keys, c.bad
	c.mu.Unlock()
	var q bizapps.Request
	_ = json.Unmarshal(body, &q)
	if bad != nil && bad(w, r, q) {
		return
	}
	// First the signature: anyone can send a request that names a customer.
	if bizapps.Verify(r.Header.Get(bizapps.HeaderSignature), time.Now(), body, keys...) != nil {
		http.Error(w, "wrong signature", http.StatusUnauthorized)
		return
	}
	id := r.Header.Get(bizapps.HeaderRequest)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seen, c.ids = append(c.seen, q), append(c.ids, id)
	// The same request is answered the same way, and done once.
	out, ok := c.done[id]
	if !ok {
		out = c.answer(id, q)
		c.done[id] = out
	}
	if out == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

// Do does a request as if it had been answered, for a line that is cut
// before the answer goes back.
func (c *Company) Do(id string, q bizapps.Request) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.done[id]; !ok {
		c.done[id] = c.answer(id, q)
	}
}

func naira(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return "₦" + s
}

func (c *Company) answer(id string, q bizapps.Request) any {
	if out, ok := c.twoWay(id, q); ok {
		return out
	}
	if q.Kind != bizapps.KindCommand {
		return nil
	}
	// Whose data: customer, never input.
	have, known := c.saved[q.Customer.Phone]
	if !known {
		return map[string]any{"sorry": map[string]any{"text": "We do not know this phone number yet. Open a Gorro account first."}}
	}
	first, _, _ := strings.Cut(q.Customer.Name, " ")
	switch q.Command {
	case "home":
		return map[string]any{"answer": map[string]any{"type": "home", "title": "Gorro", "sub": "Hello " + first,
			"tiles":   []any{map[string]any{"label": "Saved", "value": naira(have)}, map[string]any{"label": "Ajo", "value": "None"}},
			"buttons": []any{map[string]any{"label": "Balance", "command": "balance"}, map[string]any{"label": "Move ₦500", "command": "move", "input": map[string]any{"amount": 500, "to": "Rent"}}}}}
	case "balance":
		return map[string]any{"answer": map[string]any{"type": "card", "title": "Gorro balance", "pairs": []any{map[string]any{"label": "Saved", "value": naira(have)}},
			"buttons": []any{map[string]any{"label": "Statement", "command": "statement"}}}}
	case "statement":
		return map[string]any{"answer": map[string]any{"type": "list", "title": "Statement", "rows": []any{map[string]any{"title": "Saved", "sub": "12 Dec", "value": naira(have)}}}}
	case "classes":
		at := "https://" + net.JoinHostPort(Host, c.port())
		if q.Full {
			return map[string]any{"full": map[string]any{"title": "Classes", "sub": "This week", "sections": []any{
				map[string]any{"type": "home", "tiles": []any{map[string]any{"label": "Left on your plan", "value": "4 classes"}}},
				map[string]any{"type": "card", "title": "Sunset spin", "photo": map[string]any{"link": at + "/not-one.png", "words": "A spin class"}},
				map[string]any{"type": "list", "title": "Later", "rows": []any{map[string]any{"title": "Yoga", "sub": "Friday", "button": map[string]any{"label": "Statement", "command": "statement"}}}}}}}
		}
		return map[string]any{"answer": map[string]any{"type": "card", "title": "Sunset spin", "sub": "Tomorrow, 6:30 pm", "open": true,
			"photo": map[string]any{"link": at + "/class.png", "words": "A spin class"}}}
	case "journey":
		return map[string]any{"answer": map[string]any{"type": "steps", "title": "Your card is on its way", "steps": []any{
			map[string]any{"title": "Printed", "state": "done"}, map[string]any{"title": "With the rider", "state": "now"}, map[string]any{"title": "Yours", "state": "next"}}}}
	case "move":
		n, _ := q.Input["amount"].(float64)
		if int64(n) > have {
			return map[string]any{"sorry": map[string]any{"text": "You have " + naira(have) + " in Gorro."}}
		}
		if q.Preview {
			return map[string]any{"answer": map[string]any{"type": "text", "text": fmt.Sprintf("Move %s to %v. No fee.", naira(int64(n)), q.Input["to"])}}
		}
		c.saved[q.Customer.Phone] = have - int64(n)
		return map[string]any{"answer": map[string]any{"type": "text", "text": fmt.Sprintf("Moved. You have %s left.", naira(have-int64(n)))}}
	}
	return map[string]any{"sorry": map[string]any{"text": "We do not do that."}}
}

// Document is the company's app.
func (c *Company) Document() map[string]any {
	return map[string]any{
		"app": bizapps.Version, "handle": "gorro", "name": "Gorro", "about": "Save, and see what you have saved", "colour": "purple",
		"sees": []any{"name", "phone"}, "connection": map[string]any{"url": c.URL()}, "home": map[string]any{"command": "home"},
		"commands": []any{
			map[string]any{"name": "home", "about": "What you have", "answers_at_once": true},
			map[string]any{"name": "balance", "about": "What you have saved", "says": []any{"how much have I saved"}, "answers_at_once": true},
			map[string]any{"name": "statement", "about": "What went in and out", "answers_at_once": true},
			map[string]any{"name": "classes", "about": "What is on", "answers_at_once": true},
			map[string]any{"name": "journey", "about": "Where your card is", "answers_at_once": true},
			map[string]any{"name": "move", "title": "Move money", "about": "Move savings to a goal", "input": map[string]any{
				"required": []any{"amount", "to"}, "properties": map[string]any{
					"amount": map[string]any{"type": "number", "title": "How much", "minimum": 1},
					"to":     map[string]any{"type": "string", "title": "To", "enum": []any{"Rent", "School fees"}}}}},
		},
		"on":   map[string]any{"added": true, "removed": true},
		"help": map[string]any{"phone": "+2348030000000", "hours": "Every day, 7 am to 9 pm"},
	}
}
