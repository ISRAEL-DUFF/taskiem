package billing

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// What Taskiem's staff change of a business's plan, from its page in the
// operator console or the CLI (docs/operator-console.md#plans-trials-and-limits).
// None of it charges anyone.

// MaxTrialExtension is how many days staff may add to a trial, in all.
const MaxTrialExtension = 14

// Grant puts a tenant on a plan without payment (design partners, comps),
// until a time or indefinitely. Operators only (taskiem billing grant).
func (s *Service) Grant(ctx context.Context, tenant uuid.UUID, planID string, until *time.Time, by string) error {
	err := s.tx(ctx, tenant, func(tx pgx.Tx) error { return s.GrantTx(ctx, tx, tenant, planID, until, by, nil) })
	if err == nil {
		s.Store.ForgetLimits(tenant)
	}
	return err
}

// GrantTx is Grant in a transaction that has the tenant in scope; detail
// (why, who asked) joins what is recorded, and is given what changed, for
// the platform's own record. The caller calls ForgetLimits
// once it is committed.
//
// When it ends, the tenant goes back to the plan it had chosen, not to the
// price of the one it was given; to the plan it had free with no end, still
// free; or, when it had cancelled, it ends. Only one that never had a plan of
// its own is invoiced for the one it was given, as at the end of a trial.
func (s *Service) GrantTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, planID string, until *time.Time, by string, detail map[string]any) error {
	if s.Config == nil {
		return errors.New("billing: no plans config loaded")
	}
	if err := topLevel(ctx, tx, tenant); err != nil {
		return err
	}
	p, err := PlanByID(ctx, tx, planID)
	if err != nil {
		return err
	}
	now := s.now()
	if until != nil && !until.After(now) {
		return fmt.Errorf("%w: the end date must be in the future", ErrInvalid)
	}
	sub, err := loadSub(ctx, tx, tenant, true)
	if err != nil {
		return err
	}
	was := map[string]any{}
	if sub == nil {
		sub = &Subscription{TenantID: tenant, Interval: IntervalMonthly}
	} else {
		was["from"], was["from_status"] = sub.PlanID, sub.Status
		if err := cardIdle(ctx, tx, tenant); err != nil {
			return err
		}
	}
	// What it paid for, or its trial, is never cut short: remembered through
	// however many plans it is given one after another.
	switch sub.Status {
	case StatusActive:
		to := sub.PeriodEnd // a copy: PeriodEnd changes below
		sub.PaidUntil = &to
	case StatusTrial:
		sub.PaidUntil = sub.TrialEnd
	}
	if to := sub.PaidUntil; until != nil && to != nil && until.Before(*to) {
		return fmt.Errorf("%w: what it has already (paid for, or its trial) runs to %s: choose that day or later", ErrInvalid, to.In(lagos).Format("2 January 2006"))
	}
	next, interval, thenFree := sub.PendingPlanID, sub.PendingInterval, sub.CompThenFree
	switch {
	case sub.Status == StatusComped && sub.CompUntil == nil && until != nil && sub.PlanID != p.ID:
		// Free with no end, on another plan: that is what it goes back to.
		// The same plan until a day is how a plan with no end gets one.
		next, interval, thenFree = sub.PlanID, sub.Interval, true
	case sub.Status == StatusComped:
		// As settled when it was first given one.
	case next == "":
		next, interval = sub.PlanID, sub.Interval
	}
	if until == nil && thenFree || next == InternalPlanID && !thenFree {
		next, interval, thenFree = "", "", false
	}
	ends := sub.CancelAtPeriodEnd || sub.Status == StatusCancelled
	end := PeriodEnd(now, IntervalMonthly)
	if until != nil {
		end = *until
	}
	sub.PlanID, sub.Status, sub.PeriodStart, sub.PeriodEnd, sub.CompUntil = p.ID, StatusComped, now, end, until
	sub.PastDueSince, sub.DunningAttempts, sub.CancelAtPeriodEnd = nil, 0, ends && until != nil
	sub.PendingPlanID, sub.PendingInterval, sub.CompThenFree = next, interval, thenFree
	// Open invoices are forgiven: the operator decided.
	if err := s.voidOpen(ctx, tx, sub, "comped by the operator"); err != nil {
		return err
	}
	sub.Schedule(s.Config)
	if err := saveSub(ctx, tx, sub, by); err != nil {
		return err
	}
	out := map[string]any{"plan": p.ID}
	maps.Copy(out, was)
	if until != nil {
		out["until"] = *until
	}
	switch {
	case until == nil:
	case sub.CancelAtPeriodEnd:
		out["then"] = "ends"
	case next != "":
		out["then"], out["then_free"] = next, thenFree
	}
	both(out, detail)
	return audit(ctx, tx, tenant, "system", by, "billing.grant", p.ID, out)
}

