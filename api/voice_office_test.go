//go:build e2e

package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/israel-duff/taskiem/api"
	"github.com/israel-duff/taskiem/connectors/payrolla/payrollatest"
	"github.com/israel-duff/taskiem/engine/lang"
	"github.com/israel-duff/taskiem/engine/voice"
	"github.com/israel-duff/taskiem/engine/whatsapp"
	"github.com/israel-duff/taskiem/engine/whatsapp/whatsapptest"
)

// staffNamed is someone of the business, by the name they go by.
func (g *voiceRig) staffNamed(t *testing.T, email, name, role string) *client {
	t.Helper()
	c := addMember(t, g.w.world, g.owner, email, role)
	id := c.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	if _, err := g.w.env.DB.Admin.Exec(context.Background(), `UPDATE users SET name = $2 WHERE id = $1`, id, name); err != nil {
		t.Fatal(err)
	}
	return c
}

// page is the page an answer opens, "" when it opens none.
func openedPage(t *testing.T, v map[string]any) string {
	t.Helper()
	a, _ := v["answer"].(map[string]any)
	if a["see"] != "page" {
		return ""
	}
	q, err := url.ParseQuery(fmt.Sprint(a["see_query"]))
	if err != nil {
		t.Fatal(err)
	}
	return q.Get("path")
}

// inChat is the texts Taskiem has in someone's own chat with it.
func inChat(t *testing.T, c *client) string {
	t.Helper()
	var out []string
	for _, x := range c.must(200, "GET", "/v1/taskiem-chat", nil)["messages"].([]any) {
		if m := x.(map[string]any); m["inbound"] == false {
			out = append(out, fmt.Sprint(m["text"]))
		}
	}
	return strings.Join(out, "\n")
}

// Tasks by voice (VT7): to the one named, when said, and to no one before
// the tap; done by its own words; two of a name asked; who may not give
// one, told.
func TestVoiceStaffTasks(t *testing.T) {
	g := saidRig(t, "ada@voicetasks.test")
	o := g.owner
	tunde := g.staffNamed(t, "tunde", "Tunde Bello", "cashier")
	v := g.say(t, o, "tell Tunde to sweep the shop tomorrow by 8am")
	if v["state"] != "waiting" || v["action"] != "staff.give" || !strings.Contains(saidText(v), "Tunde") || !strings.Contains(saidText(v), "sweep the shop") {
		t.Fatalf("a task: %v/%v %s", v["state"], v["action"], saidText(v))
	}
	if n := g.count(t, `SELECT count(*) FROM staff_tasks`); n != 0 {
		t.Fatalf("given with no tap: %d", n)
	}
	if v = g.answer(t, v, "yes"); v["state"] == "waiting" || v["state"] == "failed" {
		t.Fatalf("yes: %v %s", v["state"], saidText(v))
	}
	if got := g.one(t, `SELECT what || ' ' || to_char(due_at AT TIME ZONE 'Africa/Lagos', 'HH24:MI') || ' ' || (SELECT name FROM users WHERE id = to_user) FROM staff_tasks`); got != "sweep the shop 08:00 Tunde Bello" {
		t.Fatalf("given: %q", got)
	}
	// Tunde says it is done, in other words than it was given.
	if v = g.say(t, tunde, "I have finished sweeping"); v["state"] != "waiting" || !strings.Contains(saidText(v), "sweep the shop") {
		t.Fatalf("done: %v %s", v["state"], saidText(v))
	}
	tunde.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "yes"})
	tunde.voiceEnded(t, voiceID(v))
	if got := g.one(t, `SELECT state FROM staff_tasks`); got != "done" {
		t.Fatalf("after done: %q", got)
	}
	if v = g.say(t, tunde, "I have finished sweeping"); v["state"] != "answered" || !strings.Contains(saidText(v), "no open task") {
		t.Errorf("done again: %v %s", v["state"], saidText(v))
	}
	if v = g.say(t, tunde, "tell Ada to sweep the shop"); v["state"] == "waiting" {
		t.Errorf("a cashier gives a task: %s", saidText(v))
	}
	// Two of the name.
	g.staffNamed(t, "tunde2", "Tunde Alabi", "cashier")
	v = g.say(t, o, "ask Tunde to wash the car")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "Tunde Alabi") || !strings.Contains(saidText(v), "Tunde Bello") {
		t.Fatalf("two of the name: %v %s", v["state"], saidText(v))
	}
	if v = g.answer(t, v, v["choices"].([]any)[0].(map[string]any)["value"].(string)); v["state"] != "waiting" || !strings.Contains(saidText(v), "Tunde Alabi") {
		t.Fatalf("one of them: %v %s", v["state"], saidText(v))
	}
	// Another name in the place of one there is none of.
	v = g.say(t, o, "tell Musa to wash the car")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "No one called Musa") {
		t.Fatalf("no one of the name: %v %s", v["state"], saidText(v))
	}
	// Typed the same.
	if r := taskiemSays(t, o, "tell Tunde Bello to mop the floor every Friday"); !strings.Contains(r, "Tunde Bello") || !strings.Contains(r, "mop the floor") {
		t.Errorf("typed: %q", r)
	}
	taskiemSays(t, o, "yes")
	if got := g.one(t, `SELECT every || ' ' || weekday || ' ' || at FROM staff_task_repeats`); got != "week fri 18:00" && got != "week friday 18:00" {
		t.Errorf("every Friday: %q", got)
	}
}

