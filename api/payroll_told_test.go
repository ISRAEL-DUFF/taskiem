package api_test

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/connectors/payrolla/payrollatest"
	"github.com/israel-duff/taskiem/engine/ingest"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// webTold counts what a person's Taskiem conversation says with text in it.
func webTold(t *testing.T, c *client, text string) int {
	t.Helper()
	n := 0
	for _, x := range c.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		if s, _ := x.(map[string]any)["text"].(string); strings.Contains(s, text) {
			n++
		}
	}
	return n
}

// A payroll page's wallet counts the payrolls paid by the same day; those
// who may approve are told when one of them approves in Taskiem, in their
// Taskiem conversation; and a payroll nobody approved or locked is told of
// three days and one day before its pay day, on their chat app too.
func TestPayrollTogetherAndNotLocked(t *testing.T) {
	ctx := context.Background()
	w := newPayrollaWorld(t)
	f := w.fake
	payrollWorkers(f)
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	w.connect(t, owner, map[string]any{"mode": "test"})
	owner.must(201, "PUT", "/v1/roles/payroll", map[string]any{"permissions": []string{"payroll.read", "payroll.approve"}})
	owner.must(201, "PUT", "/v1/roles/clerk", map[string]any{"permissions": []string{"payroll.prepare"}})
	musa := w.member(t, owner, "musa@amara.test", "payroll")
	clerk := w.member(t, owner, "clerk@amara.test", "clerk")
	linkPayrolla(t, f, owner, ngoziPy)
	linkPayrolla(t, f, musa, musaPy)
	num := "+2348031119101"
	w.bind(t, musa, num)
	w.send(t, num, whatsapptest.Text("hello"))
	year := time.Now().Year() + 1
	prepare := func(month int, pay string) (string, int64) {
		t.Helper()
		r := owner.must(201, "POST", "/v1/payroll/runs", map[string]any{"period": fmt.Sprintf("%d-%02d", year, month), "pay_date": fmt.Sprintf("%d-%s", year, pay), "key": "p" + pay})["run"].(map[string]any)
		return r["run_id"].(string), int64(r["total_net_kobo"].(float64))
	}
	funding := func(run string) map[string]any {
		t.Helper()
		return owner.must(200, "GET", "/v1/payroll/runs/"+run, nil)["funding"].(map[string]any)
	}
	may, mayNet := prepare(5, "06-01")
	june, juneNet := prepare(6, "06-28")
	f.Runs().WalletKobo = max(mayNet, juneNet) + 100

	// May's still waits for approval: June alone fits the wallet.
	if fu := funding(june); fu["short_by_kobo"] != float64(0) || fu["words"] != nil {
		t.Fatalf("alone: %v", fu)
	}
	f.Flush()
	w.tick(t)
	sent := len(w.graph.Sent(num))
	approveOnWeb(t, f, owner, may, "approve", ngoziPy, "a1")
	f.Flush()
	w.tick(t)
	// Musa, who may lock it, is told in Taskiem; the owner is not.
	told := fmt.Sprintf("May %d payroll was approved by Owner. Nobody is paid until it is locked too.", year)
	if webTold(t, musa, told) != 1 || webTold(t, owner, told) != 0 || webTold(t, clerk, told) != 0 || len(w.graph.Sent(num)) != sent {
		t.Fatalf("told of the approval: %d %d %d, WhatsApp %d", webTold(t, musa, told), webTold(t, owner, told), webTold(t, clerk, told), len(w.graph.Sent(num))-sent)
	}
	// Approved: both payrolls take from the wallet by June's pay date, not
	// by May's.
	short := func(when string) {
		t.Helper()
		if fu := funding(june); fu["needed_kobo"] != float64(mayNet+juneNet) || fu["short_by_kobo"] != float64(mayNet+juneNet-f.Runs().WalletKobo) ||
			!strings.Contains(fmt.Sprint(fu["words"]), "This payroll and the others paid by 28 Jun") {
			t.Fatalf("together, %s: %v", when, fu)
		}
		if fu := funding(may); fu["short_by_kobo"] != float64(0) {
			t.Fatalf("may, %s: %v", when, fu)
		}
	}
	short("approved")

	// Three days before May pays: approved, not locked. June later: waiting.
	lagos, _ := time.LoadLocation("Africa/Lagos")
	morning := func(month time.Month, day, want int) {
		t.Helper()
		for i := range 2 {
			q, err := w.srv.PayrollFundsCheck(ctx, time.Date(year, month, day, 9, 0, 0, 0, lagos))
			if err != nil || i == 0 && q != want || i == 1 && q != 0 {
				t.Fatalf("%s %d, time %d: %d %v", month, day, i, q, err)
			}
		}
		w.tick(t)
	}
	morning(5, 28, 0)
	morning(5, 29, 1)
	if m := lastSent(t, w.graph.Sent(num)); !strings.Contains(m.Text, fmt.Sprintf("May %d payroll pays on 1 Jun %d. It is approved, but not locked. Nobody is paid until it is locked.", year, year)) {
		t.Fatalf("not locked: %+v", m)
	}
	approveOnWeb(t, f, owner, may, "lock", ngoziPy, "l1")
	f.Flush()
	w.tick(t)
	short("locked")
	morning(5, 31, 0) // locked, and May's money is there
	morning(6, 27, 1)
	if m := lastSent(t, w.graph.Sent(num)); !strings.Contains(m.Text, fmt.Sprintf("June %d payroll pays on 28 Jun %d, but it is still waiting for approval.", year, year)) {
		t.Fatalf("not approved: %+v", m)
	}
}

