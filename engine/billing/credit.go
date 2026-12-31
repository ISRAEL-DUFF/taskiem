package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Giving back some of an invoice that was paid (docs/operator-console.md#credit-notes,
// decision 0094): as credit on the next invoice, or as money with a credit
// note. The invoice itself never changes.

// Credit is what was given back of an invoice.
type Credit struct {
	ID      uuid.UUID `json:"id"`
	Invoice uuid.UUID `json:"invoice_id"`
	Way     string    `json:"way"` // next, note
	Number  string    `json:"number"`
	// Line is the invoice's line it is for, from 0; nil for any of it.
	Line         *int           `json:"line"`
	Description  string         `json:"description"`
	SubtotalKobo int64          `json:"subtotal_kobo"`
	VATRateBP    int            `json:"vat_rate_bp"`
	VATKobo      int64          `json:"vat_kobo"`
	TotalKobo    int64          `json:"total_kobo"`
	Reason       string         `json:"reason"`
	AskedBy      string         `json:"asked_by"`
	ApprovedBy   string         `json:"approved_by"`
	At           time.Time      `json:"at"`
	BillTo       map[string]any `json:"-"`
	Issuer       *Issuer        `json:"-"`
	OfInvoice    string         `json:"-"`
}

// Ways to give back.
const (
	CreditNext = "next"
	CreditNote = "note"
)

const givenCols = `c.id, c.invoice_id, c.way, COALESCE(c.number, ''), c.line, c.description, c.subtotal_kobo, c.vat_rate_bp, c.vat_kobo, c.total_kobo, c.reason, c.asked_by, c.approved_by, c.issued_at, c.bill_to, c.issuer, i.number`

func scanCredit(r pgx.CollectableRow) (Credit, error) {
	var c Credit
	err := r.Scan(&c.ID, &c.Invoice, &c.Way, &c.Number, &c.Line, &c.Description, &c.SubtotalKobo, &c.VATRateBP, &c.VATKobo, &c.TotalKobo, &c.Reason, &c.AskedBy, &c.ApprovedBy, &c.At, &c.BillTo, &c.Issuer, &c.OfInvoice)
	return c, err
}

// CreditsOf lists what was given back of an invoice, the oldest first.
func CreditsOf(ctx context.Context, tx pgx.Tx, tenant, invoice uuid.UUID) ([]Credit, error) {
	rows, err := tx.Query(ctx, `SELECT `+givenCols+` FROM billing_credits c JOIN invoices i ON i.id = c.invoice_id WHERE c.tenant_id = $1 AND c.invoice_id = $2 ORDER BY c.issued_at, c.id`, tenant, invoice)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanCredit)
}

// CreditNoteByID reads one credit note.
func CreditNoteByID(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (Credit, error) {
	rows, err := tx.Query(ctx, `SELECT `+givenCols+` FROM billing_credits c JOIN invoices i ON i.id = c.invoice_id WHERE c.tenant_id = $1 AND c.id = $2 AND c.way = 'note'`, tenant, id)
	if err != nil {
		return Credit{}, err
	}
	c, err := pgx.CollectExactlyOneRow(rows, scanCredit)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, fmt.Errorf("credit note: %w", ErrNotFound)
	}
	return c, err
}

// NoteSeen is a credit note as its business sees it in a list.
type NoteSeen struct {
	ID        uuid.UUID `json:"id"`
	Number    string    `json:"number"`
	Invoice   string    `json:"invoice"`
	TotalKobo int64     `json:"total_kobo"`
	At        time.Time `json:"at"`
}

// NotesSeen lists a business's credit notes, the newest first.
func NotesSeen(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]NoteSeen, error) {
	rows, err := tx.Query(ctx, `SELECT c.id, c.number, i.number, c.total_kobo, c.issued_at FROM billing_credits c JOIN invoices i ON i.id = c.invoice_id
		WHERE c.tenant_id = $1 AND c.way = 'note' ORDER BY c.issued_at DESC, c.id LIMIT 24`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[NoteSeen])
}

// Give is some of an invoice to give back, before VAT.
type Give struct {
	Invoice uuid.UUID
	Line    *int
	// SubtotalKobo is how much, before VAT.
	SubtotalKobo                int64
	Reason, AskedBy, ApprovedBy string
}

