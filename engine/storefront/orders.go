package storefront

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/pii"
	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/stuckwatch"
)

// PaymentTTL is how long an order paid at once waits for its payment
// before it expires (storefronts 6.4).
const PaymentTTL = 30 * time.Minute

// ShareTTL is how long an order paid in shares (people ordering together,
// each paying their own share: Submission.InShares) waits for its shares
// before it lapses: a day, so each member has time to pay (people-chatting
// 5b C2). Parts paid before it lapses are not lost: the order goes to
// refund_due for the business to send them back.
const ShareTTL = 24 * time.Hour

// PaymentSignal is the signal a run waiting for an order's payment gets,
// with the order's reference as the correlation key.
const PaymentSignal = "storefront.payment"

// DeliveredSignal is the signal an order's run hears when its rider
// delivered it (dispatch D3), correlated by the reference.
const DeliveredSignal = "storefront.delivered"

var (
	// ErrNoOrder is a reference the caller's tenant has no order for.
	ErrNoOrder = errors.New("storefront: no such order")
	// ErrDecision refuses a decision the order's status does not allow.
	ErrDecision = errors.New("storefront: not allowed in the order's status")
)

// Payments makes and checks payment pages with the tenant's payment
// provider (Paystack first).
type Payments interface {
	Create(ctx context.Context, tenant uuid.UUID, connection string, r PaymentRequest) (url, providerRef string, err error)
	// Verify reports "paid", "pending" or "failed", and what was paid.
	Verify(ctx context.Context, tenant uuid.UUID, connection, providerRef string) (status string, paidKobo int64, err error)
	// Refund returns a payment in full; a second refund of the same
	// payment reports the first.
	Refund(ctx context.Context, tenant uuid.UUID, connection, providerRef, note string) (status string, err error)
	// RefundPart returns part of a payment, kobo of it.
	RefundPart(ctx context.Context, tenant uuid.UUID, connection, providerRef string, kobo int64, note string) (status string, err error)
}

// PaymentRequest is one checkout page.
type PaymentRequest struct {
	Reference   string // the provider's reference: the order's key
	AmountKobo  int64
	Email       string
	CallbackURL string
	Metadata    map[string]any
}

// Orders runs the storefront's orders: from the inbox to a run, payments,
// and the actions workflows take on them.
type Orders struct {
	Pool     *pgxpool.Pool
	Vault    *secrets.Vault
	InboxKey []byte
	Payments Payments
	// Moves lowers the stock items of an accepted order's products, as
	// movements (engine/stock); nil lowers none.
	Moves    Mover
	Messages *sender.Queue
	// Start starts a run (runtime.Store.Start); Signal delivers a signal
	// (runtime.Store.DeliverSignalOnce).
	Start  func(ctx context.Context, req runtime.StartRequest) (runtime.Started, error)
	Signal func(ctx context.Context, tenant uuid.UUID, env, event, correlation, dedupKey string, payload any) ([]uuid.UUID, bool, error)
	// Live reads catalogue and service rows from the tenant's table, for
	// the price check before a run (nil: prices are not checked).
	Live Live
	// Cancel cancels a run (runtime.Store.CancelRun), when a booking is
	// moved or cancelled.
	Cancel func(ctx context.Context, ref runtime.RunRef, by string, reverse bool) error
	// TakesMoney says whether a form's connection can take a customer's
	// money online now (TakesMoneyTx in production): a payment link is
	// refused for good, said on the order, when it cannot. Nil: not
	// checked (a stand-in provider takes anything).
	TakesMoney func(ctx context.Context, tx pgx.Tx, connection string) (bool, error)
	// MoneyLog, when set, records a payment the payment check finds, as
	// the provider's event would, and the order's payment counts that
	// entry (matched.go): one entry and one match whichever is heard first.
	MoneyLog *moneylog.Log
	// IssueTransfer asks the business's rail for a one-time account number
	// for an order (N3; invoicing's IssueForOrder): nil offers none.
	IssueTransfer IssueTransfer
	// TradeNotify tells a linked business, the customer of an order of
	// the kind trade, a message meant for its customer (business links
	// §7): in its own Taskiem, not by SMS.
	TradeNotify func(ctx context.Context, tenant uuid.UUID, ord Order, text string) error
	// ToPayCancelled hears, in the transaction that cancels it, of a linked
	// business's order cancelled before it was paid, by whichever path: its
	// invoice goes with it (api.WirePayNow). An error undoes the cancel.
	ToPayCancelled func(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID, actor string) error
	// HandRefunded records, in MarkRefunded's transaction, the money of a
	// cancelled linked order the seller sent back itself: off its invoice
	// and out of its money (api.WirePayNow).
	HandRefunded func(ctx context.Context, tx pgx.Tx, tenant, order uuid.UUID, actor string) error
	// ChatNotify tells the customer of an order of the kind chat a message
	// meant for them, in their WhatsApp thread with the business (chat-
	// five-more-flows.md, phase 2), not by SMS; "{link}" is already the
	// order's status link.
	ChatNotify func(ctx context.Context, tenant uuid.UUID, ord Order, text string) error
	// PhoneIndex records which phone an order or booking was made with,
	// across businesses, in the transaction that makes it
	// (docs/spec/taskiem-for-everyone.md §13; engine/phoneindex); nil
	// records nothing.
	PhoneIndex PhoneIndexer
	// AfterPaid hears of an order a payment moved to paid, after the
	// payment is counted (dispatch tells the rider at the door).
	AfterPaid func(ctx context.Context, tenant uuid.UUID, ord Order) error
	// RefundDue hears of money of a customer's that waits to be sent back
	// with nobody having decided it (the business is told at once,
	// busy-day.md): an order part paid and not in full by its time, so
	// refund_due (late 0), or a share of late kobo paid after its order
	// could no longer take it. nil tells nothing; a failure is the hook's
	// own.
	RefundDue func(ctx context.Context, tenant uuid.UUID, ord Order, late int64)
	// SharesDue hears of an order paid in shares that the business has just
	// accepted, waiting until ExpiresAt for its shares (everyone who owes
	// one is told). nil tells nobody; a failure is the hook's own.
	SharesDue func(ctx context.Context, tenant uuid.UUID, ord Order)
	// Started hears of an order whose run has just started (the Taskiem
	// chat's page order card, api/chat_page_order.go); nil tells nothing.
	// A failure is the hook's own: the order goes on.
	Started func(ctx context.Context, tenant uuid.UUID, ord Order)
	// PreviewDomain is where storefronts are served (<slug>.<domain>).
	PreviewDomain string
	// FormSent tells forms left half-filled that a buyer sent an order
	// form, in the transaction that records the order
	// (forms.Service.OrderSent), with the page it was sent from (its
	// status hash, which the page's keeps name); nil tells nothing.
	FormSent func(ctx context.Context, tx pgx.Tx, tenant, action uuid.UUID, phone, email string, page []byte) error
	Logger   *slog.Logger
	Now      func() time.Time
}

func (o *Orders) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

func (o *Orders) log() *slog.Logger {
	if o.Logger != nil {
		return o.Logger
	}
	return slog.Default()
}

// Order is an order as the owner sees it, the customer's details opened.
type Order struct {
	ID        uuid.UUID `json:"id"`
	Reference string    `json:"reference"`
	Kind      string    `json:"kind"`
	Status    string    `json:"status"`
	// PersonID is the person who made it in the Taskiem app (an order of
	// the kind app, a booking made there, or an order confirmed in their
	// app conversation); InApp says so to the business, never who.
	PersonID   *uuid.UUID `json:"-"`
	InApp      bool       `json:"in_app,omitempty"`
	Customer   Customer   `json:"customer"`
	Basket     []Line     `json:"basket"`
	TotalKobo  int64      `json:"total_kobo"`
	Fulfilment string     `json:"fulfilment,omitempty"`
	// Zone is the delivery area the customer chose and DeliveryKobo its
	// fee, part of TotalKobo (dispatch D1).
	Zone         string     `json:"zone,omitempty"`
	DeliveryKobo int64      `json:"delivery_kobo,omitempty"`
	Payment      string     `json:"payment"`
	PaymentURL   string     `json:"payment_url,omitempty"`
	PaidAt       *time.Time `json:"paid_at"`
	// PaidBy is how it was paid: card (its Paystack checkout page),
	// transfer (into the account number given for it, N3), cash, other (money
	// matched to it, or a manual match), or "" while unpaid. Only a card payment is refunded
	// through Paystack; the others by hand.
	PaidBy    string     `json:"paid_by,omitempty"`
	RunID     *uuid.UUID `json:"run_id"`
	Note      string     `json:"note,omitempty"`
	DecidedBy string     `json:"decided_by,omitempty"`
	DecidedAt *time.Time `json:"decided_at"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
	// A booking's service and time; Version counts its moves.
	ServiceID   string     `json:"service_id,omitempty"`
	ServiceName string     `json:"service_name,omitempty"`
	StartsAt    *time.Time `json:"starts_at,omitempty"`
	EndsAt      *time.Time `json:"ends_at,omitempty"`
	Version     int        `json:"version,omitempty"`
	// DepositKobo is what is paid online when less than the total.
	DepositKobo *int64 `json:"deposit_kobo,omitempty"`
	// PriceChange is the basket at the table's prices, while the customer
	// is asked to confirm it (status price_changed).
	PriceChange *PriceChange `json:"price_change,omitempty"`
	// FrontID is the front the submission came from (fronts F3).
	FrontID *uuid.UUID `json:"front_id,omitempty"`
	// Part payments (fronts F5, §5.4): ExtraKobo is added to what it costs
	// (a late fee), PaidKobo is what was paid towards it, and PayToKobo,
	// while a later step (a balance, an instalment) is open, what PaidKobo
	// is to reach; PaySeq numbers the steps.
	ExtraKobo   int64  `json:"extra_kobo,omitempty"`
	PaidKobo    int64  `json:"paid_kobo"`
	PayToKobo   *int64 `json:"pay_to_kobo,omitempty"`
	PayStepKobo *int64 `json:"pay_step_kobo,omitempty"`
	PaySeq      int    `json:"pay_seq,omitempty"`
	// ReturnedAt is when a hire's items came back (fronts F5).
	ReturnedAt *time.Time `json:"returned_at,omitempty"`
	// Instalments is how many parts a class's fee is paid in, and
	// Waitlist an order on a full class's waiting list, holding no place
	// until the owner offers one (fronts F6).
	Instalments int  `json:"instalments,omitempty"`
	Waitlist    bool `json:"waitlist,omitempty"`
	// PaidInShares: paid only by its shares' own pay links (an order placed
	// together, each paying their share; Submission.InShares).
	PaidInShares bool `json:"paid_in_shares,omitempty"`
	// Source is the word on the link the buyer came by (?src=, e-commerce
	// §11): the seller's own, never a tracker's.
	Source string `json:"source,omitempty"`
	// DiscountCode is the code the order used and DiscountKobo what came
	// off for it; TotalKobo is after it.
	DiscountKobo int64  `json:"discount_kobo,omitempty"`
	DiscountCode string `json:"discount_code,omitempty"`
	// CommitmentKobo is the part of an order paid at the door that is paid
	// when ordering (ecommerce §9.3); nil for none.
	CommitmentKobo *int64 `json:"commitment_kobo,omitempty"`
	// Stage is where the order is in the business's day, the same for
	// every kind of order (orderqueue.Stages): to_accept, awaiting,
	// working, working2, ready, on_the_way, done or cancelled. PlaceID is
	// the place it belongs to; TakenBy who is on it ("I'm on it"), since
	// TakenAt, last moving it at TakenActiveAt (orderqueue.Taken reads
	// whether that still holds).
	Stage   string    `json:"stage,omitempty"`
	PlaceID uuid.UUID `json:"-"`
	// Place is PlaceID as an order's own page shows it (nil elsewhere).
	Place         *uuid.UUID `json:"place_id,omitempty"`
	TakenBy       *uuid.UUID `json:"-"`
	TakenAt       *time.Time `json:"-"`
	TakenActiveAt *time.Time `json:"-"`
	// AcceptedByItself: its place accepts every order (auto-accept), and
	// accepted it so.
	AcceptedByItself bool `json:"accepted_by_itself,omitempty"`
	// PartRefundedKobo is what was given back (or is owed back) for items
	// taken off the order once paid (RemoveItem, "We're out for today").
	PartRefundedKobo int64 `json:"part_refunded_kobo,omitempty"`
	// RefundDueKobo is what is owed back to the customer, while it is.
	RefundDueKobo int64 `json:"refund_due_kobo,omitempty"`
	// ReadyToldAt is when the customer was told it is ready to collect.
	ReadyToldAt *time.Time `json:"ready_told_at,omitempty"`
	// TradePay is where the payment of a linked business's order to be paid
	// now stands, its refund included (trade_pay.go); "" for any other.
	TradePay string `json:"trade_pay,omitempty"`
	// OnIt is who is on it now, filled by the order's own page.
	OnIt        any `json:"taken,omitempty"`
	subject     string
	storefront  uuid.UUID
	action      uuid.UUID
	paymentRef  string
	customerEnv map[string]any
}

// CustomerID is the order's customer as matching knows customers
// (invoicing.Invoice.CustomerID): the pseudonym of their phone, the same
// an invoice to that phone without a key carries, so a payer remembered
// for an order's customer is remembered for their invoices too. "" when
// the order has none.
func (x Order) CustomerID() string { return x.subject }

const orderCols = `id, reference, kind, status, customer, subject_id, basket, total_kobo, COALESCE(fulfilment, ''), payment, COALESCE(payment_url, ''),
	COALESCE(payment_ref, ''), paid_at, run_id, COALESCE(note, ''), COALESCE(decided_by, ''), decided_at, expires_at, created_at,
	COALESCE(storefront_id, '00000000-0000-0000-0000-000000000000'::uuid),
	COALESCE(service_id, ''), COALESCE(service_name, ''), starts_at, ends_at, version, deposit_kobo, price_change,
	COALESCE(zone, ''), COALESCE(delivery_kobo, 0), COALESCE(action_id, '00000000-0000-0000-0000-000000000000'::uuid), front_id, extra_kobo, paid_kobo, pay_to_kobo, pay_step_kobo, pay_seq, returned_at, instalments, waitlist,
	CASE WHEN paid_at IS NULL THEN ''
	  WHEN EXISTS (SELECT 1 FROM customer_invoice_accounts x WHERE x.order_id = storefront_orders.id AND x.status = 'paid') THEN 'transfer'
	  WHEN EXISTS (SELECT 1 FROM storefront_order_payments p JOIN money_entries e ON e.id = p.entry_id WHERE p.order_id = storefront_orders.id AND p.undoes IS NULL
	    AND e.channel = 'cash' AND NOT EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id)) THEN 'cash'
	  WHEN EXISTS (SELECT 1 FROM storefront_order_payments p WHERE p.order_id = storefront_orders.id AND p.undoes IS NULL
	    AND p.by NOT LIKE 'system:paystack/%' AND NOT EXISTS (SELECT 1 FROM storefront_order_payments u WHERE u.undoes = p.id)) THEN 'other'
	  WHEN payment_ref IS NOT NULL THEN 'card'
	  ELSE 'other' END, storefront_orders.person_id, storefront_orders.paid_in_shares, COALESCE(storefront_orders.source, ''),
	storefront_orders.discount_kobo, COALESCE(storefront_orders.discount_code, ''), storefront_orders.commitment_kobo,
	storefront_orders.stage, storefront_orders.place_id, storefront_orders.taken_by, storefront_orders.taken_at, storefront_orders.taken_active_at,
	storefront_orders.accepted_by_itself, storefront_orders.part_refunded_kobo, storefront_orders.ready_told_at, ` + tradePaySQL

func scanOrder(r pgx.Row) (Order, error) {
	var x Order
	var basket, change []byte
	err := r.Scan(&x.ID, &x.Reference, &x.Kind, &x.Status, &x.customerEnv, &x.subject, &basket, &x.TotalKobo, &x.Fulfilment, &x.Payment, &x.PaymentURL,
		&x.paymentRef, &x.PaidAt, &x.RunID, &x.Note, &x.DecidedBy, &x.DecidedAt, &x.ExpiresAt, &x.CreatedAt, &x.storefront,
		&x.ServiceID, &x.ServiceName, &x.StartsAt, &x.EndsAt, &x.Version, &x.DepositKobo, &change, &x.Zone, &x.DeliveryKobo, &x.action, &x.FrontID,
		&x.ExtraKobo, &x.PaidKobo, &x.PayToKobo, &x.PayStepKobo, &x.PaySeq, &x.ReturnedAt, &x.Instalments, &x.Waitlist, &x.PaidBy, &x.PersonID, &x.PaidInShares, &x.Source, &x.DiscountKobo, &x.DiscountCode, &x.CommitmentKobo,
		&x.Stage, &x.PlaceID, &x.TakenBy, &x.TakenAt, &x.TakenActiveAt, &x.AcceptedByItself, &x.PartRefundedKobo, &x.ReadyToldAt, &x.TradePay)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, ErrNoOrder
	}
	if err != nil {
		return Order{}, err
	}
	_ = json.Unmarshal(basket, &x.Basket)
	x.InApp = x.PersonID != nil
	if change != nil {
		x.PriceChange = &PriceChange{}
		_ = json.Unmarshal(change, x.PriceChange)
	}
	if x.Basket == nil {
		x.Basket = []Line{}
	}
	if x.Status == "refund_due" {
		x.RefundDueKobo = x.RefundKobo()
	}
	return x, nil
}

// open fills the order's customer from its sealed envelope; an erased
// customer reads as empty.
func (o *Orders) open(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, x *Order) error {
	v, err := o.Vault.OpenTx(ctx, tx, tenant, x.customerEnv)
	if errors.Is(err, pii.ErrErased) {
		return nil
	}
	if err != nil {
		return err
	}
	raw, _ := json.Marshal(v)
	return json.Unmarshal(raw, &x.Customer)
}

// GetOrder reads one order by reference, the customer opened.
func (o *Orders) GetOrder(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference string) (Order, error) {
	x, err := scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, tenant, reference))
	if err != nil {
		return x, err
	}
	return x, o.open(ctx, tx, tenant, &x)
}

// ListOrders reads the newest orders, with the customer opened. Status
// "open" is every order still needing the owner; kind narrows to one form.
func (o *Orders) ListOrders(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, status, kind string, limit int) ([]Order, error) {
	return o.ListOrdersOn(ctx, tx, tenant, nil, nil, status, kind, limit)
}

// ListOrdersPage is ListOrders (every status, every kind) from offset on,
// newest first: a page of the list, for a search that reads it a page at a
// time (chat refs).
func (o *Orders) ListOrdersPage(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, limit, offset int) ([]Order, error) {
	rows, err := tx.Query(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1
		ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`, tenant, max(1, min(limit, 200)), max(offset, 0))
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
	return list, nil
}

