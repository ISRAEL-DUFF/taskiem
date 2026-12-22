package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/schools"
)

// Permissions (spec 13.3): engine/access holds them and the built-in
// roles, for the API and the engine packages that decide who gets what.
const (
	PermWorkflowRead     = access.WorkflowRead
	PermWorkflowEdit     = access.WorkflowEdit
	PermWorkflowPublish  = access.WorkflowPublish
	PermRunRead          = access.RunRead
	PermRunStart         = access.RunStart
	PermRunCancel        = access.RunCancel
	PermRunResolve       = access.RunResolve
	PermApprovalDecide   = access.ApprovalDecide
	PermPIIReveal        = access.PIIReveal
	PermPIIErase         = access.PIIErase
	PermSecretManage     = access.SecretManage
	PermConnectionManage = access.ConnectionManage
	PermMemberManage     = access.MemberManage
	PermAuditRead        = access.AuditRead
	PermGitManage        = access.GitManage
	PermPolicyManage     = access.PolicyManage
	PermConnectorManage  = access.ConnectorManage
	PermRoleManage       = access.RoleManage
	PermSCIM             = access.SCIM // an identity provider's key
	PermAlertManage      = access.AlertManage
	// Data tables (decision 0033): reading a table's rows, and creating
	// and changing tables and rows.
	PermTableRead = access.TableRead
	PermTableEdit = access.TableEdit
	// Storefronts and hosted forms (decisions 0036, 0037): the public
	// pages and the websites allowed to embed them.
	PermStorefrontManage = access.StorefrontManage
	// PermOrderHandle is working the orders without the storefront's
	// settings; PermOrders is either (Can reads "a|b" as either).
	PermOrderHandle = access.OrderHandle
	PermOrders      = access.StorefrontManage + "|" + access.OrderHandle
	// PermSavedManage is changing the business's saved things.
	PermSavedManage = access.SavedManage
	PermMoneyPay    = access.MoneyPay
	// PermPayrollRead is seeing the payroll Payrolla keeps.
	PermPayrollRead = access.PayrollRead
	// PermPayrollApprove is approving the payroll as one's linked Payrolla
	// user, and linking to it (P4b).
	PermPayrollApprove = access.PayrollApprove
	// PermPayrollPrepare is adding and changing staff and pay, and
	// preparing runs, in Payrolla (P4b).
	PermPayrollPrepare = access.PayrollPrepare
	// PermPayrollSee is seeing a run: each payroll permission comes with
	// seeing it.
	PermPayrollSee = access.PayrollRead + "|" + access.PayrollPrepare + "|" + access.PayrollApprove
	// PermPayrollPeople is seeing who may approve the payroll and how it is
	// connected: either payroll permission.
	PermPayrollPeople = access.PayrollRead + "|" + access.PayrollApprove
	// PermTaskGive is giving staff tasks and seeing everyone's: those who
	// run the business (staff_tasks.go).
	PermTaskGive = access.MemberManage + "|" + access.InvoiceManage
	// PermFormLinks mints one-time links to a link form (forms 8.4).
	PermFormLinks = access.FormLinks
	// PermPageEdit and PermPagePublish are the business's pages (pages.go).
	PermPageEdit    = access.PageEdit
	PermPagePublish = access.PagePublish
)

// allPermissions are every permission, in the role editor's order.
var allPermissions = access.All

// rolePermissions are the built-in roles (spec 13.3, engine/access). Any
// other membership role (e.g. "credit_officer") is a custom role or a
// business role that only qualifies the member for approval steps naming
// it, on top of approval.decide.
var rolePermissions = access.Roles

// Principal is who is calling.
type Principal struct {
	TenantID    uuid.UUID
	UserID      uuid.UUID // zero for API keys
	KeyID       uuid.UUID // zero for users
	Roles       []string
	Permissions map[string]bool
	Environment string // API keys may be limited to one environment
	// KeyOwner is the person an API key belongs to: it acts within their
	// current permissions, and counts as them for four-eyes.
	KeyOwner uuid.UUID
	// KeyOwnerRoles are the key owner's roles now: only who may start a
	// workflow (decision 0073, mayStart) reads them; a key gains nothing
	// else from them.
	KeyOwnerRoles []string
	// AuthMethod is how the session signed in: password, passkey, sso or
	// chat (a code or link sent to a bound chat, chat_signin.go).
	AuthMethod string
	// SignedInAt is when the session signed in (sessions only); renewing a
	// phone's session does not change it.
	SignedInAt time.Time
	// Device marks a phone app's session, which stays signed in (devices.go).
	Device bool
	// SecondWay is the owner's switch as it stands for this member
	// (second_way.go); heldBySecondWay are the permissions it took.
	SecondWay       secondWay
	heldBySecondWay map[string]bool
	// EnrolOnly marks a password session of an administrator held to
	// passkeys: it may only enrol one.
	EnrolOnly bool
	// PasskeyRequired marks a password or chat session of someone held to
	// passkeys who has one: refused, to sign in with it (passkey_rule.go).
	PasskeyRequired bool
	// PasskeyReason is why the person is held to passkeys: personal,
	// deployment or business.
	PasskeyReason string
	// EndUser is set for an embed app's end user (embed.go): a lightweight
	// principal in a sub-tenant, with neither UserID nor KeyID.
	EndUser *EndUser
	// Run is a workflow run acting through link@1 (link_connector.go):
	// it acts as the system, "workflow:<run>".
	Run uuid.UUID
	// Personal is a person's own session, in no business (personal.go,
	// docs/spec/taskiem-for-everyone.md §5.2): UserID only, no tenant, no
	// roles; it reaches the person's own routes only.
	Personal bool
	// Invitee is a person with no membership signed in to answer their
	// invitations (invitations.go): UserID only, no tenant, no permissions.
	// New sign-ins make personal sessions instead; these are still read.
	Invitee                   bool
	inviteeEmail, inviteeName string
	viaCookie                 bool
	// you marks the person acting as the owner of their own money space,
	// on You (money_space.go asYou): never a business, whatever it reaches.
	you bool
	// youHeld is a money space's state when it is not active, "on_hold"
	// or "closed": only You's Taskiem chat is reached then, its money
	// answered with how the wallet stands (you_chat.go).
	youHeld string
	// Agent is set when a field agent acts in a business through a session
	// (agents.go): TenantID is the business, UserID the agent's user, who
	// is not a member; the permissions are agentPermissions.
	Agent *AgentAccess
}

