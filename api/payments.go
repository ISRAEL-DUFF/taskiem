package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	payconn "github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/payouts"
	"github.com/israel-duff/taskiem/engine/policy"
	"github.com/israel-duff/taskiem/engine/riders"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/saved"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/understanding"
	"github.com/israel-duff/taskiem/templates"
)

// Paying one person (P1; docs/spec/chat-pay-people.md). A payment is a
// record first and a workflow run second: it is prepared (from Tools, the
// chat, or a workflow's payments@1 prepare) to one of the business's saved
// bank accounts, or an owner's own; a person who may pay (money.pay)
// confirms it with a passkey; then the business's managed pay-person
// workflow approves it under the taskiem_payments policy (the payer's own
// confirmation within their limit, else the owner's), checks the name,
// pays with the payment's own key, waits for the bank and records how it
// ended (payments@1 finish).

const (
	payPersonTemplate = "pay-person"
	payPolicy         = "taskiem_payments"
	// payerRole is who decides a payment within the payer's limit: anyone
	// who may pay, voting with the passkey they confirmed it with.
	payerRole = "money_pay"
	// The step-up operations, each for "payment:<id>".
	payOpConfirm = "money.pay"
	payOpApprove = "money.pay.approve"
	// payShape is the pay-person workflow's version a business's is made
	// from: a business's made from an older one is made again (2: the fee
	// recorded, and wallet to wallet; 3: the check holds the route and the
	// wallet; paying people H7).
	payShape = 3
	// youPayShape is a person's money space's (on You): as payShape, with
	// no bank after a wallet to wallet payment that failed (youNoBankAfter).
	youPayShape = 4
)

// paymentPurposes are what a payment may be for, as the money log keeps it.
var paymentPurposes = []string{"bill", "wages", "delivery", "refund", "stock", "other"}

// paymentRoutes are the payments' routes.
func (s *Server) paymentRoutes(r chi.Router) {
	pay := s.need(PermMoneyPay)
	r.With(pay).Get("/payments", s.listPayments)
	// The banks to pay to, for those who may pay but not manage saved
	// things: the list the Saved page offers.
	r.With(pay).Get("/payments/banks", s.listPayBanks)
	r.With(pay).Get("/payments/staff", s.payStaff)
	// What people are paid from: the balance, and where to add money.
	r.With(pay).Get("/payments/balance", s.getPayBalance)
	// A paid payment's receipt: a card in a chat, and a PDF (payments_receipt.go).
	r.With(pay).Get("/payments/{id}/receipt", s.getPaymentReceipt)
	r.With(pay).Get("/payments/{id}/receipt/pdf", s.getPaymentReceiptPDF)
	r.With(pay, s.tenantWide).Post("/payments/{id}/share", s.sharePaymentReceipt)
	// Try again: a failed (or sent back) payment prepared again, to confirm.
	r.With(pay, s.tenantWide).Post("/payments/{id}/again", s.payAgain)
	r.With(pay, s.tenantWide).Post("/payments/name-check", s.payNameCheck) // owners only, checked inside
	r.With(pay).Post("/payments/read", s.readPayment)
	r.With(pay, s.tenantWide).Post("/payments", s.createPayment)
	r.With(pay).Get("/payments/{id}", s.getPayment)
	r.With(pay, s.tenantWide).Post("/payments/{id}/confirm", s.confirmPayment)
	r.With(pay, s.tenantWide).Post("/payments/{id}/cancel", s.cancelPayment)
	r.With(pay).Get("/payments/{id}/choices", s.paymentChoices)
	r.With(pay, s.tenantWide).Post("/payments/{id}/change", s.changePaymentPart)
	// "Add this account to @adeyemi?" once paid (payments_add_to.go).
	r.With(pay).Get("/payments/{id}/add-to-saved", s.getAddToSaved)
	r.With(pay, s.tenantWide).Post("/payments/{id}/add-to-saved", s.answerAddToSaved)
	r.With(pay).Get("/pay-limits", s.getPayLimits)
	r.With(pay, s.tenantWide).Put("/pay-limits/{role}", s.putPayLimit)
	// Collecting from several messages: the person's own list (pay_collect.go).
	r.With(pay).Get("/pay-collection", s.getCollection)
	r.With(pay, s.tenantWide).Post("/pay-collection", s.addCollected)
	r.With(pay, s.tenantWide).Delete("/pay-collection", s.removeCollected)
	r.With(pay, s.tenantWide).Post("/pay-collection/batch", s.payCollection)
	r.With(pay, s.tenantWide).Patch("/pay-collection/{id}", s.patchCollected)
	r.With(pay, s.tenantWide).Delete("/pay-collection/{id}", s.removeCollected)
}

// payment is a payment as the API shows it: the account masked.
type payment struct {
	ID             uuid.UUID  `json:"id"`
	SavedID        *uuid.UUID `json:"saved_id"`
	Personal       bool       `json:"personal"`
	Payee          string     `json:"payee"`
	BankName       string     `json:"bank_name"`
	Account        string     `json:"account"`
	AccountName    *string    `json:"account_name"`
	AmountKobo     int64      `json:"amount_kobo"`
	Purpose        string     `json:"purpose"`
	PurposeNote    string     `json:"purpose_note"`
	Note           string     `json:"note"`
	FirstPayment   bool       `json:"first_payment"`
	ChangedAccount bool       `json:"changed_account"`
	NeedsOK        string     `json:"needs_ok"`
	Status         string     `json:"status"`
	Reason         *string    `json:"reason"`
	FeeKobo        *int64     `json:"fee_kobo"`
	RunID          *uuid.UUID `json:"run_id"`
	StartedFrom    string     `json:"started_from"`
	PreparedBy     string     `json:"prepared_by"`
	ConfirmedBy    *string    `json:"confirmed_by"`
	CreatedAt      time.Time  `json:"created_at"`
	ConfirmedAt    *time.Time `json:"confirmed_at"`
	FinishedAt     *time.Time `json:"finished_at"`
	// Again: the same amount to the same payee in the last day; confirming
	// needs again: true.
	Again bool `json:"again"`
	// AwaitsYourOK: it was confirmed by the person asking and its run
	// still waits for their own OK, which did not reach it: confirming it
	// again gives it.
	AwaitsYourOK bool `json:"awaits_your_ok"`
	// WillWait: not confirmed yet, and why the owner's OK is asked once the
	// person asking confirms it (as NeedsOK says it after): said on the
	// sheet before they do. Empty when it goes at once.
	WillWait string `json:"will_wait,omitempty"`
	// Smart: the Smarto its account was taken from, and that part's label
	// ("Adeyemi · GTB"); Change offers its other accounts.
	Smart *paymentSmart `json:"smart,omitempty"`

	bankCode string
	sealed   map[string]any
	// provider: the payments account (its channel) it was prepared on,
	// whose list its bank code is from.
	provider string
	// RiderID: the rider paid, when it was one; BatchID the list it was
	// paid in, when it was.
	RiderID *uuid.UUID `json:"rider_id"`
	BatchID *uuid.UUID `json:"batch_id"`
	// StaffID: the staff member paid, when it was one.
	StaffID *uuid.UUID `json:"staff_id"`
	// FeeQuoteKobo is the fee the payments account quoted before it was
	// confirmed (Settled 4); nil when it quotes none: the fee then shows
	// once paid (FeeKobo).
	FeeQuoteKobo *int64 `json:"fee_quote_kobo"`
	// Route is how it goes: "bank", or "wallet" (Taskiem wallet to
	// Taskiem wallet, at once; Settled 7).
	Route string `json:"route"`
	// TellPayee: the person paid is told in their chat once the bank
	// confirms (Settled 6); SendReceipt: the payer asked for a receipt to
	// send them.
	TellPayee   bool `json:"tell_payee"`
	SendReceipt bool `json:"send_receipt"`
	// MayTell: the person paid can be told in a chat of theirs (a rider, a
	// staff member), so the sheet offers Tell them in the chat; else Send
	// them a receipt.
	MayTell bool `json:"may_tell"`
	// BalanceKobo is the payments account's balance when it was prepared
	// or read (not kept): the sheet says the balance after.
	BalanceKobo *int64 `json:"balance_kobo,omitempty"`

	// RefundOrder: the order whose refund it pays back (Pay it back).
	RefundOrder *string `json:"refund_order,omitempty"`

	// Kind is "transfer" (to a bank account or a wallet), or "bill": a
	// purchase of airtime, data, electricity or TV (bills_buy.go), whose
	// Bill says what (its customer masked, a prepaid token once paid).
	Kind string       `json:"kind"`
	Bill *paymentBill `json:"bill,omitempty"`
	// Pays: on You, the order, invoice or share card it pays from the
	// person's wallet (you_pays.go).
	Pays *paymentPays `json:"pays,omitempty"`

	// ExpiresAt: said by voice, until when it can be confirmed (one hour,
	// voice_pay.go); RanOut: it was not, so it is prepared again. Voice:
	// what was heard, to who may see that command.
	ExpiresAt *time.Time    `json:"expires_at,omitempty"`
	RanOut    bool          `json:"ran_out,omitempty"`
	Voice     *paymentVoice `json:"voice,omitempty"`

	toWallet   *string
	diaryWhere *string
	payoutRef  *string
	payeeTold  *string
}

const paymentCols = `id, saved_id, personal, payee_title, bank_name, last4, account_name, amount_kobo, purpose, purpose_note, note, first_payment,
	changed_account, needs_ok, status, reason, fee_kobo, run_id, started_from, prepared_by, confirmed_by, created_at, confirmed_at, finished_at, bank_code, account_sealed, rider_id, batch_id, staff_id, provider_channel,
	fee_quote_kobo, route, to_wallet, tell_payee, send_receipt, diary_where, payout_ref, payee_told, refund_order, smart_id, smart_name, smart_label,
	kind, expires_at, (status = 'prepared' AND COALESCE(expires_at <= now(), false)), ` + billCol + `, ` + paysCol

func scanPayment(r pgx.Row) (payment, error) {
	var x payment
	var last4, smartName, smartLabel string
	var smartID *uuid.UUID
	err := r.Scan(&x.ID, &x.SavedID, &x.Personal, &x.Payee, &x.BankName, &last4, &x.AccountName, &x.AmountKobo, &x.Purpose, &x.PurposeNote, &x.Note,
		&x.FirstPayment, &x.ChangedAccount, &x.NeedsOK, &x.Status, &x.Reason, &x.FeeKobo, &x.RunID, &x.StartedFrom, &x.PreparedBy, &x.ConfirmedBy,
		&x.CreatedAt, &x.ConfirmedAt, &x.FinishedAt, &x.bankCode, &x.sealed, &x.RiderID, &x.BatchID, &x.StaffID, &x.provider,
		&x.FeeQuoteKobo, &x.Route, &x.toWallet, &x.TellPayee, &x.SendReceipt, &x.diaryWhere, &x.payoutRef, &x.payeeTold, &x.RefundOrder,
		&smartID, &smartName, &smartLabel, &x.Kind, &x.ExpiresAt, &x.RanOut, &x.Bill, &x.Pays)
	if smartID != nil {
		x.Smart = &paymentSmart{ID: *smartID, Name: smartName, Label: smartLabel}
	}
	x.Account = "••" + last4
	if x.Bill != nil {
		x.Bill.Customer, x.Bill.CustomerName = x.Account, x.AccountName
	}
	x.MayTell = payeeReachable(x)
	return x, err
}

