// Package paystack is the first-party Paystack connector (spec 6.5).
package paystack

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
)

//go:embed manifest.yaml
var manifest []byte

// Options configure the connector; BaseURL defaults to the manifest's.
type Options struct {
	BaseURL string
	// Now is the clock for one-time accounts' expiry; nil uses time.Now.
	Now func() time.Time
	// PollPages bounds how many pages of a hundred one poll reads (tests);
	// 0 is ten.
	PollPages int
}

// New returns the Paystack connector.
func New(o Options) *connector.Connector {
	m := connector.MustParse(manifest)
	m.OverrideBaseURL(o.BaseURL)
	base := strings.TrimRight(m.BaseURL, "/")
	c := &client{base: base, now: o.Now, pollPages: o.PollPages}
	if c.now == nil {
		c.now = time.Now
	}
	if c.pollPages < 1 {
		c.pollPages = 10
	}
	return &connector.Connector{Manifest: m, Actions: map[string]connector.Action{
		"check_balance":          connector.ActionFunc(c.checkBalance),
		"list_transactions":      connector.ActionFunc(c.listSince("/transaction", "success")),
		"list_banks":             connector.ActionFunc(c.listBanks),
		"resolve_account":        connector.ActionFunc(c.resolveAccount),
		"create_recipient":       connector.ActionFunc(c.createRecipient),
		"list_transfers":         connector.ActionFunc(c.listSince("/transfer", "")),
		"transfer":               connector.ActionFunc(c.transfer),
		"verify_transfer":        connector.ActionFunc(c.verifyTransfer),
		"verify_charge":          connector.ActionFunc(c.verifyCharge),
		"initialize_transaction": connector.ActionFunc(c.checkout),
		"pay_with_transfer":      connector.ActionFunc(c.payWithTransfer),
		"refund_transaction":     connector.ActionFunc(c.refund),
		"refund_status":          connector.ActionFunc(c.refundStatus),

		"create_dedicated_account": connector.ActionFunc(c.createDedicatedAccount),
		"list_payments":            connector.ActionFunc(c.listPayments),

		"list_settlements":             connector.ActionFunc(c.listSettlements),
		"list_settlement_transactions": connector.ActionFunc(c.listSettlementTransactions),
	}}
}

type client struct {
	base      string
	now       func() time.Time
	pollPages int
}

// envelope is Paystack's response wrapper.
type envelope struct {
	Status  bool           `json:"status"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data"`
}

func (c *client) do(ctx context.Context, req connector.Request, method, path string, body any, out any) error {
	key := req.Credentials["secret_key"]
	if key == "" {
		return fmt.Errorf("missing secret_key: %w", effects.ErrFatal)
	}
	return connector.DoJSON(ctx, req.HTTP, method, c.base+path, map[string]string{"Authorization": "Bearer " + key}, body, out)
}

func (c *client) checkBalance(ctx context.Context, req connector.Request) (connector.Response, error) {
	var env struct {
		Data []map[string]any `json:"data"`
	}
	if err := c.do(ctx, req, http.MethodGet, "/balance", nil, &env); err != nil {
		return connector.Response{}, err
	}
	balances := make([]any, len(env.Data))
	for i, b := range env.Data {
		balances[i] = map[string]any{"currency": b["currency"], "balance": b["balance"]}
	}
	return connector.Response{Output: map[string]any{"balances": balances}}, nil
}

// pollPerPage is the page size of a poll's listing; maxPollProbes bounds
// how often one poll halves its window looking for one it can read whole.
const (
	pollPerPage   = 100
	maxPollProbes = 16
)

// listSince lists a resource's records since input.from, every page, with
// Paystack's status filter when given. Where there are more than a poll
// may read (pollPages pages: an outage, a busy day), it lists the first
// part of the time instead, whole, and says in "through" how far that
// went, so the poller carries on from there: nothing is skipped. The
// part is found by halving the window (from..to), which relies only on
// Paystack's own from and to filter, not on the order of its list.
func (c *client) listSince(path, status string) func(context.Context, connector.Request) (connector.Response, error) {
	return func(ctx context.Context, req connector.Request) (connector.Response, error) {
		from, _ := req.Input["from"].(string)
		start, err := time.Parse(time.RFC3339, from)
		if err != nil {
			return connector.Response{}, fmt.Errorf("paystack: from must be a time (RFC 3339): %w", effects.ErrFatal)
		}
		q := url.Values{"from": {from}, "perPage": {fmt.Sprint(pollPerPage)}}
		if status != "" {
			q.Set("status", status)
		}
		data, whole, err := c.listWindow(ctx, req, path, q)
		if err != nil {
			return connector.Response{}, err
		}
		if whole {
			return connector.Response{Output: map[string]any{"data": data}}, nil
		}
		end := c.now().UTC()
		for probe := 0; probe < maxPollProbes; probe++ {
			end = start.Add(end.Sub(start) / 2).Truncate(time.Second)
			if !end.After(start) {
				break
			}
			q.Set("to", end.Format(time.RFC3339))
			data, whole, err = c.listWindow(ctx, req, path, q)
			if err != nil {
				return connector.Response{}, err
			}
			if whole {
				return connector.Response{Output: map[string]any{"data": data, "through": end.Format(time.RFC3339)}}, nil
			}
		}
		// Not skipped past: the poll fails, stays where it is and shows.
		return connector.Response{}, fmt.Errorf("paystack: more than %d records in the seconds after %s; the listing cannot be read whole: %w",
			c.pollPages*pollPerPage, from, effects.ErrFatal)
	}
}

