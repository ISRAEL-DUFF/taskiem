package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/stock"
)

// Record it as a sale (docs/spec/money-in-not-for-an-invoice.md Q9; "As
// built: phase 2 leftovers (server)"): where the business keeps stock,
// money in that was a sale with no invoice is recorded as the sale it
// was, so the stock goes down, counted once as an explanation of reason
// sale that names the sale; undoing the explanation
// (POST /v1/money/explanations/{id}/undo) undoes the sale and gives the
// stock back. Or the sale recorded that day and waiting for money of this
// amount (To match's offered_sale) is matched to it; undone, it waits
// again (POST /v1/money/sales/{id}/undo).

// saleFromMoneyBody is POST /v1/money/entries/{id}/sale's body: the items
// sold (lines; amount_kobo, else their prices; a note), or sale_id, a
// sale waiting for its money to match to this money whole.
type saleFromMoneyBody struct {
	Lines      []saleItem `json:"lines"`
	AmountKobo *int64     `json:"amount_kobo"`
	Note       string     `json:"note"`
	SaleID     *uuid.UUID `json:"sale_id"`
}

// stockKept answers whether the business keeps stock on Taskiem (the
// Stock area on, and stock kept here), refusing with 409 stock_off when
// not.
func (s *Server) stockKept(w http.ResponseWriter, r *http.Request) bool {
	if !s.Stock.Ready() {
		writeErr(w, http.StatusServiceUnavailable, "stock is not available on this platform")
		return false
	}
	var on bool
	if err := s.tx(r, func(tx pgx.Tx) (err error) {
		on, err = areas.Enabled(r.Context(), tx, principalFrom(r.Context()).TenantID, areas.Stock)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return false
	}
	if !on {
		writeJSON(w, http.StatusConflict, map[string]any{"code": "stock_off",
			"error": "Stock is not turned on for this business, so a sale cannot be recorded. Say it was a sale with no invoice instead."})
		return false
	}
	return true
}

// saleFromMoney serves POST /v1/money/entries/{id}/sale (invoice.manage
// and table.edit). With lines and an Idempotency-Key: the money (what is
// left of it, or amount_kobo of it) was a sale with no invoice, recorded
// as that sale; 201 {explanation, sale}, the same key again 200 with the
// same. With sale_id: that sale, waiting for its money, is matched to
// this money; 200 {sale}. Refused 409 with a code: explaining's
// (nothing_left, reversed, not_settled, customer_credit, not_money_in,
// too_much), stock_off, key_used, sale_not_waiting, not_free. Audited
// (money.explain with the sale, stock.sale; stock.sale_matched).
func (s *Server) saleFromMoney(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	entry, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in saleFromMoneyBody
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if (in.SaleID == nil) == (len(in.Lines) == 0) {
		s.fail(w, r, fmt.Errorf("%w: say what was sold (lines), or name the sale this money paid (sale_id)", errBadRequest))
		return
	}
	if !s.stockKept(w, r) {
		return
	}
	p := principalFrom(r.Context())
	if in.SaleID != nil {
		s.takeWaitingSale(w, r, entry, *in.SaleID)
		return
	}
	key, err := requiredKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	_, items, err := s.stockItems(r.Context(), p.TenantID)
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	lines, err := saleLines(items, in.Lines, in.AmountKobo)
	if errors.Is(err, errNoPrice) {
		s.fail(w, r, fmt.Errorf("%w: %s has no price: give the amount", errBadRequest, strings.TrimPrefix(err.Error(), errNoPrice.Error()+": ")))
		return
	}
	if err != nil {
		s.stockFail(w, r, err)
		return
	}
	var x matching.Explanation
	var sale stock.CounterSale
	var replayed bool
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, replayed, err = stock.SaleFromMoneyTx(r.Context(), tx, p.TenantID, entry, stock.SaleIn{Lines: lines, AmountKobo: in.AmountKobo, Key: "money-" + key},
			in.Note, p.Actor(), time.Now())
		if err != nil {
			return err
		}
		if sale, err = stock.GetSaleTx(r.Context(), tx, p.TenantID, x.Sale.ID); err != nil {
			return err
		}
		if replayed {
			return nil
		}
		if err := auditTx(r, tx, "money.explain", x.ID.String(), map[string]any{"entry": x.EntryID.String(), "reason": x.Reason, "amount_kobo": x.AmountKobo,
			"how": "person", "sale_id": sale.ID}); err != nil {
			return err
		}
		return auditTx(r, tx, "stock.sale", sale.Reference, map[string]any{"sale_id": sale.ID, "amount_kobo": sale.AmountKobo, "paid_how": sale.PaidHow,
			"entry": x.EntryID.String()})
	})
	if s.saleFromMoneyRefused(w, r, err) {
		return
	}
	status := http.StatusCreated
	if replayed {
		status = http.StatusOK
	} else {
		s.diaryChange(r.Context(), p, "Recorded a payment as a sale: "+saleWords(sale.Lines, sale.AmountKobo, ""))
	}
	writeJSON(w, status, map[string]any{"explanation": x, "sale": sale})
}

