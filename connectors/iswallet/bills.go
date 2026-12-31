package iswallet

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/israel-duff/taskiem/connectors/internal/money"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
)

// Bills: airtime, data, electricity and TV paid from a wallet
// (docs/spec/bills-airtime.md §4), against iswallet's bills API as its
// engineering described it on 5 December 2026
// (docs/integrations/iswallet-answers-2026-12-05-bills.md) and corrected
// on 21 December 2026 (iswallet-answers-2026-12-21-bills.md: the
// listings' fields are capitalised, Code, Name, PlanCode, Amount). Taskiem adapts
// to iswallet's names, which do not change and take no aliases (an
// unknown field is refused): biller_code, plans and plan_code,
// customer_ref, amount (kobo, whole naira), cable_tv, two statuses
// (payment_status, fulfillment_status), fulfillment_token, failure_type
// and failure_reason, bill_payment_id. Taskiem's capabilities keep their
// own words (biller_id, product_code, customer, amount_kobo, tv, one
// status); the mapping is here and in manifest.yaml. meter_type,
// reference, category and currency_code are never sent: a meter's
// prepaid or postpaid side is a plan (plan_code), the key is the header,
// and iswallet derives the category and currency from the biller.
//
// A payment is a write under the step's Idempotency-Key, as every iswallet
// write is: one payment per key, the same key with another body refused
// (DUPLICATE_REFERENCE), and past the replay window the key is looked up
// (GET /v1/requests/{key}) before it is ever sent again.

// BillKind is the kind iswallet records a bill payment's key under
// (GET /v1/requests/{key}).
const BillKind = "bill_payment"

// UnknownCustomer is Taskiem's code for a customer the biller does not
// know: iswallet answers it as a 400 with a message, not a typed code.
const UnknownCustomer = "UNKNOWN_CUSTOMER"

// billRefusals are the refusals of a bill payment after which no money
// left the wallet: the payment answers failed with why, in words, rather
// than failing the step (docs/spec/bills-airtime.md §4).
var billRefusals = map[string]string{
	UnknownCustomer:              "The biller does not know that number. Nothing was taken.",
	"BILLER_INACTIVE":            "The biller is unavailable right now. Nothing was taken.",
	"PLAN_REQUIRED":              "The biller sells more than one plan: say which. Nothing was taken.",
	"FRACTIONAL_AMOUNT":          "Bills are bought in whole naira. Nothing was taken.",
	"INSUFFICIENT_FUNDS":         "There is not enough money in the wallet.",
	"LIMIT_EXCEEDED":             "The wallet's limit is reached. Nothing was taken.",
	"WALLET_NOT_OWNED_BY_CLIENT": "That wallet is not this account's. Nothing was taken.",
	"WALLET_NOT_FOUND":           "iswallet does not know that wallet. Nothing was taken.",
	"UNKNOWN_PLAN":               "That plan is not the biller's any more: choose it again. Nothing was taken.",
	"UNKNOWN_BILLER":             "That biller is not offered any more: choose it again. Nothing was taken.",
	"UNKNOWN_CATEGORY":           "That kind of bill is not offered. Nothing was taken.",
	"CATEGORY_MISMATCH":          "The biller sells another kind of bill. Nothing was taken.",
	"CURRENCY_MISMATCH":          "The biller is paid in another currency. Nothing was taken.",
}

// BillRefusal says in words why a bill payment was refused; "" for a code
// that is not a refusal of the payment.
func BillRefusal(code string) string { return billRefusals[code] }

// IsBillRefusal reports whether words are BillRefusal's own, so they hold
// nothing a biller wrote.
func IsBillRefusal(words string) bool {
	for _, w := range billRefusals {
		if w == words {
			return true
		}
	}
	return false
}

