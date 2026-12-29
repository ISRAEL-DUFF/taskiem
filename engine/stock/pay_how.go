package stock

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/areas"
)

// How an order to a business on Taskiem is paid, however it is placed
// (docs/spec/business-links.md §16.13): typed, spoken, on a chat app, by a
// workflow, on the page or in an app from before the choice. Said, it is as
// said; unsaid, it is paid later where the seller lets the buyer and what is
// left of its limit takes it, else now, once the seller accepts. SendTx is
// where every order goes, so the answer is the same for each.

// GivenLater is what the business in scope may still take on a linked
// supplier's terms: the days it has to pay, and what is left of its limit
// (nil, none set).
type GivenLater struct {
	TermsDays *int   `json:"terms_days,omitempty"`
	LimitKobo *int64 `json:"limit_kobo,omitempty"`
	LeftKobo  *int64 `json:"left_kobo,omitempty"`
}

// Fits is whether what is left of the limit takes an order of total.
func (g *GivenLater) Fits(total int64) bool {
	return g != nil && (g.LeftKobo == nil || total <= *g.LeftKobo)
}

// OwedLinkTx is what the business in scope owes a linked supplier, as the
// supplier counts it (links.OpenBalanceTx): its open bills' dues, and its
// orders the supplier accepted and has not yet invoiced.
func OwedLinkTx(ctx context.Context, tx pgx.Tx, buyer, link uuid.UUID) (int64, error) {
	var bills, orders int64
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_kobo - paid_kobo), 0)::bigint FROM bills
		WHERE tenant_id = $1 AND link_id = $2 AND status NOT IN ('paid', 'void') AND NOT voided AND pay_by IS NULL`, buyer, link).Scan(&bills); err != nil {
		return 0, err
	}
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(total_kobo), 0)::bigint FROM purchase_orders
		WHERE tenant_id = $1 AND link_id = $2 AND invoiced_at IS NULL AND pay IS DISTINCT FROM 'now' AND status <> 'cancelled'
		  AND seller_status IN ('accepted', 'ready', 'dispatched', 'delivered')`, buyer, link).Scan(&orders); err != nil {
		return 0, err
	}
	return bills + orders, nil
}

// GivenLaterTx reads the terms the supplier on link gives the business in
// scope, as it mirrors them, and what is left of them now; nil when it does
// not let it pay later.
func GivenLaterTx(ctx context.Context, tx pgx.Tx, buyer, link uuid.UUID) (*GivenLater, error) {
	var g GivenLater
	err := tx.QueryRow(ctx, `SELECT terms_days, credit_limit_kobo FROM supplier_terms WHERE tenant_id = $1 AND link_id = $2`, buyer, link).Scan(&g.TermsDays, &g.LimitKobo)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil || g.LimitKobo == nil {
		return &g, err
	}
	owed, err := OwedLinkTx(ctx, tx, buyer, link)
	left := max(*g.LimitKobo-owed, 0)
	g.LeftKobo = &left
	return &g, err
}

// PayWays is how an order to a linked business can be paid: later on its
// terms (nil, it does not let the buyer), and now, through its bill, which
// only a business using Money gets. Of a business it is not connected with,
// always now.
type PayWays struct {
	Now   bool        `json:"now"`
	Later *GivenLater `json:"later,omitempty"`
	// Default is how an order not sent yet is paid when nobody says
	// otherwise (WaysTx): now, later, or "" when neither can be.
	Default string `json:"default,omitempty"`
}

// WaysTx says of each order not sent yet, to a business on Taskiem, how it
// can be paid (Purchase.Ways); the others are left as they are.
func WaysTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, list ...*Purchase) error {
	links, ways := map[uuid.UUID]*uuid.UUID{}, map[uuid.UUID]PayWays{}
	for _, x := range list {
		if x.Status != Drafted {
			continue
		}
		link, ok := links[x.SupplierID]
		if !ok {
			var err error
			if link, err = activeLinkTx(ctx, tx, tenant, x.SupplierID); err != nil {
				return err
			}
			links[x.SupplierID] = link
		}
		if link == nil {
			continue
		}
		w, ok := ways[*link]
		if !ok {
			var err error
			if w, err = PayWaysTx(ctx, tx, tenant, *link); err != nil {
				return err
			}
			ways[*link] = w
		}
		if err := tx.QueryRow(ctx, `SELECT COALESCE(pay, '') FROM purchase_orders WHERE tenant_id = $1 AND id = $2`, tenant, x.ID).Scan(&w.Default); err != nil {
			return err
		}
		if w.Default == "" {
			w.Default = w.Unsaid(x.TotalKobo)
		}
		x.Ways = &w
	}
	return nil
}

// PayWaysTx reads how an order of the business in scope on link can be paid.
func PayWaysTx(ctx context.Context, tx pgx.Tx, buyer, link uuid.UUID) (PayWays, error) {
	var connected bool
	err := tx.QueryRow(ctx, `SELECT connected FROM taskiem_links_of() WHERE id = $1`, link).Scan(&connected)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		return PayWays{}, err
	}
	if !connected {
		return PayWays{Now: true}, nil
	}
	w := PayWays{}
	if w.Now, err = areas.Enabled(ctx, tx, buyer, areas.Money); err != nil {
		return w, err
	}
	w.Later, err = GivenLaterTx(ctx, tx, buyer, link)
	return w, err
}

// Unsaid is how an order of total is paid when nobody said: later where the
// limit takes it, else now; "" when neither can be, and the seller answers
// it as it always did.
func (w PayWays) Unsaid(total int64) string {
	switch {
	case w.Later.Fits(total):
		return PayLater
	case w.Now:
		return PayNow
	case w.Later != nil:
		return PayLater // over the limit: the seller decides
	}
	return ""
}

// SettlePayTx is how the order of total, about to go to the linked business,
// is paid: as said, else as Unsaid has it, kept with the order. within says
// it is paid later and what is left of the limit takes it.
func SettlePayTx(ctx context.Context, tx pgx.Tx, tenant, order, link uuid.UUID, total int64) (how string, within bool, err error) {
	if err := tx.QueryRow(ctx, `SELECT COALESCE(pay, '') FROM purchase_orders WHERE tenant_id = $1 AND id = $2`, tenant, order).Scan(&how); err != nil || how == PayNow {
		return how, false, err
	}
	w, err := PayWaysTx(ctx, tx, tenant, link)
	if err != nil {
		return how, false, err
	}
	if how == "" {
		if how = w.Unsaid(total); how == "" {
			return "", false, nil
		}
		if _, err := tx.Exec(ctx, `UPDATE purchase_orders SET pay = $3 WHERE tenant_id = $1 AND id = $2`, tenant, order, how); err != nil {
			return how, false, err
		}
	}
	return how, how == PayLater && w.Later.Fits(total), nil
}
