package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/alerts"
)

// When an approver refuses, whoever started the run is told so, by whom
// and why, as a warning: not "finished".
func TestARefusalReachesWhoAsked(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	kim := addMember(t, w, owner, "kim", "operator")
	pat := addMember(t, w, owner, "pat", "approver", "credit_officer")
	wf := publishFlow(t, owner, approvalFlow)
	run := kim.must(201, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{})["run_id"].(string)
	w.env.Drain(t)
	var step string
	for _, a := range pat.must(200, "GET", "/v1/approvals", nil)["approvals"].([]any) {
		if x := a.(map[string]any); x["run_id"] == run {
			step = x["step_id"].(string)
		}
	}
	pat.must(200, "POST", "/v1/approvals/"+run+"/"+step, map[string]any{"decision": "rejected", "comment": "wrong account"})
	w.env.Drain(t)
	outcomes(t, w)
	list := notifications(t, kim)
	if len(list) != 1 || list[0]["level"] != "warning" || !strings.Contains(list[0]["title"].(string), "refused") || !strings.Contains(list[0]["body"].(string), "refused it: wrong account.") {
		t.Fatalf("kim's bell: %v", list)
	}
}

// A new rule tells what was already waiting in one message, then one for
// each new one; days are taken as a length of time.
func TestANewRuleTellsOldOnesTogether(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	owner := w.tenant(t, "Acme", "owner@acme.test")
	tenant := uuid.MustParse(tenantOf(t, owner))
	mail := &fakeMail{}
	al := &alerts.Alerter{Pool: w.env.Store.Pool, Secrets: w.env.Vault, Mailer: mail, From: "alerts@taskiem.test"}
	wf := publishFlow(t, owner, loanFlow)
	waiting := func() {
		t.Helper()
		run := uuid.Must(uuid.NewV7())
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO runs (id, tenant_id, workflow_id, version, environment, status, started_at) VALUES ($1, $2, $3, 1, 'prod', 'waiting', now())`, run, tenant, wf); err != nil {
			t.Fatal(err)
		}
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO approvals (tenant_id, run_id, step_id, role, requested_at) VALUES ($1, $2, 'ok', 'credit_officer', now() - interval '8 days')`, tenant, run); err != nil {
			t.Fatal(err)
		}
	}
	for range 7 {
		waiting()
	}
	ch := owner.must(201, "POST", "/v1/alerts/channels", map[string]any{"kind": "email", "name": "Ops", "to": []string{"ops@acme.test"}})["id"].(string)
	owner.must(400, "POST", "/v1/alerts/rules", map[string]any{"name": "Old", "kind": "stuck_approval", "config": map[string]any{"threshold": "7x"}, "channel_ids": []string{ch}})
	owner.must(201, "POST", "/v1/alerts/rules", map[string]any{"name": "Old", "kind": "stuck_approval", "config": map[string]any{"threshold": "7d"}, "channel_ids": []string{ch}})
	al.Now = func() time.Time { return time.Now().Add(2 * time.Second) }
	for range 2 {
		if err := al.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if got := mail.all(); len(got) != 1 || !strings.Contains(got[0], "7 approvals are waiting") {
		t.Fatalf("%d emails: %s", len(got), strings.Join(got, "\n"))
	}
	waiting()
	if err := al.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := mail.all(); len(got) != 2 || !strings.Contains(got[1], "Approval waiting over 7 days: loan") {
		t.Fatalf("%d emails: %s", len(got), strings.Join(got, "\n"))
	}
}

// The secrets list names the live workflows that read each secret; a
// report refuses From after To, names people, and its file the last day.
func TestSecretsSayWhoReadsThemAndReportsReadable(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(204, "PUT", "/v1/secrets/prod/shop_key", map[string]any{"value": "x"})
	owner.must(204, "PUT", "/v1/secrets/prod/unused", map[string]any{"value": "x"})
	publishFlow(t, owner, `{"schema":"wd/v1","id":"wf_prices","version":1,"name":"Prices","trigger":{"type":"manual"},"steps":[{"id":"get","type":"http","config":{"method":"GET","url":"https://api.example.com/p","headers":{"Authorization":"=\"Bearer \" + secrets.shop_key"}}}]}`)
	for _, x := range owner.must(200, "GET", "/v1/secrets", nil)["secrets"].([]any) {
		m := x.(map[string]any)
		want := "[]"
		if m["name"] == "shop_key" {
			want = `["loan"]` // what publishFlow calls it
		}
		if got := toJSON(m["used_by"]); got != want {
			t.Errorf("%v is used by %s, want %s", m["name"], got, want)
		}
	}
	owner.must(400, "GET", "/v1/reports/changes?from=2026-03-02&to=2026-03-01", nil)
	owner.must(200, "GET", "/v1/reports/changes?from=2026-03-01&to=2026-03-01", nil)
	rows := owner.must(200, "GET", "/v1/reports/changes", nil)["rows"].([]any)
	if len(rows) != 1 || rows[0].(map[string]any)["created_by"] != "owner@acme.test" || rows[0].(map[string]any)["published_by"] != "owner@acme.test" {
		t.Errorf("changes: %v", rows)
	}
	if note, _ := owner.must(200, "GET", "/v1/reports/effects?from=2020-01-01", nil)["note"].(string); !strings.Contains(note, "90 days") {
		t.Errorf("effects note: %q", note)
	}
}
