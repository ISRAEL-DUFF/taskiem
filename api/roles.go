package api

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/push"
)

// Custom roles (spec 13.3): a tenant names a set of permissions, and
// members hold it like a built-in role. No one can create, widen or grant
// a role carrying a permission they do not hold themselves, so roles never
// escalate privilege.

// permissionInfo describes each permission for the role editor.
var permissionInfo = access.Descriptions

var roleNameRe = regexp.MustCompile(`^[a-z][a-z0-9_]{1,47}$`)

type roleInfo struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Permissions []string   `json:"permissions"`
	BuiltIn     bool       `json:"built_in"`
	Members     int        `json:"members"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
}

func (s *Server) listPermissions(w http.ResponseWriter, _ *http.Request) {
	type perm struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	out := make([]perm, 0, len(allPermissions))
	for _, p := range allPermissions {
		out = append(out, perm{p, permissionInfo[p]})
	}
	writeJSON(w, http.StatusOK, map[string]any{"permissions": out})
}

func (s *Server) listRoles(w http.ResponseWriter, r *http.Request) {
	var out []roleInfo
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = rolesTx(r.Context(), tx)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"roles": out})
}

// rolesTx lists the built-in roles, then the tenant's custom roles, with
// how many members hold each.
func rolesTx(ctx context.Context, tx pgx.Tx) ([]roleInfo, error) {
	counts := map[string]int{}
	var custom []roleInfo
	rows, err := tx.Query(ctx, `SELECT role, count(*) FROM memberships GROUP BY role`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var role string
		var n int
		if err := rows.Scan(&role, &n); err != nil {
			rows.Close()
			return nil, err
		}
		counts[role] = n
	}
	rows.Close()
	rows, err = tx.Query(ctx, `SELECT name, description, permissions, updated_at FROM roles ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ri roleInfo
		var at time.Time
		if err := rows.Scan(&ri.Name, &ri.Description, &ri.Permissions, &at); err != nil {
			return nil, err
		}
		ri.UpdatedAt = &at
		custom = append(custom, ri)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []roleInfo
	names := make([]string, 0, len(rolePermissions))
	for n := range rolePermissions {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return len(rolePermissions[names[i]]) > len(rolePermissions[names[j]]) })
	for _, n := range names {
		// A business's own role of a name built in later is what it holds.
		if slices.ContainsFunc(custom, func(c roleInfo) bool { return c.Name == n }) {
			continue
		}
		out = append(out, roleInfo{Name: n, Permissions: slices.Sorted(slices.Values(rolePermissions[n])), BuiltIn: true, Members: counts[n]})
	}
	for _, c := range custom {
		c.Members = counts[c.Name]
		out = append(out, c)
	}
	return out, nil
}

