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

// Nothing is counted twice: a claim whose money the seller recorded by
// hand, or that waits in To match, is not confirmed until they say which
// it is; the same payment closes it counting nothing more, another counts.
func TestPaymentClaimsNotTwice(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = &linkRails{}
	seller, buyer, sellerID, buyerID := linkedPair(t, w)
	x := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Ada's Kitchen", "key": "link:" + buyerID},
		"amount_kobo": 2500000}, "Idempotency-Key", "nt-1")
	seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "nt-s-1")
	if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
	num := x["number"].(string)
	declare := func(kobo int) map[string]any {
		t.Helper()
		buyer.must(200, "POST", "/v1/bills/"+num+"/declare", map[string]any{"amount_kobo": kobo, "how": "transfer"})
		w.srv.WaitBackground()
		list := seller.must(200, "GET", "/v1/invoices/"+num+"/claims", nil)["claims"].([]any)
		return list[len(list)-1].(map[string]any)
	}
	confirm := func(status int, c map[string]any, body map[string]any) map[string]any {
		t.Helper()
		return seller.must(status, "POST", "/v1/invoices/"+num+"/claims/"+c["id"].(string)+"/confirm", body)
	}
	paid := func() float64 {
		t.Helper()
		return seller.must(200, "GET", "/v1/invoices/"+num, nil)["invoice"].(map[string]any)["paid_kobo"].(float64)
	}

	// Said, then recorded by hand from Who owes you.
	c := declare(800000)
	if c["counted"] != nil {
		t.Fatalf("nothing is counted yet: %v", c["counted"])
	}
	debtors := seller.must(200, "GET", "/v1/debtors", nil)["debtors"].([]any)
	rec := seller.must(200, "POST", "/v1/debtors/payments", map[string]any{"customer_id": debtors[0].(map[string]any)["customer_id"], "amount_kobo": 800000, "how": "transfer",
		"channel": "gtbank/current"}, "Idempotency-Key", "nt-pay-1")
	c = seller.must(200, "GET", "/v1/invoices/"+num+"/claims/"+c["id"].(string), nil)
	n, _ := c["counted"].(map[string]any)
	if n == nil || n["entry_id"] != rec["entry_id"] || n["on_kobo"] != float64(800000) || n["on_number"] != num || n["here"] != true || n["by_name"] == "" {
		t.Fatalf("the payment counted already: %v", c)
	}
	if e := confirm(409, c, map[string]any{"amount_kobo": 800000}); !strings.Contains(e["error"].(string), "₦8,000 was counted on "+num+" already") {
		t.Fatalf("counted twice: %v", e)
	}
	confirm(409, c, map[string]any{"amount_kobo": 800000, "same_entry_id": uuid.New()})
	got := confirm(200, c, map[string]any{"amount_kobo": 800000, "same_entry_id": n["entry_id"]})
	if got["status"] != "confirmed" || got["entry_id"] != rec["entry_id"] || got["counted_kobo"] != float64(800000) || got["left_kobo"] != float64(1700000) || paid() != 800000 {
		t.Fatalf("the same payment: %v, paid %v", got, paid())
	}
	if n := claimRows(t, w, `SELECT count(*) FROM link_messages WHERE tenant_id = $1 AND kind = 'diary' AND body LIKE 'You said their ₦8,000 on '||$2||' was counted already%'`, sellerID, num); n != 1 {
		t.Fatalf("the diary line: %d", n)
	}
	if claimCardStatus(t, w, buyerID, c["id"].(string)) != "confirmed" {
		t.Fatal("the buyer's card does not say confirmed")
	}

	// The same amount again: the payment the first claim is, is not
	// offered to the second, which is new money.
	c = declare(800000)
	if c["counted"] != nil {
		t.Fatalf("another claim's payment offered: %v", c["counted"])
	}
	confirm(200, c, map[string]any{"amount_kobo": 800000})
	if paid() != 1600000 {
		t.Fatalf("the second: %v", paid())
	}

	// Money waiting in To match: said which, or refused; apart counts both.
	kobo := int64(500000)
	mlog := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	entry, _, err := mlog.Record(ctx, uuid.MustParse(sellerID), moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: "gtbank/current",
		Reference: "stmt-91", Source: "upload", AmountKobo: &kobo, PayerName: "ADA'S KITCHEN"})
	if err != nil {
		t.Fatal(err)
	}
	c = declare(500000)
	if waiting, _ := c["waiting"].(map[string]any); waiting == nil || waiting["entry_id"] != entry.String() {
		t.Fatalf("money matching has not looked at yet is not offered: %v", c)
	}
	if e := confirm(409, c, map[string]any{"amount_kobo": 500000}); !strings.Contains(e["error"].(string), "waiting in To match") {
		t.Fatalf("waiting money passed over: %v", e)
	}
	got = confirm(200, c, map[string]any{"amount_kobo": 500000, "apart": true})
	if got["entry_id"] == entry.String() || paid() != 2100000 {
		t.Fatalf("recorded apart: %v, paid %v", got, paid())
	}
}

