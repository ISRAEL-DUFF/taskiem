package api

// The owner's switch: "require a second way to sign in" (security review
// AUTH-4, the founder's decision 3 of 11 December 2026; migration 01582).
//
// A second way to sign in is a passkey or an authenticator app. It stays
// optional by default: where the switch is off, a member who signs in
// with a code to their phone alone is as safe as their number. An owner
// may turn the switch on for their business:
//
//   - "privileged": the people who can pay, approve, publish or manage
//     members (the permissions in secondWayPowers, or a role of the
//     business's own, which decides the approvals that name it);
//   - "everyone": every member.
//
// secondWayGrace after it is turned on (or widened to everyone), a member
// it covers who has neither a passkey nor an authenticator loses the
// affected powers in that business until they add one: under
// "privileged", the powers in secondWayPowers; under "everyone", all of
// them. It is applied where a member's permissions are loaded
// (loadRoles), so it holds for their sessions, their API keys and their
// chat alike. Adding a passkey or an authenticator needs no permission.
// A session made by the business's single sign-on is not held: its
// identity provider vouches for the person, with whatever it asks of them.

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
)

// secondWayGrace is how long members have to add a second way after the
// owner turns the switch on.
const secondWayGrace = 7 * 24 * time.Hour

const (
	secondWayOff        = "off"
	secondWayPrivileged = "privileged"
	secondWayEveryone   = "everyone"
)

// secondWayPowers are what "privileged" holds back: paying, approving,
// publishing and managing members.
var secondWayPowers = []string{
	access.MoneyPay, access.PayrollApprove,
	access.ApprovalDecide, access.SchoolApprove, access.SchoolResultsApprove,
	access.WorkflowPublish, access.PagePublish,
	access.MemberManage, access.RoleManage,
}

// secondWay is the switch as it stands for one member of a business.
type secondWay struct {
	Scope string     // off, privileged or everyone
	DueAt *time.Time // when the grace ends
	// Covered: the switch asks this member for a second way. Has: they
	// have one. Held: the grace is over and they have none, so powers
	// are held back.
	Covered, Has, Held bool
}

// secondWayTx works out the switch for a member whose permissions in the
// business are loaded, in the business's transaction. approves: they hold
// a role of the business's own, which decides the approvals that name it.
func (s *Server) secondWayTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, perms map[string]bool, approves bool) (secondWay, error) {
	var w secondWay
	if err := tx.QueryRow(ctx, `SELECT require_second_way, require_second_way_at FROM tenants WHERE id = $1`, tenant).Scan(&w.Scope, &w.DueAt); err != nil {
		if err == pgx.ErrNoRows {
			return secondWay{Scope: secondWayOff}, nil
		}
		return w, err
	}
	if w.Scope == secondWayOff || w.DueAt == nil {
		return secondWay{Scope: secondWayOff}, nil
	}
	due := w.DueAt.Add(secondWayGrace)
	w.DueAt = &due
	w.Covered = w.Scope == secondWayEveryone || approves
	if !w.Covered {
		for _, p := range secondWayPowers {
			if perms[p] {
				w.Covered = true
				break
			}
		}
	}
	if !w.Covered {
		return w, nil
	}
	if err := tx.QueryRow(ctx, `SELECT taskiem_auth_has_passkey($1)`, user).Scan(&w.Has); err != nil {
		return w, err
	}
	w.Has = w.Has || s.totpEnrolled(ctx, tx, user)
	w.Held = !w.Has && !time.Now().Before(due)
	return w, nil
}

// holdSecondWay takes from p what the switch holds back, remembering it
// (p.heldBySecondWay) so a refusal can say why.
func (p *Principal) holdSecondWay(w secondWay) {
	p.SecondWay = w
	if !w.Held {
		return
	}
	p.heldBySecondWay = map[string]bool{}
	if w.Scope == secondWayEveryone {
		for perm := range p.Permissions {
			p.heldBySecondWay[perm] = true
		}
		p.Permissions = map[string]bool{}
		return
	}
	for _, perm := range secondWayPowers {
		if p.Permissions[perm] {
			p.heldBySecondWay[perm] = true
			delete(p.Permissions, perm)
		}
	}
}