// listWindow reads every page of one listing, up to pollPages; whole is
// false when there was more than that.
func (c *client) listWindow(ctx context.Context, req connector.Request, path string, q url.Values) (data []any, whole bool, err error) {
	data = []any{}
	for page := 1; page <= c.pollPages; page++ {
		q.Set("page", fmt.Sprint(page))
		var env struct {
			Data []map[string]any `json:"data"`
			Meta struct {
				PageCount int `json:"pageCount"`
			} `json:"meta"`
		}
		if err := c.do(ctx, req, http.MethodGet, path+"?"+q.Encode(), nil, &env); err != nil {
			return nil, false, err
		}
		if env.Meta.PageCount > c.pollPages {
			return nil, false, nil // too many: no need to read the rest
		}
		for _, d := range env.Data {
			data = append(data, d)
		}
		// The last page by Paystack's count, or, where it gives none, a
		// page that is not full.
		if (env.Meta.PageCount > 0 && page >= env.Meta.PageCount) || (env.Meta.PageCount == 0 && len(env.Data) < pollPerPage) {
			return data, true, nil
		}
	}
	return nil, false, nil
}

func transferOutput(d map[string]any) map[string]any {
	return map[string]any{
		"transfer_code": d["transfer_code"], "reference": d["reference"], "status": d["status"],
		"amount": d["amount"], "currency": d["currency"],
	}
}

// transfer sends money. The worker puts the derived idempotency key in
// "reference"; Paystack refuses or returns the existing transfer for a reused
// reference, and either way the result is the one transfer for that key.
func (c *client) transfer(ctx context.Context, req connector.Request) (connector.Response, error) {
	in := req.Input
	ref, _ := in["reference"].(string)
	if ref == "" {
		return connector.Response{}, fmt.Errorf("transfer needs a reference: %w", effects.ErrFatal)
	}
	body := map[string]any{
		"source": "balance", "amount": in["amount"], "recipient": in["recipient"], "reference": ref,
		"currency": orDefault(in["currency"], "NGN"),
	}
	if r, ok := in["reason"]; ok {
		body["reason"] = r
	}
	var env envelope
	err := c.do(ctx, req, http.MethodPost, "/transfer", body, &env)
	if err != nil && connector.StatusOf(err) == http.StatusBadRequest && strings.Contains(strings.ToLower(errBody(err)), "duplicate") {
		// The transfer already exists under this reference: report it.
		out, verr := c.lookupTransfer(ctx, req, ref)
		if errors.Is(verr, connector.ErrNotFound) {
			return connector.Response{}, fmt.Errorf("paystack refused reference %s as a duplicate and has no transfer under it: %w", ref, effects.ErrUnknownOutcome)
		}
		if verr != nil {
			return connector.Response{}, verr
		}
		return connector.Response{Output: out}, nil
	}
	if err != nil {
		return connector.Response{}, err
	}
	if !env.Status {
		return connector.Response{}, fmt.Errorf("paystack: %s: %w", env.Message, effects.ErrFatal)
	}
	return connector.Response{Output: transferOutput(env.Data)}, nil
}

