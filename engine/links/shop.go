package links

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/stock"
)

// Buying without being connected (docs/spec/business-links.md §16.12): a
// business orders from any shop it can find, at the shop's prices, and
// pays once the order is accepted.

// Shop is a business's shop as we may order from it.
type Shop struct {
	Link uuid.UUID `json:"link"`
	// Connected: at the prices they give us, and what a connection has.
	Connected bool `json:"connected"`
}

// OpenShopTx opens a business's shop for the business in scope to order
// from: the link their orders and conversation go through, made the first
// time. Their seller sees nothing of it until an order comes. ErrClosed
// when they take no orders of ours now, ErrNotFound for one we may not
// find.
func OpenShopTx(ctx context.Context, tx pgx.Tx, business uuid.UUID, by Actor) (Shop, error) {
	var s Shop
	err := pgErr(tx.QueryRow(ctx, `SELECT link, connected FROM taskiem_link_shop($1, $2, $3)`, business, by.Type, by.ID).Scan(&s.Link, &s.Connected))
	if errors.Is(err, ErrState) {
		err = ErrClosed
	}
	return s, err
}

// TakesOrdersTx reports whether a business takes orders of ours now: its
// shop open, or connected with us; never when it blocked us.
func TakesOrdersTx(ctx context.Context, tx pgx.Tx, business uuid.UUID) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx, `SELECT taskiem_link_takes_orders($1)`, business).Scan(&ok)
	return ok, pgErr(err)
}

// ShopFresh is how long the copy of a shop's prices is kept up to date
// after a business not connected to it opened it: opened again, it is
// written again first.
const ShopFresh = 48 * time.Hour

// Facts are what a business new to us is shown by: its kind, where it is
// and since when it is on Taskiem, with the first order between us.
type Facts struct {
	Business uuid.UUID `json:"business"`
	Name     string    `json:"name"`
	// Category is its kind, in words ("Food and drinks").
	Category string    `json:"category,omitempty"`
	Area     string    `json:"area,omitempty"`
	Since    time.Time `json:"since"`
	// Connected and Connect: see Link.
	Connected bool   `json:"connected"`
	Connect   string `json:"connect,omitempty"`
	// First is the first order between us, whoever bought.
	First *FirstOrder `json:"first,omitempty"`
	// Orders is how many there have been, one called off included.
	Orders int `json:"orders"`
	// Blocking them: what happens to the orders open between us.
	Block Settled `json:"block"`
}

// FirstOrder is the first order between two businesses.
type FirstOrder struct {
	Reference string    `json:"reference"`
	At        time.Time `json:"at"`
	// Bought: we bought from them; else they from us.
	Bought bool `json:"bought"`
}

// Settled is what blocking a business does to the orders open between the
// two: theirs not accepted declined, theirs accepted and not sent
// cancelled (with what comes back to them), ours not sent called off.
type Settled struct {
	Declined   []string `json:"declined"`
	Cancelled  []string `json:"cancelled"`
	Ours       []string `json:"ours"`
	RefundKobo int64    `json:"refund_kobo"`
}

// Any says whether anything is settled.
func (s Settled) Any() bool { return len(s.Declined)+len(s.Cancelled)+len(s.Ours) > 0 }

// AboutTx is what the business in scope is shown of the other side of one
// of its links.
func AboutTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID) (Facts, error) {
	var f Facts
	l, err := GetTx(ctx, tx, link)
	if err != nil {
		return f, err
	}
	var category, area *string
	err = tx.QueryRow(ctx, `SELECT business, name, category, area, since FROM taskiem_link_about($1)`, link).Scan(&f.Business, &f.Name, &category, &area, &f.Since)
	if errors.Is(err, pgx.ErrNoRows) {
		return f, ErrNotFound
	}
	if err != nil {
		return f, pgErr(err)
	}
	if area != nil {
		f.Area = *area
	}
	if category != nil {
		if i := slices.IndexFunc(Categories, func(c Category) bool { return c.Key == *category }); i >= 0 {
			f.Category = Categories[i].Name
		}
	}
	f.Connected, f.Connect = l.Connected, l.Connect
	rows, err := tx.Query(ctx, `SELECT reference, at, bought, count(*) OVER () FROM (
		SELECT o.purchase_reference AS reference, s.created_at AS at, false AS bought FROM link_orders o JOIN storefront_orders s ON s.id = o.order_id
		 WHERE o.tenant_id = $1 AND o.link_id = $2 AND o.delivery_id IS NULL
		UNION ALL
		SELECT p.reference, COALESCE(p.sent_at, p.created_at), true FROM purchase_orders p
		 WHERE p.tenant_id = $1 AND p.link_id = $2 AND p.seller_status IS NOT NULL) x ORDER BY at LIMIT 1`, tenant, link)
	if err != nil {
		return f, err
	}
	first, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (FirstOrder, error) {
		var o FirstOrder
		return o, r.Scan(&o.Reference, &o.At, &o.Bought, &f.Orders)
	})
	if err != nil {
		return f, err
	}
	if len(first) > 0 {
		f.First = &first[0]
	}
	if l.State == Active {
		f.Block, err = blockSettlesTx(ctx, tx, tenant, link)
	} else {
		f.Block = Settled{Declined: []string{}, Cancelled: []string{}, Ours: []string{}}
	}
	return f, err
}

