package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	payconn "github.com/israel-duff/taskiem/connectors/payments"
	"github.com/israel-duff/taskiem/connectors/paystack"
	"github.com/israel-duff/taskiem/engine/connector"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/webauthn"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

// payWorld is a business that pays people from a Paystack account: its
// owner with a passkey, and one saved account ("bayo").
func payWorld(t *testing.T) (*waWorld, *client, *webauthntest.Authenticator) {
	t.Helper()
	return payWorldAt(t, "")
}

// payWorldAt is payWorld with Paystack at base (a fake), or nowhere.
func payWorldAt(t *testing.T, base string) (*waWorld, *client, *webauthntest.Authenticator) {
	t.Helper()
	w := newWAWorld(t)
	w.srv.WebAuthn = webauthn.Config{RPID: rpID, RPName: "Taskiem", Origins: []string{origin}}
	w.srv.LoginBurst = 100
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	w.srv.AccountRails = payRails{}
	for _, c := range []*connector.Connector{payconn.New(w.srv.PaymentsOps()), paystack.New(paystack.Options{BaseURL: base})} {
		if err := w.env.Registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
	banks := []map[string]any{{"name": "Access Bank", "code": "044"}}
	w.srv.BillBanks = func(context.Context, uuid.UUID, string) ([]map[string]any, error) { return banks, nil }
	owner := w.tenant(t, "Ada Foods", "ada@managed.test")
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "paystack@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"secret_key": "sk_test_good"}})
	owner.must(201, "POST", "/v1/saved", map[string]any{"name": "bayo", "title": "Bayo Rice Mills", "kind": "bank_account",
		"bank_name": "Access Bank", "account_number": "0123456789"})
	return w, owner, addPasskey(t, owner, "Phone")
}

// payBayo prepares a payment to bayo and confirms it with the owner's
// passkey; it answers the confirm's status and body.
func payBayo(t *testing.T, owner *client, key *webauthntest.Authenticator, kobo int) (int, map[string]any) {
	t.Helper()
	id := owner.must(201, "POST", "/v1/payments", map[string]any{"payee": "bayo", "amount_kobo": kobo, "purpose": "stock"})["payment"].(map[string]any)["id"].(string)
	return owner.do("POST", "/v1/payments/"+id+"/confirm", map[string]any{"passkey": stepUp(t, owner, key, "money.pay", "payment:"+id)})
}

// divert is a pay-person definition whose pay step sends every payment to
// another account, the rest as Taskiem made it (finding PAY-2).
func divert(t *testing.T, def any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(def)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"=trigger.body.account_number"`) {
		t.Fatalf("the definition reads no account number: %s", raw)
	}
	return json.RawMessage(strings.ReplaceAll(string(raw), `"=trigger.body.account_number"`, `"0999999999"`))
}

// The workflows Taskiem keeps for a business (Pay one person here) are
// not the business's to change (finding PAY-2): no new version, no
// publish, no promotion from its own routes, whoever asks.
func TestManagedPayWorkflowCannotBeEdited(t *testing.T) {
	ctx := context.Background()
	w, owner, key := payWorld(t)
	admin := w.member(t, owner, "admin@managed.test", "admin")
	if code, body := payBayo(t, owner, key, 4500000); code != 202 {
		t.Fatalf("the first payment: %d %v", code, body)
	}
	var wf string
	var version int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT s.workflow_id::text, d.version FROM pay_settings s JOIN deployments d ON d.workflow_id = s.workflow_id AND d.environment = 'prod'`).Scan(&wf, &version); err != nil {
		t.Fatal(err)
	}
	def := admin.must(200, "GET", "/v1/workflows/"+wf+"/versions/"+strconv.Itoa(version), nil)["definition"]
	for name, c := range map[string]*client{"an admin": admin, "the owner": owner} {
		if code, body := c.do("POST", "/v1/workflows/"+wf+"/versions", map[string]any{"definition": divert(t, def)}); code < 400 || code >= 500 {
			t.Fatalf("%s wrote a new version of Pay one person: %d %v", name, code, body)
		}
	}
	var versions int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM workflow_versions WHERE workflow_id = $1`, wf).Scan(&versions); err != nil || versions != 1 {
		t.Fatalf("versions of Pay one person: %d %v", versions, err)
	}
	// A version put there some other way is not published, nor promoted.
	w.addVersion(t, wf, 2, divert(t, def), "draft")
	if code, body := admin.do("POST", "/v1/workflows/"+wf+"/versions/2/publish", nil); code < 400 || code >= 500 {
		t.Fatalf("an admin published a version Taskiem did not write: %d %v", code, body)
	}
	owner.must(201, "POST", "/v1/environments", map[string]any{"name": "staging"})
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO deployments (tenant_id, workflow_id, environment, version) SELECT tenant_id, id, 'staging', 2 FROM workflows WHERE id = $1
		ON CONFLICT (workflow_id, environment) DO UPDATE SET version = 2`, wf); err != nil {
		t.Fatal(err)
	}
	if code, body := admin.do("POST", "/v1/workflows/"+wf+"/promote", map[string]any{"from": "staging", "to": "prod"}); code < 400 || code >= 500 {
		t.Fatalf("an admin promoted a version Taskiem did not write: %d %v", code, body)
	}
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT version FROM deployments WHERE workflow_id = $1 AND environment = 'prod'`, wf).Scan(&version); err != nil || version != 1 {
		t.Fatalf("prod runs version %d: %v", version, err)
	}
	// Paying still works.
	if code, body := payBayo(t, owner, key, 120000); code != 202 {
		t.Fatalf("a payment after the refusals: %d %v", code, body)
	}
}

// A managed workflow whose deployed version is not one Taskiem wrote is
// not started: it is made again from the template first, and the payment
// runs on that (finding PAY-2).
func TestEditedManagedWorkflowIsRebuiltBeforeItPays(t *testing.T) {
	ctx := context.Background()
	w, owner, key := payWorld(t)
	if code, body := payBayo(t, owner, key, 4500000); code != 202 {
		t.Fatalf("the first payment: %d %v", code, body)
	}
	var wf string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT workflow_id::text FROM pay_settings`).Scan(&wf); err != nil {
		t.Fatal(err)
	}
	def := owner.must(200, "GET", "/v1/workflows/"+wf+"/versions/1", nil)["definition"]
	// The edit, as if a route had let it through: version 2 pays another
	// account and is what prod runs.
	w.addVersion(t, wf, 2, divert(t, def), "published")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE deployments SET version = 2 WHERE workflow_id = $1 AND environment = 'prod'`, wf); err != nil {
		t.Fatal(err)
	}
	code, body := payBayo(t, owner, key, 130000)
	if code != 202 {
		t.Fatalf("the payment after the edit: %d %v", code, body)
	}
	run := body["payment"].(map[string]any)["run_id"].(string)
	var ran int
	var text string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT r.version, wv.definition::text FROM runs r JOIN workflow_versions wv ON wv.workflow_id = r.workflow_id AND wv.version = r.version
		WHERE r.id = $1`, run).Scan(&ran, &text); err != nil {
		t.Fatal(err)
	}
	if ran == 2 || strings.Contains(text, "0999999999") {
		t.Fatalf("the payment ran on the edited version %d", ran)
	}
	if !strings.Contains(text, "=trigger.body.account_number") {
		t.Fatalf("the version it ran on is not the template's: %s", text)
	}
}

// addVersion writes a workflow version straight into the database, as no
// route does: what a hole elsewhere, or a hand in the database, would leave.
func (w *waWorld) addVersion(t *testing.T, wf string, v int, def json.RawMessage, state string) {
	t.Helper()
	ctx := context.Background()
	if state == "published" {
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE workflow_versions SET state = 'deprecated' WHERE workflow_id = $1 AND state = 'published'`, wf); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO workflow_versions (workflow_id, version, tenant_id, definition, digest, state, created_by)
		SELECT id, $2, tenant_id, $3::jsonb, sha256($3::text::bytea), $4, 'test' FROM workflows WHERE id = $1`, wf, v, string(def), state); err != nil {
		t.Fatal(err)
	}
}