// Every payment failed: Payrolla has a status for it and no event, so the
// morning check says it, once, with who and why and Pay them again. A
// payment the bank sent back says what to do, as paying again never sends
// it.
func TestPayrollAllFailedAndReturned(t *testing.T) {
	ctx := context.Background()
	w := newPayrollaWorld(t)
	f := w.fake
	payrollWorkers(f)
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	w.connect(t, owner, map[string]any{"mode": "test"})
	linkPayrolla(t, f, owner, ngoziPy)
	num := "+2348031119101"
	w.bind(t, owner, num)
	w.send(t, num, whatsapptest.Text("hello"))
	w.send(t, num, whatsapptest.Text("cancel"))
	f.Runs().WalletKobo = 900000000
	f.FailAllQuietly()
	run := owner.must(201, "POST", "/v1/payroll/runs", map[string]any{"period": "2026-11", "key": "p"})["run"].(map[string]any)["run_id"].(string)
	approveAndLock(t, w, run, owner, ngoziPy, owner, ngoziPy)
	for _, e := range []string{zainabE, musaE, adaE} {
		f.FailPayout(e, "Bank down")
	}
	f.PayDay(run)
	f.Flush()
	w.tick(t)
	if st := f.RunStatus(run); st != "FAILED" {
		t.Fatalf("status %s", st)
	}
	lagos, _ := time.LoadLocation("Africa/Lagos")
	for i, want := range []int{1, 0} {
		if q, err := w.srv.PayrollFundsCheck(ctx, time.Date(2026, 11, 30, 9+i, 0, 0, 0, lagos)); err != nil || q != want {
			t.Fatalf("check %d: %d %v", i, q, err)
		}
		w.tick(t)
	}
	m := lastSent(t, w.graph.Sent(num))
	if !strings.Contains(m.Text, "November 2026 payroll: paid 0 of 3 people. 3 not paid: ") || !strings.Contains(m.Text, "(bank down)") || len(m.Buttons) != 1 || m.Buttons[0].ID != "pr:f:"+run {
		t.Fatalf("all failed: %+v", m)
	}
	if s := w.say(t, num, "pay the failed salaries again"); !strings.Contains(s, "Type it here to send November 2026 payroll's failed payments again.") {
		t.Fatalf("again: %q", s)
	}
	if s := w.say(t, num, f.Code(ngoziPy)); !strings.Contains(s, "Sent again.") {
		t.Fatalf("sent again: %q", s)
	}
	f.Flush()
	w.tick(t)
	f.Reverse(run, musaE)
	f.Flush()
	w.tick(t)
	if m := lastSent(t, w.graph.Sent(num)); !strings.Contains(m.Text, "Sent back by the bank: Musa Ali. Taskiem can't send these again. Check their account under Team on the Payroll page, and ask Payrolla how to pay them.") ||
		len(m.Buttons) != 0 {
		t.Fatalf("returned: %+v", m)
	}
}

