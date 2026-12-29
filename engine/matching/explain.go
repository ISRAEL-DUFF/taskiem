package matching

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
)

// Money in that is not for an invoice (docs/spec/
// money-in-not-for-an-invoice.md, phase 1). A person who may match money
// says what money in was when it was not for an invoice, an order or a
// sale: one of the reasons below, or Other in the business's own words. An
// explanation counts like a match (money_entry_reasons, 01140): what is
// left of the payment is less it, so it leaves To match and is never a
// leak; it is undone by a row naming it, never changed; money that goes
// back to the payer undoes it with the payment's matches.

// Reasons money in can be explained with.
const (
	ReasonOwnerMoney  = "owner_money"
	ReasonLoan        = "loan"
	ReasonOwnTransfer = "own_transfer"
	ReasonSale        = "sale"
	ReasonNotOurs     = "not_ours"
	ReasonOther       = "other"
)

// Limits of what a person types.
const (
	MaxWords = 60
	MaxNote  = 120
)

// Journal accounts the reasons credit (docs/spec 3.3).
const (
	AccountOwnerMoney  = "Owner's money put in"
	AccountLoans       = "Loans received"
	AccountOwnTransfer = "Transfers between own accounts"
	AccountSales       = "Sales"
	AccountOtherIncome = "Other income"
	AccountToSendBack  = "Money to send back"
)

// Reason is one reason, as the pages offer it.
type Reason struct {
	Reason string `json:"reason"`
	// Label is how a page names it ("Owner's money"); Meaning the line
	// under it.
	Label   string `json:"label"`
	Meaning string `json:"meaning"`
	// Account is the journal account it credits.
	Account string `json:"account"`
}

// Reasons are the reasons, Other last, in the order the pages list them (a
// business with no sales in the log is not offered a payout of them:
// ReasonsFor).
var Reasons = []Reason{
	{ReasonOwnerMoney, "Owner's money", "The owner or a partner put their own money in", AccountOwnerMoney},
	{ReasonLoan, "A loan", "Money borrowed, to be paid back", AccountLoans},
	{ReasonOwnTransfer, "From our own account", "Moved from another of our accounts", AccountOwnTransfer},
	{ReasonSettlement, "A payout of our sales", "Your POS or payment company sent you sales already counted here, so it is not counted again", AccountSettlement},
	{ReasonSale, "A sale with no invoice", "A customer paid for something we did not invoice", AccountSales},
	{ReasonNotOurs, "Not ours: to send back", "Sent to us by mistake", AccountToSendBack},
	{ReasonOther, "Other", "Anything else, in your own words; counted as other income", AccountOtherIncome},
}

// ReasonOf finds a reason by its key.
func ReasonOf(key string) (Reason, bool) {
	for _, r := range Reasons {
		if r.Reason == key {
			return r, true
		}
	}
	return Reason{}, false
}

// said is a reason as a sentence goes on after "it was": "the owner's
// money", "a loan".
func said(reason, words string) string {
	switch reason {
	case ReasonOwnerMoney:
		return "the owner's money"
	case ReasonLoan:
		return "a loan"
	case ReasonOwnTransfer:
		return "from our own account"
	case ReasonSettlement:
		return "a payout of sales already counted"
	case ReasonSale:
		return "a sale with no invoice"
	case ReasonNotOurs:
		return "not ours, to send back"
	}
	return "“" + words + "”"
}

// WhatItWas is an explanation in words, as Transactions and the money log
// export show it: "A loan: From Mama Bisi", "Money back from a supplier".
func WhatItWas(reason, words, note string) string {
	label := words
	if r, ok := ReasonOf(reason); ok && reason != ReasonOther {
		label = r.Label
	}
	if note != "" {
		return label + ": " + note
	}
	return label
}

// Explain is what a person says money in was.
type Explain struct {
	Reason string `json:"reason"`
	// Words are Other's: what it was, in the business's own words.
	Words string `json:"words,omitempty"`
	Note  string `json:"note,omitempty"`
	// AmountKobo is how much of it; 0 is all that is left.
	AmountKobo int64 `json:"amount_kobo,omitempty"`
	// Payout, for money from our own account, is the payout that sent it
	// there (a payout of the money log): the journal pairs the two so they
	// cancel (docs/spec 3.3, 4.2).
	Payout *uuid.UUID `json:"payout,omitempty"`

	// fits says the log is known to have the sales a payout is of.
	fits bool
}

