package api_test

import (
	"context"
	"testing"
)

// paystackConnected gives c's business an active Paystack connection
// (main): a form that takes payment online needs a way to take it.
func paystackConnected(t *testing.T, w *world, c *client) {
	t.Helper()
	tenant := c.must(200, "GET", "/v1/me", nil)["tenant_id"].(string)
	if _, err := w.env.DB.Admin.Exec(context.Background(), `INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status)
		VALUES (gen_random_uuid(), $1, 'prod', 'paystack', 'main', 'api_key', 'active') ON CONFLICT DO NOTHING`, tenant); err != nil {
		t.Fatal(err)
	}
}
