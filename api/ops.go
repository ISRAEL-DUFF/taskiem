package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/oidc"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// The operator console's identity (decision 0027, docs/operator-console.md):
// Taskiem's operators sign in to /v1/ops with a passkey (or single sign-on
// from a configured issuer), get a session of their own (a cookie scoped
// to /v1/ops, four hours by default), and prove their passkey again for
// every write. What each may see and do is their roles' (ops_roles.go).
// Operator sessions are never accepted on tenant routes, and
// tenant sessions and keys never on operator routes.

// OpsSettings turns the operator console on.
type OpsSettings struct {
	// SessionTTL is how long an operator session lasts (TASKIEM_OPS_SESSION_TTL,
	// default four hours, at most eight).
	SessionTTL time.Duration
	// OIDC is single sign-on for operators from one issuer
	// (TASKIEM_OPS_OIDC_*); nil is passkeys only.
	OIDC *OpsOIDC
	// GrafanaURL is where the platform's dashboards are (TASKIEM_GRAFANA_URL),
	// linked to from Background jobs; empty links nowhere.
	GrafanaURL string
}

// OpsOIDC is the one identity provider operators may sign in with. Only
// existing operators sign in; the first sign-in pins the subject.
type OpsOIDC struct {
	Name         string // shown on the sign-in button
	Issuer       string
	ClientID     string
	ClientSecret string
}

const (
	opsCookie       = "taskiem_ops_session"
	opsCookiePath   = "/v1/ops"
	opsSSOCookie    = "taskiem_ops_sso"
	opsTokenPrefix  = "tsk_ops_"
	opsDefaultTTL   = 4 * time.Hour
	opsMaxTTL       = 8 * time.Hour
	opsSSORequestTT = 10 * time.Minute
)

func (o *OpsSettings) ttl() time.Duration {
	if o == nil || o.SessionTTL <= 0 {
		return opsDefaultTTL
	}
	return min(o.SessionTTL, opsMaxTTL)
}

// Operator is a signed-in operator.
type Operator struct {
	ID         uuid.UUID  `json:"id"`
	Email      string     `json:"email"`
	Name       string     `json:"name"`
	AuthMethod string     `json:"auth_method"`
	ExpiresAt  time.Time  `json:"expires_at"`
	Roles      []ops.Role `json:"roles"`
	token      string
}

// Actor is how the operator is recorded in audit chains and status
// updates.
func (o *Operator) Actor() string { return "operator:" + o.Email }

type operatorCtxKey struct{}

func operatorFrom(ctx context.Context) *Operator {
	o, _ := ctx.Value(operatorCtxKey{}).(*Operator)
	return o
}