// Can reports whether the principal holds perm; "a|b" is either of them.
func (p *Principal) Can(perm string) bool {
	if a, b, either := strings.Cut(perm, "|"); either {
		return p.Permissions[a] || p.Can(b)
	}
	return p.Permissions[perm]
}

// heldFor is whether the owner's switch holds back perm ("a|b": either),
// which the principal would otherwise have (second_way.go).
func (p *Principal) heldFor(perm string) bool {
	if a, b, either := strings.Cut(perm, "|"); either {
		return p.heldBySecondWay[a] || p.heldFor(b)
	}
	return p.heldBySecondWay[perm]
}

// businessRoles are the principal's roles that are not built in (a
// "credit_officer"): each lets its holder decide approvals naming it.
func (p *Principal) businessRoles() []string {
	var out []string
	for _, r := range p.Roles {
		if _, builtin := rolePermissions[r]; !builtin {
			out = append(out, r)
		}
	}
	return out
}

// mayDecide reports whether the principal may decide an approval for role
// (nil: any approver): with approval.decide, or by holding the business
// role it names (no-technical-steps N3).
func (p *Principal) mayDecide(role *string) bool {
	if p.Can(PermApprovalDecide) {
		return true
	}
	if p.SecondWay.Held {
		return false // approving is held back (second_way.go)
	}
	return role != nil && slices.Contains(p.businessRoles(), *role)
}

// mayDecideAny reports whether the principal may decide some approvals.
func (p *Principal) mayDecideAny() bool {
	// Working the orders decides the shop's own order steps (orderVoteRoles).
	return p.Can(PermApprovalDecide) || (len(p.businessRoles()) > 0 && !p.SecondWay.Held) || p.Can(PermOrders)
}

// currentApprovalRole is an approval's current role.
func currentApprovalRole(ctx context.Context, tx pgx.Tx, run uuid.UUID, step string) (*string, error) {
	var role *string
	err := tx.QueryRow(ctx, `SELECT role FROM approvals WHERE run_id = $1 AND step_id = $2`, run, step).Scan(&role)
	return role, err
}

// HasRole reports whether the principal holds a membership role (an
// owner counts for every role, as for approvals).
func (p *Principal) HasRole(role string) bool {
	if role == "owner" {
		return p.IsOwner()
	}
	return slices.Contains(p.Roles, role) || p.IsOwner()
}

// IsOwner is the one owner check: whether the principal is an owner of the
// business who may act as one now. An owner held back by the business's
// second-way switch (second_way.go) is not: the switch takes their
// permissions, and what only an owner does asks for no permission, so it
// is refused here. Adding a second way asks for no owner, and lifts it.
// No handler reads the role itself (TestOwnerChecksGoThroughIsOwner).
func (p *Principal) IsOwner() bool {
	return slices.Contains(p.Roles, "owner") && !p.SecondWay.Held
}

// notOwnerOut is the 403 for what only an owner does: msg, or, for an
// owner the second-way switch holds back, what lifts it.
func notOwnerOut(w http.ResponseWriter, p *Principal, msg string) {
	if p != nil && p.SecondWay.Held && slices.Contains(p.Roles, "owner") {
		secondWayHeldOut(w)
		return
	}
	writeErr(w, http.StatusForbidden, msg)
}

func (p *Principal) Actor() string {
	if p.Run != uuid.Nil {
		return "workflow:" + p.Run.String()
	}
	if p.Agent != nil {
		return "agent:" + p.Agent.Code
	}
	if p.EndUser != nil {
		return p.EndUser.Actor()
	}
	if p.KeyID != uuid.Nil {
		return "key:" + p.KeyID.String()
	}
	return p.UserID.String()
}

// Human is the person behind the caller: the user, or an API key's owner.
func (p *Principal) Human() uuid.UUID {
	if p.EndUser != nil {
		return p.EndUser.ID
	}
	if p.KeyID != uuid.Nil {
		return p.KeyOwner
	}
	return p.UserID
}

func (p *Principal) ActorType() string {
	if p.Run != uuid.Nil {
		return "system"
	}
	if p.Agent != nil {
		return "agent"
	}
	if p.EndUser != nil {
		return "end_user"
	}
	if p.KeyID != uuid.Nil {
		return "api_key"
	}
	return "user"
}

type ctxKey struct{}

func principalFrom(ctx context.Context) *Principal {
	p, _ := ctx.Value(ctxKey{}).(*Principal)
	return p
}

const (
	sessionCookieName = "taskiem_session"
	sessionTTL        = 12 * time.Hour
	apiKeyPrefix      = "tsk_key_"
	csrfHeader        = "X-Taskiem-Request"
)

// sessionCookie is the session cookie's name. Where cookies are Secure
// (production) it carries the __Host- prefix: a browser takes such a
// cookie only from this host over https, with Path=/ and no Domain, so
// another host under the same domain cannot plant a session of its own
// choosing for this one (security review WEB-6). The plain name is not
// read there at all. Over plain http (local development, tests) browsers
// refuse the prefix, so the plain name is used.
func (s *Server) sessionCookie() string {
	if s.SecureCookies {
		return "__Host-" + sessionCookieName
	}
	return sessionCookieName
}

// bindingCookie is the name and path of a cookie that ties a redirect
// flow (single sign-on, linking a connection, adding Taskiem to Slack) to
// the browser that started it. Where cookies are Secure it is host-locked
// as the session cookie is: named __Host-, with Path=/ and no Domain, so
// another host under the same domain cannot plant one and have this
// browser finish a flow someone else started. The plain name is not read
// there. Over plain http browsers refuse the prefix, so the plain name
// and its narrow path are used.
func (s *Server) bindingCookie(name, path string) (string, string) {
	if s.SecureCookies {
		return "__Host-" + name, "/"
	}
	return name, path
}

func hashToken(tok string) []byte {
	h := sha256.Sum256([]byte(tok))
	return h[:]
}

func newToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// --- passwords (argon2id, OWASP parameters) ---

const (
	argonTime    = 2
	argonMemory  = 19 * 1024
	argonThreads = 1
	argonKeyLen  = 32
)

func hashPassword(pw string) string {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	key := argon2.IDKey([]byte(pw), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
}

func checkPassword(encoded, pw string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil {
		return false
	}
	got := argon2.IDKey([]byte(pw), salt, t, m, p, uint32(len(want))) //nolint:gosec // length of a stored 32-byte key
	return subtle.ConstantTimeCompare(got, want) == 1
}

// dummyHash is checked for unknown emails so timing does not reveal them.
var dummyHash = hashPassword(newToken())

// --- authentication middleware ---

// ssoSessionOut is the 403 for a single sign-on session asking for
// something of the person's own.
func ssoSessionOut(w http.ResponseWriter) {
	writeJSON(w, http.StatusForbidden, map[string]any{"error": "you signed in with your organisation's single sign-on, which opens that business only: sign in yourself for your own side", "sso_session": true})
}

// errSSOAgent: a single sign-on session named a field agent's session.
var errSSOAgent = errors.New("a single sign-on session does not act as a field agent")

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := s.resolve(r)
		if errors.Is(err, errSSOAgent) {
			ssoSessionOut(w)
			return
		}
		if errors.Is(err, errAgentSession) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": err.Error(), "agent_session_ended": true})
			return
		}
		if err != nil || p == nil {
			writeErr(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if p.Invitee && !inviteeAllowed(r.Method, r.URL.Path) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "you belong to no organisation yet: accept an invitation first", "invitations_only": true})
			return
		}
		if p.Personal && !personalAllowed(r.Method, r.URL.Path) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "this is your own side: switch to a business for this", "personal_only": true})
			return
		}
		if p.AuthMethod == "sso" && ssoRefused(r.Method, r.URL.Path) {
			// Single sign-on vouches for the person in one business, by that
			// business's identity provider: it opens nothing of their own
			// side (their wallet, chats, phone, PIN, devices, how they sign
			// in), which is not the business's to enter (personal.go).
			ssoSessionOut(w)
			return
		}
		// An account unused for 180 days, reached by a code to its number:
		// nothing opens until a second proof (number_check.go).
		if !s.numberGate(w, r, p) {
			return
		}
		if p.Agent != nil && !agentAllowed(r.Method, r.URL.Path) {
			writeErr(w, http.StatusForbidden, "in a business, a field agent works on its page and the tables behind it only")
			return
		}
		if p.Agent == nil && access.GateOnly(p.Permissions) && !gateAllowed(r.Method, r.URL.Path) {
			// The gate role: one screen, every other route refused (schools.go).
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "the gate role sees the gate screen only", "gate_only": true})
			return
		}
		if p.PasskeyRequired && r.URL.Path != "/v1/auth/logout" {
			passkeyRequiredOut(w)
			return
		}
		if p.EnrolOnly && !enrolOnly[r.Method+" "+r.URL.Path] {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "administrators sign in with a passkey: add one to continue", "enrol_passkey": true})
			return
		}
		// Cookie sessions must prove the request came from our own pages.
		if p.viaCookie && r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get(csrfHeader) == "" {
			writeErr(w, http.StatusForbidden, "missing "+csrfHeader+" header")
			return
		}
		// A part of Taskiem the business has turned off is refused here, for
		// every route under its paths (areas.go).
		if !s.areaGate(w, r, p) {
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, p)))
	})
}

func (s *Server) resolve(r *http.Request) (*Principal, error) {
	ctx := r.Context()
	tok, viaCookie := "", false
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		tok = strings.TrimPrefix(h, "Bearer ")
	} else if c, err := r.Cookie(s.sessionCookie()); err == nil {
		tok, viaCookie = c.Value, true
	}
	if tok == "" || strings.HasPrefix(tok, opsTokenPrefix) {
		// An operator's session is never a tenant's (decision 0027).
		return nil, nil
	}
	if strings.HasPrefix(tok, apiKeyPrefix) {
		var p Principal
		var perms []string
		var env *string
		var owner *uuid.UUID
		err := s.Store.Pool.QueryRow(ctx, `SELECT key_id, tenant_id, permissions, environment, owner_id FROM taskiem_auth_api_key($1)`, hashToken(tok)).
			Scan(&p.KeyID, &p.TenantID, &perms, &env, &owner)
		if err != nil {
			return nil, err
		}
		if owner == nil {
			return nil, errors.New("api key has no owner")
		}
		// A key acts within what its owner may do now: it loses whatever
		// they lose, and stops when they leave the tenant.
		p.KeyOwner = *owner
		held := Principal{TenantID: p.TenantID, UserID: p.KeyOwner, Permissions: map[string]bool{}}
		if err := s.loadRoles(ctx, &held); err != nil {
			return nil, err
		}
		if len(held.Roles) == 0 || !s.userActive(ctx, p.TenantID, p.KeyOwner) {
			return nil, errors.New("api key owner is no longer a member")
		}
		p.KeyOwnerRoles = held.Roles
		p.Permissions = map[string]bool{}
		for _, x := range perms {
			if held.Permissions[x] {
				p.Permissions[x] = true
			}
		}
		if env != nil {
			p.Environment = *env
		}
		_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE api_keys SET last_used_at = now() WHERE id = $1`, p.KeyID)
			return err
		})
		return &p, nil
	}
	p := Principal{viaCookie: viaCookie, Permissions: map[string]bool{}}
	var lastUsed *time.Time
	var tenant *uuid.UUID
	if err := s.Store.Pool.QueryRow(ctx, `SELECT user_id, tenant_id, auth_method, signed_in_at, device, last_used_at FROM taskiem_auth_session($1)`, hashToken(tok)).
		Scan(&p.UserID, &tenant, &p.AuthMethod, &p.SignedInAt, &p.Device, &lastUsed); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Perhaps someone with no membership answering invitations.
			return s.resolveInvitee(r, tok, viaCookie)
		}
		return nil, err
	}
	if tenant == nil {
		// The person's own session, in no business (personal.go).
		p.Personal = true
		if p.Device {
			s.touchDevice(ctx, tok, lastUsed)
		}
		return &p, nil
	}
	p.TenantID = *tenant
	if err := s.loadRoles(ctx, &p); err != nil {
		return nil, err
	}
	if len(p.Roles) == 0 {
		return nil, errors.New("no membership")
	}
	if p.Device {
		// A phone's session is renewed by use (devices.go): a member's use,
		// not a request refused for having none.
		s.touchDevice(ctx, tok, lastUsed)
	}
	// Held to passkeys (passkey_rule.go): without one, a session that did
	// not sign in with a passkey can only add one; with one, a password or
	// chat session is refused, to sign in with it.
	if p.AuthMethod != "passkey" {
		h, err := s.passkeyHoldOf(ctx, p.UserID, p.TenantID, p.Permissions)
		if err != nil {
			return nil, err
		}
		if h.held {
			p.PasskeyReason = h.reason
			// Single sign-on is the business's own proof of the person: it
			// is not sent away to a passkey, and, since it proves nothing
			// for adding one (proveFactor), not held to adding one either.
			p.EnrolOnly = !h.has && p.AuthMethod != "sso"
			p.PasskeyRequired = h.has && p.AuthMethod != "sso"
		}
	}
	if h := r.Header.Get(agentSessionHeader); h != "" {
		// A field agent acting in a business (agents.go). A session made
		// by one business's single sign-on opens that business only: its
		// identity provider's word is not carried into a business that
		// invited the agent and never trusted that provider.
		if p.AuthMethod == "sso" {
			return nil, errSSOAgent
		}
		return s.agentPrincipal(ctx, &p, h)
	}
	return &p, nil
}

// userActive reports whether a member's account is enabled.
func (s *Server) userActive(ctx context.Context, tenant, user uuid.UUID) bool {
	var status string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT status FROM users WHERE id = $1`, user).Scan(&status)
	})
	return err == nil && status == "active"
}

