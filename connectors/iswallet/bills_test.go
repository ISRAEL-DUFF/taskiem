package iswallet

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/connectors/iswallet/iswallettest"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
)

// billsWorld is the connector against the fake iswallet.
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

// The bills calls against the fake iswallet, which speaks iswallet's real
// bills API (docs/spec/bills-airtime.md §4): billers in Taskiem's words
// (tv asked as cable_tv), a biller's plans, a customer checked with the
// plan (a name and address for a known meter; an unknown one, a 400 with a
// message, valid false; PLAN_REQUIRED kept as the error's code), a prepaid
// meter delivered with its token, one payment per key, another body under
// the same key refused, refusals answered as a failed payment with why, a
// pending payment (202) completed by its signed four-field event and read
// back with its token, and a key past the replay window looked up before
// it is sent again.
func TestBillsAgainstTheFake(t *testing.T) {
	w := newBills(t)
	billers, err := w.do("list_billers", map[string]any{"category": "data"}, connector.Request{})
	if err != nil || len(billers["billers"].([]any)) != 4 {
		t.Fatalf("data billers: %v %v", billers, err)
	}
	tv, err := w.do("list_billers", map[string]any{"category": "tv"}, connector.Request{})
	if err != nil || len(tv["billers"].([]any)) != 2 {
		t.Fatalf("tv billers: %v %v", tv, err)
	}
	if b := tv["billers"].([]any)[0].(map[string]any); b["id"] != "dstv" || b["category"] != "tv" || b["customer_field"] != "smartcard_number" || b["customer_ref_label"] != "Smartcard number" {
		t.Fatalf("a tv biller: %v", b)
	}
	if reqs := w.s.Requests(); !slices.Contains(reqs, "GET /v1/bills/billers") {
		t.Fatalf("requests: %v", reqs)
	}
	plans, err := w.do("list_bill_plans", map[string]any{"biller_code": "dstv"}, connector.Request{})
	if err != nil || len(plans["plans"].([]any)) < 4 || plans["plans"].([]any)[0].(map[string]any)["code"] != "dstv-padi" {
		t.Fatalf("bouquets: %v %v", plans, err)
	}
	v, err := w.do("validate_bill", map[string]any{"biller_code": "ikeja-electric", "customer_ref": iswallettest.KnownMeter, "plan_code": "ikeja-electric-prepaid"}, connector.Request{})
	if err != nil || v["valid"] != true || v["customer_name"] != "ADEYEMI STORES" || v["address"] != "12 Allen Avenue, Ikeja" {
		t.Fatalf("a known meter: %v %v", v, err)
	}
	if v, err := w.do("validate_bill", map[string]any{"biller_code": "ikeja-electric", "customer_ref": "45000000000", "plan_code": "ikeja-electric-prepaid"}, connector.Request{}); err != nil || v["valid"] != false {
		t.Fatalf("an unknown meter: %v %v", v, err)
	}
	// A prepaid meter checked as postpaid: not known on that side.
	if v, err := w.do("validate_bill", map[string]any{"biller_code": "ikeja-electric", "customer_ref": iswallettest.KnownMeter, "plan_code": "ikeja-electric-postpaid"}, connector.Request{}); err != nil || v["valid"] != false {
		t.Fatalf("a prepaid meter as postpaid: %v %v", v, err)
	}
	// No plan said for a biller with two: PLAN_REQUIRED, final.
	if _, err := w.do("validate_bill", map[string]any{"biller_code": "ikeja-electric", "customer_ref": iswallettest.KnownMeter}, connector.Request{}); ErrorCode(err) != "PLAN_REQUIRED" || effects.Classify(err) != effects.KindFatal {
		t.Fatalf("no plan: %v", err)
	}

	// A prepaid meter paid: its token, the wallet debited the amount and
	// the aggregator's fee.
	in := map[string]any{"wallet_id": "w_1", "biller_code": "ikeja-electric", "customer_ref": iswallettest.KnownMeter, "amount": 1_000_000, "plan_code": "ikeja-electric-prepaid"}
	paid, err := w.do("pay_bill", in, billKey("a"))
	if err != nil || paid["status"] != "delivered" || paid["fulfillment_token"] == nil || paid["bill_payment_id"] == nil || paid["units"] != nil {
		t.Fatalf("a prepaid meter: %v %v", paid, err)
	}
	if b := w.s.Balance("w_1"); b != 50_000_000-1_010_000 {
		t.Errorf("the wallet: %d", b)
	}
	// What was sent: iswallet's fields only.
	if p := w.s.Payments()[0]; p.BillerCode != "ikeja-electric" || p.CustomerRef != iswallettest.KnownMeter || p.Amount != 1_000_000 || p.PlanCode != "ikeja-electric-prepaid" {
		t.Fatalf("the payment: %+v", p)
	}
	// The same key and body again: the same payment, paid once.
	again, err := w.do("pay_bill", in, billKey("a"))
	if err != nil || again["bill_payment_id"] != paid["bill_payment_id"] || len(w.s.Payments()) != 1 {
		t.Fatalf("the same key again: %v %v", again, err)
	}
	// The same key with another body: refused, and the run parks.
	other := map[string]any{"wallet_id": "w_1", "biller_code": "ikeja-electric", "customer_ref": iswallettest.KnownMeter, "amount": 2_000_000, "plan_code": "ikeja-electric-prepaid"}
	if _, err := w.do("pay_bill", other, billKey("a")); ErrorCode(err) != "IDEMPOTENCY_KEY_REUSED" || effects.Classify(err) != effects.KindIndeterminate {
		t.Fatalf("another body under the key: %v", err)
	}

	// Refusals before any money moved: failed, with why.
	w.s.SetBalance("w_1", 10_000)
	short, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_code": "mtn", "customer_ref": "08031234567", "amount": 50_000}, billKey("b"))
	if err != nil || short["status"] != "failed" || short["failure_type"] != "INSUFFICIENT_FUNDS" || !strings.Contains(short["reason"].(string), "not enough money") {
		t.Fatalf("not enough money: %v %v", short, err)
	}
	w.s.SetBalance("w_1", 50_000_000)
	w.s.Down("gotv", true)
	down, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_code": "gotv", "customer_ref": iswallettest.KnownGOtv, "amount": 390_000, "plan_code": "gotv-jinja"}, billKey("c"))
	if err != nil || down["status"] != "failed" || down["failure_type"] != "BILLER_INACTIVE" || !strings.Contains(down["reason"].(string), "unavailable right now") {
		t.Fatalf("a biller withdrawn: %v %v", down, err)
	}
	w.s.Down("gotv", false)
	if bad, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_code": "dstv", "customer_ref": "7000000000", "amount": 1_900_000, "plan_code": "dstv-compact"}, billKey("d")); err != nil || bad["failure_type"] != UnknownCustomer {
		t.Fatalf("an unknown smartcard: %v %v", bad, err)
	}
	if two, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_code": "eko-electric", "customer_ref": iswallettest.KnownEkoMeter, "amount": 500_000}, billKey("h")); err != nil || two["failure_type"] != "PLAN_REQUIRED" {
		t.Fatalf("no plan: %v %v", two, err)
	}
	// Kobo that are not whole naira are never sent.
	n := len(w.s.Requests())
	if frac, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_code": "mtn", "customer_ref": "08031234567", "amount": 50_050}, billKey("i")); err != nil || frac["failure_type"] != "FRACTIONAL_AMOUNT" || len(w.s.Requests()) != n {
		t.Fatalf("fractional: %v %v", frac, err)
	}
	for code, words := range map[string]string{"LIMIT_EXCEEDED": "limit", "WALLET_NOT_OWNED_BY_CLIENT": "not this account's", "WALLET_NOT_FOUND": "does not know that wallet"} {
		w.s.RefuseNextBill(code)
		got, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_code": "mtn", "customer_ref": "08031234567", "amount": 50_000}, billKey("j"))
		if err != nil || got["status"] != "failed" || !strings.Contains(got["reason"].(string), words) {
			t.Fatalf("%s: %v %v", code, got, err)
		}
	}
	// Another connection's wallet is never paid from.
	if _, err := w.do("pay_bill", map[string]any{"wallet_id": "w_9", "biller_code": "mtn", "customer_ref": "08031234567", "amount": 50_000}, billKey("e")); !errors.Is(err, ErrWalletNotAllowed) {
		t.Fatalf("another wallet: %v", err)
	}

	// Pending (202), then completed by its signed event of four fields;
	// read back, its token.
	w.s.Next(iswallettest.Pending)
	meter := map[string]any{"wallet_id": "w_1", "biller_code": "eko-electric", "customer_ref": iswallettest.KnownEkoMeter, "amount": 500_000, "plan_code": "eko-electric-prepaid"}
	pend, err := w.do("pay_bill", meter, billKey("f"))
	if err != nil || pend["status"] != "pending" || pend["payment_status"] != "success" {
		t.Fatalf("pending: %v %v", pend, err)
	}
	id := pend["bill_payment_id"].(string)
	if got, err := w.do("get_bill_payment", map[string]any{"bill_payment_id": id}, connector.Request{}); err != nil || got["status"] != "pending" {
		t.Fatalf("read while pending: %v %v", got, err)
	}
	ev, err := w.s.Complete(id)
	if err != nil {
		t.Fatal(err)
	}
	if ev.Type != "wallet.bill.completed" || strings.Contains(string(ev.Body), "fulfillment_token") || !strings.Contains(string(ev.Body), `"bill_payment_id":"`+id+`"`) {
		t.Fatalf("the event: %s %s", ev.Type, ev.Body)
	}
	spec := w.c.Manifest.Triggers["bill_payment_event"]
	if err := connector.VerifyWebhook(spec.Verify, "whsec_fake", ev.Headers, ev.Body); err != nil {
		t.Fatalf("the event's signature: %v", err)
	}
	if err := connector.VerifyWebhook(spec.Verify, "another", ev.Headers, ev.Body); err == nil {
		t.Fatal("an event checked with another secret")
	}
	got, err := w.do("get_bill_payment", map[string]any{"bill_payment_id": id}, connector.Request{})
	if err != nil || got["status"] != "delivered" || got["fulfillment_token"] == nil {
		t.Fatalf("read once completed: %v %v", got, err)
	}
	// With the payment on the event, as iswallet proposes: the token is on it.
	w.s.PaymentOnEvent = true
	pend2, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_code": "eko-electric", "customer_ref": iswallettest.KnownEkoMeter, "amount": 600_000, "plan_code": "eko-electric-prepaid"}, billKey("k"))
	if err != nil {
		t.Fatal(err)
	}
	if ev, err := w.s.Complete(pend2["bill_payment_id"].(string)); err != nil || !strings.Contains(string(ev.Body), "fulfillment_token") {
		t.Fatalf("the payment on the event: %s %v", ev.Body, err)
	}
	w.s.PaymentOnEvent = false
	// Failed: refunded before the event says so.
	pend3, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_code": "mtn", "customer_ref": "08031234567", "amount": 50_000}, billKey("l"))
	if err != nil {
		t.Fatal(err)
	}
	before := w.s.Balance("w_1")
	if ev, err := w.s.Fail(pend3["bill_payment_id"].(string), "FULFILLMENT_TIMEOUT"); err != nil || ev.Type != "wallet.bill.failed" || w.s.Balance("w_1") != before+50_000 {
		t.Fatalf("failed: %s %v", ev.Body, err)
	}
	if got, err := w.do("get_bill_payment", map[string]any{"bill_payment_id": pend3["bill_payment_id"]}, connector.Request{}); err != nil || got["status"] != "failed" || got["reason"] == nil {
		t.Fatalf("read once failed: %v %v", got, err)
	}

	// Past the replay window the key is looked up, never sent blind: a
	// payment iswallet has is answered from it; a key it has no record of
	// is sent.
	w.s.Next(iswallettest.Successful)
	late := billKey("a")
	late.Attempt, late.KeyFirstSent = 2, now.Add(-25*time.Hour)
	n = len(w.s.Requests())
	got, err = w.do("pay_bill", in, late)
	if err != nil || got["bill_payment_id"] != paid["bill_payment_id"] || got["fulfillment_token"] != paid["fulfillment_token"] {
		t.Fatalf("looked up: %v %v", got, err)
	}
	if reqs := w.s.Requests()[n:]; len(reqs) != 2 || !strings.HasPrefix(reqs[0], "GET /v1/requests/") || !strings.HasPrefix(reqs[1], "GET /v1/bills/payments/") {
		t.Fatalf("the lookup: %v", reqs)
	}
	fresh := billKey("g")
	fresh.Attempt, fresh.KeyFirstSent = 2, now.Add(-25*time.Hour)
	if got, err := w.do("pay_bill", map[string]any{"wallet_id": "w_1", "biller_code": "mtn", "customer_ref": "08031234567", "amount": 50_000}, fresh); err != nil || got["status"] != "delivered" {
		t.Fatalf("a key iswallet never had: %v %v", got, err)
	}
}

