package api

import (
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/israel-duff/taskiem/engine/areas"
)

func TestAreaOfPath(t *testing.T) {
	for path, want := range map[string]areas.Area{
		"/v1/storefront":                       areas.Storefront,
		"/v1/storefront/fronts/abc":            areas.Storefront,
		"/v1/storefront/orders":                areas.Orders,
		"/v1/storefront/orders/ref/refund":     areas.Orders,
		"/v1/storefront/orders/ref/deliveries": areas.Orders,
		"/v1/trade-orders/1/accept":            areas.Orders,
		"/v1/riders/owed":                      areas.Storefront,
		"/v1/deliveries":                       areas.Storefront,
		"/v1/stock/suppliers/1/link":           areas.Stock,
		"/v1/price-lists/1/items":              areas.Stock,
		"/v1/link-prices/1":                    areas.Stock,
		"/v1/trade-floors":                     areas.Stock,
		"/v1/stock/purchases/1/send":           areas.Stock, // and buyingPaths
		"/v1/stock/purchases/low":              areas.Stock,
		"/v1/supplier-prices":                  areas.Links,
		"/v1/supplier-prices/1/order":          areas.Links,
		"/v1/item-links/1":                     areas.Links,
		"/v1/stock/deliver-to":                 areas.Links,
		"/v1/invoices/1/send":                  areas.Money,
		"/v1/invoices/":                        areas.Money,
		"/v1/money/summary":                    areas.Money,
		"/v1/bills/1/pay":                      areas.Money,
		"/v1/links/1/trade":                    areas.Links,
		"/v1/link-chats/1/messages":            areas.Links,
		"/v1/link-settings":                    areas.Links,
	} {
		if got, ok := areaOfPath(path); !ok || got != want {
			t.Errorf("%s: %s %v, want %s", path, got, ok, want)
		}
	}
	// Close names and always-on routes belong to no area.
	for _, path := range []string{"/v1/storefronts", "/v1/stocks", "/v1/moneyline", "/v1/workflows", "/v1/me", "/v1/settings/areas", "/v1/settings/schools", "/v1/schools/students", "/v1/audit", "/v1/reports/chain", "/hooks/x"} {
		if got, ok := areaOfPath(path); ok {
			t.Errorf("%s: unexpectedly in %s", path, got)
		}
	}
}

// TestBuyingRecord: the purchase orders and suppliers a linked supplier's
// buying goes through, and the record a path is about.
func TestBuyingRecord(t *testing.T) {
	const id = "01a1f840-0000-7000-8000-000000000000"
	for path, want := range map[string]struct {
		prefix string
		id     bool
		ok     bool
	}{
		"/v1/stock/purchases":                     {"/v1/stock/purchases", false, true},
		"/v1/stock/purchases/":                    {"/v1/stock/purchases", false, true},
		"/v1/stock/purchases/" + id:               {"/v1/stock/purchases", true, true},
		"/v1/stock/purchases/" + id + "/all-came": {"/v1/stock/purchases", true, true},
		"/v1/stock/suppliers":                     {"/v1/stock/suppliers", false, true},
		"/v1/stock/suppliers/" + id + "/link":     {"/v1/stock/suppliers", true, true},
		"/v1/stock/purchases/low":                 {"/v1/stock/purchases", false, false},
		"/v1/stock/items":                         {"", false, false},
		"/v1/stock/purchasesx":                    {"", false, false},
	} {
		prefix, got, ok := buyingRecord(path)
		if ok != want.ok || (ok && (prefix != want.prefix || (got.String() == id) != want.id)) {
			t.Errorf("%s: %q %s %v", path, prefix, got, ok)
		}
	}
}

// alwaysOn are routes whose names look like an area's but that stay on
// for every business, and why.
var alwaysOn = map[string]string{}

