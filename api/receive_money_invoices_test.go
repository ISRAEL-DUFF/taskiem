package api_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/engine/ingest"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/matching"
	"github.com/israel-duff/taskiem/engine/moneylog"
	"github.com/israel-duff/taskiem/engine/secrets"
	"github.com/israel-duff/taskiem/engine/sender"
)

// A business with no payments service of its own sends invoices (on
// "main", the default, which it never connected), then turns on receiving
// money with Taskiem. Its customers still get an account number on
// Taskiem's wallet for those invoices, from the invoice's page and in the
// app, and a transfer into one pays its invoice once. Nobody is told
// payments are not set up.
func TestReceiveMoneyPaysInvoicesSentBefore(t *testing.T) {
	ctx := context.Background()
	w := newDoorShopWorld(t)
	f := newFakeWallets(t)
	if err := w.env.Registry.Register(iswallet.New(iswallet.Options{BaseURL: f.srv.URL, TestURL: f.srv.URL})); err != nil {
		t.Fatal(err)
	}
	w.env.Vault.Platform = secrets.PlatformClients{"iswallet": {"test": {"api_key": "isw_platform_test", "shared_client": "true"}}}
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce,
		MoneyLog: &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault},
		Rails:    &invoicing.RegistryRails{Pool: w.env.DB.App, Registry: w.env.Registry, Vault: w.env.Vault, Guard: w.env.Egress}}
	w.srv.Invoices.PayUnavailable = w.srv.InvoicePayUnavailable
	tolu, _ := w.personIn(t, "+2348031110041")
	chat := tolu.must(201, "POST", "/v1/me/chats", map[string]any{"business_id": w.biz, "from": "shop"})["id"].(string)

	// Two invoices before: one on the default connection, one naming
	// "main" itself.
	x := w.owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Tolu", "phone": "+2348031110041"}, "amount_kobo": 4500000},
		"Idempotency-Key", "rm-1")
	w.owner.must(200, "POST", "/v1/invoices/"+x["id"].(string)+"/send", nil, "Idempotency-Key", "rm-s-1")
	y := w.owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Tolu", "phone": "+2348031110041"}, "amount_kobo": 2000000,
		"connection": "main"}, "Idempotency-Key", "rm-2")
	sent := w.owner.must(200, "POST", "/v1/invoices/"+y["id"].(string)+"/send", nil, "Idempotency-Key", "rm-s-2")
	if x["connection"] != "main" || y["connection"] != "main" {
		t.Fatalf("the invoices' connections: %v %v", x["connection"], y["connection"])
	}

	w.owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "owner@mamas.test", "bvn": "22212345678"})
	var wallet string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, w.biz).Scan(&wallet); err != nil {
		t.Fatal(err)
	}

	// In the app.
	path := "/v1/me/chats/" + chat + "/invoices/" + x["id"].(string) + "/transfer"
	got := tolu.must(200, "POST", path, map[string]any{})
	if got["state"] != "open" || !strings.HasPrefix(fmt.Sprint(got["account_number"]), "88") || got["amount_kobo"] != float64(4500000) {
		t.Fatalf("the number in the app: %v", got)
	}
	if got["longer"] != true {
		t.Errorf("the wallet gives a day; longer is offered: %v", got["longer"])
	}

	// On the invoice's page.
	tok := invoicing.TokenHash(strings.TrimPrefix(sent["link"].(string), "https://forms.taskiem.test/i/"))
	var rid *uuid.UUID
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT taskiem_public_invoice_request($1, 'transfer', 0)`, tok).Scan(&rid); err != nil || rid == nil {
		t.Fatalf("request %v %v", err, rid)
	}
	if err := w.srv.Invoices.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	w.srv.WaitBackground()
	var status *string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT p.status FROM taskiem_public_invoice_payment($1) p WHERE p.kind = 'transfer'`, tok).Scan(&status); err != nil || status == nil || *status != "open" {
		t.Fatalf("the page sees %v %v", status, err)
	}

	// Both on the wallet; nobody told payments are not set up.
	var rails []string
	rows, err := w.env.DB.Admin.Query(ctx, `SELECT connector || '/' || connection || ' ' || status FROM customer_invoice_accounts WHERE tenant_id = $1 ORDER BY created_at`, w.biz)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		rails = append(rails, s)
	}
	rows.Close()
	if strings.Join(rails, ";") != "iswallet/taskiem open;iswallet/taskiem open" {
		t.Fatalf("the numbers: %v", rails)
	}
	for _, n := range w.owner.must(200, "GET", "/v1/notifications", nil)["notifications"].([]any) {
		if m := n.(map[string]any); m["title"] == "A customer could not pay online" {
			t.Errorf("told: %v", m)
		}
	}

	// Tolu pays into the app's number: the credit reaches the invoice, once.
	var pid, number string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT payment_id, account_number FROM customer_invoice_accounts WHERE invoice_id = $1`, x["id"]).Scan(&pid, &number); err != nil {
		t.Fatal(err)
	}
	h := &ingest.Handler{Store: w.env.Store, Secrets: w.env.Vault, Connections: w.env.Vault, Registry: w.env.Registry,
		MoneyLog: &moneylog.Log{Pool: w.env.DB.App, PII: w.env.Vault},
		Platform: map[string]ingest.Platform{"iswallet": {WebhookSecrets: map[string]string{"test": "whsec_platform_test"}}}}
	mux := http.NewServeMux()
	mux.Handle("/hooks/", http.StripPrefix("/hooks", h))
	edge := httptest.NewServer(mux)
	t.Cleanup(edge.Close)
	body := []byte(fmt.Sprintf(`{"id":"evt_rm1","event_type":"wallet.credit.posted","wallet_id":%q,"occurred_at":"2026-10-27T09:14:03Z","data":{"txn_id":"t-rm1",
		"provider_reference":"100004261027091402777777","amount":4500000,"amount_credited":4499000,"currency":"NGN",
		"virtual_account":{"reference":%q,"account_number":%q,"status":"active"}}}`, wallet, pid, number))
	for range 2 {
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
		m2 := &matching.Matcher{Invoices: w.srv.Invoices, PII: w.env.Vault}
		if err := m2.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	var st string
	var paid int64
	var payments int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT x.status, x.paid_kobo, (SELECT count(*) FROM customer_invoice_payments p WHERE p.invoice_id = x.id)
		FROM customer_invoices x WHERE x.id = $1`, x["id"]).Scan(&st, &paid, &payments); err != nil {
		t.Fatal(err)
	}
	if st != "paid" || paid != 4500000 || payments != 1 {
		t.Errorf("the invoice: %s paid %d in %d payments", st, paid, payments)
	}
}
