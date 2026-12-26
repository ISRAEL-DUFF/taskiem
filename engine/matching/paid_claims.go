package matching

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/receipts"
)

// Payments made outside Taskiem, said by the buyer and confirmed by the
// seller (docs/spec/business-links.md §6.2, §6.3; docs/spec/invoices-and-
// money-log.md §6.10; migration 01504): a claim is the buyer's word, kept
// one at a time on the seller's invoice, and counts nothing until the
// seller confirms it. Confirming counts the money the way any payment is
// counted (ConfirmPaidClaimTx): money already waiting in To match is
// matched to the invoice, or a new entry is written to the money log and
// matched; paid_kobo, the receipt, the linked buyer's bill and the sales
// lists follow from that one path. A claim is confirmed once: confirming
// it again answers it as it was, counting nothing.

// Claim states.
const (
	ClaimOpen        = "open"
	ClaimConfirmed   = "confirmed"
	ClaimNotReceived = "not_received"
)

// Who said it.
const (
	ClaimFromLink   = "link"
	ClaimFromPerson = "person"
)

// PaidClaim is one claim on an invoice, as the seller sees it.
type PaidClaim struct {
	ID            uuid.UUID  `json:"id"`
	InvoiceID     uuid.UUID  `json:"invoice_id"`
	InvoiceNumber string     `json:"invoice_number"`
	Source        string     `json:"source"`
	LinkID        *uuid.UUID `json:"link_id,omitempty"`
	PersonID      *uuid.UUID `json:"-"`
	ThreadID      *uuid.UUID `json:"thread_id,omitempty"`
	// From is who said it: the linked business's name, or (filled in by
	// the caller) the invoice's customer.
	From       string     `json:"from"`
	AmountKobo int64      `json:"amount_kobo"`
	How        string     `json:"how"`
	Note       string     `json:"note,omitempty"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	DecidedAt  *time.Time `json:"decided_at,omitempty"`
	DecidedBy  string     `json:"-"`
	// DecidedByName is who confirmed it or said it did not come, by name.
	DecidedByName string     `json:"decided_by_name,omitempty"`
	CountedKobo   *int64     `json:"counted_kobo,omitempty"`
	CountedHow    string     `json:"counted_how,omitempty"`
	EntryID       *uuid.UUID `json:"entry_id,omitempty"`
	PaymentID     *uuid.UUID `json:"payment_id,omitempty"`
	DeclineWords  string     `json:"decline_words,omitempty"`
	// ReceiptNumber is the receipt of the payment it became.
	ReceiptNumber string `json:"receipt_number,omitempty"`
	// LeftKobo is what is still to pay on the invoice now.
	LeftKobo int64 `json:"left_kobo"`
	// Waiting is money already in To match that could be this payment,
	// offered (never matched by itself) so nothing is counted twice.
	Waiting *WaitingMoney `json:"waiting,omitempty"`
}

// WaitingMoney is money in To match that could be what a claim says was
// paid: its entry, amount, where it came in and when, and whether the
// payer's name on it is the claim's.
type WaitingMoney struct {
	EntryID     uuid.UUID `json:"entry_id"`
	AmountKobo  int64     `json:"amount_kobo"`
	Channel     string    `json:"channel"`
	ReceivedAt  time.Time `json:"received_at"`
	NameMatches bool      `json:"name_matches"`
}

// ClaimWaitingDays is how far before or after a claim money may have come
// in and still be offered as its payment.
const ClaimWaitingDays = 7

// ErrClaimNone is no such claim on the invoice.
var ErrClaimNone = fmt.Errorf("%w: no such claim on this invoice", invoicing.ErrNotFound)

const claimCols = `c.id, c.invoice_id, i.number, c.source, c.link_id, c.person_id, c.thread_id, c.from_name, c.amount_kobo, c.how, c.note, c.status,
	c.created_at, c.decided_at, COALESCE(c.decided_by, ''), c.counted_kobo, COALESCE(c.counted_how, ''), c.entry_id, c.payment_id, COALESCE(c.decline_words, ''),
	GREATEST(i.total_kobo - i.paid_kobo, 0),
	COALESCE((SELECT r.number FROM customer_receipts r WHERE r.tenant_id = c.tenant_id AND r.part_id = c.payment_id ORDER BY r.issued_at LIMIT 1), '')`

func scanClaim(r pgx.Row) (PaidClaim, error) {
	var c PaidClaim
	err := r.Scan(&c.ID, &c.InvoiceID, &c.InvoiceNumber, &c.Source, &c.LinkID, &c.PersonID, &c.ThreadID, &c.From, &c.AmountKobo, &c.How, &c.Note, &c.Status,
		&c.CreatedAt, &c.DecidedAt, &c.DecidedBy, &c.CountedKobo, &c.CountedHow, &c.EntryID, &c.PaymentID, &c.DeclineWords, &c.LeftKobo, &c.ReceiptNumber)
	return c, err
}

// ClaimHow says whether how is a way a claim may say it was paid.
func ClaimHow(how string) bool { return how == "transfer" || how == "cash" || how == "other" }

// AddPaidClaimTx keeps a claim on the business in scope's invoice (c's
// ID, InvoiceID, Source and what was said; LinkID or PersonID and
// ThreadID by its source). An id already kept answers as it was.
func AddPaidClaimTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c PaidClaim) error {
	if c.AmountKobo <= 0 || !ClaimHow(c.How) || len([]rune(c.Note)) > 500 {
		return fmt.Errorf("%w: an amount, and how: transfer, cash or other", invoicing.ErrInvalid)
	}
	if c.ID == uuid.Nil {
		return errors.New("matching: a claim needs its id")
	}
	_, err := tx.Exec(ctx, `INSERT INTO payment_claims (id, tenant_id, invoice_id, source, link_id, person_id, thread_id, from_name, amount_kobo, how, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) ON CONFLICT (id) DO NOTHING`,
		c.ID, tenant, c.InvoiceID, c.Source, c.LinkID, c.PersonID, c.ThreadID, cutRunes(c.From, 200), c.AmountKobo, c.How, c.Note)
	return err
}

func cutRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// PaidClaimTx reads one claim of the business in scope, locked for a
// decision when lock; invoice, when not nil, is the invoice it must be on.
func PaidClaimTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, invoice *uuid.UUID, lock bool) (PaidClaim, error) {
	q := `SELECT ` + claimCols + ` FROM payment_claims c JOIN customer_invoices i ON i.id = c.invoice_id WHERE c.tenant_id = $1 AND c.id = $2`
	if lock {
		q += ` FOR UPDATE OF c`
	}
	c, err := scanClaim(tx.QueryRow(ctx, q, tenant, id))
	if errors.Is(err, pgx.ErrNoRows) || err == nil && invoice != nil && c.InvoiceID != *invoice {
		return PaidClaim{}, ErrClaimNone
	}
	if err != nil {
		return c, err
	}
	c.DecidedByName = decidedName(ctx, tx, tenant, c)
	return c, nil
}

// PaidClaimsTx reads claims of the business in scope by id (cards in a
// chat), as they stand; ids it does not have are left out.
func PaidClaimsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]PaidClaim, error) {
	out := map[uuid.UUID]PaidClaim{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx, `SELECT `+claimCols+` FROM payment_claims c JOIN customer_invoices i ON i.id = c.invoice_id WHERE c.tenant_id = $1 AND c.id = ANY ($2)`, tenant, ids)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (PaidClaim, error) { return scanClaim(r) })
	if err != nil {
		return nil, err
	}
	for _, c := range list {
		c.DecidedByName = decidedName(ctx, tx, tenant, c)
		out[c.ID] = c
	}
	return out, nil
}

// PaidClaimsOfTx lists an invoice's claims, oldest first.
func PaidClaimsOfTx(ctx context.Context, tx pgx.Tx, tenant, invoice uuid.UUID) ([]PaidClaim, error) {
	rows, err := tx.Query(ctx, `SELECT `+claimCols+` FROM payment_claims c JOIN customer_invoices i ON i.id = c.invoice_id
		WHERE c.tenant_id = $1 AND c.invoice_id = $2 ORDER BY c.created_at, c.id`, tenant, invoice)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (PaidClaim, error) { return scanClaim(r) })
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].DecidedByName = decidedName(ctx, tx, tenant, list[i])
	}
	if list == nil {
		list = []PaidClaim{}
	}
	return list, nil
}

func decidedName(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c PaidClaim) string {
	if c.DecidedBy == "" {
		return ""
	}
	return ActorName(ctx, tx, tenant, c.DecidedBy)
}

// WaitingFor is the one best piece of money in To match that could be
// what claim c says was paid, or nil: money in, not counted anywhere, of
// the claim's amount (what is left of it), from ClaimWaitingDays before
// the claim to as long after; the payer's name the claim's first, then
// the nearest in time. It is offered, never matched by itself.
func (m *Matcher) WaitingFor(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c PaidClaim) (*WaitingMoney, error) {
	if c.Status == ClaimConfirmed {
		return nil, nil
	}
	span := time.Duration(ClaimWaitingDays) * 24 * time.Hour
	rows, err := tx.Query(ctx, `SELECT e.id, taskiem_money_entry_left(e.id), e.channel, COALESCE(e.occurred_at, e.recorded_at)
		FROM money_match_state s JOIN money_entries e ON e.id = s.entry_id
		WHERE s.tenant_id = $1 AND s.state = 'unmatched' AND e.direction = 'in' AND e.status = 'settled' AND e.currency = 'NGN'
		  AND taskiem_money_entry_left(e.id) = $2
		  AND COALESCE(e.occurred_at, e.recorded_at) BETWEEN $3 AND $4
		  AND NOT EXISTS (SELECT 1 FROM money_entry_customers x WHERE x.entry_id = e.id)
		ORDER BY abs(extract(epoch FROM COALESCE(e.occurred_at, e.recorded_at) - $5)), e.id LIMIT 20`,
		tenant, c.AmountKobo, c.CreatedAt.Add(-span), c.CreatedAt.Add(span), c.CreatedAt)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (WaitingMoney, error) {
		var w WaitingMoney
		var left *int64
		err := r.Scan(&w.EntryID, &left, &w.Channel, &w.ReceivedAt)
		if left != nil {
			w.AmountKobo = *left
		}
		return w, err
	})
	if err != nil || len(list) == 0 {
		return nil, err
	}
	want := normalName(c.From)
	if len(want) >= 3 {
		for i := range list {
			name, _, err := m.payerOf(ctx, tx, tenant, list[i].EntryID)
			if err != nil {
				return nil, err
			}
			if n := normalName(name); n != "" && (n == want || strings.Contains(n, want) || strings.Contains(want, n)) {
				list[i].NameMatches = true
				return &list[i], nil
			}
		}
	}
	return &list[0], nil
}

// ClaimConfirm is the seller's figure for a claim it confirms: what came
// in (it wins over the claim's), how and on which day; Entry, when the
// money is already in To match, is that money (the suggestion taken), and
// none records it as new money.
type ClaimConfirm struct {
	AmountKobo int64
	How        string
	PaidOn     time.Time
	Entry      *uuid.UUID
	// Log writes new money; MoneyLog's own when nil.
	Log *moneylog.Log
	// Payer is the name new money is from: the claim's From when empty
	// (a person's claim names no one until the caller says whom).
	Payer string
}

// PayerName is the payer's name on a money log entry ("" when the rail
// gave none, or the payer was erased).
func (m *Matcher) PayerName(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (string, error) {
	name, _, err := m.payerOf(ctx, tx, tenant, entry)
	return name, err
}

// ConfirmPaidClaimTx confirms a claim of the business in scope, in tx: the
// money is counted towards its invoice along matching's own path (an
// entry already waiting, or a new one entered now), more than is left on
// it kept as the customer's credit, and the claim marked confirmed with
// what it became. A claim confirmed already answers as it was (fresh
// false), counting nothing. after runs what being paid does once tx
// commits (nil when nothing was counted).
func (m *Matcher) ConfirmPaidClaimTx(ctx context.Context, tx pgx.Tx, tenant, invoice, id uuid.UUID, in ClaimConfirm, by string) (c PaidClaim, fresh bool, after func(context.Context) error, err error) {
	c, err = PaidClaimTx(ctx, tx, tenant, id, &invoice, true)
	if err != nil {
		return c, false, nil, err
	}
	if c.Status == ClaimConfirmed {
		return c, false, nil, nil
	}
	if in.AmountKobo <= 0 || in.AmountKobo > moneylog.MaxEnteredKobo {
		return c, false, nil, fmt.Errorf("%w: say how much came in", invoicing.ErrInvalid)
	}
	if in.How == "" {
		in.How = c.How
	}
	if !ClaimHow(in.How) {
		return c, false, nil, fmt.Errorf("%w: how is transfer, cash or other", invoicing.ErrInvalid)
	}
	x, err := m.Invoices.Get(ctx, tx, tenant, invoice.String())
	if err != nil {
		return c, false, nil, err
	}
	if x.Status == "void" || x.Status == "draft" {
		return c, false, nil, fmt.Errorf("%w: the invoice is %s", invoicing.ErrState, map[bool]string{true: "voided", false: "a draft"}[x.Status == "void"])
	}
	now := m.now()
	if in.PaidOn.IsZero() {
		in.PaidOn = now
	}
	if in.PaidOn.After(now.Add(24 * time.Hour)) {
		return c, false, nil, fmt.Errorf("%w: the date is in the future", invoicing.ErrInvalid)
	}
	var entry uuid.UUID
	whole := true
	if in.Entry != nil {
		// Money already waiting: it must be money in, not counted, with
		// at least what is counted of it left.
		var state string
		err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT state FROM money_match_state WHERE entry_id = $2), '') FROM money_entries WHERE tenant_id = $1 AND id = $2`,
			tenant, *in.Entry).Scan(&state)
		if errors.Is(err, pgx.ErrNoRows) {
			return c, false, nil, fmt.Errorf("%w: no such money in To match", invoicing.ErrNotFound)
		}
		if err != nil {
			return c, false, nil, err
		}
		left, _, err := moneylog.LockLeft(ctx, tx, *in.Entry)
		if err != nil {
			return c, false, nil, err
		}
		if state != "unmatched" || left <= 0 {
			return c, false, nil, fmt.Errorf("%w: that money is counted already; record this payment apart", invoicing.ErrState)
		}
		if in.AmountKobo > left {
			return c, false, nil, fmt.Errorf("%w: only %s of that money is left to count", invoicing.ErrInvalid, invoicing.Naira(left))
		}
		entry, whole = *in.Entry, in.AmountKobo == left
	} else {
		log := in.Log
		if log == nil {
			log = m.Invoices.MoneyLog
		}
		if log == nil {
			log = &moneylog.Log{Pool: m.Invoices.Pool, PII: m.PII}
		}
		kind, channel := "payment", "bank"
		switch in.How {
		case "cash":
			kind, channel = "cash", "cash"
		case "other":
			channel = "other"
		}
		amount, when := in.AmountKobo, in.PaidOn
		payer := in.Payer
		if payer == "" {
			payer = c.From
		}
		e := moneylog.Entry{Direction: "in", Kind: kind, Status: "settled", Channel: channel, Reference: "claim:" + c.ID.String(),
			AmountKobo: &amount, OccurredAt: &when, Source: "entered", EnteredBy: by, PayerName: payer,
			Description: cutRunes("Paid outside Taskiem for "+c.InvoiceNumber+", confirmed", 300)}
		if entry, _, err = log.RecordTx(ctx, tx, tenant, e); err != nil {
			return c, false, nil, err
		}
	}
	// More than is left: the rest is the customer's credit with the
	// business, as any payment's is; of money waiting, only when all of
	// it is counted (the rest of a bigger credit waits for a person).
	credit := in.AmountKobo > x.DueKobo && whole
	sp, done, held, err := m.countTx(ctx, tx, tenant, counting{entry: entry, parts: []Part{{Invoice: invoice.String(), AmountKobo: in.AmountKobo}},
		how: "manual", by: by, reasons: []string{"paid outside Taskiem: " + c.From + " said so, and it was confirmed"}, creditRest: credit})
	if err != nil {
		return c, false, nil, err
	}
	if held != nil {
		return c, false, nil, held
	}
	if sp.CreditKobo > 0 {
		// More than was due: the customer's credit, with its credit note.
		if _, err := m.Invoices.KeepAsCredit(ctx, tx, tenant, invoice, entry, "claim", receipts.Overpaid); err != nil {
			return c, false, nil, err
		}
	}
	var payment *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT id FROM customer_invoice_payments WHERE tenant_id = $1 AND entry_id = $2 AND invoice_id = $3 AND undoes IS NULL
		ORDER BY created_at DESC LIMIT 1`, tenant, entry, invoice).Scan(&payment); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return c, false, nil, err
	}
	amount := in.AmountKobo
	if _, err := tx.Exec(ctx, `UPDATE payment_claims SET status = 'confirmed', decided_at = $3, decided_by = $4, counted_kobo = $5, counted_how = $6,
		entry_id = $7, payment_id = $8 WHERE tenant_id = $1 AND id = $2`, tenant, c.ID, now, by, amount, in.How, entry, payment); err != nil {
		return c, false, nil, err
	}
	c, err = PaidClaimTx(ctx, tx, tenant, id, nil, false)
	return c, true, func(ctx context.Context) error { return m.paid(ctx, tenant, done) }, err
}

// DeclinePaidClaimTx marks a claim not received (the seller did not get
// the money): nothing is counted, and it may still be confirmed later.
// A claim confirmed is refused; one not received already answers as it
// was (fresh false).
func DeclinePaidClaimTx(ctx context.Context, tx pgx.Tx, tenant, invoice, id uuid.UUID, words, by string, now time.Time) (PaidClaim, bool, error) {
	c, err := PaidClaimTx(ctx, tx, tenant, id, &invoice, true)
	if err != nil {
		return c, false, err
	}
	switch c.Status {
	case ClaimConfirmed:
		return c, false, fmt.Errorf("%w: this payment was confirmed and counted already", invoicing.ErrState)
	case ClaimNotReceived:
		return c, false, nil
	}
	if _, err := tx.Exec(ctx, `UPDATE payment_claims SET status = 'not_received', decided_at = $3, decided_by = $4, decline_words = NULLIF($5, '')
		WHERE tenant_id = $1 AND id = $2`, tenant, id, now, by, cutRunes(words, 1000)); err != nil {
		return c, false, err
	}
	c, err = PaidClaimTx(ctx, tx, tenant, id, nil, false)
	return c, true, err
}
