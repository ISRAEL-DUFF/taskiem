package sales

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/receipts"
)

// A sale's page: the bar (ordered, invoiced, paid) and what happened, each
// step with its time, words, document and the message it came in.

// Doc is a step's document: its type (order, purchase, invoice, bill,
// receipt, credit), id and number, and where its PDF is.
type Doc struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Number  string `json:"number"`
	PDFPath string `json:"pdf_path,omitempty"`
	Voided  bool   `json:"voided,omitempty"`
	// Label is what its box calls it, from the side reading it ("Purchase
	// order", "Their invoice", "Their receipt"): the box's first row is
	// Label and Number.
	Label string `json:"label,omitempty"`
}

// Row is one figure of a step's document ("Total ₦1,400").
type Row struct {
	Label      string `json:"label"`
	AmountKobo int64  `json:"amount_kobo"`
}

// Progress is a status an order took, and when.
type Progress struct {
	Status string    `json:"status"`
	At     time.Time `json:"at"`
}

// Step is one step of what happened.
type Step struct {
	// Kind: order, invoice, payment, credit or cancel.
	Kind  string    `json:"kind"`
	At    time.Time `json:"at"`
	Title string    `json:"title"`
	Words string    `json:"words,omitempty"`
	// MessageID is the message the step's card (or words) came in, in
	// this chat, when known: See in chat opens the chat there
	// (?around=<id>).
	MessageID  *uuid.UUID `json:"message_id,omitempty"`
	Doc        *Doc       `json:"doc,omitempty"`
	Lines      []Line     `json:"lines,omitempty"`
	Rows       []Row      `json:"rows,omitempty"`
	Progress   []Progress `json:"progress,omitempty"`
	AmountKobo *int64     `json:"amount_kobo,omitempty"`
	// LeftKobo is a payment's still to pay after it.
	LeftKobo *int64 `json:"left_kobo,omitempty"`
	Method   string `json:"method,omitempty"`
	// State, on an invoice step: not_sent, an order's invoice made and not
	// sent yet (the seller's Send sends it).
	State string `json:"state,omitempty"`
}

// Detail is a sale's page.
type Detail struct {
	Sale
	// The bar: Ordered (an order), Invoiced (an invoice standing), Paid
	// none, part or full.
	Ordered  bool   `json:"ordered"`
	Invoiced bool   `json:"invoiced"`
	PaidBar  string `json:"paid"`
	Steps    []Step `json:"steps"`
	// OrderStatus and InvoiceStatus: as each stands now.
	OrderStatus   string `json:"order_status,omitempty"`
	InvoiceStatus string `json:"invoice_status,omitempty"`
}

// Where is the chat a sale's steps came in, from the side reading it.
type Where struct {
	// Customer: the business's customer thread (its conversations).
	Customer []uuid.UUID
	// Person and PersonChat: a person's own copy of their conversation.
	Person     uuid.UUID
	PersonChat uuid.UUID
	// Link: a linked business's chat; Buyer when the side reading is the
	// buyer's.
	Link  uuid.UUID
	Buyer bool
	// Party is who the side reading deals with (the customer, the
	// supplier, the business): with it the steps are titled from the
	// reader's view ("You ordered", "Dangote billed you", "You paid
	// ₦8,000"); without it (the public orders page) by their documents
	// ("Order P-H2K9W1", "Invoice INV-0007").
	Party string
}

// words titles a sale's steps for the side reading it (docs/spec, "A
// sale's page": the timeline's words).
type words struct {
	w Where
}

// buying: the side reading bought (a linked buyer, or a person).
func (v words) buying() bool { return v.w.Buyer || v.w.PersonChat != uuid.Nil }

// voiced: titled from the reader's view.
func (v words) voiced() bool { return v.w.Party != "" }

func (v words) order(ref string) string {
	switch {
	case !v.voiced() && v.w.Buyer:
		return "Purchase order " + ref
	case !v.voiced():
		return "Order " + ref
	case v.buying():
		return "You ordered"
	}
	return v.w.Party + " ordered"
}

func (v words) invoice(number string, draft bool) string {
	switch {
	case !v.voiced():
		return "Invoice " + number
	case v.w.Buyer:
		return v.w.Party + " billed you"
	case v.buying():
		return v.w.Party + " invoiced you"
	case draft:
		return "Invoice for " + v.w.Party
	}
	return "You invoiced " + v.w.Party
}

func (v words) invoiceVoided(number string) string {
	switch {
	case !v.voiced():
		return "Invoice " + number + " voided"
	case v.w.Buyer:
		return v.w.Party + " voided their bill"
	case v.buying():
		return v.w.Party + " voided their invoice"
	}
	return "You voided the invoice"
}

