package api_test

import (
	"context"
	"net/url"
	"strings"
	"testing"

	sfconn "github.com/israel-duff/taskiem/connectors/storefront"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/templates"
)

// TestNewOrderCashUndoneInChat: an order confirmed paid in cash (New
// order) is undone by "undo cash <ref>" in chat too: not paid, the cash
// out of the money log, and no longer shown as paid in cash.
func TestNewOrderCashUndoneInChat(t *testing.T) {
	w := newOrderSetup(t, false)
	got := w.agreed(t, "cash")
	ref := got["reference"].(string)
	msgs := w.alpha.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": "undo cash " + strings.ToLower(ref)})
	if !strings.Contains(toJSON(msgs), "Undone: "+ref+" is not paid") {
		t.Fatalf("undo cash: %s", toJSON(msgs))
	}
	w.cashIsGone(t, ref)
	if d := w.draft(t, got["id"].(string)); d["cash_payment_id"] != nil || d["pay"] != "later" {
		t.Fatalf("the chat's order still says cash: %s", toJSON(d))
	}
}

// TestUndoTheMatchTakesTheCash: Undo the match on an order paid in cash
// takes the cash out of the money log: it is not left as money waiting to
// be matched to another order.
func TestUndoTheMatchTakesTheCash(t *testing.T) {
	w := newOrderSetup(t, false)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		MoneyLog: &moneylog.Log{Pool: w.env.DB.App}}
	got := w.agreed(t, "cash")
	w.alpha.must(200, "POST", "/v1/money/order-payments/"+got["cash_payment_id"].(string)+"/undo", nil)
	w.cashIsGone(t, got["reference"].(string))
	if d := w.draft(t, got["id"].(string)); d["cash_payment_id"] != nil || d["pay"] != "later" {
		t.Fatalf("the chat's order still says cash: %s", toJSON(d))
	}
}

