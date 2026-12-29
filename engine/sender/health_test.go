package sender

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBalances(t *testing.T) {
	ctx := context.Background()
	answer, status := "", http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path == "/api/get-balance" && r.URL.Query().Get("api_key") != "madeup-key-1" ||
			r.URL.Path == "/version1/user" && (r.Header.Get("apiKey") != "madeup-key-2" || r.URL.Query().Get("username") != "taskiem") {
			t.Errorf("%s %s %v", r.Method, r.URL, r.Header)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	termii := &Termii{BaseURL: srv.URL + "/", APIKey: "madeup-key-1", HTTP: srv.Client()}
	at := &AfricasTalking{BaseURL: srv.URL, Username: "taskiem", APIKey: "madeup-key-2", HTTP: srv.Client()}
	for _, c := range []struct {
		p        Accounted
		body     string
		status   int
		amount   float64
		currency string
		fails    string
	}{
		{termii, `{"application":"Taskiem","balance":785.57,"currency":"NGN","user":"T"}`, 200, 785.57, "NGN", ""},
		{termii, `{"balance":"0","currency":"ngn"}`, 200, 0, "NGN", ""},
		{termii, `{"message":"no"}`, 200, 0, "", "did not say"},
		{termii, `{}`, 401, 0, "", "refused our key"},
		{termii, `<html>`, 200, 0, "", "cannot read"},
		{at, `{"UserData":{"balance":"KES 1,785.50"}}`, 200, 1785.5, "KES", ""},
		{at, `{"UserData":{}}`, 200, 0, "", "did not say"},
		{at, `down`, 503, 0, "", "503"},
	} {
		answer, status = c.body, c.status
		b, err := c.p.Balance(ctx)
		if c.fails != "" {
			if err == nil || !strings.Contains(err.Error(), c.fails) {
				t.Errorf("%s %s: %v, want %q", c.p.Name(), c.body, err, c.fails)
			}
			continue
		}
		if err != nil || b.Amount != c.amount || b.Currency != c.currency {
			t.Errorf("%s %s: %+v %v", c.p.Name(), c.body, b, err)
		}
	}
	// No answer at all: the error has no address, which holds the key.
	srv.Close()
	if _, err := termii.Balance(ctx); err == nil || strings.Contains(err.Error(), "madeup") {
		t.Errorf("no answer: %v", err)
	}
}