// loadRoles fills a user principal's roles and permissions.
func (s *Server) loadRoles(ctx context.Context, p *Principal) error {
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		return s.loadRolesTx(ctx, tx, p)
	})
}

// loadRolesTx is loadRoles in tx, which has the principal's business in
// scope.
func (s *Server) loadRolesTx(ctx context.Context, tx pgx.Tx, p *Principal) error {
	rows, err := tx.Query(ctx, `SELECT m.role, r.permissions FROM memberships m
		LEFT JOIN roles r ON r.tenant_id = m.tenant_id AND r.name = m.role
		WHERE m.tenant_id = $1 AND m.user_id = $2 ORDER BY m.role`, p.TenantID, p.UserID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var role string
		var custom []string
		if err := rows.Scan(&role, &custom); err != nil {
			return err
		}
		p.Roles = append(p.Roles, role)
		perms, builtin := rolePermissions[role]
		// A business's own role wins over a built-in one of the same
		// name made after it (cashier, shift_manager came in chat tools
		// phase 5): nobody's permissions change underneath them.
		if !builtin || custom != nil {
			perms = custom // a custom role, or none for a business role
		}
		for _, perm := range perms {
			p.Permissions[perm] = true
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	if len(p.Roles) == 0 || p.UserID == uuid.Nil {
		return nil
	}
	// The owner's switch (second_way.go): past its grace, a member
	// with no passkey or authenticator loses the affected powers.
	w, err := s.secondWayTx(ctx, tx, p.TenantID, p.UserID, p.Permissions, len(p.businessRoles()) > 0)
	if err != nil {
		return err
	}
	if p.AuthMethod == "sso" {
		w.Has, w.Held = true, false // the identity provider vouches
	}
	p.holdSecondWay(w)
	return nil
}

// memberCanTx reports whether user, a member of tenant (in scope in tx),
// holds perm now: their account is enabled, a role of theirs gives it,
// and the owner's switch does not hold it back (second_way.go). It is
// asked of someone who is not the one signed in; sso is whether they
// acted in a session single sign-on vouched for.
func (s *Server) memberCanTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, perm string, sso bool) (bool, error) {
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM users WHERE id = $1`, user).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	if status != "active" {
		return false, nil
	}
	p := Principal{TenantID: tenant, UserID: user, Permissions: map[string]bool{}}
	if sso {
		p.AuthMethod = "sso"
	}
	if err := s.loadRolesTx(ctx, tx, &p); err != nil {
		return false, err
	}
	return p.Can(perm), nil
}

func (s *Server) need(perm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if p := principalFrom(r.Context()); !p.Can(perm) {
				if p.heldFor(perm) {
					secondWayHeldOut(w)
					return
				}
				writeErr(w, http.StatusForbidden, "requires "+perm)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// --- login, logout, signup, me ---

type loginReq struct {
	Email    string    `json:"email"`
	Password string    `json:"password"`
	TenantID uuid.UUID `json:"tenant_id,omitempty"`
	// Bearer asks for the session token in the answer, for API and CLI
	// clients; without it the session is a cookie the page cannot read
	// (S35).
	Bearer bool `json:"bearer,omitempty"`
	// Device names the phone the app is on: a session that stays signed in
	// (devices.go).
	Device *deviceReq `json:"device,omitempty"`
}

// jsonOnly refuses a body that is not JSON. A cross-site page can POST a
// form or text/plain without asking first, but not JSON, so a sign-in
// endpoint that takes only JSON cannot be driven from another site to sign
// the browser in to someone else's account.
func jsonOnly(w http.ResponseWriter, r *http.Request) bool {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		writeErr(w, http.StatusUnsupportedMediaType, "send the body as application/json")
		return false
	}
	return true
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if !jsonOnly(w, r) {
		return
	}
	if !s.loginAttempt(r.Context(), "login:"+limitIP(r)) {
		writeErr(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}
	var req loginReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	r, asked := askDevice(w, r, req.Device, req.Bearer)
	if !asked {
		return
	}
	// Per account too, so guesses spread over many addresses still meet a
	// limit.
	if !s.loginAttempt(r.Context(), "login-email:"+strings.ToLower(strings.TrimSpace(req.Email))) {
		writeErr(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}
	ctx := r.Context()
	// The account's own lock, kept in the database for every server: after
	// four wrong passwords in a row each further one makes the next try
	// wait, longer each time (migration 01584). It is kept by the email as
	// typed, account or none, so it tells nobody who has one; while it
	// runs, the right password waits too.
	who := loginKey(req.Email)
	var wait int
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_login_wait($1)`, who).Scan(&wait); err != nil {
		s.fail(w, r, err)
		return
	}
	if wait > 0 {
		loginWaitOut(w, wait)
		return
	}
	var userID uuid.UUID
	var hash *string
	var status string
	err := s.Store.Pool.QueryRow(ctx, `SELECT user_id, password_hash, status FROM taskiem_auth_find_user($1)`, req.Email).Scan(&userID, &hash, &status)
	stored := dummyHash
	if err == nil && hash != nil {
		stored = *hash
	}
	ok := checkPassword(stored, req.Password) && err == nil && hash != nil && status == "active"
	if !ok {
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_login_failed($1)`, who).Scan(&wait); err != nil {
			s.fail(w, r, err)
			return
		}
		writeErr(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if _, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_auth_login_ok($1)`, who); err != nil {
		s.fail(w, r, err)
		return
	}
	// Someone held to passkeys who has one signs in with it
	// (passkey_rule.go): the business asked for, or the first they are
	// not held in.
	tenant, err := s.passwordSigninTenant(ctx, userID, req.TenantID)
	if errors.Is(err, errPasskeyRequired) {
		passkeyRequiredOut(w)
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.startSession(w, r, userID, tenant, "password", req.Bearer)
}

// loginKey is how an email's wrong passwords are counted: a digest of the
// email as sign-in compares it.
func loginKey(email string) []byte {
	h := sha256.Sum256([]byte("login:" + strings.ToLower(strings.TrimSpace(email))))
	return h[:]
}

// loginWaitOut tells a sign-in to wait: 429 with Retry-After.
func loginWaitOut(w http.ResponseWriter, seconds int) {
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	writeErr(w, http.StatusTooManyRequests, "too many wrong passwords for this email: wait a little, then try again, or reset the password")
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	// The session that authenticated this request, chosen as resolve
	// chooses it: a bearer token before a cookie.
	tok := s.sessionToken(r)
	var err error
	switch p := principalFrom(r.Context()); {
	case p.Invitee:
		_, err = s.Store.Pool.Exec(r.Context(), `SELECT taskiem_auth_invitee_end($1)`, hashToken(tok))
	case p.Personal:
		_, err = s.Store.Pool.Exec(r.Context(), `SELECT taskiem_auth_session_end($1)`, hashToken(tok))
	default:
		err = s.tx(r, func(tx pgx.Tx) error {
			_, err := tx.Exec(r.Context(), `UPDATE sessions SET revoked_at = now() WHERE token_hash = $1`, hashToken(tok))
			return err
		})
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: s.sessionCookie(), Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: s.SecureCookies, SameSite: http.SameSiteStrictMode}) //nolint:gosec // as in login
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if p.Personal {
		s.personalMe(w, r, p)
		return
	}
	if p.Invitee {
		writeJSON(w, http.StatusOK, map[string]any{"tenant_id": nil, "roles": []string{}, "permissions": []string{}, "auth_method": p.AuthMethod,
			"invitations_only": true, "user": map[string]any{"id": p.UserID, "email": p.inviteeEmail, "name": p.inviteeName}})
		return
	}
	perms := make([]string, 0, len(p.Permissions))
	for k := range p.Permissions {
		perms = append(perms, k)
	}
	slices.Sort(perms)
	out := map[string]any{"tenant_id": p.TenantID, "roles": p.Roles, "permissions": perms, "auth_method": p.AuthMethod, "enrol_passkey": p.EnrolOnly,
		"passkey_reason": p.PasskeyReason}
	if p.SecondWay.Covered {
		// The owner's switch asks this member for a second way (second_way.go).
		out["second_way"] = secondWayOut(p.SecondWay)
	}
	if codeSession(p) {
		// A number unused for 180 days (number_check.go).
		if hold, err := s.numberHoldOf(r, p); err == nil && hold.held {
			out["number_check"] = numberCheckOut(hold)
		}
	}
	if p.UserID != uuid.Nil {
		var email, name string
		chatSignin, passkeyOnly := true, false
		var verified bool
		_ = s.tx(r, func(tx pgx.Tx) error {
			return tx.QueryRow(r.Context(), `SELECT email, name, email_verified_at IS NOT NULL, chat_signin, passkey_only FROM users WHERE id = $1`, p.UserID).Scan(&email, &name, &verified, &chatSignin, &passkeyOnly)
		})
		// A sign-in name that receives no mail (an account made in chat):
		// the web app offers Add your email (chat_doors.go).
		out["user"] = map[string]any{"id": p.UserID, "email": email, "name": name, "email_verified": verified, "email_placeholder": emailPlaceholder(email),
			"chat_signin": chatSignin, "passkey_only": passkeyOnly}
		_ = s.tx(r, func(tx pgx.Tx) error {
			out["totp"] = s.totpEnrolled(r.Context(), tx, p.UserID)
			return nil
		})
		// What the member proves themselves with to change their factors.
		if f, _, err := s.factorsOf(r.Context(), p.TenantID, p.UserID); err == nil {
			out["factors"] = f
		}
		// Terms the person has not answered yet (onboarding.go).
		if t := s.meTerms(r.Context(), p.UserID); t != nil && p.KeyID == uuid.Nil {
			out["terms"] = t
		}
	}
	// What the web app shows: the technical parts only with Advanced on,
	// and the business's name in its sidebar.
	_ = s.tx(r, func(tx pgx.Tx) error {
		on, _, err := s.advancedOf(r.Context(), tx, p.TenantID)
		out["advanced"] = on
		if err != nil {
			return err
		}
		var business, kind string
		if err := tx.QueryRow(r.Context(), `SELECT name, kind FROM tenants WHERE id = $1`, p.TenantID).Scan(&business, &kind); err == nil {
			out["tenant_name"] = business
			out["tenant_kind"] = kind // a business or workflows (taskiem-for-everyone §18.2)
		}
		// The Schools area, when the business turned it on (schools.go).
		out["schools"] = s.schoolsOn(r.Context(), tx, p.TenantID)
		// A teacher named in the results set-up, who sees Results with no
		// permission of their own (docs/spec/school-results.md 11).
		if on, _ := out["schools"].(bool); on && p.UserID != uuid.Nil {
			teaches, err := schools.Teaches(r.Context(), tx, p.TenantID, p.UserID)
			if err != nil {
				return err
			}
			out["teaches"] = teaches
		}
		// Which parts of Taskiem the business uses (areas.go).
		st, err := areas.Load(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		out["areas"] = st
		// A business that delivers for others (a rider): its chat has the
		// Availability tool (docs/spec/chat-riders.md).
		var delivers bool
		if err := tx.QueryRow(r.Context(), `SELECT delivers FROM business_profile WHERE tenant_id = $1`, p.TenantID).Scan(&delivers); err == nil && delivers {
			out["delivers"] = true
		}
		out["gate_only"] = access.GateOnly(p.Permissions)
		return nil
	})
	// The switcher: the person's businesses and their own side
	// (docs/spec/taskiem-for-everyone.md §6).
	out["personal"] = false
	if p.UserID != uuid.Nil && p.Agent == nil && p.KeyID == uuid.Nil {
		proof, err := s.proofStateOf(r, p)
		if err == nil {
			if bs, err := s.businessesWithLocks(r, p, proof); err == nil {
				out["businesses"] = bs
			}
			out["user"].(map[string]any)["phone"] = s.phoneOf(r.Context(), p.UserID)
			out["user"].(map[string]any)["photo"] = photoOut(s.photoOf(r.Context(), p.UserID))["photo"]
			// Whether the person has a way to prove a new device (§5.4).
			signInWayOut(out["user"].(map[string]any), proof.ways, true)
		}
	}
	// A field agent signed in as themselves lands on the agent app (N6).
	if p.UserID != uuid.Nil && p.Agent == nil && p.KeyID == uuid.Nil {
		var active bool
		if err := s.Store.Pool.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM taskiem_agent_of($1) WHERE status = 'active')`, p.UserID).Scan(&active); err == nil && active {
			out["field_agent"] = true
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// CreateTenant creates a tenant with its owner, a default workspace, and
// the dev and prod environments, for operators' tools (`taskiem bootstrap`,
// the demo school). The operator names the owner's email, so it is taken as
// confirmed, as CreateMember does: an unconfirmed email may not enrol a
// passkey or authenticator (F9), and no one else could have chosen it.
// Signup goes through createTenant and confirms the email by link.
func CreateTenant(ctx context.Context, pool *pgxpool.Pool, name, email, userName, password string) (tenant, user uuid.UUID, err error) {
	return createTenant(ctx, pool, name, areas.TenantBusiness, email, userName, password, func(tx pgx.Tx, _, user uuid.UUID) error {
		_, err := tx.Exec(ctx, `UPDATE users SET email_verified_at = now() WHERE id = $1`, user)
		return err
	})
}

// createTenant is CreateTenant, of a kind (areas.TenantBusiness or
// TenantWorkflows); then, when given, runs in the same transaction
// (signup records its onboarding and verification link).
func createTenant(ctx context.Context, pool *pgxpool.Pool, name, kind, email, userName, password string, then func(tx pgx.Tx, tenant, user uuid.UUID) error) (tenant, user uuid.UUID, err error) {
	if name == "" || !strings.Contains(email, "@") || len(password) < 12 {
		return uuid.Nil, uuid.Nil, fmt.Errorf("%w: tenant, a valid email, and a password of at least 12 characters are required", errBadRequest)
	}
	tenant, user = uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	err = db.InTenantTx(ctx, pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM taskiem_auth_find_user($1))`, email).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("%w: email already registered", errConflict)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO users (id, email, name, password_hash) VALUES ($1, $2, $3, $4)`, user, email, userName, hashPassword(password)); err != nil {
			return err
		}
		if _, err := insertTenantTx(ctx, tx, tenant, user, name, kind); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'tenant.create', $3, '{}')`, tenant, user.String(), tenant.String()); err != nil {
			return err
		}
		if then != nil {
			return then(tx, tenant, user)
		}
		return nil
	})
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
		err = fmt.Errorf("%w: email already registered", errConflict) // the same email signing up twice at once
	}
	return tenant, user, err
}

