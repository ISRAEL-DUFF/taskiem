package storefront

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/receipts"
	"github.com/israel-duff/taskiem/engine/secrets"
)

// Payments counted towards orders (spec invoices-and-money-log 8.1 to 8.3;
// docs/storefronts.md#payments-and-matching; docs/matching.md). An order
// is paid along one path, whoever hears of the money first: the order's own
// payment check (CheckPayments), or matching (engine/matching) when the
// money log has the payment, exactly by the checkout's reference or as a
// suggestion a person confirmed. Both take the money log entry's lock and
// the order's row lock, and count the entry once; the order moves to paid
// once, and its paid flow (the run started, or the waiting run woken) runs
// once, after the transaction that moved it commits (Orders.Paid).

// PaymentIn is money counted towards an order. EntryID is the money log
// entry it counts; nil only when the order's payment check finds the
// order paid and there is no money log to record it in.
type PaymentIn struct {
	EntryID    *uuid.UUID
	AmountKobo int64
	How        string // exact, suggested, suggested_auto or manual
	By         string
	Reasons    []string
	// Add is a further part of the entry towards an order it already
	// counts towards (moneylog.Counting.Add): the order's own rule then
	// decides (one payment, so it is refused while that one stands).
	Add bool
	// Owed takes no more of the money than the order has left to pay, as
	// an invoice does: the rest of the payment is left for a person.
	Owed bool
	// Account is the one-time account number given for the order that
	// the money was paid into (N3): marked paid with the payment, which
	// also says the order was paid by bank transfer (refunds by hand).
	Account *uuid.UUID
}

// Counted is what counting a payment towards an order did. Pass it to
// Paid once the transaction commits.
type Counted struct {
	Order Order
	// PaymentID is the storefront_order_payments row written (uuid.Nil
	// when the entry already counted towards this order, or none was given).
	PaymentID uuid.UUID
	// AmountKobo is what the order took of the money (PaymentIn.Owed).
	AmountKobo int64
	// Became is true when this payment moved the order to paid.
	Became bool
	// Committed is true when this payment reached the order's commitment
	// (ecommerce §9.3): the order goes ahead, still to be paid at the door.
	Committed bool
	// Step is true when this payment completed a later step (a balance, an
	// instalment) on an order paid before (fronts F5): its run is told,
	// with the step's number in the signal's key.
	Step bool
	// wake: the paid flow starts the order's run (start) or wakes the run
	// waiting for its payment (!start).
	wake, start bool
	// stepKobo is what the completed step asked.
	stepKobo int64
}

// OrderPayment is a payment counted towards an order, or the undoing of
// one (Undoes set).
type OrderPayment struct {
	ID         uuid.UUID `json:"id"`
	EntryID    uuid.UUID `json:"entry_id"`
	AmountKobo int64     `json:"amount_kobo"`
	How        string    `json:"how"`
	By         string    `json:"by"`
	// ByName is the person who matched it, by name; set as it is shown.
	ByName   string     `json:"by_name,omitempty"`
	Reasons  []string   `json:"reasons"`
	Undoes   *uuid.UUID `json:"undoes,omitempty"`
	UndoneBy *uuid.UUID `json:"undone_by,omitempty"`
	// Undoable is false for a payment whose order went on to be fulfilled.
	Undoable  bool      `json:"undoable"`
	CreatedAt time.Time `json:"created_at"`
}

// Matchable is whether an order waits for money: an order or booking with
// something to pay, not paid, that waits for its checkout payment
// (awaiting_payment), or was taken without online payment (payment none)
// and is not cancelled, expired or decided against. An order paid after
// acceptance waits for its payment link to be made first: its workflow
// sends the link and waits for it.
func (x Order) Matchable() bool {
	// A later step (a balance, an instalment) waits for its money while
	// the order stands (fronts F5).
	if x.PayToKobo != nil {
		switch x.Status {
		case "refunded", "refund_due", "cancelled", "declined", "expired":
			return false
		}
		return true
	}
	if x.Kind == "trade" && x.Status == "awaiting_payment" {
		return false // paid through its invoice (trade_pay.go)
	}
	if x.PaidAt != nil || x.Kind == "enquiry" || x.Kind == "callback" || x.Payable() < 100 {
		return false
	}
	switch x.Payment {
	case "none":
		return x.Status == "received" || x.Status == "accepted"
	case "on_delivery":
		// Paid at the door (dispatch D4), or before: until it is completed.
		switch x.Status {
		case "received", "accepted", "awaiting_payment", "dispatched", "on_the_way", "arrived":
			return true
		}
		return false
	}
	return x.Status == "awaiting_payment"
}

