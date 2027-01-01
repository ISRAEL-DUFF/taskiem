package api

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/effects"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/payouts"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/receipts"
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
// and money that came after it was cancelled. And its orders, of one
// cancelled unpaid by whichever path (its invoice goes with it), and of one
// whose money the seller sent back itself.
func WirePayNow(inv *invoicing.Invoices, orders *storefront.Orders, cipher pii.Cipher) {
	inv.Counted = invoicing.ChainCounted(inv.Counted, payNowCounted)
	inv.Undone = invoicing.ChainUndone(inv.Undone, payNowUndone(inv))
	inv.Late = links.LateMoneyTx
	if orders == nil {
		return
	}
	orders.ToPayCancelled = func(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID, actor string) error {
		return voidToPayTx(ctx, tx, inv, tenant, order, actor)
	}
	orders.HandRefunded = func(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID, actor string) error {
		return handRefundedTx(ctx, tx, inv, cipher, tenant, order, actor)
	}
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

func payNowUndone(inv *invoicing.Invoices) func(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x invoicing.Invoice, part uuid.UUID, by string) error {
	return func(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x invoicing.Invoice, part uuid.UUID, by string) error {
		// (Money given back for what did not come: the rest is counted again
		// in the same transaction, and the order stays paid.)
		if x.Status == "paid" || ctx.Value(partBackKey{}) != nil {
			return nil
		}
		var entry *uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT entry_id FROM customer_invoice_payments WHERE tenant_id = $1 AND id = $2`, tenant, part).Scan(&entry); err != nil {
			return err
		}
		id, ok, err := links.PayNowOf(ctx, tx, tenant, x.ID)
		if err != nil {
			return err
		}
		if !ok {
			// Of an order paid later: what of it was still to go back for what
			// did not come is only never owed now.
			order, missing, err := links.MissingUndoneTx(ctx, tx, tenant, x.ID, entry)
			if err != nil || missing <= 0 {
				return err
			}
			if _, _, err := lessMissingTx(ctx, tx, inv, tenant, x.ID, order, missing, by); err != nil {
				return err
			}
			return links.MissingOffTx(ctx, tx, order, missing)
		}
		closed, missing, err := links.UnpaidAgainTx(ctx, tx, tenant, x.ID, entry)
		if err != nil {
			return err
		}
		if missing > 0 {
			// What did not come was to go back; now it is only never owed.
			if _, _, err := lessMissingTx(ctx, tx, inv, tenant, x.ID, id, missing, by); err != nil {
				return err
			}
			return links.MissingOffTx(ctx, tx, id, missing)
		}
		if !closed {
			return nil
		}
		// Of a cancelled order: nothing is to be paid of it any more.
		return voidToPayTx(ctx, tx, inv, tenant, id, by)
	}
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
			return s.cancelToPayTx(ctx, tx, t.Tenant, o, actor)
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
// paid, in its scope: its invoice goes with it (voidToPayTx).
func (s *Server) cancelToPayTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID, o links.Order, actor string) error {
	_, _, err := s.Orders.DecideTx(ctx, tx, seller, o.OrderReference, links.DecideCancel, "", actor)
	return err
}

// voidToPayTx voids the invoice of an order cancelled before it was paid,
// and closes the account numbers given for it: money that still comes goes
// back by itself (links.LateMoneyTx). Refused while the buyer's "I have
// paid" waits for the seller's word: the money may be with it.
func voidToPayTx(ctx context.Context, tx pgx.Tx, inv *invoicing.Invoices, seller, order uuid.UUID, actor string) error {
	var ref string
	var invoice *uuid.UUID
	var unpaid bool
	if err := tx.QueryRow(ctx, `SELECT purchase_reference, invoice_id, unpaid_at IS NOT NULL FROM link_orders WHERE tenant_id = $1 AND order_id = $2`, seller, order).
		Scan(&ref, &invoice, &unpaid); err != nil {
		return err
	}
	if invoice == nil {
		return links.Undue(ctx, tx, seller, "invoice", order)
	}
	if claimed, err := links.ClaimedTx(ctx, tx, seller, *invoice); err != nil {
		return err
	} else if claimed {
		return fmt.Errorf("%w: they say they have paid for %s. Say whether the money came first", storefront.ErrDecision, ref)
	}
	why := "Order " + ref + " was cancelled"
	if unpaid {
		why = "Order " + ref + " was not paid in time"
	}
	if _, err := inv.Void(ctx, tx, seller, invoice.String(), why, actor); err != nil {
		return err
	}
	return invoicing.CloseAccounts(ctx, tx, seller, invoice, nil, "cancelled", "")
}

// closeMine closes the buyer's side of an order still to be paid whose
// link ended, a payment only waiting for someone's approval withdrawn.
func (s *Server) closeMine(ctx context.Context, buyer, purchase uuid.UUID, actor string, audit func(tx pgx.Tx) error) error {
	for try := 0; ; try++ {
		err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{buyer}, func(tx pgx.Tx) error {
			if audit != nil {
				if err := audit(tx); err != nil {
					return err
				}
			}
			return links.CloseMineTx(ctx, tx, buyer, purchase)
		})
		if errors.Is(err, links.ErrPaying) && try == 0 {
			withdrew, werr := s.withdrawPayment(ctx, buyer, purchase, actor)
			if werr != nil {
				return werr
			}
			if withdrew {
				continue
			}
		}
		return err
	}
}

// closeEnded cancels an order still to be paid whose link ended, for the
// buyer: its own side, the seller's being out of its reach. The worker
// closes that one when its day to pay is over; nothing can be paid of it
// meanwhile. ok false when the link is there still.
func (s *Server) closeEnded(ctx context.Context, buyer, purchase uuid.UUID, actor string, audit func(tx pgx.Tx) error) (ok bool, err error) {
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{buyer}, func(tx pgx.Tx) error {
		var err error
		ok, err = links.EndedTx(ctx, tx, purchase)
		return err
	}); err != nil || !ok {
		return false, err
	}
	return true, s.closeMine(ctx, buyer, purchase, actor, audit)
}

// closeBuyers closes the buyer's side of an order the seller cancelled
// before it was paid, once their link ended: no mirror reaches it.
func (s *Server) closeBuyers(ctx context.Context, seller, id uuid.UUID) error {
	var o links.Order
	ended := false
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		if o, err = links.GetOrderTx(ctx, tx, id.String(), false); errors.Is(err, links.ErrNotFound) {
			return nil
		} else if err != nil || o.Pay == nil || o.Pay.PaidAt != nil || o.Status != links.OrderCancelled {
			return err
		}
		ended, err = links.LinkEndedTx(ctx, tx, o.LinkID)
		return err
	}); err != nil || !ended {
		return err
	}
	return s.closeMine(ctx, o.Buyer, o.Purchase, "system:link-orders", nil)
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
		ended, err = links.LinkEndedTx(ctx, tx, o.LinkID)
		return err
	}); err != nil || !over {
		return err
	}
	if ended {
		// Neither side reaches the other any more: each is closed on its own.
		if err := s.closeMine(ctx, o.Buyer, o.Purchase, actor, nil); err != nil {
			return err
		}
		return db.InTenantTxRetry(ctx, s.Store.Pool, []uuid.UUID{seller}, false, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `UPDATE link_orders SET unpaid_at = now(), updated_at = now() WHERE order_id = $1`, id); err != nil {
				return err
			}
			return s.cancelToPayTx(ctx, tx, seller, o, actor)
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
// asked for again under the same key; then the wallet's records say whether
// it went. With no answer from those either by refundGiveUp, the seller looks
// and settles it by hand.
const (
	refundUnknownFor = 20 * time.Hour
	refundGiveUp     = 72 * time.Hour
)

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
// asked to send it back. While Taskiem holds payments out of the seller's
// wallet, it waits too; one asked for before is only looked up then. Asked
// again after an answer that never came, it is asked under the same key: it
// goes once.
func (s *Server) sendOrderRefund(ctx context.Context, seller, id uuid.UUID) error {
	var r links.OrderRefund
	open, onHold := false, false
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error {
		var err error
		if r, err = links.RefundTx(ctx, tx, id); err != nil && !errors.Is(err, links.ErrNotFound) {
			return err
		}
		if open = err == nil && (r.Status == stock.RefundDue || r.Status == stock.RefundShort); open {
			if r.Entry == nil {
				return nil
			}
			// Payments out of the seller's wallet are on hold: no run's step
			// asks here, so this does. It goes by itself once they are not.
			held, err := payouts.Check(ctx, tx, seller, true)
			if err != nil || held == nil {
				return err
			}
			// It may have gone already: that is asked, and nothing is sent.
			if onHold = r.Asked; onHold {
				return nil
			}
			open = false
			return links.RefundLaterTx(ctx, tx, r)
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
	if r.Entry == nil {
		// Only recorded (cash): no money of the log's to send back.
		return hold(stock.RefundByHand, 0)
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
		if r.Asked && (onHold || time.Since(*r.AskedAt) < refundGiveUp) {
			return errors.New("the wallet a refund went from cannot be asked how it ended just now")
		}
		return hold(stock.RefundByHand, 0)
	}
	again := r.Asked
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
	key := effects.KeyInput{TenantID: seller.String(), Seed: "order-refund:" + id.String(), StepID: "refund", AttemptGroup: r.Attempt}
	var out map[string]any
	switch {
	case onHold:
		out, err = rails.Look(ctx, seller, rl, "pay_wallet", in, key)
		if errors.Is(err, connector.ErrNotFound) {
			return db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{seller}, func(tx pgx.Tx) error { return links.RefundUnaskedTx(ctx, tx, r) })
		}
		if err != nil {
			return fmt.Errorf("payments out are on hold, and what became of a refund asked for before is not known yet: %w", err)
		}
	case again:
		out, err = rails.CallAgain(ctx, seller, rl, "pay_wallet", in, key, *r.AskedAt)
	default:
		out, err = rails.Call(ctx, seller, rl, "pay_wallet", in, key)
	}
	if err != nil && !errors.Is(err, effects.ErrFatal) && time.Since(*r.AskedAt) >= refundUnknownFor {
		found, lost := rails.Look(ctx, seller, rl, "pay_wallet", in, key)
		switch {
		case lost == nil:
			out, err = found, nil
		case !errors.Is(lost, connector.ErrNotFound) && time.Since(*r.AskedAt) < refundGiveUp:
			return lost
		}
	}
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
	if r.Reason == links.RefundMissing {
		return partBackTx(ctx, tx, s.Invoices, s.matcher(), r, out)
	}
	if r.Entry != nil {
		if err := s.matcher().TakeBackTx(ctx, tx, r.Seller, *r.Entry, out, r.AmountKobo, r.Invoice); err != nil {
			return err
		}
	}
	if r.Invoice == nil {
		return nil
	}
	return closeRefundedTx(ctx, tx, s.Invoices, r)
}

// partBackKey marks a payment undone only to be counted again for less
// (partBackTx).
type partBackKey struct{}

// partBackTx puts a paid order's books right as money for what did not
// come goes back, in the seller's scope: the payment counts for that much
// less, and the invoice is that much smaller, so it stays paid; of an order
// nothing came of, void. out is the money out of a refund of an entry.
func partBackTx(ctx context.Context, tx pgx.Tx, inv *invoicing.Invoices, m *matching.Matcher, r links.OrderRefund, out uuid.UUID) error {
	if r.Invoice == nil {
		return nil
	}
	// The parts of the invoice it gives back of, as they are counted.
	rows, err := tx.Query(ctx, `SELECT p.id, p.payment_id, COALESCE(p.connection, ''), p.amount_kobo FROM customer_invoice_payments p
		WHERE p.tenant_id = $1 AND p.invoice_id = $2 AND p.entry_id IS NOT DISTINCT FROM $3 AND p.undoes IS NULL
		  AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id) ORDER BY p.created_at, p.id`, r.Seller, *r.Invoice, r.Entry)
	if err != nil {
		return err
	}
	type part struct {
		id            uuid.UUID
		payment, conn string
		kobo          int64
	}
	parts, err := pgx.CollectRows(rows, func(x pgx.CollectableRow) (part, error) {
		var p part
		return p, x.Scan(&p.id, &p.payment, &p.conn, &p.kobo)
	})
	if err != nil {
		return err
	}
	var paid int64
	for _, p := range parts {
		paid += p.kobo
	}
	// It came, so its day to pay is over: what is undone here is an invoice
	// that can be made less, not one waiting for its first payment.
	if _, err := tx.Exec(ctx, `UPDATE customer_invoices SET pay_by = NULL WHERE tenant_id = $1 AND id = $2`, r.Seller, *r.Invoice); err != nil {
		return err
	}
	again := context.WithValue(ctx, partBackKey{}, true)
	if r.Entry != nil {
		if err := m.TakeBackTx(again, tx, r.Seller, *r.Entry, out, r.AmountKobo, r.Invoice); err != nil {
			return err
		}
	} else if err := undoRecordedTx(again, tx, inv, r.Seller, *r.Invoice); err != nil {
		return err
	}
	if _, _, err := lessMissingTx(ctx, tx, inv, r.Seller, *r.Invoice, r.Order, r.AmountKobo, "system:link-orders"); err != nil {
		return err
	}
	if left := paid - r.AmountKobo; left > 0 && len(parts) > 0 {
		p := parts[0]
		k, err := inv.CountPayment(ctx, tx, r.Seller, r.Invoice.String(), invoicing.PaymentIn{AmountKobo: left, PaymentID: p.payment, EntryID: r.Entry,
			Connection: p.conn, How: "exact", By: "system:link-orders", Again: true})
		if err != nil {
			return err
		}
		if r.Entry != nil {
			if err := matching.DecidedTx(ctx, tx, r.Seller, *r.Entry); err != nil {
				return err
			}
		}
		if err := receipts.ToldTx(ctx, tx, r.Seller, k.PaymentID); err != nil {
			return err
		}
	}
	// The refund's own words say it: nobody is told of a receipt voided, and
	// of another in its place.
	for _, p := range parts {
		if err := receipts.ToldTx(ctx, tx, r.Seller, p.id); err != nil {
			return err
		}
	}
	return nil
}

// lessMissingTx takes what did not come off an order's invoice, in the
// seller's scope; the whole of it, and the invoice is void. It answers the
// invoice, and whether what is left of it is paid by it.
func lessMissingTx(ctx context.Context, tx pgx.Tx, inv *invoicing.Invoices, seller, invoice, order uuid.UUID, kobo int64, actor string) (invoicing.Invoice, bool, error) {
	var ref string
	if err := tx.QueryRow(ctx, `SELECT purchase_reference FROM link_orders WHERE tenant_id = $1 AND order_id = $2`, seller, order).Scan(&ref); err != nil {
		return invoicing.Invoice{}, false, err
	}
	x, err := inv.Get(ctx, tx, seller, invoice.String())
	if err != nil || x.Status == "void" {
		return x, false, err
	}
	if x.TotalKobo-kobo < 100 {
		if x, err = inv.Void(ctx, tx, seller, invoice.String(), "Nothing of order "+ref+" came", actor); err != nil {
			return x, false, err
		}
		return x, false, invoicing.CloseAccounts(ctx, tx, seller, &invoice, nil, "cancelled", "")
	}
	a, err := inv.Amend(ctx, tx, seller, invoice.String(), invoicing.AmendmentIn{Kind: invoicing.AmendDiscount,
		Description: "Did not come: " + ref, AmountKobo: kobo, Reason: "Not all of order " + ref + " came"}, actor)
	return a.Invoice, a.Became, err
}

// handRefundedTx records the money of a cancelled order the seller sent
// back itself, in its scope, what of it had not gone by itself: out of its
// money (it left its bank, or its till), the payment it gave back counting
// for that much less and off the invoice, the invoice void. Of money for
// what did not come, what goes from its wallet by itself still does, when
// some of it cannot.
func handRefundedTx(ctx context.Context, tx pgx.Tx, inv *invoicing.Invoices, cipher pii.Cipher, seller, order uuid.UUID, actor string) error {
	rows, err := tx.Query(ctx, `SELECT id FROM link_refunds WHERE order_id = $1 AND (status = 'by_hand' OR status = 'short'
		AND (reason <> 'missing' OR NOT EXISTS (SELECT 1 FROM link_refunds h WHERE h.order_id = $1 AND h.status = 'by_hand'))) ORDER BY created_at, id`, order)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	log := inv.MoneyLog
	if log == nil {
		log = &moneylog.Log{Pool: inv.Pool, PII: cipher}
	}
	m := &matching.Matcher{Invoices: inv, PII: cipher}
	var r links.OrderRefund
	for _, id := range ids {
		if r, err = links.RefundTx(ctx, tx, id); err != nil {
			return err
		}
		if err := links.RefundSentTx(ctx, tx, r, ""); err != nil {
			return err
		}
		if r.Entry == nil {
			// Only recorded, with no money of the log's: nothing to take out.
			if r.Reason == links.RefundMissing {
				if err := partBackTx(ctx, tx, inv, m, r, uuid.Nil); err != nil {
					return err
				}
			} else if r.Invoice != nil {
				if err := undoRecordedTx(ctx, tx, inv, seller, *r.Invoice); err != nil {
					return err
				}
			}
			continue
		}
		channel := "bank"
		if err := tx.QueryRow(ctx, `SELECT CASE WHEN kind = 'cash' THEN 'cash' ELSE 'bank' END FROM money_entries WHERE tenant_id = $1 AND id = $2`, seller, *r.Entry).Scan(&channel); err != nil {
			return err
		}
		now, amount := time.Now(), r.AmountKobo
		out, _, err := log.RecordTx(ctx, tx, seller, moneylog.Entry{Direction: "out", Kind: "refund", Status: "settled", Channel: channel, Reference: "order-refund:" + r.ID.String(),
			AmountKobo: &amount, OccurredAt: &now, Source: "entered", EnteredBy: actor, Corrects: r.Entry, Description: "Refund for order " + r.Reference})
		if err != nil {
			return err
		}
		if r.Reason == links.RefundMissing {
			err = partBackTx(ctx, tx, inv, m, r, out)
		} else {
			err = m.TakeBackTx(ctx, tx, seller, *r.Entry, out, r.AmountKobo, r.Invoice)
		}
		if err != nil {
			return err
		}
	}
	if r.Invoice == nil || r.Reason == links.RefundMissing {
		return nil
	}
	return closeRefundedTx(ctx, tx, inv, r)
}

// undoRecordedTx takes the payments of an invoice that name no money of the
// log off it.
func undoRecordedTx(ctx context.Context, tx pgx.Tx, inv *invoicing.Invoices, seller, invoice uuid.UUID) error {
	rows, err := tx.Query(ctx, `SELECT p.id FROM customer_invoice_payments p WHERE p.tenant_id = $1 AND p.invoice_id = $2 AND p.entry_id IS NULL AND p.undoes IS NULL
		AND NOT EXISTS (SELECT 1 FROM customer_invoice_payments u WHERE u.undoes = p.id) ORDER BY p.created_at DESC, p.id`, seller, invoice)
	if err != nil {
		return err
	}
	parts, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, p := range parts {
		if _, err := inv.UndoPayment(ctx, tx, seller, invoice.String(), p, "system:reversal"); err != nil {
			return err
		}
	}
	return nil
}

// closeRefundedTx voids the invoice of a cancelled order whose money went
// back, unless some of its money still has to go, and closes its account
// numbers.
func closeRefundedTx(ctx context.Context, tx pgx.Tx, inv *invoicing.Invoices, r links.OrderRefund) error {
	x, err := inv.Get(ctx, tx, r.Seller, r.Invoice.String())
	if err != nil {
		return err
	}
	if x.Status != "paid" && x.Status != "void" {
		if _, err := inv.Void(ctx, tx, r.Seller, r.Invoice.String(), "Order "+r.Reference+" was cancelled and its money sent back", "system:link-orders"); err != nil {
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
		if _, err := links.RetryRefundsTx(ctx, tx, seller); err != nil {
			return err
		}
		// And those of what was paid in its app (person_apps_refunds.go).
		_, err := tx.Exec(ctx, `UPDATE app_payment_refunds SET next_at = now() WHERE tenant_id = $1 AND state = 'short'`, seller)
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
	words := "order.link." + event
	if r.Reason == links.RefundMissing {
		words += "_missing"
	}
	s.background(ctx, "linked order refund", func(ctx context.Context) {
		var o links.Order
		_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{r.Seller}, func(tx pgx.Tx) error {
			var err error
			o, err = links.GetOrderTx(ctx, tx, r.Order.String(), false)
			return err
		})
		amount := r.AmountKobo
		card := s.postCards(ctx, r.Link, cardSide{tenant: r.Seller, mine: true, card: links.DocCard{Doc: links.DocOrder, Event: event, Reference: r.Reference,
			ID: r.Order.String(), AmountKobo: &amount, Pay: o.Pay, Later: o.Later}})
		tellCtx := ctx
		if look, ok := orderLook(words, orderPush{from: r.BuyerName, amount: storefront.FormatNaira(amount), short: storefront.FormatNaira(short), reference: r.Reference,
			face: o.Buyer, link: "/trade-orders/" + r.Order.String()}); ok {
			tellCtx = withLook(ctx, look)
		}
		s.tellHoldersSent(tellCtx, r.Seller, []string{PermStorefrontManage}, "order:"+r.Reference+":"+event, "/trade-orders/"+r.Order.String(),
			func(l lang.Tag) (string, string) {
				args := []string{"to", whatsapp.SafeText(r.BuyerName), "reference", r.Reference, "amount", storefront.FormatNaira(amount), "short", storefront.FormatNaira(short)}
				return tr(l, "order.link."+event+"_title", args...), tr(l, words, args...)
			}, nil, s.keepSent(ctx, r.Seller, r.Link, card))
	})
}

// payTold is what people are told of an order to be paid now, or of the money
// going back of one paid later (pay then holds only its refund): nil for any
// other order.
type payTold struct {
	amount string
	by     *time.Time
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
	}); err != nil || o.Pay == nil && o.Refund() == nil {
		return nil
	}
	x := &payTold{pay: o.Pay, buyer: o.BuyerName, amount: storefront.FormatNaira(orderTotal(o.Lines) + o.DeliveryKobo)}
	if x.pay == nil {
		x.pay = &stock.Pay{How: stock.PayLater, Refund: o.Refund()}
	}
	if r := o.Refund(); r != nil {
		x.amount = storefront.FormatNaira(r.AmountKobo)
	}
	x.by = x.pay.By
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
	case event == "confirmed" && x.pay.How == stock.PayNow && x.pay.PaidAt == nil:
		return "order.link.confirmed_to_pay"
	case event == "cancel_agreed" && refund != nil:
		return "order.link.cancel_agreed_paid"
	case event == links.StepCancel && refund != nil:
		return "order.link.cancel_paid"
	case event == "refunded" && refund != nil && refund.Missing && refund.ByHand:
		return "order.link.refunded_missing_by_hand"
	case event == "refunded" && refund != nil && refund.Missing:
		return "order.link.refunded_missing"
	case event == "refund_by_hand" && refund != nil && refund.Missing:
		return "order.link.refund_by_hand_missing"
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
	case "order.link.refunded_missing_by_hand":
		return "order.link.refunded_by_hand_title"
	case "order.link.refunded_missing":
		return "order.link.refunded_title"
	case "order.link.refund_by_hand_missing":
		return "order.link.refund_by_hand_title"
	}
	return words + "_title"
}

// missingBack is whether what an event tells the buyer goes with money
// coming back for what did not come: fewer delivered, or its count agreed.
func (x *payTold) missingBack(event string) bool {
	return x != nil && (event == links.StepDelivered || event == links.StepAgree) && x.pay.Refund != nil && x.pay.Refund.Missing && x.pay.Refund.Status != stock.RefundSent
}

// push adds what is paid, and by when, to what a phone's notification says.
func (x *payTold) push(p orderPush) orderPush {
	if x != nil {
		p.amount = x.amount
		if x.by != nil {
			p.by = soonWords(lang.EN, *x.by)
		}
	}
	return p
}

func (x *payTold) args(l lang.Tag, args ...string) []string {
	if x == nil {
		return args
	}
	by := ""
	if x.by != nil {
		by = soonWords(l, *x.by)
	}
	return append(args, "amount", x.amount, "by", by)
}

// tellPayNowOther tells the side that did not act of what is news to both:
// the seller that its order is paid, or its refund went; the buyer that
// its order was not paid in time.
func (s *Server) tellPayNowOther(ctx context.Context, t links.Told, x *payTold) {
	if x == nil || !payNowNews(t.Event) || t.Event == "refund_by_hand" {
		return // the seller is asked to send that one itself (tellRefundWaits)
	}
	words, link, perms, name := "order.link."+t.Event+"_seller", "/trade-orders/"+t.Order.String(), []string{PermOrders}, x.buyer
	seller := t.FromTenant
	if sellerTold(t.Event) {
		words, link, perms = "order.link."+t.Event+"_buyer", "/purchases/"+t.Purchase.String(), []string{PermStorefrontManage}
		seller = t.Tenant
		_ = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{t.Tenant}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, t.Tenant).Scan(&name)
		})
	}
	if t.Event == "refunded" && x.pay.Refund != nil && x.pay.Refund.ByHand {
		return // it sent it itself
	}
	title := words + "_title"
	if t.Event == "refunded" && x.pay.Refund != nil && x.pay.Refund.Missing {
		words = "order.link.refunded_missing_seller"
	}
	if look, ok := orderLook(words, x.push(orderPush{from: name, what: s.orderWhat(ctx, seller, t.Order), reference: t.Reference, face: t.Tenant, link: link})); ok {
		ctx = withLook(ctx, look)
	}
	s.tellHolders(ctx, t.FromTenant, perms, "order:"+t.Reference+":"+t.Event, link, func(l lang.Tag) (string, string) {
		return tr(l, title, x.args(l, "from", name, "reference", t.Reference)...),
			tr(l, words, x.args(l, "from", whatsapp.SafeText(name), "reference", t.Reference)...)
	})
}
