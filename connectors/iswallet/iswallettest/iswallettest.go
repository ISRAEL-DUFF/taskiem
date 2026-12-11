// Package iswallettest is a stand-in iswallet for tests and the web's
// end-to-end server: its bills service exactly as Taskiem built against it
// (docs/spec/bills-airtime.md §4 and §8), with billers, data plans,
// bouquets, meters and smartcards, payments under an Idempotency-Key, a
// wallet balance, and a switch for every outcome (a biller down, pending
// then completed or failed by a signed event, reversed, a prepaid token).
// Around the bills it serves as much of the rest of iswallet as a business
// needs to have a Taskiem wallet: wallets, account numbers, balances,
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

// Biller is one biller the stand-in sells.
type Biller struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	ShortName     string   `json:"short_name"`
	Category      string   `json:"category"`
	CustomerField string   `json:"customer_field"`
	MeterTypes    []string `json:"meter_types,omitempty"`
	MinKobo       int64    `json:"min_amount_kobo"`
	MaxKobo       int64    `json:"max_amount_kobo"`
	FixedPrice    bool     `json:"fixed_price"`
	// FeeKobo is what a payment to it costs on top of its amount.
	FeeKobo  int64     `json:"-"`
	Products []Product `json:"-"`
}

// Product is a data plan or a bouquet.
type Product struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	AmountKobo   int64  `json:"amount_kobo"`
	ValidityDays int    `json:"validity_days,omitempty"`
}

// Customer is a meter or smartcard a biller knows.
type Customer struct {
	Name, Address string
	// MeterType: a meter's, prepaid or postpaid.
	MeterType string
	// Product: a smartcard's bouquet now.
	Product string
}

// Payment is one bill payment as the stand-in keeps it.
type Payment struct {
	ID          string `json:"id"`
	Reference   string `json:"reference"`
	WalletID    string `json:"wallet_id"`
	BillerID    string `json:"biller_id"`
	Customer    string `json:"customer"`
	ProductCode string `json:"product_code,omitempty"`
	MeterType   string `json:"meter_type,omitempty"`
	AmountKobo  int64  `json:"amount_kobo"`
	FeeKobo     int64  `json:"fee_kobo"`
	Status      string `json:"status"`
	Reversed    bool   `json:"reversed"`
	Token       string `json:"token,omitempty"`
	Units       string `json:"units,omitempty"`
	FailureCode string `json:"failure_code,omitempty"`
	CompletedAt string `json:"completed_at,omitempty"`
	key         string
	body        string
}

// Outcome is what the next payments do.
type Outcome string

const (
	// Successful payments are paid when made (the default).
	Successful Outcome = "successful"
	// Pending payments wait for Complete or Fail, which send their event.
	Pending Outcome = "pending"
)

// Event is a signed delivery of one of the stand-in's events.
type Event struct {
	Type    string
	Body    []byte
	Headers http.Header
}

// Server is the stand-in.
type Server struct {
	// Secret signs the events; "" signs with each subscription's own
	// secret, else "whsec_standin".
	Secret string
	// DefaultBalance is a wallet's balance until SetBalance says otherwise.
	DefaultBalance int64
	// Now is the clock (nil: time.Now).
	Now func() time.Time
	// Tier is the tier a new wallet is opened at (0: 3).
	Tier int
	// PayoutFeeKobo is what a bank payout costs on top of its amount.
	PayoutFeeKobo int64
	// Names are the account names a name enquiry answers, by account
	// number; any other number is "ADA OBI STORES" ("0000000000" none).
	Names map[string]string

	mu        sync.Mutex
	billers   []Biller
	customers map[string]map[string]Customer // biller -> number -> customer
	balances  map[string]int64
	payments  map[string]*Payment
	byKey     map[string]*Payment
	down      map[string]bool
	outcome   Outcome
	seq       int
	wallets   map[string]string // Idempotency-Key -> wallet id
	accounts  map[string]map[string]any
	subs      map[string]map[string]any
	requests  []string
	outflows  map[string]*Outflow
	transfers map[string]*Transfer
	refuseOut string
	renamed   map[string]string
}

// Outflow is one bank payout as the stand-in keeps it.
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

