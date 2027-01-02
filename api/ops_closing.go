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

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
)

// Closing a business (docs/operator-console.md#close-a-business, decision
// 0090): asked for with a reason and agreed to by an Owner, it stops at
// once, as when it is suspended. For closingWait it can be opened again;
// then what it kept on Taskiem is removed, but for its books
// (engine/db/closing_kept.tsv), and there is no way back.

const (
	closingWait = 30 * 24 * time.Hour
	// closingRows is how many rows of each table go in one transaction, and
	// closingSpend how long one tick goes on for.
	closingRows  = 2000
	closingSpend = 5 * time.Second
)

// opsClosingView is a closing as staff see it.
type opsClosingView struct {
	Tenant      uuid.UUID  `json:"tenant"`
	Name        string     `json:"name"`
	Reason      string     `json:"reason"`
	ClosedBy    string     `json:"closed_by"`
	ClosedAt    time.Time  `json:"closed_at"`
	RemoveAt    time.Time  `json:"remove_at"`
	Held        *string    `json:"held"`
	StartedAt   *time.Time `json:"started_at"`
	RemovedAt   *time.Time `json:"removed_at"`
	ReopenedAt  *time.Time `json:"reopened_at"`
	ReopenedBy  *string    `json:"reopened_by"`
	ReopenedWhy *string    `json:"reopened_why"`
}

func opsClosingsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]opsClosingView, error) {
	return opsRows[opsClosingView](ctx, tx, `SELECT tenant_id, name, reason, closed_by, closed_at, remove_at, held, started_at, removed_at, reopened_at, reopened_by, reopened_why
		FROM taskiem_ops_closings($1)`, tenant)
}

// standing is the closing that holds now, or nil.
func standingClosing(list []opsClosingView) *opsClosingView {
	if len(list) == 0 || list[0].ReopenedAt != nil {
		return nil
	}
	return &list[0]
}

// opsClosing is GET /tenants/{id}/closing: its closings, what is asked for,
// and what stands in the way of closing it.
func (s *Server) opsClosing(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "organisation")
	if !ok {
		return
	}
	var list []opsClosingView
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		list, err = opsClosingsTx(r.Context(), tx, id)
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
	asked := ""
	if i := slices.IndexFunc(reqs, func(q ops.Request) bool {
		return (q.Kind == "business.close" || q.Kind == "business.reopen") && q.Target == id.String()
	}); i >= 0 {
		asked = strings.TrimPrefix(reqs[i].Kind, "business.")
	}
	writeJSON(w, http.StatusOK, map[string]any{"closings": list, "asked": asked})
}

