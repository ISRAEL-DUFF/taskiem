// Package matching matches the money a business receives to its invoices
// and storefront orders (decision 0045 point 6; docs/spec/
// invoices-and-money-log.md 8, T5; docs/matching.md).
//
// Every money-in entry of the money log is looked at once. A payment into
// an account number or link Taskiem gave for an invoice, or through a
// storefront order's checkout page, is matched exactly, with no one asked.
// Any other gets up to three suggestions among the business's open
// invoices and orders, each with its reasons; a person confirms or rejects
// one, or, when the business has turned automatic matching on, a strong
// and clear suggestion is matched on its own. A match is a payment of the
// invoice (customer_invoice_payments) or of the order
// (storefront_order_payments): undone, never changed.
package matching

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Thresholds of the score (0 to 100).
const (
	// Suggest is the least score offered as a suggestion.
	Suggest = 40
	// Auto is the least score matched without asking, when the business
	// has automatic matching on, and only when the next suggestion is at
	// least Margin below it.
	Auto   = 85
	Margin = 15
	// MaxSuggestions per payment.
	MaxSuggestions = 3
)

// Matcher looks at new money-in entries and matches or suggests.
type Matcher struct {
	Invoices *invoicing.Invoices
	// Orders are the storefront's orders; nil: orders are not matched.
	Orders *storefront.Orders
	PII    pii.Cipher
	Logger *slog.Logger
	Now    func() time.Time
	// Suggested, when set, is told of a payment that got suggestions and
	// was not matched on its own, with its new suggestions (ids set), best
	// first: chat asks the business's people (api). It is not told of
	// exact or automatic matches.
	Suggested func(ctx context.Context, tenant, entryID uuid.UUID, top []Suggestion)
	// Considered, when set, is told of each payment once it has been
	// looked at, whatever came of it (matched exactly or on its own,
	// suggested, left for a person): the Taskiem chat's money-in card
	// (api).
	Considered func(ctx context.Context, tenant, entryID uuid.UUID)
	// Reversed, when set, is told in a reversal's transaction of the
	// invoice parts (customer_invoice_payments) undone because their money
	// went back to the payer (reversals.go): receipts (B5) are voided here.
	Reversed func(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, parts []uuid.UUID) error
	// Claims lists a school's "I have paid" claims beside the unmatched
	// money (unmatched.go); nil: none.
	Claims ClaimSource
}

// OutboxMatch is the chat outbox kind of a payment a member is asked to
// match (api).
const OutboxMatch = "match"

func (m *Matcher) now() time.Time {
	if m.Now != nil {
		return m.Now()
	}
	return time.Now()
}

func (m *Matcher) log() *slog.Logger {
	if m.Logger != nil {
		return m.Logger
	}
	return slog.Default()
}