// payIn is a payment to prepare.
type payIn struct {
	// SavedID or Payee (its @name) is the business's saved bank account;
	// Mine, an owner's own (only an owner's, recorded as personal).
	SavedID *uuid.UUID `json:"saved_id"`
	Payee   string     `json:"payee"`
	// PayeeWords are what was said with a Smarto's @name ("@adeyemi opay",
	// "ending 5485"), to take the account it means (saved.Pick).
	PayeeWords string `json:"payee_words"`
	// smartOf: the Smarto SavedID is to be one of the accounts of (a
	// payment's Change).
	smartOf *uuid.UUID
	Mine    bool `json:"mine"`
	// RiderID: one of the business's riders, to the bank account kept for
	// their payouts.
	RiderID *uuid.UUID `json:"rider_id"`
	// StaffID: a staff member, to the saved account linked to them.
	StaffID *uuid.UUID `json:"staff_id"`
	// AccountNumber and BankName: an account not saved (pay.account),
	// its name checked with the bank as it is prepared.
	AccountNumber string `json:"account_number"`
	BankName      string `json:"bank_name"`
	AmountKobo    int64  `json:"amount_kobo"`
	Purpose       string `json:"purpose"`
	PurposeNote   string `json:"purpose_note"`
	Note          string `json:"note"`
	From          string `json:"from"`
	// TellPayee (default true): tell the person paid in their chat once
	// the bank confirms; SendReceipt: a receipt for one who is not on
	// Taskiem (Settled 6).
	TellPayee   *bool `json:"tell_payee"`
	SendReceipt bool  `json:"send_receipt"`
	// Where is the chat it was paid from, for its diary line: "taskiem"
	// (the person's Taskiem conversation; "" too, a payment from Tools) or
	// a linked business's link id; none only for a workflow's or an API
	// key's payment (diaryWhere).
	Where string `json:"where"`
	// OrderReference: an order whose refund this pays back to the
	// customer (Pay it back): for a refund, no more than is owed, one at a
	// time, the order marked refunded once it is paid.
	OrderReference string `json:"order_reference"`
}

// payRefused is a payment refused in words, with a code for the clients.
type payRefused struct {
	status int
	code   string
	msg    string
	// choices: a Smarto's accounts to choose between (which_account).
	choices []savedPartView
	// options: what a purchase may be, to choose from (which_biller: the
	// billers; which_product: the plans or bouquets).
	options any
	// say, with its values (sayKV): the refusal's message in the
	// catalogue, for saying it in the person's language in a chat (msg is
	// its English).
	say   string
	sayKV []string
}

func (e payRefused) Error() string { return e.msg }

func refusePay(status int, code, msg string) error {
	return payRefused{status: status, code: code, msg: msg}
}

// payHeld says a start refused by a hold on payments out as any refusal of
// a payment is said, in the web, the app and chats.
func payHeld(err error) error {
	if h := (*payouts.Held)(nil); errors.As(err, &h) {
		return refusePay(http.StatusLocked, payouts.Code, h.Error())
	}
	return err
}

// payFail answers a payment's refusal, or any other failure.
func (s *Server) payFail(w http.ResponseWriter, r *http.Request, err error) {
	var pr payRefused
	if errors.As(err, &pr) {
		out := map[string]any{"error": pr.msg, "code": pr.code}
		if pr.choices != nil {
			out["choices"] = pr.choices
		}
		if pr.options != nil {
			out["options"] = pr.options
		}
		writeJSON(w, pr.status, out)
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	s.fail(w, r, err)
}

// payRail is the payments account people are paid from: the first that
// can pay bank accounts and check names, in the order names are checked
// (the Taskiem wallet first); nil when the business has none.
func (s *Server) payRail(ctx context.Context, tenant uuid.UUID) (*invoicing.Rail, error) {
	rails := s.accountRails()
	if rails == nil {
		return nil, nil
	}
	list, err := rails.Capable(ctx, tenant, "pay_bank")
	if err != nil {
		return nil, err
	}
	list = slices.DeleteFunc(list, func(rl invoicing.Rail) bool { return !rl.Maps("resolve_account") })
	if len(list) == 0 {
		return nil, nil
	}
	slices.SortStableFunc(list, func(a, b invoicing.Rail) int { return railRank(a) - railRank(b) })
	return &list[0], nil
}

// payeeAccount is where a payment goes: the saved account it is made
// from, opened.
// paymentSmart is the Smarto a payment's account was taken from.
type paymentSmart struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Label string    `json:"label"`
}

type payeeAccount struct {
	// smart: the Smarto the account was taken from, when it was.
	smart    *paymentSmart
	saved    *uuid.UUID
	rider    *uuid.UUID
	staff    *uuid.UUID
	personal bool
	title    string
	bank     saved.BankAccount
	checked  *string
	// savedBy and savedAt: whose the saved account is, and as it was when
	// read, to keep on it the name the bank gives (keepSavedName).
	savedBy savedOwner
	savedAt time.Time
}

