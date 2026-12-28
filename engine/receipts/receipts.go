// Package receipts keeps the receipts and credit notes of a business's
// sales (docs/spec/invoices-and-money-log.md §6.7; migration 01496).
//
// Every payment counted towards an invoice or an order, however it came
// (its account number, matching, a wallet, cash posted in the chat, the
// customer's credit), gets a receipt of the business's own, numbered
// RCT-YYYY-NNNN per business and year, once per payment part (the part is
// the key): Issue, in the transaction that counts it. It is voided, never
// deleted, when its part is undone or its money went back (VoidParts).
// Money of the customer's kept as their credit (a transfer that came after
// the invoice was paid, more than was due, a wallet payment that came
// second) gets a credit note, CRN-YYYY-NNNN (IssueCredit).
//
// Each has a token of its own, unguessable and unrelated to its number,
// sealed in its row: /r/<token> on the public host answers Valid or
// Voided. Sending them into the chats is the API's (api/receipts_tell.go):
// a row not yet told (told_at) is the outbox, sent after the transaction
// that wrote it commits. School term invoices keep their own receipts
// (engine/schools) and get none here.
package receipts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/secrets"
)

// Sealer seals and opens a receipt's token (the business's vault).
type Sealer interface {
	SealTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, category string, value any) (map[string]any, error)
	SealUnderTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, subject, category string, value any) (map[string]any, error)
	OpenTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, env map[string]any) (any, error)
}

// WalletChannel is the money log's channel of Taskiem wallet to wallet
// transfers (runtime.WalletTransferChannel).
const WalletChannel = "iswallet/" + secrets.PlatformName

// Methods a payment was made by.
const (
	Transfer = "transfer"
	Wallet   = "wallet"
	Card     = "card"
	Cash     = "cash"
	Credit   = "credit"
	Other    = "other"
)

// Why money was kept as the customer's credit.
const (
	PaidTwice       = "paid_twice"        // a transfer that came after the invoice was paid
	Overpaid        = "overpaid"          // more than was due
	WalletAfterPaid = "wallet_after_paid" // a wallet payment that came after the invoice was paid
)

// ErrNotFound: no receipt or credit note of the business by that id or number.
var ErrNotFound = errors.New("receipts: not found")

// Receipt is a receipt as the business's and the customer's pages show it.
type Receipt struct {
	ID            uuid.UUID  `json:"id"`
	Number        string     `json:"number"`
	InvoiceID     *uuid.UUID `json:"invoice_id,omitempty"`
	InvoiceNumber string     `json:"invoice_number,omitempty"`
	OrderID       *uuid.UUID `json:"order_id,omitempty"`
	OrderRef      string     `json:"order_reference,omitempty"`
	PartID        *uuid.UUID `json:"-"`
	AmountKobo    int64      `json:"amount_kobo"`
	TotalKobo     int64      `json:"total_kobo"`
	// LeftKobo is what was still to pay after this payment ("₦600 still
	// to pay"); 0 is paid in full.
	LeftKobo     int64      `json:"left_kobo"`
	Method       string     `json:"method"`
	MethodDetail string     `json:"method_detail,omitempty"`
	PaidAt       time.Time  `json:"paid_at"`
	IssuedAt     time.Time  `json:"issued_at"`
	Voided       bool       `json:"voided"`
	VoidedAt     *time.Time `json:"voided_at,omitempty"`
	VoidReason   string     `json:"void_reason,omitempty"`
	// Link is the public check page (empty when no public host is served).
	Link string `json:"link,omitempty"`
	// Told: sent into the chats; VoidTold: its voiding was.
	Told     bool `json:"-"`
	VoidTold bool `json:"-"`

	token map[string]any
}

// CreditNote is a credit note: money of the customer's kept as their
// credit with the business, from an invoice.
type CreditNote struct {
	ID            uuid.UUID `json:"id"`
	Number        string    `json:"number"`
	InvoiceID     uuid.UUID `json:"invoice_id"`
	InvoiceNumber string    `json:"invoice_number"`
	EntryID       uuid.UUID `json:"-"`
	AmountKobo    int64     `json:"amount_kobo"`
	Reason        string    `json:"reason"`
	Method        string    `json:"method"`
	IssuedAt      time.Time `json:"issued_at"`
	Link          string    `json:"link,omitempty"`
	Told          bool      `json:"-"`

	token map[string]any
}

