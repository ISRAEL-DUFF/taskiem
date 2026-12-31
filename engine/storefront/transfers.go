package storefront

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/moneylog"
)

// Pay by bank transfer (docs/spec/iswallet-account-numbers.md N3). An
// order or booking waiting for its payment gets a one-time account number
// on the business's rail when the customer asks for one on its status
// page: the invoices' accounts (engine/invoicing), holding the order. A
// payment into it is counted towards the order exactly, by the matcher
// (the rail's event) or the invoices' checker (a rail that can be asked),
// along the path a card payment takes (CountPayment). A form whose
// connection is another rail than Paystack takes payment this way only.
// Such an order is refunded by hand: Taskiem cannot send money back on
// those rails, so the owner does from their bank and marks it refunded.

// IssueTransfer asks the business's rail for a one-time account number
// for an order: on connection (the form's, as connector/name), for
// amountKobo, valid for about minutes.
type IssueTransfer func(ctx context.Context, tenant, order uuid.UUID, connection string, amountKobo int64, description string, payer map[string]any, minutes int) error

// The least time an account number leaves a customer to pay, by kind: an
// order's hold is lengthened to it, a booking's slot held at least this.
const (
	transferOrderMinutes   = 60
	transferBookingMinutes = 30
)

// TransferRequested issues the account number a status page asked for:
// for an order still waiting for its payment, lengthening its hold so the
// customer has time to pay, on the form's connection.
func (o *Orders) TransferRequested(ctx context.Context, tenant, order uuid.UUID) error {
	if o.IssueTransfer == nil {
		return errors.New("storefront: account numbers are not set up on this server")
	}
	var ord Order
	var connection string
	var minutes int
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		ord, err = scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, order))
		if err != nil {
			return err
		}
		now := o.now()
		// A later step (a balance), or the rest after a deposit: no time to
		// pay it by, so nothing of the order's is lengthened.
		later := ord.Status != "awaiting_payment" && (ord.PayToKobo != nil || ord.RestOwed()) && ord.Matchable()
		if !later && (ord.Status != "awaiting_payment" || ord.ExpiresAt != nil && !ord.ExpiresAt.After(now)) {
			return fmt.Errorf("%w: %s is not waiting for its payment", ErrDecision, ord.Reference)
		}
		if err := tx.QueryRow(ctx, `SELECT COALESCE(options->>'connection', '') FROM storefront_actions WHERE storefront_id = $1 AND id = $2`,
			ord.storefront, ord.action).Scan(&connection); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		least := transferOrderMinutes
		if ord.Kind == "booking" {
			least = transferBookingMinutes
		}
		until := now.Add(time.Duration(least) * time.Minute)
		if !later && ord.ExpiresAt != nil && ord.ExpiresAt.After(until) {
			until = *ord.ExpiresAt
		}
		minutes = int(math.Ceil(until.Sub(now).Minutes()))
		if !later && (ord.ExpiresAt == nil || until.After(*ord.ExpiresAt)) {
			if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET expires_at = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, ord.ID, until); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE storefront_claims SET expires_at = $2 WHERE reference = $1 AND expires_at IS NOT NULL`, ord.Reference, until); err != nil {
				return err
			}
		}
		return o.open(ctx, tx, tenant, &ord)
	})
	if err != nil {
		return err
	}
	what := "Order "
	if ord.Kind == "booking" {
		what = "Booking "
	}
	payer := map[string]any{"name": ord.Customer.Name, "email": o.payerEmail(ord.Customer, ord.Reference)}
	if ord.Customer.Phone != "" {
		payer["phone"] = ord.Customer.Phone
	}
	return o.IssueTransfer(ctx, tenant, ord.ID, checkoutChannel(connection), ord.AskedKobo(), what+ord.Reference, payer, minutes)
}

// TransferReceived counts a payment the rail confirmed into an order's
// account number (the invoices' checker found it), as the matcher counts
// the rail's event: one money log entry and one match whichever is first.
// Money for an order that had closed goes on it all the same (payOrder); a
// payment it can no longer take (paid by other money) stays in the money
// log for a person, and the business is told (NotCounted).
func (o *Orders) TransferReceived(ctx context.Context, tenant, order uuid.UUID, paymentID, channel string, amount int64, account uuid.UUID) error {
	var c Counted
	var reference string
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT reference FROM storefront_orders WHERE tenant_id = $1 AND id = $2`, tenant, order).Scan(&reference); err != nil {
			return err
		}
		in := PaymentIn{AmountKobo: amount, How: "exact", By: "system:" + channel, Reasons: []string{"paid into the account number given for this order"}, Account: &account}
		if o.MoneyLog != nil {
			id, _, err := o.MoneyLog.RecordTx(ctx, tx, tenant, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: channel,
				Reference: paymentID, Event: "payment.received", AmountKobo: &amount, Source: "lookup"})
			if err != nil {
				return err
			}
			in.EntryID = &id
		}
		var err error
		c, err = o.CountPayment(ctx, tx, tenant, reference, in)
		return err
	})
	if errors.Is(err, ErrDecision) {
		o.log().Warn("storefront: a transfer for an order was not counted", "order", order, "err", err)
		o.NotCounted(ctx, tenant, reference, amount)
		return nil
	}
	if err != nil {
		return err
	}
	return o.Paid(ctx, tenant, c)
}

