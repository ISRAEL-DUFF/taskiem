package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	payconn "github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/templates"
)

// Buying airtime, data, electricity and TV (docs/spec/bills-airtime.md §5).
// A purchase is a payment of kind bill: prepared here (the biller and the
// product found, the phone, meter or smartcard checked with the biller), a
// card, confirmed with a PIN, fingerprint or passkey as any payment is,
// held to the payer's limits and the owner's OK over them, and paid by the
// business's managed buy-bill workflow (pay_bill under the payment's own
// key, payment:<id>), which waits for the biller and records how it ended
// (payments@1 finish), with a prepaid meter's token. The money log keeps
// it under its purpose: airtime (airtime and data), utilities
// (electricity), subscriptions (TV).
//
// On the payment the biller stands where a bank does (bank_name its name,
// bank_code its id), the customer number is the sealed account with its
// last four digits, and the name the biller found is the account's name;
// payment_bills keeps the rest beside it.

const (
	buyBillTemplate = "buy-bill"
	// billShape is the buy-bill workflow's version a business's is made
	// from: one made from an older one is made again.
	billShape = 1
)

// billCategories are what is bought.
var billCategories = []string{"airtime", "data", "electricity", "tv"}

// billPurpose is a category's purpose, as the money log keeps it.
var billPurpose = map[string]string{"airtime": "airtime", "data": "airtime", "electricity": "utilities", "tv": "subscriptions"}

// billNeed is what a category takes from a Smarto.
var billNeed = map[string]string{"airtime": saved.NeedPhone, "data": saved.NeedPhone, "electricity": saved.NeedElectricity, "tv": saved.NeedTV}

// billBuyRoutes are the bills' routes: the Pay sheet's lists, a customer
// checked, and a purchase prepared (confirmed as any payment is).
func (s *Server) billBuyRoutes(r chi.Router) {
	pay := s.need(PermMoneyPay)
	r.With(pay).Get("/bills/billers", s.listBillBillers)
	r.With(pay).Get("/bills/billers/{id}/products", s.listBillProducts)
	r.With(pay).Post("/bills/validate", s.validateBillCustomer)
	r.With(pay, s.tenantWide).Post("/bills/purchases", s.createBillPurchase)
}

// paymentBill is a purchase's bill, as the payment shows it.
type paymentBill struct {
	Category      string  `json:"category"`
	BillerID      string  `json:"biller_id"`
	Biller        string  `json:"biller"`
	CustomerField string  `json:"customer_field"`
	ProductCode   *string `json:"product_code"`
	Product       *string `json:"product"`
	MeterType     *string `json:"meter_type"`
	NetworkGuess  *string `json:"network_guess"`
	Units         *string `json:"units"`
	HasToken      bool    `json:"has_token"`
	// Customer is the phone, meter or smartcard, masked (as the payment's
	// account); CustomerName the name the biller found on it.
	Customer     string  `json:"customer"`
	CustomerName *string `json:"customer_name"`
	// Address is a meter's, and Token a prepaid meter's once paid: opened
	// for who may see the payment when one is read alone.
	Address *string `json:"address,omitempty"`
	Token   *string `json:"token,omitempty"`
}

// billCol is a payment's bill, as paymentCols reads it (no sealed field).
const billCol = `(SELECT jsonb_build_object('category', b.category, 'biller_id', b.biller_id, 'biller', b.biller_name, 'customer_field', b.customer_field,
	'product_code', b.product_code, 'product', b.product_name, 'meter_type', b.meter_type, 'network_guess', b.network_guess, 'units', b.units,
	'has_token', b.token_sealed IS NOT NULL) FROM payment_bills b WHERE b.payment_id = payments.id)`

// billRail is the payments account bills are bought from: the first that
// sells them (pay_bill) and checks customers, in the order names are
// checked (the Taskiem wallet first); nil when the business has none.
func (s *Server) billRail(ctx context.Context, tenant uuid.UUID) (*invoicing.Rail, error) {
	rails := s.accountRails()
	if rails == nil {
		return nil, nil
	}
	list, err := rails.Capable(ctx, tenant, "pay_bill")
	if err != nil {
		return nil, err
	}
	list = slices.DeleteFunc(list, func(rl invoicing.Rail) bool { return !rl.Maps("validate_bill_customer") || !rl.Maps("list_billers") })
	if len(list) == 0 {
		return nil, nil
	}
	slices.SortStableFunc(list, func(a, b invoicing.Rail) int { return railRank(a) - railRank(b) })
	return &list[0], nil
}

var errNoBillRail = refusePay(http.StatusConflict, "no_provider", "Buying airtime, data, electricity and TV needs a payments account that sells them, such as your Taskiem wallet: turn on Receive money with Taskiem first.")

