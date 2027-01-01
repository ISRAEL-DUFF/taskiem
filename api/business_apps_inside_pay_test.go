package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/bizapps"
)

// payingShop is a shop with a wallet and Gorro added, whose Chika may use
// Gorro and, when pays, pay.
func (w *appWorld) payingShop(t *testing.T, phone string, pays bool) (*beeShop, string) {
	t.Helper()
	b := w.shop(t, w.gorro.TwoWayDocument(), phone)
	w.gorro.Save(phone, 10_000)
	b.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "bee@bee.test", "bvn": "22212345678"})
	var wallet string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, b.id).Scan(&wallet); err != nil {
		t.Fatal(err)
	}
	w.pin(t, b.ownerID)
	w.pin(t, b.staffID)
	if pays {
		b.owner.must(201, "PUT", "/v1/roles/payer", map[string]any{"permissions": []string{"money.pay"}})
		w.exec(t, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'payer')`, b.id, b.staffID)
		b.owner.must(200, "PUT", "/v1/pay-limits/payer", map[string]any{"one_kobo": 5_000_000, "day_kobo": 10_000_000})
	}
	b.owner.must(200, "POST", "/v1/business/apps", map[string]any{"handle": "gorro", "sees": allSees, "people": []any{map[string]any{"id": b.staffID}}})
	w.gorro.Forget()
	return b, wallet
}

func shopSaves(t *testing.T, c *client, naira int) map[string]any {
	t.Helper()
	card := shopAsks(t, c, "save", map[string]any{"amount": naira}, "pay")
	if card["state"] != "asked" {
		t.Fatalf("asked to be paid: %v", card)
	}
	return card
}

// shopCard is a payment's card in someone's Taskiem chat of the business.
func shopCard(t *testing.T, c *client, pay string) map[string]any {
	t.Helper()
	for _, x := range appCards(t, c.must(200, "GET", "/v1/taskiem-chat", nil)) {
		if x["pay"] != nil && payID(x) == pay {
			return x
		}
	}
	t.Fatalf("no card of %s", pay)
	return nil
}

func shopPrepares(t *testing.T, c *client, card map[string]any) string {
	t.Helper()
	return c.must(201, "POST", "/v1/business/app-payments/"+payID(card)+"/pay", nil)["payment"].(map[string]any)["id"].(string)
}

// shopConfirms says yes to a payment with the PIN; how it stands.
func (w *appWorld) shopConfirms(t *testing.T, c *client, id string) string {
	t.Helper()
	p := c.must(202, "POST", "/v1/payments/"+id+"/confirm", map[string]any{"pin": fpPin})["payment"].(map[string]any)
	w.env.Drain(t)
	return p["status"].(string)
}

func (w *appWorld) shopApproves(t *testing.T, b *beeShop, id string) {
	t.Helper()
	var run uuid.UUID
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT run_id FROM payments WHERE id = $1`, id).Scan(&run); err != nil {
		t.Fatal(err)
	}
	if b.key == nil {
		b.key = addPasskey(t, b.owner, "Phone")
	}
	b.owner.must(200, "POST", "/v1/approvals/"+run.String()+"/approve", map[string]any{"decision": "approved",
		"passkey": b.key.Assert(options(t, b.owner, "approval.decide", run.String()+"/approve/approved")).JSON()})
	w.env.Drain(t)
}

// An owner pays from the shop's wallet, never their own; the company hears
// of it once, as of any payment, and may send it back there.
func TestBusinessAppInsidePay(t *testing.T) {
	w := newAppWorld(t)
	b, wallet := w.payingShop(t, "+2348031119311", false)
	had := w.sv.Balance(wallet)
	card := shopSaves(t, b.owner, 5000)
	pay := shopCard(t, b.owner, payID(card))["pay"].(map[string]any)
	if pay["shop"] != true || pay["may_pay"] != true || pay["from_wallet"] != true {
		t.Fatalf("offered: %v", pay)
	}
	id := shopPrepares(t, b.owner, card)
	if s := w.shopConfirms(t, b.owner, id); s != "sending" {
		t.Fatalf("an owner waits for nobody: %s", s)
	}
	w.settle(t)
	w.round(t)
	if d := had - w.sv.Balance(wallet); d != 500_000 {
		t.Fatalf("%d left the shop's wallet", d)
	}
	told := w.gorro.Told()
	if len(told) != 1 || told[0].AmountKobo != 500_000 || w.gorro.Saved(b.phone) != 15_000 {
		t.Fatalf("Gorro heard: %+v", told)
	}
	now := shopCard(t, b.owner, payID(card))
	if now["state"] != "paid" || !strings.Contains(toJSON(now["answer"]), "15,000") || now["pay"].(map[string]any)["paid_by"] == nil {
		t.Fatalf("the card: %v", now)
	}
	// Not twice.
	b.owner.must(409, "POST", "/v1/business/app-payments/"+payID(card)+"/pay", nil)

	keyFor(t, w.owner, "", "app.answer").must(202, "POST", "/v1/app/payments/"+told[0].Payment+"/refund", map[string]any{"ref": "back-1"})
	w.env.Drain(t)
	w.settle(t)
	w.round(t)
	w.settle(t)
	if w.sv.Balance(wallet) != had {
		t.Fatalf("sent back: %d of %d", w.sv.Balance(wallet), had)
	}
}

