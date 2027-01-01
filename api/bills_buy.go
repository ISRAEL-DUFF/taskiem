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

	"github.com/israel-duff/taskiem/connectors/iswallet"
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
	// from: one made from an older one is made again. 2: iswallet's real
	// bills API (a meter's side is its plan, no meter_type; a biller that
	// checks no customer is not asked; a biller's code up to 60).
	billShape = 2
	// billMinKobo is the least bought by amount when the biller says no
	// least (iswallet's billers say none): ₦100.
	billMinKobo = 10_000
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
	// Units are what a token buys, on rails that say them (iswallet does
	// not): nil otherwise.
	Units    *string `json:"units"`
	HasToken bool    `json:"has_token"`
	// FeeOnTop: the provider takes its fee on top of the amount
	// (electricity and TV), said before it is confirmed; the payment's
	// fee_quote_kobo is it when known.
	FeeOnTop bool `json:"fee_on_top"`
	// RequiresValidation: the biller checks the customer before it is
	// paid; false for one that checks none.
	RequiresValidation bool `json:"requires_validation"`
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
	'has_token', b.token_sealed IS NOT NULL, 'fee_on_top', b.category IN ('electricity', 'tv') AND payments.fee_quote_kobo IS NOT NULL,
	'requires_validation', b.requires_validation)
	FROM payment_bills b WHERE b.payment_id = payments.id)`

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
		switch iswallet.ErrorCode(err) {
		case "BILLER_INACTIVE":
			// Withdrawn by the provider: final, nothing taken.
			return nil, refusePay(http.StatusConflict, "biller_inactive", "That biller is unavailable right now. Choose another, or try again later.")
		case "PLAN_REQUIRED":
			return nil, errPlanRequired
		}
		return nil, refusePay(http.StatusBadGateway, "provider_unavailable", railTitle(rl)+" did not answer just now: try again in a moment.")
	}
	return out, nil
}

// errPlanRequired: the biller sells more than one plan and none was said.
var errPlanRequired = refusePay(http.StatusConflict, "which_product", "Which plan?")

// isPlanRequired is whether err is errPlanRequired.
func isPlanRequired(err error) bool {
	var pr payRefused
	return errors.As(err, &pr) && pr.code == "which_product" && pr.options == nil
}

// biller is one biller, as list_billers answers it, with what the server
// adds: what the number is by the category when the rail does not say,
// whether it is bought by plan, the least bought by amount, and whether
// the provider's fee comes on top.
type biller struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	ShortName     string `json:"short_name"`
	Category      string `json:"category"`
	CustomerField string `json:"customer_field"`
	// CustomerRefLabel is what the biller calls the number ("Meter
	// number", "IUC number"), to label it with, when it says.
	CustomerRefLabel string `json:"customer_ref_label,omitempty"`
	// RequiresValidation is false for a biller that checks no customer
	// (nil: it does).
	RequiresValidation *bool `json:"requires_validation,omitempty"`
	// MeterTypes: a meter's sides when the rail says them; nil asks.
	MeterTypes []string `json:"meter_types"`
	MinKobo    int64    `json:"min_amount_kobo"`
	MaxKobo    int64    `json:"max_amount_kobo"`
	FixedPrice bool     `json:"fixed_price"`
	// FeeKobo is the provider's fee on top of the amount, when the rail
	// says it; FeeOnTop that one is taken (electricity and TV), known or
	// not.
	FeeKobo  *int64 `json:"fee_kobo,omitempty"`
	FeeOnTop bool   `json:"fee_on_top"`
	// Prefixes are an airtime or data biller's network's phone prefixes
	// ("0803"), filled by the server from its own table, never the
	// provider's: the app picks a number's network by them.
	Prefixes []string `json:"prefixes,omitempty"`
}

// billerWords are what a biller's name may end with that people do not
// say: "MTN Airtime", "Glo Data Bundle", "Airtel VTU" are MTN, Glo, Airtel.
var billerWords = []string{" data bundles", " data bundle", " bundles", " bundle", " airtime", " vtu", " data", " top-up", " topup"}

// shortBiller is a biller's name as people say it, when the rail gives
// none: the name without the category's words.
func shortBiller(name string) string {
	n := strings.TrimSpace(name)
	for changed := true; changed; {
		changed = false
		for _, w := range billerWords {
			if len(n) > len(w) && strings.HasSuffix(strings.ToLower(n), w) {
				n, changed = strings.TrimSpace(n[:len(n)-len(w)]), true
			}
		}
	}
	return n
}

// short is the biller as people call it.
func (b biller) short() string {
	if b.ShortName != "" {
		return b.ShortName
	}
	return b.Name
}

// billProduct is a data plan, a bouquet, or a meter's prepaid or postpaid
// plan (bought at any amount: AmountKobo 0).
type billProduct struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	AmountKobo   int64  `json:"amount_kobo"`
	ValidityDays int    `json:"validity_days,omitempty"`
	FeeKobo      *int64 `json:"fee_kobo,omitempty"`
	// MeterType is an electricity plan's side, as its name says it.
	MeterType string `json:"meter_type,omitempty"`
}

// checks is whether the biller checks a customer before it is paid.
func (b biller) checks() bool { return b.RequiresValidation == nil || *b.RequiresValidation }

// billCustomerField is what a category's number is.
var billCustomerField = map[string]string{"airtime": "phone", "data": "phone", "electricity": "meter_number", "tv": "smartcard_number"}

// meterSide is an electricity plan's side, as its name or code says it.
func meterSide(p billProduct) string {
	w := strings.ToLower(p.Name + " " + p.Code)
	switch {
	case strings.Contains(w, "postpaid") || strings.Contains(w, "post-paid") || strings.Contains(w, "post paid"):
		return "postpaid"
	case strings.Contains(w, "prepaid") || strings.Contains(w, "pre-paid") || strings.Contains(w, "pre paid"):
		return "prepaid"
	}
	return ""
}

// meterPlan is an electricity biller's plan for a purchase: by its code,
// else the only one, else the side said (prepaid or postpaid). ok false
// asks which; none when the biller has no plans (iswallet fills it).
func meterPlan(list []billProduct, code, side string) (*billProduct, bool) {
	if code != "" {
		for _, p := range list {
			if p.Code == code {
				return &p, true
			}
		}
		return nil, false
	}
	switch len(list) {
	case 0:
		return nil, true
	case 1:
		// The only plan, unless it plainly says the other side.
		if side != "" && list[0].MeterType != "" && list[0].MeterType != side {
			return nil, false
		}
		return &list[0], true
	}
	if side == "" {
		return nil, false
	}
	var fit []billProduct
	for _, p := range list {
		if p.MeterType == side {
			fit = append(fit, p)
		}
	}
	if len(fit) == 1 {
		return &fit[0], true
	}
	return nil, false
}

// askMeterPlan asks which of an electricity biller's plans; a company
// whose one plan is the other side than the one said refuses it rather
// than sell that side.
func askMeterPlan(b biller, products []billProduct, side string) error {
	if len(products) == 1 && side != "" && products[0].MeterType != "" && products[0].MeterType != side {
		return refusePay(http.StatusConflict, "meter_side", fmt.Sprintf("%s sells %s meters only here: check the meter's side, or choose another company.", b.short(), products[0].MeterType))
	}
	return billChoices("which_product", "Is it a prepaid or postpaid "+b.short()+" meter?", products)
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
		b := &list[i]
		if b.Category == "" {
			b.Category = category
		}
		if b.CustomerField == "" {
			b.CustomerField = billCustomerField[category]
		}
		// Data and TV are bought by plan, at its price; airtime and
		// electricity by amount, from ₦100 unless the biller says more.
		b.FixedPrice = b.FixedPrice || category == "data" || category == "tv"
		if !b.FixedPrice && b.MinKobo < billMinKobo {
			b.MinKobo = billMinKobo
		}
		// A fee on top only once the provider says it: iswallet charges
		// none today (21 December 2026), so none is spoken of until it
		// gives one.
		b.FeeOnTop = (category == "electricity" || category == "tv") && b.FeeKobo != nil
		if b.ShortName == "" {
			b.ShortName = shortBiller(b.Name)
		}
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

// sells is whether something can be bought from b: one without an id or
// a name (an answer read wrong, docs/integrations/iswallet.md, Bills) is
// not offered at all. iswallet's billers say no least or most amount:
// Taskiem's own least applies (billMinKobo), and no most.
func (b biller) sells() bool {
	return b.ID != "" && b.Name != ""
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
	for i := range list {
		list[i].MeterType = meterSide(list[i])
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
	// MeterType and ProductCode: a meter's side and the plan it was
	// checked with.
	MeterType   string `json:"meter_type,omitempty"`
	ProductCode string `json:"product_code,omitempty"`
}

// checkBillCustomer asks the biller about a customer, with the plan
// (product) when one is chosen; a biller that checks no customer is not
// asked. A TV or data biller that wants a plan for a check (iswallet's
// PLAN_REQUIRED) is asked with its first: any of its plans names the same
// customer. A meter is never checked on a side not chosen.
func (s *Server) checkBillCustomer(ctx context.Context, tenant uuid.UUID, rl invoicing.Rail, b biller, customer, product string) (billCheck, error) {
	if !b.checks() {
		return billCheck{Valid: true, ProductCode: product}, nil
	}
	ask := func(code string) (billCheck, error) {
		in := map[string]any{"biller_id": b.ID, "customer": customer}
		if code != "" {
			in["product_code"] = code
		}
		out, err := s.billCall(ctx, tenant, rl, "validate_bill_customer", in)
		if err != nil {
			return billCheck{}, err
		}
		var c billCheck
		if err := decodeInto(out, &c); err != nil {
			return c, err
		}
		c.ProductCode = code
		return c, nil
	}
	c, err := ask(product)
	if isPlanRequired(err) && product == "" && b.Category != "electricity" {
		products, perr := s.billProducts(ctx, tenant, rl, b.ID)
		if perr != nil {
			return c, perr
		}
		if len(products) == 0 {
			return c, err
		}
		c, err = ask(products[0].Code)
		c.ProductCode = ""
	}
	return c, err
}

// findBiller is the biller of an id, in the category said, else in each.
func (s *Server) findBiller(ctx context.Context, tenant uuid.UUID, rl invoicing.Rail, id, category string) (biller, bool, error) {
	cats := billCategories
	if slices.Contains(billCategories, category) {
		cats = []string{category}
	}
	for _, cat := range []string{"electricity", "tv", "data", "airtime"} {
		if !slices.Contains(cats, cat) {
			continue
		}
		list, err := s.billBillers(ctx, tenant, rl, cat)
		if err != nil {
			return biller{}, false, err
		}
		for _, x := range list {
			if x.ID == id {
				return x, true, nil
			}
		}
	}
	return biller{}, false, nil
}

// validateBillCustomer is POST /v1/bills/validate: the name (and a meter's
// address) the biller has on a phone, meter or smartcard, before buying.
// A meter is checked on the side said (meter_type) or the plan chosen
// (product_code); an electricity company with more than one plan and
// neither said answers which_product with its plans.
func (s *Server) validateBillCustomer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		BillerID    string `json:"biller_id"`
		Category    string `json:"category"`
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
	b, found, err := s.findBiller(r.Context(), p.TenantID, *rl, in.BillerID, in.Category)
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	if !found {
		s.payFail(w, r, refusePay(http.StatusBadRequest, "which_biller", "That biller is not sold here just now."))
		return
	}
	code, side := in.ProductCode, in.MeterType
	if b.Category == "electricity" {
		products, err := s.billProducts(r.Context(), p.TenantID, *rl, b.ID)
		if err != nil {
			s.payFail(w, r, err)
			return
		}
		plan, ok := meterPlan(products, in.ProductCode, in.MeterType)
		if !ok {
			s.payFail(w, r, askMeterPlan(b, products, in.MeterType))
			return
		}
		code = ""
		if plan != nil {
			code = plan.Code
			if plan.MeterType != "" {
				side = plan.MeterType
			}
		}
	}
	c, err := s.checkBillCustomer(r.Context(), p.TenantID, *rl, b, number, code)
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	if b.Category == "electricity" {
		c.MeterType = side
	}
	writeJSON(w, http.StatusOK, c)
}

// wholePhone is a Nigerian mobile number as billNumber writes it.
var wholePhone = regexp.MustCompile(`^0[789][01]\d{8}$`)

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
	// asked: it answers a question already asked (pay_ask.go).
	asked bool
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
	// The network the number's prefix shows, when it is not the one named
	// or tapped: said before the purchase is confirmed.
	other := func(b biller) string {
		if category != "airtime" && category != "data" {
			return ""
		}
		if n := saved.Network(number); n != "" && !strings.EqualFold(n, b.short()) {
			return n
		}
		return ""
	}
	if id != "" {
		for _, b := range list {
			if b.ID == id {
				return b, other(b), true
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
		return m[0], other(m[0]), true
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
		var err error
		if x.WillWait, err = payNeedsTx(r.Context(), tx, p, slices.Contains(p.Roles, "owner"), x); err != nil {
			return err
		}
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
	if (in.Category == "airtime" || in.Category == "data") && !wholePhone.MatchString(who.number) {
		// Never bought for a number no phone has.
		return payment{}, refusePay(http.StatusBadRequest, "phone_number", "That is not a phone number: one has 11 digits, like 0803 123 4567.")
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
	meterType := in.MeterType
	switch {
	case b.Category == "electricity":
		// A meter's prepaid or postpaid side is a plan: the one chosen,
		// the only one, or the side said; asked otherwise.
		products, err := s.billProducts(ctx, tenant, *rl, b.ID)
		if err != nil {
			return payment{}, err
		}
		pr, ok := meterPlan(products, in.ProductCode, in.MeterType)
		if !ok {
			return payment{}, askMeterPlan(b, products, in.MeterType)
		}
		if pr != nil {
			product = pr
			if pr.MeterType != "" {
				meterType = pr.MeterType
			}
			if pr.AmountKobo > 0 {
				amount = pr.AmountKobo
			}
		}
	case b.FixedPrice || in.ProductCode != "" || in.ProductWords != "":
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
		product = &pr
		if pr.AmountKobo > 0 {
			amount = pr.AmountKobo
		}
	}
	byAmount := product == nil || product.AmountKobo <= 0
	switch {
	case amount <= 0:
		return payment{}, refusePay(http.StatusBadRequest, "amount", "How much "+billWhatShort(in.Category)+"?")
	case amount%100 != 0:
		// Billers sell whole naira only (iswallet's FRACTIONAL_AMOUNT):
		// refused here, before anything is sent.
		return payment{}, refusePay(http.StatusBadRequest, "whole_naira", fmt.Sprintf("Bills are bought in whole naira: %s or %s.",
			invoicing.Naira(amount/100*100), invoicing.Naira((amount/100+1)*100)))
	case byAmount && b.MinKobo > 0 && amount < b.MinKobo:
		return payment{}, refusePay(http.StatusBadRequest, "amount_range", fmt.Sprintf("%s sells from %s.", b.short(), invoicing.Naira(b.MinKobo)))
	case byAmount && b.MaxKobo > 0 && amount > b.MaxKobo:
		return payment{}, refusePay(http.StatusBadRequest, "amount_range", fmt.Sprintf("%s sells up to %s at a time.", b.short(), invoicing.Naira(b.MaxKobo)))
	}
	code := ""
	if product != nil {
		code = product.Code
	}
	check, err := s.checkBillCustomer(ctx, tenant, *rl, b, who.number, code)
	if isPlanRequired(err) && b.Category == "electricity" {
		products, perr := s.billProducts(ctx, tenant, *rl, b.ID)
		if perr != nil {
			return payment{}, perr
		}
		return payment{}, askMeterPlan(b, products, "")
	}
	if err != nil {
		return payment{}, err
	}
	if !check.Valid {
		thing := map[string]string{"phone": "number", "meter_number": "meter number", "smartcard_number": "smartcard number"}[b.CustomerField]
		return payment{}, refusePay(http.StatusBadRequest, "invalid_customer", fmt.Sprintf("We couldn't find that %s with %s: check it and try again.", thing, b.short()))
	}
	// The provider's fee, when it is known: on top of the amount.
	var fee *int64
	switch {
	case product != nil && product.FeeKobo != nil:
		fee = product.FeeKobo
	case b.FeeKobo != nil:
		fee = b.FeeKobo
	}
	var balance *int64
	if n, ok := s.payBalance(ctx, tenant, *rl); ok {
		balance = &n
		// Refused only when clearly short: a fee not yet known may be
		// taken on top, which the provider refuses itself if it is short
		// (INSUFFICIENT_FUNDS, nothing taken).
		need := amount
		if fee != nil {
			need += *fee
		}
		if need > n {
			return payment{}, refusePay(http.StatusConflict, "short", shortWords(n, need, nil))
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
			amount_kobo, purpose, note, started_from, prepared_by, provider_channel, tell_payee, diary_where, smart_id, smart_name, smart_label, fee_quote_kobo)
			VALUES ($1, $2, 'bill', $3, false, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, false, $16, $17, $18, $19, $20)`,
			id, tenant, who.saved, clipRunes(title, 120), clipRunes(b.short(), 120), b.ID, sealed, saved.Last4(who.number), name,
			amount, billPurpose[in.Category], strings.TrimSpace(in.Note), from, by, rl.Channel(), where,
			billPayeeSmart(who).smartID(), billPayeeSmart(who).smartName(), billPayeeSmart(who).smartLabel(), fee); err != nil {
			return err
		}
		var pcode, pname, mtype, nguess *string
		if product != nil {
			pcode, pname = &product.Code, &product.Name
		}
		if in.Category == "electricity" && meterType != "" {
			mtype = &meterType
		}
		if guess != "" {
			nguess = &guess
		}
		if _, err := tx.Exec(ctx, `INSERT INTO payment_bills (payment_id, tenant_id, category, biller_id, biller_name, customer_field, product_code, product_name,
			meter_type, network_guess, address_sealed, requires_validation) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
			id, tenant, in.Category, b.ID, clipRunes(b.Name, 120), billCustomerField[in.Category], pcode, pname, mtype, nguess, address, b.checks()); err != nil {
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
		"customer": number, "amount_kobo": x.AmountKobo, "product_code": deref(b.ProductCode), "requires_validation": b.RequiresValidation,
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
		version, err = deployedVersion(ctx, tx, wf, "prod")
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
		Trigger: map[string]any{"type": "manual", "body": billRunInput(x, number, needs)}, StartedBy: p.Actor(), TriggerID: "payments/bill", Pays: true, DedupKey: "payment:" + x.ID.String()})
	return ref, payHeld(err)
}