// secondWayHeldOut is the 403 for a power the switch holds back.
func secondWayHeldOut(w http.ResponseWriter) {
	writeJSON(w, http.StatusForbidden, map[string]any{
		"error":               "this business asks for a second way to sign in before you do this: add a passkey or an authenticator app under Account",
		"second_way_required": true})
}

// secondWayOut is the switch as /v1/me says it to a member it covers.
func secondWayOut(w secondWay) map[string]any {
	out := map[string]any{"scope": w.Scope, "covered": w.Covered, "has": w.Has, "held": w.Held}
	if w.DueAt != nil && w.Covered {
		out["due_at"] = w.DueAt.UTC().Format(time.RFC3339)
	}
	return out
}

// membersWithoutSecondWay counts the members the switch would cover at
// scope who have neither a passkey nor an authenticator.
func (s *Server) membersWithoutSecondWay(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, scope string) (int, error) {
	if scope == secondWayOff {
		scope = secondWayPrivileged
	}
	rows, err := tx.Query(ctx, `SELECT m.user_id, m.role, r.permissions FROM memberships m
		LEFT JOIN roles r ON r.tenant_id = m.tenant_id AND r.name = m.role WHERE m.tenant_id = $1`, tenant)
	if err != nil {
		return 0, err
	}
	perms := map[uuid.UUID]map[string]bool{}
	for rows.Next() {
		var user uuid.UUID
		var role string
		var custom []string
		if err := rows.Scan(&user, &role, &custom); err != nil {
			rows.Close()
			return 0, err
		}
		ps, builtin := rolePermissions[role]
		if !builtin || custom != nil {
			ps = custom
		}
		if perms[user] == nil {
			perms[user] = map[string]bool{}
		}
		if !builtin {
			perms[user][access.ApprovalDecide] = true // a role of the business's own decides approvals naming it
		}
		for _, x := range ps {
			perms[user][x] = true
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	for user, ps := range perms {
		covered := scope == secondWayEveryone
		for _, p := range secondWayPowers {
			covered = covered || ps[p]
		}
		if !covered {
			continue
		}
		var has bool
		if err := tx.QueryRow(ctx, `SELECT taskiem_auth_has_passkey($1)`, user).Scan(&has); err != nil {
			return 0, err
		}
		if !has && !s.totpEnrolled(ctx, tx, user) {
			n++
		}
	}
	return n, nil
}

// putSecondWay sets the switch (PUT /v1/settings/security with
// require_second_way: off, privileged or everyone): owners only, with a
// fresh proof as a factor change has (account.reauth,
// business.require_second_way). Turning it on needs a second way of the
// owner's own, so the proof is their passkey or authenticator code. The
// grace runs from turning it on, and again from widening it to everyone.
func (s *Server) putSecondWay(w http.ResponseWriter, r *http.Request, scope string, proof factorProof) {
	ctx := r.Context()
	p := principalFrom(ctx)
	if scope != secondWayOff && scope != secondWayPrivileged && scope != secondWayEveryone {
		s.fail(w, r, fmt.Errorf("%w: require_second_way is off, privileged or everyone", errBadRequest))
		return
	}
	if scope != secondWayOff {
		f, _, err := s.factorsOf(ctx, p.TenantID, p.UserID)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if !f.Passkey && !f.TOTP {
			s.fail(w, r, fmt.Errorf("%w: add a passkey or an authenticator app of your own first (Account), or you could not carry on", errConflict))
			return
		}
	}
	if !s.proveFactor(w, r, proof, "business.require_second_way") {
		return
	}
	var at *time.Time
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `UPDATE tenants SET require_second_way = $2,
			  require_second_way_at = CASE WHEN $2 = 'off' THEN NULL
			                               WHEN require_second_way = 'off' OR (require_second_way = 'privileged' AND $2 = 'everyone') THEN now()
			                               ELSE require_second_way_at END
			WHERE id = $1 RETURNING require_second_way_at`, p.TenantID, scope).Scan(&at); err != nil {
			return err
		}
		return auditTx(r, tx, "settings.require_second_way", p.TenantID.String(), map[string]any{"scope": scope})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	out := map[string]any{"require_second_way": scope}
	if at != nil {
		out["second_way_due_at"] = at.Add(secondWayGrace).UTC().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, out)
}