// Run looks every 10 seconds until ctx ends.
func (m *Matcher) Run(ctx context.Context) error {
	for {
		if err := m.Tick(ctx); err != nil && ctx.Err() == nil {
			m.log().Error("matching", "err", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(10 * time.Second):
		}
	}
}

// Tick looks at what is new for every tenant.
func (m *Matcher) Tick(ctx context.Context) error {
	rows, err := m.Invoices.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_money_unconsidered_tenants()`)
	if err != nil {
		return err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, t := range tenants {
		if err := m.Tenant(ctx, t); err != nil && ctx.Err() == nil {
			m.log().Warn("matching", "tenant", t, "err", err)
		}
	}
	// Money that went back to the payer: its matches undone (reversals.go).
	return m.Reversals(ctx)
}

// entry is a money-in entry as matching sees it. AmountKobo is what it
// counts for (moneylog.CountableKobo): what the payer sent.
type entry struct {
	ID            uuid.UUID
	When          time.Time
	AmountKobo    int64
	Channel       string
	Reference     string
	AccountNumber string
	Payer         string
	PayerAccount  string
	// Reversed is what of it went back to the payer already (a reversal
	// heard before the money was looked at); AmountKobo is net of it.
	Reversed int64
	// Source is who said it moved: a rail (event, lookup, step) or a
	// person (entered, upload).
	Source string
	// Description is what the rail passed on of the payer's note, where
	// it gives one: an invoice it names (business links).
	Description string
	// Currency is the money's (NGN unless the rail said otherwise).
	Currency string
	// Kind is the entry's (payment, account_credit, statement…).
	Kind string
	// AccountKey and NameKey are the payer's pseudonyms (recognise.go).
	AccountKey, NameKey string
	// nameClash: the payer's name is an open invoice's or order's
	// customer's (suggest sets it).
	nameClash bool
}

// HeldCurrency is why money in another currency waits for a person:
// invoices and orders are in naira, and Taskiem does not convert.
func HeldCurrency(currency string) string {
	return "paid in " + currency + ", not naira: Taskiem counts naira only, so it is not matched to an invoice or order"
}

// Tenant looks at up to 100 of a tenant's new money-in entries.
func (m *Matcher) Tenant(ctx context.Context, tenant uuid.UUID) error {
	var list []entry
	err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT e.id, COALESCE(e.occurred_at, e.recorded_at), e.amount_kobo, e.fee_kobo, e.net, e.channel, e.reference,
				COALESCE(e.account_number, ''), e.payer, taskiem_money_entry_reversed(e.id), e.source, COALESCE(e.description, ''), e.currency, e.kind
			FROM money_entries e WHERE e.tenant_id = $1 AND e.direction = 'in' AND e.status = 'settled'
			  AND e.kind IN ('payment', 'account_credit', 'pos_sale', 'statement', 'cash')
			  AND NOT EXISTS (SELECT 1 FROM money_match_state s WHERE s.entry_id = e.id)
			ORDER BY e.recorded_at, e.id LIMIT 100`, tenant)
		if err != nil {
			return err
		}
		type raw struct {
			e     entry
			payer map[string]any
		}
		rs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (raw, error) {
			var x raw
			var m moneylog.Entry
			err := r.Scan(&x.e.ID, &x.e.When, &m.AmountKobo, &m.FeeKobo, &m.Net, &x.e.Channel, &x.e.Reference, &x.e.AccountNumber, &x.payer, &x.e.Reversed, &x.e.Source, &x.e.Description, &x.e.Currency, &x.e.Kind)
			x.e.AmountKobo = moneylog.CountableKobo(m) - x.e.Reversed
			return x, err
		})
		if err != nil {
			return err
		}
		for _, x := range rs {
			if x.payer != nil && m.PII != nil {
				v, err := m.PII.OpenTx(ctx, tx, tenant, x.payer)
				if err != nil && !errors.Is(err, pii.ErrErased) {
					return err
				}
				if p, ok := v.(map[string]any); ok {
					x.e.Payer, _ = p["name"].(string)
					x.e.PayerAccount, _ = p["account"].(string)
				}
				// The payer's pseudonyms, kept: rules, our own accounts
				// and words said before for the payer find them.
				if x.e.AccountKey, x.e.NameKey, err = m.keysOf(ctx, tx, tenant, x.e.Payer, x.e.PayerAccount); err != nil {
					return err
				}
				if err := keepKeys(ctx, tx, tenant, x.e.ID, x.e.AccountKey, x.e.NameKey); err != nil {
					return err
				}
			}
			list = append(list, x.e)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, e := range list {
		if err := m.consider(ctx, tenant, e); err != nil {
			return err
		}
	}
	return nil
}

// consider matches one entry exactly, or suggests, and remembers it did;
// then tells Considered.
func (m *Matcher) consider(ctx context.Context, tenant uuid.UUID, e entry) error {
	if err := m.considerEntry(ctx, tenant, e); err != nil {
		return err
	}
	if m.Considered != nil {
		m.Considered(ctx, tenant, e.ID)
	}
	return nil
}