// closingSending is what of its money is on its way out, which keeps a
// business from being closed: "" when nothing is; and whether it has a
// wallet.
func closingSending(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (why string, wallet bool, err error) {
	var sending bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM receive_money WHERE tenant_id = $1),
		EXISTS (SELECT 1 FROM payments WHERE tenant_id = $1 AND status IN ('sending', 'waiting_ok', 'unknown'))
		OR EXISTS (SELECT 1 FROM bill_payments WHERE tenant_id = $1 AND status IN ('pending', 'unknown'))
		OR EXISTS (SELECT 1 FROM rider_payouts WHERE tenant_id = $1 AND status = 'pending')
		OR EXISTS (SELECT 1 FROM receive_money m JOIN runs r ON r.tenant_id = m.tenant_id AND r.workflow_id IN (m.withdraw_workflow_id, m.sweep_workflow_id)
		            WHERE m.tenant_id = $1 AND r.status IN ('queued', 'running', 'waiting', 'needs_reconciliation'))`, tenant).Scan(&wallet, &sending); err != nil {
		return "", false, err
	}
	if sending {
		why = "a payment or withdrawal of its has not ended"
	}
	return why, wallet, nil
}

// closingMoney is why a business's money keeps it from being closed, or its
// data from being removed: "" when nothing does. It asks iswallet, so it is
// never called in a transaction.
func (s *Server) closingMoney(ctx context.Context, tenant uuid.UUID) (why string, err error) {
	var wallet bool
	if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) (err error) {
		why, wallet, err = closingSending(ctx, tx, tenant)
		return err
	}); err != nil || why != "" || !wallet {
		return why, err
	}
	switch available, total, ok := s.receiveBalances(ctx, tenant); {
	case !ok:
		return "its wallet did not say what it holds", nil
	// What the bank's fee would eat cannot leave it.
	case max(available, total) > s.payoutFeeKobo():
		return "its wallet still holds money: it is withdrawn to its bank first", nil
	}
	return "", nil
}

// opsCloseBusiness closes one. It is not forGood: it can be opened again.
var opsCloseBusiness = opsRequestKind{title: "Close a business", ask: ops.BusinessSuspendAsk, approve: ops.BusinessClose,
	check: func(s *Server, r *http.Request, target string, _ json.RawMessage) (string, string, any, error) {
		id, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, errNotFoundTenant
		}
		t, err := s.opsTenantRow(r.Context(), id)
		if err != nil || t.Kind == "personal" || t.Status == "deleted" {
			if err == nil {
				err = errNotFoundTenant
			}
			return "", "", nil, err
		}
		var list []opsClosingView
		if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
			list, err = opsClosingsTx(r.Context(), tx, id)
			return err
		}); err != nil {
			return "", "", nil, err
		}
		if standingClosing(list) != nil {
			return "", "", nil, errClosedAlready
		}
		switch why, err := s.closingMoney(r.Context(), id); {
		case err != nil:
			return "", "", nil, err
		case why != "":
			return "", "", nil, refuse("%s", why)
		}
		return id.String(), t.Name, nil, nil
	},
	// Asked days ago: its money is looked at again.
	look: func(ctx context.Context, s *Server, q ops.Request) error {
		id, err := uuid.Parse(q.Target)
		if err != nil {
			return err
		}
		switch why, err := s.closingMoney(ctx, id); {
		case err != nil:
			return err
		case why != "":
			return refuse("%s", why)
		}
		return nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		id, err := uuid.Parse(q.Target)
		if err != nil {
			return nil, err
		}
		// What its wallet holds was asked just before (look); what it sends is
		// looked at once more here.
		if err := widen(id); err != nil {
			return nil, err
		}
		switch why, _, err := closingSending(ctx, tx, id); {
		case err != nil:
			return nil, err
		case why != "":
			return nil, refuse("%s", why)
		}
		var closing uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_closing_open($1, $2, $3, $4::interval)`, id, q.Reason, actor, closingWait.String()).Scan(&closing); err != nil {
			if pe := (*pgconn.PgError)(nil); errors.As(err, &pe) && pe.Code == "23505" {
				return nil, errClosedAlready
			}
			return nil, asRefusal(err)
		}
		detail := map[string]any{"reason": q.Reason, "asked_by": q.AskedBy, "request": q.ID, "closing": closing}
		if err := opsSuspendTx(r, tx, widen, id, "suspend", detail); errors.Is(err, errConflict) {
			// Suspended by us already: it stays so. What else waits is settled.
			if _, err := tx.Exec(ctx, `SELECT taskiem_ops_requests_settle($1)`, id); err != nil {
				return nil, err
			}
			if err := widen(id); err != nil {
				return nil, err
			}
		} else if err != nil {
			return nil, err
		}
		if err := tenantAudit(r, tx, id, actor, "tenant.close", id.String(), detail); err != nil {
			return nil, err
		}
		if err := ops.AuditTx(ctx, tx, actor, "ops.tenant.close", id.String(), detail); err != nil {
			return nil, err
		}
		return func(map[string]any) {
			s.background(ctx, "a business closed", func(ctx context.Context) {
				day := time.Now().Add(closingWait).In(lagos()).Format("2 January 2006")
				s.tellRunners(ctx, id, uuid.Nil, q.TargetName+" is closed on Taskiem",
					fmt.Sprintf("It takes no orders, payments or messages now, and nobody can open it. On %s everything in it is removed for good, except the money records the law has a business keep. If this is wrong, or you want a copy of its records first, write to us before then%s.", day, s.writeTo()))
			})
		}, nil
	}}

var errClosedAlready = refuse("the business is closed already")

// opsReopenBusiness opens one again, while its data is there.
var opsReopenBusiness = opsRequestKind{title: "Open a closed business again", ask: ops.BusinessSuspendAsk, approve: ops.BusinessClose,
	check: func(s *Server, r *http.Request, target string, _ json.RawMessage) (string, string, any, error) {
		id, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, errNotFoundTenant
		}
		t, err := s.opsTenantRow(r.Context(), id)
		if err != nil {
			return "", "", nil, err
		}
		var list []opsClosingView
		if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
			list, err = opsClosingsTx(r.Context(), tx, id)
			return err
		}); err != nil {
			return "", "", nil, err
		}
		switch c := standingClosing(list); {
		case c == nil:
			return "", "", nil, refuse("the business is not closed")
		case c.StartedAt != nil:
			return "", "", nil, refuse("its data has been removed: it cannot be opened again")
		}
		return id.String(), t.Name, nil, nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		id, err := uuid.Parse(q.Target)
		if err != nil {
			return nil, err
		}
		var was *string // who had suspended it
		if err := tx.QueryRow(ctx, `SELECT taskiem_ops_closing_reopen($1, $2, $3)`, id, q.Reason, actor).Scan(&was); err != nil {
			return nil, asRefusal(err)
		}
		if was == nil {
			return nil, refuse("the business is not closed")
		}
		detail := map[string]any{"reason": q.Reason, "asked_by": q.AskedBy, "request": q.ID, "still_suspended": *was != ""}
		if *was == "" {
			if err := opsSuspendTx(r, tx, widen, id, "resume", detail); err != nil {
				return nil, err
			}
		} else if err := widen(id); err != nil {
			return nil, err
		} else if _, err := tx.Exec(ctx, `UPDATE tenants SET suspended_by = $2 WHERE id = $1`, id, *was); err != nil {
			// Its partner's again, if it was: closing it made it ours.
			return nil, err
		}
		if err := tenantAudit(r, tx, id, actor, "tenant.reopen", id.String(), detail); err != nil {
			return nil, err
		}
		if err := ops.AuditTx(ctx, tx, actor, "ops.tenant.reopen", id.String(), detail); err != nil {
			return nil, err
		}
		return func(map[string]any) {
			if *was != "" {
				return
			}
			s.background(ctx, "a business opened again", func(ctx context.Context) {
				s.tellRunners(ctx, id, uuid.Nil, q.TargetName+" is open on Taskiem again", "Everything in it is as you left it. Sign in to carry on, and look at your orders and automations: what was due meanwhile did not happen.")
			})
		}, nil
	}}

