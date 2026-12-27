package runtime

import "time"

// OrdersAfterUnpaid is how long after a plan went unpaid (its renewal
// date, or the end of a cancelled one) customers' orders, bookings and
// payments keep starting their workflows. The business's withdrawals
// never stop: the money is its own (docs/billing.md#an-unpaid-plan).
const OrdersAfterUnpaid = 30 * 24 * time.Hour

// WhenUnpaid is what a start does on a plan that refuses new runs. The
// code that starts the run sets it, from what it is starting, and never
// from anything a request says.
type WhenUnpaid int

const (
	// UnpaidRefused: refused. Reports, automations, and every run a person,
	// an API key, a webhook or a schedule starts.
	UnpaidRefused WhenUnpaid = iota
	// UnpaidUntilOrdersStop: starts until orders stop (OrdersStop): a
	// customer's payment, an order from another tool or a linked business.
	UnpaidUntilOrdersStop
	// UnpaidAlways: always starts: the business's own money going to its
	// bank, and an order its page already took from a customer, who is
	// never left waiting on it.
	UnpaidAlways
)

// OrdersStop is when customers' orders stop on an unpaid plan; zero when
// the plan is not unpaid.
func (l Limits) OrdersStop() time.Time {
	if !l.BillingRefusesRuns() || l.unpaidSince.IsZero() {
		return time.Time{}
	}
	return l.unpaidSince.Add(OrdersAfterUnpaid)
}

// OrdersStopped reports whether, at now, an unpaid plan no longer takes
// customers' orders.
func (l Limits) OrdersStopped(now time.Time) bool {
	return l.BillingRefusesRuns() && !now.Before(l.OrdersStop())
}

// refusesUnpaid is the refusal of req on an unpaid plan, or nil. taken is
// when what req is about came in.
func (l Limits) refusesUnpaid(req StartRequest, now time.Time) error {
	if !l.BillingRefusesRuns() || req.Fork != nil || req.Parent != nil || req.WhenUnpaid == UnpaidAlways {
		// A fork finishes work already started, and so does a subflow: the
		// run that starts it was let through, or was running before.
		return nil
	}
	if !req.TakenAt.IsZero() {
		now = req.TakenAt
	}
	stopped := l.OrdersStopped(now)
	if req.WhenUnpaid == UnpaidUntilOrdersStop && !stopped {
		return nil
	}
	msg := "Your Taskiem plan is unpaid, so your reports and automations are paused. Customer orders and withdrawals still work. Pay the open invoice on the Billing page to turn everything back on."
	if l.billing == "cancelled" {
		msg = "Your Taskiem plan has ended, so your reports and automations are paused. Customer orders and withdrawals still work. Choose a plan on the Billing page to turn everything back on."
	}
	if stopped {
		msg = "Your Taskiem plan is unpaid, so only withdrawals still work. Pay the open invoice on the Billing page to turn everything back on."
		if l.billing == "cancelled" {
			msg = "Your Taskiem plan has ended, so only withdrawals still work. Choose a plan on the Billing page to turn everything back on."
		}
	}
	return &LimitError{Limit: "billing", Code: "billing_degraded", Message: msg}
}

// NotStarted is the note kept on what a refused start was for.
func (e *LimitError) NotStarted() string {
	if e.Limit == "billing" {
		return "Not started: your Taskiem plan is unpaid."
	}
	return "Not started: the plan's limit " + e.Limit + " was reached."
}
