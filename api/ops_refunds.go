package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/moneywatch"
	"github.com/israel-duff/taskiem/engine/ops"
)

// What businesses paid Taskiem, and sending it back when it is not Taskiem's
// to keep: paid twice, paid for a cancelled invoice, or a wrong amount
// (docs/operator-console.md#payments-to-taskiem, decision 0093).

func (s *Server) opsRefundRoutes(r chi.Router) {
	r.Get("/payments", s.opsPayments)
	r.Get("/payments/{id}", s.opsPayment)
	r.Post("/payments/{id}/count", s.opsPaymentCount)
	r.Post("/payments/{id}/refunds/{refund}", s.opsRefundEnded)
}

var paymentReference = regexp.MustCompile(`^tkm-[0-9a-f-]{36}-[0-9A-Za-z]{1,40}$`)

type opsPaymentRow struct {
	ID           uuid.UUID `json:"id"`
	Tenant       uuid.UUID `json:"tenant_id"`
	Name         string    `json:"name"`
	InvoiceID    uuid.UUID `json:"invoice_id"`
	Invoice      string    `json:"invoice"`
	Provider     string    `json:"provider"`
	Reference    string    `json:"reference"`
	Method       string    `json:"method"`
	Status       string    `json:"status"`
	AskedKobo    int64     `json:"asked_kobo"`
	PaidKobo     int64     `json:"paid_kobo"`
	Currency     string    `json:"currency"`
	RefundedKobo int64     `json:"refunded_kobo"`
	OwedKobo     int64     `json:"owed_kobo"`
	RefundState  *string   `json:"refund_state"`
	At           time.Time `json:"at"`
}

// opsPayments is GET /v1/ops/payments?state=back&month=2026-12&reference=….
func (s *Server) opsPayments(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	state := statusParam(r, "", "back", "refunded", "paid", "mismatch", "failed", "pending")
	var from, to *time.Time
	if m := q.Get("month"); m != "" {
		a, b, err := lagosMonth(m)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "month is a year and a month, such as 2026-12")
			return
		}
		from, to = &a, &b
	}
	ref := strings.TrimSpace(q.Get("reference"))
	if ref != "" && !paymentReference.MatchString(ref) {
		writeErr(w, http.StatusUnprocessableEntity, "give the whole reference: it begins with tkm-")
		return
	}
	var list []opsPaymentRow
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		list, err = opsRows[opsPaymentRow](r.Context(), tx, `SELECT * FROM taskiem_ops_payments($1, $2, $3, $4, $5, $6)`, state, from, to, ref, opsPage+1, opsOffset(r))
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	more := len(list) > opsPage
	if more {
		list = list[:opsPage]
	}
	writeJSON(w, http.StatusOK, map[string]any{"payments": list, "has_more": more})
}

var errNoPayment = fmt.Errorf("%w: no such payment", errOpsNotFound)

// opsPaymentOf is whose payment it is, that business in scope from then on.
func opsPaymentOf(ctx context.Context, tx pgx.Tx, widen func(uuid.UUID) error, id uuid.UUID) (of opsInvoiceOf, err error) {
	err = tx.QueryRow(ctx, `SELECT tenant_id, name, status FROM taskiem_ops_payment_of($1)`, id).Scan(&of.Tenant, &of.Name, &of.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return of, errNoPayment
	}
	if err == nil {
		err = widen(of.Tenant)
	}
	return of, err
}

func (s *Server) opsWithPayment(r *http.Request, id uuid.UUID, fn func(tx pgx.Tx, of opsInvoiceOf) error) error {
	return s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		of, err := opsPaymentOf(r.Context(), tx, widen, id)
		if err != nil {
			return err
		}
		return fn(tx, of)
	})
}

func (s *Server) opsPaymentFail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errOpsNotFound) || errors.Is(err, billing.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "no such payment")
		return
	}
	s.opsPlanFail(w, r, err)
}