func (v words) paid(number string, kobo int64) string {
	switch {
	case !v.voiced() && number == "":
		return "Paid"
	case !v.voiced():
		return "Paid · receipt " + number
	case v.buying():
		return "You paid " + receipts.Naira(kobo)
	}
	return v.w.Party + " paid " + receipts.Naira(kobo)
}

func (v words) receiptVoided(number string) string {
	switch {
	case !v.voiced():
		return "Receipt " + number + " voided"
	case v.buying():
		return v.w.Party + " voided their receipt"
	}
	return "You voided the receipt"
}

func (v words) credit(number string, kobo int64) string {
	switch {
	case !v.voiced():
		return "Credit note " + number
	case v.buying():
		return v.w.Party + " credited you " + receipts.Naira(kobo)
	}
	return "You credited " + v.w.Party + " " + receipts.Naira(kobo)
}

// label is what a document's box calls it: the buyer's side reads the
// seller's papers as theirs.
func (v words) label(docType string) string {
	switch docType {
	case "order":
		return "Order"
	case "purchase":
		return "Purchase order"
	case "invoice":
		return "Invoice"
	case "bill":
		return "Their invoice"
	case "receipt":
		if v.w.Buyer {
			return "Their receipt"
		}
		return "Receipt"
	case "credit":
		if v.w.Buyer {
			return "Their credit note"
		}
		return "Credit note"
	}
	return ""
}

// Paths are where a sale's documents' PDFs are, for the side reading it.
type Paths struct {
	// Sale is the sale's own path (…/sales/{sale}): its order's PDF is
	// Sale+"/order/pdf", an invoice's Sale+"/invoices/{id}/pdf".
	Sale    string
	Receipt func(id uuid.UUID) string
	Credit  func(id uuid.UUID) string
}

