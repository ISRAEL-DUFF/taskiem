package api_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/storefront"
	"github.com/israel-duff/taskiem/engine/totp"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// bell is the unread items of a person's bell under groups like group,
// newest first: "title | body | link".
func bell(t *testing.T, w *world, user uuid.UUID, group string) []string {
	t.Helper()
	rows, err := w.env.DB.Admin.Query(context.Background(), `SELECT title || ' | ' || body || ' | ' || COALESCE(link, '') FROM notifications WHERE user_id = $1 AND group_key LIKE $2 AND read_at IS NULL ORDER BY updated_at DESC, id DESC`, user, group)
	if err != nil {
		t.Fatal(err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sameList(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("%s:\n got %q\nwant %q", what, got, want)
	}
}

// Money that leaves a business is told to whoever may see its money and
// who asked for it: payments that went add up until they are read; one
// that did not go is its own, and reaches a phone that takes no money
// news; a list is told once, when all of it has ended.
func TestToldMoneyOut(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.LoginBurst = 1000
	fb := newFakeFirebase(t)
	w.srv.Push = firebaseSender(t, fb)
	owner := w.tenant(t, "Ada Foods", "ada@out.test")
	tenant := tenantIDNamed(t, w.world, "Ada Foods")
	owner.must(201, "PUT", "/v1/roles/payer", map[string]any{"permissions": []string{"money.pay"}})
	clerk := w.member(t, owner, "clerk@out.test", "payer")
	viewer := w.member(t, owner, "vic@out.test", "viewer")
	ada, chi, vic := userID(t, owner), userID(t, clerk), userID(t, viewer)
	sql := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	sql(`UPDATE users SET name = CASE id WHEN $1 THEN 'Ada Obi' ELSE 'Chi Eze' END WHERE id = ANY ($2)`, ada, []uuid.UUID{ada, chi})
	const token = "fGx1:APA91bH_ada-money-out-aaaaaaaaaaaa"
	phone := phoneSession(t, w, "ada@out.test")
	device := "/v1/me/push/" + drawsOn(t, phone, token)
	said := func() string { d := lastDrawn(t, fb, token); return fmt.Sprint(d["title"], ": ", d["body"]) }
	tell := func(want int) {
		t.Helper()
		if n, err := w.srv.TellMoneyOut(ctx); err != nil || n != want {
			t.Fatalf("told %d, want %d: %v", n, want, err)
		}
		pushSettle(t, w.srv)
	}
	pay := func(kobo int64, to string, by uuid.UUID, batch *uuid.UUID, personal bool) uuid.UUID {
		t.Helper()
		id := uuid.Must(uuid.NewV7())
		sql(`INSERT INTO payments (id, tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, status, prepared_by, batch_id, personal, provider_channel, run_id)
			VALUES ($1, $2, $3, 'GTBank', '058', '{}', '6789', $4, 'stock', 'sending', $5, $6, $7, 'iswallet/taskiem', gen_random_uuid())`, id, tenant, to, kobo, by.String(), batch, personal)
		return id
	}
	end := func(id uuid.UUID, status string) {
		t.Helper()
		sql(`UPDATE payments SET status = $2, finished_at = now() WHERE id = $1`, id, status)
	}

	first := pay(35_000_000, "DANGOTE STORES", chi, nil, false)
	end(first, "paid")
	tell(1)
	tell(0)
	if got := said(); got != "₦350,000 sent: To Dangote Stores · asked by Chi Eze" {
		t.Fatal(got)
	}
	if d := lastDrawn(t, fb, token); d["who"] != "Dangote Stores" || d["sign"] != "out" || d["kind"] != "orders" || !strings.Contains(fmt.Sprint(d["buttons"]), `"See receipt","link":"/payments/`+first.String()) {
		t.Errorf("drawn: %v", d)
	}
	// Who asked is not told they did; who may see money and not pay gets
	// Transactions.
	sameList(t, "who asked", bell(t, w.world, chi, "money_out:%"), "₦350,000 sent | To Dangote Stores | /payments/"+first.String())
	sameList(t, "a viewer", bell(t, w.world, vic, "money_out:%"), "₦350,000 sent | To Dangote Stores · asked by Chi Eze | /money/transactions")

	// Another before it is read: added up.
	end(pay(4_000_000, "Bola Ige", ada, nil, false), "paid")
	tell(1)
	if got := said(); !strings.HasPrefix(got, "2 payments sent: ₦390,000 in all since ") {
		t.Fatal(got)
	}

	// Not known yet, then paid: the same item says so.
	odd := pay(2_500_000, "Musa Bello", ada, nil, false)
	end(odd, "unknown")
	tell(1)
	if got := said(); got != "₦25,000 is not confirmed yet: To Musa Bello. Taskiem is checking with the bank. Don’t send it again." {
		t.Fatal(got)
	}
	end(odd, "paid")
	tell(1)
	sameList(t, "known now", bell(t, w.world, ada, "money_failed:%"), "₦25,000 sent | To Musa Bello | /payments/"+odd.String())

	// One that did not go reaches a phone that takes no money news; one
	// that went does not.
	phone.must(200, "PATCH", device, map[string]any{"kinds": []string{"business"}})
	n := len(fb.to(token))
	end(pay(100_000, "Bola Ige", ada, nil, false), "paid")
	tell(1)
	if got := len(fb.to(token)); got != n {
		t.Fatalf("money news sent to a phone that takes none: %d", got-n)
	}
	end(pay(8_000_000, "Bola Ige", ada, nil, false), "failed")
	tell(1)
	if got := said(); got != "₦80,000 was not sent: To Bola Ige. The bank did not accept it. The money is still in your wallet." {
		t.Fatal(got)
	}
	if d := lastDrawn(t, fb, token); d["sign"] != "not_sent" || d["who"] != nil {
		t.Errorf("drawn: %v", d)
	}
	// Not approved: who asked alone.
	end(pay(9_000_000, "Bola Ige", chi, nil, false), "rejected")
	tell(1)
	if got := bell(t, w.world, chi, "money_failed:%"); len(got) != 1 || !strings.HasPrefix(got[0], "₦90,000 was not sent | To Bola Ige. It was not approved. |") {
		t.Fatalf("not approved: %q", got)
	}
	// An owner's own: owners only.
	before := len(bell(t, w.world, vic, "%"))
	end(pay(700_000, "Ada Obi", ada, nil, true), "failed")
	tell(1)
	if got := bell(t, w.world, vic, "%"); len(got) != before {
		t.Fatalf("an owner's own payment told to others: %q", got)
	}

	// A list: nothing until all of it has ended, then one notice.
	list := func() uuid.UUID {
		id := uuid.Must(uuid.NewV7())
		sql(`INSERT INTO payment_batches (id, tenant_id, created_by, status) VALUES ($1, $2, $3, 'sent')`, id, tenant, ada.String())
		return id
	}
	phone.must(200, "PATCH", device, map[string]any{"kinds": []string{"orders"}})
	owner.must(200, "POST", "/v1/notifications/read", map[string]any{"all": true})
	b := list()
	x, y, z := pay(1_000_000, "Aa Bb", ada, &b, false), pay(2_000_000, "Cc Dd", ada, &b, false), pay(3_000_000, "Ee Ff", ada, &b, false)
	end(x, "paid")
	end(y, "paid")
	tell(0)
	end(z, "paid")
	tell(3)
	if got := said(); got != "3 payments sent: ₦60,000 in all" {
		t.Fatal(got)
	}
	b = list()
	x, y, z = pay(1_000_000, "Aa Bb", ada, &b, false), pay(2_000_000, "Cc Dd", ada, &b, false), pay(3_000_000, "Ee Ff", ada, &b, false)
	end(x, "paid")
	end(y, "failed")
	end(z, "failed")
	tell(3)
	if got := said(); got != "2 of 3 payments were not sent: ₦50,000. The money is still in your wallet." {
		t.Fatal(got)
	}
	if d := lastDrawn(t, fb, token); !strings.Contains(fmt.Sprint(d["buttons"]), `"See them","link":"/payments/batches/`+b.String()) {
		t.Errorf("drawn: %v", d)
	}
}

// A withdrawal to the business's own bank is told as money, in place of
// the bell's words on its run.
func TestToldWithdrawal(t *testing.T) {
	ctx := context.Background()
	w := newYouPayWorld(t)
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	id := uuid.MustParse(tenantOf(t, owner))
	ada := userID(t, owner)
	w.pin(t, ada)
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", map[string]any{"bank_code": "058", "bank_name": "GTBank", "account_number": "0123456789"})
	var wallet string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, id).Scan(&wallet); err != nil {
		t.Fatal(err)
	}
	w.sv.SetBalance(wallet, 100_000_000)
	withdraw := func(kobo int64, decision string) {
		t.Helper()
		run := owner.must(201, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": kobo, "pin": fpPin}, "Idempotency-Key", uuid.NewString())["run_id"].(string)
		w.env.Drain(t)
		var step, status string
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT step_id FROM approvals WHERE run_id = $1`, run).Scan(&step); err == nil {
			owner.do("POST", "/v1/approvals/"+run+"/"+step, map[string]any{"decision": decision})
			w.env.Drain(t)
		}
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM runs WHERE id = $1`, run).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{id}, func(tx pgx.Tx) error {
			told, err := api.MoneyRunEnded(ctx, tx, id, uuid.MustParse(run), status)
			if err == nil && !told {
				t.Errorf("%s: not told as money", status)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	withdraw(100_000, "approved")
	sameList(t, "went", bell(t, w.world, ada, "money_out:%"), "₦1,000 sent | To GTBank ••6789 | /money/transactions")
	w.sv.RefuseNextPayout("PROVIDER_REJECTED")
	withdraw(200_000, "approved")
	if got := bell(t, w.world, ada, "money_failed:%"); len(got) != 1 || !strings.HasPrefix(got[0], "₦2,000 was not sent | To GTBank ••6789. ") {
		t.Fatalf("refused: %q", got)
	}
	withdraw(70_000, "rejected")
	if got := bell(t, w.world, ada, "money_failed:%"); len(got) != 2 || got[0] != "₦700 was not sent | To GTBank ••6789. It was not approved. | /money/transactions" {
		t.Fatalf("said no to: %q", got)
	}
}

// At nine: bills due tomorrow and the ones that are late, once each, and
// invoices customers have not paid, the day after.
func TestToldDue(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = &linkRails{}
	seller, buyer, _, buyerID := linkedPair(t, w)
	sellerMe, buyerMe := userID(t, seller), userID(t, buyer)
	now := time.Now().In(storefront.Lagos)
	day := func(n int) string { return now.AddDate(0, 0, n).Format(time.DateOnly) }
	made := 0
	bill := func(customer map[string]any, kobo int64) string {
		t.Helper()
		made++
		x := seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": customer, "amount_kobo": kobo, "due_on": day(5)}, "Idempotency-Key", fmt.Sprint("d-", made))
		seller.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", fmt.Sprint("ds-", made))
		if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
			t.Fatal(err)
		}
		return x["number"].(string)
	}
	due := func(number string, n int) {
		t.Helper()
		for _, q := range []string{`UPDATE customer_invoices SET due_on = $2::date WHERE number = $1`, `UPDATE bills SET due_on = $2::date WHERE reference = $1`} {
			if _, err := w.env.DB.Admin.Exec(ctx, q, number, day(n)); err != nil {
				t.Fatal(err)
			}
		}
	}
	nine := time.Date(now.Year(), now.Month(), now.Day(), 9, 1, 0, 0, storefront.Lagos)
	tick := func(at time.Time, want int) {
		t.Helper()
		if n, err := w.srv.DueTick(ctx, at); err != nil || n != want {
			t.Fatalf("told %d, want %d: %v", n, want, err)
		}
	}
	linked := map[string]any{"name": "Ada's Kitchen", "key": "link:" + buyerID}
	first := bill(linked, 12_000_000)
	due(first, 1)
	tick(nine.Add(-2*time.Hour), 0)
	tick(nine.Add(6*time.Hour), 0)
	tick(nine, 1)
	tick(nine.Add(time.Minute), 0)
	billID := buyer.must(200, "GET", "/v1/bills/"+first, nil)["id"].(string)
	sameList(t, "due tomorrow", bell(t, w.world, buyerMe, "due:soon:%"), "₦120,000 is due tomorrow | To Dangote Stores | /bills/"+billID)

	// Late: the buyer hears it is, the seller that it is not paid.
	due(first, -1)
	tick(nine, 2)
	tick(nine, 0)
	sameList(t, "late", bell(t, w.world, buyerMe, "due:late:%"), "₦120,000 is late | To Dangote Stores. It was due yesterday. | /bills/"+billID)
	sameList(t, "not paid", bell(t, w.world, sellerMe, "due:owed:%"), "Ada's Kitchen has not paid ₦120,000 | It was due yesterday | /invoices/"+first)

	// Several: one notice each.
	a, b := bill(linked, 1_000_000), bill(map[string]any{"name": "Rivers Foods", "phone": "+2348031234567"}, 2_500_000)
	due(a, -1)
	due(b, -1)
	c, d := bill(linked, 3_000_000), bill(linked, 4_000_000)
	due(c, 1)
	due(d, 1)
	for _, u := range []*client{seller, buyer} {
		u.must(200, "POST", "/v1/notifications/read", map[string]any{"all": true})
	}
	tick(nine, 2)
	sameList(t, "several due", bell(t, w.world, buyerMe, "due:soon:%"), "2 bills are due tomorrow | ₦70,000 in all | /bills")
	sameList(t, "several not paid", bell(t, w.world, sellerMe, "due:owed:%"), "2 customers have not paid | ₦35,000 in all, due yesterday | /money/owed")
	// Fell due long ago: never told now.
	old := bill(linked, 5_000_000)
	due(old, -9)
	tick(nine, 0)
}

// A change to the account reaches the person's own side; their work in a
// business, its bell, and their own side when it ends.
func TestToldAccountAndWork(t *testing.T) {
	w := newWAWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.LoginBurst = 1000
	fb := newFakeFirebase(t)
	w.srv.Push = firebaseSender(t, fb)
	owner := w.tenant(t, "Rivers Foods", "ada@rivers.test")
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE users SET name = 'Ada Obi' WHERE email = 'ada@rivers.test'`); err != nil {
		t.Fatal(err)
	}
	w.member(t, owner, "bola@rivers.test", "viewer")
	phone := phoneSession(t, w, "bola@rivers.test")
	const token = "fGx1:APA91bH_bola-account-aaaaaaaaaaaaa"
	phone.must(200, "PUT", "/v1/me/push?side=you", map[string]any{"kind": "fcm", "token": token, "platform": "android", "draws": 1})
	drawsOn(t, phone, token)
	bola := userID(t, phone)
	said := func() string { d := lastDrawn(t, fb, token); return fmt.Sprint(d["title"], ": ", d["body"]) }

	// A phone only the business notifies hears of the account too, once.
	const work = "fGx1:APA91bH_bola-at-work-aaaaaaaaaaaaa"
	atWork := phoneSession(t, w, "bola@rivers.test")
	drawsOn(t, atWork, work)

	other := phoneSession(t, w, "bola@rivers.test")
	other.must(204, "POST", "/v1/me/password", map[string]any{"current_password": testPassword, "new_password": newPassword})
	pushSettle(t, w.srv)
	// The change signed this phone out: it is the one that must hear.
	if got := said(); !strings.HasPrefix(got, "Your password was changed: ") {
		t.Fatal(got)
	}
	if a, b := fb.to(token), fb.to(work); len(a) != 1 || len(b) != 1 || lastDrawn(t, fb, work)["title"] != "Your password was changed" {
		t.Fatalf("told %d and %d times", len(a), len(b))
	}
	if d := lastDrawn(t, fb, token); d["sign"] != "lock" || !strings.Contains(fmt.Sprint(d["buttons"]), `"Not me","link":"/you/settings/secure"`) {
		t.Errorf("drawn: %v", d)
	}

	anon := &client{t: t, base: w.base}
	phone = &client{t: t, base: w.base, token: anon.must(200, "POST", "/v1/auth/login", map[string]any{"email": "bola@rivers.test", "password": newPassword, "bearer": true,
		"device": map[string]any{"id": uuid.NewString(), "name": "Tecno Spark", "platform": "android"}})["token"].(string)}
	phone.must(200, "PUT", "/v1/me/push?side=you", map[string]any{"kind": "fcm", "token": token, "platform": "android", "draws": 1})
	drawsOn(t, phone, token)
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "bola@rivers.test", "roles": []string{"operator"}})
	pushSettle(t, w.srv)
	sameList(t, "another role", bell(t, w.world, bola, "work:%"), "Your role changed | You are now Operator and Viewer · changed by Ada Obi | ")
	if got := said(); got != "Your role changed: You are now Operator and Viewer · changed by Ada Obi" {
		t.Fatal(got)
	}
	member := "/v1/members/" + bola.String() + "/roles/"
	owner.must(204, "DELETE", member+"viewer", nil)
	pushSettle(t, w.srv)
	sameList(t, "one taken", bell(t, w.world, bola, "work:%"), "Your role changed | You are now an Operator · changed by Ada Obi | ")
	// A passkey added: told on the person's own side.
	addPasskeyWith(t, phone, "Phone", newPassword)
	pushSettle(t, w.srv)
	if got := said(); !strings.Contains(strings.ToLower(got), "passkey") {
		t.Fatal(got)
	}
	// Their last role: they no longer work there, and only their own side
	// can say so.
	owner.must(204, "DELETE", member+"operator", nil)
	pushSettle(t, w.srv)
	if d := lastDrawn(t, fb, token); d["title"] != "You no longer work in Rivers Foods" || d["body"] != "Removed by Ada Obi" || d["more"] != "Your own side stays as it is" || d["link"] != "/you" {
		t.Fatalf("removed: %v", d)
	}

	// Someone whose phone only the business tells: their number and their
	// authenticator are the account's too, and their last word there is
	// that they no longer work in it.
	w.member(t, owner, "chidi@rivers.test", "operator")
	only := phoneSession(t, w, "chidi@rivers.test")
	const onlyWork = "fGx1:APA91bH_chidi-at-work-aaaaaaaaaaa"
	drawsOn(t, only, onlyWork)
	last := func(want string) {
		t.Helper()
		pushSettle(t, w.srv)
		if got := lastDrawn(t, fb, onlyWork); got["title"] != want {
			t.Fatalf("told %q, want %q", got["title"], want)
		}
	}
	w.bind(t, only, "+2348010000301")
	last("A WhatsApp number was linked")
	w.bind(t, only, "+2348010000302")
	last("Your WhatsApp number was changed")
	only.must(204, "DELETE", "/v1/me/whatsapp", nil)
	last("Your WhatsApp number was removed")
	secret := only.must(200, "POST", "/v1/me/totp", map[string]any{"password": testPassword})["secret"].(string)
	code, _ := totp.Code(secret, totp.Step(time.Now()))
	only.must(204, "POST", "/v1/me/totp/confirm", map[string]any{"code": code})
	last("An authenticator app was added")
	chidi := userID(t, only)
	owner.must(204, "DELETE", "/v1/members/"+chidi.String()+"/roles/operator", nil)
	last("You no longer work in Rivers Foods")
	n := 0
	for _, m := range fb.to(onlyWork) {
		if dataOf(m)["title"] == "You no longer work in Rivers Foods" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("told %d times", n)
	}
	var left int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM push_subscriptions WHERE user_id = $1`, chidi).Scan(&left); err != nil || left != 0 {
		t.Fatalf("the business still tells their phone: %d %v", left, err)
	}
}

// A rating is told to those who handle orders: with the customer's name
// only when they wrote words, and never for which order; several unread
// are one, with their average.
func TestToldRatings(t *testing.T) {
	w := newRatingWorld(t)
	tolu, _ := w.personIn(t, "+2348031110061")
	bayo, _ := w.personIn(t, "+2348031110062")
	tChat, bChat := w.chatOf(t, tolu), w.chatOf(t, bayo)
	me := userID(t, w.owner)
	rate := func(c *client, chat, key string, stars int, words string) {
		t.Helper()
		ref := w.order(t, c, chat, key, "Jollof rice")
		w.delivered(t, ref)
		c.must(201, "POST", "/v1/me/chats/"+chat+"/ratings/"+ref, rateBody(stars, words))
		w.srv.WaitBackground()
	}
	rate(tolu, tChat, "t1", 5, "Very fast,\nand the food was still hot.")
	sameList(t, "with words", bell(t, w.world, me, "rating:%"), "5 stars from Tolu A. | “Very fast, and the food was still hot.” | /ratings")
	rate(bayo, bChat, "t2", 4, "")
	sameList(t, "joined", bell(t, w.world, me, "rating:%"), "2 new ratings | 4.5 stars on average | /ratings")
	w.owner.must(200, "POST", "/v1/notifications/read", map[string]any{"all": true})
	rate(bayo, bChat, "t3", 1, "")
	sameList(t, "stars alone", bell(t, w.world, me, "rating:%"), "1 star from a customer | Stars only, no words | /ratings")
}
