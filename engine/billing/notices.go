package billing

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/notices"
)

// Emails about a plan. Each is written down in billing_notices, once per
// kind and ref, and then sent to one address at a time: an address that
// fails is tried again alone, later and later, and given up after two days.

const (
	// noticeTries is after how many tries an address is given up: with
	// noticeWait, about two days.
	noticeTries = 14
	// noticeLease is how long whoever sends a notice has it to themselves.
	noticeLease = 10 * time.Minute
)

// noticeWait is how long after its nth try a notice is tried again.
func noticeWait(n int) time.Duration {
	return min(10*time.Minute<<min(n-1, 6), 6*time.Hour)
}

type notice struct{ kind, ref, subject, body string }

// PlanAlert is the kind of what owners are told in Taskiem about their plan.
const PlanAlert = "taskiem_plan"

const billingPath = "/settings/billing"

// howToPay is how an owner who is not at the web pays, for a notice that
// asks for it: the phone app has no Billing page.
func howToPay(kind string) string {
	switch kind {
	case "past_due", "degraded":
		return " You can also type pay in your chat with Taskiem."
	}
	return ""
}

// tellPaid tells the owners in Taskiem that their plan is paid, renewed or
// changed, and until when. Paying a late bill is told by its own notice.
func (s *Service) tellPaid(ctx context.Context, tx pgx.Tx, sub *Subscription, in Invoice) error {
	p, err := PlanByID(ctx, tx, sub.PlanID)
	if err != nil {
		return err
	}
	_, err = alerts.TellOwnersUnmailed(ctx, tx, sub.TenantID, alerts.Alert{Kind: PlanAlert, Dedup: "paid:" + in.Number, Group: "paid:" + in.Number,
		Level: notices.Success, Title: "Your Taskiem plan is paid", Body: "We received " + Naira(in.TotalKobo) + " for " + p.Name + ". It runs until " + sub.PeriodEnd.In(lagos).Format("2 Jan 2006") +
			". The bill is on the Billing page.", Link: billingPath})
	return err
}

// queueNotice tells the owners in Taskiem (their bell, their phone and the
// chat they linked) and writes the email down to be sent, each once per kind
// and ref. Without a mailer there is no email.
func (s *Service) queueNotice(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, n notice) error {
	if _, err := alerts.TellOwnersUnmailed(ctx, tx, tenant, alerts.Alert{Kind: PlanAlert, Dedup: n.kind + ":" + n.ref, Group: n.kind + ":" + n.ref,
		Title: strings.TrimPrefix(n.subject, "Taskiem: "), Body: n.body + howToPay(n.kind), Link: billingPath}); err != nil {
		return err
	}
	if s.Mailer == nil || s.From == "" {
		return nil
	}
	now := s.now()
	_, err := tx.Exec(ctx, `INSERT INTO billing_notices (tenant_id, kind, ref, subject, body, sent_at, sent_n, send_at) VALUES ($1, $2, $3, $4, $5, $6, 0, $6) ON CONFLICT DO NOTHING`,
		tenant, n.kind, n.ref, n.subject, n.body, now)
	return err
}

// notify emails who hears about the tenant's bills, once per kind and ref.
func (s *Service) notify(ctx context.Context, tenant uuid.UUID, kind, ref, subject, body string) {
	if err := s.tx(ctx, tenant, func(tx pgx.Tx) error {
		return s.queueNotice(ctx, tx, tenant, notice{kind, ref, subject, body})
	}); err != nil {
		s.log().Warn("billing: email", "tenant", tenant, "kind", kind, "err", err)
		return
	}
	s.sendSoon(ctx, tenant)
}

// sendSoon sends a tenant's notices now; what fails, the job tries again.
func (s *Service) sendSoon(ctx context.Context, tenant uuid.UUID) {
	if _, err := s.sendNotices(ctx, tenant); err != nil {
		s.log().Warn("billing: email", "tenant", tenant, "err", err)
	}
}

