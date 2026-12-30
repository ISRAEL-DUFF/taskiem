package storefront

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/sender"
)

// Orders from other tools (docs/spec/ecommerce.md §14, 9): a business that
// sells on WooCommerce, or keeps its orders in a sheet, sends them to
// Taskiem. Such an order is written as the other tool has it: its lines
// and prices are the other tool's, never checked against the catalogue,
// and a line names a catalogue row only when the caller matched one. It
// joins one of the business's order forms, so it starts that form's
// workflow and reaches the desk when the form is on it.

// OutsideOrder is an order as another tool has it.
type OutsideOrder struct {
	// Source is where it came from ("woocommerce", "file", or a word of the
	// business's own), the order's source, and Ref the other tool's id for
	// it. Ref is unique within RefSource (one webhook's own word, as two
	// shops each have their order 1234), or within Source when that is
	// empty: the two together name it, so one sent twice is one order.
	Source    string
	RefSource string
	Ref       string
	// Number is what people call the order in the other tool, for what the
	// business is told of it; empty, its Ref.
	Number string
	// RefPerBuyer: a ref names an order of one buyer only (a file whose
	// rows are numbered from 1 again): the same ref for another phone is
	// another order.
	RefPerBuyer bool
	// KnownOnly: the order is returned only when the business has it
	// already; else ErrNotKnown (WooCommerce's completed order, seen for
	// the first time, is an old one, not one to call).
	KnownOnly bool
	// Action is the order form it joins; nil is the home page's.
	Action   *uuid.UUID
	Customer Customer
	Lines    []Line
	// DeliveryKobo is what delivery costs on top of the lines, Zone the
	// area it goes to.
	DeliveryKobo int64
	Zone         string
	// Paid: the buyer paid in the other tool; else it is paid on delivery.
	Paid bool
	// Gone is the other tool's word for an order that is over there without
	// being delivered (cancelled, refunded, failed); it comes with KnownOnly.
	Gone string
	// TotalKobo is what the other tool charged for the whole order, when it
	// says (0: the lines and delivery together). More than the lines and
	// delivery come to (tax, a charge) is a line of its own; less (a
	// coupon) is the order's discount. Either way the order's total is this.
	TotalKobo int64
}

// Limits on an outside order.
const (
	MaxOutsideLines = 50
	MaxOutsideRef   = 120
)

