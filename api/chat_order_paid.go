package api

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// An order marked paid in the chat (chat-understanding-plan.md, the
// tester's "mark order TK-A1B2C3 as paid", read before as a look at the
// order): in cash, recorded as cash in and counted towards the order,
// with Undo; or by a transfer that already came in and waits to be
// matched, used for it. Shown first, done on Yes.

// orderPaidCmd is "order TK-A1B2C3 paid", "mark TK-A1B2C3 as paid in
// cash", "mark order tk-a1b2c3 paid by transfer" (lower case).
var orderPaidCmd = regexp.MustCompile(`^(?:mark\s+)?(?:the\s+)?(?:order\s+)?` + bookingRef +
	`\s+(?:as\s+|is\s+|has\s+been\s+|been\s+)?paid(?:\s+(?:in\s+|by\s+|with\s+|via\s+)?(cash|transfer|bank transfer))?$`)

// orderCashUndoCmd is the Undo of an order marked paid in cash: the
// order, and the very payment its button was shown for (the nonce of its
// money log reference), so an older Undo never takes back a newer payment.
var orderCashUndoCmd = regexp.MustCompile(`^undo cash ` + bookingRef + `(?: ([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}))?$`)

// orderCashRef is the money log reference of cash for an order marked paid
// in the chat: the order's, and this time's (each its own entry).
func orderCashRef(ref, nonce string) string { return "order-cash:" + ref + ":" + nonce }

// waOrderPaid answers orderPaidCmd: how, when not said; then what it will
// do, for Yes.
func (s *Server) waOrderPaid(ctx context.Context, c *chat, ref, how string) error {
	// Money moves: never with a key limited to one environment (as the
	// routes' tenantWide); a transfer matched needs those who manage the
	// money (as Money's To match), cash those who work the orders (as
	// Pay cash on a new order).
	if c.p.Environment != "" || (how == "transfer" || how == "bank transfer") && !c.p.Can(PermInvoiceManage) {
		return c.say(ctx, s, c.t("wa.order_paid.denied", "org", c.tenant.Name))
	}
	o, ok, err := s.shopGetOrder(ctx, c, ref)
	if !ok || err != nil {
		return err
	}
	// What it asks for now: the rest of its deposit or total, or of an
	// open later step (a balance, an instalment).
	amount := o.AskedKobo()
	if amount <= 0 {
		return c.say(ctx, s, c.t("wa.order_paid.already", "ref", ref))
	}
	if !o.Matchable() {
		return c.say(ctx, s, c.t("wa.order_paid.cannot", "ref", ref, "status", c.t("wa.shop.status."+o.Status)))
	}
	// The customer as the order is shown in the chat (waShopOrder): masked.
	cust := o.Customer
	maskCustomer(&cust)
	who := strings.Join(strings.Fields(cust.Name), " ")
	if who == "" {
		who = c.t("wa.order_paid.the_customer")
	}
	switch how {
	case "cash":
		return s.shopAsk(ctx, c, &chatShop{Action: "paid_cash", Reference: ref, PriceKobo: &amount},
			c.t("wa.order_paid.confirm_cash", "ref", ref, "name", whatsapp.SafeText(who), "amount", storefront.FormatNaira(amount)))
	case "transfer", "bank transfer":
		return s.orderPaidTransfer(ctx, c, ref, who, amount)
	}
	buttons := []whatsapp.Button{{ID: "order " + strings.ToLower(ref) + " paid cash", Title: c.t("wa.order_paid.cash")}}
	if c.p.Can(PermInvoiceManage) {
		buttons = append(buttons, whatsapp.Button{ID: "order " + strings.ToLower(ref) + " paid transfer", Title: c.t("wa.order_paid.transfer")})
	}
	return c.say(ctx, s, c.t("wa.order_paid.how", "ref", ref, "amount", storefront.FormatNaira(amount)), buttons...)
}

