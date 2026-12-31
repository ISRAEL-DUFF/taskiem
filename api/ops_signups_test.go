package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/engine/ops"
)

// Why someone could not sign up, how many do, the terms a person agreed
// to, and what a school's set-up lacks (operator-console.md#sign-ups,
// #a-school).
func TestOpsSignupsAndTerms(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	w.srv.Terms = testTerms
	anon := &client{t: t, base: w.base}
	const mail = "chidi@chidi.test"
	sign := func(want int, change map[string]any) {
		t.Helper()
		in := map[string]any{"tenant": "Chidi Foods", "email": mail, "name": "Chidi", "password": "a long enough password", "accept_terms": true}
		for k, v := range change {
			in[k] = v
		}
		anon.must(want, "POST", "/v1/signup", in)
	}
	sign(400, map[string]any{"password": "short"})
	sign(400, map[string]any{"password": "short"})
	sign(400, map[string]any{"email": "not an email"})
	sign(201, nil)
	sign(409, nil)

	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	eng, _ := enrolOperator(t, w, "eng@taskiem.test", ops.Engineer)
	outcomes := func(list any) map[string]float64 {
		t.Helper()
		out := map[string]float64{}
		for _, x := range list.([]any) {
			m := x.(map[string]any)
			n, ok := m["tries"].(float64)
			if !ok {
				n = m["month"].(float64)
			}
			out[m["way"].(string)+"/"+m["outcome"].(string)] += n
		}
		return out
	}
	counts := outcomes(sup.must(200, "GET", "/v1/ops/signups", nil)["signups"])
	if counts["signup/bad_password"] != 2 || counts["signup/bad_email"] != 1 || counts["signup/created"] < 1 || counts["signup/exists"] != 1 {
		t.Errorf("counts: %v", counts)
	}
	// One person's, found by the whole email in any case; never by a part.
	one := outcomes(sup.must(200, "POST", "/v1/ops/signups/find", map[string]any{"who": " Chidi@chidi.test"})["tries"])
	if len(one) != 3 || one["signup/bad_password"] != 2 || one["signup/bad_email"] != 0 {
		t.Errorf("one person's: %v", one)
	}
	if got := sup.must(200, "POST", "/v1/ops/signups/find", map[string]any{"who": "chidi@"}); len(got["tries"].([]any)) != 0 {
		t.Errorf("a part of it: %v", got)
	}
	sup.must(422, "POST", "/v1/ops/signups/find", map[string]any{"who": "Chidi"})
	eng.must(403, "GET", "/v1/ops/signups", nil)
	eng.must(403, "POST", "/v1/ops/signups/find", map[string]any{"who": mail})

	// A number whose code never came, with no account.
	const number = "+2348031230077"
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO phone_codes (number, purpose, code_hash, sent_via, expires_at, sends, failures, window_start, send_failed_at)
		VALUES ($1, 'sign_in', sha256('SECRET'), 'sms', now() + interval '9 minutes', 2, 0, now(), now())`, number); err != nil {
		t.Fatal(err)
	}
	codes := sup.must(200, "POST", "/v1/ops/signups/find", map[string]any{"who": "0803 123 0077"})["codes"].([]any)
	if len(codes) != 1 || codes[0].(map[string]any)["went"] != false || codes[0].(map[string]any)["sends"].(float64) != 2 {
		t.Errorf("codes: %v", codes)
	}

	// The searches are recorded, without what was typed.
	var kept string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT string_agg(target || detail::text, ' ') FROM audit_log WHERE action IN ('account.find', 'ops.view')`).Scan(&kept); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(kept, "signups") || strings.Contains(strings.ToLower(kept), "chidi") || strings.Contains(kept, "1230077") {
		t.Errorf("recorded: %s", kept)
	}

	// The terms, on their account.
	var id string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, mail).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO terms_acceptances (user_id, document, version, channel, accepted_at) VALUES ($1, 'terms', '2025-01', 'web', now() - interval '1 year')`, id); err != nil {
		t.Fatal(err)
	}
	p := sup.must(200, "POST", "/v1/ops/accounts/"+id, map[string]any{"why": "asked which terms"})["person"].(map[string]any)
	terms := p["terms"].([]any)
	if len(terms) != 3 || terms[0].(map[string]any)["current"] != true || terms[2].(map[string]any)["current"] != false || terms[0].(map[string]any)["accepted_at"] == nil {
		t.Errorf("terms: %v", terms)
	}

	// Forgotten after 30 days.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE signup_tries SET day = day - 31 WHERE outcome = 'exists'`); err != nil {
		t.Fatal(err)
	}
	if err := w.srv.SafetyTick(ctx); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM signup_tries WHERE outcome = 'exists'`).Scan(&left); err != nil || left != 0 {
		t.Errorf("left after 30 days: %d %v", left, err)
	}
}

func TestOpsHelpsASchool(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	ada, bola := w.tenant(t, "Ada College", "ada@ada.test"), w.tenant(t, "Bola Bakes", "bola@bola.test")
	id, other := tenantOf(t, ada), tenantOf(t, bola)
	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	path := "/v1/ops/tenants/" + id + "/school"
	exec(`INSERT INTO school_settings (tenant_id, enabled, updated_by) VALUES ($1, true, 'x') ON CONFLICT (tenant_id) DO UPDATE SET enabled = true`, id)
	read := func() (map[string]any, string) {
		t.Helper()
		out := sup.must(200, "GET", path, nil)
		raw, _ := json.Marshal(out)
		return out["school"].(map[string]any), string(raw)
	}
	v, _ := read()
	if s := v["setup"].(map[string]any); s["classes"].(float64) != 0 || s["term"] != nil || s["accounts"] != false || v["close"] != nil {
		t.Errorf("an empty school: %v", v)
	}

	exec(`INSERT INTO school_classes (id, tenant_id, name, class_order, created_by) VALUES (gen_random_uuid(), $1, 'Primary 1', 1, 'x')`, id)
	exec(`INSERT INTO school_students (id, tenant_id, admission_number, subject_id, details, status, class_id, created_by)
		SELECT gen_random_uuid(), $1, 'A' || n, 'child-' || n, '{"name": "Secret Child"}', 'active', (SELECT id FROM school_classes WHERE tenant_id = $1), 'x' FROM generate_series(1, 3) n`, id)
	exec(`INSERT INTO school_sessions (id, tenant_id, label, created_by) VALUES (gen_random_uuid(), $1, '2025/2026', 'x')`, id)
	exec(`INSERT INTO school_terms (id, tenant_id, session_id, name, starts_on, ends_on, fees_due_on, current, started_at, created_by)
		SELECT gen_random_uuid(), $1, id, 'Third Term', current_date - 100, current_date - 9, current_date - 90, true, now(), 'x' FROM school_sessions WHERE tenant_id = $1`, id)
	// Two refused in words that name the pupil: one kind.
	exec(`INSERT INTO school_student_accounts (tenant_id, student_id, channel, status, error, created_by)
		SELECT $1, id, 'bank/main', 'failed', 'http 401: no account for Secret Child ' || admission_number, 'x' FROM school_students WHERE tenant_id = $1 AND admission_number <> 'A3'`, id)
	exec(`INSERT INTO school_daily_closes (id, tenant_id, day, reconciles, problems, report, ran_by) VALUES (gen_random_uuid(), $1, current_date - 1, false, 2, '{"unmatched": {"count": 4, "kobo": 9100}}', 'x')`, id)
	v, raw := read()
	s := v["setup"].(map[string]any)
	if s["term"] != "Third Term 2025/2026" || s["term_over"] != true || s["pupils"].(float64) != 3 || s["no_parent"].(float64) != 3 || s["fees"].(float64) != 0 {
		t.Errorf("setup: %v", s)
	}
	if a := v["accounts"].([]any); len(a) != 1 || a[0].(map[string]any)["count"].(float64) != 2 || a[0].(map[string]any)["fault"].(map[string]any)["class"] != "credential" {
		t.Errorf("accounts: %v", a)
	}
	if c := v["close"].(map[string]any); c["reconciles"] != false || c["unmatched"].(float64) != 4 {
		t.Errorf("close: %v", c)
	}
	if strings.Contains(raw, "Secret") || strings.Contains(raw, "9100") {
		t.Errorf("shows a pupil or an amount: %s", raw)
	}
	exec(`DELETE FROM school_settings WHERE tenant_id = $1`, other)
	sup.must(404, "GET", "/v1/ops/tenants/"+other+"/school", nil)
	mod, _ := enrolOperator(t, w, "content@taskiem.test", ops.Content)
	mod.must(403, "GET", path, nil)
}
