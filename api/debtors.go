package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/sender"
)

// Debtors (docs/spec/app-finishing-touches.md, items 2 and 3): the
// customers who owe, late first; finding a customer by a name typed
// roughly; recording a debt; a payment previewed, then recorded against
// their open invoices oldest first (or the ones chosen), the rest kept as
// credit; reminding one customer or all; and the owner making two records
// of one customer one, with undo.
//
// A customer is named by their customer_id (Invoice.CustomerID), as every
// answer here gives it. Their name is shown in full to whoever may read
// invoices, as the chat's "who owes me" shows it: a debt book is read by
// name. Their phone and email are masked unless the caller holds
// pii.reveal and asks with ?reveal=true (audited).
//
//   - GET  /v1/debtors                     the list, its total, merges to suggest
//   - GET  /v1/debtors/search?q=           customers by name, best first
//   - GET  /v1/debtors/accounts            where a transfer can be recorded as paid into
//   - POST /v1/debtors/debts               a notebook debt, for a customer or a new name
//   - POST /v1/debtors/payment-plan        what a payment will pay, nothing recorded
//   - POST /v1/debtors/payments            the payment, recorded (Idempotency-Key)
//   - POST /v1/debtors/payments/{entry}/undo  the payment taken back
//   - POST /v1/debtors/remind              one customer's balance sent, or every debtor's
//   - POST /v1/debtors/merges              owner: one customer made another
//   - POST /v1/debtors/merges/{id}/undo    owner: a merge undone

func (s *Server) debtorRoutes(r chi.Router) {
	read, manage := s.need(PermInvoiceRead), s.need(PermInvoiceManage)
	r.With(read).Get("/debtors", s.listDebtors)
	r.With(read).Get("/debtors/search", s.searchDebtors)
	r.With(manage).Get("/debtors/accounts", s.debtAccounts)
	r.With(manage, s.tenantWide).Post("/debtors/debts", s.recordDebt)
	r.With(read).Post("/debtors/payment-plan", s.planDebtPayment)
	r.With(manage, s.tenantWide).Post("/debtors/payments", s.recordDebtPaymentRoute)
	r.With(manage, s.tenantWide).Post("/debtors/payments/{entry}/undo", s.undoDebtPayment)
	r.With(manage, s.tenantWide).Post("/debtors/remind", s.remindDebtors)
	r.With(manage, s.tenantWide).Post("/debtors/merges", s.mergeDebtors)
	r.With(manage, s.tenantWide).Post("/debtors/merges/{id}/undo", s.undoDebtorMerge)
}

// maskCustomerDebtor masks a debtor's phone and email (never their name).
func maskCustomerDebtor(d *invoicing.Debtor) {
	x := invoicing.Invoice{Customer: invoicing.Customer{Phone: d.Phone, Email: d.Email}}
	maskInvoice(&x)
	d.Phone, d.Email = x.Customer.Phone, x.Customer.Email
}

// debtorsAnswer is what GET /v1/debtors answers.
type debtorsAnswer struct {
	Debtors   []invoicing.Debtor          `json:"debtors"`
	TotalKobo int64                       `json:"total_kobo"`
	Merges    []invoicing.MergeSuggestion `json:"merges"`
	// CanMerge is whether the caller may merge (the owner).
	CanMerge bool `json:"can_merge"`
	Revealed bool `json:"revealed"`
}

