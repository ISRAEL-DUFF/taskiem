package billing

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
)

// What Taskiem's staff do with its own invoices from the operator console
// (docs/operator-console.md#invoices). None of it charges anyone.

// Begun reports whether an unpaid invoice is one a business only began to
// pay, choosing a plan (Checkout, ChangePlan): nobody owes it.
func (in Invoice) Begun() bool {
	_, ok := in.Meta["credit_left_kobo"]
	return ok && in.Status == "open"
}

// Instead is what follows an invoice that a business owes and staff cancel:
// its plan ends, or another invoice takes its place.
type Instead struct {
	End            bool
	Plan, Interval string
	// Without are lines of the first, for extra use, to leave out, from 0.
	Without []int
}

// CancelInvoiceTx cancels an unpaid invoice, in a transaction that has the
// tenant in scope. One a business owes needs an Instead: without the invoice
// it could never pay, and its plan would stay unpaid for good. The invoice
// that takes its place is for the same time, with the extra use of the
// first, and the business has the full grace again to pay it. The caller
// calls ForgetLimits once it is committed.
func (s *Service) CancelInvoiceTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, then *Instead, by string, detail map[string]any) (*Invoice, error) {
	if s.Config == nil {
		return nil, errors.New("billing: no plans config loaded")
	}
	sub, err := loadSub(ctx, tx, tenant, true)
	if err != nil {
		return nil, err
	}
	in, err := InvoiceByID(ctx, tx, tenant, id)
	if err != nil {
		return nil, err
	}
	if in.Status != "open" {
		return nil, fmt.Errorf("%w: invoice %s is %s already", ErrConflict, in.Number, map[string]string{"paid": "paid", "void": "cancelled"}[in.Status])
	}
	if err := cardIdle(ctx, tx, tenant); err != nil {
		return nil, err
	}
	out := map[string]any{"invoice": in.Number, "total_kobo": in.TotalKobo}
	owed := sub != nil && sub.Unpaid() && !in.Begun()
	if !owed {
		if then != nil {
			return nil, fmt.Errorf("%w: nobody owes this invoice, so nothing takes its place", ErrInvalid)
		}
		if _, err := tx.Exec(ctx, `UPDATE invoices SET status = 'void', closed_reason = 'cancelled by Taskiem' WHERE tenant_id = $1 AND id = $2`, tenant, id); err != nil {
			return nil, err
		}
		both(out, detail)
		return nil, audit(ctx, tx, tenant, "system", by, "billing.invoice.cancel", in.Number, out)
	}
	if then == nil || then.End == (then.Plan != "") {
		return nil, fmt.Errorf("%w: say what follows: its plan ends, or it gets another invoice", ErrInvalid)
	}
	if err := s.voidOpen(ctx, tx, sub, "cancelled by Taskiem"); err != nil {
		return nil, err
	}
	var next *Invoice
	if then.End {
		sub.Status, sub.CancelAtPeriodEnd = StatusCancelled, false
		sub.PendingPlanID, sub.PendingInterval = "", ""
		out["then"] = "ends"
	} else {
		if next, err = s.replaceInvoice(ctx, tx, sub, in, *then); err != nil {
			return nil, err
		}
		out["then"], out["plan"], out["interval"], out["new_total_kobo"] = next.Number, next.PlanID, next.Interval, next.TotalKobo
		for _, k := range then.Without {
			left, _ := out["left_out"].([]string)
			out["left_out"] = append(left, in.Lines[k].Description)
		}
	}
	sub.Schedule(s.Config)
	if err := saveSub(ctx, tx, sub, by); err != nil {
		return nil, err
	}
	both(out, detail)
	return next, audit(ctx, tx, tenant, "system", by, "billing.invoice.cancel", in.Number, out)
}

// Unpaid reports whether the plan is unpaid: in its grace, or past it.
func (s *Subscription) Unpaid() bool {
	return s.Status == StatusPastDue || s.Status == StatusDegraded
}

func (s *Service) replaceInvoice(ctx context.Context, tx pgx.Tx, sub *Subscription, old Invoice, to Instead) (*Invoice, error) {
	interval, err := validInterval(to.Interval)
	if err != nil {
		return nil, err
	}
	p, err := PlanByID(ctx, tx, to.Plan)
	if errors.Is(err, ErrNotFound) || err == nil && (!p.Active && p.ID != old.PlanID || p.ID == InternalPlanID) {
		return nil, fmt.Errorf("%w: there is no plan %q", ErrInvalid, to.Plan)
	}
	if err != nil {
		return nil, err
	}
	if p.ID != sub.PlanID {
		blockers, err := s.blockers(ctx, tx, sub.TenantID, p)
		if err != nil {
			return nil, err
		}
		if len(blockers) > 0 {
			return nil, &DowngradeError{Plan: p.Name, Blockers: blockers}
		}
	}
	now := s.now()
	start, end := old.PeriodStart, PeriodEnd(old.PeriodStart, interval)
	lines := []Line{planLine(p, interval, start, end)}
	for _, k := range to.Without {
		if k < 0 || k >= len(old.Lines) || !old.Lines[k].Extra() {
			return nil, fmt.Errorf("%w: only a line for extra use can be left out", ErrInvalid)
		}
	}
	for k, l := range old.Lines {
		if l.Extra() && !slices.Contains(to.Without, k) {
			lines = append(lines, l)
		}
	}
	if sub.CreditKobo > 0 {
		lines = append(lines, Line{Kind: "credit", Description: "Credit from earlier changes", Quantity: 1, UnitKobo: -sub.CreditKobo, AmountKobo: -sub.CreditKobo})
	}
	in, left, err := s.issue(ctx, tx, sub, old.Kind, p, interval, start, end, lines, map[string]any{"replaces": old.Number})
	if err != nil {
		return nil, err
	}
	sub.CreditKobo = left
	sub.PlanID, sub.Interval, sub.PendingPlanID, sub.PendingInterval = p.ID, interval, "", ""
	sub.PeriodStart, sub.PeriodEnd = start, end
	if in.Status == "paid" {
		sub.Activate(start, end, interval, now)
		return &in, nil
	}
	sub.Status = StatusActive // MarkPastDue starts from a good standing
	sub.MarkPastDue(now)
	return &in, nil
}