func (s *Server) opsRoutes(r chi.Router) {
	r.Use(s.opsOn)
	r.Get("/auth/config", s.opsAuthConfig)
	r.Post("/auth/passkey/options", s.opsLoginOptions)
	r.Post("/auth/passkey", s.opsPasskeyLogin)
	r.Post("/auth/enrol/options", s.opsEnrolOptions)
	r.Post("/auth/enrol", s.opsEnrol)
	r.Get("/auth/sso/start", s.opsSSOStart)
	r.Get("/auth/sso/callback", s.opsSSOCallback)
	r.Post("/auth/recover", s.opsRecover) // an Owner's recovery code (ops_account.go)
	r.Group(func(r chi.Router) {
		r.Use(s.operatorAuth, s.opsAllowed, s.opsRecordViews)
		r.Get("/me", s.opsMe)
		r.Post("/auth/logout", s.opsLogout)
		r.Post("/step-up/options", s.opsStepUpOptions)
		r.Post("/auth/lock", s.opsLock) // half an hour without use (ops_account.go)
		r.Post("/auth/unlock/options", s.opsUnlockOptions)
		r.Post("/auth/unlock", s.opsUnlock)
		r.Get("/account", s.opsAccountMine) // one's own passkeys and ways back in
		r.Post("/account/passkeys/options", s.opsPasskeyOptions)
		r.Post("/account/passkeys", s.opsPasskeyAdd)
		r.Post("/account/passkeys/{id}/remove", s.opsPasskeyRemove)
		r.Post("/account/codes", s.opsCodes)
		r.Post("/account/sessions/end", s.opsSessionsEnd)
		r.Get("/requests", s.opsRequests) // what takes two people (ops_requests.go)
		r.Post("/requests", s.opsAsk)
		r.Post("/requests/{id}/{decision}", s.opsDecide)
		r.Get("/staff", s.opsStaff) // who works here (ops_staff.go)
		r.Post("/staff/{id}/off", s.opsStaffOff)
		r.Post("/staff/{id}/link", s.opsStaffLink)
		r.Post("/staff/{id}/reset", s.opsStaffReset)
		r.Get("/catalogue/queue", s.opsQueue)
		r.Get("/catalogue/submissions/{id}", s.opsSubmission)
		r.Post("/catalogue/submissions/{id}/review", s.opsReview)
		r.Post("/catalogue/revoke", s.opsRevoke)
		r.Get("/catalogue/publishers", s.opsPublishers)
		r.Post("/catalogue/publishers/{slug}/{action}", s.opsPublisherAction)
		r.Get("/catalogue/reviewers", s.opsReviewers)
		r.Post("/catalogue/reviewers", s.opsSetReviewer)
		r.Get("/status/incidents", s.opsIncidents)
		r.Post("/status/incidents", s.opsOpenIncident)
		r.Post("/status/incidents/{id}/updates", s.opsUpdateIncident)
		r.Get("/storefront-reviews", s.opsReviews) // the review queue, reports and suspension (trust.go)
		r.Get("/storefront-reviews/{id}", s.opsStorefrontReview)
		r.Get("/storefront-reviews/{id}/image", s.opsReviewImage)
		r.Post("/storefront-reviews/{id}/{decision}", s.opsDecideReview)
		r.Get("/reports", s.opsReports)
		r.Get("/review-work/{kind}/{id}", s.opsReviewWork) // who handles one, and notes on it (ops_queue.go)
		r.Post("/review-work/{kind}/{id}/note", s.opsReviewNoteAdd)
		r.Post("/review-work/{kind}/{id}/{action}", s.opsReviewTake)
		r.Post("/review-note/{id}/remove", s.opsReviewNoteRemove)
		r.Get("/photos", s.opsPhotos)
		r.Post("/photos/seen", s.opsPhotosSeen)
		r.Get("/photos/{id}/image", s.opsPhotoImage)
		r.Post("/photos/{id}/{action}", s.opsPhotoDecide)
		r.Post("/reports/{id}/{action}", s.opsReportAction)
		r.Post("/storefronts/{tenant}/{action}", s.opsStorefrontAction)
		r.Get("/forms", s.opsForms) // hosted forms, stopped and restored (trust_forms.go)
		r.Post("/forms/{id}/{action}", s.opsFormAction)
		r.Post("/tenants/{id}/verification/remove", s.opsUnverify)
		r.Get("/agents", s.opsAgents) // field agents (agents.go)
		r.Post("/agents", s.opsAddAgent)
		r.Get("/agents/{id}/businesses", s.opsAgentBusinesses)
		r.Get("/agents/{id}/visits", s.opsAgentVisits)
		r.Post("/agents/{id}/undo", s.opsAgentUndo)
		r.Post("/agents/{id}/{action}", s.opsAgentAction)
		r.Get("/tenants", s.opsTenants)
		r.Get("/tenants/{id}", s.opsTenant)
		r.Post("/tenants/{id}/{action}", s.opsTenantAction)
		r.Post("/tenants/{id}/trial", s.opsTrialExtend)
		r.Post("/tenants/{id}/plan/free", s.opsPlanGive)
		r.Post("/tenants/{id}/plan/next", s.opsPlanNext)
		r.Post("/tenants/{id}/limits", s.opsLimitRaise)
		r.Post("/tenants/{id}/limits/{raise}/end", s.opsLimitEnd)
		s.opsFeaturedRoutes(r) // Explore's Featured row (explore_ops.go)
		r.Get("/discover/{tenant}", s.opsDiscoverStanding)
		r.Post("/discover/{tenant}/{action}", s.opsDiscoverAction) // Discover's listings (discover.go)
		r.Post("/accounts/find", s.opsFindPerson)                  // a person who wrote to Taskiem (ops_accounts.go)
		r.Post("/accounts/{id}", s.opsAccount)
		r.Post("/accounts/{id}/keep-number", s.opsKeepNumber)
		s.opsWalletRoutes(r)            // wallets, as a whole and a business's (ops_wallet.go)
		s.opsBillRoutes(r)              // airtime and bills, and riders' pay (ops_bills.go)
		s.opsHoldRoutes(r)              // payments out on hold (ops_holds.go)
		s.opsOwnerRoutes(r)             // a lost owner replaced (ops_owners.go)
		s.opsFrozenRoutes(r)            // frozen bank accounts (ops_frozen.go)
		s.opsWorkRoutes(r)              // a business's automation (ops_work.go)
		r.Get("/signups", s.opsSignups) // how many sign up, and why one could not (ops_signups.go)
		r.Post("/signups/find", s.opsFindSignup)
		r.Get("/signups/stops", s.opsSignupStops) // what may not sign up (ops_signup_stops.go)
		r.Post("/signups/{action}", s.opsSignupStop)
		r.Get("/contact-stops", s.opsStops) // offers and requests to connect, stopped (ops_contact.go)
		r.Get("/tenants/{id}/contact", s.opsContact)
		r.Post("/tenants/{id}/contact/{what}/{action}", s.opsContactStop)
		r.Post("/keys/find", s.opsFindKey) // a leaked API key (ops_keys.go)
		r.Post("/keys/{id}/revoke", s.opsRevokeKey)
		r.Get("/tenants/{id}/school", s.opsSchool) // a school's set-up and money (ops_school.go)
		s.opsInsideRoutes(r)                       // one part of it, when its owner says yes (ops_inside.go)
		s.opsLockRoutes(r)                         // locking an account (ops_locks.go)
		s.opsRecoveryRoutes(r)                     // getting someone back in (ops_recovery.go)
		s.opsReachRoutes(r)                        // its messages, domains and forms, and one person's codes (ops_reach.go)
		s.opsOrderRoutes(r)                        // finding an order, and refunds owed (ops_orders.go)
		r.Get("/cases", s.opsCases)                // who asked for help (ops_cases.go)
		r.Post("/cases", s.opsCaseOpen)
		r.Get("/cases/{id}", s.opsCase)
		r.Post("/cases/{id}/reply", s.opsCaseReply)
		r.Post("/cases/{id}/note", s.opsCaseNote)
		r.Post("/cases/{id}/assign", s.opsCaseAssign)
		r.Post("/cases/{id}/close", s.opsCaseState(true))
		r.Post("/cases/{id}/reopen", s.opsCaseState(false))
		r.Get("/notes/{kind}/{id}", s.opsNotes)
		r.Post("/notes/{kind}/{id}", s.opsNoteAdd)
		r.Post("/note/{id}/remove", s.opsNoteRemove)
		s.opsRefundRoutes(r)                     // their payments, and sending one back (ops_refunds.go)
		s.opsMonthRoutes(r)                      // a month with its VAT, for the accountant (ops_months.go)
		s.opsCreditRoutes(r)                     // giving some of an invoice back, and reminders (ops_credits.go)
		s.opsInvoiceRoutes(r)                    // what businesses pay Taskiem (ops_invoices.go)
		s.opsRecordRoutes(r)                     // the daily check of the records (ops_records.go)
		r.Get("/money/alarms", s.opsMoneyAlarms) // what is wrong with money (ops_money.go)
		r.Post("/money/alarms/{id}/close", s.opsMoneyAlarmClose)
		r.Post("/money/alarms/{id}/look", s.opsMoneyLook) // ops_returns.go
		r.Post("/money/alarms/{id}/record", s.opsMoneyRecord)
		s.opsSwitchRoutes(r) // the emergency switches (ops_switches.go)
		// How many trials pay, what is used, who goes quiet (ops_growth.go).
		r.Get("/growth", s.opsGrowth)
		r.Get("/growth/quiet", s.opsQuiet)
		s.opsAnnouncementRoutes(r)     // what everyone is told in the app (announcements.go)
		s.opsTranslationRoutes(r)      // what native speakers check (ops_translations.go)
		s.opsWorkflowTemplateRoutes(r) // the ready workflows (ops_workflow_templates.go)
		s.opsLegalRoutes(r)            // the terms and the privacy notice (legal.go)
		s.opsHolidayRoutes(r)          // public holidays (ops_holidays.go)
		s.opsAppVersionRoutes(r)       // the phone app's versions (ops_app_versions.go)
		r.Get("/payout-reads", s.opsPayoutReads)
		s.opsPartnerRoutes(r) // partners and their embedded apps (ops_partners.go)
		s.opsWebsiteRoutes(r) // the waiting list and messages from the website (ops_website.go)
		r.Get("/moderation-figures", s.opsModerationFigures)
		s.opsHealthRoutes(r) // jobs, queues and backups (ops_health.go)
		s.opsStuckRoutes(r)
		s.opsCostRoutes(r)    // work that waits, connected services (ops_stuck.go)
		s.opsChannelRoutes(r) // WhatsApp, texts, email and the others (ops_channels.go)
		r.Get("/money/stuck", s.opsStuckPayments)
		r.Post("/money/stuck/{run}/check", s.opsStuckCheck)
		r.Get("/data-requests", s.opsDataRequests) // what people asked about their data (ops_data.go)
		r.Post("/data-requests", s.opsDataRequestAdd)
		r.Post("/data-requests/{id}/look", s.opsDataRequestLook)
		r.Post("/data-requests/{id}/warn", s.opsDataRequestWarn)
		r.Post("/data-requests/{id}/answer", s.opsDataRequestAnswer)
		r.Post("/data-requests/{id}/close", s.opsDataRequestClose)
		r.Get("/home/totals", s.opsHomeTotals)
		r.Get("/home/needs", s.opsHomeNeeds)
		r.Get("/apps", s.opsApps) // business apps: the checks (ops_apps.go)
		r.Post("/apps/{tenant}/{action}", s.opsAppAction)
		r.Get("/app-listings", s.opsAppListings) // its place in Discover
		r.Post("/app-listings/{tenant}/{action}", s.opsAppListingAction)
		s.opsPeopleRoutes(r)        // people chats' safety and lawful requests (ops_people.go, lawful.go)
		r.Get("/voice", s.opsVoice) // how voice commands do, in numbers (voice_measure.go)
		r.Get("/audit", s.opsAudit)
		r.Get("/audit/verify", s.opsAuditVerify)
		r.Get("/audit/export", s.opsAuditExport)
	})
}

