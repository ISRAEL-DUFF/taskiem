package billing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/moneywatch"
)

// Sending a business its money back (docs/operator-console.md#payments-to-taskiem,
// decision 0093). A refund is asked of the payment company once. When its
// answer is lost it is looked for there, and never asked for again: what
// cannot be found is for a person to look at.

// PaymentBack is a refund.
type PaymentBack struct {
	ID         uuid.UUID  `json:"id"`
	Payment    uuid.UUID  `json:"payment_id"`
	AmountKobo int64      `json:"amount_kobo"`
	Currency   string     `json:"currency"`
	Way        string     `json:"way"`   // provider, hand
	State      string     `json:"state"` // sending, sent, done, failed, unknown
	Says       string     `json:"says"`
	Reason     string     `json:"reason"`
	AskedBy    string     `json:"asked_by"`
	ApprovedBy string     `json:"approved_by"`
	At         time.Time  `json:"at"`
	EndedAt    *time.Time `json:"ended_at"`
	EndedBy    string     `json:"ended_by"`
	ProviderID string     `json:"provider_ref"`
	begun      *time.Time
}

const backCols = `id, payment_id, amount_kobo, currency, way, state, COALESCE(provider_says, ''), reason, asked_by, approved_by, made_at, ended_at, COALESCE(ended_by, ''), COALESCE(provider_ref, ''), begun_at`

func scanBack(r pgx.CollectableRow) (PaymentBack, error) {
	var b PaymentBack
	err := r.Scan(&b.ID, &b.Payment, &b.AmountKobo, &b.Currency, &b.Way, &b.State, &b.Says, &b.Reason, &b.AskedBy, &b.ApprovedBy, &b.At, &b.EndedAt, &b.EndedBy, &b.ProviderID, &b.begun)
	return b, err
}

// key is the refund's name at the payment company.
func (b PaymentBack) key() string { return "tkr-" + b.ID.String() }

// RefundsOf lists a payment's refunds, the newest first.
func RefundsOf(ctx context.Context, tx pgx.Tx, tenant, payment uuid.UUID) ([]PaymentBack, error) {
	rows, err := tx.Query(ctx, `SELECT `+backCols+` FROM billing_refunds WHERE tenant_id = $1 AND payment_id = $2 ORDER BY made_at DESC, id`, tenant, payment)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanBack)
}

// Paid is a payment with what of it is whose.
type Paid struct {
	Payment
	ProviderTxn string `json:"-"`
	Currency    string `json:"currency"`
	// PaidKobo is what came, AppliedKobo what an invoice used of it,
	// RefundedKobo what went back or is on its way, OwedKobo the rest.
	PaidKobo     int64 `json:"paid_kobo"`
	AppliedKobo  int64 `json:"applied_kobo"`
	RefundedKobo int64 `json:"refunded_kobo"`
	OwedKobo     int64 `json:"owed_kobo"`
}

// PaidByID reads one payment; locked, nobody else sends any of it back
// meanwhile.
func PaidByID(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, lock bool) (Paid, error) {
	var p Paid
	q := `SELECT ` + payCols + ` FROM billing_payments WHERE tenant_id = $1 AND id = $2`
	if lock {
		q += ` FOR UPDATE`
	}
	var err error
	if p.Payment, err = scanPayment(tx.QueryRow(ctx, q, tenant, id)); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = fmt.Errorf("payment %s: %w", id, ErrNotFound)
		}
		return p, err
	}
	err = tx.QueryRow(ctx, `SELECT COALESCE(p.provider_txn, ''), COALESCE(p.paid_currency, 'NGN'), b.paid, b.applied, b.refunded, b.owed
		FROM billing_payments p, taskiem_billing_back(p.id) b WHERE p.id = $1`, id).Scan(&p.ProviderTxn, &p.Currency, &p.PaidKobo, &p.AppliedKobo, &p.RefundedKobo, &p.OwedKobo)
	return p, err
}