// orderKinds are what is ordered, whichever way it came: not a booking, an
// enquiry or a call asked for.
const orderKinds = `kind IN ('order', 'chat', 'app', 'trade')`

// OrdersCount is how many orders came in, those still open, and what they
// come to.
type OrdersCount struct {
	N, Open   int
	TotalKobo int64
}

// openStatuses are those of an order still needing the owner.
const openStatuses = `('received', 'awaiting_payment', 'paid', 'accepted', 'refund_due', 'price_changed', 'dispatched', 'on_the_way', 'arrived', 'proposed', 'changed')`

// OrdersBetween counts the orders that came in from from to to, but for
// those turned down, called off or never paid, and reads the newest limit
// of them, the customer opened. A zero from: those open now, whenever they
// came. places narrows to those places' orders (nil: all).
func (o *Orders) OrdersBetween(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, from, to time.Time, places []uuid.UUID, limit int) (OrdersCount, []Order, error) {
	where, args := `tenant_id = $1 AND `+orderKinds, []any{tenant}
	if from.IsZero() {
		where += ` AND status IN ` + openStatuses
	} else {
		args = append(args, from, to)
		where += ` AND created_at >= $2 AND created_at < $3 AND status NOT IN ('declined', 'cancelled', 'expired')`
	}
	if places != nil {
		args = append(args, places)
		where += fmt.Sprintf(` AND (place_id IS NULL OR place_id = ANY ($%d))`, len(args))
	}
	var n OrdersCount
	if err := tx.QueryRow(ctx, `SELECT count(*)::int, (count(*) FILTER (WHERE status IN `+openStatuses+`))::int, COALESCE(sum(total_kobo), 0)::bigint
		FROM storefront_orders WHERE `+where, args...).Scan(&n.N, &n.Open, &n.TotalKobo); err != nil {
		return n, nil, err
	}
	rows, err := tx.Query(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE `+where+fmt.Sprintf(` ORDER BY created_at DESC, id DESC LIMIT %d`, max(1, min(limit, 200))), args...)
	if err != nil {
		return n, nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Order, error) { return scanOrder(r) })
	if err != nil {
		return n, nil, err
	}
	for i := range list {
		if err := o.open(ctx, tx, tenant, &list[i]); err != nil {
			return n, nil, err
		}
	}
	return n, list, nil
}

// ListOrdersOn is ListOrders for one front's submissions (fronts F3; nil
// for every front's).
func (o *Orders) ListOrdersOn(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, front *uuid.UUID, places []uuid.UUID, status, kind string, limit int) ([]Order, error) {
	q := `SELECT ` + orderCols + ` FROM storefront_orders WHERE tenant_id = $1`
	args := []any{tenant}
	if front != nil {
		args = append(args, *front)
		q += fmt.Sprintf(` AND front_id = $%d`, len(args))
	}
	if places != nil {
		args = append(args, places)
		q += fmt.Sprintf(` AND (place_id IS NULL OR place_id = ANY ($%d))`, len(args))
	}
	if kind != "" {
		args = append(args, kind)
		q += fmt.Sprintf(` AND kind = $%d`, len(args))
	}
	switch status {
	case "":
	case "open":
		q += ` AND status IN ` + openStatuses
	default:
		args = append(args, status)
		q += fmt.Sprintf(` AND status = $%d`, len(args))
	}
	rows, err := tx.Query(ctx, q+fmt.Sprintf(` ORDER BY created_at DESC LIMIT %d`, max(1, min(limit, 200))), args...)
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
	return list, nil
}

// --- the inbox ---

// actionOf is the SQL condition on storefront_actions a for the action
// id (a nil id: the built-in action of the kind).
func actionOf(id, kind string) string {
	return `(a.id = ` + id + `::uuid OR (` + id + `::uuid IS NULL AND a.kind = ` + kind + ` AND a.builtin))`
}

type inboxRow struct {
	id, storefront, tenant uuid.UUID
	kind, reference        string
	statusHash, payload    []byte
	// action is the action submitted to (nil only for a row an older
	// public host wrote for a kind with no built-in action).
	action *uuid.UUID
}

// Drain takes waiting submissions from the inbox and processes each. A
// submission is removed from the inbox only when processed: one that
// fails is retried after its claim lapses.
func (o *Orders) Drain(ctx context.Context) error {
	rows, err := o.Pool.Query(ctx, `SELECT id, storefront_id, tenant_id, kind, reference, status_hash, payload, action_id FROM taskiem_storefront_inbox_claim(20)`)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (inboxRow, error) {
		var x inboxRow
		return x, r.Scan(&x.id, &x.storefront, &x.tenant, &x.kind, &x.reference, &x.statusHash, &x.payload, &x.action)
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, x := range list {
		if err := o.process(ctx, x); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", x.reference, err))
			continue
		}
		if _, err := o.Pool.Exec(ctx, `SELECT taskiem_storefront_inbox_done($1)`, x.id); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// process records a submission as an order, makes its payment page when it
// is paid at once, and starts its run when it may start. Each step is
// skipped when already done, so a retry carries on where it stopped. A new
// order or booking is first priced from the table (prices.go).
func (o *Orders) process(ctx context.Context, x inboxRow) error {
	sub, err := OpenSubmission(o.InboxKey, x.storefront, x.reference, x.payload)
	if err != nil {
		o.log().Error("storefront: an inbox payload that does not open; dropped", "reference", x.reference, "err", err)
		stuckwatch.Dropped(ctx, o.Pool, o.log(), stuckwatch.Orders, x.tenant)
		return nil
	}
	var ord Order
	var slug string
	var opts ActionOptions
	exists := false
	err = db.InTenantTx(ctx, o.Pool, []uuid.UUID{x.tenant}, func(tx pgx.Tx) error {
		var raw []byte
		if err := tx.QueryRow(ctx, `SELECT COALESCE(s.published_slug, s.slug), a.options FROM storefronts s
			JOIN storefront_actions a ON a.storefront_id = s.id AND `+actionOf("$2", "$3")+` WHERE s.id = $1`, x.storefront, x.action, x.kind).Scan(&slug, &raw); err != nil {
			return err
		}
		_ = json.Unmarshal(raw, &opts)
		existing, err := scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, x.tenant, x.reference))
		if err == nil {
			ord, exists = existing, true
			return nil
		}
		if errors.Is(err, ErrNoOrder) {
			return nil
		}
		return err
	})
	if err != nil {
		return err
	}
	if !exists {
		pc, changed, note, err := o.checkPrices(ctx, x, sub, opts)
		if err != nil {
			return err // the table did not answer: tried again shortly
		}
		err = db.InTenantTx(ctx, o.Pool, []uuid.UUID{x.tenant}, func(tx pgx.Tx) error {
			var err error
			ord, err = o.record(ctx, tx, x, sub, pc, changed, note)
			return err
		})
		if err != nil {
			return err
		}
	}
	return o.carryOn(ctx, x.tenant, ord, slug, opts.Connection, sub.Customer, sub.StatusKey)
}

// carryOn takes a recorded order the next step: tells the customer when it
// waits for them or cannot go ahead, makes the payment page when it is
// paid at once, or starts the run.
func (o *Orders) carryOn(ctx context.Context, tenant uuid.UUID, ord Order, slug, connection string, c Customer, statusKey string) error {
	switch {
	case ord.Status == "price_changed":
		return o.tell(ctx, tenant, ord.Reference, priceChangedText(o.CustomerLanguage(ctx, tenant), ord), "price:"+ord.Reference)
	case ord.Status == "cancelled" || ord.Status == "expired":
		if ord.Note == "" {
			return nil
		}
		return o.tell(ctx, tenant, ord.Reference, "Sorry, "+ord.Reference+" cannot go ahead: "+ord.Note+".", "gone:"+ord.Reference)
	case ord.Status == "awaiting_payment" && ord.PaidInShares:
		return nil // paid by its shares' own links (ShareLink), never one page for all
	case ord.Status == "awaiting_payment" && ord.PaymentURL == "":
		return o.createPayment(ctx, tenant, ord, c, statusKey, slug, connection) // the run starts once it is paid (CheckPayments)
	case ord.Status == "received" && ord.RunID == nil:
		return o.startRun(ctx, tenant, ord.Reference)
	}
	return nil
}

// checkPrices prices a submission from the table. It returns an error to
// be tried again while the table does not answer, for up to
// PriceCheckGrace; after that it goes ahead with a note.
func (o *Orders) checkPrices(ctx context.Context, x inboxRow, sub Submission, opts ActionOptions) (PriceChange, bool, string, error) {
	if o.Live == nil || (sub.Kind != "order" && sub.Kind != "booking") {
		return PriceChange{}, false, "", nil
	}
	var ids []string
	if sub.Booking != nil {
		ids = []string{sub.Booking.ServiceID}
		if len(sub.Booking.Parts) > 0 {
			ids = nil
			for _, part := range sub.Booking.Parts {
				ids = append(ids, part.ServiceID)
			}
		}
	}
	// A line from one of the shop's Food or Shop fronts is priced from
	// that front's list (shopping plan P6c).
	fronts := map[string][]string{}
	for _, l := range sub.Basket {
		if l.Front != "" {
			fronts[l.Front] = append(fronts[l.Front], l.ID)
			continue
		}
		ids = append(ids, l.ID)
	}
	from := Source{Services: sub.Booking != nil}
	if sub.Booking == nil {
		// An order on a front other than the home page draws on its
		// front's list (fronts F3).
		var raw []byte
		err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{x.tenant}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT b.config FROM storefront_actions a JOIN storefront_fronts f ON f.id = a.front_id AND f.slug <> ''
				JOIN storefront_blocks b ON b.front_id = f.id AND b.kind = 'list' WHERE a.id = $1 ORDER BY b.position LIMIT 1`, x.action).Scan(&raw)
		})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return PriceChange{}, false, "", err
		}
		var lc ListConfig
		if raw != nil && json.Unmarshal(raw, &lc) == nil && lc.Table != nil {
			from.Table, from.Columns = lc.Table, lc.Columns
		}
	}
	live, err := o.Live.Items(ctx, x.tenant, from, ids)
	for front, fids := range fronts {
		if err != nil {
			break
		}
		var src Source
		var ok bool
		if src, ok, err = o.frontSource(ctx, x, front); err != nil || !ok {
			continue // no such front any more: its lines are gone
		}
		var got map[string]Item
		if got, err = o.Live.Items(ctx, x.tenant, src, fids); err == nil {
			for id, it := range got {
				live[Line{Front: front, ID: id}.Key()] = it
			}
		}
	}
	var pf PackagesField
	var only []string
	if err == nil {
		// The page as published: what a package costs, and the rows a
		// basket offers. Unread, prices are not checked, as when the table
		// does not answer: never every package line gone.
		pf, only, err = o.publishedForm(ctx, x)
	}
	if err == nil && sub.DiscountCode != "" {
		err = db.InTenantTx(ctx, o.Pool, []uuid.UUID{x.tenant}, func(tx pgx.Tx) (err error) {
			pf.Discount, err = DiscountTx(ctx, tx, x.tenant, sub.DiscountCode)
			return err
		})
	}
	if err != nil {
		if o.now().Sub(sub.Submitted) < PriceCheckGrace {
			return PriceChange{}, false, "", fmt.Errorf("price check: %w", err)
		}
		o.log().Warn("storefront: prices not checked; the table or the published page could not be read", "reference", x.reference, "err", err)
		return PriceChange{}, false, "Prices were not checked: the table could not be read", nil
	}
	// A row the form's basket does not name is gone, as a row the table
	// lost is: the form never offered it.
	for id, it := range live {
		// The form's extra is offered beside its basket, not in it.
		if !strings.Contains(id, FrontSep) && !OnForm(it, only) && (pf.Extra == nil || pf.Extra.Item != id) {
			delete(live, id)
		}
	}
	pc, changed := reprice(sub, live, opts, pf)
	return pc, changed, "", nil
}

