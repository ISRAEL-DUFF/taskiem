package iswallet

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"slices"

	"github.com/israel-duff/taskiem/connectors/internal/money"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/effects"
)

// Bills: airtime, data, electricity and TV paid from a wallet
// (docs/spec/bills-airtime.md §4). iswallet's bills service is not in its
// published API yet: these calls follow the interface Taskiem asked iswallet
// for, built against the stand-in (iswallettest), and are to be checked
// against iswallet's own once it ships (docs/integrations/iswallet.md).
//
// A payment is a write under the step's Idempotency-Key, as every iswallet
// write is: one payment per key, the same key with another body refused
// (DUPLICATE_REFERENCE), and past the replay window the key is looked up
// (GET /v1/requests/{key}) before it is ever sent again.

// BillKind is the kind iswallet records a bill payment's key under
// (GET /v1/requests/{key}).
const BillKind = "bill_payment"

// billRefusals are the refusals of a bill payment after which no money
// left the wallet: the payment answers failed with why, in words, rather
// than failing the step (docs/spec/bills-airtime.md §4).
var billRefusals = map[string]string{
	"INVALID_CUSTOMER":    "The biller does not know that number.",
	"BILLER_UNAVAILABLE":  "The biller is not selling just now. Nothing was taken: try again later.",
	"PRODUCT_UNAVAILABLE": "That plan is not sold just now.",
	"AMOUNT_OUT_OF_RANGE": "The biller does not sell that amount.",
	"INSUFFICIENT_FUNDS":  "There is not enough money in the wallet.",
	"LIMIT_EXCEEDED":      "The wallet's limit for today is reached.",
}

// BillRefusal says in words why a bill payment was refused; "" for a code
// that is not a refusal of the payment.
func BillRefusal(code string) string { return billRefusals[code] }

// billerFields are the fields of a biller, as list_billers answers them.
var billerFields = []string{"id", "name", "short_name", "category", "customer_field", "meter_types", "min_amount_kobo", "max_amount_kobo", "fixed_price"}

// productFields are the fields of a data plan or a bouquet, as
// list_bill_products answers them.
var productFields = []string{"code", "name", "amount_kobo", "validity_days"}

// readable is each item with only fields, leaving out those that have no
// key (id, code) or no name once picked: one that cannot be read is never
// offered blank. iswallet has not published its bills API, so an answer in
// another shape leaves the list empty; the first item left out is logged
// by its field names only (its values may hold anything), so the shape can
// be seen and the connector fixed (docs/integrations/iswallet.md, Bills).
func readable(req connector.Request, action string, items []map[string]any, key string, fields []string) []any {
	list := make([]any, 0, len(items))
	var first map[string]any
	left := 0
	for _, it := range items {
		p := pick(it, fields...)
		if k, _ := p[key].(string); k == "" || !hasName(p) {
			if first == nil {
				first = it
			}
			left++
			continue
		}
		list = append(list, p)
	}
	if left > 0 {
		log := req.Logger
		if log == nil {
			log = slog.Default()
		}
		log.Warn("iswallet: bills answer not readable, items left out", "action", action, "left_out", left, "of", len(items),
			"fields", slices.Sorted(maps.Keys(first)))
	}
	return list
}

// hasName is whether a picked item has a name in words.
func hasName(p map[string]any) bool {
	n, _ := p["name"].(string)
	return n != ""
}

func (c *client) listBillers(ctx context.Context, req connector.Request) (connector.Response, error) {
	cat := str(req.Input, "category")
	if !slices.Contains([]string{"airtime", "data", "electricity", "tv"}, cat) {
		return connector.Response{}, fmt.Errorf("iswallet: a biller's category is airtime, data, electricity or tv, not %q: %w", cat, effects.ErrFatal)
	}
	var r struct {
		Billers []map[string]any `json:"billers"`
	}
	if err := c.do(ctx, req, http.MethodGet, "/v1/bills/billers?"+url.Values{"category": {cat}}.Encode(), nil, &r); err != nil {
		return connector.Response{}, err
	}
	list := readable(req, "list_billers", r.Billers, "id", billerFields)
	return connector.Response{Output: map[string]any{"billers": list}}, nil
}

func (c *client) listBillProducts(ctx context.Context, req connector.Request) (connector.Response, error) {
	id := str(req.Input, "biller_id")
	if id == "" {
		return connector.Response{}, fmt.Errorf("iswallet: list_bill_products needs a biller_id: %w", effects.ErrFatal)
	}
	var r struct {
		Products []map[string]any `json:"products"`
	}
	if err := c.do(ctx, req, http.MethodGet, "/v1/bills/billers/"+url.PathEscape(id)+"/products", nil, &r); err != nil {
		return connector.Response{}, err
	}
	list := readable(req, "list_bill_products", r.Products, "code", productFields)
	return connector.Response{Output: map[string]any{"products": list}}, nil
}

