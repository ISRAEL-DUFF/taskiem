package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// What businesses pay Taskiem (docs/operator-console.md#who-pays): their
// plans, and Taskiem's invoices to them. Lists come from functions that
// answer staff only (migration 02290); one invoice is read with its business
// in scope.

func (s *Server) opsInvoiceRoutes(r chi.Router) {
	r.Get("/subscriptions", s.opsSubscriptions)
	r.Get("/invoices", s.opsInvoices)
	r.Get("/invoices/{id}", s.opsInvoice)
	r.Get("/invoices/{id}/pdf", s.opsInvoicePDF)
	r.Post("/invoices/{id}/send", s.opsInvoiceSend)
	r.Post("/invoices/{id}/cancel", s.opsInvoiceCancel)
	r.Get("/invoice-issuer", s.opsInvoiceIssuer)
	r.Post("/invoice-issuer", s.opsInvoiceIssuerSet)
}

const opsPage = 50

// opsOffset is where a page of a list starts.
func opsOffset(r *http.Request) int {
	n, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if err != nil || n < 0 || n > 1_000_000 {
		return 0
	}
	return n
}

type opsPlanCount struct {
	Status      string `json:"status"`
	PlanID      string `json:"plan_id"`
	Plan        string `json:"plan"`
	N           int64  `json:"n"`
	MonthlyKobo int64  `json:"monthly_kobo"`
}

type opsSubscription struct {
	Tenant       uuid.UUID  `json:"tenant_id"`
	Name         string     `json:"name"`
	Suspended    bool       `json:"suspended"`
	Plan         string     `json:"plan"`
	Interval     string     `json:"interval"`
	Status       string     `json:"status"`
	PeriodEnd    time.Time  `json:"period_end"`
	TrialEnd     *time.Time `json:"trial_end"`
	CompUntil    *time.Time `json:"comp_until"`
	PastDueSince *time.Time `json:"past_due_since"`
	Ends         bool       `json:"ends"`
	NextPlan     *string    `json:"next_plan"`
	CreditKobo   int64      `json:"credit_kobo"`
	InvoiceID    *uuid.UUID `json:"invoice_id"`
	Invoice      *string    `json:"invoice"`
	OwedKobo     *int64     `json:"owed_kobo"`
	DueAt        *time.Time `json:"due_at"`
}

// opsUnpaidSteps is what happens to a plan while it is unpaid: when it is
// paused, and when customers' orders stop.
type opsUnpaidSteps struct {
	PausedAt     *time.Time `json:"paused_at"`
	OrdersStopAt *time.Time `json:"orders_stop_at"`
}

func (s *Server) opsUnpaidSteps(status string, since *time.Time) opsUnpaidSteps {
	if since == nil || status != billing.StatusPastDue && status != billing.StatusDegraded {
		return opsUnpaidSteps{}
	}
	out := opsUnpaidSteps{}
	stop := since.Add(runtime.OrdersAfterUnpaid)
	out.OrdersStopAt = &stop
	if s.Billing != nil && s.Billing.Config != nil {
		at := since.AddDate(0, 0, s.Billing.Config.GraceDays)
		out.PausedAt = &at
	}
	return out
}

// opsSubscriptions is GET /v1/ops/subscriptions?state=unpaid&offset=50.
func (s *Server) opsSubscriptions(w http.ResponseWriter, r *http.Request) {
	state := statusParam(r, "", "unpaid", billing.StatusActive, billing.StatusTrial, billing.StatusComped, billing.StatusCancelled)
	type row struct {
		opsSubscription
		opsUnpaidSteps
	}
	rows := []row{}
	var counts []opsPlanCount
	more := false
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		if counts, err = opsRows[opsPlanCount](r.Context(), tx, `SELECT * FROM taskiem_ops_plan_counts()`); err != nil {
			return err
		}
		list, err := opsRows[opsSubscription](r.Context(), tx, `SELECT * FROM taskiem_ops_subscriptions($1, $2, $3)`, state, opsPage+1, opsOffset(r))
		if err != nil {
			return err
		}
		if more = len(list) > opsPage; more {
			list = list[:opsPage]
		}
		for _, x := range list {
			rows = append(rows, row{x, s.opsUnpaidSteps(x.Status, x.PastDueSince)})
		}
		return nil
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"billing": s.Billing.On(), "counts": counts, "subscriptions": rows, "has_more": more})
}

