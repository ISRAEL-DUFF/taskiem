package api

// Personal sessions (docs/spec/taskiem-for-everyone.md §5.2, §5.4, §6;
// migration 00448). A person's session may be in no business: their own
// side ("You"). It reaches only the person's own routes; a business session
// reaches them too. Switching into a business checks that business's rules
// first: its single sign-on, passkeys for whom it holds to them, and a
// second proof for an account in a business that signed in by a code to
// its phone on a device that has not proved itself another way.

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/db"
)

// personalRoutes are all a personal session may reach: the person's own
// account, switching, starting something (stream B's /v1/me/start), their
// phone, second proofs, invitations and signing out.
var personalRoutes = regexp.MustCompile(`^(GET /v1/me|POST /v1/me/terms|GET /v1/me/businesses|POST /v1/me/switch|POST /v1/me/start|` +
	`POST /v1/me/phone/(start|verify|passkey/options)|POST /v1/me/number-check|POST /v1/auth/second-proof/(email/start|email/verify|password|passkey/options|passkey)|` +
	`GET /v1/me/invitations|POST /v1/me/invitations/[^/]+/(accept|decline)|POST /v1/auth/logout|` +
	// A person's chats with businesses (customer_door.go, stage 2).
	`(GET|POST) /v1/me/chats|(GET|PUT) /v1/me/chats/[^/]+|GET /v1/me/chats/[^/]+/(messages|files/[^/]+|previews/[^/]+|shop|services|services/[^/]+/times|orders|orders/[^/]+/pay)|` +
	`POST /v1/me/chats/[^/]+/(messages|files|read|typing|block|report|orders|orders/confirm|bookings)|DELETE /v1/me/chats/[^/]+/block|PATCH /v1/me/chats/[^/]+/messages/[^/]+|(GET|DELETE) /v1/me/chats/[^/]+/messages/[^/]+/voice|` +
	`(GET|POST) /v1/me/chats/[^/]+/invoices/[^/]+/transfer|` +
	// The composer's link previews (link_preview_chats.go).
	`POST /v1/link-preview|GET /v1/link-preview/[^/]+/image|` +
	// The person's own devices for pushes on You (push.go, 00460).
	`GET /v1/me/push(/key)?|(PUT|DELETE) /v1/me/push|(PATCH|DELETE) /v1/me/push/[^/]+|` +
	// Orders on You and saved addresses (person_orders.go, person_addresses.go, stage 3).
	`(GET|PUT|DELETE) /v1/me/pin|POST /v1/me/pin/code|GET /v1/me/orders(/[^/]+/[^/]+(/pay)?)?|(GET|POST) /v1/me/addresses|(PUT|DELETE) /v1/me/addresses/[^/]+|` +
	// The person's own saved things (saved.go, saved objects S0).
	`(GET|POST) /v1/me/saved|GET /v1/me/saved/resolve|POST /v1/me/saved/step-up/options|(GET|PUT|DELETE) /v1/me/saved/[^/]+|POST /v1/me/saved/[^/]+/reveal|GET /v1/me/banks|POST /v1/me/saved/read|POST /v1/me/saved/uploads|GET /v1/me/saved/[^/]+/file|(GET|POST) /v1/me/saved-kinds|(PUT|DELETE) /v1/me/saved-kinds/[^/]+|` +
	// The person's account: deleting it, their photo, pushes, privacy (person_account.go).
	`POST /v1/me/delete(/start|/passkey/options)?|(GET|PUT|DELETE) /v1/me/photo|(GET|PUT) /v1/me/notifications|GET /v1/me/privacy|` +
	// Finding people: privacy towards people, contacts, the person's link,
	// presence (people.go, stage 5a).
	`(GET|PUT) /v1/me/privacy/people|(GET|POST) /v1/me/contacts|(PUT|DELETE) /v1/me/contacts/[^/]+|GET /v1/me/contacts/key|POST /v1/me/contacts/match|` +
	`(GET|POST) /v1/me/link|GET /v1/me/link/qr|POST /v1/me/presence|` +
	// Money on You: the person's wallet, its money log and statement, their
	// daily limit (you_wallet.go), and paying by fingerprint's phones
	// (fingerprint_me.go). Each runs in the person's own money space.
	`(GET|POST) /v1/me/wallet|GET /v1/me/wallet/banks|POST /v1/me/wallet/(step-up/options|withdraw|withdraw/fingerprint)|GET /v1/me/wallet/withdrawals/[^/]+|GET /v1/me/transactions(/[^/]+)?|GET /v1/me/statement|(GET|PUT) /v1/me/pay-limit|` +
	// Paying and bills from the wallet (you_pay.go), You's Taskiem chat
	// (you_chat.go) and the person's Smartos (saved_smart.go, for Mine).
	`(GET|POST) /v1/me/payments|GET /v1/me/payments/(banks|balance)|POST /v1/me/payments/(name-check|read)|GET /v1/me/payments/[^/]+(/choices|/receipt|/receipt/pdf)?|` +
	`POST /v1/me/payments/[^/]+/(confirm|fingerprint|fingerprint/confirm|cancel|again|change|share)|GET /v1/me/bills/billers(/[^/]+/products)?|POST /v1/me/bills/(validate|purchases)|` +
	`(GET|POST) /v1/me/taskiem-chat|GET /v1/me/taskiem-chat/stream|POST /v1/me/taskiem-chat/menus/[^/]+/close|GET /v1/me/chat/actions(/[^/]+/choices)?|POST /v1/me/chat/actions/[^/]+/run|` +
	`POST /v1/me/saved/group|PUT /v1/me/saved/[^/]+/parts|POST /v1/me/saved/[^/]+/ungroup|POST /v1/me/saved/suggestions/(group|dismiss)|(GET|POST) /v1/me/payments/[^/]+/add-to-saved|` +
	`(GET|POST) /v1/me/fingerprint|DELETE /v1/me/fingerprint/[^/]+|` +

	`GET /v1/me/storefront-orders|POST /v1/me/storefront-orders/confirm)$`)