// PlaceOutsideTx writes an order from another tool. fresh is false when
// the business already has the order of that source and ref, which is
// then returned as it is (OutsidePaidTx records that it was paid since). The caller starts its run (StartOutside) once
// the transaction commits.
func (o *Orders) PlaceOutsideTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in OutsideOrder, by string) (ord Order, fresh bool, err error) {
	source, ref := CleanSource(in.Source), strings.TrimSpace(in.Ref)
	key := source
	if in.RefSource != "" {
		key = CleanSource(in.RefSource)
	}
	switch {
	case source == "" || key == "":
		return Order{}, false, fmt.Errorf("%w: where the order came from is a word of small letters, numbers and dashes", ErrInvalid)
	case ref == "" || len(ref) > MaxOutsideRef:
		return Order{}, false, fmt.Errorf("%w: the order needs the other tool's own number for it, up to %d characters", ErrInvalid, MaxOutsideRef)
	}
	phone, perr := outsidePhone(in.Customer.Phone)
	var was string
	known := func() error {
		return tx.QueryRow(ctx, `SELECT reference FROM storefront_orders WHERE tenant_id = $1 AND outside_source = $2 AND outside_ref = $3`, tenant, key, ref).Scan(&was)
	}
	err = known()
	if err == nil && in.RefPerBuyer && perr == nil {
		first, err := o.GetOrder(ctx, tx, tenant, was)
		if err != nil {
			return Order{}, false, err
		}
		if first.Customer.Phone != "" && first.Customer.Phone != phone {
			sum := sha256.Sum256([]byte(phone))
			ref = clip(ref, MaxOutsideRef-10) + "~" + hex.EncodeToString(sum[:4])
			was = ""
		}
	}
	if err == nil && was == "" {
		err = known()
	}
	if err == nil {
		ord, err = scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, tenant, was))
		return ord, false, err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Order{}, false, err
	}
	if in.KnownOnly {
		return Order{}, false, ErrNotKnown
	}
	if len(in.Lines) == 0 || len(in.Lines) > MaxOutsideLines {
		return Order{}, false, fmt.Errorf("%w: an order has 1 to %d items", ErrInvalid, MaxOutsideLines)
	}
	c := in.Customer
	c.Name, c.Address, c.Landmark, c.Message = clip(c.Name, 80), clip(c.Address, 200), clip(c.Landmark, 120), clip(c.Message, 500)
	if c.Name == "" {
		return Order{}, false, fmt.Errorf("%w: the order has no buyer's name", ErrInvalid)
	}
	if perr != nil {
		return Order{}, false, fmt.Errorf("%w: the buyer's phone is not a Nigerian mobile number", ErrInvalid)
	}
	c.Phone = phone
	if c.Email != "" {
		if c.Email, perr = sender.NormaliseEmail(c.Email); perr != nil {
			c.Email = ""
		}
	}
	var total int64
	lines := make([]Line, 0, len(in.Lines))
	for _, l := range in.Lines {
		l.Name = clip(l.Name, 200)
		if l.Name == "" || l.Quantity < 1 || l.Quantity > 10000 || l.PriceKobo < 0 || l.PriceKobo > MaxPackageKobo {
			return Order{}, false, fmt.Errorf("%w: each line needs a name, how many, and a price", ErrInvalid)
		}
		// The other tool's own line total where it gave one (a price that
		// does not divide evenly), else the price by how many.
		if l.LineKobo <= 0 || l.LineKobo > MaxPackageKobo {
			l.LineKobo = l.PriceKobo * int64(l.Quantity)
		}
		l.ID, l.Options, l.PackageQty, l.PackageKobo, l.Extra, l.Unit = strings.TrimSpace(l.ID), nil, 0, 0, false, ""
		total += l.LineKobo
		lines = append(lines, l)
	}
	if in.DeliveryKobo < 0 || in.DeliveryKobo > MaxPackageKobo {
		return Order{}, false, fmt.Errorf("%w: the delivery fee is not an amount", ErrInvalid)
	}
	total += in.DeliveryKobo
	var discount int64
	if in.TotalKobo < 0 || in.TotalKobo > MaxPackageKobo {
		return Order{}, false, fmt.Errorf("%w: the order's total is not an amount", ErrInvalid)
	}
	switch {
	case in.TotalKobo > total:
		more := in.TotalKobo - total
		lines = append(lines, Line{Name: "Tax and other charges", Quantity: 1, PriceKobo: more, LineKobo: more})
		total = in.TotalKobo
	case in.TotalKobo > 0 && in.TotalKobo < total:
		discount = total - in.TotalKobo
		total = in.TotalKobo
	}

	// The order form it joins: the one named, or the home page's.
	var sf, action, front uuid.UUID
	var slug string
	err = tx.QueryRow(ctx, `SELECT s.id, a.id, a.front_id, s.slug FROM storefronts s JOIN storefront_actions a ON a.storefront_id = s.id AND a.kind = 'order'
		WHERE s.tenant_id = $1 AND a.front_id IS NOT NULL AND (a.id = $2 OR ($2::uuid IS NULL AND a.builtin)) LIMIT 1`, tenant, in.Action).Scan(&sf, &action, &front, &slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, false, fmt.Errorf("%w: there is no such order form to put the order on; make an order form first", ErrInvalid)
	}
	if err != nil {
		return Order{}, false, err
	}
	envPhone, err := o.Vault.SealTx(ctx, tx, tenant, "phone", c.Phone)
	if err != nil {
		return Order{}, false, err
	}
	subject, _ := envPhone["subject"].(string)
	customer, err := o.Vault.SealUnderTx(ctx, tx, tenant, subject, "customer", c)
	if err != nil {
		return Order{}, false, err
	}
	fulfilment, payment := "pickup", "none"
	if c.Address != "" {
		fulfilment = "delivery"
		if !in.Paid && total >= 100 {
			payment = "on_delivery"
		}
	}
	zone := clip(in.Zone, 40)
	basket, _ := json.Marshal(lines)
	id := uuid.Must(uuid.NewV7())
	_, hash := NewStatusKey() // no status page: the buyer was told by the other tool
	var reference string
	for try := 0; ; try++ {
		reference = NewReference(slug)
		tag, err := tx.Exec(ctx, `INSERT INTO storefront_orders (id, tenant_id, storefront_id, kind, reference, status_hash, status, customer, subject_id, basket,
				total_kobo, fulfilment, payment, zone, delivery_kobo, action_id, front_id, source, outside_source, outside_ref, paid_at, discount_kobo)
			VALUES ($1, $2, $3, 'order', $4, $5, 'received', $6, $7, $8, $9, $10, $11, NULLIF($12, ''), $13, $14, $15, $16, $20, $17, CASE WHEN $18 THEN now() END, $19)
			ON CONFLICT (reference) DO NOTHING`,
			id, tenant, sf, reference, hash, customer, subject, basket, total, fulfilment, payment, zone, in.DeliveryKobo, action, front, source, ref, in.Paid, discount, key)
		if err != nil {
			return Order{}, false, err
		}
		if tag.RowsAffected() == 1 {
			break
		}
		if try == 4 {
			return Order{}, false, errors.New("storefront: no free reference for the order")
		}
	}
	if o.PhoneIndex != nil {
		if err := o.PhoneIndex.WriteTx(ctx, tx, tenant, id, c.Phone); err != nil {
			return Order{}, false, err
		}
	}
	if err := audit(ctx, tx, tenant, "storefront.order_from_outside", reference, map[string]any{"source": source, "outside": key, "ref": ref, "total_kobo": total, "paid": in.Paid, "by": by}); err != nil {
		return Order{}, false, err
	}
	ord, err = scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, tenant, reference))
	return ord, true, err
}