// LeftToGive is how much of a paid invoice, before VAT, was not given back;
// of one line when it is not nil.
func LeftToGive(in Invoice, given []Credit, line *int) int64 {
	left := in.SubtotalKobo
	for _, c := range given {
		left -= c.SubtotalKobo
	}
	if line == nil {
		return left
	}
	if *line < 0 || *line >= len(in.Lines) {
		return 0
	}
	of := in.Lines[*line].AmountKobo
	for _, c := range given {
		if c.Line != nil && *c.Line == *line {
			of -= c.SubtotalKobo
		}
	}
	return max(min(of, left), 0)
}

// NoteTotals is what a credit note of so much before VAT comes to. All the
// notes of an invoice together have the VAT that one of their sum would,
// so that giving back all of it gives back all its VAT.
func NoteTotals(in Invoice, given []Credit, subtotal int64) Totals {
	var sum, vat int64
	for _, c := range given {
		if c.Way == CreditNote {
			sum, vat = sum+c.SubtotalKobo, vat+c.VATKobo
		}
	}
	t := Totals{Subtotal: subtotal, VATBasisPoints: in.VATRateBP, VAT: VAT(sum+subtotal, in.VATRateBP) - vat}
	t.Total = t.Subtotal + t.VAT
	return t
}

// CheckGive refuses to give back what was not paid.
func CheckGive(in Invoice, given []Credit, g Give) error {
	switch {
	case in.Status == "open" || in.Status == "uncollectible":
		return fmt.Errorf("%w: invoice %s is not paid: cancel it, and give another in its place", ErrConflict, in.Number)
	case in.Status != "paid":
		return fmt.Errorf("%w: invoice %s was cancelled, so nothing was paid for it", ErrConflict, in.Number)
	case g.SubtotalKobo <= 0:
		return fmt.Errorf("%w: say how much is given back", ErrInvalid)
	case g.Line != nil && (*g.Line < 0 || *g.Line >= len(in.Lines) || in.Lines[*g.Line].AmountKobo <= 0):
		return fmt.Errorf("%w: the invoice has no such line to give back", ErrInvalid)
	}
	if left := LeftToGive(in, given, g.Line); left <= 0 {
		return fmt.Errorf("%w: all of it was given back already", ErrConflict)
	} else if g.SubtotalKobo > left {
		return fmt.Errorf("%w: at most %s of it can be given back, before VAT", ErrInvalid, Naira(left))
	}
	return nil
}

// Describe says what is given back, as the paper prints it.
func (g Give) Describe(in Invoice) string {
	switch {
	case g.Line != nil && g.SubtotalKobo == in.Lines[*g.Line].AmountKobo:
		return in.Lines[*g.Line].Description
	case g.Line != nil:
		return "Part of: " + in.Lines[*g.Line].Description
	case g.SubtotalKobo == in.SubtotalKobo:
		return "All of invoice " + in.Number
	}
	return "Part of invoice " + in.Number
}

