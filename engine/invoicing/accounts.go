package invoicing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/receipts"
)

// Paying an invoice (decision 0045, T4): one-time account numbers
// (collect_transfer) and payment links (collect_link) issued for an
// invoice on request, from its page or chat, and their payments counted
// towards it when the rail reports them paid.

// Account is an account number or payment link issued for an invoice.
type Account struct {
	ID            uuid.UUID  `json:"id"`
	Seq           int        `json:"seq"`
	Kind          string     `json:"kind"` // transfer or link
	Connector     string     `json:"connector"`
	Connection    string     `json:"connection"`
	PaymentID     string     `json:"payment_id"`
	AmountKobo    int64      `json:"amount_kobo"`
	Status        string     `json:"status"` // requested, open, failed, paid, returned, unavailable (no payments connection could open it)
	AccountNumber string     `json:"account_number,omitempty"`
	BankName      string     `json:"bank_name,omitempty"`
	AccountName   string     `json:"account_name,omitempty"`
	PaymentURL    string     `json:"payment_url,omitempty"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	OnLate        string     `json:"on_late,omitempty"`
	OnWrongAmount string     `json:"on_wrong_amount,omitempty"`
	Error         string     `json:"error,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	// ClosedAt: the invoice or order was paid another way while the number
	// was open, so it is not to be paid into (ClosedBy says how: wallet or
	// paid). Money that still comes into it is kept as the customer's
	// credit, with a credit note (docs/spec/invoices-and-money-log.md §6.7).
	ClosedAt *time.Time `json:"closed_at,omitempty"`
	ClosedBy string     `json:"closed_by,omitempty"`
}

// Limits on accounts and links per invoice and kind.
const (
	MaxPerHour    = 5
	MaxPerInvoice = 20
	// AccountMinutes is the lifetime asked for an account, kept within
	// the rail's range (60 minutes: the payments flow, settled 5).
	AccountMinutes = 60
	// LongestMinutes asks for the longest the rail gives ("I need
	// longer").
	LongestMinutes = -1
	// WatchAfterExpiry is how long an account is still checked for a
	// payment after it expires: a transfer started in time can land late.
	WatchAfterExpiry = 48 * time.Hour
	// WatchLinks is how long a payment link is checked.
	WatchLinks = 7 * 24 * time.Hour
	// MinPartKobo is the least a customer may pay of an invoice that
	// takes part payments (or the balance, when that is less).
	MinPartKobo = 100000
)

// ErrLimit refuses an account past the limits.
var ErrLimit = errors.New("invoicing: too many account numbers for this invoice")

const accountCols = `id, seq, kind, connector, connection, payment_id, amount_kobo, status, COALESCE(account_number, ''), COALESCE(bank_name, ''),
	COALESCE(account_name, ''), COALESCE(payment_url, ''), expires_at, COALESCE(on_late, ''), COALESCE(on_wrong_amount, ''), COALESCE(error, ''), created_at,
	closed_at, COALESCE(closed_by, '')`

func scanAccount(r pgx.Row) (Account, error) {
	var a Account
	err := r.Scan(&a.ID, &a.Seq, &a.Kind, &a.Connector, &a.Connection, &a.PaymentID, &a.AmountKobo, &a.Status, &a.AccountNumber, &a.BankName,
		&a.AccountName, &a.PaymentURL, &a.ExpiresAt, &a.OnLate, &a.OnWrongAmount, &a.Error, &a.CreatedAt, &a.ClosedAt, &a.ClosedBy)
	return a, err
}

// Accounts lists the accounts and links issued for an invoice, newest
// first.
func Accounts(ctx context.Context, tx pgx.Tx, invoice uuid.UUID) ([]Account, error) {
	rows, err := tx.Query(ctx, `SELECT `+accountCols+` FROM customer_invoice_accounts WHERE invoice_id = $1 ORDER BY created_at DESC, seq DESC`, invoice)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Account, error) { return scanAccount(r) })
	if out == nil {
		out = []Account{}
	}
	return out, err
}

// Open reports whether an account can still be paid into, at now.
func (a Account) Open(now time.Time) bool {
	return a.Status == "open" && a.ClosedAt == nil && (a.ExpiresAt == nil || a.ExpiresAt.After(now.Add(time.Minute)))
}

// Issue gives the invoice an account number (kind transfer) or a payment
// link (kind link) for amountKobo (0: what is due). An open one for the
// same amount is given again rather than a new one. The account's row,
// with the payment id the rail will report, is written before the rail
// is asked, so money paid into it is found even if the answer is lost.
func (s *Invoices) Issue(ctx context.Context, tenant, invoice uuid.UUID, kind string, amountKobo int64) (Account, error) {
	return s.IssueFor(ctx, tenant, invoice, kind, amountKobo, 0)
}