// discoverPersonRoutes are Discover's routes for a person (discover.go,
// stage 3).
var discoverPersonRoutes = regexp.MustCompile(`^(POST /v1/discover/search|GET /v1/discover/[^/]+|POST /v1/discover/[^/]+/report)$`)

// peoplePersonRoutes are finding and seeing other people (people.go,
// stage 5a).
var peoplePersonRoutes = regexp.MustCompile(`^(POST /v1/people/lookup|GET /v1/people/links/[^/]+|GET /v1/people/[^/]+(/photo)?)$`)

func personalAllowed(method, path string) bool {
	route := method + " " + strings.TrimSuffix(path, "/")
	return personalRoutes.MatchString(route) || discoverPersonRoutes.MatchString(route) || peoplePersonRoutes.MatchString(route) || peopleChatPersonRoutes.MatchString(route) || groupPersonRoutes.MatchString(route) || basketPersonRoutes.MatchString(route) || safetyPersonRoutes.MatchString(route) ||
		customerToolPersonRoutes.MatchString(route)
}

// ssoAllowed are the only routes about the person (/v1/me, /v1/auth) that
// a session made by single sign-on reaches. Such a session is a business
// session only: the identity provider is the business's, so what it
// vouches for stops at that business (security audit AUTHZ-1). Everything
// else under /v1/me and /v1/auth is refused, so a route added later is shut
// until it is listed here (ssoRefused; TestSSOPersonRoutesAreListed).
//
//   - Who it is, their businesses, the terms, signing out. (Switching
//     answers for itself, switch.go.)
//   - How they hear from this business (notifications.go).
//   - The business's step-up, and the second way a business may require
//     (second_way.go): a challenge for an approval, adding a passkey, and
//     the authenticator kept in this business. Each of these asks a proof
//     of the person's own, which single sign-on never is (proveFactor).
//   - Confirming their email from its link: the link is the authority,
//     and a new one goes only to the account's own address.
var ssoAllowed = map[string]bool{
	"GET /v1/me": true, "GET /v1/me/businesses": true, "POST /v1/me/terms": true, "POST /v1/me/switch": true, "POST /v1/auth/logout": true,
	"GET /v1/me/notification-settings": true, "PUT /v1/me/notification-settings": true,
	"POST /v1/me/step-up/options": true, "POST /v1/me/passkeys/options": true, "POST /v1/me/passkeys": true,
	"POST /v1/me/totp": true, "POST /v1/me/totp/confirm": true, "DELETE /v1/me/totp": true,
	"POST /v1/me/email/verify": true, "POST /v1/me/email/verify/resend": true,
}

