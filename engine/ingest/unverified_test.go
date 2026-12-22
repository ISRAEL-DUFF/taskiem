package ingest_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/ingest"
)

// from sends a request to the handler as from one address, with no
// network between.
func (w *world) from(addr, method, path string, body []byte, hdr ...string) (int, map[string]any) {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.RemoteAddr = addr + ":40000"
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	w.h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

const stranger, provider = "203.0.113.9", "198.51.100.7"

// Posts to an app's address that carry no good signature do not spend
// the rate the provider's own deliveries need, and are themselves paced.
func TestUnsignedAppPostsDoNotSpendTheAppsRate(t *testing.T) {
	w := newAppWorld(t)
	w.connect(t, w.Tenant, "prod", "main", "T-ACME")
	w.subscribe(t, w.Tenant)
	codes := map[int]int{}
	for range 1500 {
		st, _ := w.from(stranger, "POST", "/apps/workspace@1/events", []byte(`{"junk":true}`), "X-Workspace-Signature", "sha256=00")
		codes[st]++
	}
	if codes[401] == 0 || codes[429] == 0 || codes[401]+codes[429] != 1500 {
		t.Errorf("unsigned posts: %v; want some refused as unsigned, then paced", codes)
	}
	body, _ := json.Marshal(map[string]any{"type": "message", "event_id": "E1", "team_id": "T-ACME", "text": "hello"})
	st, out := w.from(provider, "POST", "/apps/workspace@1/events", body, "X-Workspace-Signature", "sha256="+sign(sha256.New, appSecret, body))
	if st != 200 || out["routed"] != float64(1) {
		t.Fatalf("the provider's signed delivery after a flood of unsigned posts: %d %v", st, out)
	}
}

// Posts to a business's address that do not verify spend none of its
// ingest ceiling: its own deliveries are still taken, and they do spend it.
func TestUnverifiedPostsDoNotSpendTheBusinessCeiling(t *testing.T) {
	w := newWorld(t)
	w.h.Rate, w.h.Burst = 0.001, 5
	w.publish(t, openFlow)
	w.publish(t, hookFlow)
	base := "/" + w.Tenant.String()
	codes := map[int]int{}
	for i := range 300 {
		path := base + "/no-such-path"
		if i%2 == 1 {
			path = base + "/shop/orders" // a real webhook, a bad signature
		}
		st, _ := w.from(stranger, "POST", path, []byte(`{"i":1}`), "X-Taskiem-Signature", "sha256=00")
		codes[st]++
	}
	if codes[429] == 0 || codes[404] == 0 || codes[401] == 0 || codes[404]+codes[401]+codes[429] != 300 {
		t.Errorf("unverified posts: %v; want 404 and 401, then paced", codes)
	}
	// The business's own deliveries, from elsewhere: all of its burst.
	if _, err := w.Vault.Put(ctx, w.Tenant, "prod", "webhook_wf_orders", []byte("whsec"), "test"); err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		if st, out := w.signedOrder(t, provider, i); st == 429 || st >= 500 {
			t.Fatalf("delivery %d after a flood of unverified posts: %d %v", i, st, out)
		}
	}
	// And they are what spends the ceiling.
	if st, out := w.signedOrder(t, provider, 99); st != 429 || out["code"] != "rate_limited" {
		t.Errorf("a delivery past the ceiling: %d %v", st, out)
	}
}

// A caller that proves nothing gets one answer, whether the business is
// unknown, has no webhook at the path, or is suspended. A delivery that
// verifies to a suspended business is told so, and the provider retries.
func TestUnverifiedCallersGetOneAnswer(t *testing.T) {
	w := newWorld(t)
	w.publish(t, openFlow)
	type answer struct {
		status int
		body   string
	}
	ask := func(addr, path string) answer {
		req := httptest.NewRequest("POST", path, bytes.NewReader([]byte(`{}`)))
		req.RemoteAddr = addr + ":40000"
		rec := httptest.NewRecorder()
		w.h.ServeHTTP(rec, req)
		return answer{rec.Code, rec.Body.String()}
	}
	unknown := ask(stranger, "/"+uuid.NewString()+"/anything")
	noPath := ask(stranger, "/"+w.Tenant.String()+"/anything")
	other := w.AddTenant(t)
	if _, err := w.DB.Admin.Exec(ctx, `UPDATE tenants SET status = 'suspended' WHERE id = $1`, other); err != nil {
		t.Fatal(err)
	}
	suspended := ask(stranger, "/"+other.String()+"/anything")
	if unknown.status != 404 || noPath != unknown || suspended != unknown {
		t.Errorf("unknown business %v, no webhook at the path %v, suspended %v: want one 404 answer", unknown, noPath, suspended)
	}
	w.setStatus(t, "suspended")
	// An edge that has not seen the business yet reads it as suspended.
	edge := &world{Env: w.Env, h: &ingest.Handler{Store: w.Store, Secrets: w.Vault, Connections: w.Vault, Registry: w.Registry}}
	if st, out := edge.from(provider, "POST", "/"+w.Tenant.String()+"/open", []byte(`{}`)); st != 423 || out["code"] != "suspended" {
		t.Errorf("a real delivery to a suspended business: %d %v", st, out)
	}
}
