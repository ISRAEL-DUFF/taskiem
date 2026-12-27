package api_test

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/ops"
)

// A business is found by what someone has in hand, whole; only its name
// may be typed in part. A person's own money space opens by its id alone.
func TestStaffFindABusiness(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	acme, other := w.tenant(t, "Ada 100% Foods", "owner@acme.test"), w.tenant(t, "Ada Cloth", "owner@cloth.test")
	id, cloth := tenantOf(t, acme), tenantOf(t, other)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	sf := uuid.New()
	exec(`INSERT INTO storefronts (id, tenant_id, slug, published_slug, status, draft, created_by) VALUES ($1, $2, 'ada-foods', 'ada-foods', 'published', '{}', 'x')`, sf, id)
	exec(`INSERT INTO public_hosts (host, tenant_id, kind, site_id) VALUES ('shop.adafoods.example', $1, 'storefront', $2)`, id, sf)
	exec(`INSERT INTO storefront_domains (id, tenant_id, storefront_id, host, token, created_by) VALUES (gen_random_uuid(), $1, $2, 'adabakes.example', 'taskiem-domain-verify=' || repeat('t', 32), 'x')`, id, sf)
	exec(`INSERT INTO whatsapp_numbers (phone_number_id, tenant_id, waba_id, display_number, source, status, created_by) VALUES ('100100100100', $1, '100100100101', '+2348030001001', 'manual', 'active', 'x')`, id)
	conn := uuid.New()
	exec(`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status) VALUES ($1, $2, 'prod', 'iswallet', 'main', 'none', 'active')`, conn, id)
	exec(`INSERT INTO receive_money (tenant_id, environment, connection_id, mode, wallet_id, owner_type, account_reference, account_number, created_by)
		VALUES ($1, 'prod', $2, 'live', 'W1', 'client_end_business', 'R1', '9012345678', 'x')`, id, conn)
	space := uuid.New()
	exec(`INSERT INTO tenants (id, name, plan_id, kind) SELECT $1, 'Ada Person', plan_id, 'personal' FROM tenants WHERE id = $2`, space, id)
	sup, _ := enrolOperator(t, w, "support@taskiem.test", ops.Support)

	find := func(q, filter string) string {
		t.Helper()
		var got []string
		for _, x := range sup.must(200, "GET", "/v1/ops/tenants?q="+url.QueryEscape(q)+"&filter="+filter, nil)["tenants"].([]any) {
			x := x.(map[string]any)
			who := map[any]string{id: "foods", cloth: "cloth", space.String(): "space"}[x["id"]]
			if who == "" {
				continue // the tests' own
			}
			got = append(got, strings.TrimSuffix(who+":"+x["found"].(string), ":"))
		}
		return strings.Join(got, " ")
	}
	for q, want := range map[string]string{
		"":                  "cloth foods",
		"ada":               "cloth:name foods:name",
		"100% f":            "foods:name",
		"a%f":               "",
		strings.ToUpper(id): "foods:id",
		space.String():      "space:id",
		"Ada Person":        "",
		"ada-foods":         "foods:page",
		"ada-food":          "",
		// The first word of someone else's address, or of an email, is nobody's page.
		"https://ada-foods.example/food":      "",
		"ada-foods@mail.example":              "",
		"https://Shop.AdaFoods.example/":      "foods:website",
		"www.shop.adafoods.example":           "foods:website",
		"adafoods.example":                    "",
		"www.adabakes.example":                "foods:website_claimed",
		"0803 000 1001":                       "foods:whatsapp",
		"2348030001001":                       "foods:whatsapp",
		"https://wa.me/2348030001001?text=hi": "foods:whatsapp",
		"+2348030001001":                      "foods:whatsapp",
		"08030001":                            "",
		"9012345678":                          "foods:account",
		"901234567":                           "",
	} {
		if got := find(q, ""); got != want {
			t.Errorf("%q finds %q, want %q", q, got, want)
		}
	}
	exec(`UPDATE tenants SET status = 'suspended' WHERE id = $1`, cloth)
	if got := find("", "suspended"); got != "cloth" {
		t.Errorf("suspended: %q", got)
	}
	sup.must(400, "GET", "/v1/ops/tenants?filter=rich", nil)
	sup.must(400, "GET", "/v1/ops/tenants?q=a%00b", nil)

	// A person's own money space: who holds it can stop it, and nothing of
	// it is shown.
	out := sup.must(200, "GET", "/v1/ops/tenants/"+space.String(), nil)
	if len(out) != 1 || out["tenant"].(map[string]any)["kind"] != "personal" {
		t.Errorf("a person's own space shows: %v", out)
	}
}

