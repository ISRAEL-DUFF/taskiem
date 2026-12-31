package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/israel-duff/taskiem/engine/ops"
)

// opsPermissions is what each of the console's routes needs (decision
// 0078): the one place a page or an action is given to roles. A route not
// here is Owners' only, so a new one is closed until someone decides, and
// TestEveryOpsRouteNamesItsPermission fails until they do.
var opsPermissions = map[string]ops.Permission{
	"GET /me":               ops.Signed,
	"POST /auth/logout":     ops.Signed,
	"POST /step-up/options": ops.Signed, // a challenge changes nothing: the write it is for is checked itself

	// Everyone's own (ops_account.go).
	"POST /auth/lock":                    ops.Signed,
	"POST /auth/unlock/options":          ops.Signed,
	"POST /auth/unlock":                  ops.Signed,
	"GET /account":                       ops.Signed,
	"POST /account/passkeys/options":     ops.Signed,
	"POST /account/passkeys":             ops.Signed,
	"POST /account/passkeys/{id}/remove": ops.Signed,
	"POST /account/codes":                ops.Signed, // Owners': taskiem_ops_recovery_make
	"POST /account/sessions/end":         ops.Signed,

	"GET /orders/{reference}":                            ops.WorkView,
	"GET /refunds":                                       ops.WorkView,
	"GET /tenants/{id}/work":                             ops.WorkView,
	"GET /runs/{run}":                                    ops.WorkView,
	"POST /tenants/{id}/approvals/{run}/remind":          ops.WorkHelp,
	"POST /tenants/{id}/connections/{connection}/remind": ops.WorkHelp,
	"POST /tenants/{id}/refunds/remind":                  ops.WorkHelp,

	"GET /tenants/{id}/access":               ops.BusinessInside,
	"POST /tenants/{id}/access":              ops.BusinessInside,
	"POST /tenants/{id}/access/{access}/end": ops.BusinessInside,
	"GET /tenants/{id}/inside/{part}":        ops.BusinessInside,
	"GET /tenants/{id}/inside/{part}/{item}": ops.BusinessInside,

	"GET /tenants/{id}/reach":                     ops.WorkView,
	"GET /tenants/{id}/domains/{domain}/check":    ops.WorkView,
	"GET /forms/{form}":                           ops.WorkView,
	"POST /tenants/{id}/messages/{message}/retry": ops.WorkHelp,
	"POST /tenants/{id}/domains/{domain}/verify":  ops.WorkHelp,
	"POST /tenants/{id}/domains/{domain}/release": ops.WorkHelp,
	"POST /tenants/{id}/page-address/release":     ops.WorkHelp,
	"POST /tenants/{id}/forms/{form}/lift-guard":  ops.WorkHelp,
	"POST /accounts/{id}/unlock-codes":            ops.PersonHelp,
	"POST /accounts/{id}/email-link":              ops.PersonHelp,
	"POST /accounts/{id}/test-push":               ops.PersonHelp,

	"GET /home/totals": ops.Home,
	"GET /home/needs":  ops.Home,

	// The kind of request says who may ask and who may decide
	// (opsRequestKinds); the list shows only those.
	"GET /requests":                  ops.Signed,
	"POST /requests":                 ops.Signed,
	"POST /requests/{id}/{decision}": ops.Signed,

	"GET /staff":                ops.Staff,
	"POST /staff/{id}/off":      ops.Staff,
	"POST /staff/{id}/link":     ops.Staff,
	"POST /staff/{id}/reset":    ops.Staff,
	"POST /catalogue/reviewers": ops.Staff,

	"GET /catalogue/queue":                       ops.ConnectorsView,
	"GET /catalogue/submissions/{id}":            ops.ConnectorsView,
	"POST /catalogue/submissions/{id}/review":    ops.ConnectorsView, // the reviewer list decides who
	"GET /catalogue/reviewers":                   ops.ConnectorsView,
	"GET /catalogue/publishers":                  ops.ConnectorsManage,
	"POST /catalogue/publishers/{slug}/{action}": ops.ConnectorsManage,
	"POST /catalogue/revoke":                     ops.ConnectorsManage,

	"GET /status/incidents":               ops.StatusView,
	"POST /status/incidents":              ops.StatusManage,
	"POST /status/incidents/{id}/updates": ops.StatusManage,
	"GET /voice":                          ops.HealthView,

	"GET /tenants":                ops.BusinessView,
	"GET /tenants/{id}":           ops.BusinessView,
	"POST /tenants/{id}/{action}": ops.BusinessSuspend,

	"POST /tenants/{id}/trial":              ops.TrialExtend,
	"POST /tenants/{id}/plan/free":          ops.PlanChange,
	"POST /tenants/{id}/plan/next":          ops.PlanChange,
	"POST /tenants/{id}/limits":             ops.LimitRaise, // a large raise is asked for (opsRequestKinds)
	"POST /tenants/{id}/limits/{raise}/end": ops.LimitRaise,

	"POST /accounts/find":                        ops.PersonView,
	"GET /signups":                               ops.PersonView,
	"POST /signups/find":                         ops.PersonView,
	"GET /signups/stops":                         ops.PersonView,
	"POST /signups/{action}":                     ops.Trust,
	"GET /contact-stops":                         ops.Trust,
	"GET /tenants/{id}/contact":                  ops.BusinessView,
	"POST /tenants/{id}/contact/{what}/{action}": ops.Trust,
	"POST /keys/find":                            ops.Keys,
	"POST /keys/{id}/revoke":                     ops.Keys,
	"GET /tenants/{id}/school":                   ops.WorkView,
	"POST /accounts/{id}":                        ops.PersonView,

	"GET /accounts/locked":                ops.AccountLock,
	"POST /accounts/{id}/lock":            ops.AccountLock, // unlocking is asked for (opsRequestKinds)
	"POST /accounts/{id}/pay-ways/remove": ops.AccountLock,
	"POST /accounts/{id}/recovery/stop":   ops.AccountLock,
	"POST /accounts/{id}/recovery/resend": ops.PersonHelp,

	"GET /data-requests":              ops.DataRequests,
	"POST /data-requests":             ops.DataRequests,
	"POST /data-requests/{id}/look":   ops.DataRequests,
	"POST /data-requests/{id}/warn":   ops.DataRequests,
	"POST /data-requests/{id}/answer": ops.DataRequests,
	"POST /data-requests/{id}/close":  ops.DataRequests,
	"POST /accounts/{id}/keep-number": ops.DataRequests,

	"GET /cases":              ops.CaseView,
	"POST /cases":             ops.CaseManage,
	"GET /cases/{id}":         ops.CaseView,
	"POST /cases/{id}/reply":  ops.CaseManage,
	"POST /cases/{id}/note":   ops.CaseManage,
	"POST /cases/{id}/assign": ops.CaseManage,
	"POST /cases/{id}/close":  ops.CaseManage,
	"POST /cases/{id}/reopen": ops.CaseManage,
	"GET /notes/{kind}/{id}":  ops.CaseView, // and that page's own permission (opsNoteAbout)
	"POST /notes/{kind}/{id}": ops.CaseManage,
	"POST /note/{id}/remove":  ops.CaseManage,

	"GET /health/jobs":                     ops.HealthView, // why one fails, for HealthManage
	"POST /health/jobs/{job}/off":          ops.HealthManage,
	"GET /health/channels":                 ops.HealthView, // why one fails, for HealthManage
	"POST /health/channels/{channel}/off":  ops.HealthManage,
	"GET /health/numbers":                  ops.HealthView,
	"POST /health/numbers/{id}/stop":       ops.HealthManage, // on again is asked for (opsRequestKinds)
	"GET /health/templates":                ops.HealthView,
	"POST /health/templates/check":         ops.HealthManage,
	"POST /health/templates/{name}/submit": ops.HealthManage,
	"GET /health/stuck":                    ops.HealthView,
	"POST /health/stuck/{kind}/{id}/again": ops.HealthManage,
	"GET /health/services":                 ops.HealthView, // why a key fails, for HealthManage

	"GET /costs":         ops.CostsView,
	"POST /costs/prices": ops.CostsManage,
	// How trials, areas and quiet businesses go; which ones by name needs
	// the business (ops_growth.go).
	"GET /growth":       ops.GrowthView,
	"GET /growth/quiet": ops.BusinessView,
	// What everyone is told in the app (announcements.go).
	"GET /announcements":            ops.Announce,
	"POST /announcements/{id}/stop": ops.Announce,
	// What Taskiem says in each language (ops_translations.go); checking a
	// sheet changes nothing.
	"GET /translations":                       ops.Translate,
	"GET /translations/{language}/sheet.xlsx": ops.Translate,
	"POST /translations/{language}/check":     ops.Translate,
	"POST /translations/{language}/load":      ops.Translate,
	"POST /translations/loads/{id}/undo":      ops.Translate,
	// The ready workflows (ops_workflow_templates.go).
	"GET /workflow-templates":            ops.Templates,
	"POST /workflow-templates/{id}/hide": ops.Templates,
	"POST /workflow-templates/{id}/show": ops.Templates,
	// The terms and the privacy notice (legal.go).
	"GET /legal":                ops.Legal,
	"POST /legal/preview":       ops.Legal,
	"POST /legal/{id}/withdraw": ops.Legal,
	// Public holidays (ops_holidays.go), and how reading payouts goes
	// (ops_payout_reads.go).
	"GET /holidays":               ops.Holidays,
	"POST /holidays/{day}/add":    ops.Holidays,
	"POST /holidays/{day}/remove": ops.Holidays,
	"GET /payout-reads":           ops.PayoutReads,
	// The phone app's versions (ops_app_versions.go).
	"GET /app-versions":        ops.AppVersions,
	"POST /app-versions/lower": ops.AppVersions,
	// Partners and their embedded apps (ops_partners.go), how the review
	// queues go (ops_moderation_figures.go), and what came from Taskiem's own
	// website (ops_website.go).
	"GET /partners":                   ops.Partners,
	"GET /partners/{id}":              ops.Partners,
	"POST /partners/{id}/off":         ops.Partners,
	"POST /embed-apps/{id}/off":       ops.Partners,
	"GET /moderation-figures":         ops.ModerationFigures,
	"GET /website/{list}":             ops.Website,
	"POST /website/{list}/{row}/done": ops.Website,
	"POST /website/{list}/{row}/undo": ops.Website,

	"GET /switches":      ops.HealthView,
	"POST /switches/off": ops.HealthManage, // a service off, and any back on, are asked for (opsRequestKinds)

	"GET /subscriptions":                    ops.Revenue,
	"GET /payments":                         ops.Revenue,
	"GET /payments/{id}":                    ops.Revenue,
	"POST /payments/{id}/count":             ops.BillingManage,
	"POST /payments/{id}/refunds/{refund}":  ops.Refund,
	"GET /months/{month}":                   ops.BillingManage,
	"GET /months/{month}/{file}":            ops.BillingManage,
	"POST /months/{month}/close":            ops.BillingManage,
	"GET /invoices":                         ops.Revenue,
	"GET /invoices/{id}":                    ops.Revenue,
	"GET /invoices/{id}/pdf":                ops.Revenue,
	"POST /invoices/{id}/send":              ops.BillingRemind,
	"POST /invoices/{id}/cancel":            ops.BillingManage,
	"POST /invoices/{id}/credit":            ops.BillingManage,
	"GET /invoices/{id}/notes/{note}/pdf":   ops.Revenue,
	"POST /invoices/{id}/notes/{note}/send": ops.BillingRemind,
	"GET /billing-emails":                   ops.Revenue,
	"GET /tenants/{id}/reminder":            ops.Revenue,
	"POST /tenants/{id}/reminder":           ops.BillingRemind,
	"GET /invoice-issuer":                   ops.Revenue,
	"POST /invoice-issuer":                  ops.BillingManage,

	"GET /records":                   ops.MoneyAlarms,
	"POST /records/check":            ops.MoneyAlarms,
	"GET /money/alarms":              ops.MoneyAlarms,
	"POST /money/alarms/{id}/close":  ops.MoneyAlarms,
	"POST /money/alarms/{id}/look":   ops.MoneyAlarms, // sending it back is asked for (opsRequestKinds)
	"POST /money/alarms/{id}/record": ops.MoneyAlarms,
	"GET /money/stuck":               ops.MoneyAlarms,
	"POST /money/stuck/{run}/check":  ops.MoneyAlarms, // settling one is asked for (opsRequestKinds)
	"GET /money/health":              ops.HealthView,
	"GET /money/wallets":             ops.WalletView,
	"GET /money/holds":               ops.WalletView,
	"POST /money/holds":              ops.PayoutsHold,
	"GET /money/frozen":              ops.WalletView,
	"GET /tenants/{id}/closing":      ops.BusinessView,
	"GET /tenants/{id}/owners":       ops.BusinessView,
	"POST /tenants/{id}/owners/stop": ops.AccountLock,
	"POST /money/frozen":             ops.AccountFreeze,

	"GET /tenants/{id}/wallet":            ops.WalletView,
	"POST /tenants/{id}/wallet/number":    ops.WalletHelp,
	"POST /tenants/{id}/wallet/read-back": ops.WalletHelp,

	"GET /purchases":                      ops.WalletView,
	"POST /purchases/find":                ops.WalletView,
	"GET /purchases/{id}":                 ops.WalletView,
	"POST /purchases/{id}/look":           ops.WalletHelp,
	"POST /purchases/{id}/token":          ops.WalletHelp,
	"GET /rider-pay":                      ops.WalletView,
	"POST /tenants/{id}/rider-pay/remind": ops.WalletHelp,

	"GET /storefront-reviews":                  ops.Trust,
	"GET /storefront-reviews/{id}":             ops.Trust,
	"GET /storefront-reviews/{id}/image":       ops.Trust,
	"POST /storefront-reviews/{id}/{decision}": ops.Trust,
	"GET /reports":                             ops.Trust,
	"POST /reports/{id}/{action}":              ops.Trust,
	"GET /review-work/{kind}/{id}":             ops.Trust,
	"POST /review-work/{kind}/{id}/note":       ops.Trust,
	"POST /review-work/{kind}/{id}/{action}":   ops.Trust,
	"POST /review-note/{id}/remove":            ops.Trust,
	"GET /photos":                              ops.Trust,
	"POST /photos/seen":                        ops.Trust,
	"GET /photos/{id}/image":                   ops.Trust,
	"POST /photos/{id}/{action}":               ops.Trust,
	"GET /discover/{tenant}":                   ops.Trust,
	"POST /storefronts/{tenant}/{action}":      ops.Trust,
	"GET /forms":                               ops.Trust,
	"POST /forms/{id}/{action}":                ops.Trust,
	"POST /tenants/{id}/verification/remove":   ops.Trust,
	"POST /discover/{tenant}/{action}":         ops.Trust,
	"GET /apps":                                ops.Trust,
	"POST /apps/{tenant}/{action}":             ops.Trust,
	"GET /app-listings":                        ops.Trust,
	"POST /app-listings/{tenant}/{action}":     ops.Trust,
	"GET /agents":                              ops.Trust,
	"POST /agents":                             ops.Trust,
	"GET /agents/{id}/businesses":              ops.Trust,
	"GET /agents/{id}/visits":                  ops.Trust,
	"POST /agents/{id}/undo":                   ops.Trust,
	"POST /agents/{id}/{action}":               ops.Trust,

	"GET /people/overview":                     ops.Trust,
	"GET /people/reports":                      ops.Trust,
	"GET /people/reports/{id}":                 ops.Trust,
	"GET /people/reports/{id}/files/{message}": ops.Trust,
	"POST /people/reports/{id}/review":         ops.Trust,
	"GET /customer-reports":                    ops.Trust,
	"GET /customer-reports/{id}":               ops.Trust,
	"POST /customer-reports/{id}/review":       ops.Trust,
	"GET /people/held":                         ops.Trust,
	"GET /people/held/{id}":                    ops.Trust,
	"GET /people/held/{id}/file":               ops.Trust,
	"POST /people/held/{id}/{decision}":        ops.Trust,
	"GET /people/verdicts":                     ops.Trust,
	"GET /people/persons/{id}":                 ops.Trust,
	"POST /people/persons/{id}/actions":        ops.Trust,
	"POST /people/actions/{id}/lift":           ops.Trust,
	"GET /people/appeals":                      ops.Trust,
	"POST /people/appeals/{id}/{decision}":     ops.Trust,
	"GET /people/storage":                      ops.Trust,
	"GET /people/groups/{id}":                  ops.Trust,
	"POST /people/groups/{id}/actions":         ops.Trust,

	"GET /lawful-requests":               ops.Lawful,
	"POST /lawful-requests":              ops.Lawful,
	"GET /lawful-requests/{id}":          ops.Lawful,
	"POST /lawful-requests/{id}/approve": ops.Lawful,
	"POST /lawful-requests/{id}/refuse":  ops.Lawful,
	"POST /lawful-requests/{id}/told":    ops.Lawful,
	"POST /lawful-requests/{id}/export":  ops.Lawful,

	"GET /explore/featured":           ops.FeaturedRow,
	"POST /explore/featured":          ops.FeaturedRow,
	"POST /explore/featured/{id}/end": ops.FeaturedRow,

	"GET /audit":        ops.AuditMoney, // all of it with AuditView (opsAudit)
	"GET /audit/verify": ops.AuditView,
	"GET /audit/export": ops.AuditView,
}

