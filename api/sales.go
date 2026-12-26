package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/pdf"
	"github.com/israel-duff/taskiem/engine/receipts"
	"github.com/israel-duff/taskiem/engine/sales"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Sales between two parties (docs/spec/invoices-and-money-log.md §6.8):
// every chat's sales list and a sale's page, worked out as they are read
// (engine/sales), for each side of each kind of chat:
//
//   - a business and its customer's thread (WhatsApp and the app):
//     /v1/customer-chats/{id}/sales, "Sales to Vedhub";
//   - a business and a customer with no thread (Telegram), from one of
//     their documents: /v1/customer-sales/{who}/sales, who being
//     order:<reference> or invoice:<id or number>;
//   - two linked businesses: /v1/link-chats/{link}/sales, the seller's
//     "Sales to Vedhub" or the buyer's "Purchases from Kola Supplies" by
//     how this side sees the other (?side=seller|buyer when both);
//   - a person in the app: /v1/me/chats/{id}/sales, "Your orders with
//     Ada's Kitchen", through the customer door (customer.sales, audited).
//
// Each has …/sales (the list: totals, filter, q, cursor), …/sales/{sale}
// (its page: the bar, what happened, actions), …/sales/{sale}/pdf
// (Download all: one PDF, a page a document), …/sales/{sale}/order/pdf and
// …/sales/{sale}/invoices/{invoice}/pdf. Receipts' and credit notes' own
// PDFs are their routes (receipts.go). A linked buyer reads its own rows;
// the seller's papers (its invoice, receipts, credit notes) only through
// the door (taskiem_link_enter, kind link.bill.*), for its own bills.

// saleRel is one side of one relationship, as a request reads it.
type saleRel struct {
	// side: seller, buyer or person.
	side  string
	party string
	// tenant: whose rows the sales are (the business; a person's
	// business; the buyer itself).
	tenant uuid.UUID
	base   string
	where  sales.Where
	paths  sales.Paths
	book   sales.Book
	// chat is where See in chat goes: {kind, id}.
	chat map[string]string
	// link and buyer: a linked buyer's side.
	link uuid.UUID
	// person: a person's side, and their chat.
	person     uuid.UUID
	personChat uuid.UUID
	// manage: may invoice an order and remind (invoice.manage).
	manage bool
	// mask: the business's view masks the customer on papers.
	mask bool
}

func (r *saleRel) title() string {
	switch r.side {
	case "buyer":
		return "Purchases from " + r.party
	case "person":
		return "Your orders with " + r.party
	}
	return "Sales to " + r.party
}

// within runs fn with a relationship read in its transaction.
type saleWithin func(r *http.Request, fn func(tx pgx.Tx, rel *saleRel) error) error

func (s *Server) salesRoutes(r chi.Router) {
	orders, read := s.need(PermOrders), s.need(PermInvoiceRead)
	r.With(orders, read).Get("/customer-chats/{id}/sales", s.customerChatSales)
	r.With(orders, read).Get("/customer-chats/{id}/sales/{sale}", s.customerChatSale)
	r.With(orders, read).Get("/customer-chats/{id}/sales/{sale}/pdf", s.customerChatSalePDF)
	r.With(orders, read).Get("/customer-chats/{id}/sales/{sale}/order/pdf", s.customerChatSaleOrderPDF)
	r.With(orders, read).Get("/customer-chats/{id}/sales/{sale}/invoices/{invoice}/pdf", s.customerChatSaleInvoicePDF)
	r.With(orders, read).Get("/customer-sales/{who}/sales", s.customerDocSales)
	r.With(orders, read).Get("/customer-sales/{who}/sales/{sale}", s.customerDocSale)
	r.With(orders, read).Get("/customer-sales/{who}/sales/{sale}/pdf", s.customerDocSalePDF)
	r.With(orders, read).Get("/customer-sales/{who}/sales/{sale}/order/pdf", s.customerDocSaleOrderPDF)
	r.With(orders, read).Get("/customer-sales/{who}/sales/{sale}/invoices/{invoice}/pdf", s.customerDocSaleInvoicePDF)
	r.With(read).Get("/link-chats/{link}/sales", s.linkSales)
	r.With(read).Get("/link-chats/{link}/sales/{sale}", s.linkSale)
	r.With(read).Get("/link-chats/{link}/sales/{sale}/pdf", s.linkSalePDF)
	r.With(read).Get("/link-chats/{link}/sales/{sale}/order/pdf", s.linkSaleOrderPDF)
	r.With(read).Get("/link-chats/{link}/sales/{sale}/invoices/{invoice}/pdf", s.linkSaleInvoicePDF)
	r.With(s.need(PermInvoiceManage), orders, s.tenantWide, s.inMyPlaces("reference")).Post("/storefront/orders/{reference}/invoice", s.invoiceOrder)
}

// personSaleRoutes are the person's (customerDoorRoutes).
func (s *Server) personSaleRoutes(r chi.Router) {
	r.Get("/me/chats/{id}/sales", s.personSales)
	r.Get("/me/chats/{id}/sales/{sale}", s.personSale)
	r.Get("/me/chats/{id}/sales/{sale}/pdf", s.personSalePDF)
	r.Get("/me/chats/{id}/sales/{sale}/order/pdf", s.personSaleOrderPDF)
	r.Get("/me/chats/{id}/sales/{sale}/invoices/{invoice}/pdf", s.personSaleInvoicePDF)
}