// A reminder to oneself (VT7): asked when, told at its time and once, with
// no word before it nor to anyone else; one that comes again; and stopped.
func TestVoiceRemindMe(t *testing.T) {
	ctx := context.Background()
	g := saidRig(t, "ada@voiceremind.test")
	o := g.owner
	lagos, _ := time.LoadLocation("Africa/Lagos")
	now := time.Now().In(lagos)
	at := func(day, h, m int) time.Time {
		return time.Date(now.Year(), now.Month(), now.Day()+day, h, m, 0, 0, lagos)
	}
	clock := func(x time.Time) { g.w.srv.BriefingClock = func() time.Time { return x } }
	tick := func() {
		t.Helper()
		if err := g.w.srv.StaffTick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	told := func(what string) int { return strings.Count(inChat(t, o), "Reminder: "+what) }
	clock(at(0, 9, 0))
	v := g.say(t, o, "remind me to call Bisi tomorrow at 10")
	if v["state"] != "waiting" || !strings.Contains(saidText(v), "tomorrow at 10:00: call Bisi") {
		t.Fatalf("a reminder: %v %s", v["state"], saidText(v))
	}
	if v = g.answer(t, v, "yes"); !strings.Contains(saidText(v)+answerLines(v), "call Bisi") {
		t.Fatalf("yes: %v %s", v["state"], saidText(v))
	}
	clock(at(1, 9, 45))
	tick()
	if n := told("call Bisi"); n != 0 || strings.Contains(inChat(t, o), "Due soon") {
		t.Fatalf("told before its time: %d\n%s", n, inChat(t, o))
	}
	clock(at(1, 10, 0))
	tick()
	tick()
	if n := told("call Bisi"); n != 1 {
		t.Fatalf("told at its time: %d\n%s", n, inChat(t, o))
	}
	clock(at(1, 12, 0))
	tick()
	if s := inChat(t, o); strings.Count(s, "call Bisi") != 1 {
		t.Fatalf("told again: %s", s)
	}
	// No time said: asked, and the time said is added.
	clock(at(1, 12, 0))
	v = g.say(t, o, "remind me to buy diesel")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "When should I remind you: buy diesel") || !strings.Contains(saidText(v), "Tomorrow morning") {
		t.Fatalf("no time: %v %s", v["state"], saidText(v))
	}
	o.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "tomorrow at 3pm"})
	if v = o.voiceEnded(t, voiceID(v)); v["state"] != "waiting" || !strings.Contains(saidText(v), "tomorrow at 15:00: buy diesel") {
		t.Fatalf("the time: %v %s", v["state"], saidText(v))
	}
	g.answer(t, v, "no")
	v = g.say(t, o, "remind me to buy diesel")
	if v = g.answer(t, v, v["choices"].([]any)[0].(map[string]any)["value"].(string)); v["state"] != "waiting" || !strings.Contains(saidText(v), "13:00: buy diesel") {
		t.Fatalf("in an hour: %v %s", v["state"], saidText(v))
	}
	g.answer(t, v, "no")
	// Tapped long after it was said: an hour from the tap.
	v = g.say(t, o, "remind me to buy diesel")
	if _, err := g.w.env.DB.Admin.Exec(ctx, `UPDATE voice_commands SET said_at = said_at - interval '3 hours' WHERE id = $1`, v["id"]); err != nil {
		t.Fatal(err)
	}
	if v = g.answer(t, v, v["choices"].([]any)[0].(map[string]any)["value"].(string)); v["state"] != "waiting" || !strings.Contains(saidText(v), "13:00: buy diesel") {
		t.Errorf("tapped late: %v %s", v["state"], saidText(v))
	}
	g.answer(t, v, "no")
	if v = g.say(t, o, "remind me at 9am today to buy diesel"); v["state"] == "waiting" {
		t.Errorf("a time gone: %s", saidText(v))
	}
	// Every morning: told each day at its time, one open at a time.
	g.answer(t, g.say(t, o, "remind me every morning to check stock"), "yes")
	for d := 2; d <= 4; d++ {
		clock(at(d, 6, 0))
		tick()
		if n := told("check stock"); n != d-2 {
			t.Fatalf("day %d, early: %d\n%s", d, n, inChat(t, o))
		}
		clock(at(d, 8, 0))
		tick()
		if n := told("check stock"); n != d-1 {
			t.Fatalf("day %d: %d\n%s", d, n, inChat(t, o))
		}
	}
	if n := g.count(t, `SELECT count(*) FROM staff_tasks WHERE what = 'check stock' AND state = 'open'`); n != 1 {
		t.Errorf("open at once: %d", n)
	}
	if v = g.say(t, o, "what are my reminders"); !strings.Contains(answerLines(v), "check stock, every day at 08:00") {
		t.Errorf("my reminders: %s", answerLines(v))
	}
	if v = g.say(t, o, "stop reminding me to check stock"); v["state"] != "waiting" || !strings.Contains(saidText(v), "Stop reminding you: check stock") {
		t.Fatalf("stop: %v %s", v["state"], saidText(v))
	}
	g.answer(t, v, "yes")
	clock(at(5, 8, 0))
	tick()
	if n := told("check stock"); n != 3 {
		t.Errorf("after it was stopped: %d", n)
	}
	// Anyone may be reminded, not only who gives tasks.
	kemi := g.staffNamed(t, "kemi", "Kemi", "cashier")
	if v = g.say(t, kemi, "remind me tomorrow at 2pm to count the till"); v["state"] != "waiting" {
		t.Fatalf("a cashier: %v %s", v["state"], saidText(v))
	}
	kemi.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"value": "yes"})
	kemi.voiceEnded(t, voiceID(v))
	// It is theirs alone: not in what the business sees of its tasks, nor in
	// the figures of their work.
	if s := fmt.Sprint(o.must(200, "GET", "/v1/staff/tasks?all=true", nil)["tasks"]); strings.Contains(s, "count the till") || !strings.Contains(s, "check stock") {
		t.Errorf("everyone's tasks, as the owner sees them: %s", s)
	}
	if s := fmt.Sprint(kemi.must(200, "GET", "/v1/staff/tasks", nil)["tasks"]); !strings.Contains(s, "count the till") {
		t.Errorf("the cashier's own: %s", s)
	}
	id := kemi.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"].(string)
	if f := o.must(200, "GET", "/v1/staff/"+id+"/figures?period=week", nil)["tasks"].(map[string]any); f["open"] != float64(0) {
		t.Errorf("the cashier's figures: %v", f)
	}
	clock(at(6, 14, 0))
	tick()
	if !strings.Contains(inChat(t, kemi), "Reminder: count the till") || told("count the till") != 0 {
		t.Errorf("the cashier's: %s\nthe owner's: %s", inChat(t, kemi), inChat(t, o))
	}
}

