package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
)

// Money into a business's Taskiem wallet is told to whoever may see its
// money, once a deposit, with who paid; more before it is read adds up.
func TestPushDeposits(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.LoginBurst = 1000
	fb := newFakeFirebase(t)
	w.srv.Push = firebaseSender(t, fb)
	owner := w.tenant(t, "Ada Foods", "ada@adafoods.test")
	tenant := tenantIDNamed(t, w.world, "Ada Foods")
	log := &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}
	m := &matching.Matcher{Invoices: &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, MoneyLog: log}, PII: w.env.Vault, Considered: w.srv.MoneyInConsidered}
	const token = "fGx1:APA91bH_ada-deposits-aaaaaaaaaaaa"
	drawsOn(t, phoneSession(t, w, "ada@adafoods.test"), token)
	came := func(connection, id string, kobo int64, payer string) {
		t.Helper()
		c := strings.Split(connection, "/")
		if _, err := log.RecordEvent(ctx, tenant, "prod", c[0], c[1], "virtual_account.credited", map[string]any{"credit_id": id, "reference": "VA-1", "amount_kobo": kobo, "payer_name": payer}); err != nil {
			t.Fatal(err)
		}
		if err := m.Tick(ctx); err != nil {
			t.Fatal(err)
		}
		pushSettle(t, w.srv)
	}
	said := func() string { d := lastDrawn(t, fb, token); return fmt.Sprint(d["title"], ": ", d["body"]) }

	came("iswallet/taskiem", "C-1", 8_400_000, "RIVERS FOODS")
	if got := said(); got != "₦84,000 received: From Rivers Foods" {
		t.Fatal(got)
	}
	if d := lastDrawn(t, fb, token); d["sign"] != "in" || d["in"] != "Ada Foods" || d["who"] != "Rivers Foods" || d["kind"] != "orders" {
		t.Errorf("drawn: %v", d)
	}
	// The payer is kept out of the bell and the queue.
	var kept int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM notifications n WHERE n::text ILIKE '%rivers%') + (SELECT count(*) FROM push_outbox p WHERE p::text ILIKE '%rivers%')`).Scan(&kept); err != nil || kept != 0 {
		t.Fatalf("the payer kept in the clear: %d %v", kept, err)
	}
	// Looked at again: told once.
	var entry uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM money_entries WHERE credit_id = 'C-1'`).Scan(&entry); err != nil {
		t.Fatal(err)
	}
	w.srv.MoneyInConsidered(ctx, tenant, entry)
	pushSettle(t, w.srv)
	if n := len(fb.to(token)); n != 1 {
		t.Fatalf("told %d times", n)
	}
	// Another, unread still: one notice, added up.
	came("iswallet/taskiem", "C-2", 13_000_000, "BOLA ADE")
	if got := said(); !strings.HasPrefix(got, "2 payments received: ₦214,000 in all since ") {
		t.Fatal(got)
	}
	// Money elsewhere is not in the wallet: not told.
	came("paystack/main", "C-3", 500_000, "BOLA ADE")
	if n := len(fb.to(token)); n != 2 {
		t.Fatalf("money on Paystack told: %d", n)
	}
	// Read: the next starts again.
	owner.must(200, "POST", "/v1/notifications/read", map[string]any{"all": true})
	came("iswallet/taskiem", "C-4", 100_000, "")
	if got := said(); got != "₦1,000 received: Into your Taskiem wallet" {
		t.Fatal(got)
	}
}

// A sign-in on a device they have not signed in on is told to a person's
// other phones, once; "Not me" opens the page that signs the others out.
func TestPushNewSignin(t *testing.T) {
	w := newWAWorld(t)
	w.srv.LoginBurst = 1000
	fb := newFakeFirebase(t)
	w.srv.Push = firebaseSender(t, fb)
	w.tenant(t, "Ada Foods", "ada@adafoods.test")
	const token = "fGx1:APA91bH_ada-signins-aaaaaaaaaaaaa"
	device := func(id, name string) *client {
		t.Helper()
		anon := &client{t: t, base: w.base}
		s := anon.must(200, "POST", "/v1/auth/login", map[string]any{"email": "ada@adafoods.test", "password": testPassword, "bearer": true,
			"device": map[string]any{"id": id, "name": name, "platform": "android"}})
		pushSettle(t, w.srv)
		return &client{t: t, base: w.base, token: s["token"].(string)}
	}
	// Taskiem on a phone takes the pushes of the person's own side too.
	onYou := func(c *client) {
		t.Helper()
		c.must(200, "PUT", "/v1/me/push?side=you", map[string]any{"kind": "fcm", "token": token, "platform": "android", "draws": 1})
	}
	mine, other := uuid.NewString(), uuid.NewString()
	phone := device(mine, "Tecno Spark")
	onYou(phone)
	device(mine, "Tecno Spark")
	if n := len(fb.to(token)); n != 0 {
		t.Fatalf("their own phone again: %d", n)
	}
	phone = device(mine, "Tecno Spark")
	onYou(phone)
	stranger := device(other, "Infinix Hot")
	d := lastDrawn(t, fb, token)
	if d["title"] != "New sign-in to your account" || !strings.HasPrefix(fmt.Sprint(d["body"]), "Infinix Hot, ") || d["sign"] != "lock" ||
		!strings.Contains(fmt.Sprint(d["buttons"]), `"Not me","link":"/you/settings/secure"`) {
		t.Fatalf("a new phone: %v", d)
	}
	device(other, "Infinix Hot")
	if n := len(fb.to(token)); n != 1 {
		t.Fatalf("told again: %d", n)
	}
	stranger = device(other, "Infinix Hot")
	if out := phone.must(200, "POST", "/v1/me/sign-out-others", nil); out["signed_out"].(float64) < 1 {
		t.Fatalf("signed out: %v", out)
	}
	phone.must(200, "GET", "/v1/me", nil)
	if st, _ := stranger.do("GET", "/v1/me", nil); st != 401 {
		t.Fatalf("the other phone still in: %d", st)
	}
}