// JointFronts are the fronts whose items go in the shop's one order
// (shopping plan P6c): the Food and Shop fronts that sell from a bag of
// every row, while the home page's order form is open and does too.
func (m Model) JointFronts() []PublicFront {
	act, ok := orderAction(m.Home().Actions)
	if !ok || !Joinable(act) {
		return nil
	}
	var out []PublicFront
	for _, f := range m.Fronts {
		if f.Slug == "" || (f.Kind != "food" && f.Kind != "shop") {
			continue
		}
		if a, ok := orderAction(f.Actions); ok && Joinable(a) {
			out = append(out, f)
		}
	}
	return out
}

func orderAction(list []PublicAction) (PublicAction, bool) {
	for _, a := range list {
		if a.Ref() == "order" {
			return a, true
		}
	}
	return PublicAction{}, false
}

// Joinable reports whether an order form sells from a bag of every row
// of its list: not one product, packages or chosen rows alone.
func Joinable(act PublicAction) bool {
	form := EffectiveForm(act.Form, act.Kind)
	return HasWidget(form, "basket") && !HasWidget(form, "packages") && BasketItems(form) == nil && OneItem(form) == ""
}

// frontSource is where a Food or Shop front's list is read from, by the
// front's address on the submission's storefront; ok is false when there
// is no such front, enabled, of those kinds, or when its items no longer
// go in the shop's one order as published (its order form turned off,
// or no longer a bag of every row): its lines are then gone.
func (o *Orders) frontSource(ctx context.Context, x inboxRow, front string) (Source, bool, error) {
	var raw []byte
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{x.tenant}, func(tx pgx.Tx) error {
		m, err := PublishedModel(ctx, tx, x.tenant)
		if errors.Is(err, ErrNotFound) {
			return pgx.ErrNoRows
		}
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(m.JointFronts(), func(f PublicFront) bool { return f.Slug == front }) {
			return pgx.ErrNoRows
		}
		return tx.QueryRow(ctx, `SELECT b.config FROM storefront_fronts f JOIN storefront_blocks b ON b.front_id = f.id AND b.kind = 'list'
			WHERE f.storefront_id = $1 AND f.slug = $2 AND f.slug <> '' AND f.enabled AND f.kind IN ('food', 'shop') ORDER BY b.position LIMIT 1`, x.storefront, front).Scan(&raw)
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return Source{}, false, nil
	case err != nil:
		return Source{}, false, err
	}
	// A list that names no table reads as no front: its lines are gone.
	var lc ListConfig
	_ = json.Unmarshal(raw, &lc)
	return Source{Table: lc.Table, Columns: lc.Columns}, lc.Table != nil, nil
}

// publishedForm reads the action a submission was sent to as the
// storefront has it published now: its packages field (what a package
// costs; none when it sells no packages, whose lines are then gone) and
// the rows its basket names (nil: every row).
func (o *Orders) publishedForm(ctx context.Context, x inboxRow) (PackagesField, []string, error) {
	var pf PackagesField
	var only []string
	if x.action == nil {
		return pf, nil, nil
	}
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{x.tenant}, func(tx pgx.Tx) error {
		m, err := PublishedModel(ctx, tx, x.tenant)
		if errors.Is(err, ErrNotFound) {
			return nil // never published: nothing it offers
		}
		if err != nil {
			return err
		}
		for _, f := range m.Fronts {
			for _, a := range f.Actions {
				if a.ID != nil && *a.ID == *x.action {
					pf, _ = FormPackages(a.Form)
					pf.Extra = a.Extra
					only = BasketItems(a.Form)
				}
			}
		}
		return nil
	})
	return pf, only, err
}

func priceChangedText(l lang.Tag, ord Order) string {
	pc := ord.PriceChange
	if pc == nil {
		return ""
	}
	t := lang.Default().Text(l, "customer.prices_changed", "reference", ord.Reference)
	if len(pc.Gone) > 0 {
		t += " " + lang.Default().Text(l, "customer.prices_changed_gone", "items", goneList(pc.Gone))
	}
	return t + " " + lang.Default().Text(l, "customer.prices_changed_total", "total", FormatNaira(pc.TotalKobo), "link", "{link}")
}

// goneList names at most three gone lines, each clipped, and counts the
// rest, so the message still fits an SMS however many are gone.
func goneList(gone []string) string {
	const most, longest = 3, 32
	names := make([]string, 0, most)
	for _, g := range gone[:min(len(gone), most)] {
		if r := []rune(g); len(r) > longest {
			g = string(r[:longest-1]) + "…"
		}
		names = append(names, g)
	}
	t := strings.Join(names, ", ")
	if n := len(gone) - most; n > 0 {
		t += fmt.Sprintf(" and %d more", n)
	}
	return t
}

// smsText keeps a customer's SMS within the parts the sender allows. One
// character outside GSM-7 (a naira sign, a dash in a product's name) makes
// the whole message UCS-2, 67 characters a part; when it would not fit,
// the naira is written N, typographic marks their plain forms, and any
// other such character dropped, which keeps it GSM-7, 153 a part.
func smsText(senderName, text string) string {
	if sender.Segments(senderName+": "+text) <= sender.MaxSegments {
		return text
	}
	text = strings.NewReplacer("₦", "N", "…", "...", "–", "-", "—", "-", "‘", "'", "’", "'", "“", "\"", "”", "\"").Replace(text)
	return strings.Map(func(r rune) rune {
		if sender.GSM7(r) {
			return r
		}
		return -1
	}, text)
}