// billRefusalOf is the refusal a failed bill call is, by iswallet's code;
// a limit's code is not confirmed yet, so a refusal that says a wallet's
// limit was reached is one; a 400 that says the biller does not know the
// customer, with no code iswallet types, is an unknown customer. "" when
// err is no such refusal.
func billRefusalOf(err error) string {
	var ce codeError
	if !errors.As(err, &ce) {
		return ""
	}
	if _, ok := billRefusals[ce.code]; ok {
		return ce.code
	}
	if ce.status < 400 || ce.status >= 500 || ce.status == http.StatusTooManyRequests || retryable[ce.code] {
		return ""
	}
	if strings.Contains(ce.code, "LIMIT") || walletLimit(ce.msg) {
		return "LIMIT_EXCEEDED"
	}
	if ce.status == http.StatusBadRequest && unknownCustomer(ce) {
		return UnknownCustomer
	}
	return ""
}

// typedBillCodes are the bills' 400s that are not an unknown customer.
var typedBillCodes = []string{"PLAN_REQUIRED", "BILLER_INACTIVE", "FRACTIONAL_AMOUNT", "INSUFFICIENT_FUNDS", "LIMIT_EXCEEDED", "DUPLICATE_REFERENCE", "IDEMPOTENCY_KEY_REUSED",
	"UNKNOWN_PLAN", "UNKNOWN_BILLER", "UNKNOWN_CATEGORY", "CATEGORY_MISMATCH", "CURRENCY_MISMATCH"}

// customerWords are what a 400 about the customer says.
var customerWords = []string{"customer", "meter", "smartcard", "iuc", "phone", "not found", "could not be validated", "verif", "invalid account", "account number"}

// notCustomerWords are what a 400 about something else Taskiem sent says
// (a plan or biller not known, a field refused): never the customer's.
var notCustomerWords = []string{"field", "plan", "biller_code", "biller code", "customer_ref", "character", "length", "required", "wallet", "amount", "idempotency"}

// unknownCustomer is whether a 400 says the biller does not know the
// customer: iswallet answers it with a message and no typed code. Only a
// message about the customer is one, checking or paying alike; a 400
// naming a plan, the biller's code or a field is Taskiem's mistake (an
// old plan, an unknown field refused), not the customer's.
func unknownCustomer(ce codeError) bool {
	if slices.Contains(typedBillCodes, ce.code) {
		return false
	}
	m := strings.ToLower(ce.msg)
	if slices.ContainsFunc(notCustomerWords, func(w string) bool { return strings.Contains(m, w) }) {
		return false
	}
	return slices.ContainsFunc(customerWords, func(w string) bool { return strings.Contains(m, w) })
}

// walletLimit is whether a refusal's message says a wallet's limit was
// reached (iswallet's code for it is not confirmed): a limit on the
// wallet, a day or a transaction, never a field's length or a rate.
func walletLimit(msg string) bool {
	m := strings.ToLower(msg)
	if !strings.Contains(m, "limit") {
		return false
	}
	for _, w := range []string{"length", "character", "rate limit", "too many", "field"} {
		if strings.Contains(m, w) {
			return false
		}
	}
	for _, w := range []string{"wallet", "daily", "day", "transaction", "tier", "kyc", "spend", "balance", "monthly", "single"} {
		if strings.Contains(m, w) {
			return true
		}
	}
	return false
}

// billCategory is a Taskiem category as iswallet names it: tv is cable_tv.
func billCategory(cat string) string {
	if cat == "tv" {
		return "cable_tv"
	}
	return cat
}

// customerField is what the customer's number is in a category.
var customerField = map[string]string{"airtime": "phone", "data": "phone", "electricity": "meter_number", "tv": "smartcard_number"}