// IssueFor is Issue with how long an account number is good for: minutes
// (0: AccountMinutes; LongestMinutes: the longest the rail gives), kept
// within the rail's range.
func (s *Invoices) IssueFor(ctx context.Context, tenant, invoice uuid.UUID, kind string, amountKobo int64, minutes int) (Account, error) {
	if s.Rails == nil {
		return Account{}, fmt.Errorf("%w: payments are not set up on this server", ErrNoRail)
	}
	capab := map[string]string{"transfer": "collect_transfer", "link": "collect_link"}[kind]
	if capab == "" {
		return Account{}, invalid("kind is transfer or link")
	}
	var a Account
	var x Invoice
	var rail Rail
	fresh := false
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM customer_invoices WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, invoice); err != nil {
			return err
		}
		var err error
		if x, err = s.Get(ctx, tx, tenant, invoice.String()); err != nil {
			return err
		}
		switch x.Status {
		case "sent", "part_paid", "overdue", "awaiting_payment":
		default:
			return fmt.Errorf("%w: invoice %s is %s", ErrState, x.Number, x.Status)
		}
		amount := amountKobo
		if amount == 0 {
			amount = x.DueKobo
		}
		if amount != x.DueKobo && (!x.AllowPartPayments || amount > x.DueKobo || amount < min(MinPartKobo, x.DueKobo)) {
			if !x.AllowPartPayments {
				return invalid("this invoice is paid in full: %s", Naira(x.DueKobo))
			}
			return invalid("pay between %s and %s", Naira(min(MinPartKobo, x.DueKobo)), Naira(x.DueKobo))
		}
		list, err := Accounts(ctx, tx, invoice)
		if err != nil {
			return err
		}
		now := s.now()
		hour, total := 0, 0
		for _, o := range list {
			if o.Kind != kind {
				continue
			}
			// The open one again; "I need longer" (the longest) asks a new one.
			if o.AmountKobo == amount && minutes != LongestMinutes && (o.Open(now) || o.Status == "requested" && o.CreatedAt.After(now.Add(-time.Minute))) {
				a = o
				return nil
			}
			total++
			if o.CreatedAt.After(now.Add(-time.Hour)) {
				hour++
			}
		}
		if hour >= MaxPerHour || total >= MaxPerInvoice {
			return ErrLimit
		}
		if rail, err = PayRail(ctx, s.Rails, tenant, x.Connection, kind); err != nil {
			return err
		}
		if kind == "transfer" && rail.Transfer == nil || kind == "link" && !rail.Link {
			return fmt.Errorf("%w: %s cannot %s", ErrNoRail, rail.Name, map[string]string{"transfer": "open account numbers for one payment", "link": "make payment links"}[kind])
		}
		seq := total + 1
		pid, err := s.Rails.Key(rail, capab, PaymentKey(tenant, invoice, kind, seq))
		if err != nil {
			return err
		}
		a = Account{ID: uuid.New(), Seq: seq, Kind: kind, Connector: rail.Connector, Connection: rail.Connection, PaymentID: pid, AmountKobo: amount, Status: "requested", CreatedAt: now}
		if rail.Transfer != nil && kind == "transfer" {
			a.OnLate, a.OnWrongAmount = rail.Transfer.OnLate, rail.Transfer.OnWrongAmount
		}
		fresh = true
		_, err = tx.Exec(ctx, `INSERT INTO customer_invoice_accounts (id, tenant_id, invoice_id, seq, kind, connector, connection, payment_id, amount_kobo, on_late, on_wrong_amount)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
			a.ID, tenant, invoice, a.Seq, kind, a.Connector, a.Connection, a.PaymentID, amount, nullable(a.OnLate), nullable(a.OnWrongAmount))
		return err
	})
	if err != nil || !fresh {
		return a, err
	}
	in := map[string]any{"amount_kobo": a.AmountKobo, "customer": s.payer(x), "description": "Invoice " + x.Number}
	if kind == "transfer" {
		want := AccountMinutes
		switch {
		case minutes == LongestMinutes:
			want = rail.Transfer.MaxMinutes
		case minutes > 0:
			want = minutes
		}
		in["expires_minutes"] = min(max(want, rail.Transfer.MinMinutes), rail.Transfer.MaxMinutes)
	}
	return s.ask(ctx, tenant, a, rail, capab, in, PaymentKey(tenant, invoice, kind, a.Seq))
}

// ask asks the rail for an account or link whose row is written
// (requested), and records what it answered.
func (s *Invoices) ask(ctx context.Context, tenant uuid.UUID, a Account, rail Rail, capab string, in map[string]any, key effects.KeyInput) (Account, error) {
	if capab == "collect_transfer" {
		// The number is the business's: where the rail lets it be named,
		// it carries the business's name alone, never the payer's (founder,
		// 15 December 2026: a buyer saw their own name on the seller's
		// number). A name that cannot be read leaves the rail's own.
		var business string
		if err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&business)
		}); err == nil {
			if name := SellerAccountName(business); name != "" {
				in["account_name"] = name
			}
		}
	}
	out, err := s.Rails.Call(ctx, tenant, rail, capab, in, key)
	if err != nil {
		// Unknown outcome: the row stays requested and the checker looks
		// the payment id up; anything else failed and says why.
		status := "failed"
		if errors.Is(err, effects.ErrUnknownOutcome) || errors.Is(err, effects.ErrIndeterminate) {
			status = "requested"
		}
		_ = s.setAccount(ctx, tenant, a.ID, map[string]any{"status": status, "error": shortErr(err)})
		return a, err
	}
	set := map[string]any{"status": "open"}
	str := func(k string) string { v, _ := out[k].(string); return v }
	if v := str("payment_id"); v != "" && v != a.PaymentID {
		set["payment_id"] = v
		a.PaymentID = v
	}
	if a.Kind == "transfer" {
		a.AccountNumber, a.BankName, a.AccountName = str("account_number"), str("bank_name"), str("account_name")
		if t, err := time.Parse(time.RFC3339, str("expires_at")); err == nil {
			a.ExpiresAt = &t
			set["expires_at"] = t
		}
		set["account_number"], set["bank_name"], set["account_name"] = a.AccountNumber, a.BankName, nullable(a.AccountName)
	} else {
		a.PaymentURL = str("payment_url")
		set["payment_url"] = a.PaymentURL
	}
	a.Status = "open"
	if err := s.setAccount(ctx, tenant, a.ID, set); err != nil {
		return a, err
	}
	return a, nil
}

// OrderTransfer is what a storefront order's one-time account number is
// asked for with (N3): the storefront checks the order and says how much,
// on which connection, and for how long.
type OrderTransfer struct {
	Connection  string
	AmountKobo  int64
	Description string
	Payer       map[string]any // name, phone, email
	Minutes     int            // the window wanted, kept within the rail's range
}

// OrderPaymentKey is the key of an order's seq'th account number.
func OrderPaymentKey(tenant, order uuid.UUID, seq int) effects.KeyInput {
	return effects.KeyInput{TenantID: tenant.String(), Seed: "order:" + order.String(), StepID: fmt.Sprintf("transfer:%d", seq)}
}

// IssueForOrder gives a storefront order a one-time account number, as
// Issue gives an invoice one: an open one for the same amount is given
// again, the limits are the invoices', and the row with the payment id is
// written before the rail is asked. The caller has checked the order.
func (s *Invoices) IssueForOrder(ctx context.Context, tenant, order uuid.UUID, t OrderTransfer) (Account, error) {
	if s.Rails == nil {
		return Account{}, fmt.Errorf("%w: payments are not set up on this server", ErrNoRail)
	}
	if t.AmountKobo < 100 {
		return Account{}, invalid("nothing to pay")
	}
	var a Account
	var rail Rail
	fresh := false
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// One at a time for an order.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('order-accounts:' || $1::text))`, order); err != nil {
			return err
		}
		// Invoiced (an invoice sent from it, or a linked order's): it is
		// paid through its invoice, never on its own.
		var number string
		err := tx.QueryRow(ctx, `SELECT i.number FROM customer_invoices i WHERE i.tenant_id = $1 AND i.voided_at IS NULL AND i.status NOT IN ('draft', 'void')
			AND (i.order_id = $2 OR i.id = (SELECT lo.invoice_id FROM link_orders lo WHERE lo.tenant_id = $1 AND lo.order_id = $2)) LIMIT 1`, tenant, order).Scan(&number)
		switch {
		case err == nil:
			return fmt.Errorf("%w: the order was invoiced as %s: its invoice is paid instead", ErrState, number)
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		rows, err := tx.Query(ctx, `SELECT `+accountCols+` FROM customer_invoice_accounts WHERE order_id = $1 AND kind = 'transfer' ORDER BY seq DESC`, order)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Account, error) { return scanAccount(r) })
		if err != nil {
			return err
		}
		now := s.now()
		hour := 0
		for _, o := range list {
			if o.AmountKobo == t.AmountKobo && (o.Open(now) || o.Status == "requested" && o.CreatedAt.After(now.Add(-time.Minute))) {
				a = o
				return nil
			}
			if o.CreatedAt.After(now.Add(-time.Hour)) {
				hour++
			}
		}
		if hour >= MaxPerHour || len(list) >= MaxPerInvoice {
			return ErrLimit
		}
		if rail, err = PayRail(ctx, s.Rails, tenant, t.Connection, "transfer"); err != nil {
			return err
		}
		if rail.Transfer == nil {
			return fmt.Errorf("%w: %s cannot open account numbers for one payment", ErrNoRail, rail.Name)
		}
		seq := len(list) + 1
		pid, err := s.Rails.Key(rail, "collect_transfer", OrderPaymentKey(tenant, order, seq))
		if err != nil {
			return err
		}
		a = Account{ID: uuid.New(), Seq: seq, Kind: "transfer", Connector: rail.Connector, Connection: rail.Connection, PaymentID: pid, AmountKobo: t.AmountKobo,
			Status: "requested", OnLate: rail.Transfer.OnLate, OnWrongAmount: rail.Transfer.OnWrongAmount, CreatedAt: now}
		fresh = true
		_, err = tx.Exec(ctx, `INSERT INTO customer_invoice_accounts (id, tenant_id, order_id, seq, kind, connector, connection, payment_id, amount_kobo, on_late, on_wrong_amount)
			VALUES ($1, $2, $3, $4, 'transfer', $5, $6, $7, $8, $9, $10)`,
			a.ID, tenant, order, a.Seq, a.Connector, a.Connection, a.PaymentID, a.AmountKobo, nullable(a.OnLate), nullable(a.OnWrongAmount))
		return err
	})
	if err != nil || !fresh {
		return a, err
	}
	in := map[string]any{"amount_kobo": a.AmountKobo, "customer": t.Payer, "description": t.Description,
		"expires_minutes": min(max(t.Minutes, rail.Transfer.MinMinutes), rail.Transfer.MaxMinutes)}
	return s.ask(ctx, tenant, a, rail, "collect_transfer", in, OrderPaymentKey(tenant, order, a.Seq))
}

