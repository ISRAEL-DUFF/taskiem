// Package iswallettest is a fake iswallet for tests and the web's
// end-to-end server. Its bills service speaks iswallet's real bills API as
// iswallet engineering described it on 5 December 2026
// (docs/integrations/iswallet-answers-2026-12-05-bills.md;
// docs/spec/bills-airtime.md §4 and §8): billers by biller_code (TV as
// cable_tv) with requires_validation and customer_ref_label, each
// biller's plans (data plans, bouquets, a meter's prepaid and postpaid
// sides), validation with plan_code (PLAN_REQUIRED when a biller has
// several and none is said, an unknown customer a 400 with a message),
// payments in kobo of whole naira (FRACTIONAL_AMOUNT) under an
// Idempotency-Key with two statuses (payment_status, fulfillment_status),
// HTTP 202 while pending, a prepaid token as fulfillment_token, the
// aggregator's fee on top for electricity and TV, a biller withdrawn
// (BILLER_INACTIVE), unknown fields refused, and the wallet.bill.completed
// event of four fields (or, as iswallet proposes, with the payment on
// it) and wallet.bill.failed after the refund. There is no reversed.
// Around the bills it serves as much of the rest of iswallet as a business
// needs to have a Taskiem wallet: wallets, account numbers, balances, transactions,
// banks, name enquiry, providers and webhook subscriptions; and, for
// paying from a wallet, bank payouts (confirmed at once, or refused with
// a code) and transfers between wallets.
//
// It is stateful and safe for concurrent use. Its events are signed as
// iswallet signs its own (X-iSpend-Signature: sha256=HMAC-SHA256 of
// "<timestamp>.<body>", X-iSpend-Timestamp).
package iswallettest

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Biller is one biller the fake sells, as iswallet lists it.
type Biller struct {
	// The listing's fields are capitalised (iswallet, 21 December 2026).
	Code string `json:"Code"`
	Name string `json:"Name"`
	// Category is iswallet's: airtime, data, electricity, cable_tv.
	Category           string `json:"Category"`
	RequiresValidation bool   `json:"RequiresValidation"`
	CustomerRefLabel   string `json:"CustomerRefLabel,omitempty"`
	// FeeKobo is the aggregator's fee taken on top of a payment's amount
	// (electricity and TV); iswallet does not publish it yet (see
	// PublishFees).
	FeeKobo int64  `json:"-"`
	Plans   []Plan `json:"-"`
}

// Plan is one of a biller's plans: a data plan, a bouquet, or a meter's
// prepaid or postpaid side (Amount 0: any amount).
type Plan struct {
	Code         string `json:"PlanCode"`
	Name         string `json:"Name"`
	Amount       int64  `json:"-"`
	ValidityDays int    `json:"-"`
}

// MarshalJSON lists a plan as iswallet does: Amount in kobo, or null for a
// plan bought at any amount.
func (p Plan) MarshalJSON() ([]byte, error) {
	var amount any
	if p.Amount > 0 {
		amount = p.Amount
	}
	return json.Marshal(map[string]any{"PlanCode": p.Code, "Name": p.Name, "Amount": amount})
}

// Customer is a meter or smartcard a biller knows.
type Customer struct {
	Name, Address string
	// MeterType: a meter's, prepaid or postpaid; validated against a
	// plan of the other side, it is not known.
	MeterType string
	// Plan: a smartcard's bouquet now.
	Plan string
}

// Payment is one bill payment as the fake keeps it, in iswallet's fields.
type Payment struct {
	ID                string `json:"bill_payment_id"`
	WalletID          string `json:"wallet_id"`
	BillerCode        string `json:"biller_code"`
	CustomerRef       string `json:"customer_ref"`
	PlanCode          string `json:"plan_code,omitempty"`
	Amount            int64  `json:"amount"`
	PaymentStatus     string `json:"payment_status"`
	FulfillmentStatus string `json:"fulfillment_status"`
	FulfillmentToken  string `json:"fulfillment_token,omitempty"`
	FailureType       string `json:"failure_type,omitempty"`
	FailureReason     string `json:"failure_reason,omitempty"`
	CompletedAt       string `json:"completed_at,omitempty"`
	// FeeKobo is what was taken on top of the amount (answered as
	// fee_kobo only with PublishFees).
	FeeKobo int64 `json:"-"`
	// Key is the Idempotency-Key it was made under.
	Key  string `json:"-"`
	body string
}

// Outcome is what the next payments do.
type Outcome string

const (
	// Successful payments are delivered when made (the default).
	Successful Outcome = "successful"
	// Pending payments wait for Complete or Fail, which send their event.
	Pending Outcome = "pending"
)

// Event is a signed delivery of one of the fake's events.
type Event struct {
	Type    string
	Body    []byte
	Headers http.Header
}