// opsOn answers 404 for every operator route when the console is off.
func (s *Server) opsOn(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Ops == nil {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// opsUnrecorded are the pages opsRecordViews leaves out: one's own, and
// those that record themselves.
var opsUnrecorded = map[string]bool{
	"/me":           true, // one's own session, asked for all the time
	"/account":      true, // one's own passkeys
	"/audit/export": true, // audit.export
	"/tenants/{id}": true, // tenant.view
}

// opsRecordViews records every operator read in the platform chain before
// it is answered (threat model B19: "every sign-in, write and tenant view"),
// so what staff looked at, a business's photos or a tenant list, is on the
// record; a view that cannot be recorded is not served. Only opsUnrecorded is
// left out, by its whole pattern: a page under one of them is recorded.
func (s *Server) opsRecordViews(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route := strings.TrimPrefix(chi.RouteContext(r.Context()).RoutePattern(), "/v1/ops")
		if r.Method == http.MethodGet && !opsUnrecorded[route] {
			o := operatorFrom(r.Context())
			detail := map[string]any{}
			if r.URL.RawQuery != "" {
				detail["query"] = r.URL.RawQuery
			}
			if err := ops.Audit(r.Context(), s.Store.Pool, o.Actor(), "ops.view", r.URL.Path, detail); err != nil {
				s.fail(w, r, err)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// operatorAuth admits an operator's session cookie and nothing else: an
// Authorization header (a tenant's session or API key, a status token) is
// refused outright, so no tenant credential ever reaches these routes.
func (s *Server) operatorAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			writeErr(w, http.StatusUnauthorized, "the operator console takes an operator session only, never a tenant's credentials")
			return
		}
		c, err := r.Cookie(opsCookie)
		if err != nil || !strings.HasPrefix(c.Value, opsTokenPrefix) {
			writeErr(w, http.StatusUnauthorized, "operator sign-in required")
			return
		}
		o, locked := Operator{token: c.Value}, false
		err = s.Store.Pool.QueryRow(r.Context(), `SELECT operator_id, email, name, auth_method, expires_at, roles, locked FROM taskiem_ops_session_use($1, make_interval(secs => $2))`,
			ops.HashToken(c.Value), ops.IdleLock.Seconds()).Scan(&o.ID, &o.Email, &o.Name, &o.AuthMethod, &o.ExpiresAt, &o.Roles, &locked)
		if errors.Is(err, pgx.ErrNoRows) {
			s.clearOpsCookie(w)
			writeErr(w, http.StatusUnauthorized, "operator sign-in required")
			return
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get(csrfHeader) == "" {
			writeErr(w, http.StatusForbidden, "missing "+csrfHeader+" header")
			return
		}
		if locked && !opsWhileLocked[strings.TrimPrefix(r.URL.Path, opsCookiePath)] {
			writeJSON(w, http.StatusLocked, map[string]any{"error": "The console locked because it was not used for a while. Open it again with your passkey.", "locked": true, "email": o.Email})
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), operatorCtxKey{}, &o)))
	})
}

