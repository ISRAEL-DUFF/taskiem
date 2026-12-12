package flutterwave

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/connector"
)

// fakeFlutterwave answers look-ups of charges (/transactions/{id}/verify)
// and transfers (/transfers/{id}) from what it holds, and counts them.
type fakeFlutterwave struct {
	*httptest.Server
	charges, transfers map[string]string // id -> data, as JSON
	asked              []string
	down               bool
}

func newFake(t *testing.T) *fakeFlutterwave {
	f := &fakeFlutterwave{charges: map[string]string{}, transfers: map[string]string{}}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.asked = append(f.asked, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer FLWSECK_TEST-abc" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"status":"error","message":"Invalid authorization key"}`))
			return
		}
		if f.down {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		var data string
		var ok bool
		if id, found := strings.CutPrefix(r.URL.Path, "/transfers/"); found {
			data, ok = f.transfers[id]
		} else if rest, found := strings.CutPrefix(r.URL.Path, "/transactions/"); found {
			data, ok = f.charges[strings.TrimSuffix(rest, "/verify")]
		}
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"status":"error","message":"No transaction was found for this id","data":null}`))
			return
		}
		_, _ = fmt.Fprintf(w, `{"status":"success","message":"fetched","data":%s}`, data)
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeFlutterwave) confirm(t *testing.T, body string) (map[string]any, error) {
	t.Helper()
	var b any
	if err := json.Unmarshal([]byte(body), &b); err != nil {
		t.Fatal(err)
	}
	confirm := New(Options{BaseURL: f.URL}).Confirmers["event"]
	out, err := confirm(context.Background(), connector.EventCall{Connect: func() (map[string]string, *http.Client, error) {
		return map[string]string{"secret_key": "FLWSECK_TEST-abc", "webhook_hash": "my-hash"}, f.Client(), nil
	}}, b)
	m, _ := out.(map[string]any)
	return m, err
}

// A Flutterwave delivery is believed only when Flutterwave's own record,
// looked up by the delivery's id, has its reference, status, amount and
// currency. The fixed verif-hash alone proves nothing about the body.
func TestDeliveriesAreConfirmedAtFlutterwave(t *testing.T) {
	f := newFake(t)
	f.charges["285959875"] = `{"id":285959875,"tx_ref":"tsk_inv_1","amount":1500.5,"currency":"NGN","status":"successful"}`
	f.transfers["26251"] = `{"id":26251,"reference":"tsk_pay_1","amount":5500,"currency":"NGN","status":"SUCCESSFUL","fee":26.875}`

	// The real ones: confirmed, each by one look-up, with Flutterwave's currency.
	got, err := f.confirm(t, `{"event":"charge.completed","data":{"id":285959875,"tx_ref":"tsk_inv_1","amount":1500.5,"status":"successful"}}`)
	if err != nil || got["data"].(map[string]any)["currency"] != "NGN" || len(f.asked) != 1 || f.asked[0] != "/transactions/285959875/verify" {
		t.Fatalf("a real charge: %v %v (asked %v)", got, err, f.asked)
	}
	got, err = f.confirm(t, `{"event":"transfer.completed","data":{"id":26251,"reference":"tsk_pay_1","amount":5500,"currency":"NGN","status":"SUCCESSFUL"}}`)
	if err != nil || got["event"] != "transfer.completed" || f.asked[1] != "/transfers/26251" {
		t.Fatalf("a real transfer: %v %v (asked %v)", got, err, f.asked)
	}

	// What Flutterwave does not have, or has otherwise: refused.
	for why, body := range map[string]string{
		"an invented charge":           `{"event":"charge.completed","data":{"id":999,"tx_ref":"tsk_inv_1","amount":1500.5,"currency":"NGN","status":"successful"}}`,
		"another amount":               `{"event":"charge.completed","data":{"id":285959875,"tx_ref":"tsk_inv_1","amount":150000,"currency":"NGN","status":"successful"}}`,
		"another invoice's reference":  `{"event":"charge.completed","data":{"id":285959875,"tx_ref":"tsk_inv_2","amount":1500.5,"currency":"NGN","status":"successful"}}`,
		"another currency":             `{"event":"charge.completed","data":{"id":285959875,"tx_ref":"tsk_inv_1","amount":1500.5,"currency":"USD","status":"successful"}}`,
		"no id":                        `{"event":"charge.completed","data":{"tx_ref":"tsk_inv_1","amount":1500.5,"currency":"NGN","status":"successful"}}`,
		"a payout said failed":         `{"event":"transfer.completed","data":{"id":26251,"reference":"tsk_pay_1","amount":5500,"currency":"NGN","status":"FAILED"}}`,
		"another payout's reference":   `{"event":"transfer.completed","data":{"id":26251,"reference":"tsk_pay_2","amount":5500,"currency":"NGN","status":"SUCCESSFUL"}}`,
		"an invented payout":           `{"event":"transfer.completed","data":{"id":7,"reference":"tsk_pay_1","amount":5500,"currency":"NGN","status":"FAILED"}}`,
		"a charge's id for a transfer": `{"event":"transfer.completed","data":{"id":285959875,"reference":"tsk_inv_1","amount":1500.5,"currency":"NGN","status":"successful"}}`,
		"an event with no look-up":     `{"event":"refund.completed","data":{"id":285959875}}`,
	} {
		if got, err := f.confirm(t, body); !errors.Is(err, connector.ErrUnconfirmed) || got != nil {
			t.Errorf("%s: %v %v, want it refused", why, got, err)
		}
	}

	// Flutterwave cannot be asked just now: neither believed nor refused,
	// so the delivery is sent again.
	f.down = true
	if got, err := f.confirm(t, `{"event":"charge.completed","data":{"id":285959875,"tx_ref":"tsk_inv_1","amount":1500.5,"status":"successful"}}`); err == nil || errors.Is(err, connector.ErrUnconfirmed) || got != nil {
		t.Errorf("Flutterwave down: %v %v, want an error to retry on", got, err)
	}
}

// The connector cannot be registered without the look-up: its trigger's
// check signs nothing, and its events reach the money log.
func TestMoneyEventsNeedTheLookUp(t *testing.T) {
	c := New(Options{})
	if err := c.Check(); err != nil {
		t.Fatalf("as shipped: %v", err)
	}
	c.Confirmers = nil
	if err := c.Check(); err == nil || !strings.Contains(err.Error(), "confirmer") {
		t.Errorf("without its confirmer: %v, want it refused", err)
	}
}