// putRole creates or replaces a custom role.
func (s *Server) putRole(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	var req struct {
		Description string   `json:"description"`
		Permissions []string `json:"permissions"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	switch {
	case !roleNameRe.MatchString(name):
		s.fail(w, r, fmt.Errorf("%w: a role name is 2 to 48 lowercase letters, digits or underscores", errBadRequest))
		return
	case rolePermissions[name] != nil:
		s.fail(w, r, fmt.Errorf("%w: %s is a built-in role", errBadRequest, name))
		return
	case len(req.Permissions) == 0:
		s.fail(w, r, fmt.Errorf("%w: a role needs at least one permission (a role with none is a business role: grant it directly)", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	perms := slices.Compact(slices.Sorted(slices.Values(req.Permissions)))
	for _, perm := range perms {
		if _, ok := permissionInfo[perm]; !ok {
			s.fail(w, r, fmt.Errorf("%w: unknown permission %q", errBadRequest, perm))
			return
		}
		if !p.Can(perm) {
			s.fail(w, r, fmt.Errorf("%w: you cannot give a role %s, which you do not hold", errForbidden, perm))
			return
		}
	}
	created := false
	err := s.tx(r, func(tx pgx.Tx) error {
		var before []string
		err := tx.QueryRow(r.Context(), `SELECT permissions FROM roles WHERE name = $1 FOR UPDATE`, name).Scan(&before)
		if errors.Is(err, pgx.ErrNoRows) {
			created = true
			// Members may already hold the name as a business role: giving
			// it permissions grants those to them, so it takes the standing
			// to grant the role.
			var held bool
			if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM memberships WHERE role = $1)`, name).Scan(&held); err != nil {
				return err
			}
			// Invitations waiting with the name are holders too.
			if invited, err := roleInvited(r.Context(), tx, name); err != nil {
				return err
			} else if invited > 0 {
				held = true
			}
			if held {
				if !p.Can(PermMemberManage) {
					return fmt.Errorf("%w: members hold %s already; turning it into a custom role needs %s", errForbidden, name, PermMemberManage)
				}
				if err := canGrant(r.Context(), tx, p, []string{name}); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(r.Context(), `INSERT INTO roles (tenant_id, name, description, permissions, created_by) VALUES ($1, $2, $3, $4, $5)`,
				p.TenantID, name, req.Description, perms, p.Actor()); err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else {
			// Changing a role changes it for everyone who holds it: it takes
			// the standing to grant (and so take away) the role as it is,
			// as revoking it from one member does.
			if err := canGrant(r.Context(), tx, p, []string{name}); err != nil {
				return err
			}
			// Widening a role members hold grants them the new permissions.
			if slices.ContainsFunc(perms, func(perm string) bool { return !slices.Contains(before, perm) }) && !p.Can(PermMemberManage) {
				var held bool
				if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM memberships WHERE role = $1)`, name).Scan(&held); err != nil {
					return err
				}
				if invited, err := roleInvited(r.Context(), tx, name); err != nil {
					return err
				} else if invited > 0 {
					held = true
				}
				if held {
					return fmt.Errorf("%w: members hold %s; widening it needs %s", errForbidden, name, PermMemberManage)
				}
			}
			if _, err := tx.Exec(r.Context(), `UPDATE roles SET description = $2, permissions = $3, updated_at = now() WHERE name = $1`, name, req.Description, perms); err != nil {
				return err
			}
		}
		return auditTx(r, tx, "role.put", name, map[string]any{"permissions": perms, "before": before})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, roleInfo{Name: name, Description: req.Description, Permissions: perms})
}

// deleteRole removes a custom role no one holds and no invitation carries.
func (s *Server) deleteRole(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	err := s.tx(r, func(tx pgx.Tx) error {
		var held int
		if err := tx.QueryRow(r.Context(), `SELECT count(*) FROM memberships WHERE role = $1`, name).Scan(&held); err != nil {
			return err
		}
		if held > 0 {
			return fmt.Errorf("%w: %d member(s) hold %s; take it from them first", errConflict, held, name)
		}
		// An invitation waiting with it would bring it back as a business
		// role, or under a new role of the same name.
		if invited, err := roleInvited(r.Context(), tx, name); err != nil {
			return err
		} else if invited > 0 {
			return fmt.Errorf("%w: %d invitation(s) carry %s; cancel them first", errConflict, invited, name)
		}
		tag, err := tx.Exec(r.Context(), `DELETE FROM roles WHERE name = $1`, name)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return auditTx(r, tx, "role.delete", name, nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// canGrant refuses roles carrying permissions the granter does not hold,
// and business roles to a granter who cannot decide approvals: a business
// role (one with no roles row), or a custom role an approval names, decides
// who approves, so granting it takes approval.decide.
func canGrant(ctx context.Context, tx pgx.Tx, p *Principal, roles []string) error {
	for _, role := range roles {
		perms, builtin := rolePermissions[role]
		if !builtin {
			err := tx.QueryRow(ctx, `SELECT permissions FROM roles WHERE name = $1`, role).Scan(&perms)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			routed := errors.Is(err, pgx.ErrNoRows)
			if !routed {
				if routed, err = approvalRole(ctx, tx, role); err != nil {
					return err
				}
			}
			if routed && !p.Can(PermApprovalDecide) {
				return fmt.Errorf("%w: %s decides who approves: granting it needs %s", errForbidden, role, PermApprovalDecide)
			}
		}
		for _, perm := range perms {
			if !p.Can(perm) {
				return fmt.Errorf("%w: you cannot grant %s: it carries %s, which you do not hold", errForbidden, role, perm)
			}
		}
	}
	return nil
}

// errInvitationLapsed refuses an invitation whose roles its writer could
// no longer give.
var errInvitationLapsed = fmt.Errorf("%w: this invitation is no longer good: ask to be invited again", errGone)

// invitationGrantor is who wrote an invitation, as they stand in the
// business now: by is a person's id, or "key:" and an API key's (the key
// then: its owner, with only what the key itself may do). nil when they
// are no longer an active member of it, or the key is revoked or expired.
//
// An invitation is a grant that waits (security review AUTHZ-4): the
// check made when it was written says nothing about the day it is
// accepted. So accepting asks again whether its writer could still invite
// with these roles as they are now, and an invitation whose writer was
// removed, or lost the standing, or whose role has grown past them, gives
// nothing.
func (s *Server) invitationGrantor(ctx context.Context, tenant uuid.UUID, by string) *Principal {
	user, err := uuid.Parse(by)
	var keyPerms []string
	id, byKey := strings.CutPrefix(by, "key:")
	if byKey {
		key, kerr := uuid.Parse(id)
		if kerr != nil {
			return nil
		}
		// The key as it is now: one revoked or expired since gives
		// nothing, as it would if it asked today.
		var owner *uuid.UUID
		var live bool
		err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT owner_id, permissions, revoked_at IS NULL AND expires_at > now() FROM api_keys WHERE id = $1`, key).Scan(&owner, &keyPerms, &live)
		})
		if err != nil || owner == nil || !live {
			return nil
		}
		user = *owner
	}
	if err != nil {
		return nil
	}
	p, err := s.principalOf(ctx, tenant, user)
	if err != nil {
		return nil
	}
	if byKey {
		// A key acts within what it was given and its owner still holds
		// (resolve): its invitation stands on that, not on all its owner
		// may do.
		held := p.Permissions
		p.Permissions = map[string]bool{}
		for _, x := range keyPerms {
			if held[x] {
				p.Permissions[x] = true
			}
		}
	}
	return p
}

