package api

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/links"
)

// Self-serve signup and onboarding (Phase 4, P4-2; docs/onboarding.md).
//
// Signup is off unless the operator turns it on (TASKIEM_ALLOW_SIGNUP).
// When on, it takes JSON only and refuses: more than a few signups a day
// from one address (counted in the database, so every replica shares the
// count), throwaway email domains (a built-in list plus the operator's),
// names that read as links or addresses (they appear in invitation
// emails), and anything in the hidden form field a person never sees. The
// new owner is signed in at once, the trial starts (billing on), and a
// link to confirm the email address is sent. Until it is confirmed, the
// tenant cannot invite people or make API keys: the two ways a throwaway
// account reaches people or automation beyond its own browser. Building,
// publishing and running are open from the start, so the first run does
// not wait for the mailbox.
//
// The onboarding checklist is derived from what the tenant has done, not
// from flags; only the time of the first successful run is stored, once,
// to measure gate G4 (taskiem_onboarding_first_run_seconds).

const (
	verifyTTL           = 24 * time.Hour
	verifyLinkBadMsg    = "this confirmation link is not valid: it may have expired, been used, or belong to another account. Ask for a new one from Get started."
	defaultSignupPerDay = 5
	unverifiedMsg       = "confirm your email address first: open the link we sent you, or ask for a new one from Get started"
	chatUnverifiedMsg   = "this sends email for the business, which needs a confirmed email address of the owner's own: this business was made from chat, and its owner has none yet"
)

// disposableDomains are throwaway mailbox services. Signups from them, and
// their subdomains, are refused; operators add more with
// TASKIEM_SIGNUP_BLOCKED_DOMAINS.
var disposableDomains = map[string]bool{
	"10minutemail.com": true, "10minutemail.net": true, "1secmail.com": true, "1secmail.net": true, "1secmail.org": true,
	"burnermail.io": true, "crazymailing.com": true, "discard.email": true, "dispostable.com": true, "emailfake.com": true,
	"emailondeck.com": true, "fakeinbox.com": true, "getairmail.com": true, "getnada.com": true, "grr.la": true,
	"guerrillamail.biz": true, "guerrillamail.com": true, "guerrillamail.de": true, "guerrillamail.net": true, "guerrillamail.org": true,
	"guerrillamailblock.com": true, "harakirimail.com": true, "inboxkitten.com": true, "mail.gw": true, "mail.tm": true,
	"mailcatch.com": true, "maildrop.cc": true, "mailinator.com": true, "mailinator.net": true, "mailnesia.com": true,
	"mailpoof.com": true, "minuteinbox.com": true, "mintemail.com": true, "moakt.com": true, "mohmal.com": true,
	"mytemp.email": true, "nada.email": true, "sharklasers.com": true, "spambox.us": true, "spamgourmet.com": true,
	"tempail.com": true, "tempinbox.com": true, "tempmail.com": true, "tempmail.net": true, "temp-mail.io": true,
	"temp-mail.org": true, "tempr.email": true, "throwawaymail.com": true, "tmpmail.net": true, "tmpmail.org": true,
	"trashmail.com": true, "trashmail.de": true, "trashmail.net": true, "yopmail.com": true, "yopmail.fr": true, "yopmail.net": true,
}

// blockedDomain reports whether signups from domain are refused: a
// throwaway service, the operator's list, or a name that cannot receive
// mail.
func (s *Server) blockedDomain(domain string) bool {
	domain = strings.ToLower(strings.TrimSuffix(domain, "."))
	if strings.HasSuffix(domain, ".invalid") || strings.HasSuffix(domain, ".localhost") || domain == "localhost" {
		return true
	}
	for d := domain; d != ""; {
		if disposableDomains[d] {
			return true
		}
		for _, b := range s.SignupBlockedDomains {
			if strings.EqualFold(strings.TrimSpace(b), d) {
				return true
			}
		}
		_, rest, ok := strings.Cut(d, ".")
		if !ok {
			break
		}
		d = rest
	}
	return false
}