// billCall does a capability with the bills' payments account; a failure
// to reach it is said, not a 500.
func (s *Server) billCall(ctx context.Context, tenant uuid.UUID, rl invoicing.Rail, capability string, in map[string]any) (map[string]any, error) {
	out, err := s.accountRails().Call(ctx, tenant, rl, capability, in, effects.KeyInput{})
	if err != nil {
		s.Logger.Warn("bills: asking the payments account", "tenant", tenant, "capability", capability, "err", err)
		return nil, refusePay(http.StatusBadGateway, "provider_unavailable", railTitle(rl)+" did not answer just now: try again in a moment.")
	}
	return out, nil
}

// biller is one biller, as list_billers answers it.
type biller struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	ShortName     string   `json:"short_name"`
	Category      string   `json:"category"`
	CustomerField string   `json:"customer_field"`
	MeterTypes    []string `json:"meter_types"`
	MinKobo       int64    `json:"min_amount_kobo"`
	MaxKobo       int64    `json:"max_amount_kobo"`
	FixedPrice    bool     `json:"fixed_price"`
	// Prefixes are an airtime or data biller's network's phone prefixes
	// ("0803"), filled by the server from its own table, never the
	// provider's: the app picks a number's network by them.
	Prefixes []string `json:"prefixes,omitempty"`
}

// short is the biller as people call it.
func (b biller) short() string {
	if b.ShortName != "" {
		return b.ShortName
	}
	return b.Name
}

// billProduct is a data plan or a bouquet.
type billProduct struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	AmountKobo   int64  `json:"amount_kobo"`
	ValidityDays int    `json:"validity_days,omitempty"`
}

// decodeInto reads a capability's answer into v.
func decodeInto(in any, v any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func (s *Server) billBillers(ctx context.Context, tenant uuid.UUID, rl invoicing.Rail, category string) ([]biller, error) {
	out, err := s.billCall(ctx, tenant, rl, "list_billers", map[string]any{"category": category})
	if err != nil {
		return nil, err
	}
	var list []biller
	if err := decodeInto(out["billers"], &list); err != nil {
		return nil, err
	}
	list = slices.DeleteFunc(list, func(b biller) bool { return !b.sells() })
	for i := range list {
		list[i].Prefixes = nil
		if category == "airtime" || category == "data" {
			list[i].Prefixes = saved.NetworkPrefixes(list[i].short())
			if list[i].Prefixes == nil {
				list[i].Prefixes = saved.NetworkPrefixes(list[i].Name)
			}
		}
	}
	return list, nil
}

// sells is whether something can be bought from b: a biller with neither
// a minimum nor a maximum that sells no fixed-price plan has no amount to
// offer (an answer read wrong, docs/integrations/iswallet.md, Bills), so
// it is not offered at all.
func (b biller) sells() bool {
	return b.ID != "" && b.Name != "" && (b.FixedPrice || b.MinKobo > 0 || b.MaxKobo > 0)
}

func (s *Server) billProducts(ctx context.Context, tenant uuid.UUID, rl invoicing.Rail, id string) ([]billProduct, error) {
	out, err := s.billCall(ctx, tenant, rl, "list_bill_products", map[string]any{"biller_id": id})
	if err != nil {
		return nil, err
	}
	var list []billProduct
	if err := decodeInto(out["products"], &list); err != nil {
		return nil, err
	}
	return list, nil
}

// billFunding is the wallet bills are paid from on rl: the business's own
// Taskiem wallet (payments' payFunding).
func (s *Server) billFunding(ctx context.Context, tenant uuid.UUID, rl invoicing.Rail) (string, error) {
	return s.payFunding(ctx, tenant, rl)
}

// listBillBillers is GET /v1/bills/billers?category=: who sells airtime,
// data, electricity or TV, for the Pay sheet.
func (s *Server) listBillBillers(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	cat := r.URL.Query().Get("category")
	if !slices.Contains(billCategories, cat) {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "category", "Say what is bought: airtime, data, electricity or tv."))
		return
	}
	rl, err := s.billRail(r.Context(), p.TenantID)
	if err == nil && rl == nil {
		err = errNoBillRail
	}
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	list, err := s.billBillers(r.Context(), p.TenantID, *rl, cat)
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	if list == nil {
		list = []biller{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"billers": list})
}

// listBillProducts is GET /v1/bills/billers/{id}/products: a network's
// data plans, a TV provider's bouquets.
func (s *Server) listBillProducts(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	rl, err := s.billRail(r.Context(), p.TenantID)
	if err == nil && rl == nil {
		err = errNoBillRail
	}
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	list, err := s.billProducts(r.Context(), p.TenantID, *rl, chi.URLParam(r, "id"))
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	if list == nil {
		list = []billProduct{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"products": list})
}

