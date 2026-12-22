package api

// Statements, credit terms and limits, and reminders between linked
// businesses (business links L5, §10; engine/links/credit.go).

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// InvoiceDueFor is the due date an invoice to a linked business takes
// from the seller's terms for the link, when it names none
// (invoicing.Invoices.DueFor).
func (s *Server) InvoiceDueFor(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, key string) (string, error) {
	id, ok := strings.CutPrefix(key, links.KeyPrefix)
	if !ok {
		return "", nil
	}
	buyer, err := uuid.Parse(id)
	if err != nil {
		return "", nil //nolint:nilerr // not a business's key: no terms
	}
	return links.TermsDueOn(ctx, tx, tenant, buyer)
}

// InvoiceReminded tells a linked buyer a message its supplier sent about
// an invoice (a reminder): a card on the bill in both conversations, and
// the buyer's people who pay bills told in chat and the bell, with the
// bill to pay (invoicing.Invoices.Reminded).
func (s *Server) InvoiceReminded(ctx context.Context, seller uuid.UUID, x invoicing.Invoice, text string) {
	id, ok := strings.CutPrefix(x.Customer.Key, links.KeyPrefix)
	if !ok {
		return
	}
	buyer, err := uuid.Parse(id)
	if err != nil {
		return
	}
	s.background(ctx, "link reminder", func(ctx context.Context) {
		var link links.Link
		var from string
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
			var err error
			if link, err = links.LinkWith(ctx, tx, buyer); err != nil {
				return err
			}
			return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, seller).Scan(&from)
		}); err != nil {
			s.Logger.Warn("links: a reminder to a linked business", "tenant", seller, "err", err)
			return
		}
		due := x.DueKobo
		card := s.billCards(ctx, link.ID, seller, buyer, x.Number, "reminder", true, &due, text)
		s.tellHoldersSent(ctx, buyer, []string{PermInvoiceManage}, "reminder:"+x.Number, "/bills/"+x.Number, func(l lang.Tag) (string, string) {
			return tr(l, "bill.reminder_title", "from", from, "reference", x.Number),
				tr(l, "bill.reminder", "from", whatsapp.SafeText(from), "reference", x.Number, "amount", invoicing.Naira(due), "note", whatsapp.SafeText(text))
		}, billPayButtons(x.Number), s.keepSent(ctx, buyer, link.ID, card))
	})
}

// billPayPrefix is the chat button that pays a bill from Taskiem: Pay on
// a reminder (§10). Answered by waBillPayPress.
const billPayPrefix = linkPrefix + "pay:"

// billPayButtons is Pay on a chat message about a bill, in the reader's
// language.
func billPayButtons(reference string) func(lang.Tag) []whatsapp.Button {
	return func(l lang.Tag) []whatsapp.Button {
		return []whatsapp.Button{{ID: billPayPrefix + reference, Title: tr(l, "bill.button_pay")}}
	}
}

