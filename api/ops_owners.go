package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Replacing a lost last owner (docs/operator-console.md#replace-a-lost-owner):
// a business whose only owner died, left or cannot be found gets another.
// Support asks, with how the new one proved they may speak for it, and an
// Owner of ours agrees; its owners and admins are told, and it takes
// ownerWait. An owner who uses Taskiem meanwhile stops it by that alone.
// The old owner stays one: the new one decides that, in Members.

const (
	ownerWait = 72 * time.Hour
	// ownerQuiet is how long no owner may have used Taskiem for.
	ownerQuiet = 14 * 24 * time.Hour
)

// ownerProofs is what can show who may speak for a business. Two are
// needed, and staff keep no copy of any.
var ownerProofs = []string{
	"registration", // the business's registration papers name them
	"lost",         // paper that the owner died, or their own letter handing it over
	"id",           // a government ID in their name, shown on a video call
	"members",      // others who work there say so, from their own accounts
	"bank",         // they can sign for the bank account the business is paid into
	"history",      // what only they would know of how it uses Taskiem
}

func (s *Server) opsOwnerRoutes(r chi.Router) {
	r.Get("/tenants/{id}/owners", s.opsOwners)
	r.Post("/tenants/{id}/owners/stop", s.opsOwnerStop)
	r.Get("/tenants/{id}/closing", s.opsClosing) // ops_closing.go
}

type opsOwnerSeen struct {
	Person uuid.UUID  `json:"person"`
	Active bool       `json:"active"`
	Locked bool       `json:"locked"`
	SeenAt *time.Time `json:"seen_at"` // null: never
}

// opsOwnerReplacement is one as staff see it.
type opsOwnerReplacement struct {
	ID         uuid.UUID  `json:"id"`
	Tenant     uuid.UUID  `json:"tenant"`
	Name       string     `json:"name"`
	Person     uuid.UUID  `json:"person"`
	Proofs     []string   `json:"proofs"`
	Note       string     `json:"note"`
	AskedBy    string     `json:"asked_by"`
	StartedBy  string     `json:"started_by"`
	StartedAt  time.Time  `json:"started_at"`
	EndsAt     time.Time  `json:"ends_at"`
	StoppedAt  *time.Time `json:"stopped_at"`
	StoppedBy  *string    `json:"stopped_by"`
	StoppedWhy *string    `json:"stopped_why"`
	DoneAt     *time.Time `json:"done_at"`
}

func opsOwnerReplacementsTx(ctx context.Context, tx pgx.Tx, tenant *uuid.UUID) ([]opsOwnerReplacement, error) {
	return opsRows[opsOwnerReplacement](ctx, tx, `SELECT id, tenant_id, name, person, proofs, note, asked_by, started_by, started_at, ends_at, stopped_at, stopped_by, stopped_why, done_at
		FROM taskiem_ops_owner_replacements($1)`, tenant)
}

// opsOwners is GET /tenants/{id}/owners: when each owner last used
// Taskiem, and the replacements there were.
func (s *Server) opsOwners(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "organisation")
	if !ok {
		return
	}
	if t, err := s.opsTenantRow(r.Context(), id); err != nil || t.Kind == "personal" {
		if err == nil {
			err = errNotFoundTenant
		}
		s.opsPlanFail(w, r, err)
		return
	}
	var seen []opsOwnerSeen
	var list []opsOwnerReplacement
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		if seen, err = opsRows[opsOwnerSeen](r.Context(), tx, `SELECT person, active, locked, seen_at FROM taskiem_ops_owners_seen($1)`, id); err != nil {
			return err
		}
		list, err = opsOwnerReplacementsTx(r.Context(), tx, &id)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	reqs, err := ops.Requests(r.Context(), s.Store.Pool, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	quiet := !slices.ContainsFunc(seen, func(o opsOwnerSeen) bool { return o.Active && o.SeenAt != nil && time.Since(*o.SeenAt) < ownerQuiet })
	writeJSON(w, http.StatusOK, map[string]any{"owners": seen, "replacements": list, "quiet": quiet,
		"asked": slices.ContainsFunc(reqs, func(q ops.Request) bool { return q.Kind == "business.owner" && q.Target == id.String() })})
}

// ownerAsk is what a request to replace a lost owner carries.
type ownerAsk struct {
	// Who is the new owner's phone, email or account as it was typed; it
	// is kept as Person, and Shown, masked, for who approves.
	Who    string    `json:"who,omitempty"`
	Person uuid.UUID `json:"person"`
	Shown  string    `json:"shown"`
	Proofs []string  `json:"proofs"`
}

// opsOwnerReplace starts it. It is not forGood: its own wait is longer.
var opsOwnerReplace = opsRequestKind{title: "Replace a lost owner", ask: ops.PersonHelp, approve: ops.AccountRecover,
	check: func(s *Server, r *http.Request, target string, detail json.RawMessage) (string, string, any, error) {
		id, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, errNotFoundTenant
		}
		t, err := s.opsTenantRow(r.Context(), id)
		if err != nil || t.Kind == "personal" {
			if err == nil {
				err = errNotFoundTenant
			}
			return "", "", nil, err
		}
		if t.Status != "active" {
			return "", "", nil, refuse("the business is %s", t.Status)
		}
		var a ownerAsk
		if err := json.Unmarshal(detail, &a); err != nil || strings.TrimSpace(a.Who) == "" {
			return "", "", nil, fmt.Errorf("%w: say who the new owner is, and how they proved they may speak for the business", errBadRequest)
		}
		slices.Sort(a.Proofs)
		a.Proofs = slices.Compact(a.Proofs)
		for _, p := range a.Proofs {
			if !slices.Contains(ownerProofs, p) {
				return "", "", nil, fmt.Errorf("%w: %q is no way to prove who may speak for a business", errBadRequest, p)
			}
		}
		if len(a.Proofs) < 2 {
			return "", "", nil, fmt.Errorf("%w: it takes two different proofs that they may speak for the business", errBadRequest)
		}
		p, err := s.accountFor(r.Context(), a.Who)
		if err != nil {
			return "", "", nil, err
		}
		a.Who, a.Person, a.Shown = "", p.Person, accountShown(p)
		// The same rules hold when it is approved (migration 02200).
		if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) error {
			seen, err := opsRows[opsOwnerSeen](r.Context(), tx, `SELECT person, active, locked, seen_at FROM taskiem_ops_owners_seen($1)`, id)
			if err != nil {
				return err
			}
			for _, o := range seen {
				if o.Person == a.Person {
					return refuse("they are an owner of it already")
				}
				if o.Active && o.SeenAt != nil && time.Since(*o.SeenAt) < ownerQuiet {
					return refuse("an owner used Taskiem in the last 14 days: they can add an owner themselves, in Members")
				}
			}
			list, err := opsOwnerReplacementsTx(r.Context(), tx, &id)
			if err == nil && len(list) > 0 && list[0].StoppedAt == nil && list[0].DoneAt == nil {
				return errOwnerGoing
			}
			return err
		}); err != nil {
			return "", "", nil, err
		}
		return id.String(), t.Name, a, nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		id, err := uuid.Parse(q.Target)
		if err != nil {
			return nil, err
		}
		var a ownerAsk
		if err := json.Unmarshal(q.Detail, &a); err != nil {
			return nil, err
		}
		var rep uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_owner_replace($1, $2, $3, $4, $5, $6, $7::interval, $8::interval)`, id, a.Person, a.Proofs, q.Reason, q.AskedBy, actor,
			ownerWait.String(), ownerQuiet.String()).Scan(&rep); err != nil {
			if pe := (*pgconn.PgError)(nil); errors.As(err, &pe) && pe.Code == "23505" {
				return nil, errOwnerGoing
			}
			return nil, asRefusal(err)
		}
		if err := widen(id); err != nil {
			return nil, err
		}
		detail := map[string]any{"reason": q.Reason, "proofs": a.Proofs, "person": a.Person, "replacement": rep, "asked_by": q.AskedBy, "request": q.ID}
		if err := tenantAudit(r, tx, id, actor, "member.owner_replacing", a.Person.String(), detail); err != nil {
			return nil, err
		}
		if err := ops.AuditTx(ctx, tx, actor, "ops.tenant.owner_replace", id.String(), detail); err != nil {
			return nil, err
		}
		return func(map[string]any) {
			s.background(ctx, "an owner being replaced", func(ctx context.Context) {
				day := time.Now().Add(ownerWait).In(lagos()).Format("Monday 2 January, 15:04")
				s.tellRunners(ctx, id, uuid.Nil, "Someone asked to become an owner of "+q.TargetName,
					fmt.Sprintf("They told Taskiem its owner cannot be reached. On %s they become an owner. If you are its owner, just sign in to Taskiem and it stops. If you know it is wrong, tell us at once%s.", day, s.writeTo()))
				s.tellEverywhere(ctx, a.Person, "You will be an owner of "+q.TargetName, fmt.Sprintf("On %s, unless its present owner comes back. If you did not ask for this, tell us%s.", day, s.writeTo()))
			})
		}, nil
	}}

var errOwnerGoing = refuse("its owner is being replaced already")

// accountShown tells an account by its number or email, masked.
func accountShown(a *Account) string {
	switch e := realEmail(a.Email); {
	case a.Number != nil:
		return whatsapp.MaskNumber(*a.Number)
	case e != "":
		return maskEmail(e)
	}
	return "an account with no phone or email"
}

// opsOwnerStop stops one: one person does, as it only makes things safer.
func (s *Server) opsOwnerStop(w http.ResponseWriter, r *http.Request) {
	var req opsAsk
	id, ok := s.opsAskOf(w, r, &req, "id", "organisation")
	if !ok {
		return
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.tenant.owner_stop", id.String()) {
		return
	}
	ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
	var name string
	var person uuid.UUID
	err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		list, err := opsOwnerReplacementsTx(ctx, tx, &id)
		if err != nil {
			return err
		}
		if len(list) > 0 {
			name, person = list[0].Name, list[0].Person
		}
		var rep *uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_owner_replace_stop($1, $2, $3)`, id, reason, actor).Scan(&rep); err != nil {
			return err
		}
		if rep == nil {
			return refuse("no owner of it is being replaced")
		}
		if err := widen(id); err != nil {
			return err
		}
		detail := map[string]any{"reason": reason, "replacement": rep}
		if err := tenantAudit(r, tx, id, actor, "member.owner_replace_stopped", id.String(), detail); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, actor, "ops.tenant.owner_stop", id.String(), detail)
	})
	if err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.background(ctx, "an owner not replaced", func(ctx context.Context) {
		s.tellNotOwner(ctx, id, person, name, "Taskiem looked at it again and stopped it.")
	})
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