// billCheck is a customer as the biller knows them.
type billCheck struct {
	Valid          bool   `json:"valid"`
	CustomerName   string `json:"customer_name,omitempty"`
	Address        string `json:"address,omitempty"`
	CurrentProduct string `json:"current_product,omitempty"`
	MinKobo        int64  `json:"min_amount_kobo,omitempty"`
	OutstandingKob int64  `json:"outstanding_kobo,omitempty"`
	MeterType      string `json:"meter_type,omitempty"`
}

// checkBillCustomer asks the biller about a customer; for a meter whose
// type was not said, prepaid first, then postpaid.
func (s *Server) checkBillCustomer(ctx context.Context, tenant uuid.UUID, rl invoicing.Rail, b biller, customer, meterType, product string) (billCheck, error) {
	types := []string{meterType}
	if b.Category == "electricity" && meterType == "" {
		types = []string{"prepaid", "postpaid"}
		if len(b.MeterTypes) > 0 {
			types = b.MeterTypes
		}
	}
	var c billCheck
	for _, mt := range types {
		in := map[string]any{"biller_id": b.ID, "customer": customer}
		if mt != "" {
			in["meter_type"] = mt
		}
		if product != "" {
			in["product_code"] = product
		}
		out, err := s.billCall(ctx, tenant, rl, "validate_bill_customer", in)
		if err != nil {
			return c, err
		}
		c = billCheck{}
		if err := decodeInto(out, &c); err != nil {
			return c, err
		}
		if c.Valid {
			c.MeterType = mt
			return c, nil
		}
	}
	return c, nil
}

