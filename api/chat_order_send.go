package api

// An order to another business shown in chat before it is sent, and its
// answer (docs/spec/business-links.md §16.13): the words say how it is paid
// where there is one way, and ask where there are two: Pay now (once the
// seller accepts) or Pay later (on the terms the seller gives). "Yes",
// typed or said, sends it as it would be paid when nobody says
// (stock.PayWays.Unsaid), the same as every other way to order.

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The ids of the buttons that say how an order is paid; say names in them
// the question they were shown under, as it does in a Yes.
const (
	yesPayNow   = yesPrefix + stock.PayNow
	yesPayLater = yesPrefix + stock.PayLater
)

// orderNote is what is said with orders when they are shown: where they are
// delivered, and what was asked for and left out.
type orderNote struct {
	Deliver string `json:"note,omitempty"`
	Left    string `json:"left,omitempty"`
}

// askedOrder is an order about to be sent.
type askedOrder struct {
	stock.Purchase
	// link is what it goes through, for a business on Taskiem; new says we
	// are not connected with it, and about what it is known by.
	link  *uuid.UUID
	new   bool
	about string
}

// choose is whether the person says how it is paid.
func (x askedOrder) choose() bool {
	return x.Ways != nil && x.Ways.Now && x.Ways.Later != nil
}

// askedOrdersTx reads orders with how each can be paid and whom it is to.
func askedOrdersTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ids []uuid.UUID) ([]askedOrder, error) {
	out := make([]askedOrder, 0, len(ids))
	for _, id := range ids {
		x, err := stock.PurchaseTx(ctx, tx, tenant, id, false)
		if err != nil {
			return nil, err
		}
		if err := stock.WaysTx(ctx, tx, tenant, &x); err != nil {
			return nil, err
		}
		o := askedOrder{Purchase: x}
		if o.link, err = purchaseLinkTx(ctx, tx, tenant, id); err != nil {
			return nil, err
		}
		if o.link != nil {
			switch f, err := links.AboutTx(ctx, tx, tenant, *o.link); {
			case errors.Is(err, links.ErrNotFound):
			case err != nil:
				return nil, err
			default:
				o.new, o.about = !f.Connected, joinNonEmpty(", ", f.Category, f.Area)
			}
		}
		out = append(out, o)
	}
	return out, nil
}

// purchaseLinkTx is the link an order goes, or went, through; nil for a
// supplier not on Taskiem.
func purchaseLinkTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (*uuid.UUID, error) {
	var link *uuid.UUID
	err := tx.QueryRow(ctx, `SELECT COALESCE(p.link_id, s.link_id) FROM purchase_orders p JOIN suppliers s ON s.tenant_id = p.tenant_id AND s.id = p.supplier_id
		WHERE p.tenant_id = $1 AND p.id = $2`, tenant, id).Scan(&link)
	return link, err
}

func joinNonEmpty(sep string, parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), sep)
}

// orderConfirm shows orders drafted in chat, and asks to send them: one, or
// several by one answer. In the Taskiem chat the orders are drawn as a slip
// (chat_order_slip.go), so what is said besides them goes before it.
func (s *Server) orderConfirm(ctx context.Context, c *chat, ids []uuid.UUID, before string, note orderNote) error {
	var orders []askedOrder
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		orders, err = askedOrdersTx(ctx, tx, c.tenant.ID, ids)
		return err
	}); err != nil {
		return err
	}
	before = joinNonEmpty("\n\n", before, note.Left)
	text := s.orderAskWords(c, orders, note.Deliver)
	if before != "" {
		if c.ch.Name() == "web" {
			if err := c.say(ctx, s, before); err != nil {
				return err
			}
		} else {
			text = before + "\n\n" + text
		}
	}
	pc := &purchaseChat{Choose: slices.ContainsFunc(orders, askedOrder.choose)}
	sh := &chatShop{Action: "stock_order", Nonce: uuid.NewString(), StockChat: &stockChat{Purchase: pc}}
	if len(ids) == 1 {
		pc.Purchase = ids[0]
	} else {
		sh.Action, pc.Drafted = "stock_orders", ids
	}
	if err := s.saveSession(ctx, c, stateConfirming, chatData{Shop: sh}, waPendingTTL); err != nil {
		return err
	}
	return c.say(purchaseSent(ctx, purchaseConfirm, ids...), s, text, orderAskButtons(c, pc)...)
}

