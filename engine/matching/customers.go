package matching

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
)

// The permanent-account rule (decision 0046 point 5; docs/spec/schools.md
// 7.1; docs/matching.md#customers-own-account-numbers). A credit to a
// customer's permanent account, whose connection, account number and
// reference all agree with the account registered for them (a rail that
// does not say which account number was paid into, such as Flutterwave
// and Moniepoint, is taken at the reference it issued), is the
// customer's money: matched exactly, with no one asked, to their oldest
// open invoice, then the next, until it runs out. What is left is their
// credit, counted towards the next invoice sent to them
// (invoicing.Invoices.Send). A credit naming a registered account by its
// reference but paid into another account number, or into a registered
// account number with another reference, is held for a person with the
// reason, never posted.

// Reasons the permanent-account rule gives. They name no one.
const (
	ReasonOwnAccount = "paid into the customer's own account number"
	ReasonOwnLink    = "paid through the customer's own payment link"
	ReasonOldest     = "the customer's oldest open invoice"
	ReasonNext       = "what was left after the customer's older open invoices"
	// ReasonSibling: what was left after the student's own invoices, where
	// the school shares family credit (invoicing.SharedWith).
	ReasonSibling = "what was left after the customer's own open invoices, for a sibling (the school shares family credit)"
)

// Why a credit to a registered account is held.
const (
	HeldOtherAccount = "the reference names a customer's account, but the money was paid into another account number"
	HeldOtherRef     = "paid into a customer's account number, but with another account's reference"
	HeldNoAmount     = "paid into a customer's account, with no amount"
)

// permanent applies the rule to an entry; done is false when the entry
// names no registered account (it is then suggested as any other money).
func (m *Matcher) permanent(ctx context.Context, tenant uuid.UUID, e entry) (bool, error) {
	var acct invoicing.CustomerAccount
	var found bool
	err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		acct, found, err = m.Invoices.AccountFor(ctx, tx, tenant, e.Channel, e.Reference, e.AccountNumber)
		return err
	})
	if err != nil || !found {
		return false, err
	}
	switch {
	case acct.Reference == e.Reference && e.AccountNumber != "" && acct.AccountNumber != e.AccountNumber:
		return true, m.hold(ctx, tenant, e.ID, "unmatched", HeldOtherAccount)
	case acct.Reference != e.Reference:
		return true, m.hold(ctx, tenant, e.ID, "unmatched", HeldOtherRef)
	case e.AmountKobo <= 0:
		return true, m.hold(ctx, tenant, e.ID, "unmatched", HeldNoAmount)
	}
	var done []CountedPart
	err = db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := moneylog.LockEntry(ctx, tx, e.ID); err != nil {
			return err
		}
		if err := invoicing.MarkCustomers(ctx, tx, tenant, e.ID, acct.CustomerID(), &acct.ID, "account", "system:"+e.Channel); err != nil {
			return err
		}
		var err error
		done, err = m.CountCustomer(ctx, tx, tenant, e.ID, acct.CustomerID(), CustomerCounting{Connection: e.Channel, How: "exact", By: "system:" + e.Channel,
			Reasons: []string{ReasonOwnAccount}, Note: e.Description, AmountKobo: e.AmountKobo})
		return err
	})
	if err != nil {
		return true, err
	}
	return true, m.TellPaid(ctx, tenant, done)
}

// CustomerCounting is how a customer's money is counted towards their
// invoices (CountCustomer): the connection or channel it came on, how
// (exact for money paid into their own account, manual for cash a person
// posted for them), who, and the reasons every part gives before its own.
type CustomerCounting struct {
	Connection string
	How        string
	By         string
	Reasons    []string
	// Note is what the payment carried (the rail's note), and AmountKobo
	// what it was: for a linked business (link:<its id>), the invoice
	// named in the note, or by the pairing token of its payout of that
	// amount, is counted first (docs/spec/business-links.md §6.3).
	Note       string
	AmountKobo int64
	// First are the invoices the person chose to pay first (the payment
	// sheet's Choose; docs/spec/app-finishing-touches.md, item 3), in that
	// order; the rest oldest first after them. invoicing.PlanPayment
	// previews the same order.
	First []uuid.UUID
}

// CountedPart is one part CountCustomer counted: the invoice as it is
// after it, the part's row and amount, and whether the part paid the
// invoice in full (TellPaid tells a run waiting on it, after commit).
type CountedPart struct {
	Invoice    invoicing.Invoice
	PartID     uuid.UUID
	AmountKobo int64
	Became     bool
}

