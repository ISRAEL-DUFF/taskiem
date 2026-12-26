package matching

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Who said it, by name (docs/spec/money-in-not-for-an-invoice.md, "As
// built: phase 2 leftovers (server)"): the log keeps who acted as an id
// ("4f0c…", "system:reversal", "workflow:…"); a page shows a name.

// Names of those who are not a member.
const (
	// NameTaskiem is Taskiem itself: what it recognised, or did on its own
	// (money that went back).
	NameTaskiem = "Taskiem"
	// NameMember is a member whose name Taskiem does not have, or who is
	// no longer a member of the business.
	NameMember = "A member"
)

// ActorName is an actor as a person reads it: a member's name as the
// business's pages show it (never their email or number); "Taskiem" for
// Taskiem itself; else what acted, in plain words.
func ActorName(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, actor string) string {
	switch kind, _, _ := strings.Cut(actor, ":"); {
	case actor == "" || kind == "system" || kind == "recognised" || kind == "rule":
		return NameTaskiem
	case kind == "workflow":
		return "A workflow"
	case kind == "agent":
		return "An assistant"
	case kind == "key":
		return "An API key"
	case kind == "operator":
		return "Taskiem support"
	case kind == "end_user", kind == "partner":
		return "An app connected to Taskiem"
	}
	id, err := uuid.Parse(actor)
	if err != nil {
		return NameMember
	}
	var name string
	if err := tx.QueryRow(ctx, `SELECT btrim(u.name) FROM users u WHERE u.id = $2
		AND EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = $1 AND m.user_id = u.id)`, tenant, id).Scan(&name); err != nil || name == "" {
		return NameMember
	}
	return name
}

func actorName(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, actor string) string {
	return ActorName(ctx, tx, tenant, actor)
}

// named fills in who said each explanation, undid it and sent it back,
// by name; each actor is looked up once.
func named(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, list []*Explanation) {
	seen := map[string]string{}
	name := func(actor string) string {
		if n, ok := seen[actor]; ok {
			return n
		}
		n := actorName(ctx, tx, tenant, actor)
		seen[actor] = n
		return n
	}
	for _, x := range list {
		x.ByName = name(x.By)
		if x.How == "recognised" || x.How == "rule" {
			x.ByName = NameTaskiem
		}
		if x.UndoneBy != "" {
			x.UndoneByName = name(x.UndoneBy)
		}
		if x.SentBack != nil {
			x.SentBack.ByName = name(x.SentBack.By)
		}
	}
}
