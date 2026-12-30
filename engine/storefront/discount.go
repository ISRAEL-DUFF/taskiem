package storefront

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Discount codes (docs/spec/ecommerce.md §9.2): a word a buyer gives on an
// order form that takes codes; an amount or a share comes off the goods
// it is for, never the delivery fee. The public page asks whether a code
// can be used now (taskiem_public_discount); the core asks again when it
// takes the order in, and its answer is the one kept.

// Discount is a code as an order may use it.
type Discount struct {
	Code string `json:"code"`
	// Kind is "amount" (Value in kobo) or "percent" (Value in hundredths
	// of a percent).
	Kind  string `json:"kind"`
	Value int64  `json:"value"`
	// Items are the products it is for; none is every product.
	Items []string `json:"items,omitempty"`
}

var codeWord = regexp.MustCompile(`^[A-Z0-9]{3,20}$`)

// CleanCode is a code as it is kept: capitals and digits, 3 to 20; ""
// for anything else.
func CleanCode(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !codeWord.MatchString(s) {
		return ""
	}
	return s
}

// Off is what the code takes off these lines: its amount, or its share,
// of the lines it is for, and never more than they cost.
func (d Discount) Off(lines []Line) int64 {
	var base int64
	for _, l := range lines {
		if len(d.Items) == 0 || containsString(d.Items, l.ID) {
			base += l.LineKobo
		}
	}
	if base <= 0 {
		return 0
	}
	off := d.Value
	if d.Kind == "percent" {
		off = base * d.Value / 10000
	}
	return max(min(off, base), 0)
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// discountUsableSQL is true of a discount_codes row c that an order may
// use now: on, not past its last day, and not used up by orders that went
// ahead (taskiem_public_discount is the same rule for the public page).
const discountUsableSQL = `c.active AND (c.last_day IS NULL OR c.last_day >= (now() AT TIME ZONE 'Africa/Lagos')::date)
	AND (c.max_uses IS NULL OR c.max_uses > (SELECT count(*) FROM storefront_orders o WHERE o.tenant_id = c.tenant_id AND o.discount_code = c.code
		AND o.status NOT IN ('cancelled', 'declined', 'expired', 'refunded', 'refund_due')))`

// DiscountTx is a business's code as an order may use it now; nil when it
// is unknown, off, past its last day or used up.
func DiscountTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, code string) (*Discount, error) {
	code = CleanCode(code)
	if code == "" {
		return nil, nil
	}
	d := Discount{Code: code}
	err := tx.QueryRow(ctx, `SELECT c.kind, c.value, c.items FROM discount_codes c WHERE c.tenant_id = $1 AND c.code = $2 AND `+discountUsableSQL,
		tenant, code).Scan(&d.Kind, &d.Value, &d.Items)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &d, err
}

// lockDiscountTx locks a business's code until the caller's transaction
// ends, then reports whether an order may use it now: the uses are
// counted after the lock, so two orders taken at once cannot both have
// the last one.
func lockDiscountTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, code string) (bool, error) {
	var one int
	err := tx.QueryRow(ctx, `SELECT 1 FROM discount_codes WHERE tenant_id = $1 AND code = $2 FOR UPDATE`, tenant, code).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var usable bool
	err = tx.QueryRow(ctx, `SELECT `+discountUsableSQL+` FROM discount_codes c WHERE c.tenant_id = $1 AND c.code = $2`, tenant, code).Scan(&usable)
	return usable, err
}

// dropDiscount is a submission's prices (as checked, when they changed)
// without its code: what it took off is back on the total.
func dropDiscount(sub Submission, pc PriceChange, changed bool) (PriceChange, bool) {
	if !changed {
		pc = PriceChange{Basket: sub.Basket, TotalKobo: sub.TotalKobo, DepositKobo: sub.DepositKobo, DiscountKobo: sub.DiscountKobo}
	}
	if pc.DiscountKobo <= 0 {
		return pc, changed // the check took it off already
	}
	pc.TotalKobo += pc.DiscountKobo
	pc.DiscountKobo = 0
	return pc, true
}
