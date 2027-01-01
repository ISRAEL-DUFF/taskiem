package desk

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/storefront"
)

// Discount codes (docs/spec/ecommerce.md §9.2), as the business keeps
// them. An order form that takes codes asks the buyer for one; what a
// code takes off is storefront.Discount's to say.

// Code is one of a business's discount codes.
type Code struct {
	Code string `json:"code"`
	// Kind is "amount" (Value in kobo) or "percent" (Value in hundredths
	// of a percent), off the goods the code is for.
	Kind  string `json:"kind"`
	Value int64  `json:"value"`
	// Items are the products it is for; none is every product.
	Items []string `json:"items"`
	// LastDay is the last day it may be used (2026-12-31); MaxUses how
	// many orders may use it. Neither: no end.
	LastDay *string `json:"last_day"`
	MaxUses *int    `json:"max_uses"`
	// Source is the source an order using it is counted under, when the
	// order came with none.
	Source string `json:"source"`
	Active bool   `json:"active"`
	// Uses is how many orders that went ahead used it.
	Uses      int       `json:"uses"`
	CreatedAt time.Time `json:"created_at"`
}

// CodesTx are the business's codes, newest first, with how often each was
// used.
func CodesTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Code, error) {
	rows, err := tx.Query(ctx, `SELECT c.code, c.kind, c.value, c.items, to_char(c.last_day, 'YYYY-MM-DD'), c.max_uses, COALESCE(c.source, ''), c.active,
			(SELECT count(*) FROM storefront_orders o WHERE o.tenant_id = c.tenant_id AND o.discount_code = c.code
				AND o.status NOT IN ('cancelled', 'declined', 'expired', 'refunded', 'refund_due'))::int, c.created_at
		FROM discount_codes c WHERE c.tenant_id = $1 ORDER BY c.created_at DESC, c.code`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Code, error) {
		var c Code
		err := r.Scan(&c.Code, &c.Kind, &c.Value, &c.Items, &c.LastDay, &c.MaxUses, &c.Source, &c.Active, &c.Uses, &c.CreatedAt)
		if c.Items == nil {
			c.Items = []string{}
		}
		return c, err
	})
}

// HasCodeTx reports whether the business has a code of that word already.
func HasCodeTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, code string) (bool, error) {
	var has bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM discount_codes WHERE tenant_id = $1 AND code = $2)`, tenant, storefront.CleanCode(code)).Scan(&has)
	return has, err
}

// SetCodeTx makes a code, or changes the one of that word.
func SetCodeTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, c Code, by string) (Code, error) {
	word := storefront.CleanCode(c.Code)
	switch {
	case word == "":
		return Code{}, fmt.Errorf("%w: a code is 3 to 20 letters and numbers", ErrInvalid)
	case c.Kind != RuleAmount && c.Kind != RulePercent:
		return Code{}, fmt.Errorf("%w: a code takes off an amount or a percent", ErrInvalid)
	case c.Value <= 0 || c.Kind == RulePercent && c.Value > 10000 || c.Kind == RuleAmount && c.Value > 10000000000:
		return Code{}, fmt.Errorf("%w: that is not something a code can take off", ErrInvalid)
	case len(c.Items) > 50:
		return Code{}, fmt.Errorf("%w: a code is for up to 50 products", ErrInvalid)
	case c.MaxUses != nil && *c.MaxUses <= 0:
		return Code{}, fmt.Errorf("%w: how many times it may be used is above nothing", ErrInvalid)
	}
	items := []string{}
	for _, it := range c.Items {
		if it = strings.TrimSpace(it); it != "" && len(it) <= 64 {
			items = append(items, it)
		}
	}
	if c.LastDay != nil {
		if _, err := time.Parse("2006-01-02", *c.LastDay); err != nil {
			return Code{}, fmt.Errorf("%w: the last day is a date, as 2026-12-31", ErrInvalid)
		}
	}
	var source *string
	if s := strings.TrimSpace(c.Source); s != "" {
		var known bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM desk_sources WHERE tenant_id = $1 AND word = $2)`, tenant, s).Scan(&known); err != nil {
			return Code{}, err
		}
		if !known {
			return Code{}, fmt.Errorf("%w: that is not one of your sources", ErrInvalid)
		}
		source = &s
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM discount_codes WHERE tenant_id = $1 AND code <> $2`, tenant, word).Scan(&n); err != nil {
		return Code{}, err
	}
	if n >= 200 {
		return Code{}, fmt.Errorf("%w: a business keeps up to 200 codes", ErrInvalid)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO discount_codes (tenant_id, code, kind, value, items, last_day, max_uses, source, active, created_by)
		VALUES ($1, $2, $3, $4, $5, $6::date, $7, $8, $9, $10)
		ON CONFLICT (tenant_id, code) DO UPDATE SET kind = EXCLUDED.kind, value = EXCLUDED.value, items = EXCLUDED.items, last_day = EXCLUDED.last_day,
			max_uses = EXCLUDED.max_uses, source = EXCLUDED.source, active = EXCLUDED.active`,
		tenant, word, c.Kind, c.Value, items, c.LastDay, c.MaxUses, source, c.Active, by); err != nil {
		return Code{}, err
	}
	all, err := CodesTx(ctx, tx, tenant)
	if err != nil {
		return Code{}, err
	}
	for _, x := range all {
		if x.Code == word {
			return x, nil
		}
	}
	return Code{}, ErrNoOrder
}

// RemoveCodeTx takes a code away. Orders that used it keep what came off.
func RemoveCodeTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, code string) error {
	tag, err := tx.Exec(ctx, `DELETE FROM discount_codes WHERE tenant_id = $1 AND code = $2`, tenant, storefront.CleanCode(code))
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNoOrder
	}
	return err
}