// opsPayment is GET /v1/ops/payments/{id}: it, what of it is owed back, and
// each refund.
func (s *Server) opsPayment(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "payment")
	if !ok {
		return
	}
	ctx := r.Context()
	asked, err := s.refundAsked(ctx, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := map[string]any{"asked": asked}
	if err := s.opsWithPayment(r, id, func(tx pgx.Tx, of opsInvoiceOf) error {
		p, err := billing.PaidByID(ctx, tx, of.Tenant, id, false)
		if err != nil {
			return err
		}
		in, err := billing.InvoiceByID(ctx, tx, of.Tenant, p.InvoiceID)
		if err != nil {
			return err
		}
		out["payment"], out["tenant_id"], out["name"], out["closed"] = p, of.Tenant, of.Name, of.Status == "deleted"
		out["invoice"] = map[string]any{"id": in.ID, "number": in.Number, "status": in.Status, "total_kobo": in.TotalKobo}
		out["can_count"] = s.Billing.On() && of.Status != "deleted" && billing.CanCount(p, in) == nil
		// Why the payment company cannot send it back; empty when it can.
		by := ""
		if s.Billing == nil {
			by = "Taskiem does not charge for plans here"
		} else if err := s.Billing.CanRefund(p); err != nil {
			by = conflictWords(err)
		}
		out["by_hand_only"] = by
		out["refunds"], err = billing.RefundsOf(ctx, tx, of.Tenant, id)
		return err
	}); err != nil {
		s.opsPaymentFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// conflictWords is a refusal without the kind of refusal it is.
func conflictWords(err error) string {
	return strings.TrimPrefix(err.Error(), billing.ErrConflict.Error()+": ")
}

// refundAsked is whether sending the payment back waits in Requests.
func (s *Server) refundAsked(ctx context.Context, payment uuid.UUID) (bool, error) {
	waiting, err := ops.Requests(ctx, s.Store.Pool, true)
	for _, q := range waiting {
		if q.Kind == "billing.refund" && q.Target == payment.String() {
			return true, err
		}
	}
	return false, err
}

// refundDetail is what a request to send a payment back says besides which.
type refundDetail struct {
	AmountKobo int64  `json:"amount_kobo"`
	ByHand     bool   `json:"by_hand"`
	Currency   string `json:"currency"`
	Invoice    string `json:"invoice"`
	Business   string `json:"business"`
}

// opsRefund sends a business a payment back. It cannot be undone.
var opsRefund = opsRequestKind{title: "Send a business its payment back", ask: ops.RefundAsk, approve: ops.Refund, forGood: true,
	check: func(s *Server, r *http.Request, target string, detail json.RawMessage) (string, string, any, error) {
		ctx := r.Context()
		id, err := uuid.Parse(target)
		if err != nil {
			return "", "", nil, errNoPayment
		}
		var d refundDetail
		if len(detail) > 0 {
			if err := json.Unmarshal(detail, &d); err != nil {
				return "", "", nil, fmt.Errorf("%w: the detail cannot be read", errBadRequest)
			}
		}
		if s.Billing == nil {
			return "", "", nil, refuse("Taskiem does not charge for plans here")
		}
		switch asked, err := s.refundAsked(ctx, id); {
		case err != nil:
			return "", "", nil, err
		case asked:
			return "", "", nil, refuse("sending this back waits in Requests already")
		}
		err = s.opsWithPayment(r, id, func(tx pgx.Tx, of opsInvoiceOf) error {
			p, err := billing.PaidByID(ctx, tx, of.Tenant, id, false)
			if err != nil {
				return err
			}
			in, err := billing.InvoiceByID(ctx, tx, of.Tenant, p.InvoiceID)
			if err != nil {
				return err
			}
			d.Currency, d.Invoice, d.Business = p.Currency, in.Number, of.Name
			return s.Billing.CheckBack(p, billing.Back{Payment: id, AmountKobo: d.AmountKobo, ByHand: d.ByHand})
		})
		if errors.Is(err, billing.ErrNotFound) {
			err = errNoPayment
		}
		return id.String(), billing.Money(d.AmountKobo, d.Currency) + " to " + d.Business, d, err
	},
	do: func(s *Server, r *http.Request, tx pgx.Tx, widen func(uuid.UUID) error, q ops.Request) (func(map[string]any), error) {
		ctx, actor := r.Context(), operatorFrom(r.Context()).Actor()
		var d refundDetail
		if err := json.Unmarshal(q.Detail, &d); err != nil {
			return nil, err
		}
		id, err := uuid.Parse(q.Target)
		if err != nil {
			return nil, err
		}
		if s.Billing == nil {
			return nil, refuse("Taskiem does not charge for plans here")
		}
		of, err := opsPaymentOf(ctx, tx, widen, id)
		if err != nil {
			return nil, err
		}
		b, p, err := s.Billing.RefundTx(ctx, tx, of.Tenant, billing.Back{Payment: id, AmountKobo: d.AmountKobo, ByHand: d.ByHand, Reason: q.Reason, AskedBy: q.AskedBy, ApprovedBy: actor})
		if err != nil {
			return nil, err
		}
		if err := ops.AuditTx(ctx, tx, actor, "ops.refund.send", q.Target, map[string]any{"refund": b.ID, "tenant": of.Tenant, "amount": b.AmountKobo, "currency": b.Currency, "way": b.Way,
			"reason": q.Reason, "asked_by": q.AskedBy}); err != nil {
			return nil, err
		}
		if p.OwedKobo == 0 {
			// Should it not go, another is raised.
			if err := closeOwedBack(ctx, tx, p, "All of it was sent back", actor); err != nil {
				return nil, err
			}
		}
		return func(out map[string]any) {
			out["refund"] = b.ID
			amount := billing.Money(b.AmountKobo, b.Currency)
			if of.Status != "deleted" {
				body := fmt.Sprintf("Taskiem is sending you back %s that you paid for invoice %s. It goes to the card or account it was paid from. A bank account usually has it within a day; a card can take up to 15 working days.", amount, d.Invoice)
				if b.Way == "hand" {
					body = fmt.Sprintf("Taskiem sent you back %s that you paid for invoice %s.", amount, d.Invoice)
				}
				s.tellPlan(r, of.Tenant.String(), "We are sending your money back: "+amount, body)
			}
			if b.Way == "provider" {
				s.sendRefundsSoon(ctx)
			}
		}, nil
	}}

// sendRefundsSoon asks the payment company now, rather than at the billing
// job's next turn.
func (s *Server) sendRefundsSoon(ctx context.Context) {
	s.background(ctx, "sending a payment back", func(ctx context.Context) {
		if err := s.Billing.SendRefunds(ctx); err != nil {
			s.Logger.Warn("ops: sending a payment back", "err", err)
		}
	})
}

// closeOwedBack closes the alarms that say a payment is owed back. The one
// on a refund nobody could find stays until someone says how it ended.
func closeOwedBack(ctx context.Context, tx pgx.Tx, p billing.Paid, note, by string) error {
	return moneywatch.CloseRefsTx(ctx, tx, moneywatch.ChargedTwice, func(ref string) bool {
		return ref == p.Reference || strings.HasPrefix(ref, p.Reference+"#") && !strings.HasSuffix(ref, "?")
	}, note, by)
}

// opsPaymentCount lets a payment of more than its invoice asks for pay it.
func (s *Server) opsPaymentCount(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "payment")
	if !ok {
		return
	}
	reason, ok := s.opsReasonFor(w, r, "ops.refund.count", id.String())
	if !ok || !s.opsBillingOn(w) {
		return
	}
	asked, err := s.refundAsked(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if asked {
		writeErr(w, http.StatusConflict, "sending it back waits in Requests: refuse or take that back first")
		return
	}
	ctx, by := r.Context(), operatorFrom(r.Context()).Actor()
	var of opsInvoiceOf
	var p billing.Paid
	detail := map[string]any{"reason": reason}
	if err := s.opsWithPayment(r, id, func(tx pgx.Tx, x opsInvoiceOf) (err error) {
		if of = x; of.Status == "deleted" {
			return fmt.Errorf("%w: the business is closed", errConflict)
		}
		detail["tenant"] = of.Tenant
		if err = s.Billing.CountPaymentTx(ctx, tx, of.Tenant, id, by, detail); err != nil {
			return err
		}
		if p, err = billing.PaidByID(ctx, tx, of.Tenant, id, false); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, by, "ops.refund.count", id.String(), detail)
	}); err != nil {
		s.opsPaymentFail(w, r, err)
		return
	}
	s.Store.ForgetLimits(of.Tenant)
	number, _ := detail["invoice"].(string)
	s.tellPlan(r, of.Tenant.String(), "Invoice "+number+" is paid", fmt.Sprintf("You paid %s for invoice %s, which is more than it asked for. Taskiem has counted it as paid, and will send you back the other %s.",
		billing.Naira(p.PaidKobo), number, billing.Naira(p.OwedKobo)))
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "owed_kobo": p.OwedKobo})
}

