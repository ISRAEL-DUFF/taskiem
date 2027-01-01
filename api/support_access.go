package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The owner's side of Taskiem's staff looking inside a business (decision
// 0084; the staff's is ops_inside.go): who asks and why, saying yes or no,
// what was opened, and ending it. Only an owner sees it or answers, as
// themselves: never with an API key.

const (
	accessPrefix      = "access:"
	supportAccessPath = "/support-access"
)

// accessOwner is the owner asking, or a refusal.
func (s *Server) accessOwner(w http.ResponseWriter, r *http.Request) (*Principal, bool) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil || p.KeyID != uuid.Nil || p.Agent != nil || !slices.Contains(p.Roles, "owner") {
		writeErr(w, http.StatusForbidden, "only an owner of the business can do this")
		return nil, false
	}
	return p, true
}

// supportAccess is GET /v1/support-access.
func (s *Server) supportAccess(w http.ResponseWriter, r *http.Request) {
	p, ok := s.accessOwner(w, r)
	if !ok {
		return
	}
	var list []accessView
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		list, err = accessListTx(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"access": list})
}

// answerSupportAccess is POST /v1/support-access/{id}/{answer}: allow,
// refuse or end.
func (s *Server) answerSupportAccess(answer string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := s.accessOwner(w, r)
		if !ok {
			return
		}
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			s.fail(w, r, pgx.ErrNoRows)
			return
		}
		via := "web"
		if r.URL.Query().Get("from") == "app" {
			via = "app"
		}
		v, err := s.accessAnswer(r.Context(), p.TenantID, p.UserID, id, answer, via)
		var pe *pgconn.PgError
		switch {
		case errors.Is(err, errAccessOver), errors.As(err, &pe) && pe.Code == "55000":
			writeErr(w, http.StatusConflict, errAccessOver.Error())
		case errors.As(err, &pe) && pe.Code == "42501":
			writeErr(w, http.StatusForbidden, "only an owner of the business can do this")
		case err != nil:
			s.fail(w, r, err)
		default:
			writeJSON(w, http.StatusOK, v)
		}
	}
}

var errAccessOver = errors.New("this was answered already, or is over")

// accessAnswer is an owner's answer, however it came: the database makes
// sure that they are one (migration 02090).
func (s *Server) accessAnswer(ctx context.Context, tenant, person, id uuid.UUID, answer, via string) (accessView, error) {
	var v accessView
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var q string
		args := []any{tenant, id}
		switch answer {
		case "allow":
			q = `UPDATE support_access SET state = 'open', decided_by = $3, decided_via = $4, decided_at = now(), ends_at = now() + make_interval(secs => $5)
				WHERE tenant_id = $1 AND id = $2 AND state = 'asked' RETURNING `
			args = append(args, person, via, accessFor.Seconds())
		case "refuse":
			q = `UPDATE support_access SET state = 'refused', decided_by = $3, decided_via = $4, decided_at = now() WHERE tenant_id = $1 AND id = $2 AND state = 'asked' RETURNING `
			args = append(args, person, via)
		default:
			q = `UPDATE support_access SET state = 'ended', ended_at = now(), ended_by = 'owner' WHERE tenant_id = $1 AND id = $2 AND state = 'open' AND ends_at > now() RETURNING `
		}
		rows, err := tx.Query(ctx, q+accessCols, args...)
		if err != nil {
			return err
		}
		if v, err = pgx.CollectExactlyOneRow(rows, scanAccess); errors.Is(err, pgx.ErrNoRows) {
			var there bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM support_access WHERE tenant_id = $1 AND id = $2)`, tenant, id).Scan(&there); err != nil {
				return err
			}
			if there {
				return errAccessOver
			}
			return pgx.ErrNoRows
		}
		if err != nil {
			return err
		}
		raw, _ := json.Marshal(map[string]any{"part": v.Part, "staff": v.By, "via": via})
		_, err = tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, $3, $4, $5)`, tenant, person.String(), "support_access."+answer, id.String(), raw)
		return err
	})
	if err != nil {
		return v, err
	}
	s.background(ctx, "an owner's answer", func(ctx context.Context) { s.tellAsker(ctx, tenant, v, answer) })
	return v, nil
}