func (w *newOrderWorld) cashIsGone(t *testing.T, ref string) {
	t.Helper()
	var unpaid bool
	var status string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT o.paid_at IS NULL, e.status FROM storefront_orders o, money_entries e
		WHERE o.reference = $1 AND e.reference = 'order-cash:' || $1
		ORDER BY e.corrects IS NULL LIMIT 1`, ref).Scan(&unpaid, &status); err != nil || !unpaid || status != "reversed" {
		t.Fatalf("unpaid %v, the cash %s: %v", unpaid, status, err)
	}
}

// TestDeliveryOutsideTheAreasAsksTheFee: an address in none of the
// business's delivery areas is not sent to the customer as free: the fee
// is asked first, and 0, said by staff, is free. An address in an area
// takes its fee.
func TestDeliveryOutsideTheAreasAsksTheFee(t *testing.T) {
	w := newOrderSetup(t, false)
	if err := w.env.Registry.Register(sfconn.New(w.srv.Orders)); err != nil {
		t.Fatal(err)
	}
	tpl, _ := templates.Default().Get("storefront-order")
	def, err := tpl.Instantiate(map[string]any{}, "Orders")
	if err != nil {
		t.Fatal(err)
	}
	publishFlow(t, w.alpha, string(def))
	w.alpha.must(200, "PUT", "/v1/storefront/actions/order", map[string]any{"enabled": true, "payment": "none", "pickup_address": "14 Allen Avenue, Ikeja",
		"options": map[string]any{"pickup": true, "delivery": true, "zones": []any{map[string]any{"name": "Lekki", "fee_kobo": 300000}}}})
	d := w.cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil)
	d = w.change(t, d, map[string]any{"op": "add", "item_id": w.chapman, "quantity": 2})
	d = w.change(t, d, map[string]any{"op": "details", "fulfilment": "delivery", "address": "Shop 14, Bodija market, Ibadan"})
	if d["fee_ask"] != true || d["ready"] == true || !strings.Contains(d["waits"].(string), "none of your delivery areas") {
		t.Fatalf("outside the areas: %s", toJSON(d))
	}
	id := d["id"].(string)
	w.cashier.must(400, "POST", "/v1/order-drafts/"+id+"/confirm", map[string]any{"version": d["version"]})
	d = w.change(t, d, map[string]any{"op": "details", "delivery_kobo": 0})
	if d["fee_ask"] != nil || d["ready"] != true {
		t.Fatalf("free, said by staff: %s", toJSON(d))
	}
	d = w.change(t, d, map[string]any{"op": "details", "address": "12 Admiralty Way, Lekki Phase 1", "zone": ""})
	w.cashier.must(200, "POST", "/v1/order-drafts/"+id+"/drop", map[string]any{"version": d["version"]})

	d = w.cashier.must(201, "POST", "/v1/customer-chats/"+w.chat+"/orders", nil)
	d = w.change(t, d, map[string]any{"op": "add", "item_id": w.chapman, "quantity": 2})
	d = w.change(t, d, map[string]any{"op": "details", "fulfilment": "delivery", "address": "12 Admiralty Way, Lekki Phase 1"})
	if d["delivery_kobo"] != float64(300000) || d["ready"] != true {
		t.Fatalf("in an area: %s", toJSON(d))
	}
}

// TestSearchMessagesByLocalNumber: the search of customers' chats finds a
// number typed as it is written at home.
func TestSearchMessagesByLocalNumber(t *testing.T) {
	w := newOrderSetup(t, false)
	local := "0" + strings.TrimPrefix(newOrderCustomer, "+234")
	if got := w.cashier.must(200, "GET", "/v1/customer-chats/search?q="+url.QueryEscape(local), nil); !strings.Contains(toJSON(got), w.chat) {
		t.Fatalf("by %s: %s", local, toJSON(got))
	}
}

// TestOwnerHearsWhenNobodyWould: Only what needs me keeps new orders from
// the owner while someone else hears of them; when nobody else would, the
// owner is sent the request.
func TestOwnerHearsWhenNobodyWould(t *testing.T) {
	w, ada, adaWA := finishWorld(t, false)
	cashier := memberOf(t, w, ada, "cashier@ada.test", "cashier")
	ada.must(200, "PUT", "/v1/order-notices", map[string]any{"mode": "needs"})
	asked := func(ref string) bool {
		t.Helper()
		w.env.Drain(t)
		w.tick(t)
		m := w.graph.Last(t, adaWA)
		return len(m.Buttons) > 0 && strings.Contains(m.Text, ref)
	}
	if ref := w.submitWith(t, pickupOrder); asked(ref) {
		t.Fatal("asked, though the cashier hears of it")
	}
	cashier.must(200, "PUT", "/v1/order-notices", map[string]any{"mode": "needs"})
	if ref := w.submitWith(t, pickupOrder); !asked(ref) {
		t.Fatalf("nobody was told: %+v", w.graph.Last(t, adaWA))
	}
}

// TestCancelPaidOrderInChatSaysTheRefund: cancelling an order that was
// paid says its money is due back, and how to send it.
func TestCancelPaidOrderInChatSaysTheRefund(t *testing.T) {
	w, ada, adaWA := finishWorld(t, false)
	ref := w.submitWith(t, pickupOrder)
	w.acceptOne(t, ada, ref)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE storefront_orders SET status = 'paid', paid_at = now(), paid_kobo = 500000 WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	w.whatsapp(t, adaWA, "cancel order "+ref)
	w.whatsapp(t, adaWA, "yes")
	if got := w.graph.Last(t, adaWA).Text; !strings.Contains(got, "₦5,000 is due back") || !strings.Contains(got, "*refund "+ref+"*") {
		t.Fatalf("cancelled: %s", got)
	}
}

// TestCancelTicketInChat: a paid ticket is cancelled in chat, or by asking
// to refund it, and its money is then due back.
func TestCancelTicketInChat(t *testing.T) {
	w, _, adaWA := finishWorld(t, false)
	for _, say := range []string{"cancel order ", "refund "} {
		ref := w.submitWith(t, pickupOrder)
		if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE storefront_orders SET kind = 'tickets', status = 'received', paid_at = now(), paid_kobo = 500000 WHERE reference = $1`, ref); err != nil {
			t.Fatal(err)
		}
		w.whatsapp(t, adaWA, say+ref)
		if got := w.graph.Last(t, adaWA).Text; !strings.Contains(got, "Cancel order "+ref) {
			t.Fatalf("%s: %s", say, got)
		}
		w.whatsapp(t, adaWA, "yes")
		if got := w.graph.Last(t, adaWA).Text; !strings.Contains(got, "₦5,000 is due back") {
			t.Fatalf("%s, yes: %s", say, got)
		}
	}
}

