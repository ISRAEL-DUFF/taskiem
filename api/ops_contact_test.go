package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn"
)

// refuses asserts an error that says these words.
func refuses(t *testing.T, got map[string]any, words string) {
	t.Helper()
	if e, _ := got["error"].(string); !strings.Contains(e, words) {
		t.Errorf("want %q, got %v", words, got)
	}
}

// Businesses that say no stop the one that asks; staff let it go on, or
// stop it themselves (operator-console.md#stop-unwanted-contact).
func TestOpsUnwantedRequests(t *testing.T) {
	w := opsWorld(t)
	mod, k := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	eng, _ := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)
	pushy := w.tenant(t, "Pushy Ltd", "pushy@pushy.test")
	id := tenantOf(t, pushy)
	ask := func(want int, i int) (*client, map[string]any) {
		t.Helper()
		name := fmt.Sprintf("Quiet Shop %d", i)
		c := w.tenant(t, name, fmt.Sprintf("q%d@quiet.test", i))
		c.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
		return c, pushy.must(want, "POST", "/v1/links", map[string]any{"business": tenantOf(t, c), "role": "supplier"})
	}
	answer := func(c *client, a string) {
		t.Helper()
		link := c.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
		c.must(map[bool]int{true: 204, false: 200}[a == "decline"], "POST", "/v1/links/"+link+"/"+a, nil)
	}
	stops := func() []any { return mod.must(200, "GET", "/v1/ops/contact-stops", nil)["stops"].([]any) }

	friend, _ := ask(201, 0)
	answer(friend, "accept")
	for i := 1; i <= 5; i++ {
		c, _ := ask(201, i)
		if len(stops()) != 0 {
			t.Fatalf("stopped after %d", i-1)
		}
		answer(c, map[bool]string{true: "decline", false: "block"}[i%2 == 0])
	}
	if got := stops(); len(got) != 1 || got[0].(map[string]any)["stopped_by"] != "system" || got[0].(map[string]any)["reason"] != "5 of the 6 businesses it asked to connect in 30 days said no" {
		t.Fatalf("stops: %v", got)
	}
	w.srv.WaitBackground()
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'ops.contact.stop' AND actor_id LIKE '%system%' OR action = 'ops.contact.stop' AND detail::text LIKE '%said no%'`); n != 1 {
		t.Errorf("recorded %d times", n)
	}
	if n := w.one(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title LIKE 'You can''t ask new businesses%'`, id); n == 0 {
		t.Error("its owners were not told")
	}
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'contact.stop' AND target = 'links'`, id); n != 1 {
		t.Errorf("in its own log %d times", n)
	}
	// Whatever it asks for: the answer says nothing of whom it asked.
	late, out := ask(409, 6)
	refuses(t, out, "many said no")
	refuses(t, pushy.must(409, "POST", "/v1/links", map[string]any{"phone": "0809 000 0000", "role": "both"}), "many said no")
	// The one it is connected to stays, and it can still be asked.
	if n := len(pushy.must(200, "GET", "/v1/links", nil)["links"].([]any)); n == 0 {
		t.Error("its own links are gone")
	}
	pushy.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	late.must(201, "POST", "/v1/links", map[string]any{"business": id, "role": "customer"})

	// Seen on Home and on its page, in counts.
	if !strings.Contains(toJSON(mod.must(200, "GET", "/v1/ops/home/needs", nil)), `"contact_stops"`) {
		t.Error("not on Home")
	}
	card := eng.must(200, "GET", "/v1/ops/tenants/"+id+"/contact", nil)
	if l := card["links"].(map[string]any); l["active"] != float64(1) || l["asked"] != float64(6) || l["refused"] != float64(5) || len(card["stops"].([]any)) != 1 {
		t.Errorf("the card: %v", card)
	}
	eng.must(403, "GET", "/v1/ops/contact-stops", nil)

	// Let go on by staff: what was refused before does not count again.
	path, target := "/v1/ops/tenants/"+id+"/contact/links/", id+"/links"
	mod.must(403, "POST", path+"allow", map[string]any{"reason": "They will ask fewer"})
	mod.must(204, "POST", path+"allow", map[string]any{"reason": "They will ask fewer", "step_up": mod.stepUp(k, "ops.contact.allow", target)})
	mod.must(409, "POST", path+"allow", map[string]any{"reason": "Again", "step_up": mod.stepUp(k, "ops.contact.allow", target)})
	c7, _ := ask(201, 7)
	answer(c7, "decline")
	if got := stops(); len(got) != 0 {
		t.Errorf("stopped again after one: %v", got)
	}
	// And stopped by hand.
	mod.must(204, "POST", path+"stop", map[string]any{"reason": "They sell nothing real", "step_up": mod.stepUp(k, "ops.contact.stop", target)})
	ask(409, 8)
	mod.must(404, "POST", "/v1/ops/tenants/"+id+"/contact/orders/stop", map[string]any{"reason": "x"})
	nobody := uuid.NewString()
	mod.must(404, "POST", "/v1/ops/tenants/"+nobody+"/contact/links/stop", map[string]any{"reason": "x", "step_up": mod.stepUp(k, "ops.contact.stop", nobody+"/links")})
	if a := toJSON(pushy.must(200, "GET", "/v1/audit", nil)); !strings.Contains(a, "contact.stop") || !strings.Contains(a, "They sell nothing real") {
		t.Error("its own log does not say so")
	}
}

// Two that trade without being connected (01890): buying asks for nothing, an
// ask to connect since counts, and one stopped may not ask that way either.
func TestOpsUnwantedAsksBetweenTraders(t *testing.T) {
	w := opsWorld(t)
	mod, _ := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	pushy := w.tenant(t, "Pushy Ltd", "pushy@pushy.test")
	id := tenantOf(t, pushy)
	card := func() map[string]any {
		t.Helper()
		return mod.must(200, "GET", "/v1/ops/tenants/"+id+"/contact", nil)
	}
	var shops []*client
	for i := range 6 {
		c := w.tenant(t, fmt.Sprintf("Quiet Shop %d", i), fmt.Sprintf("q%d@quiet.test", i))
		shops = append(shops, c)
		w.raw(t, `INSERT INTO business_links (id, a_tenant, b_tenant, status, requested_by, requester_actor, how, role, expires_at, connected, begun_at)
			VALUES (gen_random_uuid(), LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid), 'active', $1, 'user:x', 'order', 'supplier', now() + interval '30 days', false, now())`, id, tenantOf(t, c))
	}
	if l := card()["links"].(map[string]any); l["active"] != 0.0 || l["asked"] != 0.0 {
		t.Fatalf("buying counts as asking: %v", l)
	}
	for i, c := range shops[:5] {
		if n := len(card()["stops"].([]any)); n != 0 {
			t.Fatalf("stopped after %d", i)
		}
		pushy.must(201, "POST", "/v1/links", map[string]any{"business": tenantOf(t, c), "role": "supplier"})
		link := c.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
		if i%2 == 0 {
			c.must(204, "POST", "/v1/links/"+link+"/decline", nil)
			continue
		}
		c.must(200, "POST", "/v1/links/"+link+"/block", nil)
		// To the one that asked, it is not answered yet, as a decline is.
		for _, l := range pushy.must(200, "GET", "/v1/links", nil)["links"].([]any) {
			if l := l.(map[string]any); l["id"] == link && l["state"] != "requested" {
				t.Errorf("a block shows: %v", l)
			}
		}
	}
	got := card()
	if l := got["links"].(map[string]any); l["asked"] != 5.0 || l["refused"] != 5.0 || len(got["stops"].([]any)) != 1 {
		t.Fatalf("after five said no: %v", got)
	}
	refuses(t, pushy.must(409, "POST", "/v1/links", map[string]any{"business": tenantOf(t, shops[5]), "role": "supplier"}), "many said no")
}

// A request taken back and made again the same day tells the other business
// once.
func TestLinkAskedAgainTellsOnce(t *testing.T) {
	w := newWorld(t)
	a := w.tenant(t, "Asker", "a@asker.test")
	b := w.tenant(t, "Asked", "b@asked.test")
	b.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	told := func() int {
		w.srv.WaitBackground()
		return w.one(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'link.requested'`, tenantOf(t, b))
	}
	for range 3 {
		a.must(201, "POST", "/v1/links", map[string]any{"business": tenantOf(t, b), "role": "supplier"})
		link := a.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
		a.must(204, "POST", "/v1/links/"+link+"/cancel", nil)
	}
	a.must(201, "POST", "/v1/links", map[string]any{"business": tenantOf(t, b), "role": "supplier"})
	if n := told(); n != 1 {
		t.Errorf("told %d times", n)
	}
	if l := b.must(200, "GET", "/v1/links", nil)["links"].([]any); len(l) != 1 || l[0].(map[string]any)["state"] != "asked_us" {
		t.Errorf("it does not wait: %v", l)
	}
}

