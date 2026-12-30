package api

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/matching"
)

// Today's figures made right (docs/spec/reconciliation-plan.md, R0): the
// payouts marked as other income before, asked about once, and what the
// business calls each of its POS terminals.

func (s *Server) moneySettlementRoutes(r chi.Router) {
	read, manage := s.need(PermInvoiceRead), s.need(PermInvoiceManage)
	r.With(manage, s.tenantWide).Post("/money/settlements/review", s.reviewCountedTwice)
	r.With(read).Get("/money/settlements", s.listSettlements) // money_payouts.go
	r.With(read).Get("/money/settlements/{id}", s.getSettlement)
	r.With(manage, s.tenantWide).Post("/money/settlements/{id}/missing", s.saySettlementMissing)
	r.With(read).Get("/money/terminal-days", s.listTerminalDays) // money_terminal_days.go
	r.With(read).Get("/money/terminal-days/{day}", s.getTerminalDay)
	r.With(read).Get("/money/terminal-sales/{entry}", s.getTerminalSale)
	r.With(manage, s.tenantWide).Post("/money/terminal-sales/{entry}/missing", s.sayTerminalSaleMissing)
	r.With(manage, s.tenantWide).Put("/money/terminals", s.nameTerminal)
}

// reviewCountedTwice serves POST /v1/money/settlements/review {"payouts":
// bool}: whether what To match lists as counted_twice were payouts of
// sales already counted. Yes marks each so (undone and said again, both in
// the record); no leaves them as income. Audited (money.settlements_review).
func (s *Server) reviewCountedTwice(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	var req struct {
		Payouts *bool `json:"payouts"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Payouts == nil {
		writeErr(w, http.StatusBadRequest, "Say whether they were payouts of sales already counted (payouts true or false).")
		return
	}
	p := principalFrom(r.Context())
	var out matching.CountedTwice
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, err = matching.ReviewCountedTwiceTx(r.Context(), tx, p.TenantID, *req.Payouts, p.Actor(), time.Now()); err != nil {
			return err
		}
		return auditTx(r, tx, "money.settlements_review", "money_in_settings", map[string]any{"payouts": *req.Payouts, "count": out.Count, "amount_kobo": out.AmountKobo})
	})
	if explainRefused(w, err) {
		return
	}
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"changed": out.Count, "amount_kobo": out.AmountKobo})
}

// nameTerminal serves PUT /v1/money/terminals {"channel", "terminal",
// "name"}: what the business calls a terminal its money log has ("Counter
// 1"); an empty name forgets it. Audited (money.terminal_name).
func (s *Server) nameTerminal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Channel  string `json:"channel"`
		Terminal string `json:"terminal"`
		Name     string `json:"name"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	name := strings.Join(strings.Fields(req.Name), " ")
	if utf8.RuneCountInString(name) > 60 {
		writeErr(w, http.StatusBadRequest, "A terminal's name is at most 60 characters.")
		return
	}
	p := principalFrom(r.Context())
	err := s.tx(r, func(tx pgx.Tx) error {
		var known bool
		if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM money_entries WHERE tenant_id = $1 AND channel = $2 AND kind IN ('pos_sale', 'pos_withdrawal')
			AND (terminal = $3 OR note = 'Terminal ' || $3))`, p.TenantID, req.Channel, req.Terminal).Scan(&known); err != nil {
			return err
		}
		if !known {
			return pgx.ErrNoRows
		}
		var err error
		if name == "" {
			_, err = tx.Exec(r.Context(), `DELETE FROM money_terminals WHERE tenant_id = $1 AND channel = $2 AND terminal = $3`, p.TenantID, req.Channel, req.Terminal)
		} else {
			_, err = tx.Exec(r.Context(), `INSERT INTO money_terminals (tenant_id, channel, terminal, name, named_by) VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (tenant_id, channel, terminal) DO UPDATE SET name = $4, named_by = $5, named_at = now()`, p.TenantID, req.Channel, req.Terminal, name, p.Actor())
		}
		if err != nil {
			return err
		}
		return auditTx(r, tx, "money.terminal_name", req.Channel+" "+req.Terminal, map[string]any{"name": name})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "Taskiem has heard of no such terminal.")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"channel": req.Channel, "terminal": req.Terminal, "name": name})
}
