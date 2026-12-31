package api_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/connectors/notify"
	"github.com/israel-duff/taskiem/engine/ingest"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/secrets"
)

// fakeWallets is iswallet under Taskiem's own client: wallets made once
// per Idempotency-Key, account numbers once per reference, a balance,
// banks and name enquiry. It records every request's key and what it was
// sent, so a test can see the BVN went once and the key was the
// platform's.
type fakeWallets struct {
	mu       sync.Mutex
	wallets  map[string]string // Idempotency-Key -> wallet id
	accounts map[string]map[string]any
	kyc      bool // answer KYC_REQUIRED to issuing
	kycOnce  bool // answer KYC_REQUIRED to the next issuing only
	// available and total are every wallet's balance (₦70,000 and
	// ₦75,000 unless set); noBalance fails the balance.
	available, total int64
	noBalance        bool
	// names are the bank's names for account numbers (ADA OBI STORES for
	// any other).
	names map[string]string
	// payout is the code a payout is refused with ("" pays it at once).
	payout  string
	pending bool // payouts answer processing (pending), not confirmed
	payouts []map[string]any
	bodies  []string
	keys    []string
	srv     *httptest.Server
}

func newFakeWallets(t *testing.T) *fakeWallets {
	f := &fakeWallets{wallets: map[string]string{}, accounts: map[string]map[string]any{}, available: 7000000, total: 7500000, names: map[string]string{}}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeWallets) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raw := new(bytes.Buffer)
	_, _ = raw.ReadFrom(r.Body)
	f.bodies = append(f.bodies, r.Method+" "+r.URL.Path+" "+raw.String())
	f.keys = append(f.keys, r.Header.Get("Authorization")+r.Header.Get("X-API-Key"))
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", "req_fake")
	reply := func(code int, v any) {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	var body map[string]any
	_ = json.Unmarshal(raw.Bytes(), &body)
	switch {
	case r.URL.Path == "/v1/wallets" && r.Method == "POST" && body["bvn"] == "22200000001":
		reply(422, map[string]any{"error": map[string]any{"code": "BVN_MISMATCH", "message": "internal: bvn record 9f3a name ADEBAYO mismatch"}})
	case r.URL.Path == "/v1/wallets" && r.Method == "POST":
		key := r.Header.Get("Idempotency-Key")
		id, ok := f.wallets[key]
		if !ok {
			id = fmt.Sprintf("w_%d", len(f.wallets)+1)
			f.wallets[key] = id
		}
		reply(201, map[string]any{"wallet_id": id, "internal_reference": "9000000001", "account_number": "9000000001", "tier": 3, "owner_type": body["owner_type"]})
	case strings.HasSuffix(r.URL.Path, "/virtual-account"):
		if f.kyc || f.kycOnce {
			f.kycOnce = false
			reply(422, map[string]any{"error": map[string]any{"code": "KYC_REQUIRED", "message": "bvn is required for business wallets", "field": "bvn"}})
			return
		}
		ref, _ := body["reference"].(string)
		a, ok := f.accounts[ref]
		if !ok {
			a = map[string]any{"account_number": fmt.Sprintf("88%08d", len(f.accounts)+1), "bank_name": "Wema Bank", "account_name": body["account_name"],
				"reference": ref, "status": "active"}
			f.accounts[ref] = a
		}
		reply(201, a)
	case strings.HasSuffix(r.URL.Path, "/balance"):
		if f.noBalance {
			reply(503, map[string]any{"error": map[string]any{"code": "UNAVAILABLE", "message": "down"}})
			return
		}
		reply(200, map[string]any{"wallet_id": strings.Split(r.URL.Path, "/")[3], "balances": []any{map[string]any{"currency": "NGN", "total": f.total, "available": f.available,
			"pending": f.total - f.available}}})
	case r.URL.Path == "/v1/outflows" && r.Method == "POST":
		if f.payout != "" {
			reply(422, map[string]any{"error": map[string]any{"code": f.payout, "message": "refused"}})
			return
		}
		f.payouts = append(f.payouts, body)
		status := "confirmed"
		if f.pending {
			status = "processing"
		}
		reply(201, map[string]any{"outflow_id": fmt.Sprintf("out_%d", len(f.payouts)), "status": status, "amount": body["amount"], "fee": 1075})
	case r.URL.Path == "/v1/banks":
		reply(200, map[string]any{"banks": []any{map[string]any{"code": "058", "name": "GTBank"}}})
	case r.URL.Path == "/v1/name-enquiry":
		if body["account_number"] == "0000000000" {
			reply(404, map[string]any{"error": map[string]any{"code": "ACCOUNT_NOT_FOUND", "message": "no such account"}})
			return
		}
		name := "ADA OBI STORES"
		if n, ok := f.names[fmt.Sprint(body["account_number"])]; ok {
			name = n
		}
		if name == "" {
			reply(422, map[string]any{"error": map[string]any{"code": "PROVIDER_REJECTED", "message": "the bank partner refused"}})
			return
		}
		reply(200, map[string]any{"account_name": name, "account_number": body["account_number"], "bank_code": body["bank_code"]})
	default:
		reply(404, map[string]any{"error": map[string]any{"code": "NOT_FOUND", "message": r.URL.Path}})
	}
}