// Transfer is one wallet to wallet transfer as the stand-in keeps it.
type Transfer struct {
	ID         string `json:"transfer_id"`
	From       string `json:"from_wallet_id"`
	To         string `json:"to_wallet_id"`
	AmountKobo int64  `json:"amount"`
	Currency   string `json:"currency"`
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

// New is a stand-in with the billers of §8: MTN, Airtel, Glo and 9mobile
// (airtime, and data with plans); Ikeja Electric and Eko Electric
// (prepaid and postpaid); DStv and GOtv (with bouquets). Its meters and
// smartcards are KnownMeter, KnownPostpaidMeter, KnownEkoMeter,
// KnownDStv and KnownGOtv; every other number is refused as
// INVALID_CUSTOMER. Each wallet holds ₦500,000.
func New() *Server {
	s := &Server{DefaultBalance: 50_000_000, customers: map[string]map[string]Customer{}, balances: map[string]int64{}, payments: map[string]*Payment{},
		byKey: map[string]*Payment{}, down: map[string]bool{}, outcome: Successful, wallets: map[string]string{}, accounts: map[string]map[string]any{},
		subs: map[string]map[string]any{}, outflows: map[string]*Outflow{}, transfers: map[string]*Transfer{}}
	for _, n := range []struct{ id, name string }{{"mtn", "MTN"}, {"airtel", "Airtel"}, {"glo", "Glo"}, {"9mobile", "9mobile"}} {
		s.billers = append(s.billers, Biller{ID: n.id, Name: n.name + " Airtime", ShortName: n.name, Category: "airtime", CustomerField: "phone",
			MinKobo: 5_000, MaxKobo: 5_000_000})
		s.billers = append(s.billers, Biller{ID: n.id + "-data", Name: n.name + " Data", ShortName: n.name, Category: "data", CustomerField: "phone",
			MinKobo: 5_000, MaxKobo: 5_000_000, FixedPrice: true, Products: []Product{
				{Code: n.id + "-500mb", Name: "500MB, 1 day", AmountKobo: 35_000, ValidityDays: 1},
				{Code: n.id + "-1gb", Name: "1GB, 7 days", AmountKobo: 100_000, ValidityDays: 7},
				{Code: n.id + "-2gb", Name: "2GB, 30 days", AmountKobo: 200_000, ValidityDays: 30},
				{Code: n.id + "-10gb", Name: "10GB, 30 days", AmountKobo: 500_000, ValidityDays: 30},
			}})
	}
	for _, d := range []struct{ id, name string }{{"ikeja-electric", "Ikeja Electric"}, {"eko-electric", "Eko Electric"}} {
		s.billers = append(s.billers, Biller{ID: d.id, Name: d.name, ShortName: d.name, Category: "electricity", CustomerField: "meter_number",
			MeterTypes: []string{"prepaid", "postpaid"}, MinKobo: 100_000, MaxKobo: 50_000_000, FeeKobo: 10_000})
	}
	s.billers = append(s.billers,
		Biller{ID: "dstv", Name: "DStv", ShortName: "DStv", Category: "tv", CustomerField: "smartcard_number", MinKobo: 100_000, MaxKobo: 10_000_000, FixedPrice: true,
			Products: []Product{{Code: "dstv-padi", Name: "DStv Padi", AmountKobo: 440_000, ValidityDays: 30}, {Code: "dstv-yanga", Name: "DStv Yanga", AmountKobo: 600_000, ValidityDays: 30},
				{Code: "dstv-confam", Name: "DStv Confam", AmountKobo: 1_100_000, ValidityDays: 30}, {Code: "dstv-compact", Name: "DStv Compact", AmountKobo: 1_900_000, ValidityDays: 30},
				{Code: "dstv-compact-plus", Name: "DStv Compact Plus", AmountKobo: 3_000_000, ValidityDays: 30}, {Code: "dstv-premium", Name: "DStv Premium", AmountKobo: 4_450_000, ValidityDays: 30}}},
		Biller{ID: "gotv", Name: "GOtv", ShortName: "GOtv", Category: "tv", CustomerField: "smartcard_number", MinKobo: 100_000, MaxKobo: 10_000_000, FixedPrice: true,
			Products: []Product{{Code: "gotv-smallie", Name: "GOtv Smallie", AmountKobo: 190_000, ValidityDays: 30}, {Code: "gotv-jinja", Name: "GOtv Jinja", AmountKobo: 390_000, ValidityDays: 30},
				{Code: "gotv-jolli", Name: "GOtv Jolli", AmountKobo: 580_000, ValidityDays: 30}, {Code: "gotv-max", Name: "GOtv Max", AmountKobo: 850_000, ValidityDays: 30},
				{Code: "gotv-supa", Name: "GOtv Supa", AmountKobo: 1_100_000, ValidityDays: 30}}},
	)
	s.AddCustomer("ikeja-electric", KnownMeter, Customer{Name: "ADEYEMI STORES", Address: "12 Allen Avenue, Ikeja", MeterType: "prepaid"})
	s.AddCustomer("ikeja-electric", KnownPostpaidMeter, Customer{Name: "ADA OBI", Address: "4 Opebi Road, Ikeja", MeterType: "postpaid"})
	s.AddCustomer("eko-electric", KnownEkoMeter, Customer{Name: "BAYO RICE MILLS", Address: "9 Marina, Lagos Island", MeterType: "prepaid"})
	s.AddCustomer("dstv", KnownDStv, Customer{Name: "ADA OBI", Product: "dstv-padi"})
	s.AddCustomer("gotv", KnownGOtv, Customer{Name: "CHIDI OKEKE", Product: "gotv-jinja"})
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

// Start serves the stand-in on a test server, closed when the test ends.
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

// AddBiller adds a biller to those the stand-in sells.
func (s *Server) AddBiller(b Biller) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.billers = append(s.billers, b)
}

// RenameBillFields makes the billers and products answer their fields
// under other names (old name -> new name), as an iswallet whose bills
// API answers in another shape would; nil puts the names back.
func (s *Server) RenameBillFields(names map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.renamed = names
}

// renameFields is list as JSON objects with the fields renamed.
func (s *Server) renameFields(list any) any {
	if s.renamed == nil {
		return list
	}
	raw, _ := json.Marshal(list)
	var objs []map[string]any
	_ = json.Unmarshal(raw, &objs)
	out := make([]map[string]any, 0, len(objs))
	for _, o := range objs {
		m := map[string]any{}
		for k, v := range o {
			if n, ok := s.renamed[k]; ok {
				k = n
			}
			m[k] = v
		}
		out = append(out, m)
	}
	return out
}

// Down takes a biller off (BILLER_UNAVAILABLE) or puts it back.
func (s *Server) Down(biller string, down bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.down[biller] = down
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

// Complete pays a pending payment (with a prepaid meter's token) and
// answers its signed bill_payment.completed event.
func (s *Server) Complete(id string) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.payments[id]
	if !ok || p.Status != "pending" {
		return Event{}, fmt.Errorf("iswallettest: no pending payment %s", id)
	}
	s.succeedLocked(p)
	return s.eventLocked("bill_payment.completed", p), nil
}

// Fail fails a pending payment with code, puts its money back in the
// wallet, and answers its signed bill_payment.failed event.
func (s *Server) Fail(id, code string) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.payments[id]
	if !ok || p.Status != "pending" {
		return Event{}, fmt.Errorf("iswallettest: no pending payment %s", id)
	}
	p.Status, p.FailureCode = "failed", code
	s.balances[p.WalletID] = s.balanceLocked(p.WalletID) + p.AmountKobo + p.FeeKobo
	return s.eventLocked("bill_payment.failed", p), nil
}