// Staff pay within the business's usual rules: the first payment to a
// company waits for an owner, who may be too late, and whoever sent it
// takes it back until then.
func TestBusinessAppInsidePayStaff(t *testing.T) {
	w := newAppWorld(t)
	b, wallet := w.payingShop(t, "+2348031119312", true)
	had := w.sv.Balance(wallet)

	// Taken back while it waits.
	card := shopSaves(t, b.staff, 1000)
	first := shopPrepares(t, b.staff, card)
	// One an owner approves is said yes to with a passkey, as any payment.
	if e := b.staff.must(403, "POST", "/v1/payments/"+first+"/confirm", map[string]any{"pin": fpPin}); e["code"] != "pin_passkey_only" {
		t.Fatalf("with the PIN: %v", e)
	}
	key := addPasskey(t, b.staff, "Phone")
	asks := func(id string) {
		t.Helper()
		if p := b.staff.must(202, "POST", "/v1/payments/"+id+"/confirm", map[string]any{"passkey": stepUp(t, b.staff, key, "money.pay", "payment:"+id)})["payment"].(map[string]any); p["status"] != "waiting_ok" {
			t.Fatalf("the first payment: %v", p)
		}
		w.env.Drain(t)
	}
	asks(first)
	now := shopCard(t, b.staff, payID(card))
	if now["state"] != "approval" || len(now["pay"].(map[string]any)["waits_for"].([]any)) != 1 {
		t.Fatalf("waiting: %v", now)
	}
	b.staff.must(204, "POST", "/v1/business/app-requests/"+card["request"].(string)+"/cancel", nil)
	w.env.Drain(t)
	w.srv.WaitBackground()
	if s := shopCard(t, b.staff, payID(card))["state"]; s != "declined" || w.sv.Balance(wallet) != had || len(w.gorro.NotNow()) != 1 {
		t.Fatalf("taken back: %v %v", s, w.gorro.NotNow())
	}

	if n := w.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'payment.cancel' AND target = $2`, b.id, first); n != 1 {
		t.Fatalf("taken back, kept %d times", n)
	}

	// Somebody else's yes is refused, and what was made ready stays.
	w.world.tenant(t, "Musa's own", "musa@bee.test")
	w.exec(t, `INSERT INTO memberships (tenant_id, user_id, role) SELECT $1, id, 'operator' FROM users WHERE email = 'musa@bee.test'`, b.id)
	w.exec(t, `DELETE FROM memberships WHERE user_id = (SELECT id FROM users WHERE email = 'musa@bee.test') AND tenant_id <> $1`, b.id)
	w.exec(t, `INSERT INTO business_app_people (tenant_id, app_id, user_id, added_by) SELECT $1, $2, id, 'x' FROM users WHERE email = 'musa@bee.test'`, b.id, w.tenant)
	card = shopSaves(t, b.staff, 700)
	kept := shopPrepares(t, b.staff, card)
	if st, e := w.login(t, "musa@bee.test", "correct horse battery").do("POST", "/v1/payments/"+kept+"/confirm", map[string]any{"pin": fpPin}); st < 400 {
		t.Fatalf("another's: %d %v", st, e)
	}
	if n := w.count(t, `SELECT count(*) FROM payments WHERE id = $1 AND status = 'prepared'`, kept); n != 1 {
		t.Fatal("another's yes dropped it")
	}

	// Approved after its time: nothing leaves.
	card = shopSaves(t, b.staff, 1000)
	id := shopPrepares(t, b.staff, card)
	asks(id)
	w.exec(t, `UPDATE app_payments SET until = now() - interval '1 second' WHERE id = $1`, payID(card))
	w.shopApproves(t, b, id)
	w.settle(t)
	if p := b.owner.must(200, "GET", "/v1/payments/"+id, nil)["payment"].(map[string]any); p["status"] != "failed" || !strings.Contains(toJSON(p), "after its time") || w.sv.Balance(wallet) != had {
		t.Fatalf("approved late: %v", p)
	}
	// Tried again by who sent it or an owner, as the app's own payment.
	b.staff.must(409, "POST", "/v1/payments/"+id+"/again", nil)
	w.exec(t, `UPDATE app_payments SET until = now() + interval '1 day' WHERE id = $1`, payID(card))
	again := b.staff.must(201, "POST", "/v1/payments/"+id+"/again", nil)["payment"].(map[string]any)
	if pays, _ := again["pays"].(map[string]any); again["status"] != "prepared" || again["id"] == id || pays["kind"] != "app" {
		t.Fatalf("again: %v", again)
	}

	// Approved in time: paid, and the one who asked sees by whom.
	card = shopSaves(t, b.staff, 1000)
	id = shopPrepares(t, b.staff, card)
	asks(id)
	w.shopApproves(t, b, id)
	w.settle(t)
	w.round(t)
	now = shopCard(t, b.staff, payID(card))
	x := now["pay"].(map[string]any)
	if now["state"] != "paid" || x["paid_by"] != "Chika Obi" || x["approved_by"] == nil || had-w.sv.Balance(wallet) != 100_000 || len(w.gorro.Told()) != 1 {
		t.Fatalf("approved: %v", now)
	}
	// A company paid before is paid at once, within the limit.
	if s := w.shopConfirms(t, b.staff, shopPrepares(t, b.staff, shopSaves(t, b.staff, 500))); s != "sending" {
		t.Fatalf("the next one: %s", s)
	}
}

// Staff who may not pay ask the owner, who pays from their own card of it.
// With no wallet to pay from, or one that cannot pay now, nothing goes by
// another way.
func TestBusinessAppInsideAskOwner(t *testing.T) {
	w := newAppWorld(t)
	b, wallet := w.payingShop(t, "+2348031119313", false)
	card := shopSaves(t, b.staff, 2000)
	path := "/v1/business/app-payments/" + payID(card)
	if p := shopCard(t, b.staff, payID(card))["pay"].(map[string]any); p["may_pay"] == true {
		t.Fatalf("offered to pay: %v", p)
	}
	b.staff.must(403, "POST", path+"/pay", nil)
	b.staff.must(204, "POST", path+"/ask-owner", nil)
	b.staff.must(429, "POST", path+"/ask-owner", nil)
	if n := w.count(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND user_id = $2 AND title = 'Chika Obi asks you to pay Gorro'`, b.id, b.ownerID); n != 1 {
		t.Fatalf("the owner was told %d times", n)
	}
	theirs := shopCard(t, b.owner, payID(card))
	if theirs["state"] != "asked" || theirs["pay"].(map[string]any)["asked_by"] != "Chika Obi" {
		t.Fatalf("the owner's card: %v", theirs)
	}
	had := w.sv.Balance(wallet)
	w.shopConfirms(t, b.owner, shopPrepares(t, b.owner, theirs))
	w.settle(t)
	w.round(t)
	if had-w.sv.Balance(wallet) != 200_000 || shopCard(t, b.staff, payID(card))["state"] != "paid" || shopCard(t, b.owner, payID(card))["state"] != "paid" {
		t.Fatal("paid by the owner")
	}

	// A workflow from before apps were paid wallet to wallet alone is never
	// what pays one: it would go on to the bank.
	card = shopSaves(t, b.owner, 2000)
	id := shopPrepares(t, b.owner, card)
	w.exec(t, `ALTER TABLE workflow_versions DISABLE TRIGGER USER`)
	w.exec(t, `UPDATE workflow_versions SET definition = replace(definition::text, 'no_bank', 'no_bonk')::jsonb WHERE tenant_id = $1`, b.id)
	if e := b.owner.must(409, "POST", "/v1/payments/"+id+"/confirm", map[string]any{"pin": fpPin}); e["code"] != "waiting_publish" {
		t.Fatalf("by the workflow from before: %v", e)
	}
	w.exec(t, `UPDATE workflow_versions SET definition = replace(definition::text, 'no_bonk', 'no_bank')::jsonb WHERE tenant_id = $1`, b.id)
	w.exec(t, `ALTER TABLE workflow_versions ENABLE TRIGGER USER`)

	card = shopSaves(t, b.owner, 2000)
	w.sv.SetBalance(wallet, 0)
	if st, e := b.owner.do("POST", "/v1/business/app-payments/"+payID(card)+"/pay", nil); st != 201 && e["code"] == nil {
		t.Fatalf("nothing in it: %d %v", st, e)
	}
	w.exec(t, `UPDATE connections SET status = 'disabled' WHERE tenant_id = $1`, b.id)
	if e := b.owner.must(409, "POST", "/v1/business/app-payments/"+payID(card)+"/pay", nil); e["code"] != "no_wallet" {
		t.Fatalf("no wallet: %v", e)
	}
}

