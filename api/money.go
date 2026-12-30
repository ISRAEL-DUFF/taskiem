package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/leaks"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/spend"
)

// Leaks, statements, cash and expenses (decision 0045, T6; docs/leaks.md,
// docs/money-log.md): the leaks Taskiem found and closing them, the fees
// agreed with each connection, uploading a statement, and entering cash
// and expenses. The same permissions as invoices: invoice.read to see,
// invoice.manage to act.

func (s *Server) moneyRoutes(r chi.Router) {
	read, manage := s.need(PermInvoiceRead), s.need(PermInvoiceManage)
	r.With(read).Get("/money/leaks", s.listLeaks)
	r.With(manage, s.tenantWide).Post("/money/leaks/{id}/assign", s.assignLeak)
	r.With(manage, s.tenantWide).Post("/money/leaks/{id}/close", s.closeLeak)
	r.With(manage, s.tenantWide).Post("/money/leaks/{id}/reopen", s.reopenLeak) // chat_leaks.go
	r.With(read).Get("/money/fee-rates", s.listFeeRates)
	r.With(manage, s.tenantWide).Put("/money/fee-rates", s.putFeeRate)
	r.With(manage, s.tenantWide).Delete("/money/fee-rates", s.deleteFeeRate)
	r.With(read).Get("/money/statement-format", s.getStatementFormat)
	r.With(manage, s.tenantWide).Post("/money/statements", s.uploadStatement)
	r.With(read).Get("/money/statements", s.listStatements)
	r.With(manage, s.tenantWide).Post("/money/statements/{id}/remove", s.removeStatement)
	r.With(manage, s.tenantWide).Post("/money/entries/{id}/remove", s.removeMoney)
	r.With(manage, s.tenantWide).Post("/money/entries/{id}/ask-again", s.askAgain)
	r.With(read).Get("/money/statement-waiting", s.listStatementWaiting)
	r.With(manage, s.tenantWide).Post("/money/statement-waiting/{id}", s.decideStatementLine)
	r.With(read).Get("/money/entries", s.listMoneyEntries)
	r.With(read).Get("/money/entries/{id}", s.getMoneyEntry)
	r.With(manage, s.tenantWide).Post("/money/entries", s.enterMoney)
	r.With(manage, s.tenantWide).Put("/money/entries/{id}/label", s.labelMoney)
}

func (s *Server) moneyLog() *moneylog.Log {
	if s.Invoices != nil && s.Invoices.MoneyLog != nil {
		return s.Invoices.MoneyLog
	}
	return &moneylog.Log{Pool: s.Store.Pool, PII: s.Store.PII}
}

func leakErr(err error) error {
	switch {
	case errors.Is(err, leaks.ErrInvalid), errors.Is(err, moneylog.ErrInvalid):
		msg := err.Error()
		for _, p := range []string{"leaks: invalid: ", "moneylog: invalid entry: "} {
			msg = strings.TrimPrefix(msg, p)
		}
		return fmt.Errorf("%w: %s", errBadRequest, msg)
	case errors.Is(err, leaks.ErrNotReopened):
		return fmt.Errorf("%w: %s", errConflict, strings.TrimPrefix(err.Error(), "leaks: not reopened: "))
	case errors.Is(err, leaks.ErrState):
		return fmt.Errorf("%w: %s", errConflict, strings.TrimPrefix(err.Error(), "leaks: "))
	case errors.Is(err, leaks.ErrNotFound):
		return pgx.ErrNoRows
	}
	return err
}

func (s *Server) listLeaks(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status != "" && status != "open" && status != "closed" && status != "all" {
		s.fail(w, r, fmt.Errorf("%w: status is open, closed or all", errBadRequest))
		return
	}
	var list []leaks.Leak
	var tot leaks.Totals
	tenant := principalFrom(r.Context()).TenantID
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if list, err = leaks.List(r.Context(), tx, tenant, status, 200); err != nil {
			return err
		}
		tot, err = leaks.Sum(r.Context(), tx, tenant)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"leaks": list, "totals": tot})
}