// Server is the fake.
type Server struct {
	// Secret signs the events; "" signs with each subscription's own
	// secret, else "whsec_fake".
	Secret string
	// DefaultBalance is a wallet's balance until SetBalance says otherwise.
	DefaultBalance int64
	// Now is the clock (nil: time.Now).
	Now func() time.Time
	// Tier is the tier a new wallet is opened at (0: 3).
	Tier int
	// PayoutFeeKobo is what a bank payout costs on top of its amount.
	PayoutFeeKobo int64
	// PaymentOnEvent puts the whole payment, token included, on
	// wallet.bill.completed, as iswallet proposes; false sends its four
	// fields, as it does today.
	PaymentOnEvent bool
	// PublishFees answers the aggregator's fee as fee_kobo on billers and
	// payments, as iswallet says it will.
	PublishFees bool
	// AccountBase is added to the account numbers it issues (88…): a fake
	// started again against the same Taskiem issues new numbers, as
	// iswallet would, rather than ones a business already holds.
	AccountBase int
	// Names are the account names a name enquiry answers, by account
	// number; any other number is "ADA OBI STORES" ("0000000000" none).
	Names map[string]string
	// Asked, if set, is called with each request ("GET /v1/…") before it is
	// answered.
	Asked func(line string)

	mu         sync.Mutex
	billers    []Biller
	customers  map[string]map[string]Customer // biller -> number -> customer
	balances   map[string]int64
	payments   map[string]*Payment
	byKey      map[string]*Payment
	down       map[string]bool
	refuseBill string
	outcome    Outcome
	seq        int
	wallets    map[string]string // Idempotency-Key -> wallet id
	accounts   map[string]map[string]any
	subs       map[string]map[string]any
	requests   []string
	outflows   map[string]*Outflow
	transfers  map[string]*Transfer
	refuseOut  string
	lose       bool
	pendingOut bool
	credits    map[string][]map[string]any // wallet -> its transactions
	moves      []move                      // what went out of wallets, and between them
	noNumber   string
	off        bool
}

// Outflow is one bank payout as the fake keeps it.
type Outflow struct {
	ID            string `json:"outflow_id"`
	WalletID      string `json:"wallet_id"`
	AmountKobo    int64  `json:"amount"`
	FeeKobo       int64  `json:"fee"`
	BankCode      string `json:"bank_code"`
	AccountNumber string `json:"account_number"`
	Status        string `json:"status"`
	key           string
}

// Transfer is one wallet to wallet transfer as the fake keeps it.
type Transfer struct {
	ID         string `json:"transfer_id"`
	From       string `json:"from_wallet_id"`
	To         string `json:"to_wallet_id"`
	AmountKobo int64  `json:"amount"`
	Status     string `json:"status"`
	key        string
}

// RefuseNextPayout makes the next bank payout or transfer refused with
// iswallet's code (LIMIT_EXCEEDED, INSUFFICIENT_FUNDS): nothing moves.
func (s *Server) RefuseNextPayout(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refuseOut = code
}

// LoseNextPayment makes the next payment (a payout, a transfer or a bill)
// go through, and answers it as a key used already: the caller cannot tell
// whether it left, and parks it.
func (s *Server) LoseNextPayment() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lose = true
}

// PendPayouts makes bank payouts answer pending, until SettleOutflow says
// how one ended; no event is sent.
func (s *Server) PendPayouts(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pendingOut = on
}

// SettleOutflow gives a payout its status (confirmed, failed, unresolved).
func (s *Server) SettleOutflow(id, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if o := s.outflows[id]; o != nil {
		o.Status = status
	}
}

// record is what iswallet keeps of a request under its Idempotency-Key.
func (s *Server) record(key string) (map[string]any, bool) {
	if key == "" {
		return nil, false
	}
	if p, ok := s.byKey[key]; ok {
		return map[string]any{"kind": "bill_payment", "resource_id": p.ID, "status": p.FulfillmentStatus, "terminal": p.FulfillmentStatus != "pending",
			"wallet_id": p.WalletID, "amount": p.Amount, "currency": "NGN"}, true
	}
	for _, o := range s.outflows {
		if o.key == key {
			return map[string]any{"kind": "outflow", "resource_id": o.ID, "status": o.Status, "terminal": o.Status == "confirmed" || o.Status == "failed",
				"wallet_id": o.WalletID, "amount": o.AmountKobo, "currency": "NGN"}, true
		}
	}
	for _, t := range s.transfers {
		if t.key == key {
			return map[string]any{"kind": "transfer", "resource_id": t.ID, "status": t.Status, "terminal": true,
				"wallet_id": t.From, "amount": t.AmountKobo, "currency": "NGN"}, true
		}
	}
	return nil, false
}

// Credit puts money in a wallet's own account number without telling
// anyone: only its transactions show it.
func (s *Server) Credit(wallet, reference, id string, kobo int64, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.credits == nil {
		s.credits = map[string][]map[string]any{}
	}
	s.credits[wallet] = append(s.credits[wallet], map[string]any{"txn_id": "txn_" + id, "type": "credit", "direction": "credit", "status": "confirmed", "amount": kobo,
		"amount_credited": kobo, "currency": "NGN", "occurred_at": at.UTC().Format(time.RFC3339), "provider_reference": id,
		"counterparty": map[string]any{"name": "EZE NGOZI"}, "virtual_account": map[string]any{"reference": reference}})
}

// move is a payment out of a wallet, or a transfer into one, in a listing.
type move struct {
	wallet, typ, id string
	in              bool
	kobo, fee       int64
	at              time.Time
	status          func() string
}

func (m move) json() map[string]any {
	dir, st := "debit", "confirmed"
	if m.in {
		dir = "credit"
	}
	if m.status != nil {
		st = m.status()
	}
	return map[string]any{"txn_id": "txn_" + m.id, "type": m.typ, "direction": dir, "status": st, "amount": m.kobo + m.fee, "fee": m.fee,
		"currency": "NGN", "occurred_at": m.at.UTC().Format(time.RFC3339), "provider_reference": m.id}
}

func (s *Server) nowLocked() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Debit lists a payment out of a wallet that Taskiem did not ask for.
func (s *Server) Debit(wallet, id string, kobo int64, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.moves = append(s.moves, move{wallet: wallet, typ: "outflow", id: id, kobo: kobo, at: at})
}

// ForgetDebit takes one Debit listed back.
func (s *Server) ForgetDebit(wallet, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.moves = slices.DeleteFunc(s.moves, func(m move) bool { return m.wallet == wallet && m.id == id })
}