// Explanation is what was said of money in, and whether it was undone or
// sent back.
type Explanation struct {
	ID         uuid.UUID `json:"id"`
	EntryID    uuid.UUID `json:"entry_id"`
	Reason     string    `json:"reason"`
	Words      string    `json:"words,omitempty"`
	Note       string    `json:"note,omitempty"`
	AmountKobo int64     `json:"amount_kobo"`
	// WhatItWas is it in words ("A loan: From Mama Bisi").
	WhatItWas string `json:"what_it_was"`
	// Account is the journal account it credits.
	Account string `json:"account"`
	// How: person, recognised (by Taskiem) or rule (a payer's rule).
	How string `json:"how"`
	By  string `json:"by"`
	// ByName is who said it, as a person reads it: the member's name,
	// "Taskiem" for what Taskiem recognised or did on its own (ActorName).
	ByName       string     `json:"by_name"`
	At           time.Time  `json:"at"`
	UndoneBy     string     `json:"undone_by,omitempty"`
	UndoneByName string     `json:"undone_by_name,omitempty"`
	UndoneAt     *time.Time `json:"undone_at,omitempty"`
	SentBack     *SentBack  `json:"sent_back,omitempty"`
	// Sale is the sale recorded from it (Record it as a sale, reason sale
	// only): undone with it.
	Sale *ExplainedSale `json:"sale,omitempty"`
	// Why is what Taskiem recognised it by, for how recognised or rule
	// ("From your own wallet on You").
	Why string `json:"why,omitempty"`
	// RuleID is the payer's rule that marked it (how rule), and RuleOpen
	// whether that rule still marks money: after Undo, an owner is asked
	// whether to stop it.
	RuleID   *uuid.UUID `json:"rule_id,omitempty"`
	RuleOpen bool       `json:"rule_open,omitempty"`
	// PairedPayout is the payout money from our own account was paired
	// with: the journal debits it to Transfers between own accounts.
	PairedPayout *uuid.UUID `json:"paired_payout,omitempty"`
	// Rule is the rule an owner made with Always (the explain answer only).
	Rule      *InRule `json:"rule,omitempty"`
	undoRowID *uuid.UUID
}

// ExplainedSale is the sale money explained as a sale with no invoice was
// recorded as (stock_sales, status explained).
type ExplainedSale struct {
	ID        uuid.UUID `json:"id"`
	Reference string    `json:"reference"`
	// Items is what was sold, in a few words ("3 bags Rice, 1 Garri").
	Items    string     `json:"items"`
	UndoneAt *time.Time `json:"undone_at,omitempty"`
}

// SentBack is money to send back, sent back: by a payout or refund in the
// money log, or a person's word.
type SentBack struct {
	EntryID *uuid.UUID `json:"entry_id,omitempty"`
	Note    string     `json:"note,omitempty"`
	By      string     `json:"by"`
	ByName  string     `json:"by_name"`
	At      time.Time  `json:"at"`
}

// Refusal is an explanation, undoing or sending back refused, with a code
// the pages act on: nothing_left, reversed, not_settled, customer_credit,
// not_money_in, too_much, no_sales, more_than_sales, is_a_sale
// (explaining); undone, sent_back (undoing or sending back an
// explanation); not_to_send_back, not_a_payout (sending back).
type Refusal struct {
	Code    string
	Message string
}

func (r *Refusal) Error() string { return r.Message }

func refuse(code, msg string) error { return &Refusal{Code: code, Message: msg} }

