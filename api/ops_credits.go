package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/ops"
)

// Giving back some of an invoice that was paid, and the emails about a plan
// (docs/operator-console.md#credit-notes, decision 0094).

func (s *Server) opsCreditRoutes(r chi.Router) {
	r.Post("/invoices/{id}/credit", s.opsInvoiceCredit)
	r.Get("/invoices/{id}/notes/{note}/pdf", s.opsNotePDF)
	r.Post("/invoices/{id}/notes/{note}/send", s.opsNoteSend)
	r.Get("/billing-emails", s.opsBillingEmails)
	r.Get("/tenants/{id}/reminder", s.opsReminder)
	r.Post("/tenants/{id}/reminder", s.opsRemindBilling)
}

// opsGiven is what was given back of an invoice, and what still can be.
type opsGiven struct {
	Credits []billing.Credit `json:"credits"`
	// LeftKobo is how much can still be given back before VAT; of each line
	// in Lines, in the invoice's order.
	LeftKobo int64   `json:"left_kobo"`
	Lines    []int64 `json:"lines"`
	// NoCredit and NoNote are why it cannot be credit, or money; empty when
	// it can.
	NoCredit string `json:"no_credit"`
	NoNote   string `json:"no_note"`
	// ByHand is why the payment company cannot send it.
	ByHand string `json:"by_hand_only"`
	Asked  bool   `json:"asked"`
}

func (s *Server) opsGivenOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in billing.Invoice, planStatus string) (opsGiven, error) {
	out := opsGiven{Credits: []billing.Credit{}, Lines: []int64{}}
	list, err := billing.CreditsOf(ctx, tx, tenant, in.ID)
	if err != nil {
		return out, err
	}
	out.Credits = nonNil(list)
	if in.Status != "paid" || !s.Billing.On() {
		return out, nil
	}
	out.LeftKobo = billing.LeftToGive(in, list, nil)
	for k, l := range in.Lines {
		left := int64(0)
		if l.AmountKobo > 0 {
			left = billing.LeftToGive(in, list, &k)
		}
		out.Lines = append(out.Lines, left)
	}
	if planStatus == "" || planStatus == billing.StatusCancelled {
		out.NoCredit = "its plan has ended, so no invoice comes to take it off"
	} else {
		// As GiveCreditTx refuses it: a plan that will end gets no next invoice.
		var ends bool
		if err := tx.QueryRow(ctx, `SELECT COALESCE(bool_or(cancel_at_period_end), false) FROM subscriptions WHERE tenant_id = $1`, tenant).Scan(&ends); err != nil {
			return out, err
		}
		if ends {
			out.NoCredit = "its plan is set to end, so no invoice comes to take it off"
		}
	}
	p, err := billing.PaidFor(ctx, tx, tenant, in, false)
	switch {
	case errors.Is(err, billing.ErrConflict):
		out.NoNote = conflictWords(err)
	case err != nil:
		return out, err
	default:
		if err := s.Billing.CanRefund(p); err != nil {
			out.ByHand = conflictWords(err)
		}
	}
	return out, nil
}