// A repeated payment of a shop: staff ask, an owner agrees, and each one
// goes from the shop's wallet with nobody asked again, whoever owns it then.
func TestBusinessAppInsideRepeat(t *testing.T) {
	w := newRepeatWorld(t)
	b, wallet := w.payingShop(t, "+2348031119314", true)
	w.agree = &bizapps.AgreeAsk{Ref: "shop-1", RepeatTerms: monthly(300_000)}
	w.agree.Months = 5
	had := w.sv.Balance(wallet)
	card := shopAsks(t, b.staff, "save", map[string]any{"amount": 10}, "agree")
	path := "/v1/business/app-agreements/" + agreeID(card)
	shown := func(c *client) map[string]any {
		t.Helper()
		return c.must(200, "GET", path, nil)["agreement"].(map[string]any)
	}
	if g := shown(b.staff); g["shop"] != true || g["may_agree"] == true {
		t.Fatalf("for staff: %v", g)
	}
	b.staff.must(403, "POST", path+"/agree", map[string]any{"pin": fpPin})
	b.staff.must(204, "POST", path+"/ask-owner", nil)
	if !strings.Contains(toJSON(appCards(t, b.owner.must(200, "GET", "/v1/taskiem-chat", nil))), agreeID(card)) {
		t.Fatal("the owner has no card of it")
	}
	// Nor by the owner's own side, where it is not.
	b.owner.must(403, "POST", path+"/agree", nil)
	yes := map[string]any{"passkey": stepUp(t, b.owner, addPasskey(t, b.owner, "Phone"), "money.pay", "agreement:"+agreeID(card))}
	if g := b.owner.must(200, "POST", path+"/agree", yes)["agreement"].(map[string]any); g["state"] != "agreed" || g["may_agree"] != true {
		t.Fatalf("agreed: %v", g)
	}
	w.due(t)
	if d := had - w.sv.Balance(wallet); d != 300_000 {
		t.Fatalf("the first: %d", d)
	}
	next := w.day(1, 15, 9)
	w.at(t, next.AddDate(0, 0, -1))
	if n := w.count(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND user_id = $2 AND group_key LIKE 'app-repeat:%'`, b.id, b.ownerID); n != 1 {
		t.Fatalf("the owner was told %d times the day before", n)
	}
	g := shown(b.staff)
	if x := g["now"].(map[string]any); x["can_skip"] == true {
		t.Fatalf("staff may skip: %v", x)
	}
	skip := "/v1/business/app-agreement-payments/" + g["now"].(map[string]any)["id"].(string)
	b.staff.must(403, "POST", skip+"/skip", nil)
	b.owner.must(200, "POST", skip+"/skip", nil)
	b.owner.must(200, "POST", skip+"/unskip", nil)

	// The owner who agreed is one no more: it is the shop's, and goes on.
	w.exec(t, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'owner')`, b.id, b.staffID)
	w.exec(t, `DELETE FROM memberships WHERE tenant_id = $1 AND user_id = $2`, b.id, b.ownerID)
	w.at(t, next)
	if d := had - w.sv.Balance(wallet); d != 600_000 {
		t.Fatalf("on its day: %d", d)
	}
	if n := w.count(t, `SELECT count(*) FROM payments WHERE tenant_id = $1 AND status = 'waiting_ok'`, b.id); n != 0 {
		t.Fatalf("%d asked an owner again", n)
	}
	// Nor can they sign in any more: another owner's yes does.
	w.exec(t, `INSERT INTO memberships (tenant_id, user_id, role, created_at) VALUES ($1, $2, 'owner', now() - interval '1 year')`, b.id, b.ownerID)
	w.exec(t, `UPDATE users SET status = 'disabled' WHERE id = $1`, b.ownerID)
	next = w.day(1, 15, 9)
	w.at(t, next.AddDate(0, 0, -1))
	w.at(t, next)
	if d := had - w.sv.Balance(wallet); d != 900_000 {
		t.Fatalf("with an owner who cannot sign in: %d", d)
	}
	now := w.login(t, "chika@bee.test", "correct horse battery")
	if g := now.must(200, "POST", path+"/stop", nil)["agreement"].(map[string]any); g["state"] != "ended" {
		t.Fatalf("stopped: %v", g)
	}
	w.at(t, next.Add(31*24*time.Hour))
	if d := had - w.sv.Balance(wallet); d != 900_000 {
		t.Fatalf("after it was stopped: %d", d)
	}
}
