package api_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/engine/runtime"
	"github.com/israel-duff/taskiem/engine/webauthn/webauthntest"
)

// withdrawalsBody is PUT /v1/settings/receive-money/withdrawals' body
// confirmed with the owner's passkey, asked for that very account.
func withdrawalsBody(t *testing.T, c *client, key *webauthntest.Authenticator, body map[string]any) map[string]any {
	t.Helper()
	body["passkey"] = stepUp(t, c, key, "receive_money.account", fmt.Sprintf("%s/%v/%v", tenantOf(t, c), body["bank_code"], body["account_number"]))
	return body
}

// sweepBody is PUT /v1/settings/receive-money/sweep's body confirmed
// with the owner's passkey, asked for the account the sweep pays.
func sweepBody(t *testing.T, c *client, key *webauthntest.Authenticator, account string, body map[string]any) map[string]any {
	t.Helper()
	out := map[string]any{}
	for k, v := range body {
		out[k] = v
	}
	out["passkey"] = stepUp(t, c, key, "receive_money.sweep", tenantOf(t, c)+"/058/"+account)
	return out
}

// An owner's session alone neither chooses where withdrawals go nor
// turns the sweep on or loosens it (PAY-3): each takes the owner's
// passkey, asked for that account and no other.
func TestWithdrawalAccountAndSweepNeedAPasskey(t *testing.T) {
	w, _ := receiveWorld(t)
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	first := map[string]any{"bank_code": "058", "account_number": "0123456789"}
	// No passkey yet: refused, saying one is needed.
	if st, e := owner.do("PUT", "/v1/settings/receive-money/withdrawals", first); st != 403 || e["step_up"] != "required" || fmt.Sprint(e["methods"]) != "[]" {
		t.Fatalf("an account with a session alone: %d %v", st, e)
	}
	key := addPasskey(t, owner, "laptop")
	tenant := tenantOf(t, owner)
	if st, e := owner.do("PUT", "/v1/settings/receive-money/withdrawals", first); st != 403 || e["step_up"] != "required" || fmt.Sprint(e["methods"]) != "[passkey]" ||
		e["operation"] != "receive_money.account" || e["target"] != tenant+"/058/0123456789" {
		t.Fatalf("an account with no proof: %d %v", st, e)
	}
	// An authenticator code is not a passkey; a passkey asked for another
	// account confirms nothing.
	if st, _ := owner.do("PUT", "/v1/settings/receive-money/withdrawals", map[string]any{"bank_code": "058", "account_number": "0123456789", "totp": "123456"}); st != 400 && st != 403 {
		t.Fatalf("an authenticator code: %d", st)
	}
	other := stepUp(t, owner, key, "receive_money.account", tenant+"/058/0123456780")
	if st, e := owner.do("PUT", "/v1/settings/receive-money/withdrawals", map[string]any{"bank_code": "058", "account_number": "0123456789", "passkey": other}); st != 403 {
		t.Fatalf("a passkey asked for another account: %d %v", st, e)
	}
	var saved int
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT count(*) FROM receive_money WHERE payout_account_number IS NOT NULL`).Scan(&saved); err != nil || saved != 0 {
		t.Fatalf("an account was saved without the passkey: %d %v", saved, err)
	}
	owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", withdrawalsBody(t, owner, key, first))
	// The same account again (the approval rule alone) asks for nothing.
	owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", map[string]any{"bank_code": "058", "account_number": "0123456789"})

	// The sweep: on, and looser, by passkey; tighter and off without.
	weekly := map[string]any{"mode": "weekly", "day": "friday", "time": "17:00", "keep_kobo": 2000000}
	if st, e := owner.do("PUT", "/v1/settings/receive-money/sweep", weekly); st != 403 || e["step_up"] != "required" || e["operation"] != "receive_money.sweep" ||
		e["target"] != tenant+"/058/0123456789" {
		t.Fatalf("the sweep turned on with a session alone: %d %v", st, e)
	}
	var mode string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT sweep_mode FROM receive_money`).Scan(&mode); err != nil || mode != "off" {
		t.Fatalf("the sweep after a refusal: %q %v", mode, err)
	}
	owner.must(200, "PUT", "/v1/settings/receive-money/sweep", sweepBody(t, owner, key, "0123456789", weekly))
	// Keeping more is tighter: no passkey.
	owner.must(200, "PUT", "/v1/settings/receive-money/sweep", map[string]any{"mode": "weekly", "day": "friday", "time": "17:00", "keep_kobo": 5000000})
	// Keeping less, another day, another mode: looser.
	for _, looser := range []map[string]any{
		{"mode": "weekly", "day": "friday", "time": "17:00", "keep_kobo": 0},
		{"mode": "weekly", "day": "monday", "time": "17:00", "keep_kobo": 5000000},
		{"mode": "above", "above_kobo": 20000000, "keep_kobo": 5000000},
	} {
		if st, e := owner.do("PUT", "/v1/settings/receive-money/sweep", looser); st != 403 || e["step_up"] != "required" {
			t.Errorf("a looser sweep %v with a session alone: %d %v", looser, st, e)
		}
	}
	owner.must(200, "PUT", "/v1/settings/receive-money/sweep", map[string]any{"mode": "off"})

	// Whoever approves a withdrawal confirms with a passkey too.
	var doc string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT document::text FROM approval_policies WHERE name = 'taskiem_withdrawals' AND state = 'active'`).Scan(&doc); err != nil ||
		strings.Count(doc, `"step_up": "passkey"`) != 1 {
		t.Errorf("the withdrawal rule's step-up: %s %v", doc, err)
	}
}

// A changed withdrawal account is paid nothing for 24 hours (PAY-3), as
// a person's own wallet: not by a withdrawal, however its run is
// started, and not by the sweep; every owner is told of the change.
func TestPayoutToANewAccountWaitsADay(t *testing.T) {
	w, f := receiveWorld(t)
	ctx := context.Background()
	owner := w.tenant(t, "Ada Obi Stores", "ada@obi.test")
	owner.must(201, "POST", "/v1/settings/receive-money", map[string]any{"business_email": "ada@obi.test", "bvn": "22212345678"})
	key := addPasskey(t, owner, "laptop")
	partner := addMember(t, w, owner, "bola", "owner")
	tenant := tenantOf(t, owner)
	f.mu.Lock()
	f.total, f.available = 50_000_000, 50_000_000
	f.mu.Unlock()
	paid := func() int {
		f.mu.Lock()
		defer f.mu.Unlock()
		return len(f.payouts)
	}
	withdraw := func(want int, idem string) map[string]any {
		t.Helper()
		return owner.must(want, "POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 1_500_000,
			"passkey": stepUp(t, owner, key, "receive_money.withdraw", tenant)}, "Idempotency-Key", idem)
	}
	// The first account ever saved has nothing to wait for.
	st := owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", withdrawalsBody(t, owner, key, map[string]any{"bank_code": "058", "account_number": "0123456789"}))
	if to := st["withdraw_to"].(map[string]any); to["withdraw_from"] != nil {
		t.Fatalf("the first account waits: %v", to)
	}
	withdraw(201, "wd-first")

	// A changed one waits a day, and every owner hears of it.
	st = owner.must(200, "PUT", "/v1/settings/receive-money/withdrawals", withdrawalsBody(t, owner, key, map[string]any{"bank_code": "058", "account_number": "0123456780"}))
	if to := st["withdraw_to"].(map[string]any); to["withdraw_from"] == nil {
		t.Fatalf("a changed account does not say when it is paid: %v", to)
	}
	w.srv.WaitBackground()
	for name, c := range map[string]*client{"the owner who changed it": owner, "the other owner": partner} {
		list, _ := c.must(200, "GET", "/v1/notifications", nil)["notifications"].([]any)
		told := false
		for _, n := range list {
			if strings.Contains(toJSON(n), "0123456780") {
				told = true
			}
		}
		if !told {
			t.Errorf("%s was not told of the new account: %v", name, list)
		}
	}
	if st, e := owner.do("POST", "/v1/receive-money/withdraw", map[string]any{"amount_kobo": 1_500_000,
		"passkey": stepUp(t, owner, key, "receive_money.withdraw", tenant)}, "Idempotency-Key", "wd-held"); st != 409 || e["code"] != "bank_account_new" {
		t.Fatalf("a withdrawal to an account changed just now: %d %v", st, e)
	}
	// Started another way, the run itself refuses before anyone approves.
	wf := uuid.MustParse(st["withdraw_workflow_id"].(string))
	var version int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT version FROM deployments WHERE workflow_id = $1 AND environment = 'prod'`, wf).Scan(&version); err != nil {
		t.Fatal(err)
	}
	ref, _, err := w.env.Store.StartRun(ctx, runtime.StartRequest{TenantID: uuid.MustParse(tenant), WorkflowID: wf, Version: version, Environment: "prod",
		Trigger: map[string]any{"type": "manual", "body": map[string]any{"amount_naira": 15000, "request_id": "wd-direct"}}})
	if err != nil {
		t.Fatal(err)
	}
	w.env.Drain(t)
	var waiting int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM approvals WHERE run_id = $1`, ref.ID).Scan(&waiting); err != nil || waiting != 0 {
		t.Errorf("a run to the held account asked for approval: %d %v", waiting, err)
	}
	if s := w.env.Status(t, ref); s != "failed" {
		t.Errorf("a run to the held account: %s", s)
	}
	// The sweep, turned on for the new account, sends nothing either.
	sw := owner.must(200, "PUT", "/v1/settings/receive-money/sweep", sweepBody(t, owner, key, "0123456780", map[string]any{"mode": "above", "above_kobo": 20_000_000}))
	swf := uuid.MustParse(sw["sweep"].(map[string]any)["workflow_id"].(string))
	sweep := func(at string) runtime.RunRef {
		t.Helper()
		var v int
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT version FROM deployments WHERE workflow_id = $1 AND environment = 'prod'`, swf).Scan(&v); err != nil {
			t.Fatal(err)
		}
		ref, _, err := w.env.Store.StartRun(ctx, runtime.StartRequest{TenantID: uuid.MustParse(tenant), WorkflowID: swf, Version: v, Environment: "prod",
			Trigger: map[string]any{"type": "schedule", "scheduled_time": at, "body": map[string]any{}}})
		if err != nil {
			t.Fatal(err)
		}
		w.env.Drain(t)
		return ref
	}
	if ref := sweep("2026-12-11T10:00:00Z"); paid() != 0 || w.env.Status(t, ref) != "completed" {
		t.Fatalf("the sweep paid a held account: %d payouts, run %s", paid(), w.env.Status(t, ref))
	}

	// A day on, both pay it.
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE receive_money SET payout_changed_at = now() - interval '25 hours' WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	if sweep("2026-12-12T11:00:00Z"); paid() != 1 {
		t.Fatalf("the sweep a day on: %d payouts", paid())
	}
	f.mu.Lock()
	to := fmt.Sprint(f.payouts[0])
	f.mu.Unlock()
	if !strings.Contains(to, "0123456780") {
		t.Errorf("the sweep paid %s", to)
	}
	withdraw(201, "wd-later")
}