// In is a payment to issue a receipt for.
type In struct {
	Invoice *uuid.UUID
	Order   *uuid.UUID
	// Key is the payment part the receipt is for, once: "invoice_part:<id>",
	// "order_part:<id>" or "order_paid:<order id>".
	Key        string
	Part       *uuid.UUID
	AmountKobo int64
	TotalKobo  int64
	LeftKobo   int64
	Method     string
	Detail     string
	PaidAt     time.Time
	By         string
	// Subject is the customer's personal-data subject the token is sealed
	// under (erasing them ends the receipt's link); empty seals it alone.
	Subject string

	// past: a past payment's receipt numbered in its own series,
	// RCT-YYYY-Pnnnn (Backfill).
	past bool
}

// InvoicePartKey is the key of a receipt for an invoice's payment part.
func InvoicePartKey(part uuid.UUID) string { return "invoice_part:" + part.String() }

// OrderPartKey is the key of a receipt for an order's payment part.
func OrderPartKey(part uuid.UUID) string { return "order_part:" + part.String() }

// OrderPaidKey is the key of a receipt for an order paid with no money
// log entry (its own payment check found it paid).
func OrderPaidKey(order uuid.UUID) string { return "order_paid:" + order.String() }

// TokenHash is what finds a receipt or credit note from its check link's
// token; the same hash school receipts use, so /r/<token> answers both.
func TokenHash(token string) []byte {
	h := sha256.Sum256([]byte("taskiem receipt " + token))
	return h[:]
}

// Link is the check page of a token: /r/<token> on base.
func Link(base, token string) string {
	if base == "" || token == "" {
		return ""
	}
	return strings.TrimRight(base, "/") + "/r/" + token
}

// nextNumber takes the next number of a series for the business, this
// year (Lagos's), under the counter's row lock.
// The series RCP is a past payment's receipt issued after the business's
// live receipts began: RCT-YYYY-Pnnnn.
func nextNumber(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, series string, at time.Time) (string, error) {
	year := at.In(lagos()).Year()
	var seq int
	if err := tx.QueryRow(ctx, `INSERT INTO customer_doc_counters (tenant_id, series, year, next) VALUES ($1, $2, $3, 2)
		ON CONFLICT (tenant_id, series, year) DO UPDATE SET next = customer_doc_counters.next + 1 RETURNING next - 1`, tenant, series, year).Scan(&seq); err != nil {
		return "", err
	}
	if series == pastSeries {
		return fmt.Sprintf("RCT-%04d-P%04d", year, seq), nil
	}
	return fmt.Sprintf("%s-%04d-%04d", series, year, seq), nil
}

// pastSeries numbers past payments' receipts issued after live ones.
const pastSeries = "RCP"

func lagos() *time.Location {
	if l, err := time.LoadLocation("Africa/Lagos"); err == nil {
		return l
	}
	return time.FixedZone("WAT", 3600)
}

// newToken is a fresh token, sealed.
func newToken(ctx context.Context, tx pgx.Tx, v Sealer, tenant uuid.UUID, subject string) (string, map[string]any, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	var env map[string]any
	var err error
	if subject != "" {
		env, err = v.SealUnderTx(ctx, tx, tenant, subject, "other", token)
	}
	if subject == "" || err != nil {
		// No subject, or theirs is gone: sealed on its own.
		env, err = v.SealTx(ctx, tx, tenant, "other", token)
	}
	return token, env, err
}