// sendWaiting sends the notices that are due to be tried again.
func (s *Service) sendWaiting(ctx context.Context) error {
	if s.Mailer == nil || s.From == "" {
		return nil
	}
	rows, err := s.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_billing_notices_due($1, 200)`, s.now())
	if err != nil {
		return err
	}
	due, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	var errs []error
	failed := 0
	for _, t := range due {
		// Three in a row: the mail server is down, and the rest wait for the
		// next tick rather than hold up billing.
		if failed == 3 {
			break
		}
		ok, err := s.sendNotices(ctx, t)
		errs = append(errs, err)
		if failed++; ok {
			failed = 0
		}
	}
	return errors.Join(errs...)
}

// sendNotices sends a tenant's notices that are due, and reports whether
// the mail server took any, or there was nothing for it.
func (s *Service) sendNotices(ctx context.Context, tenant uuid.UUID) (took bool, err error) {
	if s.Mailer == nil || s.From == "" {
		return true, nil
	}
	tried := false
	for {
		n, to, tries, err := s.takeNotice(ctx, tenant)
		if err != nil || n == nil {
			return took || !tried, err
		}
		body := n.body
		if s.PublicURL != "" {
			body += "\n\nBilling: " + s.PublicURL + "/settings/billing" +
				"\nSomething wrong with a bill? Ask a person at Taskiem: " + s.PublicURL + "/you/help"
		}
		left := slices.Clone(to)
		for _, addr := range to {
			tried = true
			msg := alerts.BuildEmail(s.From, []string{addr}, "[Taskiem] "+n.subject, body, n.kind+"-"+n.ref)
			if err := s.Mailer.Send(ctx, s.From, []string{addr}, msg); err != nil {
				s.log().Warn("billing: email", "tenant", tenant, "kind", n.kind, "err", err)
				continue
			}
			took = true
			left = slices.DeleteFunc(left, func(a string) bool { return a == addr })
			// Kept at once, so that nothing that fails after sends it to them again.
			if err := s.tx(ctx, tenant, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `UPDATE billing_notices SET left_to = array_remove(left_to, $4), sent_n = sent_n + 1, sent_at = $5 WHERE tenant_id = $1 AND kind = $2 AND ref = $3`,
					tenant, n.kind, n.ref, addr, s.now())
				return err
			}); err != nil {
				return took, err
			}
		}
		var again *time.Time
		if len(left) > 0 && tries < noticeTries {
			at := s.now().Add(noticeWait(tries))
			again = &at
		}
		if err := s.tx(ctx, tenant, func(tx pgx.Tx) error {
			return noticeAgain(ctx, tx, tenant, *n, again)
		}); err != nil {
			return took, err
		}
	}
}

// noticeAgain sets when a notice is tried again. Nil is never: its words
// and who it was for are forgotten.
func noticeAgain(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, n notice, at *time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE billing_notices SET send_at = $4, left_to = CASE WHEN $4::timestamptz IS NULL THEN NULL ELSE left_to END, body = CASE WHEN $4::timestamptz IS NULL THEN NULL ELSE body END
		WHERE tenant_id = $1 AND kind = $2 AND ref = $3`, tenant, n.kind, n.ref, at)
	return err
}

// takeNotice takes a tenant's next notice that is due, who it still goes to
// and which try this is; nil when there is none. One that is not true any
// more is dropped.
func (s *Service) takeNotice(ctx context.Context, tenant uuid.UUID) (out *notice, to []string, tries int, err error) {
	err = s.tx(ctx, tenant, func(tx pgx.Tx) error {
		all, err := billingTo(ctx, tx, tenant)
		if err != nil {
			return err
		}
		sub, err := loadSub(ctx, tx, tenant, false)
		if err != nil {
			return err
		}
		var closed bool
		if err := tx.QueryRow(ctx, `SELECT taskiem_closing_stands($1)`, tenant).Scan(&closed); err != nil {
			return err
		}
		for {
			var n notice
			now := s.now()
			err := tx.QueryRow(ctx, `UPDATE billing_notices SET send_at = $3, tries = tries + 1, left_to = COALESCE(left_to, $4)
				WHERE tenant_id = $1 AND (kind, ref) = (SELECT kind, ref FROM billing_notices WHERE tenant_id = $1 AND send_at <= $2 ORDER BY send_at LIMIT 1 FOR UPDATE SKIP LOCKED)
				RETURNING kind, ref, COALESCE(subject, ''), COALESCE(body, ''), left_to, tries`, tenant, now, now.Add(noticeLease), all).Scan(&n.kind, &n.ref, &n.subject, &n.body, &to, &tries)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			if n.holds(sub, closed) {
				out = &n
				return nil
			}
			if err := noticeAgain(ctx, tx, tenant, n, nil); err != nil {
				return err
			}
		}
	})
	return out, to, tries, err
}

// holds reports whether what a notice asks for is still so: the plan was not
// paid since, nor the business closed.
func (n notice) holds(sub *Subscription, closed bool) bool {
	switch n.kind {
	case "past_due":
		return !closed && sub != nil && sub.Status == StatusPastDue
	case "degraded":
		return !closed && sub != nil && sub.Status == StatusDegraded
	case "orders_soon":
		return !closed && sub != nil && (sub.Status == StatusDegraded || sub.Status == StatusCancelled)
	}
	return true
}

// noAddress is an address Taskiem made up for someone who gave none.
func noAddress(email string) bool { return strings.HasSuffix(email, ".taskiem.invalid") }
