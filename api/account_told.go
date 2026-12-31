package api

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/push"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// The account's own changes and someone's work, told (docs/spec/
// chat-push.md, "What a phone shows"): a password, a PIN or a passkey
// changed goes to every phone and browser of the person's, with "It was me"
// and "Not me"; a role given or taken goes to the person whose work it is.
// Neither can be turned off one by one.

// whereWhen is where a request came from and when, as a person reads it:
// "Chrome on Windows, 09:12".
func whereWhen(r *http.Request) string {
	where := uaSummary(r.UserAgent())
	if d := deviceOf(r.Context()); d != nil {
		where = d.Name
	}
	return atNow(where)
}

// atNow is where, and the time in Lagos.
func atNow(where string) string {
	return strings.TrimPrefix(where+", "+time.Now().In(storefront.Lagos).Format("15:04"), ", ")
}

// accountPush is a change to a person's account as a phone says it: to
// every device of theirs, a phone the change itself signed out included.
func accountPush(title, body, more string) push.Queued {
	return push.Queued{Kind: push.KindYou, Title: title, Body: body, Link: securePath, Tag: "account:" + uuid.NewString(),
		Look: push.Look{Sign: push.SignLock, More: more, Always: true, Ended: true, Buttons: []push.Button{{Label: "It was me"}, {Label: "Not me", Link: securePath}}}}
}

// tellAccount tells the person of a change to their account.
func (s *Server) tellAccount(ctx context.Context, user uuid.UUID, title, body, more string) {
	if user == uuid.Nil || !s.Push.Enabled() {
		return
	}
	s.background(ctx, "account change told", func(ctx context.Context) {
		if err := db.InPersonTx(ctx, s.Store.Pool, user, func(tx pgx.Tx) error {
			return push.EnqueueTx(ctx, tx, uuid.Nil, []uuid.UUID{user}, accountPush(title, body, more))
		}); err != nil {
			s.Logger.Warn("a change to an account not told", "err", err)
		}
	})
}

// pinSaid is what is said of a PIN just set: their first, or a new one in
// the place of another.
func pinSaid(had bool) string {
	if had {
		return "Your PIN was changed"
	}
	return "Your PIN was set"
}

// --- someone's work ---

// workBefore are the roles members of a business held before a change of
// them, by member: who is told, and what, is read once the change stands
// (tellWork), so one that did not go through tells nothing.
type workBefore map[uuid.UUID][]string

// workKey holds a request's workBefore in its context, for the changes a
// company's directory makes, many in one request (scim.go).
type workKey struct{}

func withWork(ctx context.Context) (context.Context, workBefore) {
	was := workBefore{}
	return context.WithValue(ctx, workKey{}, was), was
}

// noteWork keeps what a member held before the request's first change.
func noteWork(ctx context.Context, user uuid.UUID, roles []string) {
	if was, ok := ctx.Value(workKey{}).(workBefore); ok {
		if _, had := was[user]; !had {
			was[user] = roles
		}
	}
}

// heldRolesTx are the roles a member of the business in scope holds, sorted.
func heldRolesTx(ctx context.Context, tx pgx.Tx, tenant, user uuid.UUID) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT role FROM memberships WHERE tenant_id = $1 AND user_id = $2`, tenant, user)
	if err != nil {
		return nil, err
	}
	roles, err := pgx.CollectRows(rows, pgx.RowTo[string])
	slices.Sort(roles)
	return roles, err
}

// roleSaid is a role as people say it: "Shift manager".
func roleSaid(role string) string {
	return capitalized(strings.ReplaceAll(role, "_", " "))
}

// workNow is what a member is now: "You are now a Manager".
func workNow(roles []string) string {
	said := make([]string, len(roles))
	for i, r := range roles {
		said[i] = roleSaid(r)
	}
	if len(said) == 1 {
		a := "a "
		if first, _ := utf8.DecodeRuneInString(strings.ToLower(said[0])); strings.ContainsRune("aeio", first) {
			a = "an "
		}
		return "You are now " + a + said[0]
	}
	last := len(said) - 1
	return "You are now " + strings.Join(said[:last], ", ") + " and " + said[last]
}

// tellWork tells members of the business that their work there changed, or
// ended: the business's side for someone who still has a role, their own
// for someone who has none. by is who changed it (uuid.Nil: the company's
// sign-in or directory). Someone new was invited, and knows; what someone
// did to themselves is not told.
func (s *Server) tellWork(ctx context.Context, tenant, by uuid.UUID, was workBefore) {
	for u, roles := range was {
		if u == by || len(roles) == 0 {
			delete(was, u)
		}
	}
	if len(was) == 0 {
		return
	}
	s.background(ctx, "work told", func(ctx context.Context) {
		var business, who string
		var gone []uuid.UUID
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business); err != nil {
				return err
			}
			if by != uuid.Nil {
				if err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, by).Scan(&who); ignoreNoRows(err) != nil {
					return err
				}
			}
			for u, before := range was {
				now, err := heldRolesTx(ctx, tx, tenant, u)
				if err != nil {
					return err
				}
				slices.Sort(before)
				switch {
				case len(now) == 0:
					gone = append(gone, u)
					continue
				case slices.Equal(before, now):
					continue
				}
				body := workNow(now)
				if who != "" {
					body += " · changed by " + who
				}
				if err := notices.AddTx(ctx, tx, tenant, []uuid.UUID{u}, notices.Notice{Kind: notices.Setup, Title: "Your role changed", Many: "Your role changed", Body: body,
					Group: "work:role", Look: &push.Look{Sign: push.SignPeople, Always: true}}); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			s.Logger.Warn("a change of role not told", "tenant", tenant, "err", err)
			return
		}
		for _, u := range gone {
			body, more := "Your own side stays as it is", ""
			if who != "" {
				body, more = "Removed by "+who, body
			}
			if !s.Push.Enabled() {
				continue
			}
			// Someone with no other business is signed out by it: the phone
			// they were on hears too (Ended).
			if err := db.InPersonTx(ctx, s.Store.Pool, u, func(tx pgx.Tx) error {
				return push.EnqueueTx(ctx, tx, uuid.Nil, []uuid.UUID{u}, push.Queued{Kind: push.KindYou, Title: "You no longer work in " + business, Body: body, Link: "/you", Tag: "work:" + tenant.String(),
					Look: push.Look{Sign: push.SignPeople, More: more, Always: true, Ended: true}})
			}); err != nil {
				s.Logger.Warn("someone removed not told", "tenant", tenant, "err", err)
			}
		}
	})
}