func (s *Server) opsAuthConfig(w http.ResponseWriter, _ *http.Request) {
	out := map[string]any{"passkeys": s.WebAuthn.RPID != "" && len(s.WebAuthn.Origins) > 0, "sso": s.Ops.OIDC != nil,
		"session_minutes": int(s.Ops.ttl().Minutes())}
	if s.Ops.OIDC != nil {
		out["sso_name"] = s.Ops.OIDC.Name
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) opsMe(w http.ResponseWriter, r *http.Request) {
	o := operatorFrom(r.Context())
	reviewer, err := s.opsReviewer(r.Context(), o.Email)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	can := ops.Permissions(o.Roles)
	if reviewer && !slices.Contains(can, ops.ConnectorsView) {
		can = append(can, ops.ConnectorsView)
	}
	st, err := ops.StandingOf(r.Context(), s.Store.Pool, o.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"operator": o, "reviewer": reviewer, "can": can, "alone": st.Alone, "lock_minutes": int(ops.IdleLock.Minutes())})
}

// --- sessions ---

// startOpsSession signs an operator in: a new token, kept hashed, in an
// HttpOnly cookie sent only to /v1/ops (never to tenant routes), and an
// entry in the platform audit chain.
func (s *Server) startOpsSession(w http.ResponseWriter, r *http.Request, operator uuid.UUID, method string) error {
	tok := opsTokenPrefix + newToken()
	ttl := s.Ops.ttl()
	ctx := r.Context()
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_ops_session_start($1, $2, $3, make_interval(secs => $4), $5)`,
		ops.HashToken(tok), operator, method, ttl.Seconds(), clientIP(r)); err != nil {
		return err
	}
	var email string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT email FROM taskiem_ops_session($1)`, ops.HashToken(tok)).Scan(&email); err != nil {
		return err
	}
	if err := ops.Audit(ctx, s.Store.Pool, "operator:"+email, "operator.sign_in", email, map[string]any{"method": method, "ip": clientIP(r)}); err != nil {
		return err
	}
	//nolint:gosec // Secure is configuration: off only for plain-HTTP local development.
	http.SetCookie(w, &http.Cookie{Name: opsCookie, Value: tok, Path: opsCookiePath, HttpOnly: true, Secure: s.SecureCookies,
		SameSite: http.SameSiteStrictMode, MaxAge: int(ttl.Seconds())})
	return nil
}

func (s *Server) clearOpsCookie(w http.ResponseWriter) {
	//nolint:gosec // as in startOpsSession
	http.SetCookie(w, &http.Cookie{Name: opsCookie, Value: "", Path: opsCookiePath, MaxAge: -1, HttpOnly: true, Secure: s.SecureCookies, SameSite: http.SameSiteStrictMode})
}

func (s *Server) opsLogout(w http.ResponseWriter, r *http.Request) {
	o := operatorFrom(r.Context())
	if _, err := s.Store.Pool.Exec(r.Context(), `SELECT taskiem_ops_session_end($1)`, ops.HashToken(o.token)); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := ops.Audit(r.Context(), s.Store.Pool, o.Actor(), "operator.sign_out", o.Email, nil); err != nil {
		s.fail(w, r, err)
		return
	}
	s.clearOpsCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// --- passkeys ---

// opsChallenge issues a single-use operator challenge. A step-up challenge
// carries its scope's hash in its last 16 bytes, as tenants' do (S35).
func (s *Server) opsChallenge(ctx context.Context, purpose string, operator *uuid.UUID, scope string) ([]byte, error) {
	ch := webauthn.NewChallenge()
	var sc *string
	if scope != "" {
		sum := sha256.Sum256([]byte(scope))
		copy(ch[16:], sum[:16])
		sc = &scope
	}
	_, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_ops_challenge_issue($1, $2, $3, make_interval(secs => $4), $5)`, ch, purpose, operator, challengeTTL.Seconds(), sc)
	return ch, err
}

func (s *Server) opsTakeChallenge(ctx context.Context, clientData []byte, purpose string, operator *uuid.UUID, scope string) ([]byte, error) {
	ch, err := challengeOf(clientData)
	if err != nil {
		return nil, err
	}
	var sc *string
	if scope != "" {
		if sum := sha256.Sum256([]byte(scope)); !bytes.Equal(ch[16:], sum[:16]) {
			return nil, errPasskey
		}
		sc = &scope
	}
	var owner *uuid.UUID
	err = s.Store.Pool.QueryRow(ctx, `SELECT operator_id FROM taskiem_ops_challenge_take($1, $2, $3)`, ch, purpose, sc).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errPasskey
	}
	if err != nil {
		return nil, err
	}
	if operator != nil && (owner == nil || *owner != *operator) {
		return nil, errPasskey
	}
	return ch, nil
}

// opsVerifyPasskey checks an operator's assertion; with operator set the
// credential must be theirs, with scope set the challenge must be for it.
func (s *Server) opsVerifyPasskey(ctx context.Context, c credentialJSON, purpose string, operator *uuid.UUID, scope string) (uuid.UUID, error) {
	id, clientData, err := c.decode()
	if err != nil {
		return uuid.Nil, err
	}
	authData, err1 := b64.DecodeString(c.Response.AuthenticatorData)
	sig, err2 := b64.DecodeString(c.Response.Signature)
	if err1 != nil || err2 != nil {
		return uuid.Nil, fmt.Errorf("%w: bad assertion", errBadRequest)
	}
	ch, err := s.opsTakeChallenge(ctx, clientData, purpose, operator, scope)
	if err != nil {
		return uuid.Nil, err
	}
	var owner uuid.UUID
	var cred webauthn.Credential
	var count int64
	var status string
	err = s.Store.Pool.QueryRow(ctx, `SELECT operator_id, public_key, alg, sign_count, status FROM taskiem_ops_credential_find($1)`, id).
		Scan(&owner, &cred.PublicKey, &cred.Alg, &count, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, errPasskey
	}
	if err != nil {
		return uuid.Nil, err
	}
	if status != "active" || (operator != nil && owner != *operator) {
		return uuid.Nil, errPasskey
	}
	cred.ID, cred.SignCount = id, uint32(count) //nolint:gosec // stored from a uint32
	n, err := s.WebAuthn.VerifyAssertion(ch, cred, clientData, authData, sig)
	if err != nil {
		return uuid.Nil, err
	}
	var ok bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_ops_credential_used($1, $2, $3)`, id, count, int64(n)).Scan(&ok); err != nil {
		return uuid.Nil, err
	}
	if !ok {
		return uuid.Nil, webauthn.ErrCloned
	}
	return owner, nil
}

