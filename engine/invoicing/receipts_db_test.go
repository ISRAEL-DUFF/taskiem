package invoicing_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/receipts"
)

// Every payment of an invoice gets a receipt, whatever path counted it
// (docs/spec/invoices-and-money-log.md §6.7): numbered per business and
// year, once per part, saying how it was paid and what is still to pay;
// voided when the part is undone. Money kept as the customer's credit gets
// a credit note. A school's hook set before is told as well (chained).
func TestReceiptsForEveryPath(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	rails := &fakeRails{paid: map[string]int64{}}
	w.inv.Rails = rails
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.inv.MoneyLog = log
	hooked := 0
	w.inv.Counted = invoicing.ChainCounted(nil, func(context.Context, pgx.Tx, uuid.UUID, invoicing.Counted, invoicing.PaymentIn) error {
		hooked++
		return nil
	})
	year := time.Now().In(lagosTZ()).Year()
	number := func(n int) string { return fmt.Sprintf("RCT-%d-%04d", year, n) }
	send := func(amount int64) invoicing.Invoice {
		on := true
		x := w.create(invoicing.Draft{Customer: ada, AmountKobo: amount, AllowPartPayments: &on})
		if _, err := w.inv.Send(ctx, w.env.Tenant, x.Number, "user:ada", "k-"+x.Number); err != nil {
			t.Fatal(err)
		}
		return x
	}
	list := func(x invoicing.Invoice) []receipts.Receipt {
		var out []receipts.Receipt
		w.in(func(tx pgx.Tx) error {
			var err error
			out, err = receipts.OfInvoice(ctx, tx, w.env.Tenant, x.ID)
			return err
		})
		return out
	}
	entry := func(kind, channel string, amount int64) uuid.UUID {
		var id uuid.UUID
		w.in(func(tx pgx.Tx) error {
			var err error
			id, _, err = log.RecordTx(ctx, tx, w.env.Tenant, moneylog.Entry{Direction: "in", Kind: kind, Status: "settled", Channel: channel,
				Reference: uuid.NewString(), Event: "payment.received", AmountKobo: &amount, Source: "lookup"})
			return err
		})
		return id
	}

	// Its account number: paid in full, by transfer at its bank.
	a := send(140000)
	acc, err := w.inv.Issue(ctx, w.env.Tenant, a.ID, "transfer", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.inv.Received(ctx, w.env.Tenant, a.ID, invoicing.Received{PaymentID: acc.PaymentID, AmountKobo: 140000, Connection: "paystack/main", Account: acc.ID}); err != nil {
		t.Fatal(err)
	}
	rs := list(a)
	if len(rs) != 1 || rs[0].Number != number(1) || rs[0].AmountKobo != 140000 || rs[0].LeftKobo != 0 || rs[0].Method != receipts.Transfer ||
		rs[0].MethodDetail != "Wema Bank" || rs[0].InvoiceNumber != a.Number || rs[0].Voided || hooked != 1 {
		t.Fatalf("by its account number: %+v (hooked %d)", rs, hooked)
	}

	// Part payments, each its own receipt saying what is left: cash, then
	// a wallet; the same payment again is no second receipt.
	b := send(200000)
	cash := entry("cash", "cash", 50000)
	var part uuid.UUID
	for range 2 {
		w.in(func(tx pgx.Tx) error {
			k, err := w.inv.CountPayment(ctx, tx, w.env.Tenant, b.ID.String(), invoicing.PaymentIn{AmountKobo: 50000, PaymentID: cash.String(), EntryID: &cash, How: "manual", By: "user:ada"})
			if k.PaymentID != uuid.Nil {
				part = k.PaymentID
			}
			return err
		})
	}
	wallet := entry("account_credit", invoicing.WalletChannel, 150000)
	w.in(func(tx pgx.Tx) error {
		_, err := w.inv.CountPayment(ctx, tx, w.env.Tenant, b.ID.String(), invoicing.PaymentIn{AmountKobo: 150000, PaymentID: wallet.String(), EntryID: &wallet,
			Connection: invoicing.WalletChannel, How: "exact", By: "system:" + invoicing.WalletChannel})
		return err
	})
	rs = list(b)
	if len(rs) != 2 || rs[0].Number != number(2) || rs[0].Method != receipts.Cash || rs[0].LeftKobo != 150000 ||
		rs[1].Number != number(3) || rs[1].Method != receipts.Wallet || rs[1].LeftKobo != 0 {
		t.Fatalf("parts: %+v", rs)
	}

	// Undone: its receipt is voided, never deleted; the database keeps it so.
	w.in(func(tx pgx.Tx) error {
		_, err := w.inv.UndoPayment(ctx, tx, w.env.Tenant, b.ID.String(), part, "user:ada")
		return err
	})
	if rs = list(b); !rs[0].Voided || rs[0].VoidReason != "the payment was undone" || rs[1].Voided {
		t.Fatalf("undone: %+v", rs)
	}
	if _, err := w.env.DB.App.Exec(ctx, `DELETE FROM customer_receipts`); err == nil {
		t.Fatal("a receipt was deleted")
	}
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.env.Tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE customer_receipts SET voided_at = NULL WHERE id = $1`, rs[0].ID)
		return err
	}); err == nil {
		t.Fatal("a voided receipt stood again")
	}

	// The customer's credit pays the next invoice: a receipt saying so.
	// A transfer into a's number after it was paid is that credit: kept,
	// with a credit note (paid twice).
	if err := w.inv.Received(ctx, w.env.Tenant, a.ID, invoicing.Received{PaymentID: acc.PaymentID + "-late", AmountKobo: 30000, Connection: "paystack/main", Account: acc.ID}); err != nil &&
		!errors.Is(err, invoicing.ErrState) {
		t.Fatal(err)
	}
	var cs []receipts.CreditNote
	w.in(func(tx pgx.Tx) error {
		cs, err = receipts.CreditsOfInvoice(ctx, tx, w.env.Tenant, a.ID)
		return err
	})
	if len(cs) != 1 || cs[0].Reason != receipts.PaidTwice || cs[0].AmountKobo != 30000 || !strings.HasPrefix(cs[0].Number, fmt.Sprintf("CRN-%d-", year)) {
		t.Fatalf("paid twice: %+v", cs)
	}
	c := send(20000)
	rs = list(c)
	if len(rs) != 1 || rs[0].Method != receipts.Credit || rs[0].AmountKobo != 20000 || rs[0].LeftKobo != 0 {
		t.Fatalf("paid by credit: %+v", rs)
	}

	// Numbered per business: another business starts at 0001.
	other := w.env.AddTenant(t)
	var n string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*)::text FROM customer_receipts WHERE tenant_id = $1`, other).Scan(&n); err != nil || n != "0" {
		t.Fatalf("another business's receipts: %v %v", n, err)
	}

	// The PDF draws.
	pdf, err := receipts.PDF(rs[0], receipts.Paper{Business: "Ada Stores", From: "Ada Obi", Lines: []receipts.Line{{Description: "Phone case", AmountKobo: 20000}}})
	if err != nil || !strings.HasPrefix(string(pdf), "%PDF") {
		t.Fatalf("the PDF: %v", err)
	}
	if pdf, err = receipts.CreditPDF(cs[0], receipts.Paper{Business: "Ada Stores"}); err != nil || !strings.HasPrefix(string(pdf), "%PDF") {
		t.Fatalf("the credit note's PDF: %v", err)
	}
}

func lagosTZ() *time.Location {
	if l, err := time.LoadLocation("Africa/Lagos"); err == nil {
		return l
	}
	return time.FixedZone("WAT", 3600)
}
