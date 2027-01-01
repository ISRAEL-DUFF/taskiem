package api_test

import (
	"context"
	"fmt"
	"net/netip"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/connectors/payrolla"
	"github.com/israel-duff/taskiem/connectors/payrolla/payrollatest"
	"github.com/israel-duff/taskiem/engine/egress"
	"github.com/israel-duff/taskiem/engine/telegram/telegramtest"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// approveOnWeb approves (or locks) run as c on the web, with the code
// Payrolla sent to user.
func approveOnWeb(t *testing.T, f *payrollatest.Fake, c *client, run, action, user, key string) {
	t.Helper()
	sent := c.must(202, "POST", "/v1/payroll/runs/"+run+"/confirmations", map[string]any{"action": action, "key": key + "-c"})
	c.must(200, "POST", "/v1/payroll/runs/"+run+"/"+action, map[string]any{"challenge_id": sent["challenge"].(map[string]any)["challenge_id"], "code": f.Code(user), "key": key})
}

// keysOf are a Telegram call's buttons, as their titles (links too).
func keysOf(c telegramtest.Call) []string {
	var out []string
	for _, row := range c.Keyboard {
		for _, b := range row {
			out = append(out, b.Text)
		}
	}
	return out
}

// A payroll decided on the web changes its card on Telegram in place: the
// new state in its words, Approve and Reject gone, Lock and pay for an
// approver, Open kept; locked, only Open is left. An old button pressed
// says what happened, and asks Payrolla for nothing. Where it went is
// kept without a figure.
func TestPayrollCardChangedOnTelegram(t *testing.T) {
	ctx := context.Background()
	w := newTGWorld(t)
	w.srv.Egress = &egress.Guard{Blocked: func(netip.Addr) bool { return false }}
	f := payrollatest.New(payrollatest.Client{ID: "pyc", Secret: "pys"})
	t.Cleanup(f.Close)
	f.ServeRuns()
	payrollWorkers(f)
	if err := w.env.Registry.Register(payrolla.New(payrolla.Options{BaseURL: f.API(), TestURL: f.API(), LiveURL: f.API()})); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	key := f.AddKey("payroll:read", "employees:read", "payroll:write", "payroll:approve")
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "payrolla@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"api_key": key}})
	linkPayrolla(t, f, owner, ngoziPy)
	run := owner.must(201, "POST", "/v1/payroll/runs", map[string]any{"period": "2026-11", "key": "p"})["run"].(map[string]any)["run_id"].(string)

	const account = int64(7101)
	w.link(t, owner, account, "ngozi")
	card := w.say(t, account, "payroll")
	if got := keysOf(card); len(got) != 3 || got[0] != "Approve" || got[1] != "Reject" || got[2] != "Open" {
		t.Fatalf("the card: %+v", card)
	}
	var kept int
	var shown string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*), max(status_shown) FROM payroll_card_sent WHERE subject_id = $1 AND channel = 'telegram' AND message_id = $2`,
		run, fmt.Sprint(card.MessageID)).Scan(&kept, &shown); err != nil || kept != 1 || shown != "COMPUTED" {
		t.Fatalf("where the card went: %d %q %v", kept, shown, err)
	}

	// Approved on the web: the card changes in place.
	approveOnWeb(t, f, owner, run, "approve", ngoziPy, "a1")
	w.tick(t)
	edits := w.bot.Calls("editMessageText")
	if len(edits) != 1 || edits[0].MessageID != card.MessageID || !strings.Contains(edits[0].Text, "Approved: lock and pay next") ||
		!strings.Contains(edits[0].Text, "November 2026 payroll") {
		t.Fatalf("the card changed: %+v", edits)
	}
	if got := keysOf(edits[0]); len(got) != 2 || got[0] != "Lock and pay" || got[1] != "Open" {
		t.Fatalf("its buttons now: %v", got)
	}
	// The old Approve, pressed: what happened, and Lock and pay.
	writes := len(f.Writes())
	got := w.update(t, account, func(id int64) []byte {
		return telegramtest.Callback(id, account, card.MessageID, "q1", card.Keyboard[0][0].Data)
	})
	var said telegramtest.Call
	for _, c := range got {
		if c.Method == "sendMessage" {
			said = c
		}
	}
	if said.Text == "" || !strings.Contains(said.Text, "November 2026 payroll is already approved, by Owner in Taskiem. Lock and pay?") ||
		len(keysOf(said)) != 1 || keysOf(said)[0] != "Lock and pay" {
		t.Fatalf("a stale Approve: %+v", got)
	}
	if len(f.Writes()) != writes {
		t.Fatal("Payrolla was asked for a code for a stale button")
	}

	// Locked on the web: only Open is left.
	approveOnWeb(t, f, owner, run, "lock", ngoziPy, "l1")
	w.tick(t)
	edits = w.bot.Calls("editMessageText")
	last := edits[len(edits)-1]
	if len(edits) != 2 || last.MessageID != card.MessageID || !strings.Contains(last.Text, "Locked. Pays on "+saidDay("2026-11-30")) {
		t.Fatalf("locked: %+v", edits)
	}
	if got := keysOf(last); len(got) != 1 || got[0] != "Open" {
		t.Fatalf("its buttons when locked: %v", got)
	}
	got = w.update(t, account, func(id int64) []byte {
		return telegramtest.Callback(id, account, card.MessageID, "q2", edits[0].Keyboard[0][0].Data)
	})
	said = telegramtest.Call{}
	for _, c := range got {
		if c.Method == "sendMessage" {
			said = c
		}
	}
	if !strings.Contains(said.Text, "November 2026 payroll is already locked. Payrolla pays everyone on "+saidDay("2026-11-30")+".") {
		t.Fatalf("a stale Lock: %+v", got)
	}
	// Nothing of pay is kept where the card went.
	var row string
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT row_to_json(c)::text FROM payroll_card_sent c WHERE subject_id = $1`, run).Scan(&row); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(row, "₦") || strings.Contains(row, "kobo") || strings.Contains(row, "Zainab") || !strings.Contains(row, `"status_shown":"LOCKED"`) {
		t.Fatalf("kept: %s", row)
	}
}

