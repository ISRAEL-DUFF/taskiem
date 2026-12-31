package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/embed"
	"github.com/israel-duff/taskiem/engine/ops"
)

// Partners in the operator console (docs/operator-console.md#partners):
// businesses that put Taskiem in their own app, for businesses of their own.
// Owners say who is one and what each may, and switch a partner or one of its
// apps off. Off is one person at once; what gives more, or puts one back,
// takes two.

// mostPartnerCap is the largest limit that can be given: more is a slip.
const mostPartnerCap = 1_000_000_000

func (s *Server) opsPartnerRoutes(r chi.Router) {
	r.Get("/partners", s.opsPartners)
	r.Get("/partners/{id}", s.opsPartner)
	r.Post("/partners/{id}/off", s.opsPartnerOff)
	r.Post("/embed-apps/{id}/off", s.opsEmbedAppOff)
}

// opsPartnerRow is a partner. A limit of 0 is none of the staff's own: its
// plan's, if that has one. Of a partner switched off it is what it had.
type opsPartnerRow struct {
	ID           uuid.UUID  `json:"id"`
	Name         string     `json:"name"`
	Status       string     `json:"status"`
	MaxChildren  int        `json:"max_children"`
	RunsPerDay   int64      `json:"runs_per_day"`
	RunsPerMonth int64      `json:"runs_per_month"`
	Capabilities []string   `json:"capabilities"`
	ChangedBy    string     `json:"changed_by"`
	ChangedAt    time.Time  `json:"changed_at"`
	OffAt        *time.Time `json:"off_at"`
	OffBy        *string    `json:"off_by"`
	OffFor       *string    `json:"off_for"`
	Children     int64      `json:"children"`
	Apps         int64      `json:"apps"`
	RunsToday    int64      `json:"runs_today"`
	RunsMonth    int64      `json:"runs_month"`
}

func opsPartnersTx(ctx context.Context, tx pgx.Tx, one *uuid.UUID) ([]opsPartnerRow, error) {
	return opsRows[opsPartnerRow](ctx, tx, `SELECT * FROM taskiem_ops_partners($1)`, one)
}

type opsPartnerChild struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	RunsToday int64     `json:"runs_today"`
	RunsMonth int64     `json:"runs_month"`
}

// opsEmbedApp is an app of a partner's. Origins are the sites it may be shown
// on, Domains the partner's own names that serve it.
type opsEmbedApp struct {
	ID         uuid.UUID  `json:"id"`
	Tenant     uuid.UUID  `json:"tenant_id"`
	Name       string     `json:"name"`
	Status     string     `json:"status"`
	Origins    []string   `json:"origins"`
	Domains    []string   `json:"domains"`
	Headless   bool       `json:"headless"`
	WhiteLabel bool       `json:"white_label"`
	CreatedAt  time.Time  `json:"created_at"`
	People     int64      `json:"people"`
	LastUsed   *time.Time `json:"last_used"`
	OffAt      *time.Time `json:"off_at"`
	OffBy      *string    `json:"off_by"`
	OffFor     *string    `json:"off_for"`
	Was        *string    `json:"was"`
}

func opsEmbedAppTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (opsEmbedApp, error) {
	list, err := opsRows[opsEmbedApp](ctx, tx, `SELECT * FROM taskiem_ops_embed_apps(NULL, $1)`, id)
	if err == nil && len(list) == 0 {
		err = errOpsNotFound
	}
	if err != nil {
		return opsEmbedApp{}, err
	}
	return list[0], nil
}

// opsPartners is GET /v1/ops/partners.
func (s *Server) opsPartners(w http.ResponseWriter, r *http.Request) {
	var out []opsPartnerRow
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		out, err = opsPartnersTx(r.Context(), tx, nil)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"partners": out})
}