// The routes' handlers, one each, for the routes' walker.
func (s *Server) customerChatSales(w http.ResponseWriter, r *http.Request) {
	s.listSales(w, r, s.withinCustomerChat, s.customerChatFail)
}
func (s *Server) customerChatSale(w http.ResponseWriter, r *http.Request) {
	s.getSalePage(w, r, s.withinCustomerChat, s.customerChatFail)
}
func (s *Server) customerChatSalePDF(w http.ResponseWriter, r *http.Request) {
	s.salePDF(w, r, s.withinCustomerChat, s.customerChatFail, "all")
}
func (s *Server) customerChatSaleOrderPDF(w http.ResponseWriter, r *http.Request) {
	s.salePDF(w, r, s.withinCustomerChat, s.customerChatFail, "order")
}
func (s *Server) customerChatSaleInvoicePDF(w http.ResponseWriter, r *http.Request) {
	s.salePDF(w, r, s.withinCustomerChat, s.customerChatFail, "invoice")
}
func (s *Server) customerDocSales(w http.ResponseWriter, r *http.Request) {
	s.listSales(w, r, s.withinCustomerDoc, s.fail)
}
func (s *Server) customerDocSale(w http.ResponseWriter, r *http.Request) {
	s.getSalePage(w, r, s.withinCustomerDoc, s.fail)
}
func (s *Server) customerDocSalePDF(w http.ResponseWriter, r *http.Request) {
	s.salePDF(w, r, s.withinCustomerDoc, s.fail, "all")
}
func (s *Server) customerDocSaleOrderPDF(w http.ResponseWriter, r *http.Request) {
	s.salePDF(w, r, s.withinCustomerDoc, s.fail, "order")
}
func (s *Server) customerDocSaleInvoicePDF(w http.ResponseWriter, r *http.Request) {
	s.salePDF(w, r, s.withinCustomerDoc, s.fail, "invoice")
}
func (s *Server) linkSales(w http.ResponseWriter, r *http.Request) {
	s.listSales(w, r, s.withinLink, s.linkSalesFail)
}
func (s *Server) linkSale(w http.ResponseWriter, r *http.Request) {
	s.getSalePage(w, r, s.withinLink, s.linkSalesFail)
}
func (s *Server) linkSalePDF(w http.ResponseWriter, r *http.Request) {
	s.salePDF(w, r, s.withinLink, s.linkSalesFail, "all")
}
func (s *Server) linkSaleOrderPDF(w http.ResponseWriter, r *http.Request) {
	s.salePDF(w, r, s.withinLink, s.linkSalesFail, "order")
}
func (s *Server) linkSaleInvoicePDF(w http.ResponseWriter, r *http.Request) {
	s.salePDF(w, r, s.withinLink, s.linkSalesFail, "invoice")
}
func (s *Server) personSales(w http.ResponseWriter, r *http.Request) {
	s.listSales(w, r, s.withinPerson, s.personFail)
}
func (s *Server) personSale(w http.ResponseWriter, r *http.Request) {
	s.getSalePage(w, r, s.withinPerson, s.personFail)
}
func (s *Server) personSalePDF(w http.ResponseWriter, r *http.Request) {
	s.salePDF(w, r, s.withinPerson, s.personFail, "all")
}
func (s *Server) personSaleOrderPDF(w http.ResponseWriter, r *http.Request) {
	s.salePDF(w, r, s.withinPerson, s.personFail, "order")
}
func (s *Server) personSaleInvoicePDF(w http.ResponseWriter, r *http.Request) {
	s.salePDF(w, r, s.withinPerson, s.personFail, "invoice")
}

func (s *Server) linkSalesFail(w http.ResponseWriter, r *http.Request, err error) {
	s.fail(w, r, linkErr(err))
}

// --- the relationships ---

// salesSummary says whether r asks for the list's totals only
// (…/sales?summary=true, the chat's menu): read cheaply (sales.Party's
// Summary), and on the person's side not written to the chain.
func salesSummary(r *http.Request) bool {
	return chi.URLParam(r, "sale") == "" && r.URL.Query().Get("summary") == "true"
}

// withinCustomerChat: a business and its customer's thread (both lines).
func (s *Server) withinCustomerChat(r *http.Request, fn func(tx pgx.Tx, rel *saleRel) error) error {
	p := principalFrom(r.Context())
	ctx := r.Context()
	return s.tx(r, func(tx pgx.Tx) error {
		t, err := s.customerThreadIn(ctx, tx, p.TenantID, chi.URLParam(r, "id"))
		if err != nil {
			return err
		}
		subjects, err := s.ownSubjects(ctx, tx, p.TenantID, t)
		if err != nil {
			return err
		}
		party := sales.Party{Subjects: subjects, Summary: salesSummary(r)}
		if t.app != nil && t.app.view.person != nil {
			party.Persons = []uuid.UUID{*t.app.view.person}
		}
		id := t.view.ID.String()
		rel := &saleRel{side: "seller", party: t.view.Name, tenant: p.TenantID, base: "/v1/customer-chats/" + chi.URLParam(r, "id"),
			where: sales.Where{Customer: t.ids()}, chat: map[string]string{"kind": "customer", "id": id}, manage: p.Can(PermInvoiceManage), mask: true}
		rel.paths = businessPaths()
		if rel.book, err = sales.Seller(ctx, tx, p.TenantID, party); err != nil {
			return err
		}
		return fn(tx, rel)
	})
}

