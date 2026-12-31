// Package sales reads the sales between two parties (docs/spec/invoices-and-money-log.md
// §6.8, "Sales between two parties"): a business and one customer (a
// person in the app, a WhatsApp or Telegram customer), or two linked
// businesses, from either side. Nothing is kept: a sale is worked out as
// it is read.
//
// On the seller's side a sale is an order (storefront_orders) with the
// invoice made from it when it has one (customer_invoices.order_id, or a
// linked order's link_orders.invoice_id), or an invoice of no order; its
// payments are what the invoice and the order were paid, each with its
// receipt (customer_receipts), and its credit notes are the invoice's.
// What counts: an order once accepted, or paid (paid at its checkout and
// waiting to be accepted too; a booking taking place), never an enquiry, a
// callback or a quote, an order still waiting to be accepted unpaid or to
// be paid at checkout, nor one declined or lapsed; an order
// cancelled after it was accepted or paid counts, as Cancelled; an
// invoice once sent (or recorded as owed), never a draft; a voided invoice
// of no order counts as Cancelled. A draft order in a chat is no order
// until confirmed, and a linked business's proposal none until accepted.
//
// On a linked buyer's side, from its own rows only: its purchase orders
// to the link once the seller accepted them, its bills (bills.purchase_id
// names the purchase order a bill was raised for), and the receipt and
// credit note cards the seller sent into the link's chat.
package sales

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// States of a sale.
const (
	ToPay     = "to_pay"
	PartPaid  = "part_paid"
	Paid      = "paid"
	Cancelled = "cancelled"
)

// Kinds of a sale.
const (
	KindOrder   = "order"
	KindInvoice = "invoice"
)

// most is how many orders (and invoices) of one party are read.
const most = 5000

// Line is a line of an order or an invoice: its words and amount.
type Line struct {
	Text       string `json:"text"`
	AmountKobo int64  `json:"amount_kobo"`
}

// Order is a sale's order: the seller's order, or the buyer's purchase
// order.
type Order struct {
	ID        uuid.UUID
	Reference string
	Kind      string
	Status    string
	Lines     []Line
	// TotalKobo is what it comes to (with any extra); PaidKobo what was
	// paid towards it.
	TotalKobo, PaidKobo, DeliveryKobo int64
	Service                           string
	CreatedAt                         time.Time
	UpdatedAt                         time.Time
	Cancelled                         bool
	Link                              *uuid.UUID
	// LinkInvoice: a linked order's invoice (link_orders.invoice_id).
	LinkInvoice *uuid.UUID
	// Buyer's side: when it was sent, accepted, delivered, received, cancelled.
	Times map[string]time.Time
}

// Invoice is a sale's invoice: the seller's invoice, or the buyer's bill.
type Invoice struct {
	ID uuid.UUID
	// Source is a bill's invoice at the seller (the receipts name it).
	Source    uuid.UUID
	Number    string
	Status    string
	Kind      string
	Lines     []Line
	TotalKobo int64
	PaidKobo  int64
	DueOn     string
	DueTime   string // HH:MM, or "" for the end of the day
	Note      string
	SentAt    *time.Time
	CreatedAt time.Time
	VoidedAt  *time.Time
	OrderID   *uuid.UUID
	// Draft: an order's invoice made and not sent yet ("Invoice this
	// order" that could not send it): the order's sale shows it as not
	// sent, and the seller is offered Send.
	Draft bool
	// PaidBefore is what was paid on its order before it was made (its
	// "Paid already on order …" line takes it off the invoice).
	PaidBefore int64
}

// At is when the invoice was sent (recorded, made).
func (x Invoice) At() time.Time {
	if x.SentAt != nil {
		return *x.SentAt
	}
	return x.CreatedAt
}

// Receipt is a payment's receipt.
type Receipt struct {
	ID         uuid.UUID
	Number     string
	InvoiceID  *uuid.UUID
	OrderID    *uuid.UUID
	AmountKobo int64
	LeftKobo   int64
	Method     string
	Detail     string
	PaidAt     time.Time
	Voided     bool
	VoidedAt   *time.Time
	VoidReason string
	// MessageID: the card it came on (a linked buyer's).
	MessageID *uuid.UUID
}

// Credit is a credit note.
type Credit struct {
	ID         uuid.UUID
	Number     string
	InvoiceID  uuid.UUID
	AmountKobo int64
	Reason     string
	Method     string
	IssuedAt   time.Time
	MessageID  *uuid.UUID
}

// Part is a payment counted with no receipt (a school's term invoice's,
// or one not yet given its receipt).
type Part struct {
	ID         uuid.UUID
	AmountKobo int64
	At         time.Time
	Undone     bool
}