// record seals the customer and writes the order, at the table's prices
// when they changed. A booking keeps the slot it held.
func (o *Orders) record(ctx context.Context, tx pgx.Tx, x inboxRow, sub Submission, pc PriceChange, changed bool, note string) (Order, error) {
	// Where it goes (busy day phase 7): the pickup place chosen, the place
	// serving its delivery area, else the main place.
	var pickup *uuid.UUID
	if id, err := uuid.Parse(sub.PickupPlace); err == nil && sub.Fulfilment != "delivery" {
		pickup = &id
	}
	if _, err := tx.Exec(ctx, `INSERT INTO business_places (tenant_id, name, main) VALUES ($1, 'Main', true) ON CONFLICT (tenant_id) WHERE main DO NOTHING`, x.tenant); err != nil {
		return Order{}, err
	}
	var place uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT taskiem_route_place($1, $2, $3, $4)`, x.tenant, sub.Fulfilment, sub.Zone, pickup).Scan(&place); err != nil {
		return Order{}, err
	}
	if sub.Kind == "order" || sub.Kind == "app" {
		// Today's limits at its place, checked again with their counts
		// locked: orders sent together may each have seen the last one left
		// (made_daily.go).
		over, err := OverDailyTx(ctx, tx, x.tenant, place, sub.Basket)
		if err != nil {
			return Order{}, err
		}
		if len(over) > 0 {
			pc, changed = dropOver(sub, pc, changed, over)
		}
	}
	// The order's code, asked again with its row locked: orders sent
	// together may each have seen its last use (ecommerce §9.2). One used
	// up since takes nothing off, and the buyer is asked, as for a code
	// the price check found gone.
	if code := CleanCode(sub.DiscountCode); code != "" && sub.DiscountKobo > 0 {
		usable, err := lockDiscountTx(ctx, tx, x.tenant, code)
		if err != nil {
			return Order{}, err
		}
		if !usable {
			pc, changed = dropDiscount(sub, pc, changed)
		}
	}
	envPhone, err := o.Vault.SealTx(ctx, tx, x.tenant, "phone", sub.Customer.Phone)
	if err != nil {
		return Order{}, err
	}
	subject, _ := envPhone["subject"].(string)
	customer, err := o.Vault.SealUnderTx(ctx, tx, x.tenant, subject, "customer", sub.Customer)
	if err != nil {
		return Order{}, err
	}
	var key map[string]any
	if sub.StatusKey != "" {
		if key, err = o.Vault.SealUnderTx(ctx, tx, x.tenant, subject, "status_key", sub.StatusKey); err != nil {
			return Order{}, err
		}
	}
	status, payment := "received", sub.Payment
	var expires *time.Time
	payable := sub.TotalKobo
	if sub.DepositKobo > 0 {
		payable = sub.DepositKobo
	}
	if !takesPayment(sub.Kind) || payable < 100 || sub.Waitlist {
		payment = "none"
	}
	if payment == "on_delivery" && (sub.Kind != "order" || sub.Fulfilment != "delivery") {
		payment = "after_accept"
	}
	if payment == "at_order" && sub.Kind == "booking" && o.TakesMoney != nil {
		// Paid when booking, but the business cannot take the money online
		// now: it is taken as one paid after acceptance, for the business to
		// say how, never made and cancelled at once (its pages say the same:
		// publicweb's payWords, api's bookingPay).
		var connection string
		if err := tx.QueryRow(ctx, `SELECT COALESCE(a.options->>'connection', '') FROM storefront_actions a WHERE a.storefront_id = $1 AND `+actionOf("$2", "$3"),
			x.storefront, x.action, x.kind).Scan(&connection); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Order{}, err
		}
		takes, err := o.TakesMoney(ctx, tx, connection)
		if err != nil {
			return Order{}, err
		}
		if !takes {
			payment = "after_accept"
		}
	}
	inShares := sub.InShares && sub.Channel == "app" && (payment == "at_order" || payment == "after_accept")
	if payment == "at_order" {
		status = "awaiting_payment"
		e := o.now().Add(PaymentTTL)
		if inShares {
			e = o.now().Add(ShareTTL)
		}
		expires = &e
	}
	// A commitment (ecommerce §9.3): an order paid at the door pays a part
	// when ordering, by the form's own setting, never the submission's.
	// The order waits for it as one paid when ordering does.
	var commitment *int64
	if payment == "on_delivery" && sub.Kind == "order" {
		var c int64
		err := tx.QueryRow(ctx, `SELECT COALESCE((a.options->>'commitment_kobo')::bigint, 0) FROM storefront_actions a
			WHERE a.storefront_id = $1 AND `+actionOf("$2", "$3"), x.storefront, x.action, x.kind).Scan(&c)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Order{}, err
		}
		if c >= MinDepositKobo && c < sub.TotalKobo {
			commitment = &c
			status = "awaiting_payment"
			e := o.now().Add(PaymentTTL)
			expires = &e
		}
	}
	var change []byte
	switch {
	case changed && (len(pc.Gone) > 0 && (sub.Booking != nil || sub.Hire != nil || len(pc.Basket) == 0)):
		status, expires, note = "cancelled", nil, "no longer available: "+strings.Join(pc.Gone, ", ")
	case changed:
		status = "price_changed"
		e := o.now().Add(24 * time.Hour)
		expires = &e
		change, _ = json.Marshal(pc)
	}
	basket, _ := json.Marshal(sub.Basket)
	var fulfilment *string
	if sub.Fulfilment != "" {
		fulfilment = &sub.Fulfilment
	}
	var deposit *int64
	if sub.DepositKobo > 0 && sub.DepositKobo < sub.TotalKobo {
		deposit = &sub.DepositKobo
	}
	b := sub.Booking
	if sub.Kind == "booking" && b == nil {
		return Order{}, fmt.Errorf("%w: a booking without its time", ErrInvalid)
	}
	var serviceID, serviceName *string
	var starts, ends *time.Time
	if b != nil {
		serviceID, serviceName, starts, ends = &b.ServiceID, &b.ServiceName, &b.Start, &b.End
	}
	// A hire's item and dates in the same columns: from its first day to
	// the end of its last, the day it is due back (fronts F5).
	h := sub.Hire
	if (sub.Kind == "hire" || sub.Kind == "space" || sub.Kind == "tickets" || sub.Kind == "class") && h == nil {
		return Order{}, fmt.Errorf("%w: a hire without its dates", ErrInvalid)
	}
	if h != nil {
		serviceID, serviceName = &h.ItemID, &h.Item
		// An order of several items is named by them all (shopping plan
		// P6b); the first is its item.
		if len(h.Lines) > 1 {
			names := make([]string, len(h.Lines))
			for i, l := range h.Lines {
				names[i] = l.Item
			}
			all := strings.Join(names, ", ")
			if r := []rune(all); len(r) > 200 {
				all = string(r[:199]) + "…"
			}
			serviceName = &all
		}
		// A ticket or a place has its event's or class's start, and no end.
		if !h.From.IsZero() {
			starts = &h.From
		}
		if !h.Until.IsZero() {
			ends = &h.Until
		}
	}
	var noteArg *string
	if note != "" {
		noteArg = &note
	}
	var zone *string
	var delivery *int64
	if sub.Zone != "" && sub.Fulfilment == "delivery" {
		zone = &sub.Zone
		if sub.DeliveryKobo > 0 {
			delivery = &sub.DeliveryKobo
		}
	}
	// The answers to the action's own questions, sealed under the
	// customer as their details are (fronts §5.5).
	var answers map[string]any
	var form []byte
	if err := tx.QueryRow(ctx, `SELECT a.form FROM storefront_actions a WHERE a.storefront_id = $1 AND `+actionOf("$2", "$3"), x.storefront, x.action, x.kind).
		Scan(&form); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Order{}, err
	}
	if kept := keepAsked(sub.Answers, EffectiveForm(form, x.kind)); kept != nil {
		if answers, err = o.Vault.SealUnderTx(ctx, tx, x.tenant, subject, "answers", kept); err != nil {
			return Order{}, err
		}
	}
	id := uuid.Must(uuid.NewV7())
	// An order placed in the app is of the kind app, and an order or a
	// booking placed there is linked to its person (taskiem-for-everyone
	// §8.4); the action it names is the page's own.
	storedKind := x.kind
	var person *uuid.UUID
	if sub.Channel == "app" {
		if x.kind == "order" {
			storedKind = "app"
		}
		if p, err := uuid.Parse(sub.PersonID); err == nil {
			person = &p
		}
	}
	// The submission names its action and front (fronts §5.5).
	if tag, err := tx.Exec(ctx, `INSERT INTO storefront_orders (id, tenant_id, storefront_id, kind, reference, status_hash, status, customer, subject_id, basket,
		total_kobo, fulfilment, payment, expires_at, status_key, deposit_kobo, service_id, service_name, starts_at, ends_at, price_change, note, zone, delivery_kobo,
		action_id, front_id, answers, instalments, waitlist, person_id, paid_in_shares, place_id)
		SELECT $1, $2, $3, $29, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, a.id, a.front_id, $26, $27, $28, $30, $31, $32
		  FROM storefront_actions a WHERE a.storefront_id = $3 AND `+actionOf("$25", "$4"),
		id, x.tenant, x.storefront, x.kind, x.reference, x.statusHash, status, customer, subject, basket, sub.TotalKobo, fulfilment, payment, expires,
		key, deposit, serviceID, serviceName, starts, ends, change, noteArg, zone, delivery, x.action, answers, max(1, min(MaxInstalments, sub.Instalments)), sub.Waitlist,
		storedKind, person, inShares, place); err != nil {
		return Order{}, err
	} else if tag.RowsAffected() == 0 {
		return Order{}, fmt.Errorf("storefront: no %s action for this storefront", x.kind)
	}
	if src := CleanSource(sub.Source); src != "" {
		if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET source = $3 WHERE tenant_id = $1 AND id = $2`, x.tenant, id, src); err != nil {
			return Order{}, err
		}
	}
	if commitment != nil {
		if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET commitment_kobo = $3 WHERE tenant_id = $1 AND id = $2`, x.tenant, id, *commitment); err != nil {
			return Order{}, err
		}
	}
	// The code the order used and what came off; a code tied to a source
	// names it for an order that came with none (ecommerce §9.2).
	if code := CleanCode(sub.DiscountCode); code != "" && sub.DiscountKobo > 0 {
		if _, err := tx.Exec(ctx, `UPDATE storefront_orders o SET discount_code = $3, discount_kobo = $4,
				source = COALESCE(o.source, (SELECT c.source FROM discount_codes c WHERE c.tenant_id = o.tenant_id AND c.code = $3))
			WHERE o.tenant_id = $1 AND o.id = $2`, x.tenant, id, code, sub.DiscountKobo); err != nil {
			return Order{}, err
		}
	}
	if o.PhoneIndex != nil {
		if err := o.PhoneIndex.WriteTx(ctx, tx, x.tenant, id, sub.Customer.Phone); err != nil {
			return Order{}, err
		}
	}
	if o.FormSent != nil && x.action != nil && x.kind == "order" {
		// A form left half-filled by this buyer: forgotten, or came back
		// after its follow-up (forms-that-sell §6.1).
		if err := o.FormSent(ctx, tx, x.tenant, *x.action, sub.Customer.Phone, sub.Customer.Email, x.statusHash); err != nil {
			return Order{}, err
		}
	}
	if b != nil {
		kept := true
		if status == "cancelled" {
			_, err = tx.Exec(ctx, `DELETE FROM storefront_claims WHERE reference = $1`, x.reference)
		} else {
			kept, err = keepHold(ctx, tx, x.tenant, x.storefront, x.reference, *b, expires)
		}
		if err != nil {
			return Order{}, err
		}
		if !kept {
			status, note = "expired", "that time was taken before the booking was recorded; please book another"
			if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = $2, note = $3, expires_at = NULL WHERE id = $1`, id, status, note); err != nil {
				return Order{}, err
			}
		}
	}
	if h != nil && !sub.Waitlist {
		// The claim taken with the submission is kept until the order's
		// payment is due, or for as long as the hire lives; one that lapsed
		// before the hire was recorded is not taken again.
		var tag pgconn.CommandTag
		if status == "cancelled" {
			_, err = tx.Exec(ctx, `DELETE FROM storefront_claims WHERE reference = $1`, x.reference)
		} else {
			tag, err = tx.Exec(ctx, `UPDATE storefront_claims SET expires_at = $2 WHERE reference = $1 AND (expires_at IS NULL OR expires_at > now())`, x.reference, expires)
		}
		if err != nil {
			return Order{}, err
		}
		if status != "cancelled" && tag.RowsAffected() == 0 {
			status, note = "expired", "those dates were taken before the hire was recorded; please choose others"
			if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = $2, note = $3, expires_at = NULL WHERE id = $1`, id, status, note); err != nil {
				return Order{}, err
			}
		}
	}
	if err := audit(ctx, tx, x.tenant, "storefront.order_received", x.reference, map[string]any{"kind": x.kind, "total_kobo": sub.TotalKobo, "payment": payment,
		"channel": sub.Channel, "status": status}); err != nil {
		return Order{}, err
	}
	return scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE id = $1`, id))
}

// keepHold keeps a booking's slot until expires (nil: for as long as the
// booking lives). A hold that lapsed before the booking was recorded is
// taken again if the slot is still free; kept is false when it is not.
func keepHold(ctx context.Context, tx pgx.Tx, tenant, storefront uuid.UUID, reference string, b Booked, expires *time.Time) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE storefront_claims SET expires_at = $2 WHERE reference = $1 AND (expires_at IS NULL OR expires_at > now())`, reference, expires)
	if err != nil || tag.RowsAffected() == 1 {
		return err == nil, err
	}
	if _, err := tx.Exec(ctx, `SELECT taskiem_storefront_lock($1)`, storefront); err != nil {
		return false, err
	}
	var free bool
	if err := tx.QueryRow(ctx, `SELECT taskiem_storefront_slot_free($1, $2, $3, $4, $5, $6)`, storefront, reference, b.ServiceID, b.Start, b.Until, b.Capacity).Scan(&free); err != nil || !free {
		return false, err
	}
	// The lapsed hold goes, and the slot is held again.
	if _, err := tx.Exec(ctx, `DELETE FROM storefront_claims WHERE reference = $1`, reference); err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO storefront_claims (reference, storefront_id, tenant_id, item_id, starts_at, until_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		reference, storefront, tenant, b.ServiceID, b.Start, b.Until, expires)
	return err == nil, err
}

// paymentKey is an order's reference at the payment provider: fixed for
// the order, so making its page twice cannot make two payments.
func paymentKey(id uuid.UUID) string { return "tsk_sf_" + hex.EncodeToString(id[:]) }

// statusURL is the customer's status page for an order.
func (o *Orders) statusURL(slug, reference, key string) string {
	u := "https://" + slug + "." + o.PreviewDomain + "/o/" + reference
	if key != "" {
		u += "?k=" + key
	}
	return u
}

// payerEmail is the customer's email, or a placeholder at the platform's
// domain: Paystack requires one.
func (o *Orders) payerEmail(c Customer, reference string) string {
	if c.Email != "" {
		return c.Email
	}
	return "orders+" + strings.ToLower(strings.ReplaceAll(reference, "-", "")) + "@" + o.PreviewDomain
}

// payNowKobo is what an order's payment page charges: its commitment
// while it waits for one, else its deposit or total.
func (x Order) payNowKobo() int64 {
	if x.Committing() {
		return x.AskedKobo()
	}
	return x.Payable()
}

// noWayNote is on an order cancelled because its customer had no way to pay
// for it.
const noWayNote = "Your customer had no way to pay, so it was cancelled: connect Paystack, or set up your Taskiem wallet to receive money."

// noWayBookingNote is on a booking to be paid once accepted whose customer
// cannot be sent a way to pay online.
const noWayBookingNote = "Your customer cannot pay online yet: tell them how to pay you. To take payment online, connect Paystack, or set up your Taskiem wallet to receive money."

func (o *Orders) createPayment(ctx context.Context, tenant uuid.UUID, ord Order, c Customer, statusKey, slug, connection string) error {
	if o.TakesMoney != nil {
		// No way to take the money (no Paystack connected, or the wallet not
		// set up): said to the customer and on the order at once, rather
		// than a payment page that never comes.
		takes := true
		if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			if takes, err = o.TakesMoney(ctx, tx, connection); err != nil || takes {
				return err
			}
			if _, err = tx.Exec(ctx, `UPDATE storefront_orders SET status = 'cancelled', expires_at = NULL, note = $3, updated_at = now()
				WHERE tenant_id = $1 AND id = $2 AND status = 'awaiting_payment' AND paid_kobo = 0`, tenant, ord.ID, noWayNote); err != nil {
				return err
			}
			if _, err = tx.Exec(ctx, `DELETE FROM storefront_claims WHERE reference = $1`, ord.Reference); err != nil {
				return err
			}
			return audit(ctx, tx, tenant, "storefront.order_no_way_to_pay", ord.Reference, map[string]any{"connection": connection})
		}); err != nil {
			return err
		}
		if !takes {
			if err := o.tell(ctx, tenant, ord.Reference, lang.Default().Text(o.CustomerLanguage(ctx, tenant), "customer.order_no_way_to_pay", "reference", ord.Reference), "gone:"+ord.Reference); err != nil {
				return err
			}
			// The business too: a customer it lost, until it can take money.
			return o.tellOwner(ctx, tenant, ord.ID, ord.Reference+" was cancelled: your customer had no way to pay",
				"Connect Paystack, or set up your Taskiem wallet to receive money. Then ask them to order again, or call them.")
		}
	}
	name, card := paystackConnection(connection)
	if !card {
		// Another rail's form: the customer pays by bank transfer from the
		// status page (N3), and no card page is made.
		return nil
	}
	if o.Payments == nil {
		return errors.New("storefront: no payment provider is configured")
	}
	url, ref, err := o.Payments.Create(ctx, tenant, name, PaymentRequest{Reference: paymentKey(ord.ID), AmountKobo: ord.payNowKobo(),
		Email: o.payerEmail(c, ord.Reference), CallbackURL: o.statusURL(slug, ord.Reference, statusKey),
		Metadata: map[string]any{"storefront_reference": ord.Reference}})
	if err != nil {
		return err
	}
	return db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE storefront_orders SET payment_url = $3, payment_ref = $4, updated_at = now() WHERE tenant_id = $1 AND id = $2`,
			tenant, ord.ID, url, ref)
		return err
	})
}