// ExtendTrialTx gives a trial more days, at most MaxTrialExtension in all,
// and returns when it ends now. A trial that ended with nothing ever paid
// starts again for those days, and its unpaid invoice is dropped.
func (s *Service) ExtendTrialTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, days int, by string, detail map[string]any) (time.Time, error) {
	if s.Config == nil {
		return time.Time{}, errors.New("billing: no plans config loaded")
	}
	if err := topLevel(ctx, tx, tenant); err != nil {
		return time.Time{}, err
	}
	sub, err := loadSub(ctx, tx, tenant, true)
	if err != nil {
		return time.Time{}, err
	}
	if sub == nil {
		return time.Time{}, fmt.Errorf("%w: it has no subscription", ErrConflict)
	}
	now := s.now()
	from := now
	switch sub.Status {
	case StatusTrial:
		if sub.TrialEnd != nil && sub.TrialEnd.After(now) {
			from = *sub.TrialEnd
		}
	case StatusPastDue, StatusDegraded:
		var paid bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM invoices WHERE tenant_id = $1 AND status = 'paid')`, tenant).Scan(&paid); err != nil {
			return time.Time{}, err
		}
		if paid {
			return time.Time{}, fmt.Errorf("%w: it is past its trial: it has paid for a plan", ErrConflict)
		}
		if err := cardIdle(ctx, tx, tenant); err != nil {
			return time.Time{}, err
		}
		if err := s.voidOpen(ctx, tx, sub, "its trial was extended"); err != nil {
			return time.Time{}, err
		}
		sub.PeriodStart = now
	default:
		return time.Time{}, fmt.Errorf("%w: it is not on a trial (%s)", ErrConflict, sub.Status)
	}
	if days < 1 || sub.TrialExtended+days > MaxTrialExtension {
		return time.Time{}, fmt.Errorf("%w: a trial is extended by at most %d days in all, and this one has had %d", ErrInvalid, MaxTrialExtension, sub.TrialExtended)
	}
	was := sub.Status
	end := from.AddDate(0, 0, days)
	sub.Status, sub.TrialEnd, sub.PeriodEnd = StatusTrial, &end, end
	sub.PastDueSince, sub.DunningAttempts = nil, 0
	sub.TrialExtended += days
	sub.Schedule(s.Config)
	if err := saveSub(ctx, tx, sub, by); err != nil {
		return end, err
	}
	out := map[string]any{"days": days, "trial_end": end, "from_status": was}
	both(out, detail)
	return end, audit(ctx, tx, tenant, "system", by, "billing.trial.extend", sub.PlanID, out)
}

// SetNextPlanTx moves a tenant to another plan without charging it: at once
// on a trial, else from its next invoice (when returns that day; nil: now).
// Choosing the plan an active one is on undoes a change that waits. For a
// plan given free until a day it sets what is paid for after that day.
func (s *Service) SetNextPlanTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, planID, by string, detail map[string]any) (when *time.Time, err error) {
	if err := topLevel(ctx, tx, tenant); err != nil {
		return nil, err
	}
	to, err := PlanByID(ctx, tx, planID)
	if errors.Is(err, ErrNotFound) || err == nil && (!to.Active || to.ID == InternalPlanID) {
		return nil, fmt.Errorf("%w: there is no plan %q", ErrInvalid, planID)
	}
	if err != nil {
		return nil, err
	}
	sub, err := loadSub(ctx, tx, tenant, true)
	if err != nil {
		return nil, err
	}
	if sub == nil {
		return nil, fmt.Errorf("%w: it has no subscription", ErrConflict)
	}
	was := sub.PlanID
	switch sub.Status {
	case StatusTrial:
	case StatusActive:
		when = &sub.PeriodEnd
	case StatusComped:
		if sub.CompUntil == nil {
			return nil, fmt.Errorf("%w: its plan is free with no end, so nothing comes next: give it another plan instead", ErrConflict)
		}
		if sub.CompThenFree {
			return nil, fmt.Errorf("%w: after this it goes back to its own plan, free with no end: give it another plan instead", ErrConflict)
		}
		when = sub.CompUntil
	case StatusCancelled:
		return nil, fmt.Errorf("%w: its plan has ended: its owner chooses one on the Billing page", ErrConflict)
	default:
		return nil, fmt.Errorf("%w: its plan is unpaid: its owner pays the open invoice first, or give it a plan free until a date", ErrConflict)
	}
	if sub.CancelAtPeriodEnd {
		return nil, fmt.Errorf("%w: its owner has cancelled it: they undo that on the Billing page", ErrConflict)
	}
	if to.ID != sub.PlanID {
		blockers, err := s.blockers(ctx, tx, tenant, to)
		if err != nil {
			return nil, err
		}
		if len(blockers) > 0 {
			return nil, &DowngradeError{Plan: to.Name, Blockers: blockers}
		}
	}
	switch {
	case when == nil:
		sub.PlanID, sub.PendingPlanID, sub.PendingInterval = to.ID, "", ""
	case to.ID == sub.PlanID && sub.Status == StatusActive:
		sub.PendingPlanID, sub.PendingInterval = "", ""
	default:
		if sub.PendingPlanID != "" {
			was = sub.PendingPlanID
		}
		if sub.PendingInterval == "" {
			sub.PendingInterval = sub.Interval
		}
		sub.PendingPlanID = to.ID
	}
	if err := saveSub(ctx, tx, sub, by); err != nil {
		return nil, err
	}
	out := map[string]any{"from": was, "to": to.ID, "effective": "now"}
	if when != nil {
		out["effective"], out["at"] = "period_end", *when
	}
	both(out, detail)
	return when, audit(ctx, tx, tenant, "system", by, "billing.plan.change", to.ID, out)
}

// Tell emails the tenant's owners, once for ref.
func (s *Service) Tell(ctx context.Context, tenant uuid.UUID, kind, ref, subject, body string) {
	s.notify(ctx, tenant, kind, ref, subject, body)
}

// topLevel refuses a tenant that does not exist, or runs on its partner's
// plan.
func topLevel(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	var parent *uuid.UUID
	err := tx.QueryRow(ctx, `SELECT parent_id FROM tenants WHERE id = $1`, tenant).Scan(&parent)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return fmt.Errorf("tenant %s: %w", tenant, ErrNotFound)
	case err == nil && parent != nil:
		return fmt.Errorf("%w: a sub-tenant runs on its partner's plan", ErrInvalid)
	}
	return err
}

// lagos is where staff and owners read dates.
var lagos = time.FixedZone("WAT", 60*60)

// cardIdle refuses while a saved card is being charged for an invoice about
// to be dropped: the bank has not answered, and the money would be taken for
// nothing. A checkout someone only opened does not count: one that is paid
// after all raises a money alarm (settle).
func cardIdle(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	var busy bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM billing_payments WHERE tenant_id = $1 AND method = 'authorization' AND status = 'pending')`, tenant).Scan(&busy); err != nil {
		return err
	}
	if busy {
		return fmt.Errorf("%w: its card is being charged for the open invoice now: wait for the bank's answer, and try again", ErrConflict)
	}
	return nil
}

