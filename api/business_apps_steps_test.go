package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/connectors/app"
	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
)

// stepsApp is Gorro with commands a workflow answers: one that asks
// Gorro's own system, one that asks for the Gorro PIN and gives it to that
// system, and one that asks the person to pay.
func stepsApp(t *testing.T) *appWorld {
	t.Helper()
	w := newAppWorld(t)
	if err := w.env.Registry.Register(app.New(w.srv)); err != nil {
		t.Fatal(err)
	}
	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@gorro.test", "bvn": "22212345678"})
	d := w.gorro.TwoWayDocument()
	add := func(name, answer, inputs, outputs, steps string) {
		t.Helper()
		wf := publishFlow(t, w.owner, `{"schema":"wd/v1","id":"wf_`+name+`","version":1,"name":"`+name+`","trigger":{"type":"manual"},"inputs":{"schema":{"type":"object","properties":{`+inputs+`}}},
			"outputs":[`+outputs+`],
			"tool":{"name":"`+name+`","command":"do-`+name+`","about":"Do `+name+`","for":"customers","answer":{"type":"text","text":"=outputs.said"}},"steps":[`+steps+`]}`)
		c := map[string]any{"name": name, "about": "Do " + name, "workflow": wf}
		d["commands"] = append(d["commands"].([]any), c)
	}
	said := func(expr string) string {
		return `{"name":"said","type":"string","title":"Said","description":"Said","public":true,"value":` + quoted(expr) + `}`
	}
	add("worth", "", ``, said(`='You have ' + string(int(steps.ask.output.data.naira))`),
		`{"id":"ask","type":"connector","connector":"app@1","action":"call","input":{"ask":"get-balance","reads":true}}`)
	add("take", "", `"amount":{"type":"number","title":"How much"}`,
		said(`=!steps.pin.output.given ? 'Nothing was taken' : steps.?took.output.ok.orValue(false) ? 'Left ' + string(int(steps.?took.output.data.left.orValue(0))) : steps.?took.output.?sorry.orValue('Not known')`),
		`{"id":"pin","type":"connector","connector":"app@1","action":"ask_pin","input":{"for":"='Withdraw ₦' + string(int(trigger.body.amount))"}},
		 {"id":"took","type":"connector","connector":"app@1","action":"call","needs":["pin"],"when":"=steps.pin.output.given","input":{"ask":"take","with":{"amount":"=trigger.body.amount"},"pin":"=steps.pin.output.pin"}}`)
	add("book", "", `"ref":{"type":"string","title":"Number"}`, said(`='Told ' + string(int(steps.?tell.output.data.naira.orValue(0)))`),
		`{"id":"pay","type":"connector","connector":"app@1","action":"ask_to_pay","input":{"amount_kobo":250000,"for":"Braids","ref":"=trigger.body.ref","wait":"1h"}},
		 {"id":"tell","type":"connector","connector":"app@1","action":"call","needs":["pay"],"when":"=steps.pay.output.paid","input":{"ask":"get-balance"}}`)
	add("fee", "", `"ref":{"type":"string","title":"Number"}`, said(`=steps.pay.output.paid ? 'Booked, ' + string(int(steps.pay.output.amount_kobo)) : 'Not booked: ' + steps.pay.output.status`),
		`{"id":"pay","type":"connector","connector":"app@1","action":"ask_to_pay","input":{"amount_kobo":250000,"for":"Braids, Saturday","ref":"=trigger.body.ref","wait":"1h"}}`)
	out := w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": 1})
	if p, _ := out["problems"].([]any); len(p) > 0 {
		t.Fatalf("problems: %v", p)
	}
	w.live(t)
	w.running(t)
	return w
}

func quoted(s string) string { raw, _ := json.Marshal(s); return string(raw) }

// yesApp says yes to what a command asks first.
func yesApp(t *testing.T, c *client, command string, in map[string]any, view string) map[string]any {
	t.Helper()
	card := askWith(t, c, command, in, "confirm")
	return onRequest(t, c, card, "confirm", nil, view)
}

// until reads a card in the chat until it is as wanted.
func (w *appWorld) until(t *testing.T, c *client, card map[string]any, what string, ok func(map[string]any) bool) map[string]any {
	t.Helper()
	var now map[string]any
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		if now = payCard(t, c, card); ok(now) {
			return now
		}
	}
	t.Fatalf("%s: %v", what, now)
	return nil
}

