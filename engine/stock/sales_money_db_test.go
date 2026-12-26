package stock_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/stock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// Record it as a sale (docs/spec/money-in-not-for-an-invoice.md Q9).

// fromMoney records money in as a sale, in its own transaction.
func (w *world) fromMoney(entry uuid.UUID, in stock.SaleIn, note string) (matching.Explanation, bool, error) {
	w.t.Helper()
	var x matching.Explanation
	var replayed bool
	err := db.InTenantTx(context.Background(), w.env.DB.App, []uuid.UUID{w.env.Tenant}, func(tx pgx.Tx) error {
		var err error
		x, replayed, err = stock.SaleFromMoneyTx(context.Background(), tx, w.env.Tenant, entry, in, note, "user:ada", time.Now())
		return err
	})
	return x, replayed, err
}

// left is what is left of a payment, what counts it, and its state.
func (w *world) left(entry uuid.UUID) (left, counted int64, state string) {
	w.t.Helper()
	w.in(func(tx pgx.Tx) error {
		return tx.QueryRow(context.Background(), `SELECT taskiem_money_entry_left($1), taskiem_money_entry_counted($1),
			COALESCE((SELECT state FROM money_match_state WHERE entry_id = $1), '')`, entry).Scan(&left, &counted, &state)
	})
	return
}

func refusedCode(err error) string {
	var r *matching.Refusal
	if errors.As(err, &r) {
		return r.Code
	}
	return ""
}

