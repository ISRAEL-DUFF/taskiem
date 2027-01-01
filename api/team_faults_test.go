package api_test

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/billing"
	"github.com/israel-duff/taskiem/engine/invoicing"
	"github.com/israel-duff/taskiem/engine/sender"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// What the help manual's Team pages turned up, put right.

// A member added by email hears of it: someone new with no password sets
// their account up from the link; someone with an account is told where the
// invitation waits; one given a password is told where to sign in. The
// answer never says which.
func TestMemberByEmailIsTold(t *testing.T) {
	w, mail := onboardingWorld(t)
	owner := w.tenant(t, "Ada's Kitchen", "ada@kitchen.test")
	other := w.tenant(t, "Beta", "kemi@beta.test")
	before := len(mail.all())
	a := owner.must(201, "POST", "/v1/members", map[string]any{"email": "tola@kitchen.test", "name": "Tola", "roles": []string{"shift_manager"}})
	b := owner.must(201, "POST", "/v1/members", map[string]any{"email": "kemi@beta.test", "roles": []string{"cashier"}})
	c := owner.must(201, "POST", "/v1/members", map[string]any{"email": "femi@kitchen.test", "password": testPassword, "roles": []string{"cashier"}})
	if a["delivery"] != "email" || b["delivery"] != "email" || c["delivery"] != "email" {
		t.Fatalf("answers: %v %v %v", a, b, c)
	}
	got := sentTo(t, w, mail, before, "tola@kitchen.test")
	if len(got) != 1 || !strings.Contains(got[0], "shift manager") || invitationLink.FindStringSubmatch(got[0]) == nil {
		t.Fatalf("someone new: %v", got)
	}
	if strings.Contains(toJSON(owner.must(200, "GET", "/v1/members", nil)), "tola@kitchen.test") {
		t.Fatal("a member before accepting")
	}
	tola, _, _ := acceptLink(t, w, invitationLink.FindStringSubmatch(got[0])[1], 200)
	if me := tola.must(200, "GET", "/v1/me", nil); toJSON(me["roles"]) != `["shift_manager"]` {
		t.Fatalf("joined: %v", me["roles"])
	}
	if got := sentTo(t, w, mail, before, "kemi@beta.test"); len(got) != 1 || invitationLink.MatchString(got[0]) || !strings.Contains(got[0], "/login") {
		t.Fatalf("someone with an account: %v", got)
	}
	if n := len(other.must(200, "GET", "/v1/me/invitations", nil)["invitations"].([]any)); n != 1 {
		t.Fatalf("%d invitations", n)
	}
	if got := sentTo(t, w, mail, before, "femi@kitchen.test"); len(got) != 1 || !strings.Contains(got[0], "You were added to") {
		t.Fatalf("with a password: %v", got)
	}
	w.login(t, "femi@kitchen.test", testPassword)
}

// A role of one's own can hold every permission the editor offers, and a
// new role never takes the place of one there is.
func TestRolesOfOnesOwn(t *testing.T) {
	for _, p := range access.All {
		if access.Descriptions[p] == "" {
			t.Errorf("%s has no words: no role can hold it", p)
		}
	}
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(201, "PUT", "/v1/roles/store_keeper", map[string]any{"permissions": []string{"table.read", "table.edit"}, "create": true})
	owner.must(409, "PUT", "/v1/roles/store_keeper", map[string]any{"permissions": []string{"run.read"}, "create": true})
	if r := toJSON(owner.must(200, "GET", "/v1/roles", nil)); !strings.Contains(r, `"table.edit"`) {
		t.Fatalf("roles: %s", r)
	}
	owner.must(200, "PUT", "/v1/roles/store_keeper", map[string]any{"permissions": []string{"table.read"}})
}