// ClosingSweep reminds those who run a closed business a week before its
// data goes, and removes it when its day comes: one business a tick.
func (s *Server) ClosingSweep(ctx context.Context) error {
	var id, tenant uuid.UUID
	var name, what string
	var day time.Time
	var started bool
	if err := s.Store.Pool.QueryRow(ctx, `SELECT id, tenant_id, name, what, remove_at, started FROM taskiem_closing_next()`).Scan(&id, &tenant, &name, &what, &day, &started); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	if what == "remind" {
		s.tellRunners(ctx, tenant, uuid.Nil, fmt.Sprintf("%s goes for good on %s", name, day.In(lagos()).Format("2 January 2006")),
			"The business is closed on Taskiem. That day everything in it is removed, except the money records the law has a business keep. If this is wrong, or you want a copy of its records first, write to us before then"+s.writeTo()+".")
		return nil
	}
	hold := func(why string, again time.Duration) error {
		var fresh bool
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_closing_hold($1, $2, $3::interval)`, id, why, again.String()).Scan(&fresh); err != nil {
			return err
		}
		if fresh {
			s.mailStaffWho(ctx, ops.BusinessClose, "a closed business's data waits",
				fmt.Sprintf("The data of %s was due to be removed, and is not: %s. Taskiem tries again by itself. See the business's page in the console.", name, why))
		}
		return nil
	}
	if !started {
		// Someone may have paid into it since.
		switch why, err := s.closingMoney(ctx, tenant); {
		case err != nil:
			return err
		case why != "":
			return hold(why, 24*time.Hour)
		}
		var ok bool
		if err := s.Store.Pool.QueryRow(ctx, `SELECT taskiem_closing_start($1)`, id).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return hold("a legal demand about someone in it is open", 24*time.Hour)
		}
		s.tellRunners(ctx, tenant, uuid.Nil, name+" is removed from Taskiem", "Everything in it is being removed today, except the money records the law has a business keep. Your own account stays as it is.")
	}
	// Other companies' apps it added: no longer theirs to ask for it, and
	// each that asked to hear is told it left.
	leaving := s.leavingApps(ctx, tenant)
	if err := db.InPersonTx(ctx, s.Store.Pool, tenant, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT taskiem_person_apps_forget($1)`, tenant)
		return err
	}); err != nil {
		s.Logger.Error("a closed business's apps were not let go", "tenant", tenant, "err", err)
		return hold("the apps it uses could not be let go", time.Hour)
	}
	for _, tell := range leaving {
		tell(ctx)
	}
	if s.Tables != nil {
		if err := s.Tables.DeleteProject(ctx, tenant); err != nil {
			s.Logger.Error("a closed business's data tables were not deleted", "tenant", tenant, "err", err)
			return hold("its data tables could not be deleted", time.Hour)
		}
	}
	for until := time.Now().Add(closingSpend); ; {
		var removed int64
		var blocked []string
		if err := s.Store.Pool.QueryRow(ctx, `SELECT removed, blocked FROM taskiem_closing_remove($1, $2)`, id, closingRows).Scan(&removed, &blocked); err != nil {
			s.Logger.Error("a closed business's data was not removed", "tenant", tenant, "err", err)
			return hold("some of its data could not be removed", time.Hour)
		}
		if removed == 0 {
			if len(blocked) > 0 {
				s.Logger.Error("a closed business's data was not removed", "tenant", tenant, "tables", blocked)
				return hold("some of its data could not be removed", time.Hour)
			}
			break
		}
		if time.Now().After(until) {
			// The next tick goes on.
			_, err := s.Store.Pool.Exec(ctx, `SELECT taskiem_closing_hold($1, NULL, '0')`, id)
			return err
		}
	}
	return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{ops.PlatformChain, tenant}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT taskiem_closing_done($1)`, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'closing', 'tenant.remove', $2, jsonb_build_object('closing', $3::uuid))`, tenant, tenant.String(), id); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, "closing", "ops.tenant.remove", tenant.String(), map[string]any{"closing": id})
	})
}