// statusLinkFor answers a payment link for an order paid by transfer: its
// status page, where the customer gets the account number.
func (o *Orders) statusLinkFor(ctx context.Context, tenant uuid.UUID, ord Order) (map[string]any, error) {
	var link string
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		link, err = o.linkOf(ctx, tx, tenant, ord)
		return err
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"reference": ord.Reference, "url": link, "total": FormatNaira(ord.AskedKobo())}, nil
}

// refundByHandNote is what a refund_due order paid by transfer says.
func refundByHandNote(ord Order) string {
	if ord.PaidInShares || ord.PaidAt == nil {
		return "Paid in parts (" + FormatNaira(ord.RefundKobo()) + ") before it closed: send each part back to whoever paid it from your bank " +
			"(the money log has each payment), then mark it refunded."
	}
	how := "by bank transfer"
	if ord.PaidBy != "transfer" {
		how = "with money matched to it, not through its card page"
	}
	return "Paid " + how + ": send " + FormatNaira(ord.RefundKobo()) + " back to the customer from your bank, then mark it refunded."
}

// askRefundByHand leaves a refund_due order with the note saying how to
// refund it, and answers ErrRefundByHand with the same words.
func (o *Orders) askRefundByHand(ctx context.Context, tenant uuid.UUID, ord Order) error {
	note := refundByHandNote(ord)
	if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE storefront_orders SET note = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2 AND status = 'refund_due'`, tenant, ord.ID, note)
		return err
	}); err != nil {
		return err
	}
	return fmt.Errorf("%w: %s %s", ErrRefundByHand, ord.Reference, strings.ToLower(note[:1])+note[1:])
}

// MarkRefunded records that the owner sent a refund_due order's money back
// themselves (an order paid by transfer, or any they chose to refund by
// hand), and tells the customer. A second call on a refunded order
// reports it.
func (o *Orders) MarkRefunded(ctx context.Context, tenant uuid.UUID, reference, actor, note string) (Order, error) {
	note = strings.TrimSpace(note)
	if len([]rune(note)) > 300 {
		return Order{}, fmt.Errorf("%w: a note is up to 300 characters", ErrInvalid)
	}
	var ord Order
	marked := false
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		ord, err = scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND reference = $2 FOR UPDATE`, tenant, reference))
		if err != nil {
			return err
		}
		switch ord.Status {
		case "refunded":
			return o.open(ctx, tx, tenant, &ord)
		case "refund_due":
		case "completed":
			// A linked business's paid order, not all of which came: that
			// part's money is sent, and the order stays delivered.
			waits, err := missingWaitsTx(ctx, tx, ord)
			if err != nil {
				return err
			}
			if !waits {
				return fmt.Errorf("%w: %s is not waiting for a refund", ErrDecision, reference)
			}
			if err := o.tradeRefundedTx(ctx, tx, tenant, ord.ID, actor); err != nil {
				return err
			}
			marked = true
			if err := audit(ctx, tx, tenant, "storefront.refunded", reference, map[string]any{"by": actor, "by_hand": true, "missing": true}); err != nil {
				return err
			}
			return o.open(ctx, tx, tenant, &ord)
		default:
			return fmt.Errorf("%w: %s is not waiting for a refund (%s)", ErrDecision, reference, strings.ReplaceAll(ord.Status, "_", " "))
		}
		if ord.Kind == "trade" {
			if err := o.tradeRefundedTx(ctx, tx, tenant, ord.ID, actor); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'refunded', refunded_at = now(), note = NULLIF($3, ''), updated_at = now()
			WHERE tenant_id = $1 AND id = $2`, tenant, ord.ID, note); err != nil {
			return err
		}
		ord.Status, ord.Note, marked = "refunded", note, true
		if err := audit(ctx, tx, tenant, "storefront.refunded", reference, map[string]any{"by": actor, "by_hand": true, "total_kobo": ord.RefundKobo()}); err != nil {
			return err
		}
		return o.open(ctx, tx, tenant, &ord)
	})
	// A linked business hears of it in its own Taskiem, with its order.
	if err != nil || !marked || ord.Kind == "trade" {
		return ord, err
	}
	err = o.tell(ctx, tenant, reference, lang.Default().Text(o.CustomerLanguage(ctx, tenant), "customer.refund_sent", "amount", FormatNaira(ord.RefundKobo()), "reference", reference),
		"refund:"+reference)
	return ord, err
}

// doorMinutes is how long a door payment's account number lasts: the
// rider waits at the door (dispatch D4).
const doorMinutes = 30

// DoorTransfer issues the one-time account number a customer pays into at
// the door (dispatch D4): for an order paid on delivery, not yet paid,
// with its rider there (arrived). A number still open for the amount is
// handed back rather than a new one made.
func (o *Orders) DoorTransfer(ctx context.Context, tenant, order uuid.UUID) error {
	if o.IssueTransfer == nil {
		return errors.New("storefront: account numbers are not set up on this server")
	}
	var ord Order
	var connection string
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		ord, err = scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND id = $2`, tenant, order))
		if err != nil {
			return err
		}
		if ord.Payment != "on_delivery" || ord.PaidAt != nil || ord.Status != "arrived" {
			return fmt.Errorf("%w: %s is not waiting for its payment at the door", ErrDecision, ord.Reference)
		}
		if err := tx.QueryRow(ctx, `SELECT COALESCE(options->>'connection', '') FROM storefront_actions WHERE storefront_id = $1 AND id = $2`,
			ord.storefront, ord.action).Scan(&connection); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return o.open(ctx, tx, tenant, &ord)
	})
	if err != nil {
		return err
	}
	payer := map[string]any{"name": ord.Customer.Name, "email": o.payerEmail(ord.Customer, ord.Reference)}
	if ord.Customer.Phone != "" {
		payer["phone"] = ord.Customer.Phone
	}
	return o.IssueTransfer(ctx, tenant, ord.ID, checkoutChannel(connection), ord.AskedKobo(), "Order "+ord.Reference, payer, doorMinutes)
}