// A biller or plan that cannot be read (no code or no name) is never
// offered blank: it is left out, and one warning says how many and the
// field names the first came with, never its values
// (docs/integrations/iswallet.md, Bills). A biller iswallet says is
// withdrawn is left out without a word.
func TestBillsNotReadableLeftOut(t *testing.T) {
	w := newBills(t)
	w.s.AddBiller(iswallettest.Biller{Code: "", Name: "Nameless Telecom", Category: "airtime", CustomerRefLabel: "Phone number"})
	w.s.AddBiller(iswallettest.Biller{Code: "smile", Name: "Smile", Category: "airtime", Plans: []iswallettest.Plan{{Code: "", Name: "Smile 5GB"}, {Code: "smile-1gb", Name: "1GB"}}})
	var buf bytes.Buffer
	req := connector.Request{Logger: slog.New(slog.NewTextHandler(&buf, nil))}
	billers, err := w.do("list_billers", map[string]any{"category": "airtime"}, req)
	if err != nil || len(billers["billers"].([]any)) != 5 {
		t.Fatalf("billers: %v %v", billers, err)
	}
	line := buf.String()
	if strings.Count(line, "\n") != 1 || !strings.Contains(line, "level=WARN") || !strings.Contains(line, "left_out=1") ||
		!strings.Contains(line, "fields=\"[Category Code CustomerRefLabel Name RequiresValidation]\"") || strings.Contains(line, "Nameless") {
		t.Errorf("the log line: %q", line)
	}
	buf.Reset()
	plans, err := w.do("list_bill_plans", map[string]any{"biller_code": "smile"}, req)
	if err != nil || len(plans["plans"].([]any)) != 1 || !strings.Contains(buf.String(), "left_out=1") || strings.Contains(buf.String(), "5GB") {
		t.Fatalf("plans: %v %v %q", plans, err, buf.String())
	}
}

