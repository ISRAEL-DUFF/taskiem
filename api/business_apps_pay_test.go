package api_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
)

// payCard is a payment's card in the chat, as it stands now.
func payCard(t *testing.T, c *client, card map[string]any) map[string]any {
	t.Helper()
	for _, x := range appCards(t, c.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
		if x["message"] == card["message"] {
			return x
		}
	}
	t.Fatalf("not in the chat: %v", card)
	return nil
}

func payID(card map[string]any) string { return card["pay"].(map[string]any)["id"].(string) }

// save asks Gorro to save, which asks to be paid.
func save(t *testing.T, c *client, naira int) map[string]any {
	t.Helper()
	card := askWith(t, c, "save", map[string]any{"amount": naira}, "pay")
	if card["state"] != "asked" {
		t.Fatalf("asked to be paid: %v", card)
	}
	return card
}

func (w *appWorld) saver(t *testing.T, phone string) (*client, uuid.UUID, string) {
	t.Helper()
	c, person, _, wallet := w.person(t, phone)
	w.gorro.Save(phone, 10_000)
	w.pin(t, person)
	c.must(200, "POST", "/v1/me/apps", map[string]any{"handle": "gorro", "sees": allSees})
	return c, person, wallet
}

func prepareApp(t *testing.T, c *client, card map[string]any) map[string]any {
	t.Helper()
	return c.must(201, "POST", "/v1/me/payments", map[string]any{"app": map[string]any{"payment_id": payID(card)}})["payment"].(map[string]any)
}

func (w *appWorld) round(t *testing.T) {
	t.Helper()
	w.srv.WaitBackground()
	if _, err := w.srv.RunAppMoney(context.Background()); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
}