func (m *Matcher) considerEntry(ctx context.Context, tenant uuid.UUID, e entry) error {
	if e.Currency != "" && e.Currency != moneylog.Naira {
		// Not naira: 5000 cents are not 5000 kobo. Never matched or
		// suggested; it waits in To match under its currency.
		return m.hold(ctx, tenant, e.ID, "unmatched", HeldCurrency(e.Currency))
	}
	if e.Reversed > 0 && e.AmountKobo <= 0 {
		// All of it went back to the payer before it was looked at.
		return m.hold(ctx, tenant, e.ID, "matched", HeldReversed)
	}
	// Money a person entered, where a school's cash threshold applies, is
	// never matched exactly with no one asked: it is suggested, and a
	// person's match of it may wait for a second person (approval.go).
	var limit *int64
	if personEntered(e.Source) {
		if err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			limit, err = CashLimit(ctx, tx, tenant, e.Source)
			return err
		}); err != nil {
			return err
		}
	}
	// A line of a statement a person uploaded is their word, not a
	// rail's: whatever channel and reference it names, it is never matched
	// exactly by the system. It is suggested, for a person to match.
	if limit == nil && e.Source != "upload" {
		if done, err := m.exact(ctx, tenant, e); done || err != nil {
			return err
		}
	}
	if err := m.suggest(ctx, tenant, &e); err != nil {
		return err
	}
	// Then recognised on its own, when certain and not owed (recognise.go):
	// a failure leaves it in To match, never stops matching.
	if err := m.recognise(ctx, tenant, e); err != nil && ctx.Err() == nil {
		m.log().Warn("matching: recognising money", "tenant", tenant, "entry", e.ID, "err", err)
	}
	return nil
}

