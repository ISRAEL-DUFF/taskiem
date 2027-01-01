package api

// Paying in chat for an order a seller accepted
// (docs/spec/business-links.md §16.13): whoever wrote the order, and those
// who can pay for the business, hear that it is accepted and until when it
// can be paid; those who may pay it are given the two ways, Pay by transfer
// (an account number for this order only, here in the chat) and Pay from
// wallet (in Taskiem, where the PIN is); the others hear who is asked. In
// the Taskiem chat it is one slip, whichever chats the person uses.

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// The steps of an accepted order's buttons (orderPrefix), of the buyer's
// purchase order.
const (
	payByTransfer = "transfer"
	payFromWallet = "wallet"
)

// tellToPay tells the buyer's people that an order was accepted and is to be
// paid now.
func (s *Server) tellToPay(ctx context.Context, t links.Told, x *payTold, link string, sent func(channel, addr, id string)) {
	var payers, others []uuid.UUID
	var names []string
	var ways []string
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.Tenant}, func(tx pgx.Tx) error {
		o, err := stock.PurchaseTx(ctx, tx, t.Tenant, t.Purchase, false)
		if err != nil {
			return err
		}
		to, err := holdersTx(ctx, tx, PermStorefrontManage)
		if err != nil {
			return err
		}
		st, err := billPaySettingsTx(ctx, tx)
		if err != nil {
			return err
		}
		approvers, err := billApproversTx(ctx, tx, t.Tenant, st)
		if err != nil {
			return err
		}
		for _, a := range approvers {
			to, names = append(to, a.id), append(names, a.name)
		}
		for _, by := range []string{o.DraftedBy, deref(o.ApprovedBy)} {
			if id, err := uuid.Parse(by); err == nil {
				to = append(to, id)
			}
		}
		can, err := holdersTx(ctx, tx, PermInvoiceManage)
		if err != nil {
			return err
		}
		var seen []uuid.UUID
		for _, u := range to {
			if slices.Contains(seen, u) {
				continue
			}
			seen = append(seen, u)
			var member bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM memberships WHERE tenant_id = $1 AND user_id = $2)`, t.Tenant, u).Scan(&member); err != nil {
				return err
			}
			switch {
			case !member: // left the business since
			case slices.Contains(can, u):
				payers = append(payers, u)
			default:
				others = append(others, u)
			}
		}
		if o.Pay != nil && o.Pay.Bill != nil {
			b, err := links.GetBillTx(ctx, tx, o.Pay.Bill.String())
			if err != nil {
				return err
			}
			v, err := s.billView(ctx, tx, &Principal{TenantID: t.Tenant}, b)
			if err != nil {
				return err
			}
			ways = v.WaysToPay
		}
		return nil
	})
	if err != nil {
		s.Logger.Warn("links: telling who pays for an order", "tenant", t.Tenant, "err", err)
		return
	}
	buttons := func(l lang.Tag) []whatsapp.Button {
		var out []whatsapp.Button
		if ways == nil || slices.Contains(ways, "transfer") {
			out = append(out, whatsapp.Button{ID: orderPrefix + payByTransfer + ":" + t.Purchase.String(), Title: tr(l, "button.pay_transfer")})
		}
		if ways == nil || slices.Contains(ways, "taskiem") {
			out = append(out, whatsapp.Button{ID: orderPrefix + payFromWallet + ":" + t.Purchase.String(), Title: tr(l, "button.pay_wallet")})
		}
		return out
	}
	tell := func(users []uuid.UUID, words string, buttons func(lang.Tag) []whatsapp.Button) {
		if len(users) == 0 {
			return
		}
		say := func(l lang.Tag) (string, string) {
			args := x.args(l, "from", whatsapp.SafeText(t.From), "reference", t.Reference, "names", whatsapp.SafeText(strings.Join(names, ", ")))
			return tr(l, "order.link.to_pay_title", x.args(l, "from", t.From, "reference", t.Reference)...), tr(l, words, args...)
		}
		// One slip in each one's Taskiem chat; the chat apps' copies are not
		// kept beside it.
		s.chatHooks()
		for _, u := range users {
			_, body := say(s.chooseLang(ctx, t.Tenant, webAddr(u), "").Tag)
			s.keepHistoryAbout(ctx, t.Tenant, u, "web", false, "text", body, nil, historyAbout{PurchaseKind: purchasePay, PurchaseIDs: []uuid.UUID{t.Purchase}})
		}
		tellCtx := unkept(ctx)
		if look, ok := orderLook(words, x.push(orderPush{from: t.From, names: strings.Join(names, ", "), reference: t.Reference, face: t.FromTenant, link: link})); ok {
			tellCtx = withLook(tellCtx, look)
		}
		s.tellPeopleSent(tellCtx, t.Tenant, func(pgx.Tx) ([]uuid.UUID, error) { return users, nil }, "order:"+t.Reference+":"+t.Event, link, say, buttons, sent)
	}
	tell(payers, "order.link.to_pay", buttons)
	words := "order.link.to_pay_asked"
	if len(names) == 0 {
		words = "order.link.to_pay"
	}
	tell(others, words, nil)
}

// waOrderPayPress takes Pay by transfer or Pay from wallet on an accepted
// order x of the business t.
func (s *Server) waOrderPayPress(ctx context.Context, c *chat, t tenantRef, step string, x stock.Purchase) error {
	p, err := s.principalOf(ctx, t.ID, c.p.UserID)
	if err != nil {
		return c.say(ctx, s, c.t("order.link.denied", "org", t.Name))
	}
	if x.Pay == nil || x.Pay.PaidAt != nil || x.Status == stock.Cancelled || deref(x.SellerStatus) != links.OrderToPay {
		return c.say(ctx, s, c.t("wa.order.pay_over", "reference", x.Reference))
	}
	if x.Pay.Bill == nil {
		return c.say(ctx, s, c.t("wa.order.pay_soon", "reference", x.Reference))
	}
	var st billPaySettings
	var b links.Bill
	var names []string
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.ID}, func(tx pgx.Tx) error {
		var err error
		if st, err = billPaySettingsTx(ctx, tx); err != nil {
			return err
		}
		if names, err = billApproverNamesTx(ctx, tx, t.ID, st); err != nil {
			return err
		}
		b, err = links.GetBillTx(ctx, tx, x.Pay.Bill.String())
		return err
	}); err != nil {
		return err
	}
	if !p.Can(PermInvoiceManage) {
		if len(names) == 0 {
			return c.say(ctx, s, c.t("bill.denied", "org", t.Name))
		}
		return c.say(ctx, s, c.t("wa.order.pay_asked", "names", whatsapp.SafeText(strings.Join(names, ", "))))
	}
	if step == payByTransfer {
		return s.sayBillTransfer(ctx, c, t.ID, p, b.ID.String())
	}
	if !mayPayBillNow(p, st) {
		// Sent to those who approve payments, as the page does.
		return s.waBillPayPress(ctx, c, b.Reference)
	}
	if b.PayingKobo > 0 || b.UncountedKobo > 0 {
		return c.say(ctx, s, whatsapp.SafeText("A payment from Taskiem to "+b.SupplierName+" is under way: wait until they have counted it."))
	}
	text := c.t("wa.order.wallet", "amount", storefront.FormatNaira(b.DueKobo), "supplier", whatsapp.SafeText(x.Supplier))
	if s.PublicURL == "" {
		return c.say(ctx, s, text)
	}
	url := s.PublicURL + "/purchases/" + x.ID.String() + "?pay=wallet"
	m := whatsapp.Message{Text: c.ch.Prefix(c.tenant.Name) + text, Link: &whatsapp.LinkButton{Title: c.t("button.open_taskiem"), URL: url}}
	_, err = c.ch.Send(ctx, c.addr, m)
	return err
}

// transferWordsOf say a bill's account number: for an order to be paid now,
// that it is for that order only.
func transferWordsOf(l lang.Tag, order bool, ref string, amount int64, bank, number, name string, until *time.Time) string {
	if !order {
		return transferWords(l, ref, amount, bank, number, name, until)
	}
	good := ""
	if m := goodFor(l, until); m != "" {
		good = " " + m
	}
	// In fours, as it is read into a bank's app: 8021 447 390.
	shown := number
	if len(number) == 10 {
		shown = number[:4] + " " + number[4:7] + " " + number[7:]
	}
	return tr(l, "bill.transfer.order", "amount", invoicing.Naira(amount), "number", shown, "bank", whatsapp.SafeText(bank), "name", whatsapp.SafeText(name), "good", good)
}

// billApprover is someone who may approve paying the business's bills.
type billApprover struct {
	id   uuid.UUID
	name string
}

// billApproversTx lists who may pay the business's bills from its wallet
// (st's role, and owners), with their first names.
func billApproversTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, st billPaySettings) ([]billApprover, error) {
	role := st.ApproverRole
	if role == "" {
		role = "owner"
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT user_id FROM memberships WHERE tenant_id = $1 AND (role = $2 OR role = 'owner')`, tenant, role)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	var out []billApprover
	for _, id := range ids {
		var name string
		err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, id).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if firstWord(name) != "" {
			out = append(out, billApprover{id, firstWord(name)})
		}
	}
	return out, nil
}

func billApproverNamesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, st billPaySettings) ([]string, error) {
	list, err := billApproversTx(ctx, tx, tenant, st)
	out := make([]string, len(list))
	for i, a := range list {
		out[i] = a.name
	}
	return out, err
}