// payeeOf reads the saved account a payment is made to: the business's,
// by id or name; or, for an owner, their own.
func (s *Server) payeeOf(ctx context.Context, tenant, person uuid.UUID, owner bool, in payIn) (payeeAccount, error) {
	if in.StaffID != nil {
		if in.SavedID != nil || in.Payee != "" || in.Mine || in.AccountNumber != "" || in.RiderID != nil {
			return payeeAccount{}, refusePay(http.StatusBadRequest, "payee", "Pay a staff member, a rider, a saved account or an account number: one of them.")
		}
		var id *uuid.UUID
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			id, err = s.staffPayee(ctx, tx, tenant, *in.StaffID)
			return err
		}); err != nil {
			return payeeAccount{}, err
		}
		staff := *in.StaffID
		in.SavedID, in.StaffID = id, nil
		out, err := s.payeeOf(ctx, tenant, person, owner, in)
		out.staff = &staff
		return out, err
	}
	if in.RiderID != nil {
		if in.SavedID != nil || in.Payee != "" || in.Mine || in.AccountNumber != "" {
			return payeeAccount{}, refusePay(http.StatusBadRequest, "payee", "Pay a rider, a saved account or an account number: one of them.")
		}
		return s.riderPayee(ctx, tenant, *in.RiderID)
	}
	if in.AccountNumber != "" {
		if !owner {
			return payeeAccount{}, refusePay(http.StatusForbidden, "saved_only", "Staff pay the business's saved accounts: ask an owner to save this one first.")
		}
		if in.SavedID != nil || in.Payee != "" || in.Mine {
			return payeeAccount{}, refusePay(http.StatusBadRequest, "payee", "Pay a saved account or an account number, not both.")
		}
		b, err := saved.BankAccount{BankName: in.BankName, AccountNumber: in.AccountNumber}.Clean()
		if err != nil {
			return payeeAccount{}, refusePay(http.StatusBadRequest, "account", refusedWords(err))
		}
		return payeeAccount{title: "Account " + saved.Masked(b.AccountNumber), bank: b}, nil
	}
	o := savedOwner{tenant: tenant, by: person}
	if in.Mine {
		if !owner || person == uuid.Nil {
			return payeeAccount{}, refusePay(http.StatusForbidden, "not_yours", "Only an owner pays their own saved account from the business.")
		}
		o = savedOwner{person: person, by: person}
	}
	var out payeeAccount
	err := s.savedTx(ctx, o, func(tx pgx.Tx) error {
		where, who := ownerWhere(o)
		var row pgx.Row
		switch {
		case in.SavedID != nil:
			row = tx.QueryRow(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND id = $2`, who, *in.SavedID)
		default:
			name, err := saved.Name(in.Payee)
			if err != nil {
				return refusePay(http.StatusBadRequest, "no_payee", "Say who to pay: one of your saved accounts, like @bayo.")
			}
			row = tx.QueryRow(ctx, `SELECT `+savedCols+` FROM saved_objects WHERE `+where+` AND name = $2`, who, name)
		}
		x, err := scanSaved(row)
		if errors.Is(err, pgx.ErrNoRows) {
			return refusePay(http.StatusNotFound, "no_payee", "There is no saved account by that name.")
		}
		if err != nil {
			return err
		}
		// A Smarto pays its account: the one said or hinted, or the only one;
		// several and none said: asked (which_account).
		var smart *paymentSmart
		if x.Kind == saved.KindSmart {
			name, smartID := x.Name, x.ID
			if x, err = smartPartTx(ctx, tx, o, x, saved.NeedAccount, in.PayeeWords+" "+in.Note+" "+in.PurposeNote); err != nil {
				if words, ok := smartWords(err); ok {
					var which errSmartWhich
					if errors.As(err, &which) {
						return payRefused{status: http.StatusConflict, code: "which_account", msg: words, choices: which.choices}
					}
					return refusePay(http.StatusBadRequest, "not_an_account", "@"+name+" has no bank account saved.")
				}
				return err
			}
			if smart, err = smartLabelTx(ctx, tx, smartID, name, x.ID); err != nil {
				return err
			}
		}
		if x.Kind != saved.KindBankAccount {
			return refusePay(http.StatusBadRequest, "not_an_account", "@"+x.Name+" is not a bank account.")
		}
		number, err := s.openSaved(ctx, tx, o, x.ID, x.Sealed)
		if err != nil {
			return err
		}
		b := saved.FromDetails(x.Details)
		b.AccountNumber = number
		id := x.ID
		if in.smartOf != nil && smart == nil {
			var name string
			if err := tx.QueryRow(ctx, `SELECT o.name FROM saved_parts p JOIN saved_objects o ON o.id = p.smart_id WHERE p.smart_id = $1 AND p.part_id = $2`, *in.smartOf, x.ID).Scan(&name); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return refusePay(http.StatusBadRequest, "not_a_part", "That account is not one of its accounts.")
				}
				return err
			}
			if smart, err = smartLabelTx(ctx, tx, *in.smartOf, name, x.ID); err != nil {
				return err
			}
		}
		out = payeeAccount{title: x.Title, bank: b, checked: x.CheckedName, personal: in.Mine, saved: &id, smart: smart, savedBy: o, savedAt: x.UpdatedAt}
		return nil
	})
	return out, err
}

// riderPayee is a rider's bank account, as their payouts use it.
func (s *Server) riderPayee(ctx context.Context, tenant, rider uuid.UUID) (payeeAccount, error) {
	if s.Dispatch == nil || s.Dispatch.Vault == nil || !s.Riders.Ready() {
		return payeeAccount{}, refusePay(http.StatusConflict, "no_riders", "Riders are not set up here.")
	}
	var out payeeAccount
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		rd, err := s.Riders.GetTx(ctx, tx, tenant, rider)
		if errors.Is(err, riders.ErrNoRider) {
			return refusePay(http.StatusNotFound, "no_payee", "There is no such rider.")
		}
		if err != nil {
			return err
		}
		name := rd.Name
		b, ok, err := s.Dispatch.BankOfTx(ctx, tx, tenant, rider)
		if err != nil {
			return err
		}
		if !ok {
			return refusePay(http.StatusConflict, "no_bank", name+" has no bank account kept: add it on their page under Riders > Pay.")
		}
		bank := b.BankName
		if bank == "" {
			bank = b.BankCode
		}
		// The name is checked with the bank as the payment is prepared,
		// not taken from what was kept (a payout may have left another
		// account's name there).
		id := rider
		out = payeeAccount{title: name, rider: &id, bank: saved.BankAccount{BankName: bank, BankCode: b.BankCode, AccountNumber: b.AccountNumber}}
		return nil
	})
	return out, err
}

// bankCodeFor is the payee's bank's code in the list rl pays to.
func (s *Server) bankCodeFor(ctx context.Context, tenant uuid.UUID, rl invoicing.Rail, b saved.BankAccount, isSaved bool) (string, error) {
	if b.BankCode != "" && b.CodeFrom == rl.Channel() {
		return b.BankCode, nil
	}
	banks, err := s.savedBanks(ctx, tenant, rl)
	if err != nil {
		return "", err
	}
	if code, ok := links.BankCode(banks, b.BankName); ok {
		return code, nil
	}
	// As a file's bank is matched ("GTBank", "First Bank").
	if m, ok := matchBank(bankItems(banks), b.BankName); ok && m.Code != "" {
		return m.Code, nil
	}
	// A code kept with the account (a rider's) that the list has.
	if b.BankCode != "" && slices.ContainsFunc(bankItems(banks), func(it bankItem) bool { return it.Code == b.BankCode }) {
		return b.BankCode, nil
	}
	// The same bank under the list's own name or code: the chat reads
	// "Opay" as OPay Digital Services Limited (100004), and a provider may
	// list it as "OPay", 999992.
	if code, ok := listedCode(bankItems(banks), b.BankName); ok {
		return code, nil
	}
	again := "choose the bank again on the account in Saved."
	if !isSaved {
		again = "choose the bank from its list."
	}
	return "", refusePay(http.StatusConflict, "bank_unknown", fmt.Sprintf("%s does not pay to %s by that name: %s", railTitle(rl), b.BankName, again))
}

// listedCode is the code a provider's list gives the bank named, found by
// Taskiem's bank directory (understanding.DirectoryBank): its other
// names and codes. One code only; where the list has the bank twice, the
// code providers use for it (Listed), then its CBN code.
func listedCode(items []bankItem, name string) (string, bool) {
	d, ok := understanding.DirectoryBank(name)
	if !ok {
		return "", false
	}
	var codes []string
	for _, it := range items {
		if it.Code != "" && d.Is(it.Name, it.Code) && !slices.Contains(codes, it.Code) {
			codes = append(codes, it.Code)
		}
	}
	if len(codes) == 1 {
		return codes[0], true
	}
	// Several of the list's entries are the bank (OPay as "OPay" 100004
	// and "Paycom" 305): the provider's own number for it, its CBN code,
	// then the bank's own codes in their order; else the first listed.
	for _, want := range append(append(slices.Clone(d.Listed), d.CBN), d.Codes...) {
		if want != "" && slices.Contains(codes, want) {
			return want, true
		}
	}
	if len(codes) > 0 {
		return codes[0], true
	}
	return "", false
}

// preparePayment makes a prepared payment: who, where and how much, with
// the checks a person confirming it sees (a first payment, an account
// changed since it was last paid, the same payment again). by is who (or
// which run) prepared it.
func (s *Server) preparePayment(ctx context.Context, tenant, person uuid.UUID, owner bool, in payIn, by string) (payment, error) {
	in.Purpose = strings.TrimSpace(in.Purpose)
	if in.Purpose == "" {
		in.Purpose = "other"
	}
	in.OrderReference = strings.TrimSpace(in.OrderReference)
	if in.OrderReference != "" {
		// An order's refund is a refund.
		in.Purpose = "refund"
	}
	switch {
	case !slices.Contains(paymentPurposes, in.Purpose):
		return payment{}, refusePay(http.StatusBadRequest, "purpose", "Say what it is for: a bill, wages, a delivery, a refund, stock bought, or other.")
	case in.AmountKobo < 100:
		return payment{}, refusePay(http.StatusBadRequest, "amount", "Pay at least ₦1.")
	case in.AmountKobo > 1_000_000_000_00:
		return payment{}, refusePay(http.StatusBadRequest, "amount", "That is more than one payment may be.")
	case len([]rune(in.PurposeNote)) > 80 || len([]rune(in.Note)) > 100:
		return payment{}, refusePay(http.StatusBadRequest, "note", "The note is too long.")
	}
	from := in.From
	switch from {
	case "", "tools":
		from = "tools"
	case "chat", "message", "card", "workflow":
	default:
		return payment{}, refusePay(http.StatusBadRequest, "from", "That is not where a payment starts.")
	}
	// A person's money space pays their own saved things (Mine) and
	// account numbers, never a business's rider, staff or order.
	space, err := s.inMoneySpace(ctx, tenant)
	if err != nil {
		return payment{}, err
	}
	if space {
		if in.RiderID != nil || in.StaffID != nil || in.OrderReference != "" {
			return payment{}, errYouPayee
		}
		in.Mine = in.Mine || in.AccountNumber == ""
	}
	rl, err := s.payRail(ctx, tenant)
	if err != nil {
		return payment{}, err
	}
	if rl == nil {
		if space {
			return payment{}, errNoWallet
		}
		return payment{}, refusePay(http.StatusConflict, "no_provider", "Connect a payments account first: people are paid from it.")
	}
	payee, err := s.payeeOf(ctx, tenant, person, owner, in)
	if err != nil {
		return payment{}, err
	}
	code, err := s.bankCodeFor(ctx, tenant, *rl, payee.bank, in.AccountNumber == "")
	if err != nil {
		return payment{}, err
	}
	if strings.Trim(payee.bank.BankName, "0123456789") == "" {
		// Kept by its code alone (a rider's): its name, as the diary line,
		// the receipt and the person paid say it.
		if banks, err := s.savedBanks(ctx, tenant, *rl); err == nil {
			for _, it := range bankItems(banks) {
				if it.Code == code && it.Name != "" {
					payee.bank.BankName = it.Name
					break
				}
			}
		}
	}
	if in.AccountNumber != "" || in.RiderID != nil {
		// An account not saved (or a rider's): its name checked with the
		// bank now, as the person confirming must see it.
		payee.bank.BankCode, payee.bank.CodeFrom = code, rl.Channel()
		res, problem, err := s.checkWithRail(ctx, tenant, *rl, payee.bank)
		if w := refusedWords(err); w != "" {
			return payment{}, refusePay(http.StatusBadRequest, "no_account", w)
		}
		if err != nil {
			return payment{}, err
		}
		if res == nil {
			// Said as it is for this payment: it is not prepared, and
			// nothing checks it again later (as a saved account is).
			why := "The bank did not say the account's name just now: try again in a moment."
			switch {
			case problem.Limited:
				why = "Too many accounts to check at once: add it again in a minute."
			case problem.Lasting && problem.Words != "":
				why = problem.Words
			}
			return payment{}, refusePay(http.StatusConflict, "name_not_checked", why)
		}
		payee.checked = &res.AccountName
		if in.RiderID == nil {
			payee.title = res.AccountName
		}
	} else if payee.checked == nil {
		// A saved account the bank never named (a person's own, or one saved
		// before the wallet): named now, so the person confirming sees whose
		// it is. It is prepared all the same when the bank cannot say, and
		// the check step says so (payWarnings).
		bank := payee.bank
		bank.BankCode, bank.CodeFrom = code, rl.Channel()
		res, _, err := s.checkWithRail(ctx, tenant, *rl, bank)
		if err != nil && refusedWords(err) == "" {
			return payment{}, err
		}
		if res != nil {
			payee.checked = &res.AccountName
			s.keepSavedName(ctx, payee, *res)
		}
	}
	// The route, the fee and the balance (Settled 2, 4, 7): another
	// business's Taskiem wallet is paid wallet to wallet, at once and with
	// no fee; else the fee where the payments account quotes it. A
	// balance that does not cover the amount and its fee stops it here.
	route, wallet := "bank", s.walletRoute(ctx, tenant, *rl, payee.bank.AccountNumber, code)
	var fee *int64
	if wallet != "" {
		route, fee = "wallet", new(int64)
	} else {
		fee = s.payFeeQuote(ctx, tenant, *rl, in.AmountKobo, code)
	}
	var balance *int64
	if n, ok := s.payBalance(ctx, tenant, *rl); ok {
		balance = &n
		need := in.AmountKobo
		if fee != nil {
			need += *fee
		}
		if need > n {
			return payment{}, refusePay(http.StatusConflict, "short", shortWords(n, in.AmountKobo, fee))
		}
	}
	tell := in.TellPayee == nil || *in.TellPayee
	where, err := s.diaryWhere(ctx, tenant, person, in.Where)
	if err != nil {
		return payment{}, err
	}
	var x payment
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if in.OrderReference != "" {
			if err := refundFitsTx(ctx, tx, tenant, in.OrderReference, in.AmountKobo, uuid.Nil); err != nil {
				return err
			}
		}
		// A first payment to the account, as Approvals says it.
		// A first payment to the account: never paid by the business, as
		// the money log or its own payments know it. Staff need the owner's
		// OK for one (an account saved again under an old name with another
		// number is one).
		paid := false
		if subjects, ok := s.Store.PII.(moneylog.Subjects); ok {
			was, known, err := moneylog.PaidBefore(ctx, tx, subjects, tenant, payee.bank.AccountNumber, code)
			if err != nil {
				return err
			}
			paid = known && was
		}
		if !paid {
			var err error
			if paid, err = s.paidThroughPayments(ctx, tx, tenant, code, payee.bank.AccountNumber); err != nil {
				return err
			}
		}
		first := !paid
		// The account changed since this payee was last paid: the owner's
		// OK, whoever pays.
		changed := false
		if payee.saved != nil || payee.rider != nil || payee.staff != nil {
			// The payee's last payment: to the staff member (whichever
			// account they were linked to), else the rider, else the saved
			// account.
			var last map[string]any
			var lastCode, lastProvider string
			err := tx.QueryRow(ctx, `SELECT account_sealed, bank_code, provider_channel FROM payments WHERE tenant_id = $1
				AND CASE WHEN $4::uuid IS NOT NULL THEN staff_id = $4 WHEN $3::uuid IS NOT NULL THEN rider_id = $3 ELSE saved_id = $2 END
				AND status IN ('paid', 'sending', 'unknown') ORDER BY created_at DESC LIMIT 1`, tenant, payee.saved, payee.rider, payee.staff).Scan(&last, &lastCode, &lastProvider)
			switch {
			case errors.Is(err, pgx.ErrNoRows):
			case err != nil:
				return err
			default:
				was, err := s.Store.PII.OpenTx(ctx, tx, tenant, last)
				if err != nil {
					return err
				}
				// Bank codes are each payments account's own: compared
				// only when the last payment went through the same one.
				changed = fmt.Sprint(was) != payee.bank.AccountNumber || lastProvider == rl.Channel() && lastCode != code
			}
		}
		// On You, over the wallet's tier or the person's own day: said now.
		if err := youPayFitsTx(ctx, tx, tenant, payment{AmountKobo: in.AmountKobo, Route: route}); err != nil {
			return err
		}
		sealed, err := s.Store.PII.SealTx(ctx, tx, tenant, "account_number", payee.bank.AccountNumber)
		if err != nil {
			return err
		}
		id := uuid.Must(uuid.NewV7())
		row := tx.QueryRow(ctx, `INSERT INTO payments (id, tenant_id, saved_id, personal, payee_title, bank_name, bank_code, account_sealed, last4, account_name,
			amount_kobo, purpose, purpose_note, note, first_payment, changed_account, started_from, prepared_by, rider_id, staff_id, provider_channel,
			fee_quote_kobo, route, to_wallet, tell_payee, send_receipt, diary_where, refund_order, smart_id, smart_name, smart_label)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, NULLIF($24, ''), $25, $26, $27, NULLIF($28, ''), $29, $30, $31) RETURNING `+paymentCols,
			id, tenant, payee.saved, payee.personal, payee.title, payee.bank.BankName, code, sealed, saved.Last4(payee.bank.AccountNumber), payee.checked,
			in.AmountKobo, in.Purpose, strings.TrimSpace(in.PurposeNote), strings.TrimSpace(in.Note), first, changed, from, by, payee.rider, payee.staff, rl.Channel(),
			fee, route, wallet, tell, in.SendReceipt, where, in.OrderReference, payee.smartID(), payee.smartName(), payee.smartLabel())
		if x, err = scanPayment(row); err != nil {
			return err
		}
		x.BalanceKobo = balance
		x.Again, err = paidAgainTx(ctx, tx, tenant, x)
		return err
	})
	return x, err
}

// keepSavedName keeps on a saved account the name the bank gave it as a
// payment to it was prepared, unless it was changed or named meanwhile.
// The payment has the name either way: not kept is only logged.
func (s *Server) keepSavedName(ctx context.Context, payee payeeAccount, res savedCheckResult) {
	if payee.saved == nil || payee.savedAt.IsZero() {
		return
	}
	if err := s.savedTx(ctx, payee.savedBy, func(tx pgx.Tx) error {
		where, who := ownerWhere(payee.savedBy)
		_, err := tx.Exec(ctx, `UPDATE saved_objects SET check_state = $3, checked_name = $4, checked_via = $5, checked_at = now(), check_problem = NULL, updated_at = now()
			WHERE `+where+` AND id = $2 AND check_state = 'unchecked' AND updated_at = $6`,
			who, *payee.saved, saved.Checked, res.AccountName, res.Via, payee.savedAt)
		return err
	}); err != nil && s.Logger != nil {
		s.Logger.Warn("payments: keeping the bank's name on a saved account", "err", err)
	}
}

// paidThroughPayments says whether the business paid the account through
// Taskiem's own payments before (sent, paid, or not known yet).
func (s *Server) paidThroughPayments(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, code, number string) (bool, error) {
	rows, err := tx.Query(ctx, `SELECT account_sealed FROM payments WHERE tenant_id = $1 AND bank_code = $2 AND last4 = $3
		AND status IN ('sending', 'paid', 'unknown') ORDER BY created_at DESC LIMIT 50`, tenant, code, saved.Last4(number))
	if err != nil {
		return false, err
	}
	sealed, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
	if err != nil {
		return false, err
	}
	for _, x := range sealed {
		v, err := s.Store.PII.OpenTx(ctx, tx, tenant, x)
		if err != nil {
			return false, err
		}
		if fmt.Sprint(v) == number {
			return true, nil
		}
	}
	return false, nil
}

// paidAgainTx says whether the same amount went (or is going) to the same
// payee in the last day.
func paidAgainTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x payment) (bool, error) {
	// The same payee: a saved account by its id; an account number not
	// saved by its bank and last four digits (its number is sealed). An
	// order, invoice or share card paid from a wallet on You is paid once
	// by its own rule (you_pays.go), and another order of the same amount
	// is no payment again: it does not ask. Those payments still count as
	// earlier ones for any other payment (the same amount to the same
	// account is asked about as ever).
	if x.Pays != nil {
		return false, nil
	}
	var again bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM payments p WHERE p.tenant_id = $1 AND p.amount_kobo = $3 AND p.id <> $4
		AND p.status IN ('sending', 'waiting_ok', 'paid', 'unknown') AND p.created_at > now() - interval '1 day'
		AND CASE WHEN $2::uuid IS NOT NULL THEN p.saved_id = $2 ELSE p.saved_id IS NULL AND NOT p.personal AND p.bank_code = $5 AND p.last4 = $6 END)`,
		tenant, x.SavedID, x.AmountKobo, x.ID, x.bankCode, strings.TrimPrefix(x.Account, "••")).Scan(&again)
	return again, err
}

// createPayment is POST /v1/payments: a payment prepared, with what the
// person confirming it should know.
func (s *Server) createPayment(w http.ResponseWriter, r *http.Request) {
	var in payIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	if in.OrderReference != "" && !p.Can(PermStorefrontManage) {
		s.payFail(w, r, refusePay(http.StatusForbidden, "not_yours", "Paying back an order's refund is for those who manage the orders."))
		return
	}
	x, err := s.preparePayment(r.Context(), p.TenantID, p.UserID, slices.Contains(p.Roles, "owner"), in, p.Actor())
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x.WillWait, err = payNeedsTx(r.Context(), tx, p, slices.Contains(p.Roles, "owner"), x); err != nil {
			return err
		}
		return auditTx(r, tx, "payment.prepare", x.ID.String(), map[string]any{"amount_kobo": x.AmountKobo, "purpose": x.Purpose, "payee": x.Payee, "personal": x.Personal})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"payment": x})
}