// owedKobo is the most the order takes of a payment matched to it: what is
// left to pay on the whole of it, or, paid in shares, of what it asks for.
func (x Order) owedKobo() int64 {
	if x.PaidInShares && x.PayToKobo == nil && x.PaidAt == nil {
		return max(x.Payable()-x.PaidKobo, 0)
	}
	return x.BalanceKobo()
}

// matchableSQL is Matchable in SQL.
const matchableSQL = `(kind <> 'trade' OR status <> 'awaiting_payment') AND (pay_to_kobo IS NOT NULL AND status NOT IN ('refunded', 'refund_due', 'cancelled', 'declined', 'expired')
	OR pay_to_kobo IS NULL AND paid_at IS NULL AND kind NOT IN ('enquiry', 'callback') AND COALESCE(deposit_kobo, total_kobo) >= 100
	AND (status = 'awaiting_payment' OR payment = 'none' AND status IN ('received', 'accepted')
	  OR payment = 'on_delivery' AND status IN ('received', 'accepted', 'dispatched', 'on_the_way', 'arrived')))`

// CountPayment counts a payment towards the order with this reference, in
// the caller's transaction, and moves the order to paid when it is not
// yet: an order paid at once (or not yet accepted) is received and its run
// starts; one accepted is paid and its waiting run is woken. A payment
// with a money log entry is a part of it, counted along the path invoices
// take too (moneylog.Parts.Count). The same entry again is a no-op
// (unless Add, when the order's one-payment rule refuses it).
// Refused (ErrDecision) for an entry counted elsewhere, an order paid by
// another payment, cancelled, expired or decided against, or less money
// than is due.
func (o *Orders) CountPayment(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string, p PaymentIn) (Counted, error) {
	switch p.How {
	case "exact", "suggested", "suggested_auto", "manual":
	default:
		return Counted{}, fmt.Errorf("%w: how is exact, suggested, suggested_auto or manual", ErrInvalid)
	}
	if p.AmountKobo <= 0 {
		return Counted{}, fmt.Errorf("%w: a payment needs an amount", ErrInvalid)
	}
	var c Counted
	k, err := moneylog.OrderParts.Count(ctx, tx, moneylog.Counting{Tenant: tenant, Entry: p.EntryID, AmountKobo: p.AmountKobo, How: p.How, By: p.By, Reasons: p.Reasons, Add: p.Add,
		Open: func() (uuid.UUID, error) {
			ord, err := scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND reference = $2 FOR UPDATE`, tenant, reference))
			c.Order = ord
			if owed := ord.owedKobo(); err == nil && p.Owed && owed > 0 {
				p.AmountKobo = min(p.AmountKobo, owed)
			}
			return ord.ID, err
		},
		Refused: func(why string) error { return fmt.Errorf("%w: %s", ErrDecision, why) },
		Decide: func() (moneylog.Cols, bool, error) {
			from, err := o.payOrder(ctx, tx, tenant, &c, p)
			return moneylog.Cols{"amount_kobo": p.AmountKobo, "from_status": from, "woke_run": c.wake}, err == nil && p.EntryID != nil, err
		}})
	if err != nil {
		return c, err
	}
	if p.Account != nil {
		if _, err := tx.Exec(ctx, `UPDATE customer_invoice_accounts SET status = 'paid', updated_at = now() WHERE tenant_id = $1 AND id = $2 AND order_id = $3`,
			tenant, *p.Account, c.Order.ID); err != nil {
			return c, err
		}
	}
	if k.Already {
		return c, o.open(ctx, tx, tenant, &c.Order)
	}
	c.PaymentID, c.AmountKobo = k.ID, p.AmountKobo
	if c.Order, err = o.GetOrder(ctx, tx, tenant, c.Order.Reference); err != nil {
		return c, err
	}
	return c, o.issueReceipt(ctx, tx, tenant, c, p)
}

// issueReceipt is the receipt of a payment counted towards an order
// (engine/receipts): one per part, or, for an order its own payment check
// found paid with no money log entry, one for the order. Paid in full, an
// account number still open for it is closed.
func (o *Orders) issueReceipt(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c Counted, p PaymentIn) error {
	if o.Vault == nil {
		return nil
	}
	key := ""
	var part *uuid.UUID
	switch {
	case c.PaymentID != uuid.Nil:
		id := c.PaymentID
		key, part = receipts.OrderPartKey(id), &id
	case c.Became && p.EntryID == nil:
		key = receipts.OrderPaidKey(c.Order.ID)
	default:
		return nil
	}
	method, detail, when, err := receipts.EntryMethod(ctx, tx, tenant, p.EntryID, "", p.By)
	if err != nil {
		return err
	}
	if p.Account != nil {
		method = receipts.Transfer
		var bank *string
		if err := tx.QueryRow(ctx, `SELECT bank_name FROM customer_invoice_accounts WHERE tenant_id = $1 AND id = $2`, tenant, *p.Account).Scan(&bank); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if bank != nil && *bank != "" {
			detail = *bank
		}
	}
	at := time.Now()
	if when != nil {
		at = *when
	}
	order := c.Order.ID
	if _, _, err := receipts.Issue(ctx, tx, o.Vault, tenant, receipts.In{Order: &order, Key: key, Part: part, AmountKobo: p.AmountKobo,
		TotalKobo: c.Order.DueKobo(), LeftKobo: c.Order.BalanceKobo(), Method: method, Detail: detail, PaidAt: at, By: p.By, Subject: c.Order.subject}); err != nil {
		return err
	}
	if c.Order.BalanceKobo() > 0 {
		return nil
	}
	by := "paid"
	if method == receipts.Wallet {
		by = "wallet"
	}
	account := uuid.Nil // the number that paid it is paid, not closed
	if p.Account != nil {
		account = *p.Account
	}
	_, err = tx.Exec(ctx, `UPDATE customer_invoice_accounts SET closed_at = now(), closed_by = $3, updated_at = now()
		WHERE tenant_id = $1 AND order_id = $2 AND kind = 'transfer' AND status IN ('requested', 'open') AND closed_at IS NULL AND id <> $4`, tenant, order, by, account)
	return err
}

// payOrder applies an order's own rules to a payment the entry has room
// for, and moves the order to paid when it is not yet; from is the status
// it moved from (nil when it was paid already).
func (o *Orders) payOrder(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c *Counted, p PaymentIn) (*string, error) {
	ord := c.Order
	if ord.Kind == "enquiry" || ord.Kind == "callback" {
		return nil, fmt.Errorf("%w: %s takes no payment", ErrDecision, ord.Reference)
	}
	// A later step on an order paid before (fronts F5): each payment is a
	// part of it, and the one that reaches it completes it.
	if ord.PayToKobo != nil {
		if ord.Status == "refunded" || ord.Status == "refund_due" || ord.Status == "cancelled" || ord.Status == "declined" {
			return nil, fmt.Errorf("%w: %s is not waiting for a payment (%s)", ErrDecision, ord.Reference, strings.ReplaceAll(ord.Status, "_", " "))
		}
		if ord.PaidKobo+p.AmountKobo < *ord.PayToKobo {
			return nil, audit(ctx, tx, tenant, "storefront.order_part_paid", ord.Reference, map[string]any{"amount_kobo": p.AmountKobo, "how": p.How, "by": p.By})
		}
		if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET pay_to_kobo = NULL, pay_step_kobo = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, ord.ID); err != nil {
			return nil, err
		}
		c.Step, c.wake = true, true
		if ord.PayStepKobo != nil {
			c.stepKobo = *ord.PayStepKobo
		}
		return nil, audit(ctx, tx, tenant, "storefront.order_step_paid", ord.Reference, map[string]any{"amount_kobo": p.AmountKobo, "step": ord.PaySeq, "how": p.How, "by": p.By})
	}
	if ord.PaidAt != nil {
		if p.EntryID == nil {
			// Its own payment check came first.
			return nil, nil
		}
		return nil, fmt.Errorf("%w: %s is already paid, and asks for nothing more", ErrDecision, ord.Reference)
	}
	if !ord.Matchable() {
		return nil, fmt.Errorf("%w: %s is not waiting for a payment (%s)", ErrDecision, ord.Reference, strings.ReplaceAll(ord.Status, "_", " "))
	}
	// An order paid in shares never takes more than is left: money over it
	// is the payer's, to be sent back.
	if ord.PaidInShares && ord.PaidKobo+p.AmountKobo > ord.Payable() {
		return nil, fmt.Errorf("%w: %s has %s left to pay", ErrDecision, ord.Reference, FormatNaira(max(ord.Payable()-ord.PaidKobo, 0)))
	}
	// A commitment (ecommerce §9.3): reaching it, an order paid at the door
	// goes ahead still unpaid, and the rest is taken at the door. Paid in
	// full here instead, it is paid as any order is, below.
	if ord.Committing() && ord.PaidKobo+p.AmountKobo >= *ord.CommitmentKobo && ord.PaidKobo+p.AmountKobo < ord.Payable() {
		if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'received', expires_at = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2`,
			tenant, ord.ID); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE storefront_claims SET expires_at = NULL WHERE reference = $1`, ord.Reference); err != nil {
			return nil, err
		}
		c.Committed, c.wake, c.start = true, true, true
		return nil, audit(ctx, tx, tenant, "storefront.order_committed", ord.Reference, map[string]any{"commitment_kobo": *ord.CommitmentKobo, "how": p.How, "by": p.By})
	}
	// Less than the deposit or the total: a part, counted; the order waits
	// for the rest.
	if ord.PaidKobo+p.AmountKobo < ord.Payable() {
		return nil, audit(ctx, tx, tenant, "storefront.order_part_paid", ord.Reference, map[string]any{"amount_kobo": p.AmountKobo, "how": p.How, "by": p.By})
	}
	decided := ord.DecidedAt != nil
	next := ord.Status
	switch {
	case ord.Status == "awaiting_payment" && !decided:
		next = "received"
	case ord.Status == "awaiting_payment", ord.Status == "accepted":
		next = "paid"
	}
	// As the payment check always did, for an order waiting for its
	// checkout payment: one not yet decided starts its run; one accepted
	// wakes the run waiting for its payment, but a booking's run carries on
	// to the appointment. An order taken without online payment has its
	// run already, waiting for nothing.
	switch {
	case ord.Status != "awaiting_payment":
	case !decided:
		c.wake, c.start = true, true
	case ord.Kind != "booking":
		c.wake = true
	}
	if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = $3, paid_at = now(), expires_at = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2`,
		tenant, ord.ID, next); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE storefront_claims SET expires_at = NULL WHERE reference = $1`, ord.Reference); err != nil {
		return nil, err
	}
	if err := audit(ctx, tx, tenant, "storefront.order_paid", ord.Reference, map[string]any{"total_kobo": ord.Payable(), "how": p.How, "by": p.By}); err != nil {
		return nil, err
	}
	c.Became = true
	return &ord.Status, nil
}

// Paid runs an order's paid flow after the transaction that counted its
// payment commits: its run starts, or the run waiting for its payment is
// woken. Nothing when the payment did not move the order to paid.
func (o *Orders) Paid(ctx context.Context, tenant uuid.UUID, c Counted) error {
	if c.Became && o.AfterPaid != nil {
		// Dispatch tells a rider at the door (D4).
		if err := o.AfterPaid(ctx, tenant, c.Order); err != nil {
			o.log().Warn("storefront: after a payment", "reference", c.Order.Reference, "err", err)
		}
	}
	if c.Became && c.Order.Kind == "chat" {
		// An order confirmed from a customer's message (phase 2): paid by
		// transfer, its stock goes now, and the customer is told in their
		// thread.
		if _, err := o.LowerStock(ctx, tenant, c.Order.Reference); err != nil {
			o.log().Warn("storefront: lowering a paid chat order's stock", "reference", c.Order.Reference, "err", err)
		}
		// Paid at the door, dispatch tells them (D4).
		if o.ChatNotify != nil && c.Order.Payment != "on_delivery" {
			text := lang.Default().Text(o.CustomerLanguage(ctx, tenant), "customer.chat_paid", "reference", c.Order.Reference)
			if err := o.ChatNotify(ctx, tenant, c.Order, text); err != nil {
				o.log().Warn("storefront: telling a customer their order is paid", "reference", c.Order.Reference, "err", err)
			}
		}
		return nil
	}
	if !c.Became && !c.Step && !c.Committed || !c.wake {
		return nil
	}
	if c.start {
		return o.startRun(ctx, tenant, c.Order.Reference)
	}
	// The signal says what this step asked and what is left (fronts F5):
	// a workflow waits for a deposit, then later for the balance.
	key := "paid:" + c.Order.Reference
	asked := c.Order.Payable()
	if c.Step {
		key = fmt.Sprintf("paid:%s:%d", c.Order.Reference, c.Order.PaySeq)
		asked = c.stepKobo
	}
	_, _, err := o.Signal(ctx, tenant, "prod", PaymentSignal, c.Order.Reference, key,
		map[string]any{"reference": c.Order.Reference, "status": "paid", "amount_kobo": asked, "balance_kobo": c.Order.BalanceKobo()})
	return err
}

// ForCheckout names the order whose checkout page has this payment
// reference on channel ("paystack/main"); ErrNoOrder when none has.
func ForCheckout(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, channel, ref string) (string, error) {
	if ref == "" {
		return "", ErrNoOrder
	}
	var reference string
	err := tx.QueryRow(ctx, `SELECT o.reference FROM storefront_orders o
		LEFT JOIN storefront_actions a ON a.id = o.action_id
		WHERE o.tenant_id = $1 AND o.payment_ref = $2 AND `+channelSQL+` = $3`, tenant, ref, channel).Scan(&reference)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNoOrder
	}
	return reference, err
}

// channelSQL is checkoutChannel in SQL, over a form's options (a).
const channelSQL = `CASE WHEN COALESCE(a.options->>'connection', '') LIKE '%/%' THEN a.options->>'connection'
	ELSE 'paystack/' || COALESCE(NULLIF(a.options->>'connection', ''), 'main') END`

// checkoutChannel is the money log channel of a form's payments: its
// connection as connector/name; a bare name is Paystack's, as forms named
// it before any other rail could take their payments.
func checkoutChannel(connection string) string {
	if strings.Contains(connection, "/") {
		return connection
	}
	if connection == "" {
		connection = "main"
	}
	return "paystack/" + connection
}

// ErrNoWayToPay is a form paid online (at ordering or after acceptance)
// whose business cannot take money online: no Paystack connection of its
// name, and not a Taskiem wallet that receives money.
var ErrNoWayToPay = fmt.Errorf("%w: customers can't pay online yet: connect Paystack, or set up your Taskiem wallet to receive money (Money), or take payment on delivery", ErrDecision)

// TakesMoneyTx reports whether a form's connection can take a customer's
// money online now, in the business's scope: its Paystack connection (by
// name, main when none), or its Taskiem wallet set up to receive money,
// or another rail's connection, active in prod.
func TakesMoneyTx(ctx context.Context, tx pgx.Tx, connection string) (bool, error) {
	c, name, _ := strings.Cut(checkoutChannel(connection), "/")
	var ok bool
	var err error
	if c == "iswallet" && name == secrets.PlatformName {
		err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM receive_money WHERE environment = 'prod' AND account_number IS NOT NULL AND account_number <> '')`).Scan(&ok)
	} else {
		err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM connections WHERE environment = 'prod' AND connector = $1 AND name = $2 AND status = 'active')`, c, name).Scan(&ok)
	}
	return ok, err
}

// paystackConnection is the Paystack connection a form's card payments
// use, and false when the form's connection is another rail's, which
// takes payment by bank transfer only.
func paystackConnection(connection string) (string, bool) {
	c, name, ok := strings.Cut(checkoutChannel(connection), "/")
	return name, ok && c == "paystack"
}

// PaysByCard is whether a form's connection takes card payments through
// Taskiem's pay links (so an order's shares can each have one).
func PaysByCard(connection string) bool {
	_, card := paystackConnection(connection)
	return card
}

// Matchables lists the tenant's orders that can still be paid, newest
// first, with the customer opened: what matching suggests among.
func (o *Orders) Matchables(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit int) ([]Order, error) {
	if limit <= 0 || limit > 500 {
		limit = 500
	}
	rows, err := tx.Query(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND `+matchableSQL+`
		ORDER BY created_at DESC LIMIT $2`, tenant, limit)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Order, error) { return scanOrder(r) })
	if err != nil {
		return nil, err
	}
	for i := range list {
		if err := o.open(ctx, tx, tenant, &list[i]); err != nil {
			return nil, err
		}
	}
	if list == nil {
		list = []Order{}
	}
	return list, nil
}