// CreditFrom is Credit from a bank account, as iswallet names one, and adds
// it to what the wallet holds.
func (s *Server) CreditFrom(wallet, id, bank, code, number string, kobo int64, at time.Time) {
	s.Credit(wallet, "", id, kobo, at)
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.credits[wallet][len(s.credits[wallet])-1]
	c["counterparty"] = map[string]any{"name": "EZE NGOZI", "bank_name": bank, "bank_code": code, "account_number": number}
	s.balances[wallet] = s.balanceLocked(wallet) + kobo
}

// RefuseNumbers refuses account numbers with a code, until "".
func (s *Server) RefuseNumbers(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.noNumber = code
}

// Off stops it answering anything but 503, as when it is down.
func (s *Server) Off(off bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.off = off
}

// Outflows are the bank payouts made, oldest first.
func (s *Server) Outflows() []Outflow {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Outflow, 0, len(s.outflows))
	for _, o := range s.outflows {
		out = append(out, *o)
	}
	slices.SortFunc(out, func(a, b Outflow) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// Transfers are the wallet to wallet transfers made, oldest first.
func (s *Server) Transfers() []Transfer {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Transfer, 0, len(s.transfers))
	for _, t := range s.transfers {
		out = append(out, *t)
	}
	slices.SortFunc(out, func(a, b Transfer) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// New is a fake with the billers of §8: MTN, Airtel, Glo and 9mobile
// (airtime, and data with plans); Ikeja Electric and Eko Electric (a
// prepaid and a postpaid plan each, ₦100 fee); DStv and GOtv (with
// bouquets, ₦100 fee). Its meters and smartcards are KnownMeter,
// KnownPostpaidMeter, KnownEkoMeter, KnownDStv and KnownGOtv; every other
// number is unknown (a 400 with a message). Each wallet holds ₦500,000.
func New() *Server {
	s := &Server{DefaultBalance: 50_000_000, customers: map[string]map[string]Customer{}, balances: map[string]int64{}, payments: map[string]*Payment{},
		byKey: map[string]*Payment{}, down: map[string]bool{}, outcome: Successful, wallets: map[string]string{}, accounts: map[string]map[string]any{},
		subs: map[string]map[string]any{}, outflows: map[string]*Outflow{}, transfers: map[string]*Transfer{}}
	for _, n := range []struct{ id, name string }{{"mtn", "MTN"}, {"airtel", "Airtel"}, {"glo", "Glo"}, {"9mobile", "9mobile"}} {
		s.billers = append(s.billers, Biller{Code: n.id, Name: n.name + " Airtime", Category: "airtime", CustomerRefLabel: "Phone number"})
		s.billers = append(s.billers, Biller{Code: n.id + "-data", Name: n.name + " Data", Category: "data", CustomerRefLabel: "Phone number", Plans: []Plan{
			{Code: n.id + "-500mb", Name: "500MB, 1 day", Amount: 35_000, ValidityDays: 1},
			{Code: n.id + "-1gb", Name: "1GB, 7 days", Amount: 100_000, ValidityDays: 7},
			{Code: n.id + "-2gb", Name: "2GB, 30 days", Amount: 200_000, ValidityDays: 30},
			{Code: n.id + "-10gb", Name: "10GB, 30 days", Amount: 500_000, ValidityDays: 30},
		}})
	}
	for _, d := range []struct{ id, name string }{{"ikeja-electric", "Ikeja Electric"}, {"eko-electric", "Eko Electric"}} {
		s.billers = append(s.billers, Biller{Code: d.id, Name: d.name, Category: "electricity", RequiresValidation: true, CustomerRefLabel: "Meter number",
			FeeKobo: 10_000, Plans: []Plan{{Code: d.id + "-prepaid", Name: d.name + " Prepaid"}, {Code: d.id + "-postpaid", Name: d.name + " Postpaid"}}})
	}
	s.billers = append(s.billers,
		Biller{Code: "dstv", Name: "DStv", Category: "cable_tv", RequiresValidation: true, CustomerRefLabel: "Smartcard number", FeeKobo: 10_000,
			Plans: []Plan{{Code: "dstv-padi", Name: "DStv Padi", Amount: 440_000, ValidityDays: 30}, {Code: "dstv-yanga", Name: "DStv Yanga", Amount: 600_000, ValidityDays: 30},
				{Code: "dstv-confam", Name: "DStv Confam", Amount: 1_100_000, ValidityDays: 30}, {Code: "dstv-compact", Name: "DStv Compact", Amount: 1_900_000, ValidityDays: 30},
				{Code: "dstv-compact-plus", Name: "DStv Compact Plus", Amount: 3_000_000, ValidityDays: 30}, {Code: "dstv-premium", Name: "DStv Premium", Amount: 4_450_000, ValidityDays: 30}}},
		Biller{Code: "gotv", Name: "GOtv", Category: "cable_tv", RequiresValidation: true, CustomerRefLabel: "IUC number", FeeKobo: 10_000,
			Plans: []Plan{{Code: "gotv-smallie", Name: "GOtv Smallie", Amount: 190_000, ValidityDays: 30}, {Code: "gotv-jinja", Name: "GOtv Jinja", Amount: 390_000, ValidityDays: 30},
				{Code: "gotv-jolli", Name: "GOtv Jolli", Amount: 580_000, ValidityDays: 30}, {Code: "gotv-max", Name: "GOtv Max", Amount: 850_000, ValidityDays: 30},
				{Code: "gotv-supa", Name: "GOtv Supa", Amount: 1_100_000, ValidityDays: 30}}},
	)
	s.AddCustomer("ikeja-electric", KnownMeter, Customer{Name: "ADEYEMI STORES", Address: "12 Allen Avenue, Ikeja", MeterType: "prepaid"})
	s.AddCustomer("ikeja-electric", KnownPostpaidMeter, Customer{Name: "ADA OBI", Address: "4 Opebi Road, Ikeja", MeterType: "postpaid"})
	s.AddCustomer("eko-electric", KnownEkoMeter, Customer{Name: "BAYO RICE MILLS", Address: "9 Marina, Lagos Island", MeterType: "prepaid"})
	s.AddCustomer("dstv", KnownDStv, Customer{Name: "ADA OBI", Plan: "dstv-padi"})
	s.AddCustomer("gotv", KnownGOtv, Customer{Name: "CHIDI OKEKE", Plan: "gotv-jinja"})
	return s
}

// The meters and smartcards New knows.
const (
	KnownMeter         = "45012345678" // Ikeja Electric, prepaid
	KnownPostpaidMeter = "45087654321" // Ikeja Electric, postpaid
	KnownEkoMeter      = "04123456789" // Eko Electric, prepaid
	KnownDStv          = "7027123456"
	KnownGOtv          = "7027654321"
)

// Start serves the fake on a test server, closed when the test ends.
func Start(t testing.TB) (*Server, *httptest.Server) {
	s := New()
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	return s, srv
}

// AddCustomer makes a meter or smartcard known to a biller.
func (s *Server) AddCustomer(biller, number string, c Customer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.customers[biller] == nil {
		s.customers[biller] = map[string]Customer{}
	}
	s.customers[biller][number] = c
}

// SetBalance sets a wallet's balance, in kobo.
func (s *Server) SetBalance(wallet string, kobo int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.balances[wallet] = kobo
}

// Balance is a wallet's balance, in kobo.
func (s *Server) Balance(wallet string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.balanceLocked(wallet)
}

func (s *Server) balanceLocked(wallet string) int64 {
	if b, ok := s.balances[wallet]; ok {
		return b
	}
	return s.DefaultBalance
}

// AddBiller adds a biller to those the fake sells.
func (s *Server) AddBiller(b Biller) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.billers = append(s.billers, b)
}

// Down withdraws a biller (BILLER_INACTIVE: it leaves the list, and a
// payment naming it is refused) or puts it back.
func (s *Server) Down(biller string, down bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.down[biller] = down
}

// RefuseNextBill makes the next bill payment refused with iswallet's
// code (LIMIT_EXCEEDED, WALLET_NOT_OWNED_BY_CLIENT): nothing moves.
func (s *Server) RefuseNextBill(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refuseBill = code
}

// Next sets what the next payments do: Successful, or Pending until
// Complete or Fail.
func (s *Server) Next(o Outcome) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.outcome = o
}