// orderAskWords say the orders, how each is paid, and the question.
func (s *Server) orderAskWords(c *chat, orders []askedOrder, deliver string) string {
	if len(orders) == 1 {
		return c.orderAskOne(orders[0], deliver)
	}
	lines := make([]string, len(orders))
	var how, choose []string
	now := true
	for i, x := range orders {
		name := whatsapp.SafeText(x.Supplier)
		lines[i] = c.t("wa.mention.draft", "reference", x.Reference, "supplier", name, "items", whatsapp.SafeText(x.Words()),
			"total", storefront.FormatNaira(x.TotalKobo))
		now = now && x.Ways != nil && x.Ways.Now && x.Ways.Later == nil && !x.new
		switch {
		case x.Ways == nil:
		case x.new:
			how = append(how, c.t("wa.mention.is_new", "name", name))
		case x.choose():
			how = append(how, c.t("wa.mention.can_later", "name", name, "terms", c.shortTerms(x)))
			choose = append(choose, name)
		case x.Ways.Now:
			how = append(how, c.t("wa.mention.is_now", "name", name))
		case x.Ways.Later != nil:
			how = append(how, c.t("wa.mention.is_later", "name", name, "terms", c.shortTerms(x)))
		}
	}
	text := c.t("wa.mention.list", "count", strconv.Itoa(len(orders)), "orders", strings.Join(lines, "\n")) + deliver
	ask := c.t("wa.mention.send_them")
	switch {
	case now:
		return text + "\n\n" + c.t("wa.mention.all_now")
	case len(choose) > 0:
		ask = c.t("wa.mention.how_pay", "names", strings.Join(choose, ", "))
	}
	return text + "\n\n" + strings.Join(append(how, ask), " ")
}

func (c *chat) orderAskOne(x askedOrder, deliver string) string {
	name, total := whatsapp.SafeText(x.Supplier), storefront.FormatNaira(x.TotalKobo)
	args := []string{"reference", x.Reference, "supplier", name, "items", whatsapp.SafeText(x.Words()), "total", total, "about", whatsapp.SafeText(x.about)}
	ask := c.t("wa.order.ask", args...)
	if x.new && x.about != "" {
		ask = c.t("wa.order.ask_about", args...)
	}
	ask += deliver + "\n\n"
	switch {
	case x.Ways == nil || !x.Ways.Now && x.Ways.Later == nil:
		return c.t("wa.order.confirm", args...) + deliver
	case x.new:
		return ask + c.t("wa.order.ask_new")
	case x.choose():
		return ask + c.t("wa.order.ask_choice", "terms", c.longTerms(x))
	case x.Ways.Now:
		return ask + c.t("wa.order.ask_now")
	}
	return ask + c.t("wa.order.ask_later", "terms", c.longTerms(x))
}

// longTerms are the terms an order is paid later on, in sentences: "in 14
// days. You have ₦620,000 left to use."
func (c *chat) longTerms(x askedOrder) string {
	g := x.Ways.Later
	if !g.Fits(x.TotalKobo) {
		return c.t("wa.order.later_over", "left", storefront.FormatNaira(*g.LeftKobo), "supplier", whatsapp.SafeText(x.Supplier))
	}
	days, left := "", ""
	if d := payTerms(c.lang.Tag, g.TermsDays); len(d) > 0 {
		days = c.t("wa.order.later_in", "days", d[0])
	}
	if g.LeftKobo != nil {
		left = c.t("wa.order.later_left", "left", storefront.FormatNaira(*g.LeftKobo))
	}
	if t := joinNonEmpty(" ", days, left); t != "" {
		return t
	}
	return c.t("wa.order.later_bill")
}

// shortTerms are the same in a few words: "14 days, ₦620,000 left".
func (c *chat) shortTerms(x askedOrder) string {
	g := x.Ways.Later
	terms := payTerms(c.lang.Tag, g.TermsDays)
	if g.LeftKobo != nil {
		terms = append(terms, c.t("wa.pay.left", "left", storefront.FormatNaira(*g.LeftKobo)))
	} else {
		terms = append(terms, c.t("wa.pay.no_limit"))
	}
	return strings.Join(terms, ", ")
}

func orderAskButtons(c *chat, pc *purchaseChat) []whatsapp.Button {
	cancel := whatsapp.Button{ID: "cancel", Title: c.t("button.cancel")}
	if pc.Choose {
		return []whatsapp.Button{{ID: yesPayNow, Title: c.t("button.pay_now")}, {ID: yesPayLater, Title: c.t("button.pay_later")}, cancel}
	}
	title := "button.send_order"
	switch n := len(pc.Drafted); {
	case n == 2:
		title = "button.send_both"
	case n > 2:
		title = "button.send_all"
	}
	return []whatsapp.Button{{ID: "yes", Title: c.t(title)}, cancel}
}