type opsInvoiceRow struct {
	ID        uuid.UUID  `json:"id"`
	Tenant    uuid.UUID  `json:"tenant_id"`
	Name      string     `json:"name"`
	Number    string     `json:"number"`
	Kind      string     `json:"kind"`
	Plan      string     `json:"plan"`
	Status    string     `json:"status"`
	Begun     bool       `json:"begun"` // a plan it began to pay for: nobody owes it
	TotalKobo int64      `json:"total_kobo"`
	VATKobo   int64      `json:"vat_kobo"`
	IssuedAt  time.Time  `json:"issued_at"`
	DueAt     time.Time  `json:"due_at"`
	PaidAt    *time.Time `json:"paid_at"`
}

// Also a credit note's, which finds its invoice.
var invoiceNumber = regexp.MustCompile(`^[A-Z][A-Z0-9]{1,9}-(CN-)?[0-9]{4}-[0-9]{6,12}$`)

// lagosMonth reads a month ("2026-12") as its two ends in Lagos.
func lagosMonth(month string) (from, to time.Time, err error) {
	from, err = time.ParseInLocation("2006-01", month, storefront.Lagos)
	return from, from.AddDate(0, 1, 0), err
}

// opsInvoices is GET /v1/ops/invoices?state=overdue&month=2026-12&number=….
func (s *Server) opsInvoices(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	state := statusParam(r, "", "owed", "overdue", "paid", "void", "begun", "extra", "credited")
	var from, to *time.Time
	if m := q.Get("month"); m != "" {
		a, b, err := lagosMonth(m)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "month is a year and a month, such as 2026-12")
			return
		}
		from, to = &a, &b
	}
	number := strings.ToUpper(strings.TrimSpace(q.Get("number")))
	if number != "" && !invoiceNumber.MatchString(number) {
		writeErr(w, http.StatusUnprocessableEntity, "give the whole number, such as TKM-2026-000123")
		return
	}
	var list []opsInvoiceRow
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		list, err = opsRows[opsInvoiceRow](r.Context(), tx, `SELECT * FROM taskiem_ops_invoices($1, $2, $3, $4, $5, $6)`, state, from, to, number, opsPage+1, opsOffset(r))
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	more := len(list) > opsPage
	if more {
		list = list[:opsPage]
	}
	writeJSON(w, http.StatusOK, map[string]any{"invoices": list, "has_more": more})
}

type opsInvoiceOf struct {
	Tenant uuid.UUID
	Name   string
	Status string
}

var errNoInvoice = fmt.Errorf("%w: no such invoice", errOpsNotFound)

// opsInvoiceOfTx is whose invoice it is, that business in scope from then on.
func opsInvoiceOfTx(ctx context.Context, tx pgx.Tx, widen func(uuid.UUID) error, id uuid.UUID) (of opsInvoiceOf, err error) {
	err = tx.QueryRow(ctx, `SELECT tenant_id, name, status FROM taskiem_ops_invoice_of($1)`, id).Scan(&of.Tenant, &of.Name, &of.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return of, errNoInvoice
	}
	if err == nil {
		err = widen(of.Tenant)
	}
	return of, err
}

// opsWithInvoice runs fn in the platform's transaction, with the invoice's
// business in scope.
func (s *Server) opsWithInvoice(r *http.Request, id uuid.UUID, fn func(tx pgx.Tx, of opsInvoiceOf) error) error {
	return s.opsTx(r, func(tx pgx.Tx, widen func(uuid.UUID) error) error {
		of, err := opsInvoiceOfTx(r.Context(), tx, widen, id)
		if err != nil {
			return err
		}
		return fn(tx, of)
	})
}