// openWithTx is the orders blocking a link settles: the other side's from
// us (sales), and ours from it (bought), those already on their way left
// out: they carry on.
func openWithTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID) (sales []Order, bought []openPurchase, err error) {
	rows, err := tx.Query(ctx, `SELECT `+orderCols+orderFrom+` WHERE o.tenant_id = $1 AND o.link_id = $2 AND o.delivery_id IS NULL
		AND s.status IN ('proposed', 'received', 'changed', 'awaiting_payment', 'accepted', 'paid') ORDER BY s.created_at`, tenant, link)
	if err != nil {
		return nil, nil, err
	}
	if sales, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (Order, error) { return scanOrder(r) }); err != nil {
		return nil, nil, err
	}
	rows, err = tx.Query(ctx, `SELECT id, reference, COALESCE(seller_status, '') FROM purchase_orders WHERE tenant_id = $1 AND link_id = $2
		AND (status = 'sent' OR status = 'confirmed' OR (status = 'drafted' AND seller_status = 'proposed'))
		AND COALESCE(seller_status, '') IN ('', 'proposed', 'received', 'changed', 'awaiting_payment') ORDER BY created_at`, tenant, link)
	if err != nil {
		return nil, nil, err
	}
	bought, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (openPurchase, error) {
		var p openPurchase
		return p, r.Scan(&p.ID, &p.Reference, &p.SellerStatus)
	})
	return sales, bought, err
}

type openPurchase struct {
	ID           uuid.UUID
	Reference    string
	SellerStatus string
}

// ToSettle is one order still open with a business we blocked: theirs, and
// our step on it as its seller; or ours, called off as its buyer (ToPay:
// with its bill, as one that waits to be paid).
type ToSettle struct {
	Order uuid.UUID
	Step  string
	Ours  uuid.UUID
	ToPay bool
}

func blockSettlesTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID) (Settled, error) {
	out := Settled{Declined: []string{}, Cancelled: []string{}, Ours: []string{}}
	sales, bought, err := openWithTx(ctx, tx, tenant, link)
	if err != nil {
		return out, err
	}
	for _, o := range sales {
		if stepOnBlock(o) == StepDecline {
			out.Declined = append(out.Declined, o.Reference)
			continue
		}
		out.Cancelled = append(out.Cancelled, o.Reference)
		out.RefundKobo += o.paidKobo()
	}
	for _, p := range bought {
		out.Ours = append(out.Ours, p.Reference)
	}
	return out, nil
}

// stepOnBlock is how an order of a business being blocked ends: not
// accepted, declined; accepted and not sent, cancelled (what was paid goes
// back).
func stepOnBlock(o Order) string {
	if o.Status == OrderReceived || o.Status == OrderChanged {
		return StepDecline
	}
	return StepCancel
}

// paidKobo is what goes back of an order called off now: all that was
// paid of one paid before it is sent.
func (o Order) paidKobo() int64 {
	if o.Pay == nil || o.Pay.PaidAt == nil {
		return 0
	}
	return o.TotalKobo
}

// BlockedTx is what is still to be settled of the orders of a business the
// one in scope blocked; none, and nothing of it is due any more. It is the
// worker's (kind blocked), and done at once by the block itself.
func BlockedTx(ctx context.Context, tx pgx.Tx, tenant, link uuid.UUID) ([]ToSettle, error) {
	l, err := GetTx(ctx, tx, link)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	if err != nil || l.State != Blocked {
		return nil, Undue(ctx, tx, tenant, "blocked", link) // unblocked since
	}
	sales, bought, err := openWithTx(ctx, tx, tenant, link)
	if err != nil {
		return nil, err
	}
	var out []ToSettle
	for _, o := range sales {
		out = append(out, ToSettle{Order: o.ID, Step: stepOnBlock(o)})
	}
	for _, p := range bought {
		out = append(out, ToSettle{Ours: p.ID, ToPay: p.SellerStatus == OrderToPay})
	}
	if len(out) == 0 {
		return nil, Undue(ctx, tx, tenant, "blocked", link)
	}
	return out, nil
}

// ShopStale reports whether the copy of a shop's prices a business not
// connected to it has is to be written again before it is read.
func (l Link) ShopStale() bool {
	return !l.Connected && l.State == Active && (l.openedAt == nil || time.Since(*l.openedAt) > ShopFresh/2)
}

// noSpecialTx takes away, in the seller's scope, what a connection that
// ended had given: a price list shared, and paying later.
func noSpecialTx(ctx context.Context, tx pgx.Tx, seller, link uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM price_list_shares WHERE tenant_id = $1 AND link_id = $2`, seller, link); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE trade_settings SET pay_later = false, no_limit = false, credit_limit_kobo = NULL, terms_days = NULL, auto_accept = false, updated_at = now()
		WHERE tenant_id = $1 AND link_id = $2 AND (pay_later OR auto_accept)`, seller, link)
	return err
}

// payNowTx has a purchase of a business not connected paid now, however it
// was sent: paying later is for the connected.
func payNowTx(ctx context.Context, tx pgx.Tx, purchase uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE purchase_orders SET pay = 'now', offer = false WHERE id = $1 AND (pay IS DISTINCT FROM 'now' OR offer)`, purchase)
	return err
}

// NotTaken is what an order sent to a shop that takes none of ours is told.
const NotTaken = stock.NotTaken

// notTakenTx sends an order back to its buyer (in scope) unopened.
func notTakenTx(ctx context.Context, tx pgx.Tx, buyer uuid.UUID, p purchase, l Link) (*Told, error) {
	if _, err := tx.Exec(ctx, `UPDATE purchase_orders SET status = 'cancelled', cancelled_at = now(), seller_status = 'declined', seller_note = $2, updated_at = now() WHERE id = $1`,
		p.ID, NotTaken); err != nil {
		return nil, err
	}
	if err := stockAuditTx(ctx, tx, buyer, "purchase.not_taken", p.Reference, p.ID, Actor{Type: "system", ID: "link-orders"}); err != nil {
		return nil, err
	}
	return &Told{Tenant: buyer, Event: StepDecline, Reference: p.Reference, From: l.Name, Purchase: p.ID, Link: l.ID, FromTenant: l.Business}, nil
}