func businessPaths() sales.Paths {
	return sales.Paths{
		Receipt: func(id uuid.UUID) string { return "/v1/receipts/" + id.String() + "/pdf" },
		Credit:  func(id uuid.UUID) string { return "/v1/credit-notes/" + id.String() + "/pdf" },
	}
}

// withinCustomerDoc: a business and a customer with no thread (one on
// Telegram), found by one of their documents: order:<reference> or
// invoice:<id or number>.
func (s *Server) withinCustomerDoc(r *http.Request, fn func(tx pgx.Tx, rel *saleRel) error) error {
	p := principalFrom(r.Context())
	ctx := r.Context()
	// The app's client sends order%3AP-H2K9W1: chi gives the segment as sent.
	who, err := url.PathUnescape(chi.URLParam(r, "who"))
	if err != nil {
		return fmt.Errorf("%w: who is order:<reference> or invoice:<id or number>", errBadRequest)
	}
	kind, ref, ok := strings.Cut(who, ":")
	if !ok || ref == "" {
		return fmt.Errorf("%w: who is order:<reference> or invoice:<id or number>", errBadRequest)
	}
	return s.tx(r, func(tx pgx.Tx) error {
		party := sales.Party{Summary: salesSummary(r)}
		name := ""
		switch kind {
		case "order":
			if s.Orders == nil {
				return pgx.ErrNoRows
			}
			o, err := s.Orders.GetOrder(ctx, tx, p.TenantID, ref)
			if err != nil {
				return pgx.ErrNoRows
			}
			name = o.Customer.Name
			if o.CustomerID() != "" {
				party.Subjects = []string{o.CustomerID()}
			}
			if o.PersonID != nil {
				party.Persons = []uuid.UUID{*o.PersonID}
			}
		case "invoice":
			if s.Invoices == nil {
				return pgx.ErrNoRows
			}
			x, err := s.Invoices.Get(ctx, tx, p.TenantID, ref)
			if err != nil {
				return pgx.ErrNoRows
			}
			name = x.Customer.Name
			if c := x.CustomerID(); c != "" {
				if strings.HasPrefix(c, "key:") {
					party.Customers = []string{c}
				} else {
					party.Subjects = []string{c}
				}
			}
		default:
			return fmt.Errorf("%w: who is order:<reference> or invoice:<id or number>", errBadRequest)
		}
		if len(party.Subjects) == 0 && len(party.Customers) == 0 && len(party.Persons) == 0 {
			return pgx.ErrNoRows
		}
		if name == "" {
			name = "this customer"
		}
		rel := &saleRel{side: "seller", party: name, tenant: p.TenantID, base: "/v1/customer-sales/" + who, manage: p.Can(PermInvoiceManage), mask: true,
			chat: map[string]string{}}
		rel.paths = businessPaths()
		var err error
		if rel.book, err = sales.Seller(ctx, tx, p.TenantID, party); err != nil {
			return err
		}
		return fn(tx, rel)
	})
}

// withinLink: two linked businesses, the seller's side or the buyer's.
func (s *Server) withinLink(r *http.Request, fn func(tx pgx.Tx, rel *saleRel) error) error {
	link, err := linkParam(r)
	if err != nil {
		return err
	}
	p := principalFrom(r.Context())
	ctx := r.Context()
	return s.tx(r, func(tx pgx.Tx) error {
		l, err := links.GetTx(ctx, tx, link)
		if err != nil {
			return err
		}
		side := r.URL.Query().Get("side")
		switch side {
		case "":
			side = "seller"
			if l.Role == "supplier" {
				side = "buyer"
			}
		case "seller", "buyer":
		default:
			return fmt.Errorf("%w: side is seller or buyer", errBadRequest)
		}
		base := "/v1/link-chats/" + link.String()
		rel := &saleRel{side: side, party: l.Name, tenant: p.TenantID, base: base, link: link, chat: map[string]string{"kind": "link", "id": link.String()},
			where: sales.Where{Link: link, Buyer: side == "buyer"}, manage: p.Can(PermInvoiceManage)}
		if side == "buyer" {
			rel.paths = sales.Paths{
				Receipt: func(id uuid.UUID) string { return base + "/receipts/" + id.String() + "/pdf" },
				Credit:  func(id uuid.UUID) string { return base + "/credit-notes/" + id.String() + "/pdf" },
			}
			rel.book, err = sales.Buyer(ctx, tx, p.TenantID, link)
		} else {
			rel.paths = businessPaths()
			rel.book, err = sales.Seller(ctx, tx, p.TenantID, sales.Party{Customers: []string{"key:" + links.KeyPrefix + l.Business.String()}, Link: &link,
				Summary: salesSummary(r)})
		}
		if err != nil {
			return err
		}
		return fn(tx, rel)
	})
}