// signupEmail checks an address: one plain address (no display name), at
// most 254 characters, a domain with a dot.
func signupEmail(raw string) (email, domain string, ok bool) {
	email = strings.TrimSpace(raw)
	if len(email) > 254 {
		return "", "", false
	}
	a, err := mail.ParseAddress(email)
	if err != nil || a.Address != email || a.Name != "" {
		return "", "", false
	}
	local, domain, found := strings.Cut(email, "@")
	if !found || local == "" || len(local) > 64 || !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", "", false
	}
	return email, domain, true
}

// plainName checks a tenant or person name: printable, at most max
// characters, and not a link or an address. Names appear in invitation
// emails, so a name like "Verify your bank at evil.example" is refused.
func plainName(raw string, minLen, maxLen int) (string, bool) {
	n := strings.Join(strings.Fields(raw), " ")
	if c := utf8.RuneCountInString(n); c < minLen || c > maxLen {
		return "", false
	}
	for _, r := range n {
		if !unicode.IsPrint(r) {
			return "", false
		}
	}
	l := strings.ToLower(n)
	for _, bad := range []string{"://", "www.", "@", "<", ">", "http:", "https:"} {
		if strings.Contains(l, bad) {
			return "", false
		}
	}
	// A dotted word that reads as a domain (evil.example, bit.ly/x).
	for _, w := range strings.Fields(l) {
		if i := strings.LastIndexByte(w, '.'); i > 0 && i < len(w)-2 && !strings.ContainsAny(w[i+1:], "0123456789") {
			return "", false
		}
	}
	return n, true
}