// CanRefund says why a payment cannot be sent back through its payment
// company; nil when it can.
func (s *Service) CanRefund(p Paid) error {
	prov, err := s.provider(p.Provider)
	if err != nil {
		return fmt.Errorf("%w: this Taskiem has no key for the company that took it", ErrConflict)
	}
	if _, ok := prov.(Refunder); !ok {
		return fmt.Errorf("%w: the company that took it sends nothing back by itself", ErrConflict)
	}
	if p.Currency != "NGN" {
		return fmt.Errorf("%w: it was not paid in naira", ErrConflict)
	}
	return nil
}

// Back is a refund two of the staff agreed to.
type Back struct {
	Payment    uuid.UUID
	AmountKobo int64
	// ByHand: someone sent it already, by a transfer or on the company's
	// dashboard.
	ByHand                      bool
	Reason, AskedBy, ApprovedBy string
}

// CheckBack refuses a refund that is not owed.
func (s *Service) CheckBack(p Paid, b Back) error {
	switch {
	case b.AmountKobo <= 0:
		return fmt.Errorf("%w: say how much goes back", ErrInvalid)
	case p.OwedKobo == 0 && p.AppliedKobo > 0:
		return fmt.Errorf("%w: it paid for an invoice, and nothing of it is owed back", ErrConflict)
	case p.OwedKobo == 0:
		return fmt.Errorf("%w: nothing of this payment is left to send back", ErrConflict)
	case b.AmountKobo > p.OwedKobo:
		return fmt.Errorf("%w: only %s of it is owed back", ErrInvalid, Money(p.OwedKobo, p.Currency))
	case !b.ByHand:
		return s.CanRefund(p)
	}
	return nil
}

// Money writes an amount in its currency.
func Money(kobo int64, currency string) string {
	if currency == "NGN" || currency == "" {
		return Naira(kobo)
	}
	return fmt.Sprintf("%d.%02d %s", kobo/100, kobo%100, currency)
}

// RefundTx decides a refund, in a transaction with the tenant in scope.
// SendRefunds asks the payment company for it once that is committed; one
// sent by hand is only written down.
func (s *Service) RefundTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, b Back) (PaymentBack, Paid, error) {
	p, err := PaidByID(ctx, tx, tenant, b.Payment, true)
	if err != nil {
		return PaymentBack{}, p, err
	}
	if err := s.CheckBack(p, b); err != nil {
		return PaymentBack{}, p, err
	}
	id, now := uuid.Must(uuid.NewV7()), s.now()
	out := PaymentBack{ID: id, Payment: p.ID, AmountKobo: b.AmountKobo, Currency: p.Currency, Way: "provider", State: "sending", Reason: b.Reason, AskedBy: b.AskedBy, ApprovedBy: b.ApprovedBy, At: now}
	if b.ByHand {
		out.Way, out.State, out.EndedAt, out.EndedBy = "hand", RefundDone, &now, b.ApprovedBy
	}
	if _, err := tx.Exec(ctx, `INSERT INTO billing_refunds (id, tenant_id, payment_id, amount_kobo, currency, way, state, reason, asked_by, approved_by, made_at, ended_at, ended_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NULLIF($13, ''))`,
		id, tenant, p.ID, out.AmountKobo, out.Currency, out.Way, out.State, out.Reason, out.AskedBy, out.ApprovedBy, now, out.EndedAt, out.EndedBy); err != nil {
		return PaymentBack{}, p, err
	}
	p.RefundedKobo, p.OwedKobo = p.RefundedKobo+b.AmountKobo, p.OwedKobo-b.AmountKobo
	return out, p, audit(ctx, tx, tenant, "system", b.ApprovedBy, "billing.refund", p.Reference,
		map[string]any{"refund": id, "amount": out.AmountKobo, "currency": out.Currency, "way": out.Way, "reason": b.Reason, "asked_by": b.AskedBy})
}

// SendRefunds asks for the refunds decided, and after those on their way.
func (s *Service) SendRefunds(ctx context.Context) error {
	type due struct{ Tenant, ID uuid.UUID }
	rows, err := s.Pool.Query(ctx, `SELECT tenant_id, id FROM taskiem_billing_refunds_due($1, 50)`, s.now())
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[due])
	if err != nil {
		return err
	}
	var errs []error
	for _, d := range list {
		if err := s.sendRefund(ctx, d.Tenant, d.ID); err != nil {
			errs = append(errs, fmt.Errorf("refund %s: %w", d.ID, err))
		}
	}
	return errors.Join(errs...)
}

