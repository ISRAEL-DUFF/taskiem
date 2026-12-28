package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// What staff do about a hosted form and a Verified badge
// (docs/moderation.md): stop a form that harms people and put it back,
// and take the badge away from a business that should not have it.

// opsForms lists the public forms of a business (q its id), or the one
// form q names: its address, the public id in it, or its id.
func (s *Server) opsForms(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	// An address as copied from the browser: https://host/f/abc123?x#y,
	// or framed on the business's site (/embed/f/...).
	q, _, _ = strings.Cut(q, "?")
	q, _, _ = strings.Cut(q, "#")
	if _, id, ok := strings.Cut(q, "/f/"); ok {
		q, _, _ = strings.Cut(id, "/")
	}
	q = strings.ToLower(q)
	if q == "" || len(q) > 100 {
		writeErr(w, http.StatusUnprocessableEntity, "q is a form's address or id, or a business's id")
		return
	}
	type form struct {
		ID              uuid.UUID  `json:"id"`
		TenantID        uuid.UUID  `json:"tenant_id"`
		Business        string     `json:"business"`
		PublicID        string     `json:"public_id"`
		Title           string     `json:"title"`
		Environment     string     `json:"environment"`
		Status          string     `json:"status"`
		SuspendedReason *string    `json:"suspended_reason"`
		SuspendedAt     *time.Time `json:"suspended_at"`
		Reporters       int64      `json:"reporters"`
		URL             string     `json:"url"`
	}
	rows, err := s.Store.Pool.Query(r.Context(), `SELECT *, '' FROM taskiem_ops_forms($1)`, q)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[form])
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if s.Forms != nil && s.Forms.FormHost != "" {
		for i := range out {
			out[i].URL = "https://" + s.Forms.FormHost + "/f/" + out[i].PublicID
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"forms": nonNil(out)})
}

// opsReason reads a reason the owner is told: 1 to 500 characters.
func opsReason(w http.ResponseWriter, reason string) (string, bool) {
	reason = strings.TrimSpace(reason)
	if reason == "" || utf8.RuneCountInString(reason) > 500 {
		writeErr(w, http.StatusUnprocessableEntity, "give a reason (up to 500 characters): the owner is told")
		return "", false
	}
	return reason, true
}

// opsFormAction stops a hosted form, or restores it. A stopped form is
// not served at its address, takes nothing, and its business can neither
// reopen it nor turn it into an order form; publishing its workflow again
// leaves it stopped. Stopping acts on its open reports, restoring
// dismisses them.
func (s *Server) opsFormAction(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	action := chi.URLParam(r, "action")
	if err != nil || (action != "suspend" && action != "restore") {
		writeErr(w, http.StatusNotFound, "the action is suspend or restore")
		return
	}
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if action == "suspend" || reason != "" {
		var ok bool
		if reason, ok = opsReason(w, reason); !ok {
			return
		}
	}
	ctx := r.Context()
	var tenant uuid.UUID
	var title string
	if err := s.Store.Pool.QueryRow(ctx, `SELECT tenant_id, title FROM taskiem_ops_forms($1) WHERE id = $2`, id.String(), id).Scan(&tenant, &title); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.form."+action, id.String()) {
		return
	}
	o := operatorFrom(ctx)
	var status string
	err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := widen(tenant); err != nil {
			return err
		}
		var err error
		closed := "actioned"
		if action == "suspend" {
			err = tx.QueryRow(ctx, `UPDATE form_endpoints SET suspended_from = status, status = 'suspended', suspended_reason = $2, suspended_at = now(),
				suspended_by = $3, updated_at = now() WHERE id = $1 AND status <> 'suspended' RETURNING status`, id, reason, o.Actor()).Scan(&status)
		} else {
			// As it was; closed if its workflow has left the form's
			// environment, or starts another way, since.
			closed = "dismissed"
			err = tx.QueryRow(ctx, `UPDATE form_endpoints e SET status = CASE WHEN EXISTS (SELECT 1 FROM triggers t
					WHERE t.workflow_id = e.workflow_id AND t.environment = e.environment AND t.type = 'form') THEN COALESCE(suspended_from, 'closed') ELSE 'closed' END,
				suspended_from = NULL, suspended_reason = NULL, suspended_at = NULL, suspended_by = NULL, updated_at = now()
				WHERE id = $1 AND status = 'suspended' RETURNING status`, id).Scan(&status)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: the form is %s", errConflict, map[string]string{"suspend": "stopped already", "restore": "not stopped"}[action])
		}
		if err != nil {
			return err
		}
		if err := closeReportsTx(ctx, tx, id, closed, o.Actor()); err != nil {
			return err
		}
		if err := tenantAudit(r, tx, tenant, o.Actor(), "form."+action, id.String(), map[string]any{"reason": reason}); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.form."+action, id.String(), map[string]any{"tenant": tenant, "reason": reason})
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if action == "suspend" {
		s.tellOwnersAt(ctx, tenant, "Your form is stopped", "Taskiem stopped your form “"+title+"”: "+reason+s.writeToSupport(), "/forms")
	} else {
		s.tellOwnersGood(ctx, tenant, "Your form is back", "Taskiem restored your form “"+title+"”."+
			map[bool]string{true: " It is " + status + " now."}[status != "live"], "/forms")
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "tenant_id": tenant, "status": status})
}

