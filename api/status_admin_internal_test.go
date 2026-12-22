package api

import (
	"crypto/sha256"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/israel-duff/taskiem/engine/db/dbtest"
	"github.com/israel-duff/taskiem/engine/runtime"
)

// Wrong operator tokens from one address use up its tries; after that
// the address is refused before any token is compared, so even the right
// one does not pass until it has waited. Another address is not held back.
func TestStatusAdminStopsComparingAfterTooManyWrongTokens(t *testing.T) {
	const good = "tsk_ops_right"
	s := &Server{Store: &runtime.Store{Pool: dbtest.New(t).App}, Logger: slog.New(slog.DiscardHandler), Status: &StatusSettings{Tokens: []OperatorToken{{Name: "ada", Hash: sha256.Sum256([]byte(good))}}}}
	h := s.statusAdmin(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	try := func(addr, token string) int {
		r := httptest.NewRequest(http.MethodGet, "/incidents", nil)
		r.RemoteAddr = addr + ":5000"
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := try("203.0.113.9", good); c != http.StatusNoContent {
		t.Fatalf("the right token: %d", c)
	}
	for i := range 10 {
		if c := try("203.0.113.9", "tsk_ops_guess"); c != http.StatusUnauthorized {
			t.Fatalf("wrong token %d: %d", i+1, c)
		}
	}
	if c := try("203.0.113.9", "tsk_ops_guess"); c != http.StatusTooManyRequests {
		t.Fatalf("a wrong token past the limit: %d", c)
	}
	if c := try("203.0.113.9", good); c != http.StatusTooManyRequests {
		t.Fatalf("the right token from an address past the limit: %d; want it refused unread", c)
	}
	if c := try("198.51.100.7", good); c != http.StatusNoContent {
		t.Fatalf("the right token from another address: %d", c)
	}
}

// The tries are every server's: an address past its tries at one server
// is refused before any token is compared at another, or at the same one
// started again, so the right token does not pass there either. A right
// token within the tries does not use them up.
func TestStatusAdminStopsComparingAtEveryServer(t *testing.T) {
	const good = "tsk_ops_right"
	pool := dbtest.New(t).App
	server := func() func(addr, token string) int {
		s := &Server{Store: &runtime.Store{Pool: pool}, Logger: slog.New(slog.DiscardHandler), Status: &StatusSettings{Tokens: []OperatorToken{{Name: "ada", Hash: sha256.Sum256([]byte(good))}}}}
		h := s.statusAdmin(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
		return func(addr, token string) int {
			r := httptest.NewRequest(http.MethodGet, "/incidents", nil)
			r.RemoteAddr = addr + ":5000"
			r.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			return w.Code
		}
	}
	first, second := server(), server()
	// The right token, many times over, at both: none of its tries is kept.
	for i := range 30 {
		for _, try := range []func(string, string) int{first, second} {
			if c := try("203.0.113.9", good); c != http.StatusNoContent {
				t.Fatalf("the right token, time %d: %d", i+1, c)
			}
		}
	}
	for i := range 10 {
		if c := first("203.0.113.9", "tsk_ops_guess"); c != http.StatusUnauthorized {
			t.Fatalf("wrong token %d: %d", i+1, c)
		}
	}
	if c := second("203.0.113.9", "tsk_ops_guess"); c != http.StatusTooManyRequests {
		t.Errorf("a wrong token past the limit, at another server: %d", c)
	}
	if c := second("203.0.113.9", good); c != http.StatusTooManyRequests {
		t.Errorf("the right token from an address past its tries, at another server: %d; want it refused unread", c)
	}
	if c := second("198.51.100.7", good); c != http.StatusNoContent {
		t.Errorf("the right token from another address: %d", c)
	}
}