// On Slack the card (a link to the web) changes in place too.
func TestPayrollCardChangedOnSlack(t *testing.T) {
	w := newSlackWorld(t)
	w.srv.Egress = &egress.Guard{Blocked: func(netip.Addr) bool { return false }}
	f := payrollatest.New(payrollatest.Client{ID: "pyc", Secret: "pys"})
	t.Cleanup(f.Close)
	f.ServeRuns()
	payrollWorkers(f)
	if err := w.env.Registry.Register(payrolla.New(payrolla.Options{BaseURL: f.API(), TestURL: f.API(), LiveURL: f.API()})); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	owner.must(201, "POST", "/v1/connections", map[string]any{"connector": "slack@1", "environment": "prod", "credentials": map[string]string{"bot_token": "xoxb-acme"}})
	key := f.AddKey("payroll:read", "employees:read", "payroll:write", "payroll:approve")
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "payrolla@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"api_key": key}})
	linkPayrolla(t, f, owner, ngoziPy)
	run := owner.must(201, "POST", "/v1/payroll/runs", map[string]any{"period": "2026-11", "key": "p"})["run"].(map[string]any)["run_id"].(string)
	w.fake.users["ngozi@amara.test"] = "U0NGOZI"
	w.link(t, owner, "U0NGOZI")

	before := len(w.fake.to("U0NGOZI"))
	w.event(t, dm("Ev1", "U0NGOZI", "payroll"), slackSecret)
	sent := w.fake.to("U0NGOZI")[before:]
	if len(sent) != 1 || !strings.Contains(sent[0]["text"].(string), "Waiting for approval") || !strings.Contains(sent[0]["text"].(string), "/payroll/runs/"+run) {
		t.Fatalf("the card on Slack: %v", sent)
	}
	approveOnWeb(t, f, owner, run, "approve", ngoziPy, "a1")
	if err := w.srv.WhatsAppTick(context.Background()); err != nil {
		t.Fatal(err)
	}
	ch := w.fake.changed()
	if len(ch) != 1 || ch[0]["ts"] == "" || ch[0]["channel"] != "D0NGOZI" || !strings.Contains(fmt.Sprint(ch[0]["text"]), "Approved: lock and pay next") ||
		!strings.Contains(fmt.Sprint(ch[0]["text"]), "/payroll/runs/"+run) || len(buttons(ch[0])) != 0 {
		t.Fatalf("the card changed on Slack: %v", ch)
	}
}