// takeWaitingSale matches a sale waiting for its money to this money
// (offered_sale in To match).
func (s *Server) takeWaitingSale(w http.ResponseWriter, r *http.Request, entry, id uuid.UUID) {
	p := principalFrom(r.Context())
	var sale stock.CounterSale
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if sale, err = stock.TakeWaitingSaleTx(r.Context(), tx, p.TenantID, entry, id); err != nil {
			return err
		}
		return auditTx(r, tx, "stock.sale_matched", sale.Reference, map[string]any{"sale_id": sale.ID, "entry": entry.String(), "amount_kobo": sale.AmountKobo})
	})
	if s.saleFromMoneyRefused(w, r, err) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sale": sale})
}

// undoSaleMatch serves POST /v1/money/sales/{id}/undo (invoice.manage):
// money matched to a counter sale, by itself or by a person, was not that
// sale's. The sale waits for its money again, the money goes back to To
// match, and it is not taken for that sale by itself again; the stock does
// not move, except of a sale recorded by saying what that money was for: it
// is undone with it, and its stock comes back. 409 not_matched when no money is matched to it (undone
// already). Audited (stock.sale_unmatched).
func (s *Server) undoSaleMatch(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	var sale stock.CounterSale
	var entry uuid.UUID
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if sale, entry, err = stock.UnmatchSaleTx(r.Context(), tx, p.TenantID, id, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "stock.sale_unmatched", sale.Reference, map[string]any{"sale_id": sale.ID, "entry": entry.String(), "amount_kobo": sale.AmountKobo})
	})
	if errors.Is(err, stock.ErrNotUndoable) {
		writeJSON(w, http.StatusConflict, map[string]string{"code": "not_matched", "error": "No money is matched to that sale: it was undone already."})
		return
	}
	if s.saleFromMoneyRefused(w, r, err) {
		return
	}
	line := "Took back the money matched to sale " + sale.Reference + ": it waits for its money again"
	if sale.UndoneAt != nil {
		line = "Undid sale " + sale.Reference + ", said of money that was not for it: its stock is back"
	}
	s.diaryChange(r.Context(), p, line)
	writeJSON(w, http.StatusOK, map[string]any{"sale": sale, "entry_id": entry})
}

// saleFromMoneyRefused answers an error of saleFromMoney, reporting
// whether there was one.
func (s *Server) saleFromMoneyRefused(w http.ResponseWriter, r *http.Request, err error) bool {
	code := func(c, msg string) bool {
		writeJSON(w, http.StatusConflict, map[string]string{"code": c, "error": msg})
		return true
	}
	switch {
	case err == nil:
		return false
	case explainRefused(w, err):
		return true
	case errors.Is(err, stock.ErrSaleKeyUsed):
		return code("key_used", "That Idempotency-Key recorded another sale: use a new one for this sale.")
	case errors.Is(err, stock.ErrSaleNotWaiting):
		return code("sale_not_waiting", "That sale is not waiting for its money any more: it was paid or matched already.")
	case errors.Is(err, stock.ErrEntryTaken):
		return code("not_free", "This money is not that sale's: it is not of the sale's amount, or part of it counts for something else already.")
	case errors.Is(err, stock.ErrNoSale):
		s.fail(w, r, pgx.ErrNoRows)
		return true
	case errors.Is(err, stock.ErrSaleInvalid), errors.Is(err, stock.ErrInvalid):
		s.stockFail(w, r, err)
		return true
	}
	s.fail(w, r, invoiceErr(err))
	return true
}