// exact matches an entry with no one asked, when it is paid into an
// account number or through a checkout page Taskiem gave; done is false
// when it is not.
func (m *Matcher) exact(ctx context.Context, tenant uuid.UUID, e entry) (bool, error) {
	// Exact: the reference is one Taskiem gave for an invoice, or for a
	// storefront order's account number (N3).
	var account uuid.UUID
	var invoice, link *uuid.UUID
	var order string
	err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT a.id, a.invoice_id, a.customer_link_id, COALESCE(o.reference, '') FROM customer_invoice_accounts a LEFT JOIN storefront_orders o ON o.id = a.order_id
			WHERE a.tenant_id = $1 AND a.payment_id = $2 AND a.connector || '/' || a.connection = $3`, tenant, e.Reference, e.Channel).Scan(&account, &invoice, &link, &order)
	})
	switch {
	case err == nil && link != nil:
		// Through a customer's payment link: their money (customers.go).
		if e.AmountKobo <= 0 {
			return true, m.mark(ctx, tenant, e.ID, "unmatched")
		}
		return true, m.linkEntry(ctx, tenant, e.ID, *link, account, e.Channel)
	case err == nil && invoice == nil:
		if order == "" || m.Orders == nil {
			return true, m.mark(ctx, tenant, e.ID, "unmatched")
		}
		return true, m.exactOrder(ctx, tenant, e, order, &account)
	case err == nil:
		if e.AmountKobo <= 0 {
			return true, m.mark(ctx, tenant, e.ID, "unmatched")
		}
		// This entry, not the first for its reference: a second transfer
		// into the same number is its own entry, and counts too.
		err := m.Invoices.Received(ctx, tenant, *invoice, invoicing.Received{PaymentID: e.Reference, AmountKobo: e.AmountKobo, Connection: e.Channel, Account: account, Entry: &e.ID})
		if errors.Is(err, invoicing.ErrState) {
			// A void invoice, one already paid that names no customer to
			// keep the money for, or the money already counted elsewhere:
			// a person decides.
			m.log().Info("matching: exact match refused", "tenant", tenant, "entry", e.ID, "err", err)
			return true, m.mark(ctx, tenant, e.ID, "unmatched")
		}
		if err != nil {
			return true, err
		}
		return true, m.settle(ctx, tenant, e.ID)
	case !errors.Is(err, pgx.ErrNoRows):
		return true, err
	}
	// Exact: paid into a customer's permanent account (or held for a person
	// when the account and reference disagree).
	if done, err := m.permanent(ctx, tenant, e); done || err != nil {
		return true, err
	}
	// Exact: the reference is a storefront order's checkout page.
	if m.Orders != nil {
		err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			order, err = storefront.ForCheckout(ctx, tx, tenant, e.Channel, e.Reference)
			return err
		})
		switch {
		case err == nil:
			return true, m.exactOrder(ctx, tenant, e, order, nil)
		case !errors.Is(err, storefront.ErrNoOrder):
			return true, err
		}
		// Exact: the reference is a share's own checkout page (an order
		// placed together, each paying their share): counted towards its
		// order once, whichever of this and the payment check is first; a
		// share its order cannot take is refund due, and a person decides.
		var link uuid.UUID
		err = db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			link, err = storefront.ForShare(ctx, tx, tenant, e.Channel, e.Reference)
			return err
		})
		switch {
		case err == nil:
			if e.AmountKobo <= 0 {
				return true, m.mark(ctx, tenant, e.ID, "unmatched")
			}
			counted, err := m.Orders.CountShare(ctx, tenant, link, e.ID, e.AmountKobo, func(tx pgx.Tx) error { return matched(ctx, tx, tenant, e.ID, m.now()) })
			if err != nil && !errors.Is(err, storefront.ErrNoOrder) {
				return true, err
			}
			if !counted {
				return true, m.mark(ctx, tenant, e.ID, "unmatched")
			}
			return true, nil
		case !errors.Is(err, storefront.ErrNoOrder):
			return true, err
		}
	}
	return false, nil
}

// suggest offers an entry's suggestions, and matches the best on its own
// when the business has automatic matching on and it is strong and clear.
func (m *Matcher) suggest(ctx context.Context, tenant uuid.UUID, e *entry) error {
	if e.AmountKobo <= 0 {
		return m.mark(ctx, tenant, e.ID, "unmatched")
	}

	// Suggested: the business's open invoices and orders, scored.
	var found []Suggestion
	var auto bool
	// The customers the payer was remembered for: the leak rule reads
	// them (taskiem_money_could_be_owed), as payers are sealed.
	var payers []string
	err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		st, err := invoicing.GetSettings(ctx, tx, tenant)
		if err != nil {
			return err
		}
		auto = st.AutoMatch
		// Payers remembered: who this payer paid for before.
		remembered, err := m.remembered(ctx, tx, tenant, e.Payer, e.PayerAccount)
		if err != nil {
			return err
		}
		payers = payers[:0]
		for c := range remembered {
			payers = append(payers, c)
		}
		sort.Strings(payers)
		payers = payers[:min(len(payers), 50)]
		rows, err := tx.Query(ctx, `SELECT id FROM customer_invoices WHERE tenant_id = $1 AND status IN ('recorded', 'sent', 'part_paid', 'overdue')
			ORDER BY COALESCE(sent_at, recorded_at) DESC LIMIT 500`, tenant)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for _, id := range ids {
			x, err := m.Invoices.Get(ctx, tx, tenant, id.String())
			if err != nil {
				return err
			}
			if nameMatch(e.Payer, x.Customer.Name) == 2 {
				e.nameClash = true
			}
			if s, ok := ScoreRemembered(e.AmountKobo, e.Payer, e.Reference, e.When, x, remembered[x.CustomerID()]); ok {
				found = append(found, s)
			}
		}
		if m.Orders == nil {
			return nil
		}
		orders, err := m.Orders.Matchables(ctx, tx, tenant, 500)
		if err != nil {
			return err
		}
		for _, x := range orders {
			if nameMatch(e.Payer, x.Customer.Name) == 2 {
				e.nameClash = true
			}
			if s, ok := ScoreOrderRemembered(e.AmountKobo, e.Payer, e.Reference, e.When, x, remembered[x.CustomerID()]); ok {
				found = append(found, s)
			}
		}
		return nil
	})
	if err == nil && len(found) > 0 && strings.TrimSpace(e.Reference) != "" {
		// A document of the business's the narration names, that is not
		// the one suggested: held for a person (hold).
		err = db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			known, err := knownReferencesTx(ctx, tx, tenant)
			if err != nil {
				return err
			}
			holdOthers(found, namedOf(e.Reference, known))
			return nil
		})
	}
	if err != nil {
		return err
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].Score > found[j].Score })
	if len(found) > MaxSuggestions {
		found = found[:MaxSuggestions]
	}
	if len(found) == 0 {
		if err := m.mark(ctx, tenant, e.ID, "unmatched"); err != nil || len(payers) == 0 {
			return err
		}
		return db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			return notePayers(ctx, tx, e.ID, payers)
		})
	}
	var top uuid.UUID
	var fresh []Suggestion
	err = db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		top, fresh = uuid.Nil, fresh[:0]
		for i, s := range found {
			reasons, _ := json.Marshal(s.Reasons)
			id := uuid.New()
			// A suggestion made before (and rejected) is not made again.
			tag, err := tx.Exec(ctx, `INSERT INTO money_suggestions (id, tenant_id, entry_id, invoice_id, order_id, score, reasons) VALUES ($1, $2, $3, $4, $5, $6, $7)
				ON CONFLICT DO NOTHING`, id, tenant, e.ID, s.InvoiceID, s.OrderID, s.Score, reasons)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 1 {
				s.ID, s.EntryID, s.Status = id, e.ID, "open"
				fresh = append(fresh, s)
				if i == 0 {
					top = id
				}
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state, considered_at) VALUES ($1, $2, 'suggested', $3)
			ON CONFLICT (entry_id) DO UPDATE SET state = 'suggested', considered_at = $3`, e.ID, tenant, m.now()); err != nil {
			return err
		}
		return notePayers(ctx, tx, e.ID, payers)
	})
	if err != nil {
		return err
	}
	clear := len(found) == 1 || found[0].Score-found[1].Score >= Margin
	if auto && top != uuid.Nil && found[0].Score >= Auto && clear {
		_, err := m.Confirm(ctx, tenant, top, "system:matching", true)
		if err == nil {
			return nil
		}
		if !errors.Is(err, invoicing.ErrState) {
			return err
		}
	}
	if m.Suggested != nil && len(fresh) > 0 {
		m.Suggested(ctx, tenant, e.ID, fresh)
	}
	return nil
}

