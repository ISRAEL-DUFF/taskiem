package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/ops"
)

// A person is found only by the whole of their number, email or id, shows
// masked, and opens for a reason; both are recorded, and what was typed is
// not.
func TestStaffFindAPerson(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	acme := w.tenant(t, "Acme", "owner@acme.test")
	id := tenantOf(t, acme)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	var ada string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text FROM users WHERE email = 'owner@acme.test'`).Scan(&ada); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO user_phones (user_id, number) VALUES ($1, '+2348030001001')`, ada)
	exec(`INSERT INTO whatsapp_bindings (user_id, number) VALUES ($1, '+2348030001001')`, ada)
	exec(`INSERT INTO phone_codes (number, purpose, user_id, code_hash, sent_via, expires_at, failures) VALUES ('+2348030001001', 'sign_in', $1, sha256('SECRETCODE'), 'sms', now() + interval '5 minutes', 2)`, ada)
	// A phone account: its email is one Taskiem made up. It chats from Ada's
	// second number, and has a money space of its own.
	bola := uuid.New()
	exec(`INSERT INTO users (id, email, name, status) VALUES ($1, $2, 'Bola', 'active')`, bola, bola.String()+"@phone.taskiem.invalid")
	exec(`INSERT INTO user_phones (user_id, number) VALUES ($1, '+2348030001002')`, bola)
	exec(`INSERT INTO whatsapp_bindings (user_id, number) VALUES ($1, '+2348030001003')`, bola)
	space := uuid.New()
	exec(`INSERT INTO tenants (id, name, plan_id, kind) SELECT $1, 'Bola Secret Space', plan_id, 'personal' FROM tenants WHERE id = $2`, space, id)
	exec(`INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'owner')`, space, bola)
	exec(`INSERT INTO money_spaces (user_id, tenant_id) VALUES ($1, $2)`, bola, space)

	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	find := func(who string) string {
		t.Helper()
		out := sup.must(200, "POST", "/v1/ops/accounts/find", map[string]any{"who": who})
		raw, _ := json.Marshal(out)
		for _, s := range []string{"30001001", "30001002", "30001003", "owner@acme", "invalid", "Bola"} {
			if strings.Contains(string(raw), s) {
				t.Errorf("a search shows %q: %s", s, raw)
			}
		}
		var got []string
		for _, x := range out["people"].([]any) {
			x := x.(map[string]any)
			who := map[any]string{ada: "ada", bola.String(): "bola"}[x["id"]]
			got = append(got, who+":"+x["found"].(string))
		}
		return strings.Join(got, " ")
	}
	for who, want := range map[string]string{
		"0803 000 1001":    "ada:phone",
		"+2348030001001":   "ada:phone",
		"2348030001001":    "ada:phone",
		"0803 000 1003":    "bola:whatsapp",
		"0803 000 1009":    "",
		"Owner@Acme.test ": "ada:email",
		"owner@acme":       "",
		"%@acme.test":      "",
		ada:                "ada:id",
		id:                 "", // a business is not a person
	} {
		if got := find(who); got != want {
			t.Errorf("%q finds %q, want %q", who, got, want)
		}
	}
	for _, who := range []string{"", "Ada", "0803", "a\x00@b"} {
		sup.must(422, "POST", "/v1/ops/accounts/find", map[string]any{"who": who})
	}

	// Opening one asks why.
	path := "/v1/ops/accounts/" + ada
	sup.must(400, "POST", path, map[string]any{})
	sup.must(400, "POST", path, map[string]any{"why": "a"})
	why := map[string]any{"why": "No code comes"}
	sup.must(404, "POST", "/v1/ops/accounts/"+uuid.NewString(), why)
	p := sup.must(200, "POST", path, why)["person"].(map[string]any)
	raw, _ := json.Marshal(p)
	for _, s := range []string{"SECRETCODE", "hash", "token", `"ip"`} {
		if strings.Contains(string(raw), s) {
			t.Errorf("the page holds %q: %s", s, raw)
		}
	}
	codes, shops := p["codes"].([]any), p["businesses"].([]any)
	if p["email"] != "owner@acme.test" || p["phone"].(map[string]any)["number"] != "+2348030001001" || len(codes) != 1 || len(shops) != 1 {
		t.Fatalf("Ada: %s", raw)
	}
	if c := codes[0].(map[string]any); c["what"] != "sign_in" || c["failures"] != float64(2) || c["used"] != false {
		t.Errorf("the code: %v", c)
	}
	if b := shops[0].(map[string]any); b["id"] != id || b["roles"].([]any)[0] != "owner" {
		t.Errorf("the business: %v", b)
	}
	p = sup.must(200, "POST", "/v1/ops/accounts/"+bola.String(), why)["person"].(map[string]any)
	raw, _ = json.Marshal(p)
	if p["email"] != "" || p["money_space"] != "active" || len(p["businesses"].([]any)) != 0 || strings.Contains(string(raw), "Secret Space") || strings.Contains(string(raw), space.String()) {
		t.Errorf("Bola: %s", raw)
	}

	// Recorded, with the reason, and not what was typed.
	var opened, finds, typed int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE action = 'account.open' AND target = $2 AND detail->>'why' = 'No code comes'),
		count(*) FILTER (WHERE action = 'account.find'), count(*) FILTER (WHERE detail::text LIKE '%0001001%' OR target LIKE '%0001001%' OR detail::text LIKE '%acme.test%')
		FROM audit_log WHERE tenant_id = $1 AND actor_id LIKE '%sup@taskiem.test'`, ops.PlatformChain, ada).Scan(&opened, &finds, &typed); err != nil {
		t.Fatal(err)
	}
	if opened != 1 || finds != 10 || typed != 0 {
		t.Errorf("recorded %d openings, %d searches, %d with what was typed", opened, finds, typed)
	}

	// Sixty in an hour, for each of them.
	for range 60 - finds {
		sup.must(200, "POST", "/v1/ops/accounts/find", map[string]any{"who": "0803 000 1009"})
	}
	sup.must(429, "POST", "/v1/ops/accounts/find", map[string]any{"who": "0803 000 1001"})
	fin, _ := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	fin.must(200, "POST", "/v1/ops/accounts/find", map[string]any{"who": "0803 000 1001"})
	// Not an Engineer's work.
	eng, _ := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)
	eng.must(403, "POST", "/v1/ops/accounts/find", map[string]any{"who": "0803 000 1001"})
	eng.must(403, "POST", path, why)
}

// What staff read about codes is what happened: as the checks themselves
// leave each code, not as its row looks.
func TestStaffSeeWhatBecameOfACode(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	acme := w.tenant(t, "Acme", "owner@acme.test")
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	var ada string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id::text FROM users WHERE email = 'owner@acme.test'`).Scan(&ada); err != nil {
		t.Fatal(err)
	}
	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	look := func() (map[string]any, map[string]map[string]any) {
		t.Helper()
		p := sup.must(200, "POST", "/v1/ops/accounts/"+ada, map[string]any{"why": "They wrote"})["person"].(map[string]any)
		codes := map[string]map[string]any{}
		for _, c := range p["codes"].([]any) {
			c := c.(map[string]any)
			codes[c["what"].(string)] = c
		}
		return p, codes
	}
	is := func(codes map[string]map[string]any, what string, used, stopped bool, failures float64) {
		t.Helper()
		if c := codes[what]; c == nil || c["used"] != used || c["stopped"] != stopped || c["failures"] != failures {
			t.Errorf("%s: %v", what, c)
		}
	}

	// She has no phone of her own on the account, only WhatsApp: codes to
	// that number are hers.
	exec(`INSERT INTO whatsapp_bindings (user_id, number) VALUES ($1, '+2348030001001')`, ada)
	issue := func(number, purpose string, user any) {
		t.Helper()
		exec(`SELECT taskiem_auth_phone_code_issue($1, $2, $3, '111111', 'whatsapp', '10 minutes', 5)`, number, purpose, user)
	}
	issue("+2348030001001", "sign_in", nil)
	exec(`SELECT taskiem_auth_phone_code_went('+2348030001001', 'sign_in', NULL)`)
	exec(`INSERT INTO chat_signin_codes (user_id, number, channel, code_hash, expires_at) VALUES ($1::uuid, '+2348030001001', 'whatsapp', sha256(convert_to($1::text || ':+2348030001001:222222', 'UTF8')), now() + interval '10 minutes')`, ada)
	exec(`SELECT * FROM taskiem_auth_chat_code_check('+2348030001001', '222222', 5)`)
	exec(`INSERT INTO whatsapp_otps (user_id, number, code_hash, expires_at) VALUES ($1, '+2348030001001', sha256(convert_to('+2348030001001:333333', 'UTF8')), now() + interval '10 minutes')`, ada)
	exec(`SELECT * FROM taskiem_wa_otp_verify($1, '333333', 5)`, ada)
	p, codes := look()
	is(codes, "sign_in", false, false, 0)
	is(codes, "chat_sign_in", true, false, 0)
	is(codes, "whatsapp_link", true, false, 0)
	if codes["sign_in"]["went"] != false || p["phone_codes_to"] != "+2348030001001" || p["phone"] != nil {
		t.Errorf("a code that was refused: %v, codes to %v", codes["sign_in"], p["phone_codes_to"])
	}

	// Sent again, by SMS; and five wrong tries stop the others.
	issue("+2348030001001", "sign_in", nil)
	if _, codes = look(); codes["sign_in"]["went"] != nil {
		t.Errorf("a new code has the last one's fate: %v", codes["sign_in"])
	}
	exec(`SELECT taskiem_auth_phone_code_went('+2348030001001', 'sign_in', 'sms')`)
	exec(`UPDATE chat_signin_codes SET expires_at = now() + interval '10 minutes', failures = 0`)
	exec(`UPDATE whatsapp_otps SET created_at = now(), expires_at = now() + interval '10 minutes', failures = 0`)
	for range 5 {
		exec(`SELECT * FROM taskiem_auth_chat_code_check('+2348030001001', '000000', 5)`)
		exec(`SELECT * FROM taskiem_wa_otp_verify($1, '000000', 5)`, ada)
	}
	_, codes = look()
	is(codes, "chat_sign_in", false, true, 5)
	is(codes, "whatsapp_link", false, true, 5)
	if c := codes["sign_in"]; c["went"] != true || c["via"] != "sms" || codes["chat_sign_in"]["locked_until"] == nil {
		t.Errorf("sent again: %v; %v", c, codes["chat_sign_in"])
	}

	// Someone else's code to her number is not hers.
	bola := uuid.New()
	exec(`INSERT INTO users (id, email, name, status) VALUES ($1, 'bola@x.test', 'Bola', 'active')`, bola)
	issue("+2348030001001", "change_new", bola)
	if _, codes = look(); codes["change_new"] != nil {
		t.Errorf("another person's code: %v", codes["change_new"])
	}

	// What stops her signing in: codes off, single sign-on, a business
	// suspended; and the name of a role a business made is not shown.
	if p["password_works"] != true {
		t.Errorf("her password: %v", p["password_works"])
	}
	id := tenantOf(t, acme)
	exec(`UPDATE users SET chat_signin = false WHERE id = $1`, ada)
	exec(`INSERT INTO roles (tenant_id, name, permissions, created_by) VALUES ($1, 'secret_buyer', '{}', 'x')`, id)
	exec(`INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'secret_buyer')`, id, ada)
	exec(`INSERT INTO accounts_set_aside (user_id, set_aside_at, claim_hash) VALUES ($1, now(), sha256('x'))`, ada)
	p, _ = look()
	roles := p["businesses"].([]any)[0].(map[string]any)["roles"].([]any)
	if p["code_signin"] != false || len(roles) != 2 || roles[0] != "owner" || roles[1] != "" || p["set_aside_until"] == nil {
		t.Errorf("code sign-in %v, roles %v, set aside until %v", p["code_signin"], roles, p["set_aside_until"])
	}
	exec(`INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at, auth_method) VALUES (sha256('s'), $1, $2, now() + interval '1 day', 'password')`, ada, id)
	p, _ = look()
	n := len(p["sessions"].([]any))
	exec(`UPDATE tenants SET status = 'suspended' WHERE id = $1`, id)
	if p, _ = look(); n == 0 || len(p["sessions"].([]any)) >= n {
		t.Errorf("signed in on %d devices, %d with the business suspended", n, len(p["sessions"].([]any)))
	}
}