func (s *Server) opsLimit(w http.ResponseWriter, r *http.Request) bool {
	if !s.loginLimiter("ops-login:" + limitIP(r)).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many sign-in attempts")
		return false
	}
	return true
}

func (s *Server) opsLoginOptions(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) {
		return
	}
	if !s.limiter("ops-challenge:"+limitIP(r), time.Second, 30).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many requests")
		return
	}
	ch, err := s.opsChallenge(r.Context(), "login", nil, "")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"publicKey": map[string]any{
		"challenge": b64.EncodeToString(ch), "rpId": s.WebAuthn.RPID, "userVerification": "required", "timeout": 60000}})
}

func (s *Server) opsPasskeyLogin(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) || !jsonOnly(w, r) || !s.opsLimit(w, r) {
		return
	}
	var req struct {
		Credential credentialJSON `json:"credential"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	operator, err := s.opsVerifyPasskey(r.Context(), req.Credential, "login", nil, "")
	if err != nil {
		s.passkeyFail(w, r, err)
		return
	}
	if err := s.startOpsSession(w, r, operator, "passkey"); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"operator_id": operator})
}

// --- enrolment (a one-time link: an invitation, a lost passkey, a recovery code) ---

type enrolReq struct {
	Token      string          `json:"token"`
	Name       string          `json:"name,omitempty"`
	Credential *credentialJSON `json:"credential,omitempty"`
}

func (s *Server) enrolment(r *http.Request, token string) (id uuid.UUID, email, name string, err error) {
	err = s.Store.Pool.QueryRow(r.Context(), `SELECT operator_id, email, name FROM taskiem_ops_enrol_check($1)`, ops.HashToken(token)).Scan(&id, &email, &name)
	return
}

func (s *Server) opsEnrolOptions(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) || !jsonOnly(w, r) || !s.opsLimit(w, r) {
		return
	}
	var req enrolReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	id, email, name, err := s.enrolment(r, req.Token)
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusUnauthorized, "this enrolment link is not valid: it was used, it expired, or the account is turned off; ask an Owner for a new one")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	pk, err := s.opsCreation(r.Context(), id, email, name, "")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"email": email, "publicKey": pk})
}

// opsCreation is what a browser needs to make operator id a new passkey.
// scope is "" for one from a link.
func (s *Server) opsCreation(ctx context.Context, id uuid.UUID, email, name, scope string) (map[string]any, error) {
	rows, err := s.Store.Pool.Query(ctx, `SELECT * FROM taskiem_ops_credential_ids($1)`, id)
	if err != nil {
		return nil, err
	}
	existing, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		return nil, err
	}
	ch, err := s.opsChallenge(ctx, "enrol", &id, scope)
	if err != nil {
		return nil, err
	}
	exclude := make([]any, len(existing))
	for i, c := range existing {
		exclude[i] = map[string]any{"type": "public-key", "id": b64.EncodeToString(c)}
	}
	params := make([]any, len(webauthn.Algorithms))
	for i, alg := range webauthn.Algorithms {
		params[i] = map[string]any{"type": "public-key", "alg": alg}
	}
	if name == "" {
		name = email
	}
	return map[string]any{
		"challenge":              b64.EncodeToString(ch),
		"rp":                     map[string]any{"id": s.WebAuthn.RPID, "name": s.WebAuthn.RPName},
		"user":                   map[string]any{"id": b64.EncodeToString(id[:]), "name": email, "displayName": name + " (Taskiem operator)"},
		"pubKeyCredParams":       params,
		"authenticatorSelection": map[string]any{"residentKey": "required", "userVerification": "required"},
		"attestation":            "none",
		"excludeCredentials":     exclude,
		"timeout":                60000,
	}, nil
}

// opsRegistered is the new passkey in c, made for operator id and scope.
func (s *Server) opsRegistered(ctx context.Context, c credentialJSON, id uuid.UUID, scope string) (*webauthn.Credential, error) {
	_, clientData, err := c.decode()
	if err != nil {
		return nil, err
	}
	att, err := b64.DecodeString(c.Response.AttestationObject)
	if err != nil {
		return nil, fmt.Errorf("%w: bad attestationObject", errBadRequest)
	}
	ch, err := s.opsTakeChallenge(ctx, clientData, "enrol", &id, scope)
	if err != nil {
		return nil, err
	}
	return s.WebAuthn.VerifyRegistration(ch, clientData, att)
}

// passkeyName is the name someone gave a passkey, to 64 characters.
func passkeyName(name string) string {
	if name = strings.TrimSpace(name); name == "" {
		return "Passkey"
	}
	if c := []rune(name); len(c) > 64 {
		name = string(c[:64])
	}
	return name
}

func (s *Server) opsEnrol(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) || !jsonOnly(w, r) || !s.opsLimit(w, r) {
		return
	}
	var req enrolReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Credential == nil {
		s.fail(w, r, fmt.Errorf("%w: credential is required", errBadRequest))
		return
	}
	id, email, _, err := s.enrolment(r, req.Token)
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusUnauthorized, "this enrolment link is not valid any more; ask an Owner for a new one")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	cred, err := s.opsRegistered(r.Context(), *req.Credential, id, "")
	if err != nil {
		s.passkeyFail(w, r, err)
		return
	}
	name := passkeyName(req.Name)
	var ok bool
	err = s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_ops_enrol_complete($1, $2, $3, $4, $5, $6, $7, $8, $9)`, ops.HashToken(req.Token), id,
		cred.ID, cred.PublicKey, cred.Alg, int64(cred.SignCount), cred.AAGUID, cred.BackupEligible, name).Scan(&ok)
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
		s.fail(w, r, fmt.Errorf("%w: this passkey is already registered", errConflict))
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusUnauthorized, "this enrolment link is not valid any more; ask an Owner for a new one")
		return
	}
	if err := ops.Audit(r.Context(), s.Store.Pool, "operator:"+email, "operator.passkey.add", email,
		map[string]any{"name": name, "credential": b64.EncodeToString(cred.ID), "synced": cred.BackupEligible, "ip": clientIP(r)}); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.startOpsSession(w, r, id, "passkey"); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"operator_id": id, "passkey": name})
}

