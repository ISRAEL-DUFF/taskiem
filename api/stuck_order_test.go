package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// An order paid after acceptance at a business that cannot take money
// online (no Paystack connected, no wallet receiving money): accepted, it
// is not left waiting on a way to pay that never comes. Its payment link
// is refused for good (its workflow ends, never tried again and again),
// the order says why for the business, and the business cancels it, the
// customer told. (Stuck orders, 16 December 2026.)
func TestOrderWithNoWayToPayIsNotStuck(t *testing.T) {
	w := newSellWorld(t)
	ctx := context.Background()
	w.orders.TakesMoney = storefront.TakesMoneyTx // as in production
	ref := w.submit(t, "after_accept")
	w.env.Drain(t)
	var run uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT run_id FROM storefront_orders WHERE reference = $1`, ref).Scan(&run); err != nil {
		t.Fatal(err)
	}
	w.ada.must(200, "POST", "/v1/approvals/"+run.String()+"/decide", map[string]any{"decision": "approved"})
	w.env.Drain(t)

	o := mustOrder(t, w.dispatchWorld, ref)
	if o.Status != "accepted" || o.PaymentURL != "" || !strings.Contains(o.Note, "could not be sent a way to pay") {
		t.Fatalf("accepted with no way to pay: %s %q %q", o.Status, o.PaymentURL, o.Note)
	}
	var state string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM runs WHERE id = $1`, run).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state == "needs_reconciliation" || state == "running" || state == "waiting" {
		t.Errorf("its workflow is left %s", state)
	}

	// The business cancels it; the customer is told; it is done with.
	w.ada.must(400, "POST", "/v1/storefront/orders/"+ref+"/cancel", map[string]any{"reason": strings.Repeat("x", 301)})
	got := w.ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/cancel", map[string]any{"reason": "Can't take payment online yet"})["order"].(map[string]any)
	if got["status"] != "cancelled" || got["stage"] != "cancelled" {
		t.Fatalf("cancelled: %v", got)
	}
	w.ada.must(409, "POST", "/v1/storefront/orders/"+ref+"/cancel", nil)
	var told int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM platform_messages WHERE tenant_id = $1 AND dedup_key LIKE $2 || '%'`, w.biz, "cancelled:"+ref).Scan(&told); err != nil {
		t.Fatal(err)
	}
	if told != 1 {
		t.Errorf("the customer told %d times", told)
	}
	// One still to accept is declined, not cancelled.
	ref2 := w.submit(t, "after_accept")
	w.env.Drain(t)
	if e := w.ada.must(409, "POST", "/v1/storefront/orders/"+ref2+"/cancel", nil); !strings.Contains(e["error"].(string), "decline it") {
		t.Errorf("one to accept: %v", e)
	}
}

// A business with two order forms (a Food front makes its own): an
// order's status page reads how its own form takes payment, so an order
// of the form that takes transfers offers Pay by bank transfer, never
// "preparing your payment" for a card page that never comes.
func TestOrderPaymentReadsItsOwnForm(t *testing.T) {
	w := newSellWorld(t)
	ctx := context.Background()
	// A second order form, of a front: by card (its connection empty).
	w.ada.must(201, "POST", "/v1/storefront/fronts/"+w.homeFront(t)+"/actions", map[string]any{"kind": "order", "label": "Food",
		"sells": map[string]any{"item": "ear", "packages": threePacks}})
	// The built-in form takes transfers into the business's wallet.
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, err := storefront.SaveAction(ctx, tx, w.biz, storefront.Action{Kind: "order", Enabled: true, Payment: "after_accept",
			Options: storefront.ActionOptions{Delivery: true, Connection: "iswallet/taskiem", Zones: []storefront.Zone{{Name: "Lekki", FeeKobo: 150000}}}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	ref := w.submit(t, "after_accept")
	var hash []byte
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status_hash FROM storefront_orders WHERE reference = $1`, ref).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	rows, err := w.env.DB.Admin.Query(ctx, `SELECT card FROM taskiem_public_order_payment($1, $2)`, ref, hash)
	if err != nil {
		t.Fatal(err)
	}
	cards, err := pgx.CollectRows(rows, pgx.RowTo[bool])
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || cards[0] {
		t.Errorf("the order's own form, by transfer: %v", cards)
	}
}

// Pay on delivery (offered beside paying online) with no Taskiem wallet
// receiving money: saved, and the business told the rider can take cash
// only (no account number at the door); with the wallet set up, nothing
// to say.
func TestPayOnDeliveryCashOnlyWarned(t *testing.T) {
	w := newSellWorld(t)
	ctx := context.Background()
	paystackConnected(t, w.world, w.ada)
	body := map[string]any{"enabled": true, "payment": "after_accept", "options": map[string]any{
		"delivery": true, "pay_on_delivery": true, "zones": []map[string]any{{"name": "Lekki", "fee_kobo": 150000}}}}
	if a := w.ada.must(200, "PUT", "/v1/storefront/actions/order", body); !strings.Contains(fmt.Sprint(a["warning"]), "cash only") {
		t.Errorf("no wallet, said: %v", a["warning"])
	}
	var conn uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM connections WHERE tenant_id = $1 AND connector = 'paystack'`, w.biz).Scan(&conn); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO receive_money (tenant_id, connection_id, mode, wallet_id, owner_type, account_reference, account_number, bank_name, account_name, created_by)
		VALUES ($1, $2, 'test', 'wal_1', 'client_end_business', 'ref_1', '9900112233', 'Wema Bank', 'ADA STORES', 'user:ada')`, w.biz, conn); err != nil {
		t.Fatal(err)
	}
	if a := w.ada.must(200, "PUT", "/v1/storefront/actions/order", body); a["warning"] != nil {
		t.Errorf("wallet set up, still said: %v", a["warning"])
	}
	// Not paid at the door: nothing said.
	delete(body["options"].(map[string]any), "pay_on_delivery")
	if _, err := w.env.DB.Admin.Exec(ctx, `DELETE FROM receive_money WHERE tenant_id = $1`, w.biz); err != nil {
		t.Fatal(err)
	}
	if a := w.ada.must(200, "PUT", "/v1/storefront/actions/order", body); a["warning"] != nil {
		t.Errorf("not paid at the door: %v", a["warning"])
	}
}
