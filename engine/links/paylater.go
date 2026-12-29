package links

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Who can pay later (docs/spec/business-links.md, §16.11, the third step): a
// linked business pays as soon as its order is accepted, unless the seller
// lets it pay later, up to a limit or with none (Trade.PayLater).

// Payer is a linked business that may pay later, as its seller lists it.
type Payer struct {
	Link     uuid.UUID `json:"link"`
	Business uuid.UUID `json:"business"`
	Name     string    `json:"name"`
	// LimitKobo is what it may owe, NoLimit that it may owe any amount;
	// neither chosen, its orders wait (NeedsLimit).
	LimitKobo  *int64 `json:"limit_kobo"`
	NoLimit    bool   `json:"no_limit"`
	NeedsLimit bool   `json:"needs_limit"`
	TermsDays  *int   `json:"terms_days"`
	// OwedKobo is what it owes now, and LeftKobo what is left of its limit.
	OwedKobo int64  `json:"owed_kobo"`
	LeftKobo *int64 `json:"left_kobo"`
}

// PaysNow is a linked business that pays as soon as its order is accepted:
// how many orders it placed, and when the last was.
type PaysNow struct {
	Link        uuid.UUID  `json:"link"`
	Business    uuid.UUID  `json:"business"`
	Name        string     `json:"name"`
	Orders      int        `json:"orders"`
	LastOrderAt *time.Time `json:"last_order_at,omitempty"`
}

// PayersTx are the businesses linked with the seller in scope: those that
// may pay later, the ones that need a limit first, and the others, those
// that order most first.
func PayersTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID) ([]Payer, []PaysNow, error) {
	list, _, err := ListTx(ctx, tx)
	if err != nil {
		return nil, nil, err
	}
	type counted struct {
		n    int
		last time.Time
	}
	orders := map[uuid.UUID]counted{}
	rows, err := tx.Query(ctx, `SELECT o.link_id, count(*)::int, max(s.created_at) FROM link_orders o JOIN storefront_orders s ON s.id = o.order_id
		WHERE o.tenant_id = $1 AND o.delivery_id IS NULL AND NOT o.placed_by_seller GROUP BY o.link_id`, seller)
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var id uuid.UUID
		var c counted
		if err := rows.Scan(&id, &c.n, &c.last); err != nil {
			rows.Close()
			return nil, nil, err
		}
		orders[id] = c
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	later, now := []Payer{}, []PaysNow{}
	for _, l := range list {
		if l.State != Active {
			continue
		}
		t, err := TradeTx(ctx, tx, seller, l.ID)
		if err != nil {
			return nil, nil, err
		}
		if !t.PayLater {
			if !l.Connected {
				continue // it always pays now
			}
			if l.Role == "supplier" && orders[l.ID].n == 0 {
				continue // it only sells to us
			}
			x := PaysNow{Link: l.ID, Business: l.Business, Name: l.Name, Orders: orders[l.ID].n}
			if x.Orders > 0 {
				at := orders[l.ID].last
				x.LastOrderAt = &at
			}
			now = append(now, x)
			continue
		}
		x := Payer{Link: l.ID, Business: l.Business, Name: l.Name, LimitKobo: t.CreditLimitKobo, NoLimit: t.NoLimit, NeedsLimit: t.NeedsLimit(), TermsDays: t.TermsDays}
		if x.OwedKobo, err = OpenBalanceTx(ctx, tx, seller, l.Business, l.ID); err != nil {
			return nil, nil, err
		}
		if x.LimitKobo != nil {
			left := max(*x.LimitKobo-x.OwedKobo, 0)
			x.LeftKobo = &left
		}
		later = append(later, x)
	}
	slices.SortStableFunc(later, func(a, b Payer) int {
		if a.NeedsLimit != b.NeedsLimit {
			if a.NeedsLimit {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Name, b.Name)
	})
	slices.SortStableFunc(now, func(a, b PaysNow) int {
		if a.Orders != b.Orders {
			return b.Orders - a.Orders
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return later, now, nil
}

// OwnSwitch is what a seller is told of the switches its businesses had of
// their own, which stop on a day: whose orders they accept, whose need a
// limit chosen first, and whether every place's one switch is on already.
type OwnSwitch struct {
	Until     time.Time
	Names     []string
	NeedLimit []string
	MainOn    bool
}

// Done reports whether nothing is left for the seller to do.
func (x OwnSwitch) Done() bool { return x.MainOn && len(x.NeedLimit) == 0 }

// OwnSwitchTx reads it for the seller in scope; nil when no business's own
// switch is on any more.
func OwnSwitchTx(ctx context.Context, tx pgx.Tx, seller uuid.UUID) (*OwnSwitch, error) {
	rows, err := tx.Query(ctx, `SELECT l.name, t.auto_accept_until, t.pay_later AND t.credit_limit_kobo IS NULL AND NOT t.no_limit
		FROM trade_settings t JOIN taskiem_links_of() l ON l.id = t.link_id AND l.state = $2 AND l.connected
		WHERE t.tenant_id = $1 AND `+ownSwitch+` ORDER BY l.name`, seller, Active)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var x *OwnSwitch
	for rows.Next() {
		var name string
		var until time.Time
		var needs bool
		if err := rows.Scan(&name, &until, &needs); err != nil {
			return nil, err
		}
		if x == nil {
			x = &OwnSwitch{Until: until}
		}
		if until.Before(x.Until) {
			x.Until = until
		}
		x.Names = append(x.Names, name)
		if needs {
			x.NeedLimit = append(x.NeedLimit, name)
		}
	}
	if err := rows.Err(); err != nil || x == nil {
		return nil, err
	}
	rows.Close()
	err = tx.QueryRow(ctx, `SELECT COALESCE(bool_and(auto_accept), false) FROM business_places WHERE tenant_id = $1 AND retired_at IS NULL`, seller).Scan(&x.MainOn)
	return x, err
}
