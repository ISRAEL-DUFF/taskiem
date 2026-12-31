package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/schools"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Matching money to invoices and storefront orders (decision 0045, T5;
// docs/matching.md): the suggestions waiting for a person, confirming or
// rejecting one, and matching a payment by hand. Undoing a match to an
// invoice is undoing the invoice's payment
// (/v1/invoices/{id}/payments/{payment}/undo); undoing one to an order is
// /v1/money/order-payments/{id}/undo.

// matchingRoutes mounts /v1/money inside the authenticated group.
func (s *Server) matchingRoutes(r chi.Router) {
	read, manage := s.need(PermInvoiceRead), s.need(PermInvoiceManage)
	r.With(read).Get("/money/suggestions", s.listSuggestions)
	r.With(read).Get("/money/unmatched", s.listUnmatched)
	r.With(manage, s.tenantWide).Post("/money/suggestions/{id}/confirm", s.confirmSuggestion)
	r.With(manage, s.tenantWide).Post("/money/suggestions/{id}/reject", s.rejectSuggestion)
	r.With(manage, s.tenantWide).Post("/money/entries/{id}/match", s.matchEntry)
	r.With(manage, s.tenantWide).Post("/money/order-payments/{id}/undo", s.undoOrderPayment)
	r.With(manage, s.tenantWide).Delete("/money/payers/{id}", s.forgetPayer)
	r.With(read).Get("/invoices/{id}/customer", s.getInvoiceCustomer)
	r.With(manage, s.tenantWide).Post("/customer-accounts", s.registerCustomerAccount)
	r.With(manage).Get("/customer-accounts/issuers", s.listAccountIssuers)
	r.With(manage, s.tenantWide).Post("/invoices/{id}/customer-accounts", s.giveInvoiceCustomerAccount)
}

// matcher is Server.Matcher, or one made from Invoices and Orders, asking
// in chat about what it suggests (whatsapp_matching.go) unless it already
// has a Suggested hook.
func (s *Server) matcher() *matching.Matcher {
	m := matching.Matcher{Invoices: s.Invoices, PII: s.Store.PII}
	if s.Matcher != nil {
		m = *s.Matcher
	}
	if m.Orders == nil {
		m.Orders = s.Orders
	}
	if m.Suggested == nil {
		m.Suggested = s.MatchSuggested
	}
	// The Taskiem chat's money-in card (chat_money_in_card.go).
	if m.Considered == nil {
		m.Considered = s.MoneyInConsidered
	}
	// Money that went back voids the receipts of the parts it undoes
	// (schools_cash.go).
	return s.schoolMatcher(&m)
}

// revealing reads ?reveal=true: customers' names are masked unless the
// caller holds pii.reveal and asks, which is audited (target names what).
func revealing(w http.ResponseWriter, r *http.Request) (bool, bool) {
	reveal := r.URL.Query().Get("reveal") == "true"
	if reveal && !principalFrom(r.Context()).Can(PermPIIReveal) {
		writeErr(w, http.StatusForbidden, "requires "+PermPIIReveal)
		return false, false
	}
	return reveal, true
}

// maskName leaves a name's first letter, as invoices and orders do.
func maskName(name string) string {
	if r := []rune(name); len(r) > 0 {
		return string(r[0]) + "•••"
	}
	return ""
}