func (f *fakeWallets) sent(part string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, b := range f.bodies {
		if strings.Contains(b, part) {
			n++
		}
	}
	return n
}

// receiveWorld is a Taskiem holding its own iswallet client in test mode
// (a staging Taskiem), with iswallet faked.
func receiveWorld(t *testing.T) (*world, *fakeWallets) {
	w := newWorld(t)
	f := newFakeWallets(t)
	if err := w.env.Registry.Register(iswallet.New(iswallet.Options{BaseURL: f.srv.URL, TestURL: f.srv.URL})); err != nil {
		t.Fatal(err)
	}
	if err := w.env.Registry.Register(notify.New(&notify.Late{})); err != nil {
		t.Fatal(err)
	}
	w.env.Vault.Platform = secrets.PlatformClients{"iswallet": {"test": {"api_key": "isw_platform_test", "shared_client": "true"}}}
	return w, f
}

// A business with no payments account turns on receiving money with
// Taskiem: one wallet under Taskiem's client however often it asks, its
// own number, invoices paid on it, the BVN sent once and kept nowhere;
// the connection holds no key and nobody can change it.
func TestReceiveMoneyTurnsOn(t *testing.T) {
	w, f := receiveWorld(t)
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")

	st := owner.must(200, "GET", "/v1/settings/receive-money", nil)
	if st["available"] != true || st["plan"] != true || st["on"] != false || st["default_owner_type"] != "client_end_business" {
		t.Fatalf("before: %v", st)
	}
	owner.must(400, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "123"})
	on := owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	acct, _ := on["account"].(map[string]any)
	if on["on"] != true || on["mode"] != "test" || on["owner_type"] != "client_end_business" || on["connection"] != "iswallet/taskiem" || acct == nil || acct["account_number"] == "" {
		t.Fatalf("turned on: %v", on)
	}
	// Again: the same wallet, nothing new made.
	again := owner.must(200, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	if fmt.Sprint(again["account"]) != fmt.Sprint(on["account"]) || f.sent("POST /v1/wallets ") != 1 {
		t.Errorf("asked again: %v; wallets made %d", again, f.sent("POST /v1/wallets "))
	}
	// The BVN reached iswallet once, with the platform's key, and is
	// nowhere in Taskiem's database.
	if f.sent("22212345678") != 1 {
		t.Errorf("the BVN was sent %d times", f.sent("22212345678"))
	}
	for _, k := range f.keys {
		if !strings.Contains(k, "isw_platform_test") {
			t.Errorf("a call without the platform's key: %q", k)
		}
	}
	var leaked int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE detail::text LIKE '%22212345678%' OR detail::text LIKE '%ada@obi.test%'`).Scan(&leaked); err != nil || leaked != 0 {
		t.Errorf("the BVN or email in the audit log: %d %v", leaked, err)
	}

	// The connection: Taskiem's, no key, not the business's to change.
	var conn map[string]any
	for _, c := range owner.must(200, "GET", "/v1/connections", nil)["connections"].([]any) {
		if m := c.(map[string]any); m["name"] == "taskiem" {
			conn = m
		}
	}
	if conn == nil || conn["platform"] != "taskiem" || conn["mode"] != "test" || conn["provisioned_by"] != "taskiem:receive_money" {
		t.Fatalf("the connection: %v", conn)
	}
	id := conn["id"].(string)
	owner.must(409, "PUT", "/v1/connections/"+id+"/credentials", map[string]any{"credentials": map[string]string{"api_key": "mine", "wallet_ids": "w_99"}})
	owner.must(409, "DELETE", "/v1/connections/"+id, nil)
	owner.must(400, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "iswallet@1", "name": "taskiem", "mode": "test",
		"credentials": map[string]string{"api_key": "isw_own"}})
	if out := owner.must(200, "POST", "/v1/connections/"+id+"/check", nil); out == nil {
		t.Error("checking the connection")
	}

	// Invoices are paid on it.
	if s := owner.must(200, "GET", "/v1/invoice-settings", nil); s["connection"] != "iswallet/taskiem" {
		t.Errorf("invoice settings: %v", s)
	}

	// The balance, from iswallet.
	if b := owner.must(200, "GET", "/v1/receive-money/balance", nil); b["available_kobo"] != float64(7000000) {
		t.Errorf("balance: %v", b)
	}
}

// A credit to the business's own number, delivered to the platform's
// subscription, lands in that business's money log on its Taskiem
// connection, and in no other business's.
func TestReceiveMoneyCreditReachesTheBusiness(t *testing.T) {
	w, _ := receiveWorld(t)
	ada := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	bayo := w.tenant(t, "Bayo Prints", "bayo@prints.test")
	on := ada.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	bayo.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "bayo@prints.test", "bvn": "22287654321"})
	var wallet, ref string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT r.wallet_id, r.account_reference FROM receive_money r JOIN tenants t ON t.id = r.tenant_id WHERE t.name = 'Ada Obi Stores'`).
		Scan(&wallet, &ref); err != nil {
		t.Fatal(err)
	}
	h := &ingest.Handler{Store: w.env.Store, Secrets: w.env.Vault, Connections: w.env.Vault, Registry: w.env.Registry,
		MoneyLog: &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault},
		Platform: map[string]ingest.Platform{"iswallet": {WebhookSecrets: map[string]string{"test": "whsec_platform_test"}}}}
	mux := http.NewServeMux()
	mux.Handle("/hooks/", http.StripPrefix("/hooks", h))
	edge := httptest.NewServer(mux)
	t.Cleanup(edge.Close)
	acct := on["account"].(map[string]any)
	body := []byte(fmt.Sprintf(`{"id":"evt_p1","event_type":"wallet.credit.posted","wallet_id":%q,"occurred_at":"2026-10-27T09:14:03Z","data":{"txn_id":"t-9",
		"provider_reference":"100004261027091402999999","amount":250000,"amount_credited":249000,"currency":"NGN",
		"virtual_account":{"reference":%q,"account_number":%q,"status":"active"}}}`, wallet, ref, acct["account_number"]))
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	m := hmac.New(sha256.New, []byte("whsec_platform_test"))
	m.Write([]byte(ts + "." + string(body)))
	req, _ := http.NewRequest("POST", edge.URL+"/hooks/platform/iswallet@1?mode=test", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-iSpend-Timestamp", ts)
	req.Header.Set("X-iSpend-Signature", "sha256="+hex.EncodeToString(m.Sum(nil)))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("the credit: %d", resp.StatusCode)
	}
	rows, err := w.env.DB.Admin.Query(context.Background(), `SELECT t.name, e.channel, e.amount_kobo, e.fee_kobo FROM money_entries e JOIN tenants t ON t.id = e.tenant_id
		WHERE e.credit_id = '100004261027091402999999'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var name, conn string
		var amount, fee int64
		if err := rows.Scan(&name, &conn, &amount, &fee); err != nil {
			t.Fatal(err)
		}
		got = append(got, fmt.Sprintf("%s %s %d %d", name, conn, amount, fee))
	}
	if strings.Join(got, ";") != "Ada Obi Stores iswallet/taskiem 250000 1000" {
		t.Errorf("money log: %v", got)
	}
}

// Withdrawals go to a bank account the bank named, written into the
// withdrawal workflow itself, under the approval rule; a withdrawal is a
// run waiting for an owner, asking again with its key is the same one, and
// nobody starting the workflow another way can send the money elsewhere.
// setPIN gives the person behind c the PIN a withdrawal, and where they go,
// is confirmed with.
func setPIN(t *testing.T, w *world, c *client, pin string) {
	t.Helper()
	if _, err := w.env.DB.Admin.Exec(context.Background(), `SELECT taskiem_wa_pin_set($1, $2)`, userID(t, c), pinHash(pin)); err != nil {
		t.Fatal(err)
	}
}

func TestReceiveMoneyWithdraws(t *testing.T) {
	w, _ := receiveWorld(t)
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	owner.must(409, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 100000})
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	owner.must(409, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 100000})
	if b := owner.must(200, "GET", "/v1/receive-money/banks", nil); len(b["banks"].([]any)) != 1 {
		t.Errorf("banks: %v", b)
	}
	owner.must(400, "PUT", "/v1/settings/receive-money/withdrawals", map[string]any{"bank_code": "058", "account_number": "0000000000"})
	// Two owners from an amount needs two owners.
	if st, out := owner.do("PUT", "/v1/settings/receive-money/withdrawals", map[string]any{"bank_code": "058", "account_number": "0123456789", "two_approvers_above_kobo": 50000000}); st != 400 ||
		!strings.Contains(fmt.Sprint(out["error"]), "one owner") {
		t.Errorf("two approvers with one owner: %d %v", st, out)
	}
	addMember(t, w, owner, "bola", "owner")
	// All the wallet's money goes there: the owner confirms it, as a
	// withdrawal, and an owner's key cannot change it.
	to1 := map[string]any{"bank_code": "058", "bank_name": "GTBank", "account_number": "0123456789", "two_approvers_above_kobo": 50000000}
	if st, e := owner.do("PUT", "/v1/settings/receive-money/withdrawals", to1); st != 403 || e["step_up"] != "required" || e["operation"] != "receive_money.withdraw_to" {
		t.Fatalf("where withdrawals go, with no proof: %d %v", st, e)
	}
	if st, e := owner.do("PUT", "/v1/settings/receive-money/withdrawals", withPIN(to1, "4829")); st != 403 || e["code"] != "no_pin" {
		t.Fatalf("a PIN with none set: %d %v", st, e)
	}
	setPIN(t, w, owner, "4829")
	if st, e := owner.do("PUT", "/v1/settings/receive-money/withdrawals", withPIN(to1, "1111")); st != 403 || e["code"] != "pin_wrong" {
		t.Fatalf("a wrong PIN: %d %v", st, e)
	}
	if st, e := keyFor(t, owner, "", "run.start", "invoice.manage").do("PUT", "/v1/settings/receive-money/withdrawals", to1); st != 403 {
		t.Fatalf("a key changed where withdrawals go: %d %v", st, e)
	}
	if to := owner.must(200, "GET", "/v1/settings/receive-money", nil)["withdraw_to"]; to != nil {
		t.Fatalf("an account was saved unconfirmed: %v", to)
	}
	st := owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", withPIN(to1, "4829"))
	to, _ := st["withdraw_to"].(map[string]any)
	if to == nil || to["account_name"] != "ADA OBI STORES" || st["two_approvers_above_kobo"] != float64(50000000) || st["withdraw_workflow_id"] == nil || st["withdraw_waiting"] != nil {
		t.Fatalf("withdrawals: %v", st)
	}
	// Every owner is told.
	var told int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(DISTINCT user_id) FROM notifications WHERE title = 'Withdrawals now go to another account' AND body LIKE '%GTBank ••6789%'`).
		Scan(&told); err != nil || told != 2 {
		t.Errorf("owners told of the new account: %d %v", told, err)
	}
	wf := st["withdraw_workflow_id"].(string)
	var doc string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT document::text FROM approval_policies WHERE name = 'taskiem_withdrawals' AND state = 'active'`).Scan(&doc); err != nil ||
		!strings.Contains(doc, "subject.amount_kobo >= 50000000") {
		t.Errorf("the approval rule: %s %v", doc, err)
	}
	deployed := func() string {
		t.Helper()
		var def string
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT v.definition::text FROM deployments d JOIN workflow_versions v ON v.workflow_id = d.workflow_id AND v.version = d.version
			WHERE d.workflow_id = $1 AND d.environment = 'prod'`, wf).Scan(&def); err != nil {
			t.Fatal(err)
		}
		return def
	}
	if def := deployed(); !strings.Contains(def, `"0123456789"`) || !strings.Contains(def, `"taskiem_withdrawals"`) || strings.Contains(def, "trigger.body.account_number") {
		t.Errorf("the account is not written into the workflow: %s", def)
	}
	// A new account is a new version of the one workflow.
	st2 := owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", withPIN(map[string]any{"bank_code": "058", "account_number": "0123456780", "two_approvers_above_kobo": 50000000}, "4829"))
	if st2["withdraw_workflow_id"] != wf || !strings.Contains(deployed(), `"0123456780"`) {
		t.Errorf("a new account: %v", st2)
	}
	// A person confirms a withdrawal (the founder, 2 December 2026): with
	// no proof the answer names the ways; a wrong PIN is counted; the PIN
	// starts it.
	if st, e := owner.do("POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 1500000}); st != 403 || e["step_up"] != "required" || e["operation"] != "receive_money.withdraw" {
		t.Fatalf("a withdrawal with no proof: %d %v", st, e)
	}
	if st, e := owner.do("POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 1500000}); st != 403 || fmt.Sprint(e["methods"]) != "[pin]" {
		t.Fatalf("the ways with a PIN set: %d %v", st, e)
	}
	if st, e := owner.do("POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 1500000, "pin": "1111"}, "Idempotency-Key", "wd-1"); st != 403 || e["code"] != "pin_wrong" || !strings.Contains(fmt.Sprint(e["error"]), "4 tries left") {
		t.Fatalf("a wrong PIN: %d %v", st, e)
	}
	run := owner.must(201, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 1500000, "pin": "4829"}, "Idempotency-Key", "wd-1")
	same := owner.must(200, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 1500000, "pin": "4829"}, "Idempotency-Key", "wd-1")
	if run["run_id"] != same["run_id"] || run["workflow_id"] != wf {
		t.Errorf("withdrawals: %v %v", run, same)
	}
	var input string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT payload::text FROM run_events WHERE run_id = $1 AND type = 'RunStarted'`, run["run_id"]).Scan(&input); err != nil ||
		!strings.Contains(input, `"amount_naira": 15000`) || !strings.Contains(input, `"request_id": "wd-1"`) {
		t.Errorf("the run's input: %s %v", input, err)
	}
	// With a second owner, whoever asked for a withdrawal does not approve
	// it; the other owner does (a one-owner business approves its own).
	w.env.Drain(t)
	var step string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT step_id FROM approvals WHERE run_id = $1`, run["run_id"]).Scan(&step); err != nil {
		t.Fatal(err)
	}
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "partner@adaobi.test", "password": "correct horse battery", "roles": []string{"owner"}})
	path := "/v1/approvals/" + run["run_id"].(string) + "/" + step
	if st, body := owner.do("POST", path, map[string]any{"decision": "approved"}); st != 403 || !strings.Contains(toJSON(body), "another owner") {
		t.Errorf("the owner who asked approved their own withdrawal: %d %v", st, body)
	}
	w.login(t, "partner@adaobi.test", "correct horse battery").must(200, "POST", path, map[string]any{"decision": "approved"})

	// Started another way, the workflow takes no account of the starter's.
	owner.must(422, "POST", "/v1/workflows/"+wf+"/runs", map[string]any{"environment": "prod",
		"input": map[string]any{"amount_naira": 100, "request_id": "x", "bank_code": "044", "account_number": "9999999999"}})
	// A key limited to another environment reaches none of it.
	dev := keyFor(t, owner, "dev", "run.start", "invoice.read")
	dev.must(403, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 100000})
	dev.must(403, "GET", "/v1/receive-money/balance", nil)

	// Four-eyes: a change waits for a second person, the account before
	// stays in force.
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true, "four_eyes_policies": true})
	st3 := owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", withPIN(map[string]any{"bank_code": "058", "account_number": "0123456781"}, "4829"))
	if waiting, _ := st3["withdraw_waiting"].(string); !strings.Contains(waiting, "second person") || !strings.Contains(deployed(), `"0123456780"`) {
		t.Errorf("under four-eyes: %v", st3)
	}
	var pending int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM approval_policies WHERE name = 'taskiem_withdrawals' AND state = 'pending'`).Scan(&pending); err != nil || pending != 1 {
		t.Errorf("the rule under four-eyes: %d %v", pending, err)
	}
}

// withPIN is a request with the person's PIN.
func withPIN(body map[string]any, pin string) map[string]any {
	out := maps.Clone(body)
	out["pin"] = pin
	return out
}

// Two owners can always withdraw: whichever of them saved the bank account,
// the other approves what one asks; and from the amount two owners approve,
// the one who asked is one of the two and the other must agree. With a
// third owner, the two are never the one who asked.
func TestReceiveMoneyTwoOwnersApprove(t *testing.T) {
	w, _ := receiveWorld(t)
	ada := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	ada.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	bola := addMember(t, w, ada, "bola", "owner")
	setPIN(t, w, ada, "4829")
	setPIN(t, w, bola, "5930")
	ada.must(200, "PUT", "/v1/settings/receive-money/withdrawals", withPIN(map[string]any{"bank_code": "058", "account_number": "0123456789", "two_approvers_above_kobo": 50000000}, "4829"))
	ask := func(c *client, pin string, kobo int) string {
		t.Helper()
		run := c.must(201, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": kobo, "pin": pin})["run_id"].(string)
		w.env.Drain(t)
		var step string
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT step_id FROM approvals WHERE run_id = $1`, run).Scan(&step); err != nil {
			t.Fatal(err)
		}
		return "/v1/approvals/" + run + "/" + step
	}
	yes := map[string]any{"decision": "approved"}
	status := func(path string) (s string) {
		t.Helper()
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT status FROM approvals WHERE run_id = $1`, strings.Split(path, "/")[3]).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	// Bola asks; Ada, who saved the account, approves.
	small := ask(bola, "5930", 1500000)
	if st, e := bola.do("POST", small, yes); st != 403 {
		t.Fatalf("Bola approved what Bola asked: %d %v", st, e)
	}
	ada.must(200, "POST", small, yes)
	if s := status(small); s != "approved" {
		t.Fatalf("one owner's OK: %s", s)
	}
	// Two owners, whichever is first: both, and never one alone.
	for i, order := range [][2]*client{{bola, ada}, {ada, bola}} {
		big := ask(bola, "5930", 60000000)
		order[0].must(200, "POST", big, yes)
		if s := status(big); s != "open" {
			t.Fatalf("%d: approved by one owner: %s", i, s)
		}
		if st, e := order[0].do("POST", big, yes); st < 400 {
			t.Fatalf("%d: one owner approved twice: %d %v", i, st, e)
		}
		order[1].must(200, "POST", big, yes)
		if s := status(big); s != "approved" {
			t.Fatalf("%d: approved by both owners: %s", i, s)
		}
	}
	// A third owner: who asked is not one of the two.
	chidi := addMember(t, w, ada, "chidi", "owner")
	big := ask(bola, "5930", 60000000)
	if st, e := bola.do("POST", big, yes); st != 403 {
		t.Fatalf("who asked is one of the two with a third owner: %d %v", st, e)
	}
	ada.must(200, "POST", big, yes)
	chidi.must(200, "POST", big, yes)
	if s := status(big); s != "approved" {
		t.Fatalf("two of three owners: %s", s)
	}
}

// Students' and customers' numbers on Taskiem's wallet pay into it with
// nothing chosen by hand, whatever is sent.
func TestReceiveMoneyIssuesOnTheWallet(t *testing.T) {
	w, f := receiveWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, Rails: &invoicing.RegistryRails{Pool: w.env.DB.App, Registry: w.env.Registry, Vault: w.env.Vault, Guard: w.env.Egress}}
	owner := w.tenant(t, "Okafor Academy", "bursar@okafor.test")
	owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true})
	on := owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "bursar@okafor.test", "bvn": "22212345678"})
	if on["owner_type"] != "client_end_user_business" {
		t.Errorf("a school's default: %v", on)
	}
	var wallet string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT wallet_id FROM receive_money`).Scan(&wallet); err != nil {
		t.Fatal(err)
	}
	var lookbacks int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM money_lookbacks WHERE channel = 'iswallet/taskiem' AND account = $1`, wallet).Scan(&lookbacks); err != nil || lookbacks != 1 {
		t.Errorf("the look-back reads the wallet: %d %v", lookbacks, err)
	}
	found := false
	for _, i := range owner.must(200, "GET", "/v1/customer-accounts/issuers", nil)["issuers"].([]any) {
		if m := i.(map[string]any); m["connection"] == "iswallet/taskiem" {
			found = true
			if m["needs_account"] != false {
				t.Errorf("Taskiem's wallet asks for a wallet: %v", m)
			}
		}
	}
	if !found {
		t.Error("Taskiem's wallet is not offered for customers' numbers")
	}
	// Schools settings offers it with no wallet to choose or create.
	found = false
	for _, i := range owner.must(200, "GET", "/v1/settings/schools", nil)["issuers"].([]any) {
		if m := i.(map[string]any); m["connection"] == "iswallet/taskiem" {
			found = true
			if m["needs_account"] != false || m["creates_wallet"] == true || strings.Contains(m["requirement"].(string), "Choose the wallet") {
				t.Errorf("Schools asks for a wallet on Taskiem's own: %v", m)
			}
		}
	}
	if !found {
		t.Error("Taskiem's wallet is not offered for students' numbers")
	}
	// Choosing it in Schools settings, with another wallet sent, keeps the
	// business's own.
	set := owner.must(200, "PUT", "/v1/settings/schools", map[string]any{"enabled": true, "issuing": map[string]any{"connection": "iswallet/taskiem", "account": "wal_other"}})
	if is, _ := set["issuing"].(map[string]any); is == nil || is["account"] != wallet {
		t.Errorf("the issuing setting: %v", set["issuing"])
	}
	_ = f
}

// A Taskiem without its own client, or a member who is not an owner,
// cannot turn it on.
func TestReceiveMoneyRefusals(t *testing.T) {
	w, _ := receiveWorld(t)
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	w.env.Vault.Platform = nil
	if st := owner.must(200, "GET", "/v1/settings/receive-money", nil); st["available"] != false {
		t.Errorf("without the client: %v", st)
	}
	owner.must(409, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
}

// The sweep to the bank (N2): it needs the saved account, is published
// with no approval on its schedule, follows a new account, stops at once
// when turned off, and waits for a second person under four-eyes.
func TestReceiveMoneySweeps(t *testing.T) {
	w, _ := receiveWorld(t)
	ctx := context.Background()
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	setPIN(t, w, owner, "4829")
	weekly := map[string]any{"mode": "weekly", "day": "friday", "time": "17:00", "keep_kobo": 2000000}
	owner.must(409, "PUT", "/v1/settings/receive-money/sweep", weekly)
	owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", withPIN(map[string]any{"bank_code": "058", "account_number": "0123456789"}, "4829"))
	for _, bad := range []map[string]any{{"mode": "daily"}, {"mode": "weekly", "day": "friday"}, {"mode": "above", "above_kobo": 5000}} {
		owner.must(400, "PUT", "/v1/settings/receive-money/sweep", bad)
	}
	dev := keyFor(t, owner, "dev", "run.start", "invoice.read")
	dev.must(403, "PUT", "/v1/settings/receive-money/sweep", weekly)

	st := owner.must(200, "PUT", "/v1/settings/receive-money/sweep", weekly)
	sw, _ := st["sweep"].(map[string]any)
	if sw == nil || sw["mode"] != "weekly" || sw["day"] != "friday" || sw["time"] != "17:00" || sw["keep_kobo"] != float64(2000000) ||
		sw["fee_allowance_kobo"] != float64(10000) || sw["workflow_id"] == nil || sw["waiting"] != nil {
		t.Fatalf("sweep: %v", st["sweep"])
	}
	wf := sw["workflow_id"].(string)
	deployed := func() (string, string) {
		t.Helper()
		var def, cron string
		err := w.env.DB.Admin.QueryRow(ctx, `SELECT v.definition::text, COALESCE((SELECT cron FROM triggers WHERE workflow_id = d.workflow_id AND environment = 'prod'), '')
			FROM deployments d JOIN workflow_versions v ON v.workflow_id = d.workflow_id AND v.version = d.version WHERE d.workflow_id = $1 AND d.environment = 'prod'`, wf).Scan(&def, &cron)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ""
		}
		if err != nil {
			t.Fatal(err)
		}
		return def, cron
	}
	def, cron := deployed()
	if cron != "0 17 * * 5" || !strings.Contains(def, `"0123456789"`) || strings.Contains(def, `"approval"`) || !strings.Contains(def, `"pay_bank"`) {
		t.Errorf("the weekly sweep: %s %s", cron, def)
	}
	// Above an amount: the same workflow, hourly.
	st = owner.must(200, "PUT", "/v1/settings/receive-money/sweep", map[string]any{"mode": "above", "above_kobo": 20000000})
	if sw, _ := st["sweep"].(map[string]any); sw["workflow_id"] != wf || sw["above_kobo"] != float64(20000000) || sw["day"] != nil {
		t.Errorf("above: %v", sw)
	}
	if _, cron := deployed(); !strings.HasSuffix(cron, " * * * *") {
		t.Errorf("hourly: %q", cron)
	}
	// A new bank account goes into the sweep in the same change.
	owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", withPIN(map[string]any{"bank_code": "058", "account_number": "0123456780"}, "4829"))
	if def, _ := deployed(); !strings.Contains(def, `"0123456780"`) || strings.Contains(def, `"0123456789"`) {
		t.Errorf("the sweep kept the old account: %s", def)
	}
	// Off: out of prod at once; withdrawals untouched.
	st = owner.must(200, "PUT", "/v1/settings/receive-money/sweep", map[string]any{"mode": "off"})
	if sw, _ := st["sweep"].(map[string]any); sw["mode"] != "off" || st["withdraw_workflow_id"] == nil {
		t.Errorf("off: %v", st)
	}
	if def, cron := deployed(); def != "" || cron != "" {
		t.Errorf("still deployed when off: %q", cron)
	}
	// Under four-eyes, turning it on waits for a second person; turning it
	// off again withdraws the request, so approving cannot start it.
	owner.must(200, "PUT", "/v1/governance", map[string]any{"four_eyes_publish": true})
	st = owner.must(200, "PUT", "/v1/settings/receive-money/sweep", weekly)
	if sw, _ := st["sweep"].(map[string]any); !strings.Contains(fmt.Sprint(sw["waiting"]), "second person") {
		t.Errorf("under four-eyes: %v", sw)
	}
	if def, _ := deployed(); def != "" {
		t.Error("deployed before the second person approved")
	}
	// A second change under four-eyes: only the newest waits.
	owner.must(200, "PUT", "/v1/settings/receive-money/sweep", map[string]any{"mode": "weekly", "day": "monday", "time": "08:00"})
	var waiting int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM publish_requests WHERE workflow_id = $1 AND status = 'pending'`, wf).Scan(&waiting); err != nil || waiting != 1 {
		t.Errorf("pending requests after a second change: %d %v", waiting, err)
	}
	owner.must(200, "PUT", "/v1/settings/receive-money/sweep", map[string]any{"mode": "off"})
	var pending int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM publish_requests WHERE workflow_id = $1 AND status = 'pending'`, wf).Scan(&pending); err != nil || pending != 0 {
		t.Errorf("pending requests after off: %d %v", pending, err)
	}
}