// notePayers keeps the customers an entry's payer was remembered for.
func notePayers(ctx context.Context, tx pgx.Tx, entryID uuid.UUID, payers []string) error {
	if len(payers) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE money_match_state SET payer_customers = $2 WHERE entry_id = $1`, entryID, payers)
	return err
}

func (m *Matcher) mark(ctx context.Context, tenant, entryID uuid.UUID, state string) error {
	return m.hold(ctx, tenant, entryID, state, "")
}

// settle marks an entry an invoice took exactly: matched, when all of it
// counts or what is left is its customer's credit; else what the invoice
// did not take (more than was due, and no customer to keep it for) waits
// for a person in To match.
func (m *Matcher) settle(ctx context.Context, tenant, entryID uuid.UUID) error {
	state := "matched"
	err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var over bool
		err := tx.QueryRow(ctx, `SELECT COALESCE(taskiem_money_entry_left($1), 0) > 0 AND NOT EXISTS (SELECT 1 FROM money_entry_customers c WHERE c.entry_id = $1)`, entryID).Scan(&over)
		if over {
			state = "unmatched"
		}
		return err
	})
	if err != nil {
		return err
	}
	return m.mark(ctx, tenant, entryID, state)
}

// hold marks an entry, with why it waits for a person when it does.
func (m *Matcher) hold(ctx context.Context, tenant, entryID uuid.UUID, state, reason string) error {
	return db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state, considered_at, held_reason) VALUES ($1, $2, $3, $4, NULLIF($5, ''))
			ON CONFLICT (entry_id) DO UPDATE SET state = $3, considered_at = $4, held_reason = NULLIF($5, '')`, entryID, tenant, state, m.now(), reason)
		return err
	})
}

// Kinds of what a payment counts towards.
const (
	TargetInvoice = "invoice"
	TargetOrder   = "order"
)

// Suggestion is an open invoice or order a payment may be for, and why.
type Suggestion struct {
	ID      uuid.UUID `json:"id,omitempty"`
	EntryID uuid.UUID `json:"entry_id,omitempty"`
	// TargetKind is invoice or order; Target names it as money_matches
	// does: invoice:INV-0104, order:AK-7QX4KD.
	TargetKind string     `json:"target_kind"`
	Target     string     `json:"target"`
	InvoiceID  *uuid.UUID `json:"invoice_id"`
	OrderID    *uuid.UUID `json:"order_id,omitempty"`
	// Number is the invoice's number or the order's reference.
	Number  string   `json:"number"`
	Score   int      `json:"score"`
	Reasons []string `json:"reasons"`
	Status  string   `json:"status,omitempty"`
}

// candidate is an open invoice or order as scoring sees it.
type candidate struct {
	invoice, order *uuid.UUID
	number         string
	due            int64
	part           bool
	customer       string
	since          *time.Time // when it was sent (invoice) or placed (order)
	verb           string     // sent or placed
	remembered     string     // the payer paid for this customer before: by "account" or "name"
}

