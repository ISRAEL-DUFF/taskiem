package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// A person pays an order by transfer from its card in their chat with the
// business, as an invoice's (customer_invoice_transfer.go): an account
// number for what is due on the order, issued by the business's provider,
// shown only to the person whose order it is, one at a time; the card
// stays in the chat instead of a web page (docs/spec/invoices-and-money-log.md
// §6.7). GET and POST /v1/me/chats/{id}/orders/{ref}/transfer.

// customerOrderTx is the person's own order at the business of chat c, read
// in the business's scope (entered): made by them in the app, or theirs
// by their phone now; refused as not found otherwise.
func (s *Server) customerOrderTx(ctx context.Context, tx pgx.Tx, c personChat, person uuid.UUID, ref string) (storefront.Order, error) {
	if s.Orders == nil || ref == "" {
		return storefront.Order{}, errDoorNone
	}
	ord, err := s.Orders.GetOrder(ctx, tx, c.Business, ref)
	if errors.Is(err, storefront.ErrNoOrder) {
		return storefront.Order{}, errDoorNone
	}
	if err != nil {
		return storefront.Order{}, err
	}
	if ord.PersonID != nil && *ord.PersonID == person {
		return ord, nil
	}
	subject, err := s.appOwnSubjectTx(ctx, tx, c.Business, &person)
	if err != nil {
		return storefront.Order{}, err
	}
	if subject == "" || ord.CustomerID() != subject {
		return storefront.Order{}, errDoorNone
	}
	return ord, nil
}

// orderTransferOf is the order's newest account number, in its state
// (customerTransfer's, with closed: the order was paid another way, so
// the number is not to be paid into).
func orderTransferOf(ctx context.Context, tx pgx.Tx, ord storefront.Order) (customerTransfer, error) {
	due := ord.BalanceKobo()
	out := customerTransfer{Order: ord.Reference, Reference: ord.Reference, DueKobo: due, State: "none", PaidAt: ord.PaidAt}
	all, err := invoicing.OrderAccounts(ctx, tx, ord.ID)
	if err != nil {
		return out, err
	}
	for _, a := range all {
		if a.Kind != "transfer" || a.AccountNumber == "" {
			continue
		}
		out.BankName, out.AccountNumber, out.AccountName, out.AmountKobo, out.ExpiresAt = a.BankName, a.AccountNumber, a.AccountName, a.AmountKobo, a.ExpiresAt
		out.State = accountState(a, due == 0 && ord.PaidAt != nil, time.Now())
		out.closedBy(a)
		return out, nil
	}
	if ord.PaidAt != nil && due == 0 {
		out.State = "paid"
	}
	return out, nil
}

// accountState is an account number's state: paid (the thing is paid in
// full, by it or otherwise, and the number was not closed), closed (paid
// another way while it was open), part, open or expired.
func accountState(a invoicing.Account, paidInFull bool, now time.Time) string {
	switch {
	case a.ClosedAt != nil && a.Status != "paid":
		return "closed"
	case paidInFull:
		return "paid"
	case a.Status == "paid":
		return "part"
	case a.Open(now):
		return "open"
	}
	return "expired"
}

// orderPayable says whether an order takes a payment from its chat now:
// something due, in a state that takes money, and not invoiced (inv: its
// invoice, orderInvoiceTx; it is paid through that instead), nor shared
// (each pays their own share, from the basket).
func orderPayable(ord storefront.Order, inv *orderInvoice) bool {
	if ord.BalanceKobo() < 100 || inv != nil || ord.PaidInShares {
		return false
	}
	return ord.Matchable() || ord.PayableNow()
}

// invoicedSQL finds the invoice an order (o, a storefront_orders row) is
// paid through: one sent (or recorded as owed) and not voided, made from
// it (customer_invoices.order_id) or a linked order's
// (link_orders.invoice_id).
const invoicedSQL = `SELECT i.id::text, i.number, i.status FROM customer_invoices i
	WHERE i.tenant_id = o.tenant_id AND i.voided_at IS NULL AND i.status NOT IN ('draft', 'void')
	  AND (i.order_id = o.id OR i.id = (SELECT lo.invoice_id FROM link_orders lo WHERE lo.tenant_id = o.tenant_id AND lo.order_id = o.id))
	ORDER BY i.created_at DESC LIMIT 1`

