package ingest_test

import (
	"crypto/sha256"
	"encoding/json"
	"testing"
)

// signedOrder is a delivery to the signed webhook of hookFlow.
func (w *world) signedOrder(t *testing.T, addr string, i int) (int, map[string]any) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"order_id": i, "total": 5})
	return w.from(addr, "POST", "/"+w.Tenant.String()+"/shop/orders", body, "X-Taskiem-Signature", "sha256="+sign(sha256.New, "whsec", body))
}

// A webhook that asks for no proof takes calls from anyone, so its calls
// have half the business's ceiling and no more: what a stranger sends
// there leaves the other half to deliveries that are signed.
func TestCallsToAnOpenWebhookLeaveTheCeilingSignedDeliveriesNeed(t *testing.T) {
	w := newWorld(t)
	w.h.Rate, w.h.Burst = 0.001, 6
	w.publish(t, openFlow)
	w.publish(t, hookFlow)
	if _, err := w.Vault.Put(ctx, w.Tenant, "prod", "webhook_wf_orders", []byte("whsec"), "test"); err != nil {
		t.Fatal(err)
	}
	codes := map[int]int{}
	for i := range 50 {
		body, _ := json.Marshal(map[string]any{"i": i})
		st, _ := w.from(stranger, "POST", "/"+w.Tenant.String()+"/open", body)
		codes[st]++
	}
	if codes[202] != 3 || codes[429] != 47 {
		t.Fatalf("50 calls to the open webhook with a ceiling of 6 at once: %v; want 3 taken", codes)
	}
	// The signed deliveries still have their half.
	for i := range 3 {
		if st, out := w.signedOrder(t, provider, i); st == 429 {
			t.Fatalf("signed delivery %d after the open webhook was filled: %d %v", i, st, out)
		}
	}
	// And the ceiling is still the ceiling.
	if st, out := w.signedOrder(t, provider, 99); st != 429 || out["code"] != "rate_limited" {
		t.Errorf("a signed delivery past the ceiling: %d %v", st, out)
	}
}

// One address is paced at a business's open webhooks, whatever the
// business's ceiling: fifty calls at once, then ten a second. Another
// address is not held back by it.
func TestOneAddressIsPacedAtOpenWebhooks(t *testing.T) {
	w := newWorld(t)
	w.h.Rate, w.h.Burst = 100000, 100000
	w.publish(t, openFlow)
	codes := map[int]int{}
	for i := range 200 {
		body, _ := json.Marshal(map[string]any{"i": i})
		st, _ := w.from(stranger, "POST", "/"+w.Tenant.String()+"/open", body)
		codes[st]++
	}
	if codes[202] < 50 || codes[202] > 80 || codes[429] == 0 {
		t.Fatalf("200 calls from one address to an open webhook: %v; want about 50 taken, then paced", codes)
	}
	if st, out := w.from(provider, "POST", "/"+w.Tenant.String()+"/open", []byte(`{"i":"other"}`)); st != 202 {
		t.Errorf("another address at the open webhook: %d %v", st, out)
	}
}