// invitationStands reports whether an invitation's roles may be taken up:
// its writer (invitationGrantor) still manages members and could grant
// each role as it is now.
func invitationStands(ctx context.Context, tx pgx.Tx, grantor *Principal, roles []string) (bool, error) {
	if grantor == nil || !grantor.Can(PermMemberManage) {
		return false, nil
	}
	err := canGrant(ctx, tx, grantor, roles)
	if errors.Is(err, errForbidden) {
		return false, nil
	}
	return err == nil, err
}

// invitationSeen is a pending invitation as read before it is taken up or
// added to: who wrote each of its roles, and how those writers stand in
// the business now.
//
// Each role is its own writer's grant (member_invitations.role_writers; a
// role with no entry is invited_by's). One writer for the whole invitation
// let a role outlive its writer: a later invitation merged the roles and
// replaced the writer, and provisioning by SCIM changed the source, which
// the re-check read. So the re-check is per role and reads no source.
type invitationSeen struct {
	by       string                // invited_by, to tell an invitation rewritten since
	writers  map[string]string     // role -> its writer
	grantors map[string]*Principal // writer -> as they stand now; nil when gone
}

// roleWriters is who wrote each of roles: its entry, else by.
func roleWriters(roles []string, entries map[string]string, by string) map[string]string {
	out := make(map[string]string, len(roles))
	for _, role := range roles {
		if w := entries[role]; w != "" {
			out[role] = w
		} else {
			out[role] = by
		}
	}
	return out
}

// invitationWriter reads who wrote the invitation a person holds in a
// business, role by role, and how each writer stands now. A partner's
// roles are the partner's own and stand (their writer starts "partner:");
// SCIM writes no roles into an invitation, its provisioning gives them at
// accept.
func (s *Server) invitationWriter(ctx context.Context, tenant, user uuid.UUID) (invitationSeen, error) {
	var seen invitationSeen
	var roles []string
	var entries map[string]string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT invited_by, roles, role_writers FROM member_invitations WHERE user_id = $1`, user).Scan(&seen.by, &roles, &entries)
	})
	if err != nil {
		return seen, err
	}
	seen.writers = roleWriters(roles, entries, seen.by)
	seen.grantors = map[string]*Principal{}
	for _, w := range seen.writers {
		if _, done := seen.grantors[w]; !done && !strings.HasPrefix(w, "partner:") {
			seen.grantors[w] = s.invitationGrantor(ctx, tenant, w)
		}
	}
	return seen, nil
}

// standingTx splits roles into those whose writers could still give them
// and those that lapsed. A writer's roles stand or lapse together, as one
// invitation of theirs did.
func (seen invitationSeen) standingTx(ctx context.Context, tx pgx.Tx, roles []string) (kept, lapsed []string, err error) {
	byWriter := map[string][]string{}
	for _, role := range roles {
		byWriter[seen.writers[role]] = append(byWriter[seen.writers[role]], role)
	}
	stands := map[string]bool{}
	for w, theirs := range byWriter {
		if strings.HasPrefix(w, "partner:") {
			stands[w] = true
			continue
		}
		if stands[w], err = invitationStands(ctx, tx, seen.grantors[w], theirs); err != nil {
			return nil, nil, err
		}
	}
	for _, role := range roles {
		if stands[seen.writers[role]] {
			kept = append(kept, role)
		} else {
			lapsed = append(lapsed, role)
		}
	}
	return kept, lapsed, nil
}

// takeInvitationTx removes the person's invitation in the transaction's
// business and answers its roles and source. seen is what invitationWriter
// read: an invitation rewritten since is refused (try again). Each role is
// taken up only if its own writer could still give it, whatever the
// invitation's source; the others give nothing and are recorded. A manual
// invitation with no role left is errInvitationLapsed (the caller then
// ends it, lapseInvitation).
func takeInvitationTx(ctx context.Context, tx pgx.Tx, user uuid.UUID, seen invitationSeen, ip string) (roles []string, source string, err error) {
	var tenant uuid.UUID
	var writer string
	var entries map[string]string
	if err := tx.QueryRow(ctx, `DELETE FROM member_invitations WHERE user_id = $1 RETURNING tenant_id, roles, source, invited_by, role_writers`, user).
		Scan(&tenant, &roles, &source, &writer, &entries); err != nil {
		return nil, "", err
	}
	if writer != seen.by || !maps.Equal(roleWriters(roles, entries, writer), seen.writers) {
		return nil, "", fmt.Errorf("%w: the invitation changed just now: try again", errConflict)
	}
	if len(roles) == 0 {
		return roles, source, nil
	}
	kept, lapsed, err := seen.standingTx(ctx, tx, roles)
	if err != nil {
		return nil, "", err
	}
	if len(kept) == 0 && source == "manual" {
		return nil, "", errInvitationLapsed
	}
	if len(lapsed) > 0 {
		if _, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'member.invitation.lapsed', $2, jsonb_build_object('roles', $3::jsonb, 'ip', $4::text))`,
			tenant, user.String(), toJSONB(lapsed), ip); err != nil {
			return nil, "", err
		}
	}
	return kept, source, nil
}