// refundWait is how long one asked about is left alone: another process
// may still wait for the answer to the same refund.
const refundWait = 5 * time.Minute

func (s *Service) sendRefund(ctx context.Context, tenant, id uuid.UUID) error {
	var b PaymentBack
	var p Paid
	first := false
	// begun_at is committed before anything is asked for, so that one asked
	// for is never asked for again, whatever stops this process.
	if err := s.tx(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+backCols+` FROM billing_refunds WHERE tenant_id = $1 AND id = $2 AND state IN ('sending', 'sent')
			AND (begun_at IS NULL OR checked_at <= $3) FOR UPDATE`, tenant, id, s.now().Add(-refundWait))
		if err != nil {
			return err
		}
		if b, err = pgx.CollectExactlyOneRow(rows, scanBack); err != nil {
			return err
		}
		if p, err = PaidByID(ctx, tx, tenant, b.Payment, false); err != nil {
			return err
		}
		now := s.now()
		if first = b.begun == nil; first {
			b.begun = &now
		}
		_, err = tx.Exec(ctx, `UPDATE billing_refunds SET begun_at = COALESCE(begun_at, $2), checked_at = $2 WHERE id = $1`, id, now)
		return err
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // it ended meanwhile, or someone else is asking just now
		}
		return err
	}
	ask := Refund{Reference: p.Reference, ProviderTxn: p.ProviderTxn, AmountKobo: b.AmountKobo, Key: b.key(), ID: b.ProviderID, At: *b.begun}
	var got RefundState
	prov, err := s.provider(p.Provider)
	if err == nil {
		if r, ok := prov.(Refunder); !ok {
			err = ErrUnsupported
		} else if first {
			got, err = r.Refund(ctx, ask)
		} else {
			got, err = r.FindRefund(ctx, ask)
		}
	}
	switch {
	case err == nil:
	case first && (errors.Is(err, ErrRefused) || errors.Is(err, ErrUnsupported) || prov == nil):
		got = RefundState{State: RefundFailed, Says: err.Error()}
	case !first && b.State == "sending" && errors.Is(err, ErrNotFound):
		got = RefundState{State: "unknown", Says: "its answer was lost, and it does not know the refund"}
	default:
		s.log().Warn("billing: refund", "tenant", tenant, "refund", id, "first", first, "err", err)
		return nil // asked after again
	}
	return s.tx(ctx, tenant, func(tx pgx.Tx) error {
		return s.refundWentTx(ctx, tx, tenant, b, p, got, "billing", "")
	})
}

