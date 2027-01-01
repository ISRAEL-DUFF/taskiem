package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
)

// Invitations (docs/governance.md#members-and-invitations). A tenant
// invites someone who already has an account; they accept or decline, and
// the tenant's admins see and cancel what is pending. A person with an
// account but no membership anywhere signs in to an invitee session: it
// reaches their invitations and nothing else, and becomes an ordinary
// session in the tenant whose invitation they accept. Sign-ins no longer
// start invitee sessions: someone in no business gets a personal session
// (personal.go), which reaches their invitations too. Invitee sessions
// already given are still read until they expire.

type pendingInvitation struct {
	UserID    uuid.UUID `json:"user_id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Roles     []string  `json:"roles"`
	Source    string    `json:"source"`
	InvitedBy string    `json:"invited_by"`
	InvitedAt time.Time `json:"invited_at"`
}

// listInvitations lists the tenant's pending invitations (member.manage).
func (s *Server) listInvitations(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out []pendingInvitation
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT i.user_id, u.email, u.name, i.roles, i.source, i.invited_by, i.created_at
			FROM member_invitations i JOIN taskiem_tenant_invitees($1) u ON u.user_id = i.user_id ORDER BY i.created_at`, p.TenantID)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[pendingInvitation])
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"invitations": nonNil(out)})
}

// cancelInvitation withdraws a pending invitation (member.manage).
func (s *Server) cancelInvitation(w http.ResponseWriter, r *http.Request) {
	user, err := uuid.Parse(chi.URLParam(r, "user"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		var roles []string
		if err := tx.QueryRow(r.Context(), `DELETE FROM member_invitations WHERE user_id = $1 RETURNING roles`, user).Scan(&roles); err != nil {
			return err
		}
		return auditTx(r, tx, "member.invitation.cancel", user.String(), map[string]any{"roles": roles})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// errInvitesFast answers 429.
var errInvitesFast = errors.New("too many invitations lately; try again in a few minutes")

// noTenantName stands in an email for a business whose name reads as a link
// or an address.
const noTenantName = "an organisation"

// mayInvite is the rate of invitation emails: to an address, five, then one
// every ten minutes; from a business, sixty, then one a minute.
func (s *Server) mayInvite(tenant uuid.UUID, email string) bool {
	return s.limiter("invite-email:"+strings.ToLower(email), 10*time.Minute, 5).Allow() &&
		s.limiter("invite-tenant:"+tenant.String(), time.Minute, 60).Allow()
}

// inviteMail is the email about joining a business: an invitation, with the
// link when the person has no account yet, or (added) that they are in,
// and how to sign in.
type inviteMail struct {
	to, tenant string
	roles      []string
	linked     bool
	token      string
	added      string
}

// link issues the invitation's link, for a person nobody can sign in as;
// links given before stop working. For anyone else there is none: they
// sign in and accept.
func (m *inviteMail) link(ctx context.Context, tx pgx.Tx, user uuid.UUID) error {
	token, selector, secretHash := newResetToken()
	m.token = token
	return tx.QueryRow(ctx, `SELECT taskiem_invitation_link_issue($1, $2, $3, $4::interval)`, user, selector, secretHash, invitationLinkTTL.String()).Scan(&m.linked)
}

// deliverInvite sends m before the request is answered, so the inviter is
// told when it did not go: email, failed, or none where this deployment
// cannot send email.
func (s *Server) deliverInvite(ctx context.Context, m inviteMail) string {
	if !s.mailOn() {
		s.Logger.Warn("someone was invited, but this deployment cannot send email (TASKIEM_SMTP_URL, TASKIEM_ALERT_FROM, TASKIEM_PUBLIC_URL): nothing sent")
		return "none"
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	var err error
	if m.added == "" {
		err = s.sendInvitation(ctx, m.to, m.tenant, "", m.roles, m.linked, m.token)
	} else {
		tenant := noTenantName
		if name, ok := plainName(m.tenant, 2, 200); ok {
			tenant = name
		}
		body := fmt.Sprintf(`You were added to %s on Taskiem%s.

To start, sign in %s:

%s/login

If you did not expect this, ignore this email.
`, tenant, asRoles(m.roles), m.added, strings.TrimRight(s.PublicURL, "/"))
		if err = s.sendMail(ctx, m.to, "You were added to "+tenant+" on Taskiem", body); err != nil {
			s.Logger.Error("added member's email not sent", "err", err)
		}
	}
	if err != nil {
		return "failed"
	}
	return "email"
}

// asRoles is ", as cashier", or nothing for someone given no role (provisioned
// with none mapped, whose email says so by leaving it out).
func asRoles(roles []string) string {
	if len(roles) == 0 {
		return ""
	}
	return ", as " + roleWords(roles)
}

// sendInvitationAgain emails a pending invitation again, with a new link for
// someone with no account yet (member.manage).
func (s *Server) sendInvitationAgain(w http.ResponseWriter, r *http.Request) {
	user, err := uuid.Parse(chi.URLParam(r, "user"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	if err := s.needVerified(r, true); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var mail inviteMail
	err = s.tx(r, func(tx pgx.Tx) error {
		ctx := r.Context()
		if err := tx.QueryRow(ctx, `SELECT u.email, i.roles, t.name FROM member_invitations i JOIN taskiem_tenant_invitees($1) u ON u.user_id = i.user_id
			JOIN tenants t ON t.id = i.tenant_id WHERE i.user_id = $2`, p.TenantID, user).Scan(&mail.to, &mail.roles, &mail.tenant); err != nil {
			return err
		}
		if !s.mailOn() {
			return nil
		}
		if !s.mayInvite(p.TenantID, mail.to) {
			return errInvitesFast
		}
		if err := mail.link(ctx, tx, user); err != nil {
			return err
		}
		return auditTx(r, tx, "member.invitation.send", user.String(), nil)
	})
	if errors.Is(err, errInvitesFast) {
		writeErr(w, http.StatusTooManyRequests, errInvitesFast.Error())
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"delivery": s.deliverInvite(r.Context(), mail)})
}

// declineInvitation is the invitee turning an invitation down.
func (s *Server) declineInvitation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	tenant, err := uuid.Parse(chi.URLParam(r, "tenant"))
	if err != nil || p.UserID == uuid.Nil || !s.invitedBy(r, p.UserID, tenant) {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	who := s.invitedEmail(ctx, tenant, p.UserID)
	var roles []string
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `DELETE FROM member_invitations WHERE user_id = $1 RETURNING roles`, p.UserID).Scan(&roles); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'member.invitation.decline', $2, jsonb_build_object('roles', $3::jsonb, 'ip', $4::text))`,
			tenant, p.UserID.String(), toJSONB(roles), clientIP(r))
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.toldAnswer(ctx, tenant, p.UserID, who, " said no to joining ", "They were asked to join as "+roleWords(roles)+".")
	w.WriteHeader(http.StatusNoContent)
}

// toldAnswer tells those who bring people in what became of an invitation
// by email, as they hear of one by phone (chat_invites.go). who is what to
// call the person; none for one who has joined, whose name the business now
// sees. Nothing here stops the answer.
func (s *Server) toldAnswer(ctx context.Context, tenant, user uuid.UUID, who, did, body string) {
	s.background(ctx, "invitation answered", func(ctx context.Context) {
		var business string
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			if who == "" {
				var err error
				if who, err = leaverNameTx(ctx, tx, user); err != nil && !errors.Is(err, pgx.ErrNoRows) {
					return err
				}
			}
			return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business)
		}); err != nil {
			s.Logger.Warn("invitations: telling of an answer", "err", err)
			return
		}
		if who == "" {
			who = "Someone you invited"
		}
		s.tellHolders(withoutUser(ctx, user), tenant, []string{PermMemberManage}, "invited:"+user.String(), "/members",
			func(lang.Tag) (string, string) { return who + did + business, body })
	})
}

// invitedEmail is the address the business invited, which is all it is shown
// of somebody who has not joined (taskiem_tenant_invitees gives no name);
// empty when it cannot be read.
func (s *Server) invitedEmail(ctx context.Context, tenant, user uuid.UUID) string {
	var email string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT email FROM taskiem_tenant_invitees($1) WHERE user_id = $2`, tenant, user).Scan(&email)
	}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.Logger.Warn("invitations: the address invited", "err", err)
	}
	if emailPlaceholder(email) {
		return ""
	}
	return email
}

