package api_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/netip"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/connectors/payrolla"
	"github.com/israel-duff/taskiem/connectors/payrolla/payrollatest"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/ingest"
	"github.com/israel-duff/taskiem/engine/telegram/telegramtest"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// teamHearer delivers Payrolla's events about the team (and approvals of
// bank changes) as the connection's subscription does, waiting for what
// reads Payrolla.
func teamHearer(t *testing.T, w *world, connName string, tenant uuid.UUID) func(body []byte) {
	heard := api.PayrollaTeamHeard(w.env.DB.App, w.env.Vault, w.env.Registry, w.srv.Egress, slog.New(slog.DiscardHandler))
	return func(body []byte) {
		t.Helper()
		ctx, answered := context.WithCancel(context.Background())
		heard.Heard(ctx, ingest.HeardEvent{Tenant: tenant, Environment: "prod", Connector: "payrolla", Trigger: "connection_event", Connection: connName,
			Event: "payrolla", Body: body})
		answered()
		heard.Wait()
	}
}

// keptNoise is what is kept that is not an account's digits: times, ids
// and hashes.
var keptNoise = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T[0-9:.]+(Z|[+-][0-9:]+)?|[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}|\\\\x[0-9a-f]+`)

// noAccountKept checks that nothing kept of account changes' messages and
// decisions, or queued to change them, holds an account's digits.
func noAccountKept(t *testing.T, w *world, digits ...string) {
	t.Helper()
	var kept string
	if err := w.env.DB.Admin.QueryRow(context.Background(), `SELECT coalesce((SELECT json_agg(c)::text FROM payroll_card_sent c), '') ||
		coalesce((SELECT json_agg(r)::text FROM payroll_run_changes r), '') ||
		coalesce((SELECT string_agg(coalesce(reach_reference, ''), ' ') FROM whatsapp_outbox WHERE kind = 'payroll_run'), '')`).Scan(&kept); err != nil {
		t.Fatal(err)
	}
	// Times, ids and hashes are not an account's digits (a time's
	// 18.844446 seconds held "4444").
	kept = keptNoise.ReplaceAllString(kept, "")
	for _, d := range digits {
		if strings.Contains(kept, d) {
			t.Fatalf("an account's digits %q kept: %s", d, kept)
		}
	}
}

// A held account change decided on the web changes its messages on
// Telegram in place, the alert telling an approver it waits and the
// "account changes" list: what happened, by whom and where, the Approve
// gone. Payrolla's events about the same decision are not news again; an
// old Approve, pressed, says what happened and asks Payrolla for nothing.
// One decided in Payrolla's own screens changes its message too, with who
// and where. No account's digits are kept.
func TestBankChangeCardChangedOnTelegram(t *testing.T) {
	ctx := context.Background()
	w := newTGWorld(t)
	w.srv.Egress = &egress.Guard{Blocked: func(netip.Addr) bool { return false }}
	f := payrollatest.New(payrollatest.Client{ID: "pyc", Secret: "pys"})
	t.Cleanup(f.Close)
	f.ServeRuns()
	team := payrollatest.NewTeam(f)
	team.AddAccount("058", "0123456789", "MUSA I. ALI")
	team.AddAccount("044", "2222222222", "MUSA I. ALI")
	team.AddAccount("057", "3333333333", "MUSA IBRAHIM ALI")
	if err := w.env.Registry.Register(payrolla.New(payrolla.Options{BaseURL: f.API(), TestURL: f.API(), LiveURL: f.API()})); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	key := f.AddKey("payroll:read", "employees:read", "employees:write", "payroll:write", "payroll:approve")
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "payrolla@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"api_key": key}})
	owner.must(201, "PUT", "/v1/roles/payroll", map[string]any{"permissions": []string{"payroll.read", "payroll.approve"}})
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "ada@amara.test", "name": "Ada Obi", "password": testPassword, "roles": []string{"payroll"}})
	ada := w.login(t, "ada@amara.test", testPassword)
	ngoziA, adaA := "a0000000-0000-4000-8000-000000000001", "a0000000-0000-4000-8000-000000000003"
	f.AddApprover(payrollatest.Approver{UserID: ngoziA, Name: "Ngozi Eze", Email: "ngozi@amara.test", Role: "OWNER", CanApprove: true, CanPay: true, CanConfirm: true,
		LinkedAs: payrolla.ActingUser(personID(t, owner))})
	f.AddApprover(payrollatest.Approver{UserID: adaA, Name: "Ada Obi", Email: "ada@amara.test", Role: "APPROVER", CanApprove: true, CanConfirm: true,
		LinkedAs: payrolla.ActingUser(personID(t, ada))})
	emp := team.AddEmployee(payrollatest.Employee{FirstName: "Musa", LastName: "Ali", Phone: "+2348011112201", BankCode: "058", AccountNumber: "0123456789"})
	hear := teamHearer(t, w.world, "main", uuid.MustParse(tenantOf(t, owner)))

	const account = int64(7201)
	w.link(t, ada, account, "ada")
	// The owner asks for Musa's new account; Payrolla says it waits: Ada
	// is told on Telegram, with Approve.
	owner.must(200, "POST", "/v1/payroll/team/"+emp+"/bank", map[string]any{"key": "b-1", "bank_code": "044", "account_number": "2222222222"})
	change := team.BankChanges()[0].ID
	before := len(w.bot.Sent(account))
	hear(team.EventBody("employee.bank_change_requested", emp, map[string]any{"change_id": change, "requested_via": "connect"}))
	w.tick(t)
	sent := w.bot.Sent(account)[before:]
	if len(sent) != 1 || !strings.Contains(sent[0].Text, "Musa Ali's salary account change is waiting") || len(sent[0].Keyboard) == 0 ||
		sent[0].Keyboard[0][0].Text != "Approve Musa" {
		t.Fatalf("the alert on Telegram: %+v", sent)
	}
	alert := sent[0]
	// The list, asked for in the chat.
	list := w.say(t, account, "account changes")
	if got := keysOf(list); len(got) != 1 || got[0] != "Approve Musa" || !strings.Contains(list.Text, "Musa Ali: MUSA I. ALI, Access Bank ••2222.") {
		t.Fatalf("the list: %+v", list)
	}
	var kept int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM payroll_card_sent WHERE kind = 'bank_change' AND subject_id = $1 AND status_shown = 'PENDING'`, change).Scan(&kept); err != nil || kept != 2 {
		t.Fatalf("where the messages went: %d %v", kept, err)
	}

	// Ada approves it on the web: both messages change in place.
	sentCode := ada.must(202, "POST", "/v1/payroll/bank-changes/"+change+"/code", map[string]any{"key": "a-1"})
	ada.must(200, "POST", "/v1/payroll/bank-changes/"+change+"/approve", map[string]any{"challenge_id": sentCode["challenge"].(map[string]any)["challenge_id"],
		"code": team.Code(adaA), "key": "a-2"})
	var at1 time.Time
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT changed_at FROM payroll_run_changes WHERE kind = 'bank_change' AND subject_id = $1`, change).Scan(&at1)
	w.tick(t)
	edits := w.bot.Calls("editMessageText")
	if len(edits) != 2 {
		t.Fatalf("the messages changed: %+v", edits)
	}
	for _, e := range edits {
		if !strings.Contains(e.Text, "Musa Ali: approved by Ada Obi in Taskiem.") || len(keysOf(e)) != 0 || strings.Contains(e.Text, "waiting:") {
			t.Fatalf("a message changed: %+v", e)
		}
	}
	changed := map[int64]bool{edits[0].MessageID: true, edits[1].MessageID: true}
	if !changed[alert.MessageID] || !changed[list.MessageID] {
		t.Fatalf("the wrong messages changed: %v (alert %d, list %d)", changed, alert.MessageID, list.MessageID)
	}
	// Payrolla's events about it: the same decision, not news again; who
	// and where stay Taskiem's.
	hear(team.EventBody("employee.bank_change_approved", emp, map[string]any{"change_id": change}))
	hear(team.ApprovalBody(change, "approved", adaA, "Ada Obi", "connect", "Taskiem"))
	w.tick(t)
	if n := len(w.bot.Calls("editMessageText")); n != 2 {
		t.Fatalf("an echo changed the messages again: %d edits", n)
	}
	var status, by, via, name string
	var at2 time.Time
	var rows int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status, by_name, via, employee, changed_at, (SELECT count(*) FROM payroll_run_changes WHERE kind = 'bank_change')
		FROM payroll_run_changes WHERE kind = 'bank_change' AND subject_id = $1`, change).Scan(&status, &by, &via, &name, &at2, &rows); err != nil ||
		status != "APPROVED" || by != "Ada Obi" || via != "Taskiem" || name != "Musa Ali" || !at2.Equal(at1) || rows != 1 {
		t.Fatalf("the decision kept once: %s %s %s %s %v %v %d (%v)", status, by, via, name, at1, at2, rows, err)
	}
	// Decided, the messages are forgotten.
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM payroll_card_sent WHERE kind = 'bank_change'`).Scan(&kept)
	if kept != 0 {
		t.Fatalf("%d messages still kept", kept)
	}
	// The old Approve, pressed: what happened, and no code asked for.
	writes := len(f.Writes())
	got := w.update(t, account, func(id int64) []byte {
		return telegramtest.Callback(id, account, list.MessageID, "q1", list.Keyboard[0][0].Data)
	})
	var said telegramtest.Call
	for _, c := range got {
		if c.Method == "sendMessage" {
			said = c
		}
	}
	if !strings.Contains(said.Text, "Musa Ali's new account was already approved, by Ada Obi in Taskiem.") || len(keysOf(said)) != 0 {
		t.Fatalf("a stale Approve: %+v", got)
	}
	if len(f.Writes()) != writes {
		t.Fatal("Payrolla was asked for a code for a stale button")
	}

	// Another, asked and rejected in Payrolla's own screens: heard with
	// who and where, its list changed in place.
	other := team.RequestInPayrolla(emp, "057", "3333333333", ngoziA)
	list = w.say(t, account, "account changes")
	if got := keysOf(list); len(got) != 1 || got[0] != "Approve Musa" {
		t.Fatalf("the second list: %+v", list)
	}
	team.DecideInPayrolla(other, false, ngoziA)
	hear(team.ApprovalBody(other, "rejected", ngoziA, "Ngozi Eze", "payrolla", ""))
	hear(team.EventBody("employee.bank_change_rejected", emp, map[string]any{"change_id": other}))
	w.tick(t)
	edits = w.bot.Calls("editMessageText")
	if len(edits) != 3 || edits[2].MessageID != list.MessageID || !strings.Contains(edits[2].Text, "Musa Ali: rejected by Ngozi Eze in Payrolla.") || len(keysOf(edits[2])) != 0 {
		t.Fatalf("rejected in Payrolla: %+v", edits)
	}
	noAccountKept(t, w.world, "2222", "3333", "6789")
}

// A held change replaced by a newer one asked for the same employee
// (Payrolla marks it REPLACED, with no event of its own) changes its
// messages on Telegram as a decision does: "replaced by a newer request.",
// its Approve gone; heard from Taskiem's own ask, and from Payrolla's
// employee.bank_change_requested for one asked in its own screens. Its old
// Approve, pressed, says so and asks Payrolla for nothing. Payrolla's id
// of the employee is kept with where the messages went, never an account.
func TestBankChangeReplacedOnTelegram(t *testing.T) {
	ctx := context.Background()
	w := newTGWorld(t)
	w.srv.Egress = &egress.Guard{Blocked: func(netip.Addr) bool { return false }}
	f := payrollatest.New(payrollatest.Client{ID: "pyc", Secret: "pys"})
	t.Cleanup(f.Close)
	f.ServeRuns()
	team := payrollatest.NewTeam(f)
	team.AddAccount("058", "0123456789", "MUSA I. ALI")
	team.AddAccount("044", "2222222222", "MUSA I. ALI")
	team.AddAccount("057", "3333333333", "MUSA IBRAHIM ALI")
	team.AddAccount("033", "4444444444", "MUSA I. ALI")
	if err := w.env.Registry.Register(payrolla.New(payrolla.Options{BaseURL: f.API(), TestURL: f.API(), LiveURL: f.API()})); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	key := f.AddKey("payroll:read", "employees:read", "employees:write", "payroll:write", "payroll:approve")
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "payrolla@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"api_key": key}})
	owner.must(201, "PUT", "/v1/roles/payroll", map[string]any{"permissions": []string{"payroll.read", "payroll.approve"}})
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "ada@amara.test", "name": "Ada Obi", "password": testPassword, "roles": []string{"payroll"}})
	ada := w.login(t, "ada@amara.test", testPassword)
	ngoziA, adaA := "a0000000-0000-4000-8000-000000000001", "a0000000-0000-4000-8000-000000000003"
	f.AddApprover(payrollatest.Approver{UserID: ngoziA, Name: "Ngozi Eze", Email: "ngozi@amara.test", Role: "OWNER", CanApprove: true, CanPay: true, CanConfirm: true,
		LinkedAs: payrolla.ActingUser(personID(t, owner))})
	f.AddApprover(payrollatest.Approver{UserID: adaA, Name: "Ada Obi", Email: "ada@amara.test", Role: "APPROVER", CanApprove: true, CanConfirm: true,
		LinkedAs: payrolla.ActingUser(personID(t, ada))})
	emp := team.AddEmployee(payrollatest.Employee{FirstName: "Musa", LastName: "Ali", Phone: "+2348011112201", BankCode: "058", AccountNumber: "0123456789"})
	hear := teamHearer(t, w.world, "main", uuid.MustParse(tenantOf(t, owner)))
	const account = int64(7202)
	w.link(t, ada, account, "ada")

	// The owner asks for Musa's new account: Ada is told, with Approve, and
	// asks for the list.
	owner.must(200, "POST", "/v1/payroll/team/"+emp+"/bank", map[string]any{"key": "b-1", "bank_code": "044", "account_number": "2222222222"})
	first := team.BankChanges()[0].ID
	before := len(w.bot.Sent(account))
	hear(team.EventBody("employee.bank_change_requested", emp, map[string]any{"change_id": first, "requested_via": "connect"}))
	w.tick(t)
	sent := w.bot.Sent(account)[before:]
	if len(sent) != 1 || len(keysOf(sent[0])) != 1 {
		t.Fatalf("the alert: %+v", sent)
	}
	alert := sent[0]
	list := w.say(t, account, "account changes")
	if got := keysOf(list); len(got) != 1 || got[0] != "Approve Musa" {
		t.Fatalf("the list: %+v", list)
	}
	var kept int
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM payroll_card_sent WHERE kind = 'bank_change' AND subject_id = $1 AND employee_id = $2`, first, emp).Scan(&kept); err != nil || kept != 2 {
		t.Fatalf("whose change each message showed: %d %v", kept, err)
	}

	// The owner asks again, for another account: the first is replaced, and
	// both its messages say so, Approve gone.
	owner.must(200, "POST", "/v1/payroll/team/"+emp+"/bank", map[string]any{"key": "b-2", "bank_code": "057", "account_number": "3333333333"})
	var second string
	for _, c := range team.BankChanges() {
		if c.Status == "PENDING" {
			second = c.ID
		}
	}
	if second == "" || second == first {
		t.Fatalf("the second change: %+v", team.BankChanges())
	}
	w.tick(t)
	edits := w.bot.Calls("editMessageText")
	if len(edits) != 2 {
		t.Fatalf("the messages changed: %+v", edits)
	}
	changed := map[int64]bool{}
	for _, e := range edits {
		changed[e.MessageID] = true
		if !strings.Contains(e.Text, "Musa Ali: replaced by a newer request.") || len(keysOf(e)) != 0 || strings.Contains(e.Text, "waiting:") {
			t.Fatalf("a message changed: %+v", e)
		}
	}
	if !changed[alert.MessageID] || !changed[list.MessageID] {
		t.Fatalf("the wrong messages changed: %v", changed)
	}
	var status, by string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status, by_name FROM payroll_run_changes WHERE kind = 'bank_change' AND subject_id = $1`, first).Scan(&status, &by); err != nil ||
		status != "REPLACED" || by != "" {
		t.Fatalf("the first change kept as replaced: %q %q %v", status, by, err)
	}
	// Payrolla's event for the second: Ada is told of it; nothing more of
	// the first changes.
	before = len(w.bot.Sent(account))
	hear(team.EventBody("employee.bank_change_requested", emp, map[string]any{"change_id": second, "requested_via": "connect"}))
	w.tick(t)
	sent = w.bot.Sent(account)[before:]
	if len(sent) != 1 || len(keysOf(sent[0])) != 1 || len(w.bot.Calls("editMessageText")) != 2 {
		t.Fatalf("the second alert: %+v", sent)
	}
	alert2 := sent[0]

	// The old Approve, pressed: replaced, and no code asked for.
	writes := len(f.Writes())
	got := w.update(t, account, func(id int64) []byte {
		return telegramtest.Callback(id, account, list.MessageID, "q1", list.Keyboard[0][0].Data)
	})
	var said telegramtest.Call
	for _, c := range got {
		if c.Method == "sendMessage" {
			said = c
		}
	}
	if !strings.Contains(said.Text, "Musa Ali's earlier request was replaced by a newer one.") || len(keysOf(said)) != 0 {
		t.Fatalf("a replaced change's Approve: %+v", got)
	}
	if len(f.Writes()) != writes {
		t.Fatal("Payrolla was asked for a code for a replaced change")
	}

	// A third, asked in Payrolla's own screens: heard from its event, the
	// second's alert says it was replaced.
	third := team.RequestInPayrolla(emp, "033", "4444444444", ngoziA)
	hear(team.EventBody("employee.bank_change_requested", emp, map[string]any{"change_id": third, "requested_via": "payrolla"}))
	w.tick(t)
	edits = w.bot.Calls("editMessageText")
	if len(edits) != 3 || edits[2].MessageID != alert2.MessageID || !strings.Contains(edits[2].Text, "Musa Ali: replaced by a newer request.") || len(keysOf(edits[2])) != 0 {
		t.Fatalf("replaced in Payrolla: %+v", edits)
	}

	// Payrolla's approval of the first, heard late (it was approved just
	// before the newer request): that is its decision, not "replaced"; a
	// rejection heard after it changes nothing.
	hear(team.EventBody("employee.bank_change_approved", emp, map[string]any{"change_id": first}))
	w.tick(t)
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM payroll_run_changes WHERE kind = 'bank_change' AND subject_id = $1`, first).Scan(&status); err != nil || status != "APPROVED" {
		t.Fatalf("a late approval over replaced: %q %v", status, err)
	}
	hear(team.EventBody("employee.bank_change_rejected", emp, map[string]any{"change_id": first}))
	w.tick(t)
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status FROM payroll_run_changes WHERE kind = 'bank_change' AND subject_id = $1`, first).Scan(&status); err != nil || status != "APPROVED" {
		t.Fatalf("decided once: %q %v", status, err)
	}
	noAccountKept(t, w.world, "2222", "3333", "4444", "6789")
}

// On Slack, the list (no Approve: its code is typed on the page) changes
// in place too once a change in it is decided.
func TestBankChangeCardChangedOnSlack(t *testing.T) {
	w := newSlackWorld(t)
	w.srv.Egress = &egress.Guard{Blocked: func(netip.Addr) bool { return false }}
	f := payrollatest.New(payrollatest.Client{ID: "pyc", Secret: "pys"})
	t.Cleanup(f.Close)
	f.ServeRuns()
	team := payrollatest.NewTeam(f)
	team.AddAccount("058", "0123456789", "MUSA I. ALI")
	team.AddAccount("044", "2222222222", "MUSA I. ALI")
	if err := w.env.Registry.Register(payrolla.New(payrolla.Options{BaseURL: f.API(), TestURL: f.API(), LiveURL: f.API()})); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	owner.must(201, "POST", "/v1/connections", map[string]any{"connector": "slack@1", "environment": "prod", "credentials": map[string]string{"bot_token": "xoxb-acme"}})
	key := f.AddKey("payroll:read", "employees:read", "employees:write", "payroll:write", "payroll:approve")
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "payrolla@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"api_key": key}})
	f.AddApprover(payrollatest.Approver{UserID: ngoziPy, Name: "Ngozi Eze", Email: "ngozi@amara.test", Role: "OWNER", CanApprove: true, CanPay: true, CanConfirm: true,
		LinkedAs: payrolla.ActingUser(personID(t, owner))})
	emp := team.AddEmployee(payrollatest.Employee{FirstName: "Musa", LastName: "Ali", Phone: "+2348011112201", BankCode: "058", AccountNumber: "0123456789"})
	owner.must(200, "POST", "/v1/payroll/team/"+emp+"/bank", map[string]any{"key": "b-1", "bank_code": "044", "account_number": "2222222222"})
	change := team.BankChanges()[0].ID
	w.fake.users["ngozi@amara.test"] = "U0NGOZI"
	w.link(t, owner, "U0NGOZI")

	before := len(w.fake.to("U0NGOZI"))
	w.event(t, dm("Ev1", "U0NGOZI", "account changes"), slackSecret)
	sent := w.fake.to("U0NGOZI")[before:]
	if len(sent) != 1 || !strings.Contains(fmt.Sprint(sent[0]["text"]), "Musa Ali: MUSA I. ALI, Access Bank ••2222.") {
		t.Fatalf("the list on Slack: %v", sent)
	}
	owner.must(200, "POST", "/v1/payroll/bank-changes/"+change+"/reject", map[string]any{"note": "Call Musa first", "key": "r-1"})
	if err := w.srv.WhatsAppTick(context.Background()); err != nil {
		t.Fatal(err)
	}
	ch := w.fake.changed()
	if len(ch) != 1 || ch[0]["channel"] != "D0NGOZI" || !strings.Contains(fmt.Sprint(ch[0]["text"]), "Musa Ali: rejected by Owner in Taskiem.") ||
		strings.Contains(fmt.Sprint(ch[0]["text"]), "waiting:") || len(buttons(ch[0])) != 0 {
		t.Fatalf("the list changed on Slack: %v", ch)
	}
	noAccountKept(t, w.world, "2222", "6789")
}

// WhatsApp stays quiet when an account change is decided elsewhere: no
// new message. Its Approve, pressed late, says what happened, by whom and
// where, before Payrolla is asked for anything (rejected, then one
// approved in Payrolla); a change no longer waiting says so. The live
// stream tells those who may see account changes, and no one else.
func TestBankChangeDecidedElsewhereOnWhatsApp(t *testing.T) {
	ctx := context.Background()
	w := newPayrollaWorld(t)
	f := w.fake
	team := payrollatest.NewTeam(f)
	team.AddAccount("058", "0123456789", "MUSA I. ALI")
	team.AddAccount("044", "2222222222", "MUSA I. ALI")
	team.AddAccount("057", "3333333333", "MUSA IBRAHIM ALI")
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	w.connect(t, owner, map[string]any{"mode": "test"})
	connName := owner.must(200, "GET", "/v1/payroll/connection", nil)["connection"].(map[string]any)["name"].(string)
	owner.must(201, "PUT", "/v1/roles/payroll", map[string]any{"permissions": []string{"payroll.read", "payroll.approve"}})
	ada := namedMember(t, w, owner, "ada@amara.test", "Ada Obi", "payroll")
	outsider := namedMember(t, w, owner, "sola@amara.test", "Sola Ade", "viewer")
	ngoziA, adaA := "a0000000-0000-4000-8000-000000000001", "a0000000-0000-4000-8000-000000000003"
	f.AddApprover(payrollatest.Approver{UserID: ngoziA, Name: "Ngozi Eze", Email: "ngozi@amara.test", Role: "OWNER", CanApprove: true, CanPay: true, CanConfirm: true,
		LinkedAs: payrolla.ActingUser(personID(t, owner))})
	f.AddApprover(payrollatest.Approver{UserID: adaA, Name: "Ada Obi", Email: "ada@amara.test", Role: "APPROVER", CanApprove: true, CanConfirm: true,
		LinkedAs: payrolla.ActingUser(personID(t, ada))})
	emp := team.AddEmployee(payrollatest.Employee{FirstName: "Musa", LastName: "Ali", Phone: "+2348011112201", BankCode: "058", AccountNumber: "0123456789"})
	owner.must(200, "POST", "/v1/payroll/team/"+emp+"/bank", map[string]any{"key": "b-1", "bank_code": "044", "account_number": "2222222222"})
	change := team.BankChanges()[0].ID
	hear := teamHearer(t, w.world, connName, uuid.MustParse(tenantOf(t, owner)))
	adaNum := "+2348031119501"
	w.bind(t, ada, adaNum)
	list := oneBare(t, w.send(t, adaNum, whatsapptest.Text("account changes")))
	if len(list.Buttons) != 1 || list.Buttons[0].ID != "pr:b:"+change {
		t.Fatalf("the list on WhatsApp: %+v", list)
	}

	adaEvents, stopAda := chatStream(t, ada, "")
	defer stopAda()
	outEvents, stopOut := chatStream(t, outsider, "")
	defer stopOut()
	// The owner rejects it on the web: Ada's WhatsApp hears nothing new.
	n := len(w.graph.Sent(adaNum))
	owner.must(200, "POST", "/v1/payroll/bank-changes/"+change+"/reject", map[string]any{"note": "Call Musa first", "key": "r-1"})
	hear(team.EventBody("employee.bank_change_rejected", emp, map[string]any{"change_id": change}))
	w.tick(t)
	if got := w.graph.Sent(adaNum); len(got) != n {
		t.Fatalf("WhatsApp told of a decision made elsewhere: %+v", got[n:])
	}
	if ev := next(adaEvents, "payroll_bank_change", 5*time.Second, func(e streamEvent) bool { return e.Data["change_id"] == change }); ev == nil || len(ev.Data) != 1 {
		t.Fatalf("the stream's payroll_bank_change: %+v", ev)
	}
	if ev := next(outEvents, "payroll_bank_change", 2*time.Second, func(streamEvent) bool { return true }); ev != nil {
		t.Fatalf("told someone who may not see account changes: %+v", ev)
	}

	// Ada presses the old Approve: already rejected, no code asked for.
	writes := len(f.Writes())
	said := oneBare(t, w.press(t, adaNum, "pr:b:"+change))
	if said.Text != "Musa Ali's new account was already rejected, by Owner in Taskiem." || len(said.Buttons) != 0 {
		t.Fatalf("a stale Approve: %+v", said)
	}
	var waits int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM payroll_code_waits`).Scan(&waits)
	if waits != 0 || len(f.Writes()) != writes {
		t.Fatalf("a code was asked for: %d waits, %d writes", waits, len(f.Writes())-writes)
	}

	// Another, approved in Payrolla's own screens: said with who and where.
	other := team.RequestInPayrolla(emp, "057", "3333333333", ngoziA)
	team.DecideInPayrolla(other, true, ngoziA)
	hear(team.ApprovalBody(other, "approved", ngoziA, "Ngozi Eze", "payrolla", ""))
	hear(team.EventBody("employee.bank_change_approved", emp, map[string]any{"change_id": other}))
	w.tick(t)
	if got := w.graph.Sent(adaNum); len(got) != n+1 {
		t.Fatalf("WhatsApp told of a decision made in Payrolla: %+v", got[n+1:])
	}
	if said := oneBare(t, w.press(t, adaNum, "pr:b:"+other)); said.Text != "Musa Ali's new account was already approved, by Ngozi Eze in Payrolla." {
		t.Fatalf("approved in Payrolla, pressed: %+v", said)
	}
	// One no longer waiting, with no decision heard (replaced by a newer
	// one): said so.
	third := team.RequestInPayrolla(emp, "044", "2222222222", ngoziA)
	team.RequestInPayrolla(emp, "057", "3333333333", ngoziA)
	if said := oneBare(t, w.press(t, adaNum, "pr:b:"+third)); said.Text != "This account change is no longer waiting." {
		t.Fatalf("a replaced change, pressed: %+v", said)
	}
	noAccountKept(t, w.world, "2222", "3333", "6789")
}