// CreateMember creates a person with a password, their email taken as
// verified, and gives them roles in a tenant, for operators' tools (the
// demo school): the roles must be built-in or exist in the tenant. An
// email registered already is a conflict.
func CreateMember(ctx context.Context, pool *pgxpool.Pool, tenant uuid.UUID, email, name, password string, roles []string) (uuid.UUID, error) {
	if !strings.Contains(email, "@") || len(password) < 12 || len(roles) == 0 {
		return uuid.Nil, fmt.Errorf("%w: a valid email, a password of at least 12 characters and a role are required", errBadRequest)
	}
	user := uuid.Must(uuid.NewV7())
	hash := hashPassword(password)
	err := db.InTenantTx(ctx, pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM taskiem_auth_find_user($1))`, email).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("%w: email already registered", errConflict)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO users (id, email, name, password_hash, email_verified_at) VALUES ($1, $2, $3, $4, now())`, user, email, name, hash); err != nil {
			return err
		}
		for _, role := range roles {
			if _, err := tx.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, $3)`, tenant, user, role); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'cli', 'member.grant', $2, $3)`, tenant, user.String(), `{"roles": ["`+strings.Join(roles, `", "`)+`"]}`)
		return err
	})
	return user, err
}

// --- members and API keys ---

type memberReq struct {
	Email string   `json:"email"`
	Name  string   `json:"name"`
	Roles []string `json:"roles"`
}

