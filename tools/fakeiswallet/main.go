// Command fakeiswallet serves the fake iswallet (connectors/iswallet/
// iswallettest), which speaks iswallet's real bills API, on an address, for
// the web's end-to-end server and for trying bills by hand
// (docs/spec/bills-airtime.md §8):
//
//	go run ./tools/fakeiswallet -addr 127.0.0.1:12830 -hooks http://localhost:18080/hooks/platform/iswallet@1?mode=test
//
// Point Taskiem's iswallet test client at it (TASKIEM_ISWALLET_TEST_URL)
// and sign its events with the platform client's webhook secret (-secret).
// Payments are delivered at once; -pending holds them (HTTP 202) until
// they are completed (wallet.bill.completed, four fields, or the whole
// payment with -payment-on-event) or failed (refunded, then
// wallet.bill.failed), each by a signed event posted to -hooks:
//
//	curl -X POST 'http://127.0.0.1:12830/_fake/complete?id=bp_0001'
//	curl -X POST 'http://127.0.0.1:12830/_fake/fail?id=bp_0001&type=FULFILLMENT_TIMEOUT'
//	curl -X POST 'http://127.0.0.1:12830/_fake/down?biller=mtn&down=true'
//	curl -X POST 'http://127.0.0.1:12830/_fake/refuse?code=LIMIT_EXCEEDED'
//	curl -X POST 'http://127.0.0.1:12830/_fake/balance?wallet=w_1&kobo=0'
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
	secret := flag.String("secret", "whsec_fake", "the secret events are signed with")
	pending := flag.Bool("pending", false, "hold payments pending until completed or failed")
	onEvent := flag.Bool("payment-on-event", false, "put the whole payment, token included, on wallet.bill.completed (iswallet's proposal)")
	fees := flag.Bool("fees", false, "answer the aggregator's fee as fee_kobo (iswallet's plan)")
	flag.Parse()
	s := iswallettest.New()
	s.Secret, s.PaymentOnEvent, s.PublishFees = *secret, *onEvent, *fees
	// Each run issues account numbers of its own: specs that start their
	// own fake against one Taskiem never meet a number already held.
	s.AccountBase = int(time.Now().Unix()%100_000) * 1_000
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
	mux.HandleFunc("POST /_fake/complete", func(w http.ResponseWriter, r *http.Request) {
		ev, err := s.Complete(r.URL.Query().Get("id"))
		send(w, ev, err)
	})
	mux.HandleFunc("POST /_fake/fail", func(w http.ResponseWriter, r *http.Request) {
		typ := r.URL.Query().Get("type")
		if typ == "" {
			typ = "FULFILLMENT_FAILED"
		}
		ev, err := s.Fail(r.URL.Query().Get("id"), typ)
		send(w, ev, err)
	})
	mux.HandleFunc("POST /_fake/down", func(w http.ResponseWriter, r *http.Request) {
		s.Down(r.URL.Query().Get("biller"), r.URL.Query().Get("down") != "false")
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /_fake/refuse", func(w http.ResponseWriter, r *http.Request) {
		s.RefuseNextBill(r.URL.Query().Get("code"))
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /_fake/pending", func(w http.ResponseWriter, r *http.Request) {
		o := iswallettest.Pending
		if r.URL.Query().Get("on") == "false" {
			o = iswallettest.Successful
		}
		s.Next(o)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /_fake/balance", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.ParseInt(r.URL.Query().Get("kobo"), 10, 64)
		if err != nil {
			http.Error(w, "kobo is a whole number", http.StatusBadRequest)
			return
		}
		s.SetBalance(r.URL.Query().Get("wallet"), n)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /_fake/payments", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"payments": s.Payments()})
	})
	fmt.Fprintf(os.Stderr, "fakeiswallet: the fake iswallet on http://%s\n", *addr)
	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