// People brought in, clocked in, and hours (VT7).
func TestVoiceStaffIn(t *testing.T) {
	g := saidRig(t, "ada@voicestaff.test")
	o := g.owner
	v := g.say(t, o, "add Kemi as a cashier, her number is 08035550001")
	if v["state"] != "waiting" || !strings.Contains(saidText(v), "Kemi") || !strings.Contains(saidText(v), "+2348035550001") {
		t.Fatalf("invite: %v %s", v["state"], saidText(v))
	}
	v = g.say(t, o, "add Kemi as cashier")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "phone number") {
		t.Fatalf("no number: %v %s", v["state"], saidText(v))
	}
	o.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "08035550001"})
	if v = o.voiceEnded(t, voiceID(v)); v["state"] != "waiting" || !strings.Contains(saidText(v), "Kemi (+2348035550001)") {
		t.Fatalf("the number: %v %s", v["state"], saidText(v))
	}
	v = g.say(t, o, "add Kemi to my staff 08035550001")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "Cashier") {
		t.Fatalf("no role: %v %s", v["state"], saidText(v))
	}
	if v = g.answer(t, v, v["choices"].([]any)[0].(map[string]any)["value"].(string)); v["state"] != "waiting" || !strings.Contains(saidText(v), "as cashier") {
		t.Fatalf("the role: %v %s", v["state"], saidText(v))
	}
	g.wants(t, []saidWants{
		{"how do I add my staff", "answered", "", []string{"add Kemi as cashier"}},
		{"make Kemi an admin", "answered", "", []string{"not done by voice", "Staff"}},
		{"who is at work today", "answered", "", []string{"No one is clocked in"}},
		{"hand over my shift to Tunde", "answered", "sales.handover", []string{"Tunde"}},
	})
	if got := openedPage(t, g.say(t, o, "make Kemi an admin")); got != "/staff" {
		t.Errorf("the page for a role: %q", got)
	}
	v = g.say(t, o, "I'm at work")
	if v["state"] != "waiting" || g.count(t, `SELECT count(*) FROM staff_clock`) != 0 {
		t.Fatalf("clock in: %v %s", v["state"], saidText(v))
	}
	g.answer(t, v, "yes")
	if g.count(t, `SELECT count(*) FROM staff_clock WHERE out_at IS NULL`) != 1 {
		t.Error("not clocked in after the tap")
	}
	kemi := g.staffNamed(t, "kemi", "Kemi", "cashier")
	if v = g.say(t, kemi, "add Bola as cashier 08035550002"); v["state"] == "waiting" {
		t.Errorf("a cashier brings one in: %s", saidText(v))
	}
}

