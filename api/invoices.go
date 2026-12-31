package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/leaks"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/sender"
)

// Invoices a business sends its customers (decision 0045, T3;
// docs/invoices.md). Not the subscription's invoices (billing.go).

const (
	// PermInvoiceRead lists and reads the business's invoices.
	PermInvoiceRead = access.InvoiceRead
	// PermInvoiceManage creates, sends and voids them, changes their
	// settings and undoes a wrong payment.
	PermInvoiceManage = access.InvoiceManage
)

// invoiceRoutes mounts /v1/invoices and /v1/invoice-settings inside the
// authenticated group.
func (s *Server) invoiceRoutes(r chi.Router) {
	read, manage := s.need(PermInvoiceRead), s.need(PermInvoiceManage)
	r = r.With(plainParams)
	r.With(read).Get("/invoices", s.listInvoices)
	r.With(manage, s.tenantWide).Post("/invoices", s.createInvoice)
	r.With(read).Get("/invoices/{id}", s.getCustomerInvoice)
	r.With(read).Get("/invoices/{id}/pdf", s.getInvoicePDF)
	r.With(manage, s.tenantWide).Put("/invoices/{id}", s.updateInvoice)
	r.With(manage, s.tenantWide).Post("/invoices/{id}/send", s.sendInvoice)
	r.With(manage, s.tenantWide).Post("/invoices/{id}/void", s.voidInvoice)
	r.With(manage, s.tenantWide).Post("/invoices/{id}/amendments", s.amendInvoice) // schools_fees.go
	r.With(manage, s.tenantWide).Post("/invoices/{id}/payments/{payment}/undo", s.undoInvoicePayment)
	r.With(read).Get("/invoice-settings", s.getInvoiceSettings)
	r.With(manage, s.tenantWide).Put("/invoice-settings", s.putInvoiceSettings)
	r.With(read).Get("/invoice-settings/bank-account", s.getBankAccount)                 // invoice_bank.go
	r.With(manage, s.tenantWide).Put("/invoice-settings/bank-account", s.putBankAccount) // owners, with a passkey
	r.With(manage, s.tenantWide).Delete("/invoice-settings/bank-account", s.deleteBankAccount)
	r.With(manage, s.tenantWide).Put("/invoice-settings/credit-terms", s.putCreditTerms)
	s.debtorRoutes(r) // Debtors (debtors.go)
	s.matchingRoutes(r)
	s.paymentClaimRoutes(r) // payments made outside Taskiem, confirmed (payment_claims.go)
	s.receiptRoutes(r)      // receipts and credit notes (receipts.go)
	s.salesRoutes(r)        // sales between two parties (sales.go)
	s.ordersLinkRoutes(r)   // a customer's "Your orders" link, on or off (orders_link.go)
	s.moneyExplainRoutes(r)
	s.moneyRoutes(r)
	s.moneyReportRoutes(r)
	s.moneyLabelRoutes(r)
}

