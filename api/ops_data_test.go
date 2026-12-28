package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/ops"
)

// Staff keep the log of what people asked about their data, write to an
// account's owner, and delete the account for them once the wait is over
// and a second person agrees; whoever asked is answered where they wrote
// from.
func TestStaffDeleteAnAccountForItsPerson(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	sms := &fakeSMS{}
	w.srv.CodeSMS, w.srv.LoginBurst = sms, 100
	mail := mailWorld(t, w)
	const tolu = "+2348031230951"
	_, made := phoneIn(t, w, sms, tolu, nil)
	id := made["user_id"].(string)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE users SET email = 'tolu@example.test', email_verified_at = now() WHERE id = $1`, id)
	owner, ok := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	fin, _ := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	alive := func() int {
		t.Helper()
		return w.one(t, `SELECT count(*) FROM users WHERE id = $1 AND deleted_at IS NULL`, id)
	}
	open := func() []any {
		t.Helper()
		return sup.must(200, "GET", "/v1/ops/data-requests", nil)["requests"].([]any)
	}

	add := func(want int, kind, from string) map[string]any {
		t.Helper()
		return sup.must(want, "POST", "/v1/ops/data-requests", map[string]any{"kind": kind, "from": from, "note": "Wrote to us", "step_up": sup.stepUp(sk, "ops.data.add", kind)})
	}
	fin.must(403, "GET", "/v1/ops/data-requests", nil)
	sup.must(403, "POST", "/v1/ops/data-requests", map[string]any{"kind": "copy", "from": "a@b.test", "note": "x"}) // no passkey
	if out := add(409, "copy", "Tolu"); !strings.Contains(out["error"].(string), "not a phone number or an email") {
		t.Errorf("nowhere to answer: %v", out)
	}
	copyID := add(201, "copy", "chi@example.test")["id"]
	n := int64(add(201, "delete", "tolu@example.test")["id"].(float64))
	at := func(what string) string { return fmt.Sprintf("/v1/ops/data-requests/%d/%s", n, what) }
	if got := open(); len(got) != 2 || got[1].(map[string]any)["contact"] != "tolu@example.test" || got[1].(map[string]any)["late"] != false {
		t.Fatalf("open: %v", got)
	}

	// Closed: where they wrote from is hidden.
	sup.must(200, "POST", fmt.Sprintf("/v1/ops/data-requests/%v/close", copyID), map[string]any{"outcome": "done", "note": "Told them where",
		"step_up": sup.stepUp(sk, "ops.data.close", fmt.Sprintf("%v/done", copyID))})
	if got := sup.must(200, "GET", "/v1/ops/data-requests?state=closed", nil)["requests"].([]any); len(got) != 1 || got[0].(map[string]any)["contact"] != "c•••@example.test" || got[0].(map[string]any)["closed_by"] != "operator:sup@taskiem.test" {
		t.Errorf("closed: %v", got)
	}

	// The account: masked, and what stops it.
	sup.must(404, "POST", "/v1/ops/data-requests/999/look", map[string]any{"who": tolu})
	if out := sup.must(409, "POST", at("look"), map[string]any{"who": "0803 123 0999"}); !strings.Contains(out["error"].(string), "on no account") {
		t.Errorf("no such account: %v", out)
	}
	exec(`INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'viewer')`, w.env.Tenant, id)
	if a := sup.must(200, "POST", at("look"), map[string]any{"who": "0803 123 0951"})["account"].(map[string]any); a["id"] != id || strings.Contains(toJSON(a), "1230951") || strings.Contains(toJSON(a), "tolu@") || len(a["stops"].([]any)) != 1 {
		t.Errorf("found: %v", a)
	}
	warn := func(want int) map[string]any {
		t.Helper()
		return sup.must(want, "POST", at("warn"), map[string]any{"person": id, "step_up": sup.stepUp(sk, "ops.data.warn", fmt.Sprintf("%d/%s", n, id))})
	}
	warn(409)
	exec(`DELETE FROM memberships WHERE user_id = $1`, id)

	detail := map[string]any{"data_request": n}
	sup.askTo(sk, 409, "person.delete", id, "x", detail) // nobody written to
	if out := warn(200); len(out["sent_to"].([]any)) != 2 {
		t.Fatalf("written to: %v", out)
	}
	sup.askTo(sk, 409, "person.delete", id, "x", detail) // three days have not passed
	exec(`UPDATE data_requests SET warned_at = now() - interval '73 hours' WHERE id = $1`, n)
	sup.askTo(sk, 409, "person.delete", id, "x", detail) // used since
	detail["though_used"] = true
	fin.must(403, "POST", "/v1/ops/requests", map[string]any{"kind": "person.delete", "target": id, "reason": "x", "detail": detail})
	q := sup.askTo(sk, 201, "person.delete", id, "Knew the shop and the order of 3 March", detail)
	sup.decide(sk, 403, q, "approve", "")
	if d := open()[0].(map[string]any); d["deleting"] != true || d["delete_from"] == nil {
		t.Errorf("not shown as asked for: %v", d)
	}
	if v := owner.requests("waiting")[0].(map[string]any); v["decides"] != true || v["target_name"] != "+234••••••0951" {
		t.Errorf("the second person reads: %v", v)
	}

	// Something stops it meanwhile: nothing is deleted, and it waits still.
	exec(`INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'viewer')`, w.env.Tenant, id)
	if out := owner.decide(ok, 409, q, "approve", ""); !strings.Contains(out["error"].(string), "part of a business") || alive() != 1 {
		t.Fatalf("approved though they are in a business: %v", out)
	}
	exec(`DELETE FROM memberships WHERE user_id = $1`, id)

	w.srv.WaitBackground()
	before := len(mail.all())
	if out := owner.decide(ok, 200, q, "approve", ""); out["told"] != true || alive() != 0 {
		t.Fatalf("approved: %v", out)
	}
	if got := sentTo(t, w, mail, before, "tolu@example.test"); len(got) != 1 || !strings.Contains(got[0], "is deleted") {
		t.Errorf("whoever asked was told: %v", got)
	}
	if w.one(t, `SELECT count(*) FROM data_requests WHERE id = $1 AND outcome = 'done' AND closed_by = 'operator:ada@taskiem.test' AND closing_note LIKE 'Knew the shop%' AND contact = 't•••@example.test'`, n) != 1 {
		t.Error("the data request was not closed with it")
	}
	if w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'account.delete' AND target = $1 AND detail->>'how' = 'asked'`, id) != 1 {
		t.Error("not in the record")
	}
}