// Payment is a payment by its id, as it stands now.
func (s *Server) Payment(id string) (Payment, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.payments[id]
	if !ok {
		return Payment{}, false
	}
	return *p, true
}

// Payments are every payment made, oldest first.
func (s *Server) Payments() []Payment {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Payment, 0, len(s.payments))
	for _, p := range s.payments {
		out = append(out, *p)
	}
	slices.SortFunc(out, func(a, b Payment) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// Requests are the requests served, as "METHOD /path".
func (s *Server) Requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.requests)
}

// Complete delivers a pending payment (a prepaid meter's token with it)
// and answers its signed wallet.bill.completed event.
func (s *Server) Complete(id string) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.payments[id]
	if !ok || p.FulfillmentStatus != "pending" {
		return Event{}, fmt.Errorf("iswallettest: no pending payment %s", id)
	}
	s.deliverLocked(p)
	return s.eventLocked("wallet.bill.completed", p), nil
}

// Fail fails a pending payment's delivery (failureType: why, as iswallet
// types it), refunds the wallet, then answers its signed wallet.bill.failed
// event.
func (s *Server) Fail(id, failureType string) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.payments[id]
	if !ok || p.FulfillmentStatus != "pending" {
		return Event{}, fmt.Errorf("iswallettest: no pending payment %s", id)
	}
	p.FulfillmentStatus, p.FailureType, p.FailureReason = "failed", failureType, "the aggregator did not deliver; refunded"
	s.balances[p.WalletID] = s.balanceLocked(p.WalletID) + p.Amount + p.FeeKobo
	return s.eventLocked("wallet.bill.failed", p), nil
}

// Deliver posts a signed event to url and answers the status.
func Deliver(url string, ev Event) (int, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(ev.Body))
	if err != nil {
		return 0, err
	}
	for k, v := range ev.Headers {
		req.Header[k] = v
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	return resp.StatusCode, nil
}

// Sign signs body as iswallet signs its events, at time at.
func Sign(secret string, at time.Time, body []byte) http.Header {
	ts := strconv.FormatInt(at.Unix(), 10)
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(ts + "." + string(body)))
	h := http.Header{}
	h.Set("Content-Type", "application/json")
	h.Set("X-iSpend-Timestamp", ts)
	h.Set("X-iSpend-Signature", "sha256="+hex.EncodeToString(m.Sum(nil)))
	return h
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// paymentJSON is a payment as iswallet answers it.
func (s *Server) paymentJSON(p *Payment) map[string]any {
	raw, _ := json.Marshal(p)
	var d map[string]any
	_ = json.Unmarshal(raw, &d)
	if s.PublishFees {
		d["fee_kobo"] = p.FeeKobo
	}
	return d
}

