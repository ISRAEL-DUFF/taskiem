// Package riderstock is stock held by riders (docs/spec/ecommerce.md §7,
// decision 0075: a delivery agent is a rider with stock).
//
// A stock item's count stays the business's whole count, moved by stock
// movements as ever. This package keeps, of that count, how much each
// rider holds and how much is on the way to one; what is on the shelf is
// the count less both. Stock is sent to a rider and is on the way until
// it arrives; a delivery by a rider who holds the goods lowers what they
// hold; what never arrives, or is missing when a rider's stock is
// counted, is a stock loss, recorded as a stock movement and against the
// rider.
package riderstock

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/productstock"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

var (
	// ErrInvalid is a request that cannot be taken as it is.
	ErrInvalid = errors.New("riderstock: invalid")
	// ErrNotFound is a rider, an item or a sending that is not there.
	ErrNotFound = errors.New("riderstock: not found")
	// ErrAnswered is a sending already answered.
	ErrAnswered = errors.New("riderstock: this sending was answered already")
)

// Holding is how much of one stock item a rider holds, and how much is on
// the way to them.
type Holding struct {
	RiderID     uuid.UUID `json:"rider_id"`
	StockItemID uuid.UUID `json:"stock_item_id"`
	Item        string    `json:"item"`
	Unit        string    `json:"unit,omitempty"`
	Count       int64     `json:"count"`
	OnWay       int64     `json:"on_way"`
	// Lost is what was lost against this rider: on the way to them, or
	// missing at a count.
	Lost int64 `json:"lost"`
}

// Sending is stock sent to a rider.
type Sending struct {
	ID          uuid.UUID  `json:"id"`
	RiderID     uuid.UUID  `json:"rider_id"`
	StockItemID uuid.UUID  `json:"stock_item_id"`
	Item        string     `json:"item"`
	Unit        string     `json:"unit,omitempty"`
	Quantity    int64      `json:"quantity"`
	Arrived     *int64     `json:"arrived"`
	Status      string     `json:"status"`
	Carrier     string     `json:"carrier,omitempty"`
	Waybill     string     `json:"waybill,omitempty"`
	SentBy      string     `json:"sent_by"`
	SentAt      time.Time  `json:"sent_at"`
	AnsweredAt  *time.Time `json:"answered_at"`
}

// Open reports whether the sending is still on the way.
func (s Sending) Open() bool { return s.Status == "sent" || s.Status == "asked" }

const sendingCols = `s.id, s.rider_id, s.stock_item_id, i.name, i.unit, s.quantity, s.arrived, s.status, s.carrier, s.waybill, s.sent_by, s.sent_at, s.answered_at`

func scanSending(r pgx.Row) (Sending, error) {
	var s Sending
	err := r.Scan(&s.ID, &s.RiderID, &s.StockItemID, &s.Item, &s.Unit, &s.Quantity, &s.Arrived, &s.Status, &s.Carrier, &s.Waybill, &s.SentBy, &s.SentAt, &s.AnsweredAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, ErrNotFound
	}
	return s, err
}

// SendingTx is one sending.
func SendingTx(ctx context.Context, tx pgx.Tx, tenant, id uuid.UUID) (Sending, error) {
	return scanSending(tx.QueryRow(ctx, `SELECT `+sendingCols+` FROM stock_sendings s JOIN stock_items i ON i.tenant_id = s.tenant_id AND i.id = s.stock_item_id
		WHERE s.tenant_id = $1 AND s.id = $2`, tenant, id))
}

// SendingsTx are a business's sendings, newest first: those on the way,
// or (all) the last hundred of every kind.
func SendingsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, all bool) ([]Sending, error) {
	rows, err := tx.Query(ctx, `SELECT `+sendingCols+` FROM stock_sendings s JOIN stock_items i ON i.tenant_id = s.tenant_id AND i.id = s.stock_item_id
		WHERE s.tenant_id = $1 AND ($2 OR s.status IN ('sent', 'asked')) ORDER BY s.sent_at DESC LIMIT 100`, tenant, all)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Sending, error) { return scanSending(r) })
}

