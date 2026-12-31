package api_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/ops"
)

// owing leaves business id with its trial over and its invoice unpaid.
func (w *world) owing(t *testing.T, id string) billing.Invoice {
	t.Helper()
	ctx, tenant := context.Background(), uuid.MustParse(id)
	if err := w.srv.Billing.Ensure(ctx, tenant, "user:u1"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE subscriptions SET period_start = now() - interval '15 days', trial_end = now() - interval '1 minute', period_end = now() - interval '1 minute' WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	if _, err := w.srv.Billing.Advance(ctx, tenant); err != nil {
		t.Fatal(err)
	}
	var in []billing.Invoice
	if err := db.InTenantTx(ctx, w.env.DB.App, []uuid.UUID{tenant}, func(tx pgx.Tx) (err error) {
		in, err = billing.Invoices(ctx, tx, tenant, 1)
		return err
	}); err != nil || len(in) != 1 {
		t.Fatalf("its invoice: %v %v", in, err)
	}
	return in[0]
}

// Finance sees who has not paid, sends the invoice again, and cancels it for
// another; Support sees and sends, no more; the rest see nothing.
func TestStaffSeeAndChangeTaskiemsInvoices(t *testing.T) {
	w := opsWorld(t)
	mail := opsBilling(t, w)
	acme := w.tenant(t, "Acme", "owner@acme.test")
	other := w.tenant(t, "Other", "owner@other.test")
	id := tenantOf(t, acme)
	in := w.owing(t, id)
	if err := w.srv.Billing.Ensure(context.Background(), uuid.MustParse(tenantOf(t, other)), "user:u1"); err != nil {
		t.Fatal(err)
	}
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	sup, sk := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	mod, _ := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	for _, p := range []string{"/subscriptions", "/invoices", "/invoices/" + in.ID.String(), "/invoices/" + in.ID.String() + "/pdf", "/invoice-issuer"} {
		mod.must(403, "GET", "/v1/ops"+p, nil)
	}

	l := sup.must(200, "GET", "/v1/ops/subscriptions?state=unpaid", nil)
	subs := l["subscriptions"].([]any)
	if len(subs) != 1 {
		t.Fatalf("unpaid: %v", l)
	}
	row := subs[0].(map[string]any)
	if row["name"] != "Acme" || row["invoice"] != in.Number || row["owed_kobo"] != float64(in.TotalKobo) || row["paused_at"] == nil || row["orders_stop_at"] == nil {
		t.Errorf("its row: %v", row)
	}
	if n := len(l["counts"].([]any)); n != 2 {
		t.Errorf("counts: %v", l["counts"])
	}
	if s := sup.must(200, "GET", "/v1/ops/subscriptions?state=trial", nil)["subscriptions"].([]any); len(s) != 1 {
		t.Errorf("on trial: %v", s)
	}

	month := time.Now().In(time.FixedZone("WAT", 3600)).Format("2006-01")
	for q, want := range map[string]int{"": 1, "?state=owed": 1, "?state=overdue": 0, "?state=paid": 0, "?month=" + month: 1, "?month=2020-01": 0, "?number=" + strings.ToLower(in.Number): 1, "?number=TKM-2020-000001": 0} {
		if got := sup.must(200, "GET", "/v1/ops/invoices"+q, nil)["invoices"].([]any); len(got) != want {
			t.Errorf("%q lists %d, want %d", q, len(got), want)
		}
	}
	sup.must(422, "GET", "/v1/ops/invoices?number=acme", nil)
	sup.must(400, "GET", "/v1/ops/invoices?month=soon", nil)

	path := "/v1/ops/invoices/" + in.ID.String()
	if d := sup.must(200, "GET", path, nil); d["owed"] != true || len(d["plans"].([]any)) != 0 || d["name"] != "Acme" {
		t.Errorf("support sees: %v", d)
	}
	if d := fin.must(200, "GET", path, nil); len(d["plans"].([]any)) != 6 { // on the website or not
		t.Errorf("finance has no plan to choose: %v", d)
	}
	sup.must(404, "GET", "/v1/ops/invoices/"+uuid.NewString(), nil)

	// Again, by Support: the owner has it as a PDF.
	before := len(mail.all())
	if out := sup.change(sk, 200, path+"/send", "ops.invoice.send", in.ID.String(), map[string]any{}); out["to"] != float64(1) {
		t.Errorf("sent: %v", out)
	}
	if m := mail.all()[before:]; len(m) != 1 || !strings.Contains(m[0], in.Number+".pdf") {
		t.Errorf("%d emails", len(m))
	}
	sup.change(sk, 409, path+"/send", "ops.invoice.send", in.ID.String(), map[string]any{})
	w.loggedBoth(t, id, in.ID.String(), "ops.invoice.send", "billing.invoice.send")

	// Cancelled for a smaller plan, by Finance alone.
	sup.must(403, "POST", path+"/cancel", map[string]any{"end": true, "reason": "They asked"})
	fin.change(fk, 422, path+"/cancel", "ops.invoice.cancel", in.ID.String(), map[string]any{})
	out := fin.change(fk, 200, path+"/cancel", "ops.invoice.cancel", in.ID.String()+"/starter/monthly", map[string]any{"plan": "starter", "interval": "monthly"})
	next, _ := out["next"].(string)
	if next == "" {
		t.Fatalf("cancelled: %v", out)
	}
	w.srv.WaitBackground()
	if !strings.Contains(strings.Join(mail.all(), "\n"), "takes its place") {
		t.Error("its owner was not told")
	}
	w.loggedBoth(t, id, in.ID.String(), "ops.invoice.cancel", "billing.invoice.cancel")
	fin.change(fk, 409, path+"/cancel", "ops.invoice.cancel", in.ID.String()+"/end", map[string]any{"end": true})
	// A passkey given for ending it does not start another plan.
	st, _ := fin.do("POST", "/v1/ops/invoices/"+next+"/cancel", map[string]any{"plan": "growth", "interval": "monthly", "reason": "They asked", "step_up": fin.stepUp(fk, "ops.invoice.cancel", next+"/end")})
	if st != 403 && st != 401 {
		t.Errorf("another's passkey: %d", st)
	}
	fin.change(fk, 200, "/v1/ops/invoices/"+next+"/cancel", "ops.invoice.cancel", next+"/end", map[string]any{"end": true})
	if s := fin.must(200, "GET", "/v1/ops/subscriptions?state=unpaid", nil)["subscriptions"].([]any); len(s) != 0 {
		t.Errorf("still unpaid: %v", s)
	}
}

// Who the invoices are from is Finance's to say, is printed on those issued
// after, and shows on the business's own.
func TestStaffSayWhoTheInvoicesAreFrom(t *testing.T) {
	w := opsWorld(t)
	opsBilling(t, w)
	fin, fk := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	sup, _ := enrolOperator(t, w, "sup@taskiem.test", ops.Support)
	if d := sup.must(200, "GET", "/v1/ops/invoice-issuer", nil); d["issuer"] != nil {
		t.Errorf("at first: %v", d)
	}
	set := func(want int, body map[string]any) {
		t.Helper()
		fin.change(fk, want, "/v1/ops/invoice-issuer", "ops.invoice.issuer", "invoices", body)
	}
	set(422, map[string]any{"name": "", "address": "1 Marina"})
	set(422, map[string]any{"name": "Taskiem Limited", "address": "1 Marina", "tin": "?"})
	set(422, map[string]any{"name": "Taskiem Limited", "address": "1 Marina", "email": "me"})
	sup.must(403, "POST", "/v1/ops/invoice-issuer", map[string]any{"name": "X", "address": "Y"})
	set(204, map[string]any{"name": "Taskiem Limited", "address": "1 Marina\nLagos", "tin": "12345678-0001"})
	if d := sup.must(200, "GET", "/v1/ops/invoice-issuer", nil)["issuer"].(map[string]any); d["tin"] != "12345678-0001" {
		t.Errorf("then: %v", d)
	}
	acme := w.tenant(t, "Acme", "owner@acme.test")
	in := w.owing(t, tenantOf(t, acme))
	if i := in.Issuer(); i == nil || i.Name != "Taskiem Limited" {
		t.Fatalf("issued by %+v", i)
	}
	for p, h := range map[string]*http.Client{"/v1/billing/invoices/" + in.ID.String() + "?format=pdf": http.DefaultClient, "/v1/ops/invoices/" + in.ID.String() + "/pdf": fin.http} {
		req, _ := http.NewRequest("GET", w.base+p, nil)
		if h == http.DefaultClient {
			req.Header.Set("Authorization", "Bearer "+acme.token)
		}
		resp, err := h.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != 200 || !strings.HasPrefix(string(raw), "%PDF") {
			t.Errorf("%s: %d %.60q", p, resp.StatusCode, raw)
		}
	}
}

// loggedBoth is both, for something of a business's rather than all of it.
func (w *world) loggedBoth(t *testing.T, tenant, target, platform, own string) {
	t.Helper()
	var p, o int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT
		(SELECT count(*) FROM audit_log WHERE action = $3 AND target = $2 AND tenant_id <> $1::uuid AND detail::text LIKE '%They asked%'),
		(SELECT count(*) FROM audit_log WHERE action = $4 AND tenant_id = $1::uuid AND detail::text LIKE '%They asked%')`, tenant, target, platform, own).Scan(&p, &o); err != nil || p == 0 || o == 0 {
		t.Errorf("%s recorded %d times, %s %d times (%v)", platform, p, own, o, err)
	}
}
