package stock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/israel-duff/taskiem/engine/matching"
)

// Undoing an explanation that recorded a sale undoes the sale (matching
// cannot import stock).
func init() {
	matching.SaleUndoer = UndoExplainedSaleTx
	matching.SaleItems = func(raw []byte) string {
		var lines []SaleLine
		_ = json.Unmarshal(raw, &lines)
		return SaleWords(lines)
	}
}

// Record it as a sale (docs/spec/money-in-not-for-an-invoice.md Q9): money
// in explained as a sale with no invoice, where the business keeps stock,
// recorded as the sale it was so the stock goes down. The sale is written
// here, status explained, naming no money of its own: the explanation
// (engine/matching, money_entry_reasons.sale_id) counts the money, once.
// Undoing the explanation undoes the sale and gives its stock back (01060
// keeps the two together at commit).

// Explained is the status of a sale recorded from explained money.
const Explained = "explained"

// ExplainedSaleTx records, in tx, a sale from money in explained as a sale
// with no invoice: its items' stock moves as any sale's; it waits for no
// money and writes none. The same key again answers the sale it made
// (fresh false). The caller writes the explanation naming it in the same
// transaction.
func ExplainedSaleTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in SaleIn) (x CounterSale, fresh bool, err error) {
	if in.Entry != nil || in.OnCredit != nil || in.PaidHow == Credit {
		return x, false, fmt.Errorf("%w: a sale from money in is paid by that money", ErrSaleInvalid)
	}
	if err := in.check(); err != nil {
		return x, false, err
	}
	x, err = scanSale(tx.QueryRow(ctx, `SELECT `+saleCols+` FROM stock_sales WHERE tenant_id = $1 AND key = $2`, tenant, in.Key))
	if err == nil {
		return x, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return x, false, err
	}
	x, err = writeSaleTx(ctx, tx, tenant, &in, Explained, nil, "", nil)
	return x, err == nil, err
}

// ErrSaleKeyUsed: the idempotency key recorded another sale.
var ErrSaleKeyUsed = errors.New("stock: that key recorded another sale")

// SaleFromMoneyTx records money in as the sale it was, in tx (Record it as
// a sale): an explanation of reason sale, for in's amount (its lines'
// prices when nil; no more than is left of the payment), naming the sale
// it records, whose stock goes down. Paid how is the money's (on the
// terminal, cash, else by transfer); sold when the money came. The same
// key again answers the explanation it made (replayed). Refused as
// explaining is (a *matching.Refusal), or ErrSaleInvalid.
func SaleFromMoneyTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID, in SaleIn, note, by string, now time.Time) (x matching.Explanation, replayed bool, err error) {
	if in.Key == "" {
		return x, false, fmt.Errorf("%w: an idempotency key", ErrSaleInvalid)
	}
	in.Key = FitKey(in.Key)
	if old, ok, err := SaleByKeyTx(ctx, tx, tenant, in.Key); err != nil || ok {
		if err != nil {
			return x, false, err
		}
		var id uuid.UUID
		err := tx.QueryRow(ctx, `SELECT id FROM money_entry_reasons WHERE tenant_id = $1 AND sale_id = $2 AND entry_id = $3`, tenant, old.ID, entry).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return x, false, ErrSaleKeyUsed
		}
		if err != nil {
			return x, false, err
		}
		x, err = matching.ExplanationOf(ctx, tx, tenant, id)
		return x, true, err
	}
	var kind string
	at := now
	err = tx.QueryRow(ctx, `SELECT kind, COALESCE(occurred_at, recorded_at) FROM money_entries WHERE tenant_id = $1 AND id = $2`, tenant, entry).Scan(&kind, &at)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return x, false, err
	}
	switch kind {
	case "pos_sale":
		in.PaidHow = POS
	case "cash":
		in.PaidHow = Cash
	default:
		in.PaidHow = Transfer
	}
	in.Actor, in.SoldAt, in.Entry, in.OnCredit = by, at, nil, nil
	var amount int64
	if in.AmountKobo != nil {
		amount = *in.AmountKobo
	} else {
		for _, l := range in.Lines {
			amount += l.PriceKobo * l.Quantity
		}
	}
	if amount <= 0 {
		return x, false, fmt.Errorf("%w: a sale has an amount: give it, or the items' prices", ErrSaleInvalid)
	}
	in.Note = note
	x, err = matching.ExplainSaleTx(ctx, tx, tenant, entry, matching.Explain{Reason: matching.ReasonSale, Note: note, AmountKobo: amount}, by, now,
		func(amount int64) (uuid.UUID, error) {
			in.AmountKobo = &amount
			sale, fresh, err := ExplainedSaleTx(ctx, tx, tenant, in)
			if err == nil && !fresh {
				err = ErrSaleKeyUsed
			}
			return sale.ID, err
		})
	return x, false, err
}

// SaleByKeyTx reads the sale a key made, if any (ok false when none).
func SaleByKeyTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, key string) (CounterSale, bool, error) {
	x, err := scanSale(tx.QueryRow(ctx, `SELECT `+saleCols+` FROM stock_sales WHERE tenant_id = $1 AND key = $2`, tenant, FitKey(key)))
	if errors.Is(err, pgx.ErrNoRows) {
		return x, false, nil
	}
	return x, err == nil, err
}

