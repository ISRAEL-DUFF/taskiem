package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/sender"
)

// They've already agreed (the app's New order): paid in cash, or paying by
// transfer into the business's own account, matched when it comes.

// agreed confirms the ready order paid as pay says.
func (w *newOrderWorld) agreed(t *testing.T, pay string) map[string]any {
	t.Helper()
	d := w.change(t, w.ready(t), map[string]any{"op": "details", "pay": pay})
	return w.cashier.must(200, "POST", "/v1/order-drafts/"+d["id"].(string)+"/confirm", map[string]any{"version": d["version"]})["order"].(map[string]any)
}

// Paid in cash: the order is confirmed and paid, the cash is in the money
// log as cash in (counted to the order), the customer is told; Undo takes
// the payment off and reverses the cash, once.
func TestNewOrderAgreedCash(t *testing.T) {
	ctx := context.Background()
	w := newOrderSetup(t, false)
	before := len(w.graph.Sent(newOrderCustomer))
	got := w.agreed(t, "cash")
	ref, _ := got["reference"].(string)
	if got["status"] != "confirmed" || got["pay"] != "cash" || got["order_status"] != "paid" || got["cash_payment_id"] == nil {
		t.Fatalf("confirmed: %s", toJSON(got))
	}
	if told := w.graph.Sent(newOrderCustomer)[before:]; len(told) != 1 || !strings.Contains(told[0].Text, "Paid in cash, thank you.") {
		t.Fatalf("told: %+v", told)
	}
	var kind, channel, status string
	var amount int64
	var counted int64
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT kind, channel, status, amount_kobo, taskiem_money_entry_counted(id) FROM money_entries WHERE reference = $1`, "order-cash:"+ref).
		Scan(&kind, &channel, &status, &amount, &counted); err != nil {
		t.Fatal(err)
	}
	// Two Chapman and the ₦2,500 delivery.
	if kind != "cash" || channel != "cash" || status != "settled" || amount != 550000 || counted != 550000 {
		t.Fatalf("the money log: %s %s %s %d %d", kind, channel, status, amount, counted)
	}
	var paidAt any
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT paid_at FROM storefront_orders WHERE reference = $1`, ref).Scan(&paidAt); err != nil || paidAt == nil {
		t.Fatalf("not paid: %v", err)
	}

	w.viewer.must(403, "POST", "/v1/order-drafts/"+got["id"].(string)+"/cash/undo", nil)
	undone := w.cashier.must(200, "POST", "/v1/order-drafts/"+got["id"].(string)+"/cash/undo", nil)
	if undone["pay"] != "later" || undone["cash_payment_id"] != nil || undone["order_status"] != "accepted" {
		t.Fatalf("undone: %s", toJSON(undone))
	}
	var reversed int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM money_entries WHERE reference = $1 AND status = 'reversed'`, "order-cash:"+ref).Scan(&reversed); err != nil || reversed != 1 {
		t.Fatalf("the cash not reversed: %d %v", reversed, err)
	}
	if e := w.cashier.must(409, "POST", "/v1/order-drafts/"+got["id"].(string)+"/cash/undo", nil); !strings.Contains(e["error"].(string), "not recorded as paid in cash") {
		t.Fatalf("again: %v", e)
	}
	// Any other way of paying has nothing to undo.
	other := w.agreed(t, "later")
	w.cashier.must(409, "POST", "/v1/order-drafts/"+other["id"].(string)+"/cash/undo", nil)
}

// Paying by transfer: confirmed, waiting for its money (nothing to pay on
// a page); a transfer of its amount that comes in is matched to it in To
// match, as any order taken without online payment is, and pays it.
func TestNewOrderAgreedBankTransfer(t *testing.T) {
	ctx := context.Background()
	w := newOrderSetup(t, false)
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", MoneyLog: log,
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.Orders.MoneyLog = log
	before := len(w.graph.Sent(newOrderCustomer))
	got := w.agreed(t, "bank_transfer")
	ref, _ := got["reference"].(string)
	if got["status"] != "confirmed" || got["pay"] != "bank_transfer" || got["order_status"] != "accepted" || got["cash_payment_id"] != nil {
		t.Fatalf("confirmed: %s", toJSON(got))
	}
	if told := w.graph.Sent(newOrderCustomer)[before:]; len(told) != 1 || !strings.Contains(told[0].Text, "You pay by bank transfer, as agreed with us.") {
		t.Fatalf("told: %+v", told)
	}
	// Offered in To match before any money comes.
	open := w.alpha.must(200, "GET", "/v1/money/unmatched", nil)["orders"].([]any)
	if len(open) != 1 || open[0].(map[string]any)["number"] != ref {
		t.Fatalf("not waiting in To match: %v", open)
	}

	tenant := tenantIDNamed(t, w.world, "Mama Put Kitchen")
	if _, err := log.RecordEvent(ctx, tenant, "prod", "paystack", "main", "virtual_account.credited",
		map[string]any{"credit_id": "C-9", "reference": "TRANSFER", "amount_kobo": int64(550000), "payer_name": "SOMEONE ELSE"}); err != nil {
		t.Fatal(err)
	}
	m := &matching.Matcher{Invoices: w.srv.Invoices, Orders: w.srv.Orders, PII: w.env.Vault}
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	list := w.alpha.must(200, "GET", "/v1/money/suggestions", nil)["suggestions"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["number"] != ref {
		t.Fatalf("suggestions: %v", list)
	}
	paid := w.alpha.must(200, "POST", "/v1/money/suggestions/"+list[0].(map[string]any)["id"].(string)+"/confirm", nil)
	if paid["target"] != "order:"+ref || paid["paid_at"] == nil {
		t.Fatalf("matched: %v", paid)
	}
	if d := w.draft(t, got["id"].(string)); d["order_status"] != "paid" || d["pay"] != "bank_transfer" {
		t.Fatalf("after: %s", toJSON(d))
	}
}

// Only ways the business can use: a pay link needs a page to pay on; a
// way to pay the order does not know is refused.
func TestNewOrderAgreedChoicesChecked(t *testing.T) {
	w := newOrderSetup(t, false)
	d := w.change(t, w.ready(t), map[string]any{"op": "details", "pay": "transfer"})
	if e := w.cashier.must(409, "POST", "/v1/order-drafts/"+d["id"].(string)+"/confirm", map[string]any{"version": d["version"]}); !strings.Contains(e["error"].(string), "cannot take this payment by transfer") {
		t.Fatalf("a pay link with no page: %v", e)
	}
	d = w.draft(t, d["id"].(string))
	w.cashier.must(400, "PUT", "/v1/order-drafts/"+d["id"].(string), map[string]any{"version": d["version"], "op": "details", "pay": "barter"})
}
