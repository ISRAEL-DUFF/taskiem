package storefront

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
)

// The price check (docs/spec/storefronts.md 8.1): forms price from the
// copy, which may be up to a refresh behind the table. Before an order's
// or booking's run starts, its lines are priced again from the table; when
// a price moved or an item went, the order waits (price_changed) for the
// customer to confirm the new total from their status link.

// Live reads rows of a tenant's table at Xenibase, mapped to items by id:
// the catalogue's, the services', or a front's list's (fronts F3). A row
// gone is absent.
type Live interface {
	Items(ctx context.Context, tenant uuid.UUID, from Source, ids []string) (map[string]Item, error)
}

// Source is where a submission's items come from: a front's list's table
// and mapping when set, else the services (Services) or the catalogue.
type Source struct {
	Services bool
	Table    *uuid.UUID
	Columns  Columns
}

// PriceChange is an order at the table's prices: Gone names what can no
// longer be had.
type PriceChange struct {
	Basket      []Line   `json:"basket"`
	TotalKobo   int64    `json:"total_kobo"`
	DepositKobo int64    `json:"deposit_kobo,omitempty"`
	Gone        []string `json:"gone,omitempty"`
	// DiscountKobo is what the order's code takes off at these prices
	// (TotalKobo is after it).
	DiscountKobo int64 `json:"discount_kobo,omitempty"`
}

// PriceCheckGrace is how long a submission waits for the table to answer
// before it goes ahead at the copy's prices, with a note: an unreachable
// table must not lose the order.
const PriceCheckGrace = 10 * time.Minute

