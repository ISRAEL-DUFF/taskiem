package api

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/whatsapp"
)

// Paying for an order from a linked business now
// (docs/spec/business-links.md, "Paying for an order now"; engine/links,
// paynow.go). Here is what moves it: its invoice raised and the bill put
// with the buyer as it is accepted; paid when that invoice is; cancelled,
// by itself after a day or by the buyer before; and its money sent back,
// wallet to wallet, when a paid order is cancelled.

// WirePayNow has the business's invoices tell an order to be paid now of
// its payment, in the payment's own transaction: paid, a payment undone,
// and money that came after it was cancelled.
func WirePayNow(inv *invoicing.Invoices) {
	inv.Counted = invoicing.ChainCounted(inv.Counted, payNowCounted)
	inv.Undone = invoicing.ChainUndone(inv.Undone, payNowUndone)
	inv.Late = links.LateMoneyTx
}

func payNowCounted(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, k invoicing.Counted, p invoicing.PaymentIn) error {
	if !k.Became {
		return nil
	}
	if _, ok, err := links.PayNowOf(ctx, tx, tenant, k.Invoice.ID); err != nil || !ok {
		return err
	}
	how, err := paidHowTx(ctx, tx, tenant, p.EntryID)
	if err != nil {
		return err
	}
	_, _, err = links.PaidNowTx(ctx, tx, tenant, k.Invoice.ID, how)
	return err
}

// paidHowTx is how the money of an entry was paid: from a Taskiem wallet,
// by transfer, or another way (cash, or only recorded).
func paidHowTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, entry *uuid.UUID) (string, error) {
	if entry == nil {
		return "other", nil
	}
	var kind, ref string
	err := tx.QueryRow(ctx, `SELECT kind, reference FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant, *entry).Scan(&kind, &ref)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return "other", nil
	case err != nil:
		return "", err
	case strings.HasPrefix(ref, moneylog.WalletTransferRef("")):
		return "wallet", nil
	case kind == "cash" || strings.HasPrefix(kind, "pos_"):
		return "other", nil
	}
	return "transfer", nil
}

func payNowUndone(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x invoicing.Invoice, part uuid.UUID, _ string) error {
	if x.Status == "paid" {
		return nil
	}
	if _, ok, err := links.PayNowOf(ctx, tx, tenant, x.ID); err != nil || !ok {
		return err
	}
	var entry *uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT entry_id FROM customer_invoice_payments WHERE tenant_id = $1 AND id = $2`, tenant, part).Scan(&entry); err != nil {
		return err
	}
	return links.UnpaidAgainTx(ctx, tx, tenant, x.ID, entry)
}

// billToPay raises the invoice of an order just accepted that is to be
// paid now, and puts its bill with the buyer, so the buyer has what it
// pays as it hears the order was accepted. Any other order, or one with
// its invoice, is left as it is; what fails here the worker does.
func (s *Server) billToPay(ctx context.Context, seller, id uuid.UUID) {
	var o links.Order
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		o, err = links.GetOrderTx(ctx, tx, id.String(), false)
		return err
	}); err != nil || o.Status != links.OrderToPay {
		return
	}
	if o.InvoiceID == nil {
		if err := s.raiseOrderInvoice(ctx, seller, id); err != nil {
			s.warn("links: the invoice of an order to be paid now (the worker tries again)", "tenant", seller, "err", err)
			return
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
			var err error
			o, err = links.GetOrderTx(ctx, tx, id.String(), false)
			return err
		}); err != nil || o.InvoiceID == nil {
			return
		}
	}
	if _, err := s.mirrorInvoice(ctx, seller, *o.InvoiceID); err != nil {
		s.warn("links: the bill of an order to be paid now (the worker tries again)", "tenant", seller, "err", err)
	}
}