func (s *Server) assignLeak(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req struct {
		Member *uuid.UUID `json:"member"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	member := uuid.Nil
	if req.Member != nil {
		member = *req.Member
	}
	var l leaks.Leak
	if err := s.tx(r, func(tx pgx.Tx) error {
		if member != uuid.Nil {
			var ok bool
			if err := tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM memberships WHERE tenant_id = $1 AND user_id = $2)`,
				principalFrom(r.Context()).TenantID, member).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("%w: member is not a member of this organisation", errBadRequest)
			}
		}
		var err error
		l, err = leaks.Assign(r.Context(), tx, principalFrom(r.Context()).TenantID, id, member)
		if err != nil {
			return leakErr(err)
		}
		if err := s.tellAssigned(r, tx, l, member); err != nil {
			return err
		}
		return auditTx(r, tx, "money.leak_assigned", id.String(), map[string]any{"member": req.Member})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// tellAssigned tells the person a leak is given to, in the bell and on the
// chat they linked, unless they took it themselves.
func (s *Server) tellAssigned(r *http.Request, tx pgx.Tx, l leaks.Leak, member uuid.UUID) error {
	p := principalFrom(r.Context())
	if member == uuid.Nil || p.UserID == member {
		return nil
	}
	_, _, err := alerts.TellPeople(r.Context(), tx, p.TenantID, []uuid.UUID{member}, alerts.Alert{Kind: "leak_assigned", Dedup: l.ID.String() + ":" + uuid.NewString(),
		Title: "A leak for you to follow up: " + leakTitle(l.Kind, l.AmountKobo), Body: l.Detail, Link: "/money/leaks"})
	return err
}