// Lists and Saved (VT7): the list named, what goes in it asked for, and
// what is kept told, shared or put away.
func TestVoiceListsAndSaved(t *testing.T) {
	g := saidRig(t, "ada@voicelists.test")
	o := g.owner
	v := g.say(t, o, "make a list of my wholesale customers")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "Wholesale customers") {
		t.Fatalf("a list: %v %s", v["state"], saidText(v))
	}
	taskiemSays(t, o, "cancel")
	o.must(201, "POST", "/v1/tables", map[string]any{"name": "wholesale_customers", "title": "Wholesale customers",
		"columns": []any{map[string]any{"name": "name", "title": "Name", "type": "text", "required": true}, map[string]any{"name": "town", "title": "Town", "type": "text", "required": true}}})
	v = g.say(t, o, "add Bisi to my wholesale customers")
	if v["state"] != "unsorted" || v["action"] != "lists.add" || !strings.Contains(saidText(v), "Town") || strings.Contains(saidText(v), "What is the name") {
		t.Fatalf("one for the list: %v/%v %s", v["state"], v["action"], saidText(v))
	}
	taskiemSays(t, o, "cancel")
	if r := taskiemSays(t, o, "add Bisi to my wholesale customers"); !strings.Contains(r, "Town") {
		t.Fatalf("typed: %q", r)
	}
	if r := taskiemSays(t, o, "Lekki"); !strings.Contains(r, "Bisi") || !strings.Contains(r, "Lekki") {
		t.Fatalf("read back: %q", r)
	}
	taskiemSays(t, o, "yes")
	if v = g.say(t, o, "show my lists"); v["state"] != "answered" || !strings.Contains(answerLines(v), "Wholesale customers") {
		t.Errorf("my lists: %v %s", v["state"], answerLines(v))
	}
	// A column for the list is a column, typed or said, never an entry
	// called "column balance".
	if r := taskiemSays(t, o, "add column balance to wholesale customers"); !strings.Contains(r, "Add the column *balance*") || strings.Contains(r, "Town") {
		t.Errorf("a column: %q", r)
	}
	taskiemSays(t, o, "cancel")
	if v = g.say(t, o, "add a column balance to wholesale customers"); strings.Contains(saidText(v), "Town") || !strings.Contains(saidText(v), "alance") {
		t.Errorf("a column said: %v %s", v["state"], saidText(v))
	}
	taskiemSays(t, o, "cancel")
	v = g.say(t, o, "add Bisi to my retail customers")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "no list called retail customers") || !strings.Contains(saidText(v), "Wholesale customers") {
		t.Fatalf("no such list: %v %s", v["state"], saidText(v))
	}
	if v = g.answer(t, v, "add Bisi to the Wholesale customers list"); !strings.Contains(saidText(v), "Town") {
		t.Errorf("another list: %v %s", v["state"], saidText(v))
	}
	taskiemSays(t, o, "cancel")

	// Saved.
	o.must(201, "POST", "/v1/saved", map[string]any{"kind": "place", "name": "bisi", "title": "Bisi", "details": map[string]any{"line": "12 Admiralty Way", "area": "Lekki"}})
	if v = g.say(t, o, "what is Bisi's address"); v["state"] != "answered" || !strings.Contains(saidText(v)+answerLines(v), "12 Admiralty Way") {
		t.Errorf("an address: %v %s", v["state"], saidText(v)+answerLines(v))
	}
	if v = g.say(t, o, "what is Musa's address"); v["state"] != "answered" || !strings.Contains(saidText(v), "no Musa's address") {
		t.Errorf("one not kept: %v %s", v["state"], saidText(v))
	}
	v = g.say(t, o, "save this address, 5 Marina Road Lagos Island")
	if v["state"] != "unsorted" || !strings.Contains(saidText(v), "What name") {
		t.Fatalf("no name: %v %s", v["state"], saidText(v))
	}
	o.must(200, "POST", "/v1/voice/commands/"+v["id"].(string)+"/answer", map[string]any{"words": "new office"})
	if v = o.voiceEnded(t, voiceID(v)); v["state"] != "waiting" || !strings.Contains(saidText(v), "new-office") {
		t.Fatalf("the name: %v %s", v["state"], saidText(v))
	}
	g.answer(t, v, "yes")
	if n := g.count(t, `SELECT count(*) FROM saved_objects WHERE name LIKE 'new-office%'`); n != 1 {
		t.Errorf("saved after the tap: %d", n)
	}
	if v = g.say(t, o, "share my account number with Bisi"); v["state"] != "answered" || !strings.Contains(saidText(v), "nothing was sent to Bisi") {
		t.Errorf("shares one it has not: %v %s", v["state"], saidText(v))
	}
}