// Weights of a remembered payer (docs/matching.md#payer-memory): the
// paying account is surer than the name.
const (
	RememberedAccount = 75
	RememberedName    = 70
)

// Score rates an open invoice for a payment of amount from payer with
// reference, received at when; ok is false below Suggest, for a payment
// before the invoice was sent, or for an invoice with nothing due.
func Score(amount int64, payer, reference string, when time.Time, x invoicing.Invoice) (Suggestion, bool) {
	return ScoreRemembered(amount, payer, reference, when, x, "")
}

// ScoreRemembered is Score for a payer remembered as having paid for the
// invoice's customer before: by their paying "account" or their "name"
// (or "" for not remembered).
func ScoreRemembered(amount int64, payer, reference string, when time.Time, x invoicing.Invoice, remembered string) (Suggestion, bool) {
	id := x.ID
	return score(amount, payer, reference, when, candidate{invoice: &id, number: x.Number, due: x.DueKobo, part: x.AllowPartPayments,
		customer: x.Customer.Name, since: x.SentAt, verb: "sent", remembered: remembered})
}

// ScoreOrder rates an open storefront order as Score does an invoice:
// what is due is what is paid online (the deposit, or the total), the
// customer is the order's, and the days count from when it was placed.
// What is due is what the order asks now (fronts F5): the rest of its
// deposit or total, or of a later step; a smaller payment is a part.
func ScoreOrder(amount int64, payer, reference string, when time.Time, x storefront.Order) (Suggestion, bool) {
	return ScoreOrderRemembered(amount, payer, reference, when, x, "")
}

// ScoreOrderRemembered is ScoreOrder for a payer remembered as having
// paid for the order's customer before (their invoices' or orders'): by
// their paying "account" or their "name" (or "" for not remembered).
func ScoreOrderRemembered(amount int64, payer, reference string, when time.Time, x storefront.Order, remembered string) (Suggestion, bool) {
	id, placed := x.ID, x.CreatedAt
	return score(amount, payer, reference, when, candidate{order: &id, number: x.Reference, due: x.AskedKobo(), part: true, customer: x.Customer.Name, since: &placed, verb: "placed", remembered: remembered})
}

func score(amount int64, payer, reference string, when time.Time, x candidate) (Suggestion, bool) {
	s := Suggestion{InvoiceID: x.invoice, OrderID: x.order, Number: x.number, TargetKind: TargetInvoice}
	if x.order != nil {
		s.TargetKind = TargetOrder
	}
	s.Target = s.TargetKind + ":" + x.number
	if x.due <= 0 || x.since == nil || when.Before(x.since.Add(-time.Hour)) {
		return s, false
	}
	switch {
	case amount == x.due:
		s.Score += 50
		s.Reasons = append(s.Reasons, "same amount as what is due on "+x.number+" ("+invoicing.Naira(amount)+")")
	case x.part && amount < x.due:
		s.Score += 15
		s.Reasons = append(s.Reasons, "part of what is due on "+x.number+", which takes part payments")
	}
	if mentions(reference, x.number) {
		s.Score += 40
		s.Reasons = append(s.Reasons, "the reference mentions "+x.number)
	}
	switch n := nameMatch(payer, x.customer); n {
	case 2:
		s.Score += 35
		s.Reasons = append(s.Reasons, "the payer's name matches the customer's")
	case 1:
		s.Score += 20
		s.Reasons = append(s.Reasons, "the payer shares a name with the customer")
	}
	switch x.remembered {
	case "account":
		s.Score += RememberedAccount
		s.Reasons = append(s.Reasons, "this paying account paid for this customer before")
	case "name":
		s.Score += RememberedName
		s.Reasons = append(s.Reasons, "this payer paid for this customer before")
	}
	if s.Score == 0 {
		return s, false
	}
	days := int(when.Sub(*x.since).Hours() / 24)
	switch {
	case days <= 0:
		s.Score += 15
		s.Reasons = append(s.Reasons, "the day "+x.number+" was "+x.verb)
	case days <= 3:
		s.Score += 15
		s.Reasons = append(s.Reasons, fmt.Sprintf("%s after %s was %s", plural(days, "day"), x.number, x.verb))
	case days <= 14:
		s.Score += 10
		s.Reasons = append(s.Reasons, fmt.Sprintf("%s after %s was %s", plural(days, "day"), x.number, x.verb))
	case days <= 60:
		s.Score += 5
		s.Reasons = append(s.Reasons, fmt.Sprintf("%s after %s was %s", plural(days, "day"), x.number, x.verb))
	}
	s.Score = min(s.Score, 100)
	// The narration names a reference that is not this one's: the payer
	// said what they were paying, and it was something else.
	if named := shapedReferences(reference); len(named) > 0 {
		hold(&s, named)
	}
	return s, s.Score >= Suggest
}