// Customers who block a business after its offers stop its offers.
func TestOpsUnwantedOffers(t *testing.T) {
	w := newPeopleWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.Ops = &api.OpsSettings{}
	mod, k := enrolOperator(t, w.world, "mod@taskiem.test", ops.Moderator)
	biz := w.biz.String()
	type cust struct {
		c  *client
		id string
	}
	var all []cust
	for i := range 7 {
		c, _ := w.person(t, fmt.Sprintf("+23480311102%02d", i), fmt.Sprintf("Customer %d", i))
		chat := c.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)
		if i > 0 {
			c.must(200, "PUT", "/v1/me/chats/"+chat, map[string]any{"offers": true})
		}
		all = append(all, cust{c, chat})
	}
	block := func(i int) {
		t.Helper()
		all[i].c.must(200, "POST", "/v1/me/chats/"+all[i].id+"/block", nil)
		w.srv.WaitBackground()
	}
	stops := func() []any { return mod.must(200, "GET", "/v1/ops/contact-stops", nil)["stops"].([]any) }
	offer := func(want int, n string) map[string]any {
		t.Helper()
		return w.owner.must(want, "POST", "/v1/customer-chats/offers", map[string]any{"text": "Free chapman", "client_id": n})
	}
	block(0) // got no offer: not about one
	if got := offer(200, "o1"); got["sent"] != float64(6) {
		t.Fatalf("sent: %v", got)
	}
	for i := 1; i <= 4; i++ {
		block(i)
	}
	if got := stops(); len(got) != 0 {
		t.Fatalf("stopped at four: %v", got)
	}
	card := mod.must(200, "GET", "/v1/ops/tenants/"+biz+"/contact", nil)["chats"].(map[string]any)
	if card["customers"] != float64(7) || card["offers"] != float64(6) || card["offered_to"] != float64(6) || card["blocked_after"] != float64(4) || card["blocked"] != float64(5) {
		t.Errorf("the card: %v", card)
	}
	block(5)
	if got := stops(); len(got) != 1 || got[0].(map[string]any)["what"] != "offers" || got[0].(map[string]any)["reason"] != "5 of the 6 people who got its offers in 30 days blocked it within a week" {
		t.Fatalf("stops: %v", got)
	}
	refuses(t, offer(409, "o2"), "stopped your offers")
	threads := w.owner.must(200, "GET", "/v1/customer-chats", nil)["chats"].([]any)
	sent := false
	for _, x := range threads {
		if th := x.(map[string]any); th["stopped"] == false {
			refuses(t, w.owner.must(409, "POST", "/v1/customer-chats/"+th["id"].(string)+"/messages", map[string]any{"text": "Offer", "offer": true}), "stopped your offers")
			w.owner.must(201, "POST", "/v1/customer-chats/"+th["id"].(string)+"/messages", map[string]any{"text": "Your order is ready"})
			sent = true
		}
	}
	if !sent {
		t.Error("no chat left to write in")
	}
	if n := w.one(t, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title = 'Your offers to customers are stopped'`, w.biz); n == 0 {
		t.Error("the owners were not told")
	}
	mod.must(204, "POST", "/v1/ops/tenants/"+biz+"/contact/offers/allow", map[string]any{"reason": "It was one bad week", "step_up": mod.stepUp(k, "ops.contact.allow", biz+"/offers")})
	if got := offer(200, "o3"); got["sent"] != float64(1) {
		t.Errorf("after: %v", got)
	}
	block(6)
	if got := stops(); len(got) != 0 {
		t.Errorf("the old ones counted again: %v", got)
	}
}

// One business reports another it is linked to: the messages go sealed,
// with consent, to the moderators' list of reports, with whose it is.
func TestReportLinkedBusiness(t *testing.T) {
	w := newPeopleWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.Ops = &api.OpsSettings{}
	mod, k := enrolOperator(t, w.world, "mod@taskiem.test", ops.Moderator)
	bad := w.tenant(t, "Bad Supplies", "bad@supplies.test")
	bad.must(200, "PUT", "/v1/link-settings", map[string]any{"findable": true})
	w.owner.must(201, "POST", "/v1/links", map[string]any{"business": tenantOf(t, bad), "role": "supplier"})
	link := bad.must(200, "GET", "/v1/links", nil)["links"].([]any)[0].(map[string]any)["id"].(string)
	bad.must(200, "POST", "/v1/links/"+link+"/accept", nil)
	bad.must(201, "POST", "/v1/link-chats/"+link+"/messages", map[string]any{"text": "Pay into my own account"})
	w.owner.must(201, "POST", "/v1/link-chats/"+link+"/messages", map[string]any{"text": "Why?"})

	path := "/v1/link-chats/" + link + "/report"
	refuses(t, w.owner.must(400, "POST", path, map[string]any{"reason": "scam", "consent": false}), "consent")
	w.owner.must(400, "POST", path, map[string]any{"reason": "boring", "consent": true})
	key := w.owner.must(201, "POST", "/v1/api-keys", map[string]any{"name": "k", "permissions": []string{"chat.trade"}})["key"].(string)
	(&client{t: t, base: w.base, token: key}).must(403, "POST", path, map[string]any{"reason": "scam", "consent": true})
	other := w.tenant(t, "Someone Else", "x@else.test")
	other.must(404, "POST", path, map[string]any{"reason": "scam", "consent": true})
	id := w.owner.must(201, "POST", path, map[string]any{"reason": "scam", "note": "Asked for a transfer to themselves", "consent": true})["id"].(string)
	if n := w.one(t, `SELECT count(*) FROM customer_reports WHERE id = $1 AND (messages::text LIKE '%account%' OR sealed IS NULL)`, id); n != 0 {
		t.Error("kept in the clear")
	}
	row := mod.must(200, "GET", "/v1/ops/customer-reports?status=open", nil)["reports"].([]any)[0].(map[string]any)
	if row["business"] != "Bad Supplies" || row["from_business"] != "Mama's Kitchen" || row["messages"] != float64(2) {
		t.Errorf("listed: %v", row)
	}
	rep := mod.must(200, "GET", "/v1/ops/customer-reports/"+id+"?why=looking", nil)["report"].(map[string]any)
	if s := toJSON(rep["messages"]); rep["from_business"] != "Mama's Kitchen" || !strings.Contains(s, "Pay into my own account") || !strings.Contains(s, "Why?") {
		t.Errorf("opened: %v", rep)
	}
	mod.must(200, "POST", "/v1/ops/customer-reports/"+id+"/review", map[string]any{"note": "Suspended", "step_up": mod.stepUp(k, "ops.customer_report.review", id)})
	if a := toJSON(bad.must(200, "GET", "/v1/audit", nil)); strings.Contains(a, "link.report") {
		t.Error("the other side can see that it was reported")
	}
}

// Staff block an email domain, and pause a way in; whoever has an account
// signs in as before (operator-console.md#block-sign-ups).
func TestOpsBlockSignups(t *testing.T) {
	w := opsWorld(t)
	mailWorld(t, w)
	mod, k := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	sup, supKey := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	old := w.tenant(t, "Old Shop", "old@farm.example.com")
	anon := &client{t: t, base: w.base}
	sign := func(want int, email string) map[string]any {
		t.Helper()
		return anon.must(want, "POST", "/v1/signup", map[string]any{"tenant": "New Shop", "email": email, "name": "Ada", "password": "a long enough password", "accept_terms": true})
	}
	act := func(want int, action, what, name, target string) map[string]any {
		t.Helper()
		return mod.must(want, "POST", "/v1/ops/signups/"+action, map[string]any{"what": what, "name": name, "reason": "Fake accounts", "step_up": mod.stepUp(k, "ops.signup."+action, what+"/"+target)})
	}
	act(204, "stop", "domain", " Someone@Example.COM", "example.com")
	act(409, "stop", "domain", "example.com", "example.com")
	for _, bad := range []string{"gmail.com", "com.ng", "com", "not a domain"} {
		act(422, "stop", "domain", bad, "x")
	}
	act(422, "stop", "way", "fax", "fax")
	sup.must(403, "POST", "/v1/ops/signups/stop", map[string]any{"what": "domain", "name": "x.com", "reason": "x", "step_up": sup.stepUp(supKey, "ops.signup.stop", "domain/x.com")})

	refuses(t, sign(400, "ada@example.com"), "email address you keep")
	sign(400, "ada@mail.example.com")
	sign(201, "ada@notexample.com")
	// Nobody adds such an address to an account they have, and one who has it stays.
	w.login(t, "old@farm.example.com", "correct horse battery")
	old.must(200, "GET", "/v1/me", nil)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `UPDATE users SET email_verified_at = NULL WHERE email = 'ada@notexample.com'`); err != nil {
		t.Fatal(err)
	}
	w.login(t, "ada@notexample.com", "a long enough password").must(400, "POST", "/v1/me/email", map[string]any{"email": "ada@example.com"})

	act(204, "stop", "way", "signup", "signup")
	refuses(t, sign(403, "bola@fine.test"), "for now")
	if got := toJSON(sup.must(200, "GET", "/v1/ops/signups", nil)); !strings.Contains(got, `"paused"`) {
		t.Errorf("not counted: %s", got)
	}
	list := sup.must(200, "GET", "/v1/ops/signups/stops", nil)["stops"].([]any)
	if len(list) != 2 || list[0].(map[string]any)["what"] != "way" || list[1].(map[string]any)["name"] != "example.com" || list[1].(map[string]any)["reason"] != "Fake accounts" {
		t.Errorf("listed: %v", list)
	}
	act(204, "allow", "way", "signup", "signup")
	act(204, "allow", "domain", "example.com", "example.com")
	act(409, "allow", "domain", "example.com", "example.com")
	sign(201, "ada@example.com")
}

// A leaked key: found by all of it or its beginning, turned off at once,
// and kept in no record (operator-console.md#a-leaked-api-key).
func TestOpsLeakedKey(t *testing.T) {
	w := opsWorld(t)
	eng, k := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)
	mod, _ := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	acme := w.tenant(t, "Acme", "a@acme.test")
	out := acme.must(201, "POST", "/v1/api-keys", map[string]any{"name": "Website", "permissions": []string{"run.read"}})
	key := out["key"].(string)
	leaked := &client{t: t, base: w.base, token: key}
	leaked.must(200, "GET", "/v1/runs", nil)

	find := func(text string) []any {
		t.Helper()
		return eng.must(200, "POST", "/v1/ops/keys/find", map[string]any{"key": text})["keys"].([]any)
	}
	mod.must(403, "POST", "/v1/ops/keys/find", map[string]any{"key": key})
	for _, text := range []string{" " + key + "\n", key[:14], key[:len(key)-4], key[:14] + "zzz"} {
		got := find(text)
		if len(got) != 1 || got[0].(map[string]any)["business"] != "Acme" || got[0].(map[string]any)["name"] != "Website" || strings.Contains(toJSON(got), key[:18]) {
			t.Fatalf("found by %d characters: %v", len(text), got)
		}
	}
	if got := find("tsk_key_nobody12345"); len(got) != 0 {
		t.Errorf("found: %v", got)
	}
	eng.must(422, "POST", "/v1/ops/keys/find", map[string]any{"key": "tsk_key_"})
	refuses(t, eng.must(422, "POST", "/v1/ops/keys/find", map[string]any{"key": "tsk_in_madeup"}), "ask it to delete")

	id := find(key)[0].(map[string]any)["id"].(string)
	path := "/v1/ops/keys/" + id + "/revoke"
	eng.must(403, "POST", path, map[string]any{"reason": "It is in public code"})
	eng.must(204, "POST", path, map[string]any{"reason": "It is in public code.", "step_up": eng.stepUp(k, "ops.key.revoke", id)})
	leaked.must(401, "GET", "/v1/runs", nil)
	eng.must(409, "POST", path, map[string]any{"reason": "Again", "step_up": eng.stepUp(k, "ops.key.revoke", id)})
	other := uuid.NewString()
	eng.must(404, "POST", "/v1/ops/keys/"+other+"/revoke", map[string]any{"reason": "x", "step_up": eng.stepUp(k, "ops.key.revoke", other)})
	if a := toJSON(acme.must(200, "GET", "/v1/audit", nil)); !strings.Contains(a, "api_key.revoke") || !strings.Contains(a, "It is in public code") {
		t.Error("its own log does not say so")
	}
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE detail::text LIKE '%' || $1 || '%' OR target LIKE '%' || $1 || '%'`, key[8:20]); n != 0 {
		t.Error("the key is in a record")
	}
	w.srv.WaitBackground()
	if n := w.one(t, `SELECT count(*) FROM notifications WHERE title = 'Taskiem turned off one of your API keys'`); n == 0 {
		t.Error("the owners were not told")
	}
}