// Automations stopped and run by near their name (VT7).
func TestVoiceAutomationsNamed(t *testing.T) {
	g := saidRig(t, "ada@voiceautos.test")
	o := g.owner
	id := o.must(201, "POST", "/v1/workflows", map[string]any{"name": "Salary reminders", "definition": json.RawMessage(salaryRemindersFlow)})["id"].(string)
	o.must(200, "POST", "/v1/workflows/"+id+"/versions/1/publish", nil)
	on := func() int { return g.count(t, `SELECT count(*) FROM deployments WHERE environment = 'prod'`) }
	for _, said := range []string{"run the salary reminder", "run Salary reminders", "start the salary reminders automation"} {
		if v := g.say(t, o, said); v["state"] != "held" || v["action"] != "auto.run" || !strings.Contains(saidText(v), "Salary reminders") {
			t.Errorf("%q: %v/%v %s", said, v["state"], v["action"], saidText(v))
		}
	}
	if v := g.say(t, o, "stop the music"); strings.Contains(saidText(v), "Salary") {
		t.Errorf("the music: %s", saidText(v))
	}
	if v := g.say(t, o, "stop the stock count automation"); v["state"] != "answered" || !strings.Contains(saidText(v), "stock count") {
		t.Errorf("none of the name: %v %s", v["state"], saidText(v))
	}
	kemi := g.staffNamed(t, "kemi", "Kemi", "cashier")
	if v := g.say(t, kemi, "stop the salary reminders automation"); v["state"] == "waiting" {
		t.Errorf("a cashier stops one: %s", saidText(v))
	}
	// Typed, it is asked first; not agreed to, it goes on.
	if r := taskiemSays(t, o, "stop the salary reminders"); !strings.Contains(r, "Stop Salary reminders?") || on() != 1 {
		t.Errorf("typed: %q, %d on", r, on())
	}
	v := g.say(t, o, "stop the salary reminders")
	if v["state"] != "waiting" || on() != 1 {
		t.Fatalf("stop: %v %s", v["state"], saidText(v))
	}
	if v = g.answer(t, v, "yes"); on() != 0 {
		t.Fatalf("still on after the tap: %v %s", v["state"], saidText(v))
	}
	if v = g.say(t, o, "stop the salary reminders automation"); v["state"] != "answered" {
		t.Errorf("stopped twice: %v %s", v["state"], saidText(v))
	}
}