// Issue writes the receipt for a payment part, once: a part with a
// receipt answers it (fresh false). Called in the transaction that counts
// the part.
func Issue(ctx context.Context, tx pgx.Tx, v Sealer, tenant uuid.UUID, in In) (Receipt, bool, error) {
	if in.Invoice == nil && in.Order == nil || in.Key == "" || in.AmountKobo <= 0 {
		return Receipt{}, false, errors.New("receipts: a receipt needs an invoice or order, its part and an amount")
	}
	if v == nil {
		return Receipt{}, false, errors.New("receipts: no vault to seal the receipt's token")
	}
	if in.By != BackfillBy {
		// The business's past payments first, while they are still due
		// their receipts, so the numbers follow the order things were paid.
		catchUp(ctx, tx, v, tenant)
	}
	// One at a time for a part: two counts at once write one receipt.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('taskiem receipt ' || $1::text || ' ' || $2, 0))`, tenant, in.Key); err != nil {
		return Receipt{}, false, err
	}
	if r, err := scanOne(tx.QueryRow(ctx, `SELECT `+receiptCols+` WHERE r.tenant_id = $1 AND r.part_key = $2`, tenant, in.Key)); err == nil {
		return r, false, nil
	} else if !errors.Is(err, ErrNotFound) {
		return Receipt{}, false, err
	}
	if in.PaidAt.IsZero() {
		in.PaidAt = time.Now()
	}
	switch in.Method {
	case Transfer, Wallet, Card, Cash, Credit, Other:
	default:
		in.Method = Other
	}
	series := "RCT"
	if in.past {
		series = pastSeries
	}
	number, err := nextNumber(ctx, tx, tenant, series, in.PaidAt)
	if err != nil {
		return Receipt{}, false, err
	}
	token, env, err := newToken(ctx, tx, v, tenant, in.Subject)
	if err != nil {
		return Receipt{}, false, err
	}
	if in.By == "" {
		in.By = "system:receipts"
	}
	id := uuid.Must(uuid.NewV7())
	if _, err := tx.Exec(ctx, `INSERT INTO customer_receipts (id, tenant_id, number, invoice_id, order_id, part_key, part_id, amount_kobo, total_kobo, left_kobo,
		method, method_detail, paid_at, token_hash, token, issued_by) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`,
		id, tenant, number, in.Invoice, in.Order, in.Key, in.Part, in.AmountKobo, max(in.TotalKobo, 0), max(in.LeftKobo, 0),
		in.Method, cut(in.Detail, 100), in.PaidAt, TokenHash(token), env, in.By); err != nil {
		return Receipt{}, false, err
	}
	r, err := Get(ctx, tx, tenant, id.String())
	return r, true, err
}

// VoidParts voids the receipts of payment parts undone (or whose money
// went back); it answers how many it voided. Their voiding is told with
// the next sweep.
func VoidParts(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, parts []uuid.UUID, reason string) (int, error) {
	if len(parts) == 0 {
		return 0, nil
	}
	tag, err := tx.Exec(ctx, `UPDATE customer_receipts SET voided_at = now(), void_reason = $3 WHERE tenant_id = $1 AND part_id = ANY ($2) AND voided_at IS NULL`,
		tenant, parts, cut(reason, 200))
	return int(tag.RowsAffected()), err
}