// settle does what the server's round does with what wallets paid.
func (w *appWorld) settle(t *testing.T) {
	t.Helper()
	if _, err := w.srv.WriteWalletTransfersIn(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := w.srv.SettleYouPays(context.Background()); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
}

// Saving at Gorro: the preview, Taskiem's payment, the PIN, the money in
// Gorro's own wallet, Gorro told once, and one card through all of it.
func TestBusinessAppPay(t *testing.T) {
	w := newAppWorld(t)
	w.twoWay(t, "+2348031119091")
	tolu, _, wallet := w.saver(t, "+2348031119092")
	ada, _, _ := w.saver(t, "+2348031119093")
	w.gorro.Forget()

	card := save(t, tolu, 5000)
	pay := card["pay"].(map[string]any)
	if pay["amount_kobo"] != 500000.0 || pay["for"] != "Rent savings" || pay["to"] != "Gorro Savings Limited" || pay["until"] == nil || !strings.Contains(toJSON(card["answer"]), "Into") {
		t.Fatalf("the preview: %v", card)
	}
	if now := payCard(t, tolu, card); now["pay"].(map[string]any)["from_wallet"] != true {
		t.Fatalf("offered from the wallet: %v", now)
	}
	// Another person's is not there.
	ada.must(404, "POST", "/v1/me/payments", map[string]any{"app": map[string]any{"payment_id": payID(card)}})
	ada.must(404, "POST", "/v1/me/app-payments/"+payID(card)+"/transfer", nil)
	tolu.must(409, "POST", "/v1/me/payments", map[string]any{"app": map[string]any{"payment_id": payID(card)}, "amount_kobo": 100})

	// Two phones: two payments made ready, one that goes.
	x, y := prepareApp(t, tolu, card), prepareApp(t, tolu, card)
	if p := pays(t, x); x["route"] != "wallet" || x["fee_quote_kobo"] != 0.0 || p["kind"] != "app" || p["title"] != "Rent savings, Gorro" {
		t.Fatalf("made ready: %v", x)
	}
	had := w.sv.Balance(wallet)
	if p := w.paid(t, tolu, x["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid: %v", p)
	}
	tolu.must(409, "POST", "/v1/me/payments/"+y["id"].(string)+"/confirm", map[string]any{"pin": fpPin})
	w.settle(t)
	w.round(t)
	if d := had - w.sv.Balance(wallet); d != 500000 {
		t.Fatalf("%d left the wallet", d)
	}
	told := w.gorro.Told()
	if len(told) != 1 || told[0].AmountKobo != 500000 || told[0].Late || told[0].Payment != "pay_"+strings.ReplaceAll(payID(card), "-", "") || w.gorro.Saved("+2348031119092") != 15_000 {
		t.Fatalf("Gorro heard: %+v, %d", told, w.gorro.Saved("+2348031119092"))
	}
	now := payCard(t, tolu, card)
	if now["state"] != "paid" || !strings.Contains(toJSON(now["answer"]), "15,000") || now["pay"].(map[string]any)["payment"] != x["id"] || now["pay"].(map[string]any)["how"] != "wallet" {
		t.Fatalf("the card: %v", now)
	}
	btn := now["answer"].(map[string]any)["buttons"].([]any)[0].(map[string]any)
	oneCard(t, tolu.must(200, "POST", "/v1/me/app-buttons/"+btn["token"].(string), nil), "answer")
	n := 0
	for _, c := range appCards(t, tolu.must(200, "GET", "/v1/me/taskiem-chat", nil)) {
		if c["pay"] != nil {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d cards of one payment", n)
	}
	// The company's line is a sale, matched, and not left over.
	if got := w.count(t, `SELECT count(*) FROM money_entry_reasons r JOIN money_entries e ON e.id = r.entry_id WHERE e.tenant_id = $1 AND r.reason = 'sale' AND e.amount_kobo = 500000`, w.tenant); got != 1 {
		t.Fatalf("%d lines of the sale", got)
	}
	tolu.must(409, "POST", "/v1/me/payments", map[string]any{"app": map[string]any{"payment_id": payID(card)}})
	tolu.must(409, "POST", "/v1/me/app-requests/"+card["request"].(string)+"/cancel", nil)

	// The company's own key looks at it, and nobody else's.
	key := keyFor(t, w.owner, "", "app.answer")
	out := key.must(200, "GET", "/v1/app/payments/"+told[0].Payment, nil)
	if out["state"] != "paid" || out["answered_at"] == nil || out["ref"] != told[0].Ref {
		t.Fatalf("the payment: %v", out)
	}
	key.must(404, "GET", "/v1/app/payments/pay_01900000000070008000000000000abc", nil)
	keyFor(t, w.owner, "", "run.read").must(403, "GET", "/v1/app/payments/"+told[0].Payment, nil)
	other := w.world.tenant(t, "Other Ltd", "owner@other.test")
	keyFor(t, other, "", "app.answer").must(404, "GET", "/v1/app/payments/"+told[0].Payment, nil)
	if list := w.owner.must(200, "GET", "/v1/app/payments", nil); len(list["payments"].([]any)) != 1 || list["unanswered"] != 0.0 {
		t.Fatalf("the list: %v", list)
	}
}

// The done-when of phase A3: a server stopped between paid and told loses
// nothing, and the company hears of one payment once, however often it is
// told. Until then the card says so; and somebody looks at 15 minutes and
// at a day, and it is asked on.
func TestBusinessAppPaidUntilAnswered(t *testing.T) {
	w := newAppWorld(t)
	w.twoWay(t, "+2348031119094")
	tolu, _, _ := w.saver(t, "+2348031119095")
	w.gorro.Forget()
	card := save(t, tolu, 2000)
	id := payID(card)

	// Down from the moment it is paid; and once it does it, and the line is
	// cut before it answers.
	cut := false
	var numbers []string
	w.gorro.Behave(func(rw http.ResponseWriter, r *http.Request, q bizapps.Request) bool {
		if q.Kind != bizapps.KindPaid {
			return false
		}
		numbers = append(numbers, r.Header.Get(bizapps.HeaderRequest))
		if cut {
			w.gorro.Do(r.Header.Get(bizapps.HeaderRequest), q)
		}
		http.Error(rw, "down", http.StatusInternalServerError)
		return true
	})
	due := func(paidAgo string) {
		w.exec(t, `UPDATE app_payments SET tell_next_at = now(), paid_at = now() - $2::interval WHERE id = $1`, id, paidAgo)
		w.exec(t, `UPDATE app_connections SET ask_after = NULL, fails = 0`)
		w.round(t)
	}
	if p := w.paid(t, tolu, prepareApp(t, tolu, card)["id"].(string)); p["status"] != "paid" {
		t.Fatalf("paid: %v", p)
	}
	w.settle(t)
	if now := payCard(t, tolu, card); now["state"] != "telling" {
		t.Fatalf("just paid: %v", now)
	}
	// As a server that stopped with it claimed: nothing in its memory, and
	// the row is due again.
	due("2 minutes")
	if now := payCard(t, tolu, card); now["state"] != "checking" || !strings.Contains(now["words"].(string), "not pay twice") {
		t.Fatalf("after a minute: %v", now)
	}
	alerts := func() int {
		return w.count(t, `SELECT count(*) FROM app_payments WHERE id = $1 AND alerted_at IS NOT NULL`, id)
	}
	if alerts() != 0 {
		t.Fatal("its people were told too early")
	}
	cut = true
	due("16 minutes")
	cut = false
	due("17 minutes")
	if alerts() != 1 || w.count(t, `SELECT count(*) FROM app_payments WHERE id = $1 AND tell_next_at > now()`, id) != 1 {
		t.Fatal("its people were not told at 15 minutes")
	}
	if list := w.owner.must(200, "GET", "/v1/app/payments?open=1", nil); list["unanswered"] != 1.0 || !strings.Contains(toJSON(list), "why") {
		t.Fatalf("the list: %v", list)
	}
	w.gorro.Behave(nil)
	due("18 minutes")
	if now := payCard(t, tolu, card); now["state"] != "paid" || !strings.Contains(toJSON(now["answer"]), "12,000") {
		t.Fatalf("answered: %v", now)
	}
	for _, n := range numbers {
		if n != numbers[0] {
			t.Fatalf("told under different numbers: %v", numbers)
		}
	}
	if len(numbers) < 4 || len(w.gorro.Told()) != 1 || w.gorro.Saved("+2348031119095") != 12_000 {
		t.Fatalf("told %d times, done %d times: %d", len(numbers), len(w.gorro.Told()), w.gorro.Saved("+2348031119095"))
	}

	// A company that never answers: a day, and the person is sent to it.
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, q bizapps.Request) bool {
		if q.Kind != bizapps.KindPaid {
			return false
		}
		http.Error(rw, "down", http.StatusInternalServerError)
		return true
	})
	card = save(t, tolu, 1000)
	id = payID(card)
	w.paid(t, tolu, prepareApp(t, tolu, card)["id"].(string))
	w.settle(t)
	due("25 hours")
	if now := payCard(t, tolu, card); now["state"] != "checking" || !strings.Contains(now["words"].(string), "We keep asking") {
		t.Fatalf("after a day: %v", now)
	}
	if n := w.count(t, `SELECT count(*) FROM money_alarms WHERE kind = 'app_untold' AND ref = $1`, id); n != 1 {
		t.Fatalf("%d alarms", n)
	}
	// It may still answer, with its own key: the card says so.
	key := keyFor(t, w.owner, "", "app.answer")
	later := "/v1/app/answers/" + strings.ReplaceAll("req_"+card["request"].(string), "-", "")
	key.must(204, "POST", later, says("Saved. Sorry it took a day."))
	key.must(204, "POST", later, says("Saved. Sorry it took a day."))
	key.must(409, "POST", later, says("Something else"))
	if now := payCard(t, tolu, card); now["state"] != "paid" || !strings.Contains(toJSON(now["answer"]), "took a day") {
		t.Fatalf("answered late: %v", now)
	}
}