// The last role taken with the × is a person leaving, as Staff, Remove is.
func TestLastRoleTakenIsLeaving(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	for _, e := range []string{"bisi", "sam"} {
		owner.must(201, "POST", "/v1/members", map[string]any{"email": e + "@acme.test", "name": e, "password": testPassword, "roles": []string{"cashier", "viewer"}})
	}
	bisi := w.login(t, "bisi@acme.test", testPassword).must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	owner.must(201, "POST", "/v1/staff/tasks", map[string]any{"what": "sweep the shop", "to_user": bisi})
	owner.must(204, "DELETE", "/v1/members/"+bisi+"/roles/viewer", nil)
	var to int
	count := func() int {
		if err := w.env.DB.Admin.QueryRow(ctx, `SELECT count(*) FROM staff_tasks WHERE to_user = $1 AND state = 'open'`, bisi).Scan(&to); err != nil {
			t.Fatal(err)
		}
		return to
	}
	if count() != 1 {
		t.Fatal("still a cashier: the task stays")
	}
	owner.must(204, "DELETE", "/v1/members/"+bisi+"/roles/cashier", nil)
	if count() != 0 {
		t.Fatal("they left: the task goes back")
	}
}

// An invitation answered by typing: Yes to the terms joins, No says no and
// those who invited hear of it; the inviter reads their name.
func TestInviteTypedAnswers(t *testing.T) {
	w := newWAWorld(t)
	chatSignupOn(w.world, "whatsapp")
	owner := w.tenant(t, "Acme", "owner@acme.test")
	const ownerNumber, tola, bayo = "+2348031239701", "+2348031239702", "+2348031239703"
	w.bind(t, owner, ownerNumber)
	for number, name := range map[string]string{tola: "Tola", bayo: "Bayo"} {
		owner.must(201, "POST", "/v1/staff/invites", map[string]any{"name": name, "phone": number, "roles": []string{"sales"}})
	}
	if tpl := w.graph.Last(t, tola); !strings.Contains(tpl.Text, "sales person") {
		t.Fatalf("the role in words: %q", tpl.Text)
	}
	if got := w.say(t, tola, "yes"); !strings.Contains(got, testTerms.URL) {
		t.Fatalf("yes to the offer: %q", got)
	}
	if got := w.say(t, tola, "Yes"); !strings.Contains(got, "You are in Acme") {
		t.Fatalf("yes to the terms: %q", got)
	}
	w.srv.WaitBackground()
	if told := w.graph.Last(t, ownerNumber); !strings.Contains(told.Text, "Tola joined Acme") {
		t.Fatalf("told: %q", told.Text)
	}
	if got := w.say(t, bayo, "no thanks"); !strings.Contains(got, "you did not join") {
		t.Fatalf("no: %q", got)
	}
	w.srv.WaitBackground()
	if told := w.graph.Last(t, ownerNumber); !strings.Contains(told.Text, "Bayo said no to joining Acme") {
		t.Fatalf("told of the no: %q", told.Text)
	}
	// One screen, in chat too: Tola sells, and reads nothing of Acme's here.
	if got := w.say(t, tola, "plan"); !strings.Contains(got, "works on the order desk") {
		t.Fatalf("a sales person asks for the plan: %q", got)
	}
	if got := w.say(t, tola, "menu"); !strings.Contains(got, "works on the order desk") {
		t.Fatalf("a sales person's menu: %q", got)
	}
	if got := w.say(t, tola, "in"); !strings.Contains(got, "Clocked in") {
		t.Fatalf("a sales person clocks in: %q", got)
	}
	if got := w.say(t, tola, "my tasks"); strings.Contains(got, "works on the order desk") {
		t.Fatalf("their tasks: %q", got)
	}
}

