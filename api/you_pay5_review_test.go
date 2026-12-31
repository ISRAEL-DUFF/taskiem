package api_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/people"
	"github.com/israel-duff/taskiem/engine/peoplechats"
)

// Phase 5 review fixes (server), docs/spec/personal-money.md.

// orderBody is POST /v1/me/payments's body for an order of Mama's Kitchen.
func (w *pay5World) orderBody(ref string) map[string]any {
	return map[string]any{"order": map[string]any{"business_id": w.biz, "reference": ref}}
}

// exec runs q as the admin.
func (w *pay5World) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

// An order's deposit, then its rest, each from the wallet; an invoice paid
// from the wallet, then more due on it paid the same way: what is paid of
// it is the part asked now (finding 1). Pay from my wallet is offered only
// while nothing is on its way, on lists, pay links and cards read live
// (finding 9); the business's wallet that cannot be prepared falls back to
// the order's own account number (finding 8); a payment claimed and left
// with no run is given back (finding 6); the doors' looks are limited
// (finding 7).
func TestYouPayReviewSteps(t *testing.T) {
	ctx := context.Background()
	w := newPay5World(t)
	tolu, _ := w.walletPerson(t, "+2348031151001", "Tolu Ade", true, true)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@mamas.test", "bvn": "22212345678"})
	paidOf := func(ref string) any {
		return w.one(t, `SELECT paid_kobo FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, w.biz, ref)
	}

	// The deposit, from the wallet.
	ref := w.order(t, tolu, chat)
	w.exec(t, `UPDATE storefront_orders SET deposit_kobo = 200000 WHERE tenant_id = $1 AND reference = $2`, w.biz, ref)
	x := tolu.must(201, "POST", "/v1/me/payments", w.orderBody(ref))["payment"].(map[string]any)
	if x["amount_kobo"] != float64(200000) || x["route"] != "wallet" {
		t.Fatalf("the deposit: %v", x)
	}
	if p := w.pay(t, tolu, x["id"].(string)); p["status"] != "paid" || pays(t, p)["settled"] != true {
		t.Fatalf("the deposit paid: %v", p)
	}
	if paidOf(ref) != int64(200000) {
		t.Fatalf("the deposit counted: %v", paidOf(ref))
	}
	// The rest is still due, so it can be paid before the business asks for
	// it: the rest only, once, and then nothing.
	early := w.order(t, tolu, chat)
	w.exec(t, `UPDATE storefront_orders SET deposit_kobo = 200000 WHERE tenant_id = $1 AND reference = $2`, w.biz, early)
	for _, want := range []float64{200000, 250000} {
		x = tolu.must(201, "POST", "/v1/me/payments", w.orderBody(early))["payment"].(map[string]any)
		if x["amount_kobo"] != want {
			t.Fatalf("paying it in two: %v, want %v", x, want)
		}
		if p := w.pay(t, tolu, x["id"].(string)); p["status"] != "paid" || pays(t, p)["settled"] != true {
			t.Fatalf("paying it in two: %v", p)
		}
	}
	if paidOf(early) != int64(450000) {
		t.Fatalf("both counted: %v", paidOf(early))
	}
	if e := tolu.must(409, "POST", "/v1/me/payments", w.orderBody(early)); e["code"] != "already_paid" {
		t.Fatalf("after all of it is paid: %v", e)
	}
	// The business asks the rest: paid from the wallet the same way.
	w.exec(t, `UPDATE storefront_orders SET pay_to_kobo = 450000, pay_step_kobo = 250000, pay_seq = 1 WHERE tenant_id = $1 AND reference = $2`, w.biz, ref)
	if o := orderRow(t, tolu.must(200, "GET", "/v1/me/orders", nil)["orders"].([]any), ref); o["pay_from_wallet"] != true {
		t.Fatalf("the rest not offered: %v", o)
	}
	x = tolu.must(201, "POST", "/v1/me/payments", w.orderBody(ref))["payment"].(map[string]any)
	if x["amount_kobo"] != float64(250000) {
		t.Fatalf("the rest: %v", x)
	}
	if p := w.pay(t, tolu, x["id"].(string)); p["status"] != "paid" || pays(t, p)["settled"] != true {
		t.Fatalf("the rest paid: %v", p)
	}
	if paidOf(ref) != int64(450000) {
		t.Fatalf("the rest counted: %v", paidOf(ref))
	}

	// An invoice: part paid by hand, the rest from the wallet; the hand's
	// part then undone: more due, paid from the wallet again.
	inv := w.invoice(t, "+2348031151001", 700_000)
	var hand uuid.UUID
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		if _, err := w.srv.Invoices.CountPayment(ctx, tx, w.biz, inv, invoicing.PaymentIn{AmountKobo: 200_000, PaymentID: "cash-1", How: "manual", By: "user:owner"}); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT id FROM customer_invoice_payments WHERE invoice_id = $1 AND amount_kobo = 200000`, inv).Scan(&hand)
	}); err != nil {
		t.Fatal(err)
	}
	ib := map[string]any{"invoice": map[string]any{"chat_id": chat, "invoice_id": inv}}
	ix := tolu.must(201, "POST", "/v1/me/payments", ib)["payment"].(map[string]any)
	if ix["amount_kobo"] != float64(500_000) {
		t.Fatalf("the invoice's due: %v", ix)
	}
	if p := w.pay(t, tolu, ix["id"].(string)); p["status"] != "paid" || w.one(t, `SELECT status FROM customer_invoices WHERE id = $1`, inv) != "paid" {
		t.Fatalf("the invoice paid: %v", p)
	}
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.biz}, func(tx pgx.Tx) error {
		_, err := w.srv.Invoices.UndoPayment(ctx, tx, w.biz, inv, hand, "user:owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	tpath := "/v1/me/chats/" + chat + "/invoices/" + inv + "/transfer"
	if got := tolu.must(200, "GET", tpath, nil); got["pay_from_wallet"] != true {
		t.Fatalf("more due not offered: %v", got)
	}
	ix = tolu.must(201, "POST", "/v1/me/payments", ib)["payment"].(map[string]any)
	if ix["amount_kobo"] != float64(200_000) {
		t.Fatalf("more due: %v", ix)
	}
	if p := w.pay(t, tolu, ix["id"].(string)); p["status"] != "paid" || w.one(t, `SELECT status FROM customer_invoices WHERE id = $1`, inv) != "paid" {
		t.Fatalf("more due paid: %v", p)
	}
	if got := tolu.must(200, "GET", tpath, nil); got["pay_from_wallet"] != false {
		t.Fatalf("offered once paid: %v", got)
	}

	// Cards in the chat, read live: an order card and an invoice card.
	ref2 := w.order(t, tolu, chat)
	thread := w.owner.must(200, "POST", "/v1/customer-chats/app", map[string]any{"reference": ref2})["id"].(string)
	w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/messages", map[string]any{"card": map[string]any{"type": "order", "reference": ref2}})
	inv2 := w.invoice(t, "+2348031151001", 300_000)
	w.owner.must(201, "POST", "/v1/customer-chats/"+thread+"/messages", map[string]any{"card": map[string]any{"type": "invoice", "invoice_id": inv2}})
	cards := func() (order, invoice any) {
		for _, m := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil)["messages"].([]any) {
			c, _ := m.(map[string]any)["card"].(map[string]any)
			switch {
			case c == nil:
			case c["type"] == "order" && c["reference"] == ref2:
				order = c["pay_from_wallet"]
			case c["type"] == "invoice" && c["invoice_id"] == inv2:
				invoice = c["pay_from_wallet"]
			}
		}
		return order, invoice
	}
	if o, i := cards(); o != true || i != true {
		t.Fatalf("cards not offered: %v %v", o, i)
	}
	// A payment of the order on its way: offered nowhere, said on the link.
	y := tolu.must(201, "POST", "/v1/me/payments", w.orderBody(ref2))["payment"].(map[string]any)
	w.exec(t, `UPDATE payments SET status = 'sending', confirmed_at = now() WHERE id = $1`, y["id"])
	if o, _ := cards(); o != nil {
		t.Fatalf("the order card offered while paying: %v", o)
	}
	// The card says what is on its way, read again whenever the chat is
	// opened; the invoice card, not being paid, says nothing.
	for _, m := range tolu.must(200, "GET", "/v1/me/chats/"+chat+"/messages", nil)["messages"].([]any) {
		c, _ := m.(map[string]any)["card"].(map[string]any)
		switch {
		case c == nil, m.(map[string]any)["mine"] == true:
		case c["type"] == "order" && c["reference"] == ref2:
			if c["wallet_paying_kobo"] != y["amount_kobo"] {
				t.Fatalf("the order card's paying: %v (paying %v)", c, y["amount_kobo"])
			}
		case c["type"] == "invoice" && c["invoice_id"] == inv2:
			if _, ok := c["wallet_paying_kobo"]; ok {
				t.Fatalf("the invoice card paying: %v", c)
			}
		}
	}
	if o := orderRow(t, tolu.must(200, "GET", "/v1/me/orders", nil)["orders"].([]any), ref2); o["pay"] != true || o["pay_from_wallet"] != false {
		t.Fatalf("listed while paying: %v", o)
	}
	if p := tolu.must(200, "GET", "/v1/me/orders/"+w.biz.String()+"/"+ref2+"/pay", nil); p["pay_from_wallet"] != false || p["wallet_paying"] != true {
		t.Fatalf("the link while paying: %v", p)
	}
	if p := tolu.must(200, "GET", "/v1/me/chats/"+chat+"/orders/"+ref2+"/pay", nil); p["pay_from_wallet"] != false || p["wallet_paying"] != true {
		t.Fatalf("the chat's link while paying: %v", p)
	}
	if e := tolu.must(409, "POST", "/v1/me/payments", w.orderBody(ref2)); e["code"] != "being_paid" || !strings.Contains(e["error"].(string), "on its way") {
		t.Fatalf("paid twice: %v", e)
	}
	// Claimed and left with no run (the server stopped): given back after
	// ten minutes, the order free again.
	w.exec(t, `UPDATE you_pays SET live_at = now() - interval '11 minutes' WHERE payment_id = $1`, y["id"])
	if n, err := w.srv.FreeStuckYouPays(ctx); err != nil || n != 1 {
		t.Fatalf("given back: %d %v", n, err)
	}
	if st := w.one(t, `SELECT status FROM payments WHERE id = $1`, y["id"]); st != "cancelled" {
		t.Fatalf("not cancelled: %v", st)
	}
	if n, err := w.srv.FreeStuckYouPays(ctx); err != nil || n != 0 {
		t.Fatalf("given back twice: %d %v", n, err)
	}
	if o, _ := cards(); o != true {
		t.Fatalf("not offered again: %v", o)
	}
	// The invoice paid: its card, frozen as sent, offers nothing.
	iw := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"invoice": map[string]any{"chat_id": chat, "invoice_id": inv2}})["payment"].(map[string]any)
	if p := w.pay(t, tolu, iw["id"].(string)); p["status"] != "paid" {
		t.Fatalf("the card's invoice paid: %v", p)
	}
	if _, i := cards(); i != nil {
		t.Fatalf("a paid invoice's card offered: %v", i)
	}

	// The business's wallet cannot be prepared (the bank names no account):
	// the order's own account number instead.
	w.exec(t, `UPDATE receive_money SET account_number = '0000000000' WHERE tenant_id = $1`, w.biz)
	ref3 := w.order(t, tolu, chat)
	z := tolu.must(201, "POST", "/v1/me/payments", w.orderBody(ref3))["payment"].(map[string]any)
	if z["route"] != "bank" || z["account"] != "••2233" {
		t.Fatalf("not by bank: %v", z)
	}

	// Each look through an order's door is limited, as its pay link's.
	ola, _ := w.walletPerson(t, "+2348031151002", "Ola Bello", true, true)
	got := 0
	for range 40 {
		st, e := ola.do("POST", "/v1/me/payments", w.orderBody("NOPE"))
		if st == 429 && e["code"] == "slow_down" {
			got++
			break
		}
	}
	if got != 1 {
		t.Fatal("no limit on looks")
	}
}