// foldWords is words as the business's quick choices tell them apart:
// lower case, one space between words.
func foldWords(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

// tidy trims what a person typed and joins its spaces.
func tidy(s string) string { return strings.Join(strings.FieldsFunc(s, unicode.IsSpace), " ") }

// check tidies an explanation and refuses one that cannot be said.
func (x *Explain) check() error {
	x.Reason, x.Words, x.Note = strings.TrimSpace(x.Reason), tidy(x.Words), tidy(x.Note)
	if _, ok := ReasonOf(x.Reason); !ok {
		return fmt.Errorf("%w: say what it was: owner_money, loan, own_transfer, settlement, sale, not_ours or other", invoicing.ErrInvalid)
	}
	switch {
	case x.Reason == ReasonOther && x.Words == "":
		return fmt.Errorf("%w: say in a few words what it was", invoicing.ErrInvalid)
	case x.Reason != ReasonOther && x.Words != "":
		return fmt.Errorf("%w: words are for Other; add a note instead", invoicing.ErrInvalid)
	case utf8.RuneCountInString(x.Words) > MaxWords:
		return fmt.Errorf("%w: what it was is at most %d characters", invoicing.ErrInvalid, MaxWords)
	case utf8.RuneCountInString(x.Note) > MaxNote:
		return fmt.Errorf("%w: the note is at most %d characters", invoicing.ErrInvalid, MaxNote)
	case x.AmountKobo < 0:
		return fmt.Errorf("%w: the amount is more than nothing", invoicing.ErrInvalid)
	case x.Payout != nil && x.Reason != ReasonOwnTransfer:
		return fmt.Errorf("%w: a payout is named only for money from our own account", invoicing.ErrInvalid)
	}
	return nil
}

// Explain says what money in (or a part of what is left of it) was, in
// one transaction (ExplainTx).
func (m *Matcher) Explain(ctx context.Context, tenant, entry uuid.UUID, x Explain, by string) (Explanation, error) {
	var out Explanation
	err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		out, err = ExplainTx(ctx, tx, tenant, entry, x, by, m.now())
		return err
	})
	return out, err
}

// ExplainTx says what money in was, in tx, under the payment's lock: what
// is left of it (or the amount asked, no more than is left) leaves To
// match; its open suggestions close and an open leak about it closes as
// resolved when nothing is left; Other's words are kept as a quick
// choice. Refused (a *Refusal) for money that is not money in that
// settled, went back, is a customer's credit, or has nothing (or less)
// left.
func ExplainTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, x Explain, by string, now time.Time) (Explanation, error) {
	return ExplainSaleTx(ctx, tx, tenant, entry, x, by, now, nil)
}

// SaleUndoer gives back the stock of a sale recorded from explained money
// when its explanation is undone, in the same transaction. engine/stock
// sets it (matching cannot import stock); with none, undoing such an
// explanation is refused, and the database would refuse it at commit.
var SaleUndoer func(ctx context.Context, tx pgx.Tx, tenant, sale uuid.UUID, by string, now time.Time) error

