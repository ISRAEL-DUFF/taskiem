package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

// Staff find an order by its whole number, and see where it stands and what
// kind of thing went wrong: nothing of its customer, its items or what an
// error said.
func TestOpsFindsAnOrder(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	acme := w.tenant(t, "Ada Foods", "owner@acme.test")
	id := tenantOf(t, acme)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	flow, run, order := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO workflows (id, tenant_id, name, created_by) VALUES ($1, $2, 'secret-flow', $1)`, flow, id)
	exec(`INSERT INTO workflow_versions (workflow_id, tenant_id, version, definition, digest) VALUES ($1, $2, 1, '{}', sha256('x'))`, flow, id)
	began := time.Now().Add(-time.Hour).Truncate(time.Microsecond)
	exec(`INSERT INTO runs (id, tenant_id, workflow_id, version, environment, started_at, status, ended_at) VALUES ($1, $2, $3, 1, 'prod', $4, 'failed', now())`, run, id, flow, began)
	t.Cleanup(func() { exec(`DELETE FROM runs WHERE tenant_id = $1`, id) })
	event := func(seq int, kind, step, payload string) {
		exec(`INSERT INTO run_events (tenant_id, run_id, run_started_at, seq, type, step_id, payload, recorded_at) VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, now())`, id, run, began, seq, kind, step, payload)
	}
	event(1, "StepScheduled", "send", `{"attempt": 1, "connector": "opay@1", "action": "charge", "input": {"name": "Secret Customer"}}`)
	event(2, "StepFailed", "send", `{"error": {"kind": "fatal", "message": "connector failed: http 401: Secret Words"}}`)
	event(3, "RunFailed", "", `{"error": {"kind": "fatal", "message": "step send: Secret Words"}}`)
	exec(`INSERT INTO storefront_orders (id, tenant_id, kind, reference, status_hash, status, customer, subject_id, total_kobo, paid_kobo, paid_at, payment, fulfilment, note, run_id, decided_at)
		VALUES ($1, $2, 'chat', 'AK-7QX4KD', sha256('a'), 'accepted', '{"name": "Secret Customer", "address": "Secret Street"}', 'buyer-1', 500000, 500000, now(), 'at_order', 'delivery', 'Secret Note', $3, now())`, order, id, run)
	exec(`INSERT INTO platform_messages (id, tenant_id, channel, purpose, dedup_key, sender_name, status, attempts, last_error, subject_id, created_at, finished_at)
		VALUES (gen_random_uuid(), $1, 'sms', 'confirmation', 'k1', 'Ada', 'dead', 3, 'http 503: Secret Phone', 'buyer-1', now() + interval '1 second', now())`, id)

	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	out := sup.must(200, "GET", "/v1/ops/orders/ak-7qx4kd", nil)
	raw, _ := json.Marshal(out)
	if strings.Contains(string(raw), "Secret") || strings.Contains(string(raw), "secret-flow") {
		t.Errorf("an order shows what is in it: %s", raw)
	}
	x := out["order"].(map[string]any)
	if out["tenant"].(map[string]any)["id"] != id || x["status"] != "accepted" || x["paid_kobo"] != 500000.0 || x["fulfilment"] != "delivery" {
		t.Errorf("the order: %s", raw)
	}
	fault := x["run"].(map[string]any)["fault"].(map[string]any)
	if fault["class"] != "credential" || fault["http"] != 401.0 || fault["connector"] != "opay@1" || fault["action"] != "charge" {
		t.Errorf("why its run failed: %v", fault)
	}
	msgs := x["messages"].([]any)
	if len(msgs) != 1 || msgs[0].(map[string]any)["fault"].(map[string]any)["class"] != "transient" {
		t.Errorf("its messages: %v", msgs)
	}
	if steps := x["steps"].([]any); len(steps) == 0 {
		t.Error("it says nothing of what happened")
	}
	sup.must(200, "GET", "/v1/ops/orders/AK7QX4KD", nil)
	sup.must(404, "GET", "/v1/ops/orders/AK-7QX4K", nil)
	var looked int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action = 'order.view' AND target = 'AK-7QX4KD' AND detail->>'tenant' = $1`, id).Scan(&looked); err != nil || looked != 2 {
		t.Errorf("looks recorded: %d %v", looked, err)
	}
	content, _ := enrolOperator(t, w, "con@taskiem.test", ops.Content)
	content.must(403, "GET", "/v1/ops/orders/AK-7QX4KD", nil)
}