// plainParams reads a route's parameters as they were meant when the path
// has an escaped / in it: an invoice's number may ("AK/26-0100"), and the
// router then matches the escaped path and leaves its parts escaped.
func plainParams(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rc := chi.RouteContext(r.Context()); rc != nil && r.URL.RawPath != "" {
			for i, v := range rc.URLParams.Values {
				if plain, err := url.PathUnescape(v); err == nil {
					rc.URLParams.Values[i] = plain
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func invoiceErr(err error) error {
	switch {
	case errors.Is(err, invoicing.ErrInvalid), errors.Is(err, sender.ErrInvalid):
		return fmt.Errorf("%w: %s", errBadRequest, plainInvoiceError(err))
	case errors.Is(err, invoicing.ErrState):
		return fmt.Errorf("%w: %s", errConflict, plainInvoiceError(err))
	case errors.Is(err, invoicing.ErrNotFound):
		return pgx.ErrNoRows
	}
	return err
}

func plainInvoiceError(err error) string {
	msg := err.Error()
	for _, p := range []string{"invoicing: invalid: ", "invoicing: not allowed in the invoice's status: ", "invoicing: ", "sender: invalid message: "} {
		msg = strings.ReplaceAll(msg, p, "")
	}
	return msg
}

func (s *Server) invoicesOn(w http.ResponseWriter, r *http.Request) bool {
	if s.Invoices == nil {
		s.fail(w, r, fmt.Errorf("%w: invoices are not available on this server", errConflict))
		return false
	}
	return true
}

func (s *Server) listInvoices(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	status, kind := r.URL.Query().Get("status"), r.URL.Query().Get("kind")
	switch status {
	case "", "draft", "recorded", "sent", "awaiting_payment", "part_paid", "paid", "overdue", "void":
	default:
		s.fail(w, r, fmt.Errorf("%w: unknown status %q", errBadRequest, status))
		return
	}
	if kind != "" && kind != "invoice" && kind != "credit" {
		s.fail(w, r, fmt.Errorf("%w: kind is invoice or credit", errBadRequest))
		return
	}
	out := struct {
		Invoices []invoicing.Invoice `json:"invoices"`
		// Where the next page starts; absent when this is the last.
		NextOffset int `json:"next_offset,omitempty"`
		// What is owed over every invoice, not this page's.
		Owed invoicing.Owed `json:"owed"`
	}{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		tenant := principalFrom(r.Context()).TenantID
		var err error
		if out.Invoices, out.NextOffset, err = s.Invoices.ListFrom(r.Context(), tx, tenant, status, kind, limit, offset); err != nil {
			return err
		}
		out.Owed, err = s.Invoices.Owed(r.Context(), tx, tenant)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	for i := range out.Invoices {
		maskInvoice(&out.Invoices[i])
	}
	writeJSON(w, http.StatusOK, out)
}

// getCustomerInvoice is one invoice. The customer's details are masked
// unless the caller holds pii.reveal and asks with ?reveal=true, which is
// audited, as for orders and runs (spec 9.4).
func (s *Server) getCustomerInvoice(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	reveal := r.URL.Query().Get("reveal") == "true"
	if reveal && !principalFrom(r.Context()).Can(PermPIIReveal) {
		writeErr(w, http.StatusForbidden, "requires "+PermPIIReveal)
		return
	}
	var x invoicing.Invoice
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = s.Invoices.Get(r.Context(), tx, principalFrom(r.Context()).TenantID, chi.URLParam(r, "id"))
		if err != nil {
			return invoiceErr(err)
		}
		if err := s.namePaymentsTx(r.Context(), tx, principalFrom(r.Context()).TenantID, &x, reveal); err != nil {
			return err
		}
		if !reveal {
			return nil
		}
		return auditTx(r, tx, "pii.reveal", "customer_invoice:"+x.Number, nil)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if !reveal {
		maskInvoice(&x)
	}
	writeJSON(w, http.StatusOK, map[string]any{"invoice": x, "revealed": reveal})
}

// namePaymentsTx fills in an invoice's payments as a person reads them:
// who counted each by name (never their id), and the payer's name on the
// money, masked as the customer's is unless revealed.
func (s *Server) namePaymentsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x *invoicing.Invoice, reveal bool) error {
	m := s.matcher()
	names := map[string]string{}
	for i := range x.Payments {
		p := &x.Payments[i]
		if p.By != "" {
			if _, ok := names[p.By]; !ok {
				names[p.By] = matching.ActorName(ctx, tx, tenant, p.By)
			}
			p.ByName = names[p.By]
		}
		if p.EntryID == nil || m.PII == nil {
			continue
		}
		name, err := m.PayerName(ctx, tx, tenant, *p.EntryID)
		if err != nil {
			return err
		}
		if p.Payer = strings.TrimSpace(name); !reveal {
			p.Payer = maskName(p.Payer)
		}
	}
	return nil
}

// getInvoicePDF is an invoice as a PDF (build plan H6): its business, who
// it is to with their address, its lines and what is due, and the
// business's own bank account while nothing else takes its invoices. The customer's
// details are masked unless the caller holds pii.reveal and asks with
// ?reveal=true, which is audited, as the invoice itself is.
func (s *Server) getInvoicePDF(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	p := principalFrom(r.Context())
	reveal := r.URL.Query().Get("reveal") == "true"
	if reveal && !p.Can(PermPIIReveal) {
		writeErr(w, http.StatusForbidden, "requires "+PermPIIReveal)
		return
	}
	var x invoicing.Invoice
	var business string
	var bank *invoicing.BankAccount
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if x, err = s.Invoices.Get(r.Context(), tx, p.TenantID, chi.URLParam(r, "id")); err != nil {
			return invoiceErr(err)
		}
		if err := tx.QueryRow(r.Context(), `SELECT name FROM tenants WHERE id = $1`, p.TenantID).Scan(&business); err != nil {
			return err
		}
		// The business's own bank account, printed to pay into while no
		// payments connection takes its invoices (invoice_bank.go).
		b, err := s.cardBankAccountTx(r.Context(), tx, p.TenantID)
		if err != nil {
			return err
		}
		if b != nil {
			bank = &invoicing.BankAccount{BankName: b.BankName, AccountNumber: b.AccountNumber, AccountName: b.AccountName}
		}
		if !reveal {
			return nil
		}
		return auditTx(r, tx, "pii.reveal", "customer_invoice:"+x.Number, map[string]any{"as": "pdf"})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	if !reveal {
		maskInvoice(&x)
	}
	out, err := invoicing.PDF(business, x, time.Now(), bank)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="`+x.Number+`.pdf"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(out)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out) //nolint:gosec // a PDF made here from the business's own record, sent as application/pdf with nosniff
}

// maskInvoice leaves enough to recognise the customer, as for orders.
func maskInvoice(x *invoicing.Invoice) {
	if r := []rune(x.Customer.Name); len(r) > 0 {
		x.Customer.Name = string(r[0]) + "•••"
	}
	if len(x.Customer.Phone) > 4 {
		x.Customer.Phone = "•••" + x.Customer.Phone[len(x.Customer.Phone)-4:]
	}
	if at := strings.IndexByte(x.Customer.Email, '@'); at > 0 {
		x.Customer.Email = x.Customer.Email[:1] + "•••" + x.Customer.Email[at:]
	}
	x.Customer.Address = maskPlace(x.Customer.Address)
}

// maskPlace leaves an address's last part (the area, the town) to
// recognise it by: "4 Creek Road, Apapa" is "••• Apapa".
func maskPlace(a string) string {
	a = strings.TrimSpace(a)
	if a == "" {
		return ""
	}
	if i := strings.LastIndexAny(a, ",\n"); i >= 0 && strings.TrimSpace(a[i+1:]) != "" {
		return "••• " + strings.TrimSpace(a[i+1:])
	}
	return "•••"
}

func (s *Server) createInvoice(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	var d invoicing.Draft
	if err := decodeBody(r, &d); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x invoicing.Invoice
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = s.Invoices.CreateOnce(r.Context(), tx, p.TenantID, r.Header.Get("Idempotency-Key"), d, p.Actor())
		return invoiceErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.diaryChange(r.Context(), p, "Made invoice "+x.Number+" for "+naira(x.TotalKobo))
	maskInvoice(&x)
	writeJSON(w, http.StatusCreated, x)
}

func (s *Server) updateInvoice(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	var d invoicing.Draft
	if err := decodeBody(r, &d); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x invoicing.Invoice
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = s.Invoices.Update(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"), d, p.Actor())
		return invoiceErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	maskInvoice(&x)
	writeJSON(w, http.StatusOK, x)
}

// sendInvoice sends (or sends again: Remind on a sale, Send on an order's
// invoice not sent yet) an invoice by SMS and email. An Idempotency-Key
// makes a repeated request send nothing more: the key is held while the
// first is answered (a double tap's second waits for it), the messages
// are keyed by it, and a repeat that queued nothing is not written to
// the diary again.
func (s *Server) sendInvoice(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	p := principalFrom(r.Context())
	// Any key the clients send (theirs carry a colon), within reason.
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if len(key) > 255 {
		s.fail(w, r, fmt.Errorf("%w: Idempotency-Key is at most 255 characters", errBadRequest))
		return
	}
	given := key != ""
	if given {
		release, err := s.holdKey(r.Context(), "invoice-send:"+p.TenantID.String()+":"+chi.URLParam(r, "id")+":"+key)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		defer release()
	} else {
		key = "api:" + uuid.NewString()
	}
	// Sent before: this send is a reminder (the diary says which).
	var again bool
	_ = s.tx(r, func(tx pgx.Tx) error {
		cur, err := s.Invoices.Get(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"))
		again = err == nil && cur.SentAt != nil
		return nil
	})
	out, err := s.Invoices.Send(r.Context(), p.TenantID, chi.URLParam(r, "id"), p.Actor(), key)
	if err != nil {
		s.fail(w, r, invoiceErr(err))
		return
	}
	switch {
	case again && given && len(out.Queued) == 0:
		// The same key again: nothing more went.
	case again:
		s.diaryChange(r.Context(), p, "Sent a reminder for invoice "+out.Invoice.Number)
	default:
		s.diaryChange(r.Context(), p, "Sent invoice "+out.Invoice.Number)
	}
	maskInvoice(&out.Invoice)
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) voidInvoice(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var x invoicing.Invoice
	var tell bool
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, tell, err = s.Invoices.VoidSent(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"), req.Reason, p.Actor())
		return invoiceErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	s.diaryChange(r.Context(), p, "Cancelled invoice "+x.Number)
	if tell {
		s.InvoiceVoided(r.Context(), p.TenantID, x)
	}
	maskInvoice(&x)
	writeJSON(w, http.StatusOK, x)
}

// undoInvoicePayment takes a payment wrongly counted towards an invoice
// back out of it; both rows stay in its history.
func (s *Server) undoInvoicePayment(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "payment"))
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	var x invoicing.Invoice
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		x, err = s.Invoices.UndoPayment(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"), pid, p.Actor())
		return invoiceErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	maskInvoice(&x)
	writeJSON(w, http.StatusOK, x)
}

func (s *Server) getInvoiceSettings(w http.ResponseWriter, r *http.Request) {
	var st invoicing.Settings
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		st, err = invoicing.GetSettings(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) putInvoiceSettings(w http.ResponseWriter, r *http.Request) {
	var req invoicing.Settings
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	var st invoicing.Settings
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		st, err = invoicing.SaveSettings(r.Context(), tx, principalFrom(r.Context()).TenantID, req)
		if err != nil {
			return invoiceErr(err)
		}
		return auditTx(r, tx, "invoice.settings", "invoices", map[string]any{"prefix": st.Prefix, "connection": st.Connection,
			"fee_paid_by": st.FeePaidBy, "allow_part_payments": st.AllowPartPayments, "auto_match": st.AutoMatch})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// putCreditTerms serves PUT /v1/invoice-settings/credit-terms: how long
// customers have to pay a notebook debt ({"credit_days": 14}, or null for
// no fixed time), for lines recorded from now on; with "apply_open": true,
// the open notebook debts are dated by it too, each from the day it was
// recorded (decision 0060, R5).
func (s *Server) putCreditTerms(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CreditDays *int   `json:"credit_days"`
		CreditTime string `json:"credit_time"`
		ApplyOpen  bool   `json:"apply_open"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var st invoicing.Settings
	applied := 0
	if err := s.tx(r, func(tx pgx.Tx) error {
		if err := invoicing.SetCreditTerms(r.Context(), tx, p.TenantID, req.CreditDays, req.CreditTime, p.Actor()); err != nil {
			return invoiceErr(err)
		}
		if req.ApplyOpen {
			var err error
			if applied, err = invoicing.ApplyCreditTerms(r.Context(), tx, p.TenantID, p.Actor()); err != nil {
				return err
			}
		}
		var err error
		st, err = invoicing.GetSettings(r.Context(), tx, p.TenantID)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": st, "applied": applied})
}

// runOverdue moves invoices and debts past their due date, or its time of
// day, to overdue, every minute: some are due at 5:00 pm, and the check
// reads only the open ones due by today (customer_invoices_due).
func (s *Server) runOverdue(ctx context.Context) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	s.jobBegan(ctx, jobwatch.Overdue)
	for {
		_, err := s.Invoices.Overdue(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("invoices: overdue", "err", err)
		}
		s.jobBeat(ctx, jobwatch.Overdue, err)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// RunInvoices runs what invoices need in the background: the overdue check
// (runOverdue), payments, the schools' hourly checks.
func (s *Server) RunInvoices(ctx context.Context) error {
	s.chatHooks()
	// Explore's scores (explore.go), whatever else runs here.
	go s.runExploreScores(ctx)
	// The queued pushes (push.go), to browsers and the app.
	go s.RunPush(ctx)
	// Money in on You, told on the person's devices (you_money_push.go).
	go s.runMoneyInPushes(ctx)
	// Orders at places that accept by themselves, accepted (order_auto_accept.go).
	go s.runAutoAccept(ctx)
	// Approvals waiting, in the bell (whatsapp_approvals.go).
	go s.RunApprovalBell(ctx)
	// Payroll's morning check of Payrolla's wallet (payroll_payment_chat.go).
	go s.runPayrollFunds(ctx)
	// Monday's weekly money card in the Taskiem chat (chat_money_week.go).
	go s.runMoneyWeek(ctx)
	// The day's order card, its record at day end and the busy summaries (order_days.go).
	go s.runOrderDays(ctx)
	if s.Invoices == nil {
		<-ctx.Done()
		return nil
	}
	go s.runInvoicePayments(ctx)
	go s.runLinkMirrors(ctx) // linked invoices into their buyers' bills (bills.go)
	go s.runSchoolAccounts(ctx)
	go s.runWalletRail(ctx)  // Taskiem's own key at iswallet (ops_wallet.go)
	go s.runRecords(ctx)     // yesterday against iswallet and Paystack (ops_records.go)
	go s.runSettlements(ctx) // money_payouts.go
	go s.runSchoolFamilyInbox(ctx)
	go s.runOverdue(ctx)
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	s.jobBegan(ctx, jobwatch.SchoolDays)
	for {
		// Schools' promises past their date and plans' instalments missed
		// (docs/schools.md#promises), each decided once.
		_, err := s.schoolsSvc().CheckAllChasing(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("schools: chasing check", "err", err)
		}
		// Schools' daily close of yesterday (docs/schools.md#the-daily-close),
		// taken once per school and day.
		s.jobBeat(ctx, jobwatch.SchoolDays, err, s.runSchoolCloses(ctx))
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
}

// runInvoicePayments issues the accounts and links invoice pages and
// chat ask for and starts the runs invoices being paid queued (every
// second), looks their payments up (every 30 seconds), matches the money
// that came in (every 10 seconds) and looks for leaks (every 15
// minutes). Each runs in a loop of its own: the provider lookups can take
// a while, and must not hold back a customer waiting for an account
// number or a paid invoice's run.
func (s *Server) runInvoicePayments(ctx context.Context) {
	detector := &leaks.Detector{Pool: s.Invoices.Pool, Logger: s.Logger, Opened: s.LeakOpened}
	if s.Invoices.LinkReceived == nil {
		// A payment through a customer's link is the customer's money.
		s.Invoices.LinkReceived = func(ctx context.Context, tenant, link uuid.UUID, r invoicing.Received) error {
			return s.matcher().LinkPaid(ctx, tenant, link, r)
		}
	}
	for _, job := range []string{jobwatch.InvoicePayments, jobwatch.Matching, jobwatch.InvoiceRuns} {
		s.jobBegan(ctx, job)
	}
	go every(ctx, 30*time.Second, func() {
		err := s.Invoices.CheckPayments(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("invoices: payments", "err", err)
		}
		s.jobBeat(ctx, jobwatch.InvoicePayments, err)
	})
	go every(ctx, 10*time.Second, func() {
		err := s.matcher().Tick(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("invoices: matching", "err", err)
		}
		s.jobBeat(ctx, jobwatch.Matching, err)
	})
	s.jobBegan(ctx, jobwatch.Receipts)
	go every(ctx, 3*time.Second, func() {
		// Receipts and credit notes into the chats (receipts.go).
		_, err := s.TellReceipts(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("invoices: receipts", "err", err)
		}
		s.jobBeat(ctx, jobwatch.Receipts, err)
	})
	// Receipts for payments counted before receipts were issued (sales_backfill.go).
	go s.runReceiptBackfill(ctx)
	s.jobBegan(ctx, jobwatch.Leaks)
	go every(ctx, 15*time.Minute, func() {
		err := detector.Tick(ctx)
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("invoices: leaks", "err", err)
		}
		s.jobBeat(ctx, jobwatch.Leaks, err)
	})
	every(ctx, time.Second, func() {
		issued := s.Invoices.Drain(ctx)
		if issued != nil && ctx.Err() == nil {
			s.Logger.Error("invoices: requests", "err", issued)
		}
		paid := s.Invoices.StartPaid(ctx)
		if paid != nil && ctx.Err() == nil {
			s.Logger.Error("invoices: runs on paid", "err", paid)
		}
		payments := s.Invoices.StartPayments(ctx)
		if payments != nil && ctx.Err() == nil {
			s.Logger.Error("invoices: runs on payments", "err", payments)
		}
		s.jobBeat(ctx, jobwatch.InvoiceRuns, issued, paid, payments)
	})
}

// every calls fn each interval, after the first interval, until ctx ends.
// A slow call delays only its own loop.
func every(ctx context.Context, interval time.Duration, fn func()) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			fn()
		}
	}
}
