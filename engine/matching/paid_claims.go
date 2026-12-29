package matching

import (
	"context"
	"encoding/json"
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
// matched; one counted already (recorded by hand, or matched from the
// bank) is named and nothing is counted again. Which of them it is, is
// said by the seller: where one of the first two could be it and they did
// not say, confirming is refused. paid_kobo, the receipt, the linked buyer's bill and the sales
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
	// Counted is a payment of theirs counted already that could be this
	// one (recorded by hand, or matched from the bank): the seller says
	// whether it is the same money.
	Counted *CountedMoney `json:"counted,omitempty"`
	// WaitsApproval: confirmed by one person of a school, at or above its
	// cash threshold, and waiting for a second one's approval.
	WaitsApproval bool `json:"waits_approval,omitempty"`
	// Same: it was said to be money counted already, and counted nothing.
	Same bool `json:"-"`
}

// CountedMoney is a payment counted already that could be what a claim
// says was paid: its entry and amount, where it came in and when, who
// counted it, and what of it is on which invoice (Here, the claim's).
type CountedMoney struct {
	EntryID    uuid.UUID `json:"entry_id"`
	AmountKobo int64     `json:"amount_kobo"`
	Channel    string    `json:"channel"`
	ReceivedAt time.Time `json:"received_at"`
	ByName     string    `json:"by_name,omitempty"`
	OnKobo     int64     `json:"on_kobo"`
	OnNumber   string    `json:"on_number"`
	Here       bool      `json:"here"`
	payment    uuid.UUID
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
	EXISTS (SELECT 1 FROM school_pending_postings w WHERE w.tenant_id = c.tenant_id AND w.kind = '` + RequestKind + `' AND w.status = 'pending' AND w.details->>'claim' = c.id::text),
	COALESCE((SELECT r.number FROM customer_receipts r WHERE r.tenant_id = c.tenant_id AND r.part_id = c.payment_id ORDER BY r.issued_at LIMIT 1), '')`

func scanClaim(r pgx.Row) (PaidClaim, error) {
	var c PaidClaim
	err := r.Scan(&c.ID, &c.InvoiceID, &c.InvoiceNumber, &c.Source, &c.LinkID, &c.PersonID, &c.ThreadID, &c.From, &c.AmountKobo, &c.How, &c.Note, &c.Status,
		&c.CreatedAt, &c.DecidedAt, &c.DecidedBy, &c.CountedKobo, &c.CountedHow, &c.EntryID, &c.PaymentID, &c.DeclineWords, &c.LeftKobo, &c.WaitsApproval, &c.ReceiptNumber)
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
// what claim c says was paid, or nil: money in, not counted anywhere (with
// a suggestion or none, or only just heard of), of the claim's amount (what is left of it), from ClaimWaitingDays before
// the claim to as long after; the payer's name the claim's first, then
// the nearest in time. It is offered, never matched by itself.
func (m *Matcher) WaitingFor(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c PaidClaim) (*WaitingMoney, error) {
	if c.Status == ClaimConfirmed {
		return nil, nil
	}
	span := time.Duration(ClaimWaitingDays) * 24 * time.Hour
	rows, err := tx.Query(ctx, `SELECT e.id, taskiem_money_entry_left(e.id), e.channel, COALESCE(e.occurred_at, e.recorded_at)
		FROM money_entries e LEFT JOIN money_match_state s ON s.entry_id = e.id
		WHERE e.tenant_id = $1 AND (s.state IN ('unmatched', 'suggested') OR s.state IS NULL AND e.kind IN ('payment', 'account_credit', 'statement')) AND e.direction = 'in' AND e.status = 'settled' AND e.currency = 'NGN'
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

// CountedFor is the payment counted already that could be what claim c
// says was paid (or one of amounts, the seller's figure), or nil: on the
// claim's invoice from ClaimWaitingDays before the claim, or on another of
// the same customer's since it, of that amount in all or in part; with
// nothing left to pay on the invoice, its newest payment. One another
// claim became is not it. entry, when given, is the one it must be.
func (m *Matcher) CountedFor(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c PaidClaim, entry *uuid.UUID, amounts ...int64) (*CountedMoney, error) {
	if c.Status == ClaimConfirmed {
		return nil, nil
	}
	amounts = append(amounts, c.AmountKobo)
	var w CountedMoney
	var by string
	err := tx.QueryRow(ctx, `SELECT p.id, e.id, taskiem_money_entry_countable(e.amount_kobo, e.fee_kobo, e.net), e.channel, COALESCE(e.occurred_at, e.recorded_at),
			COALESCE(p.by, ''), p.amount_kobo, i.number, p.invoice_id = $2
		FROM customer_invoice_payments p JOIN customer_invoices i ON i.id = p.invoice_id JOIN money_entries e ON e.id = p.entry_id
		WHERE p.tenant_id = $1 AND p.undoes IS NULL AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)
		  AND (p.invoice_id = $2 AND p.created_at >= $4::timestamptz - make_interval(days => $5)
		       OR p.created_at >= $4 AND i.customer_id = (SELECT customer_id FROM customer_invoices WHERE id = $2))
		  AND (p.amount_kobo = ANY ($6) OR taskiem_money_entry_countable(e.amount_kobo, e.fee_kobo, e.net) = ANY ($6) OR p.invoice_id = $2 AND $7)
		  AND NOT EXISTS (SELECT 1 FROM payment_claims o WHERE o.tenant_id = $1 AND o.entry_id = e.id AND o.id <> $3)
		  AND ($8::uuid IS NULL OR e.id = $8)
		ORDER BY p.amount_kobo = ANY ($6) OR taskiem_money_entry_countable(e.amount_kobo, e.fee_kobo, e.net) = ANY ($6) DESC, p.invoice_id = $2 DESC, p.created_at DESC, p.id LIMIT 1`,
		tenant, c.InvoiceID, c.ID, c.CreatedAt, ClaimWaitingDays, amounts, c.LeftKobo <= 0, entry).
		Scan(&w.payment, &w.EntryID, &w.AmountKobo, &w.Channel, &w.ReceivedAt, &by, &w.OnKobo, &w.OnNumber, &w.Here)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	w.ByName = ActorName(ctx, tx, tenant, by)
	return &w, nil
}

// ClaimConfirm is the seller's figure for a claim it confirms: what came
// in (it wins over the claim's), how and on which day; Entry, when the
// money is already in To match, is that money (the suggestion taken); Same
// is money counted already that it is; and neither records it as new
// money. Apart says that new money is meant where either could be it.
type ClaimConfirm struct {
	AmountKobo int64
	How        string
	PaidOn     time.Time
	Entry      *uuid.UUID
	Same       *uuid.UUID
	Apart      bool
	// Log writes new money; MoneyLog's own when nil.
	Log *moneylog.Log
	// approved: a second person approved it (approveClaim).
	approved bool
}

// heldClaim is a claim confirmed that waits for a second person, as its
// request's details keep it: nothing is written until it is approved.
type heldClaim struct {
	Claim      uuid.UUID  `json:"claim"`
	Invoice    uuid.UUID  `json:"invoice"`
	AmountKobo int64      `json:"amount_kobo"`
	How        string     `json:"how"`
	PaidOn     time.Time  `json:"paid_on"`
	Entry      *uuid.UUID `json:"entry_id,omitempty"`
	Apart      bool       `json:"apart,omitempty"`
}

// approveClaim confirms a claim a second person approved, as its requester
// (by) did.
func (m *Matcher) approveClaim(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, details []byte, by string) (Split, func(context.Context) error, error) {
	var r heldClaim
	if err := json.Unmarshal(details, &r); err != nil {
		return Split{}, nil, err
	}
	c, fresh, after, err := m.ConfirmPaidClaimTx(ctx, tx, tenant, r.Invoice, r.Claim, ClaimConfirm{AmountKobo: r.AmountKobo, How: r.How, PaidOn: r.PaidOn,
		Entry: r.Entry, Apart: r.Apart, approved: true}, by)
	if err != nil {
		return Split{}, nil, err
	}
	if !fresh {
		return Split{}, nil, fmt.Errorf("%w: this payment was confirmed and counted already", invoicing.ErrState)
	}
	x, err := m.Invoices.Get(ctx, tx, tenant, r.Invoice.String())
	return Split{Parts: []Result{{Invoice: &x}}, PartKobo: []int64{r.AmountKobo}, Entry: c.EntryID}, after, err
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
// false), counting nothing. Where money waiting or a payment counted
// already could be it, the seller says which it is (Entry, Same or Apart),
// else it is refused, so nothing is counted twice. At or above a school's
// cash threshold err is *Held: only the request for a second person is
// written, and tx is to be committed. after runs what being paid does once
// tx commits (nil when nothing was counted).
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
	if c.WaitsApproval && !in.approved {
		return c, false, nil, fmt.Errorf("%w: this payment waits for a second person's approval already", invoicing.ErrState)
	}
	if in.Same != nil {
		c, err = m.sameClaimTx(ctx, tx, tenant, c, in, by, now)
		return c, err == nil, nil, err
	}
	if in.Entry == nil && !in.Apart {
		if err := m.sayWhich(ctx, tx, tenant, c, in.AmountKobo); err != nil {
			return c, false, nil, err
		}
	}
	if in.PaidOn.IsZero() {
		in.PaidOn = now
	}
	if in.PaidOn.After(now.Add(24 * time.Hour)) {
		return c, false, nil, fmt.Errorf("%w: the date is in the future", invoicing.ErrInvalid)
	}
	// Held for a second person, what was written is taken back and only
	// the request kept.
	outer := tx
	if tx, err = outer.Begin(ctx); err != nil {
		return c, false, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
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
		if state != "" && state != "unmatched" && state != "suggested" || left <= 0 {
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
		payer := c.From
		if payer == "" && c.Source == ClaimFromPerson {
			payer = x.Customer.Name // a person's claim names no one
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
		how: "manual", by: by, reasons: []string{"paid outside Taskiem: " + c.From + " said so, and it was confirmed"}, creditRest: credit, approved: in.approved})
	if err != nil {
		return c, false, nil, err
	}
	if held != nil {
		if err := tx.Rollback(ctx); err != nil {
			return c, false, nil, err
		}
		raw, _ := json.Marshal(heldClaim{Claim: c.ID, Invoice: invoice, AmountKobo: in.AmountKobo, How: in.How, PaidOn: in.PaidOn, Entry: in.Entry, Apart: in.Apart})
		if err := held.ask(ctx, outer, tenant, raw, by); err != nil {
			return c, false, nil, err
		}
		c.WaitsApproval = true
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
	if c, err = PaidClaimTx(ctx, tx, tenant, id, nil, false); err != nil {
		return c, false, nil, err
	}
	return c, true, func(ctx context.Context) error { return m.paid(ctx, tenant, done) }, tx.Commit(ctx)
}

// sayWhich refuses a claim confirmed as new money while a payment counted
// already, or money waiting in To match, could be it: the seller says
// which it is.
func (m *Matcher) sayWhich(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c PaidClaim, amount int64) error {
	n, err := m.CountedFor(ctx, tx, tenant, c, nil, amount)
	if err != nil {
		return err
	}
	if n != nil {
		return fmt.Errorf("%w: %s was counted on %s already. Say if this is the same payment or another one", invoicing.ErrState, invoicing.Naira(n.OnKobo), n.OnNumber)
	}
	w, err := m.WaitingFor(ctx, tx, tenant, c)
	if err != nil {
		return err
	}
	if w != nil {
		return fmt.Errorf("%w: %s is waiting in To match and could be this payment. Say if it is, or if this is another one", invoicing.ErrState, invoicing.Naira(w.AmountKobo))
	}
	return nil
}

// sameClaimTx closes a claim with the payment counted already that it is:
// nothing is counted again.
func (m *Matcher) sameClaimTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c PaidClaim, in ClaimConfirm, by string, now time.Time) (PaidClaim, error) {
	n, err := m.CountedFor(ctx, tx, tenant, c, in.Same, in.AmountKobo)
	if err != nil {
		return c, err
	}
	if n == nil {
		return c, fmt.Errorf("%w: that payment is not counted for this customer any more", invoicing.ErrState)
	}
	var payment *uuid.UUID
	if n.Here {
		payment = &n.payment
	}
	how := "transfer"
	if n.Channel == "cash" || n.Channel == "other" {
		how = n.Channel
	}
	if _, err := tx.Exec(ctx, `UPDATE payment_claims SET status = 'confirmed', decided_at = $3, decided_by = $4, counted_kobo = $5, counted_how = $6,
		entry_id = $7, payment_id = $8 WHERE tenant_id = $1 AND id = $2`, tenant, c.ID, now, by, n.OnKobo, how, n.EntryID, payment); err != nil {
		return c, err
	}
	c, err = PaidClaimTx(ctx, tx, tenant, c.ID, nil, false)
	c.Same = true
	return c, err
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
	if c.WaitsApproval {
		return c, false, fmt.Errorf("%w: this payment was confirmed and waits for a second person's approval", invoicing.ErrState)
	}
	if _, err := tx.Exec(ctx, `UPDATE payment_claims SET status = 'not_received', decided_at = $3, decided_by = $4, decline_words = NULLIF($5, '')
		WHERE tenant_id = $1 AND id = $2`, tenant, id, now, by, cutRunes(words, 1000)); err != nil {
		return c, false, err
	}
	c, err = PaidClaimTx(ctx, tx, tenant, id, nil, false)
	return c, true, err
}