// ExplainSaleTx is ExplainTx; sale, when given (Record it as a sale,
// engine/stock), records the sale the money was once the explanation may
// be said, for its amount, and answers the sale's id for the explanation
// to name. The reason is then sale.
func ExplainSaleTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, x Explain, by string, now time.Time,
	sale func(amount int64) (uuid.UUID, error)) (Explanation, error) {
	if err := x.check(); err != nil {
		return Explanation{}, err
	}
	if sale != nil && x.Reason != ReasonSale {
		return Explanation{}, fmt.Errorf("%w: only a sale with no invoice is recorded as a sale", invoicing.ErrInvalid)
	}
	var direction, status, kind, currency, channel string
	var amount *int64
	var reversed int64
	var when time.Time
	err := tx.QueryRow(ctx, `SELECT direction, status, kind, amount_kobo, currency, taskiem_money_entry_reversed(id), channel, COALESCE(occurred_at, recorded_at)
		FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant, entry).
		Scan(&direction, &status, &kind, &amount, &currency, &reversed, &channel, &when)
	if errors.Is(err, pgx.ErrNoRows) {
		return Explanation{}, fmt.Errorf("%w: no such payment", invoicing.ErrNotFound)
	}
	if err != nil {
		return Explanation{}, err
	}
	switch {
	case direction != "in" || !explainable(kind):
		return Explanation{}, refuse("not_money_in", "only money that came in can be said not to be for an invoice")
	case status == "reversed" || status == "failed":
		return Explanation{}, refuse("reversed", "this money went back or never arrived, so there is nothing to explain")
	case status != "settled":
		return Explanation{}, refuse("not_settled", "this money has not arrived yet; explain it once it has")
	}
	// A later entry of the same movement may say it went back.
	var gone bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries WHERE tenant_id = $1 AND corrects = $2 AND status IN ('reversed', 'failed'))`, tenant, entry).Scan(&gone); err != nil {
		return Explanation{}, err
	}
	if gone {
		return Explanation{}, refuse("reversed", "this money went back to the payer, so there is nothing to explain")
	}
	var customers bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entry_customers WHERE entry_id = $1)`, entry).Scan(&customers); err != nil {
		return Explanation{}, err
	}
	if customers {
		return Explanation{}, refuse("customer_credit", "this is a customer's money (paid into their own account number), kept as their credit: it cannot be explained away")
	}
	if amount == nil {
		return Explanation{}, refuse("nothing_left", "this payment has no amount to explain")
	}
	left, _, err := moneylog.LockLeft(ctx, tx, entry)
	if err != nil {
		return Explanation{}, err
	}
	switch {
	case left <= 0 && reversed > 0:
		return Explanation{}, refuse("reversed", "this money went back to the payer, so there is nothing to explain")
	case left <= 0:
		return Explanation{}, refuse("nothing_left", "nothing is left of this payment to explain: undo what it counts towards first")
	case x.AmountKobo > left:
		return Explanation{}, refuse("too_much", "only "+invoicing.Naira(left)+" of this payment is left to explain")
	}
	if x.AmountKobo == 0 {
		x.AmountKobo = left
	}
	// Other in words like "POS settlement", with the sales in the log: a
	// payout of them. Never so for a sale itself, or money not in naira.
	if kind != "pos_sale" && currency == moneylog.Naira {
		if x, err = Meant(ctx, tx, tenant, channel, when, x.AmountKobo, x); err != nil {
			return Explanation{}, err
		}
	}
	if x.Reason == ReasonSettlement {
		switch {
		case kind == "pos_sale":
			return Explanation{}, refuse("is_a_sale", "this is a sale on a terminal itself, not a payout of one")
		case currency != moneylog.Naira:
			return Explanation{}, refuse("no_sales", "Taskiem counts sales in naira only, so this cannot be a payout of them. Say what it was in your own words")
		}
		if !x.fits {
			if err := settlementFits(ctx, tx, tenant, channel, when, x.AmountKobo); err != nil {
				return Explanation{}, err
			}
		}
	}
	if x.Payout != nil {
		if err := pairable(ctx, tx, tenant, *x.Payout); err != nil {
			return Explanation{}, err
		}
	}
	out := Explanation{ID: uuid.New(), EntryID: entry, Reason: x.Reason, Words: x.Words, Note: x.Note, AmountKobo: x.AmountKobo, How: "person", By: by, At: now,
		PairedPayout: x.Payout}
	var saleID *uuid.UUID
	if sale != nil {
		id, err := sale(x.AmountKobo)
		if err != nil {
			return Explanation{}, err
		}
		saleID = &id
	}
	if _, err := tx.Exec(ctx, `INSERT INTO money_entry_reasons (id, tenant_id, entry_id, reason, words, amount_kobo, note, how, by, created_at, sale_id, paired_entry)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'person', $8, $9, $10, $11)`, out.ID, tenant, entry, x.Reason, x.Words, x.AmountKobo, x.Note, by, now, saleID, x.Payout); err != nil {
		return Explanation{}, err
	}
	if x.Reason == ReasonOther {
		if _, err := tx.Exec(ctx, `INSERT INTO money_in_words (tenant_id, folded, words, uses, last_used_at) VALUES ($1, $2, $3, 1, $4)
			ON CONFLICT (tenant_id, folded) DO UPDATE SET uses = money_in_words.uses + 1, words = EXCLUDED.words, last_used_at = EXCLUDED.last_used_at`,
			tenant, foldWords(x.Words), x.Words, now); err != nil {
			return Explanation{}, err
		}
	}
	if err := settleExplained(ctx, tx, tenant, entry, now); err != nil {
		return Explanation{}, err
	}
	if left == x.AmountKobo {
		// Nothing is left: a leak about it closes as resolved, with who
		// said what it was.
		if _, err := tx.Exec(ctx, `UPDATE money_leaks SET status = 'resolved', closed_at = $3, closed_by = $4, note = $5
			WHERE tenant_id = $1 AND kind = 'unmatched' AND subject = $2 AND status = 'open'`,
			tenant, entry.String(), now, by, "Said it was "+said(x.Reason, x.Words)); err != nil {
			return Explanation{}, err
		}
	}
	if saleID != nil {
		return ExplanationOf(ctx, tx, tenant, out.ID)
	}
	out = withWords(out)
	out.ByName = actorName(ctx, tx, tenant, by)
	return out, nil
}

// explainable is a kind of money in matching looks at, so a person may
// say what it was.
func explainable(kind string) bool {
	switch kind {
	case "payment", "account_credit", "pos_sale", "statement", "cash":
		return true
	}
	return false
}

// settleExplained marks an entry after an explanation: explained when
// nothing is left (its open suggestions close), else looked at, so
// matching does not take what was explained as its own.
func settleExplained(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, now time.Time) error {
	left, _, err := moneylog.EntryLeft(ctx, tx, entry)
	if err != nil {
		return err
	}
	if left > 0 {
		_, err := tx.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state, considered_at) VALUES ($1, $2, 'unmatched', $3)
			ON CONFLICT (entry_id) DO NOTHING`, entry, tenant, now)
		return err
	}
	return matched(ctx, tx, tenant, entry, now)
}

