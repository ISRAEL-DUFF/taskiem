package api_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
)

// another is a second server over the world's database, as a second
// replica behind the same load balancer: its own memory, the same store.
func (w *world) another(t *testing.T) *client {
	t.Helper()
	srv := &api.Server{Store: w.env.Store, Vault: w.env.Vault, Registry: w.env.Registry, Connectors: w.env.Connectors, AllowSignup: true, Egress: w.env.Egress,
		Logger: slog.New(slog.DiscardHandler), SignupPerAddress: -1, LoginBurst: w.srv.LoginBurst, TrustProxy: w.srv.TrustProxy}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return &client{t: t, base: ts.URL}
}

// Sign-in attempts from one address are counted once for every server:
// a second server gives the address no tries of its own.
func TestSignInPerAddressIsCountedAcrossServers(t *testing.T) {
	w := newWorld(t)
	w.srv.LoginBurst = 3
	w.srv.TrustProxy = true
	w.tenant(t, "Acme", "owner@acme.test")
	servers := []*client{{t: t, base: w.base}, w.another(t)}
	var got []int
	for i := range 6 {
		// A different email each time: the limit under test is the
		// address's, not an account's.
		st, _ := servers[i%2].do("POST", "/v1/auth/login", map[string]any{"email": fmt.Sprintf("nobody%d@acme.test", i), "password": "wrong password!!"}, "X-Forwarded-For", "203.0.113.7")
		got = append(got, st)
	}
	if !slices.Equal(got, []int{401, 401, 401, 429, 429, 429}) {
		t.Errorf("six tries from one address over two servers: %v, want three taken and three refused", got)
	}
	if st, _ := servers[1].do("POST", "/v1/auth/login", map[string]any{"email": "nobody@acme.test", "password": "wrong password!!"}, "X-Forwarded-For", "203.0.113.8"); st != 401 {
		t.Errorf("another address: %d", st)
	}
}

// Sign-in attempts at one account are counted once for every server too.
func TestSignInPerAccountIsCountedAcrossServers(t *testing.T) {
	w := newWorld(t)
	w.srv.LoginBurst = 3
	w.srv.TrustProxy = true
	servers := []*client{{t: t, base: w.base}, w.another(t)}
	var got []int
	for i := range 6 {
		st, _ := servers[i%2].do("POST", "/v1/auth/login", map[string]any{"email": "nobody@acme.test", "password": "wrong password!!"}, "X-Forwarded-For", fmt.Sprintf("203.0.113.%d", i+1))
		got = append(got, st)
	}
	if !slices.Equal(got, []int{401, 401, 401, 429, 429, 429}) {
		t.Errorf("six tries at one account over two servers: %v, want three taken and three refused", got)
	}
}

// Guesses at the code of an authenticator being set up are counted once
// for every server: five, wherever they land.
func TestAuthenticatorCodeGuessesAreCountedAcrossServers(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(200, "POST", "/v1/me/totp", map[string]any{"password": testPassword})
	second := w.another(t)
	second.token = owner.token
	servers := []*client{owner, second}
	var got []int
	for i := range 8 {
		st, _ := servers[i%2].do("POST", "/v1/me/totp/confirm", map[string]any{"code": "000000"})
		got = append(got, st)
	}
	if !slices.Equal(got, []int{422, 422, 422, 422, 422, 429, 429, 429}) {
		t.Errorf("eight guesses over two servers: %v, want five taken and three refused", got)
	}
}

// A server that starts afresh has no tries of its own to give either.
func TestSignInCountOutlivesAServer(t *testing.T) {
	w := newWorld(t)
	w.srv.LoginBurst = 2
	w.srv.TrustProxy = true
	try := func(c *client, i int) int {
		st, _ := c.do("POST", "/v1/auth/login", map[string]any{"email": fmt.Sprintf("nobody%d@acme.test", i), "password": "wrong password!!"}, "X-Forwarded-For", "203.0.113.9")
		return st
	}
	first := &client{t: t, base: w.base}
	if a, b := try(first, 0), try(first, 1); a != 401 || b != 401 {
		t.Fatalf("the first two tries: %d %d", a, b)
	}
	if st := try(w.another(t), 2); st != 429 {
		t.Errorf("a new server took a third try: %d", st)
	}
}

// When the count cannot be read, the attempt is refused, not let through.
func TestAttemptIsRefusedWhenTheCountCannotBeRead(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	if !w.srv.Attempt(ctx, "test:one", time.Minute, 5) {
		t.Fatal("a first attempt was refused")
	}
	cancel()
	if w.srv.Attempt(ctx, "test:two", time.Minute, 5) {
		t.Error("an attempt was let through with no count read")
	}
}

// A bucket refills at its pace and no faster, and each key has its own.
func TestAttemptBucketRefills(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	second := &api.Server{Store: w.env.Store, Logger: slog.New(slog.DiscardHandler)}
	take := func(s *api.Server, key string) bool { return s.Attempt(ctx, key, 300*time.Millisecond, 2) }
	if !take(w.srv, "test:a") || !take(second, "test:a") {
		t.Fatal("a burst of two was not given")
	}
	if take(w.srv, "test:a") || take(second, "test:a") {
		t.Fatal("a third was given at once")
	}
	if !take(second, "test:b") {
		t.Error("another key was refused")
	}
	time.Sleep(350 * time.Millisecond)
	if !take(second, "test:a") {
		t.Error("nothing was given back after the pace")
	}
	if take(w.srv, "test:a") {
		t.Error("more than one was given back after one pace")
	}
}
