package api

// A business's own bank account, for its customers to pay into when it
// has no Taskiem wallet and no payments connection takes its invoices
// (docs/spec/invoice-bank-account.md). Its invoices' pages, PDFs and its
// customers' chats show it then; a customer paying from a Taskiem wallet
// pays it by bank transfer, and the invoice is counted paid once the
// transfer goes through (you_pays.go).
//
//	GET    /v1/invoice-settings/bank-account   the account, or null
//	PUT    /v1/invoice-settings/bank-account   {bank_name, bank_code?, account_number, account_name?, passkey|totp}
//	DELETE /v1/invoice-settings/bank-account   {passkey|totp}
//
// Set, changed and taken off by an owner who confirms with a passkey or an
// authenticator code: it is where customers' money goes. The bank's name
// for the account is asked of the business's payments connection where it
// has one (name_checked); without one, the owner types it, and each wallet
// payment into it is still checked by the payer's bank before it is sent.
// Every owner is told of a change.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/saved"
)

// bankAccount is a business's own bank account.
type bankAccount struct {
	BankName      string `json:"bank_name"`
	BankCode      string `json:"bank_code,omitempty"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
	// NameChecked: the name is the bank's (asked through a payments
	// connection), else the owner typed it.
	NameChecked bool `json:"name_checked"`
	// InUse: nothing else takes the invoices' payments, so it is shown on
	// them and paid into from wallets.
	InUse bool      `json:"in_use"`
	SetAt time.Time `json:"set_at"`
}

// bankAccountTx is the business's own bank account; nil without one.
func bankAccountTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (*bankAccount, error) {
	var b bankAccount
	err := tx.QueryRow(ctx, `SELECT bank_name, bank_code, account_number, account_name, name_checked, in_use, set_at FROM business_bank_accounts WHERE tenant_id = $1`,
		tenant).Scan(&b.BankName, &b.BankCode, &b.AccountNumber, &b.AccountName, &b.NameChecked, &b.InUse, &b.SetAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

// bankAccountOf is bankAccountTx in the business's own scope.
func (s *Server) bankAccountOf(ctx context.Context, tenant uuid.UUID) (*bankAccount, error) {
	var b *bankAccount
	err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		var err error
		b, err = bankAccountTx(ctx, tx, tenant)
		return err
	})
	return b, err
}

func (s *Server) getBankAccount(w http.ResponseWriter, r *http.Request) {
	var b *bankAccount
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		b, err = bankAccountTx(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bank_account": b})
}

// bankStepUp holds a change to the business's bank account to an owner
// who confirms it with a passkey or authenticator code.
func (s *Server) bankStepUp(w http.ResponseWriter, r *http.Request, proof stepUpProof) bool {
	p := principalFrom(r.Context())
	if !isOwner(p) {
		s.fail(w, r, fmt.Errorf("%w: only an owner sets the bank account customers pay into", errForbidden))
		return false
	}
	_, ok := s.personStepUp(w, r, proof, "invoice.bank_account", p.TenantID.String(), "Changes to the bank account customers pay into", "changing it")
	return ok
}

func (s *Server) putBankAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p := principalFrom(ctx)
	var in struct {
		BankName      string `json:"bank_name"`
		BankCode      string `json:"bank_code"`
		AccountNumber string `json:"account_number"`
		AccountName   string `json:"account_name"`
		stepUpProof
	}
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	acct := saved.BankAccount{BankName: strings.TrimSpace(in.BankName), BankCode: strings.TrimSpace(in.BankCode), AccountNumber: digitsOnly(in.AccountNumber)}
	typed := strings.Join(strings.Fields(in.AccountName), " ")
	switch {
	case acct.BankName == "" || len([]rune(acct.BankName)) > 100 || len(acct.BankCode) > 20:
		s.fail(w, r, fmt.Errorf("%w: choose the bank", errBadRequest))
		return
	case len(acct.AccountNumber) != 10:
		s.fail(w, r, fmt.Errorf("%w: an account number has 10 digits", errBadRequest))
		return
	case len([]rune(typed)) > 200:
		s.fail(w, r, fmt.Errorf("%w: the name on the account is up to 200 characters", errBadRequest))
		return
	}
	if !s.bankStepUp(w, r, in.stepUpProof) {
		return
	}
	// The bank's name for it, where a payments connection can ask.
	name, checked := typed, false
	rl, err := s.savedRail(ctx, p.TenantID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if rl != nil {
		res, problem, err := s.checkWithRail(ctx, p.TenantID, *rl, acct)
		switch {
		case err != nil:
			s.savedFail(w, r, err)
			return
		case res != nil:
			name, checked = res.AccountName, true
		case typed == "":
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": problem.Words + " Type the name on the account to save it now.", "code": "provider"})
			return
		}
	}
	if name == "" {
		s.fail(w, r, fmt.Errorf("%w: type the name on the account, as your bank shows it", errBadRequest))
		return
	}
	var out *bankAccount
	if err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO business_bank_accounts (tenant_id, bank_name, bank_code, account_number, account_name, name_checked, set_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (tenant_id) DO UPDATE SET bank_name = EXCLUDED.bank_name, bank_code = EXCLUDED.bank_code, account_number = EXCLUDED.account_number,
			  account_name = EXCLUDED.account_name, name_checked = EXCLUDED.name_checked, set_by = EXCLUDED.set_by, set_at = now()`,
			p.TenantID, acct.BankName, acct.BankCode, acct.AccountNumber, name, checked, p.Actor()); err != nil {
			return err
		}
		if err := auditTx(r, tx, "invoice.bank_account", "invoices", map[string]any{"bank": acct.BankName, "account_last4": saved.Last4(acct.AccountNumber),
			"name_checked": checked}); err != nil {
			return err
		}
		// Whether it is in use now, kept for the invoice page.
		if _, err := s.cardBankAccountTx(ctx, tx, p.TenantID); err != nil {
			return err
		}
		var err error
		out, err = bankAccountTx(ctx, tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.tellBankChanged(ctx, p.TenantID, acct.BankName+" ••"+saved.Last4(acct.AccountNumber))
	writeJSON(w, http.StatusOK, map[string]any{"bank_account": out})
}