// invitedBy reports whether an active tenant invites the person.
func (s *Server) invitedBy(r *http.Request, user, tenant uuid.UUID) bool {
	var tenants []uuid.UUID
	if err := s.Store.Pool.QueryRow(r.Context(), `SELECT taskiem_auth_invited_tenants($1)`, user).Scan(&tenants); err != nil {
		return false
	}
	return slices.Contains(tenants, tenant)
}

// --- invitee sessions ---

// inviteeRoutes are all an invitee session may reach.
var inviteeRoutes = regexp.MustCompile(`^(GET /v1/me|GET /v1/me/invitations|POST /v1/me/invitations/[^/]+/(accept|decline)|POST /v1/auth/logout)$`)

func inviteeAllowed(method, path string) bool {
	return inviteeRoutes.MatchString(method + " " + strings.TrimSuffix(path, "/"))
}

// requestToken is the session or key token the request carries.
func requestToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	if c, err := r.Cookie(sessionCookie); err == nil {
		return c.Value
	}
	return ""
}

// resolveInvitee reads an invitee session; nil when tok is not one.
func (s *Server) resolveInvitee(r *http.Request, tok string, viaCookie bool) (*Principal, error) {
	p := Principal{viaCookie: viaCookie, Permissions: map[string]bool{}, Invitee: true}
	err := s.Store.Pool.QueryRow(r.Context(), `SELECT user_id, email, name, auth_method FROM taskiem_auth_invitee_session($1)`, hashToken(tok)).
		Scan(&p.UserID, &p.inviteeEmail, &p.inviteeName, &p.AuthMethod)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// upgradeInvitee turns an invitee session into an ordinary session in the
// tenant whose invitation was just accepted. It reports whether it did: a
// tenant that requires single sign-on needs the person to sign in again.
func (s *Server) upgradeInvitee(w http.ResponseWriter, r *http.Request, p *Principal, tenant uuid.UUID) (map[string]any, error) {
	sess, err := s.createSession(r, p.UserID, tenant, p.AuthMethod)
	if errors.Is(err, errSSORequired) {
		return map[string]any{"sign_in": "sso_required"}, nil
	}
	if err != nil {
		return nil, err
	}
	if _, err := s.Store.Pool.Exec(r.Context(), `SELECT taskiem_auth_invitee_end($1)`, hashToken(requestToken(r))); err != nil {
		return nil, err
	}
	// The new session goes the way the invitee session came: a cookie
	// stays a cookie, a bearer token is answered with a token.
	out := map[string]any{"tenants": sess.tenants}
	s.deliverSession(w, !p.viaCookie, sess.token, out)
	return out, nil
}
