package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/db"
)

// Money on You (docs/spec/personal-money.md §4, §5; migration 00970): a
// person who opens a wallet is given a money space, a tenant of the kind
// personal, made for them alone, so the money log, managed workflows and
// the wallet's webhooks work on their money as on a business's.
//
//   - It has no memberships: money_spaces says whose it is. So nothing that
//     lists a person's businesses by their memberships (the switcher,
//     switching, sign-in, chats, Start something, deleting the account)
//     sees it, and no session can ever be moved into it.
//   - It is reached only through /v1/me/ (personalAllowed), from the
//     person's own session or from a business session of theirs: each of
//     those handlers runs as the owner of the person's money space
//     (asYou), never of anyone else's.
//   - Only Money is on; billing never enrols it (00970); it is never
//     findable (taskiem_link_findable needs a business).
//   - It is named after the person, and the name follows theirs (each
//     request on You), so a receipt or a statement says who they are.

// moneySpaceOf is the person's money space; uuid.Nil while they have none.
func (s *Server) moneySpaceOf(ctx context.Context, person uuid.UUID) (uuid.UUID, error) {
	var t uuid.UUID
	err := db.InPersonTx(ctx, s.Store.Pool, person, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT tenant_id FROM money_spaces WHERE user_id = $1`, person).Scan(&t)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	})
	return t, err
}

// moneySpaceName is a money space's name: its person's, or "My money" for
// someone with no name.
func moneySpaceName(person string) string {
	person = strings.Join(strings.Fields(person), " ")
	if person == "" {
		return "My money"
	}
	if r := []rune(person); utf8.RuneCountInString(person) > 80 {
		person = strings.TrimSpace(string(r[:80]))
	}
	return person
}

// moneySpace is the person's money space, made now when create is set and
// they have none: the tenant (kind personal, no plan, no trial), its
// workspace and environments for the workflows Taskiem keeps for it, only
// Money on, and the row saying whose it is. Two requests at once make one.
func (s *Server) moneySpace(ctx context.Context, person uuid.UUID, create bool) (uuid.UUID, error) {
	t, err := s.moneySpaceOf(ctx, person)
	if err != nil || t != uuid.Nil || !create {
		return t, err
	}
	tenant := uuid.Must(uuid.NewV7())
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// The person's own rows too: their name, and a money space of theirs
		// made meanwhile.
		if _, err := tx.Exec(ctx, `SELECT set_config('app.person_scope', $1, true)`, person.String()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "money-space:"+person.String()); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `SELECT tenant_id FROM money_spaces WHERE user_id = $1`, person).Scan(&t)
		if err == nil || !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var name string
		if err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1 AND status = 'active'`, person).Scan(&name); err != nil {
			return err
		}
		stmts := []struct {
			q    string
			args []any
		}{
			{`INSERT INTO tenants (id, name, plan_id, kind) VALUES ($1, $2, $3, $4)`, []any{tenant, moneySpaceName(name), uuid.Nil, areas.TenantPersonal}},
			{`INSERT INTO workspaces (id, tenant_id, name) VALUES ($1, $2, 'Default')`, []any{uuid.Must(uuid.NewV7()), tenant}},
			{`INSERT INTO environments (tenant_id, name) VALUES ($1, 'dev'), ($1, 'prod')`, []any{tenant}},
			{`INSERT INTO money_spaces (user_id, tenant_id) VALUES ($1, $2)`, []any{person, tenant}},
			{`SELECT taskiem_audit_append($1, 'user', $2, 'tenant.create', $3, '{"kind": "personal", "from": "you"}'::jsonb)`, []any{tenant, person.String(), tenant.String()}},
		}
		for _, st := range stmts {
			if _, err := tx.Exec(ctx, st.q, st.args...); err != nil {
				return err
			}
		}
		t = tenant
		// Money only: every business part off.
		return areas.SaveAll(ctx, tx, tenant, areas.State{areas.Money: true}, "you")
	})
	if err != nil {
		return uuid.Nil, err
	}
	return t, nil
}

