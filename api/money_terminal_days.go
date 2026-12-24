package api

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/settlements"
)

// Sales on POS terminals paid straight into the business's account with
// the terminal's company (docs/spec/reconciliation-plan.md, R2): each day,
// one day's sales, and "I didn't get this" on one of them.

// terminalDaysPage is how many days one list holds.
const terminalDaysPage = 7

func isDay(s string) bool { _, err := time.Parse(time.DateOnly, s); return err == nil }

// listTerminalDays serves GET /v1/money/terminal-days?before=DAY.
func (s *Server) listTerminalDays(w http.ResponseWriter, r *http.Request) {
	before := r.URL.Query().Get("before")
	if before != "" && !isDay(before) {
		s.fail(w, r, fmt.Errorf("%w: before is a day like 2026-12-23", errBadRequest))
		return
	}
	var out struct {
		Days    []settlements.Day    `json:"days"`
		Next    string               `json:"next"`
		Sources []settlements.Source `json:"sources"`
	}
	tenant := principalFrom(r.Context()).TenantID
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out.Days, out.Next, err = settlements.Days(r.Context(), tx, tenant, before, terminalDaysPage); err != nil || before != "" {
			return err
		}
		out.Sources, err = settlements.TerminalSources(r.Context(), tx, tenant)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	out.Days, out.Sources = nonNil(out.Days), nonNil(out.Sources)
	writeJSON(w, http.StatusOK, out)
}

// getTerminalDay serves GET /v1/money/terminal-days/{day}?channel=.
func (s *Server) getTerminalDay(w http.ResponseWriter, r *http.Request) {
	day, channel := chi.URLParam(r, "day"), r.URL.Query().Get("channel")
	if !isDay(day) {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var one settlements.Day
	var sales []settlements.Sale
	tenant := principalFrom(r.Context()).TenantID
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if one, err = settlements.DayOf(r.Context(), tx, tenant, channel, day); err != nil {
			return err
		}
		sales, err = settlements.SalesOn(r.Context(), tx, tenant, channel, day)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"day": one, "sales": nonNil(sales)})
}

type terminalSale struct {
	settlements.Sale
	Ask string `json:"ask"`
}

func saleWithAsk(x settlements.Sale) terminalSale {
	kobo, what := x.AmountKobo, "sale"
	if x.Kind == "pos_withdrawal" {
		what = "cash withdrawal"
	}
	at := x.OccurredAt.In(lagosTZ)
	on := ""
	if x.Terminal != nil {
		on = " on terminal " + *x.Terminal
	}
	ask := fmt.Sprintf("Hello %s. A %s of %s%s at %s on %s, reference %s, ", x.Name, what, invoicing.Naira(kobo), on, at.Format("15:04"), at.Format("2 January 2006"), x.Reference)
	if x.Status == "pending" {
		ask += "is still not finished on your record. Please tell us whether it went through, and when it will reach our account with you."
	} else {
		ask += "is approved on your record. It has not reached our account with you. Please check it and tell us when it will be paid in."
	}
	return terminalSale{Sale: x, Ask: ask}
}

// getTerminalSale serves GET /v1/money/terminal-sales/{entry}.
func (s *Server) getTerminalSale(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "entry"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var one settlements.Sale
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		one, err = settlements.SaleOf(r.Context(), tx, principalFrom(r.Context()).TenantID, id)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, saleWithAsk(one))
}

// sayTerminalSaleMissing serves POST /v1/money/terminal-sales/{entry}/missing
// {"missing": bool}. Audited (money.sale_missing).
func (s *Server) sayTerminalSaleMissing(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "entry"))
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
		writeErr(w, http.StatusBadRequest, "Say whether the sale is missing (missing true or false).")
		return
	}
	p := principalFrom(r.Context())
	var one settlements.Sale
	err = s.tx(r, func(tx pgx.Tx) error {
		if err := settlements.SaySaleMissing(r.Context(), tx, p.TenantID, id, *req.Missing, p.Actor(), time.Now()); err != nil {
			return err
		}
		var err error
		if one, err = settlements.SaleOf(r.Context(), tx, p.TenantID, id); err != nil {
			return err
		}
		return auditTx(r, tx, "money.sale_missing", id.String(), map[string]any{"missing": *req.Missing, "channel": one.Channel, "reference": one.Reference, "amount_kobo": one.AmountKobo})
	})
	if errors.Is(err, settlements.ErrNotPaid) {
		writeErr(w, http.StatusConflict, "The company does not say this sale is finished yet.")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, saleWithAsk(one))
}