func (s *Server) closeLeak(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req struct {
		Status        string `json:"status"`
		RecoveredKobo *int64 `json:"recovered_kobo"`
		Note          string `json:"note"`
		// Explain: closing a leak about money in as not a leak, what the
		// money was (docs/spec/money-in-not-for-an-invoice.md 5.3); it
		// then leaves To match too. Without it the money stays there.
		Explain *explainBody `json:"explain"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	if req.Explain != nil {
		if req.Status != "not_a_leak" {
			s.fail(w, r, fmt.Errorf("%w: say what the money was when closing as not a leak", errBadRequest))
			return
		}
		if !explainAlways(w, r, req.Explain.Always) {
			return
		}
	}
	var l leaks.Leak
	var x *matching.Explanation
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		l, err = leaks.Close(r.Context(), tx, p.TenantID, id, req.Status, req.RecoveredKobo, strings.TrimSpace(req.Note), p.Actor(), time.Now())
		if err != nil {
			return leakErr(err)
		}
		if err := auditTx(r, tx, "money.leak_closed", id.String(), map[string]any{"status": req.Status, "recovered_kobo": req.RecoveredKobo, "explained": req.Explain != nil}); err != nil {
			return err
		}
		if req.Explain == nil {
			return nil
		}
		if l.Kind != "unmatched" || l.EntryID == nil {
			return fmt.Errorf("%w: only a leak about money in can say what the money was", errBadRequest)
		}
		e, err := matching.ExplainTx(r.Context(), tx, p.TenantID, *l.EntryID, req.Explain.Explain, p.Actor(), time.Now())
		if err != nil {
			return err
		}
		x = &e
		return auditExplained(r, tx, e)
	})
	if explainRefused(w, err) {
		return
	}
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	if x == nil {
		writeJSON(w, http.StatusOK, l)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		leaks.Leak
		Explanation *matching.Explanation `json:"explanation"`
	}{l, x})
}

func (s *Server) listFeeRates(w http.ResponseWriter, r *http.Request) {
	var list []leaks.FeeRate
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		list, err = leaks.FeeRates(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"fee_rates": list})
}

func (s *Server) putFeeRate(w http.ResponseWriter, r *http.Request) {
	var req leaks.FeeRate
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := leaks.SetFeeRate(r.Context(), tx, principalFrom(r.Context()).TenantID, req); err != nil {
			return leakErr(err)
		}
		return auditTx(r, tx, "money.fee_rate", req.Channel, map[string]any{"percent_bp": req.PercentBP, "flat_kobo": req.FlatKobo, "cap_kobo": req.CapKobo})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, req)
}

// deleteFeeRate serves DELETE /v1/money/fee-rates?channel=: the fee agreed
// with a connection is no longer checked. Audited.
func (s *Server) deleteFeeRate(w http.ResponseWriter, r *http.Request) {
	channel := r.URL.Query().Get("channel")
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := leaks.RemoveFeeRate(r.Context(), tx, principalFrom(r.Context()).TenantID, channel); err != nil {
			return leakErr(err)
		}
		return auditTx(r, tx, "money.fee_rate_removed", channel, nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getStatementFormat(w http.ResponseWriter, r *http.Request) {
	channel := r.URL.Query().Get("channel")
	var cols moneylog.StatementFormat
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		cols, err = moneylog.StatementColumns(r.Context(), tx, principalFrom(r.Context()).TenantID, channel)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"channel": channel, "columns": cols})
}

// uploadStatement serves POST /v1/money/statements: {channel, csv,
// columns?}. Without columns, the channel's last ones (or the common
// format's) are used. A file Taskiem cannot read whole adds nothing and
// answers 422 with what is wrong.
func (s *Server) uploadStatement(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Channel string                    `json:"channel"`
		CSV     string                    `json:"csv"`
		Columns *moneylog.StatementFormat `json:"columns"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, moneylog.MaxStatementBytes+64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		s.fail(w, r, errors.Join(errBadRequest, err))
		return
	}
	p := principalFrom(r.Context())
	cols := moneylog.CommonColumns
	if req.Columns != nil {
		cols = *req.Columns
	} else if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		cols, err = moneylog.StatementColumns(r.Context(), tx, p.TenantID, req.Channel)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	lines, err := moneylog.ParseStatement(strings.NewReader(req.CSV), cols)
	var se *moneylog.StatementError
	if errors.As(err, &se) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": se.Message, "code": "statement_unreadable", "missing": se.Missing, "problems": se.Problems})
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if ahead := moneylog.Ahead(lines, time.Now()); len(ahead) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "some lines are dated after today; nothing was added", "code": "statement_unreadable", "problems": ahead})
		return
	}
	got, err := s.moneyLog().ImportStatement(r.Context(), p.TenantID, req.Channel, p.Actor(), cols, lines)
	if err != nil {
		s.fail(w, r, leakErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"channel": req.Channel, "added": got.Added, "skipped": got.Skipped, "paired": got.Paired,
		"waiting": got.Waiting, "columns": cols, "upload_id": got.UploadID, "in_lines": got.InLines, "out_lines": got.OutLines, "in_kobo": got.InKobo, "out_kobo": got.OutKobo,
		"also_in": got.AlsoIn, "also_lines": got.AlsoLines})
}

// listStatements serves GET /v1/money/statements: the statements uploaded
// last, with how many of their lines were taken out since.
func (s *Server) listStatements(w http.ResponseWriter, r *http.Request) {
	var list []moneylog.Upload
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		list, err = moneylog.Uploads(r.Context(), tx, principalFrom(r.Context()).TenantID, 20)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"statements": list})
}

// removeStatement serves POST /v1/money/statements/{id}/remove: a statement
// uploaded by mistake (the wrong file, or read the wrong way round) is
// taken out, all its lines but those that count for something. Uploading
// the same days again adds them again. Audited.
func (s *Server) removeStatement(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	var out, kept int
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, kept, err = s.moneyLog().UndoUploadTx(r.Context(), tx, p.TenantID, id, p.Actor(), unsayMoney(r.Context(), tx, p)); err != nil {
			return err
		}
		if out+kept == 0 {
			return pgx.ErrNoRows
		}
		return auditTx(r, tx, "money.statement_removed", id.String(), map[string]any{"taken_out": out, "kept": kept})
	}); err != nil {
		s.fail(w, r, removeErr(err))
		return
	}
	s.diaryChange(r.Context(), p, fmt.Sprintf("Took out an uploaded statement: %d lines", out))
	writeJSON(w, http.StatusOK, map[string]any{"taken_out": out, "kept": kept})
}