// opsPartner is GET /v1/ops/partners/{id}: one, or a business that could be.
func (s *Server) opsPartner(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "business")
	if !ok {
		return
	}
	ctx := r.Context()
	t, err := s.opsTenantRow(ctx, id)
	if err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	var list []opsPartnerRow
	var apps []opsEmbedApp
	var children []opsPartnerChild
	if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) (err error) {
		if list, err = opsPartnersTx(ctx, tx, &id); err != nil {
			return err
		}
		if apps, err = opsRows[opsEmbedApp](ctx, tx, `SELECT * FROM taskiem_ops_embed_apps($1, NULL)`, id); err != nil {
			return err
		}
		children, err = opsRows[opsPartnerChild](ctx, tx, `SELECT * FROM taskiem_ops_partner_children($1, $2, $3)`, id, opsPage+1, opsOffset(r))
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	waiting, err := ops.Requests(ctx, s.Store.Pool, true)
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	asked := []string{} // what waits for a second person: this partner, or an app
	for _, q := range waiting {
		if q.Kind == "partner.set" && q.Target == id.String() || q.Kind == "partner.app.on" && slices.ContainsFunc(apps, func(a opsEmbedApp) bool { return a.ID.String() == q.Target }) {
			asked = append(asked, q.Target)
		}
	}
	var p *opsPartnerRow
	if len(list) > 0 {
		p = &list[0]
	}
	writeJSON(w, http.StatusOK, map[string]any{"business": map[string]any{"id": t.ID, "name": t.Name, "status": t.Status, "kind": t.Kind, "parent_id": t.Parent},
		"partner": p, "apps": apps, "asked": asked, "children": children[:min(len(children), opsPage)], "has_more": len(children) > opsPage})
}

// partnerLockTx makes a switch-off and an approval take turns, so an approval
// read just before never undoes the switch-off.
func partnerLockTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('partner:' || $1, 0))`, id.String())
	return err
}

// opsPartnerOff is POST /v1/ops/partners/{id}/off: its server, its apps and
// everyone signed in through them stop at once.
func (s *Server) opsPartnerOff(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "partner")
	if !ok {
		return
	}
	reason, ok := s.opsReasonFor(w, r, "ops.partner.off", id.String())
	if !ok {
		return
	}
	ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
	if err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := partnerLockTx(ctx, tx, id); err != nil {
			return err
		}
		var was bool
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_partner_stop($1, $2, $3)`, id, reason, actor).Scan(&was); err != nil {
			return err
		}
		if !was {
			return refuse("this business is not a partner now")
		}
		if err := widen(id); err != nil {
			return err
		}
		if err := tenantAudit(r, tx, id, actor, "partner.disable", id.String(), map[string]any{"reason": reason}); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, actor, "ops.partner.off", id.String(), map[string]any{"reason": reason})
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.tellOwnersAt(ctx, id, "Your partner access is off", "Taskiem switched off your partner access, so your embedded apps and your partner API have stopped. The reason: "+strings.TrimRight(reason, ".")+". "+s.writeToSupport(), "/")
	w.WriteHeader(http.StatusNoContent)
}

// opsEmbedAppOff is POST /v1/ops/embed-apps/{id}/off: one app, whatever its
// partner has it as.
func (s *Server) opsEmbedAppOff(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "app")
	if !ok {
		return
	}
	reason, ok := s.opsReasonFor(w, r, "ops.embed_app.off", id.String())
	if !ok {
		return
	}
	var a opsEmbedApp
	if err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) (err error) {
		if a, err = opsEmbedAppTx(r.Context(), tx, id); err != nil {
			return err
		}
		return opsEmbedAppSetTx(r, tx, widen, a, &reason, map[string]any{"reason": reason, "name": a.Name})
	}); err != nil {
		s.opsDataFail(w, r, err)
		return
	}
	s.tellOwnersAt(r.Context(), a.Tenant, "Your app "+a.Name+" is off", "Taskiem switched off your embedded app "+a.Name+", so it has stopped for everyone using it. The reason: "+strings.TrimRight(reason, ".")+". "+s.writeToSupport(), "/")
	w.WriteHeader(http.StatusNoContent)
}

