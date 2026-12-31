package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/xenibase"
	"github.com/israel-duff/taskiem/connectors/xenibase/xenibasetest"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
)

// A business is closed at once, can be opened again for 30 days, and then
// what it kept is removed but for its books.
func TestOpsCloseABusiness(t *testing.T) {
	w := newRecoveryWorld(t)
	pg := xenibasetest.New(t)
	pg.AddToken(xenibasetest.Token{Secret: tablesPlatformToken, Name: "platform", Scopes: []string{"read", "write", "admin"}, ExpiresAt: time.Now().Add(365 * 24 * time.Hour)})
	if err := w.env.Registry.Register(xenibase.New(xenibase.Options{BaseURL: pg.URL})); err != nil {
		t.Fatal(err)
	}
	w.srv.Tables = &datatables.Service{Pool: w.env.DB.App, Vault: w.env.Vault, Egress: w.env.Egress, Logger: w.srv.Logger,
		Platform: datatables.Platform{URL: pg.URL, Token: tablesPlatformToken, Org: pg.OrgID}, ConnectorURL: pg.URL, PollInterval: time.Millisecond}
	withStock(w.world)
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	id := tenantOf(t, owner)
	w.pin(t, userID(t, owner))
	other := w.tenant(t, "Bisi Foods", "bisi@foods.test")
	otherID := tenantOf(t, other)
	for _, c := range []*client{owner, other} {
		c.must(200, "POST", "/v1/stock/setup", nil)
		c.must(201, "POST", "/v1/stock/items", map[string]any{"name": "Slides", "quantity": 4, "unit": "pair", "category": "Sandals"}, "Idempotency-Key", uuid.NewString())
		c.must(201, "POST", "/v1/tables", map[string]any{"name": "debtors", "title": "Debtors", "columns": []map[string]any{{"name": "name", "type": "text"}}})
	}
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	var wallet string
	if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT wallet_id FROM receive_money WHERE tenant_id = $1`, id).Scan(&wallet); err != nil {
		t.Fatal(err)
	}
	projects := len(pg.Projects())
	fin, fk := enrolOperator(t, w.world, "fin@taskiem.test", ops.Finance)
	stands := func(tenant string) string {
		t.Helper()
		var s string
		if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT status FROM tenants WHERE id = $1`, tenant).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	sweep := func() {
		t.Helper()
		if err := w.srv.ClosingSweep(context.Background()); err != nil {
			t.Fatal(err)
		}
		w.srv.WaitBackground()
	}
	due := func() {
		t.Helper()
		w.exec(t, `UPDATE tenant_closings SET remove_at = now() - interval '1 minute', try_at = now() - interval '1 minute' WHERE reopened_at IS NULL AND removed_at IS NULL`)
	}
	closing := func() map[string]any {
		t.Helper()
		return w.sup.must(200, "GET", "/v1/ops/tenants/"+id+"/closing", nil)
	}

	// Not while its wallet holds money, nor a person's own space.
	w.sv.SetBalance(wallet, 500_000)
	w.sup.askTo(w.sk, 409, "business.close", id, "They stopped trading", nil)
	w.sv.SetBalance(wallet, 0)
	w.sup.askTo(w.sk, 404, "business.close", w.space.String(), "x", nil)
	w.sup.askTo(w.sk, 409, "business.reopen", id, "x", nil)
	// Nor while a bill's payment or a rider's pay is on its way, or unknown.
	bill := `SET LOCAL session_replication_role = replica; INSERT INTO bill_payments (id, tenant_id, bill_id, amount_kobo, token, connection, bank_code, account_number, created_by)
		VALUES (gen_random_uuid(), '` + id + `', gen_random_uuid(), 5000, 'INV-1/AAAA', 'iswallet', '058', '0123456789', 'x')`
	rider := `SET LOCAL session_replication_role = replica; INSERT INTO rider_payouts (id, tenant_id, batch_id, rider_id, deliveries, fees_kobo, owed_kobo, net_kobo)
		VALUES (gen_random_uuid(), '` + id + `', gen_random_uuid(), gen_random_uuid(), 1, 5000, 0, 5000)`
	for _, x := range [][2]string{{bill, `UPDATE bill_payments SET status = 'unknown'`}, {`SELECT 1`, `DELETE FROM bill_payments`}, {rider, `DELETE FROM rider_payouts`}} {
		w.exec(t, x[0])
		if out := w.sup.askTo(w.sk, 409, "business.close", id, "They stopped trading", nil); out != "" {
			t.Errorf("asked for: %s", out)
		}
		w.exec(t, x[1])
	}

	// Asked for by Support or Finance, agreed to by an Owner only.
	q := w.sup.askTo(w.sk, 201, "business.close", id, "They stopped trading", nil)
	if closing()["asked"] != "close" {
		t.Errorf("asked: %v", closing())
	}
	w.mod.decide(w.mk, 403, q, "approve", "")
	// Looked at again when it is approved: money came, or is on its way.
	w.sv.SetBalance(wallet, 500_000)
	w.boss.decide(w.bk, 409, q, "approve", "")
	w.sv.SetBalance(wallet, 0)
	w.exec(t, rider)
	w.boss.decide(w.bk, 409, q, "approve", "")
	w.exec(t, `DELETE FROM rider_payouts`)
	// Its wallet is asked with no transaction open: one holds the record all
	// staff write to.
	asked, open := 0, 0
	w.sv.Asked = func(string) {
		var n int
		if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND state = 'idle in transaction'`).Scan(&n); err != nil {
			t.Error(err)
		}
		asked, open = asked+1, open+n
	}
	before := len(w.mail.all())
	w.boss.decide(w.bk, 200, q, "approve", "")
	w.sv.Asked = nil
	if asked == 0 || open != 0 {
		t.Errorf("its wallet was asked %d times, with %d transactions open", asked, open)
	}
	if stands(id) != "suspended" || stands(otherID) != "active" {
		t.Fatalf("closed: %s, the other %s", stands(id), stands(otherID))
	}
	if m := sentTo(t, w.world, w.mail, before, "ada@obi.test"); len(m) != 1 || !strings.Contains(m[0], "closed on Taskiem") {
		t.Errorf("the owner was told: %q", m)
	}
	owner.must(401, "GET", "/v1/stock", nil)
	w.sup.askTo(w.sk, 409, "business.close", id, "Again", nil)
	// It is opened again, never just resumed.
	w.mod.must(409, "POST", "/v1/ops/tenants/"+id+"/resume", map[string]any{"reason": "x", "step_up": w.mod.stepUp(w.mk, "ops.tenant.resume", id)})
	if n := w.count(t, `SELECT count(*) FROM taskiem_billing_due(now() + interval '99 years', 999) d WHERE d.tenant_id = $1`, id); n != 0 {
		t.Error("a closed business is billed")
	}

	q = fin.askTo(fk, 201, "business.reopen", id, "They changed their mind", nil)
	w.boss.decide(w.bk, 200, q, "approve", "")
	if stands(id) != "active" {
		t.Fatalf("opened again: %s", stands(id))
	}

	// One its partner had suspended goes back to its partner's hands.
	held := func() string {
		t.Helper()
		var by string
		if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT COALESCE(suspended_by, 'nobody') FROM tenants WHERE id = $1`, id).Scan(&by); err != nil {
			t.Fatal(err)
		}
		return by
	}
	w.exec(t, `UPDATE tenants SET status = 'suspended', suspended_by = 'partner' WHERE id = $1`, id)
	q = w.sup.askTo(w.sk, 201, "business.close", id, "They stopped trading", nil)
	w.boss.decide(w.bk, 200, q, "approve", "")
	if held() != "operator" {
		t.Errorf("closed, held by %s", held())
	}
	q = w.sup.askTo(w.sk, 201, "business.reopen", id, "They changed their mind", nil)
	w.boss.decide(w.bk, 200, q, "approve", "")
	if stands(id) != "suspended" || held() != "partner" {
		t.Errorf("opened again: %s by %s", stands(id), held())
	}
	// That one can be asked to be suspended by us, once.
	q = w.sup.askTo(w.sk, 201, "business.suspend", id, "It sells fakes", nil)
	w.mod.decide(w.mk, 200, q, "approve", "")
	if held() != "operator" {
		t.Errorf("suspended by us, held by %s", held())
	}
	w.sup.askTo(w.sk, 409, "business.suspend", id, "Again", nil)
	q = w.sup.askTo(w.sk, 201, "business.close", id, "They stopped trading", nil)
	w.boss.decide(w.bk, 200, q, "approve", "")
	q = w.sup.askTo(w.sk, 201, "business.reopen", id, "They changed their mind", nil)
	w.boss.decide(w.bk, 200, q, "approve", "")
	if stands(id) != "suspended" || held() != "operator" {
		t.Errorf("suspended by us and opened again: %s by %s", stands(id), held())
	}
	q = w.sup.askTo(w.sk, 201, "business.resume", id, "It does not", nil)
	w.mod.decide(w.mk, 200, q, "approve", "")

	// Closed again: a week before, its owner hears once more.
	q = w.sup.askTo(w.sk, 201, "business.close", id, "They stopped trading", nil)
	w.boss.decide(w.bk, 200, q, "approve", "")
	sweep()
	if n := w.count(t, `SELECT count(*) FROM tenant_closings WHERE reminded_at IS NOT NULL`); n != 0 {
		t.Error("reminded on the first day")
	}
	w.exec(t, `UPDATE tenant_closings SET try_at = now() - interval '1 minute' WHERE reopened_at IS NULL`)
	before = len(w.mail.all())
	sweep()
	if m := sentTo(t, w.world, w.mail, before, "ada@obi.test"); len(m) != 1 || !strings.Contains(m[0], "for good on") {
		t.Errorf("reminded: %q", m)
	}

	// Its day comes, but someone paid in meanwhile: it waits, and an Owner of ours hears once.
	due()
	w.sv.SetBalance(wallet, 700_000)
	before = len(w.mail.all())
	sweep()
	due()
	sweep()
	if l := closing()["closings"].([]any)[0].(map[string]any); !strings.Contains(l["held"].(string), "holds money") || l["started_at"] != nil {
		t.Errorf("held: %v", l)
	}
	if n := len(sentTo(t, w.world, w.mail, before, "boss@taskiem.test")); n != 1 {
		t.Errorf("staff heard %d times", n)
	}
	if n := w.count(t, `SELECT count(*) FROM stock_items WHERE tenant_id = $1`, id); n != 1 {
		t.Error("removed though its wallet holds money")
	}

	// Then it goes, and nobody else's does.
	w.sv.SetBalance(wallet, 900) // less than the bank takes to send it
	due()
	sweep()
	if stands(id) != "deleted" || stands(otherID) != "active" {
		t.Fatalf("removed: %s, the other %s; %v", stands(id), stands(otherID), closing())
	}
	if got := len(pg.Projects()); got != projects-1 {
		t.Errorf("data projects: %d of %d", got, projects)
	}
	nothingLeft(t, w.world, id, otherID)
	if n := w.count(t, `SELECT count(*) FROM subject_keys WHERE tenant_id = $1 AND wrapped_key IS NOT NULL`, id) + w.count(t, `SELECT count(*) FROM tenant_keys WHERE tenant_id = $1 AND destroyed_at IS NULL`, id); n != 0 {
		t.Errorf("%d keys are left", n)
	}
	other.must(200, "GET", "/v1/stock", nil)
	w.sup.askTo(w.sk, 409, "business.reopen", id, "x", nil)
	w.sup.askTo(w.sk, 404, "business.close", id, "x", nil)
	// The owner's own account is as it was, with no business in it.
	if n := w.count(t, `SELECT count(*) FROM users WHERE lower(email) = 'ada@obi.test' AND status = 'active'`); n != 1 {
		t.Error("the owner's account went with it")
	}
	sweep()
}