// opsInvoiceCredit gives some of a paid invoice back as credit.
func (s *Server) opsInvoiceCredit(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "invoice")
	if !ok {
		return
	}
	var req struct {
		Line         *int       `json:"line"`
		SubtotalKobo int64      `json:"subtotal_kobo"`
		Reason       string     `json:"reason"`
		StepUp       *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	line := "all"
	if req.Line != nil {
		line = strconv.Itoa(*req.Line)
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.credit.give", fmt.Sprintf("%s/%s/%d", id, line, req.SubtotalKobo)) || !s.opsBillingOn(w) {
		return
	}
	asked, err := s.noteAsked(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if asked {
		writeErr(w, http.StatusConflict, "giving some of it back as money waits in Requests: refuse or take that back first")
		return
	}
	ctx, by := r.Context(), operatorFrom(r.Context()).Actor()
	var c billing.Credit
	var of opsInvoiceOf
	if err := s.opsWithInvoice(r, id, func(tx pgx.Tx, x opsInvoiceOf) (err error) {
		if of = x; of.Status == "deleted" {
			return fmt.Errorf("%w: the business is closed", errConflict)
		}
		detail := map[string]any{"reason": reason, "tenant": of.Tenant}
		c, err = s.Billing.GiveCreditTx(ctx, tx, of.Tenant, billing.Give{Invoice: id, Line: req.Line, SubtotalKobo: req.SubtotalKobo, Reason: reason, AskedBy: by, ApprovedBy: by}, detail)
		if err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, by, "ops.credit.give", id.String(), detail)
	}); err != nil {
		s.opsInvoiceFail(w, r, err)
		return
	}
	amount := billing.Naira(c.SubtotalKobo)
	s.tellPlan(r, of.Tenant.String(), "You have "+amount+" in credit",
		fmt.Sprintf("Taskiem gave you %s in credit for invoice %s (%s). It comes off your next invoice, before VAT.", amount, c.OfInvoice, c.Description))
	writeJSON(w, http.StatusOK, map[string]any{"id": c.ID})
}

// noteAsked is whether giving some of the invoice back as money waits in
// Requests.
func (s *Server) noteAsked(ctx context.Context, invoice uuid.UUID) (bool, error) {
	waiting, err := ops.Requests(ctx, s.Store.Pool, true)
	for _, q := range waiting {
		if q.Kind == "billing.note" && q.Target == invoice.String() {
			return true, err
		}
	}
	return false, err
}

// noteDetail is what a request for a credit note says besides which invoice.
type noteDetail struct {
	Line         *int  `json:"line,omitempty"`
	SubtotalKobo int64 `json:"subtotal_kobo"`
	ByHand       bool  `json:"by_hand"`
	// Filled in when it is asked, for whoever approves it.
	TotalKobo int64  `json:"total_kobo"`
	What      string `json:"what"`
	Invoice   string `json:"invoice"`
	Business  string `json:"business"`
}