// validateBillCustomer is POST /v1/bills/validate: the name (and a meter's
// address) the biller has on a phone, meter or smartcard, before buying.
func (s *Server) validateBillCustomer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		BillerID    string `json:"biller_id"`
		Customer    string `json:"customer"`
		MeterType   string `json:"meter_type"`
		ProductCode string `json:"product_code"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	rl, err := s.billRail(r.Context(), p.TenantID)
	if err == nil && rl == nil {
		err = errNoBillRail
	}
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	number, ok := billNumber(in.Customer)
	if !ok || in.BillerID == "" || in.MeterType != "" && in.MeterType != "prepaid" && in.MeterType != "postpaid" {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "customer", "Say the biller and the phone, meter or smartcard number."))
		return
	}
	// The biller's category says whether a meter's type is tried.
	b := biller{ID: in.BillerID}
	if in.MeterType == "" {
		for _, cat := range []string{"electricity"} {
			list, err := s.billBillers(r.Context(), p.TenantID, *rl, cat)
			if err != nil {
				s.payFail(w, r, err)
				return
			}
			for _, x := range list {
				if x.ID == in.BillerID {
					b = x
				}
			}
		}
	}
	c, err := s.checkBillCustomer(r.Context(), p.TenantID, *rl, b, number, in.MeterType, in.ProductCode)
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

var billDigits = regexp.MustCompile(`\d`)

// billNumber is a phone, meter or smartcard number as typed, digits only
// (a phone's +234 as 0); ok false when it is not one.
func billNumber(s string) (string, bool) {
	d := strings.Join(billDigits.FindAllString(s, -1), "")
	if strings.HasPrefix(strings.TrimSpace(s), "+234") || strings.HasPrefix(d, "234") && len(d) == 13 {
		d = "0" + strings.TrimPrefix(d, "234")
	}
	return d, len(d) >= 8 && len(d) <= 20
}

// billIn is a purchase to prepare.
type billIn struct {
	Category string `json:"category"`
	// BillerID, or Provider: the biller as said ("MTN", "ikeja", "DStv").
	BillerID string `json:"biller_id"`
	Provider string `json:"provider"`
	// ProductCode, or ProductWords: the plan or bouquet as said ("1GB",
	// "compact").
	ProductCode  string `json:"product_code"`
	ProductWords string `json:"product_words"`
	// Customer: the phone, meter or smartcard typed; or SavedID / Payee a
	// saved thing whose number it is (a provider_account, a person's
	// phone, a Smarto's part).
	Customer   string     `json:"customer"`
	SavedID    *uuid.UUID `json:"saved_id"`
	Payee      string     `json:"payee"`
	PayeeWords string     `json:"payee_words"`
	AmountKobo int64      `json:"amount_kobo"`
	MeterType  string     `json:"meter_type"`
	Note       string     `json:"note"`
	From       string     `json:"from"`
	Where      string     `json:"where"`

	// Set by the chat, which found the number itself.
	title string
	smart *paymentSmart
}

// billPayee is whose number a purchase is for.
type billPayee struct {
	number, title, provider string
	saved                   *uuid.UUID
	smart                   *paymentSmart
}

// billPayeeOf reads the number a purchase is for: typed, or a saved
// thing's (a provider account's number, a person's phone, a Smarto's part
// of the kind the bill needs).
func (s *Server) billPayeeOf(ctx context.Context, tenant, person uuid.UUID, in billIn) (billPayee, error) {
	if in.SavedID == nil && in.Payee == "" {
		number, ok := billNumber(in.Customer)
		if !ok {
			return billPayee{}, refusePay(http.StatusBadRequest, "customer", "Say the phone, meter or smartcard number, or one of your saved things, like @shop.")
		}
		title := in.title
		if title == "" {
			title = saved.Masked(number)
		}
		return billPayee{number: number, title: title, smart: in.smart}, nil
	}
	o := savedOwner{tenant: tenant, by: person}
	if space, err := s.inMoneySpace(ctx, tenant); err != nil {
		return billPayee{}, err
	} else if space {
		// On You, the person's own saved things (Mine).
		o = savedOwner{person: person, by: person}
	}
	var out billPayee
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		where, who := ownerWhere(o)
		var row pgx.Row
		if in.SavedID != nil {
			row = tx.QueryRow(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND id = $2`, who, *in.SavedID)
		} else {
			name, err := saved.Name(in.Payee)
			if err != nil {
				return refusePay(http.StatusBadRequest, "no_payee", "Say whose bill: one of your saved things, like @shop.")
			}
			row = tx.QueryRow(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND name = $2`, who, name)
		}
		x, err := scanSaved(row)
		if errors.Is(err, pgx.ErrNoRows) {
			return refusePay(http.StatusNotFound, "no_payee", "There is nothing saved by that name.")
		}
		if err != nil {
			return err
		}
		title := x.Title
		if x.Kind == saved.KindSmart {
			name, smartID := x.Name, x.ID
			if x, err = smartPartTx(ctx, tx, o, x, billNeed[in.Category], in.PayeeWords); err != nil {
				if words, ok := smartWords(err); ok {
					var which errSmartWhich
					if errors.As(err, &which) {
						return payRefused{status: http.StatusConflict, code: "which_account", msg: words, choices: which.choices}
					}
					return refusePay(http.StatusBadRequest, "not_for_bill", words)
				}
				return err
			}
			if out.smart, err = smartLabelTx(ctx, tx, smartID, name, x.ID); err != nil {
				return err
			}
			title = "@" + name
		}
		str := func(k string) string { v, _ := x.Details[k].(string); return v }
		switch {
		case x.Kind == saved.KindProviderAccount:
			out.number, out.provider = str("number"), str("provider")
		case x.Kind == saved.KindPerson && billNeed[in.Category] == saved.NeedPhone:
			out.number = str("phone")
		}
		number, ok := billNumber(out.number)
		if !ok {
			return refusePay(http.StatusBadRequest, "not_for_bill", "@"+x.Name+" has no number for this.")
		}
		id := x.ID
		out.number, out.title, out.saved = number, title, &id
		return nil
	})
	return out, err
}

// pickBiller is the biller of a purchase: by its id, else by the name said
// (or the saved account's provider), else for a phone by its network.
func pickBiller(list []biller, id, said, number, category string) (biller, string, bool) {
	if id != "" {
		for _, b := range list {
			if b.ID == id {
				return b, "", true
			}
		}
		return biller{}, "", false
	}
	match := func(words string) []biller {
		w := strings.ToLower(strings.TrimSpace(words))
		if w == "" {
			return nil
		}
		var out []biller
		for _, b := range list {
			short, name := strings.ToLower(b.short()), strings.ToLower(b.Name)
			first := strings.Fields(short + " x")[0]
			if w == short || w == name || strings.Contains(" "+w+" ", " "+first+" ") || strings.Contains(name, w) {
				out = append(out, b)
			}
		}
		return out
	}
	if m := match(said); len(m) == 1 {
		guess := ""
		if category == "airtime" || category == "data" {
			if n := saved.Network(number); n != "" && !strings.EqualFold(n, m[0].short()) {
				guess = n
			}
		}
		return m[0], guess, true
	}
	if category == "airtime" || category == "data" {
		if m := match(saved.Network(number)); len(m) == 1 {
			return m[0], "", true
		}
	}
	return biller{}, "", false
}

// dataSize reads a data size as products name it: "1GB", "500 mb".
var dataSize = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*(gb|mb)`)

// pickProduct is the plan or bouquet: by its code, else the one the words
// name (a data size, a bouquet's name), else none (asked).
func pickProduct(list []billProduct, code, words string, b biller) (billProduct, bool) {
	if code != "" {
		for _, p := range list {
			if p.Code == code {
				return p, true
			}
		}
		return billProduct{}, false
	}
	w := strings.ToLower(strings.TrimSpace(words))
	if w == "" {
		return billProduct{}, false
	}
	var fit []billProduct
	if m := dataSize.FindStringSubmatch(w); m != nil {
		size := m[1] + strings.ToLower(m[2])
		for _, p := range list {
			if n := dataSize.FindStringSubmatch(p.Name); n != nil && n[1]+strings.ToLower(n[2]) == size {
				fit = append(fit, p)
			}
		}
	} else {
		short := strings.ToLower(b.short())
		for _, p := range list {
			name := strings.TrimSpace(strings.TrimPrefix(strings.ToLower(p.Name), short))
			if name == w {
				return p, true
			}
			if strings.Contains(name, w) {
				fit = append(fit, p)
			}
		}
	}
	if len(fit) == 1 {
		return fit[0], true
	}
	return billProduct{}, false
}

// billWhat is what a purchase buys, in words: "₦500 MTN airtime", "MTN
// 1GB, 7 days", "₦10,000 Ikeja Electric prepaid", "DStv Compact".
func billWhat(x payment) string {
	if x.Bill == nil {
		return paymentPurposeWords(x.Purpose)
	}
	b := x.Bill
	switch b.Category {
	case "airtime":
		return invoicing.Naira(x.AmountKobo) + " " + x.BankName + " airtime"
	case "data":
		return x.BankName + " data, " + deref(b.Product)
	case "electricity":
		what := invoicing.Naira(x.AmountKobo) + " " + x.BankName
		if b.MeterType != nil {
			what += " " + *b.MeterType
		}
		return what + " electricity"
	}
	return deref(b.Product)
}

// createBillPurchase is POST /v1/bills/purchases: a purchase prepared, to
// confirm as any payment is (POST /v1/payments/{id}/confirm).
func (s *Server) createBillPurchase(w http.ResponseWriter, r *http.Request) {
	var in billIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	x, err := s.prepareBill(r.Context(), p.TenantID, p.UserID, in, p.Actor())
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		return auditTx(r, tx, "payment.prepare", x.ID.String(), map[string]any{"amount_kobo": x.AmountKobo, "purpose": x.Purpose, "kind": "bill", "biller": x.bankCode})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"payment": x})
}