// InvoiceGiven is an invoice, and what was given back of it.
func InvoiceGiven(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (Invoice, []Credit, error) {
	in, err := InvoiceByID(ctx, tx, tenant, id)
	if err != nil {
		return in, nil, err
	}
	given, err := CreditsOf(ctx, tx, tenant, id)
	return in, given, err
}

// toGive reads an invoice to give some of back, held until the transaction
// ends so that nobody else gives the same back.
func toGive(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, g Give) (Invoice, []Credit, error) {
	if _, err := tx.Exec(ctx, `SELECT 1 FROM invoices WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, g.Invoice); err != nil {
		return Invoice{}, nil, err
	}
	in, given, err := InvoiceGiven(ctx, tx, tenant, g.Invoice)
	if err != nil {
		return in, nil, err
	}
	return in, given, CheckGive(in, given, g)
}

func saveCredit(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c Credit) error {
	billTo, err := json.Marshal(c.BillTo)
	if err != nil {
		return err
	}
	var issuer []byte
	if c.Issuer != nil {
		if issuer, err = json.Marshal(c.Issuer); err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO billing_credits (id, tenant_id, invoice_id, way, number, line, description, subtotal_kobo, vat_rate_bp, vat_kobo, total_kobo, bill_to, issuer, reason, asked_by, approved_by, issued_at)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)`,
		c.ID, tenant, c.Invoice, c.Way, c.Number, c.Line, c.Description, c.SubtotalKobo, c.VATRateBP, c.VATKobo, c.TotalKobo, billTo, issuer, c.Reason, c.AskedBy, c.ApprovedBy, c.At)
	return err
}

// NoCredit says why a business gets no next invoice, for credit to come off;
// "" when it does. A nil subscription is none.
func (s *Subscription) NoCredit() string {
	switch {
	case s == nil || s.Status == StatusCancelled:
		return "its plan has ended, so no invoice comes to take it off"
	case s.CancelAtPeriodEnd:
		return "its plan is set to end, so no invoice comes to take it off"
	case s.Status == StatusComped && (s.CompUntil == nil || s.CompThenFree):
		return "its plan is free with no end, so no invoice comes to take it off"
	}
	return ""
}

// NoCreditOf is NoCredit of a business.
func NoCreditOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (string, error) {
	sub, err := loadSub(ctx, tx, tenant, false)
	return sub.NoCredit(), err
}

// GiveCreditTx gives some of a paid invoice back as credit: it comes off the
// next invoice, before VAT. No money moves.
func (s *Service) GiveCreditTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, g Give, detail map[string]any) (Credit, error) {
	// The subscription first: whoever changes its invoices holds it.
	sub, err := loadSub(ctx, tx, tenant, true)
	if err != nil {
		return Credit{}, err
	}
	in, _, err := toGive(ctx, tx, tenant, g)
	if err != nil {
		return Credit{}, err
	}
	if why := sub.NoCredit(); why != "" {
		return Credit{}, fmt.Errorf("%w: %s: send it back as money", ErrConflict, why)
	}
	c := Credit{ID: uuid.Must(uuid.NewV7()), Invoice: in.ID, Way: CreditNext, Line: g.Line, Description: g.Describe(in), SubtotalKobo: g.SubtotalKobo, VATRateBP: in.VATRateBP, TotalKobo: g.SubtotalKobo,
		Reason: g.Reason, AskedBy: g.AskedBy, ApprovedBy: g.ApprovedBy, At: s.now(), BillTo: in.BillTo, OfInvoice: in.Number}
	if err := saveCredit(ctx, tx, tenant, c); err != nil {
		return c, err
	}
	sub.CreditKobo += g.SubtotalKobo
	if err := saveSub(ctx, tx, sub, g.ApprovedBy); err != nil {
		return c, err
	}
	out := map[string]any{"invoice": in.Number, "kobo": c.SubtotalKobo, "for": c.Description, "credit_kobo": sub.CreditKobo}
	both(out, detail)
	return c, audit(ctx, tx, tenant, "system", g.ApprovedBy, "billing.credit", in.Number, out)
}

