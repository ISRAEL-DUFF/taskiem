package ops

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Role is what one of Taskiem's staff is there to do (decision 0078,
// docs/operator-console.md#roles). An operator has any number of them, and
// may do what any one allows.
type Role string

// The roles, as migration 01930 has them.
const (
	Owner     Role = "owner"
	Support   Role = "support"
	Finance   Role = "finance"
	Moderator Role = "moderator"
	Engineer  Role = "engineer"
	Content   Role = "content"
	ReadOnly  Role = "read_only"
)

// Roles is every role, in the order they are shown.
var Roles = []Role{Owner, Support, Finance, Moderator, Engineer, Content, ReadOnly}

// Permission is one thing the console lets someone see or do.
type Permission string

// The permissions. A permission is given to roles in grants, below.
const (
	// Signed is any operator's: who they are, signing out, their passkey.
	Signed Permission = "signed"
	// ConnectorsView is the connector review queue, and reviewing from it.
	// It is also the reviewer list's, whatever their roles, and the
	// database lets nobody else decide.
	ConnectorsView Permission = "connectors.view"
	// ConnectorsManage is verifying and suspending publishers, and revoking
	// a connector's version.
	ConnectorsManage Permission = "connectors.manage"
	StatusView       Permission = "status.view"
	StatusManage     Permission = "status.manage"
	HealthView       Permission = "health.view"
	BusinessView     Permission = "business.view"
	BusinessSuspend  Permission = "business.suspend"
	// BusinessSuspendAsk is asking someone who may (api/ops_requests.go).
	BusinessSuspendAsk Permission = "business.suspend.ask"
	// Trust is reviews, reports, forms, badges, people's safety and field
	// agents.
	Trust       Permission = "trust"
	Lawful      Permission = "lawful"
	FeaturedRow Permission = "featured"
	AuditView   Permission = "audit"
)

// grants is who has each permission besides Owners, who have every one.
var grants = map[Permission][]Role{
	Signed:             Roles,
	ConnectorsView:     {Moderator},
	ConnectorsManage:   {Moderator},
	StatusView:         {Support, Finance, Moderator, Engineer},
	StatusManage:       {Engineer},
	HealthView:         {Support, Finance, Moderator, Engineer},
	BusinessView:       {Support, Finance, Moderator, Engineer},
	BusinessSuspend:    {Moderator},
	BusinessSuspendAsk: {Support, Finance},
	Trust:              {Moderator},
	Lawful:             {},
	FeaturedRow:        {Content},
	AuditView:          {},
}

// Can reports whether someone with these roles may do p. A permission not
// in grants, or none at all, is Owners' only.
func Can(roles []Role, p Permission) bool {
	if slices.Contains(roles, Owner) {
		return true
	}
	return slices.ContainsFunc(grants[p], func(r Role) bool { return slices.Contains(roles, r) })
}

// Permissions is everything someone with these roles may do, sorted.
func Permissions(roles []Role) []Permission {
	var out []Permission
	for p := range grants {
		if Can(roles, p) {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

// ParseRoles reads roles as they are typed ("support,finance"), each once,
// in the order they are shown.
func ParseRoles(s string) ([]Role, error) {
	want := map[Role]bool{}
	for _, f := range strings.Split(s, ",") {
		r := Role(strings.ReplaceAll(strings.ToLower(strings.TrimSpace(f)), "-", "_"))
		if !slices.Contains(Roles, r) {
			return nil, fmt.Errorf("%q is not a role: use %s", strings.TrimSpace(f), RoleList())
		}
		want[r] = true
	}
	return slices.DeleteFunc(slices.Clone(Roles), func(r Role) bool { return !want[r] }), nil
}

// RoleList is every role's name, for a message.
func RoleList() string {
	names := make([]string, len(Roles))
	for i, r := range Roles {
		names[i] = string(r)
	}
	return strings.Join(names, ", ")
}

// ErrRoleNeeded is an operator made with nothing said of what they may do.
var ErrRoleNeeded = errors.New("say what they may do with a role: " + RoleList())

func roleNeeded(err error) error {
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "22023" {
		return ErrRoleNeeded
	}
	return err
}

// SetRoles replaces an active operator's roles (the CLI's way: the console
// asks a second Owner). It holds from their next request.
func SetRoles(ctx context.Context, pool *pgxpool.Pool, email string, roles []Role, by string) error {
	if len(roles) == 0 {
		return ErrRoleNeeded
	}
	return inChain(ctx, pool, func(tx pgx.Tx) error {
		var id [16]byte
		var was []Role
		if err := tx.QueryRow(ctx, `SELECT id, was FROM taskiem_ops_operator_roles($1, $2)`, email, roles).Scan(&id, &was); err != nil {
			return notFound(err)
		}
		return AuditTx(ctx, tx, by, "operator.roles", strings.ToLower(strings.TrimSpace(email)), map[string]any{"was": was, "roles": roles})
	})
}