func withWords(x Explanation) Explanation {
	x.WhatItWas = WhatItWas(x.Reason, x.Words, x.Note)
	if r, ok := ReasonOf(x.Reason); ok {
		x.Account = r.Account
	}
	return x
}

const explanationCols = `x.id, x.entry_id, x.reason, x.words, x.note, x.amount_kobo, x.how, x.by, x.created_at, u.id, u.by, u.created_at,
	x.sent_back_entry, COALESCE(x.sent_back_note, ''), COALESCE(x.sent_back_by, ''), x.sent_back_at, x.sale_id, COALESCE(s.reference, ''), s.lines, s.undone_at,
	x.why, x.rule_id, COALESCE(rl.stopped_at IS NULL, false), x.paired_entry`

const explanationFrom = ` FROM money_entry_reasons x LEFT JOIN money_entry_reasons u ON u.undoes = x.id LEFT JOIN stock_sales s ON s.id = x.sale_id
	LEFT JOIN money_in_rules rl ON rl.id = x.rule_id`

// explanationDest is where a row of explanationCols is read into.
type explanationDest struct {
	x       Explanation
	undoBy  *string
	sbEntry *uuid.UUID
	sbNote  string
	sbBy    string
	sbAt    *time.Time
	saleID  *uuid.UUID
	saleRef string
	lines   []byte
	saleOff *time.Time
}

// SaleItems says a sale's lines (stock_sales.lines) in a few words, as
// the stock pages do ("3 bags Rice, 1 Garri"); engine/stock sets it.
var SaleItems func(lines []byte) string

// saleItems is a sale's items in a few words: SaleItems, else each line's
// quantity and item ("2 Rice, 1 Garri").
func saleItems(raw []byte) string {
	if SaleItems != nil {
		return SaleItems(raw)
	}
	var lines []struct {
		Item     string `json:"item"`
		Quantity int64  `json:"quantity"`
	}
	_ = json.Unmarshal(raw, &lines)
	parts := make([]string, len(lines))
	for i, l := range lines {
		parts[i] = strconv.FormatInt(l.Quantity, 10) + " " + l.Item
	}
	return strings.Join(parts, ", ")
}

func (d *explanationDest) to() []any {
	x := &d.x
	return []any{&x.ID, &x.EntryID, &x.Reason, &x.Words, &x.Note, &x.AmountKobo, &x.How, &x.By, &x.At, &x.undoRowID, &d.undoBy, &x.UndoneAt,
		&d.sbEntry, &d.sbNote, &d.sbBy, &d.sbAt, &d.saleID, &d.saleRef, &d.lines, &d.saleOff, &x.Why, &x.RuleID, &x.RuleOpen, &x.PairedPayout}
}

func (d *explanationDest) done() Explanation {
	x := d.x
	if d.undoBy != nil {
		x.UndoneBy = *d.undoBy
	}
	if d.sbAt != nil {
		x.SentBack = &SentBack{EntryID: d.sbEntry, Note: d.sbNote, By: d.sbBy, At: *d.sbAt}
	}
	if d.saleID != nil {
		x.Sale = &ExplainedSale{ID: *d.saleID, Reference: d.saleRef, Items: saleItems(d.lines), UndoneAt: d.saleOff}
	}
	return withWords(x)
}