// An invitation that ran out, and one by Telegram, are on Staff.
func TestInvitesListed(t *testing.T) {
	ctx := context.Background()
	w := newTGWorld(t)
	owner := w.tenant(t, "Bisi Salon", "bisi@salon.test")
	const ownerAcct = int64(8401)
	w.link(t, owner, ownerAcct, "bisi")
	w.say(t, ownerAcct, "add Tola 0803 555 1299 as cashier")
	w.say(t, ownerAcct, "yes")
	list := func() map[string]any {
		x := owner.must(200, "GET", "/v1/staff", nil)["invites"].([]any)
		if len(x) != 1 {
			t.Fatalf("invites: %v", x)
		}
		return x[0].(map[string]any)
	}
	if x := list(); x["channel"] != "telegram" || x["name"] != "Tola" || x["expired"] != nil {
		t.Fatalf("by Telegram: %v", x)
	}
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE chat_invites SET expires_at = now() - interval '1 day'`); err != nil {
		t.Fatal(err)
	}
	x := list()
	if x["expired"] != true {
		t.Fatalf("ran out: %v", x)
	}
	owner.must(204, "DELETE", "/v1/staff/invites/"+x["id"].(string), nil)
	if p := owner.must(200, "GET", "/v1/staff", nil)["people"].([]any)[0].(map[string]any); p["telegram"] != true || p["chat"] != true {
		t.Fatalf("on Telegram: %v", p)
	}
}

// A shift put right by who runs the staff, never by the person themselves;
// who is in is told by the open shift, not one that ended.
func TestCorrectAShift(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	const number = "+2348031239801"
	admin := w.member(t, owner, "adm@acme.test", "admin")
	w.bind(t, admin, number)
	lagos, _ := time.LoadLocation("Africa/Lagos")
	base := time.Now().In(lagos)
	at := func(h, m int) time.Time { return time.Date(base.Year(), base.Month(), base.Day(), h, m, 0, 0, lagos) }
	now := func(h, m int) { w.srv.BriefingClock = func() time.Time { return at(h, m) } }
	now(6, 0)
	w.say(t, number, "in")
	now(7, 0)
	w.say(t, number, "out")
	now(9, 30)
	w.say(t, number, "in")
	day := owner.must(200, "GET", "/v1/staff/clock", nil)
	in := day["in"].([]any)
	if len(in) != 1 || !strings.Contains(toJSON(in[0]), at(9, 30).UTC().Format("T15:04")) && !strings.Contains(toJSON(in[0]), "T09:30") {
		t.Fatalf("who is in: %v", in)
	}
	id := in[0].(map[string]any)["id"].(string)
	now(18, 0)
	body := func(a, b time.Time) map[string]any { return map[string]any{"in_at": a, "out_at": b} }
	admin.must(403, "PUT", "/v1/staff/clock/"+id, body(at(9, 0), at(17, 0)))
	owner.must(400, "PUT", "/v1/staff/clock/"+id, body(at(9, 0), at(8, 0)))
	owner.must(400, "PUT", "/v1/staff/clock/"+id, body(at(9, 0), at(23, 0)))
	owner.must(409, "PUT", "/v1/staff/clock/"+id, body(at(6, 30), at(17, 0)))
	owner.must(200, "PUT", "/v1/staff/clock/"+id, body(at(9, 0), at(17, 0)))
	w.srv.WaitBackground()
	if told := w.graph.Last(t, number); !strings.Contains(told.Text, "09:00 to 17:00") {
		t.Fatalf("told: %q", told.Text)
	}
	if a := toJSON(owner.must(200, "GET", "/v1/audit?action=clock", nil)); !strings.Contains(a, "staff.clock_correct") || !strings.Contains(a, "in_was") {
		t.Fatalf("the audit log: %s", a)
	}
}

// "@Tunde deliver Rivers Foods' order by 3pm" is a task; "@Tunde" is the
// one called just that; a role that gives none is told so.
func TestTaskSaidByName(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	const ownerNumber, cashNumber = "+2348031239811", "+2348031239812"
	w.bind(t, owner, ownerNumber)
	cashier := w.member(t, owner, "cash@acme.test", "cashier")
	w.bind(t, cashier, cashNumber)
	w.member(t, owner, "tunde@acme.test", "cashier")
	w.member(t, owner, "alli@acme.test", "cashier")
	if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET name = CASE email WHEN 'cash@acme.test' THEN 'Kemi' WHEN 'tunde@acme.test' THEN 'Tunde' WHEN 'alli@acme.test' THEN 'Tunde Alli' ELSE name END`); err != nil {
		t.Fatal(err)
	}
	for said, want := range map[string]string{
		"@Tunde deliver Rivers Foods' order by 3pm":   "Make it a task for Tunde: deliver Rivers Foods' order",
		"@Tunde Alli sweep the shop":                  "Make it a task for Tunde Alli: sweep the shop",
		"@Kemi clean the freezer every Friday at 4":   "every Friday at 16:00",
		"@Kemi clean the freezer every friday at 4am": "every Friday at 04:00",
		"@Kemi count the float every day at 07:00":    "every day at 07:00",
	} {
		if got := w.say(t, ownerNumber, said); !strings.Contains(got, want) {
			t.Errorf("%s: %q", said, got)
		}
		w.say(t, ownerNumber, "no")
	}
	if got := w.say(t, cashNumber, "@Tunde sweep the shop"); !strings.Contains(got, "does not give tasks") {
		t.Errorf("a cashier gives a task: %q", got)
	}
	// A sales person with no chat linked would never see one.
	sales := w.member(t, owner, "sales@acme.test", "sales").must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	if e := owner.must(400, "POST", "/v1/staff/tasks", map[string]any{"what": "sweep the shop", "to_user": sales}); !strings.Contains(toJSON(e), "would never see it") {
		t.Errorf("a sales person with no chat: %v", e)
	}
}