// TestBillRefusalOfWords: a 400 is an unknown customer only when it is
// about the customer (never an old plan, a biller's code or a field), and
// a limit only when it is a wallet's (never a field's length or a rate).
func TestBillRefusalOfWords(t *testing.T) {
	refused := func(status int, code, msg string) error {
		return codeError{code: code, status: status, msg: msg, err: errors.New(msg)}
	}
	for _, c := range []struct {
		status    int
		code, msg string
		want      string
	}{
		{400, "", "customer could not be validated by the biller", UnknownCustomer},
		{400, "VALIDATION_ERROR", "Invalid meter number", UnknownCustomer},
		{400, "", "Smartcard not found", UnknownCustomer},
		{400, "VALIDATION_ERROR", "plan_code is invalid for biller", ""},
		{400, "VALIDATION_ERROR", "no plan IKEDC-OLD on biller ikeja-electric", ""},
		{400, "VALIDATION_ERROR", "unknown biller_code", ""},
		{400, "VALIDATION_ERROR", "field meter_type is not allowed", ""},
		{400, "VALIDATION_ERROR", "validation failed", ""},
		{400, "LIMIT_EXCEEDED", "", "LIMIT_EXCEEDED"},
		{403, "DAILY_LIMIT_REACHED", "", "LIMIT_EXCEEDED"},
		{422, "", "Wallet daily limit reached", "LIMIT_EXCEEDED"},
		{400, "", "single transaction limit exceeded", "LIMIT_EXCEEDED"},
		{400, "VALIDATION_ERROR", "customer_ref exceeds the 20-character limit", ""},
		{400, "VALIDATION_ERROR", "rate limit: too many requests", ""},
		{400, "BILLER_INACTIVE", "biller is not active", "BILLER_INACTIVE"},
	} {
		if got := billRefusalOf(refused(c.status, c.code, c.msg)); got != c.want {
			t.Errorf("%d %s %q: got %q, want %q", c.status, c.code, c.msg, got, c.want)
		}
	}
}

// How long a plan lasts, read from its name (iswallet's listing has no
// field for it): for data plans grouped by day, week and month.
func TestDaysInName(t *testing.T) {
	for name, want := range map[string]int{"500MB, 1 day": 1, "2GB, 30 days": 30, "1.5GB 30Days": 30, "MTN 1GB 24hrs": 1, "2 weeks bundle": 14,
		"1GB Weekly": 7, "Monthly 10GB": 30, "3 Months 50GB": 90, "DStv Padi": 0, "IKEDC PREPAID": 0, "10GB": 0} {
		if got := daysInName(name); got != want {
			t.Errorf("%q: %d, want %d", name, got, want)
		}
	}
}