// ShelfTx is how many of a stock item are on the business's own shelf:
// its count, less what riders hold and what is on the way to them. The
// item's row is locked, so two sendings do not both take the last ones.
func ShelfTx(ctx context.Context, tx pgx.Tx, tenant, item uuid.UUID) (shelf int64, name string, err error) {
	var count int64
	var retired bool
	err = tx.QueryRow(ctx, `SELECT count, name, retired_at IS NOT NULL FROM stock_items WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, item).Scan(&count, &name, &retired)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && retired) {
		return 0, "", fmt.Errorf("%w: that is not a stock item of yours", ErrNotFound)
	}
	if err != nil {
		return 0, "", err
	}
	var away int64
	if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT sum(count) FROM rider_stock WHERE tenant_id = $1 AND stock_item_id = $2), 0)
		+ COALESCE((SELECT sum(quantity) FROM stock_sendings WHERE tenant_id = $1 AND stock_item_id = $2 AND status IN ('sent', 'asked')), 0)`, tenant, item).Scan(&away); err != nil {
		return 0, "", err
	}
	return count - away, name, nil
}

func riderTx(ctx context.Context, tx pgx.Tx, tenant, rider uuid.UUID) error {
	var ok bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM riders WHERE tenant_id = $1 AND id = $2 AND retired_at IS NULL)`, tenant, rider).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: that is not a rider of yours", ErrNotFound)
	}
	return nil
}

// SendIn is stock to send to a rider.
type SendIn struct {
	Rider    uuid.UUID
	Item     uuid.UUID
	Quantity int64
	Carrier  string
	Waybill  string
	By       string
}

// SendTx sends stock from the shelf to a rider: on the way until it
// arrives. Refused when the shelf has fewer.
func SendTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, in SendIn) (Sending, error) {
	in.Carrier, in.Waybill = strings.TrimSpace(in.Carrier), strings.TrimSpace(in.Waybill)
	if in.Quantity < 1 || in.Quantity > 1000000 {
		return Sending{}, fmt.Errorf("%w: how many is a whole number from 1", ErrInvalid)
	}
	if len([]rune(in.Carrier)) > 80 || len([]rune(in.Waybill)) > 80 {
		return Sending{}, fmt.Errorf("%w: the carrier and the waybill number are 80 characters at most", ErrInvalid)
	}
	if err := riderTx(ctx, tx, tenant, in.Rider); err != nil {
		return Sending{}, err
	}
	shelf, name, err := ShelfTx(ctx, tx, tenant, in.Item)
	if err != nil {
		return Sending{}, err
	}
	if shelf < in.Quantity {
		return Sending{}, fmt.Errorf("%w: you have %d of %s on your shelf", ErrInvalid, max(shelf, 0), name)
	}
	var id uuid.UUID
	if err := tx.QueryRow(ctx, `INSERT INTO stock_sendings (tenant_id, rider_id, stock_item_id, quantity, carrier, waybill, sent_by) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		tenant, in.Rider, in.Item, in.Quantity, in.Carrier, in.Waybill, in.By).Scan(&id); err != nil {
		return Sending{}, err
	}
	return SendingTx(ctx, tx, tenant, id)
}

// NotAllTx records a rider's "Not all came": the business then says how
// many did (ArriveTx).
func NotAllTx(ctx context.Context, tx pgx.Tx, tenant, sending uuid.UUID) (Sending, error) {
	tag, err := tx.Exec(ctx, `UPDATE stock_sendings SET status = 'asked' WHERE tenant_id = $1 AND id = $2 AND status = 'sent'`, tenant, sending)
	if err != nil {
		return Sending{}, err
	}
	s, err := SendingTx(ctx, tx, tenant, sending)
	if err != nil {
		return Sending{}, err
	}
	if tag.RowsAffected() == 0 && s.Status != "asked" {
		return Sending{}, ErrAnswered
	}
	return s, nil
}