// listDebtors serves GET /v1/debtors: everyone who owes, late first, the
// most days late first, then the biggest; what they owe in all; and the
// customers on it who may be one (to the owner, who may merge them).
func (s *Server) listDebtors(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	reveal, ok := revealing(w, r)
	if !ok {
		return
	}
	p := principalFrom(r.Context())
	out := debtorsAnswer{CanMerge: p.HasRole("owner"), Revealed: reveal, Merges: []invoicing.MergeSuggestion{}}
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out.Debtors, out.TotalKobo, err = s.Invoices.Debtors(r.Context(), tx, p.TenantID); err != nil {
			return err
		}
		if reveal {
			return auditTx(r, tx, "pii.reveal", "debtors", nil)
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if out.Debtors == nil {
		out.Debtors = []invoicing.Debtor{}
	}
	if out.CanMerge {
		if m := invoicing.SuggestMerges(out.Debtors); m != nil {
			out.Merges = m
		}
	}
	if !reveal {
		for i := range out.Debtors {
			maskCustomerDebtor(&out.Debtors[i])
		}
		for i := range out.Merges {
			maskCustomerDebtor(&out.Merges[i].A)
			maskCustomerDebtor(&out.Merges[i].B)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// searchDebtors serves GET /v1/debtors/search?q=: the customers whose
// names match what was typed, best first (at most eight), each with what
// they owe; exact when one is the name typed, else the picker asks "Did
// you mean…?".
func (s *Server) searchDebtors(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	reveal, ok := revealing(w, r)
	if !ok {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 120 {
		s.fail(w, r, fmt.Errorf("%w: q is at most 120 characters", errBadRequest))
		return
	}
	p := principalFrom(r.Context())
	var out invoicing.CustomerSearch
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if out, err = s.Invoices.SearchCustomers(r.Context(), tx, p.TenantID, q); err != nil {
			return invoiceErr(err)
		}
		if reveal {
			return auditTx(r, tx, "pii.reveal", "debtors:search", nil)
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	// The others a name may mean (who_search.go): linked businesses,
	// customers who chatted, saved people and accounts. Their names are
	// opened to be compared, so a search typed fast is limited, as the
	// customer chats' is (the book and invoices are always searched).
	if q != "" && s.limiter("debtor-search-more:"+p.Actor(), 500*time.Millisecond, 20).Allow() {
		if err := s.moreDebtorMatches(r.Context(), p.TenantID, q, &out); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	if out.Matches == nil {
		out.Matches = []invoicing.CustomerMatch{}
	}
	if !reveal {
		for i := range out.Matches {
			maskCustomerDebtor(&out.Matches[i].Debtor)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// debtAccount is a place a customer's transfer may have gone: an account
// whose statements the business enters (Channel, recorded as paid into
// it), or a connected account, whose own report records the money
// (Reported: nothing to record by hand).
type debtAccount struct {
	Channel  string `json:"channel"`
	Name     string `json:"name"`
	Reported bool   `json:"reported,omitempty"`
}

// debtAccountsOf lists where a transfer may have gone: connected accounts
// first, then the channels of statements the business enters.
func (s *Server) debtAccountsOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]debtAccount, error) {
	var out []debtAccount
	if rails := s.accountRails(); rails != nil {
		list, err := rails.Capable(ctx, tenant, "list_credits")
		if err != nil {
			s.Logger.Warn("debtors: listing connected accounts", "err", err)
		}
		for _, r := range list {
			out = append(out, debtAccount{Channel: "rail:" + r.Connector + "/" + r.Connection, Name: r.Name + " (" + r.Connection + ")", Reported: true})
		}
	}
	rows, err := tx.Query(ctx, `SELECT channel FROM money_statement_formats WHERE tenant_id = $1 ORDER BY channel LIMIT 8`, tenant)
	if err != nil {
		return nil, err
	}
	chans, err := pgx.CollectRows(rows, pgx.RowTo[string])
	for _, ch := range chans {
		out = append(out, debtAccount{Channel: ch, Name: ch})
	}
	return out, err
}

// debtAccounts serves GET /v1/debtors/accounts.
func (s *Server) debtAccounts(w http.ResponseWriter, r *http.Request) {
	var out []debtAccount
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = s.debtAccountsOf(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if out == nil {
		out = []debtAccount{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"accounts": out})
}

// debtIn is what POST /v1/debtors/debts takes: who (a customer_id, or a
// name, and a phone, for someone new to the book), how much and for what,
// and when it is due ("" for the credit terms).
type debtIn struct {
	CustomerID  string `json:"customer_id"`
	Name        string `json:"name"`
	Phone       string `json:"phone"`
	AmountKobo  int64  `json:"amount_kobo"`
	Description string `json:"description"`
	DueOn       string `json:"due_on"`
	DueTime     string `json:"due_time"`
}

// tidyName is a name as the book keeps one typed: its spaces collapsed,
// and, written all in small letters, each word capitalised ("ada obi" is
// "Ada Obi"); a name written with capitals is kept as written ("iSpend").
func tidyName(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	if name != strings.ToLower(name) {
		return name
	}
	words := strings.Fields(name)
	for i, w := range words {
		r := []rune(w)
		words[i] = strings.ToUpper(string(r[0])) + string(r[1:])
	}
	return strings.Join(words, " ")
}

// bookCustomerFor is the book's record for a customer, kept for them now
// when they are a customer of a sent invoice it does not keep yet.
func (s *Server) bookCustomerFor(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, customer, by string) (invoicing.BookCustomer, error) {
	if strings.HasPrefix(customer, invoicing.BookKeyPrefix) {
		return s.Invoices.BookCustomerByKey(ctx, tx, tenant, customer)
	}
	if c, err := s.Invoices.BookCustomerByCustomer(ctx, tx, tenant, customer); err == nil || !errors.Is(err, invoicing.ErrNotFound) {
		return c, err
	}
	return s.Invoices.AdoptCustomer(ctx, tx, tenant, customer, by)
}

// recordDebt serves POST /v1/debtors/debts: a notebook debt, recorded and
// not sent, for a customer (of the book, or of an invoice sent) or a new
// name. An Idempotency-Key records it once.
func (s *Server) recordDebt(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	var in debtIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	key, given, err := debtKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !given {
		key = ""
	}
	if (in.CustomerID == "") == (strings.TrimSpace(in.Name) == "") {
		s.fail(w, r, fmt.Errorf("%w: give a customer_id, or the name of someone new", errBadRequest))
		return
	}
	// Someone new's phone as the chat takes one: with its country code,
	// one a message can reach.
	if in.CustomerID == "" && strings.TrimSpace(in.Phone) != "" {
		p, err := sender.NormalisePhone(strings.TrimSpace(in.Phone), s.smsCountries())
		if err != nil {
			s.fail(w, r, fmt.Errorf("%w: that is not a phone number we can use; send it with the country code (+234…)", errBadRequest))
			return
		}
		in.Phone = p
	}
	p := principalFrom(r.Context())
	var x invoicing.Invoice
	if err := s.tx(r, func(tx pgx.Tx) error {
		var c invoicing.BookCustomer
		var err error
		if in.CustomerID != "" {
			c, err = s.bookCustomerFor(r.Context(), tx, p.TenantID, in.CustomerID, p.Actor())
		} else {
			c, err = s.Invoices.NewBookCustomer(r.Context(), tx, p.TenantID, tidyName(in.Name), in.Phone, p.Actor())
		}
		if errors.Is(err, invoicing.ErrNotFound) {
			return fmt.Errorf("%w: no such customer", errBadRequest)
		}
		if err != nil {
			return invoiceErr(err)
		}
		if key != "" {
			key = "api-debt:" + key
		}
		x, err = s.Invoices.RecordCredit(r.Context(), tx, p.TenantID, key, c, invoicing.CreditDraft{AmountKobo: in.AmountKobo, Description: in.Description, DueOn: in.DueOn, DueTime: in.DueTime}, p.Actor())
		return invoiceErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.diaryChange(r.Context(), p, "Recorded "+naira(x.TotalKobo)+" owed by "+x.Customer.Name)
	writeJSON(w, http.StatusCreated, map[string]any{"invoice": x, "customer_id": x.CustomerID()})
}

// debtPaymentIn is what the payment plan and the payment take: who paid,
// how much, the invoices chosen to pay first (else oldest first), and, to
// record it, how (cash, or a transfer into channel).
type debtPaymentIn struct {
	CustomerID string      `json:"customer_id"`
	AmountKobo int64       `json:"amount_kobo"`
	First      []uuid.UUID `json:"first"`
	How        string      `json:"how"`
	Channel    string      `json:"channel"`
	// InChat: the sheet was opened from the Taskiem chat; the payment's
	// card is kept there (debt_paid), as the chat keeps one it recorded.
	InChat bool `json:"in_chat"`
}

// planDebtPayment serves POST /v1/debtors/payment-plan: what the payment
// would pay, what they would still owe and what would be kept as their
// credit. Nothing is recorded.
func (s *Server) planDebtPayment(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	var in debtPaymentIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var plan invoicing.PaymentPlan
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		plan, err = s.Invoices.PlanPayment(r.Context(), tx, p.TenantID, in.CustomerID, in.AmountKobo, in.First)
		return invoiceErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

// debtPayment is a customer's payment to record by hand: cash, or a
// transfer into a channel whose statements the business enters. Key makes
// it once (the money log's reference).
type debtPayment struct {
	Customer   string
	Name       string
	AmountKobo int64
	How        string // cash or transfer
	Channel    string
	First      []uuid.UUID
	Key        string
	By         string
	Reason     string
}

// debtPaid is what recording it did.
type debtPaid struct {
	Entry uuid.UUID
	Fresh bool
	Parts []matching.CountedPart
	// OwedKobo is what the customer still owes; CreditKobo their credit.
	OwedKobo   int64
	CreditKobo int64
}

// recordDebtPayment posts a customer's payment as a money log entry, makes
// it their money and counts it towards their open invoices (the ones
// chosen first, then oldest first), the rest their credit. The same Key
// again records nothing more. The chat's "someone paid" and POST
// /v1/debtors/payments both record a payment so.
func (s *Server) recordDebtPayment(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in debtPayment) (debtPaid, error) {
	var out debtPaid
	kind, channel := "cash", "cash"
	switch in.How {
	case "", "cash":
	case "transfer":
		if strings.HasPrefix(in.Channel, "rail:") {
			return out, fmt.Errorf("%w: money into a connected account is recorded by its own report; match it from Money in", errBadRequest)
		}
		if !moneylog.ValidChannel(in.Channel) {
			return out, fmt.Errorf("%w: name the account the transfer went into", errBadRequest)
		}
		kind, channel = "statement", in.Channel
	default:
		return out, fmt.Errorf("%w: how is cash or transfer", errBadRequest)
	}
	if in.AmountKobo <= 0 {
		return out, fmt.Errorf("%w: the amount must be more than ₦0", errBadRequest)
	}
	now := time.Now()
	amount := in.AmountKobo
	entry, fresh, err := s.moneyLog().RecordTx(ctx, tx, tenant, moneylog.Entry{Direction: "in", Kind: kind, Status: "settled", Channel: channel,
		Reference: in.Key, Source: "entered", AmountKobo: &amount, OccurredAt: &now, Description: "Paid by " + in.Name, EnteredBy: in.By})
	if errors.Is(err, moneylog.ErrInvalid) {
		return out, fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "moneylog: invalid entry: "))
	}
	if err != nil {
		return out, err
	}
	out.Entry, out.Fresh = entry, fresh
	if fresh {
		if err := moneylog.LockEntry(ctx, tx, entry); err != nil {
			return out, err
		}
		if err := invoicing.MarkCustomers(ctx, tx, tenant, entry, in.Customer, nil, "person", in.By); err != nil {
			return out, err
		}
		if out.Parts, err = s.matcher().CountCustomer(ctx, tx, tenant, entry, in.Customer, matching.CustomerCounting{Connection: channel, How: "manual", By: in.By,
			Reasons: []string{in.Reason}, First: in.First}); err != nil {
			return out, err
		}
	}
	if out.OwedKobo, _, err = owedBy(ctx, tx, tenant, in.Customer); err != nil {
		return out, err
	}
	out.CreditKobo, err = invoicing.CreditOf(ctx, tx, tenant, in.Customer)
	return out, err
}

// paidPart is an invoice a recorded payment paid (all or part of).
type paidPart struct {
	InvoiceID  uuid.UUID `json:"invoice_id"`
	Number     string    `json:"number"`
	AmountKobo int64     `json:"amount_kobo"`
	Paid       bool      `json:"paid"`
}

// recordDebtPaymentRoute serves POST /v1/debtors/payments: the payment
// recorded, as the plan showed it. An Idempotency-Key records it once.
func (s *Server) recordDebtPaymentRoute(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	var in debtPaymentIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	key, _, err := debtKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var name string
	var paid debtPaid
	if err := s.tx(r, func(tx pgx.Tx) error {
		if isWhoRef(in.CustomerID) {
			// Someone the search found outside the book: in it from now on.
			c, err := s.whoBook(r.Context(), tx, p.TenantID, in.CustomerID, p.Actor())
			if errors.Is(err, invoicing.ErrNotFound) {
				return fmt.Errorf("%w: no such customer", errBadRequest)
			}
			if err != nil {
				return err
			}
			in.CustomerID = c.CustomerID
		}
		open, err := s.Invoices.OpenInvoicesOf(r.Context(), tx, p.TenantID, in.CustomerID)
		if err != nil {
			return err
		}
		if c, err := s.Invoices.BookCustomerByCustomer(r.Context(), tx, p.TenantID, in.CustomerID); err == nil {
			name = c.Name
		} else if !errors.Is(err, invoicing.ErrNotFound) {
			return err
		}
		if name == "" && len(open) > 0 {
			name = open[len(open)-1].Customer.Name
		}
		if name == "" {
			// No open invoice and not in the book: named by their latest
			// invoice, or no customer to pay.
			var latest uuid.UUID
			err := tx.QueryRow(r.Context(), `SELECT id FROM customer_invoices WHERE tenant_id = $1 AND customer_id = $2 ORDER BY created_at DESC, id LIMIT 1`, p.TenantID, in.CustomerID).Scan(&latest)
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("%w: no such customer", errBadRequest)
			}
			if err != nil {
				return err
			}
			x, err := s.Invoices.Get(r.Context(), tx, p.TenantID, latest.String())
			if err != nil {
				return err
			}
			if name = strings.Join(strings.Fields(x.Customer.Name), " "); name == "" {
				name = "a customer"
			}
		}
		for _, f := range in.First {
			if !slices.ContainsFunc(open, func(x invoicing.Invoice) bool { return x.ID == f }) {
				return fmt.Errorf("%w: an invoice chosen is not one this customer owes", errBadRequest)
			}
		}
		paid, err = s.recordDebtPayment(r.Context(), tx, p.TenantID, debtPayment{Customer: in.CustomerID, Name: name, AmountKobo: in.AmountKobo, How: in.How,
			Channel: in.Channel, First: in.First, Key: "api-paid:" + key, By: p.Actor(), Reason: "recorded by hand"})
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.matcher().TellPaid(r.Context(), p.TenantID, paid.Parts); err != nil {
		s.Logger.Warn("debtors: telling a payment", "err", err)
	}
	parts := make([]paidPart, 0, len(paid.Parts))
	for _, x := range paid.Parts {
		parts = append(parts, paidPart{InvoiceID: x.Invoice.ID, Number: x.Invoice.Number, AmountKobo: x.AmountKobo, Paid: x.Became})
	}
	switch {
	case !paid.Fresh:
	case in.InChat && p.UserID != uuid.Nil:
		card, _ := json.Marshal(debtPaidCardOf(paid, in.CustomerID, name, in.AmountKobo, in.How))
		s.keepHistory(r.Context(), p.TenantID, p.UserID, "web", false, "debt_paid", string(card), nil)
	default:
		s.diaryChange(r.Context(), p, "Recorded "+naira(in.AmountKobo)+" paid by "+name)
	}
	writeJSON(w, http.StatusOK, map[string]any{"entry_id": paid.Entry, "customer_id": in.CustomerID, "name": name, "amount_kobo": in.AmountKobo,
		"parts": parts, "owed_kobo": paid.OwedKobo, "credit_kobo": paid.CreditKobo, "repeated": !paid.Fresh})
}

// undoDebtPayment serves POST /v1/debtors/payments/{entry}/undo: a
// payment recorded by hand (here or in the chat) taken back: each invoice
// it paid owes it again, its receipts void, and the money is out of the
// log, so no credit is left of it. Refused (409) once the money counts for
// anything else, or was undone already.
func (s *Server) undoDebtPayment(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	entry, err := uuid.Parse(chi.URLParam(r, "entry"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	var customer string
	var owed, credit int64
	if err := s.tx(r, func(tx pgx.Tx) error {
		if undone, err := moneylog.EnteredUndone(r.Context(), tx, p.TenantID, entry); err != nil || undone {
			if err == nil {
				err = fmt.Errorf("%w: this payment was undone already", errConflict)
			}
			return err
		}
		// Only a customer's payment entered by hand.
		err := tx.QueryRow(r.Context(), `SELECT c.customer_id FROM money_entry_customers c JOIN money_entries e ON e.id = c.entry_id
			WHERE c.tenant_id = $1 AND c.entry_id = $2 AND c.how = 'person' AND e.source = 'entered'`, p.TenantID, entry).Scan(&customer)
		if err != nil {
			return err
		}
		if err := s.voiceUndoTx(r.Context(), tx, p.TenantID, "debt_payment", entry, p.Actor(), "Undone: recorded by mistake"); err != nil {
			return voiceUndoErr(err)
		}
		if owed, _, err = owedBy(r.Context(), tx, p.TenantID, customer); err != nil {
			return err
		}
		credit, err = invoicing.CreditOf(r.Context(), tx, p.TenantID, customer)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.diaryChange(r.Context(), p, "Undid a payment recorded by hand")
	writeJSON(w, http.StatusOK, map[string]any{"entry_id": entry, "customer_id": customer, "owed_kobo": owed, "credit_kobo": credit})
}

// remindIn is what POST /v1/debtors/remind takes: one customer, or all.
type remindIn struct {
	CustomerID string `json:"customer_id"`
	All        bool   `json:"all"`
}

// reminded is one customer's reminder: what went, or why nothing did.
type reminded struct {
	CustomerID string   `json:"customer_id"`
	Name       string   `json:"name"`
	DueKobo    int64    `json:"due_kobo"`
	Channels   []string `json:"channels"`
	Why        string   `json:"why,omitempty"`
}

// remindDebtors serves POST /v1/debtors/remind: one message to the
// customer (or to each who owes, with all) with what they owe and one way
// to pay it, as the chat's "send Ada her balance" sends. An
// Idempotency-Key sends each once.
func (s *Server) remindDebtors(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	var in remindIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	if in.All == (in.CustomerID != "") {
		s.fail(w, r, fmt.Errorf("%w: give a customer_id, or all", errBadRequest))
		return
	}
	key, _, err := debtKey(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var who []invoicing.Debtor
	if err := s.tx(r, func(tx pgx.Tx) error {
		list, _, err := s.Invoices.Debtors(r.Context(), tx, p.TenantID)
		for _, d := range list {
			if in.All || d.CustomerID == in.CustomerID {
				who = append(who, d)
			}
		}
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if !in.All && len(who) == 0 {
		s.fail(w, r, fmt.Errorf("%w: this customer owes nothing", errConflict))
		return
	}
	out := make([]reminded, 0, len(who))
	sent := 0
	for _, d := range who {
		one := reminded{CustomerID: d.CustomerID, Name: d.Name, DueKobo: d.OwedKobo, Channels: []string{}}
		if d.Phone == "" && d.Email == "" {
			// A linked business is told in its own Bills, not by message.
			linked, why, err := s.remindLinked(r, p, d, key)
			if err != nil {
				s.fail(w, r, err)
				return
			}
			if linked {
				if one.Why = why; why == "" {
					one.Channels = append(one.Channels, "link")
					sent++
				}
				out = append(out, one)
				continue
			}
		}
		// Each in its own transaction: one that cannot be reached does not
		// hold back the rest.
		err := s.tx(r, func(tx pgx.Tx) error {
			b, err := s.Invoices.SendBalance(r.Context(), tx, p.TenantID, d.CustomerID, p.Actor(), "api-remind:"+key+":"+d.CustomerID)
			if err != nil {
				return err
			}
			one.DueKobo = b.DueKobo
			one.Channels = append(one.Channels, b.Queued...)
			return nil
		})
		switch {
		case errors.Is(err, invoicing.ErrInvalid), errors.Is(err, invoicing.ErrState):
			one.Why = plainInvoiceError(err)
		case err != nil:
			s.fail(w, r, err)
			return
		case len(one.Channels) > 0:
			sent++
		}
		out = append(out, one)
	}
	if sent > 0 {
		s.diaryChange(r.Context(), p, fmt.Sprintf("Sent %d balance reminder(s)", sent))
	}
	writeJSON(w, http.StatusOK, map[string]any{"reminded": out, "sent": sent})
}

// remindLinked reminds a linked business of what it owes, on its newest
// bill, once for a key; linked is false for any other customer, and for
// one with no bill sent. why says it was not told: a query on every bill,
// which is settled first.
func (s *Server) remindLinked(r *http.Request, p *Principal, d invoicing.Debtor, key string) (linked bool, why string, err error) {
	ctx := r.Context()
	if s.Invoices.Reminded == nil {
		return false, "", nil
	}
	var on *invoicing.Invoice
	var before bool
	var due int64 // on the bills it has and did not query: a debt only written down is not told
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		open, err := s.Invoices.OpenInvoicesOf(ctx, tx, p.TenantID, d.CustomerID)
		if err != nil {
			return err
		}
		for i, x := range open {
			if !strings.HasPrefix(x.Customer.Key, whoLinkPrefix) || x.SentAt == nil {
				continue
			}
			linked = true
			if !x.Disputed {
				on = &open[i]
				due += x.DueKobo
			}
		}
		if on == nil {
			return nil
		}
		// Kept before it goes: the same press again tells them nothing more.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('link-remind:' || $1::text || ':' || $2, 0))`, p.TenantID, key+":"+d.CustomerID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM audit_log WHERE tenant_id = $1 AND action = 'invoice.link_reminded' AND target = $2 AND detail->>'key' = $3)`,
			p.TenantID, on.Number, key).Scan(&before); err != nil || before {
			return err
		}
		return auditTx(r, tx, "invoice.link_reminded", on.Number, map[string]any{"key": key, "due_kobo": due})
	})
	if err != nil || !linked || before {
		return linked, "", err
	}
	if on == nil {
		return true, "they queried the bill: settle the query first", nil
	}
	_, err = s.Invoices.NotifyCustomer(ctx, p.TenantID, on.ID.String(), "You still have "+invoicing.Naira(due)+" to pay.", "", "link-remind:"+key)
	return true, "", err
}

// mergeIn is what POST /v1/debtors/merges takes: from becomes into.
type mergeIn struct {
	From string `json:"from"`
	Into string `json:"into"`
}

// debtKey is the request's Idempotency-Key (any the clients send, theirs
// carry a colon, within reason), or a fresh one when it sent none.
func debtKey(r *http.Request) (string, bool, error) {
	k := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if len(k) > 255 {
		return "", false, fmt.Errorf("%w: Idempotency-Key is at most 255 characters", errBadRequest)
	}
	if k == "" {
		return uuid.NewString(), false, nil
	}
	return k, true, nil
}

// mergeDebtors serves POST /v1/debtors/merges: the owner makes two records
// of one customer one. Everything of from's becomes into's (their
// invoices, payments, credit and accounts); each invoice keeps the name it
// was sent with. Undo puts it back.
func (s *Server) mergeDebtors(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) || !ownerOnly(w, r, "merge customers") {
		return
	}
	var in mergeIn
	if err := decodeBody(r, &in); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var m invoicing.Merge
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		m, err = s.Invoices.MergeCustomers(r.Context(), tx, p.TenantID, in.From, in.Into, p.Actor())
		if errors.Is(err, invoicing.ErrNotFound) {
			return fmt.Errorf("%w: no such customer", errBadRequest)
		}
		return invoiceErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.diaryChange(r.Context(), p, "Merged "+m.FromName+" into "+m.IntoName)
	writeJSON(w, http.StatusCreated, m)
}

// undoDebtorMerge serves POST /v1/debtors/merges/{id}/undo.
func (s *Server) undoDebtorMerge(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) || !ownerOnly(w, r, "merge customers") {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	var m invoicing.Merge
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		m, err = s.Invoices.UndoMerge(r.Context(), tx, p.TenantID, id, p.Actor())
		return invoiceErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.diaryChange(r.Context(), p, "Undid merging "+m.FromName+" into "+m.IntoName)
	writeJSON(w, http.StatusOK, m)
}