// voidOpen drops a subscription's unpaid invoices, and gives back the credit
// a renewal among them had used (a checkout's is only used once paid). The
// caller saves sub.
func (s *Service) voidOpen(ctx context.Context, tx pgx.Tx, sub *Subscription, why string) error {
	rows, err := tx.Query(ctx, `UPDATE invoices SET status = 'void', closed_reason = $2 WHERE tenant_id = $1 AND status = 'open' RETURNING `+invCols, sub.TenantID, why)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, scanInvoice)
	if err != nil {
		return err
	}
	for _, in := range list {
		if _, later := in.Meta["credit_left_kobo"]; later {
			continue
		}
		for _, l := range in.Lines {
			if l.Kind == "credit" {
				sub.CreditKobo += -l.AmountKobo - Compute(in.Lines, in.VATRateBP).CreditLeft
			}
		}
	}
	return nil
}

// voidBegun drops what a business only began to pay for, once its period has
// ended: that invoice counts the time and the credit that were left then,
// which are used now. Paid after all, it is owed back (settle).
func voidBegun(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE invoices SET status = 'void', closed_reason = 'its period ended before it was paid' WHERE tenant_id = $1 AND status = 'open' AND meta ? 'credit_left_kobo'`, tenant)
	return err
}

// both puts why (detail) in the business's record, and what changed in
// detail for the platform's.
func both(out, detail map[string]any) {
	maps.Copy(out, detail)
	if detail != nil {
		maps.Copy(detail, out)
	}
}
