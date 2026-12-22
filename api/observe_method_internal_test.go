package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/israel-duff/taskiem/engine/telemetry"
)

// Requests are counted by route, method and status. A method outside the
// standard ones is counted as "other": a caller making methods up does
// not add a series for each, kept for the life of the process.
func TestRequestsWithMadeUpMethodsAreCountedAsOther(t *testing.T) {
	series := func() int {
		ch := make(chan prometheus.Metric, 1<<20)
		telemetry.HTTPRequests.Collect(ch)
		close(ch)
		return len(ch)
	}
	h := observe(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusMethodNotAllowed) }))
	send := func(method string) {
		r := httptest.NewRequest(http.MethodGet, "/v1/auth/login", nil)
		r.Method = method
		h.ServeHTTP(httptest.NewRecorder(), r)
	}
	send("MADEUP") // "other" itself is there before the count
	before := series()
	for i := range 300 {
		send(fmt.Sprintf("MADEUP%d", i))
	}
	if grew := series() - before; grew != 0 {
		t.Errorf("300 requests with made-up methods added %d series to taskiem_http_requests_total", grew)
	}
	for _, m := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodHead, http.MethodOptions} {
		if got := methodLabel(m); got != m {
			t.Errorf("%s is counted as %q", m, got)
		}
	}
	if got := methodLabel("get"); got != "other" {
		t.Errorf("a method in another case is counted as %q", got)
	}
}
