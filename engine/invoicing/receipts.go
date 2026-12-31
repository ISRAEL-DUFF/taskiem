package invoicing

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/receipts"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Receipts for every payment of an invoice (docs/spec/invoices-and-money-log.md
// §6.7; engine/receipts). CountPayment issues the part's receipt itself,
// in its transaction, whatever path counted it (an account number, a pay
// link, matching, a wallet, cash in the chat, the customer's credit), after
// the Counted hook: a school's term invoice gets the school's receipt there
// (engine/schools) and none here. UndoPayment voids it. keepOver issues a
// credit note for money kept as the customer's credit. The API sends them
// into the chats once committed (api/receipts_tell.go).

// WalletChannel is the money log's channel of Taskiem wallet to wallet
// transfers.
const WalletChannel = receipts.WalletChannel

// ChainCounted is a Counted hook that tells a, then b (either may be nil).
func ChainCounted(a, b func(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, k Counted, p PaymentIn) error) func(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, k Counted, p PaymentIn) error {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return func(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, k Counted, p PaymentIn) error {
		if err := a(ctx, tx, tenant, k, p); err != nil {
			return err
		}
		return b(ctx, tx, tenant, k, p)
	}
}

// ChainUndone is an Undone hook that tells a, then b (either may be nil).
func ChainUndone(a, b func(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x Invoice, part uuid.UUID, by string) error) func(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x Invoice, part uuid.UUID, by string) error {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return func(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x Invoice, part uuid.UUID, by string) error {
		if err := a(ctx, tx, tenant, x, part, by); err != nil {
			return err
		}
		return b(ctx, tx, tenant, x, part, by)
	}
}

// schoolInvoice reports whether an invoice is a school's term invoice,
// whose receipts the school issues.
func schoolInvoice(ctx context.Context, tx pgx.Tx, tenant, invoice uuid.UUID) (bool, error) {
	var school bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_term_invoices WHERE tenant_id = $1 AND invoice_id = $2)`, tenant, invoice).Scan(&school)
	return school, err
}

// paymentMethod says how a counted payment came: from its money log entry
// (a wallet transfer, cash, a transfer) and who counted it (the customer's
// credit); the bank of the account number it was paid into, where it was.
func paymentMethod(ctx context.Context, tx pgx.Tx, tenant, invoice uuid.UUID, p PaymentIn) (string, string, time.Time, error) {
	method, detail, when, err := receipts.EntryMethod(ctx, tx, tenant, p.EntryID, p.Connection, p.By)
	if err != nil {
		return "", "", time.Time{}, err
	}
	if method == receipts.Transfer && p.PaymentID != "" {
		var bank *string
		err := tx.QueryRow(ctx, `SELECT bank_name FROM customer_invoice_accounts WHERE invoice_id = $1 AND payment_id = $2 LIMIT 1`, invoice, p.PaymentID).Scan(&bank)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return "", "", time.Time{}, err
		}
		if bank != nil && *bank != "" {
			detail = *bank
		}
	}
	at := time.Time{}
	if when != nil {
		at = *when
	}
	return method, detail, at, nil
}

// issueReceipt is the receipt of a part just counted (CountPayment).
func (s *Invoices) issueReceipt(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, k Counted, p PaymentIn) error {
	if s.Vault == nil || k.PaymentID == uuid.Nil {
		return nil
	}
	if school, err := schoolInvoice(ctx, tx, tenant, k.Invoice.ID); err != nil || school {
		return err
	}
	method, detail, at, err := paymentMethod(ctx, tx, tenant, k.Invoice.ID, p)
	if err != nil {
		return err
	}
	if at.IsZero() {
		at = s.now()
	}
	inv, part := k.Invoice.ID, k.PaymentID
	if _, _, err := receipts.Issue(ctx, tx, s.Vault, tenant, receipts.In{Invoice: &inv, Key: receipts.InvoicePartKey(part), Part: &part,
		AmountKobo: k.AmountKobo, TotalKobo: k.Invoice.TotalKobo, LeftKobo: max(k.Invoice.DueKobo, 0), Method: method, Detail: detail,
		PaidAt: at, By: p.By, Subject: k.Invoice.subject}); err != nil {
		return err
	}
	if k.Invoice.Status == "paid" {
		// Paid: an account number still open for it is not to be paid
		// into now; its card says so.
		by := "paid"
		if method == receipts.Wallet {
			by = "wallet"
		}
		return CloseAccounts(ctx, tx, tenant, &inv, nil, by, p.PaymentID)
	}
	return nil
}

// CloseAccounts closes the open account numbers of an invoice or an order
// paid another way (by: wallet or paid), or of an order invoiced (by:
// invoiced: its invoice is paid instead): they are not offered again, and
// their cards say not to send to them. Money that still comes into one is
// kept as the customer's credit, with a credit note. except is the
// payment id of the number that paid it, if one did: that one is paid,
// not closed.
func CloseAccounts(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, invoice, order *uuid.UUID, by, except string) error {
	_, err := tx.Exec(ctx, `UPDATE customer_invoice_accounts SET closed_at = now(), closed_by = $4, updated_at = now()
		WHERE tenant_id = $1 AND ($2::uuid IS NOT NULL AND invoice_id = $2 OR $3::uuid IS NOT NULL AND order_id = $3)
		  AND kind = 'transfer' AND status IN ('requested', 'open') AND closed_at IS NULL AND payment_id <> $5`, tenant, invoice, order, by, except)
	return err
}

// ReopenAccounts opens again the account numbers of an invoice or an
// order closed because it was paid (by paid or wallet), once a payment of
// it was undone or its money went back and something is due on it again:
// those not yet expired take money again. One closed because the order
// was invoiced stays closed.
func ReopenAccounts(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, invoice, order *uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE customer_invoice_accounts SET closed_at = NULL, closed_by = NULL, updated_at = now()
		WHERE tenant_id = $1 AND ($2::uuid IS NOT NULL AND invoice_id = $2 OR $3::uuid IS NOT NULL AND order_id = $3)
		  AND kind = 'transfer' AND status IN ('requested', 'open') AND closed_at IS NOT NULL AND closed_by IN ('paid', 'wallet')
		  AND (expires_at IS NULL OR expires_at > now())`, tenant, invoice, order)
	return err
}