// paidRunning pays while the server is already running what is started.
func (w *appWorld) paidRunning(t *testing.T, c *client, id string) {
	t.Helper()
	p := w.paid(t, c, id)
	for end := time.Now().Add(20 * time.Second); p["status"] == "sending" && time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		p = c.must(200, "GET", "/v1/me/payments/"+id, nil)["payment"].(map[string]any)
	}
	if p["status"] != "paid" {
		t.Fatalf("paid: %v", p)
	}
}

func TestBusinessAppStepCall(t *testing.T) {
	w := stepsApp(t)
	tolu, _, _ := w.saver(t, "+2348031119201")
	w.gorro.Forget()
	c := askWith(t, tolu, "worth", nil, "answer") // it reads: no yes first
	if !strings.Contains(toJSON(c["answer"]), "You have 10000") {
		t.Fatalf("what its system said: %v", c)
	}
	seen, ids := w.gorro.Seen()
	if len(seen) != 1 || seen[0].Kind != bizapps.KindCall || seen[0].Command != "get-balance" || seen[0].Customer.Phone != "+2348031119201" || seen[0].First == "" || seen[0].First == ids[0] {
		t.Fatalf("what Gorro heard: %+v %v", seen, ids)
	}
	// The company sees what was asked, and the person's list has their
	// command alone.
	if got := toJSON(w.owner.must(200, "GET", "/v1/app/requests", nil)); !strings.Contains(got, `"call"`) {
		t.Fatalf("the company's list: %s", got)
	}
	if n := w.count(t, `SELECT count(*) FROM app_requests WHERE tenant_id = $1 AND kind = 'call' AND state = 'done'`, w.tenant); n != 1 {
		t.Fatalf("%d kept", n)
	}
}

func TestBusinessAppStepPIN(t *testing.T) {
	w := stepsApp(t)
	tolu, _, _ := w.saver(t, "+2348031119202")
	card := yesApp(t, tolu, "take", map[string]any{"amount": 3000}, "pin")
	if !strings.Contains(toJSON(card["pin"]), "Withdraw ₦3000") {
		t.Fatalf("what it is for: %v", card)
	}
	// Locked for something else, it does not go through.
	other, err := bizapps.LockPIN("4821", w.gorro.PINKey(), bizapps.RequestID(uuid.New(), false))
	if err != nil {
		t.Fatal(err)
	}
	tolu.must(422, "POST", "/v1/me/app-requests/"+card["request"].(string)+"/pin", map[string]any{"pin": other})
	pin := lockFor(t, w, card, "4821")
	done := onRequest(t, tolu, card, "pin", map[string]any{"pin": pin}, "answer")
	if !strings.Contains(toJSON(done["answer"]), "Left 7000") || w.gorro.Taken() != 3000 {
		t.Fatalf("taken: %v, %d", done, w.gorro.Taken())
	}
	if n := w.count(t, `SELECT count(*) FROM app_requests WHERE tenant_id = $1 AND (input::text LIKE '%4821%' OR needs::text LIKE '%4821%')`, w.tenant); n != 0 {
		t.Fatal("the PIN was kept")
	}

	// A wrong one: Gorro says so.
	card = yesApp(t, tolu, "take", map[string]any{"amount": 100}, "pin")
	done = onRequest(t, tolu, card, "pin", map[string]any{"pin": lockFor(t, w, card, "0000")}, "answer")
	if !strings.Contains(toJSON(done), "not your Gorro PIN") {
		t.Fatalf("a wrong PIN: %v", done)
	}
	// Not given: the workflow goes on, knowing it.
	card = yesApp(t, tolu, "take", map[string]any{"amount": 100}, "pin")
	tolu.must(204, "POST", "/v1/me/app-requests/"+card["request"].(string)+"/cancel", nil)
	if payCard(t, tolu, card)["state"] != "cancelled" || w.gorro.Taken() != 3000 {
		t.Fatalf("cancelled: %v", payCard(t, tolu, card))
	}
}