func (s *Server) deleteBankAccount(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var proof stepUpProof
	if err := decodeOptional(r, &proof); err != nil {
		s.fail(w, r, err)
		return
	}
	if !s.bankStepUp(w, r, proof) {
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM business_bank_accounts WHERE tenant_id = $1`, p.TenantID)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return auditTx(r, tx, "invoice.bank_account_removed", "invoices", nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.tellBankChanged(context.WithoutCancel(r.Context()), p.TenantID, "")
	writeJSON(w, http.StatusOK, map[string]any{"bank_account": nil})
}

// tellBankChanged tells the business's owners that the account its
// customers pay into changed (to now, "GTBank ••6789"; "" taken off): it
// is where their money goes, so a change none of them made is seen.
func (s *Server) tellBankChanged(ctx context.Context, tenant uuid.UUID, now string) {
	s.tellPeopleSent(ctx, tenant, func(tx pgx.Tx) ([]uuid.UUID, error) { return ownersTx(ctx, tx) }, "invoice-bank:"+uuid.NewString(), "/invoices/settings",
		func(l lang.Tag) (string, string) {
			if now == "" {
				return tr(l, "invoice.bank_account.removed.title"), tr(l, "invoice.bank_account.removed.body")
			}
			return tr(l, "invoice.bank_account.changed.title"), tr(l, "invoice.bank_account.changed.body", "account", now)
		}, nil, nil)
}

// ownBankChannel is the channel of a business's line for money paid from
// a Taskiem wallet into its own bank account: Taskiem saw it leave the
// wallet, the business's bank is not connected to tell of it.
const ownBankChannel = "taskiem/wallet_to_bank"

// settleYouOwnBank writes, once, the business's line for an invoice paid
// from a wallet into its own bank account (the transfer went through) and
// counts it towards the invoice, as a payment into its wallet is counted.
func (s *Server) settleYouOwnBank(ctx context.Context, space uuid.UUID, y youPaysRow) (string, error) {
	if y.business == nil || y.kind != "invoice" {
		return "", fmt.Errorf("you: %s paid into a bank account is not counted", y.kind)
	}
	var payer, bank, number string
	var at time.Time
	if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COALESCE(p.bank_name, ''), COALESCE(p.finished_at, now()) FROM payments p WHERE p.id = $1`, y.payment).Scan(&bank, &at)
	}); err != nil {
		return "", err
	}
	// The payer's name is theirs to read, not their money space's.
	if err := s.peopleTx(ctx, y.person, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COALESCE(name, '') FROM users WHERE id = $1`, y.person).Scan(&payer)
	}); err != nil {
		return "", err
	}
	if b, err := s.bankAccountOf(ctx, *y.business); err == nil && b != nil {
		number = saved.Last4(b.AccountNumber)
	}
	amount := y.amount
	note := strings.TrimSpace("Paid from " + firstWord(payer) + "'s Taskiem wallet into " + strings.TrimSpace(bank+" ••"+number))
	// The count's reason names the account it went into then, whatever
	// the account is later.
	y.why = note
	e := moneylog.Entry{Direction: "in", Kind: "payment", AmountKobo: &amount, Currency: moneylog.Naira, Status: "settled",
		Channel: ownBankChannel, Reference: y.payment.String(), PayerName: payer, Source: "step", OccurredAt: &at,
		Note: note}
	var after func(context.Context) error
	var outcome string
	err := s.tenantTx(ctx, *y.business, func(tx pgx.Tx) error {
		entry, _, err := s.moneyLog().RecordTx(ctx, tx, *y.business, e)
		if err != nil {
			return err
		}
		// Counted once: a second sweep finds the part already there.
		var counted bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM customer_invoice_payments WHERE tenant_id = $1 AND entry_id = $2)`, *y.business, entry).Scan(&counted); err != nil {
			return err
		}
		if counted {
			outcome = "counted"
			return nil
		}
		after, outcome, err = s.youPaysCountTx(ctx, tx, *y.business, y, entry)
		return err
	})
	if err != nil {
		return "", err
	}
	if after != nil {
		if err := after(ctx); err != nil {
			s.warn("you: an invoice paid into the business's bank account, after", "business", *y.business, "err", err)
		}
	}
	return outcome, nil
}