type signupReq struct {
	Tenant   string `json:"tenant"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
	// Website is the form's hidden field: people leave it empty.
	Website string `json:"website,omitempty"`
	// Bearer asks for the session token in the answer instead of a cookie
	// (API and CLI clients; S35).
	Bearer bool `json:"bearer,omitempty"`
	// Device names the phone the app is on: a session that stays signed in
	// (devices.go).
	Device *deviceReq `json:"device,omitempty"`
	// AcceptTerms is the person agreeing to the terms and privacy notice,
	// needed when the deployment has them (TASKIEM_TERMS_VERSION).
	AcceptTerms bool `json:"accept_terms,omitempty"`
	termsShown
	// Kinds is what the business says it does: shop, service, school, any
	// number, or none for "just workflows". Each switches on the parts of
	// Taskiem that go with it (docs/spec/business-areas.md). Left out, the
	// business has every part, as before the question was asked.
	Kinds *[]string `json:"kinds,omitempty"`
}

// termsShown are the versions of the terms an answer is to: those that were
// on the screen. A client from before this sends none (chat_signup.go).
type termsShown struct {
	Terms   string `json:"terms_version,omitempty"`
	Privacy string `json:"privacy_version,omitempty"`
}

// termsChangedOut answers an answer to other versions than those in force:
// nothing was recorded, and here are the ones to read.
func (s *Server) termsChangedOut(w http.ResponseWriter) {
	writeJSON(w, http.StatusConflict, map[string]any{"error": "Our terms or privacy notice changed while this was open. Read them, then answer again.",
		"terms_changed": true, "terms": s.termsOut()})
}

// signupOptions tells the web app whether to offer signup: enabled is the
// email form (POST /v1/signup), phone_codes whether this server can get a
// code to a phone at all. Without phone codes the way in offers the email
// form first, so a person can still make an account while WhatsApp's and
// the SMS sender's approvals are pending (docs/onboarding.md).
func (s *Server) signupOptions(w http.ResponseWriter, _ *http.Request) {
	out := map[string]any{"enabled": s.AllowSignup, "phone_codes": s.canSendPhoneCodes()}
	if s.terms().On() {
		out["terms"] = s.termsOut()
	}
	if s.slackInstallOn() {
		// Starting in Slack instead (slack_install.go).
		out["slack"] = "/v1/slack/install"
	}
	writeJSON(w, http.StatusOK, out)
}

// termsOut is the terms people are asked to agree to.
func (s *Server) termsOut() map[string]any {
	return map[string]any{"url": s.termsLink(), "terms_version": s.terms().Version, "privacy_version": s.terms().PrivacyVersion}
}

// signup creates a tenant with its owner, a default workspace, and the dev
// and prod environments, and signs the owner in.
func (s *Server) signup(w http.ResponseWriter, r *http.Request) {
	if !jsonOnly(w, r) {
		return
	}
	// The email, once it reads as one: who a refusal is kept for.
	who := ""
	refuse := func(outcome string, status int, msg string) {
		s.signupTried(r.Context(), "signup", outcome, who)
		writeErr(w, status, msg)
	}
	ip := clientIP(r)
	if !s.loginLimiter("login:" + limitIP(r)).Allow() {
		refuse("rate_limited", http.StatusTooManyRequests, "too many attempts")
		return
	}
	var req signupReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	r, ok := askDevice(w, r, req.Device, req.Bearer)
	if !ok {
		return
	}
	if req.Website != "" {
		refuse("honeypot", http.StatusBadRequest, "signup refused")
		return
	}
	email, domain, ok := signupEmail(req.Email)
	if !ok {
		refuse("bad_email", http.StatusBadRequest, "Type your whole email address, like you@business.com.")
		return
	}
	who = email
	if blocked, err := s.emailBlocked(r.Context(), domain); err != nil {
		s.fail(w, r, err)
		return
	} else if blocked {
		refuse("blocked_domain", http.StatusBadRequest, "Use a work or personal email address you keep: throwaway mailboxes cannot sign up.")
		return
	}
	if paused, err := s.signupPaused(r.Context(), "signup", who); err != nil {
		s.fail(w, r, err)
		return
	} else if paused {
		writeErr(w, http.StatusForbidden, s.signupPausedSay(r.Context()))
		return
	}
	tenantName, ok := plainName(req.Tenant, 2, 80)
	if !ok {
		refuse("bad_name", http.StatusBadRequest, "The business name needs 2 to 80 characters, and no links or email addresses.")
		return
	}
	userName := ""
	if strings.TrimSpace(req.Name) != "" {
		if userName, ok = plainName(req.Name, 1, 80); !ok {
			refuse("bad_name", http.StatusBadRequest, "Your name needs at most 80 characters, and no links or email addresses.")
			return
		}
	}
	if len(req.Password) < minPasswordLen || len(req.Password) > 1024 || strings.EqualFold(req.Password, email) {
		refuse("bad_password", http.StatusBadRequest, "A password needs 12 to 1024 characters, and must not be your email.")
		return
	}
	if s.terms().On() && !req.AcceptTerms {
		refuse("no_terms", http.StatusBadRequest, "Agree to the terms and privacy notice to sign up.")
		return
	}
	terms := s.terms()
	if !terms.shown(req.Terms, req.Privacy, termsStoodJoining) {
		s.signupTried(r.Context(), "signup", "terms_changed", who)
		s.termsChangedOut(w)
		return
	}
	var start areas.State
	if req.Kinds != nil {
		var err error
		if start, err = areas.FromKinds(*req.Kinds); err != nil {
			refuse("invalid", http.StatusBadRequest, "kinds are shop, service, delivery or school (any number, or none for just workflows)")
			return
		}
	}
	if limit := s.SignupPerAddress; limit >= 0 {
		if limit == 0 {
			limit = defaultSignupPerDay
		}
		addr := sha256.Sum256([]byte(ip))
		var admitted bool
		if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_signup_admit($1, '24 hours'::interval, $2)`, addr[:], limit).Scan(&admitted); err != nil {
			s.fail(w, r, err)
			return
		}
		if !admitted {
			refuse("rate_limited", http.StatusTooManyRequests, "Too many people signed up from this internet connection today. Use your phone number instead, or try again tomorrow.")
			return
		}
	}
	// "Just workflows" (no kinds) starts a workflows workspace; any kind,
	// or none said, a business (taskiem-for-everyone §18).
	kind := areas.TenantBusiness
	if start != nil {
		kind = areas.TenantKind(start)
	}
	var token string
	mailOn := s.mailOn()
	tenant, user, err := createTenant(r.Context(), s.Store.Pool, tenantName, kind, email, userName, req.Password, func(tx pgx.Tx, tenant, user uuid.UUID) error {
		if _, err := tx.Exec(r.Context(), `INSERT INTO tenant_onboarding (tenant_id, source, signed_up_by) VALUES ($1, 'signup', $2)`, tenant, user); err != nil {
			return err
		}
		if err := s.termsAcceptTx(r.Context(), tx, terms, tenant, user, "web", nil); err != nil {
			return err
		}
		// What the business said it does decides which parts it starts with.
		if start != nil {
			if err := startAreasTx(r.Context(), tx, tenant, start, *req.Kinds, "signup"); err != nil {
				return err
			}
		}
		if !mailOn {
			return nil
		}
		var err error
		token, err = issueVerification(r.Context(), tx, tenant, user, email)
		return err
	})
	if errors.Is(err, errConflict) {
		refuse("exists", http.StatusConflict, "That email already has an account. Sign in with it, or press Forgot password?")
		return
	}
	if err != nil {
		s.signupTried(r.Context(), "signup", "error", email)
		s.fail(w, r, err)
		return
	}
	s.signupTried(r.Context(), "signup", "created", email)
	// With billing on, a new tenant starts its trial (docs/billing.md).
	if err := s.Billing.Ensure(r.Context(), tenant, "user:"+user.String()); err != nil {
		s.fail(w, r, err)
		return
	}
	if token != "" {
		s.background(r.Context(), "email verification", func(ctx context.Context) { s.sendVerification(ctx, email, token, ip) })
	} else {
		s.Logger.Warn("signup without email verification: this deployment cannot send email (TASKIEM_SMTP_URL, TASKIEM_ALERT_FROM, TASKIEM_PUBLIC_URL)")
	}
	out := map[string]any{"tenant_id": tenant, "user_id": user, "verification_sent": token != ""}
	// Signed in at once: the first run should not wait for anything.
	if sess, err := s.createSession(r, user, tenant, "password"); err == nil {
		s.deliverSession(w, req.Bearer, sess.token, out)
	} else {
		s.Logger.Warn("signup: not signed in", "err", err)
	}
	writeJSON(w, http.StatusCreated, out)
}

