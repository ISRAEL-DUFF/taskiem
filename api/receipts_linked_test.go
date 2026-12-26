package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	billsconn "github.com/israel-duff/taskiem/connectors/bills"
	"github.com/israel-duff/taskiem/connectors/paystack"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/sender"
)

// A linked supplier's bill (docs/spec/invoices-and-money-log.md §6.7): a
// payment the supplier counts, by any path, puts a receipt card into the
// chat on both sides, each with its line ("Ada's Kitchen paid ₦300" for
// the seller, "You paid ₦300" for the buyer), and the
// seller's own Taskiem chat gets its line; undone, both sides are told it
// was voided. Pay from wallet: the owner pays at once with the PIN
// (wallet_now); staff who may manage invoices but not pay money send it
// for approval (wallet_approval), naming who approves.
func TestReceiptsInALinkedChatAndPayNow(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = &linkRails{}
	w.srv.BillPayNowWait = time.Millisecond
	payments := &links.Payments{Pool: w.env.DB.App}
	for _, c := range []*connector.Connector{billsconn.New(payments), paystack.New(paystack.Options{})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) {
		return []map[string]any{{"name": "Wema Bank Plc", "code": "035"}}, nil
	}
	seller, buyer, sellerID, buyerID := linkedPair(t, w)
	invoice := func(amount int64) map[string]any {
		x := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Ada's Kitchen", "key": "link:" + buyerID},
			"amount_kobo": amount, "allow_part_payments": true}, "Idempotency-Key", uuid.NewString())
		seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", uuid.NewString())
		if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
			t.Fatal(err)
		}
		return x
	}
	x := invoice(140000)

	// The supplier counts cash for part of it.
	var part uuid.UUID
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{uuid.MustParse(sellerID)}, func(tx pgx.Tx) error {
		k, err := w.srv.Invoices.CountPayment(ctx, tx, uuid.MustParse(sellerID), x["id"].(string), invoicing.PaymentIn{AmountKobo: 30000, PaymentID: "cash-1", How: "manual", By: "user:d"})
		part = k.PaymentID
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if n, err := w.srv.TellReceipts(ctx); err != nil || n != 1 {
		t.Fatalf("told %d: %v", n, err)
	}
	type side struct {
		mine         bool
		event, note  string
		number, left string
	}
	cards := func(tenant string) []side {
		rows, err := w.env.DB.Admin.Query(ctx, `SELECT mine, card->>'event', card->>'note', card->'receipt'->>'number', card->'receipt'->>'left_kobo' FROM link_messages
			WHERE tenant_id = $1 AND card->>'doc' = 'receipt' ORDER BY created_at`, tenant)
		if err != nil {
			t.Fatal(err)
		}
		out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (side, error) {
			var s side
			return s, r.Scan(&s.mine, &s.event, &s.note, &s.number, &s.left)
		})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	sc, bc := cards(sellerID), cards(buyerID)
	if len(sc) != 1 || !sc[0].mine || sc[0].event != "issued" || sc[0].note != "Ada's Kitchen paid ₦300" || !strings.HasPrefix(sc[0].number, "RCT-") || sc[0].left != "110000" {
		t.Fatalf("the seller's card: %+v", sc)
	}
	if len(bc) != 1 || bc[0].mine || bc[0].note != "You paid ₦300" || bc[0].number != sc[0].number {
		t.Fatalf("the buyer's card: %+v", bc)
	}
	if n, err := w.srv.TellReceipts(ctx); err != nil || n != 0 || len(cards(sellerID)) != 1 {
		t.Fatalf("told again: %d %v", n, err)
	}
	var lines int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM chat_history WHERE tenant_id = $1 AND kind = 'customer_receipt'`, sellerID).Scan(&lines); err != nil || lines != 1 {
		t.Fatalf("the seller's Taskiem chat: %d %v", lines, err)
	}
	// Undone: both sides told it is voided.
	seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/payments/"+part.String()+"/undo", nil)
	if _, err := w.srv.TellReceipts(ctx); err != nil {
		t.Fatal(err)
	}
	if sc, bc = cards(sellerID), cards(buyerID); len(sc) != 2 || sc[1].event != "voided" || len(bc) != 2 || bc[1].event != "voided" {
		t.Fatalf("voided: %+v %+v", sc, bc)
	}

	// Pay from wallet: the owner at once with the PIN; staff for approval.
	buyer.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "paystack@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"secret_key": "sk_test_good"}})
	buyer.must(200, "PUT", "/v1/bills/pay/setup", map[string]any{"rail_connection": "main"})
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET name = 'Tunde Bello' WHERE id = $1`, userID(t, buyer)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `SELECT taskiem_wa_pin_set($1, $2)`, userID(t, buyer), pinHash(fpPin)); err != nil {
		t.Fatal(err)
	}
	op := addMember(t, w.world, buyer, "op", "operator")
	bill := buyer.must(200, "GET", "/v1/bills/"+x["number"].(string), nil)
	if ways := bill["ways_to_pay"].([]any); !hasAny(ways, "wallet_now") || hasAny(ways, "wallet_approval") {
		t.Fatalf("the owner's ways: %v", ways)
	}
	if ways := op.must(200, "GET", "/v1/bills/"+x["number"].(string), nil)["ways_to_pay"].([]any); !hasAny(ways, "wallet_approval") || hasAny(ways, "wallet_now") {
		t.Fatalf("staff's ways: %v", ways)
	}
	path := "/v1/bills/" + bill["id"].(string) + "/pay-now"
	buyer.must(400, "POST", path, map[string]any{"pin": fpPin}) // no Idempotency-Key
	if e := buyer.must(403, "POST", path, map[string]any{"pin": "000000"[:len(fpPin)]}, "Idempotency-Key", "pn-0"); e["code"] != "pin_wrong" {
		t.Fatalf("a wrong PIN: %v", e)
	}
	// An account number open for the bill is closed once paying from the
	// wallet has paid it, never before.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO customer_invoice_accounts (id, tenant_id, invoice_id, seq, kind, connector, connection, payment_id, amount_kobo, status, account_number, bank_name, expires_at)
		VALUES ($1, $2, $3, 1, 'transfer', 'paystack', 'main', 'tsk_open', 140000, 'open', '9900112233', 'Wema Bank', now() + interval '30 minutes')`,
		uuid.New(), sellerID, x["id"]); err != nil {
		t.Fatal(err)
	}
	out := buyer.must(202, "POST", path, map[string]any{"pin": fpPin}, "Idempotency-Key", "pn-1")
	if out["state"] != "paying" || out["run_id"] == nil || out["payment"].(map[string]any)["amount_kobo"] != float64(140000) {
		t.Fatalf("paid now: %v", out)
	}
	closedBy := func() string {
		t.Helper()
		var by string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT COALESCE(closed_by, '') FROM customer_invoice_accounts WHERE invoice_id = $1`, x["id"]).Scan(&by); err != nil {
			t.Fatal(err)
		}
		return by
	}
	if by := closedBy(); by != "" {
		t.Fatalf("the open number closed while the payment is under way: %q", by)
	}
	// The bank confirms the payout: the tick closes it, as paid (by bank).
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE bill_payments SET status = 'paid', sent_at = now(), finished_at = now() WHERE id = $1`, out["payment"].(map[string]any)["id"]); err != nil {
		t.Fatal(err)
	}
	if _, err := w.srv.BillPaymentsTick(ctx); err != nil {
		t.Fatal(err)
	}
	if by := closedBy(); by != "paid" {
		t.Fatalf("the open number once paid: %q", by)
	}
	if tr := buyer.must(200, "GET", "/v1/bills/"+bill["id"].(string)+"/transfer", nil)["transfer"].(map[string]any); tr["state"] != "closed" || tr["closed_by"] != "paid" {
		t.Fatalf("the bill's number: %v", tr)
	}
	if again := buyer.must(200, "POST", path, map[string]any{"pin": fpPin}, "Idempotency-Key", "pn-1"); again["payment"].(map[string]any)["id"] != out["payment"].(map[string]any)["id"] {
		t.Fatalf("again: %v", again)
	}
	y := invoice(50000)
	ybill := op.must(200, "GET", "/v1/bills/"+y["number"].(string), nil)
	sent := op.must(202, "POST", "/v1/bills/"+ybill["id"].(string)+"/pay-now", nil, "Idempotency-Key", "pn-2")
	if sent["state"] != "approval" || !hasAny(sent["approvers"].([]any), "Tunde") {
		t.Fatalf("sent for approval: %v", sent)
	}
	w.srv.WaitBackground()
}

func hasAny(list []any, v any) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
