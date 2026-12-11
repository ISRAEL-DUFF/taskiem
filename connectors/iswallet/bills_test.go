package iswallet

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
)

// billsWorld is the connector against the stand-in iswallet.
type billsWorld struct {
	t   *testing.T
	s   *iswallettest.Server
	c   *connector.Connector
	url string
}

func newBills(t *testing.T) *billsWorld {
	s, srv := iswallettest.Start(t)
	return &billsWorld{t: t, s: s, url: srv.URL, c: New(Options{BaseURL: srv.URL, Now: func() time.Time { return now }})}
}

// do runs an action with req's key and attempt.
func (w *billsWorld) do(action string, input map[string]any, req connector.Request) (map[string]any, error) {
	w.t.Helper()
	req.Input, req.Credentials, req.HTTP = input, map[string]string{"api_key": "isw_test_key", "wallet_ids": "w_1"}, http.DefaultClient
	r, err := w.c.Actions[action].Execute(context.Background(), req)
	out, _ := r.Output.(map[string]any)
	return out, err
}

func billKey(n string) connector.Request {
	return connector.Request{IdempotencyKey: "tsk_" + strings.Repeat(n, 32), Attempt: 1, KeyFirstSent: now}
}

// The bills calls against the stand-in (docs/spec/bills-airtime.md §4):
// billers and their products, a customer checked (a name and address for a
// known meter, valid false for an unknown one), a prepaid meter paid with
// its token, one payment per key, another body under the same key refused,
// refusals answered as a failed payment with why, a pending payment
// settled by its signed event, and a key past the replay window looked up
// before it is sent again.
func TestBillsAgainstTheStandIn(t *testing.T) {
	w := newBills(t)
	billers, err := w.do("list_billers", map[string]any{"category": "data"}, connector.Request{})
	if err != nil || len(billers["billers"].([]any)) != 4 {
		t.Fatalf("data billers: %v %v", billers, err)
	}
	products, err := w.do("list_bill_products", map[string]any{"biller_id": "dstv"}, connector.Request{})
	if err != nil || len(products["products"].([]any)) < 4 || products["products"].([]any)[0].(map[string]any)["code"] != "dstv-padi" {
		t.Fatalf("bouquets: %v %v", products, err)
	}
	v, err := w.do("validate_bill", map[string]any{"biller_id": "ikeja-electric", "customer": iswallettest.KnownMeter, "meter_type": "prepaid"}, connector.Request{})
	if err != nil || v["valid"] != true || v["customer_name"] != "ADEYEMI STORES" || v["address"] != "12 Allen Avenue, Ikeja" {
		t.Fatalf("a known meter: %v %v", v, err)
	}
	if v, err := w.do("validate_bill", map[string]any{"biller_id": "ikeja-electric", "customer": "45000000000"}, connector.Request{}); err != nil || v["valid"] != false {
		t.Fatalf("an unknown meter: %v %v", v, err)
	}

	// A prepaid meter paid: its token and units, the wallet debited the
	// amount and the fee.
	in := map[string]any{"wallet_id": "w_1", "biller_id": "ikeja-electric", "customer": iswallettest.KnownMeter, "amount_kobo": 1_000_000, "meter_type": "prepaid"}
	paid, err := w.do("pay_bill", in, billKey("a"))
	if err != nil || paid["status"] != "successful" || paid["token"] == nil || !strings.HasSuffix(paid["units"].(string), "kWh") || paid["fee_kobo"] != float64(10_000) {
		t.Fatalf("a prepaid meter: %v %v", paid, err)
	}
	if b := w.s.Balance("w_1"); b != 50_000_000-1_010_000 {
		t.Errorf("the wallet: %d", b)
	}
	// The same key and body again: the same payment, paid once.
	again, err := w.do("pay_bill", in, billKey("a"))
	if err != nil || again["id"] != paid["id"] || len(w.s.Payments()) != 1 {
		t.Fatalf("the same key again: %v %v", again, err)
	}
	// The same key with another body: refused, and the run parks.
	other := map[string]any{"wallet_id": "w_1", "biller_id": "ikeja-electric", "customer": iswallettest.KnownMeter, "amount_kobo": 2_000_000, "meter_type": "prepaid"}
	if _, err := w.do("pay_bill", other, billKey("a")); ErrorCode(err) != "DUPLICATE_REFERENCE" || effects.Classify(err) != effects.KindIndeterminate {
		t.Fatalf("another body under the key: %v", err)
	}

	// Refusals before any money moved: failed, with why.
	w.s.SetBalance("w_1", 10_000)
	short, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_id": "mtn", "customer": "08031234567", "amount_kobo": 50_000}, billKey("b"))
	if err != nil || short["status"] != "failed" || short["failure_code"] != "INSUFFICIENT_FUNDS" || !strings.Contains(short["reason"].(string), "not enough money") {
		t.Fatalf("not enough money: %v %v", short, err)
	}
	w.s.SetBalance("w_1", 50_000_000)
	w.s.Down("gotv", true)
	down, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_id": "gotv", "customer": iswallettest.KnownGOtv, "amount_kobo": 390_000, "product_code": "gotv-jinja"}, billKey("c"))
	if err != nil || down["status"] != "failed" || down["failure_code"] != "BILLER_UNAVAILABLE" {
		t.Fatalf("a biller down: %v %v", down, err)
	}
	w.s.Down("gotv", false)
	if bad, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_id": "dstv", "customer": "7000000000", "amount_kobo": 1_900_000, "product_code": "dstv-compact"}, billKey("d")); err != nil || bad["failure_code"] != "INVALID_CUSTOMER" {
		t.Fatalf("an unknown smartcard: %v %v", bad, err)
	}
	// Another connection's wallet is never paid from.
	if _, err := w.do("pay_bill", map[string]any{"wallet_id": "w_9", "biller_id": "mtn", "customer": "08031234567", "amount_kobo": 50_000}, billKey("e")); !errors.Is(err, ErrWalletNotAllowed) {
		t.Fatalf("another wallet: %v", err)
	}

	// Pending, then completed by its signed event.
	w.s.Next(iswallettest.Pending)
	tv := map[string]any{"wallet_id": "w_1", "biller_id": "dstv", "customer": iswallettest.KnownDStv, "amount_kobo": 1_900_000, "product_code": "dstv-compact"}
	pend, err := w.do("pay_bill", tv, billKey("f"))
	if err != nil || pend["status"] != "pending" {
		t.Fatalf("pending: %v %v", pend, err)
	}
	id := pend["id"].(string)
	if got, err := w.do("get_bill_payment", map[string]any{"id": id}, connector.Request{}); err != nil || got["status"] != "pending" {
		t.Fatalf("read while pending: %v %v", got, err)
	}
	ev, err := w.s.Complete(id)
	if err != nil {
		t.Fatal(err)
	}
	spec := w.c.Manifest.Triggers["bill_payment_event"]
	if err := connector.VerifyWebhook(spec.Verify, "whsec_standin", ev.Headers, ev.Body); err != nil {
		t.Fatalf("the event's signature: %v", err)
	}
	if err := connector.VerifyWebhook(spec.Verify, "another", ev.Headers, ev.Body); err == nil {
		t.Fatal("an event checked with another secret")
	}
	if got, err := w.do("get_bill_payment", map[string]any{"id": id}, connector.Request{}); err != nil || got["status"] != "successful" {
		t.Fatalf("read once completed: %v %v", got, err)
	}
	// Reversed afterwards: read as reversed, the money back.
	before := w.s.Balance("w_1")
	if _, err := w.s.Reverse(id, "BILLER_REVERSED"); err != nil {
		t.Fatal(err)
	}
	if got, err := w.do("get_bill_payment", map[string]any{"id": id}, connector.Request{}); err != nil || got["status"] != "reversed" || w.s.Balance("w_1") != before+1_900_000 {
		t.Fatalf("reversed: %v %v", got, err)
	}

	// Past the replay window the key is looked up, never sent blind: a
	// payment iswallet has is answered from it; a key it has no record of
	// is sent.
	w.s.Next(iswallettest.Successful)
	late := billKey("a")
	late.Attempt, late.KeyFirstSent = 2, now.Add(-25*time.Hour)
	n := len(w.s.Requests())
	got, err := w.do("pay_bill", in, late)
	if err != nil || got["id"] != paid["id"] || got["token"] != paid["token"] {
		t.Fatalf("looked up: %v %v", got, err)
	}
	if reqs := w.s.Requests()[n:]; len(reqs) != 2 || !strings.HasPrefix(reqs[0], "GET /v1/requests/") || !strings.HasPrefix(reqs[1], "GET /v1/bills/payments/") {
		t.Fatalf("the lookup: %v", reqs)
	}
	fresh := billKey("g")
	fresh.Attempt, fresh.KeyFirstSent = 2, now.Add(-25*time.Hour)
	if got, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_id": "mtn", "customer": "08031234567", "amount_kobo": 50_000}, fresh); err != nil || got["status"] != "successful" {
		t.Fatalf("a key iswallet never had: %v %v", got, err)
	}
}