func says(s string) map[string]any {
	return map[string]any{"answer": map[string]any{"type": "text", "text": s}}
}

// Not now, too late, over the day's most, and an app that has no wallet or
// does not say it takes payments.
func TestBusinessAppPayRefused(t *testing.T) {
	w := newAppWorld(t)
	w.twoWay(t, "+2348031119096")
	tolu, _, _ := w.saver(t, "+2348031119097")
	w.gorro.Forget()

	card := save(t, tolu, 1000)
	ready := prepareApp(t, tolu, card)
	tolu.must(204, "POST", "/v1/me/app-requests/"+card["request"].(string)+"/cancel", nil)
	w.srv.WaitBackground()
	if len(w.gorro.NotNow()) != 1 || payCard(t, tolu, card)["state"] != "declined" {
		t.Fatalf("not now: %v %v", w.gorro.NotNow(), payCard(t, tolu, card))
	}
	tolu.must(409, "POST", "/v1/me/payments/"+ready["id"].(string)+"/confirm", map[string]any{"pin": fpPin})
	tolu.must(409, "POST", "/v1/me/app-requests/"+card["request"].(string)+"/cancel", nil)

	card = save(t, tolu, 1000)
	w.exec(t, `UPDATE app_payments SET until = now() - interval '1 second' WHERE id = $1`, payID(card))
	if e := tolu.must(409, "POST", "/v1/me/payments", map[string]any{"app": map[string]any{"payment_id": payID(card)}}); !strings.Contains(e["error"].(string), "Gorro") {
		t.Fatalf("too late: %v", e)
	}
	if s := payCard(t, tolu, card)["state"]; s != "expired" {
		t.Fatalf("too late: %v", s)
	}

	// The most in a day: said before the PIN, and held to when it was made
	// ready before it was lowered.
	if a := tolu.must(200, "GET", "/v1/me/apps/gorro", nil)["app"].(map[string]any); a["pays"] != true || a["day_limit_kobo"] != 5_000_000.0 {
		t.Fatalf("its page: %v", a)
	}
	card = save(t, tolu, 3000)
	ready = prepareApp(t, tolu, card)
	tolu.must(200, "PATCH", "/v1/me/apps/gorro", map[string]any{"day_limit_kobo": 200000})
	if e := tolu.must(409, "POST", "/v1/me/payments/"+ready["id"].(string)+"/confirm", map[string]any{"pin": fpPin}); e["code"] != "app_day_limit" {
		t.Fatalf("over the day's most: %v", e)
	}
	if e := tolu.must(409, "POST", "/v1/me/payments", map[string]any{"app": map[string]any{"payment_id": payID(card)}}); e["code"] != "app_day_limit" || !strings.Contains(e["error"].(string), "₦2,000") {
		t.Fatalf("over the day's most: %v", e)
	}
	small := save(t, tolu, 1500)
	if p := w.paid(t, tolu, prepareApp(t, tolu, small)["id"].(string)); p["status"] != "paid" {
		t.Fatalf("within it: %v", p)
	}
	if e := tolu.must(409, "POST", "/v1/me/payments", map[string]any{"app": map[string]any{"payment_id": payID(save(t, tolu, 600))}}); e["code"] != "app_day_limit" {
		t.Fatalf("with what it had today: %v", e)
	}

	// Removed: what it asked for is let go.
	left := save(t, tolu, 100)
	tolu.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	if s := payCard(t, tolu, left)["state"]; s != "cancelled" {
		t.Fatalf("its app removed: %v", s)
	}

	ada, _, _ := w.saver(t, "+2348031119098")
	w.exec(t, `UPDATE receive_money SET account_number = NULL WHERE tenant_id = $1`, w.tenant)
	askWith(t, ada, "save", map[string]any{"amount": 1000}, "trouble")
	if n := w.count(t, `SELECT count(*) FROM app_requests WHERE state = 'trouble' AND why LIKE '%no Taskiem wallet%'`); n != 1 {
		t.Fatal("the company is not told why")
	}
	if out := w.owner.must(200, "POST", "/v1/app/check", nil); !strings.Contains(toJSON(out), "/pays") {
		t.Fatalf("the check: %v", out)
	}
}