// Sale is one sale, as the list shows it.
type Sale struct {
	ID         uuid.UUID `json:"id"`
	Kind       string    `json:"kind"`
	References []string  `json:"references"`
	What       string    `json:"what"`
	At         time.Time `json:"at"`
	AmountKobo int64     `json:"amount_kobo"`
	PaidKobo   int64     `json:"paid_kobo"`
	LeftKobo   int64     `json:"left_kobo"`
	State      string    `json:"state"`
	// Receipts is how many receipts stand for it.
	Receipts int `json:"receipts"`

	Order    *Order    `json:"-"`
	Invoice  *Invoice  `json:"-"` // the live one
	Voided   []Invoice `json:"-"` // an order's voided invoices
	Receipt  []Receipt `json:"-"`
	Credits  []Credit  `json:"-"`
	Unissued []Part    `json:"-"`
	search   string
	credited int64
}

// Totals are the four figures over a party's sales: sold, paid (with its
// receipts), still owed (and by how many sales), their credit (and its
// credit notes). Cancelled sales count in none.
type Totals struct {
	Sales       int   `json:"sales"`
	SoldKobo    int64 `json:"sold_kobo"`
	PaidKobo    int64 `json:"paid_kobo"`
	Receipts    int   `json:"receipts"`
	OwedKobo    int64 `json:"owed_kobo"`
	OwedSales   int   `json:"owed_sales"`
	CreditKobo  int64 `json:"credit_kobo"`
	CreditNotes int   `json:"credit_notes"`
}

// Book is a party's sales, newest first, with their totals.
type Book struct {
	Sales  []Sale
	Totals Totals
	Since  *time.Time
}

// Party is whom a seller's sales are with.
type Party struct {
	// Subjects find the customer's orders (subject_id) and invoices
	// (customer_id) by their phone (or a customer's own subject).
	Subjects []string
	// Customers are more invoice customer ids ("key:…", "key:link:<buyer>").
	Customers []string
	// Persons find orders made in the app (person_id).
	Persons []uuid.UUID
	// Link finds a linked buyer's orders (link_orders.link_id).
	Link *uuid.UUID
	// PhoneSince: orders and invoices found by Subjects from before it are
	// left out (a person's own view: their phone verified then, the
	// earlier rule of taskiem_person_order_ids).
	PhoneSince *time.Time
	// SentOnly: invoices once sent only (a person sees what was sent them).
	SentOnly bool
	// Summary: the totals only (the chat's menu): the orders' and
	// invoices' lines are not read, nor payments with no receipt.
	Summary bool
}