// AppTransfer is what the one-time account number of a payment an app
// asked for is made with (docs/spec/business-apps.md §14).
type AppTransfer struct {
	AmountKobo  int64
	Description string
	Payer       map[string]any // name, phone, email
	Minutes     int
}

func appPaymentKey(tenant, payment uuid.UUID, seq int) effects.KeyInput {
	return effects.KeyInput{TenantID: tenant.String(), Seed: "app-payment:" + payment.String(), StepID: fmt.Sprintf("transfer:%d", seq)}
}

// IssueForApp gives a payment a business's app asked for a one-time account
// number, as IssueForOrder gives an order one.
func (s *Invoices) IssueForApp(ctx context.Context, tenant, payment uuid.UUID, t AppTransfer) (Account, error) {
	if s.Rails == nil {
		return Account{}, fmt.Errorf("%w: payments are not set up on this server", ErrNoRail)
	}
	if t.AmountKobo < 100 {
		return Account{}, invalid("nothing to pay")
	}
	var a Account
	var rail Rail
	fresh := false
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('app-accounts:' || $1::text))`, payment); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT `+accountCols+` FROM customer_invoice_accounts WHERE app_payment_id = $1 AND kind = 'transfer' ORDER BY seq DESC`, payment)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Account, error) { return scanAccount(r) })
		if err != nil {
			return err
		}
		now := s.now()
		for _, o := range list {
			if o.Open(now) || o.Status == "requested" && o.CreatedAt.After(now.Add(-time.Minute)) {
				a = o
				return nil
			}
		}
		if len(list) >= MaxPerHour {
			return ErrLimit
		}
		if rail, err = PayRail(ctx, s.Rails, tenant, "", "transfer"); err != nil {
			return err
		}
		if rail.Transfer == nil {
			return fmt.Errorf("%w: %s cannot open account numbers for one payment", ErrNoRail, rail.Name)
		}
		seq := len(list) + 1
		pid, err := s.Rails.Key(rail, "collect_transfer", appPaymentKey(tenant, payment, seq))
		if err != nil {
			return err
		}
		a = Account{ID: uuid.New(), Seq: seq, Kind: "transfer", Connector: rail.Connector, Connection: rail.Connection, PaymentID: pid, AmountKobo: t.AmountKobo,
			Status: "requested", OnLate: rail.Transfer.OnLate, OnWrongAmount: rail.Transfer.OnWrongAmount, CreatedAt: now}
		fresh = true
		_, err = tx.Exec(ctx, `INSERT INTO customer_invoice_accounts (id, tenant_id, app_payment_id, seq, kind, connector, connection, payment_id, amount_kobo, on_late, on_wrong_amount)
			VALUES ($1, $2, $3, $4, 'transfer', $5, $6, $7, $8, $9, $10)`,
			a.ID, tenant, payment, a.Seq, a.Connector, a.Connection, a.PaymentID, a.AmountKobo, nullable(a.OnLate), nullable(a.OnWrongAmount))
		return err
	})
	if err != nil || !fresh {
		return a, err
	}
	in := map[string]any{"amount_kobo": a.AmountKobo, "customer": t.Payer, "description": t.Description,
		"expires_minutes": min(max(t.Minutes, rail.Transfer.MinMinutes), rail.Transfer.MaxMinutes)}
	return s.ask(ctx, tenant, a, rail, "collect_transfer", in, appPaymentKey(tenant, payment, a.Seq))
}