func (s *Server) listMembers(w http.ResponseWriter, r *http.Request) {
	type member struct {
		UserID uuid.UUID `json:"user_id"`
		Email  string    `json:"email"`
		Name   string    `json:"name"`
		Roles  []string  `json:"roles"`
	}
	var out []member
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT u.id, u.email, u.name, array_agg(m.role ORDER BY m.role) FROM memberships m JOIN users u ON u.id = m.user_id
			GROUP BY u.id, u.email, u.name ORDER BY u.email`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[member])
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"members": out})
}

// addMember grants roles to a person by email. Someone new is made an
// account with no password and no way in: the business chooses nothing of
// how they sign in (security audit AUTH-1). They are sent a link to choose
// a password, which proves the mailbox is theirs (or sign in by SSO).
// Someone who already has an account is a person, not the tenant's to
// claim: unless they are already a member, or their email is on one of the
// tenant's verified SSO domains (the tenant speaks for those addresses, as
// with SSO and SCIM), they are invited, and the roles apply when they
// accept. The answer is the same either way, so it does not tell whether an
// email has an account. Only an owner may grant owner.
func (s *Server) addMember(w http.ResponseWriter, r *http.Request) {
	var req memberReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.needVerified(r, true); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	if slices.Contains(req.Roles, "owner") && !p.IsOwner() {
		s.fail(w, r, fmt.Errorf("%w: only an owner can grant owner", errForbidden))
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error { return canGrant(r.Context(), tx, p, req.Roles) }); err != nil {
		s.fail(w, r, err)
		return
	}
	if len(req.Roles) == 0 || !strings.Contains(req.Email, "@") {
		s.fail(w, r, fmt.Errorf("%w: email and at least one role are required", errBadRequest))
		return
	}
	var user uuid.UUID
	var business string
	created := false
	err := s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		created = false
		err := s.Store.Pool.QueryRow(ctx, `SELECT user_id FROM taskiem_auth_find_user($1)`, req.Email).Scan(&user)
		if errors.Is(err, pgx.ErrNoRows) {
			user = uuid.Must(uuid.NewV7())
			if _, err := tx.Exec(ctx, `INSERT INTO users (id, email, name) VALUES ($1, $2, $3)`, user, req.Email, req.Name); err != nil {
				return err
			}
			created = true
			if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, p.TenantID).Scan(&business); err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else if direct, err := s.joinsDirectly(ctx, tx, user, req.Email); err != nil {
			return err
		} else if !direct {
			// An invitation they hold already keeps only what its writers
			// could still give, and each role stays its own writer's
			// (roles.go).
			if err := s.pruneInvitation(ctx, tx, p.TenantID, user, clientIP(r)); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO member_invitations (tenant_id, user_id, roles, invited_by, role_writers) VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (tenant_id, user_id) DO UPDATE SET `+invitationMergeSQL, p.TenantID, user, req.Roles, p.Actor(), writtenBy(req.Roles, p.Actor())); err != nil {
				return err
			}
			return auditTx(r, tx, "member.invite", user.String(), map[string]any{"roles": req.Roles})
		}
		for _, role := range req.Roles {
			if _, err := tx.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, p.TenantID, user, role); err != nil {
				return err
			}
		}
		return auditTx(r, tx, "member.grant", user.String(), map[string]any{"roles": req.Roles})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if created && s.attempt(r.Context(), "member-welcome:"+p.TenantID.String(), 2*time.Minute, 30) {
		email, ip := req.Email, clientIP(r)
		s.background(r.Context(), "member welcome", func(ctx context.Context) { s.sendMemberWelcome(ctx, user, email, business, ip) })
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user_id": user})
}