// tellAsker tells the one of the staff who asked.
func (s *Server) tellAsker(ctx context.Context, tenant uuid.UUID, v accessView, answer string) {
	list, err := ops.List(ctx, s.Store.Pool)
	if err != nil {
		s.Logger.Error("cannot tell staff of an owner's answer", "err", err)
		return
	}
	for _, o := range list {
		if o.ID != v.OperatorID || o.Status != "active" {
			continue
		}
		link := strings.TrimRight(s.PublicURL, "/") + "/ops/tenants/" + tenant.String() + "/inside"
		subject, body := "The owner said no", "The owner of a business you asked to look inside said no."
		switch answer {
		case "allow":
			subject, body = "The owner said yes: you can look for 24 hours", "The owner of a business you asked to look inside said yes, until "+v.EndsAt.In(lagos()).Format("Mon 2 Jan, 15:04")+"."
		case "end":
			subject, body = "The owner ended your look inside", "The owner of a business ended your look inside it."
		}
		s.mailStaff(ctx, []string{o.Email}, subject, body+"\n\n"+link)
	}
}

// waAccess reads an owner's button under a request to look inside. The
// request names its business, whichever the chat is on.
func (s *Server) waAccess(ctx context.Context, c *chat) (bool, error) {
	rest, ok := strings.CutPrefix(c.in.Reply, accessPrefix)
	if !ok {
		return false, nil
	}
	onWeb := func() error {
		return c.say(ctx, s, c.t("access.on_web", "link", strings.TrimRight(s.PublicURL, "/")+supportAccessPath))
	}
	if !supportHere(c) {
		return true, onWeb()
	}
	answer, idText, _ := strings.Cut(rest, ":")
	id, err := uuid.Parse(idText)
	if err != nil || answer != "yes" && answer != "no" {
		return true, onWeb()
	}
	var tenant *uuid.UUID
	if err := db.InPersonTx(ctx, s.Store.Pool, c.p.UserID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT taskiem_support_access_of($1)`, id).Scan(&tenant)
	}); err != nil {
		return true, err
	}
	if tenant == nil {
		return true, c.say(ctx, s, c.t("access.over"))
	}
	// The answer is about the business asked about: its name leads it.
	var name string
	if err := s.tenantTx(ctx, *tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, *tenant).Scan(&name)
	}); err != nil {
		return true, err
	}
	defer func(was string) { c.tenant.Name = was }(c.tenant.Name)
	c.tenant.Name = name
	do := "refuse"
	if answer == "yes" {
		do = "allow"
	}
	via := c.ch.Name()
	if via != "whatsapp" && via != "telegram" {
		via = "app"
	}
	v, err := s.accessAnswer(ctx, *tenant, c.p.UserID, id, do, via)
	var pe *pgconn.PgError
	if errors.Is(err, errAccessOver) || errors.Is(err, pgx.ErrNoRows) || errors.As(err, &pe) && (pe.Code == "55000" || pe.Code == "42501") {
		return true, c.say(ctx, s, c.t("access.over"))
	}
	if err != nil {
		return true, err
	}
	if do == "refuse" {
		return true, c.say(ctx, s, c.t("access.refused"))
	}
	return true, c.say(ctx, s, c.t("access.allowed", "name", whatsapp.SafeText(v.By), "until", v.EndsAt.In(lagos()).Format("Mon 2 Jan, 15:04"),
		"link", s.supportAccessLink(*tenant)))
}

// supportAccessLink opens the page for the business asked about, whichever
// one the owner is in (the web asks to move to it first).
func (s *Server) supportAccessLink(tenant uuid.UUID) string {
	return strings.TrimRight(s.PublicURL, "/") + supportAccessPath + "?business=" + tenant.String()
}
