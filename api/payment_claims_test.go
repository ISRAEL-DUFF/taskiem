package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/sender"
)

// claimCardStatus is where a claim's card stands on one side.
func claimCardStatus(t *testing.T, w *waWorld, tenant, claim string) string {
	t.Helper()
	var st *string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT card->'claim'->>'status' FROM link_messages WHERE tenant_id = $1 AND pair_id = $2`,
		tenant, claim).Scan(&st); err != nil {
		t.Fatalf("the claim's card: %v", err)
	}
	if st == nil {
		return ""
	}
	return *st
}

func claimRows(t *testing.T, w *waWorld, q string, args ...any) int {
	t.Helper()
	var n int
	if err := w.env.DB.Admin.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// A linked buyer says it paid outside Taskiem (§6.2, §6.3): the seller
// keeps a claim, with its card in both chats; confirming counts it through
// the money log and matching (part paid, a receipt, the buyer's bill
// mirrored, both cards Counted, the seller's diary line), once however
// often it is confirmed; money already waiting is used rather than a
// second entry; the seller's figure wins; "I didn't get it" counts
// nothing and tells the buyer in the chat, and it may still be confirmed
// after; a member without invoice.manage cannot, and another business
// sees none of it.
func TestPaymentClaimsLinked(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = &linkRails{}
	seller, buyer, sellerID, buyerID := linkedPair(t, w)
	invoice := func(key string, kobo int) string {
		x := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Ada's Kitchen", "key": "link:" + buyerID},
			"amount_kobo": kobo}, "Idempotency-Key", key)
		seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", key+"-s")
		if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
			t.Fatal(err)
		}
		w.srv.WaitBackground()
		return x["number"].(string)
	}
	num := invoice("pc-1", 2500000)
	claimOf := func(num string) map[string]any {
		t.Helper()
		list := seller.must(200, "GET", "/v1/invoices/"+num+"/claims", nil)["claims"].([]any)
		return list[len(list)-1].(map[string]any)
	}

	// Paid, they say: a claim, open, its card on both sides.
	buyer.must(200, "POST", "/v1/bills/"+num+"/declare", map[string]any{"amount_kobo": 800000, "how": "transfer", "note": "GTBank"})
	w.srv.WaitBackground()
	c := claimOf(num)
	id := c["id"].(string)
	if c["status"] != "open" || c["amount_kobo"] != float64(800000) || c["from"] != "Ada's Kitchen" || c["source"] != "link" || c["waiting"] != nil {
		t.Fatalf("the claim: %v", c)
	}
	if claimCardStatus(t, w, sellerID, id) != "open" || claimCardStatus(t, w, buyerID, id) != "open" {
		t.Fatal("the cards are not open")
	}
	if inv := seller.must(200, "GET", "/v1/invoices/"+num, nil)["invoice"].(map[string]any); inv["paid_kobo"] != float64(0) {
		t.Fatalf("a claim counted before it was confirmed: %v", inv["paid_kobo"])
	}

	// A member without invoice.manage cannot confirm or decline; another
	// business sees nothing.
	viewer := addMember(t, w.world, seller, "viv", "viewer")
	viewer.must(403, "POST", "/v1/invoices/"+num+"/claims/"+id+"/confirm", map[string]any{"amount_kobo": 800000})
	viewer.must(403, "POST", "/v1/invoices/"+num+"/claims/"+id+"/decline", map[string]any{})
	stranger := w.tenant(t, "Other Stores", "o@bills.test")
	stranger.must(404, "GET", "/v1/invoices/"+num+"/claims/"+id, nil)
	stranger.must(404, "POST", "/v1/invoices/"+num+"/claims/"+id+"/confirm", map[string]any{"amount_kobo": 800000})
	if n := claimRows(t, w, `SELECT count(*) FROM payment_claims WHERE tenant_id = $1`, buyerID); n != 0 {
		t.Fatalf("the buyer keeps %d claims of its own", n)
	}

	// Confirmed by a shift manager: counted once, as new money.
	staff := addMember(t, w.world, seller, "sam", "shift_manager")
	got := staff.must(200, "POST", "/v1/invoices/"+num+"/claims/"+id+"/confirm", map[string]any{"amount_kobo": 800000, "how": "transfer", "paid_on": "2026-12-14"})
	if got["status"] != "confirmed" || got["counted_kobo"] != float64(800000) || got["left_kobo"] != float64(1700000) || got["entry_id"] == nil {
		t.Fatalf("confirmed: %v", got)
	}
	again := seller.must(200, "POST", "/v1/invoices/"+num+"/claims/"+id+"/confirm", map[string]any{"amount_kobo": 800000})
	if again["entry_id"] != got["entry_id"] {
		t.Fatalf("confirmed twice: %v", again)
	}
	inv := seller.must(200, "GET", "/v1/invoices/"+num, nil)["invoice"].(map[string]any)
	if inv["paid_kobo"] != float64(800000) || inv["status"] != "part_paid" || inv["payments"].([]any)[0].(map[string]any)["receipt_number"] == nil || len(inv["payments"].([]any)) != 1 {
		t.Fatalf("the invoice: %v %v %v", inv["paid_kobo"], inv["status"], inv["payments"])
	}
	pay := inv["payments"].([]any)[0].(map[string]any)
	if pay["claimed"] != true || pay["method"] != "transfer" || pay["by_name"] == "" || strings.Contains(pay["by_name"].(string), "-") || pay["payer"] != "A•••" {
		t.Fatalf("the payment as read: %v", pay)
	}
	if n := claimRows(t, w, `SELECT count(*) FROM customer_receipts WHERE tenant_id = $1`, sellerID); n != 1 {
		t.Fatalf("receipts: %d", n)
	}
	if n := claimRows(t, w, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND reference = $2`, sellerID, "claim:"+id); n != 1 {
		t.Fatalf("money entries: %d", n)
	}
	if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
		t.Fatal(err)
	}
	if b := buyer.must(200, "GET", "/v1/bills/"+num, nil); b["paid_kobo"] != float64(800000) || b["declared_paid_kobo"] != float64(800000) {
		t.Fatalf("the buyer's bill: %v %v", b["paid_kobo"], b["declared_paid_kobo"])
	}
	if claimCardStatus(t, w, sellerID, id) != "confirmed" || claimCardStatus(t, w, buyerID, id) != "confirmed" {
		t.Fatal("the cards do not say counted")
	}
	if n := claimRows(t, w, `SELECT count(*) FROM link_messages WHERE tenant_id = $1 AND kind = 'diary' AND body LIKE 'You counted ₦8,000 on '||$2||' · ₦17,000 left'`, sellerID, num); n != 1 {
		t.Fatalf("the diary line: %d", n)
	}
	var by *string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT card->'claim'->>'by' FROM link_messages WHERE tenant_id = $1 AND pair_id = $2`, buyerID, id).Scan(&by); err != nil || by != nil {
		t.Fatalf("the buyer's card names the seller's member: %v %v", by, err)
	}
	if _, err := w.srv.TellReceipts(ctx); err != nil {
		t.Fatal(err)
	}
	if n := claimRows(t, w, `SELECT count(*) FROM link_messages WHERE tenant_id = $1 AND card->>'doc' = 'receipt'`, buyerID); n != 1 {
		t.Fatalf("the buyer's receipt cards: %d", n)
	}

	// Money already waiting in To match is offered, and used: no second
	// entry. The seller's figure wins (₦9,000, not the ₦5,000 said).
	buyer.must(200, "POST", "/v1/bills/"+num+"/declare", map[string]any{"amount_kobo": 900000, "how": "transfer"})
	w.srv.WaitBackground()
	kobo := int64(900000)
	mlog := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	entry, _, err := mlog.Record(ctx, uuid.MustParse(sellerID), moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: "gtbank/current",
		Reference: "stmt-77", Source: "upload", AmountKobo: &kobo, PayerName: "ADA'S KITCHEN"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO money_match_state (entry_id, tenant_id, state) VALUES ($1, $2, 'unmatched')`, entry, sellerID); err != nil {
		t.Fatal(err)
	}
	c = claimOf(num)
	waiting, _ := c["waiting"].(map[string]any)
	if waiting == nil || waiting["entry_id"] != entry.String() || waiting["name_matches"] != true {
		t.Fatalf("the money waiting: %v", c)
	}
	got = seller.must(200, "POST", "/v1/invoices/"+num+"/claims/"+c["id"].(string)+"/confirm", map[string]any{"amount_kobo": 900000, "entry_id": entry.String()})
	if got["entry_id"] != entry.String() || got["left_kobo"] != float64(800000) {
		t.Fatalf("with the money waiting: %v", got)
	}
	if n := claimRows(t, w, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'in'`, sellerID); n != 2 {
		t.Fatalf("money entries in: %d", n)
	}
	buyer.must(200, "POST", "/v1/bills/"+num+"/declare", map[string]any{"amount_kobo": 500000, "how": "cash"})
	w.srv.WaitBackground()
	c = claimOf(num)
	got = seller.must(200, "POST", "/v1/invoices/"+num+"/claims/"+c["id"].(string)+"/confirm", map[string]any{"amount_kobo": 300000, "how": "cash"})
	if got["counted_kobo"] != float64(300000) || got["counted_how"] != "cash" || got["left_kobo"] != float64(500000) {
		t.Fatalf("the seller's figure: %v", got)
	}

	// I didn't get it: nothing counted, the buyer told in the chat; then
	// it came after all, and more than was left: the rest is credit.
	buyer.must(200, "POST", "/v1/bills/"+num+"/declare", map[string]any{"amount_kobo": 600000, "how": "transfer"})
	w.srv.WaitBackground()
	c = claimOf(num)
	cid := c["id"].(string)
	no := seller.must(200, "POST", "/v1/invoices/"+num+"/claims/"+cid+"/decline", map[string]any{"words": "We haven't received ₦6,000 for " + num + " yet. Please send the transfer receipt."})
	if no["told"] != true || no["claim"].(map[string]any)["status"] != "not_received" {
		t.Fatalf("declined: %v", no)
	}
	if inv := seller.must(200, "GET", "/v1/invoices/"+num, nil)["invoice"].(map[string]any); inv["paid_kobo"] != float64(2000000) {
		t.Fatalf("a claim declined was counted: %v", inv["paid_kobo"])
	}
	if n := claimRows(t, w, `SELECT count(*) FROM link_messages WHERE tenant_id = $1 AND kind = 'text' AND NOT mine AND body LIKE 'We haven''t received ₦6,000%' AND reply_to = $2`, buyerID, cid); n != 1 {
		t.Fatalf("the buyer told: %d", n)
	}
	if claimCardStatus(t, w, buyerID, cid) != "not_received" {
		t.Fatal("the buyer's card does not say not received")
	}
	got = seller.must(200, "POST", "/v1/invoices/"+num+"/claims/"+cid+"/confirm", map[string]any{"amount_kobo": 600000})
	if got["status"] != "confirmed" || got["left_kobo"] != float64(0) {
		t.Fatalf("it came after all: %v", got)
	}
	seller.must(409, "POST", "/v1/invoices/"+num+"/claims/"+cid+"/decline", map[string]any{})
	if n := claimRows(t, w, `SELECT count(*) FROM customer_credit_notes WHERE tenant_id = $1`, sellerID); n != 1 {
		t.Fatalf("the rest as credit: %d credit notes", n)
	}
	if inv := seller.must(200, "GET", "/v1/invoices/"+num, nil)["invoice"].(map[string]any); inv["status"] != "paid" {
		t.Fatalf("paid: %v", inv["status"])
	}
}

// A person says "I paid another way" of their invoice in their chat with
// the business: a claim card in both copies, nothing counted; the
// business confirms it: paid, and the receipt goes to the person; another
// customer cannot say it of this invoice.
func TestPaymentClaimsPerson(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce, Rails: &chatRails{}}
	tolu, _ := w.personIn(t, "+2348031110051")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	other, _ := w.personIn(t, "+2348031110052")
	otherChat := other.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	x := w.owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Tolu", "phone": "+2348031110051"}, "amount_kobo": 1200000}, "Idempotency-Key", "pp-1")
	w.owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "pp-s-1")
	path := "/v1/me/chats/" + chat + "/invoices/" + x["id"].(string) + "/declare"

	other.must(404, "POST", "/v1/me/chats/"+otherChat+"/invoices/"+x["id"].(string)+"/declare", map[string]any{"amount_kobo": 1200000, "how": "cash"})
	tolu.must(400, "POST", path, map[string]any{"amount_kobo": 1200000, "how": "barter"})
	m := tolu.must(201, "POST", path, map[string]any{"amount_kobo": 1200000, "how": "cash", "note": "Paid at the shop", "client_id": "claim-1"})
	card := m["card"].(map[string]any)
	if card["type"] != "claim" || card["claim"].(map[string]any)["status"] != "open" {
		t.Fatalf("the card: %v", m)
	}
	if again := tolu.must(200, "POST", path, map[string]any{"amount_kobo": 1200000, "how": "cash", "client_id": "claim-1"}); again["id"] != m["id"] {
		t.Fatalf("sent twice: %v", again)
	}
	var claims int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM payment_claims WHERE tenant_id = $1`, w.biz).Scan(&claims); err != nil || claims != 1 {
		t.Fatalf("claims: %d %v", claims, err)
	}
	list := w.owner.must(200, "GET", "/v1/invoices/"+x["id"].(string)+"/claims", nil)["claims"].([]any)
	c := list[0].(map[string]any)
	if c["id"] != m["id"] || c["source"] != "person" || c["from"] != "T•••" || c["how"] != "cash" || c["note"] != "Paid at the shop" {
		t.Fatalf("the business's claim: %v", c)
	}

	got := w.owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/claims/"+c["id"].(string)+"/confirm", map[string]any{"amount_kobo": 1200000, "how": "cash"})
	if got["status"] != "confirmed" || got["left_kobo"] != float64(0) {
		t.Fatalf("confirmed: %v", got)
	}
	if inv := w.owner.must(200, "GET", "/v1/invoices/"+x["id"].(string), nil)["invoice"].(map[string]any); inv["status"] != "paid" {
		t.Fatalf("the invoice: %v", inv["status"])
	}
	if _, err := w.srv.TellReceipts(ctx); err != nil {
		t.Fatal(err)
	}
	msgs := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil)["messages"].([]any)
	var receipt, counted bool
	for _, raw := range msgs {
		mm := raw.(map[string]any)
		cd, _ := mm["card"].(map[string]any)
		switch {
		case cd == nil:
		case cd["type"] == "receipt":
			receipt = true
		case cd["type"] == "claim":
			cl := cd["claim"].(map[string]any)
			counted = cl["status"] == "confirmed" && cl["by"] == nil
		}
	}
	if !receipt || !counted {
		t.Fatalf("the person's chat: receipt %v, counted %v: %v", receipt, counted, msgs)
	}
	tolu.must(409, "POST", path, map[string]any{"amount_kobo": 1000, "how": "cash"})
}