// The school's own results roles never stand in the way of paying for a
// plan; a business role's holder finds Approvals.
func TestResultsRolesAndBusinessRoles(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "pay@acme.test", "password": testPassword, "roles": []string{"payroll_approver"}})
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "view@acme.test", "password": testPassword, "roles": []string{"viewer"}})
	if me := w.login(t, "pay@acme.test", testPassword).must(200, "GET", "/v1/me", nil); me["decides"] != true {
		t.Errorf("a business role: %v", me["decides"])
	}
	if me := w.login(t, "view@acme.test", testPassword).must(200, "GET", "/v1/me", nil); me["decides"] != false {
		t.Errorf("a viewer: %v", me["decides"])
	}
	if strings.Join(billing.ResultsRoles, ",") != "exam_officer,head_teacher,teacher" {
		t.Errorf("the results roles: %v", billing.ResultsRoles)
	}
}

// Tasks, told and done as the people in them expect: a role's task is taken
// in words and its giver hears who has it; a reason said after Can't reaches
// the giver; whoever reminds, gives on or calls off is the one named, and
// the first giver hears; a time that has passed is refused; what is done in
// chat is in the audit log; an invoice that closes a task says so to both.
func TestTasksTellTheRightPeople(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	w.srv.Invoices = &invoicing.Invoices{Pool: w.env.DB.App, Vault: w.env.Vault, PageBase: "https://forms.taskiem.test",
		Messages: &sender.Queue{Vault: w.env.Vault, HashKey: bytes.Repeat([]byte{8}, 32)}, Signal: w.env.Store.DeliverSignalOnce}
	owner := w.tenant(t, "Acme", "owner@acme.test")
	const adaOn, bisiOn, samOn = "+2348031239711", "+2348031239712", "+2348031239713"
	w.bind(t, owner, adaOn)
	bisi := w.member(t, owner, "bisi@acme.test", "cashier")
	sam := w.member(t, owner, "sam@acme.test", "shift_manager")
	w.bind(t, bisi, bisiOn)
	w.bind(t, sam, samOn)
	ids := map[string]string{}
	for name, c := range map[string]*client{"Ada": owner, "Bisi": bisi, "Sam": sam} {
		ids[name] = c.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
		if _, err := w.env.DB.Admin.Exec(ctx, `UPDATE users SET name = $2 WHERE id = $1`, ids[name], name); err != nil {
			t.Fatal(err)
		}
	}
	told := func(number string) func(want string) bool {
		n := len(w.graph.Sent(number))
		return func(want string) bool {
			w.srv.WaitBackground()
			return slices.ContainsFunc(w.graph.Sent(number)[n:], func(s whatsapptest.Sent) bool { return strings.Contains(s.Text, want) })
		}
	}
	give := func(c *client, body map[string]any) string {
		t.Helper()
		x := c.must(201, "POST", "/v1/staff/tasks", body)["task"].(map[string]any)
		w.srv.WaitBackground()
		return x["id"].(string)
	}

	// A role's task, taken in words; the giver hears who has it.
	toBisi, toAda := told(bisiOn), told(adaOn)
	mop := give(owner, map[string]any{"what": "mop the floor", "to_role": "cashier", "photo": true})
	if !toBisi("I'LL DO IT") || !toBisi("A photo is wanted") {
		t.Fatalf("the role's message: %+v", w.graph.Last(t, bisiOn))
	}
	if got := w.say(t, bisiOn, "I'll do it"); !strings.Contains(got, "It is yours: mop the floor") {
		t.Fatalf("taken in words: %q", got)
	}
	if !toAda("Bisi has taken it: mop the floor") {
		t.Fatal("Ada was not told who has it")
	}
	if n := auditCount(t, w.world, tenantOf(t, owner), "staff.task_open"); n != 1 {
		t.Fatalf("taking it in chat audited %d times", n)
	}
	// A photo before DONE is answered with what to do, not a refusal.
	w.graph.AddMedia("media-mop", "image/jpeg", []byte("\xff\xd8\xff mop"), 0)
	if got := w.send(t, bisiOn, whatsapptest.Image("media-mop", "image/jpeg", "")); len(got) != 1 || !strings.Contains(got[0].Text, "mop the floor") || !strings.Contains(got[0].Text, "Reply DONE first") {
		t.Fatalf("a photo first: %+v", got)
	}
	if got := w.say(t, bisiOn, "my tasks"); !strings.Contains(got, "mop the floor, from Ada (with a photo)") {
		t.Fatalf("my tasks: %q", got)
	}

	// Can't by its button, and why a moment later.
	toAda = told(adaOn)
	if got := w.send(t, bisiOn, whatsapptest.ButtonReply("tsk:cant:"+mop, "Can't")); len(got) != 1 || !strings.Contains(got[0].Text, "reply CAN'T and the reason") {
		t.Fatalf("can't: %+v", got)
	}
	if got := w.say(t, bisiOn, "can't the tap is dry"); !strings.Contains(got, "Told Ada why: mop the floor") || !toAda(`"the tap is dry"`) {
		t.Fatalf("why: %q", got)
	}
	if n := auditCount(t, w.world, tenantOf(t, owner), "staff.task_cant"); n != 2 {
		t.Fatalf("can't audited %d times", n)
	}

	// Sam reminds, gives on and calls off what Ada gave.
	gate := give(owner, map[string]any{"what": "lock the gate", "to_user": ids["Bisi"]})
	toBisi = told(bisiOn)
	sam.must(200, "POST", "/v1/staff/tasks/"+gate+"/remind", nil)
	if !toBisi("Sam reminds you: lock the gate") {
		t.Fatalf("who reminds: %+v", w.graph.Last(t, bisiOn))
	}
	past := time.Now().Add(-2 * time.Hour)
	owner.must(400, "POST", "/v1/staff/tasks", map[string]any{"what": "too late", "to_user": ids["Bisi"], "due_at": past})
	sam.must(400, "POST", "/v1/staff/tasks/"+gate+"/give", map[string]any{"to_role": "cashier", "due_at": past})
	toAda, toBisi = told(adaOn), told(bisiOn)
	later := time.Now().Add(3 * time.Hour).UTC().Truncate(time.Second)
	moved := sam.must(200, "POST", "/v1/staff/tasks/"+gate+"/give", map[string]any{"to_role": "cashier", "due_at": later})
	if at, err := time.Parse(time.RFC3339, fmt.Sprint(moved["due_at"])); err != nil || !at.Equal(later) {
		t.Fatalf("the new time: %v %v", moved["due_at"], err)
	}
	if !toBisi("Sam asked any cashier: lock the gate") || !toAda("Sam gave it to any cashier: lock the gate") {
		t.Fatal("given on: Bisi or Ada was not told by whom")
	}
	toAda = told(adaOn)
	sam.must(200, "DELETE", "/v1/staff/tasks/"+gate, nil)
	if !toAda("Sam called it off: lock the gate") {
		t.Fatal("Ada was not told it was called off")
	}
	// One's own is not told to oneself.
	toAda = told(adaOn)
	give(owner, map[string]any{"what": "call the landlord", "to_user": ids["Ada"]})
	if toAda("call the landlord") {
		t.Fatal("Ada was told of her own task")
	}

	// About an invoice: closed with it, and both hear.
	inv := owner.must(201, "POST", "/v1/invoices", map[string]any{"customer": map[string]any{"name": "Bola", "email": "bola@example.com"},
		"lines": []map[string]any{{"description": "Rice", "quantity": 1, "unit_kobo": 100000}}}, "Idempotency-Key", "inv-told")
	owner.must(200, "POST", "/v1/invoices/"+inv["id"].(string)+"/send", nil)
	give(owner, map[string]any{"what": "chase Bola", "to_user": ids["Bisi"], "link": map[string]any{"kind": "invoice", "id": inv["id"], "name": inv["number"]}})
	owner.must(200, "POST", "/v1/invoices/"+inv["id"].(string)+"/void", map[string]any{"reason": "Wrong price"})
	toAda, toBisi = told(adaOn), told(bisiOn)
	if err := w.srv.StaffTick(ctx); err != nil {
		t.Fatal(err)
	}
	if !toAda("Closed: chase Bola") || !toBisi("The invoice was cancelled") {
		t.Fatal("closed by its invoice, and somebody was not told")
	}
}