// opsInvoiceFail answers a change to an invoice that was refused.
func (s *Server) opsInvoiceFail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errOpsNotFound) || errors.Is(err, billing.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "no such invoice")
		return
	}
	s.opsPlanFail(w, r, err)
}

type opsBillPayment struct {
	ID         uuid.UUID  `json:"id"`
	Provider   string     `json:"provider"`
	Reference  string     `json:"reference"`
	Method     string     `json:"method"`
	AmountKobo int64      `json:"amount_kobo"`
	Status     string     `json:"status"`
	Channel    string     `json:"channel"`
	Failure    string     `json:"failure"`
	At         time.Time  `json:"at"`
	VerifiedAt *time.Time `json:"verified_at"`
}

// opsInvoice is GET /v1/ops/invoices/{id}: it, how it was tried to be paid,
// and how its business's plan stands.
func (s *Server) opsInvoice(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "invoice")
	if !ok {
		return
	}
	ctx := r.Context()
	asked, err := s.noteAsked(ctx, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := map[string]any{"billing": s.Billing.On()}
	if err := s.opsWithInvoice(r, id, func(tx pgx.Tx, of opsInvoiceOf) error {
		in, err := billing.InvoiceByID(ctx, tx, of.Tenant, id)
		if err != nil {
			return err
		}
		out["invoice"], out["begun"], out["tenant_id"], out["name"], out["closed"] = in, in.Begun(), of.Tenant, of.Name, of.Status == "deleted"
		out["payments"], err = opsRows[opsBillPayment](ctx, tx, `SELECT id, provider, reference, method, amount_kobo, status, COALESCE(channel, ''), COALESCE(failure, ''), created_at, verified_at
			FROM billing_payments WHERE tenant_id = $1 AND invoice_id = $2 ORDER BY created_at DESC LIMIT 100`, of.Tenant, id)
		if err != nil {
			return err
		}
		var status string
		var since *time.Time
		err = tx.QueryRow(ctx, `SELECT status, past_due_since FROM subscriptions WHERE tenant_id = $1`, of.Tenant).Scan(&status, &since)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		given, err := s.opsGivenOf(ctx, tx, of.Tenant, in, status)
		if err != nil {
			return err
		}
		given.Asked = asked
		out["given"] = given
		steps := s.opsUnpaidSteps(status, since)
		out["plan_status"], out["paused_at"], out["orders_stop_at"] = status, steps.PausedAt, steps.OrdersStopAt
		// Its business's plan waits for this one.
		owed := in.Status == "open" && !in.Begun() && since != nil && steps.OrdersStopAt != nil
		out["owed"] = owed
		plans := []opsPlan{}
		if owed && ops.Can(operatorFrom(ctx).Roles, ops.BillingManage) {
			all, err := billing.Catalogue(ctx, tx)
			if err != nil {
				return err
			}
			// Its own, also when it is no longer offered.
			own, err := billing.PlanByID(ctx, tx, in.PlanID)
			if err != nil {
				return err
			}
			for _, p := range append([]billing.Plan{own}, all...) {
				if p.ID != billing.InternalPlanID && (len(plans) == 0 || p.ID != in.PlanID) {
					plans = append(plans, opsPlan{ID: p.ID, Name: p.Name, MonthlyKobo: p.MonthlyKobo, AnnualKobo: p.AnnualKobo, Public: p.Public})
				}
			}
		}
		out["plans"] = plans
		return nil
	}); err != nil {
		s.opsInvoiceFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// opsInvoicePDF is GET /v1/ops/invoices/{id}/pdf.
func (s *Server) opsInvoicePDF(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "invoice")
	if !ok {
		return
	}
	var in billing.Invoice
	if err := s.opsWithInvoice(r, id, func(tx pgx.Tx, of opsInvoiceOf) (err error) {
		in, err = billing.InvoiceByID(r.Context(), tx, of.Tenant, id)
		return err
	}); err != nil {
		s.opsInvoiceFail(w, r, err)
		return
	}
	s.writeInvoicePDF(w, r, in)
}

func (s *Server) writeInvoicePDF(w http.ResponseWriter, r *http.Request, in billing.Invoice) {
	raw, err := in.PDF()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writePDF(w, in.Number, raw)
}

// opsInvoiceSend emails an invoice to its business again.
func (s *Server) opsInvoiceSend(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "invoice")
	if !ok {
		return
	}
	reason, ok := s.opsReasonFor(w, r, "ops.invoice.send", id.String())
	if !ok {
		return
	}
	if s.Billing == nil {
		s.opsInvoiceFail(w, r, billing.ErrNoMail)
		return
	}
	ctx, by, n := r.Context(), operatorFrom(r.Context()).Actor(), 0
	if err := s.opsWithInvoice(r, id, func(tx pgx.Tx, of opsInvoiceOf) (err error) {
		if of.Status == "deleted" {
			return fmt.Errorf("%w: the business is closed", errConflict)
		}
		detail := map[string]any{"reason": reason, "tenant": of.Tenant}
		if n, err = s.Billing.SendInvoiceTx(ctx, tx, of.Tenant, id, by, detail); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, by, "ops.invoice.send", id.String(), detail)
	}); err != nil {
		s.opsInvoiceFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"to": n})
}