// payer is what the rail is told of the customer. Rails that need an
// email (Paystack) get the invoice's own address at the page's domain
// when the customer gave none.
func (s *Invoices) payer(x Invoice) map[string]any {
	c := map[string]any{"name": x.Customer.Name}
	if x.Customer.Phone != "" {
		c["phone"] = x.Customer.Phone
	}
	email := x.Customer.Email
	if email == "" {
		host := "invoices.taskiem.invalid"
		if u, err := url.Parse(s.PageBase); err == nil && u.Hostname() != "" {
			host = u.Hostname()
		}
		email = "invoices+" + strings.ToLower(strings.NewReplacer("/", "", "-", "", "_", "").Replace(x.Number)) + "@" + host
	}
	c["email"] = email
	return c
}

func shortErr(err error) string {
	m := err.Error()
	if len(m) > 300 {
		m = m[:300]
	}
	return m
}

var accountColumns = map[string]bool{"status": true, "payment_id": true, "account_number": true, "bank_name": true, "account_name": true,
	"payment_url": true, "expires_at": true, "error": true, "checked_at": true}

func (s *Invoices) setAccount(ctx context.Context, tenant, id uuid.UUID, set map[string]any) error {
	return db.InTenantTx(ctx, s.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		q, args := `UPDATE customer_invoice_accounts SET updated_at = now()`, []any{tenant, id}
		for k, v := range set {
			if !accountColumns[k] {
				return fmt.Errorf("invoicing: no account column %q", k)
			}
			args = append(args, v)
			q += fmt.Sprintf(", %s = $%d", k, len(args))
		}
		_, err := tx.Exec(ctx, q+` WHERE tenant_id = $1 AND id = $2`, args...)
		return err
	})
}