// ssoRefused reports whether a single sign-on session is kept from a
// route: every route about the person, whatever its address, but those in
// ssoAllowed, and a field agent's own routes. The rule is the address, not a list of the routes to shut:
// a list missed the PIN's second address, the person's phones and turning
// code sign-in off.
func ssoRefused(method, path string) bool {
	path = strings.TrimSuffix(path, "/")
	if ssoAllowed[method+" "+path] {
		return false
	}
	return strings.HasPrefix(path, "/v1/me/") || strings.HasPrefix(path, "/v1/auth/") || ssoRefusedAgent(path) || personalAllowed(method, path)
}

// ssoRefusedAgent: a field agent's own work (/v1/agent, agents.go) is the
// person's, and reaches into businesses that invited them. The business
// whose identity provider signed the session in is not one of them, so
// its word opens none of it.
func ssoRefusedAgent(path string) bool {
	return path == "/v1/agent" || strings.HasPrefix(path, "/v1/agent/")
}

// deviceCookie names a browser, so a second proof made there holds for it
// (§5.4). It carries nothing but a random name, kept as a hash.
const deviceCookieName = "taskiem_device"

// deviceCookie is the device cookie's name: host-locked where cookies are
// Secure, as the session cookie is (auth.go).
func (s *Server) deviceCookie() string {
	if s.SecureCookies {
		return "__Host-" + deviceCookieName
	}
	return deviceCookieName
}

// deviceHashOf is the device a request comes from, as user_devices keeps it:
// the phone app's install, else the browser's device cookie; nil for a
// client that is neither (an API or CLI client), which is never proved.
func (s *Server) deviceHashOf(r *http.Request, app uuid.UUID) []byte {
	if app != uuid.Nil {
		h := sha256.Sum256([]byte("app:" + app.String()))
		return h[:]
	}
	if c, err := r.Cookie(s.deviceCookie()); err == nil && len(c.Value) >= 32 && len(c.Value) <= 64 {
		h := sha256.Sum256([]byte("web:" + c.Value))
		return h[:]
	}
	return nil
}

// signinDeviceKey is the device a sign-in comes from; a browser signing in
// for a cookie session is given a device cookie when it has none.
func (s *Server) signinDeviceKey(w http.ResponseWriter, r *http.Request, bearer bool) []byte {
	if d := deviceOf(r.Context()); d != nil {
		return s.deviceHashOf(r, d.ID)
	}
	if bearer {
		return nil
	}
	if k := s.deviceHashOf(r, uuid.Nil); k != nil {
		return k
	}
	v := newToken()
	//nolint:gosec // Secure is configuration: off only for plain-HTTP local development.
	http.SetCookie(w, &http.Cookie{Name: s.deviceCookie(), Value: v, Path: "/", HttpOnly: true, Secure: s.SecureCookies,
		SameSite: http.SameSiteLaxMode, MaxAge: 400 * 24 * 60 * 60})
	h := sha256.Sum256([]byte("web:" + v))
	return h[:]
}