// Build builds a sale's page.
func Build(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, s Sale, w Where, p Paths) (Detail, error) {
	v := words{w}
	d := Detail{Sale: s, Ordered: s.Order != nil, Invoiced: s.Invoice != nil && !s.Invoice.Draft, PaidBar: "none", Steps: []Step{}}
	switch {
	case s.State == Paid:
		d.PaidBar = "full"
	case s.PaidKobo > 0:
		d.PaidBar = "part"
	}
	if s.Order != nil {
		d.OrderStatus = s.Order.Status
	}
	if s.Invoice != nil {
		d.InvoiceStatus = s.Invoice.Status
	}
	if o := s.Order; o != nil {
		st := Step{Kind: "order", At: o.CreatedAt, Title: v.order(o.Reference), Lines: o.Lines}
		docType := "order"
		if w.Buyer {
			docType = "purchase"
		}
		amount := o.TotalKobo
		st.AmountKobo = &amount
		st.Rows = []Row{{Label: "Total", AmountKobo: o.TotalKobo}}
		st.Doc = &Doc{Type: docType, ID: o.ID.String(), Number: o.Reference, PDFPath: p.Sale + "/order/pdf", Label: v.label(docType)}
		prog, msg, err := progressOf(ctx, tx, tenant, *o, w)
		if err != nil {
			return d, err
		}
		st.Progress, st.MessageID = prog, msg
		d.Steps = append(d.Steps, st)
		if o.Cancelled {
			at := o.UpdatedAt
			for _, pr := range prog {
				if pr.Status == "cancelled" || pr.Status == "refunded" || pr.Status == "refund_due" {
					at = pr.At
				}
			}
			words := "The order was cancelled"
			if o.Status == "refunded" {
				words = "The order was cancelled and its money given back"
			}
			d.Steps = append(d.Steps, Step{Kind: "cancel", At: at, Title: "Cancelled", Words: words})
		}
	}
	invoices := slices.Clone(s.Voided)
	if s.Invoice != nil {
		invoices = append(invoices, *s.Invoice)
	}
	for _, x := range invoices {
		st := Step{Kind: "invoice", At: x.At(), Title: v.invoice(x.Number, x.Draft)}
		amount := x.TotalKobo
		st.AmountKobo = &amount
		st.Lines = x.Lines
		st.Rows = []Row{{Label: "Total", AmountKobo: x.TotalKobo}}
		if x.PaidKobo > 0 {
			st.Rows = append(st.Rows, Row{Label: "Paid", AmountKobo: x.PaidKobo}, Row{Label: "Due", AmountKobo: max(x.TotalKobo-x.PaidKobo, 0)})
		}
		switch {
		case x.Draft:
			st.Words, st.State = "Not sent yet", "not_sent"
		case x.SentAt == nil:
			st.Words = "Recorded as owed"
		case w.Buyer:
			st.Words = "Sent to you"
		default:
			st.Words = "Sent"
		}
		if x.DueOn != "" {
			st.Words += " · due " + invoicing.DueWords(x.DueOn, x.DueTime, "2 Jan 2006")
		}
		docType := "invoice"
		if w.Buyer {
			docType = "bill"
		}
		st.Doc = &Doc{Type: docType, ID: x.ID.String(), Number: x.Number, PDFPath: p.Sale + "/invoices/" + x.ID.String() + "/pdf", Voided: x.VoidedAt != nil, Label: v.label(docType)}
		msg, err := messageOf(ctx, tx, tenant, w, docType, x.ID.String(), x.Number)
		if err != nil {
			return d, err
		}
		st.MessageID = msg
		d.Steps = append(d.Steps, st)
		if x.VoidedAt != nil {
			d.Steps = append(d.Steps, Step{Kind: "cancel", At: *x.VoidedAt, Title: v.invoiceVoided(x.Number), Words: "It is no longer to be paid"})
		}
	}
	for _, r := range s.Receipt {
		amount, left := r.AmountKobo, r.LeftKobo
		st := Step{Kind: "payment", At: r.PaidAt, Title: v.paid(r.Number, r.AmountKobo), AmountKobo: &amount, LeftKobo: &left, Method: r.Method,
			Words: receipts.Naira(r.AmountKobo) + " · " + receipts.MethodWords(r.Method, r.Detail),
			Rows:  []Row{{Label: "Still to pay after", AmountKobo: r.LeftKobo}},
			Doc:   &Doc{Type: "receipt", ID: r.ID.String(), Number: r.Number, Voided: r.Voided, Label: v.label("receipt")}}
		if v.voiced() && !r.Voided {
			// The title says the figure: the words say how.
			st.Words = receipts.MethodWords(r.Method, r.Detail)
		}
		if p.Receipt != nil {
			st.Doc.PDFPath = p.Receipt(r.ID)
		}
		if r.Voided {
			st.Title = v.receiptVoided(r.Number)
			st.Words += " · voided"
			if r.VoidReason != "" {
				st.Words += ": " + r.VoidReason
			}
		}
		st.MessageID = r.MessageID
		if st.MessageID == nil {
			msg, err := messageOf(ctx, tx, tenant, w, "receipt", r.ID.String(), r.Number)
			if err != nil {
				return d, err
			}
			st.MessageID = msg
		}
		d.Steps = append(d.Steps, st)
	}
	for _, pt := range s.Unissued {
		amount := pt.AmountKobo
		st := Step{Kind: "payment", At: pt.At, Title: v.paid("", pt.AmountKobo), AmountKobo: &amount, Words: receipts.Naira(pt.AmountKobo) + " counted"}
		if pt.Undone {
			st.Title, st.Words = "Payment undone", receipts.Naira(pt.AmountKobo)+" was counted, then undone"
		}
		d.Steps = append(d.Steps, st)
	}
	for _, c := range s.Credits {
		amount := c.AmountKobo
		st := Step{Kind: "credit", At: c.IssuedAt, Title: v.credit(c.Number, c.AmountKobo), AmountKobo: &amount, Method: c.Method,
			Words: receipts.ReasonWords(c.Reason) + "; kept as credit.",
			Rows:  []Row{{Label: "Credit", AmountKobo: c.AmountKobo}},
			Doc:   &Doc{Type: "credit", ID: c.ID.String(), Number: c.Number, Label: v.label("credit")}}
		if p.Credit != nil {
			st.Doc.PDFPath = p.Credit(c.ID)
		}
		st.MessageID = c.MessageID
		if st.MessageID == nil {
			msg, err := messageOf(ctx, tx, tenant, w, "credit", c.ID.String(), c.Number)
			if err != nil {
				return d, err
			}
			st.MessageID = msg
		}
		d.Steps = append(d.Steps, st)
	}
	order := map[string]int{"order": 0, "invoice": 1, "payment": 2, "credit": 3, "cancel": 4}
	slices.SortStableFunc(d.Steps, func(a, b Step) int {
		if c := a.At.Compare(b.At); c != 0 {
			return c
		}
		return order[a.Kind] - order[b.Kind]
	})
	return d, nil
}