func (s *Server) listSuggestions(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	reveal, ok := revealing(w, r)
	if !ok {
		return
	}
	tenant := principalFrom(r.Context()).TenantID
	var list []matching.Waiting
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if list, err = matching.Open(r.Context(), tx, tenant, 100); err != nil {
			return err
		}
		// Who each is from: the invoice's or order's customer; and, for an
		// invoice, how the payment could be split across its customer's
		// open invoices (the suggested one first) when there is more than
		// one, or it is more than is due.
		m := s.matcher()
		for i := range list {
			switch {
			case list[i].InvoiceID != nil:
				x, err := s.Invoices.Get(r.Context(), tx, tenant, list[i].InvoiceID.String())
				if err != nil {
					return err
				}
				list[i].Customer = x.Customer.Name
				p, err := m.Propose(r.Context(), tx, tenant, list[i].ID, true)
				if err != nil {
					return err
				}
				if len(p.Parts) > 0 {
					list[i].Split = &p
				}
			case list[i].OrderID != nil && s.Orders != nil:
				o, err := s.Orders.GetOrder(r.Context(), tx, tenant, list[i].Number)
				if err != nil && !errors.Is(err, storefront.ErrNoOrder) {
					return err
				}
				list[i].Customer = o.Customer.Name
			}
		}
		if !reveal {
			return nil
		}
		return auditTx(r, tx, "pii.reveal", "money_suggestions", nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if !reveal {
		for i := range list {
			list[i].Customer = maskName(list[i].Customer)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"suggestions": list, "revealed": reveal})
}

// matchBody is the optional body of confirm and match: the payment split
// in parts (each an invoice or an order and its amount; a part towards an
// invoice the payment already counts towards adds to it), what the parts
// do not count left as the customer's credit (credit_rest), or split as
// offered (split: the customer's open invoices oldest first).
type matchBody struct {
	Invoice    string          `json:"invoice"`
	Order      string          `json:"order"`
	Parts      []matching.Part `json:"parts"`
	CreditRest bool            `json:"credit_rest"`
	Split      bool            `json:"split"`
	// Rest is what the rest is, not for an invoice (money_explain.go):
	// said under the payment's lock with the parts.
	Rest *explainBody `json:"rest"`
}

// restOf checks a match's rest: never with credit_rest or split, and
// always is an owner's (explainAlways). ok is false when answered.
func restOf(w http.ResponseWriter, r *http.Request, req matchBody) bool {
	if req.Rest == nil {
		return true
	}
	if req.CreditRest || req.Split {
		writeErr(w, http.StatusBadRequest, "the rest is either the customer's credit or not for an invoice, not both")
		return false
	}
	return explainAlways(w, r, req.Rest.Always)
}

// writeRest answers a match with a rest: as a split, with what the rest
// was said to be, audited (money.explain).
func (s *Server) writeRest(w http.ResponseWriter, r *http.Request, sp matching.Split, err error) {
	if s.matchHeld(w, r, err) || explainRefused(w, err) {
		return
	}
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	if sp.Rest != nil {
		if err := s.tx(r, func(tx pgx.Tx) error { return auditExplained(r, tx, *sp.Rest) }); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	s.writeSplit(w, r, sp)
}

func (s *Server) confirmSuggestion(w http.ResponseWriter, r *http.Request) {
	var req matchBody
	if err := decodeOptional(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Invoice != "" || req.Order != "" {
		s.fail(w, r, fmt.Errorf("%w: a suggestion names its invoice or order; give parts to split it", errBadRequest))
		return
	}
	if !restOf(w, r, req) {
		return
	}
	if req.Rest != nil {
		if !s.invoicesOn(w, r) {
			return
		}
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			s.fail(w, r, pgx.ErrNoRows)
			return
		}
		p := principalFrom(r.Context())
		sp, err := s.matcher().ConfirmWithRest(r.Context(), p.TenantID, id, req.Parts, req.Rest.Explain, p.Actor())
		s.writeRest(w, r, sp, err)
		return
	}
	if len(req.Parts) > 0 || req.Split {
		if !s.invoicesOn(w, r) {
			return
		}
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			s.fail(w, r, pgx.ErrNoRows)
			return
		}
		p := principalFrom(r.Context())
		var sp matching.Split
		if len(req.Parts) > 0 {
			sp, err = s.matcher().ConfirmParts(r.Context(), p.TenantID, id, req.Parts, req.CreditRest, p.Actor())
		} else {
			sp, err = s.matcher().ConfirmSplit(r.Context(), p.TenantID, id, p.Actor())
		}
		if s.matchHeld(w, r, err) {
			return
		}
		if err != nil {
			s.fail(w, r, invoiceErr(err))
			return
		}
		s.writeSplit(w, r, sp)
		return
	}
	s.decideSuggestion(w, r, func(ctx context.Context, tenant, id uuid.UUID, by string) (*matching.Result, error) {
		x, err := s.matcher().Confirm(ctx, tenant, id, by, false)
		return &x, err
	})
}

// writeSplit answers a match in parts: each part's invoice (masked) or
// order, what is left to match and what was left as the customer's
// credit.
func (s *Server) writeSplit(w http.ResponseWriter, r *http.Request, sp matching.Split) {
	parts := make([]map[string]any, 0, len(sp.Parts))
	for i, x := range sp.Parts {
		switch {
		case x.Invoice != nil:
			maskInvoice(x.Invoice)
			parts = append(parts, map[string]any{"target": x.Target(), "amount_kobo": sp.PartKobo[i], "invoice": x.Invoice})
		case x.Order != nil:
			parts = append(parts, map[string]any{"target": x.Target(), "amount_kobo": sp.PartKobo[i], "order": map[string]any{"reference": x.Order.Reference, "status": x.Order.Status,
				"paid_at": x.Order.PaidAt, "due_kobo": x.Order.AskedKobo(), "paid_kobo": x.Order.PaidKobo, "total_kobo": x.Order.TotalKobo, "customer": maskName(x.Order.Customer.Name)}})
		}
	}
	out := map[string]any{"parts": parts, "left_kobo": sp.LeftKobo, "credit_kobo": sp.CreditKobo}
	if sp.Rest != nil {
		out["rest"] = sp.Rest
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) rejectSuggestion(w http.ResponseWriter, r *http.Request) {
	s.decideSuggestion(w, r, func(ctx context.Context, tenant, id uuid.UUID, by string) (*matching.Result, error) {
		return nil, s.matcher().Reject(ctx, tenant, id, by)
	})
}

func (s *Server) decideSuggestion(w http.ResponseWriter, r *http.Request, do func(ctx context.Context, tenant, id uuid.UUID, by string) (*matching.Result, error)) {
	if !s.invoicesOn(w, r) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	x, err := do(r.Context(), p.TenantID, id, p.Actor())
	if s.matchHeld(w, r, err) {
		return
	}
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	if x == nil {
		writeJSON(w, http.StatusOK, map[string]any{"rejected": true, "at": time.Now().UTC()})
		return
	}
	s.writeMatched(w, r, *x)
}

// writeMatched answers a match: the invoice (as GET /v1/invoices/{id}
// does), or the order matched, customers masked.
func (s *Server) writeMatched(w http.ResponseWriter, r *http.Request, x matching.Result) {
	switch {
	case x.Invoice != nil:
		maskInvoice(x.Invoice)
		writeJSON(w, http.StatusOK, x.Invoice)
	case x.Order != nil:
		s.writeMatchedOrder(w, r, *x.Order)
	default:
		s.fail(w, r, errors.New("api: a match with no invoice or order"))
	}
}

// writeMatchedOrder answers with an order and its payments (MatchedOrder).
func (s *Server) writeMatchedOrder(w http.ResponseWriter, r *http.Request, o storefront.Order) {
	var pays []storefront.OrderPayment
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		pays, err = storefront.PaymentsOf(r.Context(), tx, principalFrom(r.Context()).TenantID, o.ID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"target": matching.OrderTarget(o.Reference), "reference": o.Reference, "status": o.Status, "paid_at": o.PaidAt,
		"due_kobo": o.AskedKobo(), "paid_kobo": o.PaidKobo, "total_kobo": o.TotalKobo, "customer": maskName(o.Customer.Name), "payments": pays})
}

func (s *Server) matchEntry(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var req matchBody
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	if !restOf(w, r, req) {
		return
	}
	if req.Rest != nil {
		if len(req.Parts) == 0 || req.Invoice != "" || req.Order != "" {
			s.fail(w, r, fmt.Errorf("%w: with a rest, give parts", errBadRequest))
			return
		}
		sp, err := s.matcher().MatchWithRest(r.Context(), p.TenantID, id, req.Parts, req.Rest.Explain, p.Actor())
		s.writeRest(w, r, sp, err)
		return
	}
	if len(req.Parts) > 0 {
		if req.Invoice != "" || req.Order != "" || req.Split {
			s.fail(w, r, fmt.Errorf("%w: give parts, or one invoice or order", errBadRequest))
			return
		}
		sp, err := s.matcher().MatchParts(r.Context(), p.TenantID, id, req.Parts, req.CreditRest, p.Actor())
		if s.matchHeld(w, r, err) {
			return
		}
		if err != nil {
			s.fail(w, r, invoiceErr(err))
			return
		}
		s.writeSplit(w, r, sp)
		return
	}
	target := req.Invoice
	switch {
	case (req.Invoice == "") == (req.Order == "") || req.Split || req.CreditRest:
		s.fail(w, r, fmt.Errorf("%w: give invoice (the invoice's id or number) or order (the order's reference), or parts", errBadRequest))
		return
	case req.Order != "":
		target = matching.OrderTarget(req.Order)
	}
	x, err := s.matcher().Match(r.Context(), p.TenantID, id, target, p.Actor())
	if s.matchHeld(w, r, err) {
		return
	}
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	if req.Order != "" {
		s.diaryChange(r.Context(), p, "Matched a payment to order "+req.Order)
	} else {
		number := req.Invoice // its id or its number: the number is said
		if x.Invoice != nil {
			number = x.Invoice.Number
		}
		s.diaryChange(r.Context(), p, "Matched a payment to invoice "+number)
	}
	s.writeMatched(w, r, x)
}

// matchHeld answers a match of money a person entered that waits for a
// second person (a school's cash threshold, matching.Held): 202
// needs_approval with the request, as a cash posting at the desk does.
// ok is false for other errors.
func (s *Server) matchHeld(w http.ResponseWriter, r *http.Request, err error) bool {
	return s.matchHeldWith(w, r, err, nil)
}

// matchHeldWith is matchHeld with more in the answer (the chat's cards).
func (s *Server) matchHeldWith(w http.ResponseWriter, r *http.Request, err error, extra map[string]any) bool {
	var held *matching.Held
	if !errors.As(err, &held) {
		return false
	}
	var req schools.Posting
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if req, err = s.schoolsSvc().Posting(r.Context(), tx, principalFrom(r.Context()).TenantID, held.RequestID); err != nil {
			return err
		}
		return auditTx(r, tx, "school.approval.request", req.ID.String(), map[string]any{"kind": req.Kind, "amount_kobo": req.AmountKobo, "invoice": req.InvoiceNumber})
	}); err != nil {
		s.fail(w, r, err)
		return true
	}
	if extra == nil {
		approvalNeeded(w, &schools.ApprovalNeeded{Request: req})
		return true
	}
	an := &schools.ApprovalNeeded{Request: req}
	maskPosting(&an.Request)
	body := map[string]any{"error": schools.Plain(an), "code": "needs_approval", "request": an.Request}
	for k, v := range extra {
		body[k] = v
	}
	writeJSON(w, http.StatusAccepted, body)
	return true
}

// undoOrderPayment serves POST /v1/money/order-payments/{id}/undo: a
// payment counted towards an order is taken out; the order goes back to
// unpaid, or the undo is refused (409) when the order went on.
func (s *Server) undoOrderPayment(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	o, err := s.matcher().UndoOrderPayment(r.Context(), p.TenantID, id, p.Actor())
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	// Confirmed paid in cash from a chat: its card no longer says so.
	if err := s.tx(r, func(tx pgx.Tx) error { return s.draftCashUndoneTx(r.Context(), tx, p.TenantID, o.Reference, p.Actor()) }); err != nil {
		s.Logger.Warn("orders: the chat's order after its cash was undone", "reference", o.Reference, "err", err)
	}
	s.writeMatchedOrder(w, r, o)
}
