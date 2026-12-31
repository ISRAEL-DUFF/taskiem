package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/reach"
	"github.com/israel-duff/taskiem/engine/receipts"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/telegram"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Receipts and credit notes in the chats (docs/spec/invoices-and-money-log.md
// §6.7, "Pay in the chat, then a receipt"). The engine writes a receipt
// for every payment of an invoice or order, and a credit note for money
// kept as the customer's credit, in the transaction that counts it
// (engine/receipts); a row not yet told is this file's outbox. Once
// committed, TellReceipts (every few seconds, beside the invoices' other
// loops) sends each into the chats the invoice or order went through, for
// both sides, each step idempotent so a sweep that stops half way is
// finished by the next:
//
//   - a linked business's chat: a receipt (credit) card on both sides,
//     each saying who paid how much and how (DocCard.Receipt, .Credit);
//   - the person's app conversation the invoice card went to (an order's:
//     the person's who made it): a receipt (credit) card, both copies;
//   - WhatsApp or Telegram, where the customer asked the business for
//     updates there (the invoice's reach): "✓ Paid. We received …" with
//     the receipt's link (the taskiem_receipt template outside the window);
//     an order made on WhatsApp: the words in its thread;
//   - SMS and email, for an invoice's customer none of those reach;
//   - the business's own Taskiem chat, to those who handle invoices: one
//     line, "Received ₦1,400 from Vedhub · RCT-2026-0042".
//
// A receipt voided (its payment undone, or its money went back) is told
// in the same places. Cards read live: an invoice or order card says its
// state now, a receipt card whether it still stands (liveCardsTx).

// outboxReceipt is the chat outbox kind of a receipt, its voiding, a change
// to an invoice (invoice_changes.go) or a
// credit note to a customer (reach_reference: rct:, void: or crn: and the id).
const outboxReceipt = "receipt"

// receiptCardView is a receipt as a card carries it, in a person's app
// conversation (customerCard.Receipt) and in a linked business's chat
// (links.DocCard.Receipt).
type receiptCardView = links.ReceiptCard

// creditCardView is a credit note as a card carries it.
type creditCardView = links.CreditCard

func receiptCard(r receipts.Receipt) *receiptCardView {
	v := &receiptCardView{ID: r.ID.String(), Number: r.Number, InvoiceNumber: r.InvoiceNumber, OrderReference: r.OrderRef, AmountKobo: r.AmountKobo,
		TotalKobo: r.TotalKobo, LeftKobo: r.LeftKobo, Method: r.Method, MethodDetail: r.MethodDetail, PaidAt: r.PaidAt, Voided: r.Voided, VoidReason: r.VoidReason, Link: r.Link}
	if r.InvoiceID != nil {
		v.InvoiceID = r.InvoiceID.String()
	}
	return v
}

func creditCard(c receipts.CreditNote) *creditCardView {
	return &creditCardView{ID: c.ID.String(), Number: c.Number, InvoiceID: c.InvoiceID.String(), InvoiceNumber: c.InvoiceNumber, AmountKobo: c.AmountKobo,
		Reason: c.Reason, Method: c.Method, IssuedAt: c.IssuedAt, Link: c.Link}
}

// receiptBase is the host receipts' check pages are on.
func (s *Server) receiptBase() string {
	if s.Invoices == nil {
		return ""
	}
	return s.Invoices.PageBase
}

// --- the sweep ---