func (p Party) customers() []string {
	out := slices.Clone(p.Subjects)
	for _, c := range p.Customers {
		if !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return out
}

// CountedOrder is an order that counts as a sale: SQL over o (a
// storefront_orders row).
const CountedOrder = `o.kind NOT IN ('enquiry', 'callback', 'quote')
	AND (o.status IN ('paid', 'accepted', 'dispatched', 'on_the_way', 'arrived', 'completed', 'no_show')
	  OR o.status = 'received' AND (o.paid_kobo > 0 OR o.paid_at IS NOT NULL)
	  OR o.status IN ('changed', 'price_changed') AND o.decided_at IS NOT NULL
	  OR o.status IN ('cancelled', 'refund_due', 'refunded') AND (o.paid_kobo > 0 OR o.paid_at IS NOT NULL
	     OR EXISTS (SELECT 1 FROM storefront_order_steps st WHERE st.tenant_id = o.tenant_id AND st.order_id = o.id
	                 AND st.status IN ('accepted', 'paid', 'dispatched', 'on_the_way', 'arrived', 'completed', 'ready', 'delivered'))))`

// neverPaidNow leaves out the invoice of a linked order to be paid now
// (business links, "Paying for an order now") until it is paid, and for
// good when it never was: nothing was sold and nothing is owed. Over i.
const neverPaidNow = `NOT (i.status = 'awaiting_payment' OR i.status = 'void' AND i.pay_by IS NOT NULL
		      AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments np WHERE np.tenant_id = i.tenant_id AND np.invoice_id = i.id))`

// neverPaidNowOrder is the same of the buyer's purchase order. Over p.
const neverPaidNowOrder = `(p.pay = 'now' AND p.pay_paid_at IS NULL AND COALESCE(p.seller_status, '') IN ('awaiting_payment', 'cancelled'))`

// Seller reads a seller's sales with a party.
func Seller(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, p Party) (Book, error) {
	subjects, persons := p.Subjects, p.Persons
	if subjects == nil {
		subjects = []string{}
	}
	if persons == nil {
		persons = []uuid.UUID{}
	}
	basketCol, linesCol := "o.basket", "i.lines"
	if p.Summary {
		basketCol, linesCol = "NULL::jsonb", "NULL::jsonb"
	}
	rows, err := tx.Query(ctx, `SELECT o.id, o.reference, o.kind, o.status, `+basketCol+`, o.total_kobo + o.extra_kobo, o.paid_kobo, COALESCE(o.delivery_kobo, 0),
			COALESCE(o.service_name, ''), o.created_at, COALESCE(o.changed_at, o.updated_at), lo.link_id, lo.invoice_id
		FROM storefront_orders o LEFT JOIN link_orders lo ON lo.order_id = o.id AND lo.tenant_id = o.tenant_id
		WHERE o.tenant_id = $1
		  AND (o.subject_id = ANY ($2) AND ($3::timestamptz IS NULL OR o.created_at >= $3) OR o.person_id = ANY ($4) OR $5::uuid IS NOT NULL AND lo.link_id = $5)
		  AND `+CountedOrder+`
		ORDER BY o.created_at DESC LIMIT `+strconv.Itoa(most), tenant, subjects, p.PhoneSince, persons, p.Link)
	if err != nil {
		return Book{}, err
	}
	orders, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*Order, error) {
		o := &Order{}
		var basket []byte
		if err := r.Scan(&o.ID, &o.Reference, &o.Kind, &o.Status, &basket, &o.TotalKobo, &o.PaidKobo, &o.DeliveryKobo, &o.Service, &o.CreatedAt, &o.UpdatedAt,
			&o.Link, &o.LinkInvoice); err != nil {
			return nil, err
		}
		o.Lines = basketLines(basket)
		o.Cancelled = o.Status == "cancelled" || o.Status == "refund_due" || o.Status == "refunded"
		return o, nil
	})
	if err != nil {
		return Book{}, err
	}
	orderIDs := make([]uuid.UUID, 0, len(orders))
	linkInvoices := []uuid.UUID{}
	for _, o := range orders {
		orderIDs = append(orderIDs, o.ID)
		if o.LinkInvoice != nil {
			linkInvoices = append(linkInvoices, *o.LinkInvoice)
		}
	}
	customers := p.customers()
	// An order's invoice not sent yet is read too (the seller's side
	// only), as the order's; any other draft is no sale.
	rows, err = tx.Query(ctx, `SELECT i.id, i.number, i.status, i.kind, `+linesCol+`, i.total_kobo, i.paid_kobo, COALESCE(to_char(i.due_on, 'YYYY-MM-DD'), ''), COALESCE(to_char(i.due_time, 'HH24:MI'), ''), COALESCE(i.note, ''),
			COALESCE(i.sent_at, i.recorded_at), i.created_at, i.voided_at, i.order_id,
			COALESCE((SELECT -sum((l->>'quantity')::bigint * (l->>'unit_kobo')::bigint) FROM jsonb_array_elements(i.lines) l
			  WHERE l->>'kind' = 'discount' AND l->>'description' LIKE 'Paid already on order %'), 0)::bigint
		FROM customer_invoices i
		WHERE i.tenant_id = $1 AND `+neverPaidNow+`
		  AND (i.status <> 'draft' OR NOT $5 AND i.order_id = ANY ($3) AND i.voided_at IS NULL) AND (NOT $5 OR i.sent_at IS NOT NULL)
		  AND (i.customer_id = ANY ($2) AND ($6::timestamptz IS NULL OR NOT (i.customer_id = ANY ($7)) OR COALESCE(i.sent_at, i.created_at) >= $6)
		       OR i.order_id = ANY ($3) OR i.id = ANY ($4))
		ORDER BY i.created_at DESC LIMIT `+strconv.Itoa(most), tenant, customers, orderIDs, linkInvoices, p.SentOnly, p.PhoneSince, subjectsOr(p.Subjects))
	if err != nil {
		return Book{}, err
	}
	invoices, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*Invoice, error) {
		x := &Invoice{}
		var lines []byte
		if err := r.Scan(&x.ID, &x.Number, &x.Status, &x.Kind, &lines, &x.TotalKobo, &x.PaidKobo, &x.DueOn, &x.DueTime, &x.Note, &x.SentAt, &x.CreatedAt, &x.VoidedAt, &x.OrderID,
			&x.PaidBefore); err != nil {
			return nil, err
		}
		x.Lines = invoiceLines(lines)
		x.Source = x.ID
		x.Draft = x.Status == "draft"
		return x, nil
	})
	if err != nil {
		return Book{}, err
	}
	// The receipts and credit notes of them all, and the payments with none.
	invoiceIDs := make([]uuid.UUID, 0, len(invoices))
	for _, x := range invoices {
		invoiceIDs = append(invoiceIDs, x.ID)
	}
	rcts, err := sellerReceipts(ctx, tx, tenant, invoiceIDs, orderIDs)
	if err != nil {
		return Book{}, err
	}
	credits, err := sellerCredits(ctx, tx, tenant, invoiceIDs)
	if err != nil {
		return Book{}, err
	}
	var parts map[uuid.UUID][]Part
	if !p.Summary {
		if parts, err = unissued(ctx, tx, tenant, invoiceIDs, orderIDs); err != nil {
			return Book{}, err
		}
	}
	b := assemble(orders, invoices, rcts, credits, parts)
	// Their credit, in one read: what is left of the money kept as theirs.
	// Found by their phone (a person's own view), only money that came
	// since their phone was theirs: a number used before by someone else
	// never shows that person's credit.
	if len(customers) > 0 {
		var n int64
		if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(GREATEST(COALESCE(taskiem_money_entry_left(c.entry_id), 0), 0)), 0)::bigint FROM money_entry_customers c
			WHERE c.tenant_id = $1 AND c.customer_id = ANY ($2)
			  AND ($3::timestamptz IS NULL OR NOT (c.customer_id = ANY ($4))
			       OR EXISTS (SELECT 1 FROM money_entries e WHERE e.id = c.entry_id AND COALESCE(e.occurred_at, e.recorded_at) >= $3))`,
			tenant, customers, p.PhoneSince, subjectsOr(p.Subjects)).Scan(&n); err != nil {
			return Book{}, err
		}
		b.Totals.CreditKobo += n
	}
	return b, nil
}

func subjectsOr(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// assemble groups orders and invoices into sales, newest first.
func assemble(orders []*Order, invoices []*Invoice, rcts []Receipt, credits []Credit, parts map[uuid.UUID][]Part) Book {
	byOrder := map[uuid.UUID]*Sale{}
	var out []Sale
	taken := map[uuid.UUID]bool{}
	sales := make([]*Sale, 0, len(orders)+len(invoices))
	for _, o := range orders {
		s := &Sale{ID: o.ID, Kind: KindOrder, Order: o, At: o.CreatedAt}
		// Its invoice: made from it, the live one; a linked order's.
		for _, x := range invoices {
			if x.OrderID != nil && *x.OrderID == o.ID || o.LinkInvoice != nil && *o.LinkInvoice == x.ID {
				taken[x.ID] = true
				if x.VoidedAt == nil && s.Invoice == nil {
					s.Invoice = x
				} else {
					s.Voided = append(s.Voided, *x)
				}
			}
		}
		byOrder[o.ID] = s
		sales = append(sales, s)
	}
	for _, x := range invoices {
		if taken[x.ID] {
			continue
		}
		sales = append(sales, &Sale{ID: x.ID, Kind: KindInvoice, Invoice: x, At: x.At()})
	}
	saleOfInvoice := map[uuid.UUID]*Sale{}
	for _, s := range sales {
		if s.Invoice != nil {
			saleOfInvoice[s.Invoice.ID] = s
		}
		for _, v := range s.Voided {
			saleOfInvoice[v.ID] = s
		}
	}
	for _, r := range rcts {
		var s *Sale
		if r.InvoiceID != nil {
			s = saleOfInvoice[*r.InvoiceID]
		}
		if s == nil && r.OrderID != nil {
			s = byOrder[*r.OrderID]
		}
		if s != nil {
			s.Receipt = append(s.Receipt, r)
		}
	}
	for _, c := range credits {
		if s := saleOfInvoice[c.InvoiceID]; s != nil {
			s.Credits = append(s.Credits, c)
		}
	}
	for id, ps := range parts {
		s := saleOfInvoice[id]
		if s == nil {
			s = byOrder[id]
		}
		if s != nil {
			s.Unissued = append(s.Unissued, ps...)
		}
	}
	var b Book
	for _, s := range sales {
		s.figure()
		out = append(out, *s)
	}
	slices.SortStableFunc(out, func(a, b Sale) int {
		if c := b.At.Compare(a.At); c != 0 {
			return c
		}
		return strings.Compare(b.ID.String(), a.ID.String())
	})
	b.Sales = out
	b.Totals = totalsOf(out)
	if len(out) > 0 {
		since := out[len(out)-1].At
		b.Since = &since
	}
	return b
}

// figure works out a sale's amount, what was paid and is left, its state,
// references, words and search text.
func (s *Sale) figure() {
	o, x := s.Order, s.Invoice
	switch {
	case x != nil && !x.Draft:
		// An order invoiced after part of it was paid: its invoice takes
		// that part off (a line "Paid already"), so the sale is both: the
		// invoice and what was paid before it. Money that reached the order
		// after it was invoiced counts as paid, once, and never makes the
		// sale more than it is.
		s.AmountKobo = x.TotalKobo
		s.PaidKobo = x.PaidKobo
		if o != nil {
			s.AmountKobo += min(max(x.PaidBefore, 0), o.PaidKobo)
			s.PaidKobo += o.PaidKobo
		}
	case o != nil:
		s.AmountKobo, s.PaidKobo = o.TotalKobo, o.PaidKobo
	}
	s.LeftKobo = max(s.AmountKobo-s.PaidKobo, 0)
	cancelled := o != nil && o.Cancelled || o == nil && x != nil && x.VoidedAt != nil
	switch {
	case cancelled:
		s.State = Cancelled
		s.LeftKobo = 0
	case s.LeftKobo == 0:
		s.State = Paid
	case s.PaidKobo > 0:
		s.State = PartPaid
	default:
		s.State = ToPay
	}
	words := []string{}
	if o != nil {
		s.References = append(s.References, o.Reference)
		words = append(words, o.Reference)
	}
	if x != nil {
		s.References = append(s.References, x.Number)
		words = append(words, x.Number)
	}
	for _, v := range s.Voided {
		words = append(words, v.Number)
	}
	for _, r := range s.Receipt {
		if !r.Voided {
			s.Receipts++
		}
		words = append(words, r.Number)
	}
	for _, c := range s.Credits {
		words = append(words, c.Number)
		s.credited += c.AmountKobo
	}
	switch {
	case o != nil:
		s.What = whatOf(o.Lines, o.Service, o.DeliveryKobo > 0)
		for _, l := range o.Lines {
			words = append(words, l.Text)
		}
	case x != nil:
		s.What = whatOf(x.Lines, "", false)
		if s.What == "" {
			s.What = x.Note
		}
	}
	if x != nil {
		for _, l := range x.Lines {
			words = append(words, l.Text)
		}
	}
	if s.What == "" && len(s.References) > 0 {
		s.What = s.References[0]
	}
	s.search = strings.ToLower(strings.Join(words, "\n"))
}

// whatOf is what a sale was: its lines, short.
func whatOf(lines []Line, service string, delivery bool) string {
	if service != "" {
		return service
	}
	var parts []string
	n := 0
	for _, l := range lines {
		if strings.EqualFold(l.Text, "delivery") {
			continue
		}
		n++
		if len(parts) < 2 {
			parts = append(parts, l.Text)
		}
	}
	w := strings.Join(parts, ", ")
	if n > 2 {
		w += fmt.Sprintf(" and %d more", n-2)
	}
	if delivery && w != "" {
		w += " · delivery"
	}
	return w
}

func totalsOf(sales []Sale) Totals {
	var t Totals
	for _, s := range sales {
		t.CreditNotes += len(s.Credits)
		if s.State == Cancelled {
			continue
		}
		t.Sales++
		t.SoldKobo += s.AmountKobo
		t.PaidKobo += s.PaidKobo
		t.Receipts += s.Receipts
		t.OwedKobo += s.LeftKobo
		if s.LeftKobo > 0 {
			t.OwedSales++
		}
	}
	return t
}

// basketLines are an order's basket as lines ("2 × Jollof rice").
func basketLines(raw []byte) []Line {
	var basket []struct {
		Name     string `json:"name"`
		Quantity int64  `json:"quantity"`
		LineKobo int64  `json:"line_kobo"`
		Options  []struct {
			Choice string `json:"choice"`
		} `json:"options"`
	}
	_ = json.Unmarshal(raw, &basket)
	out := make([]Line, 0, len(basket))
	for _, b := range basket {
		t := b.Name
		if b.Quantity > 0 {
			t = strconv.FormatInt(b.Quantity, 10) + " × " + b.Name
		}
		var ch []string
		for _, o := range b.Options {
			if o.Choice != "" {
				ch = append(ch, o.Choice)
			}
		}
		if len(ch) > 0 {
			t += " (" + strings.Join(ch, ", ") + ")"
		}
		out = append(out, Line{Text: t, AmountKobo: b.LineKobo})
	}
	return out
}

// invoiceLines are an invoice's (or a bill's) lines ("Rice, 50kg × 5").
func invoiceLines(raw []byte) []Line {
	var lines []struct {
		Description string `json:"description"`
		Quantity    int64  `json:"quantity"`
		UnitKobo    int64  `json:"unit_kobo"`
	}
	_ = json.Unmarshal(raw, &lines)
	out := make([]Line, 0, len(lines))
	for _, l := range lines {
		t := l.Description
		if l.Quantity > 1 {
			t = fmt.Sprintf("%s × %d", t, l.Quantity)
		}
		out = append(out, Line{Text: t, AmountKobo: l.Quantity * l.UnitKobo})
	}
	return out
}

func sellerReceipts(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, invoices, orders []uuid.UUID) ([]Receipt, error) {
	rows, err := tx.Query(ctx, `SELECT id, number, invoice_id, order_id, amount_kobo, left_kobo, method, method_detail, paid_at, voided_at, COALESCE(void_reason, '')
		FROM customer_receipts WHERE tenant_id = $1 AND (invoice_id = ANY ($2) OR order_id = ANY ($3)) ORDER BY paid_at, number`, tenant, invoices, orders)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Receipt, error) {
		var x Receipt
		err := r.Scan(&x.ID, &x.Number, &x.InvoiceID, &x.OrderID, &x.AmountKobo, &x.LeftKobo, &x.Method, &x.Detail, &x.PaidAt, &x.VoidedAt, &x.VoidReason)
		x.Voided = x.VoidedAt != nil
		return x, err
	})
}

func sellerCredits(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, invoices []uuid.UUID) ([]Credit, error) {
	rows, err := tx.Query(ctx, `SELECT id, number, invoice_id, amount_kobo, reason, method, issued_at FROM customer_credit_notes
		WHERE tenant_id = $1 AND invoice_id = ANY ($2) ORDER BY issued_at, number`, tenant, invoices)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Credit, error) {
		var c Credit
		return c, r.Scan(&c.ID, &c.Number, &c.InvoiceID, &c.AmountKobo, &c.Reason, &c.Method, &c.IssuedAt)
	})
}

// unissued are the payments counted towards the invoices and orders with
// no receipt, by invoice or order.
func unissued(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, invoices, orders []uuid.UUID) (map[uuid.UUID][]Part, error) {
	rows, err := tx.Query(ctx, `SELECT p.invoice_id, p.id, p.amount_kobo, p.created_at, EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id)
		FROM customer_invoice_payments p WHERE p.tenant_id = $1 AND p.invoice_id = ANY ($2) AND p.undoes IS NULL
		  AND NOT EXISTS (SELECT 1 FROM customer_receipts r WHERE r.tenant_id = p.tenant_id AND r.part_id = p.id)
		UNION ALL
		SELECT p.order_id, p.id, p.amount_kobo, p.created_at, EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id)
		FROM storefront_order_payments p WHERE p.tenant_id = $1 AND p.order_id = ANY ($3) AND p.undoes IS NULL
		  AND NOT EXISTS (SELECT 1 FROM customer_receipts r WHERE r.tenant_id = p.tenant_id AND r.part_id = p.id)
		ORDER BY 4`, tenant, invoices, orders)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[uuid.UUID][]Part{}
	for rows.Next() {
		var of uuid.UUID
		var p Part
		if err := rows.Scan(&of, &p.ID, &p.AmountKobo, &p.At, &p.Undone); err != nil {
			return nil, err
		}
		out[of] = append(out[of], p)
	}
	return out, rows.Err()
}

// Buyer reads a linked buyer's purchases from the link's seller, from its
// own rows only: its purchase orders the seller accepted, its bills, and
// the receipt and credit note cards in the link's chat.
func Buyer(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID) (Book, error) {
	rows, err := tx.Query(ctx, `SELECT p.id, p.reference, p.status, COALESCE(p.seller_status, ''), p.total_kobo, p.created_at, p.updated_at,
			p.sent_at, p.confirmed_at, p.delivered_at, p.received_at, p.cancelled_at, p.invoiced_at
		FROM purchase_orders p WHERE p.tenant_id = $1 AND p.link_id = $2 AND p.status <> 'drafted'
		  AND (p.confirmed_at IS NOT NULL OR p.seller_status IN ('accepted', 'ready', 'dispatched', 'delivered') OR p.status IN ('part_received', 'received'))
		  AND NOT `+neverPaidNowOrder+`
		ORDER BY p.created_at DESC LIMIT `+strconv.Itoa(most), tenant, link)
	if err != nil {
		return Book{}, err
	}
	orders, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*Order, error) {
		o := &Order{Kind: "purchase", Times: map[string]time.Time{}}
		var seller string
		var sent, confirmed, delivered, received, cancelled, invoiced *time.Time
		if err := r.Scan(&o.ID, &o.Reference, &o.Status, &seller, &o.TotalKobo, &o.CreatedAt, &o.UpdatedAt, &sent, &confirmed, &delivered, &received, &cancelled, &invoiced); err != nil {
			return nil, err
		}
		for k, v := range map[string]*time.Time{"sent": sent, "accepted": confirmed, "delivered": delivered, "received": received, "cancelled": cancelled, "invoiced": invoiced} {
			if v != nil {
				o.Times[k] = *v
			}
		}
		o.Cancelled = o.Status == "cancelled" || seller == "cancelled"
		if seller != "" {
			o.Status = seller
		}
		o.Link = &link
		return o, nil
	})
	if err != nil {
		return Book{}, err
	}
	ids := make([]uuid.UUID, 0, len(orders))
	for _, o := range orders {
		ids = append(ids, o.ID)
	}
	if len(ids) > 0 {
		lrows, err := tx.Query(ctx, `SELECT purchase_order_id, name, COALESCE(unit, ''), quantity, cost_kobo FROM purchase_lines
			WHERE tenant_id = $1 AND purchase_order_id = ANY ($2) ORDER BY purchase_order_id, position`, tenant, ids)
		if err != nil {
			return Book{}, err
		}
		byID := map[uuid.UUID]*Order{}
		for _, o := range orders {
			byID[o.ID] = o
		}
		for lrows.Next() {
			var id uuid.UUID
			var name, unit string
			var q, cost int64
			if err := lrows.Scan(&id, &name, &unit, &q, &cost); err != nil {
				lrows.Close()
				return Book{}, err
			}
			if unit != "" {
				name += " (" + unit + ")"
			}
			if o := byID[id]; o != nil {
				o.Lines = append(o.Lines, Line{Text: strconv.FormatInt(q, 10) + " × " + name, AmountKobo: q * cost})
			}
		}
		lrows.Close()
		if err := lrows.Err(); err != nil {
			return Book{}, err
		}
	}
	rows, err = tx.Query(ctx, `SELECT id, source_id, reference, status, lines, amount_kobo, paid_kobo, COALESCE(to_char(due_on, 'YYYY-MM-DD'), ''), COALESCE(to_char(due_time, 'HH24:MI'), ''), created_at, voided, purchase_id
		FROM bills WHERE tenant_id = $1 AND link_id = $2
		  AND NOT EXISTS (SELECT 1 FROM purchase_orders p WHERE p.tenant_id = $1 AND p.id = bills.purchase_id AND `+neverPaidNowOrder+`)
		ORDER BY created_at DESC LIMIT `+strconv.Itoa(most), tenant, link)
	if err != nil {
		return Book{}, err
	}
	bills, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*Invoice, error) {
		x := &Invoice{Kind: "bill"}
		var lines []byte
		var voided bool
		if err := r.Scan(&x.ID, &x.Source, &x.Number, &x.Status, &lines, &x.TotalKobo, &x.PaidKobo, &x.DueOn, &x.DueTime, &x.CreatedAt, &voided, &x.OrderID); err != nil {
			return nil, err
		}
		if voided || x.Status == "void" {
			at := x.CreatedAt
			x.VoidedAt = &at
		}
		x.Lines = invoiceLines(lines)
		return x, nil
	})
	if err != nil {
		return Book{}, err
	}
	// The seller's receipts and credit notes, as their cards came.
	rcts, credits, err := buyerCards(ctx, tx, tenant, link)
	if err != nil {
		return Book{}, err
	}
	// The receipts name the seller's invoice (the bill's source): read
	// them as the bill's.
	source := map[uuid.UUID]uuid.UUID{}
	for _, x := range bills {
		source[x.Source] = x.ID
	}
	var mine []Receipt
	for _, r := range rcts {
		if r.InvoiceID == nil {
			continue
		}
		if b, ok := source[*r.InvoiceID]; ok {
			id := b
			r.InvoiceID = &id
			mine = append(mine, r)
		}
	}
	var myCredits []Credit
	used := int64(0)
	for _, c := range credits {
		if b, ok := source[c.InvoiceID]; ok {
			c.InvoiceID = b
			myCredits = append(myCredits, c)
		}
	}
	for _, r := range mine {
		if r.Method == "credit" && !r.Voided {
			used += r.AmountKobo
		}
	}
	b := assemble(orders, bills, mine, myCredits, nil)
	for _, c := range myCredits {
		b.Totals.CreditKobo += c.AmountKobo
	}
	b.Totals.CreditKobo = max(b.Totals.CreditKobo-used, 0)
	return b, nil
}

// buyerCards are the receipts and credit notes the seller sent into the
// link's chat, on the buyer's side: one each (a voiding's card marks its
// receipt voided).
func buyerCards(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID) ([]Receipt, []Credit, error) {
	rows, err := tx.Query(ctx, `SELECT id, card, created_at FROM link_messages WHERE tenant_id = $1 AND link_id = $2 AND kind = 'card'
		AND card->>'doc' IN ('receipt', 'credit') ORDER BY created_at, id`, tenant, link)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var rcts []Receipt
	var credits []Credit
	at := map[string]int{}
	seenCredit := map[string]bool{}
	for rows.Next() {
		var id uuid.UUID
		var raw []byte
		var when time.Time
		if err := rows.Scan(&id, &raw, &when); err != nil {
			return nil, nil, err
		}
		var c struct {
			Doc     string `json:"doc"`
			Event   string `json:"event"`
			Receipt *struct {
				ID            string     `json:"id"`
				Number        string     `json:"number"`
				InvoiceID     string     `json:"invoice_id"`
				AmountKobo    int64      `json:"amount_kobo"`
				LeftKobo      int64      `json:"left_kobo"`
				Method        string     `json:"method"`
				MethodDetail  string     `json:"method_detail"`
				PaidAt        time.Time  `json:"paid_at"`
				Voided        bool       `json:"voided"`
				VoidedAt      *time.Time `json:"voided_at"`
				VoidReason    string     `json:"void_reason"`
				InvoiceNumber string     `json:"invoice_number"`
			} `json:"receipt"`
			Credit *struct {
				ID         string    `json:"id"`
				Number     string    `json:"number"`
				InvoiceID  string    `json:"invoice_id"`
				AmountKobo int64     `json:"amount_kobo"`
				Reason     string    `json:"reason"`
				Method     string    `json:"method"`
				IssuedAt   time.Time `json:"issued_at"`
			} `json:"credit"`
		}
		if err := json.Unmarshal(raw, &c); err != nil {
			continue
		}
		switch {
		case c.Doc == "receipt" && c.Receipt != nil:
			rid, err := uuid.Parse(c.Receipt.ID)
			if err != nil {
				continue
			}
			if i, ok := at[c.Receipt.ID]; ok {
				if c.Event == "voided" || c.Receipt.Voided {
					rcts[i].Voided = true
					w := when
					rcts[i].VoidedAt = &w
					rcts[i].VoidReason = c.Receipt.VoidReason
				}
				continue
			}
			r := Receipt{ID: rid, Number: c.Receipt.Number, AmountKobo: c.Receipt.AmountKobo, LeftKobo: c.Receipt.LeftKobo, Method: c.Receipt.Method,
				Detail: c.Receipt.MethodDetail, PaidAt: c.Receipt.PaidAt, Voided: c.Event == "voided" || c.Receipt.Voided, VoidReason: c.Receipt.VoidReason}
			if r.Voided {
				w := when
				r.VoidedAt = &w
			}
			if inv, err := uuid.Parse(c.Receipt.InvoiceID); err == nil {
				r.InvoiceID = &inv
			}
			msg := id
			r.MessageID = &msg
			at[c.Receipt.ID] = len(rcts)
			rcts = append(rcts, r)
		case c.Doc == "credit" && c.Credit != nil && !seenCredit[c.Credit.ID]:
			cid, err1 := uuid.Parse(c.Credit.ID)
			inv, err2 := uuid.Parse(c.Credit.InvoiceID)
			if err1 != nil || err2 != nil {
				continue
			}
			seenCredit[c.Credit.ID] = true
			msg := id
			credits = append(credits, Credit{ID: cid, Number: c.Credit.Number, InvoiceID: inv, AmountKobo: c.Credit.AmountKobo, Reason: c.Credit.Reason,
				Method: c.Credit.Method, IssuedAt: c.Credit.IssuedAt, MessageID: &msg})
		}
	}
	return rcts, credits, rows.Err()
}

// --- the list ---

// Filters of the list.
const (
	FilterAll       = "all"
	FilterToPay     = "to_pay"
	FilterPartPaid  = "part_paid"
	FilterPaid      = "paid"
	FilterCancelled = "cancelled"
)

// ErrFilter: not a filter of the list.
var ErrFilter = errors.New("sales: filter is all, to_pay, part_paid, paid or cancelled")

// Find narrows sales to a filter and a search: a reference or number (of
// the order, invoice, a receipt or credit note), an item's words, or an
// amount ("24000", "₦24,000", "24,000.50"): what it came to or what is left.
func Find(sales []Sale, filter, q string) ([]Sale, error) {
	switch filter {
	case "", FilterAll, FilterToPay, FilterPartPaid, FilterPaid, FilterCancelled:
	default:
		return nil, ErrFilter
	}
	out := []Sale{}
	for _, s := range sales {
		if filter != "" && filter != FilterAll && s.State != filter {
			continue
		}
		if !Matches(s.search, s.AmountKobo, s.LeftKobo, s.PaidKobo, q) {
			continue
		}
		out = append(out, s)
	}
	return out, nil
}

// SearchText is what a search finds a sale by: its references, its
// receipts' and credit notes' numbers and its lines, in lower case.
func (s Sale) SearchText() string { return s.search }

// Matches reports whether q finds a sale of this search text and these
// amounts, as Find does: words in its text, or an amount in naira that is
// what it came to, what is left on it or what was paid.
func Matches(search string, amountKobo, leftKobo, paidKobo int64, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" || strings.Contains(search, q) {
		return true
	}
	amount, isAmount := amountOf(q)
	return isAmount && (amountKobo == amount || leftKobo == amount && leftKobo > 0 || paidKobo == amount && amount > 0)
}

// amountOf reads an amount in naira ("₦24,000", "24000.50") as kobo.
func amountOf(q string) (int64, bool) {
	q = strings.NewReplacer("₦", "", ",", "", " ", "", "ngn", "", "n", "").Replace(q)
	if q == "" {
		return 0, false
	}
	whole, frac, _ := strings.Cut(q, ".")
	n, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || n < 0 || len(frac) > 2 {
		return 0, false
	}
	k := int64(0)
	if frac != "" {
		f, err := strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, false
		}
		if len(frac) == 1 {
			f *= 10
		}
		k = f
	}
	return n*100 + k, true
}

// PageSize is how many sales a page of the list holds.
const PageSize = 30

// Page is a page of sales after cursor (from the newest when empty), and
// the cursor of the next page ("" when this is the last).
func Page(sales []Sale, cursor string, limit int) ([]Sale, string, error) {
	if limit <= 0 || limit > 100 {
		limit = PageSize
	}
	start := 0
	if cursor != "" {
		at, id, err := parseCursor(cursor)
		if err != nil {
			return nil, "", err
		}
		start = len(sales)
		for i, s := range sales {
			if s.At.Before(at) || s.At.Equal(at) && s.ID.String() < id.String() {
				start = i
				break
			}
		}
	}
	end := min(start+limit, len(sales))
	page := sales[start:end]
	next := ""
	if end < len(sales) && len(page) > 0 {
		last := page[len(page)-1]
		next = last.At.UTC().Format(time.RFC3339Nano) + "_" + last.ID.String()
	}
	return page, next, nil
}

// ErrCursor: not a cursor of the list.
var ErrCursor = errors.New("sales: cursor is the next of an earlier page")

func parseCursor(c string) (time.Time, uuid.UUID, error) {
	a, b, ok := strings.Cut(c, "_")
	if !ok {
		return time.Time{}, uuid.Nil, ErrCursor
	}
	at, err := time.Parse(time.RFC3339Nano, a)
	if err != nil {
		return time.Time{}, uuid.Nil, ErrCursor
	}
	id, err := uuid.Parse(b)
	if err != nil {
		return time.Time{}, uuid.Nil, ErrCursor
	}
	return at, id, nil
}

// Get is one sale of a book, by its id.
func (b Book) Get(id string) (Sale, bool) {
	u, err := uuid.Parse(id)
	if err != nil {
		return Sale{}, false
	}
	for _, s := range b.Sales {
		if s.ID == u {
			return s, true
		}
	}
	return Sale{}, false
}
