package api_test

import (
	"encoding/json"
	"testing"
)

// The payments approval policy is Taskiem's own: nobody edits it by hand,
// so a person who may change policies cannot make themselves the one who
// approves payments. Other policies are edited as before.
func TestPaymentsPolicyIsNotEditedByHand(t *testing.T) {
	w, owner := payPinWorld(t)
	admin := w.member(t, owner, "amaka@policy.test", "admin")
	doc := map[string]any{"document": json.RawMessage(`{"rules":[{"levels":[{"role":"admin"}]}]}`)}
	for name, c := range map[string]*client{"admin": admin, "owner": owner} {
		if st, out := c.do("PUT", "/v1/policies/taskiem_payments", doc); st != 409 {
			t.Fatalf("%s edited the payments policy: %d %v", name, st, out)
		}
	}
	admin.must(201, "PUT", "/v1/policies/payouts", doc)
}
