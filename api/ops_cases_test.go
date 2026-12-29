package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

func (c *opsClient) id() string {
	c.t.Helper()
	return c.must(200, "GET", "/v1/ops/me", nil)["operator"].(map[string]any)["id"].(string)
}

func (c *opsClient) caseDo(key *webauthntest.Authenticator, want int, id any, what, target string, body map[string]any) map[string]any {
	c.t.Helper()
	if body == nil {
		body = map[string]any{}
	}
	if _, ok := body["seen"]; !ok && (what == "reply" || what == "close") {
		all := c.must(200, "GET", fmt.Sprintf("/v1/ops/cases/%v", id), nil)["case"].(map[string]any)["entries"].([]any)
		body["seen"] = all[len(all)-1].(map[string]any)["id"]
	}
	body["step_up"] = c.stepUp(key, "ops.case."+what, target)
	return c.must(want, "POST", fmt.Sprintf("/v1/ops/cases/%v/%s", id, what), body)
}

// Someone asks for help, staff answer, each hears of the other's, and
// neither what staff write for each other nor who they are is ever theirs
// to read.
func TestSupportCase(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	sms := &fakeSMS{}
	w.srv.CodeSMS, w.srv.LoginBurst, w.srv.SupportEmail = sms, 100, "help@taskiem.test"
	mail := mailWorld(t, w)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	tolu, made := phoneIn(t, w, sms, "+2348031230961", nil)
	person := made["user_id"].(string)
	exec(`UPDATE users SET email = 'tolu@example.test', email_verified_at = now() WHERE id = $1`, person)
	other, _ := phoneIn(t, w, sms, "+2348031230962", nil)
	owner, ok := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	fin, _ := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	eng, ek := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)

	// They ask: those in Support are told that it waits, not what it says.
	tolu.must(422, "POST", "/v1/me/support", map[string]any{"text": "  "})
	tolu.must(422, "POST", "/v1/me/support", map[string]any{"text": "x", "about": "love"})
	before := len(mail.all())
	n := tolu.must(201, "POST", "/v1/me/support", map[string]any{"about": "orders", "text": "My order never came.\nIt was from Amaka's shop"})["id"]
	if got := sentTo(t, w, mail, before, "sup@taskiem.test"); len(got) != 1 || strings.Contains(got[0], "Amaka") || !strings.Contains(got[0], fmt.Sprintf("/ops/cases/%v", n)) {
		t.Errorf("Support was told: %v", got)
	}
	if got := sentTo(t, w, mail, before, "ada@taskiem.test"); len(got) != 0 {
		t.Errorf("an Owner was told though Support is there: %v", got)
	}
	mine := fmt.Sprintf("/v1/me/support/%v", n)
	other.must(404, "GET", mine, nil)
	other.must(404, "POST", mine, map[string]any{"text": "me too"})
	tolu.must(200, "POST", mine, map[string]any{"text": "Since Monday"})
	if got := sentTo(t, w, mail, before, "sup@taskiem.test"); len(got) != 1 {
		t.Errorf("told again of what waits already: %d", len(got))
	}
	at := fmt.Sprintf("/v1/ops/cases/%v", n)
	list := func(q string) []any {
		t.Helper()
		return sup.must(200, "GET", "/v1/ops/cases?"+q, nil)["cases"].([]any)
	}
	if l := list(""); len(l) != 1 || l[0].(map[string]any)["subject"] != "My order never came." || l[0].(map[string]any)["person_name"] != "Tolu Ade" || l[0].(map[string]any)["late"] != false {
		t.Fatalf("open: %v", l)
	}
	exec(`UPDATE support_cases SET reply_due_at = now() - interval '1 minute' WHERE id = $1`, n)
	if l := list("state=unassigned"); len(l) != 1 || l[0].(map[string]any)["late"] != true {
		t.Errorf("late: %v", l)
	}
	need := func(c *opsClient) (count, late any) {
		t.Helper()
		for _, x := range c.must(200, "GET", "/v1/ops/home/needs", nil)["needs"].([]any) {
			if x := x.(map[string]any); x["key"] == "cases" {
				return x["count"], x["late"]
			}
		}
		return nil, nil
	}
	if c, l := need(sup); c != 1.0 || l != 1.0 {
		t.Errorf("Home: %v, %v late", c, l)
	}
	if c, _ := need(eng); c != nil {
		t.Errorf("Home of someone who answers none: %v", c)
	}

	// A note, whose words the person never has; then the answer.
	eng.must(200, "GET", at, nil)
	eng.must(403, "POST", at+"/reply", map[string]any{"text": "Hi", "step_up": eng.stepUp(ek, "ops.case.reply", fmt.Sprint(n))})
	sup.must(403, "POST", at+"/reply", map[string]any{"text": "Hi"}) // no passkey
	sup.caseDo(sk, 204, n, "note", fmt.Sprint(n), map[string]any{"text": "SECRET: the rider lost it"})
	before = len(mail.all())
	if out := sup.caseDo(sk, 200, n, "reply", fmt.Sprint(n), map[string]any{"text": "The shop sends it again tomorrow."}); toJSON(out["sent_to"]) != `["email"]` {
		t.Errorf("sent to: %v", out)
	}
	if got := sentTo(t, w, mail, before, "tolu@example.test"); len(got) != 1 || !strings.Contains(got[0], "sends it again tomorrow") || !strings.Contains(got[0], fmt.Sprintf("/you/help/%v", n)) || !strings.Contains(got[0], "help@taskiem.test") {
		t.Errorf("their email: %v", got)
	}
	seen := tolu.must(200, "GET", mine, nil)
	if j := toJSON(seen); strings.Contains(j, "SECRET") || strings.Contains(j, "sup@") || seen["state"] != "waiting" || len(seen["messages"].([]any)) != 3 {
		t.Errorf("they see: %s", j)
	}
	c := sup.must(200, "GET", at, nil)["case"].(map[string]any)
	if e := c["entries"].([]any); len(e) != 4 || toJSON(e[3].(map[string]any)["sent_to"]) != `["email"]` || c["assignee_email"] != "sup@taskiem.test" || c["replied_at"] == nil {
		t.Errorf("the case: %v", c)
	}

	// Given to someone who may answer, who hears when they write again.
	sup.must(422, "POST", at+"/assign", map[string]any{"to": eng.id(), "step_up": sup.stepUp(sk, "ops.case.assign", fmt.Sprintf("%v/%s", n, eng.id()))})
	before = len(mail.all())
	sup.caseDo(sk, 204, n, "assign", fmt.Sprintf("%v/%s", n, fin.id()), map[string]any{"to": fin.id()})
	tolu.must(200, "POST", mine, map[string]any{"text": "Thank you"})
	if got := sentTo(t, w, mail, before, "fin@taskiem.test"); len(got) != 2 {
		t.Errorf("whoever looks after it was told %d times", len(got))
	}
	if len(sentTo(t, w, mail, before, "sup@taskiem.test")) != 0 {
		t.Error("told though it is another's")
	}
	if l := fin.must(200, "GET", "/v1/ops/cases?state=mine", nil)["cases"].([]any); len(l) != 1 {
		t.Errorf("theirs: %v", l)
	}

	// Closed, and opened again by its person.
	sup.caseDo(sk, 200, n, "reply", fmt.Sprint(n), map[string]any{"text": "You are welcome.", "close": true})
	sup.caseDo(sk, 409, n, "reply", fmt.Sprint(n), map[string]any{"text": "And one more"})
	if len(list("")) != 0 || len(list("state=closed")) != 1 {
		t.Error("closed, and still open")
	}
	if s := tolu.must(200, "GET", "/v1/me/support", nil)["cases"].([]any)[0].(map[string]any); s["state"] != "closed" {
		t.Errorf("theirs: %v", s)
	}
	if s := tolu.must(200, "POST", mine, map[string]any{"text": "It did not come"}); s["state"] != "open" {
		t.Errorf("written in: %v", s)
	}
	sup.caseDo(sk, 204, n, "close", fmt.Sprint(n), nil)
	sup.caseDo(sk, 204, n, "reopen", fmt.Sprint(n), nil)

	// Five at once, and no more.
	for i := range 4 {
		tolu.must(201, "POST", "/v1/me/support", map[string]any{"text": fmt.Sprint("Question ", i)})
	}
	tolu.must(409, "POST", "/v1/me/support", map[string]any{"text": "A sixth"})

	// Written down for someone with no account: answered by email.
	open := func(want int, body map[string]any) any {
		t.Helper()
		body["step_up"] = sup.stepUp(sk, "ops.case.open", "new")
		return sup.must(want, "POST", "/v1/ops/cases", body)["id"]
	}
	for _, body := range []map[string]any{{"about": "other", "said": "Hi"}, {"about": "other", "said": "Hi", "contact": "Chi"}, {"about": "other", "contact": "chi@example.test"},
		{"about": "love", "said": "Hi", "contact": "chi@example.test"}, {"about": "other", "said": "Hi", "contact": "chi@example.test", "person": person}} {
		sup.must(422, "POST", "/v1/ops/cases", body)
	}
	open(404, map[string]any{"about": "other", "said": "Hi", "person": uuid.NewString()})
	open(404, map[string]any{"about": "other", "said": "Hi", "person": person, "tenant": uuid.NewString()})
	chi := open(201, map[string]any{"about": "account", "said": "I cannot sign in", "contact": "chi@example.test", "tenant": w.env.Tenant})
	before = len(mail.all())
	sup.caseDo(sk, 200, chi, "reply", fmt.Sprint(chi), map[string]any{"text": "Try your phone number"})
	if got := sentTo(t, w, mail, before, "chi@example.test"); len(got) != 1 || strings.Contains(got[0], "/you/help") {
		t.Errorf("Chi: %v", got)
	}
	ngozi := open(201, map[string]any{"about": "account", "said": "I cannot sign in", "contact": "0803 123 0969"})
	if out := sup.caseDo(sk, 200, ngozi, "reply", fmt.Sprint(ngozi), map[string]any{"text": "Called her"}); toJSON(out["sent_to"]) != `[]` {
		t.Errorf("a phone number is not written to: %v", out)
	}
	if l := list("state=all&tenant=" + w.env.Tenant.String()); len(l) != 1 {
		t.Errorf("about the business: %v", l)
	}
	if l := list("state=all&person=" + person); len(l) != 5 {
		t.Errorf("about the person: %d", len(l))
	}

	// What staff did is on the record, without the words.
	audit := toJSON(owner.must(200, "GET", "/v1/ops/audit?limit=500&action=ops.case.", nil))
	for _, a := range []string{"open", "reply", "note", "assign", "close", "reopen"} {
		if !strings.Contains(audit, "ops.case."+a) {
			t.Errorf("%s is not on the record", a)
		}
	}
	if strings.Contains(audit, "SECRET") || strings.Contains(audit, "tomorrow") {
		t.Error("the record has what was written")
	}

	// The words are sealed where they are kept.
	if w.one(t, `SELECT count(*) FROM support_entries WHERE position('tomorrow'::bytea IN sealed) > 0`) != 0 || w.one(t, `SELECT count(*) FROM support_cases WHERE position('order'::bytea IN sealed) > 0 OR position('chi@'::bytea IN sealed) > 0`) != 0 {
		t.Error("kept as it was written")
	}

	// Their account goes, and what they wrote with it.
	note := func(c *opsClient, k *webauthntest.Authenticator, want int, kind string, id any) map[string]any {
		t.Helper()
		return c.must(want, "POST", fmt.Sprintf("/v1/ops/notes/%s/%v", kind, id), map[string]any{"text": "Prefers calls", "step_up": c.stepUp(k, "ops.note.add", fmt.Sprint(id))})
	}
	note(sup, sk, 201, "person", person)
	tolu.must(200, "GET", "/v1/me/support", nil)
	exec(`UPDATE users SET email_verified_at = NULL, email = 'x-' || id || '.taskiem.invalid' WHERE id = $1`, person) // or a new device asks for more
	tolu.must(202, "POST", "/v1/me/delete/start", map[string]any{"via": "sms"})
	tolu.must(200, "POST", "/v1/me/delete", map[string]any{"confirm": true, "code": sms.code(t, "+2348031230961")})
	if w.one(t, `SELECT (SELECT count(*) FROM support_cases WHERE person_id = $1) + (SELECT count(*) FROM staff_notes WHERE person_id = $1)`, person) != 0 {
		t.Error("their account is gone, and what they wrote is kept")
	}

	// Notes about a business: one's own, or anyone's for an Owner.
	eng.must(403, "GET", "/v1/ops/notes/person/"+uuid.NewString(), nil)
	note(sup, sk, 404, "business", uuid.NewString())
	kept := note(sup, sk, 201, "business", w.env.Tenant)["id"]
	theirs := note(owner, ok, 201, "business", w.env.Tenant)["id"]
	if l := eng.must(200, "GET", "/v1/ops/notes/business/"+w.env.Tenant.String(), nil)["notes"].([]any); len(l) != 2 || l[0].(map[string]any)["mine"] != false {
		t.Errorf("notes: %v", l)
	}
	remove := func(c *opsClient, k *webauthntest.Authenticator, want int, id any) {
		t.Helper()
		c.must(want, "POST", fmt.Sprintf("/v1/ops/note/%v/remove", id), map[string]any{"step_up": c.stepUp(k, "ops.note.remove", fmt.Sprint(id))})
	}
	remove(sup, sk, 404, theirs)
	remove(owner, ok, 204, kept)

	// A year after it closed, a case goes.
	exec(`UPDATE support_cases SET state = 'closed', waiting_since = NULL, closed_at = now() - interval '366 days' WHERE id = $1`, chi)
	if err := w.srv.SafetyTick(ctx); err != nil {
		t.Fatal(err)
	}
	if w.one(t, `SELECT count(*) FROM support_cases WHERE id = $1`, chi) != 0 || w.one(t, `SELECT count(*) FROM support_cases WHERE id = $1`, ngozi) != 1 {
		t.Error("kept past its year, or an open one gone")
	}
}

