package flutterwave

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/ingest"
	"github.com/israel-duff/taskiem/engine/moneylog"
	rt "github.com/israel-duff/taskiem/engine/runtime/runtimetest"
)

// Knowing the business's verif-hash is not enough to put money in its
// books: a charge.completed Flutterwave has no record of is refused and
// nothing is recorded, so no invoice or order is marked paid by it. The
// real one is recorded once Flutterwave's own record bears it out.
func TestForgedChargeReachesNoMoneyLog(t *testing.T) {
	ctx := context.Background()
	e := rt.New(t)
	f := newFake(t)
	if err := e.Registry.Register(New(Options{BaseURL: f.URL})); err != nil {
		t.Fatal(err)
	}
	if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO environments (tenant_id, name) VALUES ($1, 'prod')`, e.Tenant)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Vault.CreateConnection(ctx, e.Tenant, "prod", "flutterwave", "main", "api_key",
		map[string]string{"secret_key": "FLWSECK_TEST-abc", "webhook_hash": "my-hash"}, "test"); err != nil {
		t.Fatal(err)
	}
	h := &ingest.Handler{Store: e.Store, Secrets: e.Vault, Connections: e.Vault, Registry: e.Registry,
		Egress: &egress.Guard{Blocked: func(netip.Addr) bool { return false }}, MoneyLog: &moneylog.Log{Pool: e.DB.App, PII: e.Vault}}
	srv := httptest.NewServer(http.StripPrefix("/hooks", h))
	t.Cleanup(srv.Close)
	deliver := func(body string) int {
		t.Helper()
		req, err := http.NewRequest("POST", srv.URL+"/hooks/"+e.Tenant.String()+"/connectors/flutterwave@1/event?env=prod", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("verif-hash", "my-hash")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, res.Body)
		_ = res.Body.Close()
		return res.StatusCode
	}
	entries := func() (n int, amount int64) {
		t.Helper()
		if err := db.InTenantTx(ctx, e.DB.App, []uuid.UUID{e.Tenant}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT count(*), COALESCE(sum(amount_kobo), 0) FROM money_entries WHERE reference = 'tsk_inv_1'`).Scan(&n, &amount)
		}); err != nil {
			t.Fatal(err)
		}
		return n, amount
	}

	// Forged: the right hash, an open invoice's reference, a made-up id.
	if st := deliver(`{"event":"charge.completed","data":{"id":4242,"tx_ref":"tsk_inv_1","amount":250000,"currency":"NGN","status":"successful"}}`); st != http.StatusUnauthorized {
		t.Errorf("a forged charge was answered %d, want 401", st)
	}
	if n, _ := entries(); n != 0 {
		t.Fatalf("a forged charge is in the money log (%d entries)", n)
	}
	// The real one, with another amount written into the delivery: refused.
	f.charges["285959875"] = `{"id":285959875,"tx_ref":"tsk_inv_1","amount":1500.5,"currency":"NGN","status":"successful"}`
	if st := deliver(`{"event":"charge.completed","data":{"id":285959875,"tx_ref":"tsk_inv_1","amount":250000,"currency":"NGN","status":"successful"}}`); st != http.StatusUnauthorized {
		t.Errorf("a real charge with another amount was answered %d, want 401", st)
	}
	// As Flutterwave has it: recorded, once.
	real := `{"event":"charge.completed","data":{"id":285959875,"tx_ref":"tsk_inv_1","amount":1500.5,"currency":"NGN","status":"successful"}}`
	for range 2 {
		if st := deliver(real); st != http.StatusAccepted && st != http.StatusOK {
			t.Fatalf("the real charge was answered %d", st)
		}
	}
	if n, amount := entries(); n != 1 || amount != 150050 {
		t.Errorf("the real charge: %d entries, %d kobo", n, amount)
	}
	// Flutterwave cannot be asked: not recorded, and to be sent again.
	f.down = true
	if st := deliver(`{"event":"charge.completed","data":{"id":77,"tx_ref":"tsk_inv_9","amount":10,"currency":"NGN","status":"successful"}}`); st != http.StatusServiceUnavailable {
		t.Errorf("with Flutterwave down the delivery was answered %d, want 503", st)
	}
}