// The account and any page (VT7): opened for those who may; what is never
// done by voice is done on its page; what can be said, of what they may do.
func TestVoicePages(t *testing.T) {
	g := saidShop(t, "ada@voicepages.test")
	o := g.owner
	g.w.srv.Languages = &api.LanguageSettings{Enabled: []lang.Tag{lang.EN, lang.PCM}}
	for said, path := range map[string]string{
		"open payroll": "/payroll", "take me to settings": "/settings", "go to the stock page": "/storefront/stock", "open my reports": "/reports",
		"open payment settings": "/settings/payments", "change our bank account": "/settings/payments", "change my password": "/account",
		"approve the payroll": "/payroll", "create an API key": "/members", "connect my Paystack": "/connections", "import my contacts": "/settings/saved",
	} {
		v := g.say(t, o, said)
		if v["state"] != "answered" || openedPage(t, v) != path {
			t.Errorf("%q: %v, opens %q: %s", said, v["state"], openedPage(t, v), saidText(v))
		}
	}
	if r := taskiemSays(t, o, "open payroll"); !strings.Contains(r, "/payroll") {
		t.Errorf("typed: %q", r)
	}
	kemi := g.staffNamed(t, "kemi", "Kemi", "cashier")
	for _, said := range []string{"open payroll", "take me to billing", "make Bola an admin"} {
		if v := g.say(t, kemi, said); openedPage(t, v) != "" || !strings.Contains(saidText(v), "You can't open") {
			t.Errorf("a cashier, %q: opens %q: %s", said, openedPage(t, v), saidText(v))
		}
	}
	can := func(c *client) string {
		v := g.say(t, c, "what can you do")
		if v["state"] != "answered" || strings.Count(answerLines(v), "“") != 5 {
			t.Errorf("what can you do: %v %s", v["state"], answerLines(v))
		}
		return answerLines(v)
	}
	if s := can(o); !strings.Contains(s, "Ada Stores") {
		t.Errorf("the owner: %s", s)
	}
	if s := can(kemi); strings.Contains(s, "payroll") || strings.Contains(s, "count the stock") {
		t.Errorf("a cashier is told what they may not do: %s", s)
	}
	v := g.say(t, o, "change language to Pidgin")
	if v["state"] != "waiting" {
		t.Fatalf("language: %v %s", v["state"], saidText(v))
	}
	g.answer(t, v, "yes")
	if r := taskiemSays(t, o, "language"); !strings.Contains(r, "I dey write you for Pidgin") && !strings.Contains(r, "Pidgin") {
		t.Errorf("the chat's language after the tap: %q", r)
	}
}