// On WhatsApp, the alert telling an approver an account change waits has
// Approve ("Approve Musa", pr:b:<change>), as Telegram's has, for those
// who may approve; pressed, Payrolla sends a code. It is not changed in
// place later: replaced by a newer request, its Approve, pressed, says so
// before Payrolla is asked for anything.
func TestBankChangeAlertApproveOnWhatsApp(t *testing.T) {
	ctx := context.Background()
	w := newPayrollaWorld(t)
	f := w.fake
	team := payrollatest.NewTeam(f)
	team.AddAccount("058", "0123456789", "MUSA I. ALI")
	team.AddAccount("044", "2222222222", "MUSA I. ALI")
	team.AddAccount("057", "3333333333", "MUSA IBRAHIM ALI")
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	w.connect(t, owner, map[string]any{"mode": "test"})
	connName := owner.must(200, "GET", "/v1/payroll/connection", nil)["connection"].(map[string]any)["name"].(string)
	owner.must(201, "PUT", "/v1/roles/payroll", map[string]any{"permissions": []string{"payroll.read", "payroll.approve"}})
	ada := namedMember(t, w, owner, "ada@amara.test", "Ada Obi", "payroll")
	ngoziA, adaA := "a0000000-0000-4000-8000-000000000001", "a0000000-0000-4000-8000-000000000003"
	f.AddApprover(payrollatest.Approver{UserID: ngoziA, Name: "Ngozi Eze", Email: "ngozi@amara.test", Role: "OWNER", CanApprove: true, CanPay: true, CanConfirm: true,
		LinkedAs: payrolla.ActingUser(personID(t, owner))})
	f.AddApprover(payrollatest.Approver{UserID: adaA, Name: "Ada Obi", Email: "ada@amara.test", Role: "APPROVER", CanApprove: true, CanConfirm: true,
		LinkedAs: payrolla.ActingUser(personID(t, ada))})
	emp := team.AddEmployee(payrollatest.Employee{FirstName: "Musa", LastName: "Ali", Phone: "+2348011112201", BankCode: "058", AccountNumber: "0123456789"})
	tenant := uuid.MustParse(tenantOf(t, owner))
	hear := teamHearer(t, w.world, connName, tenant)
	adaNum := "+2348031119502"
	w.bind(t, ada, adaNum)
	w.send(t, adaNum, whatsapptest.Text("hi")) // the window is open

	owner.must(200, "POST", "/v1/payroll/team/"+emp+"/bank", map[string]any{"key": "b-1", "bank_code": "044", "account_number": "2222222222"})
	change := team.BankChanges()[0].ID
	n := len(w.graph.Sent(adaNum))
	hear(team.EventBody("employee.bank_change_requested", emp, map[string]any{"change_id": change, "requested_via": "connect"}))
	w.tick(t)
	got := w.graph.Sent(adaNum)[n:]
	if len(got) != 1 || !strings.Contains(got[0].Text, "Musa Ali's salary account change is waiting") || len(got[0].Buttons) != 1 ||
		got[0].Buttons[0].ID != "pr:b:"+change || got[0].Buttons[0].Title != "Approve Musa" {
		t.Fatalf("the alert on WhatsApp: %+v", got)
	}
	// Pressed: Payrolla sends Ada a code, and the chat waits for it.
	writes := len(f.Writes())
	w.press(t, adaNum, "pr:b:"+change)
	var waits int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM payroll_code_waits`).Scan(&waits)
	if waits != 1 || len(f.Writes()) == writes {
		t.Fatalf("Approve pressed: %d waits, %d writes", waits, len(f.Writes())-writes)
	}
	w.send(t, adaNum, whatsapptest.Text("stop"))

	// The owner was told on Telegram too (kept as the Telegram alert keeps
	// it), and asks again: the first is replaced. Ada's WhatsApp hears
	// nothing new; its old Approve says so and asks Payrolla for nothing.
	if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO payroll_card_sent (tenant_id, user_id, channel, address_hash, message_id, kind, subject_id, status_shown, employee_id)
		VALUES ($1, $2, 'telegram', decode(repeat('ab', 32), 'hex'), '9', 'bank_change', $3, 'PENDING', $4)`, tenant, personID(t, owner), change, emp); err != nil {
		t.Fatal(err)
	}
	n = len(w.graph.Sent(adaNum))
	owner.must(200, "POST", "/v1/payroll/team/"+emp+"/bank", map[string]any{"key": "b-2", "bank_code": "057", "account_number": "3333333333"})
	if got := w.graph.Sent(adaNum); len(got) != n {
		t.Fatalf("WhatsApp told of a change replaced: %+v", got[n:])
	}
	writes = len(f.Writes())
	if said := oneBare(t, w.press(t, adaNum, "pr:b:"+change)); said.Text != "Musa Ali's earlier request was replaced by a newer one." || len(said.Buttons) != 0 {
		t.Fatalf("a replaced change's Approve: %+v", said)
	}
	if len(f.Writes()) != writes {
		t.Fatal("Payrolla was asked for a code for a replaced change")
	}
	noAccountKept(t, w.world, "2222", "3333", "6789")
}