func (s *Server) eventLocked(typ string, p *Payment) Event {
	s.seq++
	var d map[string]any
	switch {
	case s.PaymentOnEvent:
		d = s.paymentJSON(p)
	case typ == "wallet.bill.completed":
		d = map[string]any{"bill_payment_id": p.ID, "wallet_id": p.WalletID, "biller_code": p.BillerCode, "amount": p.Amount}
	default:
		d = map[string]any{"bill_payment_id": p.ID, "wallet_id": p.WalletID, "failure_type": p.FailureType, "reason": p.FailureReason}
	}
	body, _ := json.Marshal(map[string]any{"id": fmt.Sprintf("evt_bill_%d", s.seq), "event_type": typ, "wallet_id": p.WalletID,
		"occurred_at": s.now().UTC().Format(time.RFC3339), "data": d})
	secret := s.Secret
	if secret == "" {
		for _, sub := range s.subs {
			if sec, _ := sub["signing_secret"].(string); sec != "" {
				secret = sec
				break
			}
		}
	}
	if secret == "" {
		secret = "whsec_fake" //nolint:gosec // the fake's own test secret
	}
	return Event{Type: typ, Body: body, Headers: Sign(secret, s.now(), body)}
}

// deliverLocked delivers a payment: a prepaid meter's plan gets a token of
// 20 digits, in fives.
func (s *Server) deliverLocked(p *Payment) {
	p.FulfillmentStatus, p.CompletedAt = "delivered", s.now().UTC().Format(time.RFC3339)
	if strings.HasSuffix(p.PlanCode, "-prepaid") {
		n := fmt.Sprintf("%020d", 1234567890123456789+int64(s.seq))
		p.FulfillmentToken = n[0:4] + "-" + n[4:8] + "-" + n[8:12] + "-" + n[12:16] + "-" + n[16:20]
	}
}

// ServeHTTP serves iswallet's API.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.Asked != nil {
		s.Asked(r.Method + " " + strings.TrimPrefix(r.URL.Path, "/iwallet"))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, _ := io.ReadAll(r.Body)
	path := strings.TrimPrefix(r.URL.Path, "/iwallet")
	s.requests = append(s.requests, r.Method+" "+path)
	s.seq++
	reqID := fmt.Sprintf("req_%d", s.seq)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", reqID)
	reply := func(code int, v any) {
		if s.lose && code < 300 && r.Method == http.MethodPost && (path == "/v1/outflows" || path == "/v1/transfers" || path == "/v1/bills/payments") {
			s.lose = false
			code, v = http.StatusConflict, map[string]any{"error": map[string]any{"code": "IDEMPOTENCY_KEY_REUSED", "message": "this key was used before", "request_id": reqID}}
		}
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	refuse := func(code int, errCode, msg string) {
		reply(code, map[string]any{"error": map[string]any{"code": errCode, "message": msg, "request_id": reqID}})
	}
	if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") || len(r.Header.Get("Authorization")) < len("Bearer x") {
		refuse(http.StatusUnauthorized, "UNAUTHORIZED", "an API key is required")
		return
	}
	if s.off {
		refuse(http.StatusServiceUnavailable, "UNAVAILABLE", "down for a moment")
		return
	}
	var body map[string]any
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &body); err != nil {
			refuse(http.StatusBadRequest, "INVALID_REQUEST", "the body is not JSON")
			return
		}
	}
	seg := strings.Split(strings.Trim(path, "/"), "/")
	switch {
	case r.Method == http.MethodGet && path == "/v1/bills/billers":
		cat := r.URL.Query().Get("category")
		if cat != "" && !slices.Contains([]string{"airtime", "data", "electricity", "cable_tv", "internet", "betting"}, cat) {
			refuse(http.StatusBadRequest, "UNKNOWN_CATEGORY", "category must be one of airtime, data, electricity, cable_tv, internet, betting")
			return
		}
		list := []map[string]any{}
		for _, b := range s.billers {
			if (cat == "" || b.Category == cat) && !s.down[b.Code] {
				raw, _ := json.Marshal(b)
				var m map[string]any
				_ = json.Unmarshal(raw, &m)
				if s.PublishFees {
					m["fee_kobo"] = b.FeeKobo
				}
				list = append(list, m)
			}
		}
		reply(http.StatusOK, map[string]any{"billers": list})
	case r.Method == http.MethodGet && len(seg) == 5 && seg[1] == "bills" && seg[2] == "billers" && seg[4] == "plans":
		b, ok := s.biller(seg[3])
		if !ok {
			refuse(http.StatusBadRequest, "UNKNOWN_BILLER", "no such biller")
			return
		}
		list := b.Plans
		if list == nil {
			list = []Plan{}
		}
		reply(http.StatusOK, map[string]any{"plans": list})
	case r.Method == http.MethodPost && path == "/v1/bills/validate":
		s.validate(body, reply, refuse)
	case r.Method == http.MethodPost && path == "/v1/bills/payments":
		s.pay(r.Header.Get("Idempotency-Key"), body, reply, refuse)
	case r.Method == http.MethodGet && len(seg) == 4 && seg[1] == "bills" && seg[2] == "payments":
		p, ok := s.payments[seg[3]]
		if !ok {
			refuse(http.StatusNotFound, "NOT_FOUND", "no such payment")
			return
		}
		reply(http.StatusOK, s.paymentJSON(p))
	case r.Method == http.MethodGet && len(seg) == 3 && seg[1] == "requests":
		rec, ok := s.record(seg[2])
		if !ok {
			refuse(http.StatusNotFound, "IDEMPOTENCY_KEY_NOT_FOUND", "no request recorded under this key")
			return
		}
		reply(http.StatusOK, rec)
	default:
		s.serveWallets(r, path, seg, body, reply, refuse)
	}
}

func (s *Server) biller(code string) (Biller, bool) {
	for _, b := range s.billers {
		if b.Code == code {
			return b, true
		}
	}
	return Biller{}, false
}

var mobile = regexp.MustCompile(`^0[789][01]\d{8}$`)