func init() {
	for _, r := range []string{
		"GET /v1/billing", "GET /v1/billing/credit-notes/{id}", "GET /v1/billing/invoices/{id}", "GET /v1/billing/status", "POST /v1/billing/cancel",
		"POST /v1/billing/checkout", "POST /v1/billing/plan", "POST /v1/billing/webhooks/{provider}",
	} {
		alwaysOn[r] = "the business's own Taskiem subscription, not its customers' invoices"
	}
	for _, r := range []string{"POST /v1/app/agreements/price", "POST /v1/app/agreements/price/keep", "POST /v1/me/app-agreements/{id}/price", "POST /v1/business/app-agreements/{id}/price"} {
		alwaysOn[r] = "a new price of a repeated payment in the business's app, not of its goods"
	}
	for _, r := range []string{
		"GET /v1/receive-money/balance", "GET /v1/receive-money/banks", "POST /v1/receive-money/withdraw",
		"GET /v1/settings/receive-money", "POST /v1/settings/receive-money", "PUT /v1/settings/receive-money/sweep",
		"PUT /v1/settings/receive-money/withdrawals",
	} {
		alwaysOn[r] = "receiving money with Taskiem is a payment rail any business may use; whether it belongs to Money is open (docs/spec/business-areas.md, phase 3)"
	}
	for _, r := range []string{
		"GET /v1/schools/terms/{id}/invoices", "POST /v1/schools/terms/{id}/invoice", "POST /v1/schools/families/{id}/link",
	} {
		alwaysOn[r] = "the Schools area, which the schools package refuses itself when off"
	}
	alwaysOn["POST /v1/forms/{id}/links"] = "links to a form, not business links"
	alwaysOn["POST /v1/voice/commands/{id}/links"] = "a voice note joined to a customer or product (voice_notes.go), not business links"
	for _, r := range []string{"POST /v1/link-preview", "GET /v1/link-preview/{id}/image"} {
		alwaysOn[r] = "previews of web links typed in any chat (people and groups too), not business links"
	}
	for _, r := range []string{
		"POST /v1/payroll/approvers/{user}/link", "POST /v1/payroll/approvers/{user}/link/confirm", "DELETE /v1/payroll/approvers/{user}/link",
	} {
		alwaysOn[r] = "links an approver to their Payrolla user (payroll_connect.go), not business links; payroll is its own permission, not an area"
	}
	alwaysOn["POST /v1/payroll/payslips/{payslip}/link"] = "Payrolla's link to one payslip (payroll_payment.go), not business links"
	alwaysOn["GET /v1/chat-links/{code}"] = "a business's public card for its chat link, read by anyone; whether it takes chats is its own setting"
	alwaysOn["GET /v1/me/storefront-orders"] = "a person's own orders across businesses, found by their phone, not a business's storefront"
	alwaysOn["POST /v1/me/storefront-orders/confirm"] = "a person's own orders across businesses, found by their phone, not a business's storefront"
	alwaysOn["POST /v1/me/chat-link"] = "links a person's own chat account"
	alwaysOn["POST /v1/me/apps/{handle}/link"] = "a person brings the account they have at a company into its app (person_apps_turns.go), not business links"
	alwaysOn["POST /v1/business/apps/{handle}/link"] = "a business brings the account it has at a company into its app (business_apps_inside.go), not business links"
	for _, m := range []string{"GET", "POST"} {
		alwaysOn[m+" /v1/me/chats/{id}/invoices/{invoice}/transfer"] = "a person's own invoice from a business, through the customer door, which checks the business's parts itself (customer.pay)"
	}
	alwaysOn["POST /v1/me/chats/{id}/invoices/{invoice}/declare"] = "a person says they paid their own invoice another way, a card in their chat through the customer door (customer.chat), which checks the business's parts itself"
	alwaysOn["GET /v1/me/chats/{id}/sales/{sale}/invoices/{invoice}/pdf"] = "a person's own invoice of a sale with a business, through the customer door (customer.sales, sales.go): what they bought stays theirs to read"
	alwaysOn["POST /v1/me/chat-link/preview"] = "links a person's own chat account"
	alwaysOn["POST /v1/me/chat-link/refuse"] = "links a person's own chat account"
	alwaysOn["POST /v1/auth/chat/link"] = "a sign-in link sent in chat (chat_signin.go), not business links"
	alwaysOn["POST /v1/auth/chat/link/peek"] = "a sign-in link sent in chat (chat_signin.go), not business links"
	for _, r := range []string{
		"GET /v1/me/link", "POST /v1/me/link", "GET /v1/me/link/qr", "GET /v1/people/links/{code}",
		"GET /v1/person-links/{code}", "GET /v1/person-links/{code}/photo",
	} {
		alwaysOn[r] = "a person's own link (people.go, people-chatting §5.2), not a business's links"
	}
	alwaysOn["GET /v1/app-links/{handle}"] = "what a business's app is, at its link, for anyone (business_app_links.go), not business links"
	for _, r := range []string{
		"GET /v1/me/groups/{id}/link", "POST /v1/me/groups/{id}/link", "DELETE /v1/me/groups/{id}/link", "GET /v1/me/groups/{id}/link/qr",
		"GET /v1/group-links/{code}", "GET /v1/group-links/{code}/photo", "POST /v1/me/group-links/{code}/join",
		"DELETE /v1/me/group-links/{code}/join",
	} {
		alwaysOn[r] = "a people group's invite link (people_groups.go, people-chatting 5b A4), not a business's links"
	}
	for _, r := range []string{
		"GET /v1/me/bills/billers", "GET /v1/me/bills/billers/{id}/products", "POST /v1/me/bills/validate", "POST /v1/me/bills/purchases",
	} {
		alwaysOn[r] = "bills from a person's own wallet on You (you_pay.go, personal-money §5): their money space has Money on, and a business session's parts never gate the person's own money"
	}
}

// TestAreaRoutesAreMapped walks the router: a route whose path names a
// part of the product that can be switched off must be in areaPaths, so a
// route added later under such a name is refused when its area is off, or
// is listed above with the reason it is not.
func TestAreaRoutesAreMapped(t *testing.T) {
	var unmapped []string
	words := []string{"storefront", "stock", "invoice", "money", "bill", "link", "rider", "deliver", "dispatch", "price", "trade", "supplier", "customer-account", "desk"}
	err := chi.Walk((&Server{AllowSignup: true, Ingest: http.NotFoundHandler(), Static: http.NotFoundHandler()}).Handler().(chi.Routes),
		func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
			route = strings.TrimSuffix(route, "/")
			if !strings.HasPrefix(route, "/v1/") || strings.HasPrefix(route, "/v1/embed/") || strings.HasPrefix(route, "/v1/ops/") || strings.HasPrefix(route, "/v1/partner/") {
				return nil
			}
			named := false
			for _, w := range words {
				named = named || strings.Contains(route, w)
			}
			if _, ok := areaOfPath(route); named && !ok && alwaysOn[method+" "+route] == "" {
				unmapped = append(unmapped, method+" "+route)
			}
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(unmapped)
	if len(unmapped) > 0 {
		t.Errorf("routes named for an area but in none (add the path to areaPaths in areas.go, or to alwaysOn with the reason):\n%s", strings.Join(unmapped, "\n"))
	}
}
