package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/stock"
)

// undoSale serves POST /v1/stock/sales/{id}/undo (table.edit; a sale on
// credit invoice.manage too): a sale recorded by mistake, however it was
// recorded. Its items go back into stock, its cash comes out of the money
// log, and a debt made for it is voided; the sale stays, marked undone, in
// no figure. 409 says in words why one cannot be. Audited.
func (s *Server) undoSale(w http.ResponseWriter, r *http.Request) {
	if !s.Stock.Ready() {
		writeErr(w, http.StatusServiceUnavailable, "stock is not available on this platform")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "no such sale")
		return
	}
	p := principalFrom(r.Context())
	var x stock.CounterSale
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = stock.GetSaleTx(r.Context(), tx, p.TenantID, id); err != nil {
			return err
		}
		if x.InvoiceID != nil && !p.Can(PermInvoiceManage) {
			return fmt.Errorf("%w: this sale is on credit, so undoing it takes a debt off the book: ask an owner or an admin", errForbidden)
		}
		if why, err := s.saleKeptBy(r.Context(), tx, p.TenantID, x); err != nil {
			return err
		} else if why != "" {
			return fmt.Errorf("%w: %s", errConflict, why)
		}
		if err := voiceUndoErr(s.voiceUndoTx(r.Context(), tx, p.TenantID, "sale", id, p.Actor(), "Undone: recorded by mistake")); err != nil {
			return err
		}
		// Said by voice: its command reads undone too.
		if _, err := tx.Exec(r.Context(), `UPDATE voice_commands SET state = 'undone', sorted_by = $3, sorted_at = now(), updated_at = now()
			WHERE tenant_id = $1 AND made_kind = 'sale' AND made_id = $2 AND state = ANY ($4)`, p.TenantID, id, p.UserID, voiceUndoStates); err != nil {
			return err
		}
		if x, err = stock.GetSaleTx(r.Context(), tx, p.TenantID, id); err != nil {
			return err
		}
		return auditTx(r, tx, "stock.sale_undone", x.Reference, map[string]any{"sale_id": id, "amount_kobo": x.AmountKobo, "paid_how": x.PaidHow})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "no such sale")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.diaryChange(r.Context(), p, "Undid sale "+x.Reference+": "+naira(x.AmountKobo)+" of "+stock.SaleWords(x.Lines))
	writeJSON(w, http.StatusOK, map[string]any{"sale": x})
}

// saleKeptBy says in words why a sale cannot be undone, and what to do
// instead; "" when it can.
func (s *Server) saleKeptBy(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x stock.CounterSale) (string, error) {
	switch {
	case x.UndoneAt != nil:
		return "this sale was undone already", nil
	case x.Status == "matched":
		return "its money has come in and is matched to it. In Money, Transactions, open that money and undo the match first", nil
	case x.Status == stock.Explained:
		return "it came from money you said was a sale. In Money, Transactions, open that money and undo what it was said to be", nil
	}
	item, err := stock.CountedSinceTx(ctx, tx, tenant, x.ID)
	if err != nil {
		return "", err
	}
	if item != "" {
		return item + " was counted after this sale, so putting it back would make the count wrong. Correct the money or the count instead", nil
	}
	if can, err := s.voiceCanUndoTx(ctx, tx, tenant, "sale", x.ID); err != nil || can {
		return "", err
	}
	if x.InvoiceID != nil {
		return "the debt for it was paid or changed since. Undo that payment first, under Customers", nil
	}
	return "its money was changed since. Look at it in Money, Transactions", nil
}

// purchasePaid is the payment of a supplier's order an expense is part of,
// as Transactions shows it; nil when it paid no order, or was taken out.
type purchasePaid struct {
	Reference  string `json:"reference"`
	Supplier   string `json:"supplier"`
	AmountKobo int64  `json:"amount_kobo"`
}

// removeSupplierPayment takes out, in tx, the payment of a supplier's order
// an expense is part of: false when it paid none.
func (s *Server) removeSupplierPayment(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, by string) (bool, error) {
	_, _, err := stock.UndoPaymentTx(ctx, tx, tenant, entry, by, s.moneyLog())
	if errors.Is(err, stock.ErrNoPurchase) {
		return false, nil
	}
	return err == nil, err
}

// supplierPaymentOf reads purchasePaid for an expense.
func supplierPaymentOf(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (*purchasePaid, error) {
	x, kobo, err := stock.PaymentOfTx(ctx, tx, tenant, entry)
	if errors.Is(err, stock.ErrNoPurchase) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if stands, err := moneylog.StandsAsEntered(ctx, tx, tenant, entry); err != nil || !stands {
		return nil, err
	}
	return &purchasePaid{Reference: x.Reference, Supplier: x.Supplier, AmountKobo: kobo}, nil
}