// A customer written to by name (VT7): the words shown, sent on Send and
// once; and no one written to whose name is another's.
func TestVoiceMessageCustomer(t *testing.T) {
	w := newCustomerVoiceWorld(t)
	o, n := w.owner, 1
	say := func(words string) map[string]any {
		t.Helper()
		n++ // each of its own length: the fake hears by it
		w.heard[n] = words
		id := uuid.New()
		if code, got := o.voiceSay(t, id, voice.TestOgg(n, 100), time.Now()); code != 202 {
			t.Fatalf("%q: %d %v", words, code, got)
		}
		return o.voiceEnded(t, id)
	}
	const bisi, bola = "+2348031115501", "+2348031115502"
	for num, name := range map[string]string{bisi: "Bisi Ade", bola: "Bola Ojo"} {
		body := bytes.Replace(whatsapptest.Delivery(pnA, num, "wamid."+num, whatsapptest.Text("hello")), []byte(`"Someone"`), []byte(`"`+name+`"`), 1)
		if st, raw := w.post(t, "/channels/whatsapp", body, whatsapp.Sign(waSecret, body)); st != 200 {
			t.Fatalf("hello: %d %s", st, raw)
		}
	}
	sent := func(num string) int {
		c := 0
		for _, m := range w.graph.Sent(num) {
			if strings.Contains(m.Text, "cake is ready") {
				c++
			}
		}
		return c
	}
	v := say("send Bisi a message that her cake is ready")
	if v["state"] != "held" || !strings.Contains(saidText(v), "Bisi Ade") || !strings.Contains(saidText(v), "Your cake is ready") || sent(bisi) != 0 {
		t.Fatalf("a message: %v %s", v["state"], saidText(v))
	}
	for range 2 {
		_, _ = o.do("POST", "/v1/voice/commands/"+v["id"].(string)+"/send", nil)
		o.voiceEnded(t, voiceID(v))
		w.env.Drain(t)
	}
	if sent(bisi) != 1 || sent(bola) != 0 {
		t.Fatalf("sent %d to Bisi, %d to Bola", sent(bisi), sent(bola))
	}
	if now := o.voiceEnded(t, voiceID(v)); now["state"] != "sent" {
		t.Fatalf("sent on the tap: %v", now["state"])
	}
	if v = say("send Musa a message that his cake is ready"); v["state"] != "unsorted" || !strings.Contains(saidText(v), "Musa") {
		t.Errorf("no such customer: %v %s", v["state"], saidText(v))
	}
	if v = say("tell all my customers we open on Saturday"); v["state"] != "unsorted" || !strings.Contains(saidText(v), "all your customers at once") {
		t.Errorf("all of them: %v %s", v["state"], saidText(v))
	}
}