// withinPerson: a person and a business, through the customer door: the
// person's orders (theirs in the app, or found by their phone now and made
// since it was verified) and the invoices sent to that phone since then;
// a phone not verified finds nothing. Their credit is only what came since
// then too (a number someone else had before never shows theirs). The
// list's summary is not written to the chain; the list, a sale and its
// papers are.
func (s *Server) withinPerson(r *http.Request, fn func(tx pgx.Tx, rel *saleRel) error) error {
	person, err := personOf(r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	chatID := chi.URLParam(r, "id")
	detail := map[string]any{"read": "sales"}
	if sale := chi.URLParam(r, "sale"); sale != "" {
		detail["sale"] = sale
	}
	summary := salesSummary(r)
	if summary {
		detail["summary"] = "true"
	}
	return s.doorOnce(ctx, person, chatID, "customer.sales", detail, func(tx pgx.Tx, c personChat) error {
		party := sales.Party{Persons: []uuid.UUID{person}, SentOnly: true, Summary: summary}
		var number string
		var verified *time.Time
		err := tx.QueryRow(ctx, `SELECT number, verified_at FROM taskiem_customer_link_phone($1, $2)`, c.Business, person).Scan(&number, &verified)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		// Found by their phone only once it is verified, and only since.
		if number != "" && verified != nil {
			subject, err := s.appOwnSubjectTx(ctx, tx, c.Business, &person)
			if err != nil {
				return err
			}
			if subject != "" {
				party.Subjects = []string{subject}
				since := *verified
				party.PhoneSince = &since
			}
		}
		base := "/v1/me/chats/" + c.ID.String()
		rel := &saleRel{side: "person", party: c.Name, tenant: c.Business, base: base, person: person, personChat: c.ID,
			where: sales.Where{Person: person, PersonChat: c.ID}, chat: map[string]string{"kind": "person", "id": c.ID.String()}}
		rel.paths = sales.Paths{
			Receipt: func(id uuid.UUID) string { return base + "/receipts/" + id.String() + "/pdf" },
			Credit:  func(id uuid.UUID) string { return base + "/credit-notes/" + id.String() + "/pdf" },
		}
		if rel.book, err = sales.Seller(ctx, tx, c.Business, party); err != nil {
			return err
		}
		return fn(tx, rel)
	})
}

// --- the list ---

type salesListOut struct {
	Side       string            `json:"side"`
	Title      string            `json:"title"`
	TitleParty string            `json:"title_party"`
	Since      *time.Time        `json:"since,omitempty"`
	Totals     sales.Totals      `json:"totals"`
	Sales      []sales.Sale      `json:"sales"`
	More       bool              `json:"more"`
	Next       string            `json:"next,omitempty"`
	Chat       map[string]string `json:"chat,omitempty"`
}

// listSales is GET …/sales: the totals and a page of the sales, newest
// first (?filter=all|to_pay|part_paid|paid|cancelled, ?q= a reference,
// an item or an amount, ?cursor= the next of the page before, ?limit=;
// ?summary=true: the totals only, for the chat's menu).
func (s *Server) listSales(w http.ResponseWriter, r *http.Request, within saleWithin, fail func(http.ResponseWriter, *http.Request, error)) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	var out salesListOut
	err := within(r, func(tx pgx.Tx, rel *saleRel) error {
		out = salesListOut{Side: rel.side, Title: rel.title(), TitleParty: rel.party, Since: rel.book.Since, Totals: rel.book.Totals, Sales: []sales.Sale{}, Chat: rel.chat}
		if q.Get("summary") == "true" {
			return nil
		}
		found, err := sales.Find(rel.book.Sales, q.Get("filter"), q.Get("q"))
		if err != nil {
			return fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "sales: "))
		}
		page, next, err := sales.Page(found, q.Get("cursor"), limit)
		if err != nil {
			return fmt.Errorf("%w: %s", errBadRequest, strings.TrimPrefix(err.Error(), "sales: "))
		}
		out.Sales, out.Next, out.More = page, next, next != ""
		if out.Sales == nil {
			out.Sales = []sales.Sale{}
		}
		return nil
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// --- a sale ---

type saleActions struct {
	// Pay: the person's or the buyer's way to pay what is left.
	Pay *salePay `json:"pay,omitempty"`
	// Remind: the seller sends the invoice again (POST /v1/invoices/{id}/send,
	// with an Idempotency-Key so a second tap sends nothing more).
	Remind *saleRemind `json:"remind,omitempty"`
	// Send: the seller sends the order's invoice made and not sent yet
	// (POST /v1/invoices/{id}/send, with an Idempotency-Key).
	Send *saleRemind `json:"send,omitempty"`
	// InvoiceOrder: the seller makes the order's invoice
	// (POST /v1/storefront/orders/{reference}/invoice).
	InvoiceOrder *saleInvoiceOrder `json:"invoice_order,omitempty"`
}

type salePay struct {
	AmountKobo     int64  `json:"amount_kobo"`
	InvoiceID      string `json:"invoice_id,omitempty"`
	OrderReference string `json:"order_reference,omitempty"`
	BillID         string `json:"bill_id,omitempty"`
}

type saleRemind struct {
	InvoiceID string `json:"invoice_id"`
	Path      string `json:"path"`
}

type saleInvoiceOrder struct {
	OrderReference string `json:"order_reference"`
	Path           string `json:"path"`
}

type saleOut struct {
	sales.Detail
	Side       string            `json:"side"`
	Title      string            `json:"title"`
	TitleParty string            `json:"title_party"`
	Chat       map[string]string `json:"chat,omitempty"`
	PDFPath    string            `json:"pdf_path"`
	Actions    saleActions       `json:"actions"`
}

// getSalePage is GET …/sales/{sale}: the sale's page.
func (s *Server) getSalePage(w http.ResponseWriter, r *http.Request, within saleWithin, fail func(http.ResponseWriter, *http.Request, error)) {
	var out saleOut
	err := within(r, func(tx pgx.Tx, rel *saleRel) error {
		sale, ok := rel.book.Get(chi.URLParam(r, "sale"))
		if !ok {
			return pgx.ErrNoRows
		}
		path := rel.base + "/sales/" + sale.ID.String()
		paths := rel.paths
		paths.Sale = path
		where := rel.where
		where.Party = rel.party
		d, err := sales.Build(r.Context(), tx, rel.tenant, sale, where, paths)
		if err != nil {
			return err
		}
		out = saleOut{Detail: d, Side: rel.side, Title: saleTitle(rel, sale), TitleParty: rel.party, Chat: rel.chat, PDFPath: path + "/pdf", Actions: actionsOf(rel, sale)}
		return nil
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// saleTitle is the page's title: "Order P-H2K9W1" or "Invoice INV-0007".
func saleTitle(rel *saleRel, s sales.Sale) string {
	switch {
	case s.Order != nil && rel.side == "buyer":
		return "Purchase order " + s.Order.Reference
	case s.Order != nil:
		return "Order " + s.Order.Reference
	case s.Invoice != nil:
		return "Invoice " + s.Invoice.Number
	}
	return ""
}

// actionsOf are the foot's actions: the seller's Remind them (an invoice
// sent with something left), Send (the order's invoice made and not sent
// yet) or Invoice this order (an order with no invoice, of the business's
// own, not a linked business's, with something left); the person's or the
// buyer's Pay.
func actionsOf(rel *saleRel, s sales.Sale) saleActions {
	var a saleActions
	if s.State == sales.Cancelled || s.LeftKobo <= 0 {
		return a
	}
	switch rel.side {
	case "seller":
		if !rel.manage {
			return a
		}
		switch {
		case s.Invoice != nil && s.Invoice.Draft:
			a.Send = &saleRemind{InvoiceID: s.Invoice.ID.String(), Path: "/v1/invoices/" + s.Invoice.ID.String() + "/send"}
		case s.Invoice != nil && s.Invoice.SentAt != nil:
			a.Remind = &saleRemind{InvoiceID: s.Invoice.ID.String(), Path: "/v1/invoices/" + s.Invoice.ID.String() + "/send"}
		}
		if s.Invoice == nil && s.Order != nil && s.Order.Link == nil {
			a.InvoiceOrder = &saleInvoiceOrder{OrderReference: s.Order.Reference, Path: "/v1/storefront/orders/" + s.Order.Reference + "/invoice"}
		}
	case "person":
		a.Pay = &salePay{AmountKobo: s.LeftKobo}
		if s.Invoice != nil {
			a.Pay.InvoiceID = s.Invoice.ID.String()
		} else if s.Order != nil {
			a.Pay.OrderReference = s.Order.Reference
		}
	case "buyer":
		if s.Invoice != nil {
			a.Pay = &salePay{AmountKobo: s.LeftKobo, BillID: s.Invoice.ID.String()}
		}
	}
	return a
}

// --- PDFs ---

// salePDF is GET …/sales/{sale}/pdf (what all: Download all, a page a
// document), …/order/pdf and …/invoices/{invoice}/pdf.
func (s *Server) salePDF(w http.ResponseWriter, r *http.Request, within saleWithin, fail func(http.ResponseWriter, *http.Request, error), what string) {
	var out []byte
	var name string
	err := within(r, func(tx pgx.Tx, rel *saleRel) error {
		sale, ok := rel.book.Get(chi.URLParam(r, "sale"))
		if !ok {
			return pgx.ErrNoRows
		}
		ctx := r.Context()
		d, err := sales.Build(ctx, tx, rel.tenant, sale, sales.Where{Link: rel.where.Link, Buyer: rel.where.Buyer}, rel.paths)
		if err != nil {
			return err
		}
		var invoice *uuid.UUID
		if what == "invoice" {
			id, err := uuid.Parse(chi.URLParam(r, "invoice"))
			if err != nil {
				return pgx.ErrNoRows
			}
			invoice = &id
		}
		out, name, err = s.salePaper(ctx, tx, rel, sale, d, what, invoice)
		return err
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	writePDF(w, name, out)
}

// salePaper draws a sale's documents: all of them, or its order, or one
// of its invoices.
func (s *Server) salePaper(ctx context.Context, tx pgx.Tx, rel *saleRel, sale sales.Sale, d sales.Detail, what string, invoice *uuid.UUID) ([]byte, string, error) {
	ref := ""
	if len(sale.References) > 0 {
		ref = sale.References[0]
	}
	doc, err := pdf.New("Sale " + ref)
	if err != nil {
		return nil, "", err
	}
	pages := 0
	page := func() {
		if pages > 0 {
			doc.NewPage()
		}
		pages++
	}
	now := time.Now()
	var business string
	if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, rel.tenant).Scan(&business); err != nil {
		return nil, "", err
	}
	name := "Sale " + ref
	// The order: the seller's from its record, a buyer's purchase order
	// from its own.
	if (what == "all" || what == "order") && sale.Order != nil {
		paper := sales.OrderPaper{Title: "Order", Business: business, Reference: sale.Order.Reference, Status: sale.Order.Status, At: sale.Order.CreatedAt,
			Lines: sale.Order.Lines, TotalKobo: sale.Order.TotalKobo, PaidKobo: sale.Order.PaidKobo, Now: now}
		for _, st := range d.Steps {
			if st.Kind == "order" {
				paper.Progress = st.Progress
			}
		}
		if rel.side == "buyer" {
			paper.Title, paper.For = "Purchase order", "To "+rel.party
		} else if s.Orders != nil {
			if o, err := s.Orders.GetOrder(ctx, tx, rel.tenant, sale.Order.Reference); err == nil {
				paper.For = o.Customer.Name
				if rel.mask {
					paper.For = maskName(paper.For)
				}
			}
		}
		page()
		sales.DrawOrder(doc, paper)
		name = paper.Title + " " + sale.Order.Reference
	} else if what == "order" {
		return nil, "", pgx.ErrNoRows
	}
	if what == "order" {
		out, err := doc.Bytes()
		return out, name, err
	}
	invoices := slices.Clone(sale.Voided)
	if sale.Invoice != nil {
		invoices = append(invoices, *sale.Invoice)
	}
	if invoice != nil {
		invoices = slices.DeleteFunc(invoices, func(x sales.Invoice) bool { return x.ID != *invoice })
		if len(invoices) == 0 {
			return nil, "", pgx.ErrNoRows
		}
	}
	rcts, credits := sale.Receipt, sale.Credits
	if what == "invoice" {
		rcts, credits = nil, nil
	}
	if rel.side == "buyer" {
		if err := s.buyerPapers(ctx, tx, rel, doc, page, invoices, rcts, credits, now); err != nil {
			return nil, "", err
		}
	} else {
		if err := s.sellerPapers(ctx, tx, rel, doc, page, business, invoices, rcts, credits, now); err != nil {
			return nil, "", err
		}
	}
	if what == "invoice" {
		name = "Invoice " + invoices[0].Number
	}
	if pages == 0 {
		return nil, "", pgx.ErrNoRows
	}
	out, err := doc.Bytes()
	return out, strings.ReplaceAll(name, " ", "-"), err
}

// sellerPapers draws the seller's invoices, receipts and credit notes of
// a sale, in its scope.
func (s *Server) sellerPapers(ctx context.Context, tx pgx.Tx, rel *saleRel, doc *pdf.Doc, page func(), business string, invoices []sales.Invoice,
	rcts []sales.Receipt, credits []sales.Credit, now time.Time) error {
	if s.Invoices == nil && len(invoices) > 0 {
		return pgx.ErrNoRows
	}
	for _, inv := range invoices {
		x, err := s.Invoices.Get(ctx, tx, rel.tenant, inv.ID.String())
		if err != nil {
			return invoiceErr(err)
		}
		if rel.mask {
			maskInvoice(&x)
		}
		page()
		invoicing.Draw(doc, business, x, now)
	}
	return s.receiptPapers(ctx, tx, rel.tenant, doc, page, rcts, credits, now)
}

// receiptPapers draws receipts and credit notes of business tenant, in
// its scope.
func (s *Server) receiptPapers(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, doc *pdf.Doc, page func(), rcts []sales.Receipt, credits []sales.Credit, now time.Time) error {
	for _, x := range rcts {
		rc, err := receipts.Get(ctx, tx, tenant, x.ID.String())
		if errors.Is(err, receipts.ErrNotFound) {
			return pgx.ErrNoRows
		}
		if err != nil {
			return err
		}
		if err := rc.WithLink(ctx, tx, s.Vault, tenant, s.receiptBase()); err != nil {
			return err
		}
		paper, err := s.receiptPaperTx(ctx, tx, tenant, rc.InvoiceID, rc.OrderRef)
		if err != nil {
			return err
		}
		paper.Now = now
		page()
		receipts.Draw(doc, rc, paper)
	}
	for _, x := range credits {
		c, err := receipts.GetCredit(ctx, tx, tenant, x.ID.String())
		if errors.Is(err, receipts.ErrNotFound) {
			return pgx.ErrNoRows
		}
		if err != nil {
			return err
		}
		if err := c.WithLink(ctx, tx, s.Vault, tenant, s.receiptBase()); err != nil {
			return err
		}
		inv := c.InvoiceID
		paper, err := s.receiptPaperTx(ctx, tx, tenant, &inv, "")
		if err != nil {
			return err
		}
		paper.Now = now
		page()
		receipts.DrawCredit(doc, c, paper)
	}
	return nil
}

// buyerPapers draws a linked buyer's bills' papers: the seller's invoice
// each is of, and its receipts and credit notes, read through the door
// (link.bill.sale, audited in both chains) in the seller's scope alone,
// each answered only when it is of one of these bills, made out to this
// buyer.
func (s *Server) buyerPapers(ctx context.Context, tx pgx.Tx, rel *saleRel, doc *pdf.Doc, page func(), bills []sales.Invoice,
	rcts []sales.Receipt, credits []sales.Credit, now time.Time) error {
	if len(bills) == 0 && len(rcts) == 0 && len(credits) == 0 {
		return nil
	}
	if s.Invoices == nil {
		return pgx.ErrNoRows
	}
	// The buyer's own: the invoices its bills of this link mirror.
	sources := map[uuid.UUID]bool{}
	byBill := map[uuid.UUID]uuid.UUID{}
	rows, err := tx.Query(ctx, `SELECT id, source_id FROM bills WHERE tenant_id = $1 AND link_id = $2`, rel.tenant, rel.link)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id, src uuid.UUID
		if err := rows.Scan(&id, &src); err != nil {
			rows.Close()
			return err
		}
		sources[src], byBill[id] = true, src
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	var want []uuid.UUID
	for _, b := range bills {
		src, ok := byBill[b.ID]
		if !ok {
			return pgx.ErrNoRows
		}
		want = append(want, src)
	}
	ids := map[string]any{"bills": len(bills), "receipts": len(rcts), "credits": len(credits)}
	detail, _ := json.Marshal(ids)
	p := principalFrom(ctx)
	actor := links.Actor{Type: "system", ID: "sales"}
	if p != nil {
		actor = links.Actor{Type: p.ActorType(), ID: p.Actor()}
	}
	seller, err := links.EnterTx(ctx, tx, rel.link, "link.bill.sale", detail, actor)
	if err != nil {
		return err
	}
	// From here the scope is the seller's alone.
	var business string
	if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, seller).Scan(&business); err != nil {
		return err
	}
	ours := func(invoice *uuid.UUID) (bool, error) {
		if invoice == nil || !sources[*invoice] {
			return false, nil
		}
		x, err := s.Invoices.Get(ctx, tx, seller, invoice.String())
		if err != nil {
			return false, nil //nolint:nilerr // not the seller's: none
		}
		buyer, ok := links.BuyerOf(x.Customer.Key)
		return ok && buyer == rel.tenant, nil
	}
	for _, src := range want {
		if ok, err := ours(&src); err != nil || !ok {
			return pgx.ErrNoRows
		}
		x, err := s.Invoices.Get(ctx, tx, seller, src.String())
		if err != nil {
			return pgx.ErrNoRows
		}
		page()
		invoicing.Draw(doc, business, x, now)
	}
	var rs []sales.Receipt
	for _, r := range rcts {
		rc, err := receipts.Get(ctx, tx, seller, r.ID.String())
		if err != nil {
			return pgx.ErrNoRows
		}
		if ok, _ := ours(rc.InvoiceID); !ok {
			return pgx.ErrNoRows
		}
		rs = append(rs, r)
	}
	var cs []sales.Credit
	for _, c := range credits {
		cn, err := receipts.GetCredit(ctx, tx, seller, c.ID.String())
		if err != nil {
			return pgx.ErrNoRows
		}
		inv := cn.InvoiceID
		if ok, _ := ours(&inv); !ok {
			return pgx.ErrNoRows
		}
		cs = append(cs, c)
	}
	return s.receiptPapers(ctx, tx, seller, doc, page, rs, cs, now)
}

// --- Invoice this order ---

// invoiceOrder is POST /v1/storefront/orders/{reference}/invoice
// {due_on?, note?, send?}: the order's invoice ("Invoice this order"),
// made of its lines (with its delivery and extras, and what was paid on
// it already taken off), to its customer, named as the order's
// (customer_invoices.order_id), and sent unless send is false. Sending
// it closes the order's own account numbers (closed_by invoiced): the
// order is paid through its invoice from then on. Refused for an order
// that is not the business's sale (an enquiry, a quote, one not yet
// accepted, declined or cancelled), a linked business's (its invoice is
// raised from its chat), one paid in full, and one that has a sent
// invoice not voided already. One made and not sent yet (a send that
// failed, or send false) is sent now and answered, never made twice. A
// send that fails answers the invoice all the same, with sent false and
// why (problem): Send on the sale tries again.
func (s *Server) invoiceOrder(w http.ResponseWriter, r *http.Request) {
	if !s.invoicesOn(w, r) {
		return
	}
	if s.Orders == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	var in struct {
		DueOn   string `json:"due_on"`
		DueTime string `json:"due_time"`
		Note    string `json:"note"`
		Send    *bool  `json:"send"`
	}
	if r.ContentLength != 0 {
		if err := decodeBody(r, &in); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	p := principalFrom(r.Context())
	ctx := r.Context()
	ref := chi.URLParam(r, "reference")
	var x invoicing.Invoice
	made := false
	if err := s.tx(r, func(tx pgx.Tx) error {
		o, err := s.Orders.GetOrder(ctx, tx, p.TenantID, ref)
		if errors.Is(err, storefront.ErrNoOrder) || errors.Is(err, pgx.ErrNoRows) {
			return pgx.ErrNoRows
		}
		if err != nil {
			return err
		}
		// Read again under its row lock: two at once make one invoice.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM storefront_orders WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, p.TenantID, o.ID); err != nil {
			return err
		}
		var counted, linked bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM storefront_orders o WHERE o.tenant_id = $1 AND o.id = $2 AND `+sales.CountedOrder+`),
			EXISTS (SELECT 1 FROM link_orders WHERE tenant_id = $1 AND order_id = $2)`, p.TenantID, o.ID).Scan(&counted, &linked); err != nil {
			return err
		}
		switch {
		case linked:
			return fmt.Errorf("%w: %s is a linked business's order: its invoice is raised from your chat with them", errConflict, o.Reference)
		case !counted:
			return fmt.Errorf("%w: %s is not a sale yet (%s): accept it first", errConflict, o.Reference, strings.ReplaceAll(o.Status, "_", " "))
		case o.Status == "cancelled" || o.Status == "refund_due" || o.Status == "refunded":
			return fmt.Errorf("%w: %s was cancelled", errConflict, o.Reference)
		}
		var live, status string
		var liveID uuid.UUID
		err = tx.QueryRow(ctx, `SELECT id, number, status FROM customer_invoices WHERE tenant_id = $1 AND order_id = $2 AND voided_at IS NULL`, p.TenantID, o.ID).
			Scan(&liveID, &live, &status)
		switch {
		case err == nil && status == "draft":
			// Made and not sent yet: that one is sent now.
			x, err = s.Invoices.Get(ctx, tx, p.TenantID, liveID.String())
			return err
		case err == nil:
			return fmt.Errorf("%w: %s has its invoice already, %s", errConflict, o.Reference, live)
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		if o.BalanceKobo() <= 0 {
			return fmt.Errorf("%w: %s is paid in full: there is nothing to invoice", errConflict, o.Reference)
		}
		if o.Customer.Phone == "" && o.Customer.Email == "" {
			return fmt.Errorf("%w: %s's customer has no phone number or email to send an invoice to", errConflict, o.Reference)
		}
		lines := orderInvoiceLines(o)
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM customer_invoices WHERE tenant_id = $1 AND order_id = $2`, p.TenantID, o.ID).Scan(&n); err != nil {
			return err
		}
		name := o.Customer.Name
		if strings.TrimSpace(name) == "" {
			name = "Customer"
		}
		name = clipRunes(name, 120)
		note := strings.TrimSpace(in.Note)
		if note == "" {
			note = "For order " + o.Reference + "."
		}
		x, err = s.Invoices.CreateOnce(ctx, tx, p.TenantID, "order:"+o.ID.String()+":"+strconv.Itoa(n), invoicing.Draft{
			Customer: invoicing.Customer{Name: name, Phone: o.Customer.Phone, Email: o.Customer.Email, Address: o.Customer.Address},
			Lines:    lines, DueOn: in.DueOn, DueTime: in.DueTime, Note: note, Order: &o.ID,
		}, p.Actor())
		if err != nil {
			return invoiceErr(err)
		}
		made = true
		return auditTx(r, tx, "invoice.from_order", x.Number, map[string]any{"order": o.Reference})
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	out := map[string]any{"order_reference": ref, "sent": x.SentAt != nil}
	if in.Send == nil || *in.Send {
		// Made: the send is the order's invoice's own (one key), so a
		// second Invoice this order sends nothing more.
		if _, err := s.Invoices.Send(ctx, p.TenantID, x.ID.String(), p.Actor(), "order-invoice:"+x.ID.String()); err != nil {
			s.warn("sales: sending an order's invoice", "tenant", p.TenantID, "invoice", x.Number, "err", err)
			out["problem"] = "Invoice " + x.Number + " could not be sent just now: send it from the sale."
		} else {
			out["sent"] = true
		}
		_ = s.tx(r, func(tx pgx.Tx) error {
			got, err := s.Invoices.Get(ctx, tx, p.TenantID, x.ID.String())
			if err == nil {
				x = got
			}
			return err
		})
	}
	if made {
		s.diaryChange(ctx, p, "Made invoice "+x.Number+" for order "+ref+", "+naira(x.TotalKobo))
	} else if out["sent"] == true {
		s.diaryChange(ctx, p, "Sent invoice "+x.Number+" for order "+ref)
	}
	maskInvoice(&x)
	out["invoice"] = x
	status := http.StatusOK
	if made {
		status = http.StatusCreated
	}
	writeJSON(w, status, out)
}

// orderInvoiceLines are an order's lines as an invoice's: its basket, its
// delivery and extras, and what was paid on it already taken off.
func orderInvoiceLines(o storefront.Order) []invoicing.Line {
	var lines []invoicing.Line
	var sum int64
	for _, b := range o.Basket {
		if b.LineKobo <= 0 {
			continue
		}
		desc := b.Name
		var ch []string
		for _, op := range b.Options {
			if op.Choice != "" {
				ch = append(ch, op.Choice)
			}
		}
		if len(ch) > 0 {
			desc += " (" + strings.Join(ch, ", ") + ")"
		}
		// The buyer's note goes on the invoice's line too (shopping plan P7).
		if b.Note != "" {
			desc += " (note: " + b.Note + ")"
		}
		desc = clipRunes(desc, 200)
		q := int64(b.Quantity)
		if q >= 1 && b.LineKobo%q == 0 {
			lines = append(lines, invoicing.Line{Description: desc, Quantity: q, UnitKobo: b.LineKobo / q})
		} else {
			if q > 1 {
				desc = strconv.FormatInt(q, 10) + " × " + desc
			}
			lines = append(lines, invoicing.Line{Description: desc, Quantity: 1, UnitKobo: b.LineKobo})
		}
		sum += b.LineKobo
	}
	if rest := o.DueKobo() - sum; rest > 0 {
		desc := "Delivery and extras"
		if rest == o.DeliveryKobo {
			desc = "Delivery"
		}
		lines = append(lines, invoicing.Line{Description: desc, Quantity: 1, UnitKobo: rest})
	} else if rest < 0 {
		lines = append(lines, invoicing.Line{Description: "Discount", Quantity: 1, UnitKobo: rest, Kind: invoicing.LineDiscount, Reason: "As on order " + o.Reference})
	}
	if o.PaidKobo > 0 {
		lines = append(lines, invoicing.Line{Description: "Paid already on order " + o.Reference, Quantity: 1, UnitKobo: -o.PaidKobo,
			Kind: invoicing.LineDiscount, Reason: "Paid on the order before this invoice"})
	}
	return lines
}
