package api_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/connectors/africastalking"
	"github.com/israel-duff/taskiem/connectors/mpesa"
	"github.com/israel-duff/taskiem/connectors/quickbooks"
	"github.com/israel-duff/taskiem/connectors/zohobooks"
	"github.com/israel-duff/taskiem/engine/connector"
)

// The address a workflow's page shows for a service is the one that works:
// with the connection it names and the place of its secret, and none where
// a pasted one would be refused.
func TestTriggerAddressesAreTheOnesToPaste(t *testing.T) {
	w := newWorld(t)
	for _, c := range []*connector.Connector{africastalking.New(africastalking.Options{}), mpesa.New(mpesa.Options{}), quickbooks.New(quickbooks.Options{}), zohobooks.New(zohobooks.Options{})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	owner := w.tenant(t, "Acme", "owner@acme.test")
	for _, name := range []string{"main", "second"} {
		w.raw(t, `INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status) SELECT gen_random_uuid(), id, 'prod', 'africastalking', $1, 'api_key', 'active' FROM tenants WHERE name = 'Acme'`, name)
	}
	at := func(connector, trigger, more string) map[string]any {
		t.Helper()
		def := fmt.Sprintf(`{"schema":"wd/v1","id":"wf_%s","version":1,"name":"%s","trigger":{"type":"connector_event","config":{"connector":%q,"trigger":%q%s}},
			"steps":[{"id":"x","type":"transform","config":{"output":"1"}}]}`, strings.NewReplacer("@", "", "_", "").Replace(trigger+connector[:4]), trigger, connector, trigger, more)
		wf := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": trigger, "definition": json.RawMessage(def)})["id"].(string)
		owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
		for _, x := range owner.must(200, "GET", "/v1/workflows/"+wf+"/triggers", nil)["triggers"].([]any) {
			if m := x.(map[string]any); m["environment"] == "prod" {
				return m
			}
		}
		t.Fatalf("%s has no trigger in prod", connector)
		return nil
	}
	says := func(m map[string]any, k string) string { v, _ := m[k].(string); return v }

	m := at("africastalking@1", "incoming_sms", "")
	if u := says(m, "url"); m["arrives"] != "paste" || !strings.HasSuffix(u, "/connectors/africastalking@1/incoming_sms?connection=main&env=prod&token={callback_token}") {
		t.Errorf("Africa's Talking: %v", m)
	}
	if v := says(m, "verification"); !strings.Contains(v, "this connection's Callback token,") || !strings.Contains(v, "replace {callback_token} with it") || len(m["connections"].([]any)) != 2 {
		t.Errorf("Africa's Talking says %v", m)
	}
	// A workflow for one connection gives that one's address.
	if m := at("africastalking@1", "delivery_report", `,"connection":"second"`); !strings.Contains(says(m, "url"), "connection=second&") || m["connections"] != nil {
		t.Errorf("the second connection: %v", m)
	}
	// M-Pesa is given its address by the connector: its beginning goes in
	// the connection.
	if m := at("mpesa@1", "c2b_confirmation", ""); m["arrives"] != "given" || !strings.HasSuffix(says(m, "url"), "/connectors/mpesa@1?env=prod") || !strings.Contains(says(m, "verification"), "Callback token") {
		t.Errorf("M-Pesa: %v", m)
	}
	// Nothing to paste: a pasted address would be refused.
	if m := at("quickbooks@1", "changes", ""); m["arrives"] != "app" || says(m, "url") != "" {
		t.Errorf("QuickBooks: %v", m)
	}
	if m := at("zoho_books@1", "changes", ""); m["arrives"] != "asked" || says(m, "url") != "" || m["poll_minutes"] != float64(15) {
		t.Errorf("Zoho Books: %v", m)
	}
}

// A workflow that starts from a service that is not connected is said to be
// deaf before it is published, and may be published all the same.
func TestReadinessOfAStartNotConnected(t *testing.T) {
	w := newWorld(t)
	if err := w.env.Registry.Register(africastalking.New(africastalking.Options{})); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Acme", "owner@acme.test")
	def := json.RawMessage(`{"schema":"wd/v1","id":"wf_sms","version":1,"name":"Texts","trigger":{"type":"connector_event","config":{"connector":"africastalking@1","trigger":"incoming_sms"}},
		"steps":[{"id":"x","type":"transform","config":{"output":"1"}}]}`)
	ready := func() (any, map[string]any) {
		t.Helper()
		r := owner.must(200, "POST", "/v1/readiness", map[string]any{"definition": def})
		return r["ready"], needsOf(t, r["needs"])["connection//prod"]
	}
	if ok, n := ready(); n == nil || n["problem"] != "unheard" || n["blocking"] != false || n["message"] != "Africa's Talking is not connected, so nothing from it can start this workflow yet." {
		t.Errorf("not connected: ready %v, %v", ok, n)
	}
	wf := owner.must(201, "POST", "/v1/workflows", map[string]any{"name": "Texts", "definition": def})["id"].(string)
	owner.must(200, "POST", "/v1/workflows/"+wf+"/versions/1/publish", nil)
	w.raw(t, `INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status) SELECT gen_random_uuid(), id, 'prod', 'africastalking', 'main', 'api_key', 'active' FROM tenants WHERE name = 'Acme'`)
	if _, n := ready(); n != nil {
		t.Errorf("connected: %v", n)
	}
}