func scanExplanation(r pgx.CollectableRow) (Explanation, error) {
	var d explanationDest
	if err := r.Scan(d.to()...); err != nil {
		return d.x, err
	}
	return d.done(), nil
}

// ExplanationOf is one explanation (never an undoing row).
func ExplanationOf(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (Explanation, error) {
	rows, err := tx.Query(ctx, `SELECT `+explanationCols+explanationFrom+` WHERE x.tenant_id = $1 AND x.id = $2 AND x.undoes IS NULL`, tenant, id)
	if err != nil {
		return Explanation{}, err
	}
	x, err := pgx.CollectExactlyOneRow(rows, scanExplanation)
	if errors.Is(err, pgx.ErrNoRows) {
		return x, fmt.Errorf("%w: no such explanation", invoicing.ErrNotFound)
	}
	if err == nil {
		named(ctx, tx, tenant, []*Explanation{&x})
	}
	return x, err
}

// ExplanationsOf lists what was said of a movement's money (any of its
// entries), undone ones too, oldest first.
func ExplanationsOf(ctx context.Context, tx pgx.Tx, tenant, movement uuid.UUID) ([]Explanation, error) {
	rows, err := tx.Query(ctx, `SELECT `+explanationCols+explanationFrom+`
		WHERE x.tenant_id = $1 AND x.undoes IS NULL
		  AND x.entry_id IN (SELECT id FROM money_entries WHERE tenant_id = $1 AND (id = $2 OR corrects = $2))
		ORDER BY x.created_at, x.id`, tenant, movement)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, scanExplanation)
	if list == nil {
		list = []Explanation{}
	}
	if err == nil {
		ptrs := make([]*Explanation, len(list))
		for i := range list {
			ptrs[i] = &list[i]
		}
		named(ctx, tx, tenant, ptrs)
	}
	return list, err
}

// UndoExplanation undoes an explanation (UndoExplanationTx).
func (m *Matcher) UndoExplanation(ctx context.Context, tenant, id uuid.UUID, by string) (Explanation, error) {
	var out Explanation
	err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		out, err = UndoExplanationTx(ctx, tx, tenant, id, by, m.now())
		return err
	})
	return out, err
}

// UndoExplanationTx undoes an explanation, in tx, under the payment's
// lock: a row naming it, so both stay in the record. What it explained is
// back in To match as it was: the payment's closed suggestions are
// offered again when nothing else counts it. Refused once undone, and
// for money to send back that was sent back.
func UndoExplanationTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, by string, now time.Time) (Explanation, error) {
	x, err := ExplanationOf(ctx, tx, tenant, id)
	if err != nil {
		return x, err
	}
	if err := moneylog.LockEntry(ctx, tx, x.EntryID); err != nil {
		return x, err
	}
	// Read again under the lock: two people may undo it at once.
	if x, err = ExplanationOf(ctx, tx, tenant, id); err != nil {
		return x, err
	}
	switch {
	case x.UndoneAt != nil:
		return x, refuse("undone", "this was undone already")
	case x.SentBack != nil:
		return x, refuse("sent_back", "this money was sent back already, so it stays as money that was not ours")
	}
	if err := undoExplanation(ctx, tx, tenant, x, by, now); err != nil {
		return x, err
	}
	if err := invoicing.ReopenEntry(ctx, tx, tenant, x.EntryID); err != nil {
		return x, err
	}
	return ExplanationOf(ctx, tx, tenant, id)
}

// undoExplanation writes the row undoing x (the payment's lock held), and
// undoes the sale recorded from it, its stock given back.
func undoExplanation(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x Explanation, by string, now time.Time) error {
	if x.Sale != nil && x.Sale.UndoneAt == nil {
		if SaleUndoer == nil {
			return errors.New("matching: the sale recorded from this money cannot be undone here")
		}
		if err := SaleUndoer(ctx, tx, tenant, x.Sale.ID, by, now); err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, `INSERT INTO money_entry_reasons (id, tenant_id, entry_id, reason, words, amount_kobo, note, how, rule_id, by, undoes, created_at, why)
		SELECT $3, tenant_id, entry_id, reason, words, amount_kobo, note, how, rule_id, $4, id, $5, why FROM money_entry_reasons WHERE tenant_id = $1 AND id = $2`,
		tenant, x.ID, uuid.New(), by, now)
	return err
}