// pruneInvitation drops, from the invitation a person already holds in the
// transaction's business, the roles their writers can no longer give, and
// records it. Every writer of invitations calls it before adding to one,
// so a later invitation never carries a lapsed role forward.
func (s *Server) pruneInvitation(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID, ip string) error {
	seen, err := s.invitationWriter(ctx, tenant, user)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	roles := make([]string, 0, len(seen.writers))
	for role := range seen.writers {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	kept, lapsed, err := seen.standingTx(ctx, tx, roles)
	if err != nil || len(lapsed) == 0 {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE member_invitations SET roles = $3, role_writers = role_writers - $4::text[] WHERE tenant_id = $1 AND user_id = $2`,
		tenant, user, nonNil(kept), lapsed); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'member.invitation.lapsed', $2, jsonb_build_object('roles', $3::jsonb, 'ip', $4::text))`,
		tenant, user.String(), toJSONB(lapsed), ip)
	return err
}

// invitationMergeSQL is how an invitation takes more roles from a writer
// (the row offered, EXCLUDED): the roles are added, and each is marked with who
// wrote it. A role already there keeps its own writer unless this writer
// gives it again.
const invitationMergeSQL = `roles = ARRAY(SELECT DISTINCT unnest(member_invitations.roles || EXCLUDED.roles) ORDER BY 1),
	role_writers = COALESCE((SELECT jsonb_object_agg(r, to_jsonb(member_invitations.invited_by)) FROM unnest(member_invitations.roles) r), '{}'::jsonb)
		|| member_invitations.role_writers || EXCLUDED.role_writers,
	invited_by = EXCLUDED.invited_by`

// writtenBy is role_writers for roles all written by one writer.
func writtenBy(roles []string, by string) map[string]string {
	out := make(map[string]string, len(roles))
	for _, role := range roles {
		out[role] = by
	}
	return out
}

// lapseInvitation ends an invitation found lapsed, and records it.
func (s *Server) lapseInvitation(ctx context.Context, tenant, user uuid.UUID, ip string) {
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var roles []string
		if err := tx.QueryRow(ctx, `DELETE FROM member_invitations WHERE user_id = $1 RETURNING roles`, user).Scan(&roles); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'member.invitation.lapsed', $2, jsonb_build_object('roles', $3::jsonb, 'ip', $4::text))`,
			tenant, user.String(), toJSONB(roles), ip)
		return err
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.Logger.Error("invitations: ending a lapsed one", "err", err)
	}
}

// roleInvited counts the pending invitations that carry a role: they are
// holders in waiting, so a role is not widened or removed as if nobody
// held it.
func roleInvited(ctx context.Context, tx pgx.Tx, role string) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM member_invitations WHERE $1 = ANY (roles)) +
		(SELECT count(*) FROM chat_invites WHERE $1 = ANY (roles) AND state = 'sent' AND expires_at > now())`, role).Scan(&n)
	return n, err
}

