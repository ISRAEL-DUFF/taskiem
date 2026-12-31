package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Payments out on hold (decision 0085,
// docs/operator-console.md#payouts-on-hold): a business's, a person's, or
// everyone's. One of the staff puts a hold on, at once; taking it off is
// for two. Money that comes in is recorded all the while.

func (s *Server) opsHoldRoutes(r chi.Router) {
	r.Get("/money/holds", s.opsHolds)
	r.Post("/money/holds", s.opsHoldPut)
}

type opsHold struct {
	ID       uuid.UUID  `json:"id"`
	Tenant   *uuid.UUID `json:"tenant"` // null: everyone
	Name     *string    `json:"name"`   // null for a person's
	Person   *uuid.UUID `json:"person"`
	Scope    string     `json:"scope"` // wallets or all
	Reason   string     `json:"reason"`
	HeldBy   string     `json:"held_by"`
	HeldAt   time.Time  `json:"held_at"`
	LiftedBy *string    `json:"lifted_by"`
	Why      *string    `json:"lifted_why"`
	LiftedAt *time.Time `json:"lifted_at"`
	// Asked is that taking it off waits for a second person in Requests.
	Asked bool `json:"asked"`
}

func (h opsHold) who() string {
	switch {
	case h.Tenant == nil:
		return "Everyone"
	case h.Name == nil:
		return "A person's own wallet"
	}
	return *h.Name
}

func opsHoldsTx(ctx context.Context, tx pgx.Tx, past bool) ([]opsHold, error) {
	return opsRows[opsHold](ctx, tx, `SELECT id, tenant_id, name, person, scope, reason, held_by, held_at, lifted_by, lifted_why, lifted_at, false FROM taskiem_ops_payout_holds($1)`, past)
}

// opsHolds is GET /money/holds: those that stand, and the last that did.
func (s *Server) opsHolds(w http.ResponseWriter, r *http.Request) {
	var now, past []opsHold
	err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		if now, err = opsHoldsTx(r.Context(), tx, false); err != nil {
			return err
		}
		past, err = opsHoldsTx(r.Context(), tx, true)
		return err
	})
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	if !ops.Can(operatorFrom(r.Context()).Roles, ops.MoneyAlarms) {
		// That a person has a wallet is Finance's to see.
		persons := func(h opsHold) bool { return h.Tenant != nil && h.Name == nil }
		now, past = slices.DeleteFunc(now, persons), slices.DeleteFunc(past, persons)
	}
	asked, err := ops.Requests(r.Context(), s.Store.Pool, true)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, q := range asked {
		for i := range now {
			if q.Kind == "payouts.lift" && q.Target == now[i].ID.String() {
				now[i].Asked = true
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"holds": now, "past": past})
}

// opsHoldPut puts a hold on, at once.
func (s *Server) opsHoldPut(w http.ResponseWriter, r *http.Request) {
	var req struct {
		// Tenant is the business, or the person's money space; empty is
		// everyone.
		Tenant string     `json:"tenant"`
		Scope  string     `json:"scope"`
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Scope != "wallets" && req.Scope != "all" {
		writeErr(w, http.StatusUnprocessableEntity, "say which payments: from Taskiem wallets, or all")
		return
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok {
		return
	}
	target := "everyone"
	var tenant *uuid.UUID
	h := opsHold{Scope: req.Scope}
	if req.Tenant != "" {
		id, err := uuid.Parse(req.Tenant)
		if err != nil {
			s.fail(w, r, errNotFoundTenant)
			return
		}
		t, err := s.opsTenantRow(r.Context(), id)
		if err != nil {
			s.opsPlanFail(w, r, err)
			return
		}
		if t.Kind != "personal" {
			h.Name = &t.Name
		}
		tenant, target = &id, id.String()
		h.Tenant = &id
	}
	if !s.checkOpsStepUp(w, r, req.StepUp, "ops.payouts.hold", target+"/"+req.Scope) {
		return
	}
	actor := operatorFrom(r.Context()).Actor()
	err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := tx.QueryRow(r.Context(), `SELECT taskiem_ops_payouts_hold($1, $2, $3, $4)`, tenant, req.Scope, reason, actor).Scan(&h.ID); err != nil {
			return err
		}
		detail := map[string]any{"reason": reason, "scope": req.Scope, "hold": h.ID}
		if tenant != nil {
			if err := widen(*tenant); err != nil {
				return err
			}
			if err := tenantAudit(r, tx, *tenant, actor, "payouts.hold", h.ID.String(), detail); err != nil {
				return err
			}
		}
		if h.Name != nil {
			detail["tenant"] = h.Tenant
		}
		return ops.AuditTx(r.Context(), tx, actor, "ops.payouts.hold", target, detail)
	})
	if pe := (*pgconn.PgError)(nil); errors.As(err, &pe) && pe.Code == "23505" {
		writeErr(w, http.StatusConflict, "these payments are on hold already")
		return
	}
	if err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	s.background(r.Context(), "a hold on payments out", func(ctx context.Context) { s.tellHold(ctx, h, true) })
	writeJSON(w, http.StatusCreated, map[string]any{"id": h.ID})
}