// opsCreditNote issues a credit note and sends its money back. It cannot be undone.
var opsCreditNote = opsRequestKind{title: "Send back some of a paid invoice", ask: ops.RefundAsk, approve: ops.Refund, forGood: true,
	check: func(s *Server, r *http.Request, target string, detail json.RawMessage) (string, string, any, error) {
		ctx := r.Context()
		id, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, errNoInvoice
		}
		var d noteDetail
		if len(detail) > 0 {
			if err := json.Unmarshal(detail, &d); err != nil {
				return "", "", nil, fmt.Errorf("%w: the detail cannot be read", errBadRequest)
			}
		}
		if !s.Billing.On() {
			return "", "", nil, refuse("Taskiem does not charge for plans here")
		}
		switch asked, err := s.noteAsked(ctx, id); {
		case err != nil:
			return "", "", nil, err
		case asked:
			return "", "", nil, refuse("giving some of it back waits in Requests already")
		}
		err = s.opsWithInvoice(r, id, func(tx pgx.Tx, of opsInvoiceOf) error {
			in, given, err := billing.InvoiceGiven(ctx, tx, of.Tenant, id)
			if err != nil {
				return err
			}
			g := billing.Give{Invoice: id, Line: d.Line, SubtotalKobo: d.SubtotalKobo}
			if err := billing.CheckGive(in, given, g); err != nil {
				return err
			}
			p, err := billing.PaidFor(ctx, tx, of.Tenant, in, false)
			if err != nil {
				return err
			}
			if !d.ByHand {
				if err := s.Billing.CanRefund(p); err != nil {
					return err
				}
			}
			d.TotalKobo, d.What, d.Invoice, d.Business = billing.NoteTotals(in, given, d.SubtotalKobo).Total, g.Describe(in), in.Number, of.Name
			return nil
		})
		if errors.Is(err, billing.ErrNotFound) {
			err = errNoInvoice
		}
		return id.String(), billing.Naira(d.TotalKobo) + " of " + d.Invoice + " to " + d.Business, d, err
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		var d noteDetail
		if err := json.Unmarshal(q.Detail, &d); err != nil {
			return nil, err
		}
		id, err := uuid.Parse(q.Target)
		if err != nil {
			return nil, err
		}
		if !s.Billing.On() {
			return nil, refuse("Taskiem does not charge for plans here")
		}
		of, err := opsInvoiceOfTx(ctx, tx, widen, id)
		if err != nil {
			return nil, err
		}
		c, b, err := s.Billing.IssueNoteTx(ctx, tx, of.Tenant, billing.Give{Invoice: id, Line: d.Line, SubtotalKobo: d.SubtotalKobo, Reason: q.Reason, AskedBy: q.AskedBy, ApprovedBy: actor}, d.ByHand)
		if err != nil {
			return nil, err
		}
		if c.TotalKobo != d.TotalKobo {
			return nil, refuse("some of this invoice was given back since this was asked: ask again")
		}
		if err := ops.AuditTx(ctx, tx, actor, "ops.credit.note", q.Target, map[string]any{"number": c.Number, "invoice": c.OfInvoice, "tenant": of.Tenant, "kobo": c.TotalKobo, "refund": b.ID, "way": b.Way,
			"reason": q.Reason, "asked_by": q.AskedBy}); err != nil {
			return nil, err
		}
		return func(out map[string]any) {
			out["note"], out["number"] = c.ID, c.Number
			if of.Status != "deleted" {
				s.background(ctx, "credit note email", func(ctx context.Context) {
					err := s.Billing.MailNote(ctx, of.Tenant, c.ID)
					if err != nil && !errors.Is(err, billing.ErrNoMail) {
						s.Logger.Warn("ops: credit note email", "note", c.Number, "err", err)
					}
				})
			}
			if b.Way == "provider" {
				s.sendRefundsSoon(ctx)
			}
		}, nil
	}}

func (s *Server) opsWithNote(w http.ResponseWriter, r *http.Request, fn func(tx pgx.Tx, of opsInvoiceOf, note uuid.UUID) error) bool {
	id, ok := opsID(w, r, "id", "invoice")
	if !ok {
		return false
	}
	note, ok := opsID(w, r, "note", "credit note")
	if !ok {
		return false
	}
	err := s.opsWithInvoice(r, id, func(tx pgx.Tx, of opsInvoiceOf) error {
		c, err := billing.CreditNoteByID(r.Context(), tx, of.Tenant, note)
		if err == nil && c.Invoice != id {
			err = errNoInvoice
		}
		if err != nil {
			return err
		}
		return fn(tx, of, note)
	})
	if errors.Is(err, errOpsNotFound) || errors.Is(err, billing.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "no such credit note")
		return false
	}
	if err != nil {
		s.opsInvoiceFail(w, r, err)
	}
	return err == nil
}

// opsNotePDF is GET /v1/ops/invoices/{id}/notes/{note}/pdf.
func (s *Server) opsNotePDF(w http.ResponseWriter, r *http.Request) {
	var c billing.Credit
	if s.opsWithNote(w, r, func(tx pgx.Tx, of opsInvoiceOf, note uuid.UUID) (err error) {
		c, err = billing.CreditNoteByID(r.Context(), tx, of.Tenant, note)
		return err
	}) {
		s.writeNotePDF(w, r, c)
	}
}

func (s *Server) writeNotePDF(w http.ResponseWriter, r *http.Request, c billing.Credit) {
	raw, err := c.PDF()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writePDF(w, c.Number, raw)
}