// Two tasks in the Taskiem chat on the web: Done presses on the first after
// the second came, while it is open, and no longer once it is done.
func TestTaskButtonsOnEarlierMessages(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	bisi := w.member(t, owner, "bisi@acme.test", "cashier")
	bisiID := bisi.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	first := ""
	for _, what := range []string{"wipe the shelves", "count the bags"} {
		x := owner.must(201, "POST", "/v1/staff/tasks", map[string]any{"what": what, "to_user": bisiID})["task"].(map[string]any)
		w.srv.WaitBackground()
		if first == "" {
			first = x["id"].(string)
		}
	}
	done := func() string {
		for _, x := range bisi.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
			m := x.(map[string]any)
			if m["inbound"] == true || !strings.Contains(fmt.Sprint(m["text"]), "asked you: wipe the shelves") {
				continue
			}
			id, _ := m["buttons"].([]any)[0].(map[string]any)["id"].(string)
			return id
		}
		t.Fatal("no message about the first task")
		return ""
	}
	id := done()
	if id != "tsk:done:"+first {
		t.Fatalf("Done on the first: %q", id)
	}
	bisi.must(200, "POST", "/v1/taskiem-chat", map[string]any{"reply": id, "text": "Done"})
	if id := done(); id != "" {
		t.Fatalf("still pressable once done: %q", id)
	}
}

