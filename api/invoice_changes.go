package api

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// A sent invoice that is amended or voided: whoever has it is told, so
// nobody pays an amount that changed or an invoice that was cancelled
// (docs/invoices.md). A linked business has a card on the bill in both
// conversations and its people a notice; a customer whose invoice went to
// their app chat reads it there; anybody else hears by SMS, email and
// their chat app, the ways the invoice was sent. The reason stays the
// business's own.

// InvoiceVoided tells an invoice's customer it was cancelled, in the
// background (invoicing.Invoices.Voided). The caller says it was sent, and
// voided now (Invoices.VoidSent).
func (s *Server) InvoiceVoided(ctx context.Context, tenant uuid.UUID, x invoicing.Invoice) {
	s.background(ctx, "invoice voided", func(ctx context.Context) {
		if err := s.tellInvoiceChange(ctx, tenant, x.ID, "inv-void:"+x.ID.String()); err != nil {
			s.Logger.Warn("invoices: telling of an invoice voided", "tenant", tenant, "invoice", x.Number, "err", err)
		}
	})
}

// invoiceAmended tells an invoice's customer of an amendment just made.
func (s *Server) invoiceAmended(ctx context.Context, tenant, amendment, invoice uuid.UUID) {
	s.background(ctx, "invoice amended", func(ctx context.Context) {
		if err := s.tellInvoiceChange(ctx, tenant, invoice, "inv-amend:"+amendment.String()); err != nil {
			s.Logger.Warn("invoices: telling of an invoice amended", "tenant", tenant, "invoice", invoice, "err", err)
		}
	})
}

// tellInvoiceChange tells everybody who has the invoice what it is now;
// ref names the change, told once.
func (s *Server) tellInvoiceChange(ctx context.Context, tenant, invoice uuid.UUID, ref string) error {
	words := ""
	p, err := s.placesOf(ctx, tenant, &invoice, "", func(tx pgx.Tx, p *docPlaces) error {
		if p.invoice == nil || p.invoice.SentAt == nil || p.link != uuid.Nil {
			return nil
		}
		var link string
		var err error
		if p.invoice.Status != "void" {
			if link, err = s.invoiceLinkTx(ctx, tx, tenant, *p.invoice); err != nil {
				return err
			}
		}
		plain := invoiceChangeWords(p.l, *p.invoice, p.business)
		words = plain
		if link != "" {
			words += "\n" + tr(p.l, "invoice.changed.see", "link", link)
		}
		if len(p.threads) > 0 {
			return nil
		}
		subject := "invoice.changed.subject"
		if p.invoice.Status == "void" {
			subject = "invoice.cancelled.subject"
		}
		if _, err := s.Invoices.Deliver(ctx, tx, tenant, *p.invoice, p.business, tr(p.l, subject, "number", p.invoice.Number, "business", p.business), ref, words, plain); err != nil {
			return err
		}
		_, err = s.Invoices.QueueChatRef(ctx, tx, tenant, *p.invoice, outboxReceipt, ref, ref)
		return err
	})
	if err != nil || p.invoice == nil || p.invoice.SentAt == nil {
		return err
	}
	if p.link != uuid.Nil {
		s.tellBillChange(ctx, tenant, p, ref)
		return nil
	}
	for _, t := range p.threads {
		if _, _, err := s.sendCustomer(ctx, tenant, t.String(), customerSend{Text: words, ClientID: ref, SenderID: "system:invoices", Line: lineApp}); err != nil {
			s.Logger.Warn("invoices: a change told in the app", "tenant", tenant, "invoice", p.invoice.Number, "err", err)
		}
	}
	return nil
}