// Businesses that owe a customer money back are listed, and reminded once a
// day; Taskiem sends no refund for them.
func TestOpsRefundsOwed(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	acme := w.tenant(t, "Ada Foods", "owner@acme.test")
	id := tenantOf(t, acme)
	fine := tenantOf(t, w.tenant(t, "Bola Cakes", "owner@bola.test"))
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	put := func(tenant, ref, status string, paid, back int64) uuid.UUID {
		o := uuid.New()
		exec(`INSERT INTO storefront_orders (id, tenant_id, kind, reference, status_hash, status, customer, subject_id, total_kobo, paid_kobo, part_refunded_kobo, payment, decided_at)
			VALUES ($1, $2, 'chat', $3, sha256(convert_to($3, 'UTF8')), $4, '{}', 'x', 900000, $5, $6, 'at_order', now())`, o, tenant, ref, status, paid, back)
		return o
	}
	put(id, "AK-AAAAAA", "refund_due", 500000, 100000)
	part := put(id, "AK-BBBBBB", "completed", 900000, 0)
	exec(`INSERT INTO order_part_refunds (id, tenant_id, order_id, product_id, name, amount_kobo, how, status, created_by) VALUES (gen_random_uuid(), $1, $2, 'p', 'Secret Item', 50000, 'hand', 'due', 'x')`, id, part)
	put(fine, "BO-CCCCCC", "completed", 900000, 0)

	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	list := fin.must(200, "GET", "/v1/ops/refunds", nil)["businesses"].([]any)
	if len(list) != 1 {
		t.Fatalf("who owes refunds: %v", list)
	}
	if b := list[0].(map[string]any); b["tenant_id"] != id || b["owed"] != 2.0 || b["kobo"] != 450000.0 || b["asked_at"] != nil {
		t.Errorf("what it owes: %v", b)
	}
	need := func() map[string]any {
		for _, n := range sup.must(200, "GET", "/v1/ops/home/needs", nil)["needs"].([]any) {
			if m := n.(map[string]any); m["key"] == "refunds" {
				return m
			}
		}
		return nil
	}
	if n := need(); n != nil {
		t.Errorf("a refund of today waits already: %v", n)
	}
	exec(`UPDATE storefront_order_steps SET at = now() - interval '4 days' WHERE status = 'refund_due'`)
	if n := need(); n == nil || n["count"] != 1.0 {
		t.Errorf("a refund of 4 days ago: %v", n)
	}

	path := "/v1/ops/tenants/" + id + "/refunds/remind"
	sup.must(403, "POST", path, map[string]any{"reason": "They asked"})
	fin.must(403, "POST", path, map[string]any{"reason": "They asked", "step_up": fin.stepUp(fk, "ops.refunds.remind", id)})
	sup.must(422, "POST", path, map[string]any{"reason": " ", "step_up": sup.stepUp(sk, "ops.refunds.remind", id)})
	if out := sup.must(200, "POST", path, map[string]any{"reason": "They asked", "step_up": sup.stepUp(sk, "ops.refunds.remind", id)}); out["owed"] != 2.0 {
		t.Errorf("reminded of %v", out)
	}
	sup.must(409, "POST", path, map[string]any{"reason": "Again", "step_up": sup.stepUp(sk, "ops.refunds.remind", id)})
	sup.must(409, "POST", "/v1/ops/tenants/"+fine+"/refunds/remind", map[string]any{"reason": "None", "step_up": sup.stepUp(sk, "ops.refunds.remind", fine)})
	var told, theirs int
	for i := 0; i < 50 && told == 0; i++ {
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND title LIKE '%₦4,500%'`, id).Scan(&told); err != nil {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'staff.refunds_reminder'`, id).Scan(&theirs); err != nil || theirs != 1 || told != 1 {
		t.Errorf("told %d, in its own record %d: %v", told, theirs, err)
	}
}