// A payroll decided elsewhere: WhatsApp gets no new message (a business
// message can't be changed there), and a stale button says what happened
// and offers the next step; Taskiem's own decision and Payrolla's event
// about it are one change; one approved in Payrolla is heard and said with
// who decided; the live stream tells open cards to look again.
func TestPayrollDecidedElsewhereOnWhatsApp(t *testing.T) {
	ctx := context.Background()
	w := newPayrollaWorld(t)
	f := w.fake
	payrollWorkers(f)
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	if back, _ := w.connect(t, owner, map[string]any{"mode": "test"}); back.Get("linked") == "" {
		t.Fatalf("connect: %v", back)
	}
	owner.must(201, "PUT", "/v1/roles/payroll", map[string]any{"permissions": []string{"payroll.read", "payroll.approve"}})
	musa := w.member(t, owner, "musa@amara.test", "payroll")
	linkPayrolla(t, f, owner, ngoziPy)
	linkPayrolla(t, f, musa, musaPy)
	num := "+2348031119101"
	w.bind(t, musa, num)
	w.send(t, num, whatsapptest.Text("hello"))

	run := owner.must(201, "POST", "/v1/payroll/runs", map[string]any{"period": "2026-11", "key": "p"})["run"].(map[string]any)["run_id"].(string)
	f.Flush()
	w.tick(t)
	if card := lastSent(t, w.graph.Sent(num)); len(card.Buttons) != 2 || !strings.HasPrefix(card.Buttons[0].ID, "pr:a:"+run+":") {
		t.Fatalf("the card on WhatsApp: %+v", card)
	}

	events, stop := chatStream(t, musa, "")
	defer stop()
	// Approved on the web by the owner: Musa's WhatsApp hears nothing new.
	sent := len(w.graph.Sent(num))
	approveOnWeb(t, f, owner, run, "approve", ngoziPy, "a1")
	var at1 time.Time
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT changed_at FROM payroll_run_changes WHERE subject_id = $1`, run).Scan(&at1)
	f.Flush() // Payrolla's run.approved and approval.recorded about it
	w.tick(t)
	if n := len(w.graph.Sent(num)); n != sent {
		t.Fatalf("WhatsApp told of a decision made elsewhere: %+v", w.graph.Sent(num)[sent:])
	}
	var status, by, via string
	var at2 time.Time
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status, by_name, via, changed_at FROM payroll_run_changes WHERE subject_id = $1`, run).Scan(&status, &by, &via, &at2); err != nil ||
		status != "APPROVED" || by != "Owner" || via != "Taskiem" || !at2.Equal(at1) {
		t.Fatalf("the change kept once: %s %s %s %v %v (%v)", status, by, via, at1, at2, err)
	}
	if ev := next(events, "payroll_run", 5*time.Second, func(e streamEvent) bool { return e.Data["run_id"] == run }); ev == nil || len(ev.Data) != 1 {
		t.Fatalf("the stream's payroll_run: %+v", ev)
	}

	// Musa presses the old Approve: already approved, and Lock and pay.
	said := w.press(t, num, "pr:a:"+run)
	if len(said) != 1 || !strings.Contains(said[0].Text, "November 2026 payroll is already approved, by Owner in Taskiem. Lock and pay?") ||
		len(said[0].Buttons) != 1 || !strings.HasPrefix(said[0].Buttons[0].ID, "pr:l:"+run+":") {
		t.Fatalf("a stale Approve: %+v", said)
	}
	var waits int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM payroll_code_waits`).Scan(&waits)
	if waits != 0 {
		t.Fatal("a code was asked for")
	}
	// Reject, pressed late, says the same.
	if said := w.press(t, num, "pr:r:"+run); len(said) != 1 || !strings.Contains(said[0].Text, "already approved") {
		t.Fatalf("a stale Reject: %+v", said)
	}

	// Locked on the web; the old Lock says when it pays.
	approveOnWeb(t, f, owner, run, "lock", ngoziPy, "l1")
	f.Flush()
	w.tick(t)
	if said := w.press(t, num, "pr:l:"+run); len(said) != 1 || !strings.Contains(said[0].Text, "November 2026 payroll is already locked. Payrolla pays everyone on "+saidDay("2026-11-30")+".") ||
		len(said[0].Buttons) != 0 {
		t.Fatalf("a stale Lock: %+v", said)
	}

	// December, cancelled on the web: its Approve says so.
	dec := owner.must(201, "POST", "/v1/payroll/runs", map[string]any{"period": "2026-12", "key": "d"})["run"].(map[string]any)["run_id"].(string)
	owner.must(200, "POST", "/v1/payroll/runs/"+dec+"/cancel", map[string]any{"key": "dx"})
	if said := w.press(t, num, "pr:a:"+dec); len(said) != 1 || !strings.Contains(said[0].Text, "December 2026 payroll was cancelled, so there is nothing to decide.") {
		t.Fatalf("a cancelled payroll's Approve: %+v", said)
	}

	// January, approved in Payrolla's own screens: heard, with who.
	jan := owner.must(201, "POST", "/v1/payroll/runs", map[string]any{"period": "2027-01", "key": "j"})["run"].(map[string]any)["run_id"].(string)
	f.Flush()
	w.tick(t)
	f.ApproveInPayrolla(jan, musaPy)
	f.Flush()
	if err := w.env.DB.Admin.QueryRow(ctx, `SELECT status, by_name, via FROM payroll_run_changes WHERE subject_id = $1`, jan).Scan(&status, &by, &via); err != nil ||
		status != "APPROVED" || by != "Musa Bello" || via != "Payrolla" {
		t.Fatalf("approved in Payrolla: %s %s %s %v", status, by, via, err)
	}
	if ev := next(events, "payroll_run", 5*time.Second, func(e streamEvent) bool { return e.Data["run_id"] == jan }); ev == nil {
		t.Fatal("no payroll_run for one approved in Payrolla")
	}
	w.tick(t)
	if said := w.press(t, num, "pr:a:"+jan); len(said) != 1 || !strings.Contains(said[0].Text, "January 2027 payroll is already approved, by Musa Bello in Payrolla.") {
		t.Fatalf("approved in Payrolla, pressed: %+v", said)
	}
}

// An Approve carries what its card showed: pressed after the payroll was
// recalculated (a bonus added), no code is asked, the chat says it
// changed and shows it as it is now, with fresh buttons; that Approve,
// pressed, asks for the code and names the total and the people. An
// Approve sent before buttons carried it asks as before.
func TestPayrollOldApproveAfterRecalculation(t *testing.T) {
	ctx := context.Background()
	w := newPayrollaWorld(t)
	f := w.fake
	payrollWorkers(f)
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	w.connect(t, owner, map[string]any{"mode": "test"})
	owner.must(201, "PUT", "/v1/roles/payroll", map[string]any{"permissions": []string{"payroll.read", "payroll.approve"}})
	musa := w.member(t, owner, "musa@amara.test", "payroll")
	linkPayrolla(t, f, musa, musaPy)
	num := "+2348031119111"
	w.bind(t, musa, num)
	w.send(t, num, whatsapptest.Text("hello"))
	run := owner.must(201, "POST", "/v1/payroll/runs", map[string]any{"period": "2026-11", "key": "p"})["run"].(map[string]any)["run_id"].(string)
	f.Flush()
	w.tick(t)
	card := lastSent(t, w.graph.Sent(num))
	if len(card.Buttons) != 2 || !strings.HasPrefix(card.Buttons[0].ID, "pr:a:"+run+":") {
		t.Fatalf("the card: %+v", card)
	}
	old := card.Buttons[0].ID
	asked := func() int {
		n := 0
		for _, wr := range f.Writes() {
			if strings.HasSuffix(wr.Path, "/confirmations") {
				n++
			}
		}
		return n
	}

	// A bonus added on the web: the run is worked out again.
	owner.must(201, "POST", "/v1/payroll/runs/"+run+"/adjustments", map[string]any{"employee_id": zainabE, "type": "bonus", "amount_kobo": 5000000, "reason": "late shift", "key": "b1"})
	before := asked()
	said := w.press(t, num, old)
	total := ""
	if len(said) == 1 {
		if m := regexp.MustCompile(`3 people · (₦[\d,]+) ·`).FindStringSubmatch(said[0].Text); m != nil {
			total = m[1]
		}
	}
	if len(said) != 1 || !strings.Contains(said[0].Text, "November 2026 payroll has changed since that message. Here it is now:") ||
		total == "" || strings.Contains(card.Text, total) || len(said[0].Buttons) != 2 || !strings.HasPrefix(said[0].Buttons[0].ID, "pr:a:"+run+":") || said[0].Buttons[0].ID == old {
		t.Fatalf("an old Approve after a recalculation: %+v", said)
	}
	var waits int
	_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM payroll_code_waits`).Scan(&waits)
	if waits != 0 || asked() != before {
		t.Fatalf("a code asked for figures the card never showed: %d waits, %d asks", waits, asked()-before)
	}

	// The fresh Approve: the code, with what is approved.
	said = w.press(t, num, said[0].Buttons[0].ID)
	if len(said) != 1 || !strings.Contains(said[0].Text, "Type it here to approve November 2026 payroll: "+total+" for 3 people.") || asked() != before+1 {
		t.Fatalf("the fresh Approve: %+v", said)
	}
	w.say(t, num, "stop")

	// An Approve without what it showed (sent before): as before.
	w.srv.ResetLimiters()
	if said := w.press(t, num, "pr:a:"+run); len(said) != 1 || !strings.Contains(said[0].Text, "Type it here to approve November 2026 payroll: "+total) {
		t.Fatalf("an old-style Approve: %+v", said)
	}
}