// An iswallet whose bills answer comes in another shape (fields renamed):
// nothing is offered blank. The billers and products that cannot be read
// are left out, and one warning says how many and the field names the
// first came with, never its values (docs/integrations/iswallet.md, Bills).
func TestBillsAnswerInAnotherShape(t *testing.T) {
	w := newBills(t)
	w.s.RenameBillFields(map[string]string{"id": "biller_code", "name": "biller_name", "code": "product_code", "short_name": "label"})
	var buf bytes.Buffer
	req := connector.Request{Logger: slog.New(slog.NewTextHandler(&buf, nil))}
	billers, err := w.do("list_billers", map[string]any{"category": "airtime"}, req)
	if err != nil || len(billers["billers"].([]any)) != 0 {
		t.Fatalf("billers in another shape: %v %v", billers, err)
	}
	line := buf.String()
	if strings.Count(line, "\n") != 1 || !strings.Contains(line, "level=WARN") || !strings.Contains(line, "left_out=4") ||
		!strings.Contains(line, "fields=\"[biller_code biller_name category customer_field fixed_price label max_amount_kobo min_amount_kobo]\"") {
		t.Errorf("the log line: %q", line)
	}
	for _, v := range []string{"MTN", "Airtime", "phone", "5000"} {
		if strings.Contains(line, v) {
			t.Errorf("the log line holds a value (%s): %q", v, line)
		}
	}

	buf.Reset()
	products, err := w.do("list_bill_products", map[string]any{"biller_id": "dstv"}, req)
	if err != nil || len(products["products"].([]any)) != 0 {
		t.Fatalf("products in another shape: %v %v", products, err)
	}
	if line := buf.String(); strings.Count(line, "\n") != 1 || !strings.Contains(line, "left_out=6") ||
		!strings.Contains(line, "fields=\"[amount_kobo biller_name product_code validity_days]\"") || strings.Contains(line, "Padi") {
		t.Errorf("the products' log line: %q", line)
	}

	// Read as expected again: everything, and nothing logged.
	w.s.RenameBillFields(nil)
	buf.Reset()
	if billers, err := w.do("list_billers", map[string]any{"category": "airtime"}, req); err != nil || len(billers["billers"].([]any)) != 4 || buf.Len() != 0 {
		t.Fatalf("billers as expected: %v %v %q", billers, err, buf.String())
	}
}