// ToldTx has the receipt of a payment part, and its voiding, told already:
// what it says was said another way.
func ToldTx(ctx context.Context, tx pgx.Tx, tenant, part uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE customer_receipts SET told_at = COALESCE(told_at, now()), void_told_at = CASE WHEN voided_at IS NOT NULL THEN COALESCE(void_told_at, now()) END
		WHERE tenant_id = $1 AND part_id = $2`, tenant, part)
	return err
}

// VoidKey voids the receipt of one part key (an order's paid key).
func VoidKey(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, key, reason string) (int, error) {
	tag, err := tx.Exec(ctx, `UPDATE customer_receipts SET voided_at = now(), void_reason = $3 WHERE tenant_id = $1 AND part_key = $2 AND voided_at IS NULL`,
		tenant, key, cut(reason, 200))
	return int(tag.RowsAffected()), err
}

// CreditIn is money kept as a customer's credit, from an invoice.
type CreditIn struct {
	Invoice    uuid.UUID
	Entry      uuid.UUID
	AmountKobo int64
	Reason     string
	Method     string
	By         string
	Subject    string
}

// IssueCredit writes the credit note for money kept as credit, once per
// entry and invoice.
func IssueCredit(ctx context.Context, tx pgx.Tx, v Sealer, tenant uuid.UUID, in CreditIn) (CreditNote, bool, error) {
	if in.AmountKobo <= 0 {
		return CreditNote{}, false, errors.New("receipts: a credit note needs an amount")
	}
	if v == nil {
		return CreditNote{}, false, errors.New("receipts: no vault to seal the credit note's token")
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('taskiem credit note ' || $1::text || ' ' || $2::text, 0))`, in.Entry, in.Invoice); err != nil {
		return CreditNote{}, false, err
	}
	if c, err := scanCredit(tx.QueryRow(ctx, `SELECT `+creditCols+` WHERE c.tenant_id = $1 AND c.entry_id = $2 AND c.invoice_id = $3`, tenant, in.Entry, in.Invoice)); err == nil {
		return c, false, nil
	} else if !errors.Is(err, ErrNotFound) {
		return CreditNote{}, false, err
	}
	switch in.Reason {
	case PaidTwice, Overpaid, WalletAfterPaid:
	default:
		in.Reason = Overpaid
	}
	switch in.Method {
	case Transfer, Wallet, Card, Cash, Credit, Other:
	default:
		in.Method = Other
	}
	number, err := nextNumber(ctx, tx, tenant, "CRN", time.Now())
	if err != nil {
		return CreditNote{}, false, err
	}
	token, env, err := newToken(ctx, tx, v, tenant, in.Subject)
	if err != nil {
		return CreditNote{}, false, err
	}
	if in.By == "" {
		in.By = "system:receipts"
	}
	id := uuid.Must(uuid.NewV7())
	if _, err := tx.Exec(ctx, `INSERT INTO customer_credit_notes (id, tenant_id, number, invoice_id, entry_id, amount_kobo, reason, method, token_hash, token, issued_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`, id, tenant, number, in.Invoice, in.Entry, in.AmountKobo, in.Reason, in.Method, TokenHash(token), env, in.By); err != nil {
		return CreditNote{}, false, err
	}
	c, err := GetCredit(ctx, tx, tenant, id.String())
	return c, true, err
}

// --- reading ---

const receiptCols = `r.id, r.number, r.invoice_id, COALESCE(i.number, ''), r.order_id, COALESCE(o.reference, ''), r.part_id, r.amount_kobo, r.total_kobo, r.left_kobo,
	r.method, r.method_detail, r.paid_at, r.issued_at, r.voided_at, COALESCE(r.void_reason, ''), r.token, r.told_at IS NOT NULL, r.void_told_at IS NOT NULL
	FROM customer_receipts r LEFT JOIN customer_invoices i ON i.id = r.invoice_id LEFT JOIN storefront_orders o ON o.id = r.order_id`

func scanReceipt(row pgx.Row) (Receipt, error) {
	var r Receipt
	err := row.Scan(&r.ID, &r.Number, &r.InvoiceID, &r.InvoiceNumber, &r.OrderID, &r.OrderRef, &r.PartID, &r.AmountKobo, &r.TotalKobo, &r.LeftKobo,
		&r.Method, &r.MethodDetail, &r.PaidAt, &r.IssuedAt, &r.VoidedAt, &r.VoidReason, &r.token, &r.Told, &r.VoidTold)
	r.Voided = r.VoidedAt != nil
	return r, err
}

func scanOne(row pgx.Row) (Receipt, error) {
	r, err := scanReceipt(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Receipt{}, ErrNotFound
	}
	return r, err
}

// Get reads one of the business's receipts by its id or number.
func Get(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, idOrNumber string) (Receipt, error) {
	if id, err := uuid.Parse(idOrNumber); err == nil {
		return scanOne(tx.QueryRow(ctx, `SELECT `+receiptCols+` WHERE r.tenant_id = $1 AND r.id = $2`, tenant, id))
	}
	return scanOne(tx.QueryRow(ctx, `SELECT `+receiptCols+` WHERE r.tenant_id = $1 AND r.number = $2`, tenant, strings.ToUpper(strings.TrimSpace(idOrNumber))))
}

// ForPart is the receipt of an invoice's payment part, if any.
func ForPart(ctx context.Context, tx pgx.Tx, tenant, part uuid.UUID) (Receipt, bool, error) {
	r, err := scanOne(tx.QueryRow(ctx, `SELECT `+receiptCols+` WHERE r.tenant_id = $1 AND r.part_id = $2 ORDER BY r.issued_at DESC LIMIT 1`, tenant, part))
	if errors.Is(err, ErrNotFound) {
		return Receipt{}, false, nil
	}
	return r, err == nil, err
}