// Whoever answers or closes a case has read all of it, a message sent twice
// is there once, a case left with someone whose role changed is nobody's,
// and one answered and left alone closes by itself.
func TestSupportCaseIsNotLost(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	sms := &fakeSMS{}
	w.srv.CodeSMS, w.srv.LoginBurst = sms, 100
	mail := mailWorld(t, w)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	tolu, made := phoneIn(t, w, sms, "+2348031230971", nil)
	exec(`UPDATE users SET email = 'tolu@example.test', email_verified_at = now() WHERE id = $1`, made["user_id"])
	other, _ := phoneIn(t, w, sms, "+2348031230972", nil)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	fin, _ := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)

	// Sent twice, asked once, and staff told once.
	before := len(mail.all())
	asked := map[string]any{"text": "My order never came", "client_id": uuid.NewString()}
	first := tolu.must(201, "POST", "/v1/me/support", asked)
	if again := tolu.must(201, "POST", "/v1/me/support", asked); toJSON(again) != toJSON(first) {
		t.Errorf("asked twice: %v, then %v", first, again)
	}
	n := first["id"]
	mine := fmt.Sprintf("/v1/me/support/%v", n)
	more := map[string]any{"text": "Since Monday", "client_id": uuid.NewString()}
	tolu.must(200, "POST", mine, more)
	if c := tolu.must(200, "POST", mine, more); len(c["messages"].([]any)) != 2 {
		t.Errorf("written twice: %v", c)
	}
	if got := sentTo(t, w, mail, before, "sup@taskiem.test"); len(got) != 1 {
		t.Errorf("staff told %d times", len(got))
	}
	other.must(409, "POST", "/v1/me/support", asked) // another's id
	if got := other.must(200, "GET", "/v1/me/support", nil)["cases"].([]any); len(got) != 0 {
		t.Errorf("another's: %v", got)
	}

	// They write while staff type: the answer waits until it is read.
	at := fmt.Sprintf("/v1/ops/cases/%v", n)
	last := func() any {
		t.Helper()
		all := sup.must(200, "GET", at, nil)["case"].(map[string]any)["entries"].([]any)
		return all[len(all)-1].(map[string]any)["id"]
	}
	seen := last()
	tolu.must(200, "POST", mine, map[string]any{"text": "It came just now"})
	for _, x := range []any{seen, nil} {
		if out := sup.caseDo(sk, 409, n, "reply", fmt.Sprint(n), map[string]any{"text": "It is on its way", "seen": x}); !strings.Contains(fmt.Sprint(out["error"]), "wrote again") {
			t.Errorf("answered unread: %v", out)
		}
		sup.caseDo(sk, 409, n, "close", fmt.Sprint(n), map[string]any{"seen": x})
	}
	// A note of staff's own does not count as read or unread.
	seen = last()
	sup.caseDo(sk, 204, n, "note", fmt.Sprint(n), map[string]any{"text": "It came"})
	before = len(mail.all())
	answer := func() map[string]any {
		t.Helper()
		return sup.caseDo(sk, 200, n, "reply", fmt.Sprint(n), map[string]any{"text": "Good to hear", "seen": seen, "client_id": "0a7f1c52-6f0b-4c59-9d0e-3f6f6f1f2a11"})
	}
	if one, two := answer(), answer(); toJSON(one) != `{"sent_to":["email"]}` || toJSON(two) != toJSON(one) {
		t.Errorf("answered twice: %v, then %v", one, two)
	}
	if got := sentTo(t, w, mail, before, "tolu@example.test"); len(got) != 1 {
		t.Errorf("they got %d answers", len(got))
	}
	if c := tolu.must(200, "GET", mine, nil); len(c["messages"].([]any)) != 4 {
		t.Errorf("the case: %v", c)
	}
	if k := w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'ops.case.reply'`); k != 1 {
		t.Errorf("%d answers on the record", k)
	}

	// Whoever looks after it no longer answers cases: it is nobody's, and
	// those in Support hear of what comes. Each role as roles.go has it.
	sup.caseDo(sk, 204, n, "assign", fmt.Sprintf("%v/%s", n, fin.id()), map[string]any{"to": fin.id()})
	for _, role := range []ops.Role{ops.Owner, ops.Support, ops.Finance, ops.Moderator, ops.Engineer, ops.Content, ops.ReadOnly} {
		exec(`UPDATE operators SET roles = ARRAY[$1::text] WHERE email = 'fin@taskiem.test'`, string(role))
		does := ops.Can([]ops.Role{role}, ops.CaseManage)
		c := sup.must(200, "GET", at, nil)["case"].(map[string]any)
		free := sup.must(200, "GET", "/v1/ops/cases?state=unassigned", nil)["cases"].([]any)
		if (c["assignee"] != nil) != does || (len(free) == 0) != does {
			t.Errorf("left with %s: %v, nobody's %d", role, c["assignee"], len(free))
		}
	}
	before = len(mail.all())
	tolu.must(200, "POST", mine, map[string]any{"text": "One more thing"})
	if got := sentTo(t, w, mail, before, "sup@taskiem.test"); len(got) != 1 || len(sentTo(t, w, mail, before, "fin@taskiem.test")) != 0 {
		t.Errorf("Support was told %d times", len(got))
	}
	sup.caseDo(sk, 200, n, "reply", fmt.Sprint(n), map[string]any{"text": "Yes?"})
	if c := sup.must(200, "GET", at, nil)["case"].(map[string]any); c["assignee_email"] != "sup@taskiem.test" {
		t.Errorf("whoever answered does not have it: %v", c["assignee_email"])
	}

	// Only what waits for us counts to five.
	for i := range 5 {
		tolu.must(201, "POST", "/v1/me/support", map[string]any{"text": fmt.Sprint("Question ", i)})
	}
	tolu.must(409, "POST", "/v1/me/support", map[string]any{"text": "A sixth"})

	// Answered and left alone for two weeks, it closes and says so.
	state := func(days int) string {
		t.Helper()
		exec(`UPDATE support_cases SET updated_at = now() - make_interval(days => $1)`, days)
		if err := w.srv.SafetyTick(ctx); err != nil {
			t.Fatal(err)
		}
		return tolu.must(200, "GET", mine, nil)["state"].(string)
	}
	if s := state(13); s != "waiting" {
		t.Errorf("after 13 days: %s", s)
	}
	if s := state(15); s != "closed" {
		t.Errorf("after 15 days: %s", s)
	}
	if k := w.one(t, `SELECT count(*) FROM support_cases WHERE state = 'open'`); k != 5 {
		t.Errorf("%d still wait for us, want 5", k)
	}
	all := sup.must(200, "GET", at, nil)["case"].(map[string]any)["entries"].([]any)
	if e := all[len(all)-1].(map[string]any); e["kind"] != "event" || e["by"] != "taskiem" || !strings.Contains(fmt.Sprint(e["text"]), "by itself") {
		t.Errorf("the case does not say so: %v", e)
	}
	if s := tolu.must(200, "POST", mine, map[string]any{"text": "I am back"}); s["state"] != "open" {
		t.Errorf("written in: %v", s["state"])
	}
}