// ArriveTx records that a sending arrived: all of it (arrived nil), or
// how many did. What arrived is the rider's; what did not is a stock
// loss, recorded as a movement of the item and against the rider.
func ArriveTx(ctx context.Context, tx pgx.Tx, tenant, sending uuid.UUID, arrived *int64, by string) (Sending, error) {
	s, err := scanSending(tx.QueryRow(ctx, `SELECT `+sendingCols+` FROM stock_sendings s JOIN stock_items i ON i.tenant_id = s.tenant_id AND i.id = s.stock_item_id
		WHERE s.tenant_id = $1 AND s.id = $2 FOR UPDATE OF s`, tenant, sending))
	if err != nil {
		return Sending{}, err
	}
	if !s.Open() {
		return Sending{}, ErrAnswered
	}
	got := s.Quantity
	if arrived != nil {
		got = *arrived
	}
	if got < 0 || got > s.Quantity {
		return Sending{}, fmt.Errorf("%w: how many arrived is from 0 to %d", ErrInvalid, s.Quantity)
	}
	status := "arrived"
	if got < s.Quantity {
		status = "short"
	}
	if _, err := tx.Exec(ctx, `UPDATE stock_sendings SET status = $3, arrived = $4, answered_at = now(), answered_by = $5 WHERE tenant_id = $1 AND id = $2`, tenant, sending, status, got, by); err != nil {
		return Sending{}, err
	}
	ref := "sending:" + s.ID.String()
	if got > 0 {
		if err := holdTx(ctx, tx, tenant, s.RiderID, s.StockItemID, got, "arrived", 0, ref, by, "arrived:"+s.ID.String()); err != nil {
			return Sending{}, err
		}
	}
	if lost := s.Quantity - got; lost > 0 {
		if err := loseTx(ctx, tx, tenant, s.StockItemID, lost, "Lost on the way to a rider", ref, by, "sending-short:"+s.ID.String()); err != nil {
			return Sending{}, err
		}
		if err := moveTx(ctx, tx, tenant, s.RiderID, s.StockItemID, "lost_on_way", 0, lost, ref, by, "lost:"+s.ID.String()); err != nil {
			return Sending{}, err
		}
	}
	return SendingTx(ctx, tx, tenant, sending)
}

// holdTx changes what a rider holds by change, and records it.
func holdTx(ctx context.Context, tx pgx.Tx, tenant, rider, item uuid.UUID, change int64, kind string, lost int64, reference, by, key string) error {
	if _, err := tx.Exec(ctx, `INSERT INTO rider_stock (tenant_id, rider_id, stock_item_id, count) VALUES ($1, $2, $3, GREATEST($4, 0))
		ON CONFLICT (tenant_id, rider_id, stock_item_id) DO UPDATE SET count = GREATEST(rider_stock.count + $4, 0), updated_at = now()`, tenant, rider, item, change); err != nil {
		return err
	}
	return moveTx(ctx, tx, tenant, rider, item, kind, change, lost, reference, by, key)
}