// Payroll in the same words, with Payrolla connected (VT7): who is on it,
// and a bonus asked with the person's pay; none without the right.
func TestSaidPayroll(t *testing.T) {
	w, owner, _, _ := chatWordsWorld(t)
	team := payrollatest.NewTeam(w.fake)
	for _, e := range [][2]string{{"Zainab", "Bello"}, {"Musa", "Ali"}} {
		team.AddEmployee(payrollatest.Employee{FirstName: e[0], LastName: e[1], Phone: "+2348011112299", BankCode: "044", AccountNumber: "2222222222",
			Pay: &payrollatest.Pay{Gross: 45000000, Basic: 30000000, EffectiveFrom: "2026-01-01"}})
	}
	owner.must(200, "PUT", "/v1/settings/chat-tools", map[string]any{"chat_tools": true})
	r := taskiemSays(t, owner, "who is on payroll")
	if !strings.Contains(r, "On payroll:") || strings.Count(r, "•") < 2 {
		t.Fatalf("who is on it: %q", r)
	}
	name := strings.TrimSpace(strings.SplitN(strings.SplitN(r, "• ", 2)[1], "\n", 2)[0])
	if r = taskiemSays(t, owner, "give "+strings.Fields(name)[0]+" a bonus of 5,000 for hard work"); !strings.Contains(r, "₦5,000") {
		t.Errorf("a bonus: %q", r)
	}
	taskiemSays(t, owner, "no")
	kemi := addMember(t, w.world, owner, "kemi", "cashier")
	if r = taskiemSays(t, kemi, "who is on payroll"); strings.Contains(r, name) {
		t.Errorf("a cashier is told: %q", r)
	}
}

// What was paid out, and what is left of the voice minutes (VT7).
func TestVoicePaidAndMinutes(t *testing.T) {
	g := saidShop(t, "ada@voicepaid.test")
	o := g.owner
	tenant := o.must(200, "GET", "/v1/me", nil)["tenant_id"]
	user := o.must(200, "GET", "/v1/me", nil)["user"].(map[string]any)["id"]
	for i, p := range []struct {
		who, status string
		kobo, days  int
	}{{"Dangote", "paid", 2000000, 0}, {"Dangote", "paid", 500000, 0}, {"Musa", "paid", 300000, 40}, {"Kemi", "sending", 100000, 0}} {
		if _, err := g.w.env.DB.Admin.Exec(context.Background(), `INSERT INTO payments (id, tenant_id, payee_title, bank_name, bank_code, account_sealed, last4, amount_kobo, purpose, prepared_by, status, created_at, finished_at)
			VALUES ($1, $2, $3, 'GTBank', '058', '{}', '6789', $4, 'stock', $5, $6, now() - make_interval(days => $7), CASE WHEN $6 = 'paid' THEN now() - make_interval(days => $7) END)`,
			uuid.New(), tenant, p.who, p.kobo, user, p.status, p.days); err != nil {
			t.Fatal(i, err)
		}
	}
	v := g.say(t, o, "who have I paid today")
	if s := answerLines(v); v["state"] != "answered" || !strings.Contains(s, "₦25,000 today") || !strings.Contains(s, "Dangote: ₦25,000") || strings.Contains(s, "Musa") || !strings.Contains(s, "waiting: ₦1,000") {
		t.Errorf("paid today: %v %s", v["state"], s)
	}
	if v = g.say(t, o, "how many voice minutes do I have left"); !strings.Contains(answerLines(v), "299") {
		t.Errorf("minutes: %s", answerLines(v))
	}
	// The month's minutes gone: the day has none to offer.
	if _, err := g.w.env.DB.Admin.Exec(context.Background(), `INSERT INTO voice_deleted_use (tenant_id, user_id, received_at, seconds, commands)
		SELECT $1, $2, now() - interval '1 minute' * n, 600, 0 FROM generate_series(1, 30) n`, tenant, user); err != nil {
		t.Fatal(err)
	}
	if text, _ := chatSay(t, o, "/v1/taskiem-chat", "voice minutes"); !strings.Contains(text, "0 voice minutes left") || strings.Contains(text, "Today") {
		t.Errorf("minutes used up: %s", text)
	}
}