// Extra reports whether a line is for use beyond the plan.
func (l Line) Extra() bool { return l.Kind == "whatsapp_overage" || l.Kind == "ai_overage" }

// ErrNoMail is that this Taskiem sends no billing email.
var ErrNoMail = fmt.Errorf("%w: this Taskiem has no email set up to send from", ErrConflict)

// ErrSentJustNow is that the same was emailed a moment ago.
var ErrSentJustNow = fmt.Errorf("%w: it was emailed less than 10 minutes ago", ErrConflict)

// billingTo is who hears about a tenant's bills: its owners, and the address
// it gave for them.
func billingTo(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]string, error) {
	to, err := ownerEmails(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	to = slices.DeleteFunc(to, noAddress)
	var also string
	err = tx.QueryRow(ctx, `SELECT COALESCE(billing_email, '') FROM subscriptions WHERE tenant_id = $1`, tenant).Scan(&also)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	for _, x := range to {
		if strings.EqualFold(x, also) {
			also = ""
		}
	}
	if also != "" {
		to = append(to, also)
	}
	return to, nil
}

// SendInvoiceTx emails an invoice, as a PDF, to who hears about the
// tenant's bills, and says to how many. It is sent inside the transaction:
// one that fails leaves no record of being sent. The same one is not sent
// twice within 10 minutes.
func (s *Service) SendInvoiceTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, by string, detail map[string]any) (int, error) {
	if s.Mailer == nil || s.From == "" {
		return 0, ErrNoMail
	}
	in, err := InvoiceByID(ctx, tx, tenant, id)
	if err != nil {
		return 0, err
	}
	raw, err := in.PDF()
	if err != nil {
		return 0, err
	}
	how := "It is due on " + in.DueAt.In(lagos).Format("2 January 2006") + ". Pay it on the Billing page."
	switch {
	case in.Status == "paid":
		how = "It is paid. Nothing is owed for it."
	case in.Status == "void":
		how = "It was cancelled. Nothing is owed for it."
	case in.Begun():
		how = "It is for a plan you chose and have not paid for. Nothing is owed until you pay."
	}
	return s.sendPaper(ctx, tx, tenant, "invoice_copy", in.Number, "Taskiem invoice "+in.Number,
		fmt.Sprintf("Here is invoice %s for %s.\n\n%s", in.Number, Naira(in.TotalKobo), how), raw, by, "billing.invoice.send", detail)
}

// sendPaper emails a tenant's owners, with a PDF unless raw is nil.
func (s *Service) sendPaper(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, kind, number, subject, body string, raw []byte, by, action string, detail map[string]any) (int, error) {
	// One at a time, so that two clicks send one.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, kind+"/"+number); err != nil {
		return 0, err
	}
	now := s.now()
	var recent bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM billing_notices WHERE tenant_id = $1 AND kind = $2 AND ref LIKE $3 || '/%' AND sent_at > $4)`,
		tenant, kind, number, now.Add(-10*time.Minute)).Scan(&recent); err != nil {
		return 0, err
	}
	if recent {
		return 0, ErrSentJustNow
	}
	to, err := billingTo(ctx, tx, tenant)
	if err != nil {
		return 0, err
	}
	if len(to) == 0 {
		return 0, fmt.Errorf("%w: nobody in this business has an email address", ErrConflict)
	}
	ref := fmt.Sprintf("%s/%d", number, now.UnixNano())
	if _, err := tx.Exec(ctx, `INSERT INTO billing_notices (tenant_id, kind, ref, sent_at, subject, sent_n) VALUES ($1, $2, $3, $4, $5, $6)`, tenant, kind, ref, now, subject, len(to)); err != nil {
		return 0, err
	}
	out := map[string]any{"number": number, "to": len(to)}
	both(out, detail)
	if err := audit(ctx, tx, tenant, "system", by, action, number, out); err != nil {
		return 0, err
	}
	if s.PublicURL != "" {
		body += "\n\nBilling: " + s.PublicURL + "/settings/billing"
	}
	mail := alerts.Mail{From: s.From, To: to, Subject: "[Taskiem] " + subject, Body: body, ID: kind + "-" + strings.ReplaceAll(ref, "/", "-")}
	if raw != nil {
		mail.Files = []alerts.Attachment{{Name: number + ".pdf", Type: "application/pdf", Data: raw}}
	}
	msg := alerts.BuildEmailWith(mail)
	if err := s.Mailer.Send(ctx, s.From, to, msg); err != nil {
		s.log().Warn("billing: email", "tenant", tenant, "kind", kind, "err", err)
		return 0, fmt.Errorf("%w: the email server did not take it: try again, or tell an engineer", ErrConflict)
	}
	return len(to), nil
}