// errLastOwner refuses taking owner from a business's only owner.
var errLastOwner = fmt.Errorf("%w: a business keeps at least one owner", errConflict)

// mayTakeRoles is the one check before roles are taken from a member of
// the transaction's business, by whatever route (a role revoked, a person
// removed from Staff, SCIM, a single sign-on mapping). Taking a role away
// needs the same standing as giving it: actor must be able to grant each
// (canGrant, whose refusal names the role); actor is nil when no person
// acts and the rule that takes the role was checked when it was saved.
// And a business keeps at least one owner (errLastOwner): the owners'
// rows are locked, in one order, so two owners removing each other at
// the same moment leave one, whatever the interleaving.
func mayTakeRoles(ctx context.Context, tx pgx.Tx, actor *Principal, user uuid.UUID, roles []string) error {
	if actor != nil {
		for _, role := range roles {
			if err := canGrant(ctx, tx, actor, []string{role}); err != nil {
				return err
			}
		}
	}
	if !slices.Contains(roles, "owner") {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT user_id FROM memberships WHERE role = 'owner' ORDER BY user_id FOR UPDATE`)
	if err != nil {
		return err
	}
	held, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(held, func(o uuid.UUID) bool { return o != user }) {
		return errLastOwner
	}
	return nil
}

// approvalRole reports whether an approval names role: an open or past
// approval, an approval policy, or a workflow definition.
func approvalRole(ctx context.Context, tx pgx.Tx, role string) (bool, error) {
	var named bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM approvals WHERE role = $1)
		OR EXISTS (SELECT 1 FROM approval_policies WHERE state IN ('active', 'pending') AND jsonb_path_exists(document, '$.**.role ? (@ == $r)', jsonb_build_object('r', $1::text)))
		OR EXISTS (SELECT 1 FROM workflow_versions WHERE state IN ('draft', 'published', 'deprecated') AND jsonb_path_exists(definition, '$.**.role ? (@ == $r)', jsonb_build_object('r', $1::text)))`,
		role).Scan(&named)
	return named, err
}

// revokeRole takes one role from a member. The last owner keeps theirs.
// Taking one's own asks a proof first ({password?, totp?, passkey?}; 403
// reauth).
func (s *Server) revokeRole(w http.ResponseWriter, r *http.Request) {
	user, err := uuid.Parse(chi.URLParam(r, "user"))
	if err != nil {
		s.fail(w, r, fmt.Errorf("%w: bad user id", errBadRequest))
		return
	}
	role := chi.URLParam(r, "role")
	p := principalFrom(r.Context())
	// Giving up one's own role is asked of the person, not only of their
	// session: whoever took a session (or holds their number) would
	// otherwise take them out of the business where their authenticator
	// is kept. The proof is as for changing a factor (proveFactor): a
	// fresh passkey assertion, authenticator code or password in the
	// body, or, with none of those, a sign-in moments ago.
	if user == p.UserID && p.KeyID == uuid.Nil {
		var proof factorProof
		if err := decodeOptional(r, &proof); err != nil {
			s.fail(w, r, err)
			return
		}
		if !s.proveFactor(w, r, proof, "member.leave/"+role) {
			return
		}
	}
	err = s.tx(r, func(tx pgx.Tx) error {
		if err := mayTakeRoles(r.Context(), tx, p, user, []string{role}); err != nil {
			return err
		}
		tag, err := tx.Exec(r.Context(), `DELETE FROM memberships WHERE user_id = $1 AND role = $2`, user, role)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		// Delegations of the role end with it.
		if err := endDelegations(r.Context(), tx, user, role); err != nil {
			return err
		}
		if err := dropLeaverLinksTx(r.Context(), tx, p.TenantID, user); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM memberships WHERE user_id = $1)`, user); err != nil {
			return err
		}
		if err := push.DropOrphansTx(r.Context(), tx, user); err != nil {
			return err
		}
		return auditTx(r, tx, "member.revoke", user.String(), map[string]any{"role": role})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// endDelegations takes role out of the user's delegations, revoking those
// left with no role. Approvals also check that a delegator still holds the
// role, so a membership removed any other way (SCIM) ends them too.
func endDelegations(ctx context.Context, tx pgx.Tx, user uuid.UUID, role string) error {
	if _, err := tx.Exec(ctx, `UPDATE delegations SET revoked_at = now() WHERE from_user = $1 AND roles = ARRAY[$2]::text[] AND revoked_at IS NULL`, user, role); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE delegations SET roles = array_remove(roles, $2) WHERE from_user = $1 AND $2 = ANY (roles) AND cardinality(roles) > 1 AND revoked_at IS NULL`, user, role)
	return err
}