// OwnerSweep makes the new owners whose wait is over, and stops those whose
// business has its owner back.
func (s *Server) OwnerSweep(ctx context.Context) error {
	rows, err := s.Store.Pool.Query(ctx, `SELECT id, tenant_id FROM taskiem_owner_replacements_due()`)
	if err != nil {
		return err
	}
	type due struct{ ID, Tenant uuid.UUID }
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[due])
	if err != nil {
		return err
	}
	var errs []error
	for _, d := range list {
		if err := s.ownerEnd(ctx, d.ID, d.Tenant); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			errs = append(errs, fmt.Errorf("replacing an owner: %w", err))
		}
	}
	return errors.Join(errs...)
}

func (s *Server) ownerEnd(ctx context.Context, id, tenant uuid.UUID) error {
	var outcome, name string
	var person uuid.UUID
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{ops.PlatformChain, tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT outcome, person FROM taskiem_owner_replacement_end($1)`, id).Scan(&outcome, &person); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&name); err != nil {
			return err
		}
		action := "member.owner_replace_stopped"
		if outcome == "done" {
			action = "member.owner_replaced"
			if _, err := tx.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'owner') ON CONFLICT DO NOTHING`, tenant, person); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'owner-replacement', $2, $3, jsonb_build_object('outcome', $4::text, 'replacement', $5::uuid))`,
			tenant, action, person.String(), outcome, id); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, "owner-replacement", "ops.tenant.owner_"+outcome, tenant.String(), map[string]any{"person": person, "replacement": id})
	}); err != nil {
		return err
	}
	switch outcome {
	case "done":
		s.tellRunners(ctx, tenant, person, name+" has a new owner", "Someone who proved to Taskiem that they may speak for the business is an owner now. If this is wrong, tell us at once"+s.writeTo()+".")
		s.tellEverywhere(ctx, person, "You are an owner of "+name+" now", "Open it from your businesses. In Members you decide who else stays an owner.")
	case "back":
		s.tellNotOwner(ctx, tenant, person, name, "Its owner used Taskiem again, and can add others in Members.")
	case "gone":
		s.tellNotOwner(ctx, tenant, person, name, "The business, or the account of who asked, is closed or suspended.")
	}
	return nil
}

// tellNotOwner tells those told that person would be an owner, and them,
// that they will not.
func (s *Server) tellNotOwner(ctx context.Context, tenant, person uuid.UUID, name, why string) {
	s.tellRunners(ctx, tenant, person, name+" gets no new owner", why+" Nothing about the business has changed.")
	s.tellEverywhere(ctx, person, "You will not be an owner of "+name, why)
}

// tellRunners tells a business's owners and admins, everywhere they can be
// reached, but not except.
func (s *Server) tellRunners(ctx context.Context, tenant, except uuid.UUID, title, body string) {
	var who []uuid.UUID
	if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT DISTINCT user_id FROM memberships WHERE tenant_id = $1 AND role IN ('owner', 'admin') AND user_id <> $2`, tenant, except)
		if err != nil {
			return err
		}
		who, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		return err
	}); err != nil {
		s.Logger.Error("those who run a business were not told", "tenant", tenant, "err", err)
		return
	}
	for _, p := range who {
		s.tellEverywhere(ctx, p, title, body)
	}
}

// tellEverywhere tells one person in the app and everywhere else they can be
// reached.
func (s *Server) tellEverywhere(ctx context.Context, person uuid.UUID, title, body string) {
	var c ownContacts
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		p, err := opsPersonBriefTx(ctx, tx, person)
		if err != nil {
			return err
		}
		c, err = ownContactsTx(ctx, tx, person, p)
		return err
	}); err != nil {
		s.Logger.Warn("a person was not told", "person", person, "err", err)
		return
	}
	s.tellYou(ctx, person, title, body, "/", "owner:"+person.String())
	s.tellOwn(ctx, c, lang.EN, title, body)
}
