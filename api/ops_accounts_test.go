package api_test

import (
	"context"
	"encoding/json"
	"net/url"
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
	sup.must(400, "GET", path, nil)
	sup.must(400, "GET", path+"?why=a", nil)
	why := "?why=" + url.QueryEscape("No code comes")
	sup.must(404, "GET", "/v1/ops/accounts/"+uuid.NewString()+why, nil)
	p := sup.must(200, "GET", path+why, nil)["person"].(map[string]any)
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
	p = sup.must(200, "GET", "/v1/ops/accounts/"+bola.String()+why, nil)["person"].(map[string]any)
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
	eng.must(403, "GET", path+why, nil)
}