// validateBill checks a customer (POST /v1/bills/validate). A number the
// biller does not know (INVALID_CUSTOMER) answers valid false, not an
// error: it is the answer the caller asked for.
func (c *client) validateBill(ctx context.Context, req connector.Request) (connector.Response, error) {
	in := req.Input
	body := map[string]any{"biller_id": in["biller_id"], "customer": in["customer"]}
	for _, k := range []string{"meter_type", "product_code"} {
		if v := str(in, k); v != "" {
			body[k] = v
		}
	}
	var r map[string]any
	err := c.do(ctx, req, http.MethodPost, "/v1/bills/validate", body, &r)
	switch code := ErrorCode(err); code {
	case "INVALID_CUSTOMER":
		return connector.Response{Output: map[string]any{"valid": false}}, nil
	case "BILLER_UNAVAILABLE":
		// Not selling now: the purchase ends here, nothing taken, rather
		// than waiting on retries (bought again with Try again).
		return connector.Response{}, fmt.Errorf("%s (%s): %w", BillRefusal(code), err.Error(), effects.ErrFatal)
	}
	if err != nil {
		return connector.Response{}, err
	}
	out := pick(r, "valid", "customer_name", "address", "current_product", "min_amount_kobo", "outstanding_kobo")
	if _, ok := out["valid"].(bool); !ok {
		out["valid"] = false
	}
	return connector.Response{Output: out}, nil
}

// billOut is a bill payment as the actions answer it.
func billOut(r map[string]any) map[string]any {
	out := pick(r, "id", "reference", "wallet_id", "status", "fee_kobo", "amount_kobo", "token", "units", "failure_code", "reversed", "completed_at")
	if code, _ := r["failure_code"].(string); code != "" {
		out["reason"] = code
		if w := BillRefusal(code); w != "" {
			out["reason"] = w
		}
	}
	if rev, _ := r["reversed"].(bool); rev || r["status"] == "reversed" {
		out["status"], out["reversed"] = "reversed", true
	}
	return out
}

// payBill pays a bill from a wallet (POST /v1/bills/payments). A refusal
// after which no money left the wallet (billRefusals) answers status
// failed, with why; any other failure is the engine's to retry or settle.
func (c *client) payBill(ctx context.Context, req connector.Request) (connector.Response, error) {
	in := req.Input
	wallet := str(in, "wallet_id")
	if err := allowWallet(req, "wallet_id", wallet); err != nil {
		return connector.Response{}, err
	}
	if req.IdempotencyKey == "" {
		return connector.Response{}, fmt.Errorf("iswallet: pay_bill needs the engine's key: %w", effects.ErrFatal)
	}
	amount, err := money.Minor(in["amount_kobo"])
	if err != nil || amount < 1 {
		return connector.Response{}, fmt.Errorf("iswallet: amount_kobo must be kobo, at least 1, got %v: %w", in["amount_kobo"], effects.ErrFatal)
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
		return connector.Response{Output: billOut(r)}, nil
	}
	body := map[string]any{"wallet_id": wallet, "biller_id": in["biller_id"], "customer": in["customer"], "amount_kobo": amount, "reference": req.IdempotencyKey}
	for _, k := range []string{"product_code", "meter_type"} {
		if v := str(in, k); v != "" {
			body[k] = v
		}
	}
	var r map[string]any
	id, err := c.doID(ctx, req, http.MethodPost, "/v1/bills/payments", body, &r)
	if code := ErrorCode(err); BillRefusal(code) != "" {
		// Refused before any money moved: a failed payment, said so.
		return connector.Response{Output: map[string]any{"status": "failed", "reason": BillRefusal(code), "failure_code": code, "request_id": id}}, nil
	}
	if err != nil {
		return connector.Response{}, err
	}
	if s, _ := r["id"].(string); s == "" {
		return connector.Response{}, fmt.Errorf("iswallet: the bill payment came back without its id (request %s): %w", id, effects.ErrIndeterminate)
	}
	out := billOut(r)
	out["request_id"] = id
	return connector.Response{Output: out}, nil
}

// getBillPayment reads a bill payment now (GET /v1/bills/payments/{id}):
// one debited from a wallet outside the allow-list is not this
// connection's to read.
func (c *client) getBillPayment(ctx context.Context, req connector.Request) (connector.Response, error) {
	if err := allowWallet(req, "wallet_id", ""); errors.Is(err, ErrAllowListMissing) {
		return connector.Response{}, err
	}
	id := str(req.Input, "id")
	var r map[string]any
	if err := c.do(ctx, req, http.MethodGet, "/v1/bills/payments/"+url.PathEscape(id), nil, &r); err != nil {
		return connector.Response{}, err
	}
	if list := connector.ListValues(req.Credentials["wallet_ids"]); len(list) > 0 {
		// An answer that names no wallet is withheld too.
		if w, _ := r["wallet_id"].(string); !slices.Contains(list, w) {
			return connector.Response{}, fmt.Errorf("iswallet %w: bill payment %s was paid from wallet %q, which is not one of this connection's wallet_ids; its details are withheld: %w",
				ErrWalletNotAllowed, id, w, effects.ErrFatal)
		}
	}
	return connector.Response{Output: billOut(r)}, nil
}
