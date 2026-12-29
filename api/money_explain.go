package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/matching"
)

// Money in that is not for an invoice (docs/spec/
// money-in-not-for-an-invoice.md, phase 1): the reasons, saying what
// money in was, undoing it, and money to send back, sent back. Anyone who
// may match money (invoice.manage) explains one payment; standing rules
// for a payer are an owner's, and come with recognition (phase 4).

func (s *Server) moneyExplainRoutes(r chi.Router) {
	read, manage := s.need(PermInvoiceRead), s.need(PermInvoiceManage)
	r.With(read).Get("/money/reasons", s.listMoneyReasons)
	r.With(manage, s.tenantWide).Post("/money/entries/{id}/explain", s.explainMoney)
	r.With(manage, s.tenantWide).Post("/money/explanations/{id}/undo", s.undoMoneyExplanation)
	r.With(manage, s.tenantWide).Post("/money/explanations/{id}/sent-back", s.sentBackMoney)
	// Record it as a sale (money_sale.go): explaining, and recording a sale.
	r.With(manage, s.need(PermTableEdit), s.tenantWide).Post("/money/entries/{id}/sale", s.saleFromMoney)
	r.With(manage, s.tenantWide).Post("/money/sales/{id}/undo", s.undoSaleMatch)
	// Recognised on their own (money_recognise.go, phase 4).
	s.moneyRecogniseRoutes(r)
	// Payouts of sales counted twice, and terminals (money_settlements.go).
	s.moneySettlementRoutes(r)
}

// explainRefused answers an explanation refused with its code (409), or
// says false for other errors.
func explainRefused(w http.ResponseWriter, err error) bool {
	var ref *matching.Refusal
	if !errors.As(err, &ref) {
		return false
	}
	writeJSON(w, http.StatusConflict, map[string]string{"error": ref.Message, "code": ref.Code})
	return true
}

// explainBody is what a person says money in was, and, from an owner,
// always: future money from the payer treated the same way (a payer's
// rule, phase 4).
type explainBody struct {
	matching.Explain
	Always bool `json:"always"`
}

// explainAlways refuses always to anyone but an owner: standing rules for
// a payer decide future money (Q5).
func explainAlways(w http.ResponseWriter, r *http.Request, always bool) bool {
	if always && !principalFrom(r.Context()).HasRole("owner") {
		writeErr(w, http.StatusForbidden, "Only an owner can say to always treat a payer's money this way.")
		return false
	}
	return true
}

// listMoneyReasons serves GET /v1/money/reasons: the reasons and Other,
// each with its words and journal account (a payout of our sales only
// where the log has sales it could be of), and the business's own
// words for Other, most used first. ?entry= asks for one payment: a payout
// of our sales only when there are sales that payment could be of, and
// payer, whether Taskiem knows who paid (so Always can be said of them).
func (s *Server) listMoneyReasons(w http.ResponseWriter, r *http.Request) {
	var words []matching.Words
	var reasons []matching.Reason
	var entry uuid.UUID
	if q := r.URL.Query().Get("entry"); q != "" {
		var err error
		if entry, err = uuid.Parse(q); err != nil {
			s.fail(w, r, pgx.ErrNoRows)
			return
		}
	}
	out := map[string]any{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		tenant := principalFrom(r.Context()).TenantID
		if entry == uuid.Nil {
			reasons, err = matching.ReasonsFor(r.Context(), tx, tenant)
		} else if reasons, err = matching.ReasonsOf(r.Context(), tx, tenant, entry); err == nil {
			out["payer"], err = s.matcher().PayerKnown(r.Context(), tx, tenant, entry)
		}
		if err != nil {
			return err
		}
		words, err = matching.QuickWords(r.Context(), tx, principalFrom(r.Context()).TenantID, 20)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	out["reasons"], out["words"] = reasons, words
	writeJSON(w, http.StatusOK, out)
}

// explainMoney serves POST /v1/money/entries/{id}/explain: what is left of
// the payment (or amount_kobo of it) was not for an invoice. Audited
// (money.explain).
func (s *Server) explainMoney(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req explainBody
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if !explainAlways(w, r, req.Always) {
		return
	}
	p := principalFrom(r.Context())
	var x matching.Explanation
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = matching.ExplainTx(r.Context(), tx, p.TenantID, id, req.Explain, p.Actor(), time.Now()); err != nil {
			return err
		}
		if err := auditExplained(r, tx, x); err != nil || !req.Always {
			return err
		}
		// Always: a rule for the payer, in the same transaction (refused
		// with no_payer, nothing is explained), of what was recorded: Other
		// in words like "POS settlement" may be a payout of sales.
		rule, err := s.matcher().MakeRuleTx(r.Context(), tx, p.TenantID, id, matching.Explain{Reason: x.Reason, Words: x.Words, Note: x.Note}, p.Actor(), time.Now())
		if err != nil {
			return err
		}
		x.Rule = &rule
		return auditTx(r, tx, "money.in_rule", rule.ID.String(), map[string]any{"action": "made", "reason": rule.Reason, "by": rule.By, "entry": id.String()})
	})
	if explainRefused(w, err) {
		return
	}
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	s.diaryChange(r.Context(), p, "Said a payment was not for an invoice: "+x.WhatItWas)
	if x.Rule != nil {
		maskRule(x.Rule)
	}
	writeJSON(w, http.StatusOK, x)
}

// auditExplained records an explanation in the audit log: the reason and
// amount, never the words or note (they may name someone).
func auditExplained(r *http.Request, tx pgx.Tx, x matching.Explanation) error {
	return auditTx(r, tx, "money.explain", x.ID.String(), map[string]any{"entry": x.EntryID.String(), "reason": x.Reason, "amount_kobo": x.AmountKobo, "how": "person"})
}

// undoMoneyExplanation serves POST /v1/money/explanations/{id}/undo: the
// money is back in To match as it was. Audited (money.explain.undo).
func (s *Server) undoMoneyExplanation(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	var x matching.Explanation
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = matching.UndoExplanationTx(r.Context(), tx, p.TenantID, id, p.Actor(), time.Now()); err != nil {
			return err
		}
		detail := map[string]any{"entry": x.EntryID.String(), "reason": x.Reason, "amount_kobo": x.AmountKobo}
		if x.Sale != nil {
			detail["sale_id"] = x.Sale.ID.String()
		}
		return auditTx(r, tx, "money.explain.undo", x.ID.String(), detail)
	})
	if explainRefused(w, err) {
		return
	}
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	writeJSON(w, http.StatusOK, x)
}

// sentBackMoney serves POST /v1/money/explanations/{id}/sent-back
// {"payout": entry id} or {"note": "sent from my bank"}: money that was
// not ours was sent back. Audited (money.explain.sent_back).
func (s *Server) sentBackMoney(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req struct {
		Payout *uuid.UUID `json:"payout"`
		Note   string     `json:"note"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x matching.Explanation
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = matching.SentBackTx(r.Context(), tx, p.TenantID, id, req.Payout, req.Note, p.Actor(), time.Now()); err != nil {
			return err
		}
		detail := map[string]any{"entry": x.EntryID.String(), "amount_kobo": x.AmountKobo}
		if req.Payout != nil {
			detail["payout"] = req.Payout.String()
		}
		return auditTx(r, tx, "money.explain.sent_back", x.ID.String(), detail)
	})
	if explainRefused(w, err) {
		return
	}
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	writeJSON(w, http.StatusOK, x)
}