// Request is a request for an account or link waiting to be issued:
// for an invoice, a storefront order's account number (Order set), or a
// customer's payment link (Link set).
type Request struct {
	ID         uuid.UUID
	Tenant     uuid.UUID
	Invoice    uuid.UUID
	Order      *uuid.UUID
	Link       *uuid.UUID
	Kind       string
	AmountKobo int64
	Channel    string // page, whatsapp or telegram
	ReplyTo    map[string]any
}

// Drain issues what the invoice pages (and chat) asked for. Run it every
// second. A request that fails is dropped: the page shows the account's
// state, and the customer can ask again.
func (s *Invoices) Drain(ctx context.Context) error {
	rows, err := s.Pool.Query(ctx, `SELECT id, tenant_id, invoice_id, order_id, customer_link_id, kind, amount_kobo, channel, reply_to FROM taskiem_invoice_requests_claim(20)`)
	if err != nil {
		return err
	}
	reqs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Request, error) {
		var q Request
		var invoice *uuid.UUID
		var reply []byte
		err := r.Scan(&q.ID, &q.Tenant, &invoice, &q.Order, &q.Link, &q.Kind, &q.AmountKobo, &q.Channel, &reply)
		if invoice != nil {
			q.Invoice = *invoice
		}
		if len(reply) > 0 {
			_ = json.Unmarshal(reply, &q.ReplyTo)
		}
		return q, err
	})
	if err != nil {
		return err
	}
	for _, q := range reqs {
		if q.Order != nil {
			// A storefront order's: the storefront checks it and issues.
			if s.OrderRequested != nil {
				if err := s.OrderRequested(ctx, q.Tenant, *q.Order); err != nil {
					s.log().Warn("order account", "tenant", q.Tenant, "order", *q.Order, "err", err)
					s.noteUnavailable(ctx, q, err)
				}
			}
			if _, err := s.Pool.Exec(ctx, `SELECT taskiem_invoice_requests_done($1)`, q.ID); err != nil {
				return err
			}
			continue
		}
		if q.Link != nil {
			// A customer's page: what it asked for is on the page.
			if _, err := s.IssueForCustomer(ctx, q.Tenant, *q.Link, q.Kind, q.AmountKobo); err != nil {
				s.log().Warn("customer link account", "tenant", q.Tenant, "link", *q.Link, "kind", q.Kind, "err", err)
				s.noteUnavailable(ctx, q, err)
			}
			if _, err := s.Pool.Exec(ctx, `SELECT taskiem_invoice_requests_done($1)`, q.ID); err != nil {
				return err
			}
			continue
		}
		// A bill's request may ask for the longest the rail gives.
		minutes := 0
		if m, ok := q.ReplyTo["minutes"].(float64); ok {
			minutes = int(m)
		}
		a, err := s.IssueFor(ctx, q.Tenant, q.Invoice, q.Kind, q.AmountKobo, minutes)
		if err != nil {
			s.log().Warn("invoice account", "tenant", q.Tenant, "invoice", q.Invoice, "kind", q.Kind, "err", err)
			s.noteUnavailable(ctx, q, err)
		}
		if s.Answered != nil && q.Channel != "page" {
			s.Answered(ctx, q, a, err)
		}
		if _, err := s.Pool.Exec(ctx, `SELECT taskiem_invoice_requests_done($1)`, q.ID); err != nil {
			return err
		}
	}
	return nil
}