// waBillPayPress is Pay pressed on a bill's chat message: the bill is paid
// from Taskiem as Pay on its page pays it (startBillPay), by whichever of
// the person's businesses holds the bill, for a person who may pay bills
// there. The approval is the business's policy's, as for Pay on the page.
func (s *Server) waBillPayPress(ctx context.Context, c *chat, reference string) error {
	tenants := append([]tenantRef{c.tenant}, slices.DeleteFunc(slices.Clone(c.tenants), func(t tenantRef) bool { return t.ID == c.tenant.ID })...)
	for _, t := range tenants {
		var b links.Bill
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) error {
			var err error
			b, err = links.GetBillTx(ctx, tx, reference)
			return err
		})
		if errors.Is(err, links.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		p, err := s.principalOf(ctx, t.ID, c.p.UserID)
		if err != nil || !p.Can(PermInvoiceManage) {
			return c.say(ctx, s, c.t("bill.denied", "org", t.Name))
		}
		pay, err := s.startBillPay(ctx, t.ID, b.ID.String(), 0, "user:"+p.UserID.String(), p.Actor(), func(tx pgx.Tx, b links.Bill, pay links.BillPayment) error {
			raw, _ := json.Marshal(map[string]any{"amount_kobo": pay.AmountKobo, "payment": pay.ID, "channel": c.ch.Name()})
			_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'user', $2, 'bill.pay', $3, $4)`, t.ID, p.UserID.String(), b.Reference, raw)
			return err
		})
		if errors.Is(err, errConflict) || errors.Is(err, errBadRequest) {
			return c.say(ctx, s, c.t("bill.pay_refused", "reference", b.Reference, "reason", plainRefusal(err)))
		}
		if err != nil {
			return err
		}
		return c.say(ctx, s, c.t("bill.pay_started", "reference", b.Reference, "amount", invoicing.Naira(pay.AmountKobo), "supplier", whatsapp.SafeText(b.SupplierName)))
	}
	return c.say(ctx, s, c.t("bill.not_found", "reference", whatsapp.SafeText(reference)))
}

// creditCheck checks a new order from a linked buyer against the limit
// the seller set for the link: over it, the order is flagged (and not
// accepted by itself), the buyer's purchase order says why, and the
// buyer's people are told, with the bills to pay. It reports whether the
// order is over; the order is nil when the check could not be made, which
// is never a pass: the caller accepts nothing by itself.
func (s *Server) creditCheck(ctx context.Context, seller uuid.UUID, ref string) (links.Credit, *links.Order) {
	var o links.Order
	var c links.Credit
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		o, c, err = links.CreditCheckTx(ctx, tx, seller, ref)
		return err
	}); err != nil {
		s.Logger.Warn("links: checking an order's credit", "tenant", seller, "err", err)
		return links.Credit{}, nil
	}
	if !c.Changed {
		return c, &o
	}
	s.creditTold(ctx, seller, o, c)
	return c, &o
}

// errOverCredit is an order not accepted by itself: with what was
// accepted since it was first checked, it takes the buyer past the limit.
var errOverCredit = errors.New("the order takes the buyer past the credit limit")

// errPricesMoved is an order not accepted by itself: the seller's list
// or catalogue no longer gives the prices it was written at.
var errPricesMoved = errors.New("the seller's prices for the order have moved")

// acceptWithinCredit accepts an order by itself, as the system, when it
// is within the buyer's credit limit: checked again in the accepting
// transaction under the link's credit lock (links.CreditCheckTx), so the
// balance counts every order accepted until now, and two orders arriving
// together cannot both pass. Over the limit, or when the check fails,
// nothing is accepted; over, the order is flagged and both sides told.
//
// Its prices are checked in the same transaction (links.PricesStandTx):
// an order may have waited, over the limit, while the seller's list
// changed. At a price the seller's side no longer gives it is not
// accepted by itself; it waits for a person.
func (s *Server) acceptWithinCredit(ctx context.Context, seller uuid.UUID, o links.Order) error {
	items := s.sellerItems(ctx, seller)
	_, _, err := s.sellerStep(ctx, seller, o.ID.String(), links.StepAccept, links.StepIn{}, links.Actor{Type: "system", ID: "link-orders"}, "system:link-orders",
		func(tx pgx.Tx, o links.Order) error {
			stand, err := links.PricesStandTx(ctx, tx, o.ID.String(), items)
			if err != nil {
				return err
			}
			if !stand {
				return errPricesMoved
			}
			_, cr, err := links.CreditCheckTx(ctx, tx, seller, o.ID.String())
			if err != nil {
				return err
			}
			if cr.Over {
				return errOverCredit
			}
			return nil
		})
	if errors.Is(err, errOverCredit) {
		// The refused check's flag rolled back with the step: set on its
		// own now, and both sides told.
		if _, co := s.creditCheck(ctx, seller, o.ID.String()); co == nil {
			s.creditUnchecked(ctx, seller, o)
		}
	}
	return err
}

// creditUnchecked says on an order why it waits when its credit could
// not be checked: it is not accepted by itself, a person looks at it.
// The buyer's purchase order carries the note.
func (s *Server) creditUnchecked(ctx context.Context, seller uuid.UUID, o links.Order) {
	l := lang.EN
	if tc, err := s.tenantChannel(ctx, seller); err == nil && lang.Valid(tc.Default) {
		l = tc.Default
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var name string
		if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, seller).Scan(&name); err != nil {
			return err
		}
		return links.HeldNoteTx(ctx, tx, o, tr(l, "order.link.credit_unchecked_note", "business", name))
	}); err != nil {
		s.Logger.Warn("links: noting an order whose credit could not be checked", "tenant", seller, "err", err)
	}
}

// creditTold tells both sides that an order went over the limit, or is
// within it again.
func (s *Server) creditTold(ctx context.Context, seller uuid.UUID, o links.Order, c links.Credit) {
	var name string
	_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, seller).Scan(&name)
	})
	// The note on the buyer's order is in the seller's language for its
	// customers (its default chat language), as its invoices are.
	l := lang.EN
	if tc, err := s.tenantChannel(ctx, seller); err == nil && lang.Valid(tc.Default) {
		l = tc.Default
	}
	note := ""
	if c.Over {
		note = tr(l, "order.link.over_limit_note", "business", name, "limit", invoicing.Naira(c.LimitKobo), "owed", invoicing.Naira(c.BalanceKobo))
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		return links.HeldNoteTx(ctx, tx, o, note)
	}); err != nil {
		s.Logger.Warn("links: noting an order's credit", "tenant", seller, "err", err)
	}
	key := "credit:" + o.ID.String() + ":" + map[bool]string{true: "over", false: "within"}[c.Over]
	s.tellHoldersSent(ctx, o.Buyer, []string{PermInvoiceManage}, key, "/bills", func(l lang.Tag) (string, string) {
		if c.Over {
			return tr(l, "order.link.over_limit_title", "reference", o.Reference),
				tr(l, "order.link.over_limit", "reference", o.Reference, "business", whatsapp.SafeText(name), "limit", invoicing.Naira(c.LimitKobo),
					"owed", invoicing.Naira(c.BalanceKobo))
		}
		return tr(l, "order.link.within_limit_title", "reference", o.Reference),
			tr(l, "order.link.within_limit", "reference", o.Reference, "business", whatsapp.SafeText(name))
	}, nil, nil)
	if !c.Over {
		return
	}
	s.tellHoldersSent(ctx, seller, []string{PermOrders}, key, "/trade-orders/"+o.OrderReference, func(l lang.Tag) (string, string) {
		return tr(l, "order.link.over_limit_seller_title", "reference", o.Reference, "buyer", o.BuyerName),
			tr(l, "order.link.over_limit_seller", "reference", o.Reference, "buyer", whatsapp.SafeText(o.BuyerName), "limit", invoicing.Naira(c.LimitKobo),
				"owed", invoicing.Naira(c.BalanceKobo))
	}, nil, nil)
}

// creditAgain checks an order over the limit again (the worker, hourly):
// within it now, the flag clears, both sides are told, and an order the
// seller accepts by itself is accepted.
func (s *Server) creditAgain(ctx context.Context, seller, id uuid.UUID) error {
	c, o := s.creditCheck(ctx, seller, id.String())
	if o == nil || c.Over || !c.Changed {
		return nil
	}
	if o.AutoAccept && o.Status == links.OrderReceived && links.SellerPriced(o.Lines) && links.AsProposed(o.Lines) {
		if err := s.acceptWithinCredit(ctx, seller, *o); err != nil {
			s.Logger.Warn("links: accepting an order within the limit", "tenant", seller, "err", err)
		}
	}
	return nil
}

// linkStatement is GET /v1/links/{id}/statement: the link's statement for
// the business: what they owe us (our invoices to them) and what we owe
// them (their bills), each with the terms and limit and the open
// documents, oldest due first. Both sides add up to the same numbers.
func (s *Server) linkStatement(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var out links.Statement
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		out, err = links.StatementTx(r.Context(), tx, p.TenantID, id)
		return err
	}); err != nil {
		s.fail(w, r, linkMessageErr(err))
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// billsDueDailyLine is the morning summary's line on the bills linked
// suppliers sent: those due within three days or overdue.
func (s *Server) billsDueDailyLine(ctx context.Context, l lang.Tag, tenant uuid.UUID) string {
	var n, overdue int
	var kobo int64
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*)::int, COALESCE(sum(amount_kobo - paid_kobo), 0)::bigint,
			count(*) FILTER (WHERE due_on < (now() AT TIME ZONE 'Africa/Lagos')::date)::int
			FROM bills WHERE tenant_id = $1 AND status NOT IN ('paid', 'void') AND NOT voided AND due_on IS NOT NULL
			AND due_on <= (now() AT TIME ZONE 'Africa/Lagos')::date + 3`, tenant).Scan(&n, &kobo, &overdue)
	})
	if err != nil || n == 0 {
		return ""
	}
	if overdue > 0 {
		return tr(l, "money.daily.bills_due_overdue", "n", strconv.Itoa(n), "amount", invoicing.Naira(kobo), "overdue", strconv.Itoa(overdue))
	}
	return tr(l, "money.daily.bills_due", "n", strconv.Itoa(n), "amount", invoicing.Naira(kobo))
}