// opsInvoiceCancel cancels an unpaid invoice. One its business owes says what
// follows: the plan ends, or another invoice takes its place.
func (s *Server) opsInvoiceCancel(w http.ResponseWriter, r *http.Request) {
	id, ok := opsID(w, r, "id", "invoice")
	if !ok {
		return
	}
	var req struct {
		End      bool       `json:"end"`
		Plan     string     `json:"plan"`
		Interval string     `json:"interval"`
		Without  []int      `json:"without"` // lines for extra use to leave out of the new one
		Reason   string     `json:"reason"`
		StepUp   *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	target := id.String()
	var then *billing.Instead
	switch {
	case req.End && req.Plan != "":
		writeErr(w, http.StatusUnprocessableEntity, "its plan ends, or it gets another invoice: not both")
		return
	case req.End:
		then, target = &billing.Instead{End: true}, target+"/end"
	case req.Plan != "":
		then, target = &billing.Instead{Plan: req.Plan, Interval: req.Interval, Without: req.Without}, target+"/"+req.Plan+"/"+req.Interval
		for _, k := range req.Without {
			target += fmt.Sprintf("/-%d", k)
		}
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.invoice.cancel", target) || !s.opsBillingOn(w) {
		return
	}
	ctx, by := r.Context(), operatorFrom(r.Context()).Actor()
	var next *billing.Invoice
	var of opsInvoiceOf
	var number string
	if err := s.opsWithInvoice(r, id, func(tx pgx.Tx, x opsInvoiceOf) (err error) {
		of = x
		detail := map[string]any{"reason": reason, "tenant": of.Tenant}
		if next, err = s.Billing.CancelInvoiceTx(ctx, tx, of.Tenant, id, then, by, detail); err != nil {
			return err
		}
		number, _ = detail["invoice"].(string)
		return ops.AuditTx(ctx, tx, by, "ops.invoice.cancel", id.String(), detail)
	}); err != nil {
		s.opsInvoiceFail(w, r, err)
		return
	}
	s.Store.ForgetLimits(of.Tenant)
	out := map[string]any{"id": id}
	body := fmt.Sprintf("Taskiem cancelled invoice %s. Nothing is owed for it. If you paid it a moment ago, we will send that money back.", number)
	switch {
	case next != nil && next.Status == "paid":
		out["next"], out["next_number"] = next.ID, next.Number
		body += fmt.Sprintf(" Invoice %s takes its place, and your credit covers all of it.", next.Number)
	case next != nil:
		out["next"], out["next_number"] = next.ID, next.Number
		body += fmt.Sprintf(" Invoice %s for %s takes its place. Pay it on the Billing page.", next.Number, billing.Naira(next.TotalKobo))
	case then != nil:
		body += " Your plan has ended. Choose a plan on the Billing page to turn everything back on."
	}
	if of.Status != "deleted" {
		s.tellPlan(r, of.Tenant.String(), "Invoice "+number+" is cancelled", body)
	}
	writeJSON(w, http.StatusOK, out)
}

// --- who the invoices are from ---

type opsIssuer struct {
	Name    string    `json:"name"`
	Address string    `json:"address"`
	TIN     string    `json:"tin"`
	Email   string    `json:"email"`
	By      string    `json:"by"`
	At      time.Time `json:"at"`
}

func opsIssuerTx(ctx context.Context, tx pgx.Tx) (*opsIssuer, error) {
	list, err := opsRows[opsIssuer](ctx, tx, `SELECT name, address, tin, email, set_by, set_at FROM taskiem_invoice_issuer()`)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}

// opsInvoiceIssuer is GET /v1/ops/invoice-issuer; issuer is null until
// someone said.
func (s *Server) opsInvoiceIssuer(w http.ResponseWriter, r *http.Request) {
	var i *opsIssuer
	if err := platformTx(r.Context(), s.Store.Pool, func(tx pgx.Tx) (err error) {
		i, err = opsIssuerTx(r.Context(), tx)
		return err
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"issuer": i})
}

var taxNumber = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z /-]{4,48}$`)

// opsInvoiceIssuerSet says who every invoice from now on is from. Those
// already issued stay as they are.
func (s *Server) opsInvoiceIssuerSet(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string     `json:"name"`
		Address string     `json:"address"`
		TIN     string     `json:"tin"`
		Email   string     `json:"email"`
		Reason  string     `json:"reason"`
		StepUp  *opsStepUp `json:"step_up,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	bad := func(msg string) { writeErr(w, http.StatusUnprocessableEntity, msg) }
	for _, x := range []*string{&req.Name, &req.Address, &req.TIN, &req.Email} {
		*x = strings.TrimSpace(strings.ReplaceAll(*x, "\r\n", "\n"))
	}
	switch {
	case req.Name == "" || utf8.RuneCountInString(req.Name) > 200 || strings.Contains(req.Name, "\n"):
		bad("give the company’s registered name, on one line")
		return
	case req.Address == "" || utf8.RuneCountInString(req.Address) > 500 || strings.Count(req.Address, "\n") > 5:
		bad("give its address, in at most 6 lines")
		return
	case req.TIN != "" && !taxNumber.MatchString(req.TIN):
		bad("a tax number is digits and dashes, such as 12345678-0001")
		return
	}
	if req.Email != "" {
		if a, err := mail.ParseAddress(req.Email); err != nil || a.Address != req.Email || len(req.Email) > 254 {
			bad("that is not an email address")
			return
		}
	}
	reason, ok := opsReason(w, req.Reason)
	if !ok || !s.checkOpsStepUp(w, r, req.StepUp, "ops.invoice.issuer", "invoices") {
		return
	}
	ctx, by := r.Context(), operatorFrom(r.Context()).Actor()
	if err := platformTx(ctx, s.Store.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT taskiem_ops_invoice_issuer_set($1, $2, $3, $4, $5)`, req.Name, req.Address, req.TIN, req.Email, by); err != nil {
			return err
		}
		return ops.AuditTx(ctx, tx, by, "ops.invoice.issuer", "invoices", map[string]any{"reason": reason, "name": req.Name, "address": req.Address, "tin": req.TIN, "email": req.Email})
	}); err != nil {
		s.opsDBFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