// customerOf checks a customer: a phone for airtime and data, a known meter
// (of the plan's side) or smartcard for the rest.
func (s *Server) customerOf(b Biller, number, plan string) (Customer, bool) {
	if b.Category == "airtime" || b.Category == "data" {
		n := strings.TrimPrefix(strings.TrimPrefix(number, "+234"), "234")
		if !strings.HasPrefix(n, "0") {
			n = "0" + n
		}
		return Customer{}, mobile.MatchString(n)
	}
	c, ok := s.customers[b.Code][number]
	if ok && b.Category == "electricity" && c.MeterType != "" && plan != "" && !strings.HasSuffix(plan, "-"+c.MeterType) {
		return Customer{}, false
	}
	return c, ok
}

// unknownFields refuses a body with a field iswallet does not take, as
// iswallet does (a 400 naming them); ok false when it refused.
func unknownFields(body map[string]any, allowed []string, refuse func(int, string, string)) bool {
	var bad []string
	for k := range body {
		if !slices.Contains(allowed, k) {
			bad = append(bad, k)
		}
	}
	if len(bad) > 0 {
		slices.Sort(bad)
		refuse(http.StatusBadRequest, "VALIDATION_ERROR", "unknown field(s): "+strings.Join(bad, ", "))
		return false
	}
	return true
}

// planOf is the plan a request names: the only one when it names none; ok
// false when it refused (PLAN_REQUIRED, or a plan the biller has not).
func planOf(b Biller, code string, refuse func(int, string, string)) (Plan, bool) {
	if code == "" {
		switch len(b.Plans) {
		case 0:
			return Plan{}, true
		case 1:
			return b.Plans[0], true
		}
		codes := make([]string, len(b.Plans))
		for i, p := range b.Plans {
			codes[i] = p.Code
		}
		refuse(http.StatusBadRequest, "PLAN_REQUIRED", "biller "+b.Code+" has more than one plan; send plan_code: "+strings.Join(codes, ", "))
		return Plan{}, false
	}
	for _, p := range b.Plans {
		if p.Code == code {
			return p, true
		}
	}
	refuse(http.StatusBadRequest, "VALIDATION_ERROR", "no plan "+code+" on biller "+b.Code)
	return Plan{}, false
}

// unknownCustomer is iswallet's answer for a customer the biller does not
// know: a 400 with a message and no typed code.
func unknownCustomer(reply func(int, any)) {
	reply(http.StatusBadRequest, map[string]any{"error": map[string]any{"message": "customer could not be validated by the biller"}})
}

func (s *Server) validate(body map[string]any, reply func(int, any), refuse func(int, string, string)) {
	if !unknownFields(body, []string{"biller_code", "customer_ref", "plan_code", "category", "aggregator_preference"}, refuse) {
		return
	}
	code, _ := body["biller_code"].(string)
	number, _ := body["customer_ref"].(string)
	b, ok := s.biller(code)
	if !ok {
		refuse(http.StatusNotFound, "BILLER_NOT_FOUND", "no such biller")
		return
	}
	if s.down[code] {
		refuse(http.StatusUnprocessableEntity, "BILLER_INACTIVE", "biller "+code+" is not active")
		return
	}
	pc, _ := body["plan_code"].(string)
	plan, ok := planOf(b, pc, refuse)
	if !ok {
		return
	}
	c, ok := s.customerOf(b, number, plan.Code)
	if !ok {
		unknownCustomer(reply)
		return
	}
	cust := map[string]any{"customer_ref": number}
	if c.Name != "" {
		cust["name"] = c.Name
	}
	if c.Address != "" {
		cust["address"] = c.Address
	}
	if c.Plan != "" {
		cust["current_plan"] = c.Plan
	}
	reply(http.StatusOK, map[string]any{"biller_code": code, "plan_code": plan.Code, "customer": cust})
}