// A transfer recorded as a sale in part, then the rest: the stock goes
// down, the money is counted once (as explanations of reason sale), the
// sales are on the day; the same key answers the same; undoing gives the
// stock back and puts the money back.
func TestMoneyRecordedAsSale(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, map[string]int64{"rice": 10, "garri": 4})
	now := time.Now()
	if now.In(storefront.Lagos).Hour() == 23 {
		now = now.Add(-2 * time.Hour)
	}
	e := w.money("payment", "PSK-SALE-1", 10000000, now)

	// Part: 2 bags of rice at ₦30,000.
	part, replayed, err := w.fromMoney(e, stock.SaleIn{Key: "k1", Lines: []stock.SaleLine{{ItemID: "rice", Item: "Rice", Quantity: 2, PriceKobo: 3000000}}}, "Walk-in")
	if err != nil || replayed {
		t.Fatalf("part: %v %v", err, replayed)
	}
	if part.Reason != matching.ReasonSale || part.AmountKobo != 6000000 || part.Note != "Walk-in" || part.Sale == nil || part.Sale.Items != "2 Rice" ||
		part.Account != "Sales" || part.ByName != matching.NameMember {
		t.Fatalf("explanation: %+v %+v", part, part.Sale)
	}
	if w.tb.count("rice") != 8 {
		t.Fatalf("rice %d", w.tb.count("rice"))
	}
	if left, counted, state := w.left(e); left != 4000000 || counted != 6000000 || state != "unmatched" {
		t.Fatalf("after the part: left %d counted %d %s", left, counted, state)
	}
	sale, err := w.s.GetSale(ctx, w.env.Tenant, part.Sale.ID)
	if err != nil || sale.Status != stock.Explained || sale.PaidHow != stock.Transfer || sale.EntryID == nil || *sale.EntryID != e || sale.AmountKobo != 6000000 {
		t.Fatalf("sale: %+v %v", sale, err)
	}
	// The same key: the same, nothing moves again.
	again, replayed, err := w.fromMoney(e, stock.SaleIn{Key: "k1", Lines: []stock.SaleLine{{ItemID: "rice", Item: "Rice", Quantity: 2, PriceKobo: 3000000}}}, "Walk-in")
	if err != nil || !replayed || again.ID != part.ID || w.tb.count("rice") != 8 {
		t.Fatalf("again: %+v %v %v rice %d", again, replayed, err, w.tb.count("rice"))
	}
	// More than is left; the key for another payment.
	if _, _, err := w.fromMoney(e, stock.SaleIn{Key: "k2", Lines: []stock.SaleLine{{ItemID: "garri", Item: "Garri", Quantity: 5, PriceKobo: 1000000}}}, ""); refusedCode(err) != "too_much" {
		t.Fatalf("too much: %v", err)
	}
	other := w.money("payment", "PSK-SALE-2", 500000, now)
	if _, _, err := w.fromMoney(other, stock.SaleIn{Key: "k1", Lines: []stock.SaleLine{{ItemID: "rice", Item: "Rice", Quantity: 1, PriceKobo: 500000}}}, ""); !errors.Is(err, stock.ErrSaleKeyUsed) {
		t.Fatalf("key used: %v", err)
	}
	// No amount and no price.
	if _, _, err := w.fromMoney(other, stock.SaleIn{Key: "k3", Lines: []stock.SaleLine{{ItemID: "rice", Item: "Rice", Quantity: 1}}}, ""); !errors.Is(err, stock.ErrSaleInvalid) {
		t.Fatalf("no amount: %v", err)
	}
	if w.tb.count("garri") != 4 {
		t.Fatalf("garri moved: %d", w.tb.count("garri"))
	}

	// The rest, with its amount: 1 garri for ₦40,000; nothing left.
	rest, _, err := w.fromMoney(e, stock.SaleIn{Key: "k4", AmountKobo: ptrInt(4000000), Lines: []stock.SaleLine{{ItemID: "garri", Item: "Garri", Quantity: 1}}}, "")
	if err != nil || rest.AmountKobo != 4000000 {
		t.Fatalf("rest: %+v %v", rest, err)
	}
	if left, counted, state := w.left(e); left != 0 || counted != 10000000 || state != "explained" {
		t.Fatalf("after the rest: left %d counted %d %s", left, counted, state)
	}
	if _, _, err := w.fromMoney(e, stock.SaleIn{Key: "k5", Lines: []stock.SaleLine{{ItemID: "rice", Item: "Rice", Quantity: 1, PriceKobo: 100}}}, ""); refusedCode(err) != "nothing_left" {
		t.Fatalf("nothing left: %v", err)
	}
	// Its sales are the day's; the money is not "unsold" nor free for a
	// waiting sale.
	var d stock.Day
	w.in(func(tx pgx.Tx) error {
		var err error
		d, err = stock.DayTx(ctx, tx, w.env.Tenant, now.In(storefront.Lagos))
		return err
	})
	if d.Count != 2 || d.ByHow[stock.Transfer] != 10000000 || d.Waiting != 0 {
		t.Fatalf("day: %+v", d)
	}
	waiting := w.sale(stock.SaleIn{PaidHow: stock.Transfer, SoldAt: now, Lines: []stock.SaleLine{{ItemID: "rice", Item: "Rice", Quantity: 1, PriceKobo: 10000000}}})
	if waiting.Status != "waiting" {
		t.Fatalf("a waiting sale took explained money: %+v", waiting)
	}

	// The database: a sale naming the money is refused (it is counted);
	// an explained sale is never changed but by being undone.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE stock_sales SET status = 'matched', entry_id = $2, matched_how = 'owner', matched_at = now() WHERE id = $1`,
		waiting.ID, e); err == nil {
		t.Fatal("a sale counted explained money twice")
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE stock_sales SET note = 'x' WHERE id = $1`, sale.ID); err == nil {
		t.Fatal("an explained sale was changed")
	}
	// Undone without its sale, or its sale without it: refused at commit.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO money_entry_reasons (id, tenant_id, entry_id, reason, amount_kobo, how, by, undoes)
		VALUES ($1, $2, $3, 'sale', 6000000, 'person', 'x', $4)`, uuid.New(), w.env.Tenant, e, part.ID); err == nil {
		t.Fatal("an explanation was undone with its sale left")
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE stock_sales SET undone_at = now(), undone_by = 'x' WHERE id = $1`, sale.ID); err == nil {
		t.Fatal("a sale was undone with its explanation left")
	}

	// Undo the part: its stock comes back, the money is left again.
	var undone matching.Explanation
	w.in(func(tx pgx.Tx) error {
		var err error
		undone, err = matching.UndoExplanationTx(ctx, tx, w.env.Tenant, part.ID, "user:ada", time.Now())
		return err
	})
	if undone.UndoneAt == nil || undone.Sale == nil || undone.Sale.UndoneAt == nil {
		t.Fatalf("undone: %+v %+v", undone, undone.Sale)
	}
	if w.tb.count("rice") != 7+2 { // 2 back; the waiting sale took 1
		t.Fatalf("rice after undo: %d", w.tb.count("rice"))
	}
	if left, counted, _ := w.left(e); left != 6000000 || counted != 4000000 {
		t.Fatalf("after undo: left %d counted %d", left, counted)
	}
	if sale, _ = w.s.GetSale(ctx, w.env.Tenant, part.Sale.ID); sale.UndoneAt == nil || sale.UndoneBy != "user:ada" {
		t.Fatalf("sale after undo: %+v", sale)
	}
	w.in(func(tx pgx.Tx) error {
		var err error
		d, err = stock.DayTx(ctx, tx, w.env.Tenant, now.In(storefront.Lagos))
		return err
	})
	if d.Count != 2 || d.ByHow[stock.Transfer] != 4000000+10000000 {
		t.Fatalf("day after undo: %+v", d)
	}
	var err2 error
	w.in(func(tx pgx.Tx) error {
		_, err2 = matching.UndoExplanationTx(ctx, tx, w.env.Tenant, part.ID, "user:ada", time.Now())
		return nil
	})
	if refusedCode(err2) != "undone" {
		t.Fatalf("undone twice: %v", err2)
	}
}

// A terminal's sale explained as owner's money is not given to a sale; a
// sale waiting for its money is offered beside money of its amount the
// same day, and taken by hand.
func TestOfferedAndTakenSale(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t, map[string]int64{"rice": 10})
	now := time.Now()
	if h := now.In(storefront.Lagos).Hour(); h == 23 || h == 0 {
		now = now.Add(-2 * time.Hour)
	}
	pos := w.money("pos_sale", "TRM-OWN", 450000, now)
	var err error
	w.in(func(tx pgx.Tx) error {
		_, err = matching.ExplainTx(ctx, tx, w.env.Tenant, pos, matching.Explain{Reason: matching.ReasonOwnerMoney}, "user:ada", time.Now())
		return err
	})
	if _, err := w.s.RecordSale(ctx, w.env.Tenant, stock.SaleIn{PaidHow: stock.POS, Entry: &pos, Actor: "user:owner", Key: uuid.NewString(),
		Lines: []stock.SaleLine{{ItemID: "rice", Item: "Rice", Quantity: 1, PriceKobo: 450000}}}, w.log()); !errors.Is(err, stock.ErrEntryTaken) {
		t.Fatalf("explained terminal money given to a sale: %v", err)
	}
	var unsold []stock.Unsold
	w.in(func(tx pgx.Tx) error {
		unsold, err = stock.UnsoldTx(ctx, tx, w.env.Tenant, now.Add(-time.Hour), now.Add(time.Hour))
		return err
	})
	if len(unsold) != 0 {
		t.Fatalf("explained terminal money listed unsold: %+v", unsold)
	}

	// A waiting sale sold 13 hours before its money (beyond the window
	// matching looks in), the same day.
	sold := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, storefront.Lagos)
	sold = sold.Add(30 * time.Minute)
	at := sold.Add(13 * time.Hour)
	waiting := w.sale(stock.SaleIn{PaidHow: stock.Transfer, SoldAt: sold, Lines: []stock.SaleLine{{ItemID: "rice", Item: "Rice", Quantity: 1, PriceKobo: 2500000}}})
	money := w.money("payment", "PSK-LATE", 2500000, at)
	if n, err := w.s.MatchSales(ctx, w.env.Tenant); err != nil || n != 0 {
		t.Fatalf("matched %d %v", n, err)
	}
	var offer *matching.SaleOffer
	w.in(func(tx pgx.Tx) error {
		offer, err = stock.OfferedSaleTx(ctx, tx, w.env.Tenant, money)
		return err
	})
	if offer == nil || offer.ID != waiting.ID || offer.Items != "1 Rice" || offer.AmountKobo != 2500000 {
		t.Fatalf("offer: %+v", offer)
	}
	var taken stock.CounterSale
	w.in(func(tx pgx.Tx) error {
		taken, err = stock.TakeWaitingSaleTx(ctx, tx, w.env.Tenant, money, waiting.ID)
		return err
	})
	if taken.Status != "matched" || taken.MatchedHow != "owner" || *taken.EntryID != money {
		t.Fatalf("taken: %+v", taken)
	}
	if left, counted, state := w.left(money); left != 0 || counted != 2500000 || state != "matched" {
		t.Fatalf("money: %d %d %s", left, counted, state)
	}
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.env.Tenant}, func(tx pgx.Tx) error {
		_, err := stock.TakeWaitingSaleTx(ctx, tx, w.env.Tenant, money, waiting.ID)
		if !errors.Is(err, stock.ErrSaleNotWaiting) {
			t.Errorf("taken twice: %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func ptrInt(v int64) *int64 { return &v }