// DoorAccount is the account number an order is paid into at the door:
// the latest one issued, while open; ok false when there is none open.
type DoorAccount struct {
	Number     string    `json:"account_number"`
	Bank       string    `json:"bank_name"`
	Name       string    `json:"account_name"`
	AmountKobo int64     `json:"amount_kobo"`
	ExpiresAt  time.Time `json:"expires_at"`
}

// OpenDoorAccount reads it in tx.
func OpenDoorAccount(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID, now time.Time) (DoorAccount, bool, error) {
	var a DoorAccount
	var status string
	var expires *time.Time
	var number, bank, name *string
	err := tx.QueryRow(ctx, `SELECT status, account_number, bank_name, account_name, amount_kobo, expires_at FROM customer_invoice_accounts
		WHERE tenant_id = $1 AND order_id = $2 AND kind = 'transfer' ORDER BY seq DESC LIMIT 1`, tenant, order).Scan(&status, &number, &bank, &name, &a.AmountKobo, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, false, nil
	}
	if err != nil || status != "open" || number == nil || expires == nil || !expires.After(now) {
		return a, false, err
	}
	a.Number, a.ExpiresAt = *number, *expires
	if bank != nil {
		a.Bank = *bank
	}
	if name != nil {
		a.Name = *name
	}
	return a, true, nil
}