// PaymentsOf lists the payments counted towards an order and their
// undoings, oldest first.
func PaymentsOf(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, order uuid.UUID) ([]OrderPayment, error) {
	// Undoable as UndoPayment decides it.
	rows, err := tx.Query(ctx, `SELECT p.id, p.entry_id, p.amount_kobo, p.how, p.by, p.reasons, p.undoes, u.id, p.created_at,
			p.undoes IS NULL AND NOT p.woke_run AND COALESCE(p.from_status, '') <> 'awaiting_payment'
				AND (o.paid_at IS NULL OR o.paid_kobo - p.amount_kobo >= COALESCE(o.deposit_kobo, o.total_kobo) OR c.from_status IS NULL
					OR NOT c.woke_run AND c.from_status <> 'awaiting_payment' AND o.status = CASE c.from_status WHEN 'accepted' THEN 'paid' ELSE c.from_status END)
		FROM storefront_order_payments p JOIN storefront_orders o ON o.id = p.order_id LEFT JOIN storefront_order_payments u ON u.undoes = p.id
		LEFT JOIN LATERAL (`+completingSQL+`) c ON true
		WHERE p.tenant_id = $1 AND p.order_id = $2 ORDER BY p.created_at, p.id`, tenant, order)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (OrderPayment, error) {
		var x OrderPayment
		err := r.Scan(&x.ID, &x.EntryID, &x.AmountKobo, &x.How, &x.By, &x.Reasons, &x.Undoes, &x.UndoneBy, &x.CreatedAt, &x.Undoable)
		if x.Reasons == nil {
			x.Reasons = []string{}
		}
		x.Undoable = x.Undoable && x.UndoneBy == nil
		return x, err
	})
	if out == nil {
		out = []OrderPayment{}
	}
	return out, err
}