// CheckPayments asks the rails about every account and link still
// waiting, at most every 30 seconds each, and counts what was paid
// towards its invoice. Run it every 30 seconds.
func (s *Invoices) CheckPayments(ctx context.Context) error {
	if s.Rails == nil {
		return nil
	}
	rows, err := s.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_invoice_watch_tenants()`)
	if err != nil {
		return err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, t := range tenants {
		if err := s.checkTenant(ctx, t); err != nil && ctx.Err() == nil {
			s.log().Warn("invoice payments", "tenant", t, "err", err)
		}
	}
	return nil
}

type watched struct {
	Account
	invoice, order, link, app *uuid.UUID
}

// checkEvery is how often an account's payment is looked up, and so how
// long a pass's claim on it lasts; checkBudget is how long one tenant's
// pass starts new lookups, below it. A lookup still under way when the
// claim lapses may be asked again by another replica: that is a read, and
// a payment is counted once (Received).
const (
	checkEvery  = 30 * time.Second
	checkBudget = 20 * time.Second
)

func (s *Invoices) checkTenant(ctx context.Context, tenant uuid.UUID) error {
	now := s.now()
	var list []watched
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// The accounts are claimed as they are read (checked_at set now,
		// rows another replica is reading skipped), so api replicas split
		// the lookups rather than each asking the provider about every one.
		// The pick is materialised: as an IN subquery the planner may
		// rescan it, and each rescan skips the rows just locked.
		//nolint:misspell // MATERIALIZED is the SQL keyword
		rows, err := tx.Query(ctx, `WITH c AS MATERIALIZED (SELECT id AS claimed FROM customer_invoice_accounts
			  WHERE tenant_id = $1 AND status IN ('requested', 'open') AND (checked_at IS NULL OR checked_at < $2)
			  ORDER BY checked_at NULLS FIRST LIMIT 50 FOR UPDATE SKIP LOCKED)
			UPDATE customer_invoice_accounts SET checked_at = $3 FROM c WHERE id = c.claimed
			RETURNING `+accountCols+`, invoice_id, order_id, customer_link_id, app_payment_id`, tenant, now.Add(-checkEvery), now)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (watched, error) {
			var w watched
			a := &w.Account
			err := r.Scan(&a.ID, &a.Seq, &a.Kind, &a.Connector, &a.Connection, &a.PaymentID, &a.AmountKobo, &a.Status, &a.AccountNumber, &a.BankName,
				&a.AccountName, &a.PaymentURL, &a.ExpiresAt, &a.OnLate, &a.OnWrongAmount, &a.Error, &a.CreatedAt, &a.ClosedAt, &a.ClosedBy, &w.invoice, &w.order, &w.link, &w.app)
			return w, err
		})
		return err
	})
	if err != nil {
		return err
	}
	started := time.Now()
	for _, w := range list {
		// The claim lasts checkEvery: past checkBudget, the rest is left
		// for the next pass (any replica's), so a slow provider neither
		// holds this tenant's pass for minutes nor lets another replica
		// look up what this one is about to.
		if time.Since(started) > checkBudget {
			break
		}
		// Stop watching an account well after it expired, and a link after
		// a week: nothing more will come.
		end := w.CreatedAt.Add(WatchLinks)
		if w.ExpiresAt != nil {
			end = w.ExpiresAt.Add(WatchAfterExpiry)
		}
		if now.After(end) {
			_ = s.setAccount(ctx, tenant, w.ID, map[string]any{"status": "failed", "error": "not paid", "checked_at": now})
			continue
		}
		if err := s.check(ctx, tenant, w); err != nil {
			s.log().Warn("invoice payment lookup", "tenant", tenant, "payment", w.PaymentID, "err", err)
		}
	}
	return nil
}

// check looks one account's payment up and counts it when paid.
func (s *Invoices) check(ctx context.Context, tenant uuid.UUID, w watched) error {
	rail, err := s.Rails.Resolve(ctx, tenant, w.Connector+"/"+w.Connection)
	if err != nil {
		return err
	}
	if rail.Caps != nil && !rail.Maps("get_payment") {
		// A rail that cannot be asked (iswallet) says so by its webhook
		// alone: payment.received counts the payment. Marked checked, so
		// the other rails' accounts are polled in their turn.
		return s.setAccount(ctx, tenant, w.ID, map[string]any{"checked_at": s.now()})
	}
	out, err := s.Rails.Call(ctx, tenant, rail, "get_payment", map[string]any{"payment_id": w.PaymentID}, effects.KeyInput{})
	_ = s.setAccount(ctx, tenant, w.ID, map[string]any{"checked_at": s.now()})
	if err != nil {
		return err
	}
	if st, _ := out["status"].(string); st != "paid" {
		return nil
	}
	amount := w.AmountKobo
	if v, ok := out["amount_kobo"].(int64); ok && v > 0 {
		amount = v
	} else if v, ok := out["amount_kobo"].(float64); ok && v > 0 {
		amount = int64(v)
	}
	r := Received{PaymentID: w.PaymentID, AmountKobo: amount, Connection: w.Connector + "/" + w.Connection, Account: w.ID}
	switch {
	case w.order != nil && s.OrderReceived != nil:
		return s.OrderReceived(ctx, tenant, *w.order, r)
	case w.link != nil && s.LinkReceived != nil:
		return s.LinkReceived(ctx, tenant, *w.link, r)
	case w.app != nil && s.AppReceived != nil:
		return s.AppReceived(ctx, tenant, *w.app, r)
	case w.invoice != nil:
		return s.Received(ctx, tenant, *w.invoice, r)
	}
	return nil
}

// Received is a payment a rail reported for an account or link.
type Received struct {
	PaymentID  string
	AmountKobo int64
	Connection string
	Account    uuid.UUID
	// Entry is the money log entry of the payment, when the caller holds
	// it (matching, of an entry it is looking at): two transfers into one
	// account number are two entries with one PaymentID. Nil: the entry is
	// found, or written, by the payment's id.
	Entry *uuid.UUID
}

// overpaid is how money is a customer's (money_entry_customers.how) with
// no one asked: it was paid into the account Taskiem gave for an invoice
// of theirs, and the invoice did not take all of it.
const overpaid = "invoice"

// Received counts a payment into an invoice's account or link towards
// it, exactly (the reference is the one Taskiem gave), once, and tells a
// run waiting on the invoice when it becomes paid. The invoice takes what
// is due on it and no more (CountPayment): what is left of the money, or
// all of it when the invoice is already paid, is the customer's credit
// (docs/matching.md#more-than-is-due), counted towards the next invoice
// sent to them; where the invoice names no customer it is ErrState and
// left for a person. An invoice that takes no payment (void) is ErrState
// too, with the money recorded all the same.
func (s *Invoices) Received(ctx context.Context, tenant, invoice uuid.UUID, r Received) error {
	var x Invoice
	var became bool
	var refused error
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		refused = nil
		entry := r.Entry
		if entry == nil && s.MoneyLog != nil {
			// The same movement the rail's payment.received event is: one
			// entry whichever is heard first, and the match names it.
			amount := r.AmountKobo
			id, _, err := s.MoneyLog.RecordTx(ctx, tx, tenant, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: r.Connection,
				Reference: r.PaymentID, Event: "payment.received", AmountKobo: &amount, Source: "lookup"})
			if err != nil {
				return err
			}
			entry = &id
		}
		// Counted in a savepoint: an invoice that takes no payment (void)
		// leaves the money recorded for a person to match, and the account
		// paid, so it is not polled again.
		sp, err := tx.Begin(ctx)
		if err != nil {
			return err
		}
		x, became, err = s.RecordPayment(ctx, sp, tenant, invoice.String(), PaymentIn{AmountKobo: r.AmountKobo, PaymentID: r.PaymentID, EntryID: entry,
			Connection: r.Connection, How: "exact", By: "system:" + r.Connection, Reasons: []string{"paid into the account Taskiem gave for this invoice"}})
		switch {
		case errors.Is(err, ErrState):
			if rerr := sp.Rollback(ctx); rerr != nil {
				return rerr
			}
			refused, became = err, false
		case err != nil:
			return err
		default:
			if err := sp.Commit(ctx); err != nil {
				return err
			}
		}
		// What the invoice did not take is its customer's money: all of it
		// when the invoice was already paid, else what was over.
		if entry != nil && (refused == nil || errors.Is(refused, ErrNothingDue)) {
			why := receipts.Overpaid
			if refused != nil {
				why = receipts.PaidTwice
			}
			kept, err := s.keepOverWhy(ctx, tx, tenant, invoice, *entry, r.Connection, why)
			if err != nil {
				return err
			}
			if kept {
				refused = nil
			}
		}
		if refused != nil && entry != nil && s.Late != nil {
			back, err := s.Late(ctx, tx, tenant, invoice, *entry)
			if err != nil {
				return err
			}
			if back {
				refused = nil
			}
		}
		if r.Account == uuid.Nil {
			return nil // a refusal is answered below, with the money recorded
		}
		_, err = tx.Exec(ctx, `UPDATE customer_invoice_accounts SET status = 'paid', updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, r.Account)
		return err
	})
	if err == nil {
		err = refused
	}
	if err != nil || !became {
		return err
	}
	return s.Paid(ctx, tenant, x)
}