// A person's claim declined: the words go to them in their chat; nothing
// is counted.
func TestPaymentClaimsPersonDeclined(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce, Rails: &chatRails{}}
	tolu, _ := w.personIn(t, "+2348031110061")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	x := w.owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Tolu", "phone": "+2348031110061"}, "amount_kobo": 500000}, "Idempotency-Key", "pd-1")
	w.owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "pd-s-1")
	m := tolu.must(201, "POST", "/v1/me/chats/"+chat+"/invoices/"+x["id"].(string)+"/declare", map[string]any{"amount_kobo": 500000, "how": "transfer"})
	no := w.owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/claims/"+m["id"].(string)+"/decline", map[string]any{})
	if no["told"] != true {
		t.Fatalf("declined: %v", no)
	}
	var said string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT body FROM person_messages WHERE conversation_id = $1 AND NOT mine AND kind = 'text' ORDER BY created_at DESC LIMIT 1`, chat).Scan(&said); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(said, "We haven't received ₦5,000 for INV-") {
		t.Fatalf("told: %q", said)
	}
	if inv := w.owner.must(200, "GET", "/v1/invoices/"+x["id"].(string), nil)["invoice"].(map[string]any); inv["paid_kobo"] != float64(0) {
		t.Fatalf("counted: %v", inv["paid_kobo"])
	}
}