// orderPaidTransfer finds the money that came in for an order by
// transfer, of exactly what the order asks now: one the matcher already
// suggested for it, or one waiting to be matched; the latest offered for
// Yes. None, said: it is matched when it comes.
func (s *Server) orderPaidTransfer(ctx context.Context, c *chat, ref, who string, amount int64) error {
	type came struct {
		entry uuid.UUID
		when  time.Time
	}
	var fit []came
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		suggested, err := matching.Open(ctx, tx, c.tenant.ID, 200)
		if err != nil {
			return err
		}
		seen := map[uuid.UUID]bool{}
		for _, x := range suggested {
			if x.OrderID != nil && x.Number == ref && leftOf(x.LeftKobo, x.AmountKobo) == amount && !seen[x.EntryID] {
				seen[x.EntryID] = true
				fit = append(fit, came{x.EntryID, x.When})
			}
		}
		waiting, err := matching.Unmatched(ctx, tx, c.tenant.ID, 200)
		if err != nil {
			return err
		}
		for _, p := range waiting {
			if leftOf(p.LeftKobo, p.AmountKobo) == amount && (p.Currency == "" || p.Currency == "NGN") && !seen[p.EntryID] {
				seen[p.EntryID] = true
				fit = append(fit, came{p.EntryID, p.When})
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if len(fit) == 0 {
		return c.say(ctx, s, c.t("wa.order_paid.no_transfer", "ref", ref, "amount", storefront.FormatNaira(amount)))
	}
	slices.SortStableFunc(fit, func(a, b came) int { return b.when.Compare(a.when) })
	p := fit[0]
	line := c.t("wa.order_paid.confirm_transfer", "ref", ref, "name", whatsapp.SafeText(who), "amount", storefront.FormatNaira(amount),
		"when", storefront.When(p.when))
	if len(fit) > 1 {
		line += "\n" + c.t("wa.order_paid.latest_of", "count", strconv.Itoa(len(fit)))
	}
	return s.shopAsk(ctx, c, &chatShop{Action: "paid_transfer", Reference: ref, Row: p.entry.String(), PriceKobo: &amount}, line)
}

// leftOf is what is left of a payment to match (its amount when not said);
// -1 when neither is known.
func leftOf(left, amount *int64) int64 {
	switch {
	case left != nil:
		return *left
	case amount != nil:
		return *amount
	}
	return -1
}

// shopOrderPaidCash records the cash and counts it towards the order, as
// an order confirmed paid in cash is (paidInCashTx), with Undo.
func (s *Server) shopOrderPaidCash(ctx context.Context, c *chat, sh *chatShop) error {
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	if sh.PriceKobo == nil {
		return nil
	}
	// Checked again on Yes: rights may have changed since it was asked.
	if c.p.Environment != "" {
		return c.say(ctx, s, c.t("wa.order_paid.denied", "org", c.tenant.Name))
	}
	amount := *sh.PriceKobo
	var counted storefront.Counted
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		// Only an order of the person's places, as on every road to one.
		o, err := s.Orders.GetOrder(ctx, tx, c.tenant.ID, sh.Reference)
		if err != nil {
			return err
		}
		place := o.PlaceID
		if err := orderInMyPlacesTx(ctx, tx, c.p, &place); err != nil {
			return err
		}
		entry, _, err := s.moneyLog().RecordTx(ctx, tx, c.tenant.ID, moneylog.Entry{Direction: "in", Kind: "cash", Status: "settled", Channel: "cash",
			Reference: orderCashRef(sh.Reference, sh.Nonce), AmountKobo: &amount, Source: "entered", Description: "Cash for order " + sh.Reference,
			EnteredBy: c.p.Actor()})
		if err != nil {
			return err
		}
		// The cash is the order's: the matcher never offers it elsewhere.
		if err := matching.MatchedTx(ctx, tx, c.tenant.ID, entry); err != nil {
			return err
		}
		counted, err = s.Orders.CountPayment(ctx, tx, c.tenant.ID, sh.Reference, storefront.PaymentIn{EntryID: &entry, AmountKobo: amount, How: "manual",
			By: c.p.Actor(), Reasons: []string{"marked paid in cash in the chat"}})
		if err != nil {
			return err
		}
		return waAudit(ctx, tx, c.ch.Name(), c.p, "storefront.order_paid_cash", sh.Reference, map[string]any{"amount_kobo": amount})
	})
	if errors.Is(err, storefront.ErrDecision) {
		return c.say(ctx, s, c.t("wa.order_paid.changed", "ref", sh.Reference))
	}
	if errors.Is(err, storefront.ErrNoOrder) || errors.Is(err, errNotYourPlace) {
		return c.say(ctx, s, c.t("wa.shop.no_order", "ref", sh.Reference))
	}
	if err != nil {
		return err
	}
	if err := s.Orders.Paid(ctx, c.tenant.ID, counted); err != nil {
		s.Logger.Warn("chat: after an order paid in cash", "reference", sh.Reference, "err", err)
	}
	done := c.t("wa.order_paid.cash_done", "ref", sh.Reference, "amount", storefront.FormatNaira(amount))
	if now, ok, err := s.shopGetOrder(ctx, c, sh.Reference); err == nil && ok && now.LeftKobo() > 0 {
		// Its deposit: the rest is still to pay.
		done = c.t("wa.order_paid.cash_part", "ref", sh.Reference, "amount", storefront.FormatNaira(amount), "left", storefront.FormatNaira(now.LeftKobo()))
	}
	return c.say(ctx, s, done,
		whatsapp.Button{ID: "undo cash " + strings.ToLower(sh.Reference) + " " + sh.Nonce, Title: c.t("button.undo")})
}