// sessionDeviceKey is the device the request's session is on.
func (s *Server) sessionDeviceKey(r *http.Request, p *Principal) []byte {
	if p.Device {
		var id *uuid.UUID
		if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_auth_session_device($1)`, hashToken(s.sessionToken(r))).Scan(&id); err == nil && id != nil {
			return s.deviceHashOf(r, *id)
		}
		return nil
	}
	if p.viaCookie {
		return s.deviceHashOf(r, uuid.Nil)
	}
	return nil
}

// startPersonalSession signs a person in to their own side and adds the
// session to out (a cookie, or a token for a bearer client).
func (s *Server) startPersonalSession(w http.ResponseWriter, r *http.Request, user uuid.UUID, method string, bearer bool, out map[string]any) error {
	ctx := r.Context()
	tok := newToken()
	ttl := sessionTTL
	var devID *uuid.UUID
	var devName, devPlatform *string
	if d := deviceOf(ctx); d != nil {
		ttl, devID, devName, devPlatform = deviceTTL, &d.ID, &d.Name, &d.Platform
	}
	var ok bool
	err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_personal_start($1, $2, $3, $4::interval, $5, $6, $7, $8)`,
		hashToken(tok), user, method, ttl.String(), clientIP(r), devID, devName, devPlatform).Scan(&ok)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
		return errPhoneBusy
	}
	if err != nil {
		return err
	}
	if !ok {
		return errAccountOff
	}
	tenants, err := s.userTenants(ctx, user)
	if err != nil {
		return err
	}
	out["user_id"], out["tenant_id"], out["personal"] = user, nil, true
	out["tenants"] = nonNil(tenants)
	if len(tenants) == 0 {
		// Kept for clients that know invitee sessions (invitations.go).
		var invited []uuid.UUID
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_invited_tenants($1)`, user).Scan(&invited); err == nil && len(invited) > 0 {
			out["invitations_only"] = true
		}
	}
	s.deliverSession(w, bearer, tok, out)
	return nil
}

var errAccountOff = errors.New("this account is not active")

// --- the business's rules, on switching ---

// secondProofWays are the second proofs a person could give (§5.4): a
// passkey, a link to their real email (confirmed or not), or their
// password (where it is usable: a business of theirs lets them sign in
// with it, and it is known to be theirs: they chose it, or their email is
// confirmed, or email cannot be sent here, as proveFactor asks). The PIN
// is for paying and approving only, never a second proof (founder, 25
// November 2026).
type secondProofWays struct {
	Passkey  bool `json:"passkey"`
	Email    bool `json:"email"`
	Password bool `json:"password"`
	// due: the person is asked for a way as a step (users.sign_in_way_due),
	// not only reminded. Not a way.
	due bool
}

func (w secondProofWays) any() bool { return w.Passkey || w.Email || w.Password }

func (s *Server) secondProofsOf(ctx context.Context, user uuid.UUID) (secondProofWays, error) {
	var out secondProofWays
	var password, verified, chosen bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT passkey, email, password, email_verified, password_chosen, way_due FROM taskiem_auth_second_proofs($1)`, user).
		Scan(&out.Passkey, &out.Email, &password, &verified, &chosen, &out.due); err != nil {
		return out, err
	}
	if password && (verified || chosen || !s.mailOn()) {
		usable, err := s.passwordUsable(ctx, user)
		if err != nil {
			return out, err
		}
		out.Password = usable
	}
	return out, nil
}

// signInWayOut adds to /v1/me's user what it says of the person's ways to
// prove a new device: needs_sign_in_way, for someone in a business with
// none of them (they are let in from a new device, recorded, so the app
// asks them to add one: an email, a password or a passkey); and
// sign_in_way_step, for someone with none whose account is new to the
// apps (made since, or never opened on a phone or browser before): the
// app asks for one as a step, which cannot be skipped before a business
// opens. Anyone else in a business with none is reminded on Today.
func signInWayOut(user map[string]any, ways secondProofWays, inBusiness bool) {
	none := !ways.any()
	user["needs_sign_in_way"] = none && inBusiness
	user["sign_in_way_step"] = none && ways.due
}

// codeSession is whether a session was made by a code to the person's
// phone or chat: a code proves only that someone holds the number today.
func codeSession(p *Principal) bool { return p.AuthMethod == "phone" || p.AuthMethod == "chat" }

// proofState is whether the session's person must give a second proof
// before entering a business: a session made by a code to their phone or
// chat, on a device without one. unprovable is such a session of someone
// with no way to give one (a chat-born owner with no email, passkey or
// password): they are let in, and it is recorded, rather than locked
// out of their own business.
type proofState struct {
	needed, unprovable, deviceProved bool
	ways                             secondProofWays
	// code: the session was made by a code, on a device with no second
	// proof. Such a session does not enter a business where its person
	// has an authenticator app until it gives that app's code
	// (authenticatorLocks), whatever other ways the person has.
	code bool
}

func (s *Server) proofStateOf(r *http.Request, p *Principal) (proofState, error) {
	ctx := r.Context()
	var st proofState
	ways, err := s.secondProofsOf(ctx, p.UserID)
	if err != nil {
		return st, err
	}
	st.ways = ways
	if key := s.sessionDeviceKey(r, p); key != nil {
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_device_proved($1, $2)`, p.UserID, key).Scan(&st.deviceProved); err != nil {
			return st, err
		}
	}
	if codeSession(p) && !st.deviceProved {
		st.code = true
		st.needed, st.unprovable = ways.any(), !ways.any()
	}
	return st, nil
}

// authenticatorLocks reports whether the session must give a code from
// the person's authenticator app before it enters tenant: a session made
// by a code to their phone or chat, on a device with no second proof, and
// they have an authenticator there. The code to the phone proves only
// that someone holds the number today; the authenticator is a second
// proof the person can give in that business, so they are not let in as
// someone with none to give is.
func (s *Server) authenticatorLocks(ctx context.Context, user, tenant uuid.UUID, proof proofState) (bool, error) {
	if !proof.code {
		return false, nil
	}
	return s.authenticatorIn(ctx, user, tenant)
}

// authenticatorIn is whether the person has a confirmed authenticator app
// in a business they belong to.
func (s *Server) authenticatorIn(ctx context.Context, user, tenant uuid.UUID) (bool, error) {
	var has bool
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM member_mfa f WHERE f.tenant_id = $1 AND f.user_id = $2 AND f.totp_confirmed_at IS NOT NULL)
			AND EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = $1 AND m.user_id = $2)`, tenant, user).Scan(&has)
	})
	return has, err
}