// opsEmbedAppSetTx switches an app off (why), or on again (nil), in both
// chains.
func opsEmbedAppSetTx(r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, a opsEmbedApp, why *string, detail map[string]any) error {
	ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
	var did bool
	if err := tx.QueryRow(ctx, `SELECT taskiem_ops_embed_app_set($1, $2, $3)`, a.ID, why, actor).Scan(&did); err != nil {
		return err
	}
	what := "on"
	if why != nil {
		what = "off"
	}
	if !did {
		if why != nil {
			return refuse("%s is switched off already", a.Name)
		}
		return refuse("%s is not switched off by Taskiem now", a.Name)
	}
	if err := widen(a.Tenant); err != nil {
		return err
	}
	if err := tenantAudit(r, tx, a.Tenant, actor, "embed_app."+what, a.ID.String(), detail); err != nil {
		return err
	}
	return ops.AuditTx(ctx, tx, actor, "ops.embed_app."+what, a.ID.String(), detail)
}

// partnerAsk is what a partner may: a limit of 0 is its plan's, or none. Was
// is what it had when asked (null: it was no partner), Off that it was
// switched off then.
type partnerAsk struct {
	MaxChildren  int         `json:"max_children"`
	RunsPerDay   int64       `json:"runs_per_day"`
	RunsPerMonth int64       `json:"runs_per_month"`
	Capabilities []string    `json:"capabilities"`
	Was          *partnerAsk `json:"was,omitempty"`
	Off          bool        `json:"off,omitempty"`
}

func (p opsPartnerRow) may() partnerAsk {
	return partnerAsk{MaxChildren: p.MaxChildren, RunsPerDay: p.RunsPerDay, RunsPerMonth: p.RunsPerMonth, Capabilities: nonNil(p.Capabilities)}
}

func (a partnerAsk) same(b partnerAsk) bool {
	return a.MaxChildren == b.MaxChildren && a.RunsPerDay == b.RunsPerDay && a.RunsPerMonth == b.RunsPerMonth && slices.Equal(a.Capabilities, b.Capabilities)
}

// partnerNowTx is what a business may as a partner now, and whether it is
// switched off; nil when it is not one.
func partnerNowTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*partnerAsk, bool, error) {
	list, err := opsPartnersTx(ctx, tx, &id)
	if err != nil || len(list) == 0 {
		return nil, false, err
	}
	was := list[0].may()
	return &was, list[0].OffAt != nil, nil
}