// progressOf is the statuses an order took and the message its card
// first came in. The seller's from its steps (storefront_order_steps); a
// buyer's from its purchase order's cards in the link's chat, else what
// its row keeps.
func progressOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, o Order, w Where) ([]Progress, *uuid.UUID, error) {
	var out []Progress
	if w.Buyer {
		rows, err := tx.Query(ctx, `SELECT id, COALESCE(card->>'event', ''), created_at FROM link_messages WHERE tenant_id = $1 AND link_id = $2 AND kind = 'card'
			AND card->>'doc' = 'purchase' AND card->>'id' = $3 ORDER BY created_at, id`, tenant, w.Link, o.ID.String())
		if err != nil {
			return nil, nil, err
		}
		defer rows.Close()
		var first *uuid.UUID
		for rows.Next() {
			var id uuid.UUID
			var ev string
			var at time.Time
			if err := rows.Scan(&id, &ev, &at); err != nil {
				return nil, nil, err
			}
			if first == nil {
				x := id
				first = &x
			}
			if ev != "" && (len(out) == 0 || out[len(out)-1].Status != ev) {
				out = append(out, Progress{Status: ev, At: at})
			}
		}
		if err := rows.Err(); err != nil {
			return nil, nil, err
		}
		if len(out) == 0 {
			for _, k := range []string{"sent", "accepted", "delivered", "received", "cancelled"} {
				if at, ok := o.Times[k]; ok {
					st := k
					if k == "sent" {
						st = "placed"
					}
					out = append(out, Progress{Status: st, At: at})
				}
			}
			slices.SortStableFunc(out, func(a, b Progress) int { return a.At.Compare(b.At) })
		}
		return out, first, nil
	}
	rows, err := tx.Query(ctx, `SELECT status, at FROM storefront_order_steps WHERE tenant_id = $1 AND order_id = $2 ORDER BY at, id`, tenant, o.ID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p Progress
		if err := rows.Scan(&p.Status, &p.At); err != nil {
			return nil, nil, err
		}
		if len(out) == 0 || out[len(out)-1].Status != p.Status {
			out = append(out, p)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	msg, err := messageOf(ctx, tx, tenant, w, "order", o.ID.String(), o.Reference)
	return out, msg, err
}

// messageOf is the message a document's card (or words) first came in, in
// the chat w; nil when it came in none (an invoice sent on WhatsApp is not
// in the thread).
func messageOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, w Where, doc, id, number string) (*uuid.UUID, error) {
	var q string
	var args []any
	switch {
	case w.Link != uuid.Nil:
		args = []any{tenant, w.Link, doc}
		switch doc {
		case "invoice", "bill":
			q = `card->>'reference' = $4`
			args = append(args, number)
		default:
			q = `card->>'id' = $4`
			args = append(args, id)
		}
		q = `SELECT id FROM link_messages WHERE tenant_id = $1 AND link_id = $2 AND kind = 'card' AND card->>'doc' = $3 AND ` + q + ` ORDER BY created_at, id LIMIT 1`
	case w.PersonChat != uuid.Nil:
		args = []any{w.Person, w.PersonChat}
		q = `SELECT id FROM person_messages WHERE person_id = $1 AND conversation_id = $2 AND ` + cardMatch(doc, &args, id, number) + ` ORDER BY created_at, id LIMIT 1`
	case len(w.Customer) > 0:
		args = []any{tenant, w.Customer}
		q = `SELECT id FROM customer_messages WHERE tenant_id = $1 AND conversation_id = ANY ($2) AND ` + cardMatch(doc, &args, id, number) + ` ORDER BY created_at, id LIMIT 1`
	default:
		return nil, nil
	}
	var m uuid.UUID
	err := tx.QueryRow(ctx, q, args...).Scan(&m)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// cardMatch is the condition finding a document's card in a customer's
// (or a person's) chat: an order's card or its words, an invoice's card, a
// receipt's and a credit note's (by the id they were sent under).
func cardMatch(doc string, args *[]any, id, number string) string {
	n := len(*args)
	p := func(v any) string {
		*args = append(*args, v)
		n++
		return "$" + itoa(n)
	}
	switch doc {
	case "order":
		ref := p(number)
		// card IS NOT NULL: the card indexes' predicate (01500).
		return `(card IS NOT NULL AND card->>'reference' = ` + ref + ` AND card->>'type' IN ('order', 'pay') OR client_id = 'order:' || ` + ref + `)`
	case "invoice":
		return `card IS NOT NULL AND card->>'invoice_id' = ` + p(id) + ` AND card->>'type' = 'invoice'`
	case "receipt":
		return `client_id = ` + p("rct:"+id)
	case "credit":
		return `client_id = ` + p("crn:"+id)
	}
	return "false"
}

func itoa(n int) string { return strconv.Itoa(n) }

func lagos() *time.Location {
	if l, err := time.LoadLocation("Africa/Lagos"); err == nil {
		return l
	}
	return time.FixedZone("WAT", 3600)
}