// payOnWeb pays a locked run now, or sends its failed payments again,
// as c on the web with the code Payrolla sent to user.
func payOnWeb(t *testing.T, f *payrollatest.Fake, c *client, run, action, user, key string) {
	t.Helper()
	sent := c.must(202, "POST", "/v1/payroll/runs/"+run+"/confirmations", map[string]any{"action": action, "key": key + "-c"})
	c.must(200, "POST", "/v1/payroll/runs/"+run+"/"+strings.ReplaceAll(action, "_", "-"), map[string]any{"challenge_id": sent["challenge"].(map[string]any)["challenge_id"],
		"code": f.Code(user), "key": key})
}

// A payroll partly paid is not over: its card on Telegram is kept, and
// its failed payments sent again change it in place again (and tell the
// live stream), even when some fail again; paid in full, it is forgotten.
func TestPayrollCardFollowsRetriedPayments(t *testing.T) {
	ctx := context.Background()
	w := newTGWorld(t)
	w.srv.Egress = &egress.Guard{Blocked: func(netip.Addr) bool { return false }}
	f := payrollatest.New(payrollatest.Client{ID: "pyc", Secret: "pys"})
	t.Cleanup(f.Close)
	f.ServeRuns()
	payrollWorkers(f)
	f.Runs().HasWallet, f.Runs().WalletKobo = true, 1_000_000_000
	if err := w.env.Registry.Register(payrolla.New(payrolla.Options{BaseURL: f.API(), TestURL: f.API(), LiveURL: f.API()})); err != nil {
		t.Fatal(err)
	}
	owner := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	key := f.AddKey("payroll:read", "employees:read", "payroll:write", "payroll:approve")
	owner.must(201, "POST", "/v1/connections", map[string]any{"environment": "prod", "connector": "payrolla@1", "name": "main", "mode": "test",
		"credentials": map[string]string{"api_key": key}})
	linkPayrolla(t, f, owner, ngoziPy)
	run := owner.must(201, "POST", "/v1/payroll/runs", map[string]any{"period": "2026-11", "key": "p"})["run"].(map[string]any)["run_id"].(string)
	const account = int64(7111)
	w.link(t, owner, account, "ngozi")
	card := w.say(t, account, "payroll")
	approveOnWeb(t, f, owner, run, "approve", ngoziPy, "a1")
	approveOnWeb(t, f, owner, run, "lock", ngoziPy, "l1")
	w.tick(t)
	kept := func() int {
		var n int
		_ = w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM payroll_card_sent WHERE subject_id = $1`, run).Scan(&n)
		return n
	}

	// Paid now, Musa Ali's account closed: partly paid, the card kept.
	f.FailPayout(musaE, "Account closed")
	payOnWeb(t, f, owner, run, "pay_now", ngoziPy, "p1")
	w.tick(t)
	edits := w.bot.Calls("editMessageText")
	if f.RunStatus(run) != "PARTIALLY_COMPLETED" || len(edits) == 0 || edits[len(edits)-1].MessageID != card.MessageID || kept() != 1 {
		t.Fatalf("partly paid: %s, %d edits, %d kept", f.RunStatus(run), len(edits), kept())
	}
	n := len(edits)

	// Sent again, failing again: still news; the card changes again.
	events, stop := chatStream(t, owner, "")
	defer stop()
	f.FailPayout(musaE, "Account closed")
	payOnWeb(t, f, owner, run, "retry_failed", ngoziPy, "f1")
	w.tick(t)
	if edits = w.bot.Calls("editMessageText"); len(edits) != n+1 || edits[n].MessageID != card.MessageID || kept() != 1 {
		t.Fatalf("sent again, failed again: %d edits (had %d), %d kept", len(edits), n, kept())
	}
	if ev := next(events, "payroll_run", 5*time.Second, func(e streamEvent) bool { return e.Data["run_id"] == run }); ev == nil {
		t.Fatal("no payroll_run on the stream for a retry")
	}

	// Sent again, paid: the card changes, and is then forgotten. (Ten
	// minutes on: five codes in ten minutes is Payrolla's limit.)
	f.Now = func() time.Time { return time.Now().Add(11 * time.Minute) }
	payOnWeb(t, f, owner, run, "retry_failed", ngoziPy, "f2")
	w.tick(t)
	if edits = w.bot.Calls("editMessageText"); f.RunStatus(run) != "COMPLETED" || len(edits) != n+2 || edits[n+1].MessageID != card.MessageID || kept() != 0 {
		t.Fatalf("paid: %s, %d edits (had %d), %d kept", f.RunStatus(run), len(edits), n, kept())
	}
}

// The chat's retention sweep deletes where payroll cards went past their
// 14 days and runs' last changes past their 60, in every business, with
// no change to any run needed; what is younger stays.
func TestPayrollCardsPurgedBySweep(t *testing.T) {
	ctx := context.Background()
	w := newPayrollaWorld(t)
	put := func(c *client, run string, age time.Duration) {
		t.Helper()
		tenant, user := tenantID(t, c), personID(t, c)
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO payroll_card_sent (tenant_id, user_id, channel, address_hash, message_id, subject_id, status_shown, sent_at)
			VALUES ($1, $2, 'telegram', decode(repeat('ab', 32), 'hex'), $3, $3, 'COMPUTED', now() - $4::interval)`, tenant, user, run, fmt.Sprintf("%d hours", int(age.Hours()))); err != nil {
			t.Fatal(err)
		}
		if _, err := w.env.DB.Admin.Exec(ctx, `INSERT INTO payroll_run_changes (tenant_id, subject_id, status, changed_at) VALUES ($1, $2, 'COMPUTED', now() - $3::interval)`,
			tenant, run, (age * 4).String()); err != nil {
			t.Fatal(err)
		}
	}
	a := w.tenant(t, "Amara Foods", "ngozi@amara.test")
	b := w.tenant(t, "Bisi Bakes", "bisi@bisi.test")
	put(a, "old-a", 15*24*time.Hour)   // card 15 days, change 60 days: both go
	put(b, "old-b", 17*24*time.Hour)   // the same in another business
	put(a, "young-a", 13*24*time.Hour) // card 13 days, change 52: both stay
	w.tick(t)
	var cards, changes []string
	rows, _ := w.env.DB.Admin.Query(ctx, `SELECT subject_id FROM payroll_card_sent ORDER BY subject_id`)
	cards, _ = pgx.CollectRows(rows, pgx.RowTo[string])
	rows, _ = w.env.DB.Admin.Query(ctx, `SELECT subject_id FROM payroll_run_changes ORDER BY subject_id`)
	changes, _ = pgx.CollectRows(rows, pgx.RowTo[string])
	if len(cards) != 1 || cards[0] != "young-a" || len(changes) != 1 || changes[0] != "young-a" {
		t.Fatalf("left: cards %v, changes %v", cards, changes)
	}
}