// nothingLeft checks that a removed business keeps no row in any table whose
// rows go, and that another business keeps its own.
func nothingLeft(t *testing.T, w *world, id, otherID string) {
	t.Helper()
	rows, err := w.env.DB.Admin.Query(t.Context(), `SELECT c.relname FROM pg_policy p JOIN pg_class c ON c.oid = p.polrelid JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'tenant_id' WHERE p.polname = 'closing'`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, s)
	}
	rows.Close()
	if len(tables) < 300 {
		t.Errorf("only %d tables are cleared", len(tables))
	}
	kept := 0
	for _, x := range tables {
		if n := w.one(t, `SELECT count(*) FROM `+x+` WHERE tenant_id = $1`, id); n != 0 {
			t.Errorf("%s keeps %d rows", x, n)
		}
		if otherID == "" {
			continue
		}
		kept += w.one(t, `SELECT count(*) FROM `+x+` WHERE tenant_id = $1`, otherID)
	}
	if kept == 0 && otherID != "" {
		t.Error("the other business lost its data")
	}
}

// One that did everything goes as whole as one that did little: orders from
// a linked business, paid, refunded and not yet paid, customers, invoices,
// workflows that ran and that wait. What the other side keeps of it stays.
func TestOpsRemovesABusinessInFullUse(t *testing.T) {
	w := newPayNowWorld(t, true)
	flow := publishFlow(t, w.seller, loanFlow)
	for i := range 2 {
		w.seller.must(201, "POST", "/v1/workflows/"+flow+"/runs", map[string]any{"input": map[string]any{"bvn": "22212345678", "amount": 5000}}, "Idempotency-Key", fmt.Sprint(i))
	}
	w.env.Drain(t)
	if err := db.InTenantTx(t.Context(), w.env.DB.App, []uuid.UUID{uuid.MustParse(w.sellerID)}, func(tx pgx.Tx) error {
		_, err := w.srv.Invoices.NewBookCustomer(t.Context(), tx, uuid.MustParse(w.sellerID), "Bola Ade", "08030000042", "test")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	w.seller.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Bola Ade", "phone": "08030000042"},
		"lines": []map[string]any{{"description": "Sacks", "quantity": 1, "unit_kobo": 1000000}}}, "Idempotency-Key", "i")
	for _, then := range []string{"keep", "refund", "leave unpaid"} {
		id, ref := w.order("now")
		w.accept(ref)
		if then == "leave unpaid" {
			continue
		}
		w.fromWallet(id)
		if then == "refund" {
			w.seller.must(200, "POST", "/v1/trade-orders/"+ref+"/cancel", nil)
			drainLinked(t, w.world)
		}
	}
	for _, x := range []string{"storefront_orders", "link_orders", "link_refunds", "link_messages", "runs", "run_events", "workflow_versions", "customer_invoices", "invoice_customers", "money_entries"} {
		if w.count(`SELECT count(*) FROM `+x+` WHERE tenant_id = $1`, w.sellerID) == 0 {
			t.Errorf("%s: nothing to remove, so nothing is tested", x)
		}
	}
	w.sv.SetBalance(w.sellerOwn, 0)
	w.sv.SetBalance(w.buyerOwn, 0)
	bills := w.count(`SELECT count(*) FROM bills WHERE tenant_id = $1`, w.buyerID)
	for _, x := range []struct{ id, other string }{{w.sellerID, w.buyerID}, {w.buyerID, ""}} {
		w.exec(`UPDATE tenants SET status = 'suspended' WHERE id = $1`, x.id)
		w.exec(`INSERT INTO tenant_closings (tenant_id, reason, closed_by, reminded_at, remove_at, try_at) VALUES ($1, 'They stopped trading', 'boss@taskiem.test', now(), now() - interval '1 minute', now() - interval '1 minute')`, x.id)
		if err := w.srv.ClosingSweep(t.Context()); err != nil {
			t.Fatal(err)
		}
		w.srv.WaitBackground()
		var status string
		var held *string
		if err := w.env.DB.Admin.QueryRow(t.Context(), `SELECT t.status, c.held FROM tenants t JOIN tenant_closings c ON c.tenant_id = t.id WHERE t.id = $1`, x.id).Scan(&status, &held); err != nil || status != "deleted" {
			t.Fatalf("%s, held: %v (%v)", status, held, err)
		}
		nothingLeft(t, w.world, x.id, x.other)
		if x.other != "" && w.count(`SELECT count(*) FROM bills WHERE tenant_id = $1`, x.other) != bills {
			t.Error("the buyer lost its bills")
		}
	}
}