// An Owner who is alone deletes an account a day after asking, and not if
// its person signs in meanwhile.
func TestAnOwnerAloneDeletesAnAccountAfterADay(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	sms := &fakeSMS{}
	w.srv.CodeSMS, w.srv.LoginBurst = sms, 100
	mailWorld(t, w)
	const tolu = "+2348031230961"
	_, made := phoneIn(t, w, sms, tolu, nil)
	id := made["user_id"].(string)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	w.unusedFor(t, id, 10)
	ada, ak := enrolOperator(t, w, "ada@taskiem.test", ops.Owner)
	n := w.dataRequest(t, "delete", tolu)
	exec(`UPDATE data_requests SET person_id = $1, warned_at = now() - interval '4 days'`, id)
	q := ada.askTo(ak, 201, "person.delete", id, "Knew their orders", map[string]any{"data_request": n})
	day := func() {
		t.Helper()
		exec(`UPDATE operator_requests SET asked_at = asked_at - interval '25 hours', expires_at = expires_at - interval '25 hours', goes_at = goes_at - interval '25 hours' WHERE id = $1`, q)
	}
	alive := func() int {
		t.Helper()
		return w.one(t, `SELECT count(*) FROM users WHERE id = $1 AND deleted_at IS NULL`, id)
	}
	if err := w.srv.StaffRequestsTick(ctx); err != nil || alive() != 1 {
		t.Fatalf("before its day: %v", err)
	}
	day()
	exec(`UPDATE user_phones SET last_signin_at = now() WHERE user_id = $1`, id)
	if err := w.srv.StaffRequestsTick(ctx); err == nil || alive() != 1 {
		t.Fatalf("deleted though its person came back: %v", err)
	}
	if v := ada.requests("waiting")[0].(map[string]any); !strings.Contains(v["fault"].(string), "it was used since") {
		t.Errorf("why not: %v", v)
	}
	w.unusedFor(t, id, 10)
	exec(`UPDATE operator_requests SET tried_at = now() - interval '11 minutes' WHERE id = $1`, q)
	if err := w.srv.StaffRequestsTick(ctx); err != nil || alive() != 0 {
		t.Fatalf("after its day: %v", err)
	}
	w.srv.WaitBackground()
	sms.mu.Lock()
	defer sms.mu.Unlock()
	if last := sms.sent[tolu][len(sms.sent[tolu])-1]; !strings.Contains(last, "deleted, as you asked") {
		t.Errorf("answered: %q", last)
	}
}

// A number unused for long is still its owner's, once staff made sure: a
// code to it signs them in again.
func TestStaffKeepANumber(t *testing.T) {
	w := opsWorld(t)
	sms := &fakeSMS{}
	w.srv.CodeSMS, w.srv.LoginBurst = sms, 100
	const tolu = "+2348031230971"
	_, made := phoneIn(t, w, sms, tolu, appDevice(oldPhone))
	id := made["user_id"].(string)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	mod, mk := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	keep := func(want int, who string) map[string]any {
		t.Helper()
		return sup.must(want, "POST", "/v1/ops/accounts/"+who+"/keep-number", map[string]any{"reason": "Knew the order of 3 March", "step_up": sup.stepUp(sk, "ops.person.keep_number", who)})
	}
	asked := func() any {
		t.Helper()
		return sup.must(200, "POST", "/v1/ops/accounts/"+id, map[string]any{"why": "They wrote"})["person"].(map[string]any)["number_asked"]
	}
	if asked() != false {
		t.Error("a number in use is asked about")
	}
	keep(409, id)
	keep(409, uuid.NewString())
	w.unusedFor(t, id, 200)
	if asked() != true {
		t.Error("not said that the number is asked about")
	}
	mod.must(403, "POST", "/v1/ops/accounts/"+id+"/keep-number", map[string]any{"reason": "Knew it", "step_up": mod.stepUp(mk, "ops.person.keep_number", id)})
	keep(200, id)
	if out := codeTo(t, w, sms, tolu, newPhone); out["status"] != "signed_in" {
		t.Fatalf("let in: %v", out)
	}
	if w.one(t, `SELECT count(*) FROM audit_log WHERE action = 'person.keep_number' AND actor_id = 'operator:sup@taskiem.test' AND at > now() - $1::interval`, time.Minute.String()) != 1 {
		t.Error("not in the record")
	}
}