// completingSQL is the payment that last moved the order of p to paid.
const completingSQL = `SELECT c.from_status, c.woke_run FROM storefront_order_payments c WHERE c.order_id = p.order_id AND c.undoes IS NULL AND c.from_status IS NOT NULL
	ORDER BY c.created_at DESC, c.id DESC LIMIT 1`

// UndoPayment undoes a payment counted towards an order (a wrong match):
// its row stays, and a row naming it takes it out (moneylog.Parts.Undo).
// When an order paid by its parts has less than it asked for without that
// one, whichever part it was, the order goes back to unpaid (received, or
// accepted) — refused when the order went on: its run was started or woken
// by the payment that completed it, it was paid through its checkout page,
// or it has been decided since (completed, declined, refund due). It
// returns the order and the entry the payment counted, to be matched
// again.
func (o *Orders) UndoPayment(ctx context.Context, tx pgx.Tx, tenant, payment uuid.UUID, by string) (Order, uuid.UUID, error) {
	var ord Order
	var from *string
	part, undone, err := moneylog.OrderParts.Undo(ctx, tx, moneylog.Undoing{Tenant: tenant, Part: payment, By: by,
		Open: func(p moneylog.Part) error {
			var err error
			ord, err = scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, p.Target))
			return err
		},
		Decide: func(p moneylog.Part) (moneylog.Cols, error) {
			// Its own row says whether its run went on with it; the order
			// is reopened by the row that completed it, which may be
			// another part's.
			var woke bool
			if err := tx.QueryRow(ctx, `SELECT woke_run FROM storefront_order_payments WHERE id = $1`, p.ID).Scan(&woke); err != nil {
				return nil, err
			}
			if !woke && ord.PaidAt != nil && ord.PaidKobo-p.AmountKobo < ord.Payable() {
				if err := tx.QueryRow(ctx, `SELECT c.from_status, c.woke_run FROM storefront_order_payments p, LATERAL (`+completingSQL+`) c WHERE p.id = $1`, p.ID).
					Scan(&from, &woke); err != nil && !errors.Is(err, pgx.ErrNoRows) {
					return nil, err
				}
			}
			if woke {
				return nil, fmt.Errorf("%w: %s went on with this payment (its workflow was started or told it was paid); cancel or refund the order instead", ErrDecision, ord.Reference)
			}
			if from != nil {
				want := *from
				if want == "accepted" {
					want = "paid"
				}
				switch {
				case *from == "awaiting_payment":
					return nil, fmt.Errorf("%w: %s was waiting for its checkout payment, which this payment completed; cancel or refund the order instead", ErrDecision, ord.Reference)
				case ord.Status != want:
					return nil, fmt.Errorf("%w: %s has moved on (now %s), so it cannot go back to unpaid", ErrDecision, ord.Reference, strings.ReplaceAll(ord.Status, "_", " "))
				}
				if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = $3, paid_at = NULL, updated_at = now() WHERE tenant_id = $1 AND id = $2`,
					tenant, ord.ID, *from); err != nil {
					return nil, err
				}
			}
			return moneylog.Cols{"entry_id": p.Entry}, nil
		}})
	var entry uuid.UUID
	if part.Entry != nil {
		entry = *part.Entry
	}
	switch {
	case errors.Is(err, moneylog.ErrNoPart):
		return Order{}, uuid.Nil, ErrNoOrder
	case err != nil && ord.ID == uuid.Nil:
		return Order{}, uuid.Nil, err
	case err != nil:
		return ord, entry, err
	}
	if undone {
		// Its receipt no longer stands; the chats are told.
		if _, err := receipts.VoidParts(ctx, tx, tenant, []uuid.UUID{payment}, "the payment was undone"); err != nil {
			return ord, entry, err
		}
		if err := audit(ctx, tx, tenant, "storefront.order_payment_undone", ord.Reference, map[string]any{"amount_kobo": part.AmountKobo, "by": by, "reopened": from != nil}); err != nil {
			return ord, entry, err
		}
	}
	ord, err = o.GetOrder(ctx, tx, tenant, ord.Reference)
	if err != nil || !undone || ord.BalanceKobo() <= 0 {
		return ord, entry, err
	}
	// Due again: an account number closed as the order was paid takes
	// money again while it has not expired (invoicing.ReopenAccounts). One
	// closed because the order was invoiced stays closed.
	_, err = tx.Exec(ctx, `UPDATE customer_invoice_accounts SET closed_at = NULL, closed_by = NULL, updated_at = now()
		WHERE tenant_id = $1 AND order_id = $2 AND kind = 'transfer' AND status IN ('requested', 'open') AND closed_at IS NOT NULL
		  AND closed_by IN ('paid', 'wallet') AND (expires_at IS NULL OR expires_at > now())`, tenant, ord.ID)
	return ord, entry, err
}