// issueVerification stores a new confirmation link for user's email in
// tenant, replacing their unused ones, and returns its token.
func issueVerification(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, email string) (string, error) {
	return issueVerificationFor(ctx, tx, tenant, user, email, false)
}

// issueVerificationFor is issueVerification for an email that, with
// change, becomes the person's when confirmed (chat_doors.go).
func issueVerificationFor(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, email string, change bool) (string, error) {
	token, selector, secretHash := newResetToken()
	if _, err := tx.Exec(ctx, `DELETE FROM email_verifications WHERE user_id = $1 AND used_at IS NULL`, user); err != nil {
		return "", err
	}
	_, err := tx.Exec(ctx, `INSERT INTO email_verifications (selector, secret_hash, tenant_id, user_id, email, expires_at, change)
		VALUES ($1, $2, $3, $4, $5, now() + $6::interval, $7)`, selector, secretHash, tenant, user, email, verifyTTL.String(), change)
	return token, err
}

func (s *Server) sendVerification(ctx context.Context, email, token, ip string) {
	// The token is in the fragment, which browsers send to no server.
	link := strings.TrimRight(s.PublicURL, "/") + "/verify-email#token=" + token
	body := fmt.Sprintf(`Welcome to Taskiem.

Confirm that %s is your email address by opening this link. It works once, for 24 hours, while you are signed in:

%s

Until you confirm it, you can build and run workflows, but not invite people or make API keys.

If you did not sign up, ignore this email: nothing more will be sent.
The signup came from the address %s.
`, email, link, ip)
	if err := s.sendMail(ctx, email, "Confirm your email for Taskiem", body); err != nil {
		s.Logger.Error("verification email not sent", "err", err)
	}
}