// billChoices refuses a purchase that misses a piece, with the choices to
// ask from (which biller, which plan or bouquet).
// billUnavailable says a category has nothing to buy just now (its list
// came back empty, or could not be read), as the app and the web say it.
func billUnavailable(category string) string {
	return map[string]string{"airtime": "Airtime isn't", "data": "Data plans aren't", "electricity": "Electricity isn't", "tv": "TV subscriptions aren't"}[category] +
		" available just now. Try again later."
}

func billChoices(code, msg string, options any) error {
	return payRefused{status: http.StatusConflict, code: code, msg: msg, options: options}
}

// prepareBill makes a prepared purchase: the biller and the product, the
// customer checked with the biller (the name found shown large, as a
// bank's name is), the amount within what the biller sells and the
// balance. Nothing is bought until it is confirmed.
func (s *Server) prepareBill(ctx context.Context, tenant, person uuid.UUID, in billIn, by string) (payment, error) {
	in.Category = strings.TrimSpace(strings.ToLower(in.Category))
	if !slices.Contains(billCategories, in.Category) {
		return payment{}, refusePay(http.StatusBadRequest, "category", "Say what is bought: airtime, data, electricity or tv.")
	}
	if in.MeterType != "" && in.MeterType != "prepaid" && in.MeterType != "postpaid" {
		return payment{}, refusePay(http.StatusBadRequest, "meter_type", "A meter is prepaid or postpaid.")
	}
	if len([]rune(in.Note)) > 100 {
		return payment{}, refusePay(http.StatusBadRequest, "note", "The note is too long.")
	}
	from := in.From
	switch from {
	case "", "tools":
		from = "tools"
	case "chat", "card":
	default:
		return payment{}, refusePay(http.StatusBadRequest, "from", "That is not where a purchase starts.")
	}
	rl, err := s.billRail(ctx, tenant)
	if err != nil {
		return payment{}, err
	}
	if rl == nil {
		return payment{}, errNoBillRail
	}
	funding, err := s.billFunding(ctx, tenant, *rl)
	if err != nil {
		return payment{}, err
	}
	if funding == "" && rl.Needs("pay_bill", "source") {
		return payment{}, errNoBillRail
	}
	who, err := s.billPayeeOf(ctx, tenant, person, in)
	if err != nil {
		return payment{}, err
	}
	billers, err := s.billBillers(ctx, tenant, *rl, in.Category)
	if err != nil {
		return payment{}, err
	}
	if len(billers) == 0 {
		return payment{}, refusePay(http.StatusConflict, "not_available", billUnavailable(in.Category))
	}
	said := in.Provider
	if said == "" {
		said = who.provider
	}
	b, guess, ok := pickBiller(billers, in.BillerID, said, who.number, in.Category)
	if !ok {
		what := map[string]string{"airtime": "network", "data": "network", "electricity": "electricity company", "tv": "TV provider"}[in.Category]
		return payment{}, billChoices("which_biller", "Which "+what+"?", billers)
	}
	var product *billProduct
	amount := in.AmountKobo
	if b.FixedPrice || in.ProductCode != "" || in.ProductWords != "" {
		products, err := s.billProducts(ctx, tenant, *rl, b.ID)
		if err != nil {
			return payment{}, err
		}
		pr, ok := pickProduct(products, in.ProductCode, in.ProductWords, b)
		if !ok {
			what := map[string]string{"data": "plan", "tv": "bouquet"}[in.Category]
			if what == "" {
				what = "product"
			}
			return payment{}, billChoices("which_product", "Which "+b.short()+" "+what+"?", products)
		}
		product, amount = &pr, pr.AmountKobo
	}
	switch {
	case amount <= 0:
		return payment{}, refusePay(http.StatusBadRequest, "amount", "How much "+billWhatShort(in.Category)+"?")
	case product == nil && (b.MinKobo > 0 && amount < b.MinKobo || b.MaxKobo > 0 && amount > b.MaxKobo):
		return payment{}, refusePay(http.StatusBadRequest, "amount_range", fmt.Sprintf("%s sells %s to %s at a time.", b.short(), invoicing.Naira(b.MinKobo), invoicing.Naira(b.MaxKobo)))
	}
	code := ""
	if product != nil {
		code = product.Code
	}
	check, err := s.checkBillCustomer(ctx, tenant, *rl, b, who.number, in.MeterType, code)
	if err != nil {
		return payment{}, err
	}
	if !check.Valid {
		thing := map[string]string{"phone": "number", "meter_number": "meter", "smartcard_number": "smartcard"}[b.CustomerField]
		return payment{}, refusePay(http.StatusBadRequest, "invalid_customer", fmt.Sprintf("%s does not know %s %s: check the number.", b.short(), thing, saved.Masked(who.number)))
	}
	var balance *int64
	if n, ok := s.payBalance(ctx, tenant, *rl); ok {
		balance = &n
		if amount > n {
			return payment{}, refusePay(http.StatusConflict, "short", shortWords(n, amount, nil))
		}
	}
	where, err := s.diaryWhere(ctx, tenant, person, in.Where)
	if err != nil {
		return payment{}, err
	}
	title := who.title
	if title == "" {
		title = saved.Masked(who.number)
	}
	var name *string
	if check.CustomerName != "" {
		name = &check.CustomerName
	}
	var x payment
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// On You, over the wallet's tier or the person's own day: said now.
		if err := youPayFitsTx(ctx, tx, tenant, payment{AmountKobo: amount, Route: "bank"}); err != nil {
			return err
		}
		sealed, err := s.Store.PII.SealTx(ctx, tx, tenant, "account_number", who.number)
		if err != nil {
			return err
		}
		var address map[string]any
		if check.Address != "" {
			if address, err = s.Store.PII.SealTx(ctx, tx, tenant, "other", check.Address); err != nil {
				return err
			}
		}
		id := uuid.Must(uuid.NewV7())
		if _, err := tx.Exec(ctx, `INSERT INTO payments (id, tenant_id, kind, saved_id, personal, payee_title, bank_name, bank_code, account_sealed, last4, account_name,
			amount_kobo, purpose, note, started_from, prepared_by, provider_channel, tell_payee, diary_where, smart_id, smart_name, smart_label)
			VALUES ($1, $2, 'bill', $3, false, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, false, $16, $17, $18, $19)`,
			id, tenant, who.saved, clipRunes(title, 120), clipRunes(b.short(), 120), b.ID, sealed, saved.Last4(who.number), name,
			amount, billPurpose[in.Category], strings.TrimSpace(in.Note), from, by, rl.Channel(), where,
			billPayeeSmart(who).smartID(), billPayeeSmart(who).smartName(), billPayeeSmart(who).smartLabel()); err != nil {
			return err
		}
		var pcode, pname, mtype, nguess *string
		if product != nil {
			pcode, pname = &product.Code, &product.Name
		}
		if check.MeterType != "" {
			mtype = &check.MeterType
		}
		if guess != "" {
			nguess = &guess
		}
		if _, err := tx.Exec(ctx, `INSERT INTO payment_bills (payment_id, tenant_id, category, biller_id, biller_name, customer_field, product_code, product_name,
			meter_type, network_guess, address_sealed) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
			id, tenant, in.Category, b.ID, clipRunes(b.Name, 120), b.CustomerField, pcode, pname, mtype, nguess, address); err != nil {
			return err
		}
		if x, err = scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1`, id)); err != nil {
			return err
		}
		if check.Address != "" {
			x.Bill.Address = &check.Address
		}
		x.BalanceKobo = balance
		x.Again, err = paidAgainTx(ctx, tx, tenant, x)
		return err
	})
	return x, err
}