// closeToPay cancels an accepted order still to be paid on both sides, in
// one transaction: the buyer's order and bill, the seller's order (the
// stock it kept back on the shelf) and invoice, the account number given
// for it closed. unpaid says its day to pay is over; else the buyer
// cancels it. A payment only waiting for someone's approval is withdrawn;
// one on its way refuses the cancel (links.ErrPaying). audit writes the
// buyer's own record first.
func (s *Server) closeToPay(ctx context.Context, buyer, purchase uuid.UUID, unpaid bool, by links.Actor, actor string, audit func(tx pgx.Tx) error) (*links.Told, error) {
	if s.Orders == nil || s.Invoices == nil {
		return nil, errors.New("storefront orders and invoices are not configured")
	}
	for try := 0; ; try++ {
		var told *links.Told
		err := db.InTenantTxRetry(ctx, s.Store.Pool, []uuid.UUID{buyer}, false, func(tx pgx.Tx) error {
			if audit != nil {
				if err := audit(tx); err != nil {
					return err
				}
			}
			t, o, err := links.CloseToPayTx(ctx, tx, buyer, purchase, unpaid, by)
			if err != nil {
				return err
			}
			told = t
			return s.cancelToPayTx(ctx, tx, t.Tenant, o, unpaid, actor)
		})
		if errors.Is(err, links.ErrPaying) && try == 0 {
			withdrew, werr := s.withdrawPayment(ctx, buyer, purchase, actor)
			if werr != nil {
				return nil, werr
			}
			if withdrew {
				continue
			}
		}
		if err != nil {
			return nil, err
		}
		return told, nil
	}
}

// cancelToPayTx is the seller's side of an order cancelled before it was
// paid, in its scope.
func (s *Server) cancelToPayTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o links.Order, unpaid bool, actor string) error {
	if _, _, err := s.Orders.DecideTx(ctx, tx, seller, o.OrderReference, links.DecideCancel, "", actor); err != nil {
		return err
	}
	return s.voidToPayTx(ctx, tx, seller, o, unpaid, actor)
}

// voidToPayTx voids the invoice of an order cancelled before it was paid,
// and closes the account numbers given for it: money that still comes goes
// back by itself (links.LateMoneyTx).
func (s *Server) voidToPayTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o links.Order, unpaid bool, actor string) error {
	if o.InvoiceID == nil || s.Invoices == nil {
		return links.Undue(ctx, tx, seller, "invoice", o.ID)
	}
	why := "Order " + o.Reference + " was cancelled"
	if unpaid {
		why = "Order " + o.Reference + " was not paid in time"
	}
	if _, err := s.Invoices.Void(ctx, tx, seller, o.InvoiceID.String(), why, actor); err != nil {
		return err
	}
	return invoicing.CloseAccounts(ctx, tx, seller, o.InvoiceID, nil, "cancelled", "")
}

// withdrawPayment stops a payment of the order that only waits for someone
// to approve it, and reports whether it did: nothing had been sent.
func (s *Server) withdrawPayment(ctx context.Context, buyer, purchase uuid.UUID, actor string) (bool, error) {
	var run *uuid.UUID
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{buyer}, func(tx pgx.Tx) error {
		var err error
		run, err = links.PayWaitsTx(ctx, tx, purchase)
		return err
	}); err != nil || run == nil {
		return false, err
	}
	if err := s.Store.CancelRun(ctx, runtime.RunRef{ID: *run, TenantID: buyer}, actor, false); err != nil {
		return false, err
	}
	return true, db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{buyer}, func(tx pgx.Tx) error {
		_, err := links.SettleStalePaymentsTx(ctx, tx)
		return err
	})
}