// creditNote issues the credit note of money kept as an invoice's
// customer's credit (keepOver; KeepAsCredit).
func (s *Invoices) creditNote(ctx context.Context, tx pgx.Tx, tenant, invoice, entry uuid.UUID, amount int64, reason, by string) error {
	if s.Vault == nil || amount <= 0 {
		return nil
	}
	if school, err := schoolInvoice(ctx, tx, tenant, invoice); err != nil || school {
		return err
	}
	x, err := s.Get(ctx, tx, tenant, invoice.String())
	if err != nil {
		return err
	}
	method, _, _, err := paymentMethod(ctx, tx, tenant, invoice, PaymentIn{EntryID: &entry, By: by})
	if err != nil {
		return err
	}
	_, _, err = receipts.IssueCredit(ctx, tx, s.Vault, tenant, receipts.CreditIn{Invoice: invoice, Entry: entry, AmountKobo: amount, Reason: reason,
		Method: method, By: by, Subject: x.subject})
	return err
}

// KeepAsCredit makes what is left of an entry its invoice's customer's
// credit, as money paid into the invoice's account number after it was
// paid is (keepOver), with a credit note saying why (receipts.PaidTwice,
// WalletAfterPaid): a wallet payment that came after a transfer paid the
// invoice. kept is false when nothing is left or the invoice names no
// customer.
func (s *Invoices) KeepAsCredit(ctx context.Context, tx pgx.Tx, tenant, invoice, entry uuid.UUID, connection, reason string) (bool, error) {
	return s.keepOverWhy(ctx, tx, tenant, invoice, entry, connection, reason)
}

// QueueChatRef queues a message about an invoice to its customer's chat
// app (WhatsApp, Telegram), as Send queues the invoice: only where the
// customer asked the business for updates there. ref names what the item
// carries (a receipt: "rct:<id>"); the channel, or "" when none.
func (s *Invoices) QueueChatRef(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x Invoice, kind, ref, key string) (string, error) {
	x, err := s.told(ctx, tx, tenant, x)
	if err != nil {
		return "", err
	}
	if !s.Reach.Ready() || len(s.Chat) == 0 || x.Customer.Phone == "" {
		return "", nil
	}
	phone, err := s.Reach.Phone(x.Customer.Phone)
	if err != nil {
		return "", nil //nolint:nilerr // not a phone a chat app can be found by
	}
	t, ok, err := s.Reach.FindTx(ctx, tx, tenant, uuid.Nil, phone, s.Chat)
	if err != nil || !ok || t.Contact == uuid.Nil {
		return "", err
	}
	contact, invoice := t.Contact, x.ID
	queued, err := whatsapp.Enqueue(ctx, tx, whatsapp.OutboxItem{Tenant: tenant, Channel: t.Channel, Kind: kind, Contact: &contact, Invoice: &invoice, Reference: &ref}, key+":chat")
	if err != nil || !queued {
		return "", err
	}
	return t.Channel, nil
}

// Deliver sends words about an invoice to its customer by SMS and email,
// as Send does (the business's sender name; the customer's limits): for a
// customer no chat reaches. texts are its wordings, best first: the email
// has the first, the SMS the first that goes in one (sender.FitSMS). A
// number no SMS goes to does not keep the email back. It answers the
// channels queued.
func (s *Invoices) Deliver(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x Invoice, business, subject, key string, texts ...string) ([]string, error) {
	if s.Messages == nil || len(texts) == 0 {
		return nil, nil
	}
	channels, _, err := s.deliverAs(ctx, tx, tenant, x, business, sender.FitSMS(business, texts...), texts[0], subject, key, true)
	return channels, err
}
