package matching

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Payment is money received that no invoice counts and no suggestion
// waits on: what a person matches by hand.
type Payment struct {
	EntryID    uuid.UUID `json:"entry_id"`
	AmountKobo *int64    `json:"amount_kobo"`
	// LeftKobo is what is left of it to match: less than the amount when
	// part of it counts towards an invoice or order already (a split, or a
	// part undone).
	LeftKobo  *int64    `json:"left_kobo"`
	Channel   string    `json:"channel"`
	Reference string    `json:"reference"`
	When      time.Time `json:"received_at"`
	Kind      string    `json:"kind"`
	// HeldReason says why matching held it for a person, when it did: a
	// credit to a customer's account whose account number or reference
	// disagrees with what Taskiem registered.
	HeldReason string `json:"held_reason,omitempty"`
	// Currency is the money's when it is not naira ("USD"): the amounts
	// are then in that currency's smallest unit, and nothing counts it.
	Currency string `json:"currency,omitempty"`
	// PaidBy is whose payment a person said it was as they recorded it by
	// hand ("Paid by Ada Obi"), for one undone since; the API says it, the
	// name masked, in place of a Reference made for the record's own use.
	PaidBy string `json:"-"`
	// CouldBeOwed is money that may be for an invoice or order (docs/spec/
	// money-in-not-for-an-invoice.md 5.1), with why: To match lists it
	// under Could be owed, the rest under Not explained yet.
	CouldBeOwed bool   `json:"could_be_owed"`
	OwedWhy     string `json:"owed_why,omitempty"`
	// OfferedSale is a sale recorded that day, waiting for money of this
	// amount, that this money could be (where the business keeps stock;
	// docs/spec/money-in-not-for-an-invoice.md 4.4): taken with
	// POST /v1/money/entries/{id}/sale {"sale_id"}.
	OfferedSale *SaleOffer `json:"offered_sale,omitempty"`
	// Recognised is what Taskiem recognises it as, offered as a suggestion
	// (docs/spec/money-in-not-for-an-invoice.md 4.4, Q6): Matcher.Suggest.
	Recognised *Recognised `json:"recognised,omitempty"`
}

// SaleOffer is a counter sale waiting for its money, offered beside money
// in of its amount the same day.
type SaleOffer struct {
	ID         uuid.UUID `json:"id"`
	Reference  string    `json:"reference"`
	AmountKobo int64     `json:"amount_kobo"`
	// Items is what was sold, in a few words ("2 bags Rice, 1 Garri").
	Items  string    `json:"items"`
	SoldAt time.Time `json:"sold_at"`
}

// Unmatched lists the money-in entries matching looked at and left for a
// person (no open suggestion, none counted towards an invoice or order),
// newest first.
func Unmatched(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit int) ([]Payment, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	// Left for a person: what is not counted yet of money matching did not
	// match, held, or a person matched only part of; never a customer's
	// credit (money_entry_customers), which counts towards their invoices.
	// Money whose every suggestion can take no money now (liveSuggestion)
	// is left for a person too.
	rows, err := tx.Query(ctx, `SELECT e.id, e.amount_kobo, taskiem_money_entry_left(e.id), e.channel, e.reference, COALESCE(e.occurred_at, e.recorded_at), e.kind,
			CASE WHEN e.source = 'entered' AND (e.reference LIKE 'api-paid:%' OR e.reference LIKE 'chat:%') AND e.description LIKE 'Paid by _%' THEN substr(e.description, 9) ELSE '' END,
			COALESCE(s.held_reason, ''), CASE WHEN e.currency <> 'NGN' THEN e.currency ELSE '' END, COALESCE(taskiem_money_could_be_owed(e.id), ''), s.state = 'suggested'
		FROM money_match_state s JOIN money_entries e ON e.id = s.entry_id
		WHERE s.tenant_id = $1 AND (s.state = 'unmatched' OR s.state = 'suggested' AND NOT EXISTS (SELECT 1 FROM money_suggestions g WHERE g.entry_id = e.id AND `+liveSuggestion+`))
		  AND (taskiem_money_entry_left(e.id) > 0 OR e.amount_kobo IS NULL AND taskiem_money_entry_counted(e.id) = 0)
		  AND NOT EXISTS (SELECT 1 FROM money_entry_customers c WHERE c.entry_id = e.id)
		ORDER BY e.recorded_at DESC LIMIT $2`, tenant, limit)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Payment, error) {
		var p Payment
		var stale bool
		err := r.Scan(&p.EntryID, &p.AmountKobo, &p.LeftKobo, &p.Channel, &p.Reference, &p.When, &p.Kind, &p.PaidBy, &p.HeldReason, &p.Currency, &p.OwedWhy, &stale)
		p.CouldBeOwed = p.OwedWhy != ""
		switch {
		case stale && strings.HasSuffix(p.OwedWhy, " (Taskiem suggested it)."):
			p.OwedWhy = "The invoice it was suggested for takes no more money now."
		default:
			p.OwedWhy = OwedWords(p.OwedWhy)
		}
		return p, err
	})
	if out == nil {
		out = []Payment{}
	}
	return out, err
}