// removeMoney serves POST /v1/money/entries/{id}/remove: cash or an expense
// a person wrote down, or a line of a statement they uploaded, that was a
// mistake. It stays in the log as reversed and counts in no figure; what
// was said it was is undone first. 409 for money the bank reported, or
// that counts for something. An expense that paid a supplier's order takes
// that whole payment out, and the order owes it again. Audited.
func (s *Server) removeMoney(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	var amount int64
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `SELECT COALESCE(amount_kobo, 0) FROM money_entries WHERE tenant_id = $1 AND id = $2`, p.TenantID, id).Scan(&amount); err != nil {
			return err
		}
		// A payment of a supplier's order goes whole, and the order owes
		// it again.
		paid, err := s.removeSupplierPayment(r.Context(), tx, p.TenantID, id, p.Actor())
		if err != nil {
			return err
		}
		if !paid {
			if err := s.moneyLog().RemoveTx(r.Context(), tx, p.TenantID, id, p.Actor(), unsayMoney(r.Context(), tx, p)); err != nil {
				return err
			}
		}
		return auditTx(r, tx, "money.entry_removed", id.String(), map[string]any{"amount_kobo": amount})
	}); err != nil {
		s.fail(w, r, removeErr(err))
		return
	}
	s.diaryChange(r.Context(), p, "Took "+naira(amount)+" out of the money log: added by mistake")
	writeJSON(w, http.StatusOK, map[string]any{"entry_id": id, "removed": true})
}