func TestBusinessAppStepPay(t *testing.T) {
	w := stepsApp(t)
	tolu, _, wallet := w.saver(t, "+2348031119203")
	w.gorro.Forget()
	card := yesApp(t, tolu, "fee", map[string]any{"ref": "BK-1"}, "pay")
	if p := card["pay"].(map[string]any); card["state"] != "asked" || p["amount_kobo"] != 250000.0 || p["for"] != "Braids, Saturday" {
		t.Fatalf("asked: %v", card)
	}
	had := w.sv.Balance(wallet)
	w.paidRunning(t, tolu, prepareApp(t, tolu, card)["id"].(string))
	w.settle(t)
	w.round(t)
	w.until(t, tolu, card, "the workflow's answer", func(c map[string]any) bool {
		return c["state"] == "paid" && strings.Contains(toJSON(c["answer"]), "Booked, 250000")
	})
	if d := had - w.sv.Balance(wallet); d != 250000 {
		t.Fatalf("%d left the wallet", d)
	}
	// Its own system is not told: the workflow is.
	if len(w.gorro.Told()) != 0 {
		t.Fatalf("told: %v", w.gorro.Told())
	}

	// Not now: the workflow hears it, and nothing is taken.
	card = yesApp(t, tolu, "fee", map[string]any{"ref": "BK-2"}, "pay")
	tolu.must(204, "POST", "/v1/me/app-requests/"+card["request"].(string)+"/cancel", nil)
	if n := w.count(t, `SELECT count(*) FROM app_payments WHERE tenant_id = $1 AND ref = 'BK-2' AND state = 'declined'`, w.tenant); n != 1 {
		t.Fatalf("said not now: %d", n)
	}
	// The same number of the business's again is not paid twice.
	card = askWith(t, tolu, "fee", map[string]any{"ref": "BK-1"}, "confirm")
	onRequest(t, tolu, card, "confirm", nil, "trouble")
}

// A transfer that comes once the workflow stopped waiting goes back:
// nothing is to be given for it any more.
func TestBusinessAppStepPaidLate(t *testing.T) {
	w := stepsApp(t)
	tolu, _, wallet := w.saver(t, "+2348031119204")
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", Rails: &chatRails{}, MoneyLog: &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}}
	card := yesApp(t, tolu, "fee", map[string]any{"ref": "BK-9"}, "pay")
	tolu.must(200, "POST", "/v1/me/app-payments/"+payID(card)+"/transfer", nil)
	w.exec(t, `UPDATE app_payments SET until = now() - interval '5 minutes' WHERE id = $1`, payID(card))
	had := w.sv.Balance(wallet)
	if err := w.srv.AppReceived(context.Background(), w.tenant, uuid.MustParse(payID(card)), invoicing.Received{PaymentID: "p-late", Connection: "paystack/main", AmountKobo: 250000}); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(20 * time.Second); w.sv.Balance(wallet)-had != 250000 && time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		w.round(t)
	}
	if n := w.count(t, `SELECT count(*) FROM app_payment_refunds WHERE tenant_id = $1 AND reason = 'late'`, w.tenant); n != 1 || w.sv.Balance(wallet)-had != 250000 {
		t.Fatalf("%d sent back, %d", n, w.sv.Balance(wallet)-had)
	}
	if s := payCard(t, tolu, card)["state"]; s != "expired" {
		t.Fatalf("the card: %v", s)
	}
}