// closeUnpaid is the worker's: an accepted order whose day to pay is over
// is cancelled. One paid meanwhile is left; one whose payment is on its
// way waits for it.
func (s *Server) closeUnpaid(ctx context.Context, seller, id uuid.UUID) error {
	by, actor := links.Actor{Type: "system", ID: "link-orders"}, "system:link-orders"
	var o links.Order
	ended, over := false, false
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		if o, err = links.GetOrderTx(ctx, tx, id.String(), false); errors.Is(err, links.ErrNotFound) {
			return links.Undue(ctx, tx, seller, "unpaid", id)
		} else if err != nil {
			return err
		}
		if o.Status != links.OrderToPay || o.Pay == nil {
			return links.Undue(ctx, tx, seller, "unpaid", id)
		}
		// Settled without a payment (its total brought down to what was
		// paid): paid.
		if o.InvoiceID != nil {
			var status string
			if err := tx.QueryRow(ctx, `SELECT status FROM customer_invoices WHERE tenant_id = $1 AND id = $2`, seller, *o.InvoiceID).Scan(&status); err != nil {
				return err
			}
			if status == "paid" {
				_, _, err := links.PaidNowTx(ctx, tx, seller, *o.InvoiceID, "other")
				return err
			}
		}
		over = o.Pay.By == nil || !time.Now().Before(*o.Pay.By)
		l, err := links.GetTx(ctx, tx, o.LinkID)
		if errors.Is(err, links.ErrNotFound) {
			ended = true
			return nil
		}
		ended = err == nil && l.State != links.Active
		return err
	}); err != nil || !over {
		return err
	}
	if ended {
		// Neither side reaches the other any more: each is closed on its own.
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{o.Buyer}, func(tx pgx.Tx) error {
			return links.CloseMineTx(ctx, tx, o.Buyer, o.Purchase)
		}); err != nil {
			return err
		}
		return db.InTenantTxRetry(ctx, s.Store.Pool, []uuid.UUID{seller}, false, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `UPDATE link_orders SET unpaid_at = now(), updated_at = now() WHERE order_id = $1`, id); err != nil {
				return err
			}
			return s.cancelToPayTx(ctx, tx, seller, o, true, actor)
		})
	}
	told, err := s.closeToPay(ctx, o.Buyer, o.Purchase, true, by, actor, nil)
	if err != nil {
		return err
	}
	s.tellOrder(ctx, told, links.StepIn{})
	return nil
}

// --- money going back ---

// refundUnknownFor is how long a refund whose end the wallet never said is
// asked for again under the same key; then the seller looks and settles it
// by hand, as the key may no longer be known.
const refundUnknownFor = 20 * time.Hour

// refundWalletsOf are the seller's and the buyer's Taskiem wallets and
// whether money can go from one to the other: both are open, of the same
// mode.
func (s *Server) refundWalletsOf(ctx context.Context, seller, buyer uuid.UUID) (from, to string, ok bool, err error) {
	read := func(t uuid.UUID) (id, mode string, err error) {
		err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t}, func(tx pgx.Tx) error {
			err := tx.QueryRow(ctx, `SELECT COALESCE(wallet_id, ''), mode FROM receive_money WHERE tenant_id = $1 AND environment = 'prod'`, t).Scan(&id, &mode)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		})
		return id, mode, err
	}
	from, m1, err := read(seller)
	if err != nil {
		return "", "", false, err
	}
	to, m2, err := read(buyer)
	return from, to, err == nil && from != "" && to != "" && from != to && m1 == m2, err
}