// reprice prices a submission from live rows; changed is false when
// everything is as the customer saw it.
func reprice(sub Submission, live map[string]Item, opts ActionOptions, published PackagesField) (PriceChange, bool) {
	var pc PriceChange
	changed := false
	if sub.Booking != nil {
		// A visit's services are priced together; one gone, the visit
		// cannot go ahead (shopping plan F17).
		parts := sub.Booking.Parts
		if len(parts) == 0 {
			parts = []BookedPart{{ServiceID: sub.Booking.ServiceID, ServiceName: sub.Booking.ServiceName}}
		}
		pc.TotalKobo = 0
		for _, part := range parts {
			it, ok := live[part.ServiceID]
			if !ok || !it.Available {
				pc.Gone = append(pc.Gone, part.ServiceName)
				continue
			}
			if it.PriceKobo != nil {
				pc.TotalKobo += *it.PriceKobo
			}
		}
		if len(pc.Gone) > 0 {
			pc.TotalKobo = 0
			return pc, true
		}
		// A visit's lines (one a service) at the prices it is had at now.
		for _, l := range sub.Basket {
			if it, ok := live[l.ID]; ok && it.PriceKobo != nil {
				l.PriceKobo = *it.PriceKobo
				l.LineKobo = l.PriceKobo * int64(max(1, l.Quantity))
			}
			pc.Basket = append(pc.Basket, l)
		}
		if pc.TotalKobo != sub.TotalKobo {
			changed = true
		}
		if sub.DepositKobo > 0 {
			pc.DepositKobo = opts.Deposit(pc.TotalKobo)
		}
		return pc, changed
	}
	// A package's lines are priced as the package, from the published
	// form, never per item from the table (forms-that-sell §5.2).
	pkgUnits, pkgWas := 0, int64(0)
	for _, l := range sub.Basket {
		if l.PackageQty > 0 {
			pkgUnits += l.Quantity
			pkgWas = l.PackageKobo
		}
	}
	pkgLeft := int64(0)
	if p, ok := published.Find(pkgUnits); pkgUnits > 0 && ok {
		pkgLeft = p.PriceKobo
		if p.PriceKobo != pkgWas {
			changed = true
		}
	}
	pkgPrice := pkgLeft
	// A package is had whole or not at all: when one of its lines is gone
	// (a size sold out), what is left of it is no package the form offers,
	// so every line of it goes, never the survivor at the package's price.
	gone := func(l Line) bool {
		it, ok := live[l.Key()]
		return !ok || !it.Available || it.PriceKobo == nil || it.SoldOut()
	}
	pkgGone := false
	for _, l := range sub.Basket {
		if l.PackageQty > 0 && (pkgPrice == 0 || gone(l)) {
			pkgGone = true
		}
	}
	for i, l := range sub.Basket {
		it := live[l.Key()]
		if gone(l) || (l.PackageQty > 0 && pkgGone) {
			pc.Gone = append(pc.Gone, l.Name)
			changed = true
			continue
		}
		if l.PackageQty > 0 {
			n := l
			n.PackageKobo = pkgPrice
			n.LineKobo = pkgPrice * int64(l.Quantity) / int64(pkgUnits)
			if lastPackageLine(sub.Basket, i) {
				n.LineKobo = pkgLeft
			}
			pkgLeft -= n.LineKobo
			n.PriceKobo = n.LineKobo / int64(max(1, n.Quantity))
			pc.Basket = append(pc.Basket, n)
			pc.TotalKobo += n.LineKobo
			continue
		}
		if l.Extra {
			// The form's extra, at the price the form publishes now; gone
			// when the form no longer offers it.
			x := published.Extra
			if x == nil || x.Item != l.ID {
				pc.Gone = append(pc.Gone, l.Name)
				changed = true
				continue
			}
			n := l
			n.Quantity, n.PriceKobo, n.LineKobo = 1, x.PriceKobo, x.PriceKobo
			if n.PriceKobo != l.PriceKobo {
				changed = true
			}
			pc.Basket = append(pc.Basket, n)
			pc.TotalKobo += n.LineKobo
			continue
		}
		n := l
		add, ok := it.rechoose(l.Options)
		if !ok {
			pc.Gone = append(pc.Gone, l.LineName())
			changed = true
			continue
		}
		n.PriceKobo = *it.PriceKobo + add
		if l.Kept && n.PriceKobo > l.PriceKobo {
			// The price the buyer was shown, kept (SeenPrice).
			n.PriceKobo = l.PriceKobo
		}
		n.LineKobo = n.PriceKobo * int64(n.Quantity)
		if n.PriceKobo != l.PriceKobo {
			changed = true
		}
		pc.Basket = append(pc.Basket, n)
		pc.TotalKobo += n.LineKobo
	}
	// The order's code, asked again: what it takes off the goods now. A
	// code that can no longer be used takes nothing off, and the buyer is
	// asked, as for a price that moved.
	if sub.DiscountCode != "" {
		if published.Discount != nil {
			pc.DiscountKobo = published.Discount.Off(pc.Basket)
		}
		if pc.DiscountKobo != sub.DiscountKobo {
			changed = true
		}
		pc.TotalKobo -= pc.DiscountKobo
	}
	if len(pc.Basket) > 0 {
		pc.TotalKobo += sub.DeliveryKobo
	}
	// An order with a deposit keeps one at the new prices: without it, the
	// customer accepting the change would be asked for the whole total.
	if sub.DepositKobo > 0 && len(pc.Basket) > 0 {
		pc.DepositKobo = repricedDeposit(sub, pc.TotalKobo, opts)
	}
	return pc, changed
}

// lastPackageLine reports whether basket[i] is the last of its package
// lines, which takes what is left of the package's price.
func lastPackageLine(basket []Line, i int) bool {
	for j := i + 1; j < len(basket); j++ {
		if basket[j].PackageQty > 0 {
			return false
		}
	}
	return true
}

// repricedDeposit is an order's deposit at a new total: the action's
// percentage when it has one, else the share of the total the order's
// deposit was, rounded up to whole kobo as Deposit rounds.
func repricedDeposit(sub Submission, total int64, opts ActionOptions) int64 {
	if opts.DepositPercent > 0 && opts.DepositPercent < 100 {
		return opts.OrderDeposit(total)
	}
	if sub.TotalKobo <= 0 || sub.DepositKobo >= sub.TotalKobo {
		return 0
	}
	if d := (total*sub.DepositKobo + sub.TotalKobo - 1) / sub.TotalKobo; d >= MinDepositKobo && d < total {
		return d
	}
	return 0
}