// Once the workflow that asked has stopped, nothing is to be given for the
// payment: it is not to be paid any more, and a transfer on its way goes
// back, with why on the card.
func TestBusinessAppStepPayRunStopped(t *testing.T) {
	w := stepsApp(t)
	tolu, _, wallet := w.saver(t, "+2348031119205")
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test", Rails: &chatRails{}, MoneyLog: &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault}}
	card := yesApp(t, tolu, "fee", map[string]any{"ref": "BK-7"}, "pay")
	acc := tolu.must(200, "POST", "/v1/me/app-payments/"+payID(card)+"/transfer", nil)
	if at, err := time.Parse(time.RFC3339, acc["expires_at"].(string)); err != nil || at.After(time.Now().Add(61*time.Minute)) {
		t.Fatalf("a number that outlives the payment: %v", acc)
	}
	var run uuid.UUID
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT run_id FROM app_payments WHERE id = $1`, payID(card)).Scan(&run); err != nil {
		t.Fatal(err)
	}
	w.owner.do("POST", "/v1/runs/"+run.String()+"/cancel", nil)
	w.until(t, tolu, card, "over", func(c map[string]any) bool { return c["state"] == "expired" })
	if code, out := tolu.do("POST", "/v1/me/payments/prepare", map[string]any{"app_payment": payID(card)}); code < 400 {
		t.Fatalf("still payable: %v", out)
	}
	had := w.sv.Balance(wallet)
	if err := w.srv.AppReceived(context.Background(), w.tenant, uuid.MustParse(payID(card)), invoicing.Received{PaymentID: "p-stopped", Connection: "paystack/main", AmountKobo: 250000}); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(20 * time.Second); w.sv.Balance(wallet)-had != 250000 && time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		w.round(t)
	}
	now := w.until(t, tolu, card, "sent back", func(c map[string]any) bool { return strings.Contains(toJSON(c["note"]), "went back to your wallet") })
	if now["state"] != "expired" || w.sv.Balance(wallet)-had != 250000 || !strings.Contains(now["note"].(string), "too late") {
		t.Fatalf("sent back: %v", now)
	}
}

// Paid, the business's own system is told whatever happens after: it was
// down for a moment, and the person removed the app meanwhile.
func TestBusinessAppStepToldAfterRemoved(t *testing.T) {
	w := stepsApp(t)
	tolu, _, _ := w.saver(t, "+2348031119206")
	card := yesApp(t, tolu, "book", map[string]any{"ref": "BK-8"}, "pay")
	w.gorro.Behave(func(rw http.ResponseWriter, _ *http.Request, q bizapps.Request) bool {
		if q.Kind == bizapps.KindCall {
			rw.WriteHeader(http.StatusServiceUnavailable)
			return true
		}
		return false
	})
	w.gorro.Forget()
	w.paidRunning(t, tolu, prepareApp(t, tolu, card)["id"].(string))
	calls := func() (n int, last bizapps.Request) {
		seen, _ := w.gorro.Seen()
		for _, q := range seen {
			if q.Kind == bizapps.KindCall {
				n, last = n+1, q
			}
		}
		return n, last
	}
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		w.round(t)
		if w.count(t, `SELECT count(*) FROM app_requests WHERE tenant_id = $1 AND kind = 'call'`, w.tenant) > 0 {
			break
		}
	}
	tolu.must(204, "DELETE", "/v1/me/apps/gorro", nil)
	w.gorro.Behave(nil)
	w.gorro.Forget()
	for end := time.Now().Add(40 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		if n, q := calls(); n > 0 {
			// Its own number for them, and nothing they no longer share.
			if q.Customer.ID == "" || q.Customer.Phone != "" || q.Customer.Name != "" {
				t.Fatalf("who Gorro was told of: %+v", q.Customer)
			}
			return
		}
	}
	t.Fatal("paid, and Gorro was never told")
}

// A workflow with the app's steps is the app's alone: it is not offered,
// nor started, in the business's own chat, where nothing could answer it.
func TestBusinessAppStepsNotInChats(t *testing.T) {
	w := stepsApp(t)
	tolu, _, _ := w.saver(t, "+2348031119207")
	withChatLinks(w.world)
	code := w.owner.must(200, "GET", "/v1/customers/chat-link", nil)["code"]
	id := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"code": code})["id"].(string)
	if got := toJSON(tolu.must(200, "GET", "/v1/me/chats/"+id+"/tools", nil)); strings.Contains(got, "do-worth") || strings.Contains(got, "do-fee") {
		t.Fatalf("offered: %s", got)
	}
	if st, out := tolu.do("POST", "/v1/me/chats/"+id+"/tools/do-worth/start", map[string]any{"input": map[string]any{}}); st < 400 || st >= 500 {
		t.Fatalf("started: %d %v", st, out)
	}
}

// What an app has not said it does, its workflows may not do: said before
// it is published.
func TestBusinessAppStepProblems(t *testing.T) {
	w := stepsApp(t)
	got := w.owner.must(200, "GET", "/v1/app", nil)
	d := got["document"].(map[string]any)
	delete(d, "pin")
	delete(d, "pays")
	delete(d, "accounts")
	out := toJSON(w.owner.must(200, "PUT", "/v1/app", map[string]any{"document": d, "rev": got["rev"]})["problems"])
	for _, s := range []string{"asks for your customers' PIN", "asks people to pay"} {
		if !strings.Contains(out, s) {
			t.Errorf("%q is not said: %s", s, out)
		}
	}
	// In a workflow nobody's command starts, the step is refused as it is
	// saved.
	bad := w.owner.must(200, "POST", "/v1/validate", map[string]any{"definition": map[string]any{"schema": "wd/v1", "id": "wf_x", "version": 1, "name": "X", "trigger": map[string]any{"type": "manual"},
		"steps": []any{map[string]any{"id": "pin", "type": "connector", "connector": "app@1", "action": "ask_pin", "input": map[string]any{"for": "X"}}}}})
	if bad["valid"] != false || !strings.Contains(toJSON(bad), "only in a tool for customers") {
		t.Fatalf("outside an app: %v", bad)
	}
}