func moveTx(ctx context.Context, tx pgx.Tx, tenant, rider, item uuid.UUID, kind string, change, lost int64, reference, by, key string) error {
	_, err := tx.Exec(ctx, `INSERT INTO rider_stock_moves (tenant_id, rider_id, stock_item_id, kind, change, lost, reference, actor, key) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		tenant, rider, item, kind, change, lost, reference, by, key)
	return err
}

// loseTx lowers the item's own count by what was lost: a stock movement,
// so the loss is in the business's stock records and its shrinkage.
func loseTx(ctx context.Context, tx pgx.Tx, tenant, item uuid.UUID, lost int64, note, reference, by, key string) error {
	var name string
	if err := tx.QueryRow(ctx, `SELECT name FROM stock_items WHERE tenant_id = $1 AND id = $2`, tenant, item).Scan(&name); err != nil {
		return err
	}
	delta := -lost
	_, err := stock.RecordTx(ctx, tx, tenant, stock.Move{ItemID: item.String(), Item: name, Reason: stock.Adjustment, Delta: &delta, Note: note, Reference: reference, Actor: by, Key: key})
	return err
}

// heldTx is how many of an item a rider holds, its row locked.
func heldTx(ctx context.Context, tx pgx.Tx, tenant, rider, item uuid.UUID) (int64, error) {
	var n int64
	err := tx.QueryRow(ctx, `SELECT count FROM rider_stock WHERE tenant_id = $1 AND rider_id = $2 AND stock_item_id = $3 FOR UPDATE`, tenant, rider, item).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return n, err
}

// ReturnTx takes stock back from a rider to the shelf.
func ReturnTx(ctx context.Context, tx pgx.Tx, tenant, rider, item uuid.UUID, quantity int64, by, key string) error {
	if quantity < 1 {
		return fmt.Errorf("%w: how many is a whole number from 1", ErrInvalid)
	}
	held, err := heldTx(ctx, tx, tenant, rider, item)
	if err != nil {
		return err
	}
	if held < quantity {
		return fmt.Errorf("%w: they hold %d", ErrInvalid, held)
	}
	return holdTx(ctx, tx, tenant, rider, item, -quantity, "returned", 0, "", by, "returned:"+key)
}

// CountTx records a count of what a rider holds of an item: fewer than
// was thought is a loss against them, and lowers the item's count. More
// is refused: stock reaches a rider by being sent.
func CountTx(ctx context.Context, tx pgx.Tx, tenant, rider, item uuid.UUID, counted int64, by, key string) (lost int64, err error) {
	if counted < 0 {
		return 0, fmt.Errorf("%w: a count is 0 or more", ErrInvalid)
	}
	held, err := heldTx(ctx, tx, tenant, rider, item)
	if err != nil {
		return 0, err
	}
	if counted > held {
		return 0, fmt.Errorf("%w: your records say they hold %d, and a count cannot add to it. If you gave them more, record it with Send stock; if you counted wrong, count again", ErrInvalid, held)
	}
	lost = held - counted
	if lost > 0 {
		if err := loseTx(ctx, tx, tenant, item, lost, "Missing at a count of a rider's stock", "rider:"+rider.String(), by, "rider-count:"+key); err != nil {
			return 0, err
		}
	}
	return lost, holdTx(ctx, tx, tenant, rider, item, -lost, "counted", lost, "", by, "counted:"+key)
}

// WithTx is how many of the business's goods, of every item, a rider holds
// or has on the way.
func WithTx(ctx context.Context, tx pgx.Tx, tenant, rider uuid.UUID) (int64, error) {
	var n int64
	err := tx.QueryRow(ctx, `SELECT (COALESCE((SELECT sum(count) FROM rider_stock WHERE tenant_id = $1 AND rider_id = $2), 0)
		+ COALESCE((SELECT sum(quantity) FROM stock_sendings WHERE tenant_id = $1 AND rider_id = $2 AND status IN ('sent', 'asked')), 0))::bigint`, tenant, rider).Scan(&n)
	return n, err
}

// HoldingsTx is what each rider holds and has on the way, of every item,
// with what was lost against them: for the business's page.
func HoldingsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) ([]Holding, error) {
	rows, err := tx.Query(ctx, `WITH held AS (
			SELECT rider_id, stock_item_id, count, 0::bigint AS on_way FROM rider_stock WHERE tenant_id = $1
			UNION ALL
			SELECT rider_id, stock_item_id, 0, quantity FROM stock_sendings WHERE tenant_id = $1 AND status IN ('sent', 'asked')
			UNION ALL
			-- A loss against a rider who holds none of the item (a sending of
			-- which nothing arrived) is still theirs to see.
			SELECT rider_id, stock_item_id, 0, 0 FROM rider_stock_moves WHERE tenant_id = $1 AND lost > 0
		), per AS (SELECT rider_id, stock_item_id, sum(count) AS count, sum(on_way) AS on_way FROM held GROUP BY 1, 2)
		SELECT p.rider_id, p.stock_item_id, i.name, i.unit, p.count, p.on_way,
			COALESCE((SELECT sum(m.lost) FROM rider_stock_moves m WHERE m.tenant_id = $1 AND m.rider_id = p.rider_id AND m.stock_item_id = p.stock_item_id), 0)
		FROM per p JOIN stock_items i ON i.tenant_id = $1 AND i.id = p.stock_item_id ORDER BY lower(i.name)`, tenant)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Holding, error) {
		var h Holding
		return h, r.Scan(&h.RiderID, &h.StockItemID, &h.Item, &h.Unit, &h.Count, &h.OnWay, &h.Lost)
	})
}

// needsTx is how many of each stock item an order's basket takes.
func needsTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, basket []storefront.Line) (map[uuid.UUID]int64, error) {
	var ids []string
	for _, l := range basket {
		if l.ID != "" {
			ids = append(ids, l.ID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	counted, err := productstock.CountsTx(ctx, tx, tenant, ids)
	if err != nil {
		return nil, err
	}
	need := map[uuid.UUID]int64{}
	for _, l := range basket {
		if c, ok := counted[l.ID]; ok && !c.Retired {
			need[c.StockItemID] += int64(l.Quantity) * max(c.Uses, 1)
		}
	}
	return need, nil
}

// Has is whether a rider can deliver an order from what they hold.
type Has struct {
	// Some: they hold at least one of something the order takes.
	Some bool
	// Enough: they hold all the order takes.
	Enough bool
}

// HasTx says, for each rider who holds any of what an order's basket
// takes, whether they hold enough of all of it. A rider not in the answer
// holds none of it. Empty when the basket takes no counted stock.
func HasTx(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, basket []storefront.Line) (map[uuid.UUID]Has, error) {
	need, err := needsTx(ctx, tx, tenant, basket)
	if err != nil || len(need) == 0 {
		return nil, err
	}
	items := make([]uuid.UUID, 0, len(need))
	for id := range need {
		items = append(items, id)
	}
	rows, err := tx.Query(ctx, `SELECT rider_id, stock_item_id, count FROM rider_stock WHERE tenant_id = $1 AND stock_item_id = ANY ($2) AND count > 0`, tenant, items)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	holds := map[uuid.UUID]map[uuid.UUID]int64{}
	for rows.Next() {
		var rider, item uuid.UUID
		var n int64
		if err := rows.Scan(&rider, &item, &n); err != nil {
			return nil, err
		}
		if holds[rider] == nil {
			holds[rider] = map[uuid.UUID]int64{}
		}
		holds[rider][item] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := map[uuid.UUID]Has{}
	for rider, h := range holds {
		enough := true
		for item, n := range need {
			enough = enough && h[item] >= n
		}
		out[rider] = Has{Some: true, Enough: enough}
	}
	return out, nil
}

// DeliveredTx lowers what a rider holds by what an order they delivered
// took, where they hold any of it: never below nothing. Once per order
// and item.
func DeliveredTx(ctx context.Context, tx pgx.Tx, tenant, rider uuid.UUID, order uuid.UUID, reference string, basket []storefront.Line) error {
	need, err := needsTx(ctx, tx, tenant, basket)
	if err != nil {
		return err
	}
	for item, n := range need {
		held, err := heldTx(ctx, tx, tenant, rider, item)
		if err != nil {
			return err
		}
		if held == 0 {
			continue
		}
		key := "delivered:" + order.String() + ":" + item.String()
		var done bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM rider_stock_moves WHERE tenant_id = $1 AND key = $2)`, tenant, key).Scan(&done); err != nil {
			return err
		}
		if done {
			continue
		}
		if err := holdTx(ctx, tx, tenant, rider, item, -min(n, held), "delivered", 0, reference, "rider:"+rider.String(), key); err != nil {
			return err
		}
	}
	return nil
}

// ToldTx marks a sending's card as sent to its rider now; true the first time.
func ToldTx(ctx context.Context, tx pgx.Tx, tenant, sending uuid.UUID) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE stock_sendings SET told_at = now() WHERE tenant_id = $1 AND id = $2 AND told_at IS NULL`, tenant, sending)
	return tag.RowsAffected() == 1, err
}