// RefundKobo is what a refund gives back: what was paid, less what was
// already given back for items taken off it.
func (x Order) RefundKobo() int64 {
	paid := x.Payable()
	if x.PaidKobo > 0 {
		paid = x.PaidKobo
	}
	return max(paid-x.PartRefundedKobo, 0)
}

// Payable is what is paid online: the deposit, or the total.
func (x Order) Payable() int64 {
	if x.DepositKobo != nil {
		return *x.DepositKobo
	}
	return x.TotalKobo
}

// StartTrade starts the order workflow's run for a linked business's
// order (kind trade, business links §7), as a submission's starts: the
// order names the business's built-in order action, so its workflow.
func (o *Orders) StartTrade(ctx context.Context, tenant uuid.UUID, reference string) error {
	return o.startRun(ctx, tenant, reference)
}

// DueKobo is what the order costs: its total and anything added since (a
// late fee).
func (x Order) DueKobo() int64 { return x.TotalKobo + x.ExtraKobo }

// BalanceKobo is what is left to pay on it.
func (x Order) BalanceKobo() int64 { return max(x.DueKobo()-x.PaidKobo, 0) }

// PayableStatuses are the states in which an order may still be paid
// (part paid included); every other state is closed (declined, expired,
// cancelled, completed, refund_due, refunded, no_show) or waits for the
// customer first (price_changed).
var PayableStatuses = []string{"awaiting_payment", "accepted", "received", "paid", "dispatched", "on_the_way", "arrived"}

// PayableNow is whether an order can be paid now, through a pay link, by
// its status, how it is paid and what is left to pay
// (docs/spec/taskiem-for-everyone.md §13): something is left, it is paid
// in the app (not "none"), its state is one of PayableStatuses, and it is
// not waiting to be accepted before it is paid. Orders on You's Pay and
// every pay link a person is given follow it; taskiem_order_payable_now
// (migration 00467) is the same rule in SQL (TestPayableNowMatchesSQL).
func PayableNow(status, payment string, leftKobo int64) bool {
	if leftKobo <= 0 || payment == "" || payment == "none" || !slices.Contains(PayableStatuses, status) {
		return false
	}
	return status != "received" || payment != "after_accept"
}

// PayableNow is the order's PayableNow.
func (x Order) PayableNow() bool { return PayableNow(x.Status, x.Payment, x.BalanceKobo()) }

// AskedKobo is what the order asks for now: the rest of an open later
// step, or, while it waits for its first payment, the rest of its deposit
// or total; 0 when it asks for nothing.
func (x Order) AskedKobo() int64 {
	switch {
	case x.PayToKobo != nil:
		return max(*x.PayToKobo-x.PaidKobo, 0)
	case x.Committing():
		return max(*x.CommitmentKobo-x.PaidKobo, 0)
	case x.PaidAt == nil:
		return max(x.Payable()-x.PaidKobo, 0)
	case x.RestOwed():
		return x.BalanceKobo()
	}
	return 0
}

// LeftKobo is what is still to pay on an order that was paid before (a
// deposit, a first instalment); 0 when it is paid in full, never paid, or
// closed. An order with something left is never said to be paid.
func (x Order) LeftKobo() int64 {
	if x.RestOwed() || x.PaidAt != nil && x.PayToKobo != nil && x.Matchable() {
		return x.BalanceKobo()
	}
	return 0
}

// RestOwed is whether an order or a booking has its deposit paid and the
// rest still to pay, with nothing asking for it by itself: the business
// takes it when it is ready or delivered, and it can be recorded, matched
// or paid at any time. A hire's, a space's, a quote's and a class's rest is
// asked by their own workflow, as a step (stepLink).
func (x Order) RestOwed() bool {
	if x.PaidAt == nil || x.PayToKobo != nil || x.DepositKobo == nil || x.PaidKobo <= 0 || x.PaidInShares || x.BalanceKobo() < 100 {
		return false
	}
	switch x.Kind {
	case "order", "chat", "app", "booking":
	default:
		return false
	}
	return x.Status == "completed" || slices.Contains(PayableStatuses, x.Status) && x.Status != "awaiting_payment"
}

// Committing is whether the order waits for its commitment: the part of
// an order paid at the door that is paid when ordering (ecommerce §9.3).
func (x Order) Committing() bool {
	return x.CommitmentKobo != nil && x.PaidAt == nil && x.Status == "awaiting_payment" && x.PaidKobo < *x.CommitmentKobo
}

// DoorKobo is what is taken at the door for an order paid on delivery:
// what it costs less what was paid before (a commitment); 0 when the
// order is not paid at the door or is paid.
func (x Order) DoorKobo() int64 {
	if x.Payment != "on_delivery" || x.PaidAt != nil {
		return 0
	}
	return max(x.Payable()-x.PaidKobo, 0)
}

// PaymentState is unpaid, part_paid or paid, from what was paid against
// what it costs.
func (x Order) PaymentState() string {
	switch {
	case x.PaidKobo <= 0:
		return "unpaid"
	case x.PaidKobo < x.DueKobo():
		return "part_paid"
	}
	return "paid"
}

// whenUnpaid is what the order's run does on an unpaid plan. One the
// business's own page took always starts: the page stops taking them
// itself (orders_paused, PausedUnpaid), and a customer whose order was
// taken is never left waiting. One from another tool or a linked business
// comes without asking the page, so it starts only if it came in before
// orders stopped.
func whenUnpaid(ord Order, outside bool) runtime.WhenUnpaid {
	if ord.Kind == "trade" || outside {
		return runtime.UnpaidUntilOrdersStop
	}
	return runtime.UnpaidAlways
}