// UndoExplanationsTx takes back all that was said of money that is taken
// out of the log (moneylog.RemoveTx), newest first.
func UndoExplanationsTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, by string, now time.Time) error {
	_, err := undoExplanationsOf(ctx, tx, tenant, entry, by, now)
	return err
}

// undoExplanationsOf undoes every explanation of an entry not undone,
// newest first (money that went back: reversals.go); how many it undid.
func undoExplanationsOf(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, by string, now time.Time) (int, error) {
	rows, err := tx.Query(ctx, `SELECT `+explanationCols+explanationFrom+`
		WHERE x.tenant_id = $1 AND x.entry_id = $2 AND x.undoes IS NULL AND u.id IS NULL ORDER BY x.created_at DESC, x.id`, tenant, entry)
	if err != nil {
		return 0, err
	}
	list, err := pgx.CollectRows(rows, scanExplanation)
	if err != nil {
		return 0, err
	}
	for _, x := range list {
		if err := undoExplanation(ctx, tx, tenant, x, by, now); err != nil {
			return 0, err
		}
	}
	return len(list), nil
}

// SendBack records money to send back as sent back (SentBackTx).
func (m *Matcher) SendBack(ctx context.Context, tenant, id uuid.UUID, payout *uuid.UUID, note, by string) (Explanation, error) {
	var out Explanation
	err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		out, err = SentBackTx(ctx, tx, tenant, id, payout, note, by, m.now())
		return err
	})
	return out, err
}