// sendOrderRefund is the worker's: money a linked buyer paid for an order
// then cancelled goes back from the seller's Taskiem wallet to the
// buyer's, at once and free. Too little in the seller's wallet, it waits
// for more and goes by itself; with no wallet to wallet way, the seller is
// asked to send it back. Asked again after an answer that never came, it
// is asked under the same key: it goes once.
func (s *Server) sendOrderRefund(ctx context.Context, seller, id uuid.UUID) error {
	var r links.OrderRefund
	open := false
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		if r, err = links.RefundTx(ctx, tx, id); err != nil && !errors.Is(err, links.ErrNotFound) {
			return err
		}
		if open = err == nil && (r.Status == stock.RefundDue || r.Status == stock.RefundShort); open {
			return nil
		}
		return links.Undue(ctx, tx, seller, "refund", id)
	}); err != nil || !open {
		return err
	}
	hold := func(status string, short int64) error {
		news := false
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
			var err error
			news, err = links.HoldRefundTx(ctx, tx, r, status, short)
			return err
		}); err != nil {
			return err
		}
		if news {
			s.tellRefundWaits(ctx, r, status, short)
		}
		return nil
	}
	from, to, can, err := s.refundWalletsOf(ctx, seller, r.Buyer)
	if err != nil {
		return err
	}
	rails := s.accountRails()
	var rl invoicing.Rail
	if can = can && rails != nil; can {
		rl, err = rails.ResolveChannel(ctx, seller, "iswallet/"+secrets.PlatformName, "pay_wallet")
		if err != nil && !errors.Is(err, invoicing.ErrNoRail) {
			return err
		}
		can = err == nil && rl.Maps("pay_wallet")
	}
	if !can {
		if r.Asked && time.Since(*r.AskedAt) < refundUnknownFor {
			return errors.New("the wallet a refund went from cannot be asked how it ended just now")
		}
		return hold(stock.RefundByHand, 0)
	}
	if !r.Asked {
		if have, ok := s.payBalance(ctx, seller, rl); ok && have < r.AmountKobo {
			return hold(stock.RefundShort, r.AmountKobo-max(have, 0))
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error { return links.AskRefundTx(ctx, tx, id) }); err != nil {
			return err
		}
		now := time.Now()
		r.Asked, r.AskedAt = true, &now
	}
	in := map[string]any{"source": from, "wallet_id": to, "amount_kobo": r.AmountKobo, "currency": "NGN", "narration": "Refund for order " + r.Reference}
	out, err := rails.Call(ctx, seller, rl, "pay_wallet", in,
		effects.KeyInput{TenantID: seller.String(), Seed: "order-refund:" + id.String(), StepID: "refund", AttemptGroup: r.Attempt})
	switch {
	case err != nil && strings.Contains(err.Error(), "INSUFFICIENT_FUNDS"):
		have, _ := s.payBalance(ctx, seller, rl)
		return hold(stock.RefundShort, max(r.AmountKobo-max(have, 0), 1))
	case errors.Is(err, effects.ErrFatal):
		// The wallet refused it for good (one of them is closed or held):
		// nothing moved.
		s.warn("links: a wallet refused an order's refund; the seller is asked to send it", "tenant", seller, "refund", id, "err", err)
		return hold(stock.RefundByHand, 0)
	case err != nil:
		if time.Since(*r.AskedAt) >= refundUnknownFor {
			s.warn("links: an order's refund never said how it ended; the seller is asked to look", "tenant", seller, "refund", id, "err", err)
			return hold(stock.RefundByHand, 0)
		}
		return err
	}
	e, ok := moneylog.FromPayout(runtime.WalletTransferChannel, in, out)
	if !ok {
		return errors.New("a refund's answer did not say it was made")
	}
	e.Kind, e.Corrects = "refund", r.Entry
	if err := db.InTenantTxRetry(ctx, s.Store.Pool, []uuid.UUID{seller}, false, func(tx pgx.Tx) error { return s.refundedTx(ctx, tx, r, e, to) }); err != nil {
		return err
	}
	// Both sides at once: the order, the bill, and the buyer's money in.
	if r.Invoice != nil {
		if _, err := s.mirrorInvoice(ctx, seller, *r.Invoice); err != nil {
			s.warn("links: the bill of an order refunded (the worker tries again)", "tenant", seller, "err", err)
		}
	}
	s.mirrorLinkedOrder(ctx, seller, r.Order)
	if _, err := s.walletTransfersInOf(ctx, seller); err != nil {
		s.warn("links: the buyer's line of a refund; the sweep tries again", "tenant", seller, "err", err)
	}
	return nil
}

