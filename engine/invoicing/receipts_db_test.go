package invoicing_test

import (
	"context"
	"errors"
	"fmt"
	"os"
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
	// A wallet to wallet transfer, as the transfers' sweep writes it.
	var wallet uuid.UUID
	w.in(func(tx pgx.Tx) error {
		at := time.Now()
		var err error
		wallet, _, err = log.RecordTx(ctx, tx, w.env.Tenant, moneylog.WalletTransferIn(invoicing.WalletChannel, uuid.NewString(), 150000, "Ada Obi", "0011223344", &at))
		return err
	})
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

	// A transfer into a one-time number, heard on Taskiem's wallet channel
	// (payment.received): a bank transfer, with the number's bank, never
	// the wallet; its PDF and the sale's words say so.
	d := send(90000)
	accD, err := w.inv.Issue(ctx, w.env.Tenant, d.ID, "transfer", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.inv.Received(ctx, w.env.Tenant, d.ID, invoicing.Received{PaymentID: accD.PaymentID, AmountKobo: 90000, Connection: invoicing.WalletChannel, Account: accD.ID}); err != nil {
		t.Fatal(err)
	}
	rd := list(d)
	if len(rd) != 1 || rd[0].Method != receipts.Transfer || rd[0].MethodDetail != "Wema Bank" {
		t.Fatalf("into a one-time number: %+v", rd)
	}
	if got := receipts.MethodWords(rd[0].Method, rd[0].MethodDetail); got != "Bank transfer, Wema Bank" {
		t.Errorf("its words: %q", got)
	}
	// Into the customer's permanent number (virtual_account.credited): a
	// bank transfer at that number's bank.
	e := send(60000)
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO customer_accounts (id, tenant_id, customer_id, customer, channel, account_number, reference, bank_name, created_by)
		VALUES (gen_random_uuid(), $1, 'key:ada', '{}', $2, '9900112233', 'VA-ada', 'Moniepoint', 'user:ada')`, w.env.Tenant, invoicing.WalletChannel); err != nil {
		t.Fatal(err)
	}
	var credit uuid.UUID
	w.in(func(tx pgx.Tx) error {
		amount := int64(60000)
		var err error
		credit, _, err = log.RecordTx(ctx, tx, w.env.Tenant, moneylog.Entry{Direction: "in", Kind: "account_credit", Status: "settled", Channel: invoicing.WalletChannel,
			Reference: "VA-ada", Credit: "C-ada-1", Event: "virtual_account.credited", AmountKobo: &amount, Source: "lookup"})
		if err != nil {
			return err
		}
		_, err = w.inv.CountPayment(ctx, tx, w.env.Tenant, e.ID.String(), invoicing.PaymentIn{AmountKobo: 60000, PaymentID: "C-ada-1", EntryID: &credit,
			Connection: invoicing.WalletChannel, How: "exact", By: "system:" + invoicing.WalletChannel})
		return err
	})
	if re := list(e); len(re) != 1 || re[0].Method != receipts.Transfer || re[0].MethodDetail != "Moniepoint" {
		t.Fatalf("into a permanent number: %+v", re)
	}
	w.in(func(tx pgx.Tx) error {
		got, err := w.inv.Get(ctx, tx, w.env.Tenant, e.ID.String())
		if err == nil && (len(got.Payments) != 1 || got.Payments[0].Method != receipts.Transfer) {
			t.Errorf("its payment row: %+v", got.Payments)
		}
		return err
	})

	// 01506 corrects what was stored before: a receipt stored as the
	// wallet for a transfer into a number, and the number closed as paid
	// from the wallet, become a bank transfer and paid; a true wallet to
	// wallet receipt stays the wallet.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE customer_receipts SET method = 'wallet', method_detail = '' WHERE id = $1`, rd[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE customer_invoice_accounts SET closed_by = 'wallet', closed_at = now() WHERE id = $1`, accD.ID); err != nil {
		t.Fatal(err)
	}
	fixReceiptMethods(t, w)
	var closedBy string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT closed_by FROM customer_invoice_accounts WHERE id = $1`, accD.ID).Scan(&closedBy); err != nil || closedBy != "paid" {
		t.Errorf("the number's closing after 01506: %q %v", closedBy, err)
	}
	if rd = list(d); rd[0].Method != receipts.Transfer || rd[0].MethodDetail != "Wema Bank" {
		t.Errorf("the wrong receipt after 01506: %+v", rd[0])
	}
	if rs = list(b); rs[1].Method != receipts.Wallet {
		t.Errorf("a true wallet receipt after 01506: %+v", rs[1])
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

// fixReceiptMethods runs 01506's correction again, on the database as it
// stands.
func fixReceiptMethods(t *testing.T, w *world) {
	t.Helper()
	raw, err := os.ReadFile("../db/migrations/01506_receipt_methods.sql")
	if err != nil {
		t.Fatal(err)
	}
	up := strings.SplitN(strings.SplitN(string(raw), "-- +goose Up", 2)[1], "-- +goose Down", 2)[0]
	if _, err := w.env.DB.Admin.Exec(context.Background(), up); err != nil {
		t.Fatalf("01506: %v", err)
	}
}

func lagosTZ() *time.Location {
	if l, err := time.LoadLocation("Africa/Lagos"); err == nil {
		return l
	}
	return time.FixedZone("WAT", 3600)
}

// An entry that names no channel takes the payment's connection, as
// before EntryMethod: a transfer heard on paystack/main, not "other".
func TestEntryMethodFallsBackToConnection(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	// An entry written before channels were kept (moneylog now needs one).
	id := entryWithChannel(t, w, log, "upload")
	if err := pgx.BeginFunc(ctx, w.env.DB.Admin, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL session_replication_role = replica`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE money_entries SET channel = '', kind = 'payment' WHERE id = $1`, id)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	cash := entryWithChannel(t, w, log, "cash")
	w.in(func(tx pgx.Tx) error {
		var channel string
		if err := tx.QueryRow(ctx, `SELECT COALESCE(channel, '') FROM money_entries WHERE id = $1`, id).Scan(&channel); err != nil {
			return err
		}
		if channel != "" {
			t.Fatalf("the entry names channel %q", channel)
		}
		method, _, _, err := receipts.EntryMethod(ctx, tx, w.env.Tenant, &id, "paystack/main", "system:paystack")
		if err != nil {
			return err
		}
		if method != receipts.Transfer {
			t.Fatalf("method %q, want %q from the connection", method, receipts.Transfer)
		}
		// An entry's own channel still wins over the connection.
		if method, _, _, err = receipts.EntryMethod(ctx, tx, w.env.Tenant, &cash, "paystack/main", "user:ada"); err != nil || method != receipts.Cash {
			t.Fatalf("cash entry: %q %v", method, err)
		}
		return nil
	})
}

func entryWithChannel(t *testing.T, w *world, log *moneylog.Log, channel string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	amount := int64(1000)
	w.in(func(tx pgx.Tx) error {
		var err error
		id, _, err = log.RecordTx(context.Background(), tx, w.env.Tenant, moneylog.Entry{Direction: "in", Kind: "cash", Status: "settled", Channel: channel,
			Reference: uuid.NewString(), Event: "payment.received", AmountKobo: &amount, Source: "lookup"})
		return err
	})
	return id
}