// startRun starts the run of the workflow deployed for the order's form,
// in prod. An order with no such workflow stays received, with a note.
func (o *Orders) startRun(ctx context.Context, tenant uuid.UUID, reference string) error {
	var ord Order
	var wf uuid.UUID
	var version int
	var slug, name string
	var found, autoConfirm, outside, noWay bool
	var rec submissionRecord
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		if ord, err = o.GetOrder(ctx, tx, tenant, reference); err != nil {
			return err
		}
		// Not ord.Source: a page's order has one too, from its link.
		if err := tx.QueryRow(ctx, `SELECT outside_source IS NOT NULL FROM storefront_orders WHERE tenant_id = $1 AND id = $2`, tenant, ord.ID).Scan(&outside); err != nil {
			return err
		}
		// A linked business's order (kind trade, business links §7) names
		// the built-in order action of the business's storefront, and so
		// has a record like any order's; a business without a storefront
		// takes such an order too, under its own name, with no action and
		// no record (and with no status link in a run's trigger.body).
		if ord.action != uuid.Nil {
			if rec, err = o.recordOf(ctx, tx, tenant, ord); err != nil {
				return err
			}
		}
		if ord.storefront == uuid.Nil {
			if err := tx.QueryRow(ctx, `SELECT name FROM tenants WHERE id = $1`, tenant).Scan(&name); err != nil {
				return err
			}
		} else {
			var draft []byte
			if err := tx.QueryRow(ctx, `SELECT COALESCE(published_slug, slug), draft FROM storefronts WHERE id = $1`, ord.storefront).Scan(&slug, &draft); err != nil {
				return err
			}
			var c Card
			_ = json.Unmarshal(draft, &c)
			name = c.Name
		}
		if ord.Kind == "booking" {
			sf, err := Get(ctx, tx, tenant)
			if err != nil {
				return err
			}
			autoConfirm = sf.Availability.AutoConfirm
			// Paid once accepted, but with no way to take the money online:
			// the run sends no payment link, which would be refused and end
			// it, its reminders with it. The business is told on the
			// booking, to say itself how it is paid.
			if ord.Payment == "after_accept" && ord.PaidAt == nil && ord.action != uuid.Nil && o.TakesMoney != nil {
				var connection string
				if err := tx.QueryRow(ctx, `SELECT COALESCE(options->>'connection', '') FROM storefront_actions WHERE id = $1`, ord.action).Scan(&connection); err != nil {
					return err
				}
				takes, err := o.TakesMoney(ctx, tx, connection)
				if err != nil {
					return err
				}
				if noWay = !takes; noWay {
					if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET note = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2 AND COALESCE(note, '') = ''`,
						tenant, ord.ID, noWayBookingNote); err != nil {
						return err
					}
				}
			}
		}
		// The workflow deployed on the order's action; a trade order with
		// no action (a business without a storefront, or whose storefront
		// has no built-in order action yet) starts the one deployed on the
		// built-in order kind by name, as a trigger deployed before its
		// action exists is kept (fronts F1c).
		if ord.action != uuid.Nil {
			err = tx.QueryRow(ctx, `SELECT workflow_id, version FROM triggers WHERE type = 'storefront' AND storefront_action_id = $1 AND environment = 'prod'`, ord.action).Scan(&wf, &version)
		} else {
			err = tx.QueryRow(ctx, `SELECT workflow_id, version FROM triggers WHERE type = 'storefront' AND storefront_action = 'order' AND environment = 'prod'`).Scan(&wf, &version)
		}
		if errors.Is(err, pgx.ErrNoRows) && ord.Kind == "trade" {
			// A linked business's order, worked by hand: nothing to set up.
			return nil
		}
		if errors.Is(err, pgx.ErrNoRows) {
			_, err = tx.Exec(ctx, `UPDATE storefront_orders SET note = 'No workflow is deployed for this form: set it up under Storefront.', updated_at = now()
				WHERE tenant_id = $1 AND id = $2`, tenant, ord.ID)
			return err
		}
		found = err == nil
		return err
	})
	if err != nil || !found {
		return err
	}
	paymentMode, paymentStatus := ord.Payment, "none"
	switch {
	case noWay:
		paymentMode = "none"
	case ord.PaidAt != nil:
		paymentStatus = "paid"
	case ord.Payment == "after_accept":
		paymentStatus = "due_after_accept"
	case ord.Payment == "on_delivery":
		paymentStatus = "on_delivery"
	}
	// An order placed in the app runs the business's order workflow, as
	// any order from its page does (taskiem-for-everyone §8.4).
	runKind := ord.Kind
	if runKind == "app" {
		runKind = "order"
	}
	// lines are the basket again under the record's name, so a package's
	// line reads the same in trigger.body and trigger.submission
	// (forms-that-sell §5.6).
	body := map[string]any{"reference": ord.Reference, "kind": runKind, "customer": ord.Customer, "basket": ord.Basket, "lines": ord.Basket, "total_kobo": ord.TotalKobo,
		"total": FormatNaira(ord.TotalKobo), "summary": Summary(ord.Basket), "fulfilment": ord.Fulfilment, "payment": map[string]any{"mode": paymentMode, "status": paymentStatus}}
	if ord.Source != "" {
		body["source"] = ord.Source
	}
	if ord.Zone != "" {
		// The delivery area and its fee (dispatch D1), in the summary too.
		body["zone"], body["delivery_kobo"], body["delivery_fee"] = ord.Zone, ord.DeliveryKobo, FormatNaira(ord.DeliveryKobo)
		body["summary"] = Summary(ord.Basket) + ", delivery to " + ord.Zone + " " + FormatNaira(ord.DeliveryKobo)
	}
	if k, v := reservedTime(ord, rec.instalmentDays); k != "" {
		body[k] = v
		body["summary"] = Summary(ord.Basket)
		if w, ok := v["when"].(string); ok {
			body["summary"] = ord.ServiceName + ", " + w
			if q, ok := v["qty"].(int); ok && q > 1 {
				body["summary"] = fmt.Sprintf("%d × %s, %s", q, ord.ServiceName, w)
			}
			// Several items (shopping plan P6b): each with how many.
			if items, ok := v["items"].([]map[string]any); ok && len(items) > 1 {
				body["summary"] = heldSummary(items) + ", " + w
			}
		}
	}
	dedup := ord.ID.String()
	// A hire or a space moved by its customer starts a new run, as a
	// booking moved does (shopping plan P6d).
	if (ord.Kind == "hire" || ord.Kind == "space") && ord.Version > 0 {
		dedup += fmt.Sprintf(":%d", ord.Version)
	}
	if ord.Kind == "booking" {
		body["booking"] = o.bookingBody(ord, autoConfirm)
		body["summary"] = ord.ServiceName + ", " + When(*ord.StartsAt)
		// A move starts a new run; one already decided skips the decision.
		body["event"] = "new"
		if ord.Version > 0 {
			dedup += fmt.Sprintf(":%d", ord.Version)
			if ord.DecidedAt != nil {
				body["event"] = "rescheduled"
			}
		}
	}
	raw, _ := json.Marshal(body)
	var trig map[string]any
	_ = json.Unmarshal(raw, &trig)
	// The run is given trigger.body as before, and Taskiem's record of
	// the submission and the customer's answers apart (fronts §5.5).
	extra, _ := json.Marshal(map[string]any{"submission": rec.submission(ord, paymentStatus), "answers": rec.answers})
	var apart map[string]any
	_ = json.Unmarshal(extra, &apart)
	st, err := o.Start(ctx, runtime.StartRequest{TenantID: tenant, WorkflowID: wf, Version: version, Environment: "prod",
		Trigger: map[string]any{"type": "storefront", "body": trig, "storefront": map[string]any{"slug": slug, "name": name},
			"submission": apart["submission"], "answers": apart["answers"]},
		StartedBy: "storefront:" + ord.Reference, TriggerID: "storefront/" + runKind, DedupKey: dedup,
		WhenUnpaid: whenUnpaid(ord, outside), TakenAt: ord.CreatedAt})
	note := ""
	if le, ok := runtime.IsLimit(err); ok {
		note, err = le.NotStarted(), nil
	}
	if err != nil {
		return err
	}
	if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if note != "" {
			_, err := tx.Exec(ctx, `UPDATE storefront_orders SET note = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, ord.ID, note)
			return err
		}
		// Started: the notes saying why it had not are cleared; others stay.
		_, err := tx.Exec(ctx, `UPDATE storefront_orders SET run_id = $3, note = CASE WHEN note LIKE 'No workflow%' OR note LIKE 'Not started:%' THEN NULL ELSE note END,
			updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, ord.ID, st.Ref.ID)
		return err
	}); err != nil {
		return err
	}
	if note == "" && o.Started != nil {
		run := st.Ref.ID
		ord.RunID = &run
		o.Started(ctx, tenant, ord)
	}
	return nil
}

// Summary is a basket in one line: "2 × Jollof rice, 1 × Zobo".
func Summary(lines []Line) string {
	parts := make([]string, len(lines))
	for i, l := range lines {
		parts[i] = fmt.Sprintf("%d × %s", l.Quantity, l.LineWords())
	}
	return strings.Join(parts, ", ")
}

// What is what an order is for, in one line: its basket; a booking's
// service and time; a hire's things, as many as are held at once, and its
// days; or a space and how long. Unlike Summary, it does not multiply the
// things by the days they are paid for.
func (ord Order) What() string {
	days := func(n int) string {
		if n == 1 {
			return "1 day"
		}
		return fmt.Sprintf("%d days", n)
	}
	timed := ord.StartsAt != nil && ord.EndsAt != nil
	switch {
	case ord.Kind == "booking" && len(ord.Basket) == 0:
		if ord.StartsAt == nil {
			return ord.ServiceName
		}
		return ord.ServiceName + ", " + When(*ord.StartsAt)
	case ord.Kind == "hire" && timed && len(ord.Basket) > 0:
		n := int(ord.EndsAt.Sub(*ord.StartsAt).Hours()/24 + 0.5)
		return heldSummary(heldItems(ord, n)) + ", " + days(max(n, 1))
	case ord.Kind == "space" && timed && len(ord.Basket) == 1:
		l := ord.Basket[0]
		if l.Unit == "day" {
			return l.Name + ", " + days(l.Quantity)
		}
		return l.Name + ", " + When(*ord.StartsAt) + " to " + ord.EndsAt.In(Lagos).Format("15:04")
	}
	return Summary(ord.Basket)
}

// --- payments ---

// CheckPayments asks the provider about every order waiting for its
// payment: paid ones move on (a run starts, or the waiting run is
// signalled), unpaid ones past their time expire.
func (o *Orders) CheckPayments(ctx context.Context) error {
	rows, err := o.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_storefront_payment_tenants()`)
	if err != nil {
		return err
	}
	tenants, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	var errs []error
	for _, t := range tenants {
		if err := o.checkTenant(ctx, t); err != nil {
			errs = append(errs, fmt.Errorf("tenant %s: %w", t, err))
		}
	}
	return errors.Join(errs...)
}

type due struct {
	id                         uuid.UUID
	reference, ref, connection string
	total                      int64
	expires                    *time.Time
	status, kind               string
	run                        *uuid.UUID
}

func (o *Orders) checkTenant(ctx context.Context, tenant uuid.UUID) error {
	var list []due
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		// Orders waiting for their first payment, and later steps (fronts
		// F5) paid by card: a step asks its own amount and never expires.
		rows, err := tx.Query(ctx, `SELECT o.id, o.reference, COALESCE(o.payment_ref, ''), COALESCE(a.options->>'connection', ''),
				CASE WHEN o.pay_to_kobo IS NOT NULL THEN o.pay_step_kobo ELSE COALESCE(o.commitment_kobo, o.deposit_kobo, o.total_kobo) END,
				CASE WHEN o.pay_to_kobo IS NULL THEN o.expires_at END, o.status, o.kind, o.run_id
			FROM storefront_orders o LEFT JOIN storefront_actions a ON a.id = o.action_id
			WHERE o.tenant_id = $1 AND o.kind <> 'trade' AND (o.status = 'awaiting_payment' AND o.pay_to_kobo IS NULL OR o.pay_to_kobo IS NOT NULL AND o.payment_ref IS NOT NULL)
			ORDER BY o.created_at LIMIT 100`, tenant)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (due, error) {
			var d due
			return d, r.Scan(&d.id, &d.reference, &d.ref, &d.connection, &d.total, &d.expires, &d.status, &d.kind, &d.run)
		})
		return err
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, d := range list {
		paid := false
		var amount int64
		if name, card := paystackConnection(d.connection); card && d.ref != "" && o.Payments != nil {
			var status string
			var err error
			status, amount, err = o.Payments.Verify(ctx, tenant, name, d.ref)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			paid = status == "paid" && amount >= d.total
		}
		switch {
		case paid:
			if err := o.markPaid(ctx, tenant, d, amount); err != nil {
				errs = append(errs, err)
			}
		case d.expires != nil && o.now().After(*d.expires):
			var decided bool
			var next string
			if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
				// Part paid (a share, a part matched to it) and not in full by
				// now: never silently expired, but refund_due, the business
				// told to send back what was paid (as a declined paid order).
				err := tx.QueryRow(ctx, `UPDATE storefront_orders SET status = CASE WHEN paid_kobo > 0 THEN 'refund_due' ELSE 'expired' END, updated_at = now()
					WHERE tenant_id = $1 AND id = $2 AND status = 'awaiting_payment'
					RETURNING decided_at IS NOT NULL, status`, tenant, d.id).Scan(&decided, &next)
				if errors.Is(err, pgx.ErrNoRows) {
					return nil
				}
				if err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `DELETE FROM storefront_claims WHERE reference = $1`, d.reference); err != nil {
					return err
				}
				// Accepted and never paid for: the stock it took goes back.
				if err := o.returnStockTx(ctx, tx, tenant, Order{ID: d.id, Reference: d.reference, Kind: d.kind}); err != nil {
					return err
				}
				if next == "refund_due" {
					return o.refundDueTx(ctx, tx, tenant, d.id, d.reference, "lapsed")
				}
				return audit(ctx, tx, tenant, "storefront.order_expired", d.reference, nil)
			}); err != nil {
				errs = append(errs, err)
				continue
			}
			// Money to send back: the customer told what they paid comes
			// back, in place of the lapse's own words, and the business at
			// once.
			refund := ""
			if next == "refund_due" {
				refund = o.lapsedRefund(ctx, tenant, d.reference, d.kind != "booking")
			}
			// A booking's run is ended and the customer told: its slot is
			// free again.
			if d.kind == "booking" {
				text := "The payment link for " + d.reference + " has expired, so the booking is cancelled. You are welcome to book again."
				if refund != "" {
					text = refund
				}
				if err := o.endBooking(ctx, tenant, d.reference, d.run, text, "expired:"+d.reference); err != nil {
					errs = append(errs, err)
				}
				continue
			}
			// An order confirmed from a customer's message (phase 2): they
			// are told in their thread; nothing of its stock went.
			if d.kind == "chat" {
				if o.ChatNotify != nil && next != "refund_due" {
					var ord Order
					err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
						var err error
						ord, err = o.GetOrder(ctx, tx, tenant, d.reference)
						return err
					})
					if err == nil {
						text := lang.Default().Text(o.CustomerLanguage(ctx, tenant), "customer.chat_expired", "reference", d.reference)
						err = o.ChatNotify(ctx, tenant, ord, text)
					}
					if err != nil {
						o.log().Warn("storefront: telling a customer their order lapsed", "reference", d.reference, "err", err)
					}
				}
				continue
			}
			// An order paid at once has no run yet to say it closed: its
			// customer, who may think they ordered, is told from here. (One
			// placed in the Taskiem app says so on its card.)
			if d.kind == "order" && !decided && next == "expired" {
				text := lang.Default().Text(o.CustomerLanguage(ctx, tenant), "customer.order_unpaid_closed", "reference", d.reference)
				if err := o.tell(ctx, tenant, d.reference, text, "expired:"+d.reference); err != nil {
					o.log().Warn("storefront: telling a customer their unpaid order closed", "reference", d.reference, "err", err)
				}
			}
			// A run waiting for the payment of an accepted order hears it
			// expired, and takes its expired path.
			if decided {
				if _, _, err := o.Signal(ctx, tenant, "prod", PaymentSignal, d.reference, "expired:"+d.reference, map[string]any{"reference": d.reference, "status": "expired"}); err != nil {
					errs = append(errs, err)
				}
			}
		}
	}
	// Shares of orders people placed together, paid by their own links.
	if err := o.checkShares(ctx, tenant); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// markPaid records a payment the provider confirmed, along the path
// matching takes too (CountPayment, matched.go): the money log entry for
// it, counted towards the order, and the order moved to paid, once,
// whichever of this check and the provider's event is first. An order
// paid at once starts its run; one paid after the owner accepted it wakes
// the run waiting for it.
func (o *Orders) markPaid(ctx context.Context, tenant uuid.UUID, d due, amount int64) error {
	var c Counted
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		in := PaymentIn{AmountKobo: amount, How: "exact", By: "system:" + checkoutChannel(d.connection), Reasons: []string{"paid through the order's checkout page"}}
		if o.MoneyLog != nil {
			id, _, err := o.MoneyLog.RecordTx(ctx, tx, tenant, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: checkoutChannel(d.connection),
				Reference: d.ref, Event: "payment.received", AmountKobo: &amount, Source: "lookup"})
			if err != nil {
				return err
			}
			in.EntryID = &id
		}
		var err error
		c, err = o.CountPayment(ctx, tx, tenant, d.reference, in)
		return err
	})
	if errors.Is(err, ErrDecision) {
		// Paid by other money meanwhile, or moved on: the payment waits in
		// the money log for a person.
		o.log().Warn("storefront: a checkout payment was not counted", "reference", d.reference, "err", err)
		o.NotCounted(ctx, tenant, d.reference, amount)
		return nil
	}
	if err != nil {
		return err
	}
	return o.Paid(ctx, tenant, c)
}

// --- what workflows do (the storefront platform connector) ---

// Decide moves an order: accept, decline, complete or cancel. Declining
// an order already paid leaves it refund_due: refunds are the owner's to
// make at the payment provider until the refund policy is decided.
// Accepting lowers the stock where the catalogue tracks it (short names
// the items there were too few of); a retry finishes what is left.
func (o *Orders) Decide(ctx context.Context, tenant uuid.UUID, reference, decision, note, actor string) (map[string]any, error) {
	var out map[string]any
	var accepted *Order
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		out, accepted, err = o.DecideTx(ctx, tx, tenant, reference, decision, note, actor)
		return err
	})
	if err != nil {
		return out, err
	}
	if decision == "complete" {
		o.tellDone(ctx, tenant, reference)
	}
	if accepted == nil {
		return out, nil
	}
	return o.afterAccept(ctx, tenant, *accepted, out)
}