// refundedTx records a refund that went, in the seller's scope: its money
// out, the payment it gave back counting for that much less and off the
// invoice, the invoice void, and the transfer for the buyer's own line.
func (s *Server) refundedTx(ctx context.Context, tx pgx.Tx, r links.OrderRefund, e moneylog.Entry, to string) error {
	// Locked in the order a payment takes them: its entry, the invoice,
	// the order.
	if r.Entry != nil {
		if err := moneylog.LockEntry(ctx, tx, *r.Entry); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `SELECT 1 FROM customer_invoices WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, r.Seller, r.Invoice); err != nil {
		return err
	}
	now, err := links.RefundTx(ctx, tx, r.ID)
	if err != nil || now.Status == stock.RefundSent {
		return err
	}
	out, _, err := s.moneyLog().RecordTx(ctx, tx, r.Seller, e)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO wallet_transfers_in (tenant_id, transfer_id, to_wallet, amount_kobo) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		r.Seller, e.Reference, to, r.AmountKobo); err != nil {
		return err
	}
	if err := links.RefundSentTx(ctx, tx, r, e.Reference); err != nil {
		return err
	}
	if r.Entry != nil {
		if err := s.matcher().TakeBackTx(ctx, tx, r.Seller, *r.Entry, out, r.AmountKobo, r.Invoice); err != nil {
			return err
		}
	}
	if r.Invoice == nil {
		return nil
	}
	x, err := s.Invoices.Get(ctx, tx, r.Seller, r.Invoice.String())
	if err != nil {
		return err
	}
	if x.Status != "paid" && x.Status != "void" {
		if _, err := s.Invoices.Void(ctx, tx, r.Seller, r.Invoice.String(), "Order "+r.Reference+" was cancelled and its money sent back", "system:link-orders"); err != nil {
			return err
		}
	}
	return invoicing.CloseAccounts(ctx, tx, r.Seller, r.Invoice, nil, "cancelled", "")
}

// refundLineTx explains the buyer's money in of an order's refund, in the
// buyer's scope: money back from a supplier, never a sale or a customer's.
func refundLineTx(ctx context.Context, tx pgx.Tx, buyer, entry uuid.UUID, from, order string) error {
	_, err := matching.ExplainTx(ctx, tx, buyer, entry, matching.Explain{Reason: matching.ReasonOther, Words: "Money back from a supplier",
		Note: from + ", order " + order}, "system:link-orders", time.Now())
	return err
}

// refundOfTransferTx is the order a wallet transfer of the seller in scope
// gave money back for ("" when it is no refund).
func refundOfTransferTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, transfer string) (string, error) {
	var ref string
	err := tx.QueryRow(ctx, `SELECT o.purchase_reference FROM link_refunds r JOIN link_orders o ON o.order_id = r.order_id
		WHERE r.tenant_id = $1 AND r.payout_ref = $2`, seller, transfer).Scan(&ref)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return ref, err
}

// retryRefunds sends a business's refunds waiting for money again at once:
// its wallet just got some.
func (s *Server) retryRefunds(ctx context.Context, seller uuid.UUID) {
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		_, err := links.RetryRefundsTx(ctx, tx, seller)
		return err
	}); err != nil {
		s.warn("links: refunds waiting for money (the worker tries again)", "tenant", seller, "err", err)
	}
}

// tellRefundWaits tells the seller that an order's refund waits for it:
// money to add to its wallet, or the refund to send itself. In its own
// conversation and to its own people only; the buyer hears of one sent by
// hand with its order.
func (s *Server) tellRefundWaits(ctx context.Context, r links.OrderRefund, status string, short int64) {
	event := "refund_short"
	if status == stock.RefundByHand {
		event = "refund_to_send"
	}
	s.background(ctx, "linked order refund", func(ctx context.Context) {
		var pay *stock.Pay
		_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{r.Seller}, func(tx pgx.Tx) error {
			o, err := links.GetOrderTx(ctx, tx, r.Order.String(), false)
			pay = o.Pay
			return err
		})
		amount := r.AmountKobo
		card := s.postCards(ctx, r.Link, cardSide{tenant: r.Seller, mine: true, card: links.DocCard{Doc: links.DocOrder, Event: event, Reference: r.Reference,
			ID: r.Order.String(), AmountKobo: &amount, Pay: pay}})
		s.tellHoldersSent(ctx, r.Seller, []string{PermStorefrontManage}, "order:"+r.Reference+":"+event, "/trade-orders/"+r.Order.String(),
			func(l lang.Tag) (string, string) {
				args := []string{"to", whatsapp.SafeText(r.BuyerName), "reference", r.Reference, "amount", storefront.FormatNaira(amount), "short", storefront.FormatNaira(short)}
				return tr(l, "order.link."+event+"_title", args...), tr(l, "order.link."+event, args...)
			}, nil, s.keepSent(ctx, r.Seller, r.Link, card))
	})
}

// payTold is what people are told of an order to be paid now: nil for any
// other order.
type payTold struct {
	amount string
	by     string
	pay    *stock.Pay
	buyer  string // its name, for the seller's side
}

// payNowTold reads an order's payment for what is told of it.
func (s *Server) payNowTold(ctx context.Context, t links.Told) *payTold {
	seller := t.FromTenant
	if sellerTold(t.Event) {
		seller = t.Tenant
	}
	var o links.Order
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		o, err = links.GetOrderTx(ctx, tx, t.Order.String(), false)
		return err
	}); err != nil || o.Pay == nil {
		return nil
	}
	x := &payTold{pay: o.Pay, buyer: o.BuyerName, amount: storefront.FormatNaira(orderTotal(o.Lines) + o.DeliveryKobo)}
	if r := o.Pay.Refund; r != nil {
		x.amount = storefront.FormatNaira(r.AmountKobo)
	}
	if o.Pay.By != nil {
		x.by = o.Pay.By.In(storefront.Lagos).Format("2 Jan, 15:04")
	}
	return x
}

// words is the message an event is told with, for an order to be paid now.
func (x *payTold) words(event, words string) string {
	if x == nil {
		return words
	}
	refund := x.pay.Refund
	switch {
	case event == links.StepAccept && x.pay.PaidAt == nil:
		return "order.link.to_pay"
	case event == "auto_accepted":
		return "order.link.auto_accepted_to_pay"
	case event == "cancel_agreed" && refund != nil:
		return "order.link.cancel_agreed_paid"
	case event == links.StepCancel && refund != nil:
		return "order.link.cancel_paid"
	case event == "refunded" && refund != nil && refund.ByHand:
		return "order.link.refunded_by_hand"
	}
	return words
}

// title is the notification's title for the words told: a cancel's own,
// paid or not.
func (x *payTold) title(words string) string {
	switch words {
	case "order.link.cancel_agreed_paid":
		return "order.link.cancel_agreed_title"
	case "order.link.cancel_paid":
		return "order.link.cancel_title"
	}
	return words + "_title"
}

func (x *payTold) args(args ...string) []string {
	if x == nil {
		return args
	}
	return append(args, "amount", x.amount, "by", x.by)
}

// tellPayNowOther tells the side that did not act of what is news to both:
// the seller that its order is paid, or its refund went; the buyer that
// its order was not paid in time.
func (s *Server) tellPayNowOther(ctx context.Context, t links.Told, x *payTold) {
	if x == nil || !payNowNews(t.Event) || t.Event == "refund_by_hand" {
		return // the seller is asked to send that one itself (tellRefundWaits)
	}
	words, link, perms, name := "order.link."+t.Event+"_seller", "/trade-orders/"+t.Order.String(), []string{PermOrders}, x.buyer
	if sellerTold(t.Event) {
		words, link, perms = "order.link."+t.Event+"_buyer", "/purchases/"+t.Purchase.String(), []string{PermStorefrontManage}
		_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.Tenant}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, t.Tenant).Scan(&name)
		})
	}
	if t.Event == "refunded" && x.pay.Refund != nil && x.pay.Refund.ByHand {
		return // it sent it itself
	}
	s.tellHolders(ctx, t.FromTenant, perms, "order:"+t.Reference+":"+t.Event, link, func(l lang.Tag) (string, string) {
		return tr(l, words+"_title", x.args("from", name, "reference", t.Reference)...),
			tr(l, words, x.args("from", whatsapp.SafeText(name), "reference", t.Reference)...)
	})
}
