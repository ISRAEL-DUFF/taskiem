package invoicing

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// A payment's preview (docs/spec/app-finishing-touches.md, items 2 and 3):
// before "Someone paid" records anything, what the money will pay: the
// customer's open invoices oldest first (or the ones chosen first), each
// taking what it still owes until the money runs out, the rest kept as
// their credit. It is what matching.CountCustomer will do with the same
// money and the same order, so the sheet says what happens.

// PlannedPart is one invoice a payment will pay: how much of it, and
// whether that pays it in full.
type PlannedPart struct {
	InvoiceID   uuid.UUID `json:"invoice_id"`
	Number      string    `json:"number"`
	Description string    `json:"description"`
	DueOn       string    `json:"due_on,omitempty"`
	DueTime     string    `json:"due_time,omitempty"`
	DaysLate    int       `json:"days_late"`
	Late        bool      `json:"late,omitempty"`
	// DueKobo is what the invoice still owes before this payment.
	DueKobo  int64 `json:"due_kobo"`
	PaysKobo int64 `json:"pays_kobo"`
	Full     bool  `json:"full"`
}

// PaymentPlan is what a payment of AmountKobo will do: the invoices it
// pays, what is still owed after it, and what of it is kept as credit.
type PaymentPlan struct {
	CustomerID string        `json:"customer_id"`
	AmountKobo int64         `json:"amount_kobo"`
	OwedKobo   int64         `json:"owed_kobo"` // before the payment
	Parts      []PlannedPart `json:"parts"`
	// Open are the customer's open invoices this payment doesn't reach,
	// to be chosen instead.
	Open []PlannedPart `json:"open"`
	// LeftKobo is what they still owe after it.
	LeftKobo int64 `json:"left_kobo"`
	// CreditKobo is what of this payment is kept as their credit.
	CreditKobo int64 `json:"credit_kobo"`
}

// PlanPayment previews a payment of amount from a customer: their open
// invoices in the order first gives (invoice ids, chosen), then oldest
// first, each paid what it still owes until the money runs out.
func (s *Invoices) PlanPayment(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, customer string, amount int64, first []uuid.UUID) (PaymentPlan, error) {
	if amount <= 0 {
		return PaymentPlan{}, invalid("the amount must be more than ₦0")
	}
	open, err := s.OpenInvoicesOf(ctx, tx, tenant, customer)
	if err != nil {
		return PaymentPlan{}, err
	}
	open = FirstInvoices(open, first)
	now := s.now()
	plan := PaymentPlan{CustomerID: customer, AmountKobo: amount, Parts: []PlannedPart{}, Open: []PlannedPart{}}
	left := amount
	for _, x := range open {
		plan.OwedKobo += x.DueKobo
		desc := ""
		if len(x.Lines) > 0 {
			desc = x.Lines[0].Description
		}
		p := PlannedPart{InvoiceID: x.ID, Number: x.Number, Description: desc, DueOn: x.DueOn, DueTime: x.DueTime, Late: DuePast(x.DueOn, x.DueTime, now), DueKobo: x.DueKobo}
		p.DaysLate, _ = lateness(lagosToday(now), x.DueOn)
		if pays := min(left, x.DueKobo); pays > 0 {
			p.PaysKobo, p.Full = pays, pays == x.DueKobo
			left -= pays
			plan.Parts = append(plan.Parts, p)
			continue
		}
		if x.DueKobo > 0 {
			plan.Open = append(plan.Open, p)
		}
	}
	plan.CreditKobo = left
	plan.LeftKobo = plan.OwedKobo - (amount - left)
	return plan, nil
}

// FirstInvoices puts the invoices whose ids are in first at the front, in
// first's order, the rest after them in their own order.
func FirstInvoices(list []Invoice, first []uuid.UUID) []Invoice {
	if len(first) == 0 {
		return list
	}
	out := make([]Invoice, 0, len(list))
	for _, id := range first {
		if i := slices.IndexFunc(list, func(x Invoice) bool { return x.ID == id }); i >= 0 {
			out = append(out, list[i])
		}
	}
	for _, x := range list {
		if !slices.Contains(first, x.ID) {
			out = append(out, x)
		}
	}
	return out
}