// CountCustomer counts an entry that is a customer's money (marked so
// with invoicing.MarkCustomers, under the entry's lock) towards the
// customer's open invoices, oldest first, then, where the school shares
// family credit, their siblings' (invoicing.SharedWith), each one's oldest
// first, until the money runs out; what is left is the customer's credit.
// It is the one path a student's own account and cash posted at the desk
// share (docs/spec/schools.md 7.1, 8). The entry's suggestions, if any,
// close. Call TellPaid with what it returns once the transaction commits.
func (m *Matcher) CountCustomer(ctx context.Context, tx pgx.Tx, tenant, entryID uuid.UUID, customer string, c CustomerCounting) ([]CountedPart, error) {
	var done []CountedPart
	count := func(x invoicing.Invoice, reason string) error {
		left, ok, err := moneylog.EntryLeft(ctx, tx, entryID)
		if err != nil || !ok || left <= 0 {
			return err
		}
		part := min(left, x.DueKobo)
		if part <= 0 || x.PayBy != nil && left < x.DueKobo {
			return nil // an order to be paid now is paid whole
		}
		id := entryID
		k, err := m.countPart(ctx, tx, tenant, Part{Invoice: x.ID.String()}, invoicing.PaymentIn{AmountKobo: part, PaymentID: id.String(), EntryID: &id,
			Connection: c.Connection, How: c.How, By: c.By, Reasons: append(append([]string{}, c.Reasons...), reason)})
		if errors.Is(err, invoicing.ErrNothingDue) {
			// Paid by other money since the list was read: the next.
			return nil
		}
		if err != nil {
			return err
		}
		if k.paymentID != uuid.Nil {
			part = k.kobo // what was due under the invoice's lock
		}
		done = append(done, CountedPart{Invoice: *k.Invoice, PartID: k.paymentID, AmountKobo: part, Became: k.became})
		return nil
	}
	list, err := m.Invoices.OpenInvoicesOf(ctx, tx, tenant, customer)
	if err != nil {
		return nil, err
	}
	list = invoicing.FirstInvoices(list, c.First)
	// A linked business's money goes first to the invoice it names: in the
	// note, or by its payout's pairing token when the rail dropped the
	// note. Oldest-first then passes over invoices it queried.
	linked := strings.HasPrefix(customer, "key:link:")
	var token string
	if linked {
		// Its orders to be paid now are paid by the money naming them, or of
		// just what one asks; else after what it owes, by money enough for
		// them (business links, paynow.go).
		now, err := m.Invoices.ToPayNowOf(ctx, tx, tenant, customer)
		if err != nil {
			return nil, err
		}
		if just := slices.IndexFunc(now, func(x invoicing.Invoice) bool { return x.DueKobo == c.AmountKobo }); just >= 0 {
			if named, _ := namedInvoice(list, c.Note); named < 0 {
				list = append([]invoicing.Invoice{now[just]}, list...)
				now = slices.Delete(now, just, just+1)
			}
		}
		list = append(list, now...)
		var named int
		if named, token = namedInvoice(list, c.Note); named < 0 && c.AmountKobo > 0 {
			if err := tx.QueryRow(ctx, `SELECT COALESCE(taskiem_link_payout_token($1, $2), '')`, customer, c.AmountKobo).Scan(&token); err != nil {
				return nil, err
			}
			named, _ = namedInvoice(list, token)
		}
		if named >= 0 {
			if err := count(list[named], ReasonNamed); err != nil {
				return nil, err
			}
			list = slices.Delete(slices.Clone(list), named, named+1)
		} else {
			// A token that names no open invoice pairs nothing: the money
			// goes oldest first, and the payout stays unpaired.
			token = ""
		}
		list = slices.DeleteFunc(list, func(x invoicing.Invoice) bool { return x.Disputed })
	}
	reason := ReasonOldest
	for _, x := range list {
		if err := count(x, reason); err != nil {
			return nil, err
		}
		reason = ReasonNext
	}
	if linked && token != "" {
		// The buyer's payout and this credit are one transfer: the buyer's
		// payment is marked paired, through the one door into its side,
		// after everything here is written (the scope is the buyer's
		// from then on).
		if err := matched(ctx, tx, tenant, entryID, m.now()); err != nil {
			return nil, err
		}
		return done, pairPayout(ctx, tx, customer, token)
	}
	// Where the school shares family credit, what is left counts towards
	// the siblings' open invoices, each sibling's oldest first.
	shared, err := invoicing.SharedWith(ctx, tx, tenant, customer)
	if err != nil {
		return nil, err
	}
	for _, sib := range shared {
		list, err := m.Invoices.OpenInvoicesOf(ctx, tx, tenant, sib)
		if err != nil {
			return nil, err
		}
		for _, x := range list {
			if err := count(x, ReasonSibling); err != nil {
				return nil, err
			}
		}
	}
	// Matched: what is left is the customer's credit.
	return done, matched(ctx, tx, tenant, entryID, m.now())
}

// ReasonNamed: the invoice a linked business's payment named, in its note
// or by its payout's pairing token.
const ReasonNamed = "the invoice the payment named"