// PaidFor is the payment that paid an invoice.
func PaidFor(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in Invoice, lock bool) (Paid, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT id FROM billing_payments WHERE tenant_id = $1 AND invoice_id = $2 AND reference = $3`, tenant, in.ID, in.PaidReference).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Paid{}, fmt.Errorf("%w: no money was paid for invoice %s", ErrConflict, in.Number)
	}
	if err != nil {
		return Paid{}, err
	}
	return PaidByID(ctx, tx, tenant, id, lock)
}

// IssueNoteTx issues a credit note for some of a paid invoice, and sends
// its money back. SendRefunds asks the payment company once it is committed.
func (s *Service) IssueNoteTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, g Give, byHand bool) (Credit, PaymentBack, error) {
	if s.Config == nil {
		return Credit{}, PaymentBack{}, errors.New("billing: no plans config loaded")
	}
	in, given, err := toGive(ctx, tx, tenant, g)
	if err != nil {
		return Credit{}, PaymentBack{}, err
	}
	p, err := PaidFor(ctx, tx, tenant, in, true)
	if err != nil {
		return Credit{}, PaymentBack{}, err
	}
	t, now := NoteTotals(in, given, g.SubtotalKobo), s.now()
	c := Credit{ID: uuid.Must(uuid.NewV7()), Invoice: in.ID, Way: CreditNote, Line: g.Line, Description: g.Describe(in), SubtotalKobo: t.Subtotal, VATRateBP: t.VATBasisPoints, VATKobo: t.VAT, TotalKobo: t.Total,
		Reason: g.Reason, AskedBy: g.AskedBy, ApprovedBy: g.ApprovedBy, At: now, BillTo: in.BillTo, OfInvoice: in.Number}
	if c.Issuer, err = CurrentIssuer(ctx, tx); err != nil {
		return c, PaymentBack{}, err
	}
	if c.Issuer == nil {
		c.Issuer = in.Issuer()
	}
	if err := tx.QueryRow(ctx, `SELECT taskiem_next_credit_note_number($1, $2)`, s.Config.InvoicePrefix, now).Scan(&c.Number); err != nil {
		return c, PaymentBack{}, err
	}
	if err := saveCredit(ctx, tx, tenant, c); err != nil {
		return c, PaymentBack{}, err
	}
	if err := audit(ctx, tx, tenant, "system", g.ApprovedBy, "billing.note.issue", c.Number,
		map[string]any{"invoice": in.Number, "total_kobo": c.TotalKobo, "vat_kobo": c.VATKobo, "for": c.Description, "reason": g.Reason, "asked_by": g.AskedBy}); err != nil {
		return c, PaymentBack{}, err
	}
	b, _, err := s.RefundTx(ctx, tx, tenant, Back{Payment: p.ID, AmountKobo: c.TotalKobo, ByHand: byHand, Reason: g.Reason, AskedBy: g.AskedBy, ApprovedBy: g.ApprovedBy})
	return c, b, err
}

// PDF renders a credit note.
func (c Credit) PDF() ([]byte, error) {
	return paper{title: "Credit note", number: c.Number, issuer: c.Issuer, billTo: c.BillTo,
		lines:    []Line{{Kind: "credit_note", Description: c.Description, Quantity: 1, UnitKobo: c.SubtotalKobo, AmountKobo: c.SubtotalKobo}},
		subtotal: c.SubtotalKobo, vat: c.VATKobo, total: c.TotalKobo, vatBP: c.VATRateBP,
		dates: []string{"Issued " + c.At.In(lagos).Format("2 Jan 2006"), "For " + c.OfInvoice},
		notes: []string{"This takes the amount above off invoice " + c.OfInvoice + ", which was paid. The money is sent back to you."}}.pdf()
}

// SendNoteTx emails a credit note, as SendInvoiceTx does an invoice.
func (s *Service) SendNoteTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, by string, detail map[string]any) (int, error) {
	if s.Mailer == nil || s.From == "" {
		return 0, ErrNoMail
	}
	c, err := CreditNoteByID(ctx, tx, tenant, id)
	if err != nil {
		return 0, err
	}
	raw, err := c.PDF()
	if err != nil {
		return 0, err
	}
	// Its refund, made with it (IssueNoteTx).
	var way string
	if err := tx.QueryRow(ctx, `SELECT r.way FROM billing_refunds r JOIN billing_payments p ON p.id = r.payment_id
		WHERE r.tenant_id = $1 AND p.invoice_id = $2 AND r.amount_kobo = $3 AND r.made_at >= $4 ORDER BY r.made_at LIMIT 1`, tenant, c.Invoice, c.TotalKobo, c.At).Scan(&way); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	how := "The money goes back to the card or account it was paid from. A bank account usually has it within a day; a card can take up to 15 working days."
	if way == "hand" {
		how = "We have sent you the money."
	}
	return s.sendPaper(ctx, tx, tenant, "credit_note", c.Number, "Taskiem credit note "+c.Number,
		fmt.Sprintf("Here is credit note %s for %s, on invoice %s.\n\n%s", c.Number, Naira(c.TotalKobo), c.OfInvoice, how), raw, by, "billing.note.send", detail)
}

// MailNote emails a new credit note to its business.
func (s *Service) MailNote(ctx context.Context, tenant, id uuid.UUID) error {
	return s.tx(ctx, tenant, func(tx pgx.Tx) error {
		_, err := s.SendNoteTx(ctx, tx, tenant, id, "billing", nil)
		return err
	})
}

// Reminder is what a business would be reminded of about its plan now.
type Reminder struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
	invoice *Invoice
}

// ReminderOf is that reminder; nil when there is nothing to remind it of.
func (s *Service) ReminderOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (*Reminder, error) {
	sub, err := loadSub(ctx, tx, tenant, false)
	if err != nil || sub == nil || s.Config == nil {
		return nil, err
	}
	day := func(t time.Time) string { return t.In(lagos).Format("2 January 2006") }
	now := s.now()
	switch {
	case sub.Unpaid() && sub.PastDueSince != nil:
		rows, err := tx.Query(ctx, `SELECT `+invCols+` FROM invoices WHERE tenant_id = $1 AND status IN ('open', 'uncollectible') AND NOT meta ? 'credit_left_kobo' ORDER BY issued_at DESC LIMIT 1`, tenant)
		if err != nil {
			return nil, err
		}
		in, err := pgx.CollectExactlyOneRow(rows, scanInvoice)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		body := fmt.Sprintf("Invoice %s for %s is not paid yet.", in.Number, Naira(in.TotalKobo))
		if end := sub.graceEnd(s.Config); now.Before(end) && sub.Status == StatusPastDue {
			body += " Pay it on the Billing page by " + day(end) + " to keep everything working. After that your reports and automations are paused until it is paid."
		} else {
			body += " Your reports and automations are paused until you pay it on the Billing page."
		}
		if stop := sub.ordersStop(); now.Before(stop) {
			body += " Customer orders keep working until " + day(stop) + "."
		} else {
			body += " Your shop takes no new orders until then."
		}
		return &Reminder{Subject: "Reminder: invoice " + in.Number + " is not paid", Body: body + " Withdrawals always work.", invoice: &in}, nil
	case sub.Status == StatusTrial && sub.TrialEnd != nil && now.Before(*sub.TrialEnd):
		return &Reminder{Subject: "Your Taskiem trial ends on " + day(*sub.TrialEnd),
			Body: "Your free trial ends on " + day(*sub.TrialEnd) + ". Choose a plan on the Billing page before then, and everything goes on as it is."}, nil
	case sub.Status == StatusCancelled:
		body := "Your plan has ended, so your reports and automations are paused. Choose a plan on the Billing page to turn everything back on."
		if stop := sub.ordersStop(); now.Before(stop) {
			body += " Customer orders keep working until " + day(stop) + "."
		}
		return &Reminder{Subject: "Your Taskiem plan has ended", Body: body + " Withdrawals always work."}, nil
	}
	return nil, nil
}

// remindAgain is how long after any reminder the next may be sent.
const remindAgain = 20 * time.Hour

// ErrRemindedToday is that a reminder went less than a day ago.
var ErrRemindedToday = fmt.Errorf("%w: it was reminded less than a day ago", ErrConflict)

// RemindTx sends a business that reminder, once a day at most, whoever or
// whatever sent the last.
func (s *Service) RemindTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, by string, detail map[string]any) (int, error) {
	if s.Mailer == nil || s.From == "" {
		return 0, ErrNoMail
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "reminder/"+tenant.String()); err != nil {
		return 0, err
	}
	r, err := s.ReminderOf(ctx, tx, tenant)
	if err != nil {
		return 0, err
	}
	if r == nil {
		return 0, fmt.Errorf("%w: there is nothing to remind it of: its plan is in order", ErrConflict)
	}
	var recent bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM billing_notices WHERE tenant_id = $1 AND kind IN ('reminder', 'past_due', 'degraded', 'orders_soon') AND COALESCE(sent_n, 1) > 0 AND sent_at > $2)`,
		tenant, s.now().Add(-remindAgain)).Scan(&recent); err != nil {
		return 0, err
	}
	if recent {
		return 0, ErrRemindedToday
	}
	number, raw := "plan", []byte(nil)
	if r.invoice != nil {
		number = r.invoice.Number
		if raw, err = r.invoice.PDF(); err != nil {
			return 0, err
		}
	}
	return s.sendPaper(ctx, tx, tenant, "reminder", number, r.Subject, r.Body, raw, by, "billing.remind", detail)
}