// --- step-up: a passkey for every write ---

// opsStepUpOps are the operator writes, each confirmed by a passkey
// assertion bound to it and its target:
//
//	ops.catalogue.review     <submission id>/<approve|reject>
//	ops.catalogue.revoke     <connector>@<version>
//	ops.publisher.verify, ops.publisher.suspend, ops.publisher.reinstate
//	                         <slug>
//	ops.status.open          incident | maintenance
//	ops.status.update        <incident id>/<status>
//	ops.tenant.suspend, ops.tenant.resume
//	                         <tenant id>
//	ops.plan.trial           <tenant id>/<days>
//	ops.plan.give            <tenant id>/<plan>/<last day>
//	ops.plan.change          <tenant id>/<plan>
//	ops.limit.raise          <tenant id>/<limit>/<value>/<last day>
//	ops.limit.end            <raise id>
//	ops.storefront.review    <review id>/<approve|reject>
//	ops.storefront.suspend, ops.storefront.restore
//	                         <tenant id>
//	ops.report.dismiss, ops.report.action, ops.report.contact
//	                         <report id>
//	ops.wallet.number        <tenant id>
//	ops.wallet.read_back     <tenant id>/<days>
//	ops.records.check (day/source, and the wallet's tenant)
//	ops.purchase.look, ops.purchase.token
//	                         <the purchase's id>
//	ops.rider_pay.remind     <tenant id>
//	ops.tenant.owner_stop    <tenant id>
//	ops.payouts.hold         <tenant id, or everyone>/<wallets or all>
//	ops.payouts.freeze       number/<its last 4 digits>, person/<id> or
//	                         business/<id>
//	ops.request.ask          <kind>/<target>
//	ops.request.approve, ops.request.refuse, ops.request.withdraw
//	                         <request id>
//	ops.staff.off, ops.staff.link, ops.staff.reset
//	                         <operator id>
//	ops.reviewer.add, ops.reviewer.remove
//	                         <email, lower case>
//	ops.account.passkey.add, ops.account.codes, ops.account.sessions.end
//	                         self
//	ops.account.passkey.remove
//	                         <the passkey's id on Your account>
//	ops.money.alarm.close    <alarm id>
//	ops.money.record         <alarm id>
//	ops.data.add             <the kind of request>
//	ops.data.warn            <request number>/<person id>
//	ops.data.answer          <request number>
//	ops.data.close           <request number>/<done|refused>
//	ops.case.open            new
//	ops.case.reply           <case number>
//	ops.case.note            <case number>
//	ops.case.assign          <case number>/<operator id, or nobody>
//	ops.case.close           <case number>
//	ops.case.reopen          <case number>
//	ops.refunds.remind       <tenant id>
//	ops.approval.remind      <run id>
//	ops.connection.remind    <connection id>
//	ops.message.retry        <message id>
//	ops.inside.ask           <organisation id>/<part>
//	ops.domain.verify        <domain id>
//	ops.domain.release       <domain id>
//	ops.address.release      <tenant id>
//	ops.form.lift_guard      <form id>
//	ops.person.unlock_codes  <person id>
//	ops.person.email_link    <person id>
//	ops.person.test_push     <person id>
//	ops.note.add             <business or person id>
//	ops.note.remove          <note id>
//	ops.review.take          <kind>/<id>, also ops.review.leave and ops.review.note
//	ops.review.note_remove   <note id>
//	ops.photo.reject         <photo id>, also ops.photo.restore
//	ops.photo.seen           <photo ids, with commas>
//	ops.person.keep_number   <person id>
//	ops.person.lock, ops.person.pay_ways,
//	ops.person.recovery_stop, ops.person.recovery_resend
//	                         <person id>
//	ops.agent.add            <email, lower case>
//	ops.agent.suspend, ops.agent.reactivate, ops.agent.retire
//	                         <agent id>
//	ops.agent.undo           <agent id>/<visit ids, with commas>
//	ops.contact.stop         <tenant id>/<offers|links>, also ops.contact.allow
//	ops.signup.stop          <way|domain>/<name>, also ops.signup.allow
//	ops.key.revoke           <key id>
//	ops.job.off              <job>
//	ops.channel.off          <channel>
//	ops.whatsapp.stop        <tenant id>
//	ops.template.submit      <template>, or all
//	ops.stuck.again          <kind>/<tenant id>
//	ops.price.set            <kind>/<what>/<calling code>/<first day>
//	ops.switch.off           signup, publishing or ai
//	ops.announcement.stop    <announcement id>
//	ops.translation.load     <language>
//	ops.translation.undo     <sheet id>
//	ops.workflow_template.hide, ops.workflow_template.show   <template id>
//	ops.legal.withdraw       <text id>
//	ops.holiday.add, ops.holiday.remove   <day>
//	ops.app.lower            <version>
//	ops.partner.off          <business id>
//	ops.embed_app.off        <app id>
//	ops.website.done, ops.website.undo   <list>/<row>
//	ops.invoice.send         <invoice id>
//	ops.invoice.cancel       <invoice id>/<end, or <plan>/<interval>>, or the id
//	ops.invoice.issuer       invoices
//	ops.credit.give          <invoice id>/<line, or all>/<kobo>
//	ops.credit.send          <credit note id>
//	ops.invoice.remind       <tenant id>
//	ops.month.close          <month>
//	ops.refund.count         <payment id>
//	ops.refund.ended         <refund id>/went, or <refund id>/not
var opsStepUpOps = map[string]bool{
	"ops.invoice.send": true, "ops.invoice.cancel": true, "ops.invoice.issuer": true,
	"ops.month.close": true, "ops.credit.give": true, "ops.credit.send": true, "ops.invoice.remind": true,
	"ops.refund.count": true, "ops.refund.ended": true,
	"ops.catalogue.review": true, "ops.catalogue.revoke": true,
	"ops.publisher.verify": true, "ops.publisher.suspend": true, "ops.publisher.reinstate": true,
	"ops.status.open": true, "ops.status.update": true,
	"ops.storefront.review": true, "ops.form.suspend": true, "ops.form.restore": true, "ops.verification.remove": true,
	"ops.storefront.suspend": true, "ops.storefront.restore": true,
	"ops.report.dismiss": true, "ops.report.action": true, "ops.report.contact": true,
	"ops.agent.add": true, "ops.agent.suspend": true, "ops.agent.reactivate": true, "ops.agent.retire": true,
	"ops.explore.feature": true, "ops.explore.unfeature": true,
	"ops.app_listing.approve": true, "ops.app_listing.refuse": true, "ops.app_listing.remove": true,
	"ops.app.approve": true, "ops.app.refuse": true, "ops.app.stop": true, "ops.app.resume": true,
	"ops.tenant.suspend": true, "ops.tenant.owner_stop": true, "ops.tenant.resume": true,
	"ops.plan.trial": true, "ops.plan.give": true, "ops.plan.change": true, "ops.limit.raise": true, "ops.limit.end": true,
	"ops.wallet.number": true, "ops.wallet.read_back": true, "ops.payouts.hold": true, "ops.payouts.freeze": true,
	"ops.records.check": true, "ops.purchase.look": true, "ops.purchase.token": true, "ops.rider_pay.remind": true,
	"ops.request.ask": true, "ops.request.approve": true, "ops.request.refuse": true, "ops.request.withdraw": true,
	"ops.staff.off": true, "ops.staff.link": true, "ops.staff.reset": true, "ops.reviewer.add": true, "ops.reviewer.remove": true,
	"ops.account.passkey.add": true, "ops.account.passkey.remove": true, "ops.account.codes": true, "ops.account.sessions.end": true,
	"ops.money.alarm.close": true, "ops.money.record": true, "ops.data.add": true, "ops.data.warn": true, "ops.data.answer": true, "ops.data.close": true, "ops.person.keep_number": true,
	"ops.case.open": true, "ops.case.reply": true, "ops.case.note": true, "ops.case.assign": true, "ops.case.close": true, "ops.case.reopen": true,
	"ops.refunds.remind": true, "ops.approval.remind": true, "ops.connection.remind": true,
	"ops.message.retry": true, "ops.inside.ask": true, "ops.domain.verify": true, "ops.domain.release": true, "ops.address.release": true, "ops.form.lift_guard": true,
	"ops.person.unlock_codes": true, "ops.person.email_link": true, "ops.person.test_push": true, "ops.person.lock": true, "ops.person.pay_ways": true, "ops.person.recovery_stop": true, "ops.person.recovery_resend": true,
	"ops.note.add": true, "ops.note.remove": true,
	"ops.review.take": true, "ops.review.leave": true, "ops.review.note": true, "ops.review.note_remove": true,
	"ops.contact.stop": true, "ops.contact.allow": true, "ops.signup.stop": true, "ops.signup.allow": true,
	"ops.agent.undo": true, "ops.key.revoke": true, "ops.job.off": true, "ops.channel.off": true, "ops.whatsapp.stop": true, "ops.template.submit": true, "ops.stuck.again": true, "ops.price.set": true, "ops.switch.off": true, "ops.announcement.stop": true,
	"ops.translation.load": true, "ops.translation.undo": true, "ops.workflow_template.hide": true, "ops.workflow_template.show": true, "ops.legal.withdraw": true,
	"ops.holiday.add": true, "ops.holiday.remove": true, "ops.app.lower": true,
	"ops.partner.off": true, "ops.embed_app.off": true, "ops.website.done": true, "ops.website.undo": true,
	"ops.photo.reject": true, "ops.photo.restore": true, "ops.photo.seen": true,
	"ops.discover.remove": true, "ops.discover.restore": true,
}