// billPayeeSmart is the Smarto a purchase's number came from, as a
// payment's payee keeps it.
func billPayeeSmart(who billPayee) payeeAccount { return payeeAccount{smart: who.smart} }

// billWhatShort is a category in a word, for asking how much.
func billWhatShort(category string) string {
	return map[string]string{"airtime": "airtime", "data": "data", "electricity": "electricity", "tv": "TV"}[category]
}

// billStillAsPrepared checks a purchase is still bought where it was
// prepared: on the same payments account, which still sells bills. The
// number is the purchase's own.
func (s *Server) billStillAsPrepared(ctx context.Context, tenant uuid.UUID, x payment) (*invoicing.Rail, error) {
	rl, err := s.billRail(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if rl == nil {
		return nil, errNoBillRail
	}
	if x.provider != rl.Channel() {
		return rl, providerChanged
	}
	return rl, nil
}

// billBalanceCovers refuses a purchase the balance does not cover.
func (s *Server) billBalanceCovers(ctx context.Context, tenant uuid.UUID, x payment) error {
	rl, err := s.billRail(ctx, tenant)
	if err != nil || rl == nil {
		return err
	}
	n, ok := s.payBalance(ctx, tenant, *rl)
	if ok && x.AmountKobo > n {
		return refusePay(http.StatusConflict, "short", shortWords(n, x.AmountKobo, nil))
	}
	return nil
}

// billRunInput is the buy-bill run's input for purchase x: the number is
// opened for it, sealed again in the run as the workflow says.
func billRunInput(x payment, number, needs string) map[string]any {
	b := x.Bill
	return map[string]any{"payment_id": x.ID.String(), "what": clipRunes(billWhat(x), 200), "payee": x.Payee, "category": b.Category, "biller_id": x.bankCode,
		"customer": number, "amount_kobo": x.AmountKobo, "product_code": deref(b.ProductCode), "meter_type": deref(b.MeterType),
		"needs_ok": needs != "", "needs": needs, "account": x.Account}
}

// billWorkflowTx is the business's buy-bill workflow on rl, made (or a new
// version for another payments account) with its approval under the
// taskiem_payments policy, as paying people's is.
func (s *Server) billWorkflowTx(r *http.Request, tx pgx.Tx, rl invoicing.Rail) (uuid.UUID, error) {
	ctx := r.Context()
	p := principalFrom(ctx)
	var have *uuid.UUID
	var conn, funding string
	var shape int
	err := tx.QueryRow(ctx, `SELECT workflow_id, connection, funding_account, shape FROM bill_settings WHERE tenant_id = $1`, p.TenantID).Scan(&have, &conn, &funding, &shape)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}
	want, wallet := rl.Connection, ""
	if isTaskiemWallet(rl) {
		if err := tx.QueryRow(ctx, `SELECT COALESCE(wallet_id, '') FROM receive_money WHERE tenant_id = $1`, p.TenantID).Scan(&wallet); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, err
		}
	}
	if have != nil && conn == want && funding == wallet && shape == billShape {
		return *have, nil
	}
	tpl, ok := templates.Default().Get(buyBillTemplate)
	if !ok {
		return uuid.Nil, refusePay(http.StatusConflict, "unavailable", "Buying bills is not available here.")
	}
	raw, err := tpl.Instantiate(map[string]any{"rail_connection": want, "funding_account": wallet}, "Buy bills")
	if err != nil {
		return uuid.Nil, err
	}
	var def map[string]any
	if err := json.Unmarshal(raw, &def); err != nil {
		return uuid.Nil, err
	}
	steps, _ := def["steps"].([]any)
	for _, st := range steps {
		if m, _ := st.(map[string]any); m["type"] == "approval" {
			if cfg, ok := m["config"].(map[string]any); ok {
				cfg["policy"] = payPolicy
			}
		}
	}
	patched, err := json.Marshal(def)
	if err != nil {
		return uuid.Nil, err
	}
	doc, err := canonical(patched)
	if err != nil {
		return uuid.Nil, err
	}
	g, err := governanceTx(ctx, tx)
	if err != nil {
		return uuid.Nil, err
	}
	fourEyes, err := publishNeedsApproval(ctx, tx, g, nil)
	if err != nil {
		return uuid.Nil, err
	}
	if err := writePayPolicyTx(r, tx, p.TenantID, fourEyes, p.Actor()); err != nil {
		return uuid.Nil, err
	}
	wf, _, err := s.managedWorkflowTx(r, tx, managedWorkflow{Name: "Buy bills", Template: buyBillTemplate, What: "how bills are bought"}, doc, have, fourEyes)
	if err != nil {
		return uuid.Nil, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO bill_settings (tenant_id, workflow_id, connection, funding_account, updated_by, shape) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (tenant_id) DO UPDATE SET workflow_id = $2, connection = $3, funding_account = $4, updated_by = $5, updated_at = now(), shape = $6`,
		p.TenantID, wf, want, wallet, p.Actor(), billShape)
	return wf, err
}

// Bill keeps a bill's token (sealed) and units on the purchase of run, as
// the buy-bill workflow records how it ended.
func (o *payOps) Bill(ctx context.Context, tenant, run, id uuid.UUID, token, units string) error {
	return db.InTenantTx(ctx, o.s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM payments WHERE id = $1 AND run_id = $2 AND kind = 'bill')`, id, run).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("%w: no such purchase for this run", payconn.ErrRefused)
		}
		var sealed map[string]any
		if token != "" {
			var err error
			if sealed, err = o.s.Store.PII.SealTx(ctx, tx, tenant, "other", token); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `UPDATE payment_bills SET token_sealed = COALESCE($2, token_sealed), units = COALESCE(NULLIF($3, ''), units) WHERE payment_id = $1`,
			id, sealed, clipRunes(units, 40))
		return err
	})
}