// payLimitOf is what the person may pay without the owner's OK, by their
// roles' limits (the largest of them): one payment and a day's total. An
// owner has none.
func payLimitOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, roles []string) (one, day int64, err error) {
	err = tx.QueryRow(ctx, `SELECT COALESCE(max(one_kobo), 0), COALESCE(max(day_kobo), 0) FROM pay_limits WHERE tenant_id = $1 AND role = ANY($2)`,
		tenant, roles).Scan(&one, &day)
	return one, day, err
}

type confirmIn struct {
	Passkey *credentialJSON `json:"passkey"`
	TOTP    string          `json:"totp"`
	// Pin: the person's PIN, the passkey's fallback within the PIN's own
	// limits (payments_pin.go), typed in the app's own pad.
	Pin string `json:"pin"`
	// Again confirms the same payment as one made in the last day.
	Again bool `json:"again"`
	// TellPayee and SendReceipt: the sheet's ticks, as it is confirmed
	// (Tell them in the chat; Send them a receipt).
	TellPayee   *bool `json:"tell_payee"`
	SendReceipt *bool `json:"send_receipt"`
}

// setTellTx keeps the sheet's ticks on a payment being confirmed.
func setTellTx(ctx context.Context, tx pgx.Tx, id uuid.UUID, in confirmIn) error {
	if in.TellPayee == nil && in.SendReceipt == nil {
		return nil
	}
	_, err := tx.Exec(ctx, `UPDATE payments SET tell_payee = COALESCE($2, tell_payee), send_receipt = COALESCE($3, send_receipt)
		WHERE id = $1 AND status IN ('prepared', 'sending', 'waiting_ok')`,
		id, in.TellPayee, in.SendReceipt)
	return err
}

// payPasskey is the step-up for paying: a passkey for op on target, never
// an authenticator code (docs/spec/chat-pay-people.md, Safety: a passkey
// for every payment; the PIN, its fallback for one payment, is
// payments_pin.go's, and never a batch's). Asked for with no proof, it
// names the passkey as the only way (with [extra]: why the PIN cannot pay
// it, for one payment); a code given is refused (403 passkey) without
// being spent.
func (s *Server) payPasskey(w http.ResponseWriter, r *http.Request, proof stepUpProof, op, target, what, doing string, extra map[string]any) (string, bool) {
	p := principalFrom(r.Context())
	if p.UserID == uuid.Nil || p.KeyID != uuid.Nil || p.EndUser != nil {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": what + " are made by a person who confirms with a passkey, not with an API key", "step_up": "required"})
		return "", false
	}
	if proof.Passkey == nil && proof.TOTP != "" {
		s.payFail(w, r, refusePay(http.StatusForbidden, "passkey", "Paying is confirmed with a passkey, not an authenticator code."))
		return "", false
	}
	if proof.Passkey == nil {
		f, _, err := s.factorsOf(r.Context(), p.TenantID, p.UserID)
		if err != nil {
			s.fail(w, r, err)
			return "", false
		}
		methods, msg := []string{}, "add a passkey in your account settings first: "+doing+" needs one"
		if f.Passkey {
			methods, msg = []string{"passkey"}, "confirm with your passkey"
		}
		if words, _ := extra["pin_words"].(string); words != "" && !f.Passkey && p.you {
			// On You there is no Account to add a passkey under: what the PIN
			// needs is what to do (pinRefusal).
			msg = words
		}
		out := map[string]any{"error": msg, "step_up": "required", "methods": methods, "operation": op, "target": target}
		maps.Copy(out, extra)
		writeJSON(w, http.StatusForbidden, out)
		return "", false
	}
	method, ok := s.personStepUp(w, r, stepUpProof{Passkey: proof.Passkey}, op, target, what, doing)
	if ok && method != "passkey" {
		s.payFail(w, r, refusePay(http.StatusForbidden, "passkey", "Paying is confirmed with a passkey."))
		return "", false
	}
	return method, ok
}

// confirmPayment is POST /v1/payments/{id}/confirm {passkey, again?}: a
// person who may pay sends it, with a passkey for this payment (an
// authenticator code does not pay). Within their limit (an owner has none)
// it goes at once; over it, or to an account changed since it was last
// paid, it waits for the owner's OK in Approvals. An owner's passkey is
// the OK for a changed account they pay themselves: the payment said so
// (changed_account) when it was prepared. A payment whose account, or the
// business's payments account, changed since it was prepared is refused
// (409 account_changed, provider_changed) and cancelled, to be prepared
// again. One sent whose payer's own OK did not reach its run is confirmed
// again here, by that payer, to give it.
func (s *Server) confirmPayment(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var in confirmIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.Pin != "" {
		s.confirmPaymentPin(w, r, id, in)
		return
	}
	p := principalFrom(r.Context())
	ctx := r.Context()
	owner := slices.Contains(p.Roles, "owner")
	// Checked before the passkey is asked (the same payment again is asked
	// first), and again as the payment is claimed once it is given.
	var x payment
	revote := false
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, _, err = s.confirmCheckTx(ctx, tx, p, owner, id, in.Again, false)
		var pr payRefused
		if errors.As(err, &pr) && pr.code == "not_prepared" {
			if revote, err = awaitsPayerTx(ctx, tx, x, p); err != nil {
				return err
			}
			if revote {
				return nil
			}
			return pr
		}
		return err
	}); err != nil {
		s.payFail(w, r, err)
		return
	}
	if !revote {
		if _, err := s.stillAsPrepared(ctx, p.TenantID, x); err != nil {
			s.payFail(w, r, s.dropChanged(r, x.ID, err))
			return
		}
	}
	if !revote {
		if err := s.balanceCovers(ctx, p.TenantID, x); err != nil {
			s.payFail(w, r, err)
			return
		}
	}
	var pinWhy map[string]any
	if in.Passkey == nil && in.TOTP == "" {
		var offered bool
		if offered, pinWhy = s.payOfferPin(w, r, x, revote); offered {
			return
		}
	}
	method, ok := s.payPasskey(w, r, stepUpProof{TOTP: in.TOTP, Passkey: in.Passkey}, payOpConfirm, "payment:"+id.String(), "Payments", "paying", pinWhy)
	if !ok {
		return
	}
	if !revote {
		// What an order, invoice or share card payment pays, read again
		// once the passkey was checked (you_pays.go).
		if err := s.youPaysFresh(r, id); err != nil {
			s.payFail(w, r, err)
			return
		}
	}
	// Once claimed, the payment is sent (or given back) even if the person
	// goes away meanwhile.
	r = r.WithContext(context.WithoutCancel(ctx))
	ctx = r.Context()
	var run uuid.UUID
	if revote {
		run = *x.RunID
		if err := s.payerVote(r, run, p, method, "payment.confirm_again"); err != nil {
			s.Logger.Warn("payments: the payer's OK again", "payment", id, "err", err)
			s.payFail(w, r, errPayerOK)
			return
		}
	} else {
		var needs string
		if err := s.tx(r, func(tx pgx.Tx) error {
			var err error
			if x, needs, err = s.confirmCheckTx(ctx, tx, p, owner, id, in.Again, true); err != nil {
				return err
			}
			return setTellTx(ctx, tx, id, in)
		}); err != nil {
			s.payFail(w, r, err)
			return
		}
		run, err = s.sendPayment(r, x, needs, p, method)
		if err != nil {
			if run != uuid.Nil {
				s.Logger.Warn("payments: the payer's OK", "payment", id, "err", err)
				err = errPayerOK
			}
			s.payFail(w, r, err)
			return
		}
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1`, id))
		if err != nil {
			return err
		}
		return auditTx(r, tx, "payment.confirm", id.String(), map[string]any{"amount_kobo": x.AmountKobo, "needs_ok": x.NeedsOK, "run": run,
			"changed_account": x.ChangedAccount, "again": revote})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.paymentSent(ctx, p, x)
	writeJSON(w, http.StatusAccepted, map[string]any{"payment": x})
}

// errPayerOK: the run started but the payer's own OK did not reach it, so
// nothing is paid yet; the payer confirms it again to give it.
var errPayerOK = refusePay(http.StatusConflict, "not_approved", "Nothing was paid yet: your OK did not reach the payment. Confirm it again in a moment.")

// awaitsPayerTx says whether x was sent by p within their limit and its run
// still waits for p's own OK (none was recorded): p confirming it again
// gives it.
func awaitsPayerTx(ctx context.Context, tx pgx.Tx, x payment, p *Principal) (bool, error) {
	if x.Status != "sending" || x.NeedsOK != "" || x.RunID == nil || x.ConfirmedBy == nil || *x.ConfirmedBy != p.Actor() {
		return false, nil
	}
	var waits bool
	err := tx.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM approval_decisions WHERE run_id = $1 AND step_id = 'approve')
		AND NOT EXISTS (SELECT 1 FROM approvals WHERE run_id = $1 AND step_id = 'approve' AND status <> 'open')`, *x.RunID).Scan(&waits)
	return waits, err
}