// verifyEmail confirms the signed-in person's email with a link's token.
func (s *Server) verifyEmail(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil || p.KeyID != uuid.Nil {
		writeErr(w, http.StatusForbidden, "emails belong to people, not API keys")
		return
	}
	var req struct {
		Token string `json:"token"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	selector, secretHash, ok := parseResetToken(req.Token)
	if !ok {
		writeErr(w, http.StatusBadRequest, verifyLinkBadMsg)
		return
	}
	if !s.limiter("verify-token:"+hex.EncodeToString(selector), 6*time.Second, 10).Allow() || !s.limiter("verify-user:"+p.UserID.String(), 6*time.Second, 10).Allow() {
		writeErr(w, http.StatusTooManyRequests, "too many attempts")
		return
	}
	verified := false
	err := s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		var user uuid.UUID
		var hash []byte
		var email string
		var usable bool
		err := tx.QueryRow(ctx, `SELECT user_id, secret_hash, email, used_at IS NULL AND expires_at > now() AND failures < 5
			FROM email_verifications WHERE selector = $1 FOR UPDATE`, selector).Scan(&user, &hash, &email, &usable)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if !usable {
			return nil
		}
		// A wrong secret, or someone else's link, counts toward the lock.
		if subtle.ConstantTimeCompare(hash, secretHash) != 1 || user != p.UserID {
			_, err := tx.Exec(ctx, `UPDATE email_verifications SET failures = failures + 1 WHERE selector = $1`, selector)
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE email_verifications SET used_at = now() WHERE selector = $1`, selector); err != nil {
			return err
		}
		// Only the address the link was sent to: an email changed since
		// is not confirmed by it.
		tag, err := tx.Exec(ctx, `UPDATE users SET email_verified_at = COALESCE(email_verified_at, now()) WHERE id = $1 AND lower(email) = lower($2)`, user, email)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		verified = true
		return auditTx(r, tx, "user.email.verify", user.String(), nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !verified {
		writeErr(w, http.StatusBadRequest, verifyLinkBadMsg)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"email_verified": true})
}

// resendVerification sends the signed-in person a new confirmation link.
func (s *Server) resendVerification(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil || p.KeyID != uuid.Nil {
		writeErr(w, http.StatusForbidden, "emails belong to people, not API keys")
		return
	}
	if !s.mailOn() {
		writeErr(w, http.StatusServiceUnavailable, "this deployment cannot send email; ask your operator")
		return
	}
	var email string
	var verified bool
	if err := s.tx(r, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT email, email_verified_at IS NOT NULL FROM users WHERE id = $1`, p.UserID).Scan(&email, &verified)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if verified {
		writeJSON(w, http.StatusOK, map[string]any{"email_verified": true})
		return
	}
	// Three links, then one every twenty minutes.
	if !s.limiter("verify-resend:"+p.UserID.String(), 20*time.Minute, 3).Allow() {
		writeErr(w, http.StatusTooManyRequests, "a link was sent a moment ago: check your inbox and spam folder, or try again in a while")
		return
	}
	var token string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		token, err = issueVerification(r.Context(), tx, p.TenantID, p.UserID, email)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	ip := clientIP(r)
	s.background(r.Context(), "email verification", func(ctx context.Context) { s.sendVerification(ctx, email, token, ip) })
	writeJSON(w, http.StatusAccepted, map[string]any{"status": "A new link is on its way to " + email + ". It works once, for 24 hours."})
}

// needVerified refuses, in a tenant that signed itself up, what reaches
// people or automation beyond the browser (inviting members, API keys)
// until the person who signed up has confirmed their email. An owner who
// signed up from chat proved their channel instead, which counts for API
// keys; what sends email for the business (sendsEmail: invitations by
// email, email alert channels) still waits for an email of their own
// (docs/spec/chat-way-in.md 6.3). Deployments that cannot send email
// cannot confirm one, so nothing is held back there.
func (s *Server) needVerified(r *http.Request, sendsEmail bool) error {
	if !s.mailOn() {
		return nil
	}
	sources := []string{"signup"}
	if sendsEmail {
		// The app's (a phone account's Start something, the app's sign-up
		// conversation) as chat sign-ups: no email of their own yet.
		sources = append(sources, "whatsapp", "telegram", "slack", "app")
	}
	var source string
	err := s.tx(r, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT o.source FROM tenant_onboarding o JOIN users u ON u.id = o.signed_up_by
			WHERE o.source = ANY ($1) AND u.email_verified_at IS NULL`, sources).Scan(&source)
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return nil
	case err != nil:
		return err
	case source != "signup":
		return fmt.Errorf("%w: %s", errForbidden, chatUnverifiedMsg)
	}
	return fmt.Errorf("%w: %s", errForbidden, unverifiedMsg)
}