// countedFrom reports whether rows read from are the catalogue's, whose
// products are counted by stock items: the catalogue itself, or a front's
// list of the catalogue's own table. Another table's rows are no
// products, whatever their ids.
func countedFrom(from Source, catalogue *uuid.UUID) bool {
	if from.Services {
		return false
	}
	return from.Table == nil || catalogue != nil && *from.Table == *catalogue
}

// Items reads rows of the catalogue or services table through the
// tenant's data tables connection, mapped as the copy is (without photos).
func (x *XenibaseCatalogue) Items(ctx context.Context, tenant uuid.UUID, from Source, ids []string) (map[string]Item, error) {
	var table string
	var m Columns
	var catalogue bool
	err := db.InTenantTx(ctx, x.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		sf, err := Get(ctx, tx, tenant)
		if err != nil {
			return err
		}
		catalogue = countedFrom(from, sf.CatalogueTable)
		id, cols := sf.CatalogueTable, sf.CatalogueColumns
		switch {
		case from.Table != nil:
			id, cols = from.Table, from.Columns
		case from.Services:
			id, cols = sf.ServicesTable, sf.ServicesColumns
		}
		if id == nil {
			return nil
		}
		t, err := datatables.GetTable(ctx, tx, *id)
		if err != nil {
			return err
		}
		table, m = t.Name, cols
		return nil
	})
	if err != nil || table == "" || len(ids) == 0 {
		return map[string]Item{}, err
	}
	values := make([]any, len(ids))
	for i, id := range ids {
		values[i] = id
	}
	page, err := x.call(ctx, tenant, "read_rows", map[string]any{"table": table, "limit": len(ids),
		"filters": []any{map[string]any{"column": "id", "op": "in", "values": values}}}, "")
	if err != nil {
		return nil, err
	}
	var rows []map[string]any
	list, _ := page["rows"].([]any)
	for _, r := range list {
		if row, ok := r.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	m.Photo = "" // no photos: only the catalogue's counts are read
	var items []Item
	if catalogue {
		// The catalogue's, or a front's list of its table: with how many
		// are left of each product counted.
		err = db.InTenantTx(ctx, x.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			items, err = CatalogueItems(ctx, tx, tenant, rows, m)
			return err
		})
	} else {
		items, err = Items(ctx, nil, tenant, rows, m)
	}
	if err != nil {
		return nil, err
	}
	// A size or colour's choices are its product's, whatever its own row
	// holds (the shop asks the product's of every size, SizeItems): read
	// from the product's row, so its line is priced with them.
	if m.Options != "" {
		var parents []any
		seen := map[string]bool{}
		for _, it := range items {
			if it.VariantOf != "" && !seen[it.VariantOf] {
				seen[it.VariantOf] = true
				parents = append(parents, it.VariantOf)
			}
		}
		if len(parents) > 0 {
			page, err := x.call(ctx, tenant, "read_rows", map[string]any{"table": table, "limit": len(parents),
				"filters": []any{map[string]any{"column": "id", "op": "in", "values": parents}}}, "")
			if err != nil {
				return nil, err
			}
			opts := map[string][]ItemOption{}
			list, _ := page["rows"].([]any)
			for _, r := range list {
				if row, ok := r.(map[string]any); ok {
					opts[fmt.Sprint(row["id"])] = ParseOptions(row[m.Options])
				}
			}
			for i := range items {
				if items[i].VariantOf != "" {
					items[i].Options = opts[items[i].VariantOf]
				}
			}
		}
	}
	out := make(map[string]Item, len(items))
	for _, it := range items {
		out[it.ID] = it
	}
	return out, nil
}