// Invitations: the same one is not sent twice in five minutes, however often
// the number is added; a number nothing can reach is refused; "add Kemi as
// cashier" asks for the number; a second business warns that the chat moved.
func TestInvitingAgainAndAgain(t *testing.T) {
	w := newWAWorld(t)
	chatSignupOn(w.world, "whatsapp")
	owner := w.tenant(t, "Acme", "owner@acme.test")
	const ownerOn, kemi = "+2348031239721", "+2348031239722"
	w.bind(t, owner, ownerOn)
	add := func(status int, role string) map[string]any {
		return owner.must(status, "POST", "/v1/staff/invites", map[string]any{"name": "Kemi", "phone": kemi, "roles": []string{role}})
	}
	for range 3 {
		if x := add(201, "cashier"); x["sent"] != true {
			t.Fatalf("not sent: %v", x)
		}
	}
	if n := len(w.graph.Sent(kemi)); n != 1 {
		t.Fatalf("Kemi got %d messages", n)
	}
	// Another role is another message, three in a while at most.
	add(201, "viewer")
	add(201, "cashier")
	add(409, "viewer")
	owner.must(400, "POST", "/v1/staff/invites", map[string]any{"name": "Shop line", "phone": "01 333 4444", "roles": []string{"cashier"}})
	if got := w.say(t, ownerOn, "add Kemi as cashier"); !strings.Contains(got, "What is Kemi's phone number?") {
		t.Fatalf("no number: %q", got)
	}
	if got := w.say(t, ownerOn, "add 0803 123 9723 Tola as my cashier"); !strings.Contains(got, "as cashier?") {
		t.Fatalf("my cashier: %q", got)
	}
	w.say(t, ownerOn, "no")

	// Kemi, of a business of her own, joins Acme.
	join := w.graph.Last(t, kemi).Payloads[0]
	other := w.tenant(t, "Kemi's Place", "kemi@place.test")
	w.bind(t, other, kemi)
	got := w.press(t, kemi, join)
	if last := got[len(got)-1].Text; !strings.Contains(last, "You are in Acme") || !strings.Contains(last, "send switch") {
		t.Fatalf("a second business: %q", last)
	}
}