// A business's page says how each part of it is doing, and nothing of what
// is in it.
func TestOneBusinessPage(t *testing.T) {
	ctx := context.Background()
	w := opsWorld(t)
	acme := w.tenant(t, "Ada Foods", "owner@acme.test")
	id := tenantOf(t, acme)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.env.DB.Admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	sf := uuid.New()
	exec(`INSERT INTO storefronts (id, tenant_id, slug, published_slug, status, draft, orders_paused, created_by) VALUES ($1, $2, 'ada-foods', 'ada-foods', 'published', '{}', 'this month''s 100 orders, the plan''s limit', 'x')`, sf, id)
	exec(`INSERT INTO storefront_domains (id, tenant_id, storefront_id, host, token, is_primary, verified_at, created_by) VALUES (gen_random_uuid(), $1, $2, 'adafoods.test', 'taskiem-domain-verify=' || repeat('t', 32), true, now(), 'x')`, id, sf)
	exec(`INSERT INTO storefront_orders (id, tenant_id, kind, reference, status_hash, status, customer, subject_id, total_kobo, payment, decided_at)
		SELECT gen_random_uuid(), $1, 'chat', 'R-' || n, sha256(convert_to('R-' || n, 'UTF8')), CASE n WHEN 1 THEN 'received' ELSE 'accepted' END, '{"name": "Secret Customer"}', 'x', 500000, 'none', CASE n WHEN 1 THEN NULL ELSE now() END
		FROM generate_series(1, 3) n`, id)
	conn := uuid.New()
	exec(`INSERT INTO connections (id, tenant_id, environment, connector, name, auth_type, status) VALUES ($1, $2, 'prod', 'iswallet', 'main', 'none', 'active')`, conn, id)
	exec(`INSERT INTO receive_money (tenant_id, environment, connection_id, mode, wallet_id, owner_type, account_reference, account_number, account_name, created_by)
		VALUES ($1, 'prod', $2, 'live', 'W1', 'client_end_business', 'R1', '9012345678', 'x', 'x')`, id, conn)
	payout := func(status string, corrects *uuid.UUID) *uuid.UUID {
		e := uuid.New()
		exec(`INSERT INTO money_entries (id, tenant_id, entry_key, occurred_at, direction, kind, amount_kobo, currency, status, channel, reference, source, corrects)
			VALUES ($1::uuid, $2, $1::uuid::text, now(), 'out', 'payout', 100, 'NGN', $3, 'iswallet/taskiem', $1::uuid::text, 'event', $4)`, e, id, status, corrects)
		return &e
	}
	payout("pending", nil)
	payout("failed", payout("pending", nil))
	payout("settled", payout("pending", nil))
	exec(`INSERT INTO school_settings (tenant_id, enabled, updated_by) VALUES ($1, true, 'x') ON CONFLICT (tenant_id) DO UPDATE SET enabled = true`, id)
	class := uuid.New()
	exec(`INSERT INTO school_classes (id, tenant_id, name, class_order, created_by) VALUES ($1, $2, 'Primary 1', 1, 'x')`, class, id)
	exec(`INSERT INTO school_students (id, tenant_id, admission_number, subject_id, details, status, class_id, created_by)
		SELECT gen_random_uuid(), $1, 'A' || n, 'child-' || n, '{"name": "Secret Child"}', 'active', $2, 'x' FROM generate_series(1, 2) n`, id, class)

	// Money sent to someone is a payment, not a withdrawal.
	exec(`INSERT INTO payments (id, tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, prepared_by, status, provider_channel, payout_ref)
		VALUES (gen_random_uuid(), $1, 'Secret Payee', 'Bank', '1', '{}', '1234', 100, 'wages', 'x', 'failed', 'iswallet/taskiem', $2)`, id, payout("failed", nil).String())
	exec(`INSERT INTO payments (id, tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, prepared_by, status)
		VALUES (gen_random_uuid(), $1, 'Secret Payee', 'Bank', '1', '{}', '1234', 100, 'bill', 'x', 'unknown')`, id)
	invoice := func(number, kind string, due, void *string) {
		exec(`INSERT INTO customer_invoices (id, tenant_id, number, customer, subject_id, lines, total_kobo, connection, fee_paid_by, allow_part_payments, created_by, kind, due_on, void_reason, voided_at, recorded_at)
			VALUES (gen_random_uuid(), $1, $2, '{"name": "Secret Debtor"}', 'x', '[]', 100, 'main', 'business', false, 'x', $3, $4::date, $5::text, CASE WHEN $5::text IS NOT NULL THEN now() END, now())`, id, number, kind, due, void)
	}
	past, wrong := "2020-01-01", "wrong"
	invoice("1", "invoice", nil, nil)
	invoice("2", "invoice", &past, nil)
	invoice("3", "credit", nil, nil)
	invoice("4", "invoice", nil, &wrong)
	member := uuid.New()
	exec(`INSERT INTO users (id, email, name, status) VALUES ($1, 'secret@member.test', 'Secret Member', 'active')`, member)
	exec(`INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'mrs_secret')`, id, member)
	exec(`INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at) VALUES (sha256('secret-session'), $1, $2, now())`, member, id)
	flow := uuid.New()
	exec(`INSERT INTO workflows (id, tenant_id, name, created_by) VALUES ($1, $2, 'secret-flow', $3)`, flow, id, member)
	exec(`INSERT INTO workflow_versions (workflow_id, tenant_id, version, definition, digest) VALUES ($1, $2, 1, '{}', sha256('x'))`, flow, id)
	exec(`INSERT INTO runs (id, tenant_id, workflow_id, version, environment, started_at, status, ended_at)
		SELECT gen_random_uuid(), $1, $2, 1, 'prod', now() - n * interval '1 day', CASE n WHEN 1 THEN 'failed' WHEN 2 THEN 'needs_reconciliation' ELSE 'completed' END, CASE n WHEN 2 THEN NULL ELSE now() END FROM unnest(ARRAY[1, 2, 3, 40]) n`, id, flow)
	// The harness replays every run it finds: these have no history.
	t.Cleanup(func() { exec(`DELETE FROM runs WHERE tenant_id = $1`, id) })
	exec(`INSERT INTO tenant_usage (tenant_id, day, runs_started) VALUES ($1, (now() AT TIME ZONE 'UTC')::date - 1, 3), ($1, (now() AT TIME ZONE 'UTC')::date - 40, 1)`, id)
	chat := uuid.New()
	exec(`INSERT INTO customer_conversations (id, tenant_id, phone_number_id, subject_id, who) VALUES ($1, $2, '1', 'x', '{"name": "Secret Customer"}')`, chat, id)
	exec(`INSERT INTO customer_messages (id, tenant_id, conversation_id, mine, kind, body, delivery, created_at)
		SELECT gen_random_uuid(), $1, $2, n < 4, 'text', '{"text": "Secret Words"}', CASE n WHEN 1 THEN 'failed' ELSE 'sent' END, now() FROM generate_series(1, 5) n`, id, chat)
	exec(`INSERT INTO whatsapp_outbox (id, tenant_id, kind, dedup_key, user_id, status, finished_at) VALUES (gen_random_uuid(), $1, 'notice', 'a', $2, 'dead', now())`, id, member)
	exec(`INSERT INTO whatsapp_outbox (id, tenant_id, kind, dedup_key, reach_reference, status, finished_at) SELECT gen_random_uuid(), $1, 'message', n::text, 'x', 'dead', now() FROM generate_series(1, 2) n`, id)

	mod, _ := enrolOperator(t, w, "mod@taskiem.test", ops.Moderator)
	fin, _ := enrolOperator(t, w, "fin@taskiem.test", ops.Finance)
	out := fin.must(200, "GET", "/v1/ops/tenants/"+id, nil)
	cards := out["cards"].(map[string]any)
	at := func(path string) any {
		var x any = cards
		for _, k := range strings.Split(path, ".") {
			m, _ := x.(map[string]any)
			x = m[k]
		}
		return x
	}
	for path, want := range map[string]any{
		"period.now.orders": 2.0, "period.now.sales_kobo": 1000200.0, "period.now.wallet_out": 2.0,
		"selling.page.address": "ada-foods", "selling.page.status": "published", "selling.page.paused": "this month's 100 orders, the plan's limit",
		"selling.to_accept.count": 1.0,
		"money.wallet.mode":       "live", "money.wallet.has_number": true, "money.wallet.problem": false,
		"money.withdrawals_waiting.count": 1.0, "money.withdrawals_failed": 1.0,
		"money.payments_failed": 1.0, "money.payments_unknown.count": 1.0,
		"money.invoices_open": 3.0, "money.invoices_overdue": 1.0, "schools.pupils": 2.0,
		"automation.workflows": 1.0, "automation.live": 0.0, "automation.runs": 3.0, "automation.failed": 1.0, "automation.to_check.count": 1.0,
		"period.now.runs": 3.0, "period.before.runs": 1.0, "channels.staff_failed": 1.0, "channels.notices_failed": 2.0, "channels.sent": 3.0, "channels.failed": 1.0,
	} {
		if got := at(path); got != want {
			t.Errorf("%s = %v, want %v", path, got, want)
		}
	}
	if at("team.last_seen") == nil {
		t.Error("a member signed in, and nobody was seen")
	}
	if roles := toJSON(at("team.roles")); !strings.Contains(roles, `{"count":1,"role":""}`) {
		t.Errorf("a role the business made: %s", roles)
	}
	if owners := at("team.owners").([]any); len(owners) != 1 || owners[0].(map[string]any)["name"] == "" {
		t.Errorf("owners: %v", owners)
	}
	if bills, _ := cards["bills"].([]any); bills == nil {
		t.Error("Finance is not told there are no invoices")
	}
	raw := toJSON(out)
	if at("selling.page.url") != "https://adafoods.test" {
		t.Errorf("the live page: %v", at("selling.page"))
	}
	for _, secret := range []string{"Secret Customer", "Secret Child", "Secret Words", "Secret Payee", "Secret Debtor", "Secret Member", "mrs_secret", "secret-flow", "secret@", "9012345678", "owner@acme.test", "child-1"} {
		if strings.Contains(raw, secret) {
			t.Errorf("the page shows %q", secret)
		}
	}

	// What it pays Taskiem is not every role's to see.
	exec(`SELECT taskiem_put_plan('{"id":"starter","name":"S","tier":"starter","monthly_kobo":1000,"annual_kobo":10000,"limits":{},"features":{},"partner":{},"overage":{},"public":true,"active":true,"sort":1}', 'x')`)
	exec(`INSERT INTO invoices (id, tenant_id, number, kind, plan_id, billing_interval, bill_to, meta, period_start, period_end, currency, lines, subtotal_kobo, vat_rate_bp, vat_kobo, total_kobo, status, issued_at, due_at, paid_at)
		VALUES (gen_random_uuid(), $1, 'TKM-1', 'subscription', 'starter', 'monthly', '{}', '{}', now(), now(), 'NGN', '[]', 1000, 750, 75, 1075, 'paid', now(), now(), now())`, id)
	if cards = fin.must(200, "GET", "/v1/ops/tenants/"+id, nil)["cards"].(map[string]any); len(cards["bills"].([]any)) != 1 || at("period.now.revenue_kobo") != 1075.0 {
		t.Errorf("Finance sees: %v", cards["bills"])
	}
	if cards = mod.must(200, "GET", "/v1/ops/tenants/"+id, nil)["cards"].(map[string]any); cards["bills"] != nil || at("period.now.revenue_kobo") != nil {
		t.Errorf("a Moderator sees: %v", cards)
	}
}