// startDeliveryBusinessTx sets up a business that delivers for others
// (docs/spec/chat-riders.md, phase 2): its chat tools on from the start
// (its work is in the conversations), and its profile saying it delivers,
// so Explore's Delivery section lists it once it chooses to be found.
func startDeliveryBusinessTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, by string) error {
	if _, err := tx.Exec(ctx, `UPDATE tenants SET chat_tools = true WHERE id = $1`, tenant); err != nil {
		return err
	}
	return links.SetDeliversTx(ctx, tx, tenant, by)
}

// checklistItem is one step of getting started; the web app words it.
type checklistItem struct {
	ID   string `json:"id"`
	Done bool   `json:"done"`
}

// checklistNeeds is what a person must be able to do for a step of the
// business to be theirs to take.
var checklistNeeds = map[string]string{"page": PermStorefrontManage, "workflow": PermWorkflowEdit, "connection": PermConnectionManage,
	"publish": PermWorkflowPublish, "first_run": PermRunStart, "invite": PermMemberManage}

// ownStart are the ways an owner starts a business by themselves (the
// onboarding source): each has its getting started, wherever they came in.
var ownStart = map[string]bool{"signup": true, "app": true, "whatsapp": true, "telegram": true, "slack": true}

// getOnboarding is the tenant's getting-started checklist, from what it
// has done, and how long its first successful run took.
func (s *Server) getOnboarding(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var (
		source                            *string
		signedUpAt, firstRunAt, dismissed *time.Time
		verified, hasPerson, chatLinked   bool
		page                              bool
		conn, wf, published, run, invited bool
		email                             string
		hasEmail                          bool
	)
	err := s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		err := tx.QueryRow(ctx, `SELECT source, signed_up_at, first_run_at, dismissed_at FROM tenant_onboarding WHERE tenant_id = $1`, p.TenantID).
			Scan(&source, &signedUpAt, &firstRunAt, &dismissed)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if p.UserID != uuid.Nil && p.KeyID == uuid.Nil {
			hasPerson = true
			if err := tx.QueryRow(ctx, `SELECT email_verified_at IS NOT NULL, email FROM users WHERE id = $1`, p.UserID).Scan(&verified, &email); err != nil {
				return err
			}
			hasEmail = !emailPlaceholder(email)
			// Whether this person has linked a chat channel (N7).
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM taskiem_wa_numbers($1)) OR EXISTS (SELECT 1 FROM taskiem_tg_accounts($1))`,
				[]uuid.UUID{p.UserID}).Scan(&chatLinked); err != nil {
				return err
			}
		}
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM storefronts WHERE published_version > 0)`).Scan(&page); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT
			EXISTS (SELECT 1 FROM connections),
			EXISTS (SELECT 1 FROM workflows),
			EXISTS (SELECT 1 FROM workflow_versions WHERE state = 'published'),
			EXISTS (SELECT 1 FROM runs WHERE status = 'completed'),
			(SELECT count(DISTINCT user_id) FROM memberships) > 1 OR EXISTS (SELECT 1 FROM member_invitations)`).
			Scan(&conn, &wf, &published, &run, &invited)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	run = run || firstRunAt != nil
	// A published workflow has what it needs (publishing checks it), so a
	// first workflow that needs nothing connected counts as connected.
	conn = conn || published
	var items []checklistItem
	if hasPerson {
		items = append(items, checklistItem{"verify_email", verified})
	}
	if hasPerson {
		items = append(items, checklistItem{"chat", chatLinked})
	}
	// A goal first, then what it needs (no-technical-steps N8).
	items = append(items, checklistItem{"page", page}, checklistItem{"workflow", wf}, checklistItem{"connection", conn}, checklistItem{"publish", published},
		checklistItem{"first_run", run}, checklistItem{"invite", invited})
	if hasPerson {
		// Staff see only the steps they can do: a cashier cannot publish the
		// page or invite anyone.
		items = slices.DeleteFunc(items, func(it checklistItem) bool {
			need, ok := checklistNeeds[it.ID]
			return ok && !p.Can(need)
		})
	}
	done := 0
	for _, it := range items {
		if it.Done {
			done++
		}
	}
	out := map[string]any{"items": items, "done": done, "total": len(items), "complete": done == len(items),
		"dismissed": dismissed != nil, "self_serve": source != nil && ownStart[*source],
		"email_verified": verified, "has_email": hasEmail, "can_send_email": s.mailOn(), "docs_url": s.DocsURL,
		"signed_up_at": nil, "first_run_at": nil, "seconds_to_first_run": nil}
	if source != nil && *source == "signup" {
		out["signed_up_at"] = signedUpAt
		if firstRunAt != nil {
			out["first_run_at"] = firstRunAt
			out["seconds_to_first_run"] = int64(firstRunAt.Sub(*signedUpAt).Seconds())
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// dismissOnboarding hides the checklist for the tenant; it stays at
// /start.
func (s *Server) dismissOnboarding(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	err := s.tx(r, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO tenant_onboarding (tenant_id, source, dismissed_at) VALUES ($1, 'existing', now())
			ON CONFLICT (tenant_id) DO UPDATE SET dismissed_at = now()`, p.TenantID)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// meTerms is the terms on GET /v1/me: asked of a person who has not