// asksOrder is the orders the conversation waits on, to be sent; nil when it
// waits on something else.
func (c *chat) asksOrder() *purchaseChat {
	if sh := c.data.Shop; c.state == stateConfirming && sh != nil && (sh.Action == "stock_order" || sh.Action == "stock_orders") && sh.StockChat != nil {
		return sh.StockChat.Purchase
	}
	return nil
}

func (pc *purchaseChat) orders() []uuid.UUID {
	if len(pc.Drafted) > 0 {
		return pc.Drafted
	}
	return []uuid.UUID{pc.Purchase}
}

// keptDraft says that orders not sent stay drafts on the Stock page, by
// their references; "" when none is a draft any more.
func (s *Server) keptDraft(ctx context.Context, c *chat, ids []uuid.UUID) string {
	var refs []string
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		for _, id := range ids {
			x, err := stock.PurchaseTx(ctx, tx, c.tenant.ID, id, false)
			if err != nil {
				return err
			}
			if x.Status == stock.Drafted {
				refs = append(refs, x.Reference)
			}
		}
		return nil
	}); err != nil || len(refs) == 0 {
		return ""
	}
	if len(refs) == 1 {
		return c.t("wa.order.kept_draft", "reference", refs[0])
	}
	return c.t("wa.order.kept_drafts", "references", strings.Join(refs, ", "))
}

// waOrderAnswer takes an answer to orders shown before they are sent: a
// button, or its words typed ("send order", "pay later"); false for any
// other words.
func (s *Server) waOrderAnswer(ctx context.Context, c *chat, text string) (bool, error) {
	pc := c.asksOrder()
	if pc == nil {
		return false, nil
	}
	if c.in.Reply != "yes" {
		w := strings.ReplaceAll(normalizeCommand(text), "*", "")
		is := func(keys []string, words ...string) bool {
			for _, k := range keys {
				words = append(words, normalizeCommand(c.t(k)))
			}
			return slices.Contains(words, w)
		}
		switch {
		case is([]string{"button.send_order", "button.send_both", "button.send_all"}, "send", "send it", "send them", "send order", "send both", "send all"):
			c.payHow = ""
		case is([]string{"button.pay_now"}, "pay now", "now"):
			c.payHow = stock.PayNow
		case is([]string{"button.pay_later"}, "pay later", "later"):
			c.payHow = stock.PayLater
		default:
			return false, nil
		}
	}
	defer s.clearWindow(ctx, c)
	if c.payHow == "" || strings.Contains(c.payHow, ",") {
		return true, s.waStockApply(ctx, c)
	}
	// How it is paid was said: where none of the orders can be paid so, why
	// is said and it is asked again, never sent as something else.
	var orders []askedOrder
	if err := chatTx(ctx, s, c, func(tx pgx.Tx) error {
		var err error
		orders, err = askedOrdersTx(ctx, tx, c.tenant.ID, pc.orders())
		return err
	}); err != nil {
		return true, s.purchaseChatFail(ctx, c, err)
	}
	if !slices.ContainsFunc(orders, func(x askedOrder) bool {
		return x.Ways != nil && (c.payHow == stock.PayNow && x.Ways.Now || c.payHow == stock.PayLater && x.Ways.Later != nil)
	}) {
		i := slices.IndexFunc(orders, func(x askedOrder) bool { return x.Ways != nil && x.Status == stock.Drafted })
		if i < 0 {
			return false, nil
		}
		why := c.t("wa.order.no_later", "supplier", whatsapp.SafeText(orders[i].Supplier))
		if c.payHow == stock.PayNow {
			why = c.t("wa.order.no_now")
		}
		return true, s.orderConfirm(ctx, c, pc.orders(), why, orderNote{})
	}
	return true, s.waStockApply(ctx, c)
}

// howOf is how the order at i of n is paid, as was said; "" when nothing
// was, or it can only be paid one way.
func (c *chat) howOf(i, n int, w *stock.PayWays) string {
	if w == nil || !w.Now || w.Later == nil {
		return ""
	}
	parts := strings.Split(c.payHow, ",")
	how := parts[0]
	if len(parts) == n {
		how = parts[i]
	}
	if how != stock.PayNow && how != stock.PayLater {
		return ""
	}
	return how
}