// tellDone tells a customer their order is done (delivered, or collected),
// where they hear of it (StepTold), unless a rider delivered it: the
// rider's tap tells it, with the link to rate it.
func (o *Orders) tellDone(ctx context.Context, tenant uuid.UUID, reference string) {
	var ord Order
	var rider bool
	if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		if ord, err = o.GetOrder(ctx, tx, tenant, reference); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM deliveries WHERE tenant_id = $1 AND order_id = $2 AND status IN ('accepted', 'picked_up', 'arrived', 'delivered'))`,
			tenant, ord.ID).Scan(&rider)
	}); err != nil {
		o.log().Warn("storefront: telling a customer their order is done", "reference", reference, "err", err)
		return
	}
	if rider || ord.Status != "completed" || ord.Kind == "trade" || o.Messages == nil {
		return
	}
	say := "order_done_pickup"
	if ord.Fulfilment == "delivery" {
		say = "order_done_delivery"
	}
	if _, err := o.NotifySay(ctx, tenant, reference, say, "", "reference", reference); err != nil {
		o.log().Warn("storefront: telling a customer their order is done", "reference", reference, "err", err)
	}
}

// DecideTx is Decide's decision in the caller's transaction (a linked
// order's step takes it with its own record, business links §16.3): the
// order's status, its delivery and its slot. It answers the order when
// the decision accepts it, for the caller to lower its stock once the
// transaction commits (LowerStock), else nil.
func (o *Orders) DecideTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, reference, decision, note, actor string) (map[string]any, *Order, error) {
	var out map[string]any
	var accepted *Order
	err := func() error {
		ord, err := scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND reference = $2 FOR UPDATE`, tenant, reference))
		if err != nil {
			return err
		}
		next := ""
		switch decision {
		case "accept":
			switch ord.Status {
			case "accepted", "awaiting_payment", "paid":
				next = ord.Status // already
			case "received":
				next = "accepted"
			}
		case "decline":
			switch ord.Status {
			case "declined", "refund_due":
				next = ord.Status
			case "received", "accepted", "dispatched", "changed":
				next = "declined"
				if ord.PaidAt != nil || ord.PaidKobo > 0 {
					next = "refund_due"
				}
			case "paid":
				next = "refund_due"
			}
		case "complete":
			switch ord.Status {
			case "completed":
				next = ord.Status
			case "received", "accepted", "paid", "dispatched", "on_the_way", "arrived":
				next = "completed"
				// Delivered only once a rider or the business took it out.
				if !ownDelivery(actor) {
					if err := CanFinishTx(ctx, tx, tenant, ord); err != nil {
						return err
					}
				}
			}
		case "no_show":
			switch ord.Status {
			case "no_show":
				next = ord.Status
			case "accepted", "paid":
				if ord.Kind == "booking" {
					next = "no_show"
				}
			}
		case "cancel":
			switch ord.Status {
			case "cancelled", "expired":
				next = ord.Status
			case "received", "accepted", "awaiting_payment", "price_changed", "dispatched", "on_the_way", "arrived", "proposed", "changed":
				next = "cancelled"
				if ord.PaidAt != nil || ord.PaidKobo > 0 {
					next = "refund_due"
				}
			case "paid":
				// A linked business's order, paid now and called off: its
				// money goes back below.
				if ord.Kind == "trade" {
					next = "cancelled"
				}
			case "refund_due", "refunded":
				if ord.Kind == "trade" {
					next = ord.Status
				}
			}
		default:
			return fmt.Errorf("%w: decision %q is accept, decline, complete, cancel or no_show", ErrDecision, decision)
		}
		if next == "" {
			return fmt.Errorf("%w: %s cannot be %sed while %s", ErrDecision, reference, strings.TrimSuffix(decision, "e"), ord.Status)
		}
		if ord.Kind == "trade" && next == "accepted" && next != ord.Status {
			// A linked business's order is accepted only with every line
			// priced (business links §16.3), by whichever path accepts it:
			// its invoice charges each line's price.
			var unpriced bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM link_orders o, jsonb_array_elements(o.lines) l
				WHERE o.order_id = $1 AND COALESCE((l->>'price_kobo')::bigint, 0) < 1)`, ord.ID).Scan(&unpriced); err != nil {
				return err
			}
			if unpriced {
				return fmt.Errorf("%w: %s has an item with no price; change the order to give it yours", ErrDecision, reference)
			}
			// To be paid now, it waits for its payment first (trade_pay.go).
			if next, err = AcceptTradeTx(ctx, tx, tenant, ord.ID); err != nil {
				return err
			}
		}
		refunds := false
		if ord.Kind == "trade" && next != ord.Status && (next == "declined" || next == "cancelled" || next == "refund_due") {
			// The money a linked business paid for it goes back
			// (trade_pay.go).
			if refunds, err = TradeRefundsTx(ctx, tx, tenant, ord.ID); err != nil {
				return err
			}
			if refunds {
				next = "refund_due"
			}
		}
		if next != ord.Status {
			if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = $3, note = COALESCE(NULLIF($4, ''), note), decided_by = COALESCE(decided_by, $5),
				decided_at = COALESCE(decided_at, now()), updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, ord.ID, next, note, actor); err != nil {
				return err
			}
			if err := audit(ctx, tx, tenant, "storefront.order_"+next, reference, map[string]any{"by": actor}); err != nil {
				return err
			}
			if ord.Kind == "trade" && ord.Status == "awaiting_payment" && (next == "cancelled" || next == "refund_due") && o.ToPayCancelled != nil {
				if err := o.ToPayCancelled(ctx, tx, tenant, ord.ID, actor); err != nil {
					return err
				}
			}
			// Part paid only (shares of an order placed together, a part
			// matched to it): the business is told what to send back.
			if next == "refund_due" && ord.PaidAt == nil && !refunds {
				if err := o.refundDueTx(ctx, tx, tenant, ord.ID, reference, decision); err != nil {
					return err
				}
			}
			// Its delivery (dispatch): completed by the owner, the rider who
			// holds it delivered it; declined or cancelled, it is released
			// and any offer withdrawn.
			switch next {
			case "completed":
				if _, err := tx.Exec(ctx, `UPDATE deliveries SET status = 'delivered', delivered_at = now() WHERE tenant_id = $1 AND order_id = $2
					AND status IN ('accepted', 'picked_up', 'arrived')`, tenant, ord.ID); err != nil {
					return err
				}
				if ord.Kind == "trade" {
					// A linked order delivered by a rider: delivered now.
					if _, err := tx.Exec(ctx, `UPDATE link_orders SET delivered_at = COALESCE(delivered_at, now()), updated_at = now() WHERE order_id = $1`, ord.ID); err != nil {
						return err
					}
				}
				if _, err := tx.Exec(ctx, `UPDATE deliveries SET status = 'withdrawn', answered_at = now() WHERE tenant_id = $1 AND order_id = $2 AND status = 'offered'`,
					tenant, ord.ID); err != nil {
					return err
				}
			case "declined", "cancelled", "refund_due":
				if _, err := tx.Exec(ctx, `UPDATE deliveries SET status = CASE WHEN status = 'offered' THEN 'withdrawn' ELSE 'released' END,
					released_at = CASE WHEN status = 'offered' THEN NULL ELSE now() END, answered_at = COALESCE(answered_at, now())
					WHERE tenant_id = $1 AND order_id = $2 AND status IN ('offered', 'accepted', 'picked_up', 'arrived')`, tenant, ord.ID); err != nil {
					return err
				}
			}
		}
		// The stock it took goes back to the shelf, unless its rider had
		// delivered it. Asked on a retry too: it is recorded once.
		switch next {
		case "declined", "cancelled", "refund_due":
			if err := o.returnStockTx(ctx, tx, tenant, ord); err != nil {
				return err
			}
		}
		if next != ord.Status {
			// A booking declined or cancelled frees its slot.
			if (ord.Kind == "booking" || ord.Kind == "hire" || ord.Kind == "space" || ord.Kind == "tickets" || ord.Kind == "class") && (next == "declined" || next == "cancelled" || next == "refund_due") {
				if _, err := tx.Exec(ctx, `DELETE FROM storefront_claims WHERE reference = $1`, reference); err != nil {
					return err
				}
			}
		}
		out = map[string]any{"reference": reference, "status": next, "refund_due": next == "refund_due", "total": FormatNaira(ord.TotalKobo), "refund": "", "short": []string{}}
		if next == "refund_due" {
			// What goes back: what they paid, which may be only part.
			out["refund"] = FormatNaira(ord.RefundKobo())
		}
		if decision == "accept" {
			accepted = &ord
		}
		return nil
	}()
	return out, accepted, err
}

// LowerStock lowers the stock for an order accepted in a caller's own
// transaction (DecideTx), once it committed; a retry finishes what is
// left. It answers the items there was too little of.
func (o *Orders) LowerStock(ctx context.Context, tenant uuid.UUID, reference string) ([]string, error) {
	var ord Order
	if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		ord, err = o.GetOrder(ctx, tx, tenant, reference)
		return err
	}); err != nil {
		return nil, err
	}
	out, err := o.afterAccept(ctx, tenant, ord, map[string]any{})
	if err != nil {
		return nil, err
	}
	short, _ := out["short"].([]string)
	return short, nil
}

// afterAccept lowers an accepted order's stock and notes what there was
// too little of on it.
func (o *Orders) afterAccept(ctx context.Context, tenant uuid.UUID, accepted Order, out map[string]any) (map[string]any, error) {
	short, err := o.lowerStock(ctx, tenant, accepted)
	if err != nil {
		return nil, err
	}
	if len(short) > 0 {
		note := "Accepted with too little stock of " + strings.Join(short, ", ")
		err = db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE storefront_orders SET note = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, accepted.ID, note)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	out["short"] = short
	return out, nil
}

// PaymentLink makes the payment page for an accepted order paid after
// acceptance (once: a second call returns the same page) and leaves the
// order waiting for it. On an order paid before, it asks for more (fronts
// F5): amountKobo (a deposit's balance in parts, an instalment), or the
// balance when 0.
func (o *Orders) PaymentLink(ctx context.Context, tenant uuid.UUID, reference string, amountKobo int64) (map[string]any, error) {
	var ord Order
	var slug, connection string
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		if ord, err = o.GetOrder(ctx, tx, tenant, reference); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT COALESCE(s.published_slug, s.slug), COALESCE(a.options->>'connection', '') FROM storefronts s
			JOIN storefront_actions a ON a.storefront_id = s.id AND a.id = $2 WHERE s.id = $1`, ord.storefront, ord.action).Scan(&slug, &connection)
	})
	if err != nil {
		return nil, err
	}
	if amountKobo < 0 {
		return nil, fmt.Errorf("%w: an amount is above 0", ErrInvalid)
	}
	if ord.PaidAt != nil || ord.PayToKobo != nil {
		return o.stepLink(ctx, tenant, ord, slug, connection, amountKobo)
	}
	if amountKobo > 0 && amountKobo != ord.Payable() {
		return nil, fmt.Errorf("%w: %s's first payment is its %s; ask for more once it is paid", ErrDecision, reference, FormatNaira(ord.Payable()))
	}
	if ord.PaidInShares {
		// Paid by its shares' own links: no page for the whole of it.
		return o.sharesStatusLink(ctx, tenant, ord)
	}
	if ord.PaymentURL != "" {
		return map[string]any{"reference": reference, "url": ord.PaymentURL, "total": FormatNaira(ord.Payable()), "amount_kobo": ord.Payable(), "balance_kobo": ord.BalanceKobo()}, nil
	}
	name, card := paystackConnection(connection)
	if !card && ord.Status == "awaiting_payment" && ord.Payment == "after_accept" {
		// Asked again: the status page, where it is paid by transfer.
		return o.statusLinkFor(ctx, tenant, ord)
	}
	if ord.Status != "accepted" || ord.Payment != "after_accept" || ord.TotalKobo < 100 {
		return nil, fmt.Errorf("%w: %s needs no payment link while %s", ErrDecision, reference, ord.Status)
	}
	if ord.Payable() < 100 {
		return nil, fmt.Errorf("%w: %s has nothing to pay online", ErrDecision, reference)
	}
	// No way to take the money (no Paystack connected, no wallet that
	// receives money): refused for good, not tried again, and said on the
	// order, where the business sees it, for them to cancel it or take the
	// money another way. The customer's page says to contact them.
	takes := true
	if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if o.TakesMoney == nil {
			return nil
		}
		var err error
		if takes, err = o.TakesMoney(ctx, tx, connection); err != nil || takes {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE storefront_orders SET note = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`,
			tenant, ord.ID, "Your customer could not be sent a way to pay: connect Paystack, or set up your Taskiem wallet to receive money. Cancel the order, or take the money another way.")
		return err
	}); err != nil {
		return nil, err
	}
	if !takes {
		return nil, fmt.Errorf("%s: %w", reference, ErrNoWayToPay)
	}
	if !card {
		// Another rail's form: the link is the order's status page, where
		// the customer gets an account number to pay into (N3).
		if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'awaiting_payment', expires_at = now() + interval '24 hours', updated_at = now()
				WHERE tenant_id = $1 AND id = $2 AND status = 'accepted'`, tenant, ord.ID)
			return err
		}); err != nil {
			return nil, err
		}
		return o.statusLinkFor(ctx, tenant, ord)
	}
	if o.Payments == nil {
		return nil, errors.New("storefront: no payment provider is configured")
	}
	url, ref, err := o.Payments.Create(ctx, tenant, name, PaymentRequest{Reference: paymentKey(ord.ID), AmountKobo: ord.payNowKobo(),
		Email: o.payerEmail(ord.Customer, reference), CallbackURL: "https://" + slug + "." + o.PreviewDomain + "/",
		Metadata: map[string]any{"storefront_reference": reference}})
	if err != nil {
		return nil, err
	}
	err = db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE storefront_orders SET status = 'awaiting_payment', payment_url = $3, payment_ref = $4, expires_at = now() + interval '24 hours',
			updated_at = now() WHERE tenant_id = $1 AND id = $2 AND status = 'accepted'`, tenant, ord.ID, url, ref)
		return err
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"reference": reference, "url": url, "total": FormatNaira(ord.Payable()), "amount_kobo": ord.Payable(), "balance_kobo": ord.BalanceKobo()}, nil
}

// NotifyCustomer queues a message to the order's customer: an SMS, and an
// email when they gave one. The recipient comes from the order, never from
// the workflow, so a workflow can only ever write to its own customers.
// "{link}" in the text becomes the customer's status link (where a booking
// is moved or cancelled), which no run ever sees.
func (o *Orders) NotifyCustomer(ctx context.Context, tenant uuid.UUID, reference, text, subject, key string) (map[string]any, error) {
	if o.Messages == nil {
		return nil, errors.New("storefront: messages to customers are not configured")
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("%w: no text", sender.ErrInvalid)
	}
	var channels []string
	overAllowance, smsFallback := false, false
	var trade, chat *Order
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		ord, err := o.GetOrder(ctx, tx, tenant, reference)
		if err != nil {
			return err
		}
		if ord.Kind == "trade" {
			trade = &ord
			return nil
		}
		// A customer's thread: an order confirmed from their messages, or
		// anything made in the app (an app order, a booking made there),
		// told in their conversation, never by SMS.
		if ord.Kind == "chat" || ord.Kind == "app" || ord.PersonID != nil {
			if strings.Contains(text, "{link}") {
				link, err := o.ChatStatusLink(ctx, tx, tenant, ord)
				if err != nil {
					return err
				}
				text = strings.ReplaceAll(text, "{link}", link)
			}
			chat = &ord
			return nil
		}
		var draft []byte
		if err := tx.QueryRow(ctx, `SELECT draft FROM storefronts WHERE id = $1`, ord.storefront).Scan(&draft); err != nil {
			return err
		}
		var c Card
		_ = json.Unmarshal(draft, &c)
		if strings.Contains(text, "{link}") {
			link, err := o.linkOf(ctx, tx, tenant, ord)
			if err != nil {
				return err
			}
			text = strings.ReplaceAll(text, "{link}", link)
		}
		// Email first, SMS only if the email fails: an SMS to one who gave
		// an email too is held, standing in for it, and sent only if the
		// email's attempt fails (sender.Message.FallbackFor). An email that
		// cannot be queued (a bad address, too many to it) leaves the SMS
		// to go at once.
		emailKey, emailed := key+":email", false
		if ord.Customer.Email != "" {
			if subject == "" {
				subject = c.Name + ": " + reference
			}
			queued, err := o.Messages.Enqueue(ctx, tx, sender.Message{Tenant: tenant, Channel: sender.Email, Purpose: sender.PurposeConfirmation,
				To: ord.Customer.Email, SenderName: c.Name, Subject: subject, Text: text, Key: emailKey})
			switch {
			case errors.Is(err, sender.ErrInvalid), errors.Is(err, sender.ErrRecipientLimit):
				o.log().Warn("storefront: an email to a customer was not queued; the SMS goes", "reference", reference, "err", err)
			case err != nil:
				return err
			default:
				emailed = true
				if queued {
					channels = append(channels, "email")
				}
			}
		}
		if ord.Customer.Phone != "" {
			m := sender.Message{Tenant: tenant, Channel: sender.SMS, Purpose: sender.PurposeConfirmation,
				To: ord.Customer.Phone, SenderName: c.Name, Text: smsText(c.Name, text), Key: key + ":sms"}
			if emailed {
				m.FallbackFor = emailKey
			}
			queued, err := o.Messages.Enqueue(ctx, tx, m)
			switch {
			case errors.Is(err, sender.ErrAllowance):
				overAllowance = true // the email, if any, still goes
			case err != nil:
				return err
			case queued && emailed:
				smsFallback = true
			case queued:
				channels = append(channels, "sms")
			}
		}
		return nil
	})
	if err == nil && trade != nil {
		// A linked business is told in its own Taskiem, never by SMS.
		if o.TradeNotify == nil {
			return nil, errors.New("storefront: linked businesses cannot be told here")
		}
		if err := o.TradeNotify(ctx, tenant, *trade, strings.ReplaceAll(text, "{link}", "")); err != nil {
			return nil, err
		}
		channels = []string{"link"}
	}
	if err == nil && chat != nil {
		// A customer who wrote to the business's own number is told there.
		if o.ChatNotify == nil {
			return nil, errors.New("storefront: customers' threads cannot be written to here")
		}
		if err := o.ChatNotify(ctx, tenant, *chat, text); err != nil {
			return nil, err
		}
		channels = []string{"whatsapp"}
		if chat.PersonID != nil || chat.Kind == "app" {
			// One who ordered in the app is told in their conversation there.
			channels = []string{"app"}
		}
	}
	if channels == nil {
		channels = []string{}
	}
	out := map[string]any{"reference": reference, "queued": channels}
	if overAllowance {
		out["sms_over_allowance"] = true
	}
	if smsFallback {
		out["sms_if_email_fails"] = true
	}
	return out, err
}

// ForgetExpired erases the customer's details of ended orders past their
// business's retention (storefronts.retention_days, 12 months by
// default; docs/spec/storefronts.md, Privacy), up to 1,000 at a time,
// and audits how many each business lost.
func (o *Orders) ForgetExpired(ctx context.Context) error {
	rows, err := o.Pool.Query(ctx, `SELECT tenant_id, forgotten FROM taskiem_storefront_orders_forget(1000)`)
	if err != nil {
		return err
	}
	type forgot struct {
		tenant uuid.UUID
		n      int
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (forgot, error) {
		var f forgot
		return f, r.Scan(&f.tenant, &f.n)
	})
	if err != nil {
		return err
	}
	var errs []error
	for _, f := range list {
		if err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{f.tenant}, func(tx pgx.Tx) error {
			return audit(ctx, tx, f.tenant, "storefront.retention", "orders", map[string]any{"forgotten": f.n})
		}); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func audit(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, action, target string, detail map[string]any) error {
	if detail == nil {
		detail = map[string]any{}
	}
	raw, _ := json.Marshal(detail)
	_, err := tx.Exec(ctx, `SELECT taskiem_audit_append($1, 'system', 'storefront', $2, $3, $4)`, tenant, action, target, raw)
	return err
}

// CustomerLanguage is the language the business speaks to its customers
// in: its default chat language (Settings > Languages), English when it
// has none (no-technical-steps N6).
func (o *Orders) CustomerLanguage(ctx context.Context, tenant uuid.UUID) lang.Tag {
	l := lang.EN
	_ = db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var def string
		if err := tx.QueryRow(ctx, `SELECT default_language FROM tenant_channel_settings WHERE tenant_id = $1`, tenant).Scan(&def); err == nil && lang.Valid(lang.Tag(def)) {
			l = lang.Tag(def)
		}
		return nil
	})
	return l
}

// stepLink asks for more on an order paid before (fronts F5): amount, or
// the balance when 0, as a new step with its own checkout reference, so a
// retried call gives the same page and a later one a new page. The order's
// status stays as it is; the run waits for the storefront.payment signal,
// which says what the step asked and what is left. Another rail's form
// gives the status page, where the step is paid by transfer.
func (o *Orders) stepLink(ctx context.Context, tenant uuid.UUID, ord Order, slug, connection string, amount int64) (map[string]any, error) {
	switch ord.Status {
	case "refunded", "refund_due", "cancelled", "declined", "expired":
		return nil, fmt.Errorf("%w: %s takes no more payments while %s", ErrDecision, ord.Reference, strings.ReplaceAll(ord.Status, "_", " "))
	}
	balance := ord.BalanceKobo()
	if amount == 0 || amount > balance {
		amount = balance
	}
	out := func(url string, asked int64) map[string]any {
		return map[string]any{"reference": ord.Reference, "url": url, "total": FormatNaira(asked), "amount_kobo": asked, "balance_kobo": balance}
	}
	// A step already open is the one asked for, whatever the amount: it is
	// paid (or its link made again) before another.
	if ord.PayToKobo != nil {
		asked := *ord.PayToKobo - ord.PaidKobo
		if ord.PaymentURL != "" {
			return out(ord.PaymentURL, asked), nil
		}
		return o.stepStatusLink(ctx, tenant, ord, asked, balance)
	}
	if amount < 100 {
		return nil, fmt.Errorf("%w: %s has nothing left to pay", ErrDecision, ord.Reference)
	}
	seq := ord.PaySeq + 1
	name, card := paystackConnection(connection)
	var url, ref *string
	if card {
		if o.Payments == nil {
			return nil, errors.New("storefront: no payment provider is configured")
		}
		u, r, err := o.Payments.Create(ctx, tenant, name, PaymentRequest{Reference: fmt.Sprintf("%s_%d", paymentKey(ord.ID), seq), AmountKobo: amount,
			Email: o.payerEmail(ord.Customer, ord.Reference), CallbackURL: "https://" + slug + "." + o.PreviewDomain + "/",
			Metadata: map[string]any{"storefront_reference": ord.Reference}})
		if err != nil {
			return nil, err
		}
		url, ref = &u, &r
	}
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE storefront_orders SET pay_to_kobo = paid_kobo + $4, pay_step_kobo = $4, pay_seq = $3, payment_url = $5, payment_ref = $6, updated_at = now()
			WHERE tenant_id = $1 AND id = $2 AND pay_to_kobo IS NULL AND pay_seq = $3 - 1`, tenant, ord.ID, seq, amount, url, ref)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("%w: %s changed meanwhile; ask again", ErrDecision, ord.Reference)
		}
		return audit(ctx, tx, tenant, "storefront.payment_step", ord.Reference, map[string]any{"amount_kobo": amount, "step": seq, "card": card})
	})
	if err != nil {
		return nil, err
	}
	if url != nil {
		return out(*url, amount), nil
	}
	return o.stepStatusLink(ctx, tenant, ord, amount, balance)
}