// opsNoteSend emails a credit note to its business again.
func (s *Server) opsNoteSend(w http.ResponseWriter, r *http.Request) {
	reason, ok := s.opsReasonFor(w, r, "ops.credit.send", chi.URLParam(r, "note"))
	if !ok {
		return
	}
	if s.Billing == nil {
		s.opsInvoiceFail(w, r, billing.ErrNoMail)
		return
	}
	ctx, by, n := r.Context(), operatorFrom(r.Context()).Actor(), 0
	if s.opsWithNote(w, r, func(tx pgx.Tx, of opsInvoiceOf, note uuid.UUID) (err error) {
		if of.Status == "deleted" {
			return fmt.Errorf("%w: the business is closed", errConflict)
		}
		detail := map[string]any{"reason": reason, "tenant": of.Tenant}
		if n, err = s.Billing.SendNoteTx(ctx, tx, of.Tenant, note, by, detail); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, by, "ops.credit.send", chi.URLParam(r, "id"), detail)
	}) {
		writeJSON(w, http.StatusOK, map[string]any{"to": n})
	}
}

// --- the emails about plans ---

type opsBillingEmail struct {
	Tenant  uuid.UUID `json:"tenant_id"`
	Name    string    `json:"name"`
	Kind    string    `json:"kind"`
	Subject *string   `json:"subject"`
	To      *int      `json:"to"` // how many addresses; null before this was kept
	At      time.Time `json:"at"`
}

// opsBillingEmails is GET /v1/ops/billing-emails?about=reminders&tenant=….
func (s *Server) opsBillingEmails(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	about := q.Get("about")
	switch about {
	case "", "reminders", "papers", "nobody":
	default:
		about = ""
	}
	var tenant *uuid.UUID
	if t := q.Get("tenant"); t != "" {
		id, err := uuid.Parse(t)
		if err != nil {
			writeErr(w, http.StatusNotFound, "no such organisation")
			return
		}
		tenant = &id
	}
	var list []opsBillingEmail
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		list, err = opsRows[opsBillingEmail](r.Context(), tx, `SELECT * FROM taskiem_ops_billing_emails($1, $2, $3, $4)`, tenant, about, opsPage+1, opsOffset(r))
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	more := len(list) > opsPage
	if more {
		list = list[:opsPage]
	}
	writeJSON(w, http.StatusOK, map[string]any{"emails": list, "has_more": more})
}

// opsReminder is GET /v1/ops/tenants/{id}/reminder: what the business would
// be reminded of about its plan.
func (s *Server) opsReminder(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "organisation")
	if !ok {
		return
	}
	ctx := r.Context()
	out := map[string]any{"reminder": nil}
	var name, status string
	if err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := widen(id); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `SELECT name, status FROM tenants WHERE id = $1 AND kind <> 'personal'`, id).Scan(&name, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotFoundTenant
		}
		if err != nil {
			return err
		}
		out["name"] = name
		if s.Billing.On() && status != "deleted" {
			rem, err := s.Billing.ReminderOf(ctx, tx, id)
			if err != nil {
				return err
			}
			out["reminder"] = rem
		}
		return nil
	}); err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// opsRemindBilling reminds a business of its unpaid invoice, its trial that
// ends, or its plan that has ended.
func (s *Server) opsRemindBilling(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "organisation")
	if !ok {
		return
	}
	reason, ok := s.opsReasonFor(w, r, "ops.invoice.remind", id.String())
	if !ok || !s.opsBillingOn(w) {
		return
	}
	ctx, by, n := r.Context(), operatorFrom(r.Context()).Actor(), 0
	if err := s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		if err := widen(id); err != nil {
			return err
		}
		var status string
		if err := tx.QueryRow(ctx, `SELECT status FROM tenants WHERE id = $1 AND kind <> 'personal'`, id).Scan(&status); errors.Is(err, pgx.ErrNoRows) {
			return errNotFoundTenant
		} else if err != nil {
			return err
		}
		if status == "deleted" {
			return fmt.Errorf("%w: the business is closed", errConflict)
		}
		detail := map[string]any{"reason": reason}
		var err error
		if n, err = s.Billing.RemindTx(ctx, tx, id, by, detail); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, by, "ops.invoice.remind", id.String(), detail)
	}); err != nil {
		s.opsPlanFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"to": n})
}