// TellReceipts sends the receipts and credit notes not yet told (and the
// voidings) of every business with any; it answers how many it told.
func (s *Server) TellReceipts(ctx context.Context) (int, error) {
	if s.Store == nil || s.Store.Pool == nil {
		return 0, nil
	}
	rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_customer_docs_due(200)`)
	if err != nil {
		return 0, err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, t := range tenants {
		k, err := s.tellReceiptsOf(ctx, t)
		n += k
		if err != nil && ctx.Err() == nil {
			// One business's trouble does not hold the others back.
			errs = append(errs, fmt.Errorf("tenant %s: %w", t, err))
		}
	}
	return n, errors.Join(errs...)
}

// tellReceiptsOf tells one business's untold receipts and credit notes,
// those this server claimed (receipts.Untold: leased, so no other server
// tells them at the same time). One that cannot be told is let go to be
// tried again later, backing off (receipts.MarkTellFailed), and the rest
// are told all the same; after receipts.TellMaxTries it is given up on,
// with an error logged for a person to look at.
func (s *Server) tellReceiptsOf(ctx context.Context, tenant uuid.UUID) (int, error) {
	var rs []receipts.Receipt
	var cs []receipts.CreditNote
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		if rs, err = receipts.Untold(ctx, tx, tenant, 50); err != nil {
			return err
		}
		cs, err = receipts.UntoldCredits(ctx, tx, tenant, 50)
		return err
	}); err != nil {
		return 0, err
	}
	n := 0
	failed := func(kind string, id uuid.UUID, number string, err error, mark func(tx pgx.Tx) (int, error)) {
		if ctx.Err() != nil {
			return
		}
		var tries int
		if merr := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			tries, err = mark(tx)
			return err
		}); merr != nil {
			s.Logger.Warn("receipts: keeping a failed telling", "tenant", tenant, kind, number, "err", merr)
		}
		if tries >= receipts.TellMaxTries {
			s.Logger.Error("receipts: given up telling the chats; a person should look", "tenant", tenant, kind, number, "id", id, "tries", tries, "err", err)
			return
		}
		s.Logger.Warn("receipts: telling the chats failed; tried again later", "tenant", tenant, kind, number, "tries", tries,
			"again_in", receipts.TellBackoff(tries).String(), "err", err)
	}
	for _, r := range rs {
		if ctx.Err() != nil {
			return n, ctx.Err()
		}
		err := s.tellReceipt(ctx, tenant, r, r.Told && r.Voided)
		// Issued and voided before it was ever told: the voiding is all
		// there is to say, and both are told.
		if err == nil && !r.Told && r.Voided {
			err = s.tellReceipt(ctx, tenant, r, true)
		}
		if err == nil {
			err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
				return receipts.MarkTold(ctx, tx, tenant, r.ID, r.Voided)
			})
		}
		if err != nil {
			failed("receipt", r.ID, r.Number, err, func(tx pgx.Tx) (int, error) { return receipts.MarkTellFailed(ctx, tx, tenant, r.ID) })
			continue
		}
		n++
	}
	for _, c := range cs {
		if ctx.Err() != nil {
			return n, ctx.Err()
		}
		err := s.tellCredit(ctx, tenant, c)
		if err == nil {
			err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
				return receipts.MarkCreditTold(ctx, tx, tenant, c.ID)
			})
		}
		if err != nil {
			failed("credit_note", c.ID, c.Number, err, func(tx pgx.Tx) (int, error) { return receipts.MarkCreditTellFailed(ctx, tx, tenant, c.ID) })
			continue
		}
		n++
	}
	return n, nil
}

// docPlaces are where a receipt or credit note is told: what it is for and
// the chats that went through.
type docPlaces struct {
	business string
	l        lang.Tag
	invoice  *invoicing.Invoice
	order    *storefront.Order
	payer    string
	// buyer and link: a linked business the invoice is to.
	buyer, link uuid.UUID
	buyerName   string
	// threads: the app conversations (the business's ids) the invoice's
	// card went to, or the order's person's; waThread: an order's
	// WhatsApp thread, for an order with no app conversation.
	threads  []uuid.UUID
	waThread uuid.UUID
	// members: who handles invoices, for the Taskiem chat's line.
	members []uuid.UUID
}

// what is "invoice INV-0008" or "order P-F8N6E3".
func (p docPlaces) what(l lang.Tag) string {
	if p.invoice != nil {
		return tr(l, "receipt.what.invoice", "number", p.invoice.Number)
	}
	if p.order != nil {
		return tr(l, "receipt.what.order", "reference", p.order.Reference)
	}
	return ""
}

// placesOf reads where a receipt (or credit note) of an invoice or order
// is told; queue, when set, runs in the same transaction (the chat outbox
// and SMS are queued with what it reads).
func (s *Server) placesOf(ctx context.Context, tenant uuid.UUID, invoice *uuid.UUID, orderRef string, queue func(tx pgx.Tx, p *docPlaces) error) (docPlaces, error) {
	p := docPlaces{l: s.chooseLang(ctx, tenant, "", "").Tag}
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&p.business); err != nil {
			return err
		}
		if invoice != nil && s.Invoices != nil {
			x, err := s.Invoices.Get(ctx, tx, tenant, invoice.String())
			if err != nil {
				return err
			}
			p.invoice, p.payer = &x, x.Customer.Name
			if buyer, ok := links.BuyerOf(x.Customer.Key); ok {
				list, _, err := links.ListTx(ctx, tx)
				if err != nil {
					return err
				}
				if i := slices.IndexFunc(list, func(l links.Link) bool { return l.Business == buyer && l.State == links.Active }); i >= 0 {
					p.buyer, p.link, p.buyerName = buyer, list[i].ID, list[i].Name
					if p.buyerName != "" {
						p.payer = p.buyerName
					}
				}
			}
			// The app conversations its card went to.
			rows, err := tx.Query(ctx, `SELECT DISTINCT m.conversation_id FROM customer_messages m JOIN customer_conversations c ON c.tenant_id = m.tenant_id AND c.id = m.conversation_id
				WHERE m.tenant_id = $1 AND c.line = 'app' AND m.kind = 'card' AND m.card->>'type' IN ('invoice', 'claim') AND m.card->>'invoice_id' = $2`, tenant, x.ID.String())
			if err != nil {
				return err
			}
			if p.threads, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil {
				return err
			}
		}
		if orderRef != "" && s.Orders != nil {
			ord, err := s.Orders.GetOrder(ctx, tx, tenant, orderRef)
			if err != nil {
				return err
			}
			p.order = &ord
			if p.payer == "" {
				p.payer = ord.Customer.Name
			}
			if ord.PersonID != nil {
				var thread uuid.UUID
				err := tx.QueryRow(ctx, `SELECT id FROM customer_conversations WHERE tenant_id = $1 AND line = 'app' AND person_id = $2 AND blocked_at IS NULL`,
					tenant, *ord.PersonID).Scan(&thread)
				switch {
				case err == nil:
					p.threads = append(p.threads, thread)
				case !errors.Is(err, pgx.ErrNoRows):
					return err
				}
			}
			if len(p.threads) == 0 && ord.CustomerID() != "" {
				err := tx.QueryRow(ctx, `SELECT id FROM customer_conversations WHERE tenant_id = $1 AND line = 'whatsapp' AND subject_id = $2
					ORDER BY last_message_at DESC LIMIT 1`, tenant, ord.CustomerID()).Scan(&p.waThread)
				if err != nil && !errors.Is(err, pgx.ErrNoRows) {
					return err
				}
			}
		}
		rows, err := tx.Query(ctx, `SELECT DISTINCT user_id FROM memberships WHERE tenant_id = $1`, tenant)
		if err != nil {
			return err
		}
		if p.members, err = pgx.CollectRows(rows, pgx.RowTo[uuid.UUID]); err != nil {
			return err
		}
		if queue != nil {
			return queue(tx, &p)
		}
		return nil
	})
	if p.payer == "" {
		p.payer = tr(p.l, "receipt.a_customer")
	}
	return p, err
}

// methodLine is "Vedhub paid ₦1,400 by transfer" (side seller) or "You
// paid ₦1,400 by transfer" (side buyer).
func methodLine(l lang.Tag, side, payer, method string, amount int64) string {
	switch method {
	case receipts.Transfer, receipts.Wallet, receipts.Cash, receipts.Credit:
	default:
		method = "other"
	}
	if side == "buyer" {
		return tr(l, "receipt.you_paid."+method, "amount", invoicing.Naira(amount))
	}
	return tr(l, "receipt.they_paid."+method, "payer", payer, "amount", invoicing.Naira(amount))
}

// tellReceipt sends a receipt (voiding: its voiding) to every place.
func (s *Server) tellReceipt(ctx context.Context, tenant uuid.UUID, r receipts.Receipt, voiding bool) error {
	ref := "rct:" + r.ID.String()
	if voiding {
		ref = "void:" + r.ID.String()
	}
	queued := false
	p, err := s.placesOf(ctx, tenant, r.InvoiceID, r.OrderRef, func(tx pgx.Tx, p *docPlaces) error {
		if err := r.WithLink(ctx, tx, s.Vault, tenant, s.receiptBase()); err != nil {
			return err
		}
		if p.invoice == nil || s.Invoices == nil || p.link != uuid.Nil {
			return nil
		}
		ch, err := s.Invoices.QueueChatRef(ctx, tx, tenant, *p.invoice, outboxReceipt, ref, ref)
		if err != nil {
			return err
		}
		queued = ch != ""
		if queued || len(p.threads) > 0 {
			return nil
		}
		// Reached by neither the app nor a chat app: SMS and email, with
		// the customer's own orders link (orders_link.go).
		words := receiptWords(p.l, r, p.what(p.l), voiding)
		check := linkLine(p.l, r.Link)
		texts := []string{words + check, words}
		if !voiding {
			texts = s.withOrdersLinkSMS(ctx, tx, tenant, p, words, check)
		}
		_, err = s.Invoices.Deliver(ctx, tx, tenant, *p.invoice, p.business, tr(p.l, "receipt.email_subject", "number", r.Number, "business", p.business), ref, texts...)
		return err
	})
	if err != nil {
		return err
	}
	card := receiptCard(r)
	status := "paid"
	if voiding {
		status = "voided"
	}
	// A linked business's chat: a card on both sides.
	if p.link != uuid.Nil {
		event := "issued"
		if voiding {
			event = "voided"
		}
		amount := r.AmountKobo
		pair := uuid.NewSHA1(uuid.NameSpaceURL, []byte("taskiem:receipt-card:"+r.ID.String()+":"+event))
		seller := links.DocCard{Doc: links.DocReceipt, Event: event, Reference: r.Number, ID: r.ID.String(), AmountKobo: &amount,
			Note: methodLine(p.l, "seller", p.payer, r.Method, r.AmountKobo), Receipt: card}
		buyer := seller
		buyer.Note = methodLine(p.l, "buyer", p.payer, r.Method, r.AmountKobo)
		if voiding {
			// Why it was voided, never that it was paid.
			seller.Note = tr(p.l, "receipt.voided", "number", r.Number, "reason", voidReason(p.l, r.VoidReason))
			buyer.Note = seller.Note
		}
		s.postCardsPair(ctx, p.link, pair, cardSide{tenant: tenant, mine: true, card: seller}, cardSide{tenant: p.buyer, mine: false, card: buyer})
	}
	// The person's app conversation.
	title := tr(p.l, "receipt.app_title", "number", r.Number)
	line := p.what(p.l)
	if voiding {
		line = tr(p.l, "receipt.voided", "number", r.Number, "reason", voidReason(p.l, r.VoidReason))
	}
	for _, t := range p.threads {
		amount := r.AmountKobo
		c := &customerCard{Type: "receipt", Reference: r.Number, Title: title, Line: line, Status: status, TotalKobo: &amount, Receipt: card}
		if r.InvoiceID != nil {
			c.InvoiceID = r.InvoiceID.String()
		}
		if _, _, err := s.sendCustomer(ctx, tenant, t.String(), customerSend{Card: c, ClientID: ref, SenderID: "system:receipts", Line: lineApp}); err != nil {
			s.Logger.Warn("receipts: a card in the app", "tenant", tenant, "receipt", r.Number, "err", err)
		}
	}
	// An order made on WhatsApp: the words in its thread, with the
	// customer's own orders link.
	if p.waThread != uuid.Nil && s.WhatsApp != nil {
		text := receiptWords(p.l, r, p.what(p.l), voiding) + linkLine(p.l, r.Link)
		if !voiding {
			text += ordersLinkLine(p.l, p.business, s.ordersLinkOfThread(ctx, tenant, p.waThread, p.payer))
		}
		if _, _, err := s.sendCustomer(ctx, tenant, p.waThread.String(), customerSend{Text: text, ClientID: ref, SenderID: "system:receipts"}); err != nil {
			s.Logger.Warn("receipts: an order's WhatsApp thread", "tenant", tenant, "receipt", r.Number, "err", err)
		}
	}
	// The business's own Taskiem chat.
	text := tr(p.l, "receipt.business_line", "amount", invoicing.Naira(r.AmountKobo), "payer", p.payer, "number", r.Number)
	if voiding {
		text = tr(p.l, "receipt.voided", "number", r.Number, "reason", voidReason(p.l, r.VoidReason))
	}
	s.receiptLines(ctx, tenant, p.members, ref, text)
	return nil
}

// tellCredit sends a credit note to every place.
func (s *Server) tellCredit(ctx context.Context, tenant uuid.UUID, c receipts.CreditNote) error {
	ref := "crn:" + c.ID.String()
	inv := c.InvoiceID
	p, err := s.placesOf(ctx, tenant, &inv, "", func(tx pgx.Tx, p *docPlaces) error {
		if err := c.WithLink(ctx, tx, s.Vault, tenant, s.receiptBase()); err != nil {
			return err
		}
		if p.invoice == nil || s.Invoices == nil || p.link != uuid.Nil {
			return nil
		}
		ch, err := s.Invoices.QueueChatRef(ctx, tx, tenant, *p.invoice, outboxReceipt, ref, ref)
		if err != nil || ch != "" || len(p.threads) > 0 {
			return err
		}
		words := creditNoteWords(p.l, c, p.what(p.l), p.business)
		_, err = s.Invoices.Deliver(ctx, tx, tenant, *p.invoice, p.business, tr(p.l, "credit.email_subject", "number", c.Number, "business", p.business), ref,
			words+linkLine(p.l, c.Link), words)
		return err
	})
	if err != nil {
		return err
	}
	card := creditCard(c)
	words := creditNoteWords(p.l, c, p.what(p.l), p.business)
	if p.link != uuid.Nil {
		amount := c.AmountKobo
		pair := uuid.NewSHA1(uuid.NameSpaceURL, []byte("taskiem:credit-card:"+c.ID.String()))
		seller := links.DocCard{Doc: links.DocCredit, Event: "issued", Reference: c.Number, ID: c.ID.String(), AmountKobo: &amount,
			Note: tr(p.l, "credit.business_line", "amount", invoicing.Naira(c.AmountKobo), "payer", p.payer, "number", c.Number), Credit: card}
		buyer := seller
		buyer.Note = words
		s.postCardsPair(ctx, p.link, pair, cardSide{tenant: tenant, mine: true, card: seller}, cardSide{tenant: p.buyer, mine: false, card: buyer})
	}
	for _, t := range p.threads {
		amount := c.AmountKobo
		cc := &customerCard{Type: "credit", Reference: c.Number, InvoiceID: c.InvoiceID.String(), Title: tr(p.l, "credit.app_title", "number", c.Number),
			Line: words, Status: "credit", TotalKobo: &amount, Credit: card}
		if _, _, err := s.sendCustomer(ctx, tenant, t.String(), customerSend{Card: cc, ClientID: ref, SenderID: "system:receipts", Line: lineApp}); err != nil {
			s.Logger.Warn("receipts: a credit card in the app", "tenant", tenant, "credit", c.Number, "err", err)
		}
	}
	s.receiptLines(ctx, tenant, p.members, ref, tr(p.l, "credit.business_line", "amount", invoicing.Naira(c.AmountKobo), "payer", p.payer, "number", c.Number))
	return nil
}

// postCardsPair is postCards with the pair's id given: the same card
// posted again is kept once (a sweep that stopped half way).
func (s *Server) postCardsPair(ctx context.Context, link, pair uuid.UUID, sides ...cardSide) {
	for _, c := range sides {
		if c.tenant == uuid.Nil {
			continue
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{c.tenant}, func(tx pgx.Tx) error {
			return links.CardTx(ctx, tx, c.tenant, link, pair, c.mine, c.card)
		}); err != nil {
			s.Logger.Warn("links: a receipt card in the conversation", "tenant", c.tenant, "err", err)
		}
	}
}

// receiptLines writes the Taskiem chat's line to each member who handles
// invoices, once (its id is the receipt's and the member's).
func (s *Server) receiptLines(ctx context.Context, tenant uuid.UUID, members []uuid.UUID, ref, text string) {
	for _, u := range members {
		if p, _ := s.principalOf(ctx, tenant, u); p == nil || !p.Can(PermInvoiceManage) {
			continue
		}
		id := uuid.NewSHA1(uuid.NameSpaceURL, []byte("taskiem:receipt-line:"+tenant.String()+":"+u.String()+":"+ref))
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			env, err := s.sealMemberText(ctx, tx, tenant, u, text)
			if errors.Is(err, pii.ErrErased) {
				return nil
			}
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `INSERT INTO chat_history (id, tenant_id, user_id, channel, inbound, kind, body, buttons, expires_at)
				VALUES ($1, $2, $3, 'web', false, 'customer_receipt', $4, '{}', now() + $5::interval) ON CONFLICT (id) DO NOTHING`,
				id, tenant, u, env, s.chatHistoryTTL().String())
			return err
		}); err != nil {
			s.Logger.Warn("receipts: the Taskiem chat's line", "tenant", tenant, "err", err)
		}
	}
}

// voidReason words why a receipt was voided.
func voidReason(l lang.Tag, reason string) string {
	if reason == "the money went back to the payer" {
		return tr(l, "receipt.reason.reversed")
	}
	return tr(l, "receipt.reason.undone")
}

// receiptWords are a receipt's words in a chat: paid, or what is still to
// pay; voiding, that it was voided.
func receiptWords(l lang.Tag, r receipts.Receipt, what string, voiding bool) string {
	if voiding {
		return tr(l, "receipt.voided", "number", r.Number, "reason", voidReason(l, r.VoidReason))
	}
	at := r.PaidAt.In(lagos()).Format("15:04")
	if r.LeftKobo > 0 {
		return tr(l, "receipt.chat.part", "amount", invoicing.Naira(r.AmountKobo), "what", what, "time", at, "left", invoicing.Naira(r.LeftKobo), "number", r.Number)
	}
	return tr(l, "receipt.chat.paid", "amount", invoicing.Naira(r.AmountKobo), "what", what, "time", at, "number", r.Number)
}

// creditWords are a credit note's words to the customer.
func creditNoteWords(l lang.Tag, c receipts.CreditNote, what, business string) string {
	key := "credit.overpaid"
	switch c.Reason {
	case receipts.PaidTwice:
		key = "credit.paid_twice"
	case receipts.WalletAfterPaid:
		key = "credit.wallet_after_paid"
	}
	return tr(l, key, "amount", invoicing.Naira(c.AmountKobo), "what", what, "business", business, "number", c.Number)
}

// linkLine is the check link on a line of its own ("" when none).
func linkLine(l lang.Tag, link string) string {
	if link == "" {
		return ""
	}
	return "\n" + tr(l, "receipt.chat.view", "link", link)
}

// --- the chat outbox ---

// sendReceiptItem sends a queued receipt, voiding or credit note to a
// customer's WhatsApp or Telegram (outboxReceipt): the words, with the
// receipt's link (a button where the channel has one); outside WhatsApp's
// window a receipt goes as the taskiem_receipt template, a voiding or a
// credit note not at all (they went to the business's own chats).
func (s *Server) sendReceiptItem(ctx context.Context, it whatsapp.OutboxItem) error {
	if s.Invoices == nil || !s.Reach.Ready() || it.Contact == nil || it.Invoice == nil || it.Reference == nil {
		return fmt.Errorf("%w: incomplete", whatsapp.ErrNothingToSend)
	}
	if invoiceChangeRef(*it.Reference) {
		return s.sendInvoiceChangeItem(ctx, it)
	}
	kind, idText, _ := strings.Cut(*it.Reference, ":")
	id, err := uuid.Parse(idText)
	if err != nil {
		return fmt.Errorf("%w: not a receipt", whatsapp.ErrNothingToSend)
	}
	ch, err := s.chatChannelFor(ctx, it.Channel, it.Tenant)
	if err != nil {
		return fmt.Errorf("%w: %w", whatsapp.ErrNothingToSend, err)
	}
	var business, addr, orders string
	var x invoicing.Invoice
	var r receipts.Receipt
	var c receipts.CreditNote
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{it.Tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, it.Tenant).Scan(&business); err != nil {
			return err
		}
		var err error
		if x, err = s.Invoices.Get(ctx, tx, it.Tenant, it.Invoice.String()); err != nil {
			return err
		}
		if kind == "crn" {
			if c, err = receipts.GetCredit(ctx, tx, it.Tenant, id.String()); err != nil {
				return err
			}
			err = c.WithLink(ctx, tx, s.Vault, it.Tenant, s.receiptBase())
		} else {
			if r, err = receipts.Get(ctx, tx, it.Tenant, id.String()); err != nil {
				return err
			}
			err = r.WithLink(ctx, tx, s.Vault, it.Tenant, s.receiptBase())
		}
		if err != nil {
			return err
		}
		if addr, err = s.Reach.AddressTx(ctx, tx, it.Tenant, reachTarget(it)); err != nil || kind == "void" {
			return err
		}
		// The customer's own orders link (orders_link.go), under it.
		orders, err = s.ordersLinkSafeTx(ctx, tx, it.Tenant, func(tx pgx.Tx) (string, error) {
			subject, err := reachSubjectTx(ctx, tx, it.Tenant, *it.Contact)
			if err != nil {
				return "", err
			}
			return s.ordersLinkTx(ctx, tx, it.Tenant, ordersLinkWho{subject: subject, channel: it.Channel, addr: addr, name: x.Customer.Name}, "system:receipts")
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("%w: %w", whatsapp.ErrNothingToSend, err)
	}
	l := s.chooseLang(ctx, it.Tenant, addr, "").Tag
	what := tr(l, "receipt.what.invoice", "number", x.Number)
	m := whatsapp.Message{Tenant: it.Tenant}
	link := ""
	switch kind {
	case "crn":
		m.Text, link = creditNoteWords(l, c, what, business), c.Link
	case "void":
		m.Text, link = receiptWords(l, r, what, true), ""
	default:
		m.Text, link = receiptWords(l, r, what, false), r.Link
		if token := tokenOf(link); token != "" {
			rest := tr(l, "receipt.tpl.paid")
			if r.LeftKobo > 0 {
				rest = tr(l, "receipt.tpl.left", "left", invoicing.Naira(r.LeftKobo))
			}
			tpl := whatsapp.TplReceipt
			m.Template = &tpl
			m.Vars = map[string]string{"tenant": business, "number": r.Number, "amount": invoicing.Naira(r.AmountKobo), "who": orDash(x.Customer.Name), "what": x.Number, "rest": rest, "link": token}
		}
	}
	if link != "" {
		if it.Channel == "telegram" {
			m.Link = &whatsapp.LinkButton{Title: tr(l, "receipt.button.view"), URL: link}
		} else {
			m.Text += linkLine(l, link)
		}
	}
	// Inside the window only: the template's words and buttons are fixed.
	if b := ordersLinkButton(l, business, orders); b != nil && it.Channel == "telegram" {
		m.MoreLinks = append(m.MoreLinks, *b)
	} else {
		m.Text += ordersLinkLine(l, business, orders)
	}
	m.Text = ch.Prefix(business) + m.Text
	_, err = ch.Send(ctx, addr, m)
	return s.customerSendOutcome(ctx, it, addr, err)
}

// reachTarget is the customer's chat a queued item goes to.
func reachTarget(it whatsapp.OutboxItem) reach.Target {
	return reach.Target{Channel: it.Channel, Contact: *it.Contact}
}

// customerSendOutcome is what a send to a customer's chat app came to:
// outside WhatsApp's window, and to a customer who blocked the bot, there
// is nothing to send again.
func (s *Server) customerSendOutcome(ctx context.Context, it whatsapp.OutboxItem, addr string, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, whatsapp.ErrWindowClosed), whatsapp.TemplateUnusable(err):
		return fmt.Errorf("%w: outside WhatsApp's 24-hour window: %w", whatsapp.ErrNothingToSend, err)
	case errors.Is(err, telegram.ErrBlocked):
		if berr := s.Reach.Blocked(ctx, it.Channel, addr); berr != nil {
			return berr
		}
		return fmt.Errorf("%w: %w", whatsapp.ErrNothingToSend, err)
	}
	return fmt.Errorf("to %s: %w", whatsapp.MaskNumber(addr), err)
}

// tokenOf is the token of a check link (…/r/<token>).
func tokenOf(link string) string {
	_, t, ok := strings.Cut(link, "/r/")
	if !ok {
		return ""
	}
	return t
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

// --- live cards ---

// liveCardsTx sets, on the invoice, order, pay, receipt and credit cards
// of a conversation's messages, what each stands at now (a card is a copy
// kept as it was sent), read in the business's scope (tx): an invoice's
// state, what is paid and due on it; an order's state and what is paid; a
// receipt's voiding. person, when set, is the reader of the person's
// copy: the ways they may pay an invoice or order still due follow
// (WaysToPay), which they then ask for (the transfer route, or Pay from
// wallet: PayFromWallet, set by markCardsPayable).
func (s *Server) liveCardsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, cards []*customerCard, person bool) error {
	var invoices []uuid.UUID
	var orders, rcts []string
	for _, c := range cards {
		if c == nil {
			continue
		}
		switch c.Type {
		case "invoice":
			if id, err := uuid.Parse(c.InvoiceID); err == nil && !slices.Contains(invoices, id) {
				invoices = append(invoices, id)
			}
		case "order", "pay":
			if c.Reference != "" && !slices.Contains(orders, c.Reference) {
				orders = append(orders, c.Reference)
			}
		case "receipt":
			if c.Receipt != nil && !slices.Contains(rcts, c.Receipt.ID) {
				rcts = append(rcts, c.Receipt.ID)
			}
		}
	}
	type liveInv struct {
		status      string
		paid, due   int64
		paidAt      *time.Time
		currencyNGN bool
	}
	inv := map[string]liveInv{}
	if len(invoices) > 0 {
		rows, err := tx.Query(ctx, `SELECT id, status, paid_kobo, GREATEST(total_kobo - paid_kobo, 0), paid_at, COALESCE(currency, 'NGN') IN ('', 'NGN')
			FROM customer_invoices WHERE tenant_id = $1 AND id = ANY ($2)`, tenant, invoices)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id uuid.UUID
			var v liveInv
			if err := rows.Scan(&id, &v.status, &v.paid, &v.due, &v.paidAt, &v.currencyNGN); err != nil {
				rows.Close()
				return err
			}
			inv[id.String()] = v
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
	}
	type liveOrd struct {
		status    string
		paid, due int64
		paidAt    *time.Time
		invoice   *orderInvoice
	}
	ord := map[string]liveOrd{}
	if len(orders) > 0 {
		rows, err := tx.Query(ctx, `SELECT o.reference, o.status, COALESCE(o.paid_kobo, 0),
				GREATEST(o.total_kobo + COALESCE(o.extra_kobo, 0) - COALESCE(o.paid_kobo, 0), 0), o.paid_at, x.id, x.number, x.status
			FROM storefront_orders o LEFT JOIN LATERAL (`+invoicedSQL+`) x ON true WHERE o.tenant_id = $1 AND o.reference = ANY ($2)`, tenant, orders)
		if err != nil {
			return err
		}
		for rows.Next() {
			var ref string
			var v liveOrd
			var invID, invNumber, invStatus *string
			if err := rows.Scan(&ref, &v.status, &v.paid, &v.due, &v.paidAt, &invID, &invNumber, &invStatus); err != nil {
				rows.Close()
				return err
			}
			if invID != nil {
				v.invoice = &orderInvoice{ID: *invID, Number: deref(invNumber), Status: deref(invStatus)}
			}
			ord[ref] = v
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
	}
	voided := map[string]*time.Time{}
	if len(rcts) > 0 {
		rows, err := tx.Query(ctx, `SELECT id::text, voided_at FROM customer_receipts WHERE tenant_id = $1 AND id::text = ANY ($2)`, tenant, rcts)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id string
			var at *time.Time
			if err := rows.Scan(&id, &at); err != nil {
				rows.Close()
				return err
			}
			voided[id] = at
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
	}
	var hows map[string]payHow
	if person && len(orders) > 0 {
		var err error
		if hows, err = s.payHowTx(ctx, tx, tenant, orders); err != nil {
			return err
		}
	}
	transfer := person && s.Invoices != nil && s.Invoices.Rails != nil
	// A business whose invoices no rail takes, with its own bank account:
	// its account in place of a one-time number (invoice_bank.go).
	var own *cardBankAccount
	if person && len(invoices) > 0 {
		var err error
		if own, err = s.cardBankAccountTx(ctx, tx, tenant); err != nil {
			return err
		}
	}
	for _, c := range cards {
		if c == nil {
			continue
		}
		switch c.Type {
		case "invoice":
			v, ok := inv[c.InvoiceID]
			if !ok {
				continue
			}
			paid, due := v.paid, v.due
			c.Status, c.PaidKobo, c.DueKobo, c.PaidAt = v.status, &paid, &due, v.paidAt
			if person && due > 0 && (v.status == "sent" || v.status == "part_paid" || v.status == "overdue") {
				c.CanDeclare = true
				c.WaysToPay = []string{}
				switch {
				case own != nil:
					c.WaysToPay, c.BankAccount = append(c.WaysToPay, "bank"), own
				case transfer:
					c.WaysToPay = append(c.WaysToPay, "transfer")
				}
				if v.currencyNGN {
					c.WaysToPay = append(c.WaysToPay, "wallet")
				}
			}
		case "order", "pay":
			v, ok := ord[c.Reference]
			if !ok {
				continue
			}
			paid, due := v.paid, v.due
			c.Status, c.PaidKobo, c.DueKobo, c.PaidAt, c.Invoice = v.status, &paid, &due, v.paidAt, v.invoice
			// Invoiced: paid through its invoice, never on its own.
			if person && v.invoice == nil {
				c.PayHow = hows[c.Reference].how
			}
			if person && due > 0 && v.invoice == nil && hows[c.Reference].pay {
				c.WaysToPay = []string{}
				if transfer {
					c.WaysToPay = append(c.WaysToPay, "transfer")
				}
				c.WaysToPay = append(c.WaysToPay, "wallet")
			}
		case "receipt":
			if c.Receipt == nil {
				continue
			}
			if at, ok := voided[c.Receipt.ID]; ok && at != nil {
				c.Status, c.Receipt.Voided, c.Receipt.VoidedAt = "voided", true, at
			}
		}
	}
	if err := s.liveOrderCardsTx(ctx, tx, tenant, cards, person); err != nil { // order_card.go
		return err
	}
	return liveClaimsTx(ctx, tx, tenant, cards, person)
}

// --- reading: the business ---

func (s *Server) receiptRoutes(r chi.Router) {
	read := s.need(PermInvoiceRead)
	r.With(read).Get("/invoices/{id}/receipts", s.listInvoiceReceipts)
	r.With(read).Get("/receipts/{id}", s.getReceipt)
	r.With(read).Get("/receipts/{id}/pdf", s.getReceiptPDF)
	r.With(read).Get("/credit-notes/{id}", s.getCreditNote)
	r.With(read).Get("/credit-notes/{id}/pdf", s.getCreditNotePDF)
	// The buyer's copy, in a linked business's chat: the seller's paper of
	// a bill of this buyer's, through the link (reading a bill needs
	// invoice.read).
	r.With(read).Get("/link-chats/{link}/receipts/{receipt}/pdf", s.getLinkReceiptPDF)
	r.With(read).Get("/link-chats/{link}/credit-notes/{credit}/pdf", s.getLinkCreditNotePDF)
}

// listInvoiceReceipts is GET /v1/invoices/{id}/receipts: the invoice's
// receipts and credit notes, oldest first.
func (s *Server) listInvoiceReceipts(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out struct {
		Receipts    []*receiptCardView `json:"receipts"`
		CreditNotes []*creditCardView  `json:"credit_notes"`
	}
	out.Receipts, out.CreditNotes = []*receiptCardView{}, []*creditCardView{}
	if err := s.tx(r, func(tx pgx.Tx) error {
		if s.Invoices == nil {
			return pgx.ErrNoRows
		}
		x, err := s.Invoices.Get(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"))
		if err != nil {
			return pgx.ErrNoRows
		}
		rs, err := receipts.OfInvoice(r.Context(), tx, p.TenantID, x.ID)
		if err != nil {
			return err
		}
		for _, rc := range rs {
			if err := rc.WithLink(r.Context(), tx, s.Vault, p.TenantID, s.receiptBase()); err != nil {
				return err
			}
			out.Receipts = append(out.Receipts, receiptCard(rc))
		}
		cs, err := receipts.CreditsOfInvoice(r.Context(), tx, p.TenantID, x.ID)
		if err != nil {
			return err
		}
		for _, c := range cs {
			if err := c.WithLink(r.Context(), tx, s.Vault, p.TenantID, s.receiptBase()); err != nil {
				return err
			}
			out.CreditNotes = append(out.CreditNotes, creditCard(c))
		}
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// getReceipt is GET /v1/receipts/{id}: one receipt, by its id or number.
func (s *Server) getReceipt(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out *receiptCardView
	if err := s.tx(r, func(tx pgx.Tx) error {
		rc, err := receipts.Get(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"))
		if errors.Is(err, receipts.ErrNotFound) {
			return pgx.ErrNoRows
		}
		if err != nil {
			return err
		}
		if err := rc.WithLink(r.Context(), tx, s.Vault, p.TenantID, s.receiptBase()); err != nil {
			return err
		}
		out = receiptCard(rc)
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// getCreditNote is GET /v1/credit-notes/{id}: one credit note, by its id or number.
func (s *Server) getCreditNote(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out *creditCardView
	if err := s.tx(r, func(tx pgx.Tx) error {
		c, err := receipts.GetCredit(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"))
		if errors.Is(err, receipts.ErrNotFound) {
			return pgx.ErrNoRows
		}
		if err != nil {
			return err
		}
		if err := c.WithLink(r.Context(), tx, s.Vault, p.TenantID, s.receiptBase()); err != nil {
			return err
		}
		out = creditCard(c)
		return nil
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// receiptPaperTx is what a receipt's PDF prints beyond its row: the
// business, the customer, the lines of the invoice or order it was for.
func (s *Server) receiptPaperTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, invoice *uuid.UUID, orderRef string) (receipts.Paper, error) {
	p := receipts.Paper{Now: time.Now()}
	if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&p.Business); err != nil {
		return p, err
	}
	if invoice != nil && s.Invoices != nil {
		x, err := s.Invoices.Get(ctx, tx, tenant, invoice.String())
		if err != nil {
			return p, err
		}
		p.From = x.Customer.Name
		if buyer, ok := links.BuyerOf(x.Customer.Key); ok {
			list, _, err := links.ListTx(ctx, tx)
			if err != nil {
				return p, err
			}
			if i := slices.IndexFunc(list, func(l links.Link) bool { return l.Business == buyer }); i >= 0 && list[i].Name != "" {
				p.From = list[i].Name
			}
		}
		for _, l := range x.Lines {
			p.Lines = append(p.Lines, receipts.Line{Description: lineWords(l), AmountKobo: l.AmountKobo()})
		}
		return p, nil
	}
	if orderRef != "" && s.Orders != nil {
		o, err := s.Orders.GetOrder(ctx, tx, tenant, orderRef)
		if err != nil {
			return p, err
		}
		p.From = o.Customer.Name
		for _, b := range o.Basket {
			p.Lines = append(p.Lines, receipts.Line{Description: strconv.Itoa(b.Quantity) + " × " + b.Name, AmountKobo: b.LineKobo})
		}
		if extra := o.DueKobo() - o.TotalKobo; extra > 0 {
			p.Lines = append(p.Lines, receipts.Line{Description: "Delivery and extras", AmountKobo: extra})
		}
	}
	return p, nil
}

// lineWords is an invoice line as a receipt prints it ("2 × Phone case").
func lineWords(l invoicing.Line) string {
	d := l.Description
	if l.PassThroughFor != "" {
		d += " (collected for " + l.PassThroughFor + ")"
	}
	return d
}

// getReceiptPDF is GET /v1/receipts/{id}/pdf.
func (s *Server) getReceiptPDF(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out []byte
	var number string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, number, err = s.receiptPDFTx(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"))
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writePDF(w, number, out)
}

// getCreditNotePDF is GET /v1/credit-notes/{id}/pdf.
func (s *Server) getCreditNotePDF(w http.ResponseWriter, r *http.Request) {
	p := principalFrom(r.Context())
	var out []byte
	var number string
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, number, err = s.creditPDFTx(r.Context(), tx, p.TenantID, chi.URLParam(r, "id"))
		return err
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writePDF(w, number, out)
}

func (s *Server) receiptPDFTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, id string) ([]byte, string, error) {
	rc, err := receipts.Get(ctx, tx, tenant, id)
	if errors.Is(err, receipts.ErrNotFound) {
		return nil, "", pgx.ErrNoRows
	}
	if err != nil {
		return nil, "", err
	}
	if err := rc.WithLink(ctx, tx, s.Vault, tenant, s.receiptBase()); err != nil {
		return nil, "", err
	}
	paper, err := s.receiptPaperTx(ctx, tx, tenant, rc.InvoiceID, rc.OrderRef)
	if err != nil {
		return nil, "", err
	}
	out, err := receipts.PDF(rc, paper)
	return out, rc.Number, err
}

func (s *Server) creditPDFTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, id string) ([]byte, string, error) {
	c, err := receipts.GetCredit(ctx, tx, tenant, id)
	if errors.Is(err, receipts.ErrNotFound) {
		return nil, "", pgx.ErrNoRows
	}
	if err != nil {
		return nil, "", err
	}
	if err := c.WithLink(ctx, tx, s.Vault, tenant, s.receiptBase()); err != nil {
		return nil, "", err
	}
	inv := c.InvoiceID
	paper, err := s.receiptPaperTx(ctx, tx, tenant, &inv, "")
	if err != nil {
		return nil, "", err
	}
	out, err := receipts.CreditPDF(c, paper)
	return out, c.Number, err
}

func writePDF(w http.ResponseWriter, name string, out []byte) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="`+name+`.pdf"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(out)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out) //nolint:gosec // a PDF made here from the business's own record, sent as application/pdf with nosniff
}

// --- reading: the linked buyer ---

// getLinkReceiptPDF is GET /v1/link-chats/{link}/receipts/{receipt}/pdf:
// the PDF of a receipt the linked seller made for a bill of the caller's,
// the same paper as the seller's own.
func (s *Server) getLinkReceiptPDF(w http.ResponseWriter, r *http.Request) {
	s.linkDocPDF(w, r, "receipt", chi.URLParam(r, "receipt"))
}

// getLinkCreditNotePDF is GET /v1/link-chats/{link}/credit-notes/{credit}/pdf.
func (s *Server) getLinkCreditNotePDF(w http.ResponseWriter, r *http.Request) {
	s.linkDocPDF(w, r, "credit", chi.URLParam(r, "credit"))
}

// linkDocPDF reads a receipt's (kind receipt) or credit note's PDF across
// the link. In the buyer's scope it reads only its own bills of that link
// (the invoices they mirror); then it goes through the door
// (taskiem_link_enter, audited in both chains, the seller's Money on),
// and in the seller's scope alone reads the paper by its id, answered only
// when it is of one of those invoices, made out to this buyer. Anything
// else is 404: another buyer's, an order's, a link that is not this one.
func (s *Server) linkDocPDF(w http.ResponseWriter, r *http.Request, kind, id string) {
	link, err := linkParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	doc, err := uuid.Parse(id)
	if err != nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	p := principalFrom(r.Context())
	ctx := r.Context()
	var out []byte
	var number string
	if err := s.tx(r, func(tx pgx.Tx) error {
		if s.Invoices == nil {
			return pgx.ErrNoRows
		}
		// The buyer's side: its own bills of this link.
		rows, err := tx.Query(ctx, `SELECT source_id FROM bills WHERE tenant_id = $1 AND link_id = $2`, p.TenantID, link)
		if err != nil {
			return err
		}
		sources, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		if len(sources) == 0 {
			return pgx.ErrNoRows
		}
		detail, _ := json.Marshal(map[string]any{kind: doc.String()})
		seller, err := links.EnterTx(ctx, tx, link, "link.bill."+kind, detail, links.Actor{Type: p.ActorType(), ID: p.Actor()})
		if err != nil {
			return err
		}
		// From here the scope is the seller's alone.
		var invoice *uuid.UUID
		switch kind {
		case "receipt":
			rc, err := receipts.Get(ctx, tx, seller, doc.String())
			if errors.Is(err, receipts.ErrNotFound) {
				return pgx.ErrNoRows
			}
			if err != nil {
				return err
			}
			invoice = rc.InvoiceID
		default:
			c, err := receipts.GetCredit(ctx, tx, seller, doc.String())
			if errors.Is(err, receipts.ErrNotFound) {
				return pgx.ErrNoRows
			}
			if err != nil {
				return err
			}
			invoice = &c.InvoiceID
		}
		if invoice == nil || !slices.Contains(sources, *invoice) {
			return pgx.ErrNoRows
		}
		x, err := s.Invoices.Get(ctx, tx, seller, invoice.String())
		if err != nil {
			return pgx.ErrNoRows
		}
		if buyer, ok := links.BuyerOf(x.Customer.Key); !ok || buyer != p.TenantID {
			return pgx.ErrNoRows
		}
		if kind == "receipt" {
			out, number, err = s.receiptPDFTx(ctx, tx, seller, doc.String())
		} else {
			out, number, err = s.creditPDFTx(ctx, tx, seller, doc.String())
		}
		return err
	}); err != nil {
		s.fail(w, r, linkErr(err))
		return
	}
	writePDF(w, number, out)
}

// --- reading: the person ---

// personReceiptTx is a receipt of the person's own, from the business of
// chat c: one of an invoice sent to them, or an order of theirs.
func (s *Server) personReceiptTx(ctx context.Context, tx pgx.Tx, c personChat, person uuid.UUID, id string) (receipts.Receipt, error) {
	rc, err := receipts.Get(ctx, tx, c.Business, id)
	if errors.Is(err, receipts.ErrNotFound) {
		return rc, errDoorNone
	}
	if err != nil {
		return rc, err
	}
	if !s.personOwnsDocTx(ctx, tx, c, person, rc.InvoiceID, rc.OrderRef) {
		return receipts.Receipt{}, errDoorNone
	}
	return rc, rc.WithLink(ctx, tx, s.Vault, c.Business, s.receiptBase())
}

// personOwnsDocTx says whether an invoice (or order) is the person's own.
func (s *Server) personOwnsDocTx(ctx context.Context, tx pgx.Tx, c personChat, person uuid.UUID, invoice *uuid.UUID, orderRef string) bool {
	if invoice != nil {
		_, err := s.customerInvoiceTx(ctx, tx, c, person, invoice.String())
		return err == nil
	}
	if orderRef == "" || s.Orders == nil {
		return false
	}
	_, err := s.customerOrderTx(ctx, tx, c, person, orderRef)
	return err == nil
}

func (s *Server) personReceiptRoutes(r chi.Router) {
	r.Get("/me/chats/{id}/receipts/{receipt}", s.getPersonReceipt)
	r.Get("/me/chats/{id}/receipts/{receipt}/pdf", s.getPersonReceiptPDF)
	r.Get("/me/chats/{id}/credit-notes/{credit}", s.getPersonCreditNote)
	r.Get("/me/chats/{id}/credit-notes/{credit}/pdf", s.getPersonCreditNotePDF)
	r.Get("/me/chats/{id}/orders/{ref}/transfer", s.getOrderTransfer)
	r.Post("/me/chats/{id}/orders/{ref}/transfer", s.askOrderTransfer)
}

// getPersonReceipt is GET /v1/me/chats/{id}/receipts/{receipt}.
func (s *Server) getPersonReceipt(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var out *receiptCardView
	err = s.doorOnce(r.Context(), person, chi.URLParam(r, "id"), "customer.pay", map[string]any{"receipt": chi.URLParam(r, "receipt")}, func(tx pgx.Tx, c personChat) error {
		rc, err := s.personReceiptTx(r.Context(), tx, c, person, chi.URLParam(r, "receipt"))
		out = receiptCard(rc)
		return err
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// getPersonReceiptPDF is GET /v1/me/chats/{id}/receipts/{receipt}/pdf.
func (s *Server) getPersonReceiptPDF(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var out []byte
	var number string
	err = s.doorOnce(r.Context(), person, chi.URLParam(r, "id"), "customer.pay", map[string]any{"receipt": chi.URLParam(r, "receipt")}, func(tx pgx.Tx, c personChat) error {
		rc, err := s.personReceiptTx(r.Context(), tx, c, person, chi.URLParam(r, "receipt"))
		if err != nil {
			return err
		}
		out, number, err = s.receiptPDFTx(r.Context(), tx, c.Business, rc.ID.String())
		return err
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writePDF(w, number, out)
}

// personCreditTx is a credit note of the person's own.
func (s *Server) personCreditTx(ctx context.Context, tx pgx.Tx, c personChat, person uuid.UUID, id string) (receipts.CreditNote, error) {
	cn, err := receipts.GetCredit(ctx, tx, c.Business, id)
	if errors.Is(err, receipts.ErrNotFound) {
		return cn, errDoorNone
	}
	if err != nil {
		return cn, err
	}
	inv := cn.InvoiceID
	if !s.personOwnsDocTx(ctx, tx, c, person, &inv, "") {
		return receipts.CreditNote{}, errDoorNone
	}
	return cn, cn.WithLink(ctx, tx, s.Vault, c.Business, s.receiptBase())
}

// getPersonCreditNote is GET /v1/me/chats/{id}/credit-notes/{credit}.
func (s *Server) getPersonCreditNote(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var out *creditCardView
	err = s.doorOnce(r.Context(), person, chi.URLParam(r, "id"), "customer.pay", map[string]any{"credit": chi.URLParam(r, "credit")}, func(tx pgx.Tx, c personChat) error {
		cn, err := s.personCreditTx(r.Context(), tx, c, person, chi.URLParam(r, "credit"))
		out = creditCard(cn)
		return err
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// getPersonCreditNotePDF is GET /v1/me/chats/{id}/credit-notes/{credit}/pdf.
func (s *Server) getPersonCreditNotePDF(w http.ResponseWriter, r *http.Request) {
	person, err := personOf(r)
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	var out []byte
	var number string
	err = s.doorOnce(r.Context(), person, chi.URLParam(r, "id"), "customer.pay", map[string]any{"credit": chi.URLParam(r, "credit")}, func(tx pgx.Tx, c personChat) error {
		cn, err := s.personCreditTx(r.Context(), tx, c, person, chi.URLParam(r, "credit"))
		if err != nil {
			return err
		}
		out, number, err = s.creditPDFTx(r.Context(), tx, c.Business, cn.ID.String())
		return err
	})
	if err != nil {
		s.personFail(w, r, err)
		return
	}
	writePDF(w, number, out)
}

// markCardsLive is liveCardsTx for the person's copy of their chat with
// business (their own cards, read in the business's scope as
// markToConfirm reads it): a failure leaves the cards as sent.
func (s *Server) markCardsLive(ctx context.Context, business uuid.UUID, out []personMessage) {
	if business == uuid.Nil {
		return
	}
	cards := make([]*customerCard, 0, len(out))
	for i := range out {
		// The business's cards, and the person's own orders (an order
		// placed in the chat is their card).
		if c := out[i].Card; c != nil && (!out[i].Mine || c.Type == "order" || c.Type == "claim") {
			cards = append(cards, out[i].Card)
		}
	}
	if len(cards) == 0 {
		return
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{business}, func(tx pgx.Tx) error {
		return s.liveCardsTx(ctx, tx, business, cards, true)
	}); err != nil {
		s.warn("customers: cards as they stand", "err", err)
	}
}