func (s *Server) pay(key string, body map[string]any, reply func(int, any), refuse func(int, string, string)) {
	if !strings.HasPrefix(key, "tsk_") || len(key) != 36 {
		refuse(http.StatusBadRequest, "INVALID_IDEMPOTENCY_KEY", "Idempotency-Key is tsk_ and 32 characters")
		return
	}
	canon, _ := json.Marshal(body)
	if p, ok := s.byKey[key]; ok {
		if p.body != string(canon) {
			refuse(http.StatusConflict, "IDEMPOTENCY_KEY_REUSED", "this key was used for another payment")
			return
		}
		code := http.StatusOK
		if p.FulfillmentStatus == "pending" {
			code = http.StatusAccepted
		}
		reply(code, s.paymentJSON(p))
		return
	}
	if !unknownFields(body, []string{"wallet_id", "biller_code", "customer_ref", "amount", "plan_code", "category", "currency_code", "aggregator_preference"}, refuse) {
		return
	}
	str := func(k string) string { v, _ := body[k].(string); return v }
	amountF, _ := body["amount"].(float64)
	amount := int64(amountF)
	b, ok := s.biller(str("biller_code"))
	switch {
	case !ok:
		refuse(http.StatusNotFound, "BILLER_NOT_FOUND", "no such biller")
		return
	case str("wallet_id") == "":
		refuse(http.StatusBadRequest, "VALIDATION_ERROR", "wallet_id is required")
		return
	case s.down[b.Code]:
		refuse(http.StatusUnprocessableEntity, "BILLER_INACTIVE", "biller "+b.Code+" is not active")
		return
	case amount < 100 || amount%100 != 0:
		refuse(http.StatusBadRequest, "FRACTIONAL_AMOUNT", "amount must be a whole number of naira (divisible by 100)")
		return
	}
	if code := s.refuseBill; code != "" {
		s.refuseBill = ""
		status := http.StatusUnprocessableEntity
		switch code {
		case "WALLET_NOT_OWNED_BY_CLIENT":
			status = http.StatusForbidden
		case "WALLET_NOT_FOUND":
			status = http.StatusNotFound
		}
		refuse(status, code, strings.ToLower(strings.ReplaceAll(code, "_", " ")))
		return
	}
	plan, ok := planOf(b, str("plan_code"), refuse)
	if !ok {
		return
	}
	if plan.Amount > 0 && amount != plan.Amount {
		refuse(http.StatusBadRequest, "VALIDATION_ERROR", "amount must be "+strconv.FormatInt(plan.Amount, 10)+" for plan "+plan.Code)
		return
	}
	if _, ok := s.customerOf(b, str("customer_ref"), plan.Code); !ok {
		unknownCustomer(reply)
		return
	}
	wallet := str("wallet_id")
	if s.balanceLocked(wallet) < amount+b.FeeKobo {
		refuse(http.StatusUnprocessableEntity, "INSUFFICIENT_FUNDS", "the wallet's balance is too low")
		return
	}
	s.balances[wallet] = s.balanceLocked(wallet) - amount - b.FeeKobo
	p := &Payment{ID: fmt.Sprintf("bp_%04d", len(s.payments)+1), WalletID: wallet, BillerCode: b.Code, CustomerRef: str("customer_ref"),
		PlanCode: plan.Code, Amount: amount, FeeKobo: b.FeeKobo, PaymentStatus: "success", FulfillmentStatus: "pending", Key: key, body: string(canon)}
	s.payments[p.ID], s.byKey[key] = p, p
	s.moves = append(s.moves, move{wallet: wallet, typ: "bill_payment", id: p.ID, kobo: amount, fee: p.FeeKobo, at: s.nowLocked(), status: func() string {
		if p.FulfillmentStatus == "failed" {
			return "failed"
		}
		return "confirmed"
	}})
	code := http.StatusAccepted
	if s.outcome == Successful {
		s.deliverLocked(p)
		code = http.StatusOK
	}
	reply(code, s.paymentJSON(p))
}

// serveWallets is the rest of iswallet a business's Taskiem wallet needs.
func (s *Server) serveWallets(r *http.Request, path string, seg []string, body map[string]any, reply func(int, any), refuse func(int, string, string)) {
	switch {
	case r.Method == http.MethodPost && path == "/v1/wallets":
		key := r.Header.Get("Idempotency-Key")
		id, ok := s.wallets[key]
		if !ok {
			id = fmt.Sprintf("w_%d", len(s.wallets)+1)
			s.wallets[key] = id
		}
		tier := s.Tier
		if tier == 0 {
			tier = 3
		}
		reply(http.StatusCreated, map[string]any{"wallet_id": id, "internal_reference": "9000000001", "tier": tier, "owner_type": body["owner_type"]})
	case r.Method == http.MethodPost && strings.HasSuffix(path, "/virtual-account"):
		if s.noNumber != "" {
			refuse(http.StatusUnprocessableEntity, s.noNumber, "a director's bvn is required for wallet "+seg[2])
			return
		}
		ref, _ := body["reference"].(string)
		a, ok := s.accounts[ref]
		if !ok {
			a = map[string]any{"account_number": fmt.Sprintf("88%08d", (s.AccountBase+len(s.accounts)+1)%100_000_000), "bank_name": "Wema Bank", "account_name": body["account_name"],
				"reference": ref, "status": "active"}
			s.accounts[ref] = a
		}
		reply(http.StatusCreated, a)
	case r.Method == http.MethodGet && len(seg) == 4 && seg[1] == "wallets" && seg[3] == "balance":
		b := s.balanceLocked(seg[2])
		reply(http.StatusOK, map[string]any{"wallet_id": seg[2], "balances": []any{map[string]any{"currency": "NGN", "total": b, "available": b, "pending": 0, "scale": 2}}})
	case r.Method == http.MethodGet && len(seg) == 4 && seg[1] == "wallets" && seg[3] == "transactions":
		from, _ := time.Parse(time.RFC3339, r.URL.Query().Get("from"))
		list := []any{}
		for _, c := range s.credits[seg[2]] {
			if at, _ := time.Parse(time.RFC3339, c["occurred_at"].(string)); !at.Before(from) {
				list = append(list, c)
			}
		}
		for _, m := range s.moves {
			if m.wallet == seg[2] && !m.at.Before(from.Truncate(time.Second)) {
				list = append(list, m.json())
			}
		}
		reply(http.StatusOK, map[string]any{"transactions": list, "pagination": map[string]any{"has_more": false}})
	case r.Method == http.MethodGet && path == "/v1/banks":
		reply(http.StatusOK, map[string]any{"banks": []any{map[string]any{"code": "058", "name": "GTBank"}, map[string]any{"code": "044", "name": "Access Bank"},
			map[string]any{"code": "035", "name": "Wema Bank"}, map[string]any{"code": "999992", "name": "OPay"},
			map[string]any{"code": "50515", "name": "Moniepoint MFB"}}})
	case r.Method == http.MethodPost && path == "/v1/name-enquiry":
		if body["account_number"] == "0000000000" {
			refuse(http.StatusNotFound, "ACCOUNT_NOT_FOUND", "no such account")
			return
		}
		name := "ADA OBI STORES"
		if n, ok := s.Names[fmt.Sprint(body["account_number"])]; ok {
			name = n
		}
		reply(http.StatusOK, map[string]any{"account_name": name, "account_number": body["account_number"], "bank_code": body["bank_code"]})
	case r.Method == http.MethodPost && path == "/v1/outflows":
		s.payout(r.Header.Get("Idempotency-Key"), body, reply, refuse)
	case r.Method == http.MethodGet && len(seg) == 3 && seg[1] == "outflows":
		o, ok := s.outflows[seg[2]]
		if !ok {
			refuse(http.StatusNotFound, "NOT_FOUND", "no such payout")
			return
		}
		reply(http.StatusOK, o)
	case r.Method == http.MethodPost && path == "/v1/transfers":
		s.transfer(r.Header.Get("Idempotency-Key"), body, reply, refuse)
	case r.Method == http.MethodGet && path == "/v1/providers":
		reply(http.StatusOK, map[string]any{"providers": []any{map[string]any{"code": "wema", "currencies": []any{"NGN"}, "virtual_accounts": map[string]any{"permanent": true, "dynamic": true}}}})
	case r.Method == http.MethodPost && path == "/v1/webhooks/subscriptions":
		id := fmt.Sprintf("sub_%d", len(s.subs)+1)
		sub := map[string]any{"id": id, "endpoint_url": body["endpoint_url"], "event_types": body["event_types"], "status": "active", "signing_secret": "whsec_" + id}
		s.subs[id] = sub
		reply(http.StatusCreated, sub)
	case len(seg) >= 4 && seg[1] == "webhooks" && seg[2] == "subscriptions":
		sub, ok := s.subs[seg[3]]
		if !ok {
			refuse(http.StatusNotFound, "NOT_FOUND", "no such subscription")
			return
		}
		switch {
		case len(seg) == 5 && seg[4] == "deliveries":
			reply(http.StatusOK, map[string]any{"deliveries": []any{}})
		case r.Method == http.MethodDelete:
			delete(s.subs, seg[3])
			reply(http.StatusOK, map[string]any{"id": seg[3], "deleted": true})
		case r.Method == http.MethodPatch:
			for k, v := range body {
				sub[k] = v
			}
			out := map[string]any{}
			for k, v := range sub {
				if k != "signing_secret" {
					out[k] = v
				}
			}
			reply(http.StatusOK, out)
		default:
			out := map[string]any{}
			for k, v := range sub {
				if k != "signing_secret" {
					out[k] = v
				}
			}
			reply(http.StatusOK, out)
		}
	case r.Method == http.MethodGet && path == "/v1/webhooks/subscriptions":
		list := []any{}
		for _, sub := range s.subs {
			list = append(list, sub)
		}
		reply(http.StatusOK, map[string]any{"subscriptions": list})
	default:
		refuse(http.StatusNotFound, "NOT_FOUND", path)
	}
}