// youPerson is the person in r, for a route on You: a signed-in person, in
// their own session or a business one; never a key, an agent, an end user
// or a run.
func youPerson(r *http.Request) (*Principal, bool) {
	p := principalFrom(r.Context())
	if p == nil || p.UserID == uuid.Nil || p.KeyID != uuid.Nil || p.EndUser != nil || p.Agent != nil || p.Run != uuid.Nil || p.Invitee {
		return nil, false
	}
	return p, true
}

// youPrincipal is p as the owner of their money space: the same person,
// sign-in, device and way in, with the owner's role there.
func youPrincipal(p *Principal, space uuid.UUID) *Principal {
	perms := map[string]bool{}
	for _, x := range rolePermissions["owner"] {
		perms[x] = true
	}
	return &Principal{TenantID: space, UserID: p.UserID, Roles: []string{"owner"}, Permissions: perms, AuthMethod: p.AuthMethod,
		SignedInAt: p.SignedInAt, Device: p.Device, viaCookie: p.viaCookie, you: true}
}

// errNoWallet is a route on You that needs the person's wallet, before it
// is opened.
var errNoWallet = refusePay(http.StatusConflict, "no_wallet", "Open your Taskiem wallet first.")

// asYou runs h as the owner of the person's money space, which must exist
// (409 no_wallet otherwise; with create, it is made). The money space's
// name follows the person's.
func (s *Server) asYou(create bool, h http.HandlerFunc) http.HandlerFunc {
	return s.asYouHeld(create, false, h)
}

// asYouHeld is asYou; with held, a money space on hold or closed is
// reached too (the Taskiem chat on You, which needs no wallet: its money
// is answered with how the wallet stands, youHeld).
func (s *Server) asYouHeld(create, held bool, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := youPerson(r)
		if !ok {
			s.payFail(w, r, errNotYou)
			return
		}
		space, err := s.moneySpace(r.Context(), p.UserID, create)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if space == uuid.Nil {
			s.payFail(w, r, errNoWallet)
			return
		}
		// A closed money space (its person deleted their account) or one
		// Taskiem's operators hold does nothing more.
		var status string
		if err := s.tenantTx(r.Context(), space, func(tx pgx.Tx) error {
			return tx.QueryRow(r.Context(), `SELECT status FROM tenants WHERE id = $1`, space).Scan(&status)
		}); err != nil {
			s.fail(w, r, err)
			return
		}
		if err := youSpaceOpen(status); err != nil && !held {
			s.payFail(w, r, err)
			return
		}
		s.keepMoneySpaceName(r.Context(), p.UserID, space)
		you := youPrincipal(p, space)
		if status != "active" {
			you.youHeld = youSpaceStatus(status)
		}
		h(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, you)))
	}
}

// youSpaceStatus is a money space's tenant status in the person's words:
// active, on_hold (an operator suspended it) or closed.
func youSpaceStatus(status string) string {
	switch status {
	case "active":
		return "active"
	case "suspended":
		return "on_hold"
	}
	return "closed"
}

// youSpaceOpen refuses a money space that is not active: 423 on_hold
// while Taskiem's operators hold it, 409 wallet_closed once closed.
func youSpaceOpen(status string) error {
	switch youSpaceStatus(status) {
	case "on_hold":
		return refusePay(http.StatusLocked, "on_hold", "Your Taskiem wallet is on hold. Write to Taskiem's support to know why.")
	case "closed":
		return refusePay(http.StatusConflict, "wallet_closed", "Your Taskiem wallet is closed.")
	}
	return nil
}

// closedMoneySpaceName is a closed money space's name: the person's is
// cleared with their account, the money log is kept.
const closedMoneySpaceName = "Closed personal wallet"

// keepMoneySpaceName names the money space after its person as they are
// named now. A failure is logged: the name is only what a receipt says.
func (s *Server) keepMoneySpaceName(ctx context.Context, person, space uuid.UUID) {
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{space}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.person_scope', $1, true)`, person.String()); err != nil {
			return err
		}
		var name string
		if err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, person).Scan(&name); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE tenants SET name = $2 WHERE id = $1 AND kind = 'personal' AND status <> 'deleted' AND name <> $2`, space, moneySpaceName(name))
		return err
	}); err != nil {
		s.Logger.Warn("you: naming the money space", "err", err)
	}
}