// lookupTransfer reads a transfer by its reference; ErrNotFound when
// Paystack has none.
func (c *client) lookupTransfer(ctx context.Context, req connector.Request, ref string) (map[string]any, error) {
	var env envelope
	err := c.do(ctx, req, http.MethodGet, "/transfer/verify/"+url.PathEscape(ref), nil, &env)
	if isNotFound(err) {
		return nil, fmt.Errorf("paystack: no transfer with reference %s: %w", ref, connector.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	return transferOutput(env.Data), nil
}

// verifyTransfer is also the reconcile action for transfer. As a
// reconcile, a transfer Paystack does not have is ErrNotFound (send it
// again). As a step or a payout lookup it is an answer, status not_found,
// which get_payout reads as still pending with that reason: a lookup that
// finds nothing does not say the payout failed.
func (c *client) verifyTransfer(ctx context.Context, req connector.Request) (connector.Response, error) {
	ref, _ := req.Input["reference"].(string)
	out, err := c.lookupTransfer(ctx, req, ref)
	if errors.Is(err, connector.ErrNotFound) && !req.Reconciling {
		return connector.Response{Output: map[string]any{"reference": ref, "status": "not_found"}}, nil
	}
	if err != nil {
		return connector.Response{}, err
	}
	return connector.Response{Output: out}, nil
}

// checkout creates a checkout page under the request's reference
// (Paystack's /transaction/initialize).
func (c *client) checkout(ctx context.Context, req connector.Request) (connector.Response, error) {
	in := req.Input
	ref, _ := in["reference"].(string)
	if ref == "" {
		return connector.Response{}, fmt.Errorf("initialize_transaction needs a reference: %w", effects.ErrFatal)
	}
	body := map[string]any{"amount": in["amount"], "email": in["email"], "reference": ref, "currency": orDefault(in["currency"], "NGN")}
	for _, k := range []string{"callback_url", "metadata"} {
		if v, ok := in[k]; ok {
			body[k] = v
		}
	}
	var env envelope
	err := c.do(ctx, req, http.MethodPost, "/transaction/initialize", body, &env)
	if err != nil && connector.StatusOf(err) == http.StatusBadRequest && strings.Contains(strings.ToLower(errBody(err)), "duplicate") {
		// A resend after a lost answer: the checkout exists under this
		// reference. Read it back rather than fail.
		return c.existingCheckout(ctx, req, ref, paystackMessage(err))
	}
	if err != nil {
		return connector.Response{}, err
	}
	if !env.Status {
		return connector.Response{}, fmt.Errorf("paystack: %s: %w", env.Message, effects.ErrFatal)
	}
	out := map[string]any{"reference": ref}
	for _, k := range []string{"authorization_url", "access_code"} {
		if v, ok := env.Data[k].(string); ok {
			out[k] = v
		}
	}
	return connector.Response{Output: out}, nil
}

// existingCheckout reports the checkout already made under ref, read
// through the payment's verification. Its page address is given again
// only if Paystack's answer carries one (its documentation shows none):
// without it the step cannot hand the customer a page, and with the
// payment made under the reference it must not make another, so a person
// decides (a retry there makes a new checkout under a new key).
func (c *client) existingCheckout(ctx context.Context, req connector.Request, ref, refusal string) (connector.Response, error) {
	var env envelope
	err := c.do(ctx, req, http.MethodGet, "/transaction/verify/"+url.PathEscape(ref), nil, &env)
	if isNotFound(err) {
		return connector.Response{}, fmt.Errorf("paystack refused reference %s (%s) and has no payment under it: %w", ref, refusal, effects.ErrUnknownOutcome)
	}
	if err != nil {
		return connector.Response{}, err
	}
	out := map[string]any{"reference": ref}
	for _, k := range []string{"authorization_url", "access_code"} {
		if v, ok := env.Data[k].(string); ok && v != "" {
			out[k] = v
		}
	}
	if _, ok := out["authorization_url"]; !ok {
		return connector.Response{}, fmt.Errorf("paystack: a checkout already exists under reference %s (status %v), and Paystack does not give its page address again. If the customer never got the page, retry the step to make a new one: %w",
			ref, env.Data["status"], effects.ErrIndeterminate)
	}
	return connector.Response{Output: out}, nil
}

// Pay with Transfer keeps an account between 15 minutes and 8 hours
// (account_expires_at, docs: payments/payment-channels).
const (
	transferMinMinutes = 15
	transferMaxMinutes = 8 * 60
)

// payWithTransfer opens a one-time account for one payment: Paystack's
// Pay with Transfer (POST /charge with bank_transfer), which Paystack
// must have turned on for the business. A transfer of another amount, or
// after the account expires, is sent back by Paystack. A reference used
// before reads the waiting charge back (GET /charge/:reference), so a
// retry never opens a second account.
func (c *client) payWithTransfer(ctx context.Context, req connector.Request) (connector.Response, error) {
	in := req.Input
	ref, _ := in["reference"].(string)
	if ref == "" {
		return connector.Response{}, fmt.Errorf("pay_with_transfer needs a reference: %w", effects.ErrFatal)
	}
	minutes := transferMaxMinutes
	if m, ok := in["expires_minutes"].(float64); ok {
		minutes = int(m)
	} else if m, ok := in["expires_minutes"].(int); ok {
		minutes = m
	}
	minutes = min(max(minutes, transferMinMinutes), transferMaxMinutes)
	body := map[string]any{
		"amount": in["amount"], "email": in["email"], "reference": ref,
		"bank_transfer": map[string]any{"account_expires_at": c.now().UTC().Add(time.Duration(minutes) * time.Minute).Format(time.RFC3339)},
	}
	if v, ok := in["metadata"]; ok {
		body["metadata"] = v
	}
	var env envelope
	err := c.do(ctx, req, http.MethodPost, "/charge", body, &env)
	if err != nil && connector.StatusOf(err) == http.StatusBadRequest && strings.Contains(strings.ToLower(errBody(err)), "duplicate") {
		err = c.do(ctx, req, http.MethodGet, "/charge/"+url.PathEscape(ref), nil, &env)
	}
	if err != nil {
		if connector.StatusOf(err) >= 400 && connector.StatusOf(err) < 500 {
			return connector.Response{}, fmt.Errorf("paystack: %s (if Pay with Transfer is not on for this business, Paystack's support turns it on): %w", paystackMessage(err), err)
		}
		return connector.Response{}, err
	}
	if !env.Status {
		return connector.Response{}, fmt.Errorf("paystack: %s: %w", env.Message, effects.ErrFatal)
	}
	d := env.Data
	number, _ := d["account_number"].(string)
	if number == "" {
		return connector.Response{}, fmt.Errorf("paystack: the charge %s has no account number to show (status %v): %w", ref, d["status"], effects.ErrIndeterminate)
	}
	out := map[string]any{"reference": ref, "account_number": number, "amount": d["amount"], "status": d["status"]}
	if v, ok := d["account_name"].(string); ok {
		out["account_name"] = v
	}
	if b, ok := d["bank"].(map[string]any); ok {
		out["bank_name"] = b["name"]
	}
	if v, ok := d["account_expires_at"].(string); ok {
		out["expires_at"] = v
	}
	return connector.Response{Output: out}, nil
}

func (c *client) verifyCharge(ctx context.Context, req connector.Request) (connector.Response, error) {
	ref, _ := req.Input["reference"].(string)
	var env envelope
	err := c.do(ctx, req, http.MethodGet, "/transaction/verify/"+url.PathEscape(ref), nil, &env)
	if isNotFound(err) {
		return connector.Response{Output: map[string]any{"reference": ref, "status": "not_found"}}, nil
	}
	if err != nil {
		return connector.Response{}, err
	}
	d := env.Data
	return connector.Response{Output: map[string]any{"reference": d["reference"], "amount": d["amount"], "status": d["status"], "currency": d["currency"]}}, nil
}

// refund refunds a payment in full (Paystack's POST /refund, no amount),
// or, given amount (kobo), that much of it.
// Paystack refuses to refund a payment twice; that refusal is reported as
// the refund already made (status "already") or, where it says only that
// a refund is under way, as pending, so a retry never pays twice.
func (c *client) refund(ctx context.Context, req connector.Request) (connector.Response, error) {
	in := req.Input
	ref, _ := in["reference"].(string)
	if ref == "" {
		return connector.Response{}, fmt.Errorf("refund_transaction needs a reference: %w", effects.ErrFatal)
	}
	body := map[string]any{"transaction": ref}
	switch a := in["amount"].(type) {
	case int64:
		if a > 0 {
			body["amount"] = a
		}
	case int:
		if a > 0 {
			body["amount"] = a
		}
	case float64:
		if a > 0 {
			body["amount"] = int64(a)
		}
	}
	for _, k := range []string{"customer_note", "merchant_note"} {
		if v, ok := in[k].(string); ok && v != "" {
			body[k] = v
		}
	}
	var env envelope
	err := c.do(ctx, req, http.MethodPost, "/refund", body, &env)
	if _, part := body["amount"]; part && err != nil && connector.StatusOf(err) == http.StatusBadRequest {
		// A part refund refused is not one made: "a pending refund" means an
		// earlier refund of the payment is still on its way, not this one,
		// and "already refunded" that nothing is left to give. Either way no
		// money moved for it.
		return connector.Response{}, fmt.Errorf("paystack: %s: %w", paystackMessage(err), effects.ErrFatal)
	}
	if err != nil && connector.StatusOf(err) == http.StatusBadRequest && alreadyRefunded(errBody(err)) {
		// "already" only where Paystack says the refund is done; a refund
		// it refuses because one is under way is pending, not refunded.
		status := "pending"
		if refundDone(errBody(err)) {
			status = "already"
		}
		return connector.Response{Output: map[string]any{"reference": ref, "status": status}}, nil
	}
	if err != nil && connector.StatusOf(err) == http.StatusBadRequest {
		// Not enough balance, a payment not refundable: retrying will not help.
		return connector.Response{}, fmt.Errorf("paystack: %s: %w", paystackMessage(err), effects.ErrFatal)
	}
	if err != nil {
		return connector.Response{}, err
	}
	if !env.Status {
		return connector.Response{}, fmt.Errorf("paystack: %s: %w", env.Message, effects.ErrFatal)
	}
	out := map[string]any{"reference": ref, "status": env.Data["status"], "amount": env.Data["amount"]}
	if id, ok := env.Data["id"]; ok {
		out["refund_id"] = id
	}
	return connector.Response{Output: out}, nil
}

// refundStatus is refund_transaction's reconcile. It is given the step's
// own input, so reference is the payment's (refund_transaction has no
// key field of the engine's). A payment shown as reversed was refunded.
// One that is not may still have a refund on its way (a refund is
// pending, then processing, for days before the payment reads reversed),
// and the payment's status does not say: that is not "not found", which
// would send the refund again, but an outcome a person settles in
// Paystack. As an ordinary step, a payment not refunded is not found.
func (c *client) refundStatus(ctx context.Context, req connector.Request) (connector.Response, error) {
	ref, _ := req.Input["reference"].(string)
	if ref == "" {
		return connector.Response{}, fmt.Errorf("refund_status needs the payment's reference: %w", effects.ErrFatal)
	}
	var env envelope
	err := c.do(ctx, req, http.MethodGet, "/transaction/verify/"+url.PathEscape(ref), nil, &env)
	if err != nil {
		return connector.Response{}, err
	}
	st, _ := env.Data["status"].(string)
	if strings.Contains(st, "reversed") {
		return connector.Response{Output: map[string]any{"reference": ref, "status": st}}, nil
	}
	if req.Reconciling {
		return connector.Response{}, fmt.Errorf("paystack: payment %s is %q, not reversed; a refund of it may still be pending, which the payment does not show. Check its refunds in Paystack, then resolve the step: %w",
			ref, st, effects.ErrIndeterminate)
	}
	return connector.Response{}, connector.ErrNotFound
}

func alreadyRefunded(body string) bool {
	b := strings.ToLower(body)
	return strings.Contains(b, "fully reversed") || strings.Contains(b, "already been refunded") || strings.Contains(b, "pending refund") ||
		strings.Contains(b, "refund already")
}

// refundDone reports a refusal that says the payment has been refunded,
// not merely that a refund exists.
func refundDone(body string) bool {
	b := strings.ToLower(body)
	return strings.Contains(b, "fully reversed") || strings.Contains(b, "already been refunded")
}

// paystackMessage is the message of Paystack's error body.
func paystackMessage(err error) string {
	var e envelope
	if json.Unmarshal([]byte(errBody(err)), &e) == nil && e.Message != "" {
		return e.Message
	}
	return "refused"
}

func isNotFound(err error) bool {
	st := connector.StatusOf(err)
	return st == http.StatusNotFound || (st == http.StatusBadRequest && strings.Contains(strings.ToLower(errBody(err)), "not found"))
}

func errBody(err error) string {
	var he *connector.HTTPError
	if errors.As(err, &he) {
		return string(he.Body)
	}
	return ""
}

func orDefault(v any, d string) any {
	if s, ok := v.(string); ok && s != "" {
		return s
	}
	return d
}

// listBanks lists Nigerian banks by name and code (GET /bank).
func (c *client) listBanks(ctx context.Context, req connector.Request) (connector.Response, error) {
	var env struct {
		Data []struct {
			Name string `json:"name"`
			Code string `json:"code"`
		} `json:"data"`
	}
	if err := c.do(ctx, req, http.MethodGet, "/bank?country=nigeria&perPage=200", nil, &env); err != nil {
		return connector.Response{}, err
	}
	banks := make([]any, 0, len(env.Data))
	for _, b := range env.Data {
		banks = append(banks, map[string]any{"name": b.Name, "code": b.Code})
	}
	return connector.Response{Output: map[string]any{"banks": banks}}, nil
}

// createDedicatedAccount gives a customer a dedicated virtual account
// (docs-v2.paystack.com/docs/payments/dedicated-virtual-accounts/, the
// multi-step flow). Paystack knows a customer by email and documents no
// reference of ours on either call, so it first fetches the customer by
// email (GET /customer/:email_or_code): an account already there is
// answered, and only a customer Paystack does not know is created
// (POST /customer). Then POST /dedicated_account with the customer's
// code and the bank. What Paystack does with a second create for the same
// customer is not documented, so an unknown outcome parks (unsafe).
func (c *client) createDedicatedAccount(ctx context.Context, req connector.Request) (connector.Response, error) {
	in := req.Input
	email, _ := in["email"].(string)
	if strings.TrimSpace(email) == "" {
		return connector.Response{}, fmt.Errorf("paystack: a dedicated account needs the customer's email: %w", effects.ErrFatal)
	}
	var cust envelope
	err := c.do(ctx, req, http.MethodGet, "/customer/"+url.PathEscape(email), nil, &cust)
	switch {
	case isNotFound(err):
		body := map[string]any{"email": email}
		for _, k := range []string{"first_name", "last_name", "phone"} {
			if v, ok := in[k].(string); ok && v != "" {
				body[k] = v
			}
		}
		if err := c.do(ctx, req, http.MethodPost, "/customer", body, &cust); err != nil {
			return connector.Response{}, err
		}
	case err != nil:
		return connector.Response{}, err
	default:
		if out, ok := dedicatedOutput(cust.Data["dedicated_account"], cust.Data); ok {
			return connector.Response{Output: out}, nil
		}
	}
	code, _ := cust.Data["customer_code"].(string)
	if code == "" {
		return connector.Response{}, fmt.Errorf("paystack: the customer %s has no customer code: %w", email, effects.ErrIndeterminate)
	}
	bank, err := c.dedicatedBank(ctx, req)
	if err != nil {
		return connector.Response{}, err
	}
	body := map[string]any{"customer": code, "preferred_bank": bank}
	for _, k := range []string{"first_name", "last_name", "phone"} {
		if v, ok := in[k].(string); ok && v != "" {
			body[k] = v
		}
	}
	var env envelope
	if err := c.do(ctx, req, http.MethodPost, "/dedicated_account", body, &env); err != nil {
		if st := connector.StatusOf(err); st >= 400 && st < 500 {
			return connector.Response{}, fmt.Errorf("paystack: %s (dedicated accounts are for registered Nigerian businesses that have gone live; some kinds of business must validate the customer first): %w", paystackMessage(err), err)
		}
		return connector.Response{}, err
	}
	out, ok := dedicatedOutput(env.Data, map[string]any{"customer_code": code})
	if !ok {
		return connector.Response{}, fmt.Errorf("paystack: the dedicated account for %s has no number yet: %w", code, effects.ErrIndeterminate)
	}
	return connector.Response{Output: out}, nil
}

// dedicatedOutput reads a dedicated account (as Create Dedicated Virtual
// Account answers it, or as Fetch Customer carries it) with its customer.
func dedicatedOutput(v any, customer map[string]any) (map[string]any, bool) {
	d, _ := v.(map[string]any)
	number, _ := d["account_number"].(string)
	if number == "" {
		return nil, false
	}
	if c, ok := d["customer"].(map[string]any); ok {
		customer = c
	}
	out := map[string]any{"account_number": number, "customer_code": customer["customer_code"]}
	if n, ok := d["account_name"].(string); ok && n != "" {
		out["account_name"] = n
	}
	if b, ok := d["bank"].(map[string]any); ok {
		out["bank_name"] = b["name"]
	} else if p, ok := d["provider"].(map[string]any); ok {
		out["bank_name"] = p["bank_name"]
	}
	if id, ok := d["id"]; ok {
		out["id"] = fmt.Sprint(id)
	}
	return out, true
}

// dedicatedBank is the bank a new dedicated account is opened at: the
// connection's choice, Paystack's test bank with a test key, or else the
// first provider Paystack lists (GET /dedicated_account/available_providers).
func (c *client) dedicatedBank(ctx context.Context, req connector.Request) (string, error) {
	if b := strings.TrimSpace(req.Credentials["dedicated_account_bank"]); b != "" {
		return b, nil
	}
	if strings.HasPrefix(req.Credentials["secret_key"], "sk_test_") {
		return "test-bank", nil
	}
	var env struct {
		Data []struct {
			Slug string `json:"provider_slug"`
		} `json:"data"`
	}
	if err := c.do(ctx, req, http.MethodGet, "/dedicated_account/available_providers", nil, &env); err != nil {
		return "", err
	}
	if len(env.Data) == 0 || env.Data[0].Slug == "" {
		return "", fmt.Errorf("paystack lists no bank for dedicated accounts on this business; Paystack's support turns them on: %w", effects.ErrFatal)
	}
	return env.Data[0].Slug, nil
}

// maxPaymentPages bounds one listing of payments: 2,000 at 100 a page.
const maxPaymentPages = 20

// listPayments lists successful payments in a window, every page
// (GET /transaction with from, to, status=success, 100 a page).
func (c *client) listPayments(ctx context.Context, req connector.Request) (connector.Response, error) {
	q, err := windowQuery(req, "list_payments")
	if err != nil {
		return connector.Response{}, err
	}
	q.Set("status", "success")
	return c.listAll(ctx, req, "/transaction", q)
}

// listSettlements lists what Paystack paid to the business's bank in a
// window (GET /settlement). subaccount=none leaves out the shares of
// payments paid to others' subaccounts, which never reach this business.
func (c *client) listSettlements(ctx context.Context, req connector.Request) (connector.Response, error) {
	q, err := windowQuery(req, "list_settlements")
	if err != nil {
		return connector.Response{}, err
	}
	q.Set("subaccount", "none")
	return c.listAll(ctx, req, "/settlement", q)
}

// settlementID is a settlement's id: a number.
var settlementID = regexp.MustCompile(`^[0-9]{1,20}$`)

// listSettlementTransactions lists the payments in one settlement. The
// path is /transactions in Paystack's reference and /transaction in its
// own SDK (1.2.2), so the second is asked where the first is not found.
func (c *client) listSettlementTransactions(ctx context.Context, req connector.Request) (connector.Response, error) {
	id, _ := req.Input["id"].(string)
	if !settlementID.MatchString(id) {
		return connector.Response{}, fmt.Errorf("paystack: a settlement's id is a number: %w", effects.ErrFatal)
	}
	res, err := c.listAll(ctx, req, "/settlement/"+id+"/transactions", url.Values{})
	if isNotFound(err) {
		return c.listAll(ctx, req, "/settlement/"+id+"/transaction", url.Values{})
	}
	return res, err
}

// windowQuery is the from and to of a listing's input, from required.
func windowQuery(req connector.Request, action string) (url.Values, error) {
	q := url.Values{}
	for _, k := range []string{"from", "to"} {
		v, _ := req.Input[k].(string)
		if v == "" {
			continue
		}
		if _, err := time.Parse(time.RFC3339, v); err != nil {
			return nil, fmt.Errorf("paystack: %s must be a time (RFC 3339): %w", k, effects.ErrFatal)
		}
		q.Set(k, v)
	}
	if q.Get("from") == "" {
		return nil, fmt.Errorf("paystack: %s needs from: %w", action, effects.ErrFatal)
	}
	return q, nil
}

// listAll reads every page of a listing, 100 a page, up to
// maxPaymentPages; truncated says there was more.
func (c *client) listAll(ctx context.Context, req connector.Request, path string, q url.Values) (connector.Response, error) {
	const per = 100
	q.Set("perPage", fmt.Sprint(per))
	data := []any{}
	for page := 1; page <= maxPaymentPages; page++ {
		q.Set("page", fmt.Sprint(page))
		var env struct {
			Data []map[string]any `json:"data"`
			Meta struct {
				PageCount int `json:"pageCount"`
			} `json:"meta"`
		}
		if err := c.do(ctx, req, http.MethodGet, path+"?"+q.Encode(), nil, &env); err != nil {
			return connector.Response{}, err
		}
		for _, d := range env.Data {
			data = append(data, d)
		}
		// The last page by Paystack's count or, where it gives none, a
		// page that is not full.
		if len(env.Data) == 0 || (env.Meta.PageCount > 0 && page >= env.Meta.PageCount) || (env.Meta.PageCount == 0 && len(env.Data) < per) {
			return connector.Response{Output: map[string]any{"data": data, "truncated": false}}, nil
		}
	}
	return connector.Response{Output: map[string]any{"data": data, "truncated": true}}, nil
}

var accountNumber = regexp.MustCompile(`^\d{10}$`)

// resolveAccount reads the name on an account (GET /bank/resolve).
func (c *client) resolveAccount(ctx context.Context, req connector.Request) (connector.Response, error) {
	acct, _ := req.Input["account_number"].(string)
	bank, _ := req.Input["bank_code"].(string)
	if !accountNumber.MatchString(acct) || bank == "" {
		return connector.Response{}, fmt.Errorf("paystack: an account number is 10 digits, with its bank: %w", effects.ErrFatal)
	}
	var env struct {
		Data struct {
			AccountName   string `json:"account_name"`
			AccountNumber string `json:"account_number"`
		} `json:"data"`
	}
	if err := c.do(ctx, req, http.MethodGet, "/bank/resolve?account_number="+url.QueryEscape(acct)+"&bank_code="+url.QueryEscape(bank), nil, &env); err != nil {
		return connector.Response{}, err
	}
	return connector.Response{Output: map[string]any{"account_name": env.Data.AccountName, "account_number": env.Data.AccountNumber}}, nil
}

// createRecipient saves a NUBAN transfer recipient (POST /transferrecipient);
// Paystack answers the existing recipient for an account saved before.
func (c *client) createRecipient(ctx context.Context, req connector.Request) (connector.Response, error) {
	acct, _ := req.Input["account_number"].(string)
	bank, _ := req.Input["bank_code"].(string)
	name, _ := req.Input["name"].(string)
	acct = strings.TrimSpace(acct)
	if bank == "" {
		// A bank by its name, as a staff sheet has it.
		bankName, _ := req.Input["bank"].(string)
		code, err := c.bankCode(ctx, req, bankName)
		if err != nil {
			return connector.Response{}, err
		}
		bank = code
	}
	if !accountNumber.MatchString(acct) || bank == "" || strings.TrimSpace(name) == "" {
		return connector.Response{}, fmt.Errorf("paystack: a recipient needs a 10-digit account number, its bank and its name: %w", effects.ErrFatal)
	}
	var env struct {
		Data struct {
			RecipientCode string `json:"recipient_code"`
			Name          string `json:"name"`
		} `json:"data"`
	}
	body := map[string]any{"type": "nuban", "name": name, "account_number": acct, "bank_code": bank, "currency": "NGN"}
	if err := c.do(ctx, req, http.MethodPost, "/transferrecipient", body, &env); err != nil {
		return connector.Response{}, err
	}
	return connector.Response{Output: map[string]any{"recipient_code": env.Data.RecipientCode, "name": env.Data.Name}}, nil
}

// bankCode finds a bank's code by the name people write: the same name,
// or the only bank whose name starts with or contains it ("GTBank",
// "first bank", "opay").
func (c *client) bankCode(ctx context.Context, req connector.Request, name string) (string, error) {
	want := BankKey(name)
	if want == "" {
		return "", fmt.Errorf("paystack: a recipient needs its bank: %w", effects.ErrFatal)
	}
	resp, err := c.listBanks(ctx, req)
	if err != nil {
		return "", err
	}
	banks, _ := resp.Output.(map[string]any)["banks"].([]any)
	var prefix, contains []string
	for _, b := range banks {
		m, _ := b.(map[string]any)
		n, _ := m["name"].(string)
		code, _ := m["code"].(string)
		k := BankKey(n)
		switch {
		case k == want:
			return code, nil
		case strings.HasPrefix(k, want):
			prefix = append(prefix, code)
		case strings.Contains(k, want):
			contains = append(contains, code)
		}
	}
	if len(prefix) == 1 {
		return prefix[0], nil
	}
	if len(prefix) == 0 && len(contains) == 1 {
		return contains[0], nil
	}
	return "", fmt.Errorf("paystack: no single bank is called %q; write its full name: %w", name, effects.ErrFatal)
}

var bankAliases = map[string]string{"gtbank": "guaranty trust", "gtb": "guaranty trust", "uba": "united for africa", "fcmb": "first city monument",
	"firstbank": "first", "stanbic": "stanbic ibtc", "fidelity": "fidelity", "zenith": "zenith", "access": "access", "opay": "opay", "palmpay": "palmpay",
	"kuda": "kuda", "moniepoint": "moniepoint", "wema": "wema", "sterling": "sterling", "union": "union", "polaris": "polaris", "ecobank": "ecobank"}

var bankNoise = regexp.MustCompile(`\b(bank|plc|limited|ltd|nigeria|of|mfb|microfinance)\b|[^a-z0-9 ]`)

// BankKey is a bank's name for matching: lower case, without "bank",
// "plc" and the like, with the common short names spelt out.
func BankKey(name string) string {
	k := strings.ToLower(strings.TrimSpace(name))
	if a, ok := bankAliases[strings.ReplaceAll(strings.ReplaceAll(k, " ", ""), "bank", "")]; ok {
		return a
	}
	if a, ok := bankAliases[strings.ReplaceAll(k, " ", "")]; ok {
		return a
	}
	k = bankNoise.ReplaceAllString(k, " ")
	return strings.Join(strings.Fields(k), " ")
}