// opsPartnerSet makes a business a partner, changes what one may, or puts
// back one that was switched off.
var opsPartnerSet = opsRequestKind{title: "Make a partner, or change what one may do", ask: ops.Partners, approve: ops.Partners,
	check: func(s *Server, r *http.Request, target string, detail json.RawMessage) (string, string, any, error) {
		id, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, errNotFoundTenant
		}
		var q partnerAsk
		if err := json.Unmarshal(detail, &q); err != nil {
			return "", "", nil, fmt.Errorf("%w: say each limit as a whole number", errBadRequest)
		}
		if n := min(int64(q.MaxChildren), q.RunsPerDay, q.RunsPerMonth); n < 0 || max(int64(q.MaxChildren), q.RunsPerDay, q.RunsPerMonth) > mostPartnerCap {
			return "", "", nil, fmt.Errorf("%w: a limit is a whole number up to one billion, or 0 for none of its own", errBadRequest)
		}
		slices.Sort(q.Capabilities)
		q.Capabilities = nonNil(slices.Compact(q.Capabilities))
		for _, c := range q.Capabilities {
			if !slices.Contains(embed.Capabilities, c) {
				return "", "", nil, fmt.Errorf("%w: no such extra: %q", errBadRequest, c)
			}
		}
		t, err := s.opsTenantRow(r.Context(), id)
		if err != nil {
			return "", "", nil, err
		}
		if t.Kind == "personal" || t.Parent != nil || t.Status != "active" {
			return "", "", nil, refuse("only an active business that is under no other can be a partner")
		}
		err = platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) error {
			q.Was, q.Off, err = partnerNowTx(r.Context(), tx, id)
			return err
		})
		if err == nil && q.Was != nil && !q.Off && q.same(*q.Was) {
			err = refuse("%s has exactly that already", t.Name)
		}
		return id.String(), t.Name, q, err
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		var d partnerAsk
		if err := json.Unmarshal(q.Detail, &d); err != nil {
			return nil, err
		}
		id, err := uuid.Parse(q.Target)
		if err != nil {
			return nil, err
		}
		if err := partnerLockTx(ctx, tx, id); err != nil {
			return nil, err
		}
		was, off, err := partnerNowTx(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		if off != d.Off || (was == nil) != (d.Was == nil) || was != nil && !was.same(*d.Was) {
			return nil, refuse("%s was changed since this was asked: refuse this one, and ask again", q.TargetName)
		}
		if _, err := tx.Exec(ctx, `SELECT taskiem_ops_partner_set($1, $2, $3, $4, $5, $6)`, id, d.MaxChildren, d.RunsPerDay, d.RunsPerMonth, d.Capabilities, actor); err != nil {
			return nil, err
		}
		if err := widen(id); err != nil {
			return nil, err
		}
		detail := map[string]any{"reason": q.Reason, "max_subtenants": d.MaxChildren, "subtenant_runs_per_day": d.RunsPerDay, "subtenant_runs_per_month": d.RunsPerMonth,
			"capabilities": d.Capabilities, "asked_by": q.AskedBy, "request": q.ID}
		if err := tenantAudit(r, tx, id, actor, "partner.enable", id.String(), detail); err != nil {
			return nil, err
		}
		detail["was"], detail["was_off"] = d.Was, d.Off
		title, body := "Your partner limits changed", "Taskiem changed what you may do as a partner."
		if was == nil || off {
			title, body = "Your partner access is on", "You can put Taskiem in your own app: your partner API works, with an API key you make in Settings."
		}
		return func(map[string]any) { s.tellOwnersGood(ctx, id, title, body, "/") }, ops.AuditTx(ctx, tx, actor, "ops.partner.set", id.String(), detail)
	}}

// opsEmbedAppOn lets an app be as its partner had it.
var opsEmbedAppOn = opsRequestKind{title: "Switch an embedded app on again", ask: ops.Partners, approve: ops.Partners,
	check: func(s *Server, r *http.Request, target string, _ json.RawMessage) (string, string, any, error) {
		id, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, errOpsNotFound
		}
		var a opsEmbedApp
		if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
			a, err = opsEmbedAppTx(r.Context(), tx, id)
			return err
		}); err != nil {
			return "", "", nil, err
		}
		if a.OffAt == nil {
			return "", "", nil, refuse("%s is not switched off by Taskiem", a.Name)
		}
		return id.String(), a.Name, map[string]any{"partner": a.Tenant, "off_at": a.OffAt, "off_by": a.OffBy, "off_for": a.OffFor, "was": a.Was}, nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		id, err := uuid.Parse(q.Target)
		if err != nil {
			return nil, err
		}
		a, err := opsEmbedAppTx(r.Context(), tx, id)
		if err != nil {
			return nil, err
		}
		if err := opsEmbedAppSetTx(r, tx, widen, a, nil, map[string]any{"reason": q.Reason, "name": a.Name, "asked_by": q.AskedBy, "request": q.ID}); err != nil {
			return nil, err
		}
		ctx := r.Context()
		return func(map[string]any) {
			s.tellOwnersGood(ctx, a.Tenant, "Your app "+a.Name+" is back", "Taskiem lifted its stop on your embedded app "+a.Name+". It is as you had it.", "/")
		}, nil
	}}
