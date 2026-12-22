package api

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

// secretParam is a path parameter whose value is a key by itself: a link's
// token, a code, a key, a secret.
var secretParam = regexp.MustCompile(`(?i)\{[^}]*(token|code|key|secret)[^}]*\}`)

var anyParam = regexp.MustCompile(`\{[^}]*\}|\*`)

const marker = "zzLINKVALUEzz"

// A request that fails, or whose handler panics, is logged by its route,
// never by its path: for every route with a token, a code, a key or a
// secret in its address, the log holds none of the address's values.
func TestFailuresAreLoggedByRouteNotPath(t *testing.T) {
	var out bytes.Buffer
	s := &Server{AllowSignup: true, Ingest: http.NotFoundHandler(), Static: http.NotFoundHandler()}
	routes := s.Handler().(chi.Routes)
	s.Logger = slog.New(slog.NewTextHandler(&out, nil))
	seen := 0
	err := chi.Walk(routes, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if !secretParam.MatchString(route) {
			return nil
		}
		seen++
		path := anyParam.ReplaceAllString(route, marker)
		rctx := chi.NewRouteContext()
		if !routes.Match(rctx, method, path) {
			t.Errorf("%s %s: %s does not reach it", method, route, path)
			return nil
		}
		req := httptest.NewRequest(method, path, nil)
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
		out.Reset()
		s.fail(httptest.NewRecorder(), req, errors.New("boom"))
		s.recoverer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })).ServeHTTP(httptest.NewRecorder(), req)
		logged := out.String()
		if strings.Count(logged, "level=ERROR") != 2 {
			t.Errorf("%s %s: logged %q", method, route, logged)
		}
		if strings.Contains(logged, marker) {
			t.Errorf("%s %s: the log holds a value from the address: %s", method, route, logged)
		}
		if !strings.Contains(logged, strings.ReplaceAll(route, "/*/", "/")) {
			t.Errorf("%s %s: the log does not name the route: %s", method, route, logged)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen < 5 {
		t.Fatalf("only %d routes with a token, code, key or secret were walked", seen)
	}
}