// joinsDirectly reports whether an existing person can be given roles in
// the tx's tenant without accepting: they are already a member, or their
// email is on one of its verified SSO domains. The domain speaks for the
// address, not for whoever holds an account under it: an account someone
// can sign in to with a password, on an email no one has proved, may be a
// stranger's who signed up with that address, so it is invited instead and
// accepts once the mailbox is proved (accountUnproved).
func (s *Server) joinsDirectly(ctx context.Context, tx pgx.Tx, user uuid.UUID, email string) (bool, error) {
	var member, domain bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM memberships WHERE user_id = $1),
		EXISTS (SELECT 1 FROM sso_domains WHERE domain = lower(split_part($2, '@', 2)) AND verified_at IS NOT NULL)`, user, email).Scan(&member, &domain)
	if err != nil || member || !domain {
		return member, err
	}
	unproved, canSignIn, err := s.accountUnproved(ctx, user)
	return !(unproved && canSignIn), err
}

// accountUnproved reports whether nobody has proved the account's email
// (taskiem_auth_account_unproved, 01561): a real address, never confirmed,
// with no password chosen from a link that reached it; and whether a
// password signs in to it. Deployments that cannot send email cannot
// confirm one, so nothing counts as unproved there (needVerified).
func (s *Server) accountUnproved(ctx context.Context, user uuid.UUID) (unproved, canSignIn bool, err error) {
	if !s.mailOn() {
		return false, false, nil
	}
	err = s.Store.Pool.QueryRow(ctx, `SELECT unproved, can_sign_in FROM taskiem_auth_account_unproved($1)`, user).Scan(&unproved, &canSignIn)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, false, nil
	}
	return unproved, canSignIn, err
}

// unprovedMsg refuses what an account on an unproved email may not do.
const unprovedMsg = "confirm your email first: open the link we sent you, or ask for a new one (Forgot password sends one too). Until then nobody knows this address is yours"

type invitation struct {
	TenantID  uuid.UUID `json:"tenant_id"`
	Tenant    string    `json:"tenant"`
	Roles     []string  `json:"roles"`
	InvitedAt time.Time `json:"invited_at"`
}

// myInvitations lists the tenants that invite the signed-in person.
func (s *Server) myInvitations(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	if p.UserID == uuid.Nil {
		writeErr(w, http.StatusForbidden, "invitations are for people, not API keys")
		return
	}
	var tenants []uuid.UUID
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_invited_tenants($1)`, p.UserID).Scan(&tenants); err != nil {
		s.fail(w, r, err)
		return
	}
	out := []invitation{}
	if len(tenants) > 0 {
		err := db.InTenantTx(ctx, s.Store.Pool, tenants, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, `SELECT i.tenant_id, t.name, i.roles, i.created_at FROM member_invitations i JOIN tenants t ON t.id = i.tenant_id
				WHERE i.user_id = $1 ORDER BY i.created_at`, p.UserID)
			if err != nil {
				return err
			}
			out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[invitation])
			return err
		})
		if err != nil {
			s.fail(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"invitations": out})
}