// str2 is the first of keys in m that is a string with something in it.
func str2(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// num is the first of keys in m that is a number.
func num(m map[string]any, keys ...string) (any, bool) {
	for _, k := range keys {
		switch m[k].(type) {
		case float64, int, int64:
			return m[k], true
		}
	}
	return nil, false
}

// itemNotReadable logs, once for a list, that items were left out because
// they could not be read: by their field names only (their values may hold
// anything), so the shape can be seen and the connector fixed.
func itemNotReadable(req connector.Request, action string, left, of int, first map[string]any) {
	if left == 0 {
		return
	}
	log := req.Logger
	if log == nil {
		log = slog.Default()
	}
	log.Warn("iswallet: bills answer not readable, items left out", "action", action, "left_out", left, "of", of,
		"fields", slices.Sorted(maps.Keys(first)))
}

// inactive is whether a catalogue item says it is withdrawn.
func inactive(m map[string]any) bool {
	for _, k := range []string{"active", "is_active", "enabled"} {
		if v, ok := m[k].(bool); ok && !v {
			return true
		}
	}
	s := strings.ToLower(str2(m, "status"))
	return s == "inactive" || s == "disabled" || s == "withdrawn"
}

// billerOf is one of iswallet's billers in Taskiem's words; ok false when
// it has no code or no name.
func billerOf(m map[string]any, cat string) (map[string]any, bool) {
	// iswallet's listings name their fields with capitals (Code, Name,
	// CustomerRefLabel, RequiresValidation; answers of 21 December 2026),
	// unlike its payments; any other field is its own and ignored.
	code, name := str2(m, "Code"), str2(m, "Name")
	if code == "" || name == "" {
		return nil, false
	}
	b := map[string]any{"id": code, "name": name, "category": cat, "customer_field": customerField[cat]}
	if s := str2(m, "CustomerRefLabel"); s != "" {
		b["customer_ref_label"] = s
	}
	if v, ok := m["RequiresValidation"].(bool); ok {
		b["requires_validation"] = v
	}
	// The provider's fee, once iswallet passes it on (not charged today,
	// its field still to be named: read under the name it was asked by).
	if v, ok := num(m, "fee_kobo"); ok {
		b["fee_kobo"] = v
	}
	return b, true
}

// planOf is one of a biller's plans in Taskiem's words (a product); ok
// false when it has no code or no name. Amount is kobo; a plan bought at
// any amount (a meter's prepaid or postpaid side) has it null.
func planOf(m map[string]any) (map[string]any, bool) {
	code, name := str2(m, "PlanCode"), str2(m, "Name")
	if code == "" || name == "" {
		return nil, false
	}
	p := map[string]any{"code": code, "name": name}
	if v, ok := num(m, "Amount"); ok {
		p["amount_kobo"] = v
	}
	// How long a plan lasts is not a field of iswallet's listing: read
	// from its name ("2GB, 30 days", "Weekly 1GB"), for grouping data
	// plans by day, week and month; none when the name does not say.
	if d := daysInName(name); d > 0 {
		p["validity_days"] = d
	}
	return p, true
}

// planDays are the ways a plan's name says how long it lasts.
var (
	planDaysRe   = regexp.MustCompile(`(?i)\b(\d{1,3})\s*-?\s*(days?|d|hrs?|hours?|weeks?|wks?|months?|mths?)\b`)
	planPeriodRe = regexp.MustCompile(`(?i)\b(daily|weekly|monthly|yearly|annual)\b`)
)

// daysInName is how many days a plan's name says it lasts, 0 when it
// says none: "1 day", "7 days", "24hrs", "2 weeks", "1 month", "Weekly".
func daysInName(name string) int {
	if m := planDaysRe.FindStringSubmatch(name); m != nil {
		n, _ := strconv.Atoi(m[1])
		switch u := strings.ToLower(m[2]); {
		case strings.HasPrefix(u, "h"):
			return max(1, (n+23)/24)
		case strings.HasPrefix(u, "w"):
			return 7 * n
		case strings.HasPrefix(u, "m"):
			return 30 * n
		default:
			return n
		}
	}
	switch strings.ToLower(planPeriodRe.FindString(name)) {
	case "daily":
		return 1
	case "weekly":
		return 7
	case "monthly":
		return 30
	case "yearly", "annual":
		return 365
	}
	return 0
}

func (c *client) listBillers(ctx context.Context, req connector.Request) (connector.Response, error) {
	cat := str(req.Input, "category")
	if !slices.Contains([]string{"airtime", "data", "electricity", "tv"}, cat) {
		return connector.Response{}, fmt.Errorf("iswallet: a biller's category is airtime, data, electricity or tv, not %q: %w", cat, effects.ErrFatal)
	}
	var r struct {
		Billers []map[string]any `json:"billers"`
	}
	if err := c.do(ctx, req, http.MethodGet, "/v1/bills/billers?"+url.Values{"category": {billCategory(cat)}}.Encode(), nil, &r); err != nil {
		return connector.Response{}, err
	}
	list := make([]any, 0, len(r.Billers))
	var first map[string]any
	left := 0
	for _, m := range r.Billers {
		if inactive(m) {
			continue
		}
		b, ok := billerOf(m, cat)
		if !ok {
			if first == nil {
				first = m
			}
			left++
			continue
		}
		list = append(list, b)
	}
	itemNotReadable(req, "list_billers", left, len(r.Billers), first)
	if len(list) == 0 {
		// Nobody to buy from: said, so an empty catalogue (or an answer of
		// another shape) is seen in the log, not only as "isn't available"
		// in the app.
		log := req.Logger
		if log == nil {
			log = slog.Default()
		}
		log.Warn("iswallet: no billers to offer", "category", cat, "answered", len(r.Billers), "left_out", left)
	}
	return connector.Response{Output: map[string]any{"billers": list}}, nil
}

// listBillPlans lists a biller's plans (GET /v1/bills/billers/{code}/plans):
// a network's data plans, a TV provider's bouquets, an electricity
// company's prepaid and postpaid sides.
func (c *client) listBillPlans(ctx context.Context, req connector.Request) (connector.Response, error) {
	code := str(req.Input, "biller_code")
	if code == "" {
		return connector.Response{}, fmt.Errorf("iswallet: list_bill_plans needs a biller_code: %w", effects.ErrFatal)
	}
	var r struct {
		Plans []map[string]any `json:"plans"`
	}
	if err := c.do(ctx, req, http.MethodGet, "/v1/bills/billers/"+url.PathEscape(code)+"/plans", nil, &r); err != nil {
		return connector.Response{}, err
	}
	list := make([]any, 0, len(r.Plans))
	var first map[string]any
	left := 0
	for _, m := range r.Plans {
		if inactive(m) {
			continue
		}
		p, ok := planOf(m)
		if !ok {
			if first == nil {
				first = m
			}
			left++
			continue
		}
		list = append(list, p)
	}
	itemNotReadable(req, "list_bill_plans", left, len(r.Plans), first)
	return connector.Response{Output: map[string]any{"plans": list}}, nil
}

// validateBill checks a customer (POST /v1/bills/validate, biller_code,
// customer_ref and, for a biller with more than one plan, plan_code). A
// customer the biller does not know (a 400 with a message) answers valid
// false, not an error: it is the answer the caller asked for. A biller
// withdrawn (BILLER_INACTIVE) or a plan not said (PLAN_REQUIRED, with the
// codes in its message) fails, with iswallet's code kept (ErrorCode).
func (c *client) validateBill(ctx context.Context, req connector.Request) (connector.Response, error) {
	in := req.Input
	if v, ok := in["requires_validation"].(bool); ok && !v {
		// The biller checks no customer (its listing says so): nothing to ask.
		return connector.Response{Output: map[string]any{"valid": true}}, nil
	}
	body := map[string]any{"biller_code": in["biller_code"], "customer_ref": in["customer_ref"]}
	if v := str(in, "plan_code"); v != "" {
		body["plan_code"] = v
	}
	var r map[string]any
	err := c.do(ctx, req, http.MethodPost, "/v1/bills/validate", body, &r)
	switch code := billRefusalOf(err); code {
	case UnknownCustomer:
		return connector.Response{Output: map[string]any{"valid": false}}, nil
	case "BILLER_INACTIVE", "PLAN_REQUIRED":
		// Final: asking again changes nothing (the purchase ends here,
		// nothing taken, or the plan is asked for).
		return connector.Response{}, codeError{code: code, err: fmt.Errorf("%s (%s): %w", BillRefusal(code), err.Error(), effects.ErrFatal)}
	}
	if err != nil {
		return connector.Response{}, err
	}
	return connector.Response{Output: customerOf(r)}, nil
}

// customerOf reads a validation's answer: one customer object whose
// fields depend on the aggregator, so each is read under the names it may
// come by, and only when present.
func customerOf(r map[string]any) map[string]any {
	cust, _ := r["customer"].(map[string]any)
	if cust == nil {
		cust = r
	}
	out := map[string]any{"valid": true}
	if v, ok := r["valid"].(bool); ok {
		out["valid"] = v
	} else if v, ok := cust["valid"].(bool); ok {
		out["valid"] = v
	}
	if s := str2(cust, "name", "customer_name", "full_name", "account_name"); s != "" {
		out["customer_name"] = s
	} else if s := str2(r, "customer_name"); s != "" {
		out["customer_name"] = s
	}
	if s := str2(cust, "address", "customer_address"); s != "" {
		out["address"] = s
	}
	if s := str2(cust, "current_plan", "current_product", "current_bouquet"); s != "" {
		out["current_product"] = s
	}
	for _, k := range []string{"min_amount_kobo", "outstanding_kobo"} {
		if v, ok := num(cust, k); ok {
			out[k] = v
		}
	}
	return out
}

// billPayment is the payment in an answer: the answer itself, or the
// object it carries (an event's data once iswallet puts the payment on
// it).
func billPayment(r map[string]any) map[string]any {
	for _, k := range []string{"bill_payment", "payment"} {
		if m, ok := r[k].(map[string]any); ok {
			return m
		}
	}
	return r
}

// billStatus is a payment's two statuses as one: delivered once the
// customer got it, failed when either the money or the delivery failed
// (iswallet refunds before it says so), pending otherwise.
func billStatus(r map[string]any) string {
	switch {
	case str(r, "fulfillment_status") == "delivered":
		return "delivered"
	case str(r, "payment_status") == "failed" || str(r, "fulfillment_status") == "failed":
		return "failed"
	}
	return "pending"
}

// billOut is a bill payment as the actions answer it: iswallet's fields,
// its id as bill_payment_id, its two statuses as one (status), and why it
// failed in words (reason).
func billOut(r map[string]any) map[string]any {
	r = billPayment(r)
	out := pick(r, "wallet_id", "biller_code", "plan_code", "amount", "fee_kobo", "payment_status", "fulfillment_status", "fulfillment_token",
		"failure_type", "failure_reason")
	if id := str2(r, "bill_payment_id", "id"); id != "" {
		out["bill_payment_id"] = id
	}
	if at := str2(r, "completed_at", "delivered_at", "fulfilled_at"); at != "" {
		out["completed_at"] = at
	}
	out["status"] = billStatus(r)
	if out["status"] == "failed" {
		why := str2(r, "failure_type")
		switch {
		case BillRefusal(why) != "":
			out["reason"] = BillRefusal(why)
		case str2(r, "failure_reason", "reason") != "":
			out["reason"] = str2(r, "failure_reason", "reason")
		case why != "":
			out["reason"] = why
		}
	}
	return out
}

// payBill pays a bill from a wallet (POST /v1/bills/payments: wallet_id,
// biller_code, customer_ref, amount in kobo, plan_code). A refusal after
// which no money left the wallet (billRefusals) answers status failed,
// with why; any other failure is the engine's to retry or settle. 202 is a
// payment whose delivery is pending, 200 or 201 one already delivered or
// failed.
func (c *client) payBill(ctx context.Context, req connector.Request) (connector.Response, error) {
	in := req.Input
	wallet := str(in, "wallet_id")
	if err := allowWallet(req, "wallet_id", wallet); err != nil {
		return connector.Response{}, err
	}
	if req.IdempotencyKey == "" {
		return connector.Response{}, fmt.Errorf("iswallet: pay_bill needs the engine's key: %w", effects.ErrFatal)
	}
	amount, err := money.Minor(in["amount"])
	if err != nil || amount < 1 {
		return connector.Response{}, fmt.Errorf("iswallet: amount must be kobo, at least 1, got %v: %w", in["amount"], effects.ErrFatal)
	}
	if amount%100 != 0 {
		// iswallet would refuse it (FRACTIONAL_AMOUNT): nothing is sent.
		return connector.Response{Output: map[string]any{"status": "failed", "reason": BillRefusal("FRACTIONAL_AMOUNT"), "failure_type": "FRACTIONAL_AMOUNT"}}, nil
	}
	rec, err := c.settle(ctx, req, BillKind)
	if err != nil {
		return connector.Response{}, err
	}
	if rec != nil {
		// Sent before, past the replay window: the payment the key made, as
		// it stands now.
		var r map[string]any
		if err := c.do(ctx, req, http.MethodGet, "/v1/bills/payments/"+url.PathEscape(rec.ResourceID), nil, &r); err != nil {
			return connector.Response{}, err
		}
		out := billOut(r)
		if _, ok := out["bill_payment_id"]; !ok {
			out["bill_payment_id"] = rec.ResourceID
		}
		return connector.Response{Output: out}, nil
	}
	body := map[string]any{"wallet_id": wallet, "biller_code": in["biller_code"], "customer_ref": in["customer_ref"], "amount": amount}
	if v := str(in, "plan_code"); v != "" {
		body["plan_code"] = v
	}
	var r map[string]any
	id, err := c.doID(ctx, req, http.MethodPost, "/v1/bills/payments", body, &r)
	if code := billRefusalOf(err); code != "" {
		// Refused before any money moved: a failed payment, said so.
		return connector.Response{Output: map[string]any{"status": "failed", "reason": BillRefusal(code), "failure_type": code, "request_id": id}}, nil
	}
	if err != nil {
		return connector.Response{}, err
	}
	out := billOut(r)
	if s, _ := out["bill_payment_id"].(string); s == "" {
		return connector.Response{}, fmt.Errorf("iswallet: the bill payment came back without its id (request %s): %w", id, effects.ErrIndeterminate)
	}
	out["request_id"] = id
	return connector.Response{Output: out}, nil
}

// getBillPayment reads a bill payment now (GET /v1/bills/payments/{id}):
// iswallet answers only payments on the client's wallets, and one debited
// from a wallet outside the allow-list is not this connection's to read.
func (c *client) getBillPayment(ctx context.Context, req connector.Request) (connector.Response, error) {
	if err := allowWallet(req, "wallet_id", ""); errors.Is(err, ErrAllowListMissing) {
		return connector.Response{}, err
	}
	id := str(req.Input, "bill_payment_id")
	if id == "" {
		return connector.Response{}, fmt.Errorf("iswallet: get_bill_payment needs a bill_payment_id: %w", effects.ErrFatal)
	}
	var r map[string]any
	if err := c.do(ctx, req, http.MethodGet, "/v1/bills/payments/"+url.PathEscape(id), nil, &r); err != nil {
		return connector.Response{}, err
	}
	out := billOut(r)
	if list := connector.ListValues(req.Credentials["wallet_ids"]); len(list) > 0 {
		if w, ok := out["wallet_id"].(string); ok && !slices.Contains(list, w) {
			return connector.Response{}, fmt.Errorf("iswallet %w: bill payment %s was paid from wallet %q, which is not one of this connection's wallet_ids; its details are withheld: %w",
				ErrWalletNotAllowed, id, w, effects.ErrFatal)
		}
	}
	if _, ok := out["bill_payment_id"]; !ok {
		out["bill_payment_id"] = id
	}
	return connector.Response{Output: out}, nil
}