// Reverse reverses a paid payment, puts its money back in the wallet, and
// answers its signed bill_payment.reversed event.
func (s *Server) Reverse(id, code string) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.payments[id]
	if !ok || p.Status != "successful" || p.Reversed {
		return Event{}, fmt.Errorf("iswallettest: no paid payment %s", id)
	}
	p.Reversed, p.FailureCode = true, code
	s.balances[p.WalletID] = s.balanceLocked(p.WalletID) + p.AmountKobo + p.FeeKobo
	return s.eventLocked("bill_payment.reversed", p), nil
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

func (s *Server) eventLocked(typ string, p *Payment) Event {
	s.seq++
	data, _ := json.Marshal(p)
	var d map[string]any
	_ = json.Unmarshal(data, &d)
	if typ == "bill_payment.reversed" {
		d["status"] = "reversed"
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
		secret = "whsec_standin" //nolint:gosec // the stand-in's own test secret
	}
	return Event{Type: typ, Body: body, Headers: Sign(secret, s.now(), body)}
}

func (s *Server) succeedLocked(p *Payment) {
	p.Status, p.CompletedAt = "successful", s.now().UTC().Format(time.RFC3339)
	if p.MeterType == "prepaid" {
		// A token of 20 digits, in fives, and the units it buys (₦225 a kWh).
		n := fmt.Sprintf("%020d", 1234567890123456789+int64(s.seq))
		p.Token = n[0:4] + "-" + n[4:8] + "-" + n[8:12] + "-" + n[12:16] + "-" + n[16:20]
		p.Units = fmt.Sprintf("%.1f kWh", float64(p.AmountKobo)/22_500)
	}
}

