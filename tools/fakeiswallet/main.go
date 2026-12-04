// Command fakeiswallet serves the stand-in iswallet (connectors/iswallet/
// iswallettest) on an address, for the web's end-to-end server and for
// trying bills by hand (docs/spec/bills-airtime.md §8):
//
//	go run ./tools/fakeiswallet -addr 127.0.0.1:12830 -hooks http://localhost:18080/hooks/platform/iswallet@1?mode=test
//
// Point Taskiem's iswallet test client at it (TASKIEM_ISWALLET_TEST_URL)
// and sign its events with the platform client's webhook secret (-secret).
// Payments are paid at once; -pending holds them until they are completed
// or failed, each by a signed event posted to -hooks:
//
//	curl -X POST 'http://127.0.0.1:12830/_standin/complete?id=bp_0001'
//	curl -X POST 'http://127.0.0.1:12830/_standin/fail?id=bp_0001&code=BILLER_UNAVAILABLE'
//	curl -X POST 'http://127.0.0.1:12830/_standin/reverse?id=bp_0001'
//	curl -X POST 'http://127.0.0.1:12830/_standin/down?biller=mtn&down=true'
//	curl -X POST 'http://127.0.0.1:12830/_standin/balance?wallet=w_1&kobo=0'
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:12830", "where to listen")
	hooks := flag.String("hooks", "", "where events are posted (Taskiem's /hooks/platform/iswallet@1?mode=test); none: events are only answered")
	secret := flag.String("secret", "whsec_standin", "the secret events are signed with")
	pending := flag.Bool("pending", false, "hold payments pending until completed or failed")
	flag.Parse()
	s := iswallettest.New()
	s.Secret = *secret
	if *pending {
		s.Next(iswallettest.Pending)
	}
	mux := http.NewServeMux()
	mux.Handle("/", s)
	send := func(w http.ResponseWriter, ev iswallettest.Event, err error) {
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		out := map[string]any{"event": ev.Type, "body": json.RawMessage(ev.Body)}
		if *hooks != "" {
			code, err := iswallettest.Deliver(*hooks, ev)
			out["delivered"], out["status"] = err == nil, code
			if err != nil {
				out["error"] = err.Error()
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	}
	mux.HandleFunc("POST /_standin/complete", func(w http.ResponseWriter, r *http.Request) {
		ev, err := s.Complete(r.URL.Query().Get("id"))
		send(w, ev, err)
	})
	mux.HandleFunc("POST /_standin/fail", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			code = "BILLER_UNAVAILABLE"
		}
		ev, err := s.Fail(r.URL.Query().Get("id"), code)
		send(w, ev, err)
	})
	mux.HandleFunc("POST /_standin/reverse", func(w http.ResponseWriter, r *http.Request) {
		ev, err := s.Reverse(r.URL.Query().Get("id"), "BILLER_REVERSED")
		send(w, ev, err)
	})
	mux.HandleFunc("POST /_standin/down", func(w http.ResponseWriter, r *http.Request) {
		s.Down(r.URL.Query().Get("biller"), r.URL.Query().Get("down") != "false")
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /_standin/pending", func(w http.ResponseWriter, r *http.Request) {
		o := iswallettest.Pending
		if r.URL.Query().Get("on") == "false" {
			o = iswallettest.Successful
		}
		s.Next(o)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /_standin/balance", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.ParseInt(r.URL.Query().Get("kobo"), 10, 64)
		if err != nil {
			http.Error(w, "kobo is a whole number", http.StatusBadRequest)
			return
		}
		s.SetBalance(r.URL.Query().Get("wallet"), n)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /_standin/payments", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"payments": s.Payments()})
	})
	fmt.Fprintf(os.Stderr, "fakeiswallet: the stand-in iswallet on http://%s\n", *addr)
	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