// stepStatusLink answers a step paid by transfer: the order's status page.
func (o *Orders) stepStatusLink(ctx context.Context, tenant uuid.UUID, ord Order, asked, balance int64) (map[string]any, error) {
	m, err := o.statusLinkFor(ctx, tenant, ord)
	if err != nil {
		return nil, err
	}
	m["total"], m["amount_kobo"], m["balance_kobo"] = FormatNaira(asked), asked, balance
	return m, nil
}

// Returned is what marking a hire returned found: the days it came back
// late and the fee added for them.
type Returned struct {
	Order       Order
	LateDays    int
	LateFeeKobo int64
}

// MarkReturned ends a hire's claim: its items are back (fronts F5). A hire
// back after the day it was due adds its action's late fee for each day
// late to what it costs, for a later payment step to ask. Marking it again
// changes nothing.
func (o *Orders) MarkReturned(ctx context.Context, tenant uuid.UUID, reference, actor string) (Returned, error) {
	var r Returned
	err := db.InTenantTx(ctx, o.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		ord, err := scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND reference = $2 FOR UPDATE`, tenant, reference))
		if err != nil {
			return err
		}
		r.Order = ord
		if ord.Kind != "hire" {
			return fmt.Errorf("%w: %s is not a hire", ErrDecision, reference)
		}
		back := o.now()
		if ord.ReturnedAt != nil {
			// Marked before: the same answer, from when it was.
			back = *ord.ReturnedAt
		} else {
			switch ord.Status {
			case "declined", "cancelled", "expired", "refunded", "refund_due", "price_changed":
				return fmt.Errorf("%w: %s has nothing out (%s)", ErrDecision, reference, strings.ReplaceAll(ord.Status, "_", " "))
			}
		}
		if ord.EndsAt != nil && back.After(*ord.EndsAt) {
			r.LateDays = int((back.Sub(*ord.EndsAt) + 24*time.Hour - time.Nanosecond) / (24 * time.Hour))
		}
		var raw []byte
		if err := tx.QueryRow(ctx, `SELECT options FROM storefront_actions WHERE id = $1`, ord.action).Scan(&raw); err != nil {
			return err
		}
		var opts ActionOptions
		_ = json.Unmarshal(raw, &opts)
		r.LateFeeKobo = int64(r.LateDays) * opts.LateFeeKobo
		if ord.ReturnedAt != nil {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE storefront_orders SET returned_at = $4, extra_kobo = extra_kobo + $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`,
			tenant, ord.ID, r.LateFeeKobo, back); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM storefront_claims WHERE reference = $1`, reference); err != nil {
			return err
		}
		if err := audit(ctx, tx, tenant, "storefront.hire_returned", reference, map[string]any{"by": actor, "late_days": r.LateDays, "late_fee_kobo": r.LateFeeKobo}); err != nil {
			return err
		}
		r.Order, err = o.GetOrder(ctx, tx, tenant, reference)
		return err
	})
	return r, err
}