// keepOverWhy makes what is left of an entry, paid into the account Taskiem
// gave for an invoice, the invoice's customer's credit; kept is false
// when nothing is left, or the invoice names no customer (the money is
// then a person's to match). Money that is someone's already stays theirs.
// The credit note says why (reason: receipts.PaidTwice, Overpaid,
// WalletAfterPaid), for the amount kept.
func (s *Invoices) keepOverWhy(ctx context.Context, tx pgx.Tx, tenant, invoice, entry uuid.UUID, connection, reason string) (bool, error) {
	left, ok, err := moneylog.LockLeft(ctx, tx, entry)
	if err != nil || !ok || left <= 0 {
		return false, err
	}
	var customer *string
	if err := tx.QueryRow(ctx, `SELECT customer_id FROM customer_invoices WHERE tenant_id = $1 AND id = $2`, tenant, invoice).Scan(&customer); err != nil {
		return false, err
	}
	if customer == nil || *customer == "" {
		return false, nil
	}
	if err := MarkCustomers(ctx, tx, tenant, entry, *customer, nil, overpaid, "system:"+connection); err != nil {
		return false, err
	}
	var whose string
	err = tx.QueryRow(ctx, `SELECT customer_id FROM money_entry_customers WHERE tenant_id = $1 AND entry_id = $2`, tenant, entry).Scan(&whose)
	if err != nil || whose != *customer {
		return false, err
	}
	return true, s.creditNote(ctx, tx, tenant, invoice, entry, left, reason, "system:"+connection)
}