// A narration that names a reference of another document (an order, an
// invoice, an order from a linked business) is never matched to a
// different one by itself: the suggestion is held below Auto for a
// person, and says which reference the narration names. Two ways find a
// reference: its shape, as Taskiem writes its own (shapedReferences, in
// score, so every caller has it), and the business's own documents
// (namedOf, where they are read).

// shapedRef is a reference as Taskiem writes its own: one to four
// letters, a dash, six characters of the alphabet references are made
// from (no 0, 1, I or O; a bank's own codes are rarely so).
var shapedRef = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9])([A-Z]{1,4}-[2-9A-HJ-NP-Z]{6})(?:$|[^A-Za-z0-9])`)

// shapedReferences are the references of Taskiem's shape in a narration.
func shapedReferences(narration string) []string {
	var out []string
	for _, m := range shapedRef.FindAllStringSubmatch(narration, -1) {
		out = append(out, strings.ToUpper(m[1]))
	}
	return out
}

// namedOf is which of the business's known references a narration names.
func namedOf(narration string, known []string) []string {
	var out []string
	for _, k := range known {
		if mentions(narration, k) {
			out = append(out, k)
		}
	}
	return out
}

// hold keeps a suggestion below Auto when the narration names references
// and none of them is the suggestion's own.
func hold(s *Suggestion, named []string) {
	if len(named) == 0 {
		return
	}
	for _, n := range named {
		if mentions(n, s.Number) || mentions(s.Number, n) {
			return
		}
	}
	why := "the reference names " + named[0] + ", not " + s.Number + ": a person matches it"
	for _, r := range s.Reasons {
		if r == why {
			return
		}
	}
	s.Score = min(s.Score, Auto-1)
	s.Reasons = append(s.Reasons, why)
}

// holdOthers holds each suggestion that is not for a reference the
// narration names.
func holdOthers(found []Suggestion, named []string) {
	for i := range found {
		hold(&found[i], named)
	}
}

// knownReferencesTx are the references of the business's documents a
// narration may name: its orders (a linked buyer's own reference too) and
// its invoices, the newest first.
func knownReferencesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]string, error) {
	rows, err := tx.Query(ctx, `(SELECT reference FROM storefront_orders WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT 2000)
		UNION (SELECT purchase_reference FROM link_orders WHERE tenant_id = $1 ORDER BY updated_at DESC LIMIT 2000)
		UNION (SELECT number FROM customer_invoices WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT 2000)`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// Reasons never quote the payer or the customer: they are stored and
// shown as they are, and names are personal data.

// mentions reports whether a reference names an invoice number, ignoring
// case and punctuation: "inv0104", "INV-0104", "Payment INV/0104".
func mentions(reference, number string) bool {
	squash := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, s)
	}
	n := squash(number)
	return len(n) >= 4 && strings.Contains(squash(reference), n)
}

// nameMatch is 2 when every word of the customer's name is in the
// payer's (in any order: banks write "OBI ADA C"), 1 when they share a
// word of three letters or more, else 0.
func nameMatch(payer, customer string) int {
	words := func(s string) []string {
		return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) })
	}
	p := map[string]bool{}
	for _, w := range words(payer) {
		p[w] = true
	}
	c := words(customer)
	if len(p) == 0 || len(c) == 0 {
		return 0
	}
	all, some := true, false
	for _, w := range c {
		if p[w] {
			some = some || len(w) >= 3
		} else {
			all = false
		}
	}
	switch {
	case all:
		return 2
	case some:
		return 1
	}
	return 0
}