// namedInvoice is the open invoice whose number note carries as a word of
// its own ("INV-0042/7QX4", "for inv-0042"), and the token it was found
// in; -1 when none, or more than one, is named.
func namedInvoice(list []invoicing.Invoice, note string) (int, string) {
	if note == "" {
		return -1, ""
	}
	words := strings.FieldsFunc(strings.ToUpper(note), func(r rune) bool { return r == ' ' || r == '/' || r == ',' || r == ';' || r == ':' })
	found := -1
	for i, x := range list {
		if slices.Contains(words, strings.ToUpper(x.Number)) {
			if found >= 0 {
				return -1, ""
			}
			found = i
		}
	}
	if found < 0 {
		return -1, ""
	}
	// A payout from Taskiem carries NUMBER/CODE, its pairing token.
	up, num := strings.ToUpper(note), strings.ToUpper(list[found].Number)
	if i := strings.Index(up, num+"/"); i >= 0 {
		rest := up[i+len(num)+1:]
		if n := strings.IndexFunc(rest, func(r rune) bool { return (r < 'A' || r > 'Z') && (r < '0' || r > '9') }); n != 0 {
			if n < 0 {
				n = len(rest)
			}
			return found, num + "/" + rest[:n]
		}
	}
	return found, ""
}

// linkBuyer is the buyer behind a link customer key (key:link:<buyer>),
// and whether the key is one.
func linkBuyer(customer string) (uuid.UUID, bool) {
	id, err := uuid.Parse(strings.TrimPrefix(customer, "key:link:"))
	return id, err == nil
}

// pairPayout marks the linked buyer's payment that carried token as
// paired with this credit, entering the buyer's side (link:<buyer>)
// through taskiem_link_enter: the last write of the transaction. The
// link is found among the seller's own links, read whole, so no statement
// of the seller's names the buyer outside the door.
func pairPayout(ctx context.Context, tx pgx.Tx, customer, token string) error {
	rows, err := tx.Query(ctx, `SELECT id, business FROM taskiem_links_of() WHERE state = 'active' AND begun`)
	if err != nil {
		return err
	}
	type side struct {
		id, business uuid.UUID
	}
	sides, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (side, error) {
		var x side
		return x, r.Scan(&x.id, &x.business)
	})
	if err != nil {
		return err
	}
	buyer, linked := linkBuyer(customer)
	if !linked {
		return nil
	}
	i := slices.IndexFunc(sides, func(x side) bool { return x.business == buyer })
	if i < 0 {
		return nil
	}
	link := sides[i].id
	detail, _ := json.Marshal(map[string]any{"token": token})
	if _, err := tx.Exec(ctx, `SELECT taskiem_link_enter($1, 'system', 'matching', 'link.paired', $2)`, link, detail); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE bill_payments SET paired_at = now() WHERE token = $1 AND paired_at IS NULL`, token)
	return err
}

// TellPaid tells the runs waiting on the invoices that CountCustomer's
// parts paid in full, after the transaction that counted them commits.
func (m *Matcher) TellPaid(ctx context.Context, tenant uuid.UUID, parts []CountedPart) error {
	for _, p := range parts {
		if p.Became {
			if err := m.Invoices.Paid(ctx, tenant, p.Invoice); err != nil {
				return err
			}
		}
	}
	return nil
}

// LinkPaid counts a payment the invoices' checker found through a
// customer's payment link (invoicing.Invoices.LinkReceived): the money is
// recorded in the log as the rail's payment event would be (one entry
// whichever is heard first) and counted as the customer's, exactly.
func (m *Matcher) LinkPaid(ctx context.Context, tenant, link uuid.UUID, r invoicing.Received) error {
	if m.Invoices.MoneyLog == nil {
		// Counted when the rail's event is heard and matched (exact).
		return nil
	}
	var entry uuid.UUID
	err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		amount := r.AmountKobo
		var err error
		entry, _, err = m.Invoices.MoneyLog.RecordTx(ctx, tx, tenant, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: r.Connection,
			Reference: r.PaymentID, Event: "payment.received", AmountKobo: &amount, Source: "lookup"})
		return err
	})
	if err != nil {
		return err
	}
	return m.linkEntry(ctx, tenant, entry, link, r.Account, r.Connection)
}

// linkEntry counts an entry paid through a customer's payment link
// towards the customer's open invoices, oldest first, the rest their
// credit, with no one asked: the reference is one Taskiem gave for that
// customer. Counting again finds nothing left of the entry.
func (m *Matcher) linkEntry(ctx context.Context, tenant, entry, link, account uuid.UUID, channel string) error {
	var done []CountedPart
	err := db.InTenantTx(ctx, m.Invoices.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := moneylog.LockEntry(ctx, tx, entry); err != nil {
			return err
		}
		customer, err := invoicing.LinkCustomer(ctx, tx, tenant, link)
		if err != nil {
			return err
		}
		if err := invoicing.MarkCustomers(ctx, tx, tenant, entry, customer, nil, "link", "system:"+channel); err != nil {
			return err
		}
		if done, err = m.CountCustomer(ctx, tx, tenant, entry, customer, CustomerCounting{Connection: channel, How: "exact", By: "system:" + channel,
			Reasons: []string{ReasonOwnLink}}); err != nil {
			return err
		}
		if account != uuid.Nil {
			_, err = tx.Exec(ctx, `UPDATE customer_invoice_accounts SET status = 'paid', updated_at = now() WHERE tenant_id = $1 AND id = $2 AND customer_link_id = $3`,
				tenant, account, link)
		}
		return err
	})
	if err != nil {
		return err
	}
	return m.TellPaid(ctx, tenant, done)
}