// OfInvoice lists an invoice's receipts, oldest first.
func OfInvoice(ctx context.Context, tx pgx.Tx, tenant, invoice uuid.UUID) ([]Receipt, error) {
	return list(ctx, tx, `SELECT `+receiptCols+` WHERE r.tenant_id = $1 AND r.invoice_id = $2 ORDER BY r.issued_at, r.number`, tenant, invoice)
}

// OfOrder lists an order's receipts, oldest first.
func OfOrder(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID) ([]Receipt, error) {
	return list(ctx, tx, `SELECT `+receiptCols+` WHERE r.tenant_id = $1 AND r.order_id = $2 ORDER BY r.issued_at, r.number`, tenant, order)
}

// Telling the chats of a receipt or credit note: how long a server's
// claim on one lasts (Untold), how often it is tried (TellMaxTries), and
// how long it waits after a failure (TellBackoff).
const (
	TellLease    = 2 * time.Minute
	TellMaxTries = 10
)

// TellBackoff is how long a receipt (credit note) waits to be told again
// after its tries-th failure: a minute, doubling, at most six hours.
func TellBackoff(tries int) time.Duration {
	d := time.Minute
	for i := 1; i < tries && d < 6*time.Hour; i++ {
		d *= 2
	}
	return min(d, 6*time.Hour)
}

// Untold claims receipts still to send, or whose voiding is, oldest
// first, for this server to tell: each is leased (tell_claimed_until, in
// the claiming UPDATE, committed with the caller's transaction), so no
// other server takes it until it is told (MarkTold), its telling failed
// (MarkTellFailed) or the lease ran out. One backing off after a failure,
// or given up on after TellMaxTries, is not claimed.
func Untold(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit int) ([]Receipt, error) {
	rows, err := tx.Query(ctx, `UPDATE customer_receipts SET tell_claimed_until = now() + make_interval(secs => $3)
		WHERE id IN (SELECT id FROM customer_receipts WHERE tenant_id = $1 AND (told_at IS NULL OR voided_at IS NOT NULL AND void_told_at IS NULL)
		    AND tell_tries < $4 AND (tell_after IS NULL OR tell_after <= now()) AND (tell_claimed_until IS NULL OR tell_claimed_until <= now())
		  ORDER BY issued_at, number LIMIT $2 FOR UPDATE SKIP LOCKED)
		RETURNING id`, tenant, limit, TellLease.Seconds(), TellMaxTries)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	return list(ctx, tx, `SELECT `+receiptCols+` WHERE r.tenant_id = $1 AND r.id = ANY ($2) ORDER BY r.issued_at, r.number`, tenant, ids)
}

// MarkTellFailed records that telling a receipt failed: it is tried again
// after TellBackoff, its lease let go. It answers the tries so far; at
// TellMaxTries it is given up on (the caller says so).
func MarkTellFailed(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (int, error) {
	return markFailed(ctx, tx, "customer_receipts", tenant, id)
}

// MarkCreditTellFailed is MarkTellFailed for a credit note.
func MarkCreditTellFailed(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (int, error) {
	return markFailed(ctx, tx, "customer_credit_notes", tenant, id)
}

func markFailed(ctx context.Context, tx pgx.Tx, table string, tenant, id uuid.UUID) (int, error) {
	var tries int
	err := tx.QueryRow(ctx, `UPDATE `+table+` SET tell_tries = tell_tries + 1, tell_claimed_until = NULL WHERE tenant_id = $1 AND id = $2 RETURNING tell_tries`,
		tenant, id).Scan(&tries)
	if err != nil {
		return 0, err
	}
	_, err = tx.Exec(ctx, `UPDATE `+table+` SET tell_after = now() + make_interval(secs => $3) WHERE tenant_id = $1 AND id = $2`, tenant, id, TellBackoff(tries).Seconds())
	return tries, err
}

func list(ctx context.Context, tx pgx.Tx, q string, args ...any) ([]Receipt, error) {
	rows, err := tx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Receipt, error) { return scanReceipt(r) })
	if out == nil {
		out = []Receipt{}
	}
	return out, err
}

