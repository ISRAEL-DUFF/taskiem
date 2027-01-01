package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

// Staff look inside one part of a business only when its owner says yes, for
// a day, and the business sees each thing they opened (decision 0084).
func TestLookInside(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.Ops = &api.OpsSettings{}
	w.srv.PublicURL = "https://app.taskiem.test"
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test"}
	mail := mailWorld(t, w.world)
	const mama = "+2348010000077"
	w.bind(t, w.owner, mama)
	admin := w.member(t, w.owner, "admin@mamas.test", "admin")

	// A customer writes, orders and is billed.
	tolu, _ := w.personIn(t, "+2348031120031")
	id := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz})["id"].(string)
	tolu.must(201, "POST", "/v1/me/chats/"+id+"/messages", map[string]any{"text": "I paid into 0123456789, call me on 08031120031. My PIN is 4821"})
	var item string
	for _, x := range tolu.must(200, "GET", "/v1/me/chats/"+id+"/shop", nil)["items"].([]any) {
		item = x.(map[string]any)["id"].(string)
	}
	ref := tolu.must(201, "POST", "/v1/me/chats/"+id+"/orders", map[string]any{"lines": []any{map[string]any{"item_id": item, "quantity": 2}},
		"fulfilment": "delivery", "zone": "Yaba", "address": "12 Herbert Macaulay Way"}, "Idempotency-Key", "d1")["order"].(map[string]any)["reference"].(string)
	if err := w.srv.Orders.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	inv := w.owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Kunle Bello", "phone": "+2348031120099"},
		"lines": []map[string]any{{"description": "Rice, 50kg", "quantity": 1, "unit_kobo": 8500000}}, "due_on": "2099-01-31"}, "Idempotency-Key", "b-1")["number"].(string)

	sup, sk := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	eng, ek := enrolOperator(t, w.world, "eng@taskiem.test", ops.Engineer)
	fin, _ := enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	base := "/v1/ops/tenants/" + w.biz.String()
	ask := func(c *opsClient, k *webauthntest.Authenticator, want int, part string) map[string]any {
		t.Helper()
		return c.must(want, "POST", base+"/access", map[string]any{"part": part, "reason": "case 12: her order was not sent, she wrote from 08031120031", "step_up": c.stepUp(k, "ops.inside.ask", w.biz.String()+"/"+part)})
	}
	state := func(id string) map[string]any {
		t.Helper()
		for _, x := range w.owner.must(200, "GET", "/v1/support-access", nil)["access"].([]any) {
			if m := x.(map[string]any); m["id"] == id {
				return m
			}
		}
		t.Fatalf("the owner does not see %s", id)
		return nil
	}

	// Nothing opens before the owner is asked, and asking needs the passkey.
	fin.must(403, "GET", base+"/access", nil)
	sup.must(403, "GET", base+"/inside/orders", nil)
	sup.must(403, "POST", base+"/access", map[string]any{"part": "orders", "reason": "x"})
	ask(sup, sk, 422, "wallet")
	// She has not written for a day: a template with the page's link; then
	// the words themselves, with the buttons.
	before := len(w.graph.Sent(mama))
	first := ask(sup, sk, 201, "orders")["id"].(string)
	ask(sup, sk, 409, "orders")
	w.srv.WaitBackground()
	sent := w.graph.Sent(mama)[before:]
	if len(sent) != 1 || !strings.Contains(sent[0].Text, "https://app.taskiem.test/support-access?business=") {
		t.Fatalf("the owner is asked: %+v", sent)
	}
	sup.must(204, "POST", base+"/access/"+first+"/end", nil)
	w.say(t, mama, "hi")
	before = len(w.graph.Sent(mama))
	first = ask(sup, sk, 201, "orders")["id"].(string)
	w.srv.WaitBackground()
	if sent = w.graph.Sent(mama)[before:]; len(sent) != 1 || !strings.Contains(sent[0].Text, "case 12: her order was not sent, she wrote from 08031120031") || len(sent[0].Buttons) != 2 || sent[0].Buttons[0].ID != "access:yes:"+first {
		t.Fatalf("the owner is asked in the chat: %+v", sent)
	}
	sup.must(403, "GET", base+"/inside/orders", nil)

	// Only an owner answers.
	admin.must(403, "GET", "/v1/support-access", nil)
	admin.must(403, "POST", "/v1/support-access/"+first+"/allow", nil)
	other := w.tenant(t, "Beta", "beta@beta.test")
	other.must(404, "POST", "/v1/support-access/"+first+"/allow", nil)
	other.must(200, "GET", "/v1/support-access", nil)
	mails := len(mail.all())
	if got := w.press(t, mama, "access:yes:"+first); len(got) != 1 || !strings.Contains(got[0].Text, "can look until") || !strings.HasPrefix(got[0].Text, "[") {
		t.Fatalf("yes: %+v", got)
	}
	if got := sentTo(t, w.world, mail, mails, "sup@taskiem.test"); len(got) != 1 || !strings.Contains(got[0], "said yes") {
		t.Errorf("staff told: %v", got)
	}
	if got := w.press(t, mama, "access:no:"+first); len(got) != 1 || !strings.Contains(got[0].Text, "answered already") {
		t.Errorf("answered twice: %+v", got)
	}
	if got := w.press(t, mama, "access:yes:"+uuid.NewString()); len(got) != 1 || !strings.Contains(got[0].Text, "answered already") {
		t.Errorf("one that is not there: %+v", got)
	}

	// The one who asked opens that part, and no other; nobody else does.
	list := sup.must(200, "GET", base+"/inside/orders", nil)["inside"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["id"] != ref {
		t.Fatalf("orders: %v", list)
	}
	raw, _ := json.Marshal(sup.must(200, "GET", base+"/inside/orders/"+ref, nil)["inside"])
	for _, want := range []string{"12 Herbert Macaulay Way", "+2348031120031", "2 × "} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the order lacks %q: %s", want, raw)
		}
	}
	sup.must(404, "GET", base+"/inside/orders/AK-NOPE", nil)
	sup.must(403, "GET", base+"/inside/messages", nil)
	sup.must(404, "GET", base+"/inside/wallet", nil)
	eng.must(403, "GET", base+"/inside/orders", nil)

	// The owner sees each thing opened, and it is in the business's log.
	v := state(first)
	looks := v["looks"].([]any)
	if v["state"] != "open" || len(looks) != 2 || looks[0].(map[string]any)["item"] != ref || looks[1].(map[string]any)["item"] != "" {
		t.Errorf("what was opened: %v", v)
	}
	var n int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'staff.inside.look' AND target = $2 AND actor_id = 'operator:sup@taskiem.test'`, w.biz, first).Scan(&n); err != nil || n != 2 {
		t.Errorf("%d looks in the log: %v", n, err)
	}

	// The owner ends it: the next page is refused.
	w.owner.must(200, "POST", "/v1/support-access/"+first+"/end", nil)
	w.owner.must(409, "POST", "/v1/support-access/"+first+"/end", nil)
	sup.must(403, "GET", base+"/inside/orders/"+ref, nil)

	// The other parts, with what is never shown hidden.
	for _, p := range []struct{ part, item, has, not string }{{"messages", "", "08031120031", "0123456789"}, {"money", inv, "Kunle Bello", ""}, {"workflows", "", "run", ""}} {
		id := ask(eng, ek, 201, p.part)["id"].(string)
		w.owner.must(200, "POST", "/v1/support-access/"+id+"/allow?from=app", nil)
		l := eng.must(200, "GET", base+"/inside/"+p.part, nil)["inside"].([]any)
		if len(l) == 0 {
			t.Fatalf("%s: nothing", p.part)
		}
		if p.item == "" {
			p.item = l[0].(map[string]any)["id"].(string)
		}
		raw, _ := json.Marshal([]any{l, eng.must(200, "GET", base+"/inside/"+p.part+"/"+p.item, nil)["inside"]})
		if !strings.Contains(strings.ToLower(string(raw)), strings.ToLower(p.has)) || p.not != "" && strings.Contains(string(raw), p.not) || strings.Contains(string(raw), "4821") || strings.Contains(string(raw), `"ct"`) {
			t.Errorf("%s: %s", p.part, raw)
		}
		if p.part == "money" {
			// Its day over, it is shut, and may be asked for again.
			w.srv.WaitBackground()
			tx, err := w.env.DB.Admin.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, q := range []string{`SET LOCAL session_replication_role = replica`, `UPDATE support_access SET ends_at = now() - interval '1 second' WHERE part = 'money'`} {
				if _, err := tx.Exec(ctx, q); err != nil {
					t.Fatal(err)
				}
			}
			if err := tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			eng.must(403, "GET", base+"/inside/money", nil)
			if state(id)["state"] != "ended" {
				t.Errorf("past its day: %v", state(id))
			}
		}
	}
	// Five in a day, by everyone: then no more.
	ask(sup, sk, 409, "messages")
	if _, err := w.env.DB.Admin.Exec(ctx, `ALTER TABLE support_access DISABLE TRIGGER support_access_guard; UPDATE support_access SET asked_at = now() - interval '2 days'; ALTER TABLE support_access ENABLE TRIGGER support_access_guard`); err != nil {
		t.Fatal(err)
	}
	again := ask(eng, ek, 201, "money")["id"].(string)
	sup.must(409, "POST", base+"/access/"+again+"/end", nil) // not theirs
	eng.must(204, "POST", base+"/access/"+again+"/end", nil)
	w.owner.must(409, "POST", "/v1/support-access/"+again+"/allow", nil)

	// The database holds it, whatever code asks.
	for _, q := range []string{
		`UPDATE support_access SET ends_at = now() + interval '9 days' WHERE id = '` + first + `'`,
		`UPDATE support_access SET state = 'open' WHERE id = '` + first + `'`,
		`INSERT INTO support_access_looks (tenant_id, access_id) SELECT tenant_id, id FROM support_access WHERE id = '` + first + `'`,
		`INSERT INTO support_access (tenant_id, operator_id, staff_name, part, reason, state, decided_by, ends_at) SELECT tenant_id, operator_id, 'x', 'orders', 'x', 'open', operator_id, now() FROM support_access WHERE id = '` + first + `'`,
	} {
		if _, err := w.env.DB.Admin.Exec(ctx, q); err == nil {
			t.Errorf("allowed: %s", q)
		}
	}

	// A school is never looked into, nor one that was asked before it became one.
	w.owner.must(200, "PUT", "/v1/settings/areas", map[string]any{"areas": map[string]bool{"schools": true}})
	eng.must(403, "GET", base+"/inside/messages", nil)
	if eng.must(200, "GET", base+"/access", nil)["school"] != true {
		t.Error("not said to be a school")
	}
}