// chatSendOrder sends the order at i of n, paid as was said; second says it
// waits for a second person, who sends it paid the same way.
func (s *Server) chatSendOrder(ctx context.Context, c *chat, id uuid.UUID, i, n int) (x stock.Purchase, second bool, err error) {
	how := ""
	err = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		if x, err = stock.PurchaseTx(ctx, tx, c.tenant.ID, id, false); err != nil {
			return err
		}
		if err = stock.WaysTx(ctx, tx, c.tenant.ID, &x); err != nil {
			return err
		}
		how = c.howOf(i, n, x.Ways)
		if err = links.SetPurchasePayTx(ctx, tx, c.tenant.ID, id, how); err != nil {
			return err
		}
		if x, err = s.Purchases.SendTx(ctx, tx, c.tenant.ID, id, c.p.Actor()); err != nil {
			return err
		}
		return waAudit(ctx, tx, c.ch.Name(), c.p, "purchase.send", x.Reference, map[string]any{"purchase_id": x.ID})
	})
	if !errors.Is(err, stock.ErrSecondApproval) {
		return x, false, err
	}
	s.tellSecondApproval(ctx, c.tenant.ID, c.p.UserID, id)
	err = chatTx(ctx, s, c, func(tx pgx.Tx) error {
		if err := links.SetPurchasePayTx(ctx, tx, c.tenant.ID, id, how); err != nil {
			return err
		}
		x, err = stock.PurchaseTx(ctx, tx, c.tenant.ID, id, false)
		return err
	})
	return x, true, err
}

// paidWhen says when an order sent is to be paid, when that is later: "to
// pay in 14 days"; "" when it is paid once accepted, or its supplier is not
// on Taskiem.
func (c *chat) paidWhen(x stock.Purchase) string {
	if x.LinkID == nil || x.Pay != nil || x.Later == nil || x.Later.NotGiven {
		return ""
	}
	if d := payTerms(c.lang.Tag, x.Later.TermsDays); len(d) > 0 {
		return c.t("wa.order.when_days", "days", d[0])
	}
	return c.t("wa.order.when_later")
}

// orderSentWords say an order was sent, and when it is paid if later.
func (c *chat) orderSentWords(x stock.Purchase) string {
	args := []string{"reference", x.Reference, "supplier", whatsapp.SafeText(x.Supplier), "when", c.paidWhen(x)}
	switch {
	case x.NotTold:
		return c.t("wa.order.not_told", args...)
	case x.LinkID == nil:
		return c.t("wa.order.sent", args...)
	case c.paidWhen(x) != "":
		return c.t("wa.order.sent_later", args...)
	}
	return c.t("wa.order.sent_now", args...)
}

// sendDrafted sends each of the orders one answer was to: those above the
// business's limit wait for a second person, and one its supplier cannot
// take is left; both say so. On a slip, what was sent shows there
// (chat_order_slip.go), and only the rest is said.
func (s *Server) sendDrafted(ctx context.Context, c *chat, ids []uuid.UUID) (string, error) {
	var sent, waiting, not []string
	for i, id := range ids {
		x, second, err := s.chatSendOrder(ctx, c, id, i, len(ids))
		switch {
		case errIsAny(err, stock.ErrPurchase, links.ErrInvalid, links.ErrState):
			c.refused = true
			not = append(not, "*"+x.Reference+"*: "+whatsapp.SafeText(purchaseReason(err))+".")
			continue
		case err != nil:
			return "", err
		case second:
			waiting = append(waiting, x.Reference)
			continue
		}
		if x.NotTold {
			not = append(not, c.orderSentWords(x))
			continue
		}
		line := c.t("wa.mention.sent_one", "reference", x.Reference, "supplier", whatsapp.SafeText(x.Supplier))
		if when := c.paidWhen(x); when != "" {
			line = c.t("wa.mention.sent_later", "reference", x.Reference, "supplier", whatsapp.SafeText(x.Supplier), "when", when)
		}
		sent = append(sent, line)
	}
	if err := s.waDrainOutbox(ctx, c.tenant.ID); err != nil {
		s.Logger.Warn("stock: sending orders", "err", err)
	}
	msg := ""
	if len(sent) > 0 && c.slip == uuid.Nil {
		msg = c.t("wa.mention.sent", "orders", strings.Join(sent, "\n"))
	}
	if len(waiting) > 0 {
		msg = joinNonEmpty("\n", msg, c.t("wa.mention.second", "references", strings.Join(waiting, ", ")))
	}
	return joinNonEmpty("\n", append([]string{msg}, not...)...), nil
}

// purchaseReason is why an order could not be sent, without the packages'
// own words in front.
func purchaseReason(err error) string {
	msg := linkReason(err)
	for _, p := range []error{stock.ErrPurchase, stock.ErrLineLocked, stock.ErrSupplierExists, stock.ErrSecondApproval} {
		msg = strings.ReplaceAll(msg, p.Error()+": ", "")
	}
	return strings.TrimPrefix(msg, "stock: ")
}