// markAwaitingTx sets AwaitsYourOK on the payments whose run waits for
// the asking person's own OK (a batch row that did not get it).
func markAwaitingTx(ctx context.Context, tx pgx.Tx, list []payment, p *Principal) error {
	for i := range list {
		w, err := awaitsPayerTx(ctx, tx, list[i], p)
		if err != nil {
			return err
		}
		list[i].AwaitsYourOK = w
	}
	return nil
}

// payerVote gives the payer's own OK to a payment's run (within their
// limit, their passkey is its approval), trying once more if the first
// does not take (the run may not have reached its approval yet).
func (s *Server) payerVote(r *http.Request, run uuid.UUID, p *Principal, method, via string) error {
	ctx := r.Context()
	channel := "web"
	if p.AuthMethod == "whatsapp" {
		channel = "whatsapp" // the PIN in WhatsApp's form (payments_pin.go)
	}
	vote := runtime.Vote{UserID: p.UserID, Roles: []string{payerRole}, Decision: "approved", Channel: channel, IP: clientIP(r), StepUp: method,
		Audit: func(tx pgx.Tx, res runtime.VoteResult) error {
			return auditTx(r, tx, "approval.decide", run.String()+"/approve", map[string]any{"decision": "approved", "result": res.Status, "via": via})
		}}
	ref := runtime.RunRef{ID: run, TenantID: p.TenantID}
	_, err := s.Store.VoteApproval(ctx, ref, "approve", vote)
	if err == nil || errors.Is(err, runtime.ErrApprovalClosed) || errors.Is(err, runtime.ErrAlreadyDecided) {
		return err
	}
	select {
	case <-time.After(700 * time.Millisecond):
	case <-ctx.Done():
		return err
	}
	_, err = s.Store.VoteApproval(ctx, ref, "approve", vote)
	return err
}

// accountChanged and providerChanged refuse a payment prepared to an
// account, or on a payments account, that is not the one now.
var (
	accountChanged  = refusePay(http.StatusConflict, "account_changed", "The account changed since this was prepared: prepare it again.")
	providerChanged = refusePay(http.StatusConflict, "provider_changed", "Your payments account changed since this was prepared: prepare it again.")
)

// stillAsPrepared checks a payment still goes where it was prepared to: on
// the same payments account (its bank code is that account's), and to the
// payee's account as it is now (the saved account's number and bank, the
// account a staff member is linked to, a rider's bank) being the one
// sealed in the payment. It answers the payments account to send from.
func (s *Server) stillAsPrepared(ctx context.Context, tenant uuid.UUID, x payment) (*invoicing.Rail, error) {
	if x.Kind == "bill" {
		return s.billStillAsPrepared(ctx, tenant, x)
	}
	rl, err := s.payRail(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if rl == nil {
		return nil, refusePay(http.StatusConflict, "no_provider", "Connect a payments account first: people are paid from it.")
	}
	if x.provider != rl.Channel() {
		return rl, providerChanged
	}
	var in payIn
	switch {
	case x.StaffID != nil:
		in.StaffID = x.StaffID
	case x.RiderID != nil:
		in.RiderID = x.RiderID
	case x.SavedID != nil:
		in.SavedID, in.Mine = x.SavedID, x.Personal
	default:
		// An account number typed in: the payment's own is the account.
		return rl, nil
	}
	person := uuid.Nil
	if x.Personal {
		// An owner's own account, prepared by them.
		if person, err = uuid.Parse(x.PreparedBy); err != nil {
			return rl, accountChanged
		}
	}
	now, err := s.payeeOf(ctx, tenant, person, true, in)
	var pr payRefused
	if errors.As(err, &pr) {
		// Gone: deleted, unlinked, no bank kept, no longer staff.
		return rl, accountChanged
	}
	if err != nil {
		return rl, err
	}
	code, err := s.bankCodeFor(ctx, tenant, *rl, now.bank, x.RiderID == nil)
	if errors.As(err, &pr) {
		return rl, accountChanged
	}
	if err != nil {
		return rl, err
	}
	var number string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		v, err := s.Store.PII.OpenTx(ctx, tx, tenant, x.sealed)
		number = fmt.Sprint(v)
		return err
	}); err != nil {
		return rl, err
	}
	if number != now.bank.AccountNumber || code != x.bankCode {
		return rl, accountChanged
	}
	return rl, nil
}

// lockPayBatchTx holds payment id's batch, if it has one, before the
// payment is changed: batches are held before their rows, as cancelBatch
// and the batch's result (chatBatchClosedTx) hold them.
func lockPayBatchTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*uuid.UUID, error) {
	var batch *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT batch_id FROM payments WHERE id = $1`, id).Scan(&batch); err != nil || batch == nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = nil
		}
		return nil, err
	}
	_, err := tx.Exec(ctx, `SELECT 1 FROM payment_batches WHERE id = $1 FOR UPDATE`, *batch)
	return batch, err
}

// isChanged says whether err refuses a payment for its account, or the
// payments account, having changed since it was prepared.
func isChanged(err error) bool {
	var pr payRefused
	return errors.As(err, &pr) && (pr.code == "account_changed" || pr.code == "provider_changed")
}

// dropChanged cancels a payment not sent (prepared, or claimed with no run
// yet) when err says its account or payments account changed since it was
// prepared, with why; it answers err.
func (s *Server) dropChanged(r *http.Request, id uuid.UUID, err error) error {
	if !isChanged(err) {
		return err
	}
	var pr payRefused
	errors.As(err, &pr)
	r = r.WithContext(context.WithoutCancel(r.Context()))
	ctx := r.Context()
	if e := s.tx(r, func(tx pgx.Tx) error {
		batch, err := lockPayBatchTx(ctx, tx, id)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE payments SET status = 'cancelled', reason = $2, needs_ok = '', finished_at = now()
			WHERE id = $1 AND status IN ('prepared', 'sending', 'waiting_ok') AND run_id IS NULL`, id, pr.msg)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		if err := auditTx(r, tx, "payment.cancel", id.String(), map[string]any{"why": pr.code}); err != nil {
			return err
		}
		if batch != nil {
			// Maybe the last of a chat batch's rows: its result told.
			return chatBatchClosedTx(ctx, tx, principalFrom(ctx).TenantID, *batch)
		}
		return nil
	}); e != nil {
		s.Logger.Warn("payments: cancelling a changed payment", "payment", id, "err", e)
	}
	return err
}

// paysDeliveries is whether a payment pays a rider for their deliveries.
func (x payment) paysDeliveries() bool {
	return x.RiderID != nil && x.Purpose == "delivery" && !x.Personal
}

// payNeedsTx is why x waits for the owner's OK when p confirms it: over
// p's limit, a changed account, a first payment to it; "" when it goes at
// once.
func payNeedsTx(ctx context.Context, tx pgx.Tx, p *Principal, owner bool, x payment) (string, error) {
	// An owner's own passkey is the owner's OK: a changed account they pay
	// was said (changed_account) before they confirmed, and is in the
	// audit with the confirmation.
	if owner {
		return "", nil
	}
	var needs []string
	one, day, err := payLimitOf(ctx, tx, p.TenantID, p.Roles)
	if err != nil {
		return "", err
	}
	var today int64
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_kobo), 0) FROM payments WHERE confirmed_by = $1
		AND status IN ('sending', 'waiting_ok', 'paid', 'unknown') AND confirmed_at > date_trunc('day', now() AT TIME ZONE 'Africa/Lagos') AT TIME ZONE 'Africa/Lagos'`,
		p.Actor()).Scan(&today); err != nil {
		return "", err
	}
	if x.AmountKobo > one || today+x.AmountKobo > day {
		needs = append(needs, "limit")
	}
	if x.ChangedAccount {
		needs = append(needs, "changed")
	}
	// An account never paid before (a saved account deleted and saved
	// again with another number is one): the owner's OK.
	if x.FirstPayment {
		needs = append(needs, "first")
	}
	return strings.Join(needs, ","), nil
}

// confirmCheckTx checks a payment can be confirmed by p, and why the
// owner's OK is asked (over p's limit, a changed account), if it is. With
// claim it is claimed for p as it will be sent (sending, or waiting_ok),
// under a lock on p's payments, so a payment is confirmed once and two at
// once cannot both fit a day's limit meant for one.
func (s *Server) confirmCheckTx(ctx context.Context, tx pgx.Tx, p *Principal, owner bool, id uuid.UUID, again, claim bool) (payment, string, error) {
	if claim {
		// One business's confirms one at a time: a payer's day total, and
		// the same payment again by two people at once, both hold.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, "payments:"+p.TenantID.String()); err != nil {
			return payment{}, "", err
		}
	}
	x, err := scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1 FOR UPDATE`, id))
	if err != nil {
		return x, "", err
	}
	if x.Personal && !owner {
		return x, "", refusePay(http.StatusForbidden, "not_yours", "An owner's own payment is theirs to confirm.")
	}
	if !owner && x.SavedID == nil && x.RiderID == nil && x.Kind != "bill" {
		// Staff pay the business's saved accounts (and its riders) only;
		// they buy bills for the business (its own, never personal).
		return x, "", refusePay(http.StatusForbidden, "saved_only", "Staff pay the business's saved accounts: an owner confirms this one.")
	}
	if x.Status != "prepared" {
		return x, "", refusePay(http.StatusConflict, "not_prepared", "This payment was "+paymentStatusWords(x.Status)+" already.")
	}
	if x.RanOut {
		return x, "", refusePay(http.StatusConflict, "ran_out", "This payment ran out: one you say waits 1 hour. Prepare it again to pay it.")
	}
	if x.RefundOrder != nil {
		// Still owed, and not paid back by another meanwhile.
		if err := refundFitsTx(ctx, tx, p.TenantID, *x.RefundOrder, x.AmountKobo, x.ID); err != nil {
			return x, "", err
		}
	}
	if x.Again, err = paidAgainTx(ctx, tx, p.TenantID, x); err != nil {
		return x, "", err
	}
	if x.Again && !again {
		return x, "", refusePay(http.StatusConflict, "pay_again", fmt.Sprintf("You paid %s %s in the last day. Pay again?", x.Payee, invoicing.Naira(x.AmountKobo)))
	}
	if x.paysDeliveries() && s.Dispatch != nil && s.Dispatch.Ready() && !again {
		since, err := s.Dispatch.PaidSincePaymentTx(ctx, tx, p.TenantID, *x.RiderID, x.ID)
		if err != nil {
			return x, "", err
		}
		if since {
			return x, "", refusePay(http.StatusConflict, "pay_again", fmt.Sprintf("%s was paid for deliveries after this was prepared. Pay again?", x.Payee))
		}
	}
	need, err := payNeedsTx(ctx, tx, p, owner, x)
	if err != nil {
		return x, "", err
	}
	// A person's own money space (money_space.go): one owner, no OK to
	// ask; its wallet's tier and the person's own daily limit hold, with
	// what left by withdrawals and bills today (under the lock above when
	// claimed; a withdrawal takes it too).
	if owner {
		if err := youPayFitsTx(ctx, tx, p.TenantID, x); err != nil {
			return x, "", err
		}
	}
	if claim {
		x.Status = "sending"
		if need != "" {
			x.Status = "waiting_ok"
		}
		if _, err := tx.Exec(ctx, `UPDATE payments SET status = $2, needs_ok = $3, confirmed_by = $4, confirmed_at = now() WHERE id = $1`,
			x.ID, x.Status, need, p.Actor()); err != nil {
			// The one payment of an order, invoice or share card from a
			// wallet on its way or paid already: refused (you_pays.go).
			return x, "", youPaysUnique(err)
		}
		if x.paysDeliveries() && s.Dispatch != nil && s.Dispatch.Ready() {
			// The deliveries it pays for are its own from now, never due
			// again in Pay riders (dispatch/paid_directly.go).
			if err := s.Dispatch.TakeForPaymentTx(ctx, tx, p.TenantID, *x.RiderID, x.ID, x.AmountKobo); err != nil {
				return x, "", err
			}
		}
	}
	return x, need, nil
}