// ServeHTTP serves iswallet's API.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
		list := []Biller{}
		for _, b := range s.billers {
			if cat == "" || b.Category == cat {
				list = append(list, b)
			}
		}
		reply(http.StatusOK, map[string]any{"billers": s.renameFields(list)})
	case r.Method == http.MethodGet && len(seg) == 5 && seg[1] == "bills" && seg[2] == "billers" && seg[4] == "products":
		b, ok := s.biller(seg[3])
		if !ok {
			refuse(http.StatusNotFound, "BILLER_NOT_FOUND", "no such biller")
			return
		}
		list := b.Products
		if list == nil {
			list = []Product{}
		}
		reply(http.StatusOK, map[string]any{"products": s.renameFields(list)})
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
		reply(http.StatusOK, p)
	case r.Method == http.MethodGet && len(seg) == 3 && seg[1] == "requests":
		p, ok := s.byKey[seg[2]]
		if !ok {
			refuse(http.StatusNotFound, "NOT_FOUND", "no request under that key")
			return
		}
		reply(http.StatusOK, map[string]any{"kind": "bill_payment", "resource_id": p.ID, "status": p.Status, "terminal": p.Status != "pending",
			"wallet_id": p.WalletID, "amount": p.AmountKobo, "currency": "NGN"})
	default:
		s.serveWallets(r, path, seg, body, reply, refuse)
	}
}

func (s *Server) biller(id string) (Biller, bool) {
	for _, b := range s.billers {
		if b.ID == id {
			return b, true
		}
	}
	return Biller{}, false
}

var mobile = regexp.MustCompile(`^0[789][01]\d{8}$`)

// customerOf checks a customer: a phone for airtime and data, a known meter
// or smartcard for the rest.
func (s *Server) customerOf(b Biller, number string) (Customer, bool) {
	if b.CustomerField == "phone" {
		n := strings.TrimPrefix(strings.TrimPrefix(number, "+234"), "234")
		if !strings.HasPrefix(n, "0") {
			n = "0" + n
		}
		return Customer{}, mobile.MatchString(n)
	}
	c, ok := s.customers[b.ID][number]
	return c, ok
}

func (s *Server) validate(body map[string]any, reply func(int, any), refuse func(int, string, string)) {
	id, _ := body["biller_id"].(string)
	number, _ := body["customer"].(string)
	b, ok := s.biller(id)
	if !ok {
		refuse(http.StatusNotFound, "BILLER_NOT_FOUND", "no such biller")
		return
	}
	if s.down[id] {
		refuse(http.StatusServiceUnavailable, "BILLER_UNAVAILABLE", b.Name+" is not available")
		return
	}
	c, ok := s.customerOf(b, number)
	if !ok {
		refuse(http.StatusUnprocessableEntity, "INVALID_CUSTOMER", "the biller does not know that customer")
		return
	}
	mt, _ := body["meter_type"].(string)
	if b.Category == "electricity" && mt != "" && c.MeterType != "" && mt != c.MeterType {
		refuse(http.StatusUnprocessableEntity, "INVALID_CUSTOMER", "that meter is "+c.MeterType)
		return
	}
	out := map[string]any{"valid": true}
	if c.Name != "" {
		out["customer_name"] = c.Name
	}
	if c.Address != "" {
		out["address"] = c.Address
	}
	if c.Product != "" {
		out["current_product"] = c.Product
	}
	if b.Category == "electricity" {
		out["min_amount_kobo"] = b.MinKobo
		if c.MeterType == "postpaid" {
			out["outstanding_kobo"] = int64(1_250_000)
		}
	}
	reply(http.StatusOK, out)
}

