package api_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/israel-duff/taskiem/engine/access"
	"github.com/israel-duff/taskiem/engine/billing"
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