// MarkTold records that a receipt (its voiding, when voided) was sent.
func MarkTold(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, voided bool) error {
	_, err := tx.Exec(ctx, `UPDATE customer_receipts SET told_at = COALESCE(told_at, now()),
		void_told_at = CASE WHEN $3 THEN COALESCE(void_told_at, now()) ELSE void_told_at END,
		tell_claimed_until = NULL, tell_tries = 0, tell_after = NULL WHERE tenant_id = $1 AND id = $2`, tenant, id, voided)
	return err
}

//nolint:gosec // G101: SQL column names (c.token is the credit note's check-link token column), not a credential
const creditCols = `c.id, c.number, c.invoice_id, i.number, c.entry_id, c.amount_kobo, c.reason, c.method, c.issued_at, c.token, c.told_at IS NOT NULL
	FROM customer_credit_notes c JOIN customer_invoices i ON i.id = c.invoice_id`

func scanCredit(row pgx.Row) (CreditNote, error) {
	var c CreditNote
	err := row.Scan(&c.ID, &c.Number, &c.InvoiceID, &c.InvoiceNumber, &c.EntryID, &c.AmountKobo, &c.Reason, &c.Method, &c.IssuedAt, &c.token, &c.Told)
	if errors.Is(err, pgx.ErrNoRows) {
		return CreditNote{}, ErrNotFound
	}
	return c, err
}

// GetCredit reads one of the business's credit notes by its id or number.
func GetCredit(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, idOrNumber string) (CreditNote, error) {
	if id, err := uuid.Parse(idOrNumber); err == nil {
		return scanCredit(tx.QueryRow(ctx, `SELECT `+creditCols+` WHERE c.tenant_id = $1 AND c.id = $2`, tenant, id))
	}
	return scanCredit(tx.QueryRow(ctx, `SELECT `+creditCols+` WHERE c.tenant_id = $1 AND c.number = $2`, tenant, strings.ToUpper(strings.TrimSpace(idOrNumber))))
}

// CreditsOfInvoice lists an invoice's credit notes, oldest first.
func CreditsOfInvoice(ctx context.Context, tx pgx.Tx, tenant, invoice uuid.UUID) ([]CreditNote, error) {
	rows, err := tx.Query(ctx, `SELECT `+creditCols+` WHERE c.tenant_id = $1 AND c.invoice_id = $2 ORDER BY c.issued_at, c.number`, tenant, invoice)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (CreditNote, error) { return scanCredit(r) })
	if out == nil {
		out = []CreditNote{}
	}
	return out, err
}

// UntoldCredits claims credit notes still to send, oldest first, as
// Untold claims receipts.
func UntoldCredits(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit int) ([]CreditNote, error) {
	idRows, err := tx.Query(ctx, `UPDATE customer_credit_notes SET tell_claimed_until = now() + make_interval(secs => $3)
		WHERE id IN (SELECT id FROM customer_credit_notes WHERE tenant_id = $1 AND told_at IS NULL
		    AND tell_tries < $4 AND (tell_after IS NULL OR tell_after <= now()) AND (tell_claimed_until IS NULL OR tell_claimed_until <= now())
		  ORDER BY issued_at, number LIMIT $2 FOR UPDATE SKIP LOCKED)
		RETURNING id`, tenant, limit, TellLease.Seconds(), TellMaxTries)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(idRows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT `+creditCols+` WHERE c.tenant_id = $1 AND c.id = ANY ($2) ORDER BY c.issued_at, c.number`, tenant, ids)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (CreditNote, error) { return scanCredit(r) })
	if out == nil {
		out = []CreditNote{}
	}
	return out, err
}

// MarkCreditTold records that a credit note was sent.
func MarkCreditTold(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE customer_credit_notes SET told_at = COALESCE(told_at, now()), tell_claimed_until = NULL, tell_tries = 0, tell_after = NULL
		WHERE tenant_id = $1 AND id = $2`, tenant, id)
	return err
}

// WithLink opens the receipt's token and sets its check link on base
// (nothing when base is empty, or the token's subject was erased).
func (r *Receipt) WithLink(ctx context.Context, tx pgx.Tx, v Sealer, tenant uuid.UUID, base string) error {
	link, err := openLink(ctx, tx, v, tenant, base, r.token)
	r.Link = link
	return err
}