// sendPayment starts the payment's run: the business's pay-person
// workflow (made, or remade for another payments account, first), and,
// within the payer's limit, the payer's own confirmation as its approval.
// The payment is checked first to go where it was prepared to
// (stillAsPrepared); if not, it is cancelled. A run started whose
// approval the payer's vote did not reach answers its id with the error.
func (s *Server) sendPayment(r *http.Request, x payment, needs string, p *Principal, method string) (run uuid.UUID, err error) {
	ctx := r.Context()
	// Claimed for this run: given back, to confirm again, if no run starts;
	// cancelled instead if it changed, or if its batch was cancelled
	// meanwhile (never prepared again in a cancelled batch, where nobody
	// would see it). Only a claim is given back: a payment ended or
	// cancelled meanwhile stays so.
	defer func() {
		if run != uuid.Nil || err == nil {
			return
		}
		if isChanged(err) {
			err = s.dropChanged(r, x.ID, err)
			return
		}
		bg := context.WithoutCancel(ctx)
		if e := db.InTenantTx(bg, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
			batch, err := lockPayBatchTx(bg, tx, x.ID)
			if err != nil {
				return err
			}
			var status string
			err = tx.QueryRow(bg, `UPDATE payments SET
				status = CASE WHEN b.status = 'cancelled' THEN 'cancelled' ELSE 'prepared' END,
				finished_at = CASE WHEN b.status = 'cancelled' THEN now() END,
				needs_ok = '', confirmed_by = NULL, confirmed_at = NULL, confirmed_with = NULL
				FROM (SELECT (SELECT status FROM payment_batches WHERE id = (SELECT batch_id FROM payments WHERE id = $1)) AS status) b
				WHERE payments.id = $1 AND payments.run_id IS NULL AND payments.status IN ('sending', 'waiting_ok')
				RETURNING payments.status`, x.ID).Scan(&status)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil || status != "cancelled" || batch == nil {
				return err
			}
			// The batch was let go meanwhile: maybe this was its last row.
			return chatBatchClosedTx(bg, tx, p.TenantID, *batch)
		}); e != nil {
			s.Logger.Warn("payments: giving a payment back", "payment", x.ID, "err", e)
		}
	}()
	rl, err := s.stillAsPrepared(ctx, p.TenantID, x)
	if err != nil {
		return uuid.Nil, err
	}
	if x.Kind == "bill" {
		// A purchase: the business's buy-bill workflow (bills_buy.go).
		ref, err := s.sendBillRun(r, x, *rl, needs, p)
		if err != nil {
			return uuid.Nil, err
		}
		return s.payRunStarted(r, x, ref.ID, needs, p, method)
	}
	var wf uuid.UUID
	var version int
	var number string
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if wf, err = s.payWorkflowTx(r, tx, *rl); err != nil {
			return err
		}
		version, err = deployedVersion(ctx, tx, wf, "prod")
		if errors.Is(err, pgx.ErrNoRows) {
			return refusePay(http.StatusConflict, "waiting_publish", "Paying people waits for a second person to approve publishing it.")
		}
		if err != nil {
			return err
		}
		v, err := s.Store.PII.OpenTx(ctx, tx, p.TenantID, x.sealed)
		number = fmt.Sprint(v)
		return err
	})
	if err != nil {
		return uuid.Nil, err
	}
	// What it is for, in the payer's own words when they gave some ("for
	// Taskiem survey"), not "other".
	narration := "Taskiem: " + paymentPurposeWords(x.Purpose)
	if x.PurposeNote != "" {
		narration = "Taskiem: " + x.PurposeNote
	}
	if x.Note != "" {
		narration += ", " + x.Note
	}
	if r := []rune(narration); len(r) > 100 {
		narration = string(r[:100])
	}
	ref, _, err := s.Store.StartRun(ctx, runtime.StartRequest{TenantID: p.TenantID, WorkflowID: wf, Version: version, Environment: "prod",
		Trigger: map[string]any{"type": "manual", "body": map[string]any{"payment_id": x.ID.String(), "payee": x.Payee, "bank_code": x.bankCode,
			"account_number": number, "amount_kobo": x.AmountKobo, "narration": narration, "purpose": x.Purpose, "needs_ok": needs != "",
			"needs": needs, "account": x.Account, "account_name": deref(x.AccountName), "route": x.Route, "wallet_id": deref(x.toWallet)}},
		StartedBy: p.Actor(), TriggerID: "payments/pay", Pays: true, DedupKey: "payment:" + x.ID.String()})
	if err != nil {
		return uuid.Nil, payHeld(err)
	}
	return s.payRunStarted(r, x, ref.ID, needs, p, method)
}

// payRunStarted records the run a payment was sent with and, within the
// payer's limit, gives the payer's own confirmation as its approval.
func (s *Server) payRunStarted(r *http.Request, x payment, run uuid.UUID, needs string, p *Principal, method string) (uuid.UUID, error) {
	if err := s.tx(r, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE payments SET run_id = $2 WHERE id = $1`, x.ID, run)
		return err
	}); err != nil {
		return run, err
	}
	if needs != "" {
		return run, nil
	}
	// Within the limit: the payer's passkey is the approval.
	return run, s.payerVote(r, run, p, method, "payment.confirm")
}

// youNoBankAfter makes a money space's pay_wallet step end failed when
// the wallet paid could not be paid, instead of paying its account by bank
// (docs/spec/personal-money.md, Phase 2 review fixes): the bank charges a
// fee the person was not shown (a wallet to wallet payment is quoted
// free), and is held to the tier's day, which a wallet to wallet payment
// was not checked against. The engine reaches on_error only when the
// transfer is known not to have moved (one that may have is parked for
// an operator), so nothing is paid twice either way; the person is told
// it failed (youPayFailedWordsTx) and may try again.
func youNoBankAfter(step map[string]any) {
	step["on_error"] = map[string]any{"steps": []any{map[string]any{
		"id": "record_wallet_not_paid", "type": "connector", "name": "Record that their wallet was not paid",
		"connector": "payments@1", "action": "finish",
		"input": map[string]any{"payment_id": "=trigger.body.payment_id", "status": "failed",
			"account_name": "=steps.check_name.output.account_name", "route": "wallet"},
	}}}
}

// payWorkflowTx is the business's pay-person workflow on rl, made (or a
// new version for another account) with its approval under the
// taskiem_payments policy.
func (s *Server) payWorkflowTx(r *http.Request, tx pgx.Tx, rl invoicing.Rail) (uuid.UUID, error) {
	ctx := r.Context()
	p := principalFrom(ctx)
	var have *uuid.UUID
	var conn, funding string
	var shape int
	err := tx.QueryRow(ctx, `SELECT workflow_id, connection, funding_account, shape FROM pay_settings WHERE tenant_id = $1`, p.TenantID).Scan(&have, &conn, &funding, &shape)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}
	want, wallet := rl.Connection, ""
	if rl.Channel() == "iswallet/"+secrets.PlatformName {
		if err := tx.QueryRow(ctx, `SELECT COALESCE(wallet_id, '') FROM receive_money WHERE tenant_id = $1`, p.TenantID).Scan(&wallet); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, err
		}
		want = secrets.PlatformName
	}
	wantShape := payShape
	if p.you {
		wantShape = youPayShape
	}
	if have != nil && conn == want && funding == wallet && shape == wantShape {
		return *have, nil
	}
	tpl, ok := templates.Default().Get(payPersonTemplate)
	if !ok {
		return uuid.Nil, refusePay(http.StatusConflict, "unavailable", "Paying people is not available here.")
	}
	raw, err := tpl.Instantiate(map[string]any{"rail_connection": want, "funding_account": wallet}, "Pay one person")
	if err != nil {
		return uuid.Nil, err
	}
	var def map[string]any
	if err := json.Unmarshal(raw, &def); err != nil {
		return uuid.Nil, err
	}
	steps, _ := def["steps"].([]any)
	kept := steps[:0]
	for _, st := range steps {
		m, _ := st.(map[string]any)
		if m["type"] == "approval" {
			if cfg, ok := m["config"].(map[string]any); ok {
				cfg["policy"] = payPolicy
			}
		}
		// Wallet to wallet only on a payments account that pays wallets
		// (the Taskiem wallet): elsewhere every payment goes to the bank.
		if !rl.Maps("pay_wallet") && (m["id"] == "pay_wallet" || m["id"] == "record_wallet") {
			continue
		}
		if p.you && m["id"] == "pay_wallet" {
			youNoBankAfter(m)
		}
		kept = append(kept, st)
	}
	def["steps"] = kept
	patched, err := json.Marshal(def)
	if err != nil {
		return uuid.Nil, err
	}
	doc, err := canonical(patched)
	if err != nil {
		return uuid.Nil, err
	}
	g, err := governanceTx(ctx, tx)
	if err != nil {
		return uuid.Nil, err
	}
	fourEyes, err := publishNeedsApproval(ctx, tx, g, nil)
	if err != nil {
		return uuid.Nil, err
	}
	if err := writePayPolicyTx(r, tx, p.TenantID, fourEyes, p.Actor()); err != nil {
		return uuid.Nil, err
	}
	wf, _, err := s.managedWorkflowTx(r, tx, managedWorkflow{Name: "Pay one person", Template: payPersonTemplate, What: "how people are paid"}, doc, have, fourEyes)
	if err != nil {
		return uuid.Nil, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO pay_settings (tenant_id, workflow_id, connection, funding_account, updated_by, shape) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (tenant_id) DO UPDATE SET workflow_id = $2, connection = $3, funding_account = $4, updated_by = $5, updated_at = now(), shape = $6`,
		p.TenantID, wf, want, wallet, p.Actor(), wantShape)
	return wf, err
}