// An account change with nobody linked is told to those who may approve,
// with what to do; one rejected in Taskiem tells the employee and whoever
// asked why; an approver the owner unlinks is told; the staff who look to
// be on payroll already are said so; and all of Payrolla's employees are
// read for linking.
func TestPayrollAccountChangeTold(t *testing.T) {
	w := newPayrollaWorld(t)
	f := w.fake
	team := payrollatest.NewTeam(f)
	team.AddAccount("058", "0123456789", "MUSA I. ALI")
	team.AddAccount("044", "2222222222", "MUSA I. ALI")
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	owner.must(201, "PUT", "/v1/roles/payroll", map[string]any{"permissions": []string{"payroll.read", "payroll.approve"}})
	owner.must(201, "PUT", "/v1/roles/preparer", map[string]any{"permissions": []string{"payroll.prepare"}})
	tunde := namedMember(t, w, owner, "tunde@amara.test", "Tunde Bayo", "preparer")
	musa := namedMember(t, w, owner, "musa@amara.test", "Musa Ali", "cashier")
	ada := namedMember(t, w, owner, "ada@amara.test", "Ada Obi", "payroll")
	w.connect(t, owner, map[string]any{"mode": "test"})
	f.AddApprover(payrollatest.Approver{UserID: ngoziPy, Name: "Ngozi Eze", Email: "ngozi@amara.test", Role: "OWNER", CanApprove: true, CanPay: true, CanConfirm: true})
	f.AddApprover(payrollatest.Approver{UserID: musaPy, Name: "Ada Obi", Email: "ada@amara.test", Role: "APPROVER", CanApprove: true, CanConfirm: true})
	emp := tunde.must(201, "POST", "/v1/payroll/team", map[string]any{"key": "add", "first_name": "Musa", "last_name": "Ali", "phone": "0801 111 2201", "start_date": "2026-12-01",
		"pay": map[string]any{"gross_kobo": 45000000}, "bank": map[string]any{"bank_code": "058", "account_number": "0123456789"}, "staff_user": personID(t, musa)})["employee"].(map[string]any)["id"].(string)

	connName := owner.must(200, "GET", "/v1/payroll/connection", nil)["connection"].(map[string]any)["name"].(string)
	heard := api.PayrollaTeamHeard(w.env.DB.App, w.env.Vault, w.env.Registry, w.srv.Egress, slog.New(slog.DiscardHandler))
	hear := func(typ string, extra map[string]any) {
		heard.Heard(context.Background(), ingest.HeardEvent{Tenant: uuid.MustParse(tenantOf(t, owner)), Environment: "prod", Connector: "payrolla", Trigger: "connection_event", Connection: connName,
			Event: typ, Body: team.EventBody(typ, emp, extra)})
		heard.Wait()
	}
	ask := func(key string) string {
		t.Helper()
		tunde.must(200, "POST", "/v1/payroll/team/"+emp+"/bank", map[string]any{"key": key, "bank_code": "044", "account_number": "2222222222"})
		return owner.must(200, "GET", "/v1/payroll/bank-changes", nil)["changes"].([]any)[0].(map[string]any)["id"].(string)
	}

	// Nobody is linked: those who may approve are told what to do.
	first := ask("b-1")
	for range 2 {
		hear("employee.bank_change_requested", map[string]any{"change_id": first, "requested_via": "connect"})
	}
	for _, c := range []*client{owner, ada} {
		if b := noticeBody(t, w, personID(t, c), "Account change waiting"); !strings.Contains(b, "Nobody here has linked their Payrolla account") || strings.Contains(b, "2222222222") {
			t.Fatalf("nobody linked: %q", b)
		}
	}
	if told(t, w, personID(t, owner), "Account change waiting") != 1 || told(t, w, personID(t, musa), "Account change waiting") != 0 || told(t, w, personID(t, tunde), "Account change waiting") != 0 {
		t.Fatal("told once, and only those who may approve")
	}

	// Rejected here, with why.
	linkPayrolla(t, f, ada, musaPy)
	ada.must(200, "POST", "/v1/payroll/bank-changes/"+first+"/reject", map[string]any{"note": "Bring your bank card first.", "key": "r-1"})
	hear("employee.bank_change_rejected", map[string]any{"change_id": first})
	if b := noticeBody(t, w, personID(t, musa), "Account change rejected"); !strings.HasSuffix(b, "You're still paid into your current account. Why: Bring your bank card first.") {
		t.Fatalf("the employee: %q", b)
	}
	if b := noticeBody(t, w, personID(t, tunde), "Account change rejected"); !strings.HasSuffix(b, "Why: Bring your bank card first.") {
		t.Fatalf("who asked: %q", b)
	}
	// Rejected in Payrolla: no note comes with it.
	second := ask("b-2")
	team.DecideInPayrolla(second, false, "Ngozi Eze")
	hear("employee.bank_change_rejected", map[string]any{"change_id": second})
	// (The bell counts it with the first.)
	if b := noticeBody(t, w, personID(t, musa), "Account change rejected (2 times)"); !strings.HasSuffix(b, "Ask your employer why.") {
		t.Fatalf("rejected in Payrolla: %q", b)
	}

	// The owner unlinks Ada: she is told. Unlinking oneself tells nobody.
	owner.must(200, "DELETE", "/v1/payroll/approvers/"+musaPy+"/link?key=o-1", nil)
	if b := noticeBody(t, w, personID(t, ada), "Your Payrolla account was unlinked"); !strings.HasPrefix(b, "Owner unlinked it from Taskiem, so you can't approve payroll here now.") {
		t.Fatalf("unlinked: %q", b)
	}
	linkPayrollaAs(t, f, ada, musaPy, "again")
	ada.must(200, "DELETE", "/v1/payroll/approvers/"+musaPy+"/link?key=a-1", nil)
	if told(t, w, personID(t, ada), "Your Payrolla account was unlinked") != 1 {
		t.Fatal("told of their own unlinking")
	}

	// Ada and Tunde are on payroll already, linked to nobody: said so, by
	// name and by email; two people of one name are nobody's guess.
	team.AddEmployee(payrollatest.Employee{FirstName: "Ada", LastName: "Obi", Phone: "+2348011112299"})
	team.AddEmployee(payrollatest.Employee{FirstName: "T.", LastName: "Bayo", Email: "tunde@amara.test"})
	looks := func() map[string]string {
		out := map[string]string{}
		for _, x := range tunde.must(200, "GET", "/v1/payroll/team", nil)["staff"].([]any) {
			m := x.(map[string]any)
			out[m["name"].(string)] = ""
			if on, ok := m["on_payroll"].(map[string]any); ok {
				out[m["name"].(string)] = on["by"].(string) + " " + on["name"].(string)
			}
		}
		return out
	}
	if got := looks(); got["Ada Obi"] != "name Ada Obi" || got["Tunde Bayo"] != "email T. Bayo" || got["Owner"] != "" {
		t.Fatalf("on payroll already: %v", got)
	}
	team.AddEmployee(payrollatest.Employee{FirstName: "Ada", LastName: "Obi", Phone: "+2348011112298"})
	if got := looks(); got["Ada Obi"] != "" {
		t.Fatalf("two of one name: %v", got)
	}

	// More pages than five are read for Staff in Payrolla.
	for i := range 4 {
		team.AddEmployee(payrollatest.Employee{FirstName: fmt.Sprintf("More%d", i), LastName: "Ade", Phone: fmt.Sprintf("+234801111330%d", i)})
	}
	team.SetPageSize(1)
	if n := len(owner.must(200, "GET", "/v1/payroll/staff", nil)["employees"].([]any)); n != 8 {
		t.Fatalf("employees to link: %d", n)
	}
}

