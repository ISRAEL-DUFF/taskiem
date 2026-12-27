package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/settlements"
)

// What payment companies paid to the business's bank
// (docs/spec/reconciliation-plan.md, R1): each payout as the company says
// it, what is still held, and saying one did not arrive.

const settlementsPage = 50

// runSettlements reads the payouts of every connection due (each every 3
// hours; checked every minute).
func (s *Server) runSettlements(ctx context.Context) {
	rails := s.accountRails()
	if rails == nil || s.Registry == nil {
		return
	}
	reader := &settlements.Reader{Pool: s.Store.Pool, Rails: rails, Logger: s.Logger, Connectors: s.settlementConnectors, Log: s.Invoices.MoneyLog}
	if reader.Log == nil {
		reader.Log = &moneylog.Log{Pool: s.Store.Pool, PII: s.Store.PII}
	}
	s.moneyJobBegan(ctx, moneywatch.JobPayouts)
	every(ctx, time.Minute, func() {
		err := reader.Tick(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("money: payouts", "err", err)
		}
		s.moneyJobBeat(ctx, moneywatch.JobPayouts, err)
	})
}

// settlementConnectors are the connectors that list their payouts, or the
// payments in one they said they made, or a terminal's sales.
func (s *Server) settlementConnectors() []string {
	var ids []string
	for _, c := range s.Registry.List() {
		_, lists := c.Manifest.Capabilities["list_settlements"]
		_, payments := c.Manifest.Capabilities["settlement_payments"]
		_, sales := c.Manifest.Capabilities["list_sales"]
		if (lists || payments || sales) && !slices.Contains(ids, c.Manifest.ID) {
			ids = append(ids, c.Manifest.ID)
		}
	}
	return ids
}

// listSettlements serves GET /v1/money/settlements?before=ID.
func (s *Server) listSettlements(w http.ResponseWriter, r *http.Request) {
	var before *uuid.UUID
	if v := r.URL.Query().Get("before"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: before is a payout's id", errBadRequest))
			return
		}
		before = &id
	}
	var out struct {
		Settlements []settlements.Settlement `json:"settlements"`
		More        bool                     `json:"more"`
		Held        []settlements.Held       `json:"held"`
		Sources     []settlements.Source     `json:"sources"`
	}
	tenant := principalFrom(r.Context()).TenantID
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out.Settlements, out.More, err = settlements.List(r.Context(), tx, tenant, s.Payouts.LateBefore(time.Now()), before, settlementsPage); err != nil || before != nil {
			return err
		}
		if out.Held, err = settlements.HeldNow(r.Context(), tx, tenant); err != nil {
			return err
		}
		out.Sources, err = settlements.Sources(r.Context(), tx, tenant)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	out.Settlements, out.Held, out.Sources = nonNil(out.Settlements), nonNil(out.Held), nonNil(out.Sources)
	writeJSON(w, http.StatusOK, out)
}

// getSettlement serves GET /v1/money/settlements/{id}.
func (s *Server) getSettlement(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var one settlements.Settlement
	var pays []settlements.Payment
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		one, pays, err = settlements.Get(r.Context(), tx, principalFrom(r.Context()).TenantID, id, s.Payouts.LateBefore(time.Now()))
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settlement": one, "payments": nonNil(pays), "ask": settlementAsk(one)})
}

// settlementAsk is what to send the payment company about a payout.
func settlementAsk(x settlements.Settlement) string {
	to := "our bank account"
	if x.Destination == "balance" {
		to = "our balance with you"
	}
	day := x.SettledAt.In(lagosTZ).Format("2 January 2006")
	amount := invoicing.Naira(x.NetKobo)
	if x.Status == "paid" {
		return fmt.Sprintf("Hello %s. Your record says payout %s of %s was paid to our bank account on %s. We have not received it. "+
			"Please send us the bank's session ID for this transfer, and the bank and the last four digits of the account it was sent to.", x.Name, x.PayID, amount, day)
	}
	if x.Status == "failed" {
		return fmt.Sprintf("Hello %s. Your record says payout %s of %s to %s on %s failed. Please tell us why, and when it will be sent again.", x.Name, x.PayID, amount, to, day)
	}
	return fmt.Sprintf("Hello %s. Payout %s of %s to %s was due on %s. Please tell us when it will be paid.", x.Name, x.PayID, amount, to, day)
}

// saySettlementMissing serves POST /v1/money/settlements/{id}/missing
// {"missing": bool}. Audited (money.settlement_missing).
func (s *Server) saySettlementMissing(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req struct {
		Missing *bool `json:"missing"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Missing == nil {
		writeErr(w, http.StatusBadRequest, "Say whether the payout is missing (missing true or false).")
		return
	}
	p := principalFrom(r.Context())
	var one settlements.Settlement
	err = s.tx(r, func(tx pgx.Tx) error {
		if err := settlements.SayMissing(r.Context(), tx, p.TenantID, id, *req.Missing, p.Actor(), time.Now()); err != nil {
			return err
		}
		var err error
		if one, _, err = settlements.Get(r.Context(), tx, p.TenantID, id, s.Payouts.LateBefore(time.Now())); err != nil {
			return err
		}
		return auditTx(r, tx, "money.settlement_missing", id.String(), map[string]any{"missing": *req.Missing, "channel": one.Channel, "payout_id": one.PayID, "net_kobo": one.NetKobo})
	})
	if errors.Is(err, settlements.ErrNotPaid) {
		writeErr(w, http.StatusConflict, "The payment company does not say it paid this to your bank.")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, one)
}