// Somebody due at 23:50 who has not come is told late after midnight, once,
// and is on the list of those not in until the shift is over.
func TestLateAcrossMidnight(t *testing.T) {
	ctx := context.Background()
	w := newWAWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	const ownerOn = "+2348031239731"
	w.bind(t, owner, ownerOn)
	guard := w.member(t, owner, "guard@acme.test", "cashier")
	guardID := guard.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	lagos, _ := time.LoadLocation("Africa/Lagos")
	base := time.Now().In(lagos)
	clock := func(day, h, m int) {
		at := time.Date(base.Year(), base.Month(), base.Day()+day, h, m, 0, 0, lagos)
		w.srv.BriefingClock = func() time.Time { return at }
	}
	owner.must(200, "PUT", "/v1/staff/"+guardID+"/profile", map[string]any{"rota": []any{map[string]any{"day": rotaDayName(base), "start": "23:50", "end": "08:00"}}})
	before := len(w.graph.Sent(ownerOn))
	for _, at := range [][3]int{{0, 23, 55}, {1, 0, 10}, {1, 0, 20}, {1, 5, 0}} {
		clock(at[0], at[1], at[2])
		if err := w.srv.StaffTick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(w.graph.Sent(ownerOn)) - before; n != 1 {
		t.Fatalf("told %d times", n)
	}
	late := func() int {
		return len(owner.must(200, "GET", "/v1/staff/clock", nil)["late"].([]any))
	}
	if n := late(); n != 1 {
		t.Fatalf("at 05:00 the list has %d", n)
	}
	clock(1, 8, 30)
	if n := late(); n != 0 {
		t.Fatalf("the shift over, the list has %d", n)
	}
}

// A refusal over roles says what the role can do, in words, and never a
// permission's code.
func TestTypedForTheTeam(t *testing.T) {
	w := newWAWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	owner.must(201, "POST", "/v1/members", map[string]any{"email": "bisi@acme.test", "name": "Bisi", "password": testPassword, "roles": []string{"cashier"}})
	bisi := w.login(t, "bisi@acme.test", testPassword)
	ask := func(c *client, text string) string {
		c.must(200, "POST", "/v1/taskiem-chat", map[string]any{"text": text})
		w.srv.WaitBackground()
		ms := c.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any)
		return fmt.Sprint(ms[len(ms)-1].(map[string]any)["text"])
	}
	if s := ask(bisi, "/handover"); strings.Contains(s, "tool=handover") {
		t.Errorf("a cashier's /handover: %s", s)
	}
	if s := ask(bisi, "clock me in"); !strings.HasPrefix(s, "Clocked in at") {
		t.Errorf("clock me in: %s", s)
	}
	if s := ask(owner, "is bisi at the shop"); !strings.Contains(s, "Bisi") {
		t.Errorf("is bisi at the shop: %s", s)
	}
}

func TestRoleRefusalsInWords(t *testing.T) {
	w := newWorld(t)
	owner := w.tenant(t, "Acme", "owner@acme.test")
	admin := addMember(t, w, owner, "admin", "admin")
	said := toJSON(admin.must(403, "POST", "/v1/staff/invites", map[string]any{"name": "Kemi", "phone": "08031239741", "roles": []string{"approver"}}))
	if !strings.Contains(said, "cannot give or take away the role approver") || strings.Contains(said, "approval.decide") {
		t.Fatalf("the refusal: %s", said)
	}
}