// What the pages and the chat say when something can't be shown: a
// one-step connection never speaks of a key, a page opened is not a thing
// refused, and typed words are answered to whoever may not.
func TestPayrollWordsForWhoeverAsks(t *testing.T) {
	w := newPayrollaWorld(t)
	f := w.fake
	f.ServeReports()
	payrollWorkers(f)
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	w.connect(t, owner, map[string]any{"mode": "test"})
	owner.must(201, "PUT", "/v1/roles/paydecider", map[string]any{"permissions": []string{"payroll.approve"}})
	cashier := w.member(t, owner, "cashier@amara.test", "cashier")
	decider := w.member(t, owner, "tunde@amara.test", "paydecider")
	ask := func(c *client, text string) string {
		t.Helper()
		ms := c.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})["messages"].([]any)
		return ms[len(ms)-1].(map[string]any)["text"].(string)
	}
	for _, words := range []string{"payroll settings", "tax and pension", "pension schedule for november"} {
		if s := ask(cashier, words); !strings.Contains(s, "You can't do that to the payroll here. Ask the owner.") {
			t.Fatalf("%q by a cashier: %q", words, s)
		}
	}
	if s := ask(owner, "tax and pension"); !strings.Contains(s, "Your tax and pension schedules are here: ") || !strings.Contains(s, "/payroll/schedules") {
		t.Fatalf("tax and pension: %q", s)
	}
	if s := ask(owner, "pension schedule for blah"); !strings.Contains(s, "Say which month, for example: pension schedule for december") {
		t.Fatalf("a month nobody knows: %q", s)
	}
	if s := ask(cashier, "my pay"); !strings.Contains(s, "You're not linked to payroll here yet.") {
		t.Fatalf("my pay: %q", s)
	}
	// A role that only approves is shown no team, on the page or in chat.
	decider.must(403, "GET", "/v1/payroll/team", nil)
	if s := ask(decider, "payroll team"); !strings.Contains(s, "You can't do that to the payroll here.") || strings.Contains(s, "Zainab") {
		t.Fatalf("the team to an approver: %q", s)
	}
	if s := ask(owner, "payroll team"); strings.Contains(s, "You can't do that") || !strings.Contains(s, "/payroll/team") {
		t.Fatalf("the team: %q", s)
	}

	f.Refuse("GET", "/connect/settings", 422, "SOMETHING_NEW")
	if e := owner.must(502, "GET", "/v1/payroll/settings", nil); e["error"] != "Payrolla couldn't show this just now. Try again in a minute." {
		t.Fatalf("the settings: %v", e)
	}
	f.Refuse("GET", "/connect/company", 401, "API_KEY_INVALID")
	if e := owner.must(409, "GET", "/v1/payroll", nil); e["code"] != "reconnect" || e["error"] != "Payrolla is no longer connected. Reconnect Payrolla on the Payroll page." {
		t.Fatalf("a one-step connection refused: %v", e)
	}
}