// Money sent back: once for each number the company gives it, never more
// than came, to the wallet that paid; waiting while there is too little.
func TestBusinessAppRefund(t *testing.T) {
	w := newAppWorld(t)
	w.twoWay(t, "+2348031119099")
	tolu, _, wallet := w.saver(t, "+2348031119100")
	w.gorro.Forget()
	key := keyFor(t, w.owner, "", "app.answer")
	card := save(t, tolu, 4000)
	path := "/v1/app/payments/pay_" + strings.ReplaceAll(payID(card), "-", "")
	key.must(409, "POST", path+"/refund", map[string]any{"ref": "back-1"})
	w.paid(t, tolu, prepareApp(t, tolu, card)["id"].(string))
	w.settle(t)
	w.round(t)
	had := w.sv.Balance(wallet)
	key.must(422, "POST", path+"/refund", map[string]any{"ref": ""})
	key.must(422, "POST", path+"/refund", map[string]any{"ref": "taskiem:1"})
	key.must(409, "POST", path+"/refund", map[string]any{"ref": "back-1", "amount_kobo": 400001})
	key.must(202, "POST", path+"/refund", map[string]any{"ref": "back-1", "amount_kobo": 100000})
	key.must(202, "POST", path+"/refund", map[string]any{"ref": "back-1", "amount_kobo": 100000})
	key.must(409, "POST", path+"/refund", map[string]any{"ref": "back-1", "amount_kobo": 5000})
	w.round(t)
	if d := w.sv.Balance(wallet) - had; d != 100000 {
		t.Fatalf("%d came back: %v", d, key.must(200, "GET", path, nil))
	}
	if b := payCard(t, tolu, card)["pay"].(map[string]any)["back_kobo"]; b != 100000.0 {
		t.Fatalf("the card: %v", b)
	}

	// Too little there: it waits, and goes once there is more.
	var own string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, w.tenant).Scan(&own); err != nil {
		t.Fatal(err)
	}
	w.sv.SetBalance(own, 1000)
	key.must(202, "POST", path+"/refund", map[string]any{"ref": "back-2"})
	w.round(t)
	if out := key.must(200, "GET", path, nil)["refunds"].([]any)[1].(map[string]any); out["state"] != "short" || out["amount_kobo"] != 300000.0 {
		t.Fatalf("too little: %v", out)
	}
	w.sv.SetBalance(own, 1_000_000)
	w.exec(t, `UPDATE app_payment_refunds SET next_at = now() WHERE state = 'short'`)
	w.round(t)
	if d := w.sv.Balance(wallet) - had; d != 400000 {
		t.Fatalf("%d came back in all", d)
	}
	key.must(409, "POST", path+"/refund", map[string]any{"ref": "back-3"})
	if n := w.count(t, `SELECT count(*) FROM money_entries WHERE tenant_id = $1 AND direction = 'out' AND kind = 'refund'`, w.tenant); n != 2 {
		t.Fatalf("%d lines of money back", n)
	}
}