// secondProofRequiredOut is the 401 that asks for a second proof first.
// totp: the business being entered takes a code from the person's
// authenticator app, given with the switch ({tenant_id, totp}).
func secondProofRequiredOut(w http.ResponseWriter, ways secondProofWays, totp bool) {
	out := map[string]any{"error": "this is a new device: prove it is you another way first (a passkey, a link to your email or your password)",
		"second_proof_required": true, "ways": ways}
	if totp {
		out["error"] = "this is a new device: enter a code from your authenticator app for this business first"
		if ways.any() {
			out["error"] = "this is a new device: prove it is you another way first (a code from your authenticator app for this business, a passkey, a link to your email or your password)"
		}
		out["totp"] = true
	}
	writeJSON(w, http.StatusUnauthorized, out)
}

// refuseUnproved answers 401 second_proof_required, and reports true, for
// a session made by a code on a device without a second proof, of someone
// who could give one: such a session adds no way of signing in (a passkey,
// an authenticator, a password, an email, a chat or a PIN), or a holder of
// a reissued number would make the account theirs (§5.4). The session's
// method and device carry over switching and Start something
// (taskiem_auth_session_move), so a business session made from one is
// held the same.
func (s *Server) refuseUnproved(w http.ResponseWriter, r *http.Request) bool {
	p := principalFrom(r.Context())
	if p == nil || !codeSession(p) {
		return false
	}
	st, err := s.proofStateOf(r, p)
	if err != nil {
		s.fail(w, r, err)
		return true
	}
	if st.needed {
		secondProofRequiredOut(w, st.ways, false)
		return true
	}
	return false
}