// TestOrderWithNoRequestIsNotStuck: an order whose workflow broke before
// its request was answered is accepted or declined from the Orders tab
// all the same, and its customer is told.
func TestOrderWithNoRequestIsNotStuck(t *testing.T) {
	w, ada, _ := finishWorld(t, false)
	ctx := context.Background()
	broken := func() string {
		t.Helper()
		ref := w.submitWith(t, pickupOrder)
		w.env.Drain(t)
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE approvals SET status = 'cancelled' WHERE run_id = (SELECT run_id FROM storefront_orders WHERE reference = $1)`, ref); err != nil {
			t.Fatal(err)
		}
		return ref
	}
	told := func(ref, say string) {
		t.Helper()
		var n int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM platform_messages WHERE tenant_id = $1 AND dedup_key LIKE $2 || '%'`, w.biz, "decided:"+say+":"+ref).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: the customer of %s told %d times: %v", say, ref, n, err)
		}
	}
	yes, no := broken(), broken()
	if why := doBatch(ada, "accept", yes); !strings.Contains(why, "Try again in a minute") {
		t.Fatalf("while its workflow still runs: %q", why)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE runs SET status = 'failed', ended_at = now() WHERE id IN (SELECT run_id FROM storefront_orders WHERE reference = ANY ($1))`, []string{yes, no}); err != nil {
		t.Fatal(err)
	}
	if why := doBatch(ada, "accept", yes); why != "" {
		t.Fatalf("accept: %s", why)
	}
	if why := doBatch(ada, "decline", no); why != "" {
		t.Fatalf("decline: %s", why)
	}
	for ref, want := range map[string]string{yes: "accepted", no: "declined"} {
		if o := ada.must(200, "GET", "/v1/storefront/orders/"+ref, nil)["order"].(map[string]any); o["status"] != want {
			t.Fatalf("%s: %v, want %s", ref, o["status"], want)
		}
	}
	told(yes, "accept")
	told(no, "decline")
}

// TestCancelOrderWaitingOnNewPrices: an order waiting for its customer to
// agree to new prices is cancelled when the business cancels it.
func TestCancelOrderWaitingOnNewPrices(t *testing.T) {
	w, ada, _ := finishWorld(t, false)
	ref := w.submitWith(t, pickupOrder)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE storefront_orders SET status = 'price_changed' WHERE reference = $1`, ref); err != nil {
		t.Fatal(err)
	}
	if o := ada.must(200, "POST", "/v1/storefront/orders/"+ref+"/cancel", nil)["order"].(map[string]any); o["status"] != "cancelled" {
		t.Fatalf("cancelled: %v", o["status"])
	}
}

// TestReadyInChatSaysWhatIsNext: a delivery marked ready in chat is told
// how it goes out, not to reply "delivered" (refused till it is out); one
// someone else is on is left as it is, and says who.
func TestReadyInChatSaysWhatIsNext(t *testing.T) {
	w, ada, adaWA := finishWorld(t, false)
	ref := w.submitWith(t, func(s *storefront.Submission) { s.Payment, s.Fulfilment = "none", "delivery" })
	w.acceptOne(t, ada, ref)
	cashier := memberOf(t, w, ada, "cashier@ada.test", "cashier")
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE users SET name = 'Tunde Bello' WHERE email = 'cashier@ada.test'`); err != nil {
		t.Fatal(err)
	}
	if why := doBatch(cashier, "take", ref); why != "" {
		t.Fatal(why)
	}
	for _, step := range []string{" ready", " on the way"} {
		w.whatsapp(t, adaWA, "order "+ref+step)
		w.whatsapp(t, adaWA, "yes")
		if got := w.graph.Last(t, adaWA).Text; !strings.Contains(got, "Tunde is on order "+ref) {
			t.Fatalf("%s while someone else is on it: %s", step, got)
		}
	}
	if why := doBatch(cashier, "let_go", ref); why != "" {
		t.Fatal(why)
	}
	w.whatsapp(t, adaWA, "order "+ref+" ready")
	w.whatsapp(t, adaWA, "yes")
	if got := w.graph.Last(t, adaWA).Text; !strings.Contains(got, "is marked ready") || !strings.Contains(got, "on the way*") || strings.Contains(got, "delivered") {
		t.Fatalf("ready: %s", got)
	}
}