// orderInvoiceTx is the invoice order is paid through (invoicedSQL), in
// the business's scope; nil when it is paid on its own.
func orderInvoiceTx(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) (*orderInvoice, error) {
	var v orderInvoice
	err := tx.QueryRow(ctx, `SELECT x.* FROM storefront_orders o, LATERAL (`+invoicedSQL+`) x WHERE o.tenant_id = $1 AND o.id = $2`, tenant, order).
		Scan(&v.ID, &v.Number, &v.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// errOrderInvoiced refuses paying an invoiced order on its own.
func errOrderInvoiced(inv *orderInvoice) error {
	return customerSendErr{http.StatusConflict, "This order was invoiced as " + inv.Number + ": pay the invoice instead."}
}

// getOrderTransfer is GET /v1/me/chats/{id}/orders/{ref}/transfer.
func (s *Server) getOrderTransfer(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var out customerTransfer
	key := ""
	var business uuid.UUID
	err = s.doorOnce(r.Context(), person, chi.URLParam(r, "id"), "customer.pay", map[string]any{"order": chi.URLParam(r, "ref")}, func(tx pgx.Tx, c personChat) error {
		ord, err := s.customerOrderTx(r.Context(), tx, c, person, chi.URLParam(r, "ref"))
		if err != nil {
			return err
		}
		business = c.Business
		if out, err = orderTransferOf(r.Context(), tx, ord); err != nil {
			return err
		}
		if out.InvoicedAs, err = orderInvoiceTx(r.Context(), tx, c.Business, ord.ID); err != nil {
			return err
		}
		if orderPayable(ord, out.InvoicedAs) {
			key = youOrderKey(c.Business, ord.Reference, ord.BalanceKobo())
		}
		return nil
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	out.Longer = s.transferLonger(r.Context(), business, "")
	out.PayFromWallet = s.youPaysOffer(r.Context(), person, []string{key})[0]
	writeJSON(w, http.StatusOK, out)
}

// askOrderTransfer is POST /v1/me/chats/{id}/orders/{ref}/transfer
// {longer?}: an account number for what is due on the order: the open one
// again, or a new one once it has expired.
func (s *Server) askOrderTransfer(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var in struct {
		Longer bool `json:"longer"`
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if s.Invoices == nil {
		s.personFail(w, r, customerSendErr{http.StatusConflict, "They can't give an account number just now."})
		return
	}
	if !s.limiter("customer-transfer:"+person.String(), time.Minute/6, 6).Allow() {
		s.personFail(w, r, customerSendErr{http.StatusTooManyRequests, "You asked for numbers very fast. Wait a moment."})
		return
	}
	ctx := r.Context()
	var business uuid.UUID
	var ord storefront.Order
	err = s.doorOnce(ctx, person, chi.URLParam(r, "id"), "customer.pay", map[string]any{"order": chi.URLParam(r, "ref")}, func(tx pgx.Tx, c personChat) error {
		var err error
		business = c.Business
		if ord, err = s.customerOrderTx(ctx, tx, c, person, chi.URLParam(r, "ref")); err != nil {
			return err
		}
		inv, err := orderInvoiceTx(ctx, tx, c.Business, ord.ID)
		if err != nil {
			return err
		}
		if inv != nil {
			return errOrderInvoiced(inv)
		}
		if ord.PaidInShares {
			return customerSendErr{http.StatusConflict, payHowShares}
		}
		if !orderPayable(ord, nil) {
			return customerSendErr{http.StatusConflict, "Nothing is left to pay on this order."}
		}
		return nil
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	minutes := 60
	if in.Longer {
		minutes = invoicing.LongestMinutes
	}
	payer := map[string]any{"name": ord.Customer.Name}
	if ord.Customer.Phone != "" {
		payer["phone"] = ord.Customer.Phone
	}
	if ord.Customer.Email != "" {
		payer["email"] = ord.Customer.Email
	}
	_, err = s.Invoices.IssueForOrder(ctx, business, ord.ID, invoicing.OrderTransfer{AmountKobo: ord.BalanceKobo(), Description: "Order " + ord.Reference, Payer: payer, Minutes: minutes})
	switch {
	case errors.Is(err, invoicing.ErrLimit):
		s.personFail(w, r, customerSendErr{http.StatusTooManyRequests, "Too many numbers asked for this order. Try again in an hour."})
		return
	case errors.Is(err, invoicing.ErrNoRail):
		// The business is told once, as for an invoice.
		s.Invoices.NoteOrderUnavailable(ctx, business, ord.ID, "transfer", err)
		s.personFail(w, r, customerSendErr{http.StatusConflict, "They can't give an account number just now: pay from your wallet, or ask them how to pay."})
		return
	case errors.Is(err, invoicing.ErrState), errors.Is(err, invoicing.ErrInvalid):
		s.personFail(w, r, customerSendErr{http.StatusConflict, "Nothing is left to pay on this order."})
		return
	case err != nil:
		s.Logger.Warn("customer: an order's account number", "tenant", business, "order", ord.Reference, "err", err)
		s.personFail(w, r, customerSendErr{http.StatusBadGateway, "Their bank did not give a number just now. Try again."})
		return
	}
	var out customerTransfer
	key := ""
	err = s.doorOnce(ctx, person, chi.URLParam(r, "id"), "customer.pay", map[string]any{"order": ord.Reference}, func(tx pgx.Tx, c personChat) error {
		o, err := s.customerOrderTx(ctx, tx, c, person, ord.Reference)
		if err != nil {
			return err
		}
		if out, err = orderTransferOf(ctx, tx, o); err != nil {
			return err
		}
		if out.InvoicedAs, err = orderInvoiceTx(ctx, tx, c.Business, o.ID); err != nil {
			return err
		}
		if orderPayable(o, out.InvoicedAs) {
			key = youOrderKey(c.Business, o.Reference, o.BalanceKobo())
		}
		return nil
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	out.Longer = s.transferLonger(ctx, business, "")
	out.PayFromWallet = s.youPaysOffer(ctx, person, []string{key})[0]
	writeJSON(w, http.StatusOK, out)
}