// undoYouOwnBank undoes an invoice counted from a payment into the
// business's own bank account that the bank sent back since: the part is
// taken off the invoice and the line is marked sent back, once.
func (s *Server) undoYouOwnBank(ctx context.Context, space uuid.UUID, y youPaysRow) (bool, error) {
	if !y.toOwnBank || y.outcome != "counted" || y.undone || y.business == nil {
		return false, nil
	}
	var st string
	if err := s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT status FROM payments WHERE id = $1`, y.payment).Scan(&st)
	}); err != nil {
		return false, err
	}
	if st != "reversed" {
		// Any other end after it was counted (none is known): let be, once.
		return true, s.tenantTx(ctx, space, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE you_pays SET undone_at = now() WHERE payment_id = $1 AND undone_at IS NULL`, y.payment)
			return err
		})
	}
	amount := y.amount
	back := moneylog.Entry{Direction: "in", Kind: "payment", AmountKobo: &amount, Currency: moneylog.Naira, Status: "reversed",
		Channel: ownBankChannel, Reference: y.payment.String(), Source: "step", Note: "Sent back by the bank: it never reached your account"}
	if err := s.tenantTx(ctx, *y.business, func(tx pgx.Tx) error {
		var entry uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT id FROM money_entries WHERE tenant_id = $1 AND channel = $2 AND reference = $3 AND status = 'settled'`,
			*y.business, ownBankChannel, y.payment.String()).Scan(&entry); err != nil {
			return err
		}
		back.Corrects = &entry
		if _, _, err := s.moneyLog().RecordTx(ctx, tx, *y.business, back); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id FROM customer_invoice_payments WHERE tenant_id = $1 AND entry_id = $2`, *y.business, entry)
		if err != nil {
			return err
		}
		parts, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for _, part := range parts {
			if _, err := s.Invoices.UndoPayment(ctx, tx, *y.business, y.reference, part, "system:"+ownBankChannel); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return false, err
	}
	return true, s.tenantTx(ctx, space, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE you_pays SET undone_at = now() WHERE payment_id = $1 AND undone_at IS NULL`, y.payment)
		return err
	})
}

// cardBankAccount is a business's own bank account as its customer's
// invoice card shows it.
type cardBankAccount struct {
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
}

// cardBankAccountTx is the business's own bank account for its invoices
// (in its scope): only while nothing else takes their payments (no rail
// gives a one-time account number or a card link, the Taskiem wallet's
// included: invoicing.PayRail); nil otherwise. What it finds is kept as the
// account's in_use, which the invoice page reads.
func (s *Server) cardBankAccountTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (*cardBankAccount, error) {
	b, err := bankAccountTx(ctx, tx, tenant)
	if err != nil || b == nil {
		return nil, err
	}
	use, err := s.bankInUseTx(ctx, tx, tenant)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE business_bank_accounts SET in_use = $2 WHERE tenant_id = $1 AND in_use <> $2`, tenant, use); err != nil {
		return nil, err
	}
	if !use {
		return nil, nil
	}
	return &cardBankAccount{BankName: b.BankName, AccountNumber: b.AccountNumber, AccountName: b.AccountName}, nil
}

// bankInUseTx says whether nothing else takes the business's invoices'
// payments: no rail for a transfer to a one-time number nor for a card
// link (a rail that only failed just now still counts as one).
func (s *Server) bankInUseTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (bool, error) {
	if s.Invoices == nil || s.Invoices.Rails == nil {
		return true, nil
	}
	st, err := invoicing.GetSettings(ctx, tx, tenant)
	if err != nil {
		return false, err
	}
	for _, kind := range []string{"transfer", "link"} {
		_, err := invoicing.PayRail(ctx, s.Invoices.Rails, tenant, st.Connection, kind)
		if err == nil || !errors.Is(err, invoicing.ErrNoRail) {
			return false, nil
		}
	}
	return true, nil
}