// tellBillChange tells a linked buyer: a card on both sides, and the
// buyer's people who pay bills, with Pay while something is left.
func (s *Server) tellBillChange(ctx context.Context, seller uuid.UUID, p docPlaces, ref string) {
	x := *p.invoice
	event, amount := "amended", x.TotalKobo
	if x.Status == "void" {
		event = "voided"
	}
	pair := uuid.NewSHA1(uuid.NameSpaceURL, []byte("taskiem:invoice-change:"+ref))
	s.postCardsPair(ctx, p.link, pair,
		cardSide{tenant: seller, mine: true, card: links.DocCard{Doc: links.DocInvoice, Event: event, Reference: x.Number, ID: x.Number, AmountKobo: &amount}},
		cardSide{tenant: p.buyer, mine: false, card: links.DocCard{Doc: links.DocBill, Event: event, Reference: x.Number, ID: x.Number, AmountKobo: &amount}})
	var buttons func(lang.Tag) []whatsapp.Button
	if x.Payable() && x.DueKobo > 0 {
		buttons = billPayButtons(x.Number)
	}
	s.tellHoldersSent(ctx, p.buyer, []string{PermInvoiceManage}, "bill-change:"+x.Number, "/bills/"+x.Number, func(l lang.Tag) (string, string) {
		key := "bill." + event
		if event == "amended" && x.DueKobo <= 0 {
			key = "bill.amended_settled"
		}
		return tr(l, "bill."+event+"_title", "from", p.business, "reference", x.Number),
			tr(l, key, "from", whatsapp.SafeText(p.business), "reference", x.Number, "total", invoicing.Naira(x.TotalKobo), "left", invoicing.Naira(x.DueKobo))
	}, buttons, s.keepSent(ctx, p.buyer, p.link, pair))
}

// invoiceChangeWords say to its customer what an invoice is now.
func invoiceChangeWords(l lang.Tag, x invoicing.Invoice, business string) string {
	key := "invoice.changed.left"
	switch {
	case x.Status == "void" && x.PaidKobo > 0:
		key = "invoice.cancelled.part"
	case x.Status == "void":
		key = "invoice.cancelled"
	case x.DueKobo <= 0:
		key = "invoice.changed.settled"
	}
	return tr(l, key, "number", x.Number, "total", invoicing.Naira(x.TotalKobo), "left", invoicing.Naira(x.DueKobo), "paid", invoicing.Naira(x.PaidKobo), "business", business)
}

// invoiceLinkTx is the link an invoice goes out with: a school's its
// family page's, else its own page's.
func (s *Server) invoiceLinkTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x invoicing.Invoice) (string, error) {
	if s.Invoices.FamilyLink != nil {
		if link, err := s.Invoices.FamilyLink(ctx, tx, tenant, x.ID, "invoice"); err != nil || link != "" {
			return link, err
		}
	}
	return s.Invoices.PageLink(ctx, tx, tenant, x)
}

// sendInvoiceChangeItem sends a queued change to a customer's WhatsApp or
// Telegram. Outside WhatsApp's 24 hours it does not go: they were told by
// SMS or email.
func (s *Server) sendInvoiceChangeItem(ctx context.Context, it whatsapp.OutboxItem) error {
	ch, err := s.chatChannelFor(ctx, it.Channel, it.Tenant)
	if err != nil {
		return fmt.Errorf("%w: %w", whatsapp.ErrNothingToSend, err)
	}
	var business, addr, link string
	var x invoicing.Invoice
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, it.Tenant).Scan(&business); err != nil {
			return err
		}
		var err error
		if x, err = s.Invoices.Get(ctx, tx, it.Tenant, it.Invoice.String()); err != nil {
			return err
		}
		if x.Status != "void" {
			if link, err = s.invoiceLinkTx(ctx, tx, it.Tenant, x); err != nil {
				return err
			}
		}
		addr, err = s.Reach.AddressTx(ctx, tx, it.Tenant, reachTarget(it))
		return err
	}); err != nil {
		return fmt.Errorf("%w: %w", whatsapp.ErrNothingToSend, err)
	}
	l := s.chooseLang(ctx, it.Tenant, addr, "").Tag
	m := whatsapp.Message{Tenant: it.Tenant, Text: ch.Prefix(business) + invoiceChangeWords(l, x, business)}
	if link != "" {
		m.Text += "\n" + tr(l, "invoice.changed.see", "link", link)
	}
	_, err = ch.Send(ctx, addr, m)
	return s.customerSendOutcome(ctx, it, addr, err)
}

// invoiceChangeRef says a queued item's reference names a change to an
// invoice, not a receipt.
func invoiceChangeRef(ref string) bool {
	return strings.HasPrefix(ref, "inv-")
}