// writeToSupport ends a notice of a decision by staff that has no appeal
// by reply (a page's has: APPEAL).
func (s *Server) writeToSupport() string {
	if s.SupportEmail == "" {
		return " To explain, contact Taskiem support."
	}
	return " To explain, write to " + s.SupportEmail + "."
}

// opsUnverify takes a business's Verified badge away: its check by a
// person at Taskiem, and a field agent's visit. A proved phone stays
// proved. What the badge allowed ends with it: payment when ordering
// (storefront.StopPayOnOrder), and more than 50 orders a day (pauseOrders,
// within minutes). The business can ask to be checked again.
func (s *Server) opsUnverify(w http.ResponseWriter, r *http.Request) {
	tenant, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such organisation")
		return
	}
	var req struct {
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.verification.remove", tenant.String()) {
		return
	}
	ctx, o := r.Context(), operatorFrom(r.Context())
	var payStopped bool
	err = s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := widen(tenant); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_unverify($1, $2, $3)`, tenant, reason, o.Actor()).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("%w: this business is not verified", errConflict)
		}
		var err error
		if payStopped, err = storefront.StopPayOnOrder(ctx, tx, tenant, o.Actor()); err != nil {
			return err
		}
		detail := map[string]any{"reason": reason, "pay_on_order_stopped": payStopped}
		if err := tenantAudit(r, tx, tenant, o.Actor(), "tenant.unverified", tenant.String(), detail); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, o.Actor(), "ops.verification.remove", tenant.String(), detail)
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	s.tellUnverified(ctx, tenant, reason, payStopped)
	writeJSON(w, http.StatusOK, map[string]any{"tenant_id": tenant, "pay_on_order_stopped": payStopped})
}

// tellUnverified tells a business's owners that its badge is gone.
func (s *Server) tellUnverified(ctx context.Context, tenant uuid.UUID, reason string, payStopped bool) {
	words := "Taskiem took away your Verified badge: " + reason
	if payStopped {
		words += " Customers now pay after you accept, not when they order, and ticket and class forms are off."
	}
	s.tellOwners(ctx, tenant, "Your business is no longer verified", words+" You can ask to be checked again."+s.writeToSupport())
}

// opsVerification is a business's verification on its page in the
// console: what it has, each record, and each one staff took away.
type opsVerification struct {
	verification
	Given   []opsVerified `json:"given"`
	Removed []opsVerified `json:"removed"`
}

type opsVerified struct {
	Level     string     `json:"level"`
	Method    string     `json:"method"`
	By        string     `json:"by"`
	At        time.Time  `json:"at"`
	RemovedBy *string    `json:"removed_by"`
	RemovedAt *time.Time `json:"removed_at"`
	Reason    *string    `json:"reason"`
}

func opsVerificationTx(r *http.Request, tx pgx.Tx, tenant uuid.UUID) (opsVerification, error) {
	var out opsVerification
	var err error
	if out.verification, err = verificationOf(r.Context(), tx, tenant); err != nil {
		return out, err
	}
	for into, q := range map[*[]opsVerified]string{
		&out.Given:   `SELECT level, method, actor, created_at, NULL::text, NULL::timestamptz, NULL::text FROM tenant_verifications WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT 50`,
		&out.Removed: `SELECT level, method, actor, created_at, removed_by, removed_at, reason FROM tenant_verifications_removed WHERE tenant_id = $1 ORDER BY removed_at DESC LIMIT 50`,
	} {
		rows, err := tx.Query(r.Context(), q, tenant)
		if err != nil {
			return out, err
		}
		list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[opsVerified])
		if err != nil {
			return out, err
		}
		*into = nonNil(list)
	}
	return out, nil
}
