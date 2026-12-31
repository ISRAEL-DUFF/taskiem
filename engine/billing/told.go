package billing

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/notices"
	"github.com/israel-duff/taskiem/engine/push"
)

// The plan, told to owners in the bell, which pushes it (docs/spec/
// chat-push.md, "What a phone shows"), beside the email of the same news:
// it does not wait for a mail server.

// planPage is where a plan is paid, on the web.
const planPage = "/settings/billing"

// planGroup keeps the news of an unpaid plan one item, the newest, until
// it is read or the plan is paid.
const planGroup = "plan:unpaid"

func planDay(t time.Time) string { return t.In(planZone).Format("2 January") }

var planZone = func() *time.Location {
	if l, err := time.LoadLocation("Africa/Lagos"); err == nil {
		return l
	}
	return time.FixedZone("WAT", 3600)
}()

// tellOwners puts what act did to the plan in the owners' bell.
func (s *Service) tellOwners(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, act string, sub *Subscription) error {
	n := notices.Notice{Kind: notices.Setup, Level: notices.Warning, Link: planPage, Group: planGroup}
	pay := []push.Button{{Label: "Pay", Link: planPage}}
	switch act {
	case ActDun:
		n.Title, n.Body = "Your Taskiem plan was not paid", "Pay by "+planDay(sub.graceEnd(s.Config))+", or your reports and automations pause."
		pay = append(pay, push.Button{Label: "See plan", Link: planPage})
	case ActDegrade:
		n.Title, n.Body = "Your reports and automations are paused", "Your Taskiem plan is not paid. Pay it to turn them back on."
	case ActCancel:
		n.Title, n.Body = "Your Taskiem plan has ended", "Your reports and automations are paused until you choose a plan."
		pay = []push.Button{{Label: "See plans", Link: planPage}}
	case ActOrdersSoon:
		n.Title, n.Body = "New orders stop on "+planDay(sub.ordersStop()), "Pay your plan to keep your shop taking orders."
		if sub.Status == StatusCancelled {
			n.Body, pay = "Choose a plan to keep your shop taking orders.", []push.Button{{Label: "See plans", Link: planPage}}
		}
	default:
		return nil
	}
	n.Many, n.Look = n.Title, &push.Look{Sign: push.SignCard, Buttons: pay}
	rows, err := tx.Query(ctx, `SELECT DISTINCT m.user_id FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.tenant_id = $1 AND m.role = 'owner' AND u.status = 'active'`, tenant)
	if err != nil {
		return err
	}
	owners, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	return notices.AddTx(ctx, tx, tenant, owners, n)
}

// planPaid clears the news of an unpaid plan, or one that ended, once the
// business is on a plan in good standing (saveSub), however it came to be:
// paid, chosen again, or given.
func planPaid(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE notifications SET read_at = now() WHERE tenant_id = $1 AND group_key = $2 AND read_at IS NULL`, tenant, planGroup)
	return err
}