// shopOrderPaidTransfer matches the transfer offered to the order, as
// Money's To match does (POST /v1/money/entries/{id}/match).
func (s *Server) shopOrderPaidTransfer(ctx context.Context, c *chat, sh *chatShop) error {
	if err := s.saveSession(ctx, c, stateIdle, chatData{}, 0); err != nil {
		return err
	}
	// Checked again on Yes: rights may have changed since it was asked.
	if c.p.Environment != "" || !c.p.Can(PermInvoiceManage) {
		return c.say(ctx, s, c.t("wa.order_paid.denied", "org", c.tenant.Name))
	}
	entry, err := uuid.Parse(sh.Row)
	if err != nil || s.matcher() == nil {
		return nil //nolint:nilerr // nothing to match
	}
	x, err := s.matcher().Match(ctx, c.tenant.ID, entry, matching.OrderTarget(sh.Reference), c.p.Actor())
	var held *matching.Held
	switch {
	case errors.As(err, &held):
		// A second person's OK first (as Money's To match).
		return c.say(ctx, s, c.t("wa.order_paid.held", "ref", sh.Reference))
	case err != nil:
		s.Logger.Info("chat: matching a transfer to an order", "reference", sh.Reference, "err", err)
		return c.say(ctx, s, c.t("wa.order_paid.changed", "ref", sh.Reference))
	}
	amount := int64(0)
	if sh.PriceKobo != nil {
		amount = *sh.PriceKobo
	}
	if x.LeftKobo > 0 || x.Order != nil && (x.Order.PaidAt == nil || x.Order.LeftKobo() > 0) {
		// More than the order takes, or less: said as To match says it.
		return c.say(ctx, s, matchedSaid(c.lang.Tag, x))
	}
	return c.say(ctx, s, c.t("wa.order_paid.transfer_done", "ref", sh.Reference, "amount", storefront.FormatNaira(amount)))
}

// cashUndoPattern is the money log reference an Undo takes back: the
// payment its button named, or, typed with none, the order's latest (one
// confirmed paid in cash has no nonce: paidInCashTx).
func cashUndoPattern(ref, nonce string) string {
	if nonce != "" {
		return orderCashRef(ref, nonce)
	}
	return "order-cash:" + ref + "%"
}

// waOrderCashUndo takes back the last cash an order was marked paid with
// in the chat: the payment off the order, the cash in reversed, as Undo
// on an order confirmed paid in cash does (undoDraftCash).
func (s *Server) waOrderCashUndo(ctx context.Context, c *chat, ref, nonce string) error {
	if c.p.Environment != "" {
		return c.say(ctx, s, c.t("wa.order_paid.denied", "org", c.tenant.Name))
	}
	var now storefront.Order
	err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		// Only an order of the person's places (phase 7), as every other
		// road to an order.
		o, err := s.Orders.GetOrder(ctx, tx, c.tenant.ID, ref)
		if err != nil {
			return err
		}
		place := o.PlaceID
		if err := orderInMyPlacesTx(ctx, tx, c.p, &place); err != nil {
			return err
		}
		var payment, entry uuid.UUID
		err = tx.QueryRow(ctx, `SELECT p.id, p.entry_id FROM storefront_order_payments p
			JOIN storefront_orders o ON o.id = p.order_id AND o.tenant_id = p.tenant_id
			JOIN money_entries e ON e.id = p.entry_id AND e.tenant_id = p.tenant_id
			WHERE p.tenant_id = $1 AND o.reference = $2 AND e.reference LIKE $3 AND p.undoes IS NULL
			AND NOT EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id)
			ORDER BY p.created_at DESC LIMIT 1`, c.tenant.ID, ref, cashUndoPattern(ref, nonce)).Scan(&payment, &entry)
		if errors.Is(err, pgx.ErrNoRows) {
			return storefront.ErrDecision
		}
		if err != nil {
			return err
		}
		if now, _, err = s.Orders.UndoPayment(ctx, tx, c.tenant.ID, payment, c.p.Actor()); err != nil {
			return err
		}
		if _, err := s.moneyLog().UndoEnteredTx(ctx, tx, c.tenant.ID, entry, c.p.Actor(), false); err != nil {
			return err
		}
		if err := s.draftCashUndoneTx(ctx, tx, c.tenant.ID, ref, c.p.Actor()); err != nil {
			return err
		}
		return waAudit(ctx, tx, c.ch.Name(), c.p, "storefront.order_paid_cash_undone", ref, nil)
	})
	if errors.Is(err, storefront.ErrNoOrder) || errors.Is(err, errNotYourPlace) {
		return c.say(ctx, s, c.t("wa.shop.no_order", "ref", ref))
	}
	if errors.Is(err, storefront.ErrDecision) || errors.Is(err, moneylog.ErrNotUndoable) {
		return c.say(ctx, s, c.t("wa.order_paid.undo_cannot", "ref", ref))
	}
	if err != nil {
		return err
	}
	if left := now.LeftKobo(); left > 0 {
		return c.say(ctx, s, c.t("wa.order_paid.undone_rest", "ref", ref, "left", storefront.FormatNaira(left)))
	}
	return c.say(ctx, s, c.t("wa.order_paid.undone", "ref", ref))
}