// SentBackTx records money explained as not ours as sent back, in tx:
// by a payout or refund of the money log (any of its entries; the
// movement's first is kept), or a person's word ("sent from my bank").
// Once; never for an explanation undone or of another reason.
func SentBackTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID, payout *uuid.UUID, note, by string, now time.Time) (Explanation, error) {
	note = tidy(note)
	if (payout == nil) == (note == "") {
		return Explanation{}, fmt.Errorf("%w: name the payout that sent it back, or say how it was sent back", invoicing.ErrInvalid)
	}
	if utf8.RuneCountInString(note) > MaxNote {
		return Explanation{}, fmt.Errorf("%w: the note is at most %d characters", invoicing.ErrInvalid, MaxNote)
	}
	x, err := ExplanationOf(ctx, tx, tenant, id)
	if err != nil {
		return x, err
	}
	if err := moneylog.LockEntry(ctx, tx, x.EntryID); err != nil {
		return x, err
	}
	if x, err = ExplanationOf(ctx, tx, tenant, id); err != nil {
		return x, err
	}
	switch {
	case x.Reason != ReasonNotOurs:
		return x, refuse("not_to_send_back", "only money that was not ours is sent back")
	case x.UndoneAt != nil:
		return x, refuse("undone", "this was undone")
	case x.SentBack != nil:
		return x, refuse("sent_back", "this was sent back already")
	}
	if payout != nil {
		var out bool
		var movement uuid.UUID
		err := tx.QueryRow(ctx, `SELECT direction = 'out', COALESCE(corrects, id) FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant, *payout).Scan(&out, &movement)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && !out {
			return x, refuse("not_a_payout", "name money that went out: the payout or refund that sent it back")
		}
		if err != nil {
			return x, err
		}
		payout = &movement
	}
	if _, err := tx.Exec(ctx, `UPDATE money_entry_reasons SET sent_back_entry = $3, sent_back_note = NULLIF($4, ''), sent_back_by = $5, sent_back_at = $6
		WHERE tenant_id = $1 AND id = $2`, tenant, id, payout, note, by, now); err != nil {
		return x, err
	}
	return ExplanationOf(ctx, tx, tenant, id)
}

// ToSendBack is money explained as not ours and not yet sent back.
type ToSendBack struct {
	Explanation
	Channel    string    `json:"channel"`
	Reference  string    `json:"reference"`
	ReceivedAt time.Time `json:"received_at"`
	// Offered is a payout of the same amount within 14 days after it came,
	// not already named as sending other money back: offered as the one
	// that sent it back.
	Offered *uuid.UUID `json:"offered_payout,omitempty"`
}

// SendBackWithin is how long after money came a payout of the same amount
// is offered as the one that sent it back.
const SendBackWithin = 14 * 24 * time.Hour

// ToSendBackList lists money to send back, oldest first.
func ToSendBackList(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit int) ([]ToSendBack, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := tx.Query(ctx, `SELECT `+explanationCols+`, e.channel, e.reference, COALESCE(e.occurred_at, e.recorded_at),
			(SELECT p.id FROM money_entries p WHERE p.tenant_id = $1 AND p.direction = 'out' AND p.status = 'settled' AND p.corrects IS NULL
			   AND p.kind IN ('payout', 'refund') AND p.amount_kobo = x.amount_kobo
			   AND COALESCE(p.occurred_at, p.recorded_at) >= COALESCE(e.occurred_at, e.recorded_at)
			   AND COALESCE(p.occurred_at, p.recorded_at) < COALESCE(e.occurred_at, e.recorded_at) + $3::interval
			   AND NOT EXISTS (SELECT 1 FROM money_entry_reasons y WHERE y.tenant_id = $1 AND y.sent_back_entry = p.id)
			 ORDER BY COALESCE(p.occurred_at, p.recorded_at), p.id LIMIT 1)`+explanationFrom+` JOIN money_entries e ON e.id = x.entry_id
		WHERE x.tenant_id = $1 AND x.reason = 'not_ours' AND x.undoes IS NULL AND u.id IS NULL AND x.sent_back_at IS NULL
		ORDER BY x.created_at, x.id LIMIT $2`, tenant, limit, fmt.Sprintf("%d hours", int(SendBackWithin.Hours())))
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ToSendBack, error) {
		var t ToSendBack
		var d explanationDest
		err := r.Scan(append(d.to(), &t.Channel, &t.Reference, &t.ReceivedAt, &t.Offered)...)
		t.Explanation = d.done()
		return t, err
	})
	if list == nil {
		list = []ToSendBack{}
	}
	if err == nil {
		ptrs := make([]*Explanation, len(list))
		for i := range list {
			ptrs[i] = &list[i].Explanation
		}
		named(ctx, tx, tenant, ptrs)
	}
	return list, err
}

// Words is one of the business's own words for Other.
type Words struct {
	Words      string    `json:"words"`
	Uses       int       `json:"uses"`
	LastUsedAt time.Time `json:"last_used_at"`
}

// QuickWords are the business's own words for Other, offered as quick
// choices: its most used first, then the most recent; hidden ones left
// out.
func QuickWords(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit int) ([]Words, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := tx.Query(ctx, `SELECT words, uses, last_used_at FROM money_in_words WHERE tenant_id = $1 AND NOT hidden AND uses > 0
		ORDER BY uses DESC, last_used_at DESC, folded LIMIT $2`, tenant, limit)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Words])
	if list == nil {
		list = []Words{}
	}
	return list, err
}

// ExplainedByOthers are the explanations people other than the business's
// owners said in (from, to] and did not undo, oldest first, at most limit,
// each with who said it by name: what the owners' morning summary lists
// once (docs/spec/money-in-not-for-an-invoice.md §11, Q4).
func ExplainedByOthers(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, limit int) ([]Explanation, error) {
	rows, err := tx.Query(ctx, `SELECT r.id, r.entry_id, r.reason, r.words, r.note, r.amount_kobo, r.by, r.created_at FROM money_entry_reasons r
		WHERE r.tenant_id = $1 AND r.undoes IS NULL AND r.how = 'person' AND r.created_at > $2 AND r.created_at <= $3
		  AND NOT EXISTS (SELECT 1 FROM money_entry_reasons u WHERE u.tenant_id = r.tenant_id AND u.undoes = r.id)
		  AND NOT EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = r.tenant_id AND m.user_id::text = r.by AND m.role = 'owner')
		ORDER BY r.created_at, r.id LIMIT $4`, tenant, from, to, limit)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Explanation, error) {
		var x Explanation
		err := row.Scan(&x.ID, &x.EntryID, &x.Reason, &x.Words, &x.Note, &x.AmountKobo, &x.By, &x.At)
		x.How = "person"
		return x, err
	})
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i] = withWords(list[i])
		list[i].ByName = actorName(ctx, tx, tenant, list[i].By)
	}
	return list, nil
}