// A friend's share from the wallet (findings 2, 3, 10, 11): by bank only to
// an account the bank named as theirs and not changed in the last 24 hours;
// never to a friend who blocked the payer, is suspended or whose wallet is
// held; a share sent back by the bank unmarked, said, and paid again;
// another payment of the same amount to the same wallet still asked about.
func TestYouPayReviewShares(t *testing.T) {
	w := newPay5World(t)
	tolu, toluID := w.walletPerson(t, "+2348031151011", "Tolu Ade", true, true)
	ada, adaID := w.walletPerson(t, "+2348031151012", "Ada Obi", true, false)
	bisi, bisiID := w.walletPerson(t, "+2348031151013", "Bisi Ola", false, false)
	chidi, chidiID := w.walletPerson(t, "+2348031151014", "Chidi Eze", false, false)
	dayo, dayoID := w.walletPerson(t, "+2348031151015", "Dayo Bello", true, false)
	efe, efeID := w.walletPerson(t, "+2348031151016", "Efe Okon", true, false)
	chats := map[uuid.UUID][2]string{}
	for _, f := range []struct {
		c  *client
		id uuid.UUID
	}{{ada, adaID}, {bisi, bisiID}, {chidi, chidiID}, {dayo, dayoID}, {efe, efeID}} {
		theirs := chatWith(t, f.c, toluID)
		send(t, f.c, theirs, "Hi Tolu")
		var mine string
		for _, r := range listOf(t, tolu, "/v1/me/people/requests", "requests") {
			mine = r["id"].(string)
		}
		tolu.must(200, "POST", "/v1/me/people/"+mine+"/accept", nil)
		chats[f.id] = [2]string{theirs, mine}
	}
	share := func(c *client, id uuid.UUID, what string) string {
		t.Helper()
		return c.must(201, "POST", "/v1/me/people/"+chats[id][0]+"/messages", map[string]any{"card": map[string]any{"type": "split", "amount_kobo": 300000, "what": what,
			"pay_to": map[string]any{"bank": "GTBank", "account_number": "0123456789", "account_name": "Typed Name"}}})["id"].(string)
	}
	payShare := func(id uuid.UUID, msg string) (int, map[string]any) {
		return tolu.do("POST", "/v1/me/payments", map[string]any{"share": map[string]any{"chat_id": chats[id][1], "message_id": msg}})
	}
	cardOf := func(c *client, chat, id string) map[string]any {
		t.Helper()
		for _, m := range messagesOf(t, c, chat) {
			if m["id"] == id {
				return m["card"].(map[string]any)
			}
		}
		t.Fatalf("no message %s", id)
		return nil
	}

	// Bisi's bank account, named by the bank as hers, changed just now:
	// not paid to until 24 hours have passed.
	w.sv.Names["2233445566"] = "BISI OLA"
	bisi.must(200, "PUT", "/v1/me/payout-account", map[string]any{"bank": "GTBank", "bank_code": "058", "account_number": "2233445566", "account_name": ""})
	w.exec(t, `UPDATE person_bank_changes SET changed_at = now() WHERE person_id = $1`, bisiID)
	bs := share(bisi, bisiID, "Fuel")
	if st, e := payShare(bisiID, bs); st != 409 || e["code"] != "bank_account_new" || !strings.Contains(e["error"].(string), "changed lately") {
		t.Fatalf("a just-changed account: %d %v", st, e)
	}
	if c := cardOf(tolu, chats[bisiID][1], bs); c["pay_from_wallet"] != true {
		t.Fatalf("offered: %v", c)
	}
	w.exec(t, `UPDATE person_bank_changes SET changed_at = now() - interval '25 hours' WHERE person_id = $1`, bisiID)
	if st, e := payShare(bisiID, bs); st != 201 || e["payment"].(map[string]any)["route"] != "bank" {
		t.Fatalf("after a day: %d %v", st, e)
	}

	// Chidi saved an account the bank names as someone else's (he has no
	// wallet, so it was kept): never paid to from a wallet.
	w.sv.Names["3344556677"] = "SOMEONE ELSE"
	chidi.must(200, "PUT", "/v1/me/payout-account", map[string]any{"bank": "GTBank", "bank_code": "058", "account_number": "3344556677", "account_name": ""})
	if st, e := payShare(chidiID, share(chidi, chidiID, "Suya")); st != 409 || e["code"] != "no_way" {
		t.Fatalf("another's name: %d %v", st, e)
	}

	// Dayo blocked Tolu; Efe is suspended by Taskiem's moderators: the same
	// words for each, never which.
	ds := share(dayo, dayoID, "Cake")
	dayo.must(200, "POST", "/v1/me/people/"+chats[dayoID][0]+"/block", map[string]any{})
	st, de := payShare(dayoID, ds)
	es := share(efe, efeID, "Drinks")
	w.exec(t, `UPDATE person_profiles SET active = false WHERE person_id = $1`, efeID)
	st2, ee := payShare(efeID, es)
	if st != 409 || st2 != 409 || de["code"] != "cannot_pay" || ee["code"] != "cannot_pay" || de["error"] != ee["error"] {
		t.Fatalf("blocked %d %v; suspended %d %v", st, de, st2, ee)
	}
	w.exec(t, `UPDATE person_profiles SET active = true WHERE person_id = $1`, efeID)
	// A held wallet: the same.
	var efeSpace uuid.UUID
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT tenant_id FROM money_spaces WHERE user_id = $1`, efeID).Scan(&efeSpace); err != nil {
		t.Fatal(err)
	}
	w.exec(t, `UPDATE tenants SET status = 'suspended' WHERE id = $1`, efeSpace)
	if st, e := payShare(efeID, es); st != 409 || e["code"] != "cannot_pay" {
		t.Fatalf("a held wallet: %d %v", st, e)
	}
	w.exec(t, `UPDATE tenants SET status = 'active' WHERE id = $1`, efeSpace)

	// Ada's share paid wallet to wallet, then sent back by the bank: the
	// card unmarked on both sides with a line, Try again paying it.
	as := share(ada, adaID, "The cake")
	st, out := payShare(adaID, as)
	if st != 201 {
		t.Fatalf("Ada's share: %d %v", st, out)
	}
	x := out["payment"].(map[string]any)
	if p := w.pay(t, tolu, x["id"].(string)); p["status"] != "paid" || cardOf(ada, chats[adaID][0], as)["paid"] != true {
		t.Fatalf("paid: %v", p)
	}
	// Paid before (finding 3): the same amount to Ada's wallet's own number
	// is asked about.
	adaNumber := w.one(t, `SELECT r.account_number FROM receive_money r JOIN money_spaces m ON m.tenant_id = r.tenant_id WHERE m.user_id = $1`, adaID).(string)
	plain := tolu.must(201, "POST", "/v1/me/payments", map[string]any{"account_number": adaNumber, "bank_name": "Wema Bank", "amount_kobo": 300000, "purpose": "other", "purpose_note": "Cake"})["payment"].(map[string]any)
	if e := tolu.must(409, "POST", "/v1/me/payments/"+plain["id"].(string)+"/confirm", map[string]any{"pin": fpPin}); e["code"] != "pay_again" {
		t.Fatalf("not asked about paying again: %v", e)
	}
	tolu.must(200, "POST", "/v1/me/payments/"+plain["id"].(string)+"/cancel", nil)

	w.exec(t, `UPDATE payments SET status = 'reversed' WHERE id = $1`, x["id"])
	if _, err := w.srv.SettleYouPays(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c := cardOf(ada, chats[adaID][0], as); c["paid"] == true {
		t.Fatalf("still paid on Ada's side: %v", c)
	}
	if c := cardOf(tolu, chats[adaID][1], as); c["paid"] == true || c["pay_from_wallet"] != true {
		t.Fatalf("still paid on Tolu's side: %v", c)
	}
	back := false
	for _, m := range messagesOf(t, ada, chats[adaID][0]) {
		if b, _ := m["body"].(string); strings.Contains(b, "sent back by the bank") && m["mine"] == false {
			back = true
		}
	}
	if !back {
		t.Fatal("no line said the share was sent back")
	}
	if n, err := w.srv.SettleYouPays(context.Background()); err != nil || n != 0 {
		t.Fatalf("undone twice: %d %v", n, err)
	}
	again := tolu.must(201, "POST", "/v1/me/payments/"+x["id"].(string)+"/again", nil)["payment"].(map[string]any)
	if p := w.pay(t, tolu, again["id"].(string)); p["status"] != "paid" || cardOf(ada, chats[adaID][0], as)["paid"] != true {
		t.Fatalf("tried again: %v", p)
	}
}

// "pay my share" in the Taskiem chat on You (findings 4, 5, 14): a name
// with tone marks found either way; a group basket's cards, each the
// person's own; the words and refusals in Hausa, Igbo and Yoruba.
func TestYouPayReviewShareWords(t *testing.T) {
	w := newPay5World(t)
	w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN, lang.PCM, lang.HA, lang.IG, lang.YO}}
	tolu, toluID := w.walletPerson(t, "+2348031151021", "Tolu Ade", true, true)
	ade, adeID := w.walletPerson(t, "+2348031151022", "Adébáyọ̀ Ọlá", true, false)
	theirs := chatWith(t, ade, toluID)
	send(t, ade, theirs, "Ẹ n lẹ")
	var mine string
	for _, r := range listOf(t, tolu, "/v1/me/people/requests", "requests") {
		mine = r["id"].(string)
	}
	tolu.must(200, "POST", "/v1/me/people/"+mine+"/accept", nil)
	_ = adeID
	card := ade.must(201, "POST", "/v1/me/people/"+theirs+"/messages", splitCard("Ọbẹ̀"))["id"].(string)
	for _, said := range []string{"pay my share to adebayo", "pay my share to Adébáyọ̀", "pay my share to OLA"} {
		reply, pid, _ := youSays(t, tolu, said)
		if pid == "" {
			t.Fatalf("%q: no card: %q", said, reply)
		}
		if px := tolu.must(200, "GET", "/v1/me/payments/"+pid, nil)["payment"].(map[string]any); pays(t, px)["reference"] != card {
			t.Fatalf("%q: another card: %v", said, px)
		}
		tolu.must(200, "POST", "/v1/me/payments/"+pid+"/cancel", nil)
	}

	// Yoruba, Hausa, Igbo: the words, and a refusal in the language.
	for _, c := range []struct {
		pick, pay, none string
		tag             lang.Tag
	}{
		{"language yoruba", "san ipin mi fun adebayo", "san ipin mi fun bola", lang.YO},
		{"language hausa", "biya kasona ga adebayo", "biya kasona ga bola", lang.HA},
		{"language igbo", "kwụọ òkè m nye adebayo", "kwụọ òkè m nye bola", lang.IG},
	} {
		youSays(t, tolu, c.pick)
		reply, pid, _ := youSays(t, tolu, c.pay)
		if pid == "" {
			t.Fatalf("%s: no card: %q", c.tag, reply)
		}
		tolu.must(200, "POST", "/v1/me/payments/"+pid+"/cancel", nil)
		want := lang.Default().Text(c.tag, "you.pays.no_share_from", "name", "bola")
		if reply, _, _ := youSays(t, tolu, c.none); !strings.Contains(reply, want) {
			t.Fatalf("%s: %q, want %q", c.tag, reply, want)
		}
	}
	youSays(t, tolu, "language english")
}

// A group basket paid by one: "pay my share" finds each member's own card,
// never another's (finding 5).
func TestYouPayReviewBasketShares(t *testing.T) {
	w := newPay5World(t)
	w.srv.People = peoplechats.JoinPeople(&people.People{Pool: w.env.DB.App, Key: bytes.Repeat([]byte{7}, 32), Base: w.base})
	ada, adaID := w.walletPerson(t, "+2348031151031", "Ada Obi", true, false)
	tolu, toluID := w.walletPerson(t, "+2348031151032", "Tolu Ade", true, true)
	ola, olaID := w.walletPerson(t, "+2348031151033", "Ola Bello", true, true)
	for _, id := range []uuid.UUID{adaID, toluID, olaID} {
		w.older(t, id)
	}
	for _, c := range []*client{tolu, ola} {
		adds(t, ada, c)
		adds(t, c, ada)
	}
	gid, _ := newGroup(t, ada, "Lunch", toluID, olaID)
	id := ada.must(201, "POST", "/v1/me/baskets", map[string]any{"business_id": w.biz, "group_id": gid})["basket"].(map[string]any)["id"].(string)
	jollof := shopIDs(t, tolu, id)["Jollof rice"]
	mine(t, tolu, id, line(jollof, 1))
	mine(t, ola, id, line(jollof, 2))
	mine(t, ada, id, line(jollof, 1))
	ada.must(200, "PUT", "/v1/me/baskets/"+id, map[string]any{"fulfilment": "pickup"})
	ada.must(200, "POST", "/v1/me/baskets/"+id+"/close", nil)
	ada.must(200, "POST", "/v1/me/baskets/"+id+"/place", map[string]any{"payment": "all"})
	if sc := ada.must(200, "POST", "/v1/me/baskets/"+id+"/share-cards", map[string]any{"pay_to": map[string]any{"bank": "GTBank", "account_number": "0123456789", "account_name": "Ada Obi"}}); len(sc["sent"].([]any)) != 2 {
		t.Fatalf("share cards: %v", sc)
	}
	cardFor := func(c *client, who uuid.UUID) string {
		for _, m := range gmessages(t, c, gid) {
			if cd, _ := m["card"].(map[string]any); cd != nil && cd["type"] == "split" && cd["for_id"] == who.String() {
				return m["id"].(string)
			}
		}
		t.Fatalf("no card for %s", who)
		return ""
	}
	for _, p := range []struct {
		c  *client
		id uuid.UUID
	}{{tolu, toluID}, {ola, olaID}} {
		reply, pid, _ := youSays(t, p.c, "pay my share")
		if pid == "" {
			t.Fatalf("no card: %q", reply)
		}
		if px := p.c.must(200, "GET", "/v1/me/payments/"+pid, nil)["payment"].(map[string]any); pays(t, px)["reference"] != cardFor(p.c, p.id) {
			t.Fatalf("another's card: %v", px)
		}
	}
}

// An order the business accepted with no way made yet for its customer to
// pay (its form takes no money online) is paid from the wallet and counted:
// what may be paid is what can be counted.
func TestYouPayAcceptedOrderCounted(t *testing.T) {
	w := newPay5World(t)
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@mamas.test", "bvn": "22212345678"})
	tolu, _ := w.walletPerson(t, "+2348031150061", "Tolu Ade", true, true)
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
	ref := w.order(t, tolu, chat)
	w.exec(t, `UPDATE storefront_orders SET status = 'accepted', payment = 'after_accept', expires_at = NULL, decided_at = now(), decided_by = 'user:owner'
		WHERE tenant_id = $1 AND reference = $2`, w.biz, ref)
	if o := orderRow(t, tolu.must(200, "GET", "/v1/me/orders", nil)["orders"].([]any), ref); o["pay_from_wallet"] != true {
		t.Fatalf("not offered: %v", o)
	}
	x := tolu.must(201, "POST", "/v1/me/payments", w.orderBody(ref))["payment"].(map[string]any)
	if p := w.pay(t, tolu, x["id"].(string)); p["status"] != "paid" {
		t.Fatalf("the payment: %v", p)
	}
	if n := w.count(t, `SELECT count(*) FROM storefront_orders WHERE tenant_id = $1 AND reference = $2 AND status = 'paid' AND paid_at IS NOT NULL AND paid_kobo = due_kobo`, w.biz, ref); n != 1 {
		t.Fatalf("the order did not count it: %v", w.one(t, `SELECT status || ' ' || paid_kobo FROM storefront_orders WHERE tenant_id = $1 AND reference = $2`, w.biz, ref))
	}
	if n := w.count(t, `SELECT count(*) FROM you_pays WHERE payment_id = $1 AND outcome = 'counted'`, x["id"]); n != 1 {
		t.Fatal("left for the business to match")
	}
	if e := tolu.must(409, "POST", "/v1/me/payments", w.orderBody(ref)); e["code"] != "already_paid" {
		t.Fatalf("paid twice: %v", e)
	}
}