// billOpenTx opens a purchase's address and, once it is paid, its token,
// for who may see the payment.
func (s *Server) billOpenTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x *payment) error {
	if x.Bill == nil {
		return nil
	}
	var address, token map[string]any
	if err := tx.QueryRow(ctx, `SELECT address_sealed, token_sealed FROM payment_bills WHERE payment_id = $1`, x.ID).Scan(&address, &token); err != nil {
		return err
	}
	open := func(env map[string]any) (*string, error) {
		if env == nil {
			return nil, nil
		}
		v, err := s.Store.PII.OpenTx(ctx, tx, tenant, env)
		if err != nil {
			return nil, err
		}
		t := fmt.Sprint(v)
		return &t, nil
	}
	var err error
	if x.Bill.Address, err = open(address); err != nil {
		return err
	}
	if x.Status == "paid" || x.Status == "reversed" {
		x.Bill.Token, err = open(token)
	}
	return err
}

// billAgain prepares again a purchase that failed or was sent back: the
// same bill to the same number, checked again with the biller.
func (s *Server) billAgain(ctx context.Context, tx pgx.Tx, p *Principal, x payment) (billIn, error) {
	v, err := s.Store.PII.OpenTx(ctx, tx, p.TenantID, x.sealed)
	if err != nil {
		return billIn{}, err
	}
	b := x.Bill
	from := x.StartedFrom
	if from != "chat" && from != "card" {
		from = "tools"
	}
	return billIn{Category: b.Category, BillerID: b.BillerID, ProductCode: deref(b.ProductCode), Customer: fmt.Sprint(v), AmountKobo: x.AmountKobo,
		MeterType: deref(b.MeterType), Note: x.Note, From: from, Where: deref(x.diaryWhere), title: x.Payee, smart: x.Smart}, nil
}