// opsRefundEnded writes down how a refund ended, which the payment company
// did not say: whoever says so looked on its dashboard.
func (s *Server) opsRefundEnded(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "payment")
	if !ok {
		return
	}
	refund, ok := opsID(w, r, "refund", "refund")
	if !ok {
		return
	}
	var req struct {
		Went   *bool      `json:"went"`
		Reason string     `json:"reason"`
		StepUp *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	if req.Went == nil {
		writeErr(w, http.StatusUnprocessableEntity, "say whether it went")
		return
	}
	target := refund.String() + "/not"
	if *req.Went {
		target = refund.String() + "/went"
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.refund.ended", target) {
		return
	}
	if s.Billing == nil {
		s.opsPaymentFail(w, r, errNoPayment)
		return
	}
	ctx, by := r.Context(), operatorFrom(r.Context()).Actor()
	if err := s.opsWithPayment(r, id, func(tx pgx.Tx, of opsInvoiceOf) error {
		if err := s.Billing.RefundEndedTx(ctx, tx, of.Tenant, id, refund, *req.Went, by, reason); err != nil {
			return err
		}
		if err := moneywatch.CloseRefsTx(ctx, tx, moneywatch.ChargedTwice, func(ref string) bool { return strings.HasSuffix(ref, "#"+refund.String()+"?") }, reason, by); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, by, "ops.refund.ended", id.String(), map[string]any{"refund": refund, "went": *req.Went, "reason": reason, "tenant": of.Tenant})
	}); err != nil {
		s.opsPaymentFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": refund})
}