// writePayPolicyTx keeps the taskiem_payments approval policy: a payment
// that needs the owner's OK is approved by an owner; any other by its
// payer's own confirmation (money_pay), who started the run.
func writePayPolicyTx(r *http.Request, tx pgx.Tx, tenant uuid.UUID, fourEyes bool, by string) error {
	ctx := r.Context()
	no, yes := false, true
	pol := policy.Policy{Constraints: policy.Constraints{ForbidSelfApproval: &no, DistinctApprovers: &yes, AllowSoleApprover: &yes}, Timeout: "48h", OnTimeout: "reject",
		Description: "Paying one person: the owner's OK over a payer's limit or to a changed account; else the payer's passkey"}
	pol.Rules = []policy.Rule{{When: "=subject.needs_ok == true", Levels: []policy.Level{{Role: "owner"}}, StepUp: "passkey"}, {Levels: []policy.Level{{Role: payerRole}}}}
	raw, err := json.Marshal(pol)
	if err != nil {
		return err
	}
	if _, err := policy.Parse(raw); err != nil {
		return err
	}
	doc, err := canonical(raw)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('policy:' || $1))`, payPolicy); err != nil {
		return err
	}
	var same bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM approval_policies WHERE name = $1 AND state IN ('active', 'pending') AND document = $2::jsonb
		AND version = (SELECT max(version) FROM approval_policies WHERE name = $1))`, payPolicy, doc).Scan(&same); err != nil || same {
		return err
	}
	var v int
	if err := tx.QueryRow(ctx, `SELECT COALESCE(max(version), 0) + 1 FROM approval_policies WHERE name = $1`, payPolicy).Scan(&v); err != nil {
		return err
	}
	state := "active"
	if fourEyes {
		state = "pending"
	} else if _, err := tx.Exec(ctx, `UPDATE approval_policies SET state = 'superseded' WHERE name = $1 AND state = 'active'`, payPolicy); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO approval_policies (tenant_id, name, version, document, state, created_by) VALUES ($1, $2, $3, $4, $5, $6)`,
		tenant, payPolicy, v, doc, state, by); err != nil {
		return err
	}
	return auditTx(r, tx, "policy.write", fmt.Sprintf("%s/%d", payPolicy, v), map[string]any{"state": state, "via": "payments"})
}

// cancelPayment is POST /v1/payments/{id}/cancel: a payment not sent yet
// is let go. Who may see it (getPayment: an owner's own only to owners)
// may cancel it if they prepared it; an owner cancels any.
func (s *Server) cancelPayment(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	p := principalFrom(r.Context())
	owner := isOwnerOf(p)
	var x payment
	err = s.tx(r, func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `UPDATE payments SET status = 'cancelled', finished_at = now() WHERE id = $1 AND status = 'prepared'
			AND (NOT personal OR $2) AND ($2 OR prepared_by = $3)`, id, owner, p.Actor())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			was, err := scanPayment(tx.QueryRow(r.Context(), `SELECT `+paymentCols+` FROM payments WHERE id = $1 AND (NOT personal OR $2)`, id, owner))
			if err != nil {
				return err
			}
			if !owner && was.PreparedBy != p.Actor() {
				return refusePay(http.StatusForbidden, "not_yours", "Only who prepared this payment, or an owner, cancels it.")
			}
			return refusePay(http.StatusConflict, "not_prepared", "Only a payment not sent yet is cancelled; one waiting for the owner's OK is refused in Approvals.")
		}
		if x, err = scanPayment(tx.QueryRow(r.Context(), `SELECT `+paymentCols+` FROM payments WHERE id = $1`, id)); err != nil {
			return err
		}
		// A batch's last open row let go: its result is told now.
		if x.BatchID != nil {
			if err := chatBatchClosedTx(r.Context(), tx, p.TenantID, *x.BatchID); err != nil {
				return err
			}
		}
		return auditTx(r, tx, "payment.cancel", id.String(), nil)
	})
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"payment": x})
}

// listPayments is GET /v1/payments (?status=): the newest first.
func (s *Server) listPayments(w http.ResponseWriter, r *http.Request) {
	const page = 100
	status := r.URL.Query().Get("status")
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	offset = max(offset, 0)
	var out []payment
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT `+paymentCols+` FROM payments WHERE ($1 = '' OR status = $1) AND (NOT personal OR $2) ORDER BY created_at DESC, id LIMIT $3 OFFSET $4`,
			status, slices.Contains(principalFrom(r.Context()).Roles, "owner"), page+1, offset)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (payment, error) { return scanPayment(r) })
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if out == nil {
		out = []payment{}
	}
	body := map[string]any{"payments": out}
	if len(out) > page {
		body["payments"], body["next_offset"] = out[:page], offset+page
	}
	writeJSON(w, http.StatusOK, body)
}

// getPayment is GET /v1/payments/{id}.
func (s *Server) getPayment(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	var x payment
	err = s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = scanPayment(tx.QueryRow(r.Context(), `SELECT `+paymentCols+` FROM payments WHERE id = $1 AND (NOT personal OR $2)`,
			id, slices.Contains(principalFrom(r.Context()).Roles, "owner"))); err != nil {
			return err
		}
		if x.Status == "prepared" {
			x.Again, err = paidAgainTx(r.Context(), tx, principalFrom(r.Context()).TenantID, x)
		}
		if p := principalFrom(r.Context()); err == nil && x.Status == "prepared" && p.Can(PermMoneyPay) {
			x.WillWait, err = payNeedsTx(r.Context(), tx, p, slices.Contains(p.Roles, "owner"), x)
		}
		if err == nil {
			x.AwaitsYourOK, err = awaitsPayerTx(r.Context(), tx, x, principalFrom(r.Context()))
		}
		if err == nil && x.Status == "prepared" {
			x.Voice, err = s.paymentVoiceTx(r.Context(), tx, principalFrom(r.Context()), x)
		}
		if err == nil {
			// A purchase's meter address, and once paid its token: to who
			// may see the payment.
			err = s.billOpenTx(r.Context(), tx, principalFrom(r.Context()).TenantID, &x)
		}
		return err
	})
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	s.voiceSaveOffer(r.Context(), principalFrom(r.Context()), &x)
	writeJSON(w, http.StatusOK, map[string]any{"payment": x})
}

// payLimit is one role's limit.
type payLimit struct {
	Role    string `json:"role"`
	OneKobo int64  `json:"one_kobo"`
	DayKobo int64  `json:"day_kobo"`
}