// A business's automation by status and kind of error, a run by its id, and
// the reminders only the business can act on.
func TestOpsSeesAutomation(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	acme := w.tenant(t, "Ada Foods", "owner@acme.test")
	id := tenantOf(t, acme)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	flow, bad, open := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO workflows (id, tenant_id, name, created_by) VALUES ($1, $2, 'Secret Flow', $1)`, flow, id)
	exec(`INSERT INTO workflow_versions (workflow_id, tenant_id, version, definition, digest) VALUES ($1, $2, 1, '{}', sha256('x'))`, flow, id)
	exec(`INSERT INTO triggers (id, tenant_id, workflow_id, version, environment, type, cron, next_fire_at) VALUES (gen_random_uuid(), $1, $2, 1, 'prod', 'schedule', '0 9 * * *', now() + interval '1 day')`, id, flow)
	began := time.Now().Add(-time.Hour).Truncate(time.Microsecond)
	exec(`INSERT INTO runs (id, tenant_id, workflow_id, version, environment, started_at, status, ended_at) VALUES ($1, $2, $3, 1, 'prod', $4, 'failed', now())`, bad, id, flow, began)
	exec(`INSERT INTO runs (id, tenant_id, workflow_id, version, environment, started_at, status, started_by) VALUES ($1, $2, $3, 1, 'prod', $4, 'waiting', 'schedule')`, open, id, flow, began)
	// The harness replays every run it finds: these have no whole history.
	t.Cleanup(func() {
		exec(`DELETE FROM approvals WHERE tenant_id = $1`, id)
		exec(`DELETE FROM runs WHERE tenant_id = $1`, id)
	})
	event := func(run uuid.UUID, seq int, kind, payload string) {
		exec(`INSERT INTO run_events (tenant_id, run_id, run_started_at, seq, type, step_id, payload, recorded_at) VALUES ($1, $2, $3, $4, $5, 'secret_step', $6, now())`, id, run, began, seq, kind, payload)
	}
	event(bad, 1, "StepScheduled", `{"kind": "connector", "connector": "googlesheets@1", "action": "append_row", "input": {"name": "Secret Customer"}}`)
	event(bad, 2, "StepFailed", `{"error": {"kind": "fatal", "message": "http 503: Secret Words"}}`)
	event(open, 1, "ApprovalRequested", `{"subject": "Secret Payee"}`)
	exec(`INSERT INTO approvals (tenant_id, run_id, step_id, policy, required, subject, requested_at, status, levels, level) VALUES ($1, $2, 'secret_step', 'p', 1, '{"payee": "Secret Payee"}', now() - interval '9 days', 'open', '[]', 1)`, id, open)
	mine, ours := uuid.New(), uuid.New()
	exec(`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status) VALUES ($1, $2, 'prod', 'gmail', 'secret-name', 'oauth2', 'expired')`, mine, id)
	exec(`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status, platform) VALUES ($1, $2, 'prod', 'iswallet', 'taskiem', 'none', 'active', 'taskiem')`, ours, id)

	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	out := fin.must(200, "GET", "/v1/ops/tenants/"+id+"/work", nil)
	raw, _ := json.Marshal(out)
	if strings.Contains(strings.ToLower(string(raw)), "secret") {
		t.Errorf("it shows what is the business's own: %s", raw)
	}
	work := out["work"].(map[string]any)
	one := func(list string, i int) map[string]any {
		t.Helper()
		l := work[list].([]any)
		if len(l) <= i {
			t.Fatalf("%s: %v", list, l)
		}
		return l[i].(map[string]any)
	}
	if f := one("workflows", 0); f["runs"] != 2.0 || f["failed"] != 1.0 || f["next_fire_at"] == nil || f["starts"].([]any)[0] != "schedule" {
		t.Errorf("its workflow: %v", f)
	}
	if x := one("trouble", 0); x["id"] != bad.String() || x["fault"].(map[string]any)["class"] != "transient" || x["fault"].(map[string]any)["connector"] != "googlesheets@1" {
		t.Errorf("what went wrong: %v", x)
	}
	if a := one("approvals", 0); a["run_id"] != open.String() || a["asked_at"] != nil {
		t.Errorf("what waits: %v", a)
	}
	if c := one("connections", 0); c["id"] != mine.String() || c["status"] != "expired" || one("connections", 1)["ours"] != true {
		t.Errorf("its connections: %v", work["connections"])
	}

	page := sup.must(200, "GET", "/v1/ops/runs/"+bad.String(), nil)
	raw, _ = json.Marshal(page)
	if strings.Contains(strings.ToLower(string(raw)), "secret") {
		t.Errorf("a run shows what is in it: %s", raw)
	}
	if st := page["steps"].([]any); len(st) != 1 || st[0].(map[string]any)["state"] != "StepFailed" || st[0].(map[string]any)["action"] != "append_row" {
		t.Errorf("its steps: %v", st)
	}
	sup.must(404, "GET", "/v1/ops/runs/"+uuid.NewString(), nil)
	sup.must(404, "GET", "/v1/ops/runs/nope", nil)
	// A person's own money space is never opened.
	exec(`UPDATE tenants SET kind = 'personal' WHERE id = $1`, id)
	sup.must(404, "GET", "/v1/ops/runs/"+bad.String(), nil)
	sup.must(404, "GET", "/v1/ops/tenants/"+id+"/work", nil)
	exec(`UPDATE tenants SET kind = 'business' WHERE id = $1`, id)

	remind := func(c *opsClient, k *webauthntest.Authenticator, want int, path, op, target string) map[string]any {
		t.Helper()
		return c.must(want, "POST", "/v1/ops/tenants/"+id+path, map[string]any{"reason": "They called", "step_up": c.stepUp(k, op, target)})
	}
	appr, conn := "/approvals/"+open.String()+"/remind", "/connections/"+mine.String()+"/remind"
	remind(fin, fk, 403, appr, "ops.approval.remind", open.String())
	remind(sup, sk, 409, "/approvals/"+bad.String()+"/remind", "ops.approval.remind", bad.String())
	if out := remind(sup, sk, 200, appr, "ops.approval.remind", open.String()); out["told"] != 1.0 {
		t.Errorf("told %v", out)
	}
	remind(sup, sk, 409, appr, "ops.approval.remind", open.String())
	remind(sup, sk, 200, conn, "ops.connection.remind", mine.String())
	remind(sup, sk, 409, conn, "ops.connection.remind", mine.String())
	remind(sup, sk, 409, "/connections/"+ours.String()+"/remind", "ops.connection.remind", ours.String())
	var bell int
	for i := 0; i < 60 && bell < 2; i++ {
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE tenant_id = $1 AND (link = '/approvals' AND title = 'Something waits for your yes' OR link = '/connections?connect=gmail' AND title = 'Connect Gmail again')`, id).Scan(&bell); err != nil {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if bell != 2 {
		t.Errorf("the business was told %d of 2", bell)
	}
}