// businessLock is what stands between the session and a business of the
// person's: "" when nothing does, else sso_required, passkey_required or
// second_proof_required.
func (s *Server) businessLock(ctx context.Context, p *Principal, tenant uuid.UUID, proof proofState) (string, error) {
	if !p.Personal && tenant == p.TenantID {
		return "", nil
	}
	if p.AuthMethod == "sso" {
		return "sso_required", nil // single sign-on vouches for one business (switch.go)
	}
	var enforced bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_sso_enforced($1, $2)`, p.UserID, tenant).Scan(&enforced); err != nil {
		return "", err
	}
	if enforced {
		return "sso_required", nil
	}
	// Held to passkeys there, with one: only a passkey session enters (the
	// same test a password sign-in meets, passkey_rule.go). Held without
	// one, the person enters to add one (EnrolOnly), as on signing in.
	if p.AuthMethod != "passkey" {
		if _, err := s.passwordSigninTenant(ctx, p.UserID, tenant); errors.Is(err, errPasskeyRequired) {
			return "passkey_required", nil
		} else if err != nil {
			return "", err
		}
	}
	if proof.needed {
		return "second_proof_required", nil
	}
	// No other second proof to give, yet an authenticator app in this
	// business: its code is asked before the session enters.
	if held, err := s.authenticatorLocks(ctx, p.UserID, tenant, proof); err != nil || held {
		return "second_proof_required", err
	}
	return "", nil
}

// businessesWithLocks is the person's businesses, each with what locks it
// for this session (§6's switcher).
func (s *Server) businessesWithLocks(r *http.Request, p *Principal, proof proofState) ([]map[string]any, error) {
	ts, err := s.tenantsOf(r.Context(), p.UserID)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(ts))
	for _, t := range ts {
		b := map[string]any{"id": t.ID, "name": t.Name, "kind": t.Kind, "locked": false, "lock": nil}
		if !p.Personal && t.ID == p.TenantID {
			b["current"] = true
		} else {
			lock, err := s.businessLock(r.Context(), p, t.ID, proof)
			if err != nil {
				return nil, err
			}
			if lock != "" {
				b["locked"], b["lock"] = true, lock
			}
			if lock == "second_proof_required" {
				// Its authenticator's code opens it, given with the switch.
				if totp, err := s.authenticatorLocks(r.Context(), p.UserID, t.ID, proof); err != nil {
					return nil, err
				} else if totp {
					b["totp"] = true
				}
			}
		}
		out = append(out, b)
	}
	return out, nil
}

// personalMe is GET /v1/me for a personal session.
func (s *Server) personalMe(w http.ResponseWriter, r *http.Request, p *Principal) {
	ctx := r.Context()
	var email, name string
	var verified, chatSignin, passkeyOnly bool
	if err := db.InPersonTx(ctx, s.Store.Pool, p.UserID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT email, name, email_verified_at IS NOT NULL, chat_signin, passkey_only FROM users WHERE id = $1`, p.UserID).
			Scan(&email, &name, &verified, &chatSignin, &passkeyOnly)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	user := map[string]any{"id": p.UserID, "email": email, "name": name, "email_verified": verified, "email_placeholder": emailPlaceholder(email),
		"chat_signin": chatSignin, "passkey_only": passkeyOnly, "phone": s.phoneOf(ctx, p.UserID), "photo": photoOut(s.photoOf(ctx, p.UserID))["photo"]}
	proof, err := s.proofStateOf(r, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	businesses, err := s.businessesWithLocks(r, p, proof)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := map[string]any{"tenant_id": nil, "personal": true, "roles": []string{}, "permissions": []string{}, "auth_method": p.AuthMethod,
		"user": user, "businesses": businesses, "second_proof": secondProofOut(proof, len(businesses) > 0)}
	signInWayOut(user, proof.ways, len(businesses) > 0)
	hold, err := s.numberHoldOf(r, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out["number_check"] = numberCheckOut(hold)
	if len(businesses) == 0 {
		var invited []uuid.UUID
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_invited_tenants($1)`, p.UserID).Scan(&invited); err == nil && len(invited) > 0 {
			out["invitations_only"] = true
		}
	}
	if t := s.meTerms(ctx, p.UserID); t != nil {
		out["terms"] = t
	}
	writeJSON(w, http.StatusOK, out)
}

// secondProofOut is what /v1/me says of second proofs: whether one is
// needed to enter the person's businesses from this device, whether the
// device has one, and which the person could give.
func secondProofOut(st proofState, inBusiness bool) map[string]any {
	return map[string]any{"required": st.needed && inBusiness, "device_proved": st.deviceProved, "ways": st.ways}
}

// phoneOf is the person's phone, "" when they have none.
func (s *Server) phoneOf(ctx context.Context, user uuid.UUID) any {
	var n *string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_phone_of($1)`, user).Scan(&n); err != nil || n == nil {
		return nil
	}
	return *n
}

// enterJoined moves a personal session into a business the person has just
// joined, unless its rules ask for another sign-in ({sign_in: lock}, and
// the personal session goes on): its single sign-on, a passkey, or a
// second proof for a session made by a code on an unproved device
// ({sign_in: second_proof_required, ways}).
func (s *Server) enterJoined(w http.ResponseWriter, r *http.Request, p *Principal, tenant uuid.UUID) (map[string]any, error) {
	ctx := r.Context()
	proof, err := s.proofStateOf(r, p)
	if err != nil {
		return nil, err
	}
	lock, err := s.businessLock(ctx, p, tenant, proof)
	if err != nil {
		return nil, err
	}
	if lock == "second_proof_required" {
		// Joined, but entered only once this device is proved: the person
		// proves it, then switches (§5.4).
		out := map[string]any{"sign_in": lock, "ways": proof.ways}
		if totp, err := s.authenticatorLocks(ctx, p.UserID, tenant, proof); err != nil {
			return nil, err
		} else if totp {
			out["totp"] = true
		}
		return out, nil
	}
	if lock != "" {
		return map[string]any{"sign_in": lock}, nil
	}
	next := newToken()
	var moved bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_session_move($1, $2, $3, $4)`, hashToken(s.sessionToken(r)), hashToken(next), tenant, clientIP(r)).Scan(&moved); err != nil {
		return nil, err
	}
	if !moved {
		return map[string]any{"sign_in": "session_ended"}, nil
	}
	tenants, err := s.userTenants(ctx, p.UserID)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"tenants": tenants, "personal": false}
	s.deliverSession(w, !p.viaCookie, next, out)
	return out, nil
}