// sendBillRun starts purchase x's buy-bill run with its number opened.
func (s *Server) sendBillRun(r *http.Request, x payment, rl invoicing.Rail, needs string, p *Principal) (runtime.RunRef, error) {
	ctx := r.Context()
	var wf uuid.UUID
	var version int
	var number string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if wf, err = s.billWorkflowTx(r, tx, rl); err != nil {
			return err
		}
		version, err = s.managedVersionTx(ctx, tx, s.remakeFor(r), wf)
		if errors.Is(err, pgx.ErrNoRows) {
			return refusePay(http.StatusConflict, "waiting_publish", "Buying bills waits for a second person to approve publishing it.")
		}
		if err != nil {
			return err
		}
		v, err := s.Store.PII.OpenTx(ctx, tx, p.TenantID, x.sealed)
		number = fmt.Sprint(v)
		return err
	}); err != nil {
		return runtime.RunRef{}, err
	}
	ref, _, err := s.Store.StartRun(ctx, runtime.StartRequest{TenantID: p.TenantID, WorkflowID: wf, Version: version, Environment: "prod",
		Trigger: map[string]any{"type": "manual", "body": billRunInput(x, number, needs)}, StartedBy: p.Actor(), TriggerID: "payments/bill", DedupKey: "payment:" + x.ID.String()})
	return ref, err
}