// WithLink is Receipt.WithLink for a credit note.
func (c *CreditNote) WithLink(ctx context.Context, tx pgx.Tx, v Sealer, tenant uuid.UUID, base string) error {
	link, err := openLink(ctx, tx, v, tenant, base, c.token)
	c.Link = link
	return err
}

func openLink(ctx context.Context, tx pgx.Tx, v Sealer, tenant uuid.UUID, base string, env map[string]any) (string, error) {
	if base == "" || v == nil || env == nil {
		return "", nil
	}
	t, err := v.OpenTx(ctx, tx, tenant, env)
	if err != nil {
		return "", nil //nolint:nilerr // erased: the receipt stands, its link is gone
	}
	s, _ := t.(string)
	return Link(base, s), nil
}

// MethodOf says how a payment came, from its money log entry's channel,
// kind and reference and who counted it. Taskiem's wallet channel carries
// both wallet to wallet transfers and bank transfers into the business's
// one-time and permanent numbers (16 December 2026): only a wallet to
// wallet transfer (its reference transfer:<id>, IsWalletTransfer) is the
// wallet; a credit to a number is a transfer. reference "" (no entry to
// read) on the wallet channel stays the wallet, as the payer's own wallet
// paths count it.
func MethodOf(channel, kind, by, reference string, walletChannel string) string {
	switch {
	case by == "system:credit":
		return Credit
	case channel == walletChannel && walletChannel != "" && (reference == "" || IsWalletTransfer(reference)):
		return Wallet
	case kind == "cash" || channel == "cash" || strings.HasPrefix(channel, "cash/") || channel == "petty-cash":
		return Cash
	case kind == "card":
		return Card
	case channel == Other:
		// Paid some other way, said by the customer and confirmed by the
		// business (a payment claim, engine/matching).
		return Other
	case channel != "":
		return Transfer
	}
	return Other
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// Naira formats kobo as naira ("₦1,400", "₦1,400.50").
func Naira(kobo int64) string {
	if kobo < 0 {
		return "−" + Naira(-kobo)
	}
	n, k := kobo/100, kobo%100
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if k != 0 {
		return fmt.Sprintf("₦%s.%02d", s, k)
	}
	return "₦" + s
}

// walletTransferPrefix starts the money log reference of a wallet to
// wallet transfer (moneylog.WalletTransferRef).
const walletTransferPrefix = "transfer:"

// IsWalletTransfer reports whether a money log entry's reference is a
// Taskiem wallet to wallet transfer's (moneylog.WalletTransferRef).
func IsWalletTransfer(reference string) bool {
	return strings.HasPrefix(reference, walletTransferPrefix)
}

// EntryMethod is how a money log entry's money came (MethodOf) and, for a
// transfer, the bank of the number it was paid into where Taskiem knows it:
// a one-time number (customer_invoice_accounts, by the entry's reference),
// else a customer's permanent number (customer_accounts, by its reference
// or account number). channel stands in for an entry not found, or one
// that names no channel.
func EntryMethod(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, entry *uuid.UUID, channel, by string) (method, bank string, at *time.Time, err error) {
	var kind, reference, own string
	if entry != nil {
		err = tx.QueryRow(ctx, `SELECT COALESCE(e.channel, ''), COALESCE(e.kind, ''), COALESCE(e.reference, ''), COALESCE(e.occurred_at, e.recorded_at),
				COALESCE((SELECT a.bank_name FROM customer_invoice_accounts a WHERE a.tenant_id = e.tenant_id AND a.payment_id = e.reference AND a.bank_name <> '' LIMIT 1),
				         (SELECT c.bank_name FROM customer_accounts c WHERE c.tenant_id = e.tenant_id AND c.channel = e.channel AND c.bank_name <> ''
				             AND (c.reference = e.reference OR c.account_number = e.account_number) LIMIT 1), '')
			FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2`, tenant, *entry).Scan(&own, &kind, &reference, &at, &bank)
		if errors.Is(err, pgx.ErrNoRows) {
			err = nil
		}
		if err != nil {
			return "", "", nil, err
		}
		if own != "" {
			channel = own
		}
	}
	method = MethodOf(channel, kind, by, reference, WalletChannel)
	if method != Transfer {
		bank = ""
	}
	return method, bank, at, nil
}