// UndoExplainedSaleTx undoes, in tx, a sale recorded from explained money
// whose explanation is being undone: the sale is marked undone and each
// item's stock comes back by an adjustment of what the sale took from it.
// A sale undone already, or not recorded from money, is left as it is.
func UndoExplainedSaleTx(ctx context.Context, tx pgx.Tx, tenant, sale uuid.UUID, by string, now time.Time) error {
	var ref, status string
	var undone *time.Time
	err := tx.QueryRow(ctx, `SELECT reference, status, undone_at FROM stock_sales WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, sale).Scan(&ref, &status, &undone)
	if err != nil {
		return err
	}
	if status != Explained || undone != nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE stock_sales SET undone_at = $3, undone_by = $4 WHERE tenant_id = $1 AND id = $2`, tenant, sale, now, cut(by, 200)); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT id, stock_item_id, item, change, cost_kobo FROM stock_movements WHERE tenant_id = $1 AND key LIKE $2 AND change <> 0 ORDER BY created_at, id`,
		tenant, "sale:"+sale.String()+":%")
	if err != nil {
		return err
	}
	type took struct {
		id, item uuid.UUID
		name     string
		change   int64
		cost     *int64
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (took, error) {
		var t took
		return t, r.Scan(&t.id, &t.item, &t.name, &t.change, &t.cost)
	})
	if err != nil {
		return err
	}
	for _, t := range list {
		d := -t.change
		if _, err := RecordTx(ctx, tx, tenant, Move{ItemID: t.item.String(), Item: t.name, Reason: Adjustment, Delta: &d, Note: "Sale " + ref + " undone",
			Reference: ref, Actor: by, Key: "sale-undone:" + sale.String() + ":" + t.id.String(), CostKobo: t.cost}); err != nil {
			return err
		}
	}
	return nil
}

// OfferedSaleTx is the sale waiting for its money that an entry could
// pay: by transfer or on the terminal, of the entry's whole amount (when
// nothing counts the entry yet), sold the same Lagos day; the nearest in
// time. None (nil) when there is no such
// sale.
func OfferedSaleTx(ctx context.Context, tx pgx.Tx, tenant, entry uuid.UUID) (*matching.SaleOffer, error) {
	rows, err := tx.Query(ctx, `SELECT s.id, s.reference, s.amount_kobo, s.lines, s.sold_at FROM money_entries e
		JOIN stock_sales s ON s.tenant_id = e.tenant_id AND s.status = 'waiting' AND s.amount_kobo = `+countableSQL+`
		 AND s.paid_how = ANY (CASE WHEN e.kind = 'pos_sale' THEN ARRAY['pos'] ELSE ARRAY['transfer', 'pos'] END)
		 AND (s.sold_at AT TIME ZONE 'Africa/Lagos')::date = (COALESCE(e.occurred_at, e.recorded_at) AT TIME ZONE 'Africa/Lagos')::date
		WHERE e.tenant_id = $1 AND e.id = $2 AND e.direction = 'in' AND e.status = 'settled' AND taskiem_money_entry_counted(e.id) = 0
		ORDER BY abs(extract(epoch FROM s.sold_at - COALESCE(e.occurred_at, e.recorded_at))), s.id LIMIT 1`, tenant, entry)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (matching.SaleOffer, error) {
		var o matching.SaleOffer
		var lines []SaleLine
		err := r.Scan(&o.ID, &o.Reference, &o.AmountKobo, &lines, &o.SoldAt)
		o.Items = SaleWords(lines)
		return o, err
	})
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}

// TakeWaitingSaleTx matches, in tx, a sale waiting for its money to an
// entry a person chose (the sale offered beside it): money in, settled, of
// the sale's amount, that nothing counts yet, under the payment's lock.
// ErrEntryTaken otherwise; ErrSaleNotWaiting when the sale is not waiting.
func TakeWaitingSaleTx(ctx context.Context, tx pgx.Tx, tenant, entry, sale uuid.UUID) (CounterSale, error) {
	x, err := scanSale(tx.QueryRow(ctx, `SELECT `+saleCols+` FROM stock_sales WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, sale))
	if errors.Is(err, pgx.ErrNoRows) {
		return x, ErrNoSale
	}
	if err != nil {
		return x, err
	}
	if x.Status != "waiting" {
		return x, ErrSaleNotWaiting
	}
	free, err := entryFree(ctx, tx, entry)
	if err != nil {
		return x, err
	}
	var ok bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entries e WHERE e.tenant_id = $1 AND e.id = $2 AND e.direction = 'in' AND e.status = 'settled'
		AND e.kind = ANY ($3) AND `+countableSQL+` = $4)`, tenant, entry, []string{"payment", "account_credit", "statement", "pos_sale"}, x.AmountKobo).Scan(&ok); err != nil {
		return x, err
	}
	var customers bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM money_entry_customers WHERE entry_id = $1)`, entry).Scan(&customers); err != nil {
		return x, err
	}
	if !free || !ok || customers {
		return x, ErrEntryTaken
	}
	_, err = tx.Exec(ctx, `UPDATE stock_sales SET status = 'matched', entry_id = $3, matched_how = 'owner', matched_at = now() WHERE tenant_id = $1 AND id = $2`,
		tenant, sale, entry)
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		return x, ErrEntryTaken
	}
	if err != nil {
		return x, err
	}
	if err := matchedTx(ctx, tx, tenant, entry); err != nil {
		return x, err
	}
	return scanSale(tx.QueryRow(ctx, `SELECT `+saleCols+` FROM stock_sales WHERE tenant_id = $1 AND id = $2`, tenant, sale))
}

var (
	// ErrNoSale: no such sale.
	ErrNoSale = errors.New("stock: no such sale")
	// ErrSaleNotWaiting: the sale is not waiting for its money (it has
	// it, or was paid otherwise).
	ErrSaleNotWaiting = errors.New("stock: that sale is not waiting for its money")
)

// GetSaleTx reads one sale, in tx.
func GetSaleTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (CounterSale, error) {
	return scanSale(tx.QueryRow(ctx, `SELECT `+saleCols+` FROM stock_sales WHERE tenant_id = $1 AND id = $2`, tenant, id))
}