// labelMoney serves PUT /v1/money/entries/{id}/label {label} or
// {label_id}: what an expense was for, given or changed afterwards. The log
// keeps what was written before. 409 for money that is not an expense, or
// that no longer counts. Audited.
func (s *Server) labelMoney(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req struct {
		LabelID *uuid.UUID `json:"label_id"`
		Label   string     `json:"label"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var l *spend.Label
	if err := s.tx(r, func(tx pgx.Tx) error {
		if l, err = expenseLabel(r, tx, "expense", req.LabelID, req.Label); err != nil {
			return err
		}
		if l == nil {
			return fmt.Errorf("%w: say the label", errBadRequest)
		}
		if err := s.moneyLog().LabelTx(r.Context(), tx, p.TenantID, id, l.ID, l.Name, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "money.labelled", id.String(), map[string]any{"label_id": l.ID})
	}); err != nil {
		s.fail(w, r, removeErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entry_id": id, "label_id": l.ID, "label": l.Name})
}

// askAgain serves POST /v1/money/entries/{id}/ask-again: a statement line
// was said to be this money, or this line to be money of its own, and that
// was wrong. The line waits again under GET /v1/money/statement-waiting.
// 409 for any other money. Audited.
func (s *Server) askAgain(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		// The money a line confirms is the one it was said to be.
		if err := tx.QueryRow(r.Context(), `SELECT COALESCE(corrects, id) FROM money_entries WHERE tenant_id = $1 AND id = $2`, p.TenantID, id).Scan(&id); err != nil {
			return err
		}
		if err := s.moneyLog().AskAgainTx(r.Context(), tx, p.TenantID, id, p.Actor(), unsayMoney(r.Context(), tx, p)); err != nil {
			return err
		}
		return auditTx(r, tx, "money.statement_line_asked_again", id.String(), nil)
	}); err != nil {
		s.fail(w, r, removeErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entry_id": id, "waiting": true})
}

// unsayMoney undoes what someone said money was, before it is taken out.
func unsayMoney(ctx context.Context, tx pgx.Tx, p *Principal) func(uuid.UUID) error {
	return func(entry uuid.UUID) error {
		return matching.UndoExplanationsTx(ctx, tx, p.TenantID, entry, p.Actor(), time.Now())
	}
}

func removeErr(err error) error {
	if errors.Is(err, moneylog.ErrNotUndoable) {
		return fmt.Errorf("%w: %s", errConflict, strings.TrimPrefix(err.Error(), moneylog.ErrNotUndoable.Error()+": "))
	}
	return err
}

// listStatementWaiting serves GET /v1/money/statement-waiting: statement
// lines that wait for a person to say whether each is a transfer entered
// by hand (moneylog pairing).
func (s *Server) listStatementWaiting(w http.ResponseWriter, r *http.Request) {
	var list []moneylog.Waiting
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		list, err = moneylog.WaitingLines(r.Context(), tx, principalFrom(r.Context()).TenantID, 100)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"lines": list})
}

// decideStatementLine serves POST /v1/money/statement-waiting/{id}:
// {"decision": "same", "entry_id": …} records the line as the bank's
// confirmation of that transfer; {"decision": "different"} as money of
// its own.
func (s *Server) decideStatementLine(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req struct {
		Decision string    `json:"decision"`
		EntryID  uuid.UUID `json:"entry_id"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Decision != "same" && req.Decision != "different" {
		s.fail(w, r, fmt.Errorf("%w: decision is same or different", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	entry, err := s.moneyLog().Decide(r.Context(), p.TenantID, id, req.Decision == "same", req.EntryID, p.Actor())
	if errors.Is(err, moneylog.ErrNoWaiting) {
		err = pgx.ErrNoRows
	}
	if err != nil {
		s.fail(w, r, leakErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "decision": req.Decision, "entry_id": entry})
}

// enterMoney serves POST /v1/money/entries: cash or an expense, once per
// Idempotency-Key. An expense takes a label by name (label: found or
// made, without case) or by id (label_id); its category is then the
// label's name.
func (s *Server) enterMoney(w http.ResponseWriter, r *http.Request) {
	var req struct {
		moneylog.Entered
		OccurredAt string `json:"occurred_at"`
		Label      string `json:"label"`
		// Explain: what cash in was, when it is not for an invoice or an
		// order. Without it the cash waits in To match.
		Explain *matching.Explain `json:"explain"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.OccurredAt != "" {
		t, err := time.Parse(time.RFC3339, req.OccurredAt)
		if err != nil {
			if t, err = time.Parse("2006-01-02", req.OccurredAt); err != nil {
				s.fail(w, r, fmt.Errorf("%w: occurred_at is a date (2026-10-23) or a time (RFC 3339)", errBadRequest))
				return
			}
		}
		req.When = t
	}
	p := principalFrom(r.Context())
	req.Key = r.Header.Get("Idempotency-Key")
	var id uuid.UUID
	var fresh bool
	err := s.tx(r, func(tx pgx.Tx) error {
		if req.Explain != nil && (req.Kind != "cash" || req.Direction != "in") {
			return fmt.Errorf("%w: only cash in says what it was", errBadRequest)
		}
		// A category is a label of that name.
		if req.Kind == "expense" && req.LabelID == nil && strings.TrimSpace(req.Label) == "" {
			req.Label = req.Category
		}
		l, err := expenseLabel(r, tx, req.Kind, req.LabelID, req.Label)
		if err != nil {
			return err
		}
		req.LabelID = nil
		if l != nil {
			req.LabelID, req.Category = &l.ID, l.Name
		}
		id, fresh, err = s.moneyLog().EnterTx(r.Context(), tx, p.TenantID, p.Actor(), req.Entered)
		if err != nil || !fresh {
			return err
		}
		if err := auditTx(r, tx, "money.entry_added", id.String(), map[string]any{"kind": req.Kind, "direction": req.Direction, "amount_kobo": req.AmountKobo}); err != nil {
			return err
		}
		if req.Explain == nil {
			return nil
		}
		x, err := matching.ExplainTx(r.Context(), tx, p.TenantID, id, *req.Explain, p.Actor(), time.Now())
		if err != nil {
			return invoiceErr(err)
		}
		return auditExplained(r, tx, x)
	})
	if explainRefused(w, err) {
		return
	}
	if err != nil {
		s.fail(w, r, leakErr(err))
		return
	}
	status := http.StatusCreated
	if !fresh {
		status = http.StatusOK
	} else {
		what := "an expense of " + naira(req.AmountKobo)
		if req.Kind == "cash" {
			what = naira(req.AmountKobo) + " cash " + req.Direction
		}
		s.diaryChange(r.Context(), p, "Added "+what+" to the money log")
	}
	writeJSON(w, status, map[string]any{"entry_id": id, "created": fresh})
}