// noteUnavailable records that a request found no payments connection able
// to do it, so the page can say so instead of looking as if nothing
// happened, and tells the business once (PayUnavailable). Anything else
// that went wrong already left a failed account, or is the rail's to
// answer. One row stays per invoice (or order, or customer page) and kind:
// asking again updates it, and a later account that works comes after it.
func (s *Invoices) noteUnavailable(ctx context.Context, q Request, cause error) {
	if !errors.Is(cause, ErrNoRail) {
		return
	}
	col, owner := "invoice_id", q.Invoice
	switch {
	case q.Order != nil:
		col, owner = "order_id", *q.Order
	case q.Link != nil:
		col, owner = "customer_link_id", *q.Link
	}
	first := false
	err := db.InTenantTx(ctx, s.Pool, []uuid.UUID{q.Tenant}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE customer_invoice_accounts SET error = $4, updated_at = now()
			WHERE tenant_id = $1 AND `+col+` = $2 AND kind = $3 AND status = 'unavailable'`, q.Tenant, owner, q.Kind, shortErr(cause))
		if err != nil || tag.RowsAffected() > 0 {
			return err
		}
		first = true
		_, err = tx.Exec(ctx, `INSERT INTO customer_invoice_accounts (id, tenant_id, `+col+`, seq, kind, connector, connection, payment_id, amount_kobo, status, error)
			SELECT $1::uuid, $2::uuid, $3::uuid, COALESCE(max(seq), 0) + 1, $4::text, 'none', 'none', 'unavailable:' || $1::uuid::text, $5::bigint, 'unavailable', $6::text
			  FROM customer_invoice_accounts WHERE `+col+` = $3 AND kind = $4`, uuid.New(), q.Tenant, owner, q.Kind, max(q.AmountKobo, 100), shortErr(cause))
		return err
	})
	if err != nil {
		s.log().Warn("recording that payment is unavailable", "tenant", q.Tenant, "err", err)
		return
	}
	if first && s.PayUnavailable != nil {
		s.PayUnavailable(ctx, q, cause)
	}
}

// OrderAccounts lists the account numbers issued for a storefront order,
// newest first.
func OrderAccounts(ctx context.Context, tx pgx.Tx, order uuid.UUID) ([]Account, error) {
	rows, err := tx.Query(ctx, `SELECT `+accountCols+` FROM customer_invoice_accounts WHERE order_id = $1 ORDER BY created_at DESC, seq DESC`, order)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Account, error) { return scanAccount(r) })
	if out == nil {
		out = []Account{}
	}
	return out, err
}