func (s *Server) pay(key string, body map[string]any, reply func(int, any), refuse func(int, string, string)) {
	if !strings.HasPrefix(key, "tsk_") || len(key) != 36 {
		refuse(http.StatusBadRequest, "INVALID_IDEMPOTENCY_KEY", "Idempotency-Key is tsk_ and 32 characters")
		return
	}
	canon, _ := json.Marshal(body)
	if p, ok := s.byKey[key]; ok {
		if p.body != string(canon) {
			refuse(http.StatusConflict, "DUPLICATE_REFERENCE", "this key was used for another payment")
			return
		}
		reply(http.StatusOK, p)
		return
	}
	str := func(k string) string { v, _ := body[k].(string); return v }
	amount, _ := body["amount_kobo"].(float64)
	b, ok := s.biller(str("biller_id"))
	switch {
	case !ok:
		refuse(http.StatusNotFound, "BILLER_NOT_FOUND", "no such biller")
		return
	case str("wallet_id") == "":
		refuse(http.StatusBadRequest, "INVALID_REQUEST", "wallet_id is required")
		return
	case s.down[b.ID]:
		refuse(http.StatusServiceUnavailable, "BILLER_UNAVAILABLE", b.Name+" is not available")
		return
	}
	if _, ok := s.customerOf(b, str("customer")); !ok {
		refuse(http.StatusUnprocessableEntity, "INVALID_CUSTOMER", "the biller does not know that customer")
		return
	}
	if b.FixedPrice {
		i := slices.IndexFunc(b.Products, func(p Product) bool { return p.Code == str("product_code") })
		if i < 0 {
			refuse(http.StatusUnprocessableEntity, "PRODUCT_UNAVAILABLE", "no such plan")
			return
		}
		if int64(amount) != b.Products[i].AmountKobo {
			refuse(http.StatusUnprocessableEntity, "AMOUNT_OUT_OF_RANGE", "the plan's price is "+strconv.FormatInt(b.Products[i].AmountKobo, 10))
			return
		}
	} else if int64(amount) < b.MinKobo || int64(amount) > b.MaxKobo {
		refuse(http.StatusUnprocessableEntity, "AMOUNT_OUT_OF_RANGE", "outside what the biller sells")
		return
	}
	wallet := str("wallet_id")
	if s.balanceLocked(wallet) < int64(amount)+b.FeeKobo {
		refuse(http.StatusUnprocessableEntity, "INSUFFICIENT_FUNDS", "the wallet's balance is too low")
		return
	}
	s.balances[wallet] = s.balanceLocked(wallet) - int64(amount) - b.FeeKobo
	mt := str("meter_type")
	if b.Category == "electricity" && mt == "" {
		mt = s.customers[b.ID][str("customer")].MeterType
	}
	p := &Payment{ID: fmt.Sprintf("bp_%04d", len(s.payments)+1), Reference: key, WalletID: wallet, BillerID: b.ID, Customer: str("customer"),
		ProductCode: str("product_code"), MeterType: mt, AmountKobo: int64(amount), FeeKobo: b.FeeKobo, Status: "pending", key: key, body: string(canon)}
	if b.Category != "electricity" {
		p.MeterType = ""
	}
	s.payments[p.ID], s.byKey[key] = p, p
	code := http.StatusAccepted
	if s.outcome == Successful {
		s.succeedLocked(p)
		code = http.StatusCreated
	}
	reply(code, p)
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
		ref, _ := body["reference"].(string)
		a, ok := s.accounts[ref]
		if !ok {
			a = map[string]any{"account_number": fmt.Sprintf("88%08d", len(s.accounts)+1), "bank_name": "Wema Bank", "account_name": body["account_name"],
				"reference": ref, "status": "active"}
			s.accounts[ref] = a
		}
		reply(http.StatusCreated, a)
	case r.Method == http.MethodGet && len(seg) == 4 && seg[1] == "wallets" && seg[3] == "balance":
		b := s.balanceLocked(seg[2])
		reply(http.StatusOK, map[string]any{"wallet_id": seg[2], "balances": []any{map[string]any{"currency": "NGN", "total": b, "available": b, "pending": 0, "scale": 2}}})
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
	s.outflows[o.ID] = o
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
	t := &Transfer{ID: fmt.Sprintf("trf_%04d", len(s.transfers)+1), From: from, To: to, AmountKobo: amount, Currency: "NGN", Status: "completed", key: key}
	s.transfers[t.ID] = t
	reply(http.StatusOK, t)
}
