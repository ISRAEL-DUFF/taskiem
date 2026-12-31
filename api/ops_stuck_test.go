package api_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/engine/ops"
	"github.com/israel-duff/taskiem/engine/stuckwatch"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

func stuckKind(t *testing.T, c *opsClient, kind string) map[string]any {
	t.Helper()
	for _, x := range c.must(200, "GET", "/v1/ops/health/stuck", nil)["kinds"].([]any) {
		if m := x.(map[string]any); m["kind"] == kind {
			return m
		}
	}
	t.Fatalf("no kind %s", kind)
	return nil
}

// Staff see whose work waits, and the kind of what went wrong, never the
// words; an Engineer has it tried again, and the business can read that.
func TestStuckWorkSeenAndTriedAgain(t *testing.T) {
	ctx := context.Background()
	w := channelsWorld(t)
	eng, key := enrolOperator(t, w.world, "eng@taskiem.test", ops.Engineer)
	sup, sk := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	content, _ := enrolOperator(t, w.world, "con@taskiem.test", ops.Content)
	biz := tenantID(t, w.tenant(t, "Alpha", "owner@alpha.test")).String()
	w.exec(t, `INSERT INTO link_mirrors_due (tenant_id, invoice_id, due_at, tries, last_error, failing_since) VALUES ($1, gen_random_uuid(), now() + interval '1 hour', 8, 'http 503: Ada owes 5000', now() - interval '1 day')`, biz)
	w.exec(t, `INSERT INTO inbox_drops (tenant_id, kind) VALUES ($1, 'orders')`, biz)
	k := stuckKind(t, eng, "bill_copies")
	raw, _ := json.Marshal(k)
	b := k["list"].([]any)[0].(map[string]any)
	if k["count"] != 1.0 || b["tenant_id"] != biz || b["fault"].(map[string]any)["http"] != 503.0 || strings.Contains(string(raw), "Ada owes") {
		t.Fatalf("the copies: %s", raw)
	}
	needs, _ := json.Marshal(eng.must(200, "GET", "/v1/ops/home/needs", nil))
	if !strings.Contains(string(needs), `"stuck"`) {
		t.Errorf("Home: %s", needs)
	}
	if stuckKind(t, sup, "bill_copies")["count"] != 1.0 {
		t.Error("Support does not see it")
	}
	content.must(403, "GET", "/v1/ops/health/stuck", nil)
	content.must(403, "GET", "/v1/ops/health/services", nil)

	again := func(c *opsClient, k *webauthntest.Authenticator, want int, kind string, id string) map[string]any {
		t.Helper()
		body := map[string]any{"reason": "The other side is put right", "step_up": c.stepUp(k, "ops.stuck.again", kind+"/"+id)}
		return c.must(want, "POST", "/v1/ops/health/stuck/"+kind+"/"+id+"/again", body)
	}
	again(sup, sk, 403, "bill_copies", biz)
	eng.must(404, "POST", "/v1/ops/health/stuck/unread/"+biz+"/again", map[string]any{"reason": "x"})
	eng.must(422, "POST", "/v1/ops/health/stuck/bill_copies/"+biz+"/again", map[string]any{"reason": " "})
	again(eng, key, 204, "bill_copies", biz)
	if n := w.one(t, `SELECT count(*) FROM link_mirrors_due WHERE tenant_id = $1 AND due_at <= now()`, biz); n != 1 {
		t.Error("it is not due")
	}
	// Money to send back is counted, and tried again, apart from the copies.
	w.exec(t, `INSERT INTO link_orders_due (tenant_id, kind, object_id, due_at, tries) SELECT $1, k, gen_random_uuid(), now() + interval '1 hour', 8 FROM unnest('{refund,stock}'::text[]) k`, biz)
	if r, o := stuckKind(t, eng, "refunds"), stuckKind(t, eng, "order_copies"); r["count"] != 1.0 || o["count"] != 1.0 {
		t.Errorf("refunds %v, copies %v", r, o)
	}
	again(eng, key, 204, "refunds", biz)
	if n := w.one(t, `SELECT count(*) FROM link_orders_due WHERE tenant_id = $1 AND due_at <= now() AND kind = 'refund'`, biz); n != 1 || w.one(t, `SELECT count(*) FROM link_orders_due WHERE due_at <= now()`) != 1 {
		t.Error("the refund alone is not due")
	}
	if n := w.one(t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'stuck.again'`, biz); n != 2 {
		t.Error("the business's log does not say so")
	}
	refuses(t, again(eng, key, 409, "forms", biz), "nothing waits here any more")
	refuses(t, again(eng, key, 409, "tables", biz), "not set up")

	// A copy that fails keeps why, on what is due.
	if _, err := w.srv.LinkMirrorTick(ctx); err != nil {
		t.Fatal(err)
	}
}

// A webhook that was lost is made again.
func TestALostWebhookIsMadeAgain(t *testing.T) {
	w := channelsWorld(t)
	eng, key := enrolOperator(t, w.world, "eng@taskiem.test", ops.Engineer)
	biz := tenantID(t, w.tenant(t, "Alpha", "owner@alpha.test")).String()
	w.exec(t, `INSERT INTO remote_subscriptions (id, tenant_id, environment, connector, trigger_name, version, desired, state, remote_status, applied_hash)
		VALUES (gen_random_uuid(), $1, 'prod', 'paystack@1', 'charge', 0, 'present', 'active', 'healthy', 'h')`, biz)
	if n := w.one(t, `SELECT count(*) FROM remote_subscriptions WHERE failing_since IS NULL`); n != 1 {
		t.Fatal("a well one is failing")
	}
	w.exec(t, `UPDATE remote_subscriptions SET remote_status = 'missing'`)
	if stuckKind(t, eng, "webhooks")["count"] != 0.0 {
		t.Error("one lost just now counts")
	}
	w.exec(t, `UPDATE remote_subscriptions SET failing_since = now() - interval '2 hours'`)
	k := stuckKind(t, eng, "webhooks")
	if k["count"] != 1.0 || k["list"].([]any)[0].(map[string]any)["services"].([]any)[0] != "paystack@1" {
		t.Fatalf("lost: %v", k)
	}
	eng.must(204, "POST", "/v1/ops/health/stuck/webhooks/"+biz+"/again", map[string]any{"reason": "Lost at Paystack", "step_up": eng.stepUp(key, "ops.stuck.again", "webhooks/"+biz)})
	if n := w.one(t, `SELECT count(*) FROM remote_subscriptions WHERE applied_hash IS NULL AND next_attempt_at <= now()`); n != 1 {
		t.Error("it is not to be applied again")
	}
	w.exec(t, `UPDATE remote_subscriptions SET remote_status = 'healthy', state = 'active'`)
	if n := w.one(t, `SELECT count(*) FROM remote_subscriptions WHERE failing_since IS NULL`); n != 1 {
		t.Error("one put right still counts")
	}
}

// Connected services and the server's own keys: what a key answered is for
// those who put it right.
func TestServicesAndServerKeysSeen(t *testing.T) {
	ctx := context.Background()
	w := channelsWorld(t)
	eng, _ := enrolOperator(t, w.world, "eng@taskiem.test", ops.Engineer)
	sup, _ := enrolOperator(t, w.world, "sup@taskiem.test", ops.Support)
	w.exec(t, `INSERT INTO connector_calls (connector, at, ok, refused, failed, failed_for, fault) VALUES ('paystack', now(), 1, 1, 9, '{1,2,3,4}', 'http 502')`)
	stuckwatch.Checked(ctx, w.env.Store.Pool, nil, stuckwatch.RootKey, context.DeadlineExceeded, nil, "")
	stuckwatch.Checked(ctx, w.env.Store.Pool, nil, stuckwatch.RootKey, context.DeadlineExceeded, nil, "")
	v := eng.must(200, "GET", "/v1/ops/health/services", nil)
	s, k := v["services"].([]any)[0].(map[string]any), v["keys"].([]any)[0].(map[string]any)
	if s["state"] != "failing" || s["businesses"] != 4.0 || k["down"] != true || k["error"] == nil {
		t.Errorf("%v", v)
	}
	if k := sup.must(200, "GET", "/v1/ops/health/services", nil)["keys"].([]any)[0].(map[string]any); k["error"] != nil || k["down"] != true {
		t.Errorf("Support's: %v", k)
	}
	needs, _ := json.Marshal(eng.must(200, "GET", "/v1/ops/home/needs", nil))
	if !strings.Contains(string(needs), `"services"`) || !strings.Contains(string(needs), `"server_keys"`) {
		t.Errorf("Home: %s", needs)
	}

	ends := time.Date(2027, 2, 26, 0, 0, 0, 0, time.UTC)
	w.srv.Voice = &api.VoiceSettings{Provider: &voice.Fake{}, Model: "whisper-1", Ends: &ends}
	now := eng.must(200, "GET", "/v1/ops/voice", nil)["now"].(map[string]any)
	if now["model"] != "whisper-1" || now["ends_at"] != "2027-02-26T00:00:00Z" || now["languages"].([]any)[0] != "English" {
		t.Errorf("voice: %v", now)
	}
}
