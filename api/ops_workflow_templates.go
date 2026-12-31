package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/templates"
)

// The ready workflows in the operator console
// (docs/operator-console.md#ready-workflows): how much each is used, and
// taking a broken one down.

func (s *Server) opsWorkflowTemplateRoutes(r chi.Router) {
	r.Get("/workflow-templates", s.opsWorkflowTemplates)
	r.Post("/workflow-templates/{id}/hide", s.opsWorkflowTemplateSet(true))
	r.Post("/workflow-templates/{id}/show", s.opsWorkflowTemplateSet(false))
}

type opsTemplateUse struct {
	ID         string `json:"-"`
	Workflows  int64  `json:"workflows"`
	Live       int64  `json:"live"`
	Businesses int64  `json:"businesses"`
	Lately     int64  `json:"lately"` // made in the last 30 days
	Runs       int64  `json:"runs"`   // of the live ones, in the last 7 days
	Failed     int64  `json:"failed"`
}

type opsTemplateHidden struct {
	ID     string    `json:"-"`
	Reason string    `json:"reason"`
	By     string    `json:"by"`
	At     time.Time `json:"at"`
}

type opsWorkflowTemplate struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Summary  string `json:"summary"`
	Replaced string `json:"replaced_by,omitempty"` // no longer offered: a newer one is
	opsTemplateUse
	Hidden *opsTemplateHidden `json:"hidden"`
}

// opsWorkflowTemplates is GET /v1/ops/workflow-templates.
func (s *Server) opsWorkflowTemplates(w http.ResponseWriter, r *http.Request) {
	var use []opsTemplateUse
	var hidden []opsTemplateHidden
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		if use, err = opsRows[opsTemplateUse](r.Context(), tx, `SELECT * FROM taskiem_ops_template_use()`); err != nil {
			return err
		}
		hidden, err = opsRows[opsTemplateHidden](r.Context(), tx, `SELECT * FROM taskiem_ops_templates_hidden()`)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	used, down := map[string]opsTemplateUse{}, map[string]*opsTemplateHidden{}
	for _, u := range use {
		used[u.ID] = u
	}
	for i, h := range hidden {
		down[h.ID] = &hidden[i]
	}
	out := []opsWorkflowTemplate{}
	for _, t := range templates.Default().List() {
		u := used[t.ID]
		if t.SupersededBy != "" && u.Workflows == 0 {
			continue // not offered, and nobody has one
		}
		out = append(out, opsWorkflowTemplate{ID: t.ID, Title: t.Title, Summary: t.Summary, Replaced: t.SupersededBy, opsTemplateUse: u, Hidden: down[t.ID]})
	}
	writeJSON(w, http.StatusOK, map[string]any{"templates": out})
}

// opsWorkflowTemplateSet is POST /v1/ops/workflow-templates/{id}/hide and
// /show {reason}.
func (s *Server) opsWorkflowTemplateSet(hide bool) http.HandlerFunc {
	op, what := "ops.workflow_template.show", "it is offered already"
	if hide {
		op, what = "ops.workflow_template.hide", "it is taken down already"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		t, ok := templates.Default().Get(chi.URLParam(r, "id"))
		if !ok {
			writeErr(w, http.StatusNotFound, "Taskiem has no such ready workflow")
			return
		}
		reason, ok := s.opsReasonFor(w, r, op, t.ID)
		if !ok {
			return
		}
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		if err := s.opsTx(r, func(tx pgx.Tx, _ func(uuid.UUID) error) error {
			var changed bool
			if err := tx.QueryRow(ctx, `SELECT taskiem_ops_template_set($1, $2, $3, $4)`, t.ID, hide, reason, actor).Scan(&changed); err != nil {
				return err
			}
			if !changed {
				return fmt.Errorf("%w: %s", errConflict, what)
			}
			return ops.AuditTx(ctx, tx, actor, op, t.ID, map[string]any{"reason": reason, "title": t.Title})
		}); err != nil {
			s.opsDataFail(w, r, err)
			return
		}
		s.lookAtContent(ctx)
		w.WriteHeader(http.StatusNoContent)
	}
}

// errTemplateDown refuses a ready workflow that staff took down.
func errTemplateDown(t *templates.Template) error {
	return &templateDown{refuse("Taskiem has taken “%s” down for now, to put it right. Workflows made from it go on. Try again later.", t.Title), t}
}

// templateDown is errTemplateDown's, for a chat, which says it in its own
// language.
type templateDown struct {
	error
	tpl *templates.Template
}

func (e *templateDown) Unwrap() error { return e.error }