// payout pays a bank account from a wallet, at once: confirmed, its
// amount and fee taken; one payout per key.
func (s *Server) payout(key string, body map[string]any, reply func(int, any), refuse func(int, string, string)) {
	for _, o := range s.outflows {
		if key != "" && o.key == key {
			reply(http.StatusCreated, o)
			return
		}
	}
	if code := s.refuseOut; code != "" {
		s.refuseOut = ""
		refuse(http.StatusUnprocessableEntity, code, strings.ToLower(strings.ReplaceAll(code, "_", " ")))
		return
	}
	wallet, _ := body["wallet_id"].(string)
	amountF, _ := body["amount"].(float64)
	amount := int64(amountF)
	dest, _ := body["destination"].(map[string]any)
	if s.balanceLocked(wallet) < amount+s.PayoutFeeKobo {
		refuse(http.StatusUnprocessableEntity, "INSUFFICIENT_FUNDS", "insufficient funds")
		return
	}
	s.balances[wallet] = s.balanceLocked(wallet) - amount - s.PayoutFeeKobo
	o := &Outflow{ID: fmt.Sprintf("out_%04d", len(s.outflows)+1), WalletID: wallet, AmountKobo: amount, FeeKobo: s.PayoutFeeKobo,
		BankCode: fmt.Sprint(dest["bank_code"]), AccountNumber: fmt.Sprint(dest["account_number"]), Status: "confirmed", key: key}
	if s.pendingOut {
		o.Status = "pending"
	}
	s.outflows[o.ID] = o
	s.moves = append(s.moves, move{wallet: wallet, typ: "outflow", id: o.ID, kobo: amount, fee: o.FeeKobo, at: s.nowLocked(), status: func() string { return o.Status }})
	reply(http.StatusCreated, o)
}

// transfer moves money from one wallet to another, at once, with no fee;
// one transfer per key.
func (s *Server) transfer(key string, body map[string]any, reply func(int, any), refuse func(int, string, string)) {
	for _, t := range s.transfers {
		if key != "" && t.key == key {
			reply(http.StatusOK, t)
			return
		}
	}
	if code := s.refuseOut; code != "" {
		s.refuseOut = ""
		refuse(http.StatusUnprocessableEntity, code, strings.ToLower(strings.ReplaceAll(code, "_", " ")))
		return
	}
	from, _ := body["from_wallet_id"].(string)
	to, _ := body["to_wallet_id"].(string)
	amountF, _ := body["amount"].(float64)
	amount := int64(amountF)
	if s.balanceLocked(from) < amount {
		refuse(http.StatusUnprocessableEntity, "INSUFFICIENT_FUNDS", "insufficient funds")
		return
	}
	s.balances[from] = s.balanceLocked(from) - amount
	s.balances[to] = s.balanceLocked(to) + amount
	t := &Transfer{ID: fmt.Sprintf("trf_%04d", len(s.transfers)+1), From: from, To: to, AmountKobo: amount, Status: "completed", key: key}
	s.transfers[t.ID] = t
	s.moves = append(s.moves, move{wallet: from, typ: "transfer", id: t.ID, kobo: amount, at: s.nowLocked()},
		move{wallet: to, typ: "transfer", id: t.ID, in: true, kobo: amount, at: s.nowLocked()})
	reply(http.StatusOK, t)
}