// opsHoldLift takes a hold off, with a second person's yes.
var opsHoldLift = opsRequestKind{title: "Turn payments out back on", ask: ops.PayoutsHold, approve: ops.PayoutsHold,
	check: func(s *Server, r *http.Request, target string, _ json.RawMessage) (string, string, any, error) {
		var h *opsHold
		if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
			h, err = opsHoldTx(r.Context(), tx, target)
			return err
		}); err != nil {
			return "", "", nil, err
		}
		detail := map[string]any{"scope": h.Scope, "held_for": h.Reason, "held_by": h.HeldBy, "held_at": h.HeldAt}
		if h.Name != nil {
			detail["tenant"] = h.Tenant
		}
		return h.ID.String(), h.who(), detail, nil
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		h, err := opsHoldTx(r.Context(), tx, q.Target)
		if err != nil {
			return nil, err
		}
		actor := operatorFrom(r.Context()).Actor()
		var stood bool
		if err := tx.QueryRow(r.Context(), `SELECT taskiem_ops_payouts_lift($1, $2, $3)`, h.ID, q.Reason, actor).Scan(&stood); err != nil {
			return nil, err
		}
		if !stood {
			return nil, errHoldGone
		}
		detail := map[string]any{"reason": q.Reason, "scope": h.Scope, "hold": h.ID, "asked_by": q.AskedBy, "request": q.ID}
		target := "everyone"
		if h.Tenant != nil {
			target = h.Tenant.String()
			if err := widen(*h.Tenant); err != nil {
				return nil, err
			}
			if err := tenantAudit(r, tx, *h.Tenant, actor, "payouts.lift", h.ID.String(), detail); err != nil {
				return nil, err
			}
		}
		if h.Name != nil {
			detail["tenant"] = h.Tenant
		}
		if err := ops.AuditTx(r.Context(), tx, actor, "ops.payouts.lift", target, detail); err != nil {
			return nil, err
		}
		return func(map[string]any) {
			s.background(r.Context(), "a hold on payments out", func(ctx context.Context) { s.tellHold(ctx, *h, false) })
		}, nil
	}}

var errHoldGone = fmt.Errorf("%w: it was taken off already", errConflict)

func opsHoldTx(ctx context.Context, tx pgx.Tx, id string) (*opsHold, error) {
	list, err := opsHoldsTx(ctx, tx, false)
	if err != nil {
		return nil, err
	}
	for _, h := range list {
		if h.ID.String() == id {
			return &h, nil
		}
	}
	return nil, errHoldGone
}

// tellHold tells a business's owners, or the person whose wallet it is,
// that their payments out are on hold, or back on. A hold on everyone is
// for the status page: nobody is written to.
func (s *Server) tellHold(ctx context.Context, h opsHold, on bool) {
	if h.Tenant == nil {
		return
	}
	key := "ops.payouts.lifted"
	if on {
		key = "ops.payouts.held"
	}
	words := func(l lang.Tag) (string, string) {
		return tr(l, key+".title"), tr(l, key+"."+h.Scope)
	}
	if h.Name != nil {
		s.tellPeopleSent(ctx, *h.Tenant, func(tx pgx.Tx) ([]uuid.UUID, error) { return ownersTx(ctx, tx) }, "payouts:"+h.ID.String(), "/money", words, nil, nil)
		return
	}
	var person *uuid.UUID
	if err := s.tenantTx(ctx, *h.Tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT user_id FROM money_spaces WHERE tenant_id = $1`, *h.Tenant).Scan(&person)
	}); err != nil || person == nil {
		s.Logger.Warn("ops: telling a person of a hold", "tenant", *h.Tenant, "err", err)
		return
	}
	title, body := words(lang.EN)
	s.tellYou(ctx, *person, title, body, "/wallet", "payouts:"+h.ID.String())
	s.sendOwnChats(ctx, *person, linkPhoneMessage(uuid.Nil, "", whatsapp.SafeText(title), whatsapp.SafeText(body), nil))
}