// getPayLimits is GET /v1/pay-limits: each role's limit (a role with none
// set pays nothing without the owner's OK).
func (s *Server) getPayLimits(w http.ResponseWriter, r *http.Request) {
	var out []payLimit
	err := s.tx(r, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT role, one_kobo, day_kobo FROM pay_limits ORDER BY role`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (payLimit, error) {
			var l payLimit
			return l, r.Scan(&l.Role, &l.OneKobo, &l.DayKobo)
		})
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if out == nil {
		out = []payLimit{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"limits": out})
}

// putPayLimit is PUT /v1/pay-limits/{role} {one_kobo, day_kobo}: the
// owner's alone.
func (s *Server) putPayLimit(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	if !slices.Contains(p.Roles, "owner") {
		writeErr(w, http.StatusForbidden, "Only an owner sets what others may pay.")
		return
	}
	role := chi.URLParam(r, "role")
	var in payLimit
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if role == "owner" || role == "" || in.OneKobo < 0 || in.DayKobo < 0 || in.OneKobo > in.DayKobo && in.DayKobo > 0 {
		writeErr(w, http.StatusBadRequest, "A limit is a role's, in kobo, and one payment is no more than a day's total.")
		return
	}
	err := s.tx(r, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `INSERT INTO pay_limits (tenant_id, role, one_kobo, day_kobo, updated_by) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (tenant_id, role) DO UPDATE SET one_kobo = $3, day_kobo = $4, updated_by = $5, updated_at = now()`,
			p.TenantID, role, in.OneKobo, in.DayKobo, p.Actor()); err != nil {
			return err
		}
		return auditTx(r, tx, "payment.limit", role, map[string]any{"one_kobo": in.OneKobo, "day_kobo": in.DayKobo})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	in.Role = role
	writeJSON(w, http.StatusOK, in)
}

// paymentPurposeWords is what a payment's purpose says.
func paymentPurposeWords(p string) string {
	return map[string]string{"bill": "a bill", "wages": "wages", "delivery": "a delivery", "refund": "a refund", "stock": "stock bought",
		"airtime": "airtime", "utilities": "electricity", "subscriptions": "a TV subscription"}[p] + map[bool]string{true: "other"}[p == "other"]
}

// paymentStatusWords is a payment's status in words.
func paymentStatusWords(st string) string {
	return map[string]string{"sending": "sent", "waiting_ok": "sent for the owner's OK", "paid": "paid", "failed": "not paid", "rejected": "refused",
		"unknown": "sent", "cancelled": "cancelled", "reversed": "sent back by the bank"}[st]
}

// --- the payments@1 connector's operations ---

// PaymentsOps are the payments@1 connector's operations for the runs of
// store, with the payments accounts invoices pays through: set wherever
// runs run (the API, the workers).
func PaymentsOps(store *runtime.Store, inv *invoicing.Invoices, reg *connector.Registry, vault *secrets.Vault, orders *storefront.Orders) payconn.Ops {
	return &payOps{s: &Server{Store: store, Invoices: inv, Registry: reg, Vault: vault, Orders: orders}}
}

// PaymentsOps are the payments@1 connector's operations through this
// server (tests).
func (s *Server) PaymentsOps() payconn.Ops { return &payOps{s: s} }

type payOps struct {
	s *Server
	// also is written with how a payment ended, in the same transaction.
	also func(pgx.Tx) error
}

// Prepare makes a payment a business's own workflow asks for: prepared,
// for a person who may pay to confirm; it sends nothing.
func (o *payOps) Prepare(ctx context.Context, tenant, run uuid.UUID, in payconn.PrepareIn) (map[string]any, error) {
	x, err := o.s.preparePayment(ctx, tenant, uuid.Nil, false, payIn{Payee: strings.TrimPrefix(in.Payee, "@"), AmountKobo: in.AmountKobo, Purpose: in.Purpose,
		PurposeNote: in.PurposeNote, Note: in.Note, From: "workflow"}, "workflow:"+run.String())
	var pr payRefused
	if errors.As(err, &pr) {
		return nil, fmt.Errorf("%w: %s", payconn.ErrRefused, pr.msg)
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{"payment_id": x.ID.String(), "status": x.Status, "payee": x.Payee, "amount_kobo": x.AmountKobo, "first_payment": x.FirstPayment,
		"needs_ok": map[bool]string{true: "changed"}[x.ChangedAccount]}, nil
}

// Check holds the pay-person run to its payment, before it pays: the
// payment was sent with this very run (only sendPayment starts one and
// records it), the run's input is the payment's own, and it was approved
// by whom it must be: within the payer's limit the payer, by the
// passkey they confirmed it with; else an owner in their own right (not
// acting for one) who is not the payer. Anything else fails the run
// before money moves, whoever started it and however the workflow or its
// policy was changed.
func (o *payOps) Check(ctx context.Context, tenant, run, id uuid.UUID, in payconn.CheckIn) (map[string]any, error) {
	refused := func(why string) error { return fmt.Errorf("%w: %s", payconn.ErrRefused, why) }
	var out map[string]any
	err := db.InTenantTx(ctx, o.s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		x, err := scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1 AND run_id = $2 FOR UPDATE`, id, run))
		if errors.Is(err, pgx.ErrNoRows) {
			return refused("this run was not started for that payment")
		}
		if err != nil {
			return err
		}
		if x.Status != "sending" && x.Status != "waiting_ok" {
			return refused("the payment was " + paymentStatusWords(x.Status) + " already")
		}
		number, err := o.s.Store.PII.OpenTx(ctx, tx, tenant, x.sealed)
		if err != nil {
			return err
		}
		route := in.Route
		if route == "" {
			route = "bank"
		}
		if in.AmountKobo != x.AmountKobo || in.BankCode != x.bankCode || in.AccountNumber != fmt.Sprint(number) || in.NeedsOK != (x.NeedsOK != "") ||
			route != x.Route || in.WalletID != deref(x.toWallet) {
			return refused("the run's input is not the payment's")
		}
		// A purchase's plan or bouquet is the purchase's own too.
		if x.Kind == "bill" && (x.Bill == nil || in.ProductCode != deref(x.Bill.ProductCode)) || x.Kind != "bill" && in.ProductCode != "" {
			return refused("the run's input is not the purchase's")
		}
		if x.ConfirmedBy == nil {
			return refused("the payment was not confirmed")
		}
		type decision struct {
			User     string
			Behalf   *string
			Decision string
		}
		rows, err := tx.Query(ctx, `SELECT user_id::text, on_behalf_of::text, decision FROM approval_decisions WHERE run_id = $1 AND step_id = 'approve'`, run)
		if err != nil {
			return err
		}
		ds, err := pgx.CollectRows(rows, pgx.RowToStructByPos[decision])
		if err != nil {
			return err
		}
		ok := false
		for _, d := range ds {
			if d.Decision != "approved" {
				return refused("the payment was not approved")
			}
			switch {
			case x.NeedsOK == "":
				ok = ok || d.User == *x.ConfirmedBy && d.Behalf == nil
			case d.Behalf == nil && d.User != *x.ConfirmedBy:
				var owner bool
				// An owner of the business, or the person whose money space it
				// is (money_space.go: it has no memberships).
				if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM memberships WHERE tenant_id = $1 AND user_id::text = $2 AND role = 'owner')
					OR EXISTS (SELECT 1 FROM money_spaces WHERE tenant_id = $1 AND user_id::text = $2)`, tenant, d.User).Scan(&owner); err != nil {
					return err
				}
				ok = ok || owner
			}
		}
		if !ok {
			return refused("the payment was not approved by whom it must be")
		}
		if _, err := tx.Exec(ctx, `UPDATE payments SET status = 'sending' WHERE id = $1`, id); err != nil {
			return err
		}
		out = map[string]any{"payment_id": id.String(), "status": "sending"}
		return nil
	})
	return out, err
}

// Finish records how the pay-person workflow's payment ended.
func (o *payOps) Finish(ctx context.Context, tenant, run, id uuid.UUID, status, accountName, payoutID, reason string, feeKobo *int64, route string) (map[string]any, error) {
	if !slices.Contains([]string{"paid", "failed", "unknown", "rejected"}, status) {
		return nil, fmt.Errorf("%w: a payment ends paid, failed, unknown or rejected", payconn.ErrRefused)
	}
	var out map[string]any
	reason = strings.TrimSpace(reason)
	var refunded string
	var refundKobo int64
	err := db.InTenantTx(ctx, o.s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		refunded, refundKobo = "", 0
		var now string
		if route != "" && route != "bank" && route != "wallet" {
			return fmt.Errorf("%w: a payment goes by bank or wallet", payconn.ErrRefused)
		}
		why := reason
		if status == "rejected" && why == "" {
			// What the owner wrote as they refused it, for who prepared it.
			err := tx.QueryRow(ctx, `SELECT comment FROM approval_decisions WHERE run_id = $1 AND decision = 'rejected' AND comment IS NOT NULL
				ORDER BY decided_at DESC LIMIT 1`, run).Scan(&why)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			why = strings.TrimRight(why, ". ")
		}
		// The route it went by: a wallet transfer that failed falls back to
		// the bank, and says so (route bank).
		err := tx.QueryRow(ctx, `UPDATE payments SET status = $2, account_name = COALESCE(NULLIF($3, ''), account_name), payout_ref = COALESCE(NULLIF($4, ''), payout_ref),
			reason = NULLIF($5, ''), fee_kobo = COALESCE($6, fee_kobo), finished_at = now(), route = COALESCE(NULLIF($8, ''), route)
			WHERE id = $1 AND run_id = $7 AND (status IN ('sending', 'waiting_ok') OR status = 'unknown' AND $2 IN ('paid', 'failed')) RETURNING status`, id, status, accountName, payoutID, why, feeKobo, run, route).Scan(&now)
		if errors.Is(err, pgx.ErrNoRows) {
			// Ended already: the same outcome again changes nothing (one
			// not known yet is settled by the bank's answer, above).
			if err := tx.QueryRow(ctx, `SELECT status FROM payments WHERE id = $1 AND run_id = $2`, id, run).Scan(&now); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return fmt.Errorf("%w: no such payment", payconn.ErrRefused)
				}
				return err
			}
		} else if err != nil {
			return err
		}
		out = map[string]any{"payment_id": id.String(), "status": now}
		// Why one failed in the person's words (the wallet's limit
		// for today, its balance), from how its run's payment failed.
		if now == "failed" && reason == "" {
			if err := youPayFailedWordsTx(ctx, tx, tenant, id, run); err != nil {
				return err
			}
		}
		// The fee as its own line of the money log (bank charges), and the
		// person paid told in their chat (Settled 4, 6).
		if err := o.s.afterPaymentTx(ctx, tx, tenant, id); err != nil {
			return err
		}
		// A rider's deliveries it paid for: paid, or due again.
		if o.s.Dispatch != nil && o.s.Dispatch.Ready() {
			if err := o.s.Dispatch.SyncPaymentsTx(ctx, tx, tenant); err != nil {
				return err
			}
		}
		// Paid back an order's refund: the order is refunded.
		var order *string
		var amount int64
		if err := tx.QueryRow(ctx, `SELECT refund_order, amount_kobo FROM payments WHERE id = $1 AND status = 'paid'`, id).Scan(&order, &amount); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if order != nil {
			marked, err := storefront.RefundedByPaymentTx(ctx, tx, tenant, *order, id, amount)
			if err != nil {
				return err
			}
			if marked {
				refunded, refundKobo = *order, amount
			}
		}
		if o.also != nil && now == status {
			if err := o.also(tx); err != nil {
				return err
			}
		}
		// Told in the chat it was prepared from, with its end (once).
		return chatPayResultTx(ctx, tx, tenant, id)
	})
	if err == nil && out["status"] == "paid" && route == "wallet" {
		// Taskiem wallet to Taskiem wallet: the wallet paid has its own line
		// now (kept when the transfer completed; the sweep writes what this
		// cannot).
		if _, e := o.s.walletTransfersInOf(ctx, tenant); e != nil {
			o.s.warn("payments: the wallet paid, its own line", "payment", id, "err", e)
		}
	}
	if err == nil && out["status"] == "paid" {
		// On You, an order, an invoice or a share card it paid: settled now
		// (the sweep does what cannot be done now).
		if _, e := o.s.settleYouPaysOf(ctx, tenant); e != nil {
			o.s.warn("payments: settling what a wallet paid", "payment", id, "err", e)
		}
	}
	if err == nil && refunded != "" && o.s.Orders != nil {
		// The customer told, as Mark refunded tells them.
		if e := o.s.Orders.TellRefunded(ctx, tenant, refunded, refundKobo); e != nil && o.s.Logger != nil {
			o.s.Logger.Warn("payments: telling a refund's customer", "order", refunded, "err", e)
		}
	}
	return out, err
}

// payAgain is POST /v1/payments/{id}/again: a payment that failed, or that
// the bank sent back, prepared again as it was asked for (the same payee,
// amount and what for, the diary line in the same chat), checked as any
// payment is; nothing is sent until it is confirmed. "Try again" on the
// diary line.
func (s *Server) payAgain(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	ctx := r.Context()
	p := principalFrom(ctx)
	owner := isOwnerOf(p)
	var in payIn
	var bill *billIn
	ranOut := false
	if err := s.tx(r, func(tx pgx.Tx) error {
		x, err := scanPayment(tx.QueryRow(ctx, `SELECT `+paymentCols+` FROM payments WHERE id = $1 AND (NOT personal OR $2)`, id, owner))
		if err != nil {
			return err
		}
		ranOut = x.RanOut
		if x.Status != "failed" && x.Status != "reversed" && !ranOut {
			return refusePay(http.StatusConflict, "not_failed", "Only a payment that did not reach them is tried again.")
		}
		if !owner && x.PreparedBy != p.Actor() {
			return refusePay(http.StatusForbidden, "not_yours", "Only who prepared this payment, or an owner, tries it again.")
		}
		if x.Kind == "bill" && x.Bill != nil {
			// A purchase: the same bill to the same number, checked again.
			b, err := s.billAgain(ctx, tx, p, x)
			bill = &b
			return err
		}
		in = payIn{SavedID: x.SavedID, RiderID: x.RiderID, StaffID: x.StaffID, Mine: x.Personal, AmountKobo: x.AmountKobo, Purpose: x.Purpose,
			PurposeNote: x.PurposeNote, Note: x.Note, From: x.StartedFrom, TellPayee: &x.TellPayee, SendReceipt: x.SendReceipt, Where: deref(x.diaryWhere),
			OrderReference: deref(x.RefundOrder)}
		if x.Smart != nil {
			in.smartOf = &x.Smart.ID
		}
		if in.StaffID != nil {
			in.SavedID = nil
		}
		if x.SavedID == nil && x.RiderID == nil && x.StaffID == nil && !x.Personal {
			v, err := s.Store.PII.OpenTx(ctx, tx, p.TenantID, x.sealed)
			if err != nil {
				return err
			}
			in.AccountNumber, in.BankName = fmt.Sprint(v), x.BankName
		}
		if in.From == "workflow" {
			in.From = "tools"
		}
		return nil
	}); err != nil {
		s.payFail(w, r, err)
		return
	}
	var x payment
	if bill != nil {
		x, err = s.prepareBill(ctx, p.TenantID, p.UserID, *bill, p.Actor())
	} else {
		x, err = s.preparePayment(ctx, p.TenantID, p.UserID, owner, in, p.Actor())
	}
	if err != nil {
		s.payFail(w, r, err)
		return
	}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if ranOut {
			if err := voicePaymentReplacedTx(ctx, tx, id, &x, true); err != nil {
				return err
			}
			if x.Voice, err = s.paymentVoiceTx(ctx, tx, p, x); err != nil {
				return err
			}
		}
		if x.WillWait, err = payNeedsTx(ctx, tx, p, slices.Contains(p.Roles, "owner"), x); err != nil {
			return err
		}
		return auditTx(r, tx, "payment.prepare", x.ID.String(), map[string]any{"amount_kobo": x.AmountKobo, "purpose": x.Purpose, "again_of": id})
	}); err != nil {
		if ranOut {
			// Prepared again twice at once: this one is let go, never left
			// waiting beside the other.
			if cerr := s.tx(r, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx, `UPDATE payments SET status = 'cancelled', finished_at = now() WHERE id = $1 AND status = 'prepared'`, x.ID)
				return err
			}); cerr != nil {
				s.Logger.Warn("payments: letting go one prepared twice", "err", cerr)
			}
		}
		s.payFail(w, r, err)
		return
	}
	s.voiceSaveOffer(ctx, p, &x)
	writeJSON(w, http.StatusCreated, map[string]any{"payment": x})
}

// refundFitsTx checks a payment may pay back an order's refund: the order
// waits for one (held for the transaction), the amount is no more than it
// owes, and no other payment of it is on its way or paid (but self).
func refundFitsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, order string, amount int64, self uuid.UUID) error {
	owed, err := storefront.RefundOwedTx(ctx, tx, tenant, order)
	switch {
	case errors.Is(err, storefront.ErrNoOrder):
		return refusePay(http.StatusNotFound, "no_order", "There is no such order.")
	case errors.Is(err, storefront.ErrDecision):
		return refusePay(http.StatusConflict, "not_owed", order+" is not waiting for a refund.")
	case err != nil:
		return err
	}
	if amount > owed {
		return refusePay(http.StatusBadRequest, "over_owed", fmt.Sprintf("%s owes its customer %s back: pay no more than that.", order, invoicing.Naira(owed)))
	}
	var busy bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM payments WHERE tenant_id = $1 AND refund_order = $2 AND id <> $3
		AND status IN ('sending', 'waiting_ok', 'paid', 'unknown'))`, tenant, order, self).Scan(&busy); err != nil {
		return err
	}
	if busy {
		return refusePay(http.StatusConflict, "refund_on_its_way", order+"'s refund is already on its way, or paid.")
	}
	return nil
}