// A school's claim at or above its cash threshold waits for a second
// person: nothing is recorded until they approve it, it is not confirmed
// or refused meanwhile, and declined it is open again.
func TestPaymentClaimsSchoolSecondPerson(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = &linkRails{}
	seller, buyer, sellerID, buyerID := linkedPair(t, w)
	seller.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true, "cash_threshold_naira": 10000})
	second := addMember(t, w.world, seller, "bola", "owner")
	x := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Ada's Kitchen", "key": "link:" + buyerID},
		"amount_kobo": 5000000}, "Idempotency-Key", "sc-1")
	seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "sc-s-1")
	if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
	num := x["number"].(string)
	// The invoice is a student's term invoice (its term is not checked).
	seller.must(201, "POST", "/v1/schools/classes", map[string]any{"name": "JSS 1", "arm": "A", "order": 7})
	csv := "Name,Admission number,Class,Guardian name,Phone\nEbube Eze,GCA/001,JSS 1 A,Ngozi Eze,08031234567\n"
	plan := seller.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": csv})
	seller.must(200, "POST", "/v1/schools/students/import", map[string]any{"csv": csv, "confirm": plan["hash"]})
	tx, err := w.env.DB.Admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`SET LOCAL session_replication_role = replica`,
		`INSERT INTO school_term_invoices (tenant_id, term_id, student_id, class_id, invoice_id, created_by)
		 SELECT tenant_id, gen_random_uuid(), id, class_id, '` + x["id"].(string) + `', 'test' FROM school_students WHERE tenant_id = '` + sellerID + `'`} {
		if _, err := tx.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	buyer.must(200, "POST", "/v1/bills/"+num+"/declare", map[string]any{"amount_kobo": 1500000, "how": "cash"})
	w.srv.WaitBackground()
	c := seller.must(200, "GET", "/v1/invoices/"+num+"/claims", nil)["claims"].([]any)[0].(map[string]any)
	path := "/v1/invoices/" + num + "/claims/" + c["id"].(string)
	entries := func() int {
		return claimRows(t, w, `SELECT count(*) FROM money_entries WHERE tenant_id = $1`, sellerID)
	}
	ask := func() string {
		t.Helper()
		code, out := seller.do("POST", path+"/confirm", map[string]any{"amount_kobo": 1500000, "how": "cash"})
		if code != 202 || out["code"] != "needs_approval" || out["request"].(map[string]any)["invoice_number"] != num {
			t.Fatalf("at the threshold: %d %v", code, out)
		}
		return out["request"].(map[string]any)["id"].(string)
	}
	id := ask()
	if c = seller.must(200, "GET", path, nil); c["status"] != "open" || c["waits_approval"] != true || entries() != 0 {
		t.Fatalf("while it waits: %v, %d entries", c, entries())
	}
	seller.must(409, "POST", path+"/confirm", map[string]any{"amount_kobo": 1500000, "how": "cash"})
	seller.must(409, "POST", path+"/decline", map[string]any{})
	seller.must(409, "POST", "/v1/schools/approvals/"+id, map[string]any{"decision": "approved"})
	second.must(200, "POST", "/v1/schools/approvals/"+id, map[string]any{"decision": "declined", "reason": "Not in the box"})
	if c = seller.must(200, "GET", path, nil); c["status"] != "open" || c["waits_approval"] == true {
		t.Fatalf("declined: %v", c)
	}
	res := second.must(200, "POST", "/v1/schools/approvals/"+ask(), map[string]any{"decision": "approved"})["request"].(map[string]any)["result"].(map[string]any)
	if c = seller.must(200, "GET", path, nil); c["status"] != "confirmed" || c["counted_kobo"] != float64(1500000) || c["entry_id"] != res["entry_id"] || entries() != 1 {
		t.Fatalf("approved: %v, %d entries, %v", c, entries(), res)
	}
	if inv := seller.must(200, "GET", "/v1/invoices/"+num, nil)["invoice"].(map[string]any); inv["paid_kobo"] != float64(1500000) {
		t.Fatalf("the invoice: %v", inv["paid_kobo"])
	}
	if claimCardStatus(t, w, buyerID, c["id"].(string)) != "confirmed" {
		t.Fatal("the buyer's card does not say confirmed")
	}
}