// By bank transfer, into a number made for this one payment: counted when
// it comes, after its time too; and short, or twice, sent back.
func TestBusinessAppPayByTransfer(t *testing.T) {
	ctx := context.Background()
	w := newAppWorld(t)
	w.twoWay(t, "+2348031119101")
	tolu, _, wallet := w.saver(t, "+2348031119102")
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", Rails: &chatRails{}, MoneyLog: log}
	w.gorro.Forget()
	card := save(t, tolu, 2500)
	path := "/v1/me/app-payments/" + payID(card) + "/transfer"
	a := tolu.must(200, "POST", path, nil)
	if a["account_number"] == "" || a["amount_kobo"] != 250000.0 || tolu.must(200, "POST", path, nil)["account_number"] != a["account_number"] {
		t.Fatalf("the number: %v", a)
	}
	id := uuid.MustParse(payID(card))
	in := func(number string, kobo int64) {
		t.Helper()
		for range 2 { // heard twice is once
			if err := w.srv.AppReceived(ctx, w.tenant, id, invoicing.Received{PaymentID: number, Connection: "paystack/main", AmountKobo: kobo}); err != nil {
				t.Fatal(err)
			}
		}
		w.round(t)
	}
	had := w.sv.Balance(wallet)
	in("p-short", 100000)
	if s := payCard(t, tolu, card)["state"]; s != "asked" || w.sv.Balance(wallet)-had != 100000 {
		t.Fatalf("too little: %v, %d back", s, w.sv.Balance(wallet)-had)
	}
	w.exec(t, `UPDATE app_payments SET until = now() - interval '1 minute' WHERE id = $1`, payID(card))
	// This one the provider's own event tells, and matching finds.
	var number string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT payment_id FROM customer_invoice_accounts WHERE app_payment_id = $1`, id).Scan(&number); err != nil {
		t.Fatal(err)
	}
	kobo := int64(250000)
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{w.tenant}, func(tx pgx.Tx) error {
		_, _, err := log.RecordTx(ctx, tx, w.tenant, moneylog.Entry{Direction: "in", Kind: "payment", Status: "settled", Channel: "paystack/main", Reference: number, Event: "payment.received", AmountKobo: &kobo, Source: "event"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := (&matching.Matcher{Invoices: w.srv.Invoices, PII: w.env.Vault, AppPaid: w.srv.AppMoneyIn}).Tick(ctx); err != nil {
		t.Fatal(err)
	}
	w.round(t)
	if told := w.gorro.Told(); len(told) != 1 || !told[0].Late || payCard(t, tolu, card)["state"] != "paid" {
		t.Fatalf("after its time: %+v", told)
	}
	in("p-again", 250000)
	if told := w.gorro.Told(); len(told) != 1 || w.sv.Balance(wallet)-had != 350000 {
		t.Fatalf("twice: %+v, %d back", told, w.sv.Balance(wallet)-had)
	}
}