// outsidePhone is a buyer's phone as another tool wrote it. A sheet that
// keeps a number as a number drops its first 0 (8031234567).
func outsidePhone(v string) (string, error) {
	if d := strings.TrimSpace(v); len(d) == 10 && strings.IndexByte("789", d[0]) >= 0 && strings.Trim(d, "0123456789") == "" {
		v = "0" + d
	}
	return sender.NormalisePhone(v, []string{"234"})
}

// OutsidePaidTx records that an order taken from another tool before it
// was paid there is paid now, so nobody asks its buyer for the money
// again. False when there is nothing to record: it is paid already, part
// of it is, or it is over. The caller calls OutsidePaid once the
// transaction commits.
func (o *Orders) OutsidePaidTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, ord Order, by string) (Order, bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE storefront_orders SET paid_at = now(), payment = 'none', updated_at = now()
		WHERE tenant_id = $1 AND id = $2 AND outside_ref IS NOT NULL AND paid_at IS NULL AND paid_kobo = 0
		  AND status NOT IN ('declined', 'cancelled', 'refund_due', 'refunded')`, tenant, ord.ID)
	if err != nil || tag.RowsAffected() == 0 {
		return ord, false, err
	}
	if err := audit(ctx, tx, tenant, "storefront.order_paid_outside", ord.Reference, map[string]any{"by": by}); err != nil {
		return ord, false, err
	}
	ord, err = scanOrder(tx.QueryRow(ctx, `SELECT `+orderCols+` FROM storefront_orders WHERE tenant_id = $1 AND id = $2`, tenant, ord.ID))
	return ord, true, err
}

// OutsidePaid tells the rider who has the order that nothing is due at
// the door.
func (o *Orders) OutsidePaid(ctx context.Context, tenant uuid.UUID, ord Order) error {
	if o.AfterPaid == nil {
		return nil
	}
	return o.AfterPaid(ctx, tenant, ord)
}

// StartOutside starts the run of an order PlaceOutsideTx wrote: its order
// form's workflow, as an order from the page starts it. Called for an
// order that has its run already, it does nothing, so it is safe to call
// again for one whose run did not start the first time.
func (o *Orders) StartOutside(ctx context.Context, tenant uuid.UUID, ord Order) error {
	if ord.RunID != nil || ord.Status != "received" {
		return nil
	}
	return o.startRun(ctx, tenant, ord.Reference)
}

// ErrNotKnown is an order PlaceOutsideTx takes only when the business has
// it already (KnownOnly), and does not.
var ErrNotKnown = errors.New("storefront: an order from outside not taken before")

// OutsideTaken reports whether an error is the business's order of that
// source and ref being written by another request at the same moment.
func OutsideTaken(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505" && pe.ConstraintName == "storefront_orders_outside"
}

// clip is s trimmed and cut to n runes.
func clip(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}