// refundWentTx writes down how a refund stands. One that did not go raises
// the alarm again: the money is still owed.
func (s *Service) refundWentTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, b PaymentBack, p Paid, got RefundState, by, reason string) error {
	var ended *time.Time
	if got.State == RefundDone || got.State == RefundFailed {
		now := s.now()
		ended = &now
	}
	who := ""
	if by != "billing" {
		who = by
	}
	tag, err := tx.Exec(ctx, `UPDATE billing_refunds SET state = $3, provider_ref = COALESCE(NULLIF($4, ''), provider_ref), provider_says = COALESCE(NULLIF($5, ''), provider_says), ended_at = $6, ended_by = NULLIF($7, '')
		WHERE id = $1 AND state = $2`, b.ID, b.State, got.State, got.ID, cut(got.Says, 300), ended, who)
	if err != nil || tag.RowsAffected() == 0 || got.State == b.State {
		return err
	}
	detail := map[string]any{"refund": b.ID, "amount": b.AmountKobo, "currency": b.Currency}
	if reason != "" {
		detail["reason"] = reason
	}
	if err := audit(ctx, tx, tenant, "system", by, "billing.refund."+got.State, p.Reference, detail); err != nil {
		return err
	}
	if got.State != RefundFailed && got.State != "unknown" {
		return nil
	}
	return moneywatch.Raise(ctx, tx, moneywatch.Alarm{Kind: moneywatch.ChargedTwice, Ref: p.Reference + "#" + b.ID.String() + map[string]string{"unknown": "?"}[got.State], Tenant: &tenant, AmountKobo: &b.AmountKobo,
		Detail: map[string]string{"why": "refund_" + got.State, "payment": p.Reference}})
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// RefundEndedTx is a person's word for how a refund ended, where the
// payment company did not say: they looked on its dashboard.
func (s *Service) RefundEndedTx(ctx context.Context, tx pgx.Tx, tenant, payment, id uuid.UUID, went bool, by, reason string) error {
	p, err := PaidByID(ctx, tx, tenant, payment, true)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT `+backCols+` FROM billing_refunds WHERE tenant_id = $1 AND payment_id = $2 AND id = $3 FOR UPDATE`, tenant, payment, id)
	if err != nil {
		return err
	}
	b, err := pgx.CollectExactlyOneRow(rows, scanBack)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("refund %s: %w", id, ErrNotFound)
	}
	if err != nil {
		return err
	}
	if b.State != "unknown" && (b.State != RefundSent || s.now().Sub(b.At) < 24*time.Hour) {
		return fmt.Errorf("%w: the payment company says how this one goes", ErrConflict)
	}
	state := RefundFailed
	if went {
		state = RefundDone
	}
	return s.refundWentTx(ctx, tx, tenant, b, p, RefundState{State: state}, by, reason)
}

// SentBack is a refund as its business sees it.
type SentBack struct {
	ID         uuid.UUID `json:"id"`
	Invoice    string    `json:"invoice"`
	AmountKobo int64     `json:"amount_kobo"`
	Currency   string    `json:"currency"`
	Done       bool      `json:"done"`
	At         time.Time `json:"at"`
}

// SentBacks lists what was sent back to a business. One that did not go is
// Taskiem's to put right, and not shown.
func SentBacks(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]SentBack, error) {
	rows, err := tx.Query(ctx, `SELECT r.id, i.number, r.amount_kobo, r.currency, r.state = 'done', r.made_at
		FROM billing_refunds r JOIN billing_payments p ON p.id = r.payment_id JOIN invoices i ON i.id = p.invoice_id
		WHERE r.tenant_id = $1 AND r.state <> 'failed' ORDER BY r.made_at DESC, r.id LIMIT 24`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[SentBack])
}

// CountPaymentTx lets a payment of more than its invoice asks for pay it
// after all: the rest is owed back.
func (s *Service) CountPaymentTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, by string, detail map[string]any) error {
	// The subscription first: whoever voids its invoices holds it.
	sub, err := loadSub(ctx, tx, tenant, true)
	if err != nil {
		return err
	}
	p, err := PaidByID(ctx, tx, tenant, id, true)
	if err != nil {
		return err
	}
	in, err := InvoiceByID(ctx, tx, tenant, p.InvoiceID)
	if err != nil {
		return err
	}
	if err := CanCount(p, in); err != nil {
		return err
	}
	if sub == nil {
		return fmt.Errorf("%w: the business has no plan", ErrConflict)
	}
	if err := cardIdle(ctx, tx, tenant); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE billing_payments SET status = 'success' WHERE id = $1`, id); err != nil {
		return err
	}
	if _, err := s.paid(ctx, tx, sub, in, p.Payment, Transaction{Channel: p.Channel}, by); err != nil {
		return err
	}
	out := map[string]any{"invoice": in.Number, "paid_kobo": p.PaidKobo, "total_kobo": in.TotalKobo}
	both(out, detail)
	return audit(ctx, tx, tenant, "system", by, "billing.payment.count", p.Reference, out)
}

// CanCount says why a payment of a wrong amount cannot pay its invoice.
func CanCount(p Paid, in Invoice) error {
	switch {
	case p.Status != "mismatch":
		return fmt.Errorf("%w: it is not a payment of a wrong amount", ErrConflict)
	case p.RefundedKobo > 0:
		return fmt.Errorf("%w: some of it was sent back", ErrConflict)
	case p.Currency != "NGN":
		return fmt.Errorf("%w: it was not paid in naira", ErrConflict)
	case p.PaidKobo < in.TotalKobo:
		return fmt.Errorf("%w: it is less than the invoice asks for", ErrConflict)
	case in.Status != "open" && in.Status != "uncollectible":
		return fmt.Errorf("%w: invoice %s is not waiting to be paid", ErrConflict, in.Number)
	}
	return nil
}