func (s *Server) opsStepUpOptions(w http.ResponseWriter, r *http.Request) {
	if !s.passkeysOn(w) {
		return
	}
	var req struct {
		Operation string `json:"operation"`
		Target    string `json:"target"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !opsStepUpOps[req.Operation] || !validTarget(req.Target) {
		s.fail(w, r, fmt.Errorf("%w: name the operation and its target this passkey confirms (operation, target)", errBadRequest))
		return
	}
	s.opsAssertOptions(w, r, req.Operation, req.Target)
}

// opsAssertOptions asks the signed-in operator for one of their passkeys,
// for op on target only.
func (s *Server) opsAssertOptions(w http.ResponseWriter, r *http.Request, op, target string) {
	o := operatorFrom(r.Context())
	rows, err := s.Store.Pool.Query(r.Context(), `SELECT * FROM taskiem_ops_credential_ids($1)`, o.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(ids) == 0 {
		s.fail(w, r, fmt.Errorf("%w: you have no passkey, and every change needs one: ask an Owner to send you a link", errForbidden))
		return
	}
	ch, err := s.opsChallenge(r.Context(), "step_up", &o.ID, stepUpScope(op, target))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	allow := make([]any, len(ids))
	for i, id := range ids {
		allow[i] = map[string]any{"type": "public-key", "id": b64.EncodeToString(id)}
	}
	writeJSON(w, http.StatusOK, map[string]any{"publicKey": map[string]any{
		"challenge": b64.EncodeToString(ch), "rpId": s.WebAuthn.RPID, "allowCredentials": allow, "userVerification": "required", "timeout": 60000}})
}

// opsStepUp is the passkey assertion every operator write carries.
type opsStepUp struct {
	Passkey *credentialJSON `json:"passkey,omitempty"`
}

// manyTarget is what a passkey is asked for when it is for many things at
// once: a digest of their ids in the order sent, as their list is too long
// for a target. The console makes the same (manyTarget in web/src/ops).
func manyTarget(ids []string) string {
	sum := sha256.Sum256([]byte(strings.Join(ids, ",")))
	return hex.EncodeToString(sum[:])
}

// checkOpsStepUp verifies the write's step-up for op and target; on
// failure it answers (403 with "step_up") and returns false.
func (s *Server) checkOpsStepUp(w http.ResponseWriter, r *http.Request, proof *opsStepUp, op, target string) bool {
	o := operatorFrom(r.Context())
	if proof == nil || proof.Passkey == nil {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "confirm this with your passkey (step_up)", "step_up": "passkey", "operation": op, "target": target})
		return false
	}
	if _, err := s.opsVerifyPasskey(r.Context(), *proof.Passkey, "step_up", &o.ID, stepUpScope(op, target)); err != nil {
		if passkeyRefused(err) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "that passkey response is not valid for this; try again", "step_up": "passkey"})
			return false
		}
		s.fail(w, r, err)
		return false
	}
	return true
}

// --- single sign-on ---

func (s *Server) opsRedirect() string { return s.PublicURL + "/v1/ops/auth/sso/callback" }

func (s *Server) opsProvider() *oidc.Provider {
	c := s.Ops.OIDC
	g := s.Egress
	if g == nil {
		g = &egress.Guard{}
	}
	host := c.Issuer
	if u, err := url.Parse(c.Issuer); err == nil {
		host = u.Hostname()
	}
	return &oidc.Provider{Issuer: c.Issuer, ClientID: c.ClientID, ClientSecret: c.ClientSecret,
		HTTP: g.Client(egress.Policy{Tenant: "platform", Hosts: []string{host}, Purpose: "ops-sso"}, 15*time.Second)}
}

func (s *Server) opsSSOStart(w http.ResponseWriter, r *http.Request) {
	if s.Ops.OIDC == nil {
		writeErr(w, http.StatusNotFound, "single sign-on is not configured for operators")
		return
	}
	if !s.ssoLimit(w, r) {
		return
	}
	state, nonce, verifier, bind := randomState(), oidc.NewNonce(), oidc.NewVerifier(), newToken()
	target, err := s.opsProvider().AuthURL(r.Context(), s.opsRedirect(), b64.EncodeToString(state), nonce, verifier, []string{"openid", "email", "profile"})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if _, err := s.Store.Pool.Exec(r.Context(), `SELECT taskiem_ops_sso_begin($1, $2, $3, $4, make_interval(secs => $5))`, state, nonce, verifier,
		hashToken(bind), opsSSORequestTT.Seconds()); err != nil {
		s.fail(w, r, err)
		return
	}
	//nolint:gosec // Secure is configuration, as for the session cookie
	http.SetCookie(w, &http.Cookie{Name: opsSSOCookie, Value: bind, Path: "/v1/ops/auth/sso/", MaxAge: int(opsSSORequestTT.Seconds()), HttpOnly: true,
		Secure: s.SecureCookies, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, target, http.StatusFound) //nolint:gosec // the configured operator identity provider
}

// opsSSOFail sends the operator back to the console's sign-in page with a
// reason; the detail goes to the log only.
func (s *Server) opsSSOFail(w http.ResponseWriter, r *http.Request, err error) {
	s.Logger.Warn("operator single sign-on failed", "err", err, "ip", clientIP(r))
	http.Redirect(w, r, "/ops/login?sso_error="+url.QueryEscape("Single sign-on did not complete. Start again, or sign in with your passkey."), http.StatusFound)
}

func (s *Server) opsSSOCallback(w http.ResponseWriter, r *http.Request) {
	if s.Ops.OIDC == nil {
		writeErr(w, http.StatusNotFound, "single sign-on is not configured for operators")
		return
	}
	if !s.ssoLimit(w, r) {
		return
	}
	q := r.URL.Query()
	raw, err := b64.DecodeString(q.Get("state"))
	if err != nil || len(raw) != 32 {
		s.opsSSOFail(w, r, errSSOFailed)
		return
	}
	var nonce, verifier string
	var binding []byte
	err = s.Store.Pool.QueryRow(r.Context(), `SELECT nonce, verifier, binding FROM taskiem_ops_sso_take($1)`, raw).Scan(&nonce, &verifier, &binding)
	if err != nil {
		s.opsSSOFail(w, r, errSSOFailed)
		return
	}
	//nolint:gosec // as at the start
	http.SetCookie(w, &http.Cookie{Name: opsSSOCookie, Value: "", Path: "/v1/ops/auth/sso/", MaxAge: -1, HttpOnly: true, Secure: s.SecureCookies, SameSite: http.SameSiteLaxMode})
	if c, err := r.Cookie(opsSSOCookie); err != nil || subtle.ConstantTimeCompare(hashToken(c.Value), binding) != 1 {
		s.opsSSOFail(w, r, errSSOBrowser)
		return
	}
	if e := q.Get("error"); e != "" {
		s.opsSSOFail(w, r, fmt.Errorf("%w (%s)", errSSOFailed, e))
		return
	}
	p := s.opsProvider()
	tok, err := p.Exchange(r.Context(), q.Get("code"), s.opsRedirect(), verifier)
	if err != nil {
		s.opsSSOFail(w, r, err)
		return
	}
	claims, err := p.Verify(r.Context(), tok, nonce, "", time.Now())
	if err != nil {
		s.opsSSOFail(w, r, err)
		return
	}
	if !claims.EmailVerified || claims.Subject == "" {
		s.opsSSOFail(w, r, errors.New("the identity provider has not verified this email address"))
		return
	}
	var id *uuid.UUID
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_ops_sso_operator($1, $2, $3)`, s.Ops.OIDC.Issuer, claims.Subject, claims.Email).Scan(&id); err != nil {
		s.opsSSOFail(w, r, err)
		return
	}
	if id == nil {
		_ = ops.Audit(r.Context(), s.Store.Pool, "sso:"+claims.Email, "operator.sign_in.refused", strings.ToLower(claims.Email),
			map[string]any{"issuer": s.Ops.OIDC.Issuer, "ip": clientIP(r)})
		s.opsSSOFail(w, r, fmt.Errorf("%s is not an active operator, or signed in before as another subject", claims.Email))
		return
	}
	if err := s.startOpsSession(w, r, *id, "sso"); err != nil {
		s.opsSSOFail(w, r, err)
		return
	}
	http.Redirect(w, r, "/ops", http.StatusFound)
}
