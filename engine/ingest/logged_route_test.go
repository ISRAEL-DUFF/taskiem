package ingest

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

var pathParam = regexp.MustCompile(`\{[^}]*\}|\*`)

// A delivery that could not be recorded is logged by its route, never by
// its path: a webhook's path, a path secret, a callback's token and a
// test address's token are each the address's key.
func TestFailedDeliveriesAreLoggedByRoute(t *testing.T) {
	const marker = "zzLINKVALUEzz"
	var out bytes.Buffer
	h := &Handler{Logger: slog.New(slog.NewTextHandler(&out, nil))}
	// The router is made on the first request.
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/not-a-business/x", nil))
	routes := h.router.(chi.Routes)
	seen := 0
	err := chi.Walk(routes, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		seen++
		path := pathParam.ReplaceAllString(route, marker)
		rctx := chi.NewRouteContext()
		if !routes.Match(rctx, method, path) {
			t.Errorf("%s %s: %s does not reach it", method, route, path)
			return nil
		}
		req := httptest.NewRequest(method, path+"?token="+marker, nil)
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
		out.Reset()
		h.unavailable(httptest.NewRecorder(), req, errors.New("boom"))
		logged := out.String()
		// The tenant's id is named on its own; it opens nothing.
		logged = strings.Replace(logged, "tenant="+marker, "", 1)
		if !strings.Contains(logged, "level=ERROR") || strings.Contains(logged, marker) {
			t.Errorf("%s %s: logged %q", method, route, logged)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen < 10 {
		t.Fatalf("only %d routes were walked", seen)
	}
}