// acceptInvitation makes the signed-in person a member of the tenant that
// invited them, with the roles it offered (or, from SCIM, the roles its
// provisioning gives).
func (s *Server) acceptInvitation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	tenant, err := uuid.Parse(chi.URLParam(r, "tenant"))
	if err != nil || p.UserID == uuid.Nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var tenants []uuid.UUID
	if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_auth_invited_tenants($1)`, p.UserID).Scan(&tenants); err != nil {
		s.fail(w, r, err)
		return
	}
	if !slices.Contains(tenants, tenant) {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	// An invitation is to an email's owner. An account nobody has proved
	// that email for may be someone else's (made with a password of their
	// own under this address): it accepts nothing until the mailbox is
	// proved (security audit AUTH-1).
	if unproved, _, err := s.accountUnproved(ctx, p.UserID); err != nil {
		s.fail(w, r, err)
		return
	} else if unproved {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": unprovedMsg, "verify_email": true})
		return
	}
	// The invitation is taken up only if its writer could still give its
	// roles (roles.go, invitationGrantor).
	seen, err := s.invitationWriter(ctx, tenant, p.UserID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var roles []string
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var source string
		var err error
		if roles, source, err = takeInvitationTx(ctx, tx, p.UserID, seen, clientIP(r)); err != nil {
			return err
		}
		for _, role := range roles {
			if _, err := tx.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, tenant, p.UserID, role); err != nil {
				return err
			}
		}
		if source == "scim" {
			ch, err := s.scimSync(ctx, tx, tenant, p.UserID, nil)
			if err != nil {
				return err
			}
			roles = append(roles, ch.granted...)
		}
		_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'member.invitation.accept', $2, jsonb_build_object('roles', $3::jsonb, 'ip', $4::text))`,
			tenant, p.UserID.String(), toJSONB(roles), clientIP(r))
		return err
	})
	if errors.Is(err, errInvitationLapsed) {
		s.lapseInvitation(ctx, tenant, p.UserID, clientIP(r))
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := map[string]any{"tenant_id": tenant, "roles": nonNil(roles)}
	if p.Personal {
		// Now a member: the person's own session moves into the business,
		// under its rules (personal.go), a second proof included: a session
		// that needs one stays personal and is answered {sign_in:
		// second_proof_required, ways}; the person proves, then switches
		// (docs/spec/taskiem-for-everyone.md §5.4).
		more, err := s.enterJoined(w, r, p, tenant)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		for k, v := range more {
			out[k] = v
		}
	}
	if p.Invitee {
		// Now a member: the invitee session becomes one in this tenant.
		more, err := s.upgradeInvitee(w, r, p, tenant)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		for k, v := range more {
			out[k] = v
		}
	}
	writeJSON(w, http.StatusOK, out)
}

type keyReq struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	Environment string   `json:"environment,omitempty"`
	ExpiresDays int      `json:"expires_days,omitempty"`
	factorProof
}

// createKey issues a scoped API key and shows it once. A key cannot carry a
// permission its creator lacks.
//
// A key lasts up to a year and outlives the session that made it, so a
// session alone does not make one (security review AUTH-6): a person
// makes it, with a fresh proof as a factor change has (proveFactor,
// account.reauth and api_key.create). An API key makes no key: a leaked
// one would otherwise mint others that survive its own revocation.
func (s *Server) createKey(w http.ResponseWriter, r *http.Request) {
	var req keyReq
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.needVerified(r, false); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil || p.KeyID != uuid.Nil || p.EndUser != nil || p.Agent != nil {
		writeErr(w, http.StatusForbidden, "an API key is made by a person who is signed in, not with an API key")
		return
	}
	for _, perm := range req.Permissions {
		if !p.Can(perm) {
			s.fail(w, r, fmt.Errorf("%w: cannot grant %s", errForbidden, perm))
			return
		}
	}
	if req.Name == "" || len(req.Permissions) == 0 {
		s.fail(w, r, fmt.Errorf("%w: name and permissions are required", errBadRequest))
		return
	}
	env, err := keyEnvironment(p, req.Environment)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	req.Environment = env
	if !s.proveFactor(w, r, req.factorProof, "api_key.create") {
		return
	}
	days := req.ExpiresDays
	if days <= 0 || days > 365 {
		days = 90
	}
	key := apiKeyPrefix + newToken()
	id := uuid.Must(uuid.NewV7())
	err = s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `INSERT INTO api_keys (id, tenant_id, name, key_hash, prefix, permissions, environment, created_by, owner_id, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8, $9, now() + make_interval(days => $10))`,
			id, p.TenantID, req.Name, hashToken(key), key[:len(apiKeyPrefix)+6], req.Permissions, req.Environment, p.Actor(), p.Human(), days); err != nil {
			return err
		}
		return auditTx(r, tx, "api_key.create", id.String(), map[string]any{"permissions": req.Permissions, "environment": req.Environment})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "key": key, "expires_days": days})
}

// keyEnvironment is the environment a new key is limited to: a caller
// limited to one environment cannot make a key reaching further.
func keyEnvironment(p *Principal, requested string) (string, error) {
	switch {
	case p.Environment == "":
		return requested, nil
	case requested == "" || requested == p.Environment:
		return p.Environment, nil
	}
	return "", fmt.Errorf("%w: this key is limited to %s", errForbidden, p.Environment)
}

func (s *Server) listKeys(w http.ResponseWriter, r *http.Request) {
	type key struct {
		ID          uuid.UUID  `json:"id"`
		Name        string     `json:"name"`
		Prefix      string     `json:"prefix"`
		Permissions []string   `json:"permissions"`
		ExpiresAt   time.Time  `json:"expires_at"`
		LastUsedAt  *time.Time `json:"last_used_at"`
		RevokedAt   *time.Time `json:"revoked_at"`
	}
	var out []key
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, name, prefix, permissions, expires_at, last_used_at, revoked_at FROM api_keys ORDER BY created_at DESC`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[key])
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"api_keys": out})
}

func (s *Server) revokeKey(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad id")
		return
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `UPDATE api_keys SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return auditTx(r, tx, "api_key.revoke", id.String(), nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