// agreed to the current versions, until they answer once, on the web or
// in chat; nil otherwise.
func (s *Server) meTerms(ctx context.Context, user uuid.UUID) map[string]any {
	if !s.terms().On() || user == uuid.Nil {
		return nil
	}
	var accepted, asked bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT accepted, asked FROM taskiem_terms_state($1, $2, $3)`, user, s.terms().Version, s.terms().PrivacyVersion).
		Scan(&accepted, &asked); err != nil || accepted || asked {
		return nil
	}
	return s.termsOut()
}

// answerTerms records the signed-in person's answer to the current terms:
// agreed, or not now (asked once: not asked again for these versions). An
// answer to versions no longer in force is 409 with those that are.
func (s *Server) answerTerms(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil || p.EndUser != nil || p.KeyID != uuid.Nil {
		writeErr(w, http.StatusForbidden, "the terms are agreed to by a person, not an API key")
		return
	}
	t := s.terms()
	if !t.On() {
		s.fail(w, r, fmt.Errorf("%w: this deployment asks no terms", errConflict))
		return
	}
	var req struct {
		Accept bool `json:"accept"`
		termsShown
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !t.shown(req.Terms, req.Privacy, termsStoodPage) {
		s.termsChangedOut(w)
		return
	}
	channel := "web"
	if p.Device {
		channel = "app"
	}
	var err error
	switch {
	case req.Accept && p.TenantID == uuid.Nil:
		_, err = s.Store.Pool.Exec(r.Context(), `SELECT taskiem_terms_accept($1, $2, $3, $4)`, p.UserID, t.Version, t.PrivacyVersion, channel)
	case req.Accept:
		err = s.tx(r, func(tx pgx.Tx) error { return s.termsAcceptTx(r.Context(), tx, t, p.TenantID, p.UserID, channel, nil) })
	default:
		_, err = s.Store.Pool.Exec(r.Context(), `SELECT taskiem_terms_asked($1, $2, $3, $4)`, p.UserID, t.Version, t.PrivacyVersion, channel)
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"accepted": req.Accept})
}