// opsAllowed refuses a request the operator's roles do not include, and
// keeps the refusal in the platform chain: the console shows nobody a page
// they may not open, so someone reached for it.
func (s *Server) opsAllowed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o := operatorFrom(r.Context())
		route := r.Method + " " + strings.TrimPrefix(chi.RouteContext(r.Context()).RoutePattern(), "/v1/ops")
		p := opsPermissions[route]
		ok := ops.Can(o.Roles, p)
		if !ok && p == ops.ConnectorsView {
			var err error
			if ok, err = s.opsReviewer(r.Context(), o.Email); err != nil {
				s.fail(w, r, err)
				return
			}
		}
		if !ok {
			s.opsRefuse(w, r, p)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// opsRefuse answers someone whose roles do not include p, and records it.
func (s *Server) opsRefuse(w http.ResponseWriter, r *http.Request, p ops.Permission) {
	if err := ops.Audit(r.Context(), s.Store.Pool, operatorFrom(r.Context()).Actor(), "ops.refused", r.URL.Path, map[string]any{"method": r.Method, "needs": p}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusForbidden, map[string]any{"error": "Your role does not include this. An Owner can change it.", "needs": p})
}

// opsReviewer reports whether email is on the connector reviewer list.
func (s *Server) opsReviewer(ctx context.Context, email string) (bool, error) {
	var is bool
	err := s.Store.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM taskiem_catalogue_reviewers() WHERE email = $1)`, email).Scan(&is)
	return is, err
}