// The other ways in, paused: by phone (the ticket stays good), by a chat
// app and by an agent; whoever has an account signs in as before.
func TestSignupWaysPaused(t *testing.T) {
	w := newDoorShopWorld(t)
	pause := func(way string) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(context.Background(), `INSERT INTO signup_pauses (way, reason, by) VALUES ($1, 'test', 'test')`, way); err != nil {
			t.Fatal(err)
		}
	}
	const number = "+2348031110071"
	known, _ := w.personIn(t, "+2348031110070")
	known.must(200, "GET", "/v1/me", nil)
	pause("phone")
	anon := &client{t: t, base: w.base}
	anon.must(202, "POST", "/v1/auth/phone/start", map[string]any{"phone": number, "via": "sms"})
	out := anon.must(200, "POST", "/v1/auth/phone/verify", map[string]any{"phone": number, "code": w.sms.code(t, number), "bearer": true})
	if out["status"] != "new" {
		t.Fatalf("verified: %v", out)
	}
	create := map[string]any{"ticket": out["ticket"], "name": "Tolu Ade", "adult": true, "terms": true, "bearer": true}
	refuses(t, anon.must(403, "POST", "/v1/auth/phone/create", create), "for now")
	if n := w.one(t, `SELECT count(*) FROM signup_tries WHERE way = 'phone' AND outcome = 'paused' AND length(who) = 32`); n != 1 {
		t.Errorf("the try was kept %d times", n)
	}
	w.personIn(t, "+2348031110070")
	if _, err := w.env.DB.Admin.Exec(context.Background(), `DELETE FROM signup_pauses`); err != nil {
		t.Fatal(err)
	}
	anon.must(201, "POST", "/v1/auth/phone/create", create)

	chatSignupOn(w.world, "whatsapp")
	pause("whatsapp")
	if got := w.say(t, "+2348031230099", "start"); !strings.Contains(got, "can't be made this way for now") {
		t.Errorf("on WhatsApp: %q", got)
	}
}

// Someone whose Slack email is at a blocked domain makes no account there.
func TestSlackSignupBlockedDomain(t *testing.T) {
	w := newSlackInstallWorld(t)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `INSERT INTO signup_blocks (domain, reason, by) VALUES ('acme.test', 'test', 'test')`); err != nil {
		t.Fatal(err)
	}
	w.install(t)
	w.event(t, dm("Ev1", "U0ADA", "yes"), slackSecret)
	n := len(w.fake.to("U0ADA"))
	w.event(t, dm("Ev2", "U0ADA", "Acme Foods"), slackSecret)
	if s := w.says("U0ADA", n); len(s) != 1 || !strings.Contains(s[0], "can't be made this way for now") {
		t.Errorf("told: %v", s)
	}
	if v := w.scalar(t, `SELECT count(*) FROM users WHERE email LIKE '%acme.test'`); v != int64(0) {
		t.Errorf("made anyway: %v", v)
	}
}