// OwedWords says why money could be owed without naming an invoice picked
// only because it is bigger and takes part payments: it would be whichever
// was sent last, whoever the payer is.
func OwedWords(why string) string {
	if strings.HasPrefix(why, "It could be for ") && strings.HasSuffix(why, " (it takes part payments).") {
		return "It could be part of what a customer owes. Check who paid before you match it."
	}
	return why
}

// Claim is an "I have paid" claim a family made on its page (decision
// 0046 point 8; docs/schools.md#the-family-page): what a parent says they
// paid some other way. It is shown beside the unmatched money so the
// bursar can find the payment it describes and match it; it never counts
// as a payment itself. Name is masked by the API unless revealed.
type Claim struct {
	ID         uuid.UUID `json:"id"`
	FamilyID   uuid.UUID `json:"family_id"`
	StudentID  uuid.UUID `json:"student_id"`
	Student    string    `json:"student"` // the admission number
	Name       string    `json:"name"`
	Class      string    `json:"class"`
	AmountKobo int64     `json:"amount_kobo"`
	PaidOn     string    `json:"paid_on"`
	How        string    `json:"how"`
	Reference  string    `json:"reference,omitempty"`
	Note       string    `json:"note,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	// Explained is money someone said was not for an invoice that could
	// be what the family paid (ExplainedNear), to undo and match.
	Explained []ExplainedMoney `json:"explained"`
}

// ClaimSource lists a business's open claims (engine/schools).
type ClaimSource interface {
	OpenClaims(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit int) ([]Claim, error)
}

// OpenClaims lists the claims beside the unmatched money, oldest first;
// none without a source.
func (m *Matcher) OpenClaims(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit int) ([]Claim, error) {
	if m.Claims == nil {
		return []Claim{}, nil
	}
	list, err := m.Claims.OpenClaims(ctx, tx, tenant, limit)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].Explained, err = ExplainedNear(ctx, tx, tenant, list[i].AmountKobo, list[i].PaidOn); err != nil {
			return nil, err
		}
	}
	if list == nil {
		list = []Claim{}
	}
	return list, nil
}

// OpenOrder is a storefront order money can still be matched to by hand.
type OpenOrder struct {
	TargetKind string `json:"target_kind"`
	Target     string `json:"target"`
	Number     string `json:"number"`
	// DueKobo is what is paid online: the deposit, or the total.
	DueKobo int64 `json:"due_kobo"`
	// Customer is the customer's name (masked by the API unless revealed).
	Customer string    `json:"customer"`
	PlacedAt time.Time `json:"placed_at"`
}

// OpenOrders lists the orders money can still be matched to (not paid,
// cancelled, expired or decided against), newest first; none without
// storefront orders.
func (m *Matcher) OpenOrders(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit int) ([]OpenOrder, error) {
	out := []OpenOrder{}
	if m.Orders == nil {
		return out, nil
	}
	list, err := m.Orders.Matchables(ctx, tx, tenant, limit)
	for _, x := range list {
		out = append(out, OpenOrder{TargetKind: TargetOrder, Target: OrderTarget(x.Reference), Number: x.Reference, DueKobo: x.AskedKobo(),
			Customer: x.Customer.Name, PlacedAt: x.CreatedAt})
	}
	return out, err
}

// NotExplained counts the money To match lists under Not explained yet:
// naira money in left for a person that could not be owed (5.2), and
// what is left of it. It is never a leak.
func NotExplained(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (count int, kobo int64, err error) {
	err = tx.QueryRow(ctx, `SELECT count(*)::int, COALESCE(sum(l.left_kobo), 0)::bigint FROM (
			SELECT taskiem_money_entry_left(e.id) AS left_kobo, e.id FROM money_match_state s JOIN money_entries e ON e.id = s.entry_id
			WHERE s.tenant_id = $1 AND s.state = 'unmatched' AND e.currency = 'NGN'
			  AND NOT EXISTS (SELECT 1 FROM money_entry_customers c WHERE c.entry_id = e.id)) l
		WHERE l.left_kobo > 0 AND taskiem_money_could_be_owed(l.id) IS NULL`, tenant).Scan(&count, &kobo)
	return count, kobo, err
}
